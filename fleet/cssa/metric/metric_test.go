package metric

import (
	"context"
	"errors"
	"math"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
)

var bg = context.Background()

func sumRec(id cssa.DescriptorID, at time.Time, v cssa.Num) cssa.Record {
	return cssa.Record{Time: at, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: id, StartTime: t0, Sum: &cssa.SumPoint{Value: v}}}
}

func gaugeRec(id cssa.DescriptorID, at time.Time, v cssa.Num) cssa.Record {
	return cssa.Record{Time: at, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: id, Gauge: &cssa.GaugePoint{Value: &v}}}
}

// TestNumericPolicy is row S3: an integer outside the I-JSON bound, a
// non-finite double and a value of the wrong type are refused at Emit; a
// cumulative counter that would cross the bound resets with a new startTime.
func TestNumericPolicy(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	refused := []struct {
		name string
		r    cssa.Record
	}{
		{"integer 9007199254740992", sumRec("svc.inflight", t0, cssa.IntNum(cssa.IJSONMax+1))},
		{"integer -9007199254740992", sumRec("svc.inflight", t0, cssa.IntNum(-cssa.IJSONMax-1))},
		{"NaN double", sumRec("svc.cpu", t0, cssa.DoubleNum(math.NaN()))},
		{"+Inf double", gaugeRec("svc.ratio", t0, cssa.DoubleNum(math.Inf(1)))},
		{"double for an int descriptor", gaugeRec("svc.depth", t0, cssa.DoubleNum(1))},
		{"int for a double descriptor", sumRec("svc.cpu", t0, cssa.IntNum(1))},
	}
	for _, c := range refused {
		if err := e.Emit(bg, c.r); !errors.Is(err, cssa.ErrInvalid) {
			t.Errorf("FAIL %s: Emit = %v, want ErrInvalid", c.name, err)
		}
	}
	if err := e.Emit(bg, sumRec("svc.inflight", t0, cssa.IntNum(cssa.IJSONMax))); err != nil {
		t.Errorf("FAIL control: the bound itself refused: %v", err)
	}

	m := NewMeter(e, cssa.Scope{Name: "svc"})
	c, err := m.Int64Counter("svc.requests")
	if err != nil {
		t.Fatal(err)
	}
	tool := cssa.String("tool", "a")
	c.Add(bg, cssa.IJSONMax-1, tool)
	first := find(collect(t, e, fc), "svc.requests", tool)
	if first == nil || first.Metric.Sum.Value.I != cssa.IJSONMax-1 {
		t.Fatalf("FAIL counter before the bound: %+v", first)
	}
	fc.Advance(10 * time.Second)
	c.Add(bg, 5, tool) // would reach 2^53 + 3
	second := find(collect(t, e, fc), "svc.requests", tool)
	switch {
	case second == nil:
		t.Fatal("FAIL counter after the bound: no record")
	case second.Metric.Sum.Value.I != 5:
		t.Errorf("FAIL counter crossing the bound: value %d, want 5 counted from a new start", second.Metric.Sum.Value.I)
	case !second.Metric.StartTime.After(first.Metric.StartTime):
		t.Errorf("FAIL counter crossing the bound kept startTime %v, want a new one", second.Metric.StartTime)
	case second.Metric.StartTime.After(second.Time):
		t.Errorf("FAIL new startTime %v after the record time %v", second.Metric.StartTime, second.Time)
	}

	ud, err := m.Int64UpDownCounter("svc.inflight")
	if err != nil {
		t.Fatal(err)
	}
	ud.Add(bg, -cssa.IJSONMax)
	before := find(collect(t, e, fc), "svc.inflight")
	fc.Advance(10 * time.Second)
	ud.Add(bg, -2)
	after := find(collect(t, e, fc), "svc.inflight")
	if before == nil || after == nil || after.Metric.Sum.Value.I != -2 || !after.Metric.StartTime.After(before.Metric.StartTime) {
		t.Errorf("FAIL up-down counter crossing -2^53+1: before %+v after %+v, want -2 from a new start", before, after)
	}
}

