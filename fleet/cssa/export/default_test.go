package export

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// recordBytes is what a batch's records encode to, a comma between each.
func recordBytes(t *testing.T, p wire.ExportParams) int {
	t.Helper()
	n := 0
	for i := range p.Records {
		b, err := p.Records[i].Encode()
		if err != nil {
			t.Fatal(err)
		}
		n += len(b) + 1
	}
	return n
}

func exportedSeqs(ps []wire.ExportParams) []uint64 {
	var out []uint64
	for _, p := range ps {
		out = append(out, seqsOf(p)...)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// TestBatchSplitsAtEitherLimit is row W5's producer half: the exporter
// closes a batch at 256 records or at the frame minus the 4 KiB reserve,
// whichever comes first.
func TestBatchSplitsAtEitherLimit(t *testing.T) {
	t.Run("256 records", func(t *testing.T) {
		r := newRig(t, rigOptions{})
		r.connected(wire.ProfileDefault, 0)
		for i := range 300 {
			r.emit(gaugeRec(int64(i)))
		}
		r.advance(time.Second)
		r.col.waitFor(t, "300 records exported", func() bool {
			return len(exportedSeqs(decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport)))) == 300
		})
		ps := decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport))
		if len(ps[0].Records) != 256 {
			t.Errorf("FAIL the first batch holds %d records, want 256", len(ps[0].Records))
		}
		for i, p := range ps {
			if len(p.Records) > 256 {
				t.Errorf("FAIL batch %d holds %d records", i, len(p.Records))
			}
		}
	})
	t.Run("the frame minus the reserve", func(t *testing.T) {
		lim := defaultLimits()
		lim.MaxFrameBytes = 12 << 10
		r := newRig(t, rigOptions{limits: map[string]wire.Limits{wire.ProfileDefault: lim}})
		r.connected(wire.ProfileDefault, 0)
		for i := range 200 {
			r.emit(gaugeRec(int64(i)))
		}
		r.advance(time.Second)
		r.col.waitFor(t, "200 records exported", func() bool {
			return len(exportedSeqs(decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport)))) == 200
		})
		ps := decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport))
		if len(ps) < 2 {
			t.Errorf("FAIL 200 records in %d batch: the frame did not close one", len(ps))
		}
		for i, p := range ps {
			if n := recordBytes(t, p); n > lim.MaxFrameBytes-envelopeReserve {
				t.Errorf("FAIL batch %d holds %d record bytes, over the frame minus the reserve (%d)", i, n, lim.MaxFrameBytes-envelopeReserve)
			}
		}
	})
}

// TestOutboxFitsWindow is row D4: an outbox larger than the new session's
// dedup window is reduced at auth, the oldest batches dropped and their
// numbers reported as shed.
func TestOutboxFitsWindow(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.connected(wire.ProfileDefault, 0)
	r.col.setHold(wire.ProfileDefault, true)
	for i := range 50 {
		r.emit(gaugeRec(int64(i)))
	}
	r.advance(time.Second) // batch 1 (seq 0-49), sent and held
	for i := range 50 {
		r.emit(gaugeRec(int64(50 + i)))
	}
	r.advance(time.Second) // batch 2 (seq 50-99), in the outbox
	r.col.waitFor(t, "batch 1 at the collector", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) >= 1 })
	held := len(r.col.requests(wire.ProfileDefault, wire.MethodExport))
	lim := defaultLimits()
	lim.DedupWindowRecords = 60
	r.col.mu.Lock()
	r.col.limits[wire.ProfileDefault] = lim
	r.col.mu.Unlock()
	r.col.setHold(wire.ProfileDefault, false)
	m := r.tr.mark()
	r.lost(wire.ProfileDefault)
	r.advance(time.Second)
	r.connected(wire.ProfileDefault, m)
	r.emit(gaugeRec(100))
	r.advance(time.Second)
	r.col.waitFor(t, "seq 100 exported", func() bool {
		return slices.Contains(exportedSeqs(decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport)[held:])), 100)
	})
	after := decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport)[held:])
	if got := exportedSeqs(after); got[0] != 50 || len(got) != 51 {
		t.Errorf("FAIL after a window of 60 the session sent seqs %v..., %d of them; want 50 to 100", got[:min(3, len(got))], len(got))
	}
	shed := false
	for _, p := range after {
		for _, g := range p.Gaps {
			if g.From == 0 && g.To == 49 && g.Reason == reasonShed {
				shed = true
			}
		}
	}
	if !shed {
		t.Errorf("FAIL the dropped batch's numbers 0-49 were not reported as shed")
	}
}

