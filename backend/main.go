package main

import (
	"context"
	_ "embed"
	"log"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"backend/internal/config"
	"backend/internal/doorbell"
	"backend/internal/faces"
	"backend/internal/immich"
	"backend/internal/server"
)

//go:embed openapi.yaml
var openAPISpec []byte

func main() {
	config.LoadDotEnv()
	cfg, err := config.FromEnv()
	if err != nil {
		log.Fatal(err)
	}
	if cfg.FrontendDir == "" {
		log.Printf("frontend build not found; API only. Set FRONTEND_DIR or build app/dist")
	} else if _, err := os.Stat(cfg.FrontendDir); err != nil {
		log.Printf("frontend dir %s is not readable; API only", cfg.FrontendDir)
		cfg.FrontendDir = ""
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	faceStore, err := faces.Connect(ctx, cfg.DatabaseURL(), cfg.FaceMaxDistance, cfg.FaceMaxResults)
	cancel()
	if err != nil {
		log.Fatalf("immich database %s/%s: %s", cfg.DBHost, cfg.DBName, redactSecret(err.Error(), cfg.DBPassword))
	}
	defer faceStore.Close()

	listener, err := net.Listen("tcp", cfg.Addr())
	if err != nil {
		log.Fatal(err)
	}
	door := doorbell.NewQueue(cfg.PublicBaseURL)
	go runDoorbell(cfg, immich.New(cfg.ImmichAPI, cfg.APIKey), faceStore, door)

	log.Printf("listening on http://%s", cfg.Addr())
	log.Printf("immich %s, photos %d, frontend %s, face db %s/%s, doorbell %s", config.PublicImmichAPI(cfg.ImmichAPI), cfg.PhotoCount, cfg.FrontendDir, cfg.DBHost, cfg.DBName, cfg.DoorbellHost)
	err = http.Serve(listener, server.New(cfg, immich.New(cfg.ImmichAPI, cfg.APIKey), openAPISpec, faceStore, door))
	if err != nil {
		log.Fatal(err)
	}
}

func runDoorbell(cfg config.Config, photos *immich.Client, faceStore faces.Searcher, door *doorbell.Queue) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("doorbell stopped: %v", recovered)
		}
	}()
	doorbell.Watch(context.Background(), cfg, photos, faceStore, door)
}

func redactSecret(message, secret string) string {
	if secret == "" {
		return message
	}
	message = strings.ReplaceAll(message, secret, "*****")
	return strings.ReplaceAll(message, url.QueryEscape(secret), "*****")
}
