package cssa_test

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

var ctx = context.Background()

func wantCode(t *testing.T, name string, err error, sentinel error, code cssa.Code) {
	t.Helper()
	var ce *cssa.Error
	if !errors.Is(err, sentinel) || !errors.As(err, &ce) || ce.Code != code {
		t.Errorf("FAIL %s: err = %v, want %v with code %d", name, err, sentinel, code)
	}
}

func sumRec(v int64, start time.Time, at time.Time, attrs ...cssa.Attribute) cssa.Record {
	return cssa.Record{Time: at, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.requests", StartTime: start, Sum: &cssa.SumPoint{Value: cssa.IntNum(v)}, Attributes: attrs}}
}

func TestRecordUnion(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	two := logRec(9, "x")
	two.Metric = &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: ptr(cssa.IntNum(1))}}
	wantCode(t, "two bodies", e.Emit(ctx, two), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wrong := logRec(9, "x")
	wrong.Kind = cssa.KindEvent
	wantCode(t, "kind log body with kind event", e.Emit(ctx, wrong), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	ev := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindLog,
		Event: &cssa.EventBody{Name: "tool.completed", Payload: jsontext.Value(`{"tool":"t","outcome":"ok","durationSeconds":1}`)}}
	wantCode(t, "kind log carrying an event body", e.Emit(ctx, ev), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	none := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindLog}
	wantCode(t, "no body", e.Emit(ctx, none), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	if err := e.Emit(ctx, logRec(9, "ok")); err != nil {
		t.Fatalf("valid log refused: %v", err)
	}
}

func ptr[T any](v T) *T { return &v }

func TestPresenceSemantics(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	g := func(p *cssa.GaugePoint) cssa.Record {
		return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric, Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: p}}
	}
	if err := e.Emit(ctx, g(&cssa.GaugePoint{Value: ptr(cssa.IntNum(0))})); err != nil {
		t.Fatalf("zero gauge refused: %v", err)
	}
	if err := e.Emit(ctx, g(&cssa.GaugePoint{Status: "unavailable", Reason: "unsupported_os"})); err != nil {
		t.Fatalf("unavailable gauge refused: %v", err)
	}
	wantCode(t, "status without reason", e.Emit(ctx, g(&cssa.GaugePoint{Status: "unavailable"})), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wantCode(t, "value and status", e.Emit(ctx, g(&cssa.GaugePoint{Value: ptr(cssa.IntNum(0)), Status: "unavailable", Reason: "not_ready"})), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wantCode(t, "neither", e.Emit(ctx, g(&cssa.GaugePoint{})), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	recs := ringRecords(t, e, core.ChannelDefault)
	if len(recs) != 2 {
		t.Fatalf("stored %d records", len(recs))
	}
	zero, unav := recs[0].Metric.Gauge, recs[1].Metric.Gauge
	if zero.Value == nil || zero.Value.I != 0 || zero.Status != "" {
		t.Errorf("zero gauge stored as %+v", zero)
	}
	if unav.Value != nil || unav.Status != "unavailable" || unav.Reason != "unsupported_os" {
		t.Errorf("unavailable gauge stored as %+v, want a status and no number", unav)
	}
	b, _ := recs[1].Encode()
	if strings.Contains(string(b), `"value"`) {
		t.Errorf("unavailable gauge encodes a value: %s", b)
	}
}

func TestDescriptorConflict(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	d := cssa.Descriptor{ID: "svc.requests", Name: "svc.requests", Instrument: "sum", Unit: "By", ValueType: "int", Monotonic: true,
		Dimensions: []cssa.Dimension{{Name: "tool"}, {Name: "token"}}}
	err := e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{d}})
	wantCode(t, "unit conflict", err, cssa.ErrConflict, cssa.CodeConflict)
	if err == nil || !strings.Contains(err.Error(), "svc.requests") {
		t.Errorf("conflict does not name the ID: %v", err)
	}
	if got, _ := e.Descriptor("svc.requests"); got.Unit != "1" {
		t.Errorf("conflicting registration overwrote the descriptor: unit %q", got.Unit)
	}
	d.Unit, d.Instrument = "1", "gauge"
	wantCode(t, "instrument conflict", e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{d}}), cssa.ErrConflict, cssa.CodeConflict)
	// The same descriptor again is idempotent.
	d.Instrument = "sum"
	if err := e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{d}}); err != nil {
		t.Errorf("identical re-registration refused: %v", err)
	}
	// Atomic: a catalog with one bad item stores nothing.
	ok := cssa.Descriptor{ID: "svc.new", Name: "svc.new", Instrument: "gauge", Unit: "1", ValueType: "int"}
	bad := d
	bad.Unit = "s"
	_ = e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{ok, bad}})
	if _, found := e.Descriptor("svc.new"); found {
		t.Error("a failed catalog put stored part of itself")
	}
}

