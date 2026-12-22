package client

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/util"
)

// selfWatchdogLimit is the orchestrator's own memory limit, 2 GiB (health_monitor.go). The tests below pin it.
const selfWatchdogLimit = uint64(2048 * 1024 * 1024)

// fakeRSS is a memory reader for MonitorResources that returns rss for every pid and records the pids it was asked
// for. A test sets it so its outcome does not depend on the size of its own process, which under -race -count=50
// passes the 2 GiB self-watchdog limit (0052-MADR, row W27).
type fakeRSS struct {
	mu   sync.Mutex
	rss  uint64
	pids []int
}

func (f *fakeRSS) read(pid int) (uint64, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.pids = append(f.pids, pid)
	return f.rss, nil
}

func (f *fakeRSS) calls() []int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]int(nil), f.pids...)
}

// TestMonitorResources_Empty: with no sub-server, the monitor reads only its own process, through the registry's
// reader, and a footprint under the limit does not panic (0052-MADR, W27).
func TestMonitorResources_Empty(t *testing.T) {
	fake := &fakeRSS{rss: 64 * 1024 * 1024}
	m := &WarmRegistry{
		Servers:   make(map[string]*SubServer),
		rssReader: fake.read,
	}
	m.MonitorResources()
	if got := fake.calls(); len(got) != 1 || got[0] != os.Getpid() {
		t.Fatalf("memory reader calls = %v, want exactly one, for this process (pid %d)", got, os.Getpid())
	}
}

// TestMonitorResources_SelfWatchdogLimit pins the orchestrator's 2 GiB self-watchdog: exactly the limit is
// tolerated, one byte over it panics with the footprint (0052-MADR, W27).
func TestMonitorResources_SelfWatchdogLimit(t *testing.T) {
	monitor := func(rss uint64) (recovered any) {
		defer func() { recovered = recover() }()
		m := &WarmRegistry{
			Servers:   make(map[string]*SubServer),
			rssReader: (&fakeRSS{rss: rss}).read,
		}
		m.MonitorResources()
		return nil
	}
	if r := monitor(selfWatchdogLimit); r != nil {
		t.Fatalf("a footprint of exactly the limit (%d bytes) panicked: %v", selfWatchdogLimit, r)
	}
	r := monitor(selfWatchdogLimit + 1)
	want := fmt.Sprintf("Orchestrator self-watchdog: memory limit exceeded: %d bytes", selfWatchdogLimit+1)
	if r != want {
		t.Fatalf("a footprint one byte over the limit: recovered %v, want the panic %q", r, want)
	}
}

// TestMonitorResources_ProductionReader pins the production path: a registry from NewWarmRegistry, and a zero one,
// read memory with util.GetRSS, the real reader (0052-MADR, W27).
func TestMonitorResources_ProductionReader(t *testing.T) {
	throwawayHome(t)
	want := reflect.ValueOf(util.GetRSS).Pointer()
	for name, m := range map[string]*WarmRegistry{
		"NewWarmRegistry": NewWarmRegistry(t.TempDir(), nil, &config.Config{}),
		"zero registry":   {},
	} {
		if got := reflect.ValueOf(m.rss()).Pointer(); got != want {
			t.Errorf("%s: the memory reader is not util.GetRSS", name)
		}
	}
}

func TestPingAll_Empty(t *testing.T) {
	m := &WarmRegistry{
		Servers: make(map[string]*SubServer),
	}
	// Should not panic
	m.PingAll(context.Background())
}

// throwawayHome points every per-user directory the monitor reads or writes (servers.yaml through
// PollConfigChanges, the cache through WriteSnapshot) at a temporary directory, never the operator's (0010-MADR, F8).
func throwawayHome(t *testing.T) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv(config.EnvConfigDir, filepath.Join(home, "config"))
}

// TestHealthMonitor_Lifecycle runs the monitor at a 10 ms interval over a fake process table (0010, P5). Before, it
// asserted only that a short run did not panic, and its first tick ran the reaper against the real machine. Now: the
// first tick runs at once and reaps through the table (one snapshot at least); a process carrying only the old
// constant is left alone; the monitor stops when its context is cancelled; no panic.
func TestHealthMonitor_Lifecycle(t *testing.T) {
	throwawayHome(t)
	self := SelfInfo{PID: 100, PPID: 99, Start: 1}
	fake := newFakeProcessTable(t, self, fakeProc{info: ProcInfo{PID: 200, PPID: 1, Start: 2000},
		env: []string{"PATH=/bin", EnvManaged + "=" + EnvManagedValue}, dies: SigTerm})
	m := &WarmRegistry{
		Servers: make(map[string]*SubServer),
		Config:  &config.Config{},
		// The first tick runs MonitorResources: a fake reader keeps its self-watchdog off this test's own
		// footprint (0052-MADR, W27).
		rssReader: (&fakeRSS{rss: 64 * 1024 * 1024}).read,
	}
	m.clock = newFakeClock()
	if err := m.AttachProcessTable(fake, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.StartHealthMonitor(ctx, 10*time.Millisecond)
	}()
	for deadline := time.Now().Add(10 * time.Second); fake.snapshotCount() == 0 && time.Now().Before(deadline); {
		time.Sleep(5 * time.Millisecond)
	}
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the health monitor did not stop after its context was cancelled")
	}
	m.reapWG.Wait()
	if fake.snapshotCount() == 0 {
		t.Fatal("the monitor's first tick did not run the reaper over the table")
	}
	if s := fake.signalLog(); len(s) != 0 {
		t.Fatalf("the monitor signalled a process carrying only the old constant: %v", s)
	}
}
