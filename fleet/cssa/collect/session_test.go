package collect

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/hex"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
	"github.com/maccavelli/mcp-server-magictools/fleet/internal/frame"
)

var hitsDesc = cssa.Descriptor{ID: "svc.hits", Name: "svc.hits", Instrument: "sum", Unit: "1", ValueType: "int", Monotonic: true}

// hits is a valid metric record of svc.hits.
func hits(seq uint64, v int64) cssa.Record {
	return cssa.Record{Seq: seq, Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindMetric,
		Metric: &cssa.MetricBody{DescriptorID: "svc.hits", StartTime: t0, Sum: &cssa.SumPoint{Value: cssa.IntNum(v)}}}
}

// logRecord is a log record, which a default session refuses.
func logRecord(seq uint64) cssa.Record {
	return cssa.Record{Seq: seq, Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindLog,
		Log: &cssa.LogBody{SeverityNumber: cssa.LevelInfoNumber, SeverityText: "INFO", Body: "hello"}}
}

// putHits registers svc.hits on a producer's default session.
func putHits(t *testing.T, cl *client) {
	t.Helper()
	m, _, err := cl.call(wire.MethodCatalogPut, wire.CatalogPutParams{Descriptors: []cssa.Descriptor{hitsDesc}})
	if err != nil || m.Error != nil {
		t.Fatalf("catalog.put: %+v %v", m, err)
	}
}

// exportOf is an export batch from instance, claiming service.
func exportOf(instance, service string, rs ...cssa.Record) wire.ExportParams {
	return wire.ExportParams{CatalogHash: strings.Repeat("0", 64), Source: cssa.Source{ServiceName: service, InstanceID: instance},
		SentAt: t0, Records: rs}
}

// code is a reply's error code, or 0.
func code(m message) int {
	if m.Error == nil {
		return 0
	}
	return m.Error.Code
}

// gatewayOf is the gateway reader over the collector's ingresses.
func gatewayOf(r *rig) query.Reader {
	return query.NewGatewayReader(core.Mint(), func() []*core.Stores {
		r.c.mu.Lock()
		defer r.c.mu.Unlock()
		var out []*core.Stores
		for _, in := range r.c.ingresses {
			out = append(out, in.Stores(core.Mint()))
		}
		return out
	})
}

// sessionOf is the collector's session for a credential and profile.
func sessionOf(r *rig, id, profile string) *session {
	r.c.mu.Lock()
	defer r.c.mu.Unlock()
	if cr := r.c.creds[id]; cr != nil {
		return cr.live(profile)
	}
	return nil
}

// countingReader returns a frame's 4-byte prefix, then records any read of
// the body.
type countingReader struct {
	prefix   []byte
	bodyRead bool
}

func (c *countingReader) Read(p []byte) (int, error) {
	if len(c.prefix) > 0 {
		n := copy(p, c.prefix)
		c.prefix = c.prefix[n:]
		return n, nil
	}
	c.bodyRead = true
	return 0, errors.New("the body was read")
}

// nested is a params object of levels nested objects (the envelope adds
// one).
func nested(levels int) string {
	return strings.Repeat(`{"a":`, levels) + "1" + strings.Repeat("}", levels)
}

