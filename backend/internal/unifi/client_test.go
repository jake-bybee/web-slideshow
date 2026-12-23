package unifi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/coder/websocket"
)

func TestEventsUnauthorizedDoesNotPanic(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
	}))
	defer server.Close()

	host, port, ok := strings.Cut(strings.TrimPrefix(server.URL, "https://"), ":")
	if !ok {
		t.Fatal(server.URL)
	}
	client := New(host, port, "bad-key")
	conn, err := client.Events(context.Background())
	if conn != nil {
		conn.Close(websocket.StatusNormalClosure, "")
	}
	if err == nil || !strings.Contains(err.Error(), "401") {
		t.Fatal(err)
	}
}
