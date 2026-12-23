package doorbell

import (
	"strings"
	"testing"
)

func TestGuardKeepsCallerAlive(t *testing.T) {
	err := guard(func() error {
		panic("doorbell down")
	})
	if err == nil || err.Error() != "doorbell down" {
		t.Fatal(err)
	}
}

func TestQueueServesFrameOnce(t *testing.T) {
	queue := NewQueue("http://127.0.0.1:8080")
	frameURL := queue.Add([]byte{0xff, 0xd8}, []string{"http://photos/1"})
	pending := queue.TakePending()
	if len(pending) != 2 || pending[0] != frameURL || pending[1] != "http://photos/1" {
		t.Fatalf("pending: %#v", pending)
	}
	if again := queue.TakePending(); len(again) != 0 {
		t.Fatalf("second take: %#v", again)
	}
	id := frameURL[strings.LastIndex(frameURL, "/")+1:]
	frame, ok := queue.Frame(id)
	if !ok || frame[0] != 0xff {
		t.Fatal("missing frame")
	}
}