// TestCSSAFrameRejects is row W1: a post-authentication frame with a
// duplicate member, invalid UTF-8, an unknown envelope or params member, or
// nesting deeper than 32 closes the connection before dispatch; a frame over
// the 256 KiB ceiling is closed on its length prefix, its body never read.
func TestCSSAFrameRejects(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	frames := map[string][]byte{
		"duplicate member":        []byte(`{"jsonrpc":"2.0","id":"1","id":"2","method":"cssa.catalog.put","params":{}}`),
		"invalid UTF-8":           append(append([]byte(`{"jsonrpc":"2.0","id":"1","method":"cssa.catalog.pu`), 0xff), []byte(`","params":{}}`)...),
		"unknown envelope member": []byte(`{"jsonrpc":"2.0","id":"1","method":"cssa.catalog.put","params":{},"extra":1}`),
		"unknown params member":   []byte(`{"jsonrpc":"2.0","id":"1","method":"cssa.catalog.put","params":{"bogus":1}}`),
		"depth 33":                []byte(`{"jsonrpc":"2.0","id":"1","method":"cssa.snapshot.get","params":` + nested(32) + `}`),
		// Record pass 34: the envelope's version.
		"jsonrpc 1.0":     []byte(`{"jsonrpc":"1.0","id":"1","method":"cssa.catalog.put","params":{}}`),
		"jsonrpc missing": []byte(`{"id":"1","method":"cssa.catalog.put","params":{}}`),
	}
	for name, f := range frames {
		cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
		cl.send(f)
		if m, err := cl.read(); err == nil {
			t.Errorf("FAIL %s: a reply %+v, want a close before dispatch", name, m)
		}
	}
	cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	cl.send([]byte(`{"jsonrpc":"2.0","id":"1","method":"cssa.snapshot.get","params":` + nested(31) + `}`))
	if m, err := cl.read(); err != nil || code(m) != int(cssa.CodeForbidden) {
		t.Errorf("FAIL depth 32: %+v %v, want the method's 3009", m, err)
	}
	var prefix [4]byte
	binary.BigEndian.PutUint32(prefix[:], frameBytes+1)
	codec, err := frame.New(frame.Ceilings{PreAuth: preAuthFrame, Authed: frameBytes})
	if err != nil {
		t.Fatal(err)
	}
	codec.SetAuthenticated(true)
	cr := &countingReader{prefix: prefix[:]}
	if _, err := readFrame(codec, cr); !errors.Is(err, frame.ErrCeiling) || cr.bodyRead {
		t.Errorf("FAIL a frame over the ceiling: %v, body read %v; want ErrCeiling before any body read", err, cr.bodyRead)
		return // a read that waits for the body would wait for ever below
	}
	cl, _ = r.session(producerHello(p, wire.ProfileDefault, instA))
	if _, err := cl.nc.Write(prefix[:]); err != nil {
		t.Fatal(err)
	}
	if !cl.closed() {
		t.Errorf("FAIL a session sent a length over the ceiling was not closed")
	}
}

// fuzzParams are the params types decodeParams decodes, by method (row W1).
var fuzzParams = map[string]func() any{
	wire.MethodCatalogPut: func() any { return new(wire.CatalogPutParams) },
	wire.MethodExport:     func() any { return new(wire.ExportParams) },
	wire.MethodHeartbeat:  func() any { return new(wire.HeartbeatParams) },
}

// jsonNames are the JSON member names of a struct type's fields.
func jsonNames(t reflect.Type) map[string]bool {
	names := map[string]bool{}
	for i := range t.NumField() {
		f := t.Field(i)
		name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if name == "" {
			name = f.Name
		}
		if name != "-" {
			names[name] = true
		}
	}
	return names
}

// envelopeOK reports whether body is an object whose members are jsonrpc
// "2.0", method, params and an optional id, and no other (section 6's
// profile; record pass 34).
func envelopeOK(body []byte) bool {
	var env map[string]jsontext.Value
	if jsonv2.Unmarshal(body, &env) != nil {
		return false
	}
	var version string
	if jsonv2.Unmarshal(env["jsonrpc"], &version) != nil || version != jsonrpcVersion {
		return false
	}
	for k := range env {
		if k != "jsonrpc" && k != "id" && k != "method" && k != "params" {
			return false
		}
	}
	return true
}

// FuzzCSSAFrame is row W1's fuzz: parseRequest never panics, and a frame it
// accepts keeps section 6's profile: its envelope (record pass 34) and, for
// a method whose params decodeParams decodes, params naming only that type's
// members.
func FuzzCSSAFrame(f *testing.F) {
	for _, s := range []string{
		`{"jsonrpc":"2.0","id":"1","method":"cssa.export","params":{}}`,
		`{"jsonrpc":"2.0","method":"cssa.heartbeat","params":{"instanceId":"x"}}`,
		`{"jsonrpc":"2.0","id":"1","method":"cssa.catalog.put","params":{"descriptors":[],"bogus":1}}`,
		`{"jsonrpc":"2.0","id":"1","method":"cssa.export","params":{"catalogHash":"x","records":[]}}`,
		`{"jsonrpc":"1.0","id":"1","method":"cssa.export","params":{}}`,
		`{"id":"1","method":"cssa.export","params":{}}`,
		`{"jsonrpc":"2.0","id":"1","method":"cssa.export","params":{},"extra":true}`,
		`[{"jsonrpc":"2.0","id":"1","method":"m","params":{}}]`,
		`{"jsonrpc":"2.0","id":"","method":"m","params":{}}`,
		`{"jsonrpc":"2.0","id":1,"method":"m"}`,
		`{"jsonrpc":"2.0","id":"1","id":"1","method":"m"}`,
		`{"jsonrpc":"2.0","id":"1","method":"m","params":` + nested(40) + `}`,
		"{\"jsonrpc\":\"2.0\",\"method\":\"\xff\"}",
	} {
		f.Add([]byte(s))
	}
	f.Fuzz(func(t *testing.T, body []byte) {
		req, err := parseRequest(body)
		if err != nil {
			return
		}
		if req.method == "" || len(req.params) == 0 || req.params.Kind() != '{' || !depthOK(body) {
			t.Fatalf("accepted %q as %+v", body, req)
		}
		if req.id != nil {
			var id string
			if jsonv2.Unmarshal(req.id, &id) != nil || id == "" || len(id) > 64 {
				t.Fatalf("accepted id %s", req.id)
			}
		}
		var v any
		if err := jsonv2.Unmarshal(body, &v); err != nil {
			t.Fatalf("accepted %q, which encoding/json/v2 refuses: %v", body, err)
		}
		if !envelopeOK(body) {
			t.Fatalf("accepted %q, whose envelope is not jsonrpc 2.0, method, params and an optional id", body)
		}
		mk, ok := fuzzParams[req.method]
		if !ok {
			return
		}
		p := mk()
		if decodeParams(req.params, p) != nil {
			return
		}
		var members map[string]jsontext.Value
		if err := jsonv2.Unmarshal(req.params, &members); err != nil {
			t.Fatalf("decodeParams accepted %s, not an object: %v", req.params, err)
		}
		names := jsonNames(reflect.TypeOf(p).Elem())
		for k := range members {
			if !names[k] {
				t.Fatalf("decodeParams accepted %s for %s with the unknown member %q", req.params, req.method, k)
			}
		}
	})
}

