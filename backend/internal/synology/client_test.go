package synology

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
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
		if got := r.URL.Query().Get("path"); got != `["/photos/Immich/library/IMG.jpg"]` {
			t.Errorf("path %q", got)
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

func TestShareReportsMissingFile(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("method") {
		case "login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"sid":"sid","synotoken":"tok"}}`))
		case "list":
			_, _ = w.Write([]byte(`{"success":true,"data":{"files":[]}}`))
		case "start", "stop":
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
		default:
			got := r.URL.Query().Get("path")
			if got != `["/photos/Immich/a, b.jpg"]` && got != `["/photos/Immich/a, b.JPG"]` {
				t.Errorf("path %q", got)
			}
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
		}
	}))
	defer server.Close()

	client := New(server.URL, "user", "secret", []Mount{{Path: "/mnt/immich", Share: "/photos/Immich"}})
	_, err := client.Share(context.Background(), "/mnt/immich/a, b.jpg")
	if err == nil || !strings.Contains(err.Error(), "408") || !strings.Contains(err.Error(), "/photos/Immich/a, b.jpg") {
		t.Fatal(err)
	}
}

func TestShareFallsBackWithoutUploadDir(t *testing.T) {
	const file = "a2dc1798-ace5-443f-98b7-c96a1b7084d6.HEIC"
	original := "/mnt/immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/a2/dc/" + file
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("method") {
		case "login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"sid":"sid","synotoken":"tok"}}`))
		case "create":
			if strings.Contains(r.URL.Query().Get("path"), "/upload/") {
				_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"links":[{"url":"http://nas.local:5000/fbsharing/plain","error":0}]}}`))
		case "list":
			_, _ = w.Write([]byte(`{"success":true,"data":{"files":[]}}`))
		default:
			t.Errorf("unexpected method %s", r.URL.Query().Get("method"))
		}
	}))
	defer server.Close()

	client := New(server.URL, "user", "secret", []Mount{{Path: "/mnt/immich/upload", Share: "/photos/Immich"}})
	link, err := client.Share(context.Background(), original)
	if err != nil {
		t.Fatal(err)
	}
	if link != server.URL+"/fbsharing/plain" {
		t.Fatal(link)
	}
}

func TestShareUsesPhotoShareForContainerUpload(t *testing.T) {
	const user = "6f0c1c4a-1c2b-4d3e-8f90-123456789abc"
	const asset = "a2dc1798-ace5-443f-98b7-c96a1b7084d6"
	original := "/data/upload/" + user + "/79/26/" + asset + ".mov"
	found := "/photo/Immich/upload/" + user + "/79/26/" + asset + ".mov"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("method") {
		case "login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"sid":"sid","synotoken":"tok"}}`))
		case "create":
			if r.URL.Query().Get("path") == `["`+found+`"]` {
				_, _ = w.Write([]byte(`{"success":true,"data":{"links":[{"url":"http://nas.local:5000/fbsharing/mov","error":0}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
		default:
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
		}
	}))
	defer server.Close()

	client := New(server.URL, "user", "secret", []Mount{
		{Path: "/mnt/immich/upload", Share: "/photos/Immich"},
		{Path: "/mnt/synology/photo", Share: "/photo"},
	})
	link, err := client.Share(context.Background(), original)
	if err != nil {
		t.Fatal(err)
	}
	if link != server.URL+"/fbsharing/mov" {
		t.Fatal(link)
	}
}

func TestShareFindsFileBySearch(t *testing.T) {
	const file = "a2dc1798-ace5-443f-98b7-c96a1b7084d6"
	found := "/photo/Immich/library/2024/03/" + file + ".heic"
	original := "/mnt/immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/a2/dc/" + file + ".HEIC"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		api := r.URL.Query().Get("api")
		switch r.URL.Query().Get("method") {
		case "login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"sid":"sid","synotoken":"tok"}}`))
		case "start":
			_, _ = w.Write([]byte(`{"success":true,"data":{"taskid":"task-1"}}`))
		case "list":
			if api == "SYNO.FileStation.Search" {
				_, _ = w.Write([]byte(`{"success":true,"data":{"finished":true,"files":[{"name":"` + file + `.heic","path":"` + found + `","isdir":false}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"files":[]}}`))
		case "stop":
			_, _ = w.Write([]byte(`{"success":true}`))
		case "create":
			if r.URL.Query().Get("path") == `["`+found+`"]` {
				_, _ = w.Write([]byte(`{"success":true,"data":{"links":[{"url":"http://nas.local:5000/fbsharing/found","error":0}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
		default:
			t.Errorf("unexpected method %s", r.URL.Query().Get("method"))
		}
	}))
	defer server.Close()

	client := New(server.URL, "user", "secret", []Mount{
		{Path: "/mnt/immich/upload", Share: "/photos/Immich"},
		{Path: "/mnt/synology/photo", Share: "/photo"},
	})
	link, err := client.Share(context.Background(), original)
	if err != nil {
		t.Fatal(err)
	}
	if link != server.URL+"/fbsharing/found" {
		t.Fatal(link)
	}
}

func TestShareUsesExtensionOnDisk(t *testing.T) {
	const file = "a2dc1798-ace5-443f-98b7-c96a1b7084d6"
	original := "/mnt/immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/a2/dc/" + file + ".HEIC"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("method") {
		case "login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"sid":"sid","synotoken":"tok"}}`))
		case "create":
			if strings.Contains(r.URL.Query().Get("path"), file+".HEIC") {
				_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
				return
			}
			if !strings.Contains(r.URL.Query().Get("path"), file+".heic") {
				t.Errorf("path %s", r.URL.Query().Get("path"))
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"links":[{"url":"http://nas.local:5000/fbsharing/heic","error":0}]}}`))
		default:
			t.Errorf("unexpected method %s", r.URL.Query().Get("method"))
		}
	}))
	defer server.Close()

	client := New(server.URL, "user", "secret", []Mount{{Path: "/mnt/immich/upload", Share: "/photos/Immich"}})
	link, err := client.Share(context.Background(), original)
	if err != nil {
		t.Fatal(err)
	}
	if link != server.URL+"/fbsharing/heic" {
		t.Fatal(link)
	}
}

func TestShareUsesFileListedInFolder(t *testing.T) {
	const file = "a2dc1798-ace5-443f-98b7-c96a1b7084d6"
	folder := "/photos/Immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/a2/dc"
	original := "/mnt/immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/a2/dc/" + file + ".HEIC"
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Query().Get("method") {
		case "login":
			_, _ = w.Write([]byte(`{"success":true,"data":{"sid":"sid","synotoken":"tok"}}`))
		case "list":
			if r.URL.Query().Get("folder_path") != folder {
				t.Errorf("folder %s", r.URL.Query().Get("folder_path"))
			}
			_, _ = w.Write([]byte(`{"success":true,"data":{"files":[{"name":"` + file + `.jpeg","path":"` + folder + "/" + file + `.jpeg","isdir":false}]}}`))
		case "create":
			if strings.HasSuffix(strings.Trim(r.URL.Query().Get("path"), `"]`), file+".jpeg") {
				_, _ = w.Write([]byte(`{"success":true,"data":{"links":[{"url":"http://nas.local:5000/fbsharing/jpeg","error":0}]}}`))
				return
			}
			_, _ = w.Write([]byte(`{"success":false,"error":{"code":408}}`))
		default:
			t.Errorf("unexpected method %s", r.URL.Query().Get("method"))
		}
	}))
	defer server.Close()

	client := New(server.URL, "user", "secret", []Mount{{Path: "/mnt/immich/upload", Share: "/photos/Immich"}})
	link, err := client.Share(context.Background(), original)
	if err != nil {
		t.Fatal(err)
	}
	if link != server.URL+"/fbsharing/jpeg" {
		t.Fatal(link)
	}
}
