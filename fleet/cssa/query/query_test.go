package query

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/metric"
)

// TestReadsAreSideEffectFree is row C1: several dashboards reading leave
// collection unchanged: no read runs a sampler or a collector.
func TestReadsAreSideEffectFree(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	register(t, e)
	var calls atomic.Int64
	if _, err := metric.NewMeter(e, cssa.Scope{Name: "svc"}).ObservableGauge("svc.depth", func(_ context.Context, o metric.Observer) error {
		calls.Add(1)
		o.ObserveInt64(1, cssa.String("queue", "q"))
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(bg)
	t.Cleanup(cancel)
	go func() { _ = e.Run(ctx) }()
	waitArmed(t, fc)
	readAll := func() {
		for range 3 { // three dashboards
			r := NewReader(e)
			for range 10 {
				_, _ = r.Snapshot(bg, SnapshotQuery{})
				_, _ = r.Records(bg, RecordsQuery{Channel: "default", Limit: 50})
				_, _ = r.Records(bg, RecordsQuery{Channel: "logs", Limit: 50})
				_, _ = r.Series(bg, SeriesQuery{DescriptorID: "svc.depth", Transform: "value", WindowSeconds: 60})
				_, _ = r.Sources(bg)
			}
		}
	}
	readAll()
	if n, s := calls.Load(), e.Health().Samples; n != 0 || s != 0 {
		t.Fatalf("FAIL reads ran collection: %d collector calls, %d samples, want 0 and 0", n, s)
	}
	fc.Advance(2 * time.Second)
	waitArmed(t, fc)
	readAll()
	if n, s := calls.Load(), e.Health().Samples; n != 1 || s != 1 {
		t.Errorf("FAIL after one sampler tick and more reads: %d collector calls, %d samples, want 1 and 1", n, s)
	}
}

// TestCursorErrorCodes is row R11: a record or cursor of a newer format is
// 3014 and an unknown ring 3010, each one error code, never also a result
// flag; with the other cursor errors of A.5 (3011, 3012, 3013).
func TestCursorErrorCodes(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, func(o *cssa.Options) { o.Sizes.LocalRingBytes = 40 << 10 })
	emit(t, e, logRec(cssa.LevelInfoNumber, "one"), logRec(cssa.LevelInfoNumber, "two"))
	r := NewReader(e)
	_, err := r.Records(bg, RecordsQuery{Source: "other", Channel: "logs", Limit: 10})
	wantCode(t, "unknown ring (another source)", err, cssa.CodeUnavailable, cssa.ErrUnavailable)

	gen := e.Stores(core.Mint()).Generation
	id := ringID("svc", "logs")
	mapped := []struct {
		name     string
		in       error
		code     cssa.Code
		sentinel error
		resume   bool
	}{
		{"newer record format", &ring.ResumeError{Err: ring.ErrUnsupported, Resume: 5}, cssa.CodeUnsupported, cssa.ErrUnsupported, true},
		{"corrupt record", &ring.ResumeError{Err: ring.ErrCorrupt, Resume: 7}, cssa.CodeCorruptRecord, cssa.ErrCorruptRecord, true},
		{"expired cursor", ring.ErrExpired, cssa.CodeCursorExpired, cssa.ErrCursorExpired, false},
		{"cursor beyond the writer", ring.ErrBadCursor, cssa.CodeInvalidRecord, cssa.ErrInvalid, false},
	}
	for _, c := range mapped {
		page, err := ringError(c.in, gen, id)
		wantCode(t, c.name, err, c.code, c.sentinel)
		if page != nil && len(page.Records) != 0 {
			t.Errorf("FAIL %s: records returned beside the error", c.name)
		}
		if c.resume {
			var re *ring.ResumeError
			_ = errors.As(c.in, &re)
			if page == nil {
				t.Errorf("FAIL %s: no resume cursor", c.name)
			} else if cur, err := decodeCursor(page.Next); err != nil || cur.position != re.Resume {
				t.Errorf("FAIL %s: resume cursor %q (%v), want position %d", c.name, page.Next, err, re.Resume)
			}
		}
	}

	_, err = r.Records(bg, RecordsQuery{Channel: "logs", Limit: 10, Cursor: encodeCursor(strings.Repeat("0", 32), id, 0)})
	wantCode(t, "a cursor of another generation", err, cssa.CodeGenerationChanged, cssa.ErrGenerationChanged)
	_, err = r.Records(bg, RecordsQuery{Channel: "logs", Limit: 10, Cursor: "not a cursor"})
	wantCode(t, "a malformed cursor", err, cssa.CodeInvalidRecord, cssa.ErrInvalid)

	first, err := r.Records(bg, RecordsQuery{Channel: "logs", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		emit(t, e, logRec(cssa.LevelInfoNumber, fmt.Sprintf("%04d %s", i, strings.Repeat("x", 1000))))
	}
	page, err := r.Records(bg, RecordsQuery{Channel: "logs", Limit: 10, Cursor: first.Next})
	wantCode(t, "an overwritten cursor", err, cssa.CodeCursorExpired, cssa.ErrCursorExpired)
	if page != nil && len(page.Records) != 0 {
		t.Error("FAIL an expired cursor returned records")
	}
}

// TestCursorAcrossInstanceBoundary is row R12: a cursor taken before an
// instance boundary resumes after it, no record repeated, the boundary
// visible as the records' instance; an eviction across the boundary is one
// evicted gap per instance, in (instanceId, seq) terms.
func TestCursorAcrossInstanceBoundary(t *testing.T) {
	const other = "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb"
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	self := e.Source().InstanceID
	for i := range 8 {
		emit(t, e, logRec(cssa.LevelInfoNumber, fmt.Sprintf("a%d", i)))
	}
	respawn(t, e, other, 0, 8, 10)
	r := NewReader(e)
	var cur Cursor
	type ident struct {
		inst string
		seq  uint64
	}
	seen := map[ident]bool{}
	var lastPos uint64
	var insts []string
	for n := 0; ; n++ {
		p, err := r.Records(bg, RecordsQuery{Channel: "logs", Limit: 3, Cursor: cur})
		if err != nil {
			t.Fatal(err)
		}
		for _, rec := range p.Records {
			if rec.Seq == nil { // the stored seq (record pass 14): every record here has one
				t.Fatalf("FAIL record at position %d read with no seq", rec.Position)
			}
			id := ident{rec.InstanceID, *rec.Seq}
			if seen[id] || (len(seen) > 0 && rec.Position <= lastPos) {
				t.Fatalf("FAIL record %s/%d at position %d repeated across the boundary", rec.InstanceID, *rec.Seq, rec.Position)
			}
			seen[id], lastPos = true, rec.Position
			if len(insts) == 0 || insts[len(insts)-1] != rec.InstanceID {
				insts = append(insts, rec.InstanceID)
			}
		}
		if len(p.Records) == 0 || n > 20 {
			break
		}
		cur = p.Next
	}
	if len(seen) != 16 || len(insts) != 2 || insts[0] != self || insts[1] != other {
		t.Errorf("FAIL read %d records across instances %v, want 16 across [%s %s]", len(seen), insts, self, other)
	}

	// An ERROR record is retained while INFO records of both instances are
	// evicted: one gap per instance.
	e2 := newEngine(t, fc, func(o *cssa.Options) { o.Sizes.LocalRingBytes = 40 << 10 })
	self2 := e2.Source().InstanceID
	emit(t, e2, logRec(cssa.LevelErrorNumber, "kept"))
	for i := range 10 {
		emit(t, e2, logRec(cssa.LevelInfoNumber, fmt.Sprintf("%02d %s", i, strings.Repeat("x", 1000))))
	}
	respawn(t, e2, other, 0, 30, 1000)
	r2 := NewReader(e2)
	p, err := r2.Records(bg, RecordsQuery{Channel: "logs", Limit: 1})
	if err != nil || len(p.Records) != 1 || p.Records[0].Log.SeverityNumber != cssa.LevelErrorNumber {
		t.Fatalf("first record %+v %v", p, err)
	}
	p2, err := r2.Records(bg, RecordsQuery{Channel: "logs", Limit: 100, Cursor: p.Next})
	if err != nil {
		t.Fatal(err)
	}
	if len(p2.Gaps) != 2 || p2.Gaps[0].InstanceID != self2 || p2.Gaps[0].From != 1 || p2.Gaps[0].To != 10 ||
		p2.Gaps[1].InstanceID != other || p2.Gaps[1].From != 0 || p2.Gaps[1].Reason != "evicted" {
		t.Errorf("FAIL gaps %+v, want %s:1-10 and %s:0-n, evicted", p2.Gaps, self2, other)
	}
}

// respawn appends n log records of another instance to e's logs ring, as a
// collector's ring receives them after a respawn, seq from first.
func respawn(t *testing.T, e *cssa.Engine, inst string, first, n uint64, size int) {
	t.Helper()
	rg := e.Stores(core.Mint()).Rings[core.ChannelLogs]
	for i := range n {
		rec := logRec(cssa.LevelInfoNumber, fmt.Sprintf("b%d %s", i, strings.Repeat("y", size)))
		rec.Seq = first + i
		b, err := rec.Encode()
		if err != nil {
			t.Fatal(err)
		}
		if _, ok := rg.Append(ring.Header{InstanceID: inst, Seq: first + i, HasSeq: true, Kind: core.KindCode("log"),
			Severity: cssa.LevelInfoNumber, Observed: t0.UnixNano()}, b); !ok {
			t.Fatal("append refused")
		}
	}
}

const derivedManifest = `{"dashboardId":"svc","title":"svc","derived":[` +
	`{"id":"errors","expression":"errorRate","numerator":"rpc.server.requests"},` +
	`{"id":"avail","expression":"availability","numerator":"rpc.server.requests"},` +
	`{"id":"hitratio","expression":"ratio","numerator":"svc.hits","denominator":"svc.lookups"}],` +
	`"panels":[{"id":"p1","title":"errors","view":"stat","query":{"derived":"errors","transform":"value","windowSeconds":60}},` +
	`{"id":"p2","title":"errors again","view":"timeseries","query":{"derived":"errors","transform":"value","windowSeconds":60}}]}`

func requests(t *testing.T, e *cssa.Engine, tool string, sec int, ok, toolErr, protoErr, cancelled int64) {
	t.Helper()
	for _, o := range []struct {
		outcome string
		v       int64
	}{{"ok", ok}, {"tool_error", toolErr}, {"protocol_error", protoErr}, {"cancelled", cancelled}} {
		emit(t, e, sumAt("rpc.server.requests", sec, o.v, cssa.String("tool", tool), cssa.String("outcome", o.outcome)))
	}
}

func onePoint(t *testing.T, name string, res *SeriesResult, err error) float64 {
	t.Helper()
	if err != nil || res == nil || len(res.Series) != 1 || len(res.Series[0].Points) != 1 || res.Series[0].Points[0].Value == nil {
		t.Errorf("FAIL %s: %+v %v, want one series with one point", name, res, err)
		return math.NaN()
	}
	return *res.Series[0].Points[0].Value
}

// TestDerivedSeriesOnce is row B4: a derived series is defined once and
// computed by the engine per A.8 over the window's reset-aware differences,
// identical for every panel; cancelled counts in neither the numerator nor
// the denominator of errorRate.
func TestDerivedSeriesOnce(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	register(t, e, derivedManifest)
	requests(t, e, "a", 10, 100, 10, 5, 50)
	requests(t, e, "a", 20, 106, 12, 6, 55) // Δ: ok 6, tool_error 2, protocol_error 1, cancelled 5
	emit(t, e, sumAt("svc.hits", 10, 0), sumAt("svc.hits", 20, 5), sumAt("svc.lookups", 10, 0), sumAt("svc.lookups", 20, 10))
	fc.Advance(30 * time.Second)
	r := NewReader(e)
	q := SeriesQuery{Derived: "errors", Transform: "value", WindowSeconds: 60}
	got := read1(t, r, "errorRate", q)
	if math.Abs(got-3.0/9.0) > 1e-12 {
		t.Errorf("FAIL errorRate = %v, want 3/9 (cancelled in neither numerator nor denominator)", got)
	}
	for _, panel := range []string{"p1", "p2"} {
		again := read1(t, NewReader(e), panel, q)
		if again != got {
			t.Errorf("FAIL panel %s reads %v, the derived series reads %v", panel, again, got)
		}
	}
	if a := read1(t, r, "availability", SeriesQuery{Derived: "avail", Transform: "value", WindowSeconds: 60}); math.Abs(a-6.0/9.0) > 1e-12 {
		t.Errorf("FAIL availability = %v, want 6/9", a)
	}
	if h := read1(t, r, "ratio", SeriesQuery{Derived: "hitratio", Transform: "value", WindowSeconds: 60}); h != 0.5 {
		t.Errorf("FAIL ratio = %v, want 5/10", h)
	}
	// A zero denominator is insufficient data, not a zero or an infinity.
	fc.Advance(5 * time.Minute) // now t0+330 s; the window is (270, 330]
	emit(t, e, sumAt("svc.hits", 310, 5), sumAt("svc.lookups", 310, 10), sumAt("svc.hits", 320, 5), sumAt("svc.lookups", 320, 10))
	res, err := r.Series(bg, SeriesQuery{Derived: "hitratio", Transform: "value", WindowSeconds: 60})
	if err != nil || res == nil || !res.InsufficientData || (len(res.Series) > 0 && len(res.Series[0].Points) > 0) {
		t.Errorf("FAIL Δd = 0: %+v %v, want insufficient data", res, err)
	}
}

// read1 reads q and returns its one point's value.
func read1(t *testing.T, r Reader, name string, q SeriesQuery) float64 {
	t.Helper()
	res, err := r.Series(bg, q)
	return onePoint(t, name, res, err)
}

// TestDerivedSeriesDefinitions: a derived ID defined differently in two
// manifests is a conflict; an unknown one is invalid; groupBy splits the
// series. A definition is read only from a manifest's top-level derived list,
// the shape the dashboard package validates (A.6; 0046-PLAN Phase CS1, pass 3,
// unit A's D3): a panel names one by ID, and an object in a panel's query is
// not a definition.
func TestDerivedSeriesDefinitions(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	register(t, e, derivedManifest, `{"dashboardId":"two","title":"two",`+
		`"derived":[{"id":"errors","expression":"availability","numerator":"rpc.server.requests"}],`+
		`"panels":[{"id":"p","title":"p","view":"stat","query":{"derived":"errors","transform":"value","windowSeconds":60}}]}`)
	r := NewReader(e)
	_, err := r.Series(bg, SeriesQuery{Derived: "errors", Transform: "value", WindowSeconds: 60})
	wantCode(t, "a derived ID defined twice, differently", err, cssa.CodeConflict, cssa.ErrConflict)
	_, err = r.Series(bg, SeriesQuery{Derived: "nope", Transform: "value", WindowSeconds: 60})
	wantCode(t, "an unknown derived ID", err, cssa.CodeInvalidRecord, cssa.ErrInvalid)

	inline := newEngine(t, fc, nil)
	register(t, inline, `{"dashboardId":"three","title":"three","panels":[{"id":"p","title":"p","view":"stat",`+
		`"query":{"derived":{"id":"inline","expression":"errorRate","numerator":"rpc.server.requests"},"transform":"value","windowSeconds":60}}]}`)
	_, err = NewReader(inline).Series(bg, SeriesQuery{Derived: "inline", Transform: "value", WindowSeconds: 60})
	wantCode(t, "an object in a panel's query read as a definition", err, cssa.CodeInvalidRecord, cssa.ErrInvalid)

	e2 := newEngine(t, fc, nil)
	register(t, e2, derivedManifest)
	requests(t, e2, "a", 10, 0, 0, 0, 0)
	requests(t, e2, "a", 20, 9, 1, 0, 0)
	requests(t, e2, "b", 10, 0, 0, 0, 0)
	requests(t, e2, "b", 20, 1, 1, 0, 0)
	fc.Advance(30 * time.Second)
	res, err := NewReader(e2).Series(bg, SeriesQuery{Derived: "errors", Transform: "value", WindowSeconds: 60, GroupBy: []string{"tool"}})
	if err != nil || len(res.Series) != 2 {
		t.Fatalf("FAIL groupBy tool: %+v %v", res, err)
	}
	want := map[string]float64{"a": 0.1, "b": 0.5}
	for _, s := range res.Series {
		if len(s.Points) != 1 || s.Points[0].Value == nil || math.Abs(*s.Points[0].Value-want[s.Dimensions["tool"]]) > 1e-12 {
			t.Errorf("FAIL group %v: %+v", s.Dimensions, s.Points)
		}
	}
}

// TestReadQueryShape is row R13.
func TestReadQueryShape(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, func(o *cssa.Options) { o.Sizes.LocalRingBytes = 40 << 10 })
	register(t, e, derivedManifest)
	for i := range 40 {
		emit(t, e, logRec(cssa.LevelInfoNumber, fmt.Sprintf("%02d %s", i, strings.Repeat("x", 1000))))
	}
	emit(t, e, logRec(cssa.LevelWarnNumber, "warned"))
	r := NewReader(e)
	oldest := e.Stores(core.Mint()).Rings[core.ChannelLogs].Oldest()
	p, err := r.Records(bg, RecordsQuery{Channel: "logs", Limit: 1})
	if err != nil || len(p.Records) != 1 || p.Records[0].Position != oldest || oldest == 0 {
		t.Errorf("FAIL no cursor: %+v %v, want the oldest retained record at %d (> 0)", p, err, oldest)
	}
	logCur := p.Next

	requests(t, e, "a", 10, 0, 0, 0, 0)
	requests(t, e, "a", 20, 6, 2, 1, 5)
	emit(t, e, cssa.Record{Time: at(20), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState,
		State: &cssa.StateBody{Entity: "peer-1", SchemaID: "peer.connection", Revision: 1, Payload: []byte(`{"peer":"x","status":"connected"}`), ExpiresAt: at(3600)}})
	d, err := r.Records(bg, RecordsQuery{Channel: "default", Limit: 1})
	if err != nil {
		t.Fatal(err)
	}
	defCur := d.Next

	invalid := []struct {
		name string
		q    RecordsQuery
	}{
		{"a default-channel cursor on the logs channel", RecordsQuery{Channel: "logs", Limit: 10, Cursor: defCur}},
		{"a logs cursor on the default channel", RecordsQuery{Channel: "default", Limit: 10, Cursor: logCur}},
		{"severityMin on the default channel", RecordsQuery{Channel: "default", Limit: 10, SeverityMin: cssa.LevelWarnNumber}},
		{"kinds on the logs channel", RecordsQuery{Channel: "logs", Limit: 10, Kinds: []string{"event"}}},
		{"kind log on the default channel", RecordsQuery{Channel: "default", Limit: 10, Kinds: []string{"log"}}},
		{"an unknown channel", RecordsQuery{Channel: "bogus", Limit: 10}},
		{"limit 0", RecordsQuery{Channel: "logs"}},
		{"limit 501", RecordsQuery{Channel: "logs", Limit: 501}},
	}
	for _, c := range invalid {
		_, err := r.Records(bg, c.q)
		wantCode(t, c.name, err, cssa.CodeInvalidRecord, cssa.ErrInvalid)
	}
	w, err := r.Records(bg, RecordsQuery{Channel: "logs", Limit: 500, SeverityMin: cssa.LevelWarnNumber})
	if err != nil || len(w.Records) != 1 || w.Records[0].Log.Body != "warned" {
		t.Errorf("FAIL severityMin on the logs channel: %+v %v", w, err)
	}
	s, err := r.Records(bg, RecordsQuery{Source: "svc", Channel: "default", Limit: 500, Kinds: []string{"state"}})
	if err != nil || len(s.Records) != 1 || s.Records[0].Kind != cssa.KindState || s.Records[0].Channel != "default" {
		t.Errorf("FAIL kinds on the default channel, source named: %+v %v", s, err)
	}

	fc.Advance(30 * time.Second)
	dq := SeriesQuery{Source: "svc", Derived: "errors", Transform: "value", WindowSeconds: 60}
	if v := read1(t, r, "a derived series read like a descriptor series", dq); math.Abs(v-3.0/9.0) > 1e-12 {
		t.Errorf("FAIL derived series value %v", v)
	}
	seriesBad := []struct {
		name string
		q    SeriesQuery
		code cssa.Code
		sent error
	}{
		{"another source", SeriesQuery{Source: "other", DescriptorID: "svc.hits", Transform: "rate", WindowSeconds: 60}, cssa.CodeUnavailable, cssa.ErrUnavailable},
		{"both descriptorId and derived", SeriesQuery{DescriptorID: "svc.hits", Derived: "errors", Transform: "value", WindowSeconds: 60}, cssa.CodeInvalidRecord, cssa.ErrInvalid},
		{"neither descriptorId nor derived", SeriesQuery{Transform: "value", WindowSeconds: 60}, cssa.CodeInvalidRecord, cssa.ErrInvalid},
		{"window of 9 s", SeriesQuery{DescriptorID: "svc.hits", Transform: "rate", WindowSeconds: 9}, cssa.CodeInvalidRecord, cssa.ErrInvalid},
		{"window of 86401 s", SeriesQuery{DescriptorID: "svc.hits", Transform: "rate", WindowSeconds: 86401}, cssa.CodeInvalidRecord, cssa.ErrInvalid},
		{"an unknown descriptor", SeriesQuery{DescriptorID: "svc.nope", Transform: "rate", WindowSeconds: 60}, cssa.CodeUnknownDescriptor, cssa.ErrUnknownDescriptor},
		{"rate on a gauge", SeriesQuery{DescriptorID: "svc.depth", Transform: "rate", WindowSeconds: 60}, cssa.CodeInvalidRecord, cssa.ErrInvalid},
		{"quantile on a sum", SeriesQuery{DescriptorID: "svc.hits", Transform: "quantile", Quantile: 0.5, WindowSeconds: 60}, cssa.CodeInvalidRecord, cssa.ErrInvalid},
		{"a filter outside the allowlist", SeriesQuery{DescriptorID: "svc.hits", Transform: "rate", WindowSeconds: 60, Filters: map[string]string{"nope": "x"}}, cssa.CodeInvalidRecord, cssa.ErrInvalid},
	}
	for _, c := range seriesBad {
		_, err := r.Series(bg, c.q)
		wantCode(t, c.name, err, c.code, c.sent)
	}
	_, err = r.Records(bg, RecordsQuery{Source: "other", Channel: "default", Limit: 10})
	wantCode(t, "records of another source", err, cssa.CodeUnavailable, cssa.ErrUnavailable)
}

// TestSeriesTransforms: value, rate, increase and quantile over the window,
// filters and groupBy; quantiles from merged histograms, never averaged.
func TestSeriesTransforms(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	register(t, e)
	emit(t, e, sumAt("svc.hits", 10, 100, cssa.String("tool", "a")), sumAt("svc.hits", 30, 120, cssa.String("tool", "a")),
		sumAt("svc.hits", 10, 7, cssa.String("tool", "b")), sumAt("svc.hits", 30, 17, cssa.String("tool", "b")))
	hist := func(sec int, tool string, counts []uint64) cssa.Record {
		var n uint64
		for _, c := range counts {
			n += c
		}
		s := 0.0
		return cssa.Record{Time: at(sec), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric, Metric: &cssa.MetricBody{
			DescriptorID: "svc.latency", Attributes: cssa.Attributes{cssa.String("tool", tool)}, StartTime: t0,
			Histogram: &cssa.HistogramPoint{Count: n, Sum: &s, Bounds: []float64{1, 2, 4}, BucketCounts: counts}}}
	}
	emit(t, e, hist(10, "a", []uint64{0, 0, 0, 0}), hist(30, "a", []uint64{100, 0, 0, 0}),
		hist(10, "b", []uint64{0, 0, 0, 0}), hist(30, "b", []uint64{0, 0, 2, 0}))
	v := cssa.IntNum(5)
	emit(t, e, cssa.Record{Time: at(30), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Attributes: cssa.Attributes{cssa.String("queue", "q")}, Gauge: &cssa.GaugePoint{Value: &v}}})
	fc.Advance(40 * time.Second)
	r := NewReader(e)
	inc, err := r.Series(bg, SeriesQuery{DescriptorID: "svc.hits", Transform: "increase", WindowSeconds: 60, GroupBy: []string{}})
	if got := onePoint(t, "increase over both tools", inc, err); got != 30 {
		t.Errorf("FAIL increase %v, want 20+10", got)
	}
	rate, err := r.Series(bg, SeriesQuery{DescriptorID: "svc.hits", Transform: "rate", WindowSeconds: 60, Filters: map[string]string{"tool": "a"}})
	if got := onePoint(t, "rate of tool a", rate, err); math.Abs(got-1) > 1e-12 {
		t.Errorf("FAIL rate %v, want 20/20 s", got)
	}
	per, err := r.Series(bg, SeriesQuery{DescriptorID: "svc.hits", Transform: "increase", WindowSeconds: 60})
	if err != nil || len(per.Series) != 2 {
		t.Errorf("FAIL no groupBy: one series per dimension set, got %+v %v", per, err)
	}
	q, err := r.Series(bg, SeriesQuery{DescriptorID: "svc.latency", Transform: "quantile", Quantile: 0.99, WindowSeconds: 60, GroupBy: []string{}})
	// Merged: rank 100.98 of 102 falls in (2, 4], interpolated to 2.98. The
	// average of the two sources' p99s (0.99 and 3.98) would be 2.485.
	if got := onePoint(t, "merged p99", q, err); math.Abs(got-2.98) > 1e-9 {
		t.Errorf("FAIL merged p99 %v, want 2.98 from the merged histogram", got)
	}
	g, err := r.Series(bg, SeriesQuery{DescriptorID: "svc.depth", Transform: "value", WindowSeconds: 60})
	if got := onePoint(t, "gauge value", g, err); got != 5 {
		t.Errorf("FAIL gauge value %v, want 5", got)
	}
	tot, err := r.Series(bg, SeriesQuery{DescriptorID: "svc.hits", Transform: "value", WindowSeconds: 60, Filters: map[string]string{"tool": "b"}})
	if got := onePoint(t, "sum value is its latest total", tot, err); got != 17 {
		t.Errorf("FAIL sum value %v, want 17", got)
	}
	_, err = r.Series(bg, SeriesQuery{DescriptorID: "svc.hits", Transform: "value", WindowSeconds: 60, GroupBy: []string{}})
	wantCode(t, "value of several series in one group", err, cssa.CodeInvalidRecord, cssa.ErrInvalid)
}