// TestNotificationProfile is row W2: only cssa.heartbeat on a producer's
// default session is processed; any other client notification closes the
// connection, cssa.changed and cssa.closing included, and on a reader or a
// log session a heartbeat closes it too; a batch gets -32600, no element is
// dispatched, and the connection closes.
func TestNotificationProfile(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SentAt: t0})
	if !cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{}) {
		t.Errorf("FAIL a heartbeat on a producer's default session closed it")
	}
	cases := []struct {
		name   string
		h      helloSpec
		method string
		params any
	}{
		{"cssa.changed", producerHello(p, wire.ProfileDefault, instA), wire.MethodChanged, wire.ChangedParams{SubscriptionID: "x"}},
		{"cssa.closing", producerHello(p, wire.ProfileDefault, instA), wire.MethodClosing, wire.ClosingParams{Reason: "shutdown"}},
		{"cssa.export as a notification", producerHello(p, wire.ProfileDefault, instA), wire.MethodExport, exportOf(instA, "alpha", hits(1, 1))},
		{"a heartbeat on a reader session", readerHello(r.reader()), wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SentAt: t0}},
		{"a heartbeat on a log session", producerHello(p, wire.ProfileLogs, instA), wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SentAt: t0}},
	}
	for _, tc := range cases {
		cl, _ := r.session(tc.h)
		cl.notify(tc.method, tc.params)
		// A request after it: answered only if the notification was
		// processed; frames are handled in order, so a close comes first.
		_ = cl.codec.Write(cl.nc, []byte(`{"jsonrpc":"2.0","id":"after","method":"cssa.snapshot.get","params":{}}`))
		if m, err := cl.read(); err == nil {
			t.Errorf("FAIL %s: a frame %+v, want a close", tc.name, m)
		}
	}
	cl, _ = r.session(producerHello(p, wire.ProfileDefault, instA))
	cl.send([]byte(`[{"jsonrpc":"2.0","id":"b1","method":"cssa.catalog.put","params":{}},{"jsonrpc":"2.0","id":"b2","method":"cssa.catalog.put","params":{}}]`))
	m, err := cl.read()
	if err != nil || code(m) != codeInvalidRequest || string(m.ID) != "null" {
		t.Errorf("FAIL a batch: %+v %v, want -32600 with id null", m, err)
	}
	if m, err := cl.read(); err == nil {
		t.Errorf("FAIL after the batch's -32600: a frame %+v (an element dispatched), want a close", m)
	}
}

