package export

import (
	"context"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// ringBodies maps each log record's seq to its body, from the engine's log
// ring: the seq Emit assigned.
func ringBodies(t *testing.T, r *rig) map[uint64]string {
	t.Helper()
	p, err := r.e.Stores(core.Mint()).Rings[core.ChannelLogs].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := map[uint64]string{}
	for _, rr := range p.Records {
		rec, err := cssa.DecodeRecord(rr.Body)
		if err != nil {
			t.Fatal(err)
		}
		out[rec.Seq] = rec.Log.Body
	}
	return out
}

func (r *rig) appends() []wire.LogsAppendParams {
	return decodeAppends(r.t, r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend))
}

// checkSeqs fails unless record i of each append is the ring's seq firstSeq+i.
func checkSeqs(t *testing.T, r *rig) {
	t.Helper()
	bodies := ringBodies(t, r)
	for _, a := range r.appends() {
		for i, e := range a.Records {
			if want := bodies[a.FirstSeq+uint64(i)]; e.Body != want { //nolint:gosec // G115: a batch index
				t.Errorf("FAIL record %d of the append at firstSeq %d is %q; seq %d is %q", i, a.FirstSeq, e.Body, a.FirstSeq+uint64(i), want) //nolint:gosec // G115
			}
		}
	}
}

// TestLogBatchFlush is row W7: a log batch is flushed at 256 records, 64 KiB
// encoded or 200 ms, whichever comes first; an ERROR record flushes at once;
// record i has seq firstSeq+i.
func TestLogBatchFlush(t *testing.T) {
	t.Run("200 ms", func(t *testing.T) {
		r := newRig(t, rigOptions{logs: true})
		r.connected(wire.ProfileLogs, 0)
		for i := range 3 {
			r.emit(logRec(9, "b"+strconv.Itoa(i)))
		}
		r.settle(wire.ProfileLogs)
		r.fc.Advance(199 * time.Millisecond)
		r.settle(wire.ProfileLogs)
		if n := r.tr.count(wire.ProfileLogs, "send:"+wire.MethodLogsAppend); n != 0 {
			t.Errorf("FAIL %d appends before 200 ms", n)
		}
		r.fc.Advance(time.Millisecond)
		r.settle(wire.ProfileLogs)
		r.col.waitFor(t, "one append", func() bool { return len(r.appends()) == 1 })
		if a := r.appends()[0]; len(a.Records) != 3 {
			t.Errorf("FAIL the 200 ms flush carries %d records, want 3", len(a.Records))
		}
		checkSeqs(t, r)
	})
	t.Run("ERROR at once", func(t *testing.T) {
		r := newRig(t, rigOptions{logs: true})
		r.connected(wire.ProfileLogs, 0)
		r.emit(logRec(9, "i0"))
		r.emit(logRec(9, "i1"))
		r.emit(logRec(cssa.LevelErrorNumber, "e2"))
		r.settle(wire.ProfileLogs)
		if n := r.tr.count(wire.ProfileLogs, "send:"+wire.MethodLogsAppend); n != 1 {
			t.Fatalf("FAIL an ERROR record left %d appends sent with no time passed, want 1", n)
		}
		r.col.waitFor(t, "one append", func() bool { return len(r.appends()) == 1 })
		if a := r.appends()[0]; len(a.Records) != 3 {
			t.Errorf("FAIL the ERROR flush carries %d records, want 3", len(a.Records))
		}
		checkSeqs(t, r)
	})
	t.Run("256 records", func(t *testing.T) {
		r := newRig(t, rigOptions{logs: true})
		r.connected(wire.ProfileLogs, 0)
		for i := range 300 {
			r.emit(logRec(9, "n"+strconv.Itoa(i)))
		}
		r.settle(wire.ProfileLogs)
		r.col.waitFor(t, "one append", func() bool { return len(r.appends()) == 1 })
		if a := r.appends()[0]; len(a.Records) != 256 {
			t.Errorf("FAIL the first append carries %d records, want 256", len(a.Records))
		}
		r.advance(logFlush)
		r.col.waitFor(t, "two appends", func() bool { return len(r.appends()) == 2 })
		checkSeqs(t, r)
	})
	t.Run("64 KiB", func(t *testing.T) {
		r := newRig(t, rigOptions{logs: true})
		r.connected(wire.ProfileLogs, 0)
		body := strings.Repeat("x", 1000)
		for i := range 100 {
			r.emit(logRec(9, body+strconv.Itoa(i)))
		}
		r.settle(wire.ProfileLogs)
		r.col.waitFor(t, "an append", func() bool { return len(r.appends()) >= 1 })
		r.advance(logFlush)
		r.col.waitFor(t, "100 records", func() bool {
			n := 0
			for _, a := range r.appends() {
				n += len(a.Records)
			}
			return n == 100
		})
		for i, q := range r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend) {
			if len(q.params) > logBatchBytes {
				t.Errorf("FAIL append %d encodes to %d bytes, over 64 KiB", i, len(q.params))
			}
		}
		if n := len(r.appends()[0].Records); n >= 100 {
			t.Errorf("FAIL 100 records of 1 KiB in one append")
		}
		checkSeqs(t, r)
	})
}

