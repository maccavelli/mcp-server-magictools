package hostcpu

import (
	"context"
	"errors"
	"math"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/runtimemetrics"
)

var t0 = time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)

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

func newEngine(t *testing.T, clock cssa.Clock) *cssa.Engine {
	t.Helper()
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: t.TempDir(), Clock: clock})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	return e
}

// latestHostCPU returns host.cpu.utilization's latest sample.
func latestHostCPU(e *cssa.Engine) (window.Sample, bool) {
	st := e.Stores(core.Mint())
	for _, si := range st.Series() {
		if si.DescriptorID == string(idHostCPU) {
			return st.Windows.Latest(si.Key)
		}
	}
	return window.Sample{}, false
}

// TestHostCPURegister is row C7: Register has runtimemetrics.Register's
// shape; a nil engine is ErrInvalid; a second Register on one engine is
// ErrConflict until Unregister; it registers beside runtimemetrics.Register,
// in either order, because runtimemetrics no longer registers
// host.cpu.utilization.
func TestHostCPURegister(t *testing.T) {
	if reg, err := Register(nil); !errors.Is(err, cssa.ErrInvalid) || reg != nil {
		t.Errorf("FAIL Register(nil) = %v, %v; want nil and ErrInvalid", reg, err)
	}

	e := newEngine(t, nil)
	reg, err := Register(e)
	if err != nil {
		t.Fatalf("FAIL first Register: %v", err)
	}
	second, err := Register(e)
	var ce *cssa.Error
	if !errors.Is(err, cssa.ErrConflict) || !errors.As(err, &ce) || ce.Code != cssa.CodeConflict || second != nil {
		t.Errorf("FAIL second Register = %v, %v; want nil and ErrConflict (code %d)", second, err, cssa.CodeConflict)
	}
	if err := reg.Unregister(); err != nil {
		t.Fatal(err)
	}
	again, err := Register(e)
	if err != nil || again == nil {
		t.Fatalf("FAIL Register after Unregister: %v", err)
	}

	for _, order := range []string{"hostcpu first", "runtimemetrics first"} {
		e := newEngine(t, nil)
		steps := []func(*cssa.Engine) (interface{ Unregister() error }, error){
			func(e *cssa.Engine) (interface{ Unregister() error }, error) { return Register(e) },
			func(e *cssa.Engine) (interface{ Unregister() error }, error) { return runtimemetrics.Register(e) },
		}
		if order == "runtimemetrics first" {
			steps[0], steps[1] = steps[1], steps[0]
		}
		for i, step := range steps {
			if r, err := step(e); err != nil || r == nil {
				t.Errorf("FAIL %s: step %d: %v", order, i+1, err)
			}
		}
	}
}

// fakeObserver records one observation.
type fakeObserver struct {
	value  float64
	reason string
	calls  int
}

func (f *fakeObserver) ObserveInt64(v int64, _ ...cssa.Attribute) {
	f.value, f.calls = float64(v), f.calls+1
}

func (f *fakeObserver) ObserveFloat64(v float64, _ ...cssa.Attribute) {
	f.value, f.calls = v, f.calls+1
}

func (f *fakeObserver) ObserveUnavailable(reason string, _ ...cssa.Attribute) {
	f.reason, f.calls = reason, f.calls+1
}

