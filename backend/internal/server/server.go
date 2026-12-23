package server

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"backend/internal/config"
	"backend/internal/doorbell"
	"backend/internal/faces"
	"backend/internal/immich"
	"backend/internal/synology"
)

type handler struct {
	photoCount  int
	frontendDir string
	client      *immich.Client
	faces       faces.Searcher
	doorbell    *doorbell.Queue
	shares      *synology.Client
	spec        []byte

	mu   sync.RWMutex
	urls []string
}

func New(cfg config.Config, client *immich.Client, spec []byte, searcher faces.Searcher, door *doorbell.Queue) http.Handler {
	h := &handler{
		photoCount:  cfg.PhotoCount,
		frontendDir: cfg.FrontendDir,
		client:      client,
		faces:       searcher,
		doorbell:    door,
		spec:        spec,
		urls:        []string{},
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /photos", h.listPhotos)
	mux.HandleFunc("GET /refresh", h.refreshPhotos)
	if cfg.SynologyEnabled() {
		mounts := []synology.Mount{{Path: cfg.SynologyMount, Share: cfg.SynologyShare}}
		if cfg.SynologyLibraryMount != "" && cfg.SynologyLibraryShare != "" {
			mounts = append(mounts, synology.Mount{Path: cfg.SynologyLibraryMount, Share: cfg.SynologyLibraryShare})
		}
		h.shares = synology.New(cfg.SynologyURL, cfg.SynologyUser, cfg.SynologyPassword, mounts)
	}
	mux.HandleFunc("GET /api/assets/{id}/share", h.shareAsset)
	mux.HandleFunc("GET /api/assets/{id}", h.assetMetadata)
	mux.HandleFunc("POST /faces/search", h.searchFaces)
	mux.HandleFunc("GET /doorbell/upcoming", h.upcoming)
	mux.HandleFunc("GET /doorbell/frames/{id}", h.doorbellFrame)
	mux.HandleFunc("GET /openapi.yaml", h.openAPI)
	mux.HandleFunc("GET /", h.frontend)
	return withCORS(mux)
}

func (h *handler) listPhotos(w http.ResponseWriter, _ *http.Request) {
	h.mu.RLock()
	urls := append([]string(nil), h.urls...)
	h.mu.RUnlock()
	if urls == nil {
		urls = []string{}
	}
	writeJSON(w, http.StatusOK, urls)
}

func (h *handler) refreshPhotos(w http.ResponseWriter, r *http.Request) {
	urls, err := h.client.SlideshowURLs(r.Context(), h.photoCount, time.Now())
	if err != nil {
		log.Printf("refresh failed: %s", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error()})
		return
	}
	h.mu.Lock()
	h.urls = urls
	h.mu.Unlock()
	w.WriteHeader(http.StatusNoContent)
}

func (h *handler) upcoming(w http.ResponseWriter, _ *http.Request) {
	if h.doorbell == nil {
		writeJSON(w, http.StatusOK, []string{})
		return
	}
	writeJSON(w, http.StatusOK, h.doorbell.TakePending())
}

func (h *handler) doorbellFrame(w http.ResponseWriter, r *http.Request) {
	if h.doorbell == nil {
		http.NotFound(w, r)
		return
	}
	frame, ok := h.doorbell.Frame(r.PathValue("id"))
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(frame)
}

func (h *handler) searchFaces(w http.ResponseWriter, r *http.Request) {
	if h.faces == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "face search database is not configured"})
		return
	}
	var body struct {
		Embedding []float64 `json:"embedding"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	if err := decoder.Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "embedding must be a JSON array of numbers"})
		return
	}
	embedding, err := faces.Normalize(body.Embedding)
	if err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": err.Error()})
		return
	}
	matches, err := h.faces.Search(r.Context(), embedding)
	if err != nil {
		log.Printf("face search failed: %s", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "face search failed"})
		return
	}
	if matches == nil {
		matches = []faces.Match{}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"found":   len(matches) > 0,
		"matches": matches,
	})
}

func (h *handler) shareAsset(w http.ResponseWriter, r *http.Request) {
	if h.shares == nil {
		writeJSON(w, http.StatusServiceUnavailable, map[string]string{"error": "synology sharing is not configured"})
		return
	}
	asset, err := h.client.Asset(r.Context(), r.PathValue("id"))
	if err != nil {
		status := http.StatusBadGateway
		if strings.Contains(err.Error(), "invalid asset id") {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	if asset.Status != http.StatusOK {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "immich asset lookup failed"})
		return
	}
	var body struct {
		OriginalPath string `json:"originalPath"`
	}
	if err := json.Unmarshal(asset.Body, &body); err != nil || body.OriginalPath == "" {
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "immich asset has no file path"})
		return
	}
	link, err := h.shares.Share(r.Context(), body.OriginalPath)
	if err != nil {
		log.Printf("synology share: %s", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": "could not create a synology link"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": link})
}

func (h *handler) assetMetadata(w http.ResponseWriter, r *http.Request) {
	asset, err := h.client.Asset(r.Context(), r.PathValue("id"))
	if err != nil {
		status := http.StatusBadGateway
		if strings.Contains(err.Error(), "invalid asset id") {
			status = http.StatusBadRequest
		}
		writeJSON(w, status, map[string]string{"error": err.Error()})
		return
	}
	w.Header().Set("Content-Type", asset.ContentType)
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(asset.Status)
	_, _ = w.Write(asset.Body)
}

func (h *handler) openAPI(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/yaml")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(h.spec)
}

func (h *handler) frontend(w http.ResponseWriter, r *http.Request) {
	if h.frontendDir == "" {
		http.Error(w, "frontend build not found", http.StatusNotFound)
		return
	}
	rel := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if rel == "" || rel == "." {
		http.ServeFile(w, r, filepath.Join(h.frontendDir, "index.html"))
		return
	}
	target := filepath.Join(h.frontendDir, filepath.FromSlash(rel))
	if !inside(h.frontendDir, target) {
		http.NotFound(w, r)
		return
	}
	info, err := os.Stat(target)
	if err == nil && !info.IsDir() {
		http.ServeFile(w, r, target)
		return
	}
	if strings.Contains(path.Base(rel), ".") {
		http.NotFound(w, r)
		return
	}
	index := filepath.Join(h.frontendDir, "index.html")
	if _, err := os.Stat(index); err != nil {
		http.Error(w, "frontend build not found", http.StatusNotFound)
		return
	}
	http.ServeFile(w, r, index)
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	encoder := json.NewEncoder(w)
	encoder.SetEscapeHTML(false)
	_ = encoder.Encode(value)
}

func withCORS(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func inside(root, target string) bool {
	root = filepath.Clean(root)
	target = filepath.Clean(target)
	rel, err := filepath.Rel(root, target)
	if err != nil {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