// TestRequestIDNonEmpty is row W4: an empty string id, one over 64 bytes, or
// one that is not a string gets -32600 with id null; a 64-byte id is
// answered.
func TestRequestIDNonEmpty(t *testing.T) {
	r := newRig(t, nil)
	cl, _ := r.session(producerHello(r.producer("alpha"), wire.ProfileDefault, instA))
	for name, id := range map[string]string{"empty": `""`, "65 bytes": `"` + strings.Repeat("i", 65) + `"`, "a number": `7`} {
		cl.send([]byte(`{"jsonrpc":"2.0","id":` + id + `,"method":"cssa.catalog.put","params":{}}`))
		m, err := cl.read()
		if err != nil || code(m) != codeInvalidRequest || string(m.ID) != "null" {
			t.Errorf("FAIL id %s: %+v %v, want -32600 with id null", name, m, err)
		}
	}
	id := strings.Repeat("i", 64)
	cl.send([]byte(`{"jsonrpc":"2.0","id":"` + id + `","method":"cssa.catalog.put","params":{}}`))
	if m, err := cl.read(); err != nil || m.Result == nil || string(m.ID) != `"`+id+`"` {
		t.Errorf("FAIL a 64-byte id: %+v %v", m, err)
	}
}

// TestProfileMethodScoping is row W10: log records on a default session are
// 3009 (cssa.logs.append, and a log record in a batch), and cssa.export and
// cssa.catalog.put on a log session are 3009.
func TestProfileMethodScoping(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	def, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	putHits(t, def)
	m, _, err := def.call(wire.MethodLogsAppend, wire.LogsAppendParams{SentAt: t0, Scopes: []cssa.Scope{{Name: "s"}},
		Records: []wire.LogEntry{{SeverityNumber: 9, Body: "x"}}})
	if err != nil || code(m) != int(cssa.CodeForbidden) {
		t.Errorf("FAIL cssa.logs.append on a default session: %+v %v, want 3009", m, err)
	}
	m, _, err = def.call(wire.MethodExport, exportOf(instA, "alpha", hits(1, 1), logRecord(2)))
	var res wire.ExportResult
	if err != nil || m.Result == nil || jsonv2.Unmarshal(m.Result, &res) != nil {
		t.Fatalf("export: %+v %v", m, err)
	}
	if len(res.Rejected) != 1 || res.Rejected[0].Seq != 2 || res.Rejected[0].Reason != "forbidden" || len(res.Accepted) != 1 {
		t.Errorf("FAIL a log record on a default session: %+v, want seq 2 rejected forbidden and seq 1 accepted", res)
	}
	logs, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	for _, method := range []string{wire.MethodExport, wire.MethodCatalogPut} {
		var params any = wire.CatalogPutParams{}
		if method == wire.MethodExport {
			params = exportOf(instA, "alpha", hits(3, 2))
		}
		m, _, err := logs.call(method, params)
		if err != nil || code(m) != int(cssa.CodeForbidden) {
			t.Errorf("FAIL %s on a log session: %+v %v, want 3009", method, m, err)
		}
	}
}

// TestSourceBindingStamp is row A3: a producer claiming another server's
// serviceName keeps it as a claim only; its records are stored as the
// managed server its credential names.
func TestSourceBindingStamp(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	putHits(t, cl)
	m, _, err := cl.call(wire.MethodExport, exportOf(instA, "beta", hits(1, 5)))
	if err != nil || m.Result == nil {
		t.Fatalf("export: %+v %v", m, err)
	}
	g := gatewayOf(r)
	page, err := g.Records(context.Background(), query.RecordsQuery{Source: "alpha", Channel: query.ChannelDefault, Limit: 10})
	if err != nil || len(page.Records) != 1 || page.Records[0].ManagedServer != "alpha" || page.Records[0].InstanceID != instA {
		t.Errorf("FAIL alpha's records: %+v %v, want one stamped alpha", page, err)
	}
	if _, err := g.Records(context.Background(), query.RecordsQuery{Source: "beta", Channel: query.ChannelDefault, Limit: 10}); err == nil {
		t.Errorf("FAIL the claimed serviceName beta has stores")
	}
	r.c.mu.Lock()
	claim := sessionOf2(r, p.id).claim
	r.c.mu.Unlock()
	if claim != "beta" {
		t.Errorf("FAIL the claim kept is %q, want beta", claim)
	}
}

// sessionOf2 is sessionOf with r.c.mu held.
func sessionOf2(r *rig, id string) *session {
	return r.c.creds[id].live(wire.ProfileDefault)
}

