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
	container, err := SharePath("/data/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/ab/cd/IMG.jpg", "/mnt/immich/upload", "/photos/Immich")
	if err != nil {
		t.Fatal(err)
	}
	if container != "/photos/Immich/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/ab/cd/IMG.jpg" {
		t.Fatal(container)
	}
	nested, err := SharePath("/usr/src/app/upload/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/ab/cd/IMG.jpg", "/mnt/immich/upload", "/photos/Immich")
	if err != nil {
		t.Fatal(err)
	}
	if nested != "/photos/Immich/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/ab/cd/IMG.jpg" {
		t.Fatal(nested)
	}
	if _, err := SharePath("/other/IMG.jpg", "/mnt/immich/upload", "/photos/Immich"); err == nil {
		t.Fatal("expected a path outside the mount to fail")
	}
}
