package export

import (
	"errors"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// TestUpstreamIsDefaultSession is row D16 (full review F34; record pass 25):
// Health.Upstream is the default session's state. The log session's loss and
// reconnect leave it live while the default session is live; the default
// session's loss shows while the log session stays live.
func TestUpstreamIsDefaultSession(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	if h := r.e.Health(); h.Upstream != cssa.UpstreamLive {
		t.Fatalf("FAIL control: Upstream %q with both sessions live", h.Upstream)
	}
	// The collector records a log session after its auth reply; wait for it,
	// so the kill below finds it.
	r.col.waitFor(t, "the collector's log session", func() bool { return r.col.sessionCount(wire.ProfileLogs) == 1 })
	m := r.tr.mark()
	r.lost(wire.ProfileLogs)
	if h := r.e.Health(); h.Upstream != cssa.UpstreamLive {
		t.Errorf("FAIL Upstream %q after the log session was lost, the default session live", h.Upstream)
	}
	r.advance(time.Second) // the log session's backoff ends; it reconnects
	r.connected(wire.ProfileLogs, m)
	if h := r.e.Health(); h.Upstream != cssa.UpstreamLive {
		t.Errorf("FAIL Upstream %q after the log session reconnected, the default session live", h.Upstream)
	}
	r.lost(wire.ProfileDefault) // no time passes: the default session stays down
	h := r.e.Health()
	if h.Upstream != cssa.UpstreamConnecting && h.Upstream != cssa.UpstreamUnavailable {
		t.Errorf("FAIL Upstream %q with the default session down and the log session live", h.Upstream)
	}
}

// TestLastExportSuccessIsDefaultSession is row D18 (owner ruling, 2026-12-22,
// "Default session only (Recommended)"): with the default session down, the
// log session's acknowledged appends leave LastExportSuccess unchanged; the
// default session's next acknowledged batch sets it.
func TestLastExportSuccessIsDefaultSession(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.emit(gaugeRec(1))
	r.advance(time.Second)
	r.empty(wire.ProfileDefault)
	first := r.e.Health().LastExportSuccess
	if !first.Equal(r.fc.Now()) {
		t.Fatalf("FAIL control: LastExportSuccess %v after the default session's batch at %v", first, r.fc.Now())
	}
	m := r.tr.mark()
	r.lost(wire.ProfileDefault)
	// The default session's backoff is at least 50 ms (section 8); 40 ms
	// later it is still down.
	r.advance(40 * time.Millisecond)
	r.emit(logRec(cssa.LevelErrorNumber, "acknowledged on the log session"))
	r.settle(wire.ProfileLogs)
	r.col.waitFor(t, "the log append", func() bool { return len(r.appends()) >= 1 })
	r.empty(wire.ProfileLogs)
	def := r.lane(wire.ProfileDefault)
	def.mu.Lock()
	down := def.conn == nil
	def.mu.Unlock()
	if !down {
		t.Fatalf("FAIL the default session reconnected within 40 ms")
	}
	if got := r.e.Health().LastExportSuccess; !got.Equal(first) {
		t.Errorf("FAIL LastExportSuccess %v after a log append acknowledged with the default session down, want %v", got, first)
	}
	r.advance(time.Second) // the default session reconnects
	r.connected(wire.ProfileDefault, m)
	r.emit(gaugeRec(2))
	r.advance(time.Second)
	r.empty(wire.ProfileDefault)
	if got := r.e.Health().LastExportSuccess; !got.After(first) || !got.Equal(r.fc.Now()) {
		t.Errorf("FAIL LastExportSuccess %v after the default session's next batch at %v", got, r.fc.Now())
	}
}

// TestExpectedIntervalWholeSeconds is row D17 (full review F39; record pass
// 25): ExpectedInterval not a whole number of seconds, or outside 2-30, is
// ErrInvalid from New and attaches nothing; zero is the 10 s default; 2 s and
// 30 s are accepted.
func TestExpectedIntervalWholeSeconds(t *testing.T) {
	key := testKey(0x10)
	for _, iv := range []time.Duration{2500 * time.Millisecond, 10*time.Second + time.Nanosecond, time.Second, 31 * time.Second} {
		e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: t.TempDir(), Clock: newFakeClock()})
		if err != nil {
			t.Fatal(err)
		}
		x, err := New(e, &cssa.ExporterOptions{Endpoint: "test-endpoint", Credential: credential(t, key), ExpectedInterval: iv})
		if !errors.Is(err, cssa.ErrInvalid) || x != nil {
			t.Errorf("FAIL ExpectedInterval %v: exporter %v, err %v; want ErrInvalid", iv, x != nil, err)
		}
		if _, err := New(e, &cssa.ExporterOptions{Endpoint: "test-endpoint", Credential: credential(t, key)}); err != nil {
			t.Errorf("FAIL after ExpectedInterval %v was refused, a valid New on the engine: %v (an exporter was attached)", iv, err)
		}
		if err := e.Close(); err != nil {
			t.Fatal(err)
		}
	}
	for _, iv := range []time.Duration{2 * time.Second, 30 * time.Second} {
		e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: t.TempDir(), Clock: newFakeClock()})
		if err != nil {
			t.Fatal(err)
		}
		x, err := New(e, &cssa.ExporterOptions{Endpoint: "test-endpoint", Credential: credential(t, key), ExpectedInterval: iv})
		if err != nil || x == nil || x.interval != int(iv/time.Second) {
			t.Errorf("FAIL ExpectedInterval %v refused or changed: %v", iv, err)
		}
		if err := e.Close(); err != nil {
			t.Fatal(err)
		}
	}
	r := newRig(t, rigOptions{}) // ExpectedInterval zero
	r.connected(wire.ProfileDefault, 0)
	l := r.lane(wire.ProfileDefault)
	l.mu.Lock()
	hb := l.limits.HeartbeatSeconds // the fake collector echoes the hello's expectedIntervalSeconds
	l.mu.Unlock()
	if hb != 10 {
		t.Errorf("FAIL a zero ExpectedInterval said expectedIntervalSeconds %d at hello, want 10", hb)
	}
}
