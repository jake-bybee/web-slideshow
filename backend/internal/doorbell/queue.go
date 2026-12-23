package doorbell

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"sync"
)

type Queue struct {
	base    string
	mu      sync.Mutex
	frames  map[string][]byte
	order   []string
	pending []string
}

func NewQueue(publicBase string) *Queue {
	return &Queue{
		base:   strings.TrimRight(publicBase, "/"),
		frames: map[string][]byte{},
	}
}

func (q *Queue) Add(jpeg []byte, follow []string) string {
	id := newID() + ".jpg"
	q.mu.Lock()
	defer q.mu.Unlock()
	q.frames[id] = append([]byte(nil), jpeg...)
	q.order = append(q.order, id)
	for len(q.order) > 30 {
		delete(q.frames, q.order[0])
		q.order = q.order[1:]
	}
	frameURL := q.base + "/doorbell/frames/" + id
	q.pending = append(q.pending, frameURL)
	q.pending = append(q.pending, follow...)
	return frameURL
}

func (q *Queue) TakePending() []string {
	q.mu.Lock()
	defer q.mu.Unlock()
	if len(q.pending) == 0 {
		return []string{}
	}
	out := append([]string(nil), q.pending...)
	q.pending = nil
	return out
}

func (q *Queue) Frame(id string) ([]byte, bool) {
	q.mu.Lock()
	defer q.mu.Unlock()
	frame, ok := q.frames[id]
	if !ok {
		return nil, false
	}
	return append([]byte(nil), frame...), true
}

func newID() string {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return "doorbell"
	}
	return hex.EncodeToString(raw[:])
}
