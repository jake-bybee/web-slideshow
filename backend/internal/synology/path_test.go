package synology

import "testing"

func TestSharePath(t *testing.T) {
	got, err := SharePath("/mnt/immich/library/admin/IMG.jpg", "/mnt/immich", "/photos/Immich")
	if err != nil {
		t.Fatal(err)
	}
	if got != "/photos/Immich/library/admin/IMG.jpg" {
		t.Fatal(got)
	}
	if _, err := SharePath("/other/IMG.jpg", "/mnt/immich", "/photos/Immich"); err == nil {
		t.Fatal("expected a path outside the mount to fail")
	}
}