// emitAsync emits in a goroutine and reports whether Emit returned.
func emitAsync(r *rig, rec cssa.Record) <-chan error {
	done := make(chan error, 1)
	go func() { done <- r.e.Emit(context.Background(), rec) }()
	return done
}

// TestLogPipelineWindow is row W8: at most 4 appends in flight; no fifth is
// sent; Emit never blocks while the window is full.
func TestLogPipelineWindow(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileLogs, 0)
	r.col.setHold(wire.ProfileLogs, true)
	for i := range 6 {
		select {
		case err := <-emitAsync(r, logRec(cssa.LevelErrorNumber, "e"+strconv.Itoa(i))):
			if err != nil {
				t.Fatal(err)
			}
		case <-time.After(guard):
			t.Fatalf("FAIL Emit blocked with %d appends in flight", r.tr.count(wire.ProfileLogs, "send:"+wire.MethodLogsAppend))
		}
		r.settle(wire.ProfileLogs)
	}
	if n := r.tr.count(wire.ProfileLogs, "send:"+wire.MethodLogsAppend); n != 4 {
		t.Errorf("FAIL %d appends sent with every reply held, want 4 (section 6)", n)
	}
	r.col.release(wire.ProfileLogs, 1)
	r.col.waitFor(t, "a fifth append after one reply", func() bool { return len(r.appends()) == 5 })
}

// TestLogPartialRejectionNotRetried is row W9: rejected records are named
// and never retried, the rest accepted; a retryable error replays the
// unacknowledged batch unchanged.
func TestLogPartialRejectionNotRetried(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileLogs, 0)
	r.col.mu.Lock()
	r.col.reject[1] = true
	r.col.mu.Unlock()
	for i := range 3 {
		r.emit(logRec(9, "r"+strconv.Itoa(i)))
	}
	r.advance(logFlush)
	// The reply settles the batch, and the exporter's diagnostic of the
	// rejection, a log record too, is queued.
	r.until(wire.ProfileLogs, "the rejection's reply", func(l *lane) bool { return len(l.outbox) == 0 && len(l.queue) == 1 })
	r.advance(logFlush) // the exporter's own diagnostic of the rejection, a log record too
	r.empty(wire.ProfileLogs)
	r.col.mu.Lock()
	r.col.busyOnce[wire.ProfileLogs] = true
	r.col.mu.Unlock()
	r.emit(logRec(9, "r3"))
	r.advance(logFlush)
	r.until(wire.ProfileLogs, "the busy reply", func(l *lane) bool { return len(l.outbox) == 1 && !l.outbox[0].inflight })
	r.advance(100 * time.Millisecond) // the busy reply's retryAfterMs
	r.empty(wire.ProfileLogs)
	as := r.appends()
	sent := map[uint64]int{}
	for _, a := range as {
		for i := range a.Records {
			sent[a.FirstSeq+uint64(i)]++ //nolint:gosec // G115: a batch index
		}
	}
	if sent[1] != 1 {
		t.Errorf("FAIL the rejected seq 1 was sent %d times", sent[1])
	}
	if len(as) < 3 {
		t.Fatalf("FAIL %d appends, want the first, the busy one and its replay", len(as))
	}
	busy, replay := as[len(as)-2], as[len(as)-1]
	if busy.FirstSeq != replay.FirstSeq || len(busy.Records) != len(replay.Records) || busy.Records[0].Body != replay.Records[0].Body {
		t.Errorf("FAIL the busy batch was not replayed unchanged: %d/%d, then %d/%d", busy.FirstSeq, len(busy.Records), replay.FirstSeq, len(replay.Records))
	}
}