// TestInstanceIdBoundAtHello is row A4: a batch or a heartbeat with an
// instanceId other than the one bound at hello is rejected: the batch 3005
// with nothing stored, the heartbeat not applied.
func TestInstanceIdBoundAtHello(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	cl, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	putHits(t, cl)
	m, _, err := cl.call(wire.MethodExport, exportOf(instB, "alpha", hits(1, 5)))
	if err != nil || code(m) != int(cssa.CodeInvalidRecord) {
		t.Errorf("FAIL a batch of another instanceId: %+v %v, want 3005", m, err)
	}
	page, err := gatewayOf(r).Records(context.Background(), query.RecordsQuery{Source: "alpha", Channel: query.ChannelDefault, Limit: 10})
	if err != nil || len(page.Records) != 0 {
		t.Errorf("FAIL records stored from another instanceId: %+v %v", page, err)
	}
	before := lastSeen(r, "alpha")
	r.fc.Advance(5 * time.Second)
	cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instB, SentAt: r.fc.Now()})
	if !cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{}) {
		t.Fatalf("FAIL the session closed")
	}
	r.c.mu.Lock()
	s := sessionOf2(r, p.id)
	seen, rejected := s.lastSeen, s.rejectedHeartbeats
	r.c.mu.Unlock()
	if !seen.Equal(before) || rejected != 1 {
		t.Errorf("FAIL a heartbeat of another instanceId: last seen %v (was %v), %d rejected; want it not applied", seen, before, rejected)
	}
	cl.notify(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: instA, SentAt: r.fc.Now()})
	cl.alive(wire.MethodCatalogPut, wire.CatalogPutParams{})
	if !lastSeen(r, "alpha").Equal(r.fc.Now()) {
		t.Errorf("FAIL the bound instance's heartbeat not applied")
	}
}

// TestPeerPIDDiagnosticOnly is row A5: a peer PID that is not the spawned
// child's is accepted and recorded for diagnostics; the credential is the
// gate.
func TestPeerPIDDiagnosticOnly(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha") // bound to PID 1, not this process
	r.session(producerHello(p, wire.ProfileDefault, instA))
	s := sessionOf(r, p.id, wire.ProfileDefault)
	if s == nil {
		t.Fatalf("FAIL no session for a peer that is not the spawned child")
	}
	if s.peerPID != os.Getpid() {
		t.Errorf("FAIL the recorded peer PID %d, want this process's %d", s.peerPID, os.Getpid())
	}
}

// TestRoleFromCredential is row A6's first half: the role comes from the
// credential table, never from the hello: a control credential with a
// reader's hello is a control session, and a reader credential's session
// cannot export.
func TestRoleFromCredential(t *testing.T) {
	r := newRig(t, nil)
	ctl := r.control()
	r.session(readerHello(ctl))
	if s := sessionOf(r, ctl.id, wire.ProfileDefault); s == nil || s.role != wire.RoleControl {
		t.Errorf("FAIL a control credential's session: %+v, want role control", s)
	}
	rd := r.reader()
	cl, _ := r.session(readerHello(rd))
	if m, _, err := cl.call(wire.MethodExport, exportOf(instA, "x", hits(1, 1))); err != nil || code(m) != int(cssa.CodeForbidden) {
		t.Errorf("FAIL a reader credential exporting: %+v %v, want 3009", m, err)
	}
	cl = r.dial()
	cl.rawHello(helloText(rd.id, map[string]string{"role": `"producer"`, "instanceId": "", "expectedIntervalSeconds": ""}))
	if m, err := cl.read(); err == nil {
		t.Errorf("FAIL a hello naming a role: %+v, want a close", m)
	}
}

// TestRoleScoping is row A6's second half: each role and profile calls only
// its own methods; any other CSSA method is 3009, and a method that is not
// CSSA's is -32601.
func TestRoleScoping(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	sessions := map[string]*client{}
	sessions["producer"], _ = r.session(producerHello(p, wire.ProfileDefault, instA))
	sessions["logs"], _ = r.session(producerHello(p, wire.ProfileLogs, instA))
	sessions["reader"], _ = r.session(readerHello(r.reader()))
	sessions["control"], _ = r.session(readerHello(r.control()))
	forbidden := map[string][]string{
		"producer": {wire.MethodRecordsRead, wire.MethodSnapshotGet, wire.MethodSeriesRead, wire.MethodSubscribe, wire.MethodControlSetLevel, wire.MethodLogsAppend},
		"logs":     {wire.MethodRecordsRead, wire.MethodControlSetLevel, wire.MethodExport},
		"reader":   {wire.MethodExport, wire.MethodCatalogPut, wire.MethodLogsAppend, wire.MethodControlSetLevel},
		"control":  {wire.MethodRecordsRead, wire.MethodSnapshotGet, wire.MethodSeriesRead, wire.MethodExport, wire.MethodCatalogPut, wire.MethodLogsAppend},
	}
	own := map[string]string{"producer": wire.MethodCatalogPut, "logs": wire.MethodLogsAppend, "reader": wire.MethodSnapshotGet,
		"control": wire.MethodControlSetLevel}
	for role, cl := range sessions {
		for _, method := range forbidden[role] {
			cl.request(method, map[string]any{})
			m, err := cl.read()
			if err != nil || code(m) != int(cssa.CodeForbidden) {
				t.Errorf("FAIL %s calling %s: %+v %v, want 3009", role, method, m, err)
			}
		}
		cl.request(own[role], map[string]any{})
		if m, err := cl.read(); err != nil || code(m) == int(cssa.CodeForbidden) {
			t.Errorf("FAIL %s calling its own %s: %+v %v", role, own[role], m, err)
		}
		cl.request("cssa.bogus", map[string]any{})
		if m, err := cl.read(); err != nil || code(m) != codeMethodNotFound {
			t.Errorf("FAIL %s calling cssa.bogus: %+v %v, want -32601", role, m, err)
		}
	}
}

