package immich

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"strings"
	"time"
)

type DetectedFace struct {
	X1        float64
	Y1        float64
	X2        float64
	Y2        float64
	Score     float64
	Embedding []float64
}

func (c *Client) DetectFaces(ctx context.Context, mlURL string, jpeg []byte) ([]DetectedFace, error) {
	body, contentType, err := detectionForm(jpeg)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, strings.TrimRight(mlURL, "/")+"/predict", body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", contentType)
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("immich face detector: %w", err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(io.LimitReader(resp.Body, maxBody+1))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("immich face detector: status %d: %s", resp.StatusCode, truncate(payload))
	}

	var parsed struct {
		Faces []struct {
			BoundingBox struct {
				X1 float64 `json:"x1"`
				Y1 float64 `json:"y1"`
				X2 float64 `json:"x2"`
				Y2 float64 `json:"y2"`
			} `json:"boundingBox"`
			Score     float64         `json:"score"`
			Embedding json.RawMessage `json:"embedding"`
		} `json:"facial-recognition"`
	}
	if err := json.Unmarshal(payload, &parsed); err != nil {
		return nil, fmt.Errorf("immich face detector: %w", err)
	}
	faces := make([]DetectedFace, 0, len(parsed.Faces))
	for _, face := range parsed.Faces {
		embedding, err := parseEmbedding(face.Embedding)
		if err != nil {
			continue
		}
		faces = append(faces, DetectedFace{
			X1: face.BoundingBox.X1, Y1: face.BoundingBox.Y1,
			X2: face.BoundingBox.X2, Y2: face.BoundingBox.Y2,
			Score: face.Score, Embedding: embedding,
		})
	}
	return faces, nil
}

func detectionForm(jpeg []byte) (*bytes.Buffer, string, error) {
	entries, err := json.Marshal(map[string]any{
		"facial-recognition": map[string]any{
			"detection":   map[string]any{"modelName": "buffalo_l", "options": map[string]any{"minScore": 0.7}},
			"recognition": map[string]any{"modelName": "buffalo_l"},
		},
	})
	if err != nil {
		return nil, "", err
	}
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("entries", string(entries)); err != nil {
		return nil, "", err
	}
	part, err := writer.CreateFormFile("image", "frame.jpg")
	if err != nil {
		return nil, "", err
	}
	if _, err := part.Write(jpeg); err != nil {
		return nil, "", err
	}
	if err := writer.Close(); err != nil {
		return nil, "", err
	}
	return &body, writer.FormDataContentType(), nil
}

func parseEmbedding(raw json.RawMessage) ([]float64, error) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 {
		return nil, fmt.Errorf("missing embedding")
	}
	if raw[0] == '"' {
		var encoded string
		if err := json.Unmarshal(raw, &encoded); err != nil {
			return nil, err
		}
		raw = []byte(encoded)
	}
	var values []float64
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, err
	}
	return values, nil
}
