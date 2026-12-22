package logs_test

import (
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

var t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

// fakeClock is the test clock seam: timers fire only on Advance, and created
// is signalled each time a timer is made, so a test can wait for the sampler.
type fakeClock struct {
	mu      sync.Mutex
	now     time.Time
	timers  []*fakeTimer
	created chan struct{}
}

type fakeTimer struct {
	fc     *fakeClock
	c      chan time.Time
	at     time.Time
	active bool
}

func newFakeClock() *fakeClock {
	return &fakeClock{now: t0, created: make(chan struct{}, 16)}
}

func (f *fakeClock) Now() time.Time {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.now
}

func (f *fakeClock) NewTimer(d time.Duration) cssa.Timer {
	f.mu.Lock()
	t := &fakeTimer{fc: f, c: make(chan time.Time, 1), at: f.now.Add(d), active: true}
	f.timers = append(f.timers, t)
	f.mu.Unlock()
	select {
	case f.created <- struct{}{}:
	default:
	}
	return t
}

func (f *fakeClock) Advance(d time.Duration) {
	f.mu.Lock()
	f.now = f.now.Add(d)
	now := f.now
	var due []*fakeTimer
	for _, t := range f.timers {
		if t.active && !t.at.After(now) {
			t.active = false
			due = append(due, t)
		}
	}
	f.mu.Unlock()
	for _, t := range due {
		select {
		case t.c <- now:
		default:
		}
	}
}

func (t *fakeTimer) C() <-chan time.Time { return t.c }

func (t *fakeTimer) Stop() bool {
	t.fc.mu.Lock()
	defer t.fc.mu.Unlock()
	was := t.active
	t.active = false
	return was
}

func (t *fakeTimer) Reset(d time.Duration) bool {
	t.fc.mu.Lock()
	defer t.fc.mu.Unlock()
	was := t.active
	t.at, t.active = t.fc.now.Add(d), true
	return was
}

func newEngine(t *testing.T, clk *fakeClock, mod func(*cssa.Options)) *cssa.Engine {
	t.Helper()
	o := cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: clk, CloseTimeout: 5 * time.Second}
	if mod != nil {
		mod(&o)
	}
	e, err := cssa.New(o)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

// ringBodies are the encoded records of one channel's ring, in order.
func ringBodies(t *testing.T, e *cssa.Engine, channel string) [][]byte {
	t.Helper()
	p, err := e.Stores(core.Mint()).Rings[channel].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := make([][]byte, len(p.Records))
	for i, r := range p.Records {
		out[i] = r.Body
	}
	return out
}

// ringRecords are the decoded records of one channel's ring, in order.
func ringRecords(t *testing.T, e *cssa.Engine, channel string) []cssa.Record {
	t.Helper()
	bodies := ringBodies(t, e, channel)
	out := make([]cssa.Record, len(bodies))
	for i, b := range bodies {
		r, err := cssa.DecodeRecord(b)
		if err != nil {
			t.Fatalf("decode: %v", err)
		}
		out[i] = r
	}
	return out
}

// toMap is the slogtest view of a stored record: the envelope under the
// standard keys, the attributes beside them, groups as nested maps.
func toMap(r cssa.Record) map[string]any {
	m := map[string]any{"msg": r.Log.Body, "level": r.Log.SeverityText}
	if !r.Time.IsZero() {
		m["time"] = r.Time
	}
	fillAttrs(m, r.Attributes)
	return m
}

func fillAttrs(m map[string]any, attrs cssa.Attributes) {
	for _, a := range attrs {
		switch a.Value.Kind() {
		case cssa.KindGroup:
			g := map[string]any{}
			fillAttrs(g, a.Value.GroupValue())
			m[a.Key] = g
		case cssa.KindInt64:
			m[a.Key] = a.Value.Int64Value()
		case cssa.KindFloat64:
			m[a.Key] = a.Value.Float64Value()
		case cssa.KindBool:
			m[a.Key] = a.Value.BoolValue()
		default:
			m[a.Key] = a.Value.Str()
		}
	}
}

// attrOf finds an attribute by key at the top level.
func attrOf(t *testing.T, r cssa.Record, key string) cssa.Value {
	t.Helper()
	for _, a := range r.Attributes {
		if a.Key == key {
			return a.Value
		}
	}
	t.Fatalf("no attribute %q in %+v", key, r.Attributes)
	return cssa.Value{}
}