// expectClosing reads a cssa.closing with reason, then the close.
func expectClosing(t *testing.T, name string, cl *client, reason string) {
	t.Helper()
	m, err := cl.read()
	var cp wire.ClosingParams
	if err != nil || m.Method != wire.MethodClosing || jsonv2.Unmarshal(m.Params, &cp) != nil || cp.Reason != reason {
		t.Errorf("FAIL %s: %+v %v, want cssa.closing %s", name, m, err, reason)
		return
	}
	if !cl.closed() {
		t.Errorf("FAIL %s: a frame after cssa.closing", name)
	}
}

// TestCredentialRevokedOnExit is row A7: when the child exits its
// credential is revoked: each live session is sent cssa.closing revoked and
// closed by the revocation, and a new hello with it is not usable.
func TestCredentialRevokedOnExit(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	def, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	logs, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	ds, ls := sessionOf(r, p.id, wire.ProfileDefault), sessionOf(r, p.id, wire.ProfileLogs)
	r.revoke(p.id)
	for name, s := range map[string]*session{"default": ds, "logs": ls} {
		if s.conn.closedBy() != reasonRevoked {
			t.Errorf("FAIL the %s session after the revocation: closed by %q, want revoked", name, s.conn.closedBy())
		}
	}
	if t.Failed() {
		return
	}
	expectClosing(t, "the default session", def, "revoked")
	expectClosing(t, "the log session", logs, "revoked")
	notUsable(t, r, "a hello after the revocation", producerHello(p, wire.ProfileDefault, instA))
}

