package client

// Red-first tests for 0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping:
// the ping path must be observable (S1), defer to in-flight calls (S4), reset its bookkeeping on
// (re)connect and reload (S2, S8) and on a successful ping (S5), back off exponentially (S3, S9),
// and a disconnect must not stall 5 s when the child already exited (S7).
//
// Every session here lives on an in-memory transport; the only processes started are this test's
// own trivial children (`true`), which is all 0010-MADR allows.

import (
	"bytes"
	"context"
	"log/slog"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/config"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// captureSlog routes the default logger into a buffer at DEBUG for assertions.
func captureSlog(t *testing.T) *bytes.Buffer {
	t.Helper()
	var buf bytes.Buffer
	prev := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(prev) })
	return &buf
}

// sessionPair returns a client session and the downstream server session it talks to.
func sessionPair(t *testing.T) (*mcp.ClientSession, *mcp.ServerSession) {
	t.Helper()
	downstream := mcp.NewServer(&mcp.Implementation{Name: "ping-downstream", Version: "0"}, nil)
	ct, st := mcp.NewInMemoryTransports()
	serverSession, err := downstream.Connect(t.Context(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	clientSession, err := mcp.NewClient(&mcp.Implementation{Name: "ping-client", Version: "0"}, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })
	return clientSession, serverSession
}

// failingSession returns a client session whose peer is gone, so Ping errors.
func failingSession(t *testing.T) *mcp.ClientSession {
	t.Helper()
	clientSession, serverSession := sessionPair(t)
	if err := serverSession.Close(); err != nil {
		t.Fatal(err)
	}
	return clientSession
}

func pingRegistry() *WarmRegistry {
	return &WarmRegistry{
		Servers:     make(map[string]*SubServer),
		pingTimeout: 200 * time.Millisecond,
	}
}

func TestPingFailureLogsAndCounts(t *testing.T) {
	buf := captureSlog(t)
	m := pingRegistry()
	sess := failingSession(t)
	// HARDEN-3 suppression keeps the test away from the real restart machinery;
	// the decision logging under test happens before that guard.
	srv := &SubServer{Name: "unpingable", DesiredState: StatusDisconnected}

	for range 3 {
		m.executePingWithSession(context.Background(), srv, sess)
	}

	if srv.ConsecutivePingFailures != 3 {
		t.Fatalf("ConsecutivePingFailures = %d, want 3", srv.ConsecutivePingFailures)
	}
	out := buf.String()
	if got := strings.Count(out, "ping failed"); got != 3 {
		t.Errorf("log has %d %q lines, want 3\n%s", got, "ping failed", out)
	}
	if !strings.Contains(out, "ping-restart") || !strings.Contains(out, "reason=ping_failures") {
		t.Errorf("restart decision not logged with its reason\n%s", out)
	}
}

func TestPingRestartDefersToActiveCalls(t *testing.T) {
	buf := captureSlog(t)
	m := pingRegistry()
	sess := failingSession(t)
	srv := &SubServer{Name: "busy", DesiredState: StatusDisconnected}
	srv.ActiveCalls.Store(2)

	for range 3 {
		m.executePingWithSession(context.Background(), srv, sess)
	}

	if srv.ConsecutivePingFailures != 3 {
		t.Fatalf("ConsecutivePingFailures = %d, want 3 (failures are still counted)", srv.ConsecutivePingFailures)
	}
	if srv.PingRestartCount != 0 || !srv.LastPingRestartAt.IsZero() {
		t.Errorf("restart stamped while calls in flight: count=%d at=%v", srv.PingRestartCount, srv.LastPingRestartAt)
	}
	if out := buf.String(); !strings.Contains(out, "ping-restart deferred") {
		t.Errorf("deferral not logged\n%s", out)
	}
}

func TestPingSuccessResetsBackoff(t *testing.T) {
	m := pingRegistry()
	sess, _ := sessionPair(t)
	// A sentinel no real measurement can equal: a coarse monotonic clock (Windows)
	// may legitimately measure 0 for an in-memory ping, so the test asserts the
	// success path overwrote the seed, not that the latency is positive.
	const unrecorded = -time.Hour
	srv := &SubServer{
		Name:                    "flappy",
		ConsecutivePingFailures: 7,
		PingRestartCount:        4,
		LastPingRestartAt:       time.Now(),
		PingLatency:             unrecorded,
	}

	m.executePingWithSession(context.Background(), srv, sess)

	if srv.ConsecutivePingFailures != 0 || srv.PingRestartCount != 0 || !srv.LastPingRestartAt.IsZero() {
		t.Errorf("failure state not reset on success: failures=%d restarts=%d at=%v",
			srv.ConsecutivePingFailures, srv.PingRestartCount, srv.LastPingRestartAt)
	}
	if srv.PingLatency == unrecorded {
		t.Error("PingLatency not recorded on success")
	}
	if srv.PingLatency < 0 {
		t.Errorf("PingLatency = %v, want >= 0", srv.PingLatency)
	}
}

func TestConnectResetsPingFailureState(t *testing.T) {
	m := pingRegistry()
	stamp := time.Now()
	srv := &SubServer{
		Name:                    "looping",
		ConsecutivePingFailures: 9,
		PingRestartCount:        5,
		LastPingRestartAt:       stamp,
	}
	m.Servers[srv.Name] = srv

	// The registry's own trivial child: started and reaped by this test (0010-MADR).
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	m.updateSubServerFields(srv, "true", nil, nil, "hash", cmd, nil, &sync.Map{}, nil, nil)

	if srv.ConsecutivePingFailures != 0 {
		t.Errorf("ConsecutivePingFailures = %d after connect, want 0", srv.ConsecutivePingFailures)
	}
	// Amended S2: the backoff must outlive the reconnect, or it never grows.
	if srv.PingRestartCount != 5 || !srv.LastPingRestartAt.Equal(stamp) {
		t.Errorf("backoff cleared by connect: restarts=%d at=%v, want 5 at %v",
			srv.PingRestartCount, srv.LastPingRestartAt, stamp)
	}
}

// TestPingBackoffSurvivesReconnect is the live failure of 2026-12-10: a server that fails every ping
// is restarted, reconnects (which clears the failure counter), and fails again. The backoff must keep
// growing across those reconnects instead of restarting at the first window every time.
func TestPingBackoffSurvivesReconnect(t *testing.T) {
	m := pingRegistry()
	clk := newFakeClock()
	m.clock = clk
	sess := failingSession(t)
	srv := &SubServer{Name: "unpingable", DesiredState: StatusDisconnected}
	m.Servers[srv.Name] = srv

	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	reconnect := func() { m.updateSubServerFields(srv, "true", nil, nil, "hash", cmd, nil, &sync.Map{}, nil, nil) }
	threeFailures := func() {
		for range 3 {
			m.executePingWithSession(context.Background(), srv, sess)
		}
	}

	threeFailures() // restart #1
	if srv.PingRestartCount != 1 {
		t.Fatalf("restart #1: count=%d, want 1", srv.PingRestartCount)
	}
	reconnect()

	clk.now = clk.now.Add(31 * time.Second) // past the first 30 s window
	threeFailures()                         // restart #2
	if srv.PingRestartCount != 2 {
		t.Fatalf("restart #2: count=%d, want 2 (backoff reset by the reconnect?)", srv.PingRestartCount)
	}
	reconnect()

	clk.now = clk.now.Add(31 * time.Second) // past 30 s, but the window is now 60 s
	threeFailures()
	if srv.PingRestartCount != 2 {
		t.Fatalf("restart inside the 60 s window: count=%d, want 2", srv.PingRestartCount)
	}
}

func TestResetPingBackoff(t *testing.T) {
	m := pingRegistry()
	srv := &SubServer{
		Name:                    "parked",
		ConsecutivePingFailures: 4,
		PingRestartCount:        6,
		LastPingRestartAt:       time.Now(),
	}
	other := &SubServer{Name: "other", PingRestartCount: 3, LastPingRestartAt: time.Now()}
	m.Servers[srv.Name] = srv
	m.Servers[other.Name] = other

	m.ResetPingBackoff("parked")
	m.ResetPingBackoff("absent") // an unknown name is a no-op, not a panic

	if srv.ConsecutivePingFailures != 0 || srv.PingRestartCount != 0 || !srv.LastPingRestartAt.IsZero() {
		t.Errorf("state not cleared: failures=%d restarts=%d at=%v",
			srv.ConsecutivePingFailures, srv.PingRestartCount, srv.LastPingRestartAt)
	}
	if other.PingRestartCount != 3 {
		t.Errorf("another server's backoff was cleared: %d", other.PingRestartCount)
	}
}

func TestPingRestartBackoffSuppresses(t *testing.T) {
	buf := captureSlog(t)
	m := pingRegistry()
	clk := newFakeClock()
	m.clock = clk
	sess := failingSession(t)
	// S9: pinning exempts eviction, not health recovery — the backoff behaviour
	// must be identical for a pinned server.
	m.Config = &config.Config{PinnedServers: []string{"unpingable"}}
	srv := &SubServer{Name: "unpingable", DesiredState: StatusDisconnected}

	fail := func() { m.executePingWithSession(context.Background(), srv, sess) }

	fail()
	fail()
	fail() // third failure: restart #1, immediate
	if srv.PingRestartCount != 1 || !srv.LastPingRestartAt.Equal(clk.now) {
		t.Fatalf("restart #1 not stamped: count=%d at=%v want %v", srv.PingRestartCount, srv.LastPingRestartAt, clk.now)
	}

	fail() // inside the 30 s window: suppressed
	if srv.PingRestartCount != 1 {
		t.Fatalf("suppressed window restarted: count=%d, want 1", srv.PingRestartCount)
	}

	clk.now = clk.now.Add(31 * time.Second)
	fail() // window elapsed: restart #2
	if srv.PingRestartCount != 2 {
		t.Fatalf("restart #2 did not land: count=%d, want 2", srv.PingRestartCount)
	}

	clk.now = clk.now.Add(59 * time.Second)
	fail() // inside the 60 s window: suppressed
	if srv.PingRestartCount != 2 {
		t.Fatalf("second window not honoured: count=%d, want 2", srv.PingRestartCount)
	}

	clk.now = clk.now.Add(2 * time.Second)
	fail() // 61 s into the 60 s window: restart #3
	if srv.PingRestartCount != 3 {
		t.Fatalf("restart #3 did not land: count=%d, want 3", srv.PingRestartCount)
	}

	if out := buf.String(); !strings.Contains(out, "ping-restart suppressed") {
		t.Errorf("suppression not logged\n%s", out)
	}
}

func TestSessionCloseTimeoutFor(t *testing.T) {
	m := &WarmRegistry{}
	if got := m.sessionCloseTimeoutFor(nil); got != 5*time.Second {
		t.Errorf("nil process: timeout = %v, want 5s", got)
	}

	// The registry's own trivial child, started and reaped by this test (0010-MADR).
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	if got := m.sessionCloseTimeoutFor(cmd); got != 5*time.Second {
		t.Errorf("unregistered child: timeout = %v, want 5s", got)
	}

	exited := make(chan struct{})
	m.childExits.Store(cmd, exited)
	if got := m.sessionCloseTimeoutFor(cmd); got != 5*time.Second {
		t.Errorf("live child: timeout = %v, want 5s", got)
	}

	close(exited)
	if got := m.sessionCloseTimeoutFor(cmd); got != 500*time.Millisecond {
		t.Errorf("exited child: timeout = %v, want 500ms", got)
	}
}