// TestLogGapsOnlyAppend is row W15's producer half: after a trailing shed,
// with nothing else to send, a gaps-only append carries the report, firstSeq
// the next unsent seq, on the 200 ms timer.
func TestLogGapsOnlyAppend(t *testing.T) {
	lim := defaultLimits()
	lim.MaxOutboxRecords = 256
	r := newRig(t, rigOptions{logs: true, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
	r.connected(wire.ProfileLogs, 0)
	r.col.setHold(wire.ProfileLogs, true)
	const n = 4200
	for i := range n {
		r.emit(logRec(9, "s"+strconv.Itoa(i)))
	}
	r.settle(wire.ProfileLogs)
	r.col.setHold(wire.ProfileLogs, false)
	r.col.release(wire.ProfileLogs, -1)
	for range 30 {
		r.advance(logFlush)
	}
	r.empty(wire.ProfileLogs)
	// The outbox can empty before the lane's next pass starts the gaps-only
	// timer; the final advance must find it started (row W15, record pass
	// 26), as W11's test waits for the reply. A timer that has already fired
	// has sent the report: no shed range is pending (0046 PLAN, CS2 part (a)
	// pass 5, deviation: the gapsSince wait alone hung 8 of 300 runs).
	r.until(wire.ProfileLogs, "the gaps-only timer", func(l *lane) bool { return !l.gapsSince.IsZero() || len(l.gaps) == 0 })
	r.advance(logFlush)
	r.empty(wire.ProfileLogs)
	as := r.appends()
	last := as[len(as)-1]
	if len(last.Records) != 0 || len(last.Gaps) == 0 {
		t.Fatalf("FAIL the last append carries %d records and %d gaps; want a gaps-only append", len(last.Records), len(last.Gaps))
	}
	if last.FirstSeq != n {
		t.Errorf("FAIL the gaps-only append's firstSeq is %d, want the next unsent seq %d", last.FirstSeq, n)
	}
	for _, g := range last.Gaps {
		if g.To >= last.FirstSeq || g.Reason != reasonShed {
			t.Errorf("FAIL gaps-only range %d-%d %s", g.From, g.To, g.Reason)
		}
	}
	if last.Gaps[len(last.Gaps)-1].To != n-1 {
		t.Errorf("FAIL the trailing shed ends at %d, want %d", last.Gaps[len(last.Gaps)-1].To, n-1)
	}
}

// TestLogEntryCorrelationMembers is row W16: a forwarded log record keeps
// parentSpanId, sessionId and operationId.
func TestLogEntryCorrelationMembers(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileLogs, 0)
	rec := logRec(cssa.LevelErrorNumber, "correlated")
	rec.TraceID, rec.SpanID, rec.ParentSpanID = strings.Repeat("1", 32), strings.Repeat("2", 16), strings.Repeat("3", 16)
	rec.SessionID, rec.OperationID = "session-7", "operation-9"
	r.emit(rec)
	r.settle(wire.ProfileLogs)
	r.col.waitFor(t, "one append", func() bool { return len(r.appends()) == 1 })
	e := r.appends()[0].Records[0]
	if e.ParentSpanID != rec.ParentSpanID || e.SessionID != rec.SessionID || e.OperationID != rec.OperationID {
		t.Errorf("FAIL the entry carries parentSpanId %q, sessionId %q, operationId %q", e.ParentSpanID, e.SessionID, e.OperationID)
	}
}

// TestLogProfileSeparateSession is row W6's producer half: log records go on
// their own session, opened with profiles ["logs"]; the default session
// carries none.
func TestLogProfileSeparateSession(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.emit(gaugeRec(1))
	r.emit(logRec(cssa.LevelErrorNumber, "to the log session"))
	r.advance(time.Second)
	r.col.waitFor(t, "an append on the log session", func() bool { return len(r.appends()) == 1 })
	r.col.waitFor(t, "an export", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) == 1 })
	if n := len(r.col.requests(wire.ProfileDefault, wire.MethodLogsAppend)); n != 0 {
		t.Errorf("FAIL %d log appends on the default session", n)
	}
	if n := r.col.sessionCount(wire.ProfileLogs); n != 1 {
		t.Errorf("FAIL %d sessions with profile logs, want 1", n)
	}
}

