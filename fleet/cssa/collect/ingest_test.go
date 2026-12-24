package collect

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// The catalog pass 4's tests put: a gauge with one dimension, an event
// schema, a patterned event schema and a state schema.
var levelDesc = cssa.Descriptor{ID: "svc.level", Name: "svc.level", Instrument: "gauge", Unit: "1", ValueType: "int",
	Dimensions: []cssa.Dimension{{Name: "k"}}}

const evDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/tool.completed",` +
	`"type":"object","additionalProperties":false,"required":["tool","outcome","durationSeconds"],"properties":{` +
	`"tool":{"type":"string","maxLength":128},"outcome":{"type":"string","enum":["ok","tool_error","protocol_error","cancelled"]},` +
	`"durationSeconds":{"type":"number","minimum":0}}}`

const patDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/test.pattern",` +
	`"type":"object","additionalProperties":false,"required":["key"],"properties":{` +
	`"key":{"type":"string","maxLength":64,"pattern":"^[a-z_]+=[a-z0-9]+$"}}}`

const peerDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/peer.connection",` +
	`"type":"object","additionalProperties":false,"required":["peer","status"],"properties":{` +
	`"peer":{"type":"string","maxLength":128},"status":{"type":"string","enum":["connecting","connected","degraded","disconnected"]},` +
	`"lastError":{"type":"string","maxLength":1024},"detail":{"type":"array","maxItems":4,"items":{"type":"string","maxLength":1024}}}}`

// testCatalog is the catalog a producer of pass 4's tests puts.
func testCatalog() wire.CatalogPutParams {
	return wire.CatalogPutParams{Descriptors: []cssa.Descriptor{hitsDesc, levelDesc},
		EventSchemas: []cssa.Schema{{ID: "tool.completed", Document: jsontext.Value(evDoc)}, {ID: "test.pattern", Document: jsontext.Value(patDoc)}},
		StateSchemas: []cssa.Schema{{ID: "peer.connection", Document: jsontext.Value(peerDoc)}}}
}

// putCatalog puts testCatalog on a producer's default session.
func putCatalog(t *testing.T, cl *client) {
	t.Helper()
	m, _, err := cl.call(wire.MethodCatalogPut, testCatalog())
	if err != nil || m.Error != nil {
		t.Fatalf("catalog.put: %+v %v", m, err)
	}
}

