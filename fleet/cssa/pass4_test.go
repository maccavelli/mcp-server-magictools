package cssa_test

// CS1 pass 4 (0046-PLAN, "Phase CS1, pass 4 (2026-12-21)"; MADR record pass
// 14): the CS1 review's findings, as rows L2, R14, S4, S25 and X6.

import (
	"context"
	"encoding/json/jsontext"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

// capSecret ends every capped member: a secret whose value is 4 bytes, so
// the marker "[REDACTED]" would lengthen the member by 6.
const capSecret = " token=abcd"

// fill is a string of exactly n bytes that ends in capSecret.
func fill(n int) string { return strings.Repeat("x", n-len(capSecret)) + capSecret }

type capped struct {
	name string
	cap  int
	v    string
}

// cappedMembers lists each member A.1 or A.2 caps that r carries.
func cappedMembers(r cssa.Record) []capped {
	out := []capped{{"sessionId", cssa.MaxCorrelation, r.SessionID}, {"operationId", cssa.MaxCorrelation, r.OperationID},
		{"scope.version", cssa.MaxVersion, r.Scope.Version}}
	if r.Kind != cssa.KindLog {
		for _, a := range r.Attributes {
			if a.Value.Kind() == cssa.KindString {
				out = append(out, capped{"attributes." + a.Key, cssa.MaxAttrString, a.Value.Str()})
			}
		}
	}
	switch {
	case r.Log != nil:
		out = append(out, capped{"log.eventName", cssa.MaxEventName, r.Log.EventName}, capped{"log.severityText", cssa.MaxSeverityText, r.Log.SeverityText})
		if r.Log.Error != nil {
			out = append(out, capped{"log.error.type", cssa.MaxErrorType, r.Log.Error.Type})
		}
	case r.Span != nil:
		out = append(out, capped{"span.name", 256, r.Span.Name}, capped{"span.statusMessage", cssa.MaxStatusMessage, r.Span.StatusMessage})
	case r.Metric != nil:
		for _, a := range r.Metric.Attributes {
			out = append(out, capped{"metric.dimension." + a.Key, cssa.MaxAttrString, a.Value.Str()})
		}
	case r.State != nil:
		out = append(out, capped{"state.entity", cssa.MaxEntity, r.State.Entity})
	}
	return out
}

// TestRedactionKeepsCaps is row L2 as amended by record pass 14 (the CS1
// review's blocker 1): a member A.1 or A.2 caps, at its cap and holding a
// secret, is redacted and stays within its cap, in the ring and in a sink.
func TestRedactionKeepsCaps(t *testing.T) {
	sink := &memSink{t: t, name: "host"}
	e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{sink} })
	registerBasics(t, e)
	env := func(r cssa.Record) cssa.Record {
		r.SessionID, r.OperationID, r.Scope.Version = fill(cssa.MaxCorrelation), fill(cssa.MaxCorrelation), fill(cssa.MaxVersion)
		return r
	}
	note := cssa.Attributes{cssa.String("note", fill(cssa.MaxAttrString))}
	lg := env(logRec(9, "body"))
	lg.Log.EventName, lg.Log.SeverityText = fill(cssa.MaxEventName), fill(cssa.MaxSeverityText)
	lg.Log.Error = &cssa.ErrorInfo{Type: fill(cssa.MaxErrorType), Message: "m"}
	sp := env(cssa.Record{Time: t0.Add(time.Second), Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindSpan, TraceID: strings.Repeat("ab", 16), SpanID: "0123456789abcdef",
		Attributes: note,
		Span:       &cssa.SpanBody{Name: fill(256), SpanKind: "client", Start: t0, End: t0.Add(time.Second), DurationSeconds: 1, Status: "error", StatusMessage: fill(cssa.MaxStatusMessage)}})
	m := env(sumRec(1, t0.Add(-time.Hour), t0, cssa.String("tool", fill(cssa.MaxAttrString))))
	m.Attributes = note
	st := env(stRec(fill(cssa.MaxEntity), 1, t0, `{"peer":"p","status":"connected"}`))
	st.Attributes = note
	ev := env(evRec("tool.completed", `{"tool":"t","outcome":"ok","durationSeconds":1}`))
	for _, r := range []cssa.Record{lg, sp, m, st, ev} {
		if err := e.Emit(ctx, r); err != nil {
			t.Fatalf("emit %s: %v", r.Kind, err)
		}
	}
	ring := append(ringRecords(t, e, core.ChannelDefault), ringRecords(t, e, core.ChannelLogs)...)
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	for where, recs := range map[string][]cssa.Record{"ring": ring, "sink": sink.records()} {
		if len(recs) != 5 {
			t.Errorf("FAIL %s holds %d records, want 5", where, len(recs))
		}
		for _, r := range recs {
			for _, c := range cappedMembers(r) {
				if c.v == "" {
					continue
				}
				if len(c.v) > c.cap {
					t.Errorf("FAIL %s, %s record: %s is %d bytes after redaction, over its cap of %d", where, r.Kind, c.name, len(c.v), c.cap)
				}
				if strings.Contains(c.v, "abcd") {
					t.Errorf("FAIL %s, %s record: %s kept its secret: %q", where, r.Kind, c.name, c.v)
				}
			}
		}
	}
}