func histRec(bounds []float64, counts []uint64, count uint64) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric, Metric: &cssa.MetricBody{
		DescriptorID: "svc.latency", StartTime: t0.Add(-time.Second),
		Histogram: &cssa.HistogramPoint{Count: count, Bounds: bounds, BucketCounts: counts}}}
}

func TestHistogramInvariants(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	b := cssa.TemplateBuckets("s")
	counts := make([]uint64, len(b)+1)
	counts[3] = 2
	if err := e.Emit(ctx, histRec(b, counts, 2)); err != nil {
		t.Fatalf("valid histogram refused: %v", err)
	}
	unsorted := append([]float64(nil), b...)
	unsorted[0], unsorted[1] = unsorted[1], unsorted[0]
	wantCode(t, "unsorted bounds", e.Emit(ctx, histRec(unsorted, counts, 2)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wantCode(t, "counts not summing to count", e.Emit(ctx, histRec(b, counts, 3)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wantCode(t, "wrong number of buckets", e.Emit(ctx, histRec(b, counts[1:], 2)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
}

func TestBucketTemplates(t *testing.T) {
	e := newEngine(t, nil)
	cases := []struct {
		unit string
		want []float64
	}{{"s", cssa.TemplateBuckets("s")}, {"By", cssa.TemplateBuckets("By")}, {"1", cssa.TemplateBuckets("1")}, {"{token}", cssa.TemplateBuckets("1")}}
	for i, c := range cases {
		id := cssa.DescriptorID("svc.h" + string(rune('a'+i)))
		if err := e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{{ID: id, Name: string(id), Instrument: "histogram", Unit: c.unit, ValueType: "double"}}}); err != nil {
			t.Fatal(err)
		}
		got, _ := e.Descriptor(id)
		if len(got.Buckets) != len(c.want) || got.Buckets[len(got.Buckets)-1] != c.want[len(c.want)-1] {
			t.Errorf("FAIL unit %q inherits %v", c.unit, got.Buckets)
		}
	}
	if d := cssa.TemplateBuckets("s"); d[len(d)-1] != 300 {
		last := d[len(d)-1]
		t.Errorf("duration template ends at %v, want 300 (Q9)", last)
	}
	if sz := cssa.TemplateBuckets("By"); sz[0] != 1024 || sz[10] != 1<<30 {
		t.Errorf("size template %v", sz)
	}
}

func TestTraceIdentity(t *testing.T) {
	e := newEngine(t, nil)
	tr := func(trace, span, parent, flags string) cssa.Record {
		r := logRec(9, "x")
		r.TraceID, r.SpanID, r.ParentSpanID, r.TraceFlags = trace, span, parent, flags
		return r
	}
	good := strings.Repeat("a1", 16)
	if err := e.Emit(ctx, tr(good, "0123456789abcdef", "fedcba9876543210", "01")); err != nil {
		t.Fatalf("valid trace refused: %v", err)
	}
	for name, r := range map[string]cssa.Record{
		"all-zero traceId":     tr(strings.Repeat("0", 32), "", "", ""),
		"uppercase traceId":    tr(strings.ToUpper(good), "", "", ""),
		"short traceId":        tr(good[:30], "", "", ""),
		"spanId without trace": tr("", "0123456789abcdef", "", ""),
		"all-zero spanId":      tr(good, strings.Repeat("0", 16), "", ""),
		"flags without trace":  tr("", "", "", "01"),
		"parent without trace": tr("", "", "0123456789abcdef", ""),
	} {
		wantCode(t, name, e.Emit(ctx, r), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	}
}

func TestMonotonicDecreaseRejected(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	start := t0.Add(-time.Minute)
	if err := e.Emit(ctx, sumRec(10, start, t0)); err != nil {
		t.Fatal(err)
	}
	wantCode(t, "decrease with an unchanged start", e.Emit(ctx, sumRec(5, start, t0.Add(time.Second))), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	if err := e.Emit(ctx, sumRec(5, t0, t0.Add(2*time.Second))); err != nil {
		t.Errorf("reset with a new start refused: %v", err)
	}
	if n := len(ringRecords(t, e, core.ChannelDefault)); n != 2 {
		t.Errorf("stored %d records, want 2 (the decrease refused)", n)
	}
}

func TestFleetTemplatesNotRedefinable(t *testing.T) {
	e := newEngine(t, nil)
	d := cssa.Descriptor{ID: "rpc.server.duration", Name: "rpc.server.duration", Instrument: "histogram", Unit: "s", ValueType: "double"}
	wantCode(t, "a source redefines a template", e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{d}}), cssa.ErrConflict, cssa.CodeConflict)
	got, ok := e.Descriptor("rpc.server.duration")
	if !ok || len(got.Dimensions) != 2 || got.Owner != "fleet" {
		t.Errorf("template replaced: %+v", got)
	}
}

// recordingValidator keeps the catalog Register hands it and accepts.
type recordingValidator struct{ got []*cssa.Catalog }

func (v *recordingValidator) Validate(_ jsontext.Value, c *cssa.Catalog) error {
	v.got = append(v.got, c)
	return nil
}

// TestValidatorSeesFleetTemplates: Register hands the manifest validator the
// source's catalog merged with the fleet templates (A.3), which a source uses
// without declaring them, so a manifest over rpc.server.requests resolves
// (0046-PLAN Phase CS1, pass 3: the dashboard unit's validator gap, option 2).
// The templates handed over are copies: changing one changes nothing in the
// engine.
func TestValidatorSeesFleetTemplates(t *testing.T) {
	v := &recordingValidator{}
	e := newEngine(t, func(o *cssa.Options) { o.Manifests = v })
	own := cssa.Descriptor{ID: "svc.calls", Name: "svc.calls", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true, Temporality: "cumulative"}
	err := e.Register(ctx, cssa.Catalog{Descriptors: []cssa.Descriptor{own}, Manifests: []jsontext.Value{jsontext.Value(`{}`)}})
	if err != nil || len(v.got) != 1 {
		t.Fatalf("FAIL Register = %v with %d validator calls, want nil and 1", err, len(v.got))
	}
	byID := map[cssa.DescriptorID]cssa.Descriptor{}
	for _, d := range v.got[0].Descriptors {
		if _, dup := byID[d.ID]; dup {
			t.Errorf("FAIL descriptor %s handed to the validator twice", d.ID)
		}
		byID[d.ID] = d
	}
	if _, ok := byID["svc.calls"]; !ok {
		t.Errorf("FAIL the source's own descriptor missing from the validator's catalog")
	}
	for _, id := range []cssa.DescriptorID{"rpc.server.requests", "rpc.server.duration", "process.memory.resident", "cssa.late_samples"} {
		want, ok := e.Descriptor(id)
		got, handed := byID[id]
		if !ok || !handed || !reflect.DeepEqual(got, want) {
			t.Errorf("FAIL template %s: handed %v (%+v), want the engine's %+v", id, handed, got, want)
		}
	}
	if d, ok := byID["rpc.server.requests"]; ok && len(d.Dimensions) > 0 {
		d.Dimensions[0].Name = "changed"
		if after, _ := e.Descriptor("rpc.server.requests"); after.Dimensions[0].Name == "changed" {
			t.Errorf("FAIL the validator's template shares memory with the engine's")
		}
	}
}

func TestRestrictedSchemaProfileAtRegister(t *testing.T) {
	e := newEngine(t, nil)
	bad := strings.Replace(eventDoc, `"maxLength":128`, `"$ref":"#/x"`, 1)
	err := e.Register(ctx, cssa.Catalog{EventSchemas: []cssa.Schema{{ID: "tool.completed", Document: jsontext.Value(bad)}}})
	wantCode(t, "$ref at catalog.put", err, cssa.ErrInvalid, cssa.CodeInvalidRecord)
	if err == nil || !strings.Contains(err.Error(), "/properties/tool/$ref") {
		t.Errorf("refusal does not name the pointer: %v", err)
	}
	if _, err := cssa.ParseSchema("tool.completed", []byte(bad)); err == nil || !strings.Contains(err.Error(), "/properties/tool") {
		t.Errorf("ParseSchema: %v", err)
	}
	if _, err := cssa.ParseSchema("Bad Name", []byte(eventDoc)); err == nil {
		t.Error("ParseSchema accepted an id outside the descriptor-ID pattern")
	}
}

func TestSpanTimeInvariants(t *testing.T) {
	e := newEngine(t, nil)
	sp := func(dur float64, status, msg string) cssa.Record {
		end := t0.Add(time.Second)
		return cssa.Record{Time: end, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindSpan, TraceID: strings.Repeat("ab", 16), SpanID: "0123456789abcdef",
			Span: &cssa.SpanBody{Name: "op", SpanKind: "server", Start: t0, End: end, DurationSeconds: dur, Status: status, StatusMessage: msg}}
	}
	if err := e.Emit(ctx, sp(1.0005, "error", "boom")); err != nil {
		t.Fatalf("span within 1 ms refused: %v", err)
	}
	wantCode(t, "duration off by 2 ms", e.Emit(ctx, sp(1.002, "ok", "")), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wantCode(t, "statusMessage with ok", e.Emit(ctx, sp(1, "ok", "fine")), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	r := sp(1, "ok", "")
	r.Time = t0
	wantCode(t, "time not end", e.Emit(ctx, r), cssa.ErrInvalid, cssa.CodeInvalidRecord)
}

func evRec(name, payload string) cssa.Record {
	return cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindEvent, Event: &cssa.EventBody{Name: name, Payload: jsontext.Value(payload)}}
}

func TestEventCarriesNoAttributes(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	r := evRec("tool.completed", `{"tool":"t","outcome":"ok","durationSeconds":1}`)
	r.Attributes = cssa.Attributes{cssa.String("k", "v")}
	wantCode(t, "event with attributes", e.Emit(ctx, r), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	// An event at every cap of its schema fits 16 KiB without a cut.
	full := evRec("tool.completed", `{"tool":"`+strings.Repeat(`\u0001`, 128)+`","outcome":"protocol_error","durationSeconds":1.2345678901234567e-300}`)
	full.Scope.Version = strings.Repeat("\x01", 64)
	full.SessionID, full.OperationID = strings.Repeat("\x01", 128), strings.Repeat("\x01", 128)
	if err := e.Emit(ctx, full); err != nil {
		t.Fatalf("event at every cap refused: %v", err)
	}
	recs := ringRecords(t, e, core.ChannelDefault)
	b, _ := recs[len(recs)-1].Encode()
	if len(b) > cssa.MaxRecordBytes {
		t.Fatalf("event at every cap encodes to %d bytes", len(b))
	}
	if !strings.Contains(string(recs[len(recs)-1].Event.Payload), `protocol_error`) {
		t.Error("payload cut")
	}
	// Logs keep their attributes.
	l := logRec(9, "x")
	l.Attributes = cssa.Attributes{cssa.String("k", "v")}
	if err := e.Emit(ctx, l); err != nil {
		t.Errorf("log with attributes refused: %v", err)
	}
}

func TestSchemaStringRedactionNeverLengthens(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	// A payload string at its maxLength holding a secret.
	long := "xoxb-" + strings.Repeat("1", 123)
	if err := e.Emit(ctx, evRec("tool.completed", `{"tool":"`+long+`","outcome":"ok","durationSeconds":1}`)); err != nil {
		t.Fatalf("payload at maxLength refused: %v", err)
	}
	// A match shorter than 10 bytes becomes stars; the string keeps its length.
	if err := e.Emit(ctx, evRec("tool.completed", `{"tool":"pwd=abcd","outcome":"ok","durationSeconds":1}`)); err != nil {
		t.Fatal(err)
	}
	recs := ringRecords(t, e, core.ChannelDefault)
	first, second := string(recs[0].Event.Payload), string(recs[1].Event.Payload)
	if !strings.Contains(first, `"tool":"`+redact.Marker+`"`) || strings.Contains(first, "xoxb") {
		t.Errorf("long match not replaced by the marker: %s", first)
	}
	if !strings.Contains(second, `"tool":"pwd=****"`) {
		t.Errorf("short match not replaced by stars: %s", second)
	}
	// Validation runs first: a payload over maxLength is refused even though
	// redaction would shorten it below.
	over := "xoxb-" + strings.Repeat("1", 124)
	wantCode(t, "over maxLength before redaction", e.Emit(ctx, evRec("tool.completed", `{"tool":"`+over+`","outcome":"ok","durationSeconds":1}`)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	// State payloads too.
	st := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState, State: &cssa.StateBody{
		Entity: "p1", SchemaID: "peer.connection", Revision: 1, ExpiresAt: t0.Add(time.Hour),
		Payload: jsontext.Value(`{"peer":"pwd=abcd","status":"connected"}`)}}
	if err := e.Emit(ctx, st); err != nil {
		t.Fatal(err)
	}
	recs = ringRecords(t, e, core.ChannelDefault)
	if p := string(recs[len(recs)-1].State.Payload); !strings.Contains(p, `"peer":"pwd=****"`) {
		t.Errorf("state payload: %s", p)
	}
}

func TestSchemaPatternBeforeRedaction(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	// "token=abcd1234" matches the pattern; redaction rewrites it after.
	if err := e.Emit(ctx, evRec("test.pattern", `{"key":"token=abcd1234"}`)); err != nil {
		t.Fatalf("matching payload refused at Emit: %v", err)
	}
	recs := ringRecords(t, e, core.ChannelDefault)
	if p := string(recs[0].Event.Payload); strings.Contains(p, "abcd1234") {
		t.Errorf("payload not redacted after validation: %s", p)
	}
	wantCode(t, "non-matching payload at Emit", e.Emit(ctx, evRec("test.pattern", `{"key":"NOT-MATCHING"}`)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
}

func TestEnvelopeCaps(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	r := logRec(9, "x")
	r.Scope.Version = strings.Repeat("v", 65)
	wantCode(t, "65-byte scope.version", e.Emit(ctx, r), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	r.Scope.Version = strings.Repeat("v", 64)
	if err := e.Emit(ctx, r); err != nil {
		t.Errorf("64-byte scope.version refused: %v", err)
	}
	wantCode(t, "event name Tool.Completed", e.Emit(ctx, evRec("Tool.Completed", `{}`)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	r = logRec(9, "x")
	r.Scope.Name = "Bad Scope"
	wantCode(t, "scope name", e.Emit(ctx, r), cssa.ErrInvalid, cssa.CodeInvalidRecord)
}

func stRec(entity string, rev uint64, at time.Time, payload string) cssa.Record {
	return cssa.Record{Time: at, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState, State: &cssa.StateBody{
		Entity: entity, SchemaID: "peer.connection", Revision: rev, ExpiresAt: t0.Add(time.Hour), Payload: jsontext.Value(payload)}}
}

func TestStateUpdateRules(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	s := e.Stores(core.Mint()).State
	if err := e.Emit(ctx, stRec("p", 1, t0, `{"peer":"a","status":"connecting"}`)); err != nil {
		t.Fatal(err)
	}
	if err := e.Emit(ctx, stRec("p", 2, t0.Add(500*time.Millisecond), `{"peer":"a","status":"connected"}`)); err != nil {
		t.Fatalf("second update within 1 s refused at the producer: %v", err)
	}
	if got, _, _ := s.Get("peer.connection", "p", t0); got.Revision != 2 || s.Coalesced() != 1 {
		t.Errorf("producer kept revision %d, coalesced %d; want the latest, coalesced", got.Revision, s.Coalesced())
	}
	big := `{"peer":"a","status":"connected","lastError":"e","detail":["` + strings.Repeat("e", 1024) + `","` + strings.Repeat("e", 1024) + `","` + strings.Repeat("e", 1024) + `","` + strings.Repeat("e", 1024) + `"]}`
	wantCode(t, "payload over 4 KiB", e.Emit(ctx, stRec("q", 1, t0, big)), cssa.ErrTooLarge, cssa.CodeTooLarge)
	wantCode(t, "revision not greater", e.Emit(ctx, stRec("p", 2, t0.Add(5*time.Second), `{"peer":"a","status":"connected"}`)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	past := stRec("x", 1, t0, `{"peer":"a","status":"degraded"}`)
	past.State.ExpiresAt = t0.Add(-time.Minute)
	if err := e.Emit(ctx, past); err != nil {
		t.Fatalf("past expiresAt refused: %v", err)
	}
	if _, expired, ok := s.Get("peer.connection", "x", t0); !ok || !expired {
		t.Errorf("past expiresAt not stored as expired")
	}
	tomb := stRec("p", 3, t0.Add(10*time.Second), "null")
	tomb.State.Tombstone = true
	if err := e.Emit(ctx, tomb); err != nil {
		t.Errorf("tombstone refused: %v", err)
	}
}
