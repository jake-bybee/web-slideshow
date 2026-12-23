package server

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"backend/internal/config"
	"backend/internal/faces"
	"backend/internal/immich"
)

func TestPhotosRefreshMetadataAndStatic(t *testing.T) {
	const assetID = "11111111-1111-4111-8111-111111111111"
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/people":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"people":[],"hasNextPage":false,"total":0,"hidden":0}`))
		case "/api/search/random":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[{"id":"` + assetID + `"}]`))
		case "/api/assets/" + assetID:
			if r.Header.Get("x-api-key") != "secret" {
				t.Errorf("metadata request missing api key")
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"id":"` + assetID + `","fileCreatedAt":"2020-01-01T00:00:00.000Z","localDateTime":"2020-01-01T00:00:00.000Z","ownerId":"owner","owner":{"id":"owner","email":"a@b.c","name":"Ada"}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	defer upstream.Close()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("slideshow"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "assets", "app.js"), []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}

	api, err := config.NormalizeImmichAPI(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	app := New(config.Config{PhotoCount: 3, ImmichAPI: api, APIKey: "secret", FrontendDir: dir}, immich.New(api, "secret"), []byte("openapi: 3.0.3\n"), nil, nil)

	photos := httptest.NewRecorder()
	app.ServeHTTP(photos, httptest.NewRequest(http.MethodGet, "/photos", nil))
	if photos.Body.String() != "[]\n" {
		t.Fatalf("photos: %s", photos.Body.String())
	}

	refresh := httptest.NewRecorder()
	app.ServeHTTP(refresh, httptest.NewRequest(http.MethodGet, "/refresh", nil))
	if refresh.Code != http.StatusNoContent {
		t.Fatalf("refresh: %d %s", refresh.Code, refresh.Body.String())
	}

	photos = httptest.NewRecorder()
	app.ServeHTTP(photos, httptest.NewRequest(http.MethodGet, "/photos", nil))
	var urls []string
	if err := json.Unmarshal(photos.Body.Bytes(), &urls); err != nil {
		t.Fatal(err)
	}
	if len(urls) != 1 || !strings.Contains(urls[0], "/api/assets/"+assetID+"/thumbnail") || !strings.Contains(urls[0], "apiKey=secret") {
		t.Fatalf("urls: %#v", urls)
	}

	meta := httptest.NewRecorder()
	app.ServeHTTP(meta, httptest.NewRequest(http.MethodGet, "/api/assets/"+assetID, nil))
	if meta.Code != http.StatusOK || !strings.Contains(meta.Body.String(), `"name":"Ada"`) {
		t.Fatalf("metadata: %d %s", meta.Code, meta.Body.String())
	}

	bad := httptest.NewRecorder()
	app.ServeHTTP(bad, httptest.NewRequest(http.MethodGet, "/api/assets/nope", nil))
	if bad.Code != http.StatusBadRequest {
		t.Fatalf("bad id: %d", bad.Code)
	}

	page := httptest.NewRecorder()
	app.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/", nil))
	if page.Body.String() != "slideshow" {
		t.Fatalf("index: %s", page.Body.String())
	}
	script := httptest.NewRecorder()
	app.ServeHTTP(script, httptest.NewRequest(http.MethodGet, "/assets/app.js", nil))
	if script.Body.String() != "ok" {
		t.Fatalf("script: %s", script.Body.String())
	}
	missing := httptest.NewRecorder()
	app.ServeHTTP(missing, httptest.NewRequest(http.MethodGet, "/favicon.svg", nil))
	if missing.Code != http.StatusNotFound {
		t.Fatalf("missing file: %d", missing.Code)
	}
}

type fakeFaces struct {
	matches []faces.Match
}

func (f fakeFaces) Search(context.Context, []float32) ([]faces.Match, error) {
	return f.matches, nil
}

func TestSearchFaces(t *testing.T) {
	birthDate := "1984-12-23"
	app := New(config.Config{}, nil, nil, fakeFaces{matches: []faces.Match{{
		PersonID:  "22222222-2222-4222-8222-222222222222",
		Name:      "Ada",
		BirthDate: &birthDate,
		Distance:  0.2,
	}}}, nil)

	body := bytes.NewBufferString(`{"embedding":[`)
	for i := 0; i < faces.EmbeddingSize; i++ {
		if i > 0 {
			body.WriteByte(',')
		}
		body.WriteByte('1')
	}
	body.WriteString(`]}`)
	response := httptest.NewRecorder()
	app.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/faces/search", body))
	if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), `"found":true`) || !strings.Contains(response.Body.String(), `"name":"Ada"`) {
		t.Fatalf("search: %d %s", response.Code, response.Body.String())
	}

	short := httptest.NewRecorder()
	app.ServeHTTP(short, httptest.NewRequest(http.MethodPost, "/faces/search", strings.NewReader(`{"embedding":[1]}`)))
	if short.Code != http.StatusBadRequest {
		t.Fatalf("short embedding: %d %s", short.Code, short.Body.String())
	}
}
