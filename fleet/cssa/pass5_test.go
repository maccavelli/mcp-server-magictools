package cssa_test

import (
	"context"
	"encoding/json/jsontext"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
)

// requestsAt is a cumulative svc.requests sample of v at t0 + sec seconds,
// started at t0.
func requestsAt(sec int, v int64) cssa.Record {
	return cssa.Record{Time: t0.Add(time.Duration(sec) * time.Second), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.requests", StartTime: t0, Sum: &cssa.SumPoint{Value: cssa.IntNum(v)}}}
}

// clockedEngine is newEngine with its fake clock.
func clockedEngine(t *testing.T, mod func(*cssa.Options)) (*cssa.Engine, *fakeClock) {
	t.Helper()
	fc := newFakeClock()
	e := newEngine(t, func(o *cssa.Options) {
		o.Clock = fc
		if mod != nil {
			mod(o)
		}
	})
	return e, fc
}

// TestLateSamples is row D8 at the engine (record pass 36): a cumulative sum
// at 10 at 100 s, a late 12 at 85 s, then 20 at 120 s. The late sample is
// accepted (Emit and an ingress's Store return nil), stored in its ring as
// sent, counted, and left out of the window, so the increase from 100 s to
// 120 s is 10. The engine whose store refused it counts it, and its sampler
// reports the count as cssa.late_samples.
func TestLateSamples(t *testing.T) {
	e, fc := clockedEngine(t, nil)
	registerBasics(t, e)
	for _, r := range []cssa.Record{requestsAt(100, 10), requestsAt(85, 12), requestsAt(120, 20)} {
		if err := e.Emit(context.Background(), r); err != nil {
			t.Fatalf("FAIL emit at %v: %v, want accepted", r.Time, err)
		}
	}
	if n := cssa.LateSamples(e); n != 1 {
		t.Errorf("FAIL the late count after one late sample: %d, want 1", n)
	}
	stored := false
	for _, r := range ringRecords(t, e, core.ChannelDefault) {
		if r.Metric != nil && r.Metric.Sum != nil && r.Metric.Sum.Value.Float() == 12 && r.Time.Equal(t0.Add(85*time.Second)) {
			stored = true
		}
	}
	if !stored {
		t.Errorf("FAIL the late sample is not stored in its ring as sent")
	}
	fc.Advance(120 * time.Second)
	rd := query.NewReader(e)
	inc, err := rd.Series(context.Background(), query.SeriesQuery{DescriptorID: "svc.requests", Transform: query.TransformIncrease, WindowSeconds: 3600})
	if err != nil || len(inc.Series) != 1 || len(inc.Series[0].Points) != 1 || *inc.Series[0].Points[0].Value != 10 {
		t.Errorf("FAIL the increase from 100 s to 120 s: %+v %v, want 10", inc, err)
	}
	// At an ingress, the gateway's engine counts it.
	in := openIngress(t, e, "alpha")
	if err := in.PutCatalog(context.Background(), instA, basics()); err != nil {
		t.Fatal(err)
	}
	for i, r := range []cssa.Record{requestsAt(100, 10), requestsAt(85, 12)} {
		if err := checkStore(in, r, uint64(i+1)); err != nil {
			t.Fatalf("FAIL store at %v: %v, want accepted", r.Time, err)
		}
	}
	if n := cssa.LateSamples(e); n != 2 {
		t.Errorf("FAIL the late count after a late sample at an ingress: %d, want 2", n)
	}
	recs := cssa.CollectLate(e, fc.Now())
	if len(recs) != 1 || recs[0].Metric == nil || recs[0].Metric.DescriptorID != "cssa.late_samples" ||
		recs[0].Metric.Sum == nil || recs[0].Metric.Sum.Value.Float() != 2 {
		t.Fatalf("FAIL the sampler's late-sample records: %+v, want one cssa.late_samples sum of 2", recs)
	}
	if err := e.Emit(context.Background(), recs[0]); err != nil {
		t.Fatalf("FAIL the cssa.late_samples record refused: %v", err)
	}
	v, err := rd.Series(context.Background(), query.SeriesQuery{DescriptorID: "cssa.late_samples", Transform: query.TransformValue, WindowSeconds: 3600})
	if err != nil || len(v.Series) != 1 || len(v.Series[0].Points) != 1 || *v.Series[0].Points[0].Value != 2 {
		t.Errorf("FAIL cssa.late_samples read back: %+v %v, want 2", v, err)
	}
}

// depthAt is a svc.depth gauge of v.
func depthAt(v int64) cssa.Record {
	r := gaugeRec(v)
	return r
}

// TestLatestRecordBudget is row S35's budget (record pass 36), with the
// budgets set small: a new series whose record would take its source over
// its budget is refused (3007) and counted, its window untouched; a
// replacement over it is kept; a new key over the gateway's total is refused
// the same way; an entity row P8 evicts takes its record with it.
func TestLatestRecordBudget(t *testing.T) {
	// One gauge record's charge, measured on an engine with the defaults.
	probe := newEngine(t, nil)
	pin := openIngress(t, probe, "probe")
	if err := pin.PutCatalog(context.Background(), instA, basics()); err != nil {
		t.Fatal(err)
	}
	if err := checkStore(pin, depthAt(1), 1); err != nil {
		t.Fatal(err)
	}
	one := cssa.LatestGatewayBytes(probe)
	if one <= 0 {
		t.Fatalf("FAIL one kept gauge record charged %d bytes", one)
	}
	e := newEngine(t, nil)
	cssa.SetLatestBudgets(e, 2*one+one/2, 3*one+one/2)
	cat := cssa.Catalog{Descriptors: []cssa.Descriptor{
		{ID: "svc.depth", Name: "svc.depth", Instrument: "gauge", Unit: "1", ValueType: "int", Dimensions: []cssa.Dimension{{Name: "k"}}}}}
	gauge := func(k string, v int64) cssa.Record {
		r := depthAt(v)
		r.Metric.Attributes = cssa.Attributes{cssa.String("k", k)}
		return r
	}
	in := openIngress(t, e, "alpha")
	if err := in.PutCatalog(context.Background(), instA, cat); err != nil {
		t.Fatal(err)
	}
	for i, k := range []string{"a", "b"} {
		if err := checkStore(in, gauge(k, 1), uint64(i+1)); err != nil {
			t.Fatalf("FAIL series %s within the budget: %v", k, err)
		}
	}
	st := in.Stores(core.Mint())
	if err := checkStore(in, gauge("c", 1), 3); codeOf(err) != cssa.CodeCardinality {
		t.Errorf("FAIL a third series over the source's budget: %v, want 3007", err)
	}
	if st.Latest.Overflow() != 1 || len(st.Latest.SeriesRecords()) != 2 || len(st.Windows.Keys()) != 2 {
		t.Errorf("FAIL after the refusal: overflow %d, %d kept, %d windows; want 1, 2, 2",
			st.Latest.Overflow(), len(st.Latest.SeriesRecords()), len(st.Windows.Keys()))
	}
	before := st.Latest.Bytes()
	if err := checkStore(in, gauge("a", 1234567890123), 4); err != nil {
		t.Errorf("FAIL a larger replacement of a kept series: %v, want kept", err)
	}
	if got := st.Latest.Bytes(); got <= before || int64(got) != cssa.LatestGatewayBytes(e) {
		t.Errorf("FAIL the replacement's charge: %d (was %d), gateway %d; want it grown and counted", got, before, cssa.LatestGatewayBytes(e))
	}
	// The gateway's total: beta's first series fits it, its second does not.
	beta := openIngress(t, e, "beta")
	if err := beta.PutCatalog(context.Background(), instB, cat); err != nil {
		t.Fatal(err)
	}
	s := cssa.Stamp{Channel: core.ChannelDefault, InstanceID: instB, Seq: 1, Observed: t0}
	store := func(r cssa.Record, seq uint64) error {
		c, err := beta.Check(r)
		if err != nil {
			return err
		}
		s.Seq = seq
		return beta.Store(c, s)
	}
	if err := store(gauge("x", 1), 1); err != nil {
		t.Fatalf("FAIL beta's first series within the gateway's total: %v", err)
	}
	if err := store(gauge("y", 1), 2); codeOf(err) != cssa.CodeCardinality {
		t.Errorf("FAIL beta's second series over the gateway's total: %v, want 3007", err)
	}
	if n := beta.Stores(core.Mint()).Latest.Overflow(); n != 1 {
		t.Errorf("FAIL beta's refused key not counted: overflow %d", n)
	}
}

// TestLatestEntityEvicted is row S35's entity expiry (record pass 36): an
// entity row P8 evicts at the cap takes its kept record with it, and its
// charge.
func TestLatestEntityEvicted(t *testing.T) {
	e := newEngine(t, func(o *cssa.Options) { o.Sizes.MaxEntities = 1 })
	in := openIngress(t, e, "alpha")
	if err := in.PutCatalog(context.Background(), instA, basics()); err != nil {
		t.Fatal(err)
	}
	tomb := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState,
		State: &cssa.StateBody{Entity: "x", SchemaID: "peer.connection", Revision: 1, Tombstone: true, Payload: jsontext.Value("null"), ExpiresAt: t0.Add(time.Hour)}}
	live := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState,
		State: &cssa.StateBody{Entity: "y", SchemaID: "peer.connection", Revision: 1, Payload: jsontext.Value(`{"peer":"y","status":"connected"}`), ExpiresAt: t0.Add(time.Hour)}}
	if err := checkStore(in, tomb, 1); err != nil {
		t.Fatal(err)
	}
	if err := checkStore(in, live, 2); err != nil {
		t.Fatalf("FAIL a new entity at the cap with a tombstone held: %v", err)
	}
	st := in.Stores(core.Mint())
	items := st.Latest.Entities()
	if len(items) != 1 || items[0].Key.Entity != "y" || int64(st.Latest.Bytes()) != cssa.LatestGatewayBytes(e) {
		t.Errorf("FAIL after the eviction: %+v, %d bytes (gateway %d); want y's record alone", items, st.Latest.Bytes(), cssa.LatestGatewayBytes(e))
	}
}
