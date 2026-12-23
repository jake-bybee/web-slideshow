package synology

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestShareCreatesPublicLink(t *testing.T) {
	var server *httptest.Server
	server = httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Query().Get("method") == "login" {
			_, _ = w.Write([]byte(`{"success":true,"data":{"sid":"sid","synotoken":"tok"}}`))
			return
		}
		expired := r.URL.Query().Get("date_expired")
		want := `"` + time.Now().AddDate(0, 0, 7).Format("2006-01-02") + `"`
		if expired != want {
			t.Errorf("date_expired %q, want %q", expired, want)
		}
		_, _ = w.Write([]byte(`{"success":true,"data":{"links":[{"url":"http://nas.local:5000/fbsharing/abc","error":0}]}}`))
	}))
	defer server.Close()

	client := New(server.URL, "user", "secret", []Mount{{Path: "/mnt/immich", Share: "/photos/Immich"}})
	link, err := client.Share(context.Background(), "/mnt/immich/library/IMG.jpg")
	if err != nil {
		t.Fatal(err)
	}
	if link != server.URL+"/fbsharing/abc" {
		t.Fatal(link)
	}
}
