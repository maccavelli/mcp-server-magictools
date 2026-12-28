package cssamcp

import (
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
)

// logEngine is an engine, not running, whose logs ring holds n records with
// bodies of bodyBytes, every third with session "sess-A".
func logEngine(t *testing.T, n, bodyBytes int) *cssa.Engine {
	t.Helper()
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "child", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Clock: newFakeClock(), CloseTimeout: 5 * time.Second, Sizes: cssa.Sizes{LocalRingBytes: 64 << 20}})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	for i := range n {
		body := fmt.Sprintf("record %04d ", i)
		body += strings.Repeat("x", max(0, bodyBytes-len(body)))
		r := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindLog,
			Log: &cssa.LogBody{SeverityNumber: 9, SeverityText: cssa.SeverityText(9), Body: body}}
		if i%3 == 0 {
			r.SessionID = "sess-A"
		}
		if err := e.Emit(context.Background(), r); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

// logsCall calls get_internal_logs and returns its text and isError.
func logsCall(t *testing.T, session *mcp.ClientSession, args map[string]any) (string, bool) {
	t.Helper()
	r, err := session.CallTool(deadline(t), internalLogsToolName, args)
	if err != nil {
		t.Fatal(err)
	}
	failed, _ := r.IsError.Get()
	return textOf(t, r), failed
}

func registered(t *testing.T, r query.Reader, opts InternalLogsOptions) *mcp.ClientSession {
	t.Helper()
	s := newServer(t)
	if err := RegisterInternalLogsTool(s, r, "test server", opts); err != nil {
		t.Fatal(err)
	}
	return connect(t, s)
}

var truncRE = regexp.MustCompile(`^\[TRUNCATED: (\d+) older matching records left out by the byte cap\]$`)

// lines splits a result into its truncation count (-1 when none) and records.
func lines(t *testing.T, text string) (int, []string) {
	t.Helper()
	all := strings.Split(text, "\n")
	cut := -1
	if m := truncRE.FindStringSubmatch(all[0]); m != nil {
		cut, _ = strconv.Atoi(m[1])
		all = all[1:]
	}
	for _, l := range all {
		if truncRE.MatchString(l) {
			t.Errorf("FAIL a second truncation line: %s", l)
		}
		var r cssa.Record
		if err := json.Unmarshal([]byte(l), &r); err != nil {
			t.Errorf("FAIL a line is not one whole record: %.80s...: %v", l, err)
		}
	}
	return cut, all
}

// TestInternalLogsOutputBounded is row L21.
func TestInternalLogsOutputBounded(t *testing.T) {
	small := logEngine(t, 1100, 40)
	session := registered(t, query.NewReader(small), InternalLogsOptions{})
	for _, ml := range []any{nil, 0, -1} {
		args := map[string]any{}
		if ml != nil {
			args["max_lines"] = ml
		}
		text, failed := logsCall(t, session, args)
		cut, recs := lines(t, text)
		if failed || cut != -1 || len(recs) != 25 || !strings.Contains(recs[24], "record 1099") {
			t.Errorf("FAIL max_lines %v: %d records, truncation %d, error %v; want the newest 25", ml, len(recs), cut, failed)
		}
	}
	text, _ := logsCall(t, session, map[string]any{"max_lines": 5000})
	if cut, recs := lines(t, text); cut != -1 || len(recs) != 1000 || !strings.Contains(recs[0], "record 0100") {
		t.Errorf("FAIL max_lines 5000: %d records, truncation %d; want the newest 1000", len(recs), cut)
	}
	text, _ = logsCall(t, session, map[string]any{"session_id": "sess-A", "max_lines": 1000})
	_, recs := lines(t, text)
	for _, r := range recs {
		if !strings.Contains(r, "sess-A") {
			t.Errorf("FAIL session_id kept a record without it: %.60s", r)
		}
	}
	if len(recs) != 367 {
		t.Errorf("FAIL session_id kept %d records, want 367", len(recs))
	}
	if text, failed := logsCall(t, session, map[string]any{"session_id": "nobody"}); text != noLogsForSession || failed {
		t.Errorf("FAIL a session matching nothing: %q", text)
	}
	empty := logEngine(t, 0, 0)
	if text, failed := logsCall(t, registered(t, query.NewReader(empty), InternalLogsOptions{}), nil); text != noLogs || failed {
		t.Errorf("FAIL no records: %q", text)
	}

	// 1000 records of 16 KiB: at most 262,144 bytes, whole records, the
	// newest kept, one truncation line naming the rest; a child's copy alike.
	big := logEngine(t, 1000, cssa.MaxRecordBytes)
	for _, label := range []string{"gateway", "child"} {
		text, _ := logsCall(t, registered(t, query.NewReader(big), InternalLogsOptions{}), map[string]any{"max_lines": 1000})
		cut, recs := lines(t, text)
		if len(text) > maxOutputCeiling {
			t.Errorf("FAIL %s: %d bytes, over 262,144", label, len(text))
		}
		if cut != 1000-len(recs) || len(recs) == 0 || !strings.Contains(recs[len(recs)-1], "record 0999") {
			t.Errorf("FAIL %s: truncation %d with %d records kept, want 1000 - kept and the newest last", label, cut, len(recs))
		}
	}

	for _, bad := range []InternalLogsOptions{{MaxLines: -1}, {MaxOutputBytes: -1}, {MaxLines: 1001}, {MaxOutputBytes: maxOutputCeiling + 1}, {MaxOutputBytes: minOutputBytes() - 1}} {
		if err := RegisterInternalLogsTool(newServer(t), query.NewReader(small), "test server", bad); err == nil {
			t.Errorf("FAIL options %+v registered", bad)
		}
	}
	// At the floor, the newest 16 KiB record still fits, with one truncation
	// line naming 999.
	floor := minOutputBytes()
	if floor != cssa.MaxRecordBytes+len("[TRUNCATED: 999 older matching records left out by the byte cap]")+1 {
		t.Errorf("FAIL the floor is %d", floor)
	}
	text, _ = logsCall(t, registered(t, query.NewReader(big), InternalLogsOptions{MaxOutputBytes: floor}), map[string]any{"max_lines": 1000})
	if cut, recs := lines(t, text); cut != 999 || len(recs) != 1 || !strings.Contains(recs[0], "record 0999") || len(text) > floor {
		t.Errorf("FAIL at the floor: truncation %d, %d records, %d bytes", cut, len(recs), len(text))
	}
	// MaxLines lowers the default of 25.
	text, _ = logsCall(t, registered(t, query.NewReader(small), InternalLogsOptions{MaxLines: 10}), nil)
	if _, recs := lines(t, text); len(recs) != 10 {
		t.Errorf("FAIL MaxLines 10 with no max_lines: %d records", len(recs))
	}
}

