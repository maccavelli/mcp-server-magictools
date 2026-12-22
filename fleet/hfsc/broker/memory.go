package broker

import (
	"sync"
	"time"
)

// noProgress is section 7's no-progress deadline; it also bounds a frame's
// wait for frame memory (row G21).
const noProgress = 30 * time.Second

// framePool is the broker-wide reservation for post-authentication frame
// bodies, Options.FrameMemory bytes (row G21). A nil pool reserves nothing.
type framePool struct {
	limit int64

	mu   sync.Mutex
	used int64
	wake chan struct{} // closed and replaced on every release
}

func newFramePool(limit int64) *framePool {
	if limit <= 0 {
		return nil
	}
	return &framePool{limit: limit, wake: make(chan struct{})}
}

// fits reports whether a frame of n bytes can ever be reserved.
func (p *framePool) fits(n int64) bool { return p == nil || n <= p.limit }

// acquire reserves n bytes, waiting for releases until done is closed or the
// no-progress deadline passes. waiting, when set, is called once before the
// first wait (a test seam).
func (p *framePool) acquire(n int64, done <-chan struct{}, waiting func()) bool {
	if p == nil {
		return true
	}
	var timer *time.Timer
	defer func() {
		if timer != nil {
			timer.Stop()
		}
	}()
	for {
		p.mu.Lock()
		if p.used+n <= p.limit {
			p.used += n
			p.mu.Unlock()
			return true
		}
		wake := p.wake
		p.mu.Unlock()
		if timer == nil {
			timer = time.NewTimer(noProgress)
			if waiting != nil {
				waiting()
			}
		}
		select {
		case <-wake:
		case <-done:
			return false
		case <-timer.C:
			return false
		}
	}
}

func (p *framePool) release(n int64) {
	if p == nil {
		return
	}
	p.mu.Lock()
	p.used -= n
	close(p.wake)
	p.wake = make(chan struct{})
	p.mu.Unlock()
}