// TestResetAtBoundAndUnknownStart is row S15's counter half: a counter that
// reaches the bound resets, and the reset is counted, in
// cssa.records{reason="counter_reset"} and as the window's reset.
func TestResetAtBoundAndUnknownStart(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	c, err := NewMeter(e, cssa.Scope{Name: "svc"}).Int64Counter("svc.requests")
	if err != nil {
		t.Fatal(err)
	}
	c.Add(bg, cssa.IJSONMax)
	if got := dropCount(collect(t, e, fc), reasonCounterReset); got != 0 {
		t.Fatalf("FAIL a reset counted at the bound itself: %d", got)
	}
	fc.Advance(10 * time.Second)
	c.Add(bg, 1)
	recs := collect(t, e, fc)
	if got := dropCount(recs, reasonCounterReset); got != 1 {
		t.Errorf("FAIL the reset at the bound not counted: cssa.records{reason=counter_reset} = %d, want 1", got)
	}
	st := e.Stores(core.Mint())
	var resets int64
	for _, si := range st.Series() {
		if si.DescriptorID == "svc.requests" {
			resets += st.Windows.Resets(si.Key)
		}
	}
	if resets != 1 {
		t.Errorf("FAIL the window saw %d resets of svc.requests, want 1", resets)
	}
}

// TestBucketUpperBoundInclusive is row S14: a value equal to a bound is
// counted in the bucket that bound closes; above the last bound, the
// overflow bucket.
func TestBucketUpperBoundInclusive(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	h, err := NewMeter(e, cssa.Scope{Name: "svc"}).Histogram("svc.latency")
	if err != nil {
		t.Fatal(err)
	}
	bounds := cssa.TemplateBuckets("s")
	for _, v := range []float64{0.005, 0.0050001, 300, 301, 0, 0.001} {
		h.Record(bg, v)
	}
	r := find(collect(t, e, fc), "svc.latency")
	if r == nil || r.Metric.Histogram == nil {
		t.Fatal("FAIL no histogram record")
	}
	hp := r.Metric.Histogram
	want := make([]uint64, len(bounds)+1)
	want[0] = 2             // 0 and 0.001 (the first bound, inclusive)
	want[2] = 1             // 0.005, the bound that closes bucket 2
	want[3] = 1             // just above 0.005
	want[len(bounds)-1] = 1 // 300, the last finite bound
	want[len(bounds)] = 1   // 301, the overflow bucket
	for i := range want {
		if i >= len(hp.BucketCounts) || hp.BucketCounts[i] != want[i] {
			t.Errorf("FAIL bucket %d: counts %v, want %v", i, hp.BucketCounts, want)
			break
		}
	}
	if hp.Count != 6 || hp.Sum == nil || math.Abs(*hp.Sum-(0.005+0.0050001+300+301+0.001)) > 1e-9 {
		t.Errorf("FAIL count %d sum %v", hp.Count, hp.Sum)
	}
	if hp.Min == nil || *hp.Min != 0 || hp.Max == nil || *hp.Max != 301 {
		t.Errorf("FAIL min %v max %v, want 0 and 301", hp.Min, hp.Max)
	}
}

// TestNegativeAddIgnored is row C4's second half: a negative Add is ignored
// and counted in cssa.records{reason="negative_add"} (review R20).
func TestNegativeAddIgnored(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	m := NewMeter(e, cssa.Scope{Name: "svc"})
	c, err := m.Int64Counter("svc.requests")
	if err != nil {
		t.Fatal(err)
	}
	f, err := m.Float64Counter("svc.cpu")
	if err != nil {
		t.Fatal(err)
	}
	c.Add(bg, 10)
	c.Add(bg, -3)
	f.Add(bg, 1.5)
	f.Add(bg, -0.5)
	recs := collect(t, e, fc)
	if r := find(recs, "svc.requests"); r == nil || r.Metric.Sum.Value.I != 10 {
		t.Errorf("FAIL a negative Add changed the counter: %+v, want 10", r)
	}
	if r := find(recs, "svc.cpu"); r == nil || r.Metric.Sum.Value.F != 1.5 {
		t.Errorf("FAIL a negative Add changed the float counter: %+v, want 1.5", r)
	}
	if got := dropCount(recs, reasonNegativeAdd); got != 2 {
		t.Errorf("FAIL cssa.records{reason=negative_add} = %d, want 2", got)
	}
}