// syncBuffer is a log sink safe for the collector's goroutines.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// TestCSSACredentialCanaryAbsent is row A9's collector half, at trace level
// (as 0044 A5): a producer's and the reader's secrets, quoted in frames the
// tap logs, never appear in the log, in a Minted's formats, or in the
// collector's own records.
func TestCSSACredentialCanaryAbsent(t *testing.T) {
	var buf syncBuffer
	log := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: levelTrace}))
	e, _ := newEngine(t)
	runEngine(t, e)
	c, err := New(e, Options{Namespace: "mcp-test", Logger: log})
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Start(context.Background()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Shutdown(context.Background()) })
	r := &rig{t: t, e: e, c: c}
	m, err := c.MintProducer(ProducerSpec{Managed: "alpha", ChildGeneration: 1, PID: 1})
	if err != nil {
		t.Fatal(err)
	}
	id, secret, _ := strings.Cut(m.Env(), ".")
	p := credOf(t, id, secret)
	rd := r.reader()
	// Two producer sessions, so a superseded event is recorded.
	r.session(producerHello(p, wire.ProfileDefault, instA))
	cl, _ := r.session(producerHello(p, wire.ProfileDefault, instB))
	cl.send([]byte(`{"jsonrpc":"2.0","id":"x","method":"cssa.catalog.put","params":{"secret":"` + p.raw + `"}}`))
	_, _ = cl.read()
	rcl, _ := r.session(readerHello(rd))
	rcl.send([]byte(`{"jsonrpc":"2.0","id":"x","method":"cssa.bogus` + rd.raw + `","params":{"token":"` + rd.raw + `"}}`))
	_, _ = rcl.read()
	recs, err := query.NewReader(e).Records(context.Background(), query.RecordsQuery{Channel: query.ChannelDefault, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	stored, _ := jsonv2.Marshal(recs)
	texts := map[string]string{"the log": buf.String(), "the collector's records": string(stored),
		"a Minted": fmt.Sprintf("%v %+v %#v %s", m, m, m, m)}
	if !strings.Contains(texts["the log"], "cssa collect frame") || !strings.Contains(texts["the collector's records"], wire.EventSessionSuperseded) {
		t.Fatalf("the test reached no tap or no record: %q", texts["the log"])
	}
	for name, text := range texts {
		for _, c := range []cred{p, rd} {
			for _, canary := range []string{c.raw, hex.EncodeToString(c.key)} {
				if strings.Contains(text, canary) {
					t.Errorf("FAIL a secret appears in %s", name)
				}
			}
		}
	}
}

// TestProducerReconnectsBeyondFour is row A10's first half: a producer
// reconnecting more than 4 times is admitted each time; each newer session
// sends the older cssa.closing superseded, and cssa.session.superseded is
// emitted with sameInstance false when the instanceId differs.
func TestProducerReconnectsBeyondFour(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	insts := []string{instA, instA, instA, instB, instB, instB}
	var prev *client
	for i, inst := range insts {
		cl, _ := r.session(producerHello(p, wire.ProfileDefault, inst))
		if prev != nil {
			expectClosing(t, fmt.Sprintf("session %d superseded", i), prev, "superseded")
		}
		prev = cl
	}
	page, err := query.NewReader(r.e).Records(context.Background(), query.RecordsQuery{Channel: query.ChannelDefault, Kinds: []string{"event"}, Limit: 100})
	if err != nil {
		t.Fatal(err)
	}
	var same []bool
	for _, rec := range page.Records {
		if rec.Event == nil || rec.Event.Name != wire.EventSessionSuperseded {
			continue
		}
		var ss wire.SessionSuperseded
		if err := jsonv2.Unmarshal(rec.Event.Payload, &ss); err != nil || ss.ManagedServer != "alpha" || ss.Profile != wire.ProfileDefault {
			t.Errorf("FAIL a superseded event %s", rec.Event.Payload)
		}
		same = append(same, ss.SameInstance)
	}
	if want := []bool{true, true, false, true, true}; fmt.Sprint(same) != fmt.Sprint(want) {
		t.Errorf("FAIL the superseded events' sameInstance %v, want %v", same, want)
	}
}

// TestReconnectLimitBeforeEviction is row A10's limit: the 11th admission in
// a sliding 60 s gets 3001 busy with retryAfterMs and the live session is
// kept; a refused attempt is not counted, so the window frees by the
// admissions alone.
func TestReconnectLimitBeforeEviction(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	h := producerHello(p, wire.ProfileDefault, instA)
	var live *client
	for range producerAdmissions {
		live, _ = r.session(h)
		r.fc.Advance(time.Second)
	}
	// Ten admissions at 0 s to 9 s; now is 10 s.
	out := r.dial().handshake(h)
	var d wire.ErrorData
	if out.err == nil || out.err.Code != int(cssa.CodeBusy) || jsonv2.Unmarshal(out.err.Data, &d) != nil || d.RetryAfterMs != 50000 {
		t.Errorf("FAIL the 11th admission: %+v, want 3001 with retryAfterMs 50000", out)
	}
	if !live.alive(wire.MethodCatalogPut, wire.CatalogPutParams{}) {
		t.Errorf("FAIL the live session was closed by a refused attempt")
	}
	r.fc.Advance(50 * time.Second) // 60 s: the first admission leaves the window
	if out := r.dial().handshake(h); out.result == nil {
		t.Errorf("FAIL at 60 s, one admission left the window: %+v, want admitted (a refused attempt counted?)", out)
	}
	if out := r.dial().handshake(h); out.err == nil || out.err.Code != int(cssa.CodeBusy) {
		t.Errorf("FAIL a second attempt at 60 s: %+v, want 3001", out)
	}
}

// TestConcurrentReaderSessions is row A11: up to 8 reader sessions of one
// credential are live at once, with no newest-wins; a ninth gets 3001; a
// session's end frees its place.
func TestConcurrentReaderSessions(t *testing.T) {
	ended := make(chan struct{}, 64)
	r := newRig(t, func(c *Collector) { c.onEnd = func() { ended <- struct{}{} } })
	h := readerHello(r.reader())
	var cls []*client
	for range readerSessions {
		cl, _ := r.session(h)
		cls = append(cls, cl)
	}
	for i, cl := range cls {
		if !cl.ping() {
			t.Errorf("FAIL reader session %d closed while 8 are open", i)
		}
	}
	if out := r.dial().handshake(h); out.err == nil || out.err.Code != int(cssa.CodeBusy) {
		t.Fatalf("FAIL a ninth reader session: %+v, want 3001", out) // admitted, its end would never come
	}
	<-ended // the ninth's connection, refused and closed
	_ = cls[0].nc.Close()
	<-ended // the first session has left the table
	if out := r.dial().handshake(h); out.result == nil {
		t.Errorf("FAIL a reader session after one ended: %+v", out)
	}
}

// TestControlSessionCap is row A21: a third control session gets 3001 busy
// with retryAfterMs after its proof, and closes; a wrong proof at the cap is
// closed with no response; the two live control sessions and the third
// process's reader session are unaffected.
func TestControlSessionCap(t *testing.T) {
	r := newRig(t, nil)
	h := readerHello(r.control())
	a, _ := r.session(h)
	b, _ := r.session(h)
	wrong := h
	wrong.cred = cred{id: h.cred.id, key: unknownCred(t).key}
	if out := r.dial().handshake(wrong); !out.closed || out.err != nil {
		t.Errorf("FAIL a third control session's wrong proof: %+v, want a close with no response", out)
	}
	third := r.dial()
	out := third.handshake(h)
	var d wire.ErrorData
	if out.err == nil || out.err.Code != int(cssa.CodeBusy) || jsonv2.Unmarshal(out.err.Data, &d) != nil || d.RetryAfterMs <= 0 {
		t.Fatalf("FAIL a third control session: %+v, want 3001 with retryAfterMs", out) // admitted, it would never close
	}
	if !third.closed() {
		t.Errorf("FAIL the third control session was not closed after its 3001")
	}
	rd, _ := r.session(readerHello(r.reader()))
	for name, cl := range map[string]*client{"control 1": a, "control 2": b, "the third process's reader": rd} {
		if !cl.ping() {
			t.Errorf("FAIL %s closed", name)
		}
	}
}

// TestLogProfileSeparateSession is row W6's collector half: a producer's
// default and log sessions coexist; a second log session of the credential
// sends the older cssa.closing superseded and closes it, and the default
// session is unaffected.
func TestLogProfileSeparateSession(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	def, _ := r.session(producerHello(p, wire.ProfileDefault, instA))
	old, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	if !def.alive(wire.MethodCatalogPut, wire.CatalogPutParams{}) {
		t.Errorf("FAIL the default session closed when the log session opened")
	}
	oldSession := sessionOf(r, p.id, wire.ProfileLogs)
	newer, _ := r.session(producerHello(p, wire.ProfileLogs, instA))
	// The older session's close runs on its own goroutine (row A38): its
	// cssa.closing and the close come first, then its reason is read.
	expectClosing(t, "the older log session", old, "superseded")
	if oldSession.conn.closedBy() != reasonSuperseded {
		t.Fatalf("FAIL the older log session after a second opened: closed by %q, want superseded", oldSession.conn.closedBy())
	}
	if !def.alive(wire.MethodCatalogPut, wire.CatalogPutParams{}) {
		t.Errorf("FAIL the default session closed when a second log session opened")
	}
	if !newer.alive(wire.MethodLogsAppend, map[string]any{}) {
		t.Errorf("FAIL the newer log session")
	}
}

// TestAuthLimitsHeartbeatSeconds is row W14's collector half: heartbeatSeconds
// is the accepted interval on a producer default session and 0 on a producer
// log session, a reader and a control session; the other limits are section
// 9's.
func TestAuthLimitsHeartbeatSeconds(t *testing.T) {
	r := newRig(t, nil)
	p := r.producer("alpha")
	cases := []struct {
		name string
		h    helloSpec
		want int
	}{
		{"producer default", helloSpec{cred: p, profile: wire.ProfileDefault, ext: producerExt(instA, 7)}, 7},
		{"producer logs", helloSpec{cred: p, profile: wire.ProfileLogs, ext: producerExt(instA, 7)}, 0},
		{"reader", readerHello(r.reader()), 0},
		{"control", readerHello(r.control()), 0},
	}
	for _, tc := range cases {
		_, ar := r.session(tc.h)
		l := ar.Limits
		if l.HeartbeatSeconds != tc.want {
			t.Errorf("FAIL %s: heartbeatSeconds %d, want %d", tc.name, l.HeartbeatSeconds, tc.want)
		}
		if l.MaxFrameBytes != 256<<10 || l.MaxBatchRecords != 256 || l.MaxRecordBytes != cssa.MaxRecordBytes || l.DedupWindowRecords != 8192 ||
			l.MaxOutboxRecords != 4096 || l.MaxOutboxBytes != 2<<20 {
			t.Errorf("FAIL %s: limits %+v", tc.name, l)
		}
		if len(ar.Generation) != 32 || len(ar.SessionID) != 32 {
			t.Errorf("FAIL %s: generation %q, session %q", tc.name, ar.Generation, ar.SessionID)
		}
	}
}
