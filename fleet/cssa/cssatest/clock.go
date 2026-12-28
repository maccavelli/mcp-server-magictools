// Package cssatest is CSSA's test kit (0046-MADR section 2): a fake clock for
// Options.Clock; a fake collector a producer's exporter dials, with faults on
// request; fault peers, producer sessions a test drives by hand against a
// real collector; and the record and replay harness that checks
// Confirmation's invariants over a run's records (Capture, Save, Load,
// Check).
//
// Nothing here is for production: a host imports it from its tests only.
package cssatest

import (
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// Clock is a fake cssa.Clock: time moves, and timers fire, only on Advance,
// so no wall clock decides a test (0038 C7). Armed receives one value each
// time a timer is armed (NewTimer or Reset), so a test can wait for the
// engine's sampler to finish a pass before it reads.
type Clock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*timer
	armed  chan struct{}
}

// NewClock returns a fake clock at start.
func NewClock(start time.Time) *Clock {
	return &Clock{now: start, armed: make(chan struct{}, 1024)}
}

// Now returns the fake time.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

// NewTimer returns a timer that fires once the clock is advanced by d.
func (c *Clock) NewTimer(d time.Duration) cssa.Timer {
	c.mu.Lock()
	t := &timer{c: c, ch: make(chan time.Time, 1), at: c.now.Add(d), active: true}
	c.timers = append(c.timers, t)
	c.mu.Unlock()
	c.signalArmed()
	return t
}

// Advance moves the clock by d and fires every timer then due.
func (c *Clock) Advance(d time.Duration) {
	c.mu.Lock()
	c.now = c.now.Add(d)
	now := c.now
	var due []*timer
	for _, t := range c.timers {
		if t.active && !t.at.After(now) {
			t.active = false
			due = append(due, t)
		}
	}
	c.mu.Unlock()
	for _, t := range due {
		select {
		case t.ch <- now:
		default:
		}
	}
}

// StepWall moves the clock's time by d, either way, without firing a timer
// or changing any timer's remaining duration: a real timer runs on the
// monotonic clock, which a wall-clock step does not move (0047 row V14).
func (c *Clock) StepWall(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
	for _, t := range c.timers {
		if t.active {
			t.at = t.at.Add(d)
		}
	}
}

// Armed receives one value each time a timer is armed. Values beyond its
// buffer are dropped, never blocking the engine.
func (c *Clock) Armed() <-chan struct{} { return c.armed }

func (c *Clock) signalArmed() {
	select {
	case c.armed <- struct{}{}:
	default:
	}
}

type timer struct {
	c      *Clock
	ch     chan time.Time
	at     time.Time
	active bool
}

func (t *timer) C() <-chan time.Time { return t.ch }

func (t *timer) Stop() bool {
	t.c.mu.Lock()
	defer t.c.mu.Unlock()
	was := t.active
	t.active = false
	return was
}

func (t *timer) Reset(d time.Duration) bool {
	t.c.mu.Lock()
	was := t.active
	t.at, t.active = t.c.now.Add(d), true
	t.c.mu.Unlock()
	t.c.signalArmed()
	return was
}

var _ cssa.Clock = (*Clock)(nil)
