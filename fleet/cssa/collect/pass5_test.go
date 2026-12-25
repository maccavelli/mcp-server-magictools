package collect

import (
	"context"
	jsonv2 "encoding/json/v2"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// callAs calls method on cl and decodes its result into T; the reply is
// returned for its error.
func callAs[T any](t *testing.T, cl *client, method string, params any) (T, message) {
	t.Helper()
	var res T
	m, _, err := cl.call(method, params)
	if err != nil {
		t.Fatalf("%s: %v", method, err)
	}
	if m.Result != nil {
		if err := jsonv2.Unmarshal(m.Result, &res, jsonv2.RejectUnknownMembers(true)); err != nil {
			t.Fatalf("%s result: %v", method, err)
		}
	}
	return res, m
}

// levelAt is level's record at t0 + sec seconds.
func levelAt(seq uint64, k string, sec int, v int64) cssa.Record {
	r := level(seq, k, v)
	r.Time = t0.Add(time.Duration(sec) * time.Second)
	return r
}

// exportAt sends rs from instance in a batch whose sentAt is sent.
func exportAt(t *testing.T, cl *client, instance string, sent time.Time, rs ...cssa.Record) wire.ExportResult {
	t.Helper()
	p := exportOf(instance, "alpha", rs...)
	p.SentAt = sent
	return exportParams(t, cl, p)
}

// levelPoints reads alpha's svc.level values over the last 10 minutes.
func levelPoints(t *testing.T, r *rig) []query.Point {
	t.Helper()
	res, err := r.c.Reader().Series(context.Background(), query.SeriesQuery{Source: "alpha", DescriptorID: "svc.level",
		Transform: query.TransformValue, WindowSeconds: 600, GroupBy: []string{"k"}})
	if err != nil {
		t.Fatalf("series read: %v", err)
	}
	var out []query.Point
	for _, s := range res.Series {
		out = append(out, s.Points...)
	}
	return out
}

// TestClockSkew is row D7 (record pass 36): a batch whose sentAt is 10 s
// ahead of its receive time is skewed: each record reads with skewed true
// and its time as sent, and its gauge's point is placed at the receive time.
// A batch exactly 5 s off is not flagged.
func TestClockSkew(t *testing.T) {
	r, _, cl := prodRig(t)
	r.fc.Advance(time.Minute)
	recv := r.fc.Now()
	exportAt(t, cl, instA, recv.Add(10*time.Second), levelAt(1, "a", 0, 7))
	sr := storedOf(t, r, 1)
	if sr == nil || !sr.Skewed || !sr.Time.Equal(t0) {
		t.Fatalf("FAIL a record of a batch 10 s ahead: %+v, want skewed true and its time as sent (%v)", sr, t0)
	}
	if p := levelPoints(t, r); len(p) != 1 || !p[0].Time.Equal(recv) {
		t.Errorf("FAIL the skewed gauge's point: %+v, want one point at the receive time %v", p, recv)
	}
	exportAt(t, cl, instA, recv.Add(-5*time.Second), levelAt(2, "b", 60, 1))
	if sr := storedOf(t, r, 2); sr == nil || sr.Skewed {
		t.Errorf("FAIL a batch exactly 5 s off: %+v, want not skewed", sr)
	}
}

// TestReplayedOutboxNotSkewed is row D7's replay (record pass 36): records
// whose time is 2 min old, in a batch whose sentAt is the receive time, are
// not flagged, and their samples are placed by their own time.
func TestReplayedOutboxNotSkewed(t *testing.T) {
	r, _, cl := prodRig(t)
	r.fc.Advance(2 * time.Minute)
	exportAt(t, cl, instA, r.fc.Now(), levelAt(1, "a", 0, 7))
	if sr := storedOf(t, r, 1); sr == nil || sr.Skewed {
		t.Errorf("FAIL a replayed record 2 min old: %+v, want not skewed", sr)
	}
	if p := levelPoints(t, r); len(p) != 1 || !p[0].Time.Equal(t0) {
		t.Errorf("FAIL the replayed gauge's point: %+v, want it placed at its own time %v", p, t0)
	}
}

// TestLateSamples is row D8's wire leg (record pass 36): a cumulative sum at
// 10 at 100 s, a late 12 at 85 s and 20 at 120 s in one export: all three
// accepted and stored, and the increase from 100 s to 120 s is 10.
func TestLateSamples(t *testing.T) {
	r, _, cl := prodRig(t)
	r.fc.Advance(120 * time.Second)
	at := func(seq uint64, sec int, v int64) cssa.Record {
		h := hits(seq, v)
		h.Time = t0.Add(time.Duration(sec) * time.Second)
		return h
	}
	res := exportAt(t, cl, instA, r.fc.Now(), at(1, 100, 10), at(2, 85, 12), at(3, 120, 20))
	if len(res.Accepted) != 1 || res.Accepted[0] != (wire.SeqRange{1, 3}) || len(res.Rejected) != 0 {
		t.Errorf("FAIL the dispositions: %+v, want 1 to 3 accepted (a late sample is stored)", res)
	}
	if sr := storedOf(t, r, 2); sr == nil || sr.Metric == nil || sr.Metric.Sum.Value.Float() != 12 {
		t.Errorf("FAIL the late sample in the ring: %+v, want stored as sent", sr)
	}
	inc, err := r.c.Reader().Series(context.Background(), query.SeriesQuery{Source: "alpha", DescriptorID: "svc.hits",
		Transform: query.TransformIncrease, WindowSeconds: 3600})
	if err != nil || len(inc.Series) != 1 || len(inc.Series[0].Points) != 1 || *inc.Series[0].Points[0].Value != 10 {
		t.Errorf("FAIL the increase from 100 s to 120 s: %+v %v, want 10", inc, err)
	}
}

// snapshotJSON is a snapshot's elements, each as JSON, by position.
func snapshotJSON(t *testing.T, els []wire.StoredRecord) map[uint64]string {
	t.Helper()
	out := map[uint64]string{}
	for _, el := range els {
		b, err := jsonv2.Marshal(el)
		if err != nil {
			t.Fatal(err)
		}
		out[el.Position] = string(b)
	}
	return out
}

// TestSnapshotStoredRecords is row S35's wire leg (record pass 36):
// cssa.snapshot.get answers state[] and latest[] with A.2 stored records,
// each equal to cssa.records.read's record at its position; kinds selects
// them; they outlive their ring's eviction; a late sample leaves latest[]
// unchanged; a skewed batch's element reads skewed; a tombstone is the
// entity's element; an exited instance's series leaves after D12's sweep.
func TestSnapshotStoredRecords(t *testing.T) {
	r, p, cl := prodRig(t)
	rd, _ := r.session(readerHello(r.reader()))
	snap := func(cl *client, kinds ...string) wire.SnapshotGetResult {
		t.Helper()
		s, m := callAs[wire.SnapshotGetResult](t, cl, wire.MethodSnapshotGet, wire.SnapshotGetParams{Kinds: kinds})
		if m.Error != nil {
			t.Fatalf("FAIL cssa.snapshot.get: %+v", m.Error)
		}
		return s
	}
	exportAt(t, cl, instA, r.fc.Now(), stateRec(1, "p", 1, t0, `{"peer":"a","status":"connecting"}`), levelAt(2, "a", 0, 1),
		levelAt(3, "a", 1, 2), stateRec(4, "p", 2, t0.Add(2*time.Second), `{"peer":"a","status":"connected"}`), levelAt(5, "a", 2, 3))
	s := snap(rd)
	if len(s.State) != 1 || s.State[0].State == nil || s.State[0].State.Revision != 2 {
		t.Fatalf("FAIL state[]: %+v, want one element, the second revision", s.State)
	}
	if len(s.Latest) != 1 || s.Latest[0].Metric == nil || s.Latest[0].Metric.Gauge.Value.Float() != 3 {
		t.Fatalf("FAIL latest[]: %+v, want one element, the newest sample 3", s.Latest)
	}
	page, m := callAs[wire.RecordsReadResult](t, rd, wire.MethodRecordsRead, wire.RecordsReadParams{Source: "alpha", Channel: core.ChannelDefault, Limit: 500})
	if m.Error != nil {
		t.Fatal(m.Error)
	}
	read := snapshotJSON(t, page.Records)
	before := snapshotJSON(t, append(append([]wire.StoredRecord{}, s.State...), s.Latest...))
	for pos, el := range before {
		if read[pos] != el {
			t.Errorf("FAIL the element at position %d: %s, want records.read's record %s", pos, el, read[pos])
		}
	}
	if k := snap(rd, "state"); len(k.State) != 1 || len(k.Latest) != 0 {
		t.Errorf("FAIL kinds [state]: %d state, %d latest; want 1 and 0", len(k.State), len(k.Latest))
	}
	// Evicted from the ring, the elements still answer.
	r.c.sourceStores()[0].Rings[core.ChannelDefault].Trim(math.MaxInt32)
	s = snap(rd)
	if after := snapshotJSON(t, append(append([]wire.StoredRecord{}, s.State...), s.Latest...)); len(after) != len(before) {
		t.Errorf("FAIL after the ring evicted the records: %v, want %v", after, before)
	} else {
		for pos, el := range before {
			if after[pos] != el {
				t.Errorf("FAIL after the eviction, position %d: %s, want %s", pos, after[pos], el)
			}
		}
	}
	// A late sample (row D8) leaves latest[] unchanged.
	exportAt(t, cl, instA, r.fc.Now(), levelAt(6, "a", -100, 9))
	if s := snap(rd); len(s.Latest) != 1 || s.Latest[0].Metric.Gauge.Value.Float() != 3 {
		t.Errorf("FAIL latest[] after a late sample: %+v, want the sample 3 kept", s.Latest)
	}
	// A skewed batch's element reads skewed (row D7).
	r.fc.Advance(10 * time.Second)
	exportAt(t, cl, instA, r.fc.Now().Add(10*time.Second), levelAt(7, "a", 3, 4))
	if s := snap(rd); len(s.Latest) != 1 || s.Latest[0].Metric.Gauge.Value.Float() != 4 || !s.Latest[0].Skewed {
		t.Errorf("FAIL latest[] after a skewed batch: %+v, want the sample 4, skewed", s.Latest)
	}
	// A tombstone is the entity's element.
	tomb := stateRec(8, "p", 3, t0.Add(4*time.Second), "null")
	tomb.State.Tombstone = true
	exportAt(t, cl, instA, r.fc.Now(), tomb)
	if s := snap(rd); len(s.State) != 1 || !s.State[0].State.Tombstone || s.State[0].State.Revision != 3 {
		t.Errorf("FAIL state[] after a tombstone: %+v, want the tombstone, revision 3", s.State)
	}
	// An exited instance's series leaves after D12's sweep.
	r.revoke(p.id)
	pb := r.producer("alpha")
	clB, _ := r.session(producerHello(pb, wire.ProfileDefault, instB))
	putCatalog(t, clB)
	exportAt(t, clB, instB, r.fc.Now(), levelAt(1, "b", 14, 5))
	r.fc.Advance(time.Hour + 10*time.Second)
	rd2, _ := r.session(readerHello(r.reader()))
	for _, el := range snap(rd2).Latest {
		if el.InstanceID == instA {
			t.Errorf("FAIL an exited instance's series in latest[] after its hour: %+v", el)
		}
	}
}

// TestNamedSeriesReadStoredHashWire is row S36's wire leg (record pass 36):
// cssa.series.read naming the source after a respawn's put replaced the
// gauge with a sum, before the new instance's first record, reads instance
// 1's series as the gauge it was stored as.
func TestNamedSeriesReadStoredHashWire(t *testing.T) {
	r, pa, cl := prodRig(t)
	exportAt(t, cl, instA, r.fc.Now(), levelAt(1, "a", -20, 1), levelAt(2, "a", -10, 2))
	r.revoke(pa.id)
	pb := r.producer("alpha")
	clB, _ := r.session(producerHello(pb, wire.ProfileDefault, instB))
	asSum := levelDesc
	asSum.Instrument, asSum.Monotonic = "sum", true
	cat := testCatalog()
	cat.Descriptors = []cssa.Descriptor{hitsDesc, asSum}
	if m, _, err := clB.call(wire.MethodCatalogPut, cat); err != nil || m.Error != nil {
		t.Fatalf("instance 2's put: %+v %v", m, err)
	}
	rd, _ := r.session(readerHello(r.reader()))
	res, m := seriesWire(t, rd, wire.SeriesReadParams{Source: "alpha", DescriptorID: "svc.level", Transform: "value", WindowSeconds: 60})
	if m.Error != nil || len(res.Series) != 1 {
		t.Fatalf("FAIL the named read: %+v %+v, want instance 1's series", res, m.Error)
	}
	if p := res.Series[0].Points; len(p) != 2 || p[0].Value == nil || p[1].Value == nil || *p[0].Value != 1 || *p[1].Value != 2 {
		t.Errorf("FAIL instance 1's gauge by name: %+v, want its two points 1 and 2", p)
	}
}

// activeTimers counts the fake clock's armed timers.
func (f *fakeClock) activeTimers() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	n := 0
	for _, t := range f.timers {
		if t.active {
			n++
		}
	}
	return n
}