// TestCoalesceOnlyUnsent is row D10: only unsent records coalesce, the
// replaced seq reported as superseded; a sent batch is replayed with the same
// records, seqs, gaps and catalogHash, and sentAt re-stamped.
func TestCoalesceOnlyUnsent(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.connected(wire.ProfileDefault, 0)
	r.col.setHold(wire.ProfileDefault, true)
	r.emit(sumRec(1))
	r.advance(time.Second) // batch A: seq 0, sent, held
	r.emit(sumRec(2))
	r.emit(sumRec(3)) // seq 1 coalesced into seq 2 while unsent
	r.advance(time.Second)
	r.col.waitFor(t, "batch A at the collector", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) >= 1 })
	first := decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport))
	if len(first) != 1 {
		t.Fatalf("FAIL %d exports before the replay, want 1", len(first))
	}
	r.col.setHold(wire.ProfileDefault, false)
	m := r.tr.mark()
	r.lost(wire.ProfileDefault)
	r.advance(time.Second)
	r.connected(wire.ProfileDefault, m)
	r.col.waitFor(t, "the replay and batch B", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) >= 3 })
	all := decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport))
	a, replay, b := first[0], all[1], all[2]
	if !slices.Equal(seqsOf(replay), seqsOf(a)) || replay.Records[0].Metric.Sum.Value != a.Records[0].Metric.Sum.Value ||
		replay.CatalogHash != a.CatalogHash || !slices.Equal(replay.Gaps, a.Gaps) {
		t.Errorf("FAIL the sent batch was rewritten on replay: %v value %v, want %v value %v",
			seqsOf(replay), replay.Records[0].Metric.Sum.Value, seqsOf(a), a.Records[0].Metric.Sum.Value)
	}
	if !replay.SentAt.After(a.SentAt) {
		t.Errorf("FAIL sentAt not re-stamped on replay: %v, first sent %v", replay.SentAt, a.SentAt)
	}
	if !slices.Equal(seqsOf(b), []uint64{2}) || b.Records[0].Metric.Sum.Value != cssa.IntNum(3) {
		t.Errorf("FAIL batch B is %v, want seq 2 with the latest total", seqsOf(b))
	}
	if !slices.Equal(b.Gaps, []wire.Gap{{From: 1, To: 1, Reason: reasonSuperseded}}) {
		t.Errorf("FAIL batch B reports %v, want seq 1 superseded", b.Gaps)
	}
}

