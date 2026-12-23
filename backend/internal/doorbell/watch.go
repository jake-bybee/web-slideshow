package doorbell

import (
	"context"
	"fmt"
	"log"
	"time"

	"backend/internal/annotate"
	"backend/internal/config"
	"backend/internal/faces"
	"backend/internal/immich"
	"backend/internal/unifi"

	"github.com/coder/websocket"
)

func Watch(ctx context.Context, cfg config.Config, photos *immich.Client, matcher faces.Searcher, queue *Queue) {
	if cfg.DoorbellHost == "" {
		return
	}
	if cfg.DoorbellAPIKey == "" {
		log.Printf("doorbell stream disabled: set UNIFI_API_KEY")
		return
	}
	camera := unifi.New(cfg.DoorbellHost, cfg.DoorbellPort, cfg.DoorbellAPIKey)
	for {
		if ctx.Err() != nil {
			return
		}
		err := guard(func() error {
			return listen(ctx, cfg, camera, photos, matcher, queue)
		})
		if ctx.Err() != nil {
			return
		}
		log.Printf("doorbell stream unavailable: %s", err)
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Second):
		}
	}
}

func guard(fn func() error) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("%v", recovered)
		}
	}()
	return fn()
}

func listen(ctx context.Context, cfg config.Config, camera *unifi.Client, photos *immich.Client, matcher faces.Searcher, queue *Queue) error {
	conn, err := camera.Events(ctx)
	if err != nil {
		return err
	}
	defer conn.Close(websocket.StatusNormalClosure, "")
	log.Printf("doorbell event stream connected at %s", cfg.DoorbellHost)

	seen := map[string]time.Time{}
	for {
		_, payload, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		cameraID, ok := unifi.ApproachingCamera(payload)
		if !ok || time.Since(seen[cameraID]) < 20*time.Second {
			continue
		}
		seen[cameraID] = time.Now()
		go handleApproach(ctx, cfg, camera, photos, matcher, queue, cameraID)
	}
}

func handleApproach(ctx context.Context, cfg config.Config, camera *unifi.Client, photos *immich.Client, matcher faces.Searcher, queue *Queue, cameraID string) {
	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("doorbell event failed: %v", recovered)
		}
	}()
	ctx, cancel := context.WithTimeout(ctx, 45*time.Second)
	defer cancel()

	var bestJPEG []byte
	var bestFace immich.DetectedFace
	found := false
	for i := 0; i < 2; i++ {
		if i > 0 {
			select {
			case <-ctx.Done():
				return
			case <-time.After(400 * time.Millisecond):
			}
		}
		frame, err := camera.Snapshot(ctx, cameraID)
		if err != nil {
			log.Printf("doorbell snapshot: %s", err)
			continue
		}
		detected, err := photos.DetectFaces(ctx, cfg.MLURL, frame)
		if err != nil {
			log.Printf("doorbell face detector: %s", err)
			continue
		}
		for _, face := range detected {
			if !found || face.Score > bestFace.Score {
				bestJPEG = frame
				bestFace = face
				found = true
			}
		}
	}
	if !found {
		log.Printf("doorbell person event had no face; snapshot discarded")
		return
	}

	name := ""
	var follow []string
	if matcher != nil {
		embedding, err := faces.Normalize(bestFace.Embedding)
		if err == nil {
			matches, err := matcher.Search(ctx, embedding)
			if err != nil {
				log.Printf("doorbell face match: %s", err)
			} else if len(matches) > 0 {
				name = matches[0].Name
				follow, err = photos.PersonMediaURLs(ctx, matches[0].PersonID, cfg.PersonPhotos)
				if err != nil {
					log.Printf("doorbell person photos: %s", err)
					follow = nil
				}
			}
		}
	}

	marked, err := annotate.Frame(bestJPEG, annotate.Box{
		X1: bestFace.X1, Y1: bestFace.Y1, X2: bestFace.X2, Y2: bestFace.Y2,
	}, name)
	if err != nil {
		log.Printf("doorbell annotate: %s", err)
		return
	}
	frameURL := queue.Add(marked, follow)
	if name == "" {
		log.Printf("doorbell face queued at %s", frameURL)
		return
	}
	log.Printf("doorbell face %s queued at %s with %d photos", name, frameURL, len(follow))
}