// TestObservableInstrumentsOnSampler is row C4's first half: an observable
// callback runs on the engine's sampler, never at registration and never on
// a read.
func TestObservableInstrumentsOnSampler(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	var calls atomic.Int64
	reg, err := NewMeter(e, cssa.Scope{Name: "svc"}).ObservableGauge("svc.depth", func(_ context.Context, o Observer) error {
		calls.Add(1)
		o.ObserveInt64(7, cssa.String("queue", "q"))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(bg)
	ran := make(chan struct{})
	go func() { defer close(ran); _ = e.Run(ctx) }()
	// Cleanups run last in, first out: this one, registered after newEngine's
	// t.TempDir, cancels Run and waits for it to return, so nothing Run writes
	// under the root (its janitor's janitor.lock) races TempDir's RemoveAll.
	t.Cleanup(func() {
		cancel()
		<-ran
	})
	waitArmed(t, fc)
	r := query.NewReader(e)
	for range 20 {
		if _, err := r.Snapshot(bg, query.SnapshotQuery{}); err != nil {
			t.Fatal(err)
		}
		if _, err := r.Records(bg, query.RecordsQuery{Channel: "default", Limit: 10}); err != nil {
			t.Fatal(err)
		}
		_, _ = r.Series(bg, query.SeriesQuery{DescriptorID: "svc.depth", Transform: "value", WindowSeconds: 60})
		if _, err := r.Sources(bg); err != nil {
			t.Fatal(err)
		}
	}
	if n := calls.Load(); n != 0 {
		t.Fatalf("FAIL the callback ran %d times before the first sampler tick (on registration or a read)", n)
	}
	fc.Advance(2 * time.Second)
	waitArmed(t, fc) // the sample has finished
	if n := calls.Load(); n != 1 {
		t.Fatalf("FAIL the callback ran %d times on one sampler tick, want 1", n)
	}
	snap, err := r.Snapshot(bg, query.SnapshotQuery{})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range snap.Latest {
		// Row S35: latest[] is A.2 stored records.
		if m := p.Metric; m != nil && m.DescriptorID == "svc.depth" && m.Gauge != nil && m.Gauge.Value != nil && m.Gauge.Value.Float() == 7 {
			found = true
		}
	}
	if !found {
		t.Errorf("FAIL the sampler's observation is not the latest value: %+v", snap.Latest)
	}
	if err := reg.Unregister(); err != nil {
		t.Fatal(err)
	}
	fc.Advance(2 * time.Second)
	waitArmed(t, fc)
	if n := calls.Load(); n != 1 {
		t.Errorf("FAIL the callback ran after Unregister: %d calls", n)
	}
}

// TestCollectorFailureReported is row C2: a failed collector reports its
// last success and its error, and its points are unavailable with reason
// collector_error, never zeros.
func TestCollectorFailureReported(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	m := NewMeter(e, cssa.Scope{Name: "svc"})
	var failing atomic.Bool
	q := cssa.String("queue", "q")
	if _, err := m.ObservableGauge("svc.depth", func(_ context.Context, o Observer) error {
		if failing.Load() {
			o.ObserveInt64(0, q) // a partial observation before the failure is discarded
			return errors.New("disk read failed")
		}
		o.ObserveInt64(42, q)
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ObservableGauge("svc.ratio", func(context.Context, Observer) error {
		return errors.New("never worked")
	}); err != nil {
		t.Fatal(err)
	}
	ok := collect(t, e, fc)
	if r := find(ok, "svc.depth", q); r == nil || r.Metric.Gauge.Value == nil || r.Metric.Gauge.Value.I != 42 {
		t.Fatalf("FAIL healthy collector: %+v", r)
	}
	if l := failureLogs(ok)["svc.ratio"]; l == nil || attr(l, "last_success") != "never" || l.Log.Error == nil ||
		!strings.Contains(l.Log.Error.Message, "never worked") {
		t.Errorf("FAIL a never-successful collector's report: %+v, want its error and last_success never", l)
	}
	if r := find(ok, "svc.ratio"); r == nil || r.Metric.Gauge.Value != nil || r.Metric.Gauge.Reason != "collector_error" {
		t.Errorf("FAIL a collector that never succeeded: %+v, want unavailable/collector_error", r)
	}
	success := fc.Now()
	failing.Store(true)
	fc.Advance(10 * time.Second)
	bad := collect(t, e, fc)
	r := find(bad, "svc.depth", q)
	switch {
	case r == nil:
		t.Fatal("FAIL a failed collector reports nothing for its last series")
	case r.Metric.Gauge.Value != nil:
		t.Errorf("FAIL a failed collector reports value %+v, want no value", *r.Metric.Gauge.Value)
	case r.Metric.Gauge.Status != "unavailable" || r.Metric.Gauge.Reason != "collector_error":
		t.Errorf("FAIL status %q reason %q, want unavailable/collector_error", r.Metric.Gauge.Status, r.Metric.Gauge.Reason)
	}
	if l := failureLogs(bad)["svc.depth"]; l == nil || l.Log.Error == nil || !strings.Contains(l.Log.Error.Message, "disk read failed") ||
		attr(l, "last_success") != success.Format(time.RFC3339Nano) {
		t.Errorf("FAIL the failure report lacks the error or the last success (%s): %+v", success.Format(time.RFC3339Nano), l)
	}
	fc.Advance(10 * time.Second)
	again := collect(t, e, fc)
	if len(failureLogs(again)) != 0 {
		t.Errorf("FAIL the same failure reported again: %+v", failureLogs(again))
	}
	if r := find(again, "svc.depth", q); r == nil || r.Metric.Gauge.Reason != "collector_error" {
		t.Errorf("FAIL the second failing tick: %+v", r)
	}
}

// TestObserveUnavailable is row C5: a gauge callback reports a figure the
// platform cannot supply, or one not computed yet, as unavailable with its
// reason; on a sum or counter, or with a reason outside unsupported_os and
// not_ready, the observation is dropped and counted invalid. collector_error
// stays the engine's own: a failed callback (row C2) is reported as before.
func TestObserveUnavailable(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	m := NewMeter(e, cssa.Scope{Name: "svc"})
	qa, qb, qc := cssa.String("queue", "a"), cssa.String("queue", "b"), cssa.String("queue", "c")
	if _, err := m.ObservableGauge("svc.depth", func(_ context.Context, o Observer) error {
		o.ObserveUnavailable("unsupported_os", qa)
		o.ObserveUnavailable("not_ready", qb)
		o.ObserveInt64(7, qc)
		for _, bad := range []string{"collector_error", "window_budget", "overflow_bucket", "", "UNSUPPORTED_OS"} {
			o.ObserveUnavailable(bad, cssa.String("queue", "bad-"+bad))
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ObservableCounter("svc.requests", func(_ context.Context, o Observer) error {
		o.ObserveUnavailable("unsupported_os", cssa.String("tool", "t"), cssa.String("outcome", "ok"))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ObservableUpDownCounter("svc.inflight", func(_ context.Context, o Observer) error {
		o.ObserveUnavailable("not_ready")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	var failing atomic.Bool
	if _, err := m.ObservableGauge("svc.ratio", func(_ context.Context, o Observer) error {
		if failing.Load() {
			return errors.New("read failed")
		}
		o.ObserveUnavailable("not_ready")
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	recs := collect(t, e, fc)
	for _, c := range []struct {
		name   string
		attr   cssa.Attribute
		reason string
	}{{"unsupported_os", qa, "unsupported_os"}, {"not_ready", qb, "not_ready"}} {
		r := find(recs, "svc.depth", c.attr)
		if r == nil || r.Metric.Gauge == nil || r.Metric.Gauge.Value != nil || r.Metric.Gauge.Status != "unavailable" || r.Metric.Gauge.Reason != c.reason {
			t.Errorf("FAIL a gauge's %s observation: %+v, want unavailable, reason %s, no value", c.name, r, c.reason)
		}
	}
	if r := find(recs, "svc.depth", qc); r == nil || r.Metric.Gauge.Value == nil || r.Metric.Gauge.Value.I != 7 || r.Metric.Gauge.Status != "" {
		t.Errorf("FAIL a value beside unavailable observations: %+v", r)
	}
	for _, bad := range []string{"collector_error", "window_budget", "overflow_bucket", "", "UNSUPPORTED_OS"} {
		if r := find(recs, "svc.depth", cssa.String("queue", "bad-"+bad)); r != nil {
			t.Errorf("FAIL reason %q accepted: %+v", bad, r)
		}
	}
	if r := find(recs, "svc.requests", cssa.String("tool", "t"), cssa.String("outcome", "ok")); r != nil {
		t.Errorf("FAIL ObserveUnavailable on a counter recorded: %+v", r)
	}
	if r := find(recs, "svc.inflight"); r != nil {
		t.Errorf("FAIL ObserveUnavailable on an up-down counter recorded: %+v", r)
	}
	if n := dropCount(recs, "invalid"); n != 7 {
		t.Errorf("FAIL invalid drops = %d, want 7 (five bad reasons, a counter, an up-down counter)", n)
	}
	if r := find(recs, "svc.ratio"); r == nil || r.Metric.Gauge.Reason != "not_ready" {
		t.Errorf("FAIL not_ready without attributes: %+v", r)
	}
	failing.Store(true)
	fc.Advance(10 * time.Second)
	bad := collect(t, e, fc)
	if r := find(bad, "svc.ratio"); r == nil || r.Metric.Gauge.Status != "unavailable" || r.Metric.Gauge.Reason != "collector_error" {
		t.Errorf("FAIL a failed callback after an unavailable observation: %+v, want collector_error (row C2)", r)
	}
	if l := failureLogs(bad)["svc.ratio"]; l == nil || l.Log.Error == nil || !strings.Contains(l.Log.Error.Message, "read failed") {
		t.Errorf("FAIL the failure report: %+v", l)
	}
}

func failureLogs(recs []cssa.Record) map[string]*cssa.Record {
	out := map[string]*cssa.Record{}
	for i := range recs {
		if r := &recs[i]; r.Kind == cssa.KindLog && r.Log.SeverityNumber == cssa.LevelWarnNumber {
			out[attr(r, "descriptor")] = r
		}
	}
	return out
}

func attr(r *cssa.Record, key string) string {
	for _, a := range r.Attributes {
		if a.Key == key {
			return a.Value.Str()
		}
	}
	return ""
}

// TestInstrumentsRequireTheirDescriptor is section 4's contract: a missing
// descriptor is ErrUnknownDescriptor; another instrument, value type or
// monotonicity is ErrConflict; one descriptor binds one instrument.
func TestInstrumentsRequireTheirDescriptor(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	m := NewMeter(e, cssa.Scope{Name: "svc"})
	noop := func(context.Context, Observer) error { return nil }
	if _, err := m.Int64Counter("svc.missing"); !errors.Is(err, cssa.ErrUnknownDescriptor) {
		t.Errorf("FAIL missing descriptor: %v", err)
	}
	conflicts := []struct {
		name string
		err  error
	}{
		{"Int64Counter on a gauge", second(m.Int64Counter("svc.depth"))},
		{"Int64Counter on a double sum", second(m.Int64Counter("svc.cpu"))},
		{"Int64Counter on an up-down sum", second(m.Int64Counter("svc.inflight"))},
		{"Float64Counter on an int sum", second(m.Float64Counter("svc.requests"))},
		{"Int64UpDownCounter on a monotonic sum", second(m.Int64UpDownCounter("svc.requests"))},
		{"Gauge on a sum", second(m.Gauge("svc.requests"))},
		{"Histogram on a gauge", second(m.Histogram("svc.depth"))},
		{"ObservableCounter on an up-down sum", second(m.ObservableCounter("svc.inflight", noop))},
		{"ObservableUpDownCounter on a monotonic sum", second(m.ObservableUpDownCounter("svc.requests", noop))},
		{"ObservableGauge on a histogram", second(m.ObservableGauge("svc.latency", noop))},
	}
	for _, c := range conflicts {
		if !errors.Is(c.err, cssa.ErrConflict) {
			t.Errorf("FAIL %s: %v, want ErrConflict", c.name, c.err)
		}
	}
	a, err := m.Int64Counter("svc.requests")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NewMeter(e, cssa.Scope{Name: "other"}).Int64Counter("svc.requests")
	if err != nil || a.s != b.s {
		t.Errorf("FAIL a second meter's counter of one descriptor is a separate stream (%v)", err)
	}
	if _, err := m.ObservableCounter("svc.requests", noop); !errors.Is(err, cssa.ErrConflict) {
		t.Errorf("FAIL an observable bound over a synchronous counter: %v", err)
	}
	reg, err := m.ObservableGauge("svc.depth", noop)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.ObservableGauge("svc.depth", noop); !errors.Is(err, cssa.ErrConflict) {
		t.Errorf("FAIL a second callback for one descriptor: %v", err)
	}
	if err := reg.Unregister(); err != nil {
		t.Fatal(err)
	}
	if _, err := m.ObservableGauge("svc.depth", noop); err != nil {
		t.Errorf("FAIL re-registration after Unregister: %v", err)
	}
}

func second[T any](_ T, err error) error { return err }

// TestObservableCounterCumulative: an observable counter reports the
// observed cumulative value from its registration's start; observed values
// of the wrong type or a negative monotonic value are dropped and counted.
func TestObservableCounterCumulative(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	m := NewMeter(e, cssa.Scope{Name: "svc"})
	start := fc.Now()
	if _, err := m.ObservableCounter("svc.requests", func(_ context.Context, o Observer) error {
		o.ObserveInt64(12, cssa.String("tool", "a"))
		o.ObserveFloat64(3, cssa.String("tool", "b")) // wrong type
		o.ObserveInt64(-1, cssa.String("tool", "c"))  // negative on a monotonic sum
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	fc.Advance(time.Second)
	recs := collect(t, e, fc)
	if r := find(recs, "svc.requests", cssa.String("tool", "a")); r == nil || r.Metric.Sum.Value.I != 12 || !r.Metric.StartTime.Equal(start) {
		t.Errorf("FAIL observed cumulative value: %+v", r)
	}
	if find(recs, "svc.requests", cssa.String("tool", "b")) != nil || find(recs, "svc.requests", cssa.String("tool", "c")) != nil {
		t.Error("FAIL an invalid observation was reported")
	}
	if got := dropCount(recs, reasonInvalid); got != 2 {
		t.Errorf("FAIL cssa.records{reason=invalid} = %d, want 2", got)
	}
}

// TestSyncGaugeAndAttributes: the synchronous gauge keeps the last value per
// attribute set; an attribute outside the allowlist or its values is dropped
// and counted.
func TestSyncGaugeAndAttributes(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc)
	registerTest(t, e)
	m := NewMeter(e, cssa.Scope{Name: "svc"})
	g, err := m.Gauge("svc.depth")
	if err != nil {
		t.Fatal(err)
	}
	q := cssa.String("queue", "q")
	g.Record(bg, cssa.IntNum(3), q)
	g.Record(bg, cssa.IntNum(4), q)
	g.Record(bg, cssa.DoubleNum(1), q)                      // wrong type
	g.Record(bg, cssa.IntNum(1), cssa.String("other", "x")) // not in the allowlist
	c, err := m.Int64Counter("svc.requests")
	if err != nil {
		t.Fatal(err)
	}
	c.Add(bg, 1, cssa.String("outcome", "cancelled")) // not an allowed value
	recs := collect(t, e, fc)
	if r := find(recs, "svc.depth", q); r == nil || r.Metric.Gauge.Value == nil || r.Metric.Gauge.Value.I != 4 {
		t.Errorf("FAIL gauge last value: %+v", r)
	}
	if got := dropCount(recs, reasonInvalid); got != 3 {
		t.Errorf("FAIL cssa.records{reason=invalid} = %d, want 3", got)
	}
}