// TestIdleControlClosed is row A40 (record pass 36): two control sessions of
// one credential open at 0 s; at 40 s one sends cssa.control.setLevel and a
// third is refused 3001 busy (A21); at 60 s the silent one reads
// cssa.closing idle, then the close, and the other is kept; a third control
// session is then admitted; at 100 s the second is closed the same way.
func TestIdleControlClosed(t *testing.T) {
	checks := make(chan bool, 64)
	ended := make(chan struct{}, 64)
	r := newRig(t, func(c *Collector) {
		c.idleChecked = func(closed bool) { checks <- closed }
		c.onEnd = func() { ended <- struct{}{} }
	})
	h := readerHello(r.control())
	armed := r.fc.activeTimers()
	a, _ := r.session(h)
	b, _ := r.session(h)
	if n := r.fc.activeTimers() - armed; n != 2 {
		t.Fatalf("FAIL %d idle timers for two control sessions, want 2", n)
	}
	r.fc.Advance(40 * time.Second)
	if !b.alive(wire.MethodControlSetLevel, map[string]any{}) {
		t.Fatalf("FAIL the second control session closed at 40 s")
	}
	if out := r.dial().handshake(h); out.err == nil || out.err.Code != int(cssa.CodeBusy) {
		t.Fatalf("FAIL a third control session at 40 s: %+v, want 3001 busy", out)
	}
	<-ended                        // the refused connection
	r.fc.Advance(20 * time.Second) // 60 s: a has sent nothing since its auth
	closed := 0
	for range 2 {
		if <-checks {
			closed++
		}
	}
	if closed != 1 {
		t.Fatalf("FAIL %d control sessions closed idle at 60 s, want 1 (the silent one)", closed)
	}
	expectClosing(t, "the silent control session", a, "idle")
	<-ended                        // its session has left the table
	r.session(h)                   // a third control session, admitted: the slot was freed
	r.fc.Advance(40 * time.Second) // 100 s: b's last frame was at 40 s
	if !<-checks {
		t.Fatalf("FAIL the second control session kept at 100 s, 60 s after its last frame")
	}
	expectClosing(t, "the second control session", b, "idle")
}

