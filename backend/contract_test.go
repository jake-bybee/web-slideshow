package main

import (
	"strings"
	"testing"
)

func TestOpenAPICoversFrontendRoutes(t *testing.T) {
	spec := string(openAPISpec)
	for _, path := range []string{
		"/photos:",
		"/refresh:",
		"/api/assets/{id}:",
		"/api/assets/{id}/share:",
		"/faces/search:",
		"/doorbell/upcoming:",
		"/doorbell/frames/{id}:",
		"apiKey",
		"MediaAssetLocationMetadata",
	} {
		if !strings.Contains(spec, path) {
			t.Fatalf("openapi.yaml missing %s", path)
		}
	}
}
