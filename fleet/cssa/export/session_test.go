package export

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// waitSink waits until the sink holds a log body containing s.
func waitSink(t *testing.T, sink *memSink, s string) {
	t.Helper()
	deadline := time.Now().Add(guard)
	for time.Now().Before(deadline) {
		for _, b := range sink.bodies() {
			if strings.Contains(b, s) {
				return
			}
		}
		time.Sleep(time.Millisecond)
	}
	t.Fatalf("FAIL timed out waiting for a sink record containing %q", s)
}

// TestNoFallbackCarrier is row A8 (and Q12): an authentication failure
// falls back to no other carrier; local collection continues; Health reports
// upstream unavailable.
func TestNoFallbackCarrier(t *testing.T) {
	r := newRig(t, rigOptions{key: testKey(0x50)}) // the collector holds another key
	r.until(wire.ProfileDefault, "the failed attempt", func(l *lane) bool { return l.conn == nil && !l.retryAt.IsZero() })
	waitSink(t, r.sink, "could not be opened")
	if h := r.e.Health(); h.Upstream != cssa.UpstreamUnavailable {
		t.Errorf("FAIL Health.Upstream is %q after an authentication failure, want unavailable", h.Upstream)
	}
	r.emit(gaugeRec(1)) // local collection continues
	if recs, err := r.e.Stores(core.Mint()).Rings[core.ChannelDefault].Read(0, false, 10, nil); err != nil || len(recs.Records) == 0 {
		t.Errorf("FAIL the local ring holds nothing after an upstream failure: %v", err)
	}
	r.advance(time.Second)
	r.col.waitFor(t, "a second attempt", func() bool { return len(r.col.dials) >= 2 })
	r.col.mu.Lock()
	dials := slices.Clone(r.col.dials)
	r.col.mu.Unlock()
	for _, d := range dials {
		if d != "test-endpoint" {
			t.Errorf("FAIL the exporter dialled %q after an authentication failure; the only carrier is the endpoint", d)
		}
	}
	if n := r.col.sessionCount(wire.ProfileDefault); n != 0 {
		t.Errorf("FAIL %d sessions authenticated with the wrong key", n)
	}
}

// TestCSSACredentialCanaryAbsent is row A9's producer half: the credential's
// secret never appears in a diagnostic, a Health value or an error.
func TestCSSACredentialCanaryAbsent(t *testing.T) {
	r := newRig(t, rigOptions{key: testKey(0x50)})
	key := testKey(0x10) // the exporter's key: the canary
	r.until(wire.ProfileDefault, "the failed attempt", func(l *lane) bool { return l.conn == nil && !l.retryAt.IsZero() })
	waitSink(t, r.sink, "could not be opened")
	for range 3 {
		r.advance(time.Second)
	}
	canaries := []string{hex.EncodeToString(key), base64.RawURLEncoding.EncodeToString(key), string(key)}
	_, err := build(r.e, &cssa.ExporterOptions{Endpoint: "x", Credential: credential(t, key), ExpectedInterval: 3500 * time.Millisecond})
	texts := append(r.sink.bodies(), fmt.Sprintf("%+v", r.e.Health()), fmt.Sprint(err))
	for _, s := range texts {
		for _, c := range canaries {
			if strings.Contains(s, c) {
				t.Errorf("FAIL the credential's secret appears in %q", s)
			}
		}
	}
}

// TestCSSAProfileSelectionCredentialIndependent is row A14's client case: a
// hello result whose profiles are not the offer, even with a valid proof, is
// refused before auth; the offer itself is accepted.
func TestCSSAProfileSelectionCredentialIndependent(t *testing.T) {
	cases := []struct {
		name     string
		profiles []string
		auth     bool
	}{
		{"[] for [default]", []string{}, false},
		{"[default logs] for [default]", []string{wire.ProfileDefault, wire.ProfileLogs}, false},
		{"[logs] for [default]", []string{wire.ProfileLogs}, false},
		{"[default] for [default] (control)", []string{wire.ProfileDefault}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := newRig(t, rigOptions{noStart: true})
			r.col.helloProfiles = c.profiles
			r.start()
			r.col.waitFor(t, "the hello answered", func() bool { return r.col.sessionCount("alt-hello") >= 1 })
			r.col.mu.Lock()
			var s *session
			for _, x := range r.col.sessions {
				if x.profile == "alt-hello" {
					s = x
					break
				}
			}
			sentAuth := len(s.reqs) == 1 && s.reqs[0].method == wire.MethodAuth
			r.col.mu.Unlock()
			if sentAuth != c.auth {
				t.Errorf("FAIL result.profiles %v for an offer of [default]: auth sent = %v, want %v", c.profiles, sentAuth, c.auth)
			}
		})
	}
}

// TestShutdownOrdering is row X2's exporter case: during Shutdown the
// telemetry exporter's drain diagnostic bypasses the closed gate, is counted,
// and reaches the sinks and the log channel; the log exporter's own drain
// diagnostic reaches the sinks only.
func TestShutdownOrdering(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	for i := range 3 {
		r.emit(gaugeRec(int64(i)))
	}
	r.stop()
	<-r.done
	bodies := strings.Join(r.sink.bodies(), "\n")
	for _, want := range []string{"the default channel drained", "the logs channel drained"} {
		if !strings.Contains(bodies, want) {
			t.Errorf("FAIL the sinks did not receive %q", want)
		}
	}
	if got := len(exportedSeqs(decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport)))); got != 3 {
		t.Errorf("FAIL the drain exported %d of 3 queued records", got)
	}
	upstream := ""
	for _, a := range decodeAppends(t, r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend)) {
		for _, e := range a.Records {
			upstream += e.Body + "\n"
		}
	}
	if !strings.Contains(upstream, "the default channel drained") {
		t.Errorf("FAIL the telemetry exporter's drain diagnostic did not reach the log channel")
	}
	if strings.Contains(upstream, "the logs channel drained") {
		t.Errorf("FAIL the log exporter's own drain diagnostic was sent upstream")
	}
	if n := r.e.Health().DiagnosticBypass; n == 0 {
		t.Errorf("FAIL no diagnostic counted as bypassing the closed gate")
	}
	if err := r.e.Emit(context.Background(), gaugeRec(9)); err == nil {
		t.Errorf("FAIL Emit after Shutdown accepted")
	}
}