// TestRingRefusalTakesNoSeq is row R14 (record pass 14; the CS1 review,
// engine.go:638): a record its ring partition cannot hold is refused with
// ErrTooLarge, takes no seq, reaches no ring or sink, and is counted.
func TestRingRefusalTakesNoSeq(t *testing.T) {
	sink := &memSink{t: t, name: "host"}
	// Rings of 4 KiB each: an error partition of 409 bytes, a main one of 3687.
	e := newEngine(t, func(o *cssa.Options) {
		o.Sinks = []cssa.Sink{sink}
		o.Sizes = cssa.Sizes{LocalRingBytes: 8 << 10}
	})
	big := logRec(17, "too big for the error partition "+strings.Repeat("e", 600))
	wantCode(t, "an ERROR record over its partition", e.Emit(ctx, big), cssa.ErrTooLarge, cssa.CodeTooLarge)
	for _, r := range []cssa.Record{logRec(9, "info"), logRec(17, "err")} {
		if err := e.Emit(ctx, r); err != nil {
			t.Fatalf("emit %q: %v", r.Log.Body, err)
		}
	}
	var seqs []uint64
	for _, r := range ringRecords(t, e, core.ChannelLogs) {
		seqs = append(seqs, r.Seq)
	}
	if len(seqs) != 2 || seqs[0] != 0 || seqs[1] != 1 {
		t.Errorf("FAIL log ring seqs %v, want [0 1]: a refused record took a seq with no record and no gap", seqs)
	}
	if n := e.Stores(core.Mint()).Rings[core.ChannelLogs].Stats().Refused; n != 1 {
		t.Errorf("FAIL refusals counted %d, want 1", n)
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	recs := sink.records()
	for _, r := range recs {
		if strings.HasPrefix(r.Log.Body, "too big") {
			t.Errorf("FAIL the sink was handed the refused record (seq %d)", r.Seq)
		}
	}
	if len(recs) != 2 {
		t.Errorf("FAIL the sink holds %d records, want 2", len(recs))
	}
}

// acceptAll is a ManifestValidator that accepts every manifest.
type acceptAll struct{}

func (acceptAll) Validate(jsontext.Value, *cssa.Catalog) error { return nil }

// otherStateDoc is a second document under peer.connection's ID.
var otherStateDoc = strings.Replace(stateDoc, `"lastError":{"type":"string","maxLength":1024}`, `"lastError":{"type":"string","maxLength":512}`, 1)

// TestCatalogDuplicates is row S4 as amended by record pass 14 (the CS1
// review, catalog.go:203-218): one schema ID twice in one call is one schema
// when the documents match and a conflict when they do not; an identical
// re-registration changes nothing.
func TestCatalogDuplicates(t *testing.T) {
	e := newEngine(t, func(o *cssa.Options) { o.Manifests = acceptAll{} })
	if otherStateDoc == stateDoc {
		t.Fatal("otherStateDoc is not another document")
	}
	two := cssa.Catalog{StateSchemas: []cssa.Schema{{ID: "peer.connection", Document: jsontext.Value(stateDoc)}, {ID: "peer.connection", Document: jsontext.Value(otherStateDoc)}}}
	wantCode(t, "one ID, two documents, one call", e.Register(ctx, two), cssa.ErrConflict, cssa.CodeConflict)
	if n := len(e.Catalog(core.Mint()).StateSchemas); n != 0 {
		t.Errorf("FAIL a refused call stored %d schemas", n)
	}
	same := cssa.Catalog{StateSchemas: []cssa.Schema{{ID: "peer.connection", Document: jsontext.Value(stateDoc)}, {ID: "peer.connection", Document: jsontext.Value(stateDoc)}}}
	if err := e.Register(ctx, same); err != nil {
		t.Fatalf("FAIL one ID, one document twice: %v", err)
	}
	if n := len(e.Catalog(core.Mint()).StateSchemas); n != 1 {
		t.Errorf("FAIL one document twice in one call listed %d times, want once", n)
	}
	full := cssa.Catalog{
		Descriptors:  []cssa.Descriptor{{ID: "svc.hits", Name: "svc.hits", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true}},
		EventSchemas: []cssa.Schema{{ID: "tool.completed", Document: jsontext.Value(eventDoc)}},
		StateSchemas: []cssa.Schema{{ID: "peer.connection", Document: jsontext.Value(stateDoc)}},
		Manifests:    []jsontext.Value{jsontext.Value(`{"dashboardId":"d"}`)},
	}
	for i := range 2 {
		if err := e.Register(ctx, full); err != nil {
			t.Fatalf("FAIL identical registration %d: %v", i+1, err)
		}
	}
	c := e.Catalog(core.Mint())
	if len(c.Descriptors) != 1 || len(c.EventSchemas) != 1 || len(c.StateSchemas) != 1 || len(c.Manifests) != 1 {
		t.Errorf("FAIL after identical re-registrations: %d descriptors, %d event schemas, %d state schemas, %d manifests; want 1 each",
			len(c.Descriptors), len(c.EventSchemas), len(c.StateSchemas), len(c.Manifests))
	}
}

// callingValidator calls back into the engine from Validate (row X6).
type callingValidator struct {
	e     *cssa.Engine
	calls []error
}

func (v *callingValidator) Validate(jsontext.Value, *cssa.Catalog) error {
	if _, ok := v.e.Descriptor("rpc.server.requests"); !ok {
		v.calls = append(v.calls, errors.New("Descriptor found no template"))
	}
	_ = v.e.Catalog(core.Mint())
	v.calls = append(v.calls, v.e.Emit(context.Background(), logRec(9, "from the validator")))
	v.calls = append(v.calls, v.e.Register(context.Background(), cssa.Catalog{Descriptors: []cssa.Descriptor{
		{ID: "svc.inner", Name: "svc.inner", Instrument: "gauge", Unit: "1", ValueType: "int"}}}))
	return nil
}

// TestValidatorMayCallEngine is row X6 (record pass 14; the CS1 review,
// catalog.go:273): Register calls the validator with no engine lock held, so
// a validator that calls the engine returns; a deadlock fails the test after
// 10 s instead of hanging it.
func TestValidatorMayCallEngine(t *testing.T) {
	v := &callingValidator{}
	e := newEngine(t, func(o *cssa.Options) { o.Manifests = v })
	v.e = e
	done := make(chan error, 1)
	go func() {
		done <- e.Register(context.Background(), cssa.Catalog{
			Descriptors: []cssa.Descriptor{{ID: "svc.outer", Name: "svc.outer", Instrument: "gauge", Unit: "1", ValueType: "int"}},
			Manifests:   []jsontext.Value{jsontext.Value(`{"dashboardId":"d"}`)},
		})
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Errorf("FAIL Register: %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("FAIL Register did not return within 10 s: a validator that calls the engine deadlocked (row X6)")
	}
	for i, err := range v.calls {
		if err != nil {
			t.Errorf("FAIL engine call %d from the validator: %v", i, err)
		}
	}
	for _, id := range []cssa.DescriptorID{"svc.outer", "svc.inner"} {
		if _, ok := e.Descriptor(id); !ok {
			t.Errorf("FAIL %s not registered", id)
		}
	}
}

// availabilityDoc is a second state schema, to report the same entity value.
const availabilityDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/provider.availability",` +
	`"type":"object","additionalProperties":false,"required":["status"],"properties":{"status":{"type":"string","enum":["up","down"]}}}`

// TestStateKeyedBySchemaAndEntity is row S25 (record pass 14; owner ruling
// "Key by (schemaId, entity) (Recommended)"): two schemas reporting one
// entity value are two entities, neither overwriting, refusing nor
// tombstoning the other, listed by schema, then entity.
func TestStateKeyedBySchemaAndEntity(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	if err := e.Register(ctx, cssa.Catalog{StateSchemas: []cssa.Schema{{ID: "provider.availability", Document: jsontext.Value(availabilityDoc)}}}); err != nil {
		t.Fatal(err)
	}
	peer := stRec("shared", 1, t0, `{"peer":"a","status":"connected"}`)
	avail := stRec("shared", 1, t0, `{"status":"up"}`)
	avail.State.SchemaID = "provider.availability"
	for _, r := range []cssa.Record{peer, avail} {
		if err := e.Emit(ctx, r); err != nil {
			t.Errorf("FAIL %s's entity %q, revision 1: %v", r.State.SchemaID, r.State.Entity, err)
		}
	}
	tomb := stRec("shared", 2, t0.Add(5*time.Second), "null")
	tomb.State.Tombstone = true
	if err := e.Emit(ctx, tomb); err != nil {
		t.Fatalf("tombstone: %v", err)
	}
	list := e.Stores(core.Mint()).State.List(t0)
	if len(list) != 2 {
		t.Fatalf("FAIL %d entities stored, want 2 (one per schema)", len(list))
	}
	if list[0].SchemaID != "peer.connection" || list[1].SchemaID != "provider.availability" {
		t.Errorf("FAIL order %s, %s; want by schema, then entity", list[0].SchemaID, list[1].SchemaID)
	}
	if !list[0].Tombstone || list[1].Tombstone || string(list[1].Payload) != `{"status":"up"}` || list[1].Revision != 1 {
		t.Errorf("FAIL one schema's tombstone reached the other: %+v", list)
	}
}