// TestHostCPUReading is row C8's sampler: the figure is 1 − Δidle/Δtotal,
// clamped to [0, 1]; the first reading and one whose total has not grown
// are not_ready; a read error is the callback's error (collector_error, row
// C2); an unsupported OS is unsupported_os.
func TestHostCPUReading(t *testing.T) {
	errRead := errors.New("planted read failure")
	type step struct {
		r      reading
		err    error
		value  float64
		reason string
		fails  bool
	}
	cases := []struct {
		name  string
		steps []step
	}{
		{"first reading not ready, then busy share", []step{
			{r: reading{idle: 100, total: 400}, reason: reasonNotReady},
			{r: reading{idle: 130, total: 440}, value: 0.25},
			{r: reading{idle: 130, total: 480}, value: 1},
		}},
		{"no time elapsed is not ready", []step{
			{r: reading{idle: 10, total: 40}, reason: reasonNotReady},
			{r: reading{idle: 10, total: 40}, reason: reasonNotReady},
			{r: reading{idle: 20, total: 60}, value: 0.5},
		}},
		{"clamped to [0, 1]", []step{
			{r: reading{idle: 10, total: 40}, reason: reasonNotReady},
			{r: reading{idle: 60, total: 50}, value: 0},
			{r: reading{idle: 60, total: 60}, value: 1},
		}},
		{"idle going backwards while total grows is skipped (row C9)", []step{
			{r: reading{idle: 60, total: 40}, reason: reasonNotReady},
			{r: reading{idle: 50, total: 60}, reason: reasonNotReady},
			{r: reading{idle: 60, total: 80}, value: 0.5},
			{r: reading{idle: 60, total: 90}, value: 1},
		}},
		{"a read error is the callback's error", []step{
			{err: errRead, fails: true},
			{r: reading{idle: 10, total: 40}, reason: reasonNotReady},
			{err: errRead, fails: true},
			{r: reading{idle: 15, total: 50}, value: 0.5},
		}},
		{"unsupported OS", []step{
			{err: errUnsupported, reason: reasonUnsupported},
			{err: errUnsupported, reason: reasonUnsupported},
		}},
	}
	for _, c := range cases {
		i := 0
		s := &sampler{read: func() (reading, error) { st := c.steps[i]; return st.r, st.err }}
		for ; i < len(c.steps); i++ {
			st := c.steps[i]
			o := &fakeObserver{}
			err := s.observe(context.Background(), o)
			switch {
			case st.fails && (err == nil || o.calls != 0):
				t.Errorf("FAIL %s, step %d: err %v, %d observations; want the read error and none", c.name, i+1, err, o.calls)
			case st.fails:
			case err != nil || o.calls != 1:
				t.Errorf("FAIL %s, step %d: err %v, %d observations; want one", c.name, i+1, err, o.calls)
			case st.reason != "" && o.reason != st.reason:
				t.Errorf("FAIL %s, step %d: reason %q, want %q", c.name, i+1, o.reason, st.reason)
			case st.reason == "" && (o.reason != "" || math.Abs(o.value-st.value) > 1e-9):
				t.Errorf("FAIL %s, step %d: %v (reason %q), want %v", c.name, i+1, o.value, o.reason, st.value)
			}
		}
	}
}

// waitHostCPUAdvance returns once the host's CPU total has grown past its
// value now, keeping one CPU busy meanwhile. It is the precondition of a
// second reading that is a value: row C8 makes a reading whose total has not
// grown not_ready, and macOS updates the aggregate counters lazily while its
// CPUs idle, so they can stand still for over a second (CS1 follow-up 2,
// deviation 3). It only waits: a read error, or 30 s with no growth, returns
// at once, and the sample assertions that follow decide the test.
func waitHostCPUAdvance(t *testing.T) {
	t.Helper()
	r0, err := readHost()
	if err != nil {
		t.Logf("precondition: reading the host CPU: %v", err)
		return
	}
	deadline := time.Now().Add(30 * time.Second)
	for time.Now().Before(deadline) {
		for spin := time.Now().Add(20 * time.Millisecond); time.Now().Before(spin); {
		}
		r, err := readHost()
		if err != nil {
			t.Logf("precondition: reading the host CPU: %v", err)
			return
		}
		if r.total > r0.total {
			return
		}
	}
	t.Logf("precondition: the host CPU total stayed at %v for 30 s", r0.total)
}

// TestHostCPUUtilization is rows C3 and C8 on the host OS, run natively on
// Linux, macOS and Windows: the first sample is not_ready and the second
// carries a value in [0, 1] read through gopsutil; on any other GOOS every
// sample is unavailable, unsupported_os.
func TestHostCPUUtilization(t *testing.T) {
	fc := &fakeClock{now: t0, armed: make(chan struct{}, 64)}
	e := newEngine(t, fc)
	if _, err := Register(e); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go func() { _ = e.Run(ctx) }()
	waitArmed(t, fc)
	supported := runtime.GOOS == "linux" || runtime.GOOS == "darwin" || runtime.GOOS == "windows"
	for i := range 2 {
		if i > 0 && supported {
			waitHostCPUAdvance(t)
		}
		fc.Advance(2 * time.Second)
		waitArmed(t, fc)
		s, ok := latestHostCPU(e)
		switch {
		case !ok:
			t.Errorf("FAIL sample %d on %s: host.cpu.utilization not sampled", i+1, runtime.GOOS)
		case !supported && (s.Status != "unavailable" || s.Reason != reasonUnsupported):
			t.Errorf("FAIL sample %d on %s: %+v, want unavailable, unsupported_os", i+1, runtime.GOOS, s)
		case supported && i == 0 && (s.Status != "unavailable" || s.Reason != reasonNotReady):
			t.Errorf("FAIL sample 1 on %s: %+v, want unavailable, not_ready", runtime.GOOS, s)
		case supported && i == 1 && (s.Status != "" || s.Reason != "" || s.Value < 0 || s.Value > 1):
			t.Errorf("FAIL sample 2 on %s: %+v, want a value in [0, 1]", runtime.GOOS, s)
		case supported && i == 1:
			t.Logf("host.cpu.utilization on %s: %.4f", runtime.GOOS, s.Value)
		}
	}
}
