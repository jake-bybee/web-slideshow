package synology

import "testing"

func TestSharePath(t *testing.T) {
	got, err := SharePath("/mnt/immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/IMG.jpg", "/mnt/immich/upload", "/photos/Immich")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/photos/Immich/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/IMG.jpg" {
		t.Fatal(got)
	}
	if _, err := SharePath("/other/IMG.jpg", "/mnt/immich/upload", "/photos/Immich"); err == nil {
		t.Fatal("expected a path outside the mount to fail")
	}
}