// TestProducerReportsGapReasons is row W13's producer half: a coalesced seq
// and a shed range are each reported once, superseded and shed, in a batch
// whose bound lies above them and that carries none of their numbers (W17).
func TestProducerReportsGapReasons(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.connected(wire.ProfileDefault, 0)
	r.emit(gaugeRec(0)) // seq 0
	r.advance(time.Second)
	r.empty(wire.ProfileDefault)
	r.emit(sumRec(1)) // seq 1, superseded by seq 2
	r.emit(sumRec(2))
	for i := range 4200 { // the queue sheds once it holds 4,096 (row P14: no reserve on the default lane)
		r.emit(gaugeRec(int64(i)))
	}
	r.advance(time.Second)
	r.empty(wire.ProfileDefault)
	r.emit(gaugeRec(1)) // a later record, so a batch's bound lies above the shed range
	// Its seq is read from the ring: the exporter's own cssa.policy.changed
	// takes default-channel seqs too, since the queue passed high water (row
	// P11; 0046 PLAN, CS2 part (a) pass 5).
	high := lastDefaultSeq(t, r)
	r.advance(time.Second)
	r.col.waitFor(t, "the last record exported", func() bool {
		return slices.Contains(exportedSeqs(decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport))), high)
	})
	ps := decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport))
	reported := map[uint64]string{}
	for i, p := range ps {
		seqs := seqsOf(p)
		bound := slices.Max(seqs)
		for _, g := range p.Gaps {
			if g.To >= bound {
				t.Errorf("FAIL batch %d reports %d-%d at or above its bound %d", i, g.From, g.To, bound)
			}
			for s := g.From; s <= g.To; s++ {
				if slices.Contains(seqs, s) {
					t.Errorf("FAIL batch %d reports seq %d it carries", i, s)
				}
				if prev, again := reported[s]; again {
					t.Errorf("FAIL seq %d reported twice (%s, then %s)", s, prev, g.Reason)
				}
				reported[s] = g.Reason
			}
		}
	}
	if reported[1] != reasonSuperseded {
		t.Errorf("FAIL the coalesced seq 1 is reported as %q, want superseded", reported[1])
	}
	sent := exportedSeqs(ps)
	for s := uint64(0); s <= high; s++ {
		_, isGap := reported[s]
		if !isGap && !slices.Contains(sent, s) {
			t.Errorf("FAIL seq %d neither sent nor reported", s)
			break
		}
		if isGap && s != 1 && reported[s] != reasonShed {
			t.Errorf("FAIL seq %d reported as %q, want shed", s, reported[s])
			break
		}
	}
	if len(reported) < 2 {
		t.Errorf("FAIL no shed range reported (%d numbers reported)", len(reported))
	}
}

// TestIdleProducerStaysLive is row D11's producer half: an idle producer
// heartbeats at its declared interval, not at a fixed 30 s.
func TestIdleProducerStaysLive(t *testing.T) {
	r := newRig(t, rigOptions{interval: 5 * time.Second})
	r.connected(wire.ProfileDefault, 0)
	r.settle(wire.ProfileDefault)
	for i := 1; i <= 3; i++ {
		r.advance(5 * time.Second)
		if n := r.tr.count(wire.ProfileDefault, "send:"+wire.MethodHeartbeat); n != i {
			t.Fatalf("FAIL after %d s idle, %d heartbeats; want %d at the declared 5 s", 5*i, n, i)
		}
	}
	r.col.waitFor(t, "3 heartbeats", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodHeartbeat)) == 3 })
	for _, h := range r.col.requests(wire.ProfileDefault, wire.MethodHeartbeat) {
		if h.id != "" {
			t.Errorf("FAIL a heartbeat carries an id: it is a notification")
		}
	}
}

// TestAuthLimitsHeartbeatSeconds is row W14's producer half: the default
// session heartbeats at limits.heartbeatSeconds; the log session, whose
// heartbeatSeconds is 0, never heartbeats.
func TestAuthLimitsHeartbeatSeconds(t *testing.T) {
	r := newRig(t, rigOptions{logs: true, interval: 4 * time.Second})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	for range 3 {
		r.advance(4 * time.Second)
	}
	if n := r.tr.count(wire.ProfileDefault, "send:"+wire.MethodHeartbeat); n != 3 {
		t.Errorf("FAIL the default session sent %d heartbeats in 12 s, want 3 at heartbeatSeconds 4", n)
	}
	if n := r.tr.count(wire.ProfileLogs, "send:"+wire.MethodHeartbeat); n != 0 {
		t.Errorf("FAIL the log session sent %d heartbeats; its heartbeatSeconds is 0", n)
	}
}

// TestBusinessUnaffectedByTelemetry is row D9: with the collector answering
// nothing, Emit never blocks however full the exporter's queues are.
func TestBusinessUnaffectedByTelemetry(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.col.setHold(wire.ProfileDefault, true)
	r.col.setHold(wire.ProfileLogs, true)
	done := make(chan error, 1)
	go func() {
		for i := range 12000 {
			if err := r.e.Emit(context.Background(), gaugeRec(int64(i))); err != nil {
				done <- err
				return
			}
			if err := r.e.Emit(context.Background(), logRec(9, "x")); err != nil {
				done <- err
				return
			}
		}
		done <- nil
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("FAIL Emit returned %v", err)
		}
	case <-time.After(guard):
		t.Fatalf("FAIL Emit blocked behind the exporter's full queues")
	}
}
