package client

// Red-first tests for 0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping, rows S13 and
// S14 (owner ruling 2026-12-21: "Park after K capped restarts (Recommended)", K = 3): a server whose pings
// keep failing is parked after three restarts at the backoff cap, shows as parked, and wakes on a reload or a
// call. Time is the fake clock; nothing sleeps.
//
// Sessions are in-memory. The only process is this test's own trivial child (`true`), started and reaped here,
// which 0010-MADR allows. Every fixture keeps Status at StatusStarting while a restart could be decided, so
// orchestrateRestart returns before it disconnects or spawns anything.

import (
	"context"
	"os/exec"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestPingRestartParksAfterCappedRestarts(t *testing.T) {
	buf := captureSlog(t)
	m := pingRegistry()
	clk := newFakeClock()
	m.clock = clk
	// S9: pinning exempts eviction, not health recovery, so a pinned server parks too.
	m.Config = &config.Config{PinnedServers: []string{"unpingable"}}
	sess := failingSession(t)
	live, _ := sessionPair(t) // the registered session the park must stop
	srv := &SubServer{Name: "unpingable", DesiredState: StatusHealthy, Status: StatusStarting, Session: live}
	m.Servers[srv.Name] = srv

	fail := func() { m.executePingWithSession(context.Background(), srv, sess) }

	fail()
	fail()
	for restart := 1; restart <= 8; restart++ {
		if restart > 1 {
			clk.now = clk.now.Add(pingRestartBackoff(restart-1) + time.Second) // past the window
		}
		fail()
		if srv.PingRestartCount != restart {
			t.Fatalf("restart #%d did not land: ping_restart_count=%d (parked=%v)", restart, srv.PingRestartCount, srv.Parked)
		}
		wantCapped := max(0, restart-5) // restarts 6, 7 and 8 follow a 5 min window
		if srv.PingCappedRestarts != wantCapped {
			t.Fatalf("after restart #%d: capped restarts = %d, want %d", restart, srv.PingCappedRestarts, wantCapped)
		}
		if srv.Parked {
			t.Fatalf("parked after restart #%d; want a park only after the third capped restart", restart)
		}
	}

	clk.now = clk.now.Add(pingRestartBackoffCap - time.Second)
	fail() // inside the window after restart #8: suppressed, neither restart nor park
	if srv.Parked || srv.PingRestartCount != 8 {
		t.Fatalf("inside the last window: parked=%v count=%d, want not parked and 8", srv.Parked, srv.PingRestartCount)
	}

	clk.now = clk.now.Add(2 * time.Second)
	fail() // the window after the third capped restart has passed: park, do not restart
	if !srv.Parked || srv.ParkReason != parkReasonPingFailures {
		t.Fatalf("not parked after three capped restarts: parked=%v reason=%q count=%d",
			srv.Parked, srv.ParkReason, srv.PingRestartCount)
	}
	if srv.PingRestartCount != 8 {
		t.Errorf("a park counted as a restart: ping_restart_count=%d, want 8", srv.PingRestartCount)
	}
	if srv.DesiredState != StatusDisconnected || srv.Status != StatusDisconnected || srv.Session != nil {
		t.Errorf("parked server not stopped: desired=%s status=%s session=%v", srv.DesiredState, srv.Status, srv.Session)
	}
	if _, ok := m.Servers[srv.Name]; !ok {
		t.Error("park removed the registry entry; it must keep it and its counts")
	}

	out := buf.String()
	parkLine := ""
	for line := range strings.SplitSeq(out, "\n") {
		if strings.Contains(line, "ping-restart parked") {
			parkLine = line
		}
	}
	if parkLine == "" || !strings.Contains(parkLine, "level=WARN") || !strings.Contains(parkLine, "reason=ping_failures") ||
		!strings.Contains(parkLine, "server=unpingable") {
		t.Errorf("park not logged at Warn with server and reason; line %q\n%s", parkLine, out)
	}

	report := m.GetStatusReport([]string{"unpingable"})
	if len(report) != 1 || report[0].Running || !report[0].Parked || report[0].ParkReason != parkReasonPingFailures {
		t.Errorf("health report does not show the park: %+v", report)
	}
	if failed := m.GetFailedServers(); !slices.Contains(failed, "unpingable") {
		t.Errorf("gateway status does not list the parked server as failed: %v", failed)
	}
}

// parkReady returns a server whose next restart decision is a park: eight restarts made, three of them at
// the cap, and the window after the last one has passed.
func parkReady(clk *fakeClock, name string, live *mcp.ClientSession) *SubServer {
	return &SubServer{
		Name:               name,
		DesiredState:       StatusHealthy,
		Status:             StatusStarting,
		Session:            live,
		PingRestartCount:   8,
		PingCappedRestarts: pingParkAfterCappedRestarts,
		LastPingRestartAt:  clk.now.Add(-2 * pingRestartBackoffCap),
	}
}

// A park decided on an entry that a reload replaced or stopped while its ping was in flight must stop
// nothing: DisconnectServer(name, false) works by name and would stop the fresh entry (S13; HARDEN-3 guards
// the restart path the same way). maybePingRestart is the window the ping's failure lands in.
func TestParkSkipsStaleOrStoppedEntry(t *testing.T) {
	t.Run("replaced by a full reload", func(t *testing.T) {
		m := pingRegistry()
		clk := newFakeClock()
		m.clock = clk
		oldLive, _ := sessionPair(t)
		old := parkReady(clk, "reloaded", oldLive)
		m.Servers[old.Name] = old

		// The full reload drops the old entry and syncs a fresh one under the same name, mid-ping.
		m.DisconnectServer(old.Name, true)
		freshLive, _ := sessionPair(t)
		fresh := &SubServer{Name: "reloaded", DesiredState: StatusHealthy, Status: StatusHealthy, Session: freshLive}
		m.Servers[fresh.Name] = fresh

		m.maybePingRestart(old, 3)

		m.mu.RLock()
		defer m.mu.RUnlock()
		if fresh.DesiredState != StatusHealthy || fresh.Status != StatusHealthy || fresh.Session != freshLive || fresh.Parked {
			t.Errorf("stale park stopped the fresh entry: desired=%s status=%s session kept=%v parked=%v",
				fresh.DesiredState, fresh.Status, fresh.Session == freshLive, fresh.Parked)
		}
		if m.Servers[fresh.Name] != fresh {
			t.Error("stale park removed or replaced the fresh registry entry")
		}
		if old.Parked {
			t.Error("a stale entry was marked parked")
		}
	})

	t.Run("stopped but still registered", func(t *testing.T) {
		m := pingRegistry()
		clk := newFakeClock()
		m.clock = clk
		live, _ := sessionPair(t)
		srv := parkReady(clk, "evicted", live)
		srv.DesiredState = StatusDisconnected // an eviction or sleep landed while the ping was in flight
		m.Servers[srv.Name] = srv

		m.maybePingRestart(srv, 3)

		m.mu.RLock()
		defer m.mu.RUnlock()
		if srv.Parked || srv.ParkReason != "" {
			t.Errorf("a stopped entry was parked: parked=%v reason=%q", srv.Parked, srv.ParkReason)
		}
		if srv.Session != live {
			t.Error("the park closed the session of an entry that was already stopped by its owner")
		}
	})
}

func TestParkedServerWakes(t *testing.T) {
	m := pingRegistry()
	clk := newFakeClock()
	m.clock = clk
	sess := failingSession(t)
	srv := &SubServer{
		Name:               "parked",
		DesiredState:       StatusDisconnected,
		Status:             StatusDisconnected,
		PingRestartCount:   8,
		PingCappedRestarts: pingParkAfterCappedRestarts,
		LastPingRestartAt:  clk.now.Add(-2 * pingRestartBackoffCap),
		Parked:             true,
		ParkReason:         parkReasonPingFailures,
	}
	m.Servers[srv.Name] = srv

	// Wake by a call (JIT) or wake_servers: Connect sets the desired state back to healthy, and the
	// successful connect lands in updateSubServerFields.
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	live, _ := sessionPair(t)
	m.mu.Lock()
	srv.DesiredState = StatusHealthy
	m.mu.Unlock()
	m.updateSubServerFields(srv, "true", nil, nil, "hash", cmd, live, &sync.Map{}, nil, nil)
	if srv.Parked || srv.ParkReason != "" {
		t.Errorf("connect did not clear the park: parked=%v reason=%q", srv.Parked, srv.ParkReason)
	}
	if srv.PingRestartCount != 8 || srv.PingCappedRestarts != pingParkAfterCappedRestarts {
		t.Errorf("connect cleared the counts: restarts=%d capped=%d, want 8 and %d (S2, S14)",
			srv.PingRestartCount, srv.PingCappedRestarts, pingParkAfterCappedRestarts)
	}

	// Still unpingable after the wake: the next restart decision parks again instead of restarting.
	m.mu.Lock()
	srv.Status = StatusStarting // keep orchestrateRestart inert should the decision be a restart
	m.mu.Unlock()
	for range 3 {
		m.executePingWithSession(context.Background(), srv, sess)
	}
	if !srv.Parked || srv.PingRestartCount != 8 {
		t.Errorf("woken server that still fails pings: parked=%v count=%d, want parked again with 8",
			srv.Parked, srv.PingRestartCount)
	}

	// An operator's selective reload clears the counts and the park (S8).
	m.ResetPingBackoff("parked")
	if srv.Parked || srv.ParkReason != "" || srv.PingRestartCount != 0 || srv.PingCappedRestarts != 0 ||
		!srv.LastPingRestartAt.IsZero() {
		t.Errorf("reload did not clear the park: parked=%v reason=%q restarts=%d capped=%d at=%v",
			srv.Parked, srv.ParkReason, srv.PingRestartCount, srv.PingCappedRestarts, srv.LastPingRestartAt)
	}

	// A successful ping clears the capped count with the rest of the backoff (S5).
	good, _ := sessionPair(t)
	flappy := &SubServer{Name: "flappy", PingRestartCount: 7, PingCappedRestarts: 2, LastPingRestartAt: clk.now}
	m.executePingWithSession(context.Background(), flappy, good)
	if flappy.PingCappedRestarts != 0 || flappy.PingRestartCount != 0 {
		t.Errorf("ping success kept the capped count: restarts=%d capped=%d", flappy.PingRestartCount, flappy.PingCappedRestarts)
	}
}
