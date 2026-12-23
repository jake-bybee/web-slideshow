package unifi

import "testing"

func TestApproachingCamera(t *testing.T) {
	camera, ok := ApproachingCamera([]byte(`{"type":"add","item":{"type":"smartDetectZone","device":"cam1","smartDetectTypes":["person"]}}`))
	if !ok || camera != "cam1" {
		t.Fatalf("start: %q %v", camera, ok)
	}

	if _, ok := ApproachingCamera([]byte(`{"type":"add","item":{"type":"smartDetectZone","device":"cam1","end":5,"smartDetectTypes":["person"]}}`)); ok {
		t.Fatal("ended event should be ignored")
	}
	if _, ok := ApproachingCamera([]byte(`{"type":"add","item":{"type":"smartDetectZone","device":"cam1","smartDetectTypes":["vehicle"]}}`)); ok {
		t.Fatal("vehicle should be ignored")
	}
}