// fleetReader is a reader whose Sources lists managed servers, as the
// gateway's does; a named read returns that source's own records.
type fleetReader struct {
	query.Reader
	named map[string]query.Reader
}

func (f fleetReader) Sources(context.Context) ([]query.SourceStatus, error) {
	var out []query.SourceStatus
	for name := range f.named {
		out = append(out, query.SourceStatus{ManagedServer: name})
	}
	return out, nil
}

func (f fleetReader) Records(ctx context.Context, q query.RecordsQuery) (*query.Page, error) {
	if r, ok := f.named[q.Source]; ok {
		q.Source = ""
		return r.Records(ctx, q)
	}
	return f.Reader.Records(ctx, q)
}

// TestChildInternalLogsSource is row L19: a child's copy declares the same
// input as the gateway's; with no source, or *, it reads its own ring; any
// name, its own and magictools included, is a tool error naming it. Where the
// reader lists a managed server, that name reads that source.
func TestChildInternalLogsSource(t *testing.T) {
	child := logEngine(t, 3, 20)
	childSession := registered(t, query.NewReader(child), InternalLogsOptions{})
	for _, args := range []map[string]any{nil, {"source": "*"}} {
		text, failed := logsCall(t, childSession, args)
		if _, recs := lines(t, text); failed || len(recs) != 3 {
			t.Errorf("FAIL child source %v: %d records, error %v", args, len(recs), failed)
		}
	}
	for _, name := range []string{"magictools", "child", "duckduckgo"} {
		text, failed := logsCall(t, childSession, map[string]any{"source": name})
		if !failed || !strings.Contains(text, strconv.Quote(name)) {
			t.Errorf("FAIL child source %q: %q, error %v; want a tool error naming it", name, text, failed)
		}
	}
	other := logEngine(t, 7, 20)
	gw := registered(t, fleetReader{Reader: query.NewReader(child), named: map[string]query.Reader{"alpha": query.NewReader(other)}}, InternalLogsOptions{})
	if text, failed := logsCall(t, gw, map[string]any{"source": "alpha"}); failed {
		t.Errorf("FAIL a listed managed server: %q", text)
	} else if _, recs := lines(t, text); len(recs) != 7 {
		t.Errorf("FAIL source alpha: %d records, want 7", len(recs))
	}

	schemas := map[string]string{}
	for label, session := range map[string]*mcp.ClientSession{"child": childSession, "gateway": gw} {
		tools, err := session.ListTools(deadline(t))
		if err != nil {
			t.Fatal(err)
		}
		for _, tool := range tools.Tools {
			if tool.Name == internalLogsToolName {
				b, err := json.Marshal(tool.InputSchema)
				if err != nil {
					t.Fatal(err)
				}
				v := jsontext.Value(b)
				if err := v.Canonicalize(); err != nil {
					t.Fatal(err)
				}
				schemas[label] = string(v)
			}
		}
	}
	if schemas["child"] == "" || schemas["child"] != schemas["gateway"] {
		t.Errorf("FAIL the copies declare different inputs:\nchild   %s\ngateway %s", schemas["child"], schemas["gateway"])
	}
	for _, member := range []string{`"source"`, `"max_lines"`, `"session_id"`} {
		if !strings.Contains(schemas["child"], member) {
			t.Errorf("FAIL the input schema lacks %s: %s", member, schemas["child"])
		}
	}
}