// TestLogsAppendSeqBound is row W18 (record pass 36): a cssa.logs.append
// whose last seq would be over A.1's bound, or a gaps-only append whose
// firstSeq is over it, is 3005 at /firstSeq with nothing stored; one whose
// last seq is exactly the bound is accepted.
func TestLogsAppendSeqBound(t *testing.T) {
	r, p, _ := prodRig(t)
	lc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	bound := uint64(cssa.IJSONMax)
	send := func(first uint64, n int, gaps []wire.Gap) message {
		t.Helper()
		m, _, err := lc.call(wire.MethodLogsAppend, wire.LogsAppendParams{FirstSeq: first, SentAt: r.fc.Now(),
			Scopes: []cssa.Scope{{Name: "app"}}, Records: logEntries(n), Gaps: gaps})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	refused := func(name string, m message) {
		t.Helper()
		var d wire.ErrorData
		if code(m) != int(cssa.CodeInvalidRecord) || jsonv2.Unmarshal(m.Error.Data, &d) != nil || d.Path != "/firstSeq" {
			t.Errorf("FAIL %s: %+v, want 3005 at /firstSeq", name, m)
		}
	}
	if m := send(bound, 1, nil); m.Error != nil {
		t.Errorf("FAIL one record at the bound: %+v, want accepted", m.Error)
	}
	refused("two records from the bound", send(bound, 2, nil))
	refused("two records from 2^64-1", send(math.MaxUint64, 2, nil))
	refused("a gaps-only append at 2^53", send(bound+1, 0, []wire.Gap{{From: 0, To: 0, Reason: "shed"}}))
	logs := records(t, r, "alpha", core.ChannelLogs)
	if len(logs.Records) != 1 || logs.Records[0].Seq == nil || *logs.Records[0].Seq != bound {
		t.Errorf("FAIL the logs ring: %+v, want the one record at the bound (none at seq 0)", logs.Records)
	}
}

// expiryLeg is row D12's expiry leg of TestRespawnContinuity (record pass
// 36): instance 1's series still reads 59 min after its last record and is
// in the snapshot; at 60 min 10 s it is gone, with its window, and the kept
// descriptor of the hash only it named; instance 2's series, silent for the
// same hour, stays.
func expiryLeg(t *testing.T, r *rig, oldHash string) {
	t.Helper()
	held := func() (old, cur bool, st *core.Stores) {
		st = r.c.sourceStores()[0]
		for _, si := range st.Series() {
			old = old || si.InstanceID == instA
			cur = cur || si.InstanceID == instB
		}
		return old, cur, st
	}
	r.fc.Advance(59 * time.Minute)
	old, _, st := held()
	_, kept := st.DescriptorAt("svc.level", oldHash)
	snap, err := r.c.Reader().Snapshot(context.Background(), query.SnapshotQuery{})
	inSnap := false
	for _, el := range snap.Latest {
		inSnap = inSnap || el.InstanceID == instA
	}
	if !old || !kept || err != nil || !inSnap {
		t.Fatalf("FAIL at 59 min: instance 1's series held %v, its descriptor kept %v, in the snapshot %v (%v)", old, kept, inSnap, err)
	}
	// Record pass 37: the swept windows' bytes come back to the budget.
	windows := 0
	for _, k := range st.Windows.Keys() {
		if strings.Contains(k, "|"+instA+"|") {
			windows++
		}
	}
	usedBefore := st.Windows.Used()
	if windows != 1 || usedBefore <= 0 {
		t.Fatalf("FAIL at 59 min: %d windows of instance 1, %d bytes charged; want its one gauge window charged", windows, usedBefore)
	}
	r.fc.Advance(70 * time.Second)
	old, cur, st := held()
	if got, want := st.Windows.Used(), usedBefore-window.SeriesCost(window.Spec{Kind: window.Gauge}); got != want {
		t.Errorf("FAIL the window bytes after the sweep: %d, want %d (instance 1's gauge window given back)", got, want)
	}
	if old {
		t.Errorf("FAIL instance 1's series held at 60 min 10 s, want swept")
	}
	if !cur {
		t.Errorf("FAIL instance 2's series swept: a current instance's series are never swept")
	}
	for _, k := range st.Windows.Keys() {
		if strings.Contains(k, "|"+instA+"|") {
			t.Errorf("FAIL instance 1's window %q kept after the sweep", k)
		}
	}
	if _, ok := st.DescriptorAt("svc.level", oldHash); ok {
		t.Errorf("FAIL the descriptor of a hash only instance 1 named kept after the sweep")
	}
}

// TestGatewayCapCountsLatest is row S35's part of D27 (record pass 36): the
// gateway's total counts the sources' kept latest records (LatestBytes), so
// a total they take over trims the rings, and a ring's trim drops no kept
// record.
func TestGatewayCapCountsLatest(t *testing.T) {
	r, _, cl := prodRig(t)
	exportAt(t, cl, instA, r.fc.Now(), levelAt(1, "a", 0, 1), levelAt(2, "b", 0, 2), levelAt(3, "c", 0, 3))
	stores := r.c.sourceStores()
	lb := latestBytes(stores)
	if lb <= 0 {
		t.Fatalf("FAIL LatestBytes %d with three series kept", lb)
	}
	rg := stores[0].Rings[core.ChannelDefault]
	rings := []*ring.Ring{rg}
	total := charged(rg.Stats()) + lb - 1
	kept := len(stores[0].Latest.SeriesRecords())
	trimRings(rings, lb, total)
	if got := charged(rg.Stats()) + lb; got > total {
		t.Errorf("FAIL the latest records took the total over and no trim ran: %d over %d", got, total)
	}
	if n, b := len(stores[0].Latest.SeriesRecords()), latestBytes(stores); n != kept || b != lb {
		t.Errorf("FAIL the trim dropped kept records: %d kept, %d bytes; want %d, %d", n, b, kept, lb)
	}
}
