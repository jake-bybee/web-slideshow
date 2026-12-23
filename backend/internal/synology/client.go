package synology

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"sync"
	"time"
)

type Client struct {
	base   string
	user   string
	pass   string
	mounts []Mount
	http   *http.Client
	mu     sync.Mutex
	sid    string
	token  string
	links  map[string]string
}

func New(base, user, password string, mounts []Mount) *Client {
	return &Client{
		base:   strings.TrimRight(base, "/"),
		user:   user,
		pass:   password,
		mounts: mounts,
		http: &http.Client{
			Timeout: 30 * time.Second,
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		},
		links: map[string]string{},
	}
}

func (c *Client) Share(ctx context.Context, originalPath string) (string, error) {
	stationPath, err := SharePath(originalPath, c.mounts)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	if link := c.links[stationPath]; link != "" {
		c.mu.Unlock()
		return link, nil
	}
	c.mu.Unlock()

	link, err := c.shareExisting(ctx, stationPath)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.links[stationPath] = link
	c.mu.Unlock()
	return link, nil
}

func (c *Client) shareExisting(ctx context.Context, stationPath string) (string, error) {
	candidates := pathCandidates(stationPath, c.mounts)
	tried := map[string]bool{}
	var first error
	for _, candidate := range candidates {
		if tried[candidate] {
			continue
		}
		tried[candidate] = true
		link, err := c.create(ctx, candidate, false)
		if err == nil || !missingFile(err) {
			return link, err
		}
		if first == nil {
			first = err
		}
	}
	for _, candidate := range candidates {
		found, ok := c.findInFolder(ctx, candidate)
		if ok && !tried[found] {
			return c.create(ctx, found, false)
		}
	}
	if found, ok := c.findByName(ctx, stationPath); ok && !tried[found] {
		return c.create(ctx, found, false)
	}
	return "", first
}

func pathCandidates(stationPath string, mounts []Mount) []string {
	seeds := []string{stationPath}
	seeds = append(seeds, librarySharePaths(stationPath, mounts)...)
	seen := map[string]bool{}
	var candidates []string
	add := func(candidate string) {
		if candidate == "" || seen[candidate] {
			return
		}
		seen[candidate] = true
		candidates = append(candidates, candidate)
	}
	for _, seed := range seeds {
		add(seed)
		add(extensionCase(seed))
		flipped := uploadAlternate(seed)
		add(flipped)
		add(extensionCase(flipped))
	}
	return candidates
}

func extensionCase(stationPath string) string {
	ext := path.Ext(stationPath)
	if ext == "" {
		return ""
	}
	flipped := strings.ToLower(ext)
	if flipped == ext {
		flipped = strings.ToUpper(ext)
	}
	if flipped == ext {
		return ""
	}
	return strings.TrimSuffix(stationPath, ext) + flipped
}

func missingFile(err error) bool {
	share, ok := err.(*shareError)
	return ok && share.code == 408
}

type shareError struct {
	code int
	path string
}

func (e *shareError) Error() string {
	return fmt.Sprintf("synology share failed: %d: %s", e.code, e.path)
}

func (c *Client) findInFolder(ctx context.Context, stationPath string) (string, bool) {
	sid, token, err := c.session(ctx)
	if err != nil {
		return "", false
	}
	folder := path.Dir(stationPath)
	payload, err := c.call(ctx, url.Values{
		"api":         {"SYNO.FileStation.List"},
		"version":     {"2"},
		"method":      {"list"},
		"folder_path": {folder},
		"filetype":    {"file"},
		"limit":       {"1000"},
		"_sid":        {sid},
		"SynoToken":   {token},
	})
	if err != nil || !payload.Success {
		return "", false
	}
	var data struct {
		Files []listedFile `json:"files"`
	}
	if err := json.Unmarshal(payload.Data, &data); err != nil {
		return "", false
	}
	return pickListed(folder, stationPath, data.Files)
}

type listedFile struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	IsDir bool   `json:"isdir"`
}

func pickListed(folder, stationPath string, files []listedFile) (string, bool) {
	base := path.Base(stationPath)
	stem := strings.TrimSuffix(base, path.Ext(base))
	stemHit := ""
	for _, file := range files {
		if file.IsDir || file.Name == "" {
			continue
		}
		found := file.Path
		if found == "" {
			found = path.Join(folder, file.Name)
		}
		if found == stationPath {
			continue
		}
		if strings.EqualFold(file.Name, base) {
			return found, true
		}
		nameStem := strings.TrimSuffix(file.Name, path.Ext(file.Name))
		if stemHit == "" && strings.EqualFold(nameStem, stem) {
			stemHit = found
		}
	}
	return stemHit, stemHit != ""
}

func (c *Client) findByName(ctx context.Context, stationPath string) (string, bool) {
	base := path.Base(stationPath)
	stem := strings.TrimSuffix(base, path.Ext(base))
	if stem == "" {
		return "", false
	}
	for _, root := range searchRoots(c.mounts) {
		found, ok := c.searchFolder(ctx, root, stem+"*", stationPath)
		if ok {
			return found, true
		}
	}
	return "", false
}

func searchRoots(mounts []Mount) []string {
	seen := map[string]bool{}
	var roots []string
	add := func(folder string) {
		folder = "/" + strings.Trim(path.Clean("/"+folder), "/")
		if folder == "/" || seen[strings.ToLower(folder)] {
			return
		}
		seen[strings.ToLower(folder)] = true
		roots = append(roots, folder)
	}
	for _, mount := range mounts {
		add(mount.Share)
		parts := strings.Split(strings.Trim(mount.Share, "/"), "/")
		if len(parts) > 0 && parts[0] != "" {
			add("/" + parts[0])
		}
	}
	return roots
}

