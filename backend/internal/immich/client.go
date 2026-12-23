package immich

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"
)

const maxBody = 8 << 20

var assetIDPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

type Client struct {
	baseURL string
	apiKey  string
	http    *http.Client
}

type AssetBody struct {
	Status      int
	ContentType string
	Body        []byte
}

type eq[T any] struct {
	Eq T `json:"eq"`
}

type idList struct {
	Any []string `json:"any"`
}

type randomFilter struct {
	Visibility eq[string]  `json:"visibility"`
	TrashedAt  eq[*string] `json:"trashedAt"`
	PersonIDs  *idList     `json:"personIds,omitempty"`
}

type searchAsset struct {
	ID               string  `json:"id"`
	Type             string  `json:"type"`
	LivePhotoVideoID *string `json:"livePhotoVideoId"`
}

type randomSearch struct {
	Size        int          `json:"size"`
	WithExif    bool         `json:"withExif"`
	WithPeople  bool         `json:"withPeople"`
	WithStacked bool         `json:"withStacked"`
	Filter      randomFilter `json:"filter"`
}

func New(baseURL, apiKey string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		apiKey:  apiKey,
		http:    &http.Client{Timeout: 30 * time.Second},
	}
}

func (c *Client) RandomImageURLs(ctx context.Context, size int) ([]string, error) {
	return c.randomAssetURLs(ctx, size, nil)
}

func (c *Client) PersonMediaURLs(ctx context.Context, personID string, size int) ([]string, error) {
	if size < 1 || personID == "" {
		return nil, nil
	}
	return c.randomAssetURLs(ctx, size, []string{personID})
}

func (c *Client) randomAssetURLs(ctx context.Context, size int, personIDs []string) ([]string, error) {
	filter := randomFilter{
		Visibility: eq[string]{Eq: "timeline"},
		TrashedAt:  eq[*string]{Eq: nil},
	}
	if len(personIDs) > 0 {
		filter.PersonIDs = &idList{Any: personIDs}
	}
	payload, err := json.Marshal(randomSearch{
		Size:        size,
		WithExif:    false,
		WithPeople:  false,
		WithStacked: false,
		Filter:      filter,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/search/random", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-api-key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("immich search random: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, fmt.Errorf("immich search random: %w", err)
	}
	if len(body) > maxBody {
		return nil, fmt.Errorf("immich search random: response too large")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("immich search random: status %d: %s", resp.StatusCode, truncate(body))
	}

	var assets []searchAsset
	if err := json.Unmarshal(body, &assets); err != nil {
		return nil, fmt.Errorf("immich search random: %w", err)
	}

	urls := make([]string, 0, len(assets))
	for _, asset := range assets {
		photoURL, err := c.assetURL(asset)
		if err != nil {
			continue
		}
		urls = append(urls, photoURL)
	}
	return urls, nil
}

func (c *Client) assetURL(asset searchAsset) (string, error) {
	switch asset.Type {
	case "VIDEO":
		return c.videoURL(asset.ID)
	case "AUDIO", "OTHER":
		return "", fmt.Errorf("unsupported asset type")
	default:
		if asset.LivePhotoVideoID != nil && assetIDPattern.MatchString(*asset.LivePhotoVideoID) {
			return c.videoURL(*asset.LivePhotoVideoID)
		}
		return c.ThumbnailURL(asset.ID)
	}
}

func (c *Client) ThumbnailURL(assetID string) (string, error) {
	query := url.Values{}
	query.Set("size", "preview")
	return c.assetLink(assetID, "/thumbnail", query)
}

func (c *Client) videoURL(assetID string) (string, error) {
	return c.assetLink(assetID, "/video/playback", nil)
}

func (c *Client) assetLink(assetID, suffix string, query url.Values) (string, error) {
	if !assetIDPattern.MatchString(assetID) {
		return "", fmt.Errorf("invalid asset id")
	}
	u, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}
	u.Path = strings.TrimRight(u.Path, "/") + "/assets/" + assetID + suffix
	if query == nil {
		query = url.Values{}
	}
	query.Set("apiKey", c.apiKey)
	u.RawQuery = query.Encode()
	return u.String(), nil
}

func (c *Client) Asset(ctx context.Context, assetID string) (AssetBody, error) {
	if !assetIDPattern.MatchString(assetID) {
		return AssetBody{}, fmt.Errorf("invalid asset id")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/assets/"+assetID, nil)
	if err != nil {
		return AssetBody{}, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("x-api-key", c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return AssetBody{}, fmt.Errorf("immich asset: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return AssetBody{}, fmt.Errorf("immich asset: %w", err)
	}
	if len(body) > maxBody {
		return AssetBody{}, fmt.Errorf("immich asset: response too large")
	}
	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/json"
	}
	return AssetBody{Status: resp.StatusCode, ContentType: contentType, Body: body}, nil
}

func truncate(body []byte) string {
	text := strings.TrimSpace(string(body))
	if len(text) > 180 {
		return text[:180]
	}
	return text
}