// TestLogBurstDoesNotDelayTelemetry is row W11: a 10,000-record log burst,
// its session's replies held, does not delay the default session's exports
// or heartbeats.
func TestLogBurstDoesNotDelayTelemetry(t *testing.T) {
	r := newRig(t, rigOptions{logs: true, interval: 2 * time.Second})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.col.setHold(wire.ProfileLogs, true)
	for i := range 10000 {
		r.emit(logRec(9, "burst"+strconv.Itoa(i)))
	}
	for i := range 5 {
		r.emit(gaugeRec(int64(i)))
		r.advance(time.Second)
		r.col.waitFor(t, "an export each second", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) == i+1 })
		// The export's reply is read before the clock moves on, so the
		// heartbeat rule (no request in flight) never sees this one in flight
		// (0046 PLAN, Deviation 2 of Phase CS2, pass 4 step 4).
		r.until(wire.ProfileDefault, "the export's reply", func(l *lane) bool { return len(l.outbox) == 0 })
	}
	r.advance(2 * time.Second)
	if n := r.tr.count(wire.ProfileDefault, "send:"+wire.MethodHeartbeat); n == 0 {
		t.Errorf("FAIL no heartbeat on the idle default session during the burst")
	}
	if n := len(r.col.requests(wire.ProfileDefault, wire.MethodLogsAppend)); n != 0 {
		t.Errorf("FAIL %d log appends on the default session", n)
	}
}

// TestLogStormReservations is row P1's producer half: during a log storm the
// catalog and control traffic keep their own budget: a new descriptor is put,
// and its sample exported, on the default session.
func TestLogStormReservations(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.col.setHold(wire.ProfileLogs, true)
	for i := range 10000 {
		r.emit(logRec(9, "storm"+strconv.Itoa(i)))
	}
	puts := len(r.col.requests(wire.ProfileDefault, wire.MethodCatalogPut))
	if err := r.e.Register(context.Background(), cssa.Catalog{Descriptors: []cssa.Descriptor{
		{ID: "svc.new", Name: "svc.new", Instrument: "gauge", Unit: "1", ValueType: "int"}}}); err != nil {
		t.Fatal(err)
	}
	n := cssa.IntNum(7)
	r.emit(cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.new", Gauge: &cssa.GaugePoint{Value: &n}}})
	r.advance(time.Second)
	r.col.waitFor(t, "the new descriptor's sample exported", func() bool {
		for _, p := range decodeExports(t, r.col.requests(wire.ProfileDefault, wire.MethodExport)) {
			for _, rec := range p.Records {
				if rec.Metric != nil && rec.Metric.DescriptorID == "svc.new" {
					return true
				}
			}
		}
		return false
	})
	ps := r.col.requests(wire.ProfileDefault, wire.MethodCatalogPut)
	if len(ps) <= puts || !strings.Contains(string(ps[len(ps)-1].params), "svc.new") {
		t.Errorf("FAIL the new descriptor was not put during the storm")
	}
	_ = slices.Contains[[]int]
}
