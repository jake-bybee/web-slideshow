package unifi

import (
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/coder/websocket"
)

type Client struct {
	host     string
	port     string
	apiKey   string
	http     *http.Client
	snapshot *http.Client
}

func New(host, port, apiKey string) *Client {
	transport := &http.Transport{
		TLSClientConfig:       &tls.Config{InsecureSkipVerify: true},
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: 15 * time.Second,
		IdleConnTimeout:       10 * time.Second,
		// A non-nil map disables HTTP/2. A rejected UniFi handshake must not
		// reach the HTTP/2 client, which can panic outside this process's recover.
		TLSNextProto: map[string]func(string, *tls.Conn) http.RoundTripper{},
	}
	return &Client{
		host:   host,
		port:   port,
		apiKey: apiKey,
		http:   &http.Client{Transport: transport},
		snapshot: &http.Client{
			Timeout:   10 * time.Second,
			Transport: transport,
		},
	}
}

func (c *Client) Events(ctx context.Context) (*websocket.Conn, error) {
	endpoint := url.URL{Scheme: "wss", Host: c.host + ":" + c.port, Path: "/proxy/protect/integration/v1/subscribe/events"}
	dialCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	conn, _, err := websocket.Dial(dialCtx, endpoint.String(), &websocket.DialOptions{
		HTTPClient: c.http,
		HTTPHeader: c.headers(),
	})
	if err != nil {
		return nil, err
	}
	conn.SetReadLimit(1 << 20)
	return conn, nil
}

func (c *Client) Snapshot(ctx context.Context, cameraID string) ([]byte, error) {
	endpoint := url.URL{
		Scheme:   "https",
		Host:     c.host + ":" + c.port,
		Path:     "/proxy/protect/integration/v1/cameras/" + url.PathEscape(cameraID) + "/snapshot",
		RawQuery: "highQuality=true",
	}
	body, err := c.getJPEG(ctx, endpoint.String())
	if err == nil {
		return body, nil
	}
	fallback := url.URL{Scheme: "https", Host: c.host + ":" + c.port, Path: "/snap.jpeg"}
	return c.getJPEG(ctx, fallback.String())
}

func (c *Client) headers() http.Header {
	header := make(http.Header)
	if c.apiKey != "" {
		header.Set("X-API-Key", c.apiKey)
	}
	return header
}

func (c *Client) getJPEG(ctx context.Context, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "image/jpeg")
	for key, values := range c.headers() {
		req.Header[key] = values
	}
	resp, err := c.snapshot.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 12<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK || len(body) < 3 || body[0] != 0xff || body[1] != 0xd8 {
		return nil, fmt.Errorf("snapshot %s: status %d", rawURL, resp.StatusCode)
	}
	return body, nil
}
