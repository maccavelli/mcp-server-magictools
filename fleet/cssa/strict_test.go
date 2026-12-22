package cssa_test

import (
	"encoding/json/jsontext"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

// TestPayloadStrictDecoding: an event or state payload with a duplicate
// member name or invalid UTF-8 is refused at Emit and stored nowhere, never
// stored as null or half-redacted (finding I2; rows S19, S21).
func TestPayloadStrictDecoding(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	wantCode(t, "event with a duplicate member", e.Emit(ctx, evRec("tool.completed", `{"tool":"x","tool":"y","outcome":"ok","durationSeconds":1}`)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wantCode(t, "state with a duplicate member", e.Emit(ctx, stRec("p1", 1, t0, `{"peer":"a","peer":"b","status":"connected"}`)), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	wantCode(t, "event with invalid UTF-8", e.Emit(ctx, evRec("tool.completed", "{\"tool\":\"\xff\",\"outcome\":\"ok\",\"durationSeconds\":1}")), cssa.ErrInvalid, cssa.CodeInvalidRecord)
	if recs := ringRecords(t, e, core.ChannelDefault); len(recs) != 0 {
		t.Errorf("FAIL %d refused records stored; the first: %+v", len(recs), recs[0].Event)
	}
	if ent, _, ok := e.Stores(core.Mint()).State.Get("peer.connection", "p1", t0); ok {
		t.Errorf("FAIL a refused state stored: %q", ent.Payload)
	}
}

// TestCatalogReturnsCopies: neither the caller's catalog nor a returned
// descriptor or catalog shares memory with the engine's (finding M1).
func TestCatalogReturnsCopies(t *testing.T) {
	e := newEngine(t, nil)
	doc := []byte(eventDoc)
	in := cssa.Catalog{
		Descriptors: []cssa.Descriptor{{ID: "svc.h", Name: "svc.h", Instrument: "histogram", Unit: "s", ValueType: "double",
			Buckets: []float64{1, 2, 3}, Dimensions: []cssa.Dimension{{Name: "tool", Values: []string{"a", "b"}}}}},
		EventSchemas: []cssa.Schema{{ID: "tool.completed", Document: jsontext.Value(doc)}},
	}
	if err := e.Register(ctx, in); err != nil {
		t.Fatal(err)
	}
	in.Descriptors[0].Buckets[0], in.Descriptors[0].Dimensions[0].Values[0] = 99, "z"
	doc[0] = ' '
	got, _ := e.Descriptor("svc.h")
	if got.Buckets[0] != 1 || got.Dimensions[0].Values[0] != "a" {
		t.Errorf("FAIL the caller's catalog reached the engine: %+v", got)
	}
	got.Buckets[0], got.Dimensions[0].Values[0] = 98, "y"
	if again, _ := e.Descriptor("svc.h"); again.Buckets[0] != 1 || again.Dimensions[0].Values[0] != "a" {
		t.Errorf("FAIL a returned descriptor reached the engine: %+v", again)
	}
	tmpl, _ := e.Descriptor("rpc.server.requests")
	tmpl.Dimensions[1].Values[0] = "changed"
	if again, _ := e.Descriptor("rpc.server.requests"); again.Dimensions[1].Values[0] != "ok" {
		t.Errorf("FAIL a returned template reached the engine: %+v", again.Dimensions)
	}
	c := e.Catalog(core.Mint())
	c.Descriptors[0].Buckets[0] = 97
	c.EventSchemas[0].Document[0] = 'x'
	again := e.Catalog(core.Mint())
	if again.Descriptors[0].Buckets[0] != 1 || again.EventSchemas[0].Document[0] != '{' {
		t.Errorf("FAIL a returned catalog reached the engine: buckets %v, document %q", again.Descriptors[0].Buckets, again.EventSchemas[0].Document[:1])
	}
	if b := cssa.TemplateBuckets("s"); b != nil {
		b[0] = 42
		if cssa.TemplateBuckets("s")[0] != 0.001 {
			t.Errorf("FAIL TemplateBuckets returned the template itself")
		}
	}
}

// TestDecodeRecordStrict: DecodeRecord refuses an unknown member, a
// duplicate member and invalid UTF-8 (A.2's closed records).
func TestDecodeRecordStrict(t *testing.T) {
	good := logRec(9, "x")
	b, err := good.Encode()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cssa.DecodeRecord(b); err != nil {
		t.Fatalf("an encoded record refused: %v", err)
	}
	for name, raw := range map[string]string{
		"unknown member":        `{"seq":0,"scope":{"name":"test"},"kind":"log","log":{"severityNumber":9,"body":"x"},"bogus":1}`,
		"unknown nested member": `{"seq":0,"scope":{"name":"test"},"kind":"log","log":{"severityNumber":9,"body":"x","extra":true}}`,
		"duplicate member":      `{"seq":0,"seq":1,"scope":{"name":"test"},"kind":"log","log":{"severityNumber":9,"body":"x"}}`,
		"invalid UTF-8":         "{\"seq\":0,\"scope\":{\"name\":\"test\"},\"kind\":\"log\",\"log\":{\"severityNumber\":9,\"body\":\"\xff\"}}",
	} {
		if _, err := cssa.DecodeRecord([]byte(raw)); err == nil {
			t.Errorf("FAIL %s: DecodeRecord accepted %s", name, raw)
		}
	}
}
