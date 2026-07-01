// Package metrics provides a tiny fixed-size ring buffer for time-series
// sampling (device monitor / traffic history) shared by the drivers.
package metrics

import "sync"

// Ring is a concurrency-safe fixed-size float series (oldest → newest).
type Ring struct {
	mu   sync.Mutex
	buf  []float64
	size int
}

func NewRing(size int) *Ring {
	if size < 1 {
		size = 1
	}
	return &Ring{size: size, buf: make([]float64, 0, size)}
}

// Fill pre-seeds every slot with v (so charts aren't empty before first tick).
func (r *Ring) Fill(v float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = r.buf[:0]
	for i := 0; i < r.size; i++ {
		r.buf = append(r.buf, v)
	}
}

func (r *Ring) Push(v float64) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.buf) >= r.size {
		r.buf = r.buf[1:]
	}
	r.buf = append(r.buf, v)
}

func (r *Ring) Snapshot() []float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]float64, len(r.buf))
	copy(out, r.buf)
	return out
}

func (r *Ring) Last() float64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	if len(r.buf) == 0 {
		return 0
	}
	return r.buf[len(r.buf)-1]
}