// level is a gauge record of svc.level with dimension k.
func level(seq uint64, k string, v int64) cssa.Record {
	return cssa.Record{Seq: seq, Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.level", Attributes: cssa.Attributes{cssa.String("k", k)}, Gauge: &cssa.GaugePoint{Value: new(cssa.IntNum(v))}}}
}

// event is an event record.
func event(seq uint64, name, payload string) cssa.Record {
	return cssa.Record{Seq: seq, Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindEvent,
		Event: &cssa.EventBody{Name: name, Payload: jsontext.Value(payload)}}
}

// stateRec is a peer.connection state record.
func stateRec(seq uint64, entity string, rev uint64, at time.Time, payload string) cssa.Record {
	return cssa.Record{Seq: seq, Time: at, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindState, State: &cssa.StateBody{
		Entity: entity, SchemaID: "peer.connection", Revision: rev, ExpiresAt: t0.Add(time.Hour), Payload: jsontext.Value(payload)}}
}

// prodRig is a rig with alpha's producer on a default session at instA,
// its catalog put.
func prodRig(t *testing.T) (*rig, cred, *client) {
	t.Helper()
	r := newRig(t, nil)
	p := r.producer("alpha")
	cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	putCatalog(t, cl)
	return r, p, cl
}

// export sends a batch of records from instance and returns its result, or
// fails the test on an error reply.
func export(t *testing.T, cl *client, instance string, rs ...cssa.Record) wire.ExportResult {
	t.Helper()
	return exportParams(t, cl, exportOf(instance, "alpha", rs...))
}

func exportParams(t *testing.T, cl *client, p wire.ExportParams) wire.ExportResult {
	t.Helper()
	m, _, err := cl.call(wire.MethodExport, p)
	if err != nil || m.Error != nil || m.Result == nil {
		t.Fatalf("export: %+v %v", m, err)
	}
	var res wire.ExportResult
	if err := jsonv2.Unmarshal(m.Result, &res); err != nil {
		t.Fatal(err)
	}
	return res
}

// records reads every record of managed's ring of channel.
func records(t *testing.T, r *rig, managed, channel string) *query.Page {
	t.Helper()
	p, err := r.c.Reader().Records(context.Background(), query.RecordsQuery{Source: managed, Channel: channel, Limit: query.MaxPageRecords})
	if err != nil {
		t.Fatalf("records of %s/%s: %v", managed, channel, err)
	}
	return p
}

// rejection is the reason seq was rejected with, or "".
func rejection(res wire.ExportResult, seq uint64) string {
	for _, rj := range res.Rejected {
		if rj.Seq == seq {
			return rj.Reason
		}
	}
	return ""
}

// TestDedupIdentical is row D1: a replayed seq with the same content is a
// duplicate and is not stored twice.
func TestDedupIdentical(t *testing.T) {
	r, _, cl := prodRig(t)
	if res := export(t, cl, instA, level(1, "a", 5)); !slices.Equal(res.Accepted, []wire.SeqRange{{1, 1}}) {
		t.Fatalf("first: %+v", res)
	}
	res := export(t, cl, instA, level(1, "a", 5))
	if !slices.Equal(res.Duplicates, []wire.SeqRange{{1, 1}}) || len(res.Accepted) != 0 || len(res.Rejected) != 0 {
		t.Errorf("FAIL the replay: %+v, want seq 1 a duplicate", res)
	}
	if n := len(records(t, r, "alpha", core.ChannelDefault).Records); n != 1 {
		t.Errorf("FAIL the ring holds %d records, want 1 (the duplicate stored twice)", n)
	}
}

// TestDedupConflict is row D2: a replayed seq with other content is rejected
// as invalid; the first content stays.
func TestDedupConflict(t *testing.T) {
	r, _, cl := prodRig(t)
	export(t, cl, instA, level(1, "a", 5))
	res := export(t, cl, instA, level(1, "a", 6))
	if got := rejection(res, 1); got != "invalid_record" || len(res.Accepted) != 0 {
		t.Errorf("FAIL the conflicting replay: %+v, want seq 1 rejected invalid_record", res)
	}
	recs := records(t, r, "alpha", core.ChannelDefault).Records
	if len(recs) != 1 || recs[0].Metric.Gauge.Value.Float() != 5 {
		t.Errorf("FAIL the ring after the conflict: %+v, want the first content only", recs)
	}
}

// TestDedupLowWatermark is row D3: a record below the window's low watermark
// (8,192 below the highest seq accepted) is too_old and is not accepted,
// whether it was seen before or not.
func TestDedupLowWatermark(t *testing.T) {
	r, _, cl := prodRig(t)
	export(t, cl, instA, level(1, "a", 1))
	export(t, cl, instA, level(9000, "a", 2))
	for _, seq := range []uint64{1, 500, 808} {
		res := export(t, cl, instA, level(seq, "a", 3))
		if got := rejection(res, seq); got != "too_old" {
			t.Errorf("FAIL seq %d below the low watermark: %+v, want too_old", seq, res)
		}
	}
	if res := export(t, cl, instA, level(809, "a", 3)); !slices.Equal(res.Accepted, []wire.SeqRange{{809, 809}}) {
		t.Errorf("FAIL seq 809, the window's lowest: %+v, want accepted", res)
	}
	if n := len(records(t, r, "alpha", core.ChannelDefault).Records); n != 3 {
		t.Errorf("FAIL the ring holds %d records, want 3", n)
	}
}

// TestDedupPerInstance is row D15: the window is keyed by (managed server,
// instanceId, channel), so a respawned instance's restarted seq is accepted,
// never too_old or a conflict; and the hash is over the record, so a replay
// whose sentAt was re-stamped is a duplicate.
func TestDedupPerInstance(t *testing.T) {
	r, pa, cl := prodRig(t)
	export(t, cl, instA, level(1, "a", 1))
	export(t, cl, instA, level(9000, "a", 2))
	r.revoke(pa.id)
	pb := r.producer("alpha")
	clB, _ := r.session(producerHello(pb, wire.ProfileDefault, instB))
	putCatalog(t, clB)
	for _, seq := range []uint64{1, 2} {
		if res := export(t, clB, instB, level(seq, "b", 7)); !slices.Equal(res.Accepted, []wire.SeqRange{{seq, seq}}) {
			t.Errorf("FAIL the respawned instance's seq %d: %+v, want accepted", seq, res)
		}
	}
	r.fc.Advance(2 * time.Second)
	p := exportOf(instB, "alpha", level(2, "b", 7))
	p.SentAt = r.fc.Now()
	if res := exportParams(t, clB, p); !slices.Equal(res.Duplicates, []wire.SeqRange{{2, 2}}) {
		t.Errorf("FAIL the replay with sentAt re-stamped: %+v, want a duplicate", res)
	}
}

// spanRec is a span record with attrs attributes of 256 bytes each.
func spanRec(seq uint64, attrs int) cssa.Record {
	end := t0.Add(time.Second)
	r := cssa.Record{Seq: seq, Time: end, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindSpan, TraceID: strings.Repeat("ab", 16),
		SpanID: "0123456789abcdef", Span: &cssa.SpanBody{Name: "op", SpanKind: "server", Start: t0, End: end, DurationSeconds: 1, Status: "ok"}}
	for i := range attrs {
		r.Attributes = append(r.Attributes, cssa.String(fmt.Sprintf("k%02d", i), strings.Repeat("v", cssa.MaxAttrString)))
	}
	return r
}

// frameLen is the encoded request a client sends for an export of p.
func frameLen(t *testing.T, p wire.ExportParams) int {
	t.Helper()
	b, err := jsonv2.Marshal(map[string]any{"jsonrpc": "2.0", "id": "r99", "method": wire.MethodExport, "params": p})
	if err != nil {
		t.Fatal(err)
	}
	return len(b)
}

// TestBatchSplitsAtEitherLimit is row W5's collector half: a batch of 257
// records, or one over the frame minus the 4 KiB reserve inside a
// well-formed frame, is 3008 and stores nothing; 256 records are accepted.
func TestBatchSplitsAtEitherLimit(t *testing.T) {
	r, _, cl := prodRig(t)
	var rs []cssa.Record
	for i := range 257 {
		rs = append(rs, level(uint64(i), "a", 1))
	}
	m, _, err := cl.call(wire.MethodExport, exportOf(instA, "alpha", rs...))
	if err != nil || code(m) != int(cssa.CodeTooLarge) {
		t.Errorf("FAIL a 257-record batch: %+v %v, want 3008", m, err)
	}
	// A batch of spans just over the frame minus the reserve, under the
	// frame's ceiling.
	limit := frameBytes - envelopeReserve
	var spans []cssa.Record
	p := exportOf(instA, "alpha")
	for attrs := cssa.MaxAttributes; frameLen(t, p) <= limit; {
		next := append(slices.Clone(spans), spanRec(uint64(1000+len(spans)), attrs))
		q := exportOf(instA, "alpha", next...)
		if frameLen(t, q) > frameBytes-64 {
			if attrs--; attrs == 0 {
				t.Fatalf("no batch lands between %d and %d bytes", limit, frameBytes)
			}
			continue
		}
		spans, p = next, q
	}
	if n := frameLen(t, p); n <= limit || n > frameBytes {
		t.Fatalf("the batch is %d bytes, want over %d and at most %d", n, limit, frameBytes)
	}
	m, _, err = cl.call(wire.MethodExport, p)
	if err != nil || code(m) != int(cssa.CodeTooLarge) {
		t.Errorf("FAIL a batch of %d bytes (%d records): %+v %v, want 3008", frameLen(t, p), len(spans), m, err)
	}
	if n := len(records(t, r, "alpha", core.ChannelDefault).Records); n != 0 {
		t.Errorf("FAIL %d records stored from the refused batches", n)
	}
	if res := export(t, cl, instA, rs[:256]...); len(res.Accepted) != 1 || res.Accepted[0] != (wire.SeqRange{0, 255}) {
		t.Errorf("FAIL a 256-record batch: %+v, want accepted", res)
	}
}

// withMember is a record's JSON with one more member.
func withMember(t *testing.T, rec cssa.Record, name string, value any) map[string]any {
	t.Helper()
	b, err := rec.Encode()
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := jsonv2.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	m[name] = value
	return m
}

// TestExportRefusesStoredMembers is row W12's export half: a cssa.export
// record carrying a stored member (managedServer, observedTime, channel,
// skewed or position) breaks the wire record's schema, so the frame is
// refused (closed before dispatch, row W1) and nothing is stored.
func TestExportRefusesStoredMembers(t *testing.T) {
	r, p, _ := prodRig(t)
	members := map[string]any{"managedServer": "beta", "observedTime": t0.Format(time.RFC3339), "channel": "logs", "skewed": true, "position": 7}
	for _, name := range []string{"managedServer", "observedTime", "channel", "skewed", "position"} {
		cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
		cl.request(wire.MethodExport, map[string]any{"catalogHash": strings.Repeat("0", 64), "sentAt": t0,
			"source": cssa.Source{ServiceName: "alpha", InstanceID: instA}, "records": []any{withMember(t, level(1, "a", 1), name, members[name])}})
		if m, err := cl.read(); err == nil {
			t.Errorf("FAIL an export record carrying %s answered %+v, want the frame refused", name, m)
		}
	}
	if n := len(records(t, r, "alpha", core.ChannelDefault).Records); n != 0 {
		t.Errorf("FAIL %d records stored from records carrying stored members", n)
	}
}

// logBatch is a log append with one member more at its end.
type logBatch struct {
	SentAt   time.Time       `json:"sentAt"`
	FirstSeq uint64          `json:"firstSeq"`
	Scopes   []cssa.Scope    `json:"scopes"`
	Records  []wire.LogEntry `json:"records"`
	Source   *cssa.Source    `json:"source,omitempty"`
	Resource map[string]any  `json:"resource,omitempty"`
}

// appendLogs sends a log append and returns its result, or fails the test.
func appendLogs(t *testing.T, cl *client, p wire.LogsAppendParams) wire.ExportResult {
	t.Helper()
	m, _, err := cl.call(wire.MethodLogsAppend, p)
	if err != nil || m.Error != nil || m.Result == nil {
		t.Fatalf("logs.append: %+v %v", m, err)
	}
	var res wire.ExportResult
	if err := jsonv2.Unmarshal(m.Result, &res); err != nil {
		t.Fatal(err)
	}
	return res
}

func logEntries(n int) []wire.LogEntry {
	var out []wire.LogEntry
	for i := range n {
		out = append(out, wire.LogEntry{Scope: 0, Time: t0, SeverityNumber: cssa.LevelInfoNumber, Body: fmt.Sprintf("line %d", i)})
	}
	return out
}

// TestLogResourceStampedByCollector is row W12's log half: the collector
// stamps a log record's stored members, the managed server from its table
// and the instanceId bound at the log session's hello; a log batch carrying
// a resource or source member, or a record carrying a stored member, breaks
// the schema and is refused, with nothing stored.
func TestLogResourceStampedByCollector(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	cl, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	res := appendLogs(t, cl, wire.LogsAppendParams{SentAt: t0, FirstSeq: 0, Scopes: []cssa.Scope{{Name: "app", Version: "1.2"}}, Records: logEntries(1)})
	if !slices.Equal(res.Accepted, []wire.SeqRange{{0, 0}}) {
		t.Fatalf("append: %+v", res)
	}
	recs := records(t, r, "alpha", core.ChannelLogs).Records
	if len(recs) != 1 {
		t.Fatalf("FAIL %d log records stored, want 1", len(recs))
	}
	got := recs[0]
	if got.ManagedServer != "alpha" || got.InstanceID != instA || got.Channel != core.ChannelLogs || !got.ObservedTime.Equal(r.fc.Now()) ||
		got.Seq == nil || *got.Seq != 0 || got.Scope.Name != "app" || got.Log == nil || got.Log.Body != "line 0" {
		t.Errorf("FAIL the stored log record: %+v, want stamped alpha, %s, logs, observed now, seq 0", got, instA)
	}
	bad := []struct {
		name string
		body logBatch
	}{
		{"source", logBatch{SentAt: t0, FirstSeq: 1, Scopes: []cssa.Scope{{Name: "app"}}, Records: logEntries(1),
			Source: &cssa.Source{ServiceName: "beta", InstanceID: instB}}},
		{"resource", logBatch{SentAt: t0, FirstSeq: 1, Scopes: []cssa.Scope{{Name: "app"}}, Records: logEntries(1),
			Resource: map[string]any{"service.name": "beta"}}},
	}
	for _, b := range bad {
		bc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
		bc.request(wire.MethodLogsAppend, b.body)
		if m, err := bc.read(); err == nil {
			t.Errorf("FAIL a log batch carrying %s answered %+v, want it refused", b.name, m)
		}
	}
	for _, member := range []string{"managedServer", "instanceId", "observedTime", "channel", "skewed"} {
		bc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
		entry := map[string]any{"scope": 0, "severityNumber": 9, "body": "x", member: "beta"}
		bc.request(wire.MethodLogsAppend, map[string]any{"sentAt": t0, "firstSeq": 1, "scopes": []cssa.Scope{{Name: "app"}}, "records": []any{entry}})
		if m, err := bc.read(); err == nil {
			t.Errorf("FAIL a log record carrying %s answered %+v, want it refused", member, m)
		}
	}
	if n := len(records(t, r, "alpha", core.ChannelLogs).Records); n != 1 {
		t.Errorf("FAIL %d log records stored, want the first only", n)
	}
}

// TestZeroTimeLogAtCollector is row L1's collector case: a log record with
// no time (a zero slog Record.Time) is accepted at the collector, stored with
// no time, and keeps its ring position.
func TestZeroTimeLogAtCollector(t *testing.T) {
	r := newRig(t, nil)
	cl, _ := r.session(producerHello(r.producer("alpha"), wire.ProfileLogs, instA))
	entries := logEntries(2)
	entries[1].Time = time.Time{}
	res := appendLogs(t, cl, wire.LogsAppendParams{SentAt: t0, Scopes: []cssa.Scope{{Name: "app"}}, Records: entries})
	if !slices.Equal(res.Accepted, []wire.SeqRange{{0, 1}}) {
		t.Fatalf("FAIL a zero-time log record at the collector: %+v, want accepted", res)
	}
	recs := records(t, r, "alpha", core.ChannelLogs).Records
	if len(recs) != 2 || !recs[1].Time.IsZero() || recs[1].Position != recs[0].Position+1 {
		t.Errorf("FAIL the stored records: %+v, want the second with no time at the next position", recs)
	}
	b, err := recs[1].Encode()
	if err != nil || strings.Contains(string(b), `"time"`) {
		t.Errorf("FAIL the zero-time record encodes as %s (%v), want no time member", b, err)
	}
}

// gapsOf is a page's gaps of instance.
func gapsOf(p *query.Page, instance string) []query.Gap {
	var out []query.Gap
	for _, g := range p.Gaps {
		if g.InstanceID == instance {
			out = append(out, g)
		}
	}
	return out
}

func hasGap(gs []query.Gap, from, to uint64, reason string) bool {
	return slices.Contains(gs, query.Gap{InstanceID: gs0(gs), From: from, To: to, Reason: reason})
}

func gs0(gs []query.Gap) string {
	if len(gs) == 0 {
		return ""
	}
	return gs[0].InstanceID
}

// TestProducerReportsGapReasons is row W13's collector half: the collector
// stores each reported range with its reason, on either channel, and a
// reader sees them; a missing seq nobody reported is unknown, until a later
// report names it.
func TestProducerReportsGapReasons(t *testing.T) {
	r, p, cl := prodRig(t)
	export(t, cl, instA, level(0, "a", 1), level(1, "a", 1))
	ex := exportOf(instA, "alpha", level(5, "a", 2))
	ex.Gaps = []wire.Gap{{From: 2, To: 2, Reason: "superseded"}, {From: 3, To: 3, Reason: "shed"}}
	exportParams(t, cl, ex)
	gs := gapsOf(records(t, r, "alpha", core.ChannelDefault), instA)
	if !hasGap(gs, 2, 2, "superseded") || !hasGap(gs, 3, 3, "shed") || !hasGap(gs, 4, 4, "unknown") {
		t.Errorf("FAIL the reader's gaps: %+v, want 2 superseded, 3 shed, 4 unknown", gs)
	}
	ex = exportOf(instA, "alpha", level(7, "a", 3))
	ex.Gaps = []wire.Gap{{From: 4, To: 4, Reason: "shed"}, {From: 6, To: 6, Reason: "superseded"}}
	exportParams(t, cl, ex)
	gs = gapsOf(records(t, r, "alpha", core.ChannelDefault), instA)
	if !hasGap(gs, 4, 4, "shed") || hasGap(gs, 4, 4, "unknown") || !hasGap(gs, 6, 6, "superseded") {
		t.Errorf("FAIL after the later report: %+v, want 4 re-labelled shed and 6 superseded", gs)
	}
	lc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	appendLogs(t, lc, wire.LogsAppendParams{SentAt: t0, FirstSeq: 0, Scopes: []cssa.Scope{{Name: "app"}}, Records: logEntries(2)})
	appendLogs(t, lc, wire.LogsAppendParams{SentAt: t0, FirstSeq: 5, Scopes: []cssa.Scope{{Name: "app"}}, Records: logEntries(1),
		Gaps: []wire.Gap{{From: 2, To: 3, Reason: "shed"}}})
	gs = gapsOf(records(t, r, "alpha", core.ChannelLogs), instA)
	if !hasGap(gs, 2, 3, "shed") || !hasGap(gs, 4, 4, "unknown") || len(gs) != 2 {
		t.Errorf("FAIL the log channel's gaps: %+v, want 2-3 shed and 4 unknown", gs)
	}
}

// labels is the collector's gap labels of managed's channel for instance.
func labels(r *rig, managed, channel, instance string) []gapEntry {
	g := r.c.gapLogFor(managed, channel)
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []gapEntry
	for _, e := range g.entries {
		if e.instance == instance {
			out = append(out, e)
		}
	}
	return out
}

// labelOf is the reason seq is labelled with, or "".
func labelOf(es []gapEntry, seq uint64) string {
	for _, e := range es {
		if seq >= e.from && seq <= e.to {
			return e.reason
		}
	}
	return ""
}

// gapBatch exports records with gaps and returns the reply.
func gapBatch(t *testing.T, cl *client, gaps []wire.Gap, rs ...cssa.Record) message {
	t.Helper()
	ex := exportOf(instA, "alpha", rs...)
	ex.Gaps = gaps
	m, _, err := cl.call(wire.MethodExport, ex)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// TestProducerGapEdges is row W17: section 8's gap report edges.
func TestProducerGapEdges(t *testing.T) {
	r, p, cl := prodRig(t)
	refused := []struct {
		name string
		gaps []wire.Gap
		rs   []cssa.Record
	}{
		{"a range including a seq of the batch", []wire.Gap{{From: 10, To: 11, Reason: "shed"}}, []cssa.Record{level(10, "a", 1), level(12, "a", 1)}},
		{"a range reaching the bound", []wire.Gap{{From: 15, To: 20, Reason: "shed"}}, []cssa.Record{level(20, "a", 1)}},
		{"a range above the bound", []wire.Gap{{From: 21, To: 22, Reason: "shed"}}, []cssa.Record{level(20, "a", 1)}},
		{"a reversed range", []wire.Gap{{From: 16, To: 15, Reason: "shed"}}, []cssa.Record{level(20, "a", 1)}},
		{"another reason", []wire.Gap{{From: 15, To: 15, Reason: "evicted"}}, []cssa.Record{level(20, "a", 1)}},
		{"65 ranges", func() []wire.Gap {
			var gs []wire.Gap
			for i := range 65 {
				gs = append(gs, wire.Gap{From: uint64(2 * i), To: uint64(2 * i), Reason: "shed"})
			}
			return gs
		}(), []cssa.Record{level(200, "a", 1)}},
	}
	for _, c := range refused {
		if m := gapBatch(t, cl, c.gaps, c.rs...); code(m) != int(cssa.CodeInvalidRecord) {
			t.Errorf("FAIL %s: %+v, want 3005", c.name, m)
		}
	}
	if n := len(records(t, r, "alpha", core.ChannelDefault).Records); n != 0 {
		t.Fatalf("FAIL %d records stored from refused batches", n)
	}
	// A default-channel range naming a coalesced seq between the batch's
	// own records is accepted and stored superseded.
	if m := gapBatch(t, cl, []wire.Gap{{From: 31, To: 31, Reason: "superseded"}}, level(30, "a", 1), level(32, "a", 1)); m.Error != nil {
		t.Fatalf("FAIL a coalesced seq between the batch's records: %+v", m)
	}
	if got := labelOf(labels(r, "alpha", core.ChannelDefault, instA), 31); got != "superseded" {
		t.Errorf("FAIL seq 31 labelled %q, want superseded", got)
	}
	// Numbers accepted in an earlier batch keep their records: the report is
	// ignored for them and counted; the rest are labelled.
	export(t, cl, instA, level(40, "a", 1))
	if m := gapBatch(t, cl, []wire.Gap{{From: 40, To: 41, Reason: "shed"}}, level(45, "a", 1)); m.Error != nil {
		t.Fatalf("FAIL a range overlapping an accepted seq: %+v", m)
	}
	es := labels(r, "alpha", core.ChannelDefault, instA)
	st := r.c.streamFor(streamKey{"alpha", instA, core.ChannelDefault})
	st.mu.Lock()
	ignored := st.ignored
	st.mu.Unlock()
	if labelOf(es, 40) != "" || labelOf(es, 41) != "shed" || ignored != 1 {
		t.Errorf("FAIL seq 40 labelled %q, 41 %q, %d ignored; want 40 kept unlabelled, 41 shed, 1 ignored", labelOf(es, 40), labelOf(es, 41), ignored)
	}
	page := records(t, r, "alpha", core.ChannelDefault)
	if !slices.ContainsFunc(page.Records, func(sr query.StoredRecord) bool { return sr.Seq != nil && *sr.Seq == 40 }) {
		t.Errorf("FAIL seq 40's record is gone after the report")
	}
	// A range reported again is ignored.
	gapBatch(t, cl, []wire.Gap{{From: 41, To: 41, Reason: "superseded"}}, level(47, "a", 1))
	if got := labelOf(labels(r, "alpha", core.ChannelDefault, instA), 41); got != "shed" {
		t.Errorf("FAIL seq 41 after a second report: %q, want shed kept", got)
	}
	// A range the collector marked unknown (from a heartbeat's seqHighWater)
	// is re-labelled by a later report.
	cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SeqHighWater: 60, SentAt: t0})
	cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{})
	if got := labelOf(labels(r, "alpha", core.ChannelDefault, instA), 55); got != "unknown" {
		t.Fatalf("FAIL seq 55 after the heartbeat: %q, want unknown", got)
	}
	gapBatch(t, cl, []wire.Gap{{From: 48, To: 60, Reason: "shed"}}, level(61, "a", 1))
	es = labels(r, "alpha", core.ChannelDefault, instA)
	for _, seq := range []uint64{48, 55, 60} {
		if got := labelOf(es, seq); got != "shed" {
			t.Errorf("FAIL seq %d after the report: %q, want re-labelled shed", seq, got)
		}
	}
	// A gaps-only log append: its ranges end below firstSeq.
	lc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	m, _, err := lc.call(wire.MethodLogsAppend, wire.LogsAppendParams{SentAt: t0, FirstSeq: 5, Scopes: []cssa.Scope{},
		Records: []wire.LogEntry{}, Gaps: []wire.Gap{{From: 3, To: 5, Reason: "shed"}}})
	if err != nil || code(m) != int(cssa.CodeInvalidRecord) {
		t.Errorf("FAIL a gaps-only range reaching firstSeq: %+v %v, want 3005", m, err)
	}
	m, _, err = lc.call(wire.MethodLogsAppend, wire.LogsAppendParams{SentAt: t0, FirstSeq: 5, Scopes: []cssa.Scope{},
		Records: []wire.LogEntry{}, Gaps: []wire.Gap{{From: 3, To: 4, Reason: "shed"}}})
	if err != nil || m.Error != nil {
		t.Errorf("FAIL a gaps-only range ending at firstSeq - 1: %+v %v, want accepted", m, err)
	}
}

