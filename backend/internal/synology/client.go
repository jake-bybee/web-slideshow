package synology

import (
	"context"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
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

	link, err := c.create(ctx, stationPath, false)
	if err != nil {
		return "", err
	}
	c.mu.Lock()
	c.links[stationPath] = link
	c.mu.Unlock()
	return link, nil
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
		return "", fmt.Errorf("synology share failed: %d: %s", code, stationPath)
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
