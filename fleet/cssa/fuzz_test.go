package cssa_test

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// recordMembers are A.2's wire record members; the record is closed.
var recordMembers = map[string]bool{
	"seq": true, "time": true, "scope": true, "kind": true, "traceId": true, "spanId": true, "parentSpanId": true,
	"traceFlags": true, "sessionId": true, "operationId": true, "attributes": true, "log": true, "event": true,
	"metric": true, "span": true, "state": true,
}

// FuzzRecord is Confirmation's record fuzz target (0046-PLAN rows-to-tests
// map, CS1): whatever the bytes, DecodeRecord never panics; it accepts only
// one strict JSON object (no duplicate member name, valid UTF-8) whose members
// are A.2's; and a record it accepts encodes, decodes and encodes again to
// the same bytes, so the encoding is a fixed point after one round.
func FuzzRecord(f *testing.F) {
	v := cssa.IntNum(3)
	sum := 2.5
	for _, r := range []cssa.Record{
		{Seq: 1, Time: t0, Scope: cssa.Scope{Name: "svc", Version: "1"}, Kind: cssa.KindLog, Attributes: cssa.Attributes{cssa.String("k", "v")},
			Log: &cssa.LogBody{SeverityNumber: 9, SeverityText: "INFO", Body: "hello", Error: &cssa.ErrorInfo{Type: "t", Message: "m"}}},
		{Seq: 2, Time: t0, Scope: cssa.Scope{Name: "svc"}, Kind: cssa.KindMetric,
			Metric: &cssa.MetricBody{DescriptorID: "svc.depth", Gauge: &cssa.GaugePoint{Value: &v}}},
		{Seq: 3, Time: t0, Scope: cssa.Scope{Name: "svc"}, Kind: cssa.KindMetric,
			Metric: &cssa.MetricBody{DescriptorID: "svc.latency", StartTime: t0, Histogram: &cssa.HistogramPoint{Count: 2, Sum: &sum, Bounds: []float64{1, 2}, BucketCounts: []uint64{1, 1, 0}}}},
		{Seq: 4, Time: t0, Scope: cssa.Scope{Name: "svc"}, Kind: cssa.KindEvent,
			Event: &cssa.EventBody{Name: "tool.completed", Payload: jsontext.Value(`{"tool":"x","outcome":"ok","durationSeconds":0.5}`)}},
		{Seq: 5, Time: t0, Scope: cssa.Scope{Name: "svc"}, Kind: cssa.KindState,
			State: &cssa.StateBody{Entity: "e", SchemaID: "peer.connection", Revision: 1, Payload: jsontext.Value(`{"peer":"p"}`), ExpiresAt: t0}},
	} {
		b, err := r.Encode()
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	for _, s := range []string{
		``, `null`, `[]`, `{}`, `"x"`,
		`{"seq":0,"scope":{"name":"test"},"kind":"log","log":{"severityNumber":9,"body":"x"},"bogus":1}`,
		`{"seq":0,"seq":1,"scope":{"name":"test"},"kind":"log","log":{"severityNumber":9,"body":"x"}}`,
		"{\"seq\":0,\"scope\":{\"name\":\"test\"},\"kind\":\"log\",\"log\":{\"severityNumber\":9,\"body\":\"\xff\"}}",
		`{"seq":0,"scope":{"name":"test"},"kind":"event","event":{"name":"a","payload":{ "x" : [1, 2] }}}`,
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		r, err := cssa.DecodeRecord(b)
		if err != nil {
			return
		}
		if !jsontext.Value(b).IsValid() {
			t.Fatalf("FAIL DecodeRecord accepted input that is not strict JSON: %q", b)
		}
		var top map[string]jsontext.Value
		if err := jsonv2.Unmarshal(b, &top); err != nil {
			t.Fatalf("FAIL DecodeRecord accepted input that is not one object: %q (%v)", b, err)
		}
		for k := range top {
			if !recordMembers[k] {
				t.Fatalf("FAIL DecodeRecord accepted member %q, which A.2 does not name: %q", k, b)
			}
		}
		once, err := r.Encode()
		if err != nil {
			t.Fatalf("FAIL an accepted record does not encode: %v (%q)", err, b)
		}
		r2, err := cssa.DecodeRecord(once)
		if err != nil {
			t.Fatalf("FAIL an encoded record does not decode: %v (%q)", err, once)
		}
		twice, err := r2.Encode()
		if err != nil || !bytes.Equal(once, twice) {
			t.Fatalf("FAIL the encoding is not a fixed point: %q then %q (%v)", once, twice, err)
		}
	})
}