// TestUnknownAtTopOfRange is row W13's unknown rule at the top of the seq
// range: a heartbeat's seqHighWater of 2^64-1 raises the frontier there; a
// later batch then labels nothing below the first seq it saw (the frontier
// + 1 does not wrap to 0).
func TestUnknownAtTopOfRange(t *testing.T) {
	r, _, cl := prodRig(t)
	export(t, cl, instA, level(1, "a", 1))
	cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SeqHighWater: math.MaxUint64, SentAt: t0})
	cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{})
	if got := labelOf(labels(r, "alpha", core.ChannelDefault, instA), math.MaxUint64); got != "unknown" {
		t.Fatalf("seq 2^64-1 after the heartbeat: %q, want unknown", got)
	}
	export(t, cl, instA, level(5, "a", 1))
	es := labels(r, "alpha", core.ChannelDefault, instA)
	if got := labelOf(es, 0); got != "" {
		t.Errorf("FAIL seq 0, below the first seq seen, labelled %q after the frontier reached 2^64-1 (wrapped)", got)
	}
	if got := labelOf(es, 5); got != "" {
		t.Errorf("FAIL seq 5, accepted, labelled %q", got)
	}
}

// TestLogGapsOnlyAppend is row W15's collector half: a gaps-only log append
// is accepted and its ranges stored; an append with both records and gaps
// empty is 3005.
func TestLogGapsOnlyAppend(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	lc, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	appendLogs(t, lc, wire.LogsAppendParams{SentAt: t0, FirstSeq: 0, Scopes: []cssa.Scope{{Name: "app"}}, Records: logEntries(2)})
	res := appendLogs(t, lc, wire.LogsAppendParams{SentAt: t0, FirstSeq: 5, Scopes: []cssa.Scope{}, Records: []wire.LogEntry{},
		Gaps: []wire.Gap{{From: 2, To: 4, Reason: "shed"}}})
	if len(res.Accepted)+len(res.Duplicates)+len(res.Rejected) != 0 {
		t.Errorf("FAIL the gaps-only append's dispositions: %+v, want none", res)
	}
	if gs := gapsOf(records(t, r, "alpha", core.ChannelLogs), instA); !hasGap(gs, 2, 4, "shed") {
		t.Errorf("FAIL the gaps-only append's range: %+v, want 2-4 shed", gs)
	}
	m, _, err := lc.call(wire.MethodLogsAppend, wire.LogsAppendParams{SentAt: t0, FirstSeq: 5, Scopes: []cssa.Scope{}, Records: []wire.LogEntry{}})
	if err != nil || code(m) != int(cssa.CodeInvalidRecord) {
		t.Errorf("FAIL an append with neither records nor gaps: %+v %v, want 3005", m, err)
	}
}
