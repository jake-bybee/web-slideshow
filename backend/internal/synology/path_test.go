package synology

import "testing"

func TestSharePath(t *testing.T) {
	mounts := []Mount{
		{Path: "/mnt/immich/upload", Share: "/photos/Immich"},
		{Path: "/mnt/synology/photo", Share: "/photo"},
	}
	got, err := SharePath("/mnt/immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/IMG.jpg", mounts)
	if err != nil {
		t.Fatal(err)
	}
	if got != "/photos/Immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/IMG.jpg" {
		t.Fatal(got)
	}
	container, err := SharePath("/data/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/ab/cd/IMG.jpg", mounts)
	if err != nil {
		t.Fatal(err)
	}
	if container != "/photos/Immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/ab/cd/IMG.jpg" {
		t.Fatal(container)
	}
	external, err := SharePath("/mnt/synology/photo/Olson Family/Photographs & Memories/from_chuck/Chuck's Olson Lightroom Catalogue/Olson Catalogue 17.2.16 Smart Previews.lrdata/2/20D3/20D31798-ACE5-443F-98B7-C96A1B7084D6.dng", mounts)
	if err != nil {
		t.Fatal(err)
	}
	if external != "/photo/Olson Family/Photographs & Memories/from_chuck/Chuck's Olson Lightroom Catalogue/Olson Catalogue 17.2.16 Smart Previews.lrdata/2/20D3/20D31798-ACE5-443F-98B7-C96A1B7084D6.dng" {
		t.Fatal(external)
	}
	if _, err := SharePath("/other/IMG.jpg", mounts); err == nil {
		t.Fatal("expected a path outside the mounts to fail")
	}
	withUpload := "/photos/Immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/a2/dc/file.HEIC"
	without := "/photos/Immich/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/a2/dc/file.HEIC"
	if uploadAlternate(withUpload) != without {
		t.Fatal(uploadAlternate(withUpload))
	}
	if uploadAlternate(without) != withUpload {
		t.Fatal(uploadAlternate(without))
	}
	if uploadAlternate("/photo/Olson Family/IMG.jpg") != "" {
		t.Fatal("library paths have no upload alternate")
	}
	mov := "/data/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/79/26/a2dc1798-ace5-443f-98b7-c96a1b7084d6.mov"
	got, err = SharePath(mov, mounts)
	if err != nil {
		t.Fatal(err)
	}
	want := "/photos/Immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/79/26/a2dc1798-ace5-443f-98b7-c96a1b7084d6.mov"
	if got != want {
		t.Fatal(got)
	}
	copies := librarySharePaths(want, mounts)
	if len(copies) != 1 || copies[0] != "/photo/Immich/upload/6f0c1c4a-1c2b-4d3e-8f90-123456789abc/79/26/a2dc1798-ace5-443f-98b7-c96a1b7084d6.mov" {
		t.Fatal(copies)
	}
}
