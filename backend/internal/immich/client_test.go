package immich

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

func TestRandomImageURLs(t *testing.T) {
	const assetID = "11111111-1111-4111-8111-111111111111"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/search/random" || r.Method != http.MethodPost {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
		}
		if r.Header.Get("x-api-key") != "secret key" {
			t.Errorf("missing api key header")
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Fatal(err)
		}
		if _, ok := body["type"]; ok {
			t.Fatal("flat type field is deprecated")
		}
		filter := body["filter"].(map[string]any)
		if _, ok := filter["type"]; ok {
			t.Fatal("asset type should not be filtered")
		}
		if filter["visibility"].(map[string]any)["eq"] != "timeline" {
			t.Fatalf("filter: %#v", filter)
		}
		if filter["trashedAt"].(map[string]any)["eq"] != nil {
			t.Fatalf("filter: %#v", filter)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]map[string]string{
			{"id": assetID, "type": "IMAGE"},
			{"id": "nope", "type": "IMAGE"},
		})
	}))
	defer server.Close()

	client := New(server.URL+"/api", "secret key")
	urls, err := client.RandomImageURLs(context.Background(), 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 1 {
		t.Fatalf("urls: %#v", urls)
	}
	parsed, err := url.Parse(urls[0])
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Path != "/api/assets/"+assetID+"/thumbnail" {
		t.Fatal(parsed.Path)
	}
	if parsed.Query().Get("size") != "preview" || parsed.Query().Get("apiKey") != "secret key" {
		t.Fatal(parsed.RawQuery)
	}
}

func TestAssetURLIncludesVideoAndLivePhoto(t *testing.T) {
	const (
		stillID = "11111111-1111-4111-8111-111111111111"
		liveID  = "22222222-2222-4222-8222-222222222222"
		videoID = "33333333-3333-4333-8333-333333333333"
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[
			{"id":"` + stillID + `","type":"IMAGE"},
			{"id":"` + stillID + `","type":"IMAGE","livePhotoVideoId":"` + liveID + `"},
			{"id":"` + videoID + `","type":"VIDEO"},
			{"id":"` + stillID + `","type":"AUDIO"}
		]`))
	}))
	defer server.Close()

	urls, err := New(server.URL+"/api", "secret").RandomImageURLs(context.Background(), 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(urls) != 3 {
		t.Fatalf("urls: %#v", urls)
	}
	if !strings.Contains(urls[0], "/assets/"+stillID+"/thumbnail") {
		t.Fatal(urls[0])
	}
	if !strings.Contains(urls[1], "/assets/"+liveID+"/video/playback") {
		t.Fatal(urls[1])
	}
	if !strings.Contains(urls[2], "/assets/"+videoID+"/video/playback") {
		t.Fatal(urls[2])
	}
}