// TestSnapshotContents: a snapshot is immutable and carries the generation,
// a watermark, asOf, freshness, missing sources, state and latest values;
// kinds selects them.
func TestSnapshotContents(t *testing.T) {
	fc := newFakeClock()
	e := newEngine(t, fc, nil)
	register(t, e)
	emit(t, e, sumAt("svc.hits", 10, 3, cssa.String("tool", "a")), cssa.Record{Time: at(10), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState,
		State: &cssa.StateBody{Entity: "peer-1", SchemaID: "peer.connection", Revision: 1, Payload: []byte(`{"peer":"x","status":"connected"}`), ExpiresAt: at(3600)}})
	r := NewReader(e)
	s, err := r.Snapshot(bg, SnapshotQuery{Sources: []string{"svc", "gone"}})
	if err != nil {
		t.Fatal(err)
	}
	st := e.Stores(core.Mint())
	if s.Generation != st.Generation || len(s.SnapshotID) != 32 || !s.AsOf.Equal(fc.Now()) || s.Watermark != st.Rings[core.ChannelDefault].Next() {
		t.Errorf("FAIL snapshot identity %+v", s)
	}
	if len(s.Freshness) != 1 || s.Freshness[0].Source != "svc" || s.Freshness[0].Status != "live" ||
		len(s.MissingSources) != 1 || s.MissingSources[0] != "gone" {
		t.Errorf("FAIL freshness %+v missing %v", s.Freshness, s.MissingSources)
	}
	// Row S35: state[] and latest[] are A.2 stored records.
	if len(s.State) != 1 || s.State[0].State == nil || s.State[0].State.Entity != "peer-1" || len(s.Latest) != 1 ||
		s.Latest[0].Metric == nil || s.Latest[0].Metric.Sum == nil || s.Latest[0].Metric.Sum.Value.Float() != 3 ||
		len(s.Latest[0].Metric.Attributes) != 1 || s.Latest[0].Metric.Attributes[0].Value.Str() != "a" {
		t.Errorf("FAIL state %+v latest %+v", s.State, s.Latest)
	}
	s.State[0].State.Payload[0] = 'X'
	again, _ := r.Snapshot(bg, SnapshotQuery{})
	if again.State[0].State.Payload[0] != '{' {
		t.Error("FAIL a snapshot shares memory with the engine")
	}
	k, err := r.Snapshot(bg, SnapshotQuery{Kinds: []string{"state"}})
	if err != nil || len(k.State) != 1 || len(k.Latest) != 0 {
		t.Errorf("FAIL kinds [state]: %+v %v", k, err)
	}
	_, err = r.Snapshot(bg, SnapshotQuery{Kinds: []string{"log"}})
	wantCode(t, "snapshot kind log", err, cssa.CodeInvalidRecord, cssa.ErrInvalid)
	src, err := r.Sources(bg)
	if err != nil || len(src) != 1 || src[0].Status != "live" || src[0].Source.InstanceID != e.Source().InstanceID {
		t.Errorf("FAIL sources %+v %v", src, err)
	}
}