func (c *Client) searchFolder(ctx context.Context, root, pattern, stationPath string) (string, bool) {
	sid, token, err := c.session(ctx)
	if err != nil {
		return "", false
	}
	started, err := c.call(ctx, url.Values{
		"api":         {"SYNO.FileStation.Search"},
		"version":     {"2"},
		"method":      {"start"},
		"folder_path": {root},
		"recursive":   {"true"},
		"pattern":     {pattern},
		"_sid":        {sid},
		"SynoToken":   {token},
	})
	if err != nil || !started.Success {
		return "", false
	}
	var startData struct {
		TaskID string `json:"taskid"`
	}
	if json.Unmarshal(started.Data, &startData) != nil || startData.TaskID == "" {
		return "", false
	}
	defer func() {
		_, _ = c.call(context.Background(), url.Values{
			"api":       {"SYNO.FileStation.Search"},
			"version":   {"2"},
			"method":    {"stop"},
			"taskid":    {startData.TaskID},
			"_sid":      {sid},
			"SynoToken": {token},
		})
	}()
	for range 8 {
		if ctx.Err() != nil {
			return "", false
		}
		listed, err := c.call(ctx, url.Values{
			"api":       {"SYNO.FileStation.Search"},
			"version":   {"2"},
			"method":    {"list"},
			"taskid":    {startData.TaskID},
			"limit":     {"50"},
			"offset":    {"0"},
			"_sid":      {sid},
			"SynoToken": {token},
		})
		if err != nil || !listed.Success {
			return "", false
		}
		var data struct {
			Finished bool         `json:"finished"`
			Files    []listedFile `json:"files"`
		}
		if json.Unmarshal(listed.Data, &data) != nil {
			return "", false
		}
		if found, ok := pickListed(path.Dir(stationPath), stationPath, data.Files); ok {
			return found, true
		}
		if data.Finished {
			return "", false
		}
		select {
		case <-ctx.Done():
			return "", false
		case <-time.After(250 * time.Millisecond):
		}
	}
	return "", false
}

func (c *Client) create(ctx context.Context, stationPath string, retried bool) (string, error) {
	sid, token, err := c.session(ctx)
	if err != nil {
		return "", err
	}
	encodedPath, err := json.Marshal([]string{stationPath})
	if err != nil {
		return "", err
	}
	payload, err := c.call(ctx, url.Values{
		"api":          {"SYNO.FileStation.Sharing"},
		"version":      {"3"},
		"method":       {"create"},
		"path":         {string(encodedPath)},
		"date_expired": {`"` + time.Now().AddDate(0, 0, 7).Format("2006-01-02") + `"`},
		"_sid":         {sid},
		"SynoToken":    {token},
	})
	if err != nil {
		return "", err
	}
	if !payload.Success {
		code := 0
		if payload.Error != nil {
			code = payload.Error.Code
		}
		if !retried && (code == 106 || code == 119) {
			c.clearSession()
			return c.create(ctx, stationPath, true)
		}
		return "", &shareError{code: code, path: stationPath}
	}
	var data struct {
		Links []struct {
			URL   string `json:"url"`
			Error int    `json:"error"`
		} `json:"links"`
	}
	if err := json.Unmarshal(payload.Data, &data); err != nil {
		return "", err
	}
	if len(data.Links) == 0 || data.Links[0].Error != 0 || data.Links[0].URL == "" {
		return "", fmt.Errorf("synology share returned no link")
	}
	return c.publicURL(data.Links[0].URL), nil
}

func (c *Client) session(ctx context.Context) (string, string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.sid != "" && c.token != "" {
		return c.sid, c.token, nil
	}
	payload, err := c.call(ctx, url.Values{
		"api":               {"SYNO.API.Auth"},
		"version":           {"6"},
		"method":            {"login"},
		"account":           {c.user},
		"passwd":            {c.pass},
		"session":           {"FileStation"},
		"format":            {"sid"},
		"enable_syno_token": {"yes"},
	})
	if err != nil {
		return "", "", err
	}
	if !payload.Success {
		code := 0
		if payload.Error != nil {
			code = payload.Error.Code
		}
		return "", "", fmt.Errorf("synology login failed: %d", code)
	}
	var data struct {
		SID   string `json:"sid"`
		Token string `json:"synotoken"`
	}
	if err := json.Unmarshal(payload.Data, &data); err != nil {
		return "", "", err
	}
	if data.SID == "" || data.Token == "" {
		return "", "", fmt.Errorf("synology login returned no session")
	}
	c.sid = data.SID
	c.token = data.Token
	return c.sid, c.token, nil
}

func (c *Client) clearSession() {
	c.mu.Lock()
	c.sid = ""
	c.token = ""
	c.mu.Unlock()
}

type apiPayload struct {
	Success bool `json:"success"`
	Error   *struct {
		Code int `json:"code"`
	} `json:"error"`
	Data json.RawMessage `json:"data"`
}

func (c *Client) call(ctx context.Context, query url.Values) (apiPayload, error) {
	endpoint := c.base + "/webapi/entry.cgi?" + query.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return apiPayload{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return apiPayload{}, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return apiPayload{}, err
	}
	var payload apiPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return apiPayload{}, fmt.Errorf("synology response: %w", err)
	}
	return payload, nil
}

func (c *Client) publicURL(raw string) string {
	got, err := url.Parse(raw)
	base, baseErr := url.Parse(c.base)
	if err != nil || baseErr != nil || got.Host == "" || base.Host == "" {
		return raw
	}
	got.Scheme = base.Scheme
	got.Host = base.Host
	return got.String()
}
