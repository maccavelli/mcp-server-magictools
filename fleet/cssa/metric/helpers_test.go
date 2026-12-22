package metric

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

var t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

// fakeClock is the test clock seam: timers fire only on Advance. armed
// receives one value each time the sampler arms its timer (NewTimer, Reset),
// so a test knows the previous sample has finished.
type fakeClock struct {
	mu     sync.Mutex
	now    time.Time
	timers []*fakeTimer
	armed  chan struct{}
}

type fakeTimer struct {
	fc     *fakeClock
	c      chan time.Time
	at     time.Time
	active bool
}

func newFakeClock() *fakeClock { return &fakeClock{now: t0, armed: make(chan struct{}, 64)} }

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
	f.armed <- struct{}{}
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
	was := t.active
	t.at, t.active = t.fc.now.Add(d), true
	t.fc.mu.Unlock()
	t.fc.armed <- struct{}{}
	return was
}

// waitArmed waits for the sampler to arm its timer; the bound only turns a
// hang into a failure.
func waitArmed(t *testing.T, fc *fakeClock) {
	t.Helper()
	select {
	case <-fc.armed:
	case <-time.After(30 * time.Second):
		t.Fatal("FAIL the sampler never armed its timer")
	}
}

func newEngine(t *testing.T, fc *fakeClock) *cssa.Engine {
	t.Helper()
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: fc, CloseTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

// registerTest registers one descriptor per instrument shape.
func registerTest(t *testing.T, e *cssa.Engine) {
	t.Helper()
	err := e.Register(context.Background(), cssa.Catalog{Descriptors: []cssa.Descriptor{
		{ID: "svc.requests", Name: "svc.requests", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true,
			Dimensions: []cssa.Dimension{{Name: "tool"}, {Name: "outcome", Values: []string{"ok", "tool_error"}}}},
		{ID: "svc.cpu", Name: "svc.cpu", Instrument: "sum", Unit: "s", ValueType: "double", Monotonic: true},
		{ID: "svc.inflight", Name: "svc.inflight", Instrument: "sum", Unit: "1", ValueType: "int"},
		{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int", Dimensions: []cssa.Dimension{{Name: "queue"}}},
		{ID: "svc.ratio", Name: "svc.ratio", Instrument: "gauge", Unit: "1", ValueType: "double"},
		{ID: "svc.latency", Name: "svc.latency", Instrument: "histogram", Unit: "s", ValueType: "double"},
	}})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
}

// collect runs the engine's meter collection at the clock's time, as the
// sampler does, and admits every record through Emit, so each one is held to
// the engine's validation; a refused record is a FAIL.
func collect(t *testing.T, e *cssa.Engine, fc *fakeClock) []cssa.Record {
	t.Helper()
	recs := stateFor(e).Collect(context.Background(), fc.Now())
	for _, r := range recs {
		if err := e.Emit(context.Background(), r); err != nil {
			t.Errorf("FAIL collected record refused by Emit: %v (%+v)", err, r)
		}
	}
	return recs
}

// find returns the metric record of id whose attributes are exactly want.
func find(recs []cssa.Record, id cssa.DescriptorID, want ...cssa.Attribute) *cssa.Record {
	for i := range recs {
		r := &recs[i]
		if r.Metric == nil || r.Metric.DescriptorID != id || len(r.Metric.Attributes) != len(want) {
			continue
		}
		match := true
		for _, w := range want {
			found := false
			for _, a := range r.Metric.Attributes {
				if a.Key == w.Key && a.Value.Str() == w.Value.Str() {
					found = true
				}
			}
			match = match && found
		}
		if match {
			return r
		}
	}
	return nil
}

// dropCount is the cssa.records{stage="metric", reason} value in recs, or 0.
func dropCount(recs []cssa.Record, reason string) int64 {
	r := find(recs, "cssa.records", cssa.String("kind", "metric"), cssa.String("reason", reason), cssa.String("stage", "metric"))
	if r == nil || r.Metric.Sum == nil {
		return 0
	}
	return r.Metric.Sum.Value.I
}
