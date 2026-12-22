package runtimemetrics

import (
	"context"
	"errors"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
)

var t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

// fakeClock is the test clock seam: timers fire only on Advance; armed
// receives one value each time the sampler arms its timer.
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

func waitArmed(t *testing.T, fc *fakeClock) {
	t.Helper()
	select {
	case <-fc.armed:
	case <-time.After(30 * time.Second):
		t.Fatal("FAIL the sampler never armed its timer")
	}
}

// latest returns each runtime template's latest sample, by descriptor.
func latest(e *cssa.Engine) map[string]window.Sample {
	st := e.Stores(core.Mint())
	out := map[string]window.Sample{}
	for _, si := range st.Series() {
		if s, ok := st.Windows.Latest(si.Key); ok {
			out[si.DescriptorID] = s
		}
	}
	return out
}

// TestRegisterTwiceConflicts is row C5: a second Register on one engine is
// ErrConflict, so no runtime series is reported twice; after Unregister,
// Register succeeds again, and a Register on another engine is independent.
func TestRegisterTwiceConflicts(t *testing.T) {
	newEngine := func() *cssa.Engine {
		e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: t.TempDir()})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = e.Close() })
		return e
	}
	e := newEngine()
	reg, err := Register(e)
	if err != nil {
		t.Fatalf("FAIL first Register: %v", err)
	}
	second, err := Register(e)
	var ce *cssa.Error
	if !errors.Is(err, cssa.ErrConflict) || !errors.As(err, &ce) || ce.Code != cssa.CodeConflict || second != nil {
		t.Errorf("FAIL second Register = %v, %v; want nil and ErrConflict (code %d)", second, err, cssa.CodeConflict)
	}
	if other, err := Register(newEngine()); err != nil || other == nil {
		t.Errorf("FAIL Register on another engine: %v", err)
	}
	if err := reg.Unregister(); err != nil {
		t.Fatal(err)
	}
	again, err := Register(e)
	if err != nil || again == nil {
		t.Fatalf("FAIL Register after Unregister: %v", err)
	}
	if err := again.Unregister(); err != nil {
		t.Fatal(err)
	}
}

// TestRuntimeSamplerUnsupportedOS is row C3: on macOS and Windows,
// process.memory.resident and host.cpu.utilization are unavailable with
// reason unsupported_os, never a zero; on Linux they carry values read from
// /proc. The other runtime templates carry values on every OS, and every
// sampled record passes the engine's validation.
func TestRuntimeSamplerUnsupportedOS(t *testing.T) {
	fc := &fakeClock{now: t0, armed: make(chan struct{}, 64)}
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: t.TempDir(), Clock: fc})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	reg, err := Register(e)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = e.Run(ctx) }()
	waitArmed(t, fc)
	for i := range 2 { // two samples: host CPU utilization is a difference on Linux
		if i > 0 && runtime.GOOS == "linux" {
			// /proc/stat counts in clock ticks (10 ms at USER_HZ 100): let
			// some pass so the second reading differs from the first.
			time.Sleep(100 * time.Millisecond)
		}
		fc.Advance(2 * time.Second)
		waitArmed(t, fc)
	}
	got := latest(e)
	unsupported := []string{"process.memory.resident", "host.cpu.utilization"}
	for _, id := range unsupported {
		s, ok := got[id]
		switch {
		case !ok:
			t.Errorf("FAIL %s not sampled", id)
		case runtime.GOOS == "linux" && (s.Status != "" || s.Value <= 0 && id == "process.memory.resident" || s.Value < 0 || s.Value > 1 && id == "host.cpu.utilization"):
			t.Errorf("FAIL %s on Linux: %+v, want a value from /proc", id, s)
		case runtime.GOOS != "linux" && (s.Status != "unavailable" || s.Reason != "unsupported_os" || s.Value != 0):
			t.Errorf("FAIL %s on %s: %+v, want unavailable, reason unsupported_os, no value", id, runtime.GOOS, s)
		}
	}
	for _, id := range []string{"process.memory.heap_alloc", "runtime.go.goroutines", "runtime.go.gc.collections", "process.cpu.time"} {
		s, ok := got[id]
		if !ok || s.Status != "" || s.Value < 0 || (id != "runtime.go.gc.collections" && id != "process.cpu.time" && s.Value <= 0) {
			t.Errorf("FAIL %s: %+v (sampled %v), want a value", id, s, ok)
		}
	}
	p, err := e.Stores(core.Mint()).Rings[core.ChannelLogs].Read(0, false, 1000, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range p.Records {
		if strings.Contains(string(r.Body), "sampler record refused") {
			t.Errorf("FAIL a runtime record was refused: %s", r.Body)
		}
	}
	if err := reg.Unregister(); err != nil {
		t.Fatal(err)
	}
	before := got["runtime.go.goroutines"].Time
	fc.Advance(2 * time.Second)
	waitArmed(t, fc)
	if after := latest(e)["runtime.go.goroutines"].Time; !after.Equal(before) {
		t.Errorf("FAIL sampled after Unregister: %v then %v", before, after)
	}
}
