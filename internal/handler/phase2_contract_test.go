package handler

import (
	"context"
	"encoding/json"
	"os"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	phase2Server = "test-server"
	phase2Tool   = "search_web"
	phase2URN    = phase2Server + ":" + phase2Tool
)

type phase2Fixture struct {
	h      *OrchestratorHandler
	ps     *ProxyService
	store  *db.Store
	record *db.ToolRecord
	calls  *atomic.Int32
}

func phase2Schema(declareFormat bool) map[string]any {
	properties := map[string]any{
		"query": map[string]any{"type": "string"},
	}
	if declareFormat {
		properties["format"] = map[string]any{
			"type": "string",
			"enum": []any{"json", "markdown", "structured"},
		}
	}
	return map[string]any{
		"type":                 "object",
		"properties":           properties,
		"additionalProperties": false,
	}
}

func phase2RawResult() (map[string]any, string) {
	raw := map[string]any{
		"results": []any{
			map[string]any{"title": "one", "url": "https://example.com/1"},
			map[string]any{"title": "two", "url": "https://example.com/2"},
		},
	}
	encoded, _ := json.Marshal(raw)
	return raw, string(encoded)
}

func phase2ResultFactory() func() *mcp.CallToolResult {
	return func() *mcp.CallToolResult {
		raw, text := phase2RawResult()
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: text}},
			StructuredContent: raw,
		}
	}
}

func newPhase2Fixture(t *testing.T, schema map[string]any, factory func() *mcp.CallToolResult) *phase2Fixture {
	t.Helper()
	h, store, registry, tmpDir := newTestHandler(t)
	t.Cleanup(func() {
		_ = store.Close()
		_ = os.RemoveAll(tmpDir)
	})

	calls := &atomic.Int32{}
	downstream := mcp.NewServer(&mcp.Implementation{Name: "phase2-downstream", Version: "0"}, nil)
	downstream.AddTool(&mcp.Tool{Name: phase2Tool, InputSchema: schema},
		func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			calls.Add(1)
			return factory(), nil
		})
	clientTransport, serverTransport := mcp.NewInMemoryTransports()
	serverSession, err := downstream.Connect(t.Context(), serverTransport, nil)
	if err != nil {
		t.Fatal(err)
	}
	clientSession, err := mcp.NewClient(&mcp.Implementation{Name: "phase2-client", Version: "0"}, nil).Connect(t.Context(), clientTransport, nil)
	if err != nil {
		_ = serverSession.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = clientSession.Close()
		_ = serverSession.Close()
	})
	registry.Servers[phase2Server] = &client.SubServer{
		Name:    phase2Server,
		Status:  client.StatusReady,
		Session: clientSession,
	}

	record := &db.ToolRecord{
		URN:         phase2URN,
		Name:        phase2Tool,
		Server:      phase2Server,
		Description: "phase 2 contract fixture",
		Category:    "search",
		InputSchema: schema,
	}
	if err := store.SaveTool(record); err != nil {
		t.Fatal(err)
	}
	return &phase2Fixture{h: h, ps: NewProxyService(h), store: store, record: record, calls: calls}
}

// phase2Post passes the outer bypass flag explicitly; inner arguments remain
// downstream tool input rather than gateway control.
func (f *phase2Fixture) phase2Post(t *testing.T, res *mcp.CallToolResult, args map[string]any, bypass bool) *mcp.CallToolResult {
	t.Helper()
	out, err := f.ps.PostProcessResponse(t.Context(), res, phase2Server, phase2Tool, phase2URN, f.record, args, bypass)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func (f *phase2Fixture) phase2Call(t *testing.T, args map[string]any, bypass bool) *mcp.CallToolResult {
	t.Helper()
	envelope := map[string]any{"urn": phase2URN, "arguments": args}
	if bypass {
		envelope["bypass_minification"] = true
	}
	encoded, err := json.Marshal(envelope)
	if err != nil {
		t.Fatal(err)
	}
	out, err := f.h.CallProxy(t.Context(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{
		Name:      "call_proxy",
		Arguments: encoded,
	}})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func phase2Diagnostics(t *testing.T, res *mcp.CallToolResult) map[string]any {
	t.Helper()
	diagnostics, ok := res.Meta["_diagnostics"].(map[string]any)
	if !ok {
		t.Fatalf("missing diagnostics: %#v", res.Meta)
	}
	return diagnostics
}

func phase2JSONEqual(t *testing.T, got, want any) bool {
	t.Helper()
	gotJSON, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	wantJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	var gotValue, wantValue any
	if err := json.Unmarshal(gotJSON, &gotValue); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(wantJSON, &wantValue); err != nil {
		t.Fatal(err)
	}
	return reflect.DeepEqual(gotValue, wantValue)
}

func phase2AssertRaw(t *testing.T, res *mcp.CallToolResult, raw map[string]any, text string) {
	t.Helper()
	if len(res.Content) != 1 {
		t.Fatalf("content blocks=%d, want exactly the downstream block: %#v", len(res.Content), res.Content)
	}
	gotText, ok := res.Content[0].(*mcp.TextContent)
	if !ok || gotText.Text != text {
		t.Fatalf("downstream text changed: %#v", res.Content[0])
	}
	if !phase2JSONEqual(t, res.StructuredContent, raw) {
		t.Fatalf("structured content changed: %#v", res.StructuredContent)
	}
}

func phase2PassThrough(t *testing.T, args map[string]any) {
	t.Helper()
	f := newPhase2Fixture(t, phase2Schema(true), phase2ResultFactory())
	raw, text := phase2RawResult()
	inputRaw, inputText := phase2RawResult()
	out := f.phase2Post(t, &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: inputText}},
		StructuredContent: inputRaw,
	}, args, false)
	phase2AssertRaw(t, out, raw, text)
	diagnostics := phase2Diagnostics(t, out)
	if diagnostics["presentation"] != "sub-server" || diagnostics["squeeze_ratio"] != float64(1) {
		t.Fatalf("presentation diagnostics=%#v", diagnostics)
	}
	if strings.Contains(inputText, "Full raw output available") {
		t.Fatal("invalid fixture")
	}
}

func TestPassThroughWhenToolDeclaresFormat(t *testing.T) {
	phase2PassThrough(t, map[string]any{"query": "two results", "format": "json"})
}

func TestPassThroughWhenFormatOmitted(t *testing.T) {
	phase2PassThrough(t, map[string]any{"query": "two results"})
}

func TestFormatWithoutEnumIsRendered(t *testing.T) {
	for _, format := range []map[string]any{
		{"type": "string"},
		{"type": "array", "enum": []any{"json"}},
	} {
		schema := phase2Schema(false)
		schema["properties"].(map[string]any)["format"] = format
		f := newPhase2Fixture(t, schema, phase2ResultFactory())
		padded := "{\"a\"" + strings.Repeat(" ", 4000) + ":1}"
		out := f.phase2Post(t, &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: padded}},
			StructuredContent: map[string]any{"a": 1},
		}, map[string]any{"format": "json"}, false)
		if out.StructuredContent != nil || out.Content[0].(*mcp.TextContent).Text == padded {
			t.Fatalf("format without a string enum owned presentation: %#v", out)
		}
	}
}

func TestNoSchemaIsRendered(t *testing.T) {
	for _, record := range []*db.ToolRecord{nil, {URN: phase2URN}} {
		f := newPhase2Fixture(t, phase2Schema(false), phase2ResultFactory())
		f.record = record
		padded := "{\"a\"" + strings.Repeat(" ", 4000) + ":1}"
		out := f.phase2Post(t, &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: padded}},
			StructuredContent: map[string]any{"a": 1},
		}, nil, false)
		if out.StructuredContent != nil || out.Content[0].(*mcp.TextContent).Text == padded {
			t.Fatalf("unknown schema owned presentation: %#v", out)
		}
	}
}

func TestOversizePassThroughOffloads(t *testing.T) {
	raw := map[string]any{"results": []any{map[string]any{"title": strings.Repeat("x", 25000)}}}
	f := newPhase2Fixture(t, phase2Schema(true), phase2ResultFactory())
	largeText := strings.Repeat("already rendered ", 2000)
	out := f.phase2Post(t, &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: largeText}},
		StructuredContent: raw,
	}, nil, false)
	if out.StructuredContent != nil {
		t.Fatal("oversize structured content was forwarded")
	}
	if len(out.Content) != 2 {
		t.Fatalf("content blocks=%d, want capped text and raw footer", len(out.Content))
	}
	text := out.Content[0].(*mcp.TextContent).Text
	if text == largeText || !strings.Contains(text, "CHARACTERS TRUNCATED") {
		t.Fatalf("text cap not applied: len=%d", len(text))
	}
	footer := out.Content[1].(*mcp.TextContent).Text
	phase2AssertRawResource(t, f.store, footer, raw)
	if phase2Diagnostics(t, out)["presentation"] != "sub-server" {
		t.Fatalf("diagnostics=%#v", out.Meta)
	}
}

func phase2AssertRawResource(t *testing.T, store *db.Store, footer string, want any) {
	t.Helper()
	const marker = "mcp://magictools/raw/"
	start := strings.Index(footer, marker)
	if start < 0 {
		t.Fatalf("missing raw resource footer: %q", footer)
	}
	id := footer[start+len(marker):]
	if end := strings.IndexAny(id, "] \n\t"); end >= 0 {
		id = id[:end]
	}
	deadline := time.Now().Add(2 * time.Second)
	for {
		data, err := store.GetRawResource(id)
		if err == nil {
			var got any
			if err := json.Unmarshal(data, &got); err != nil {
				t.Fatal(err)
			}
			if !phase2JSONEqual(t, got, want) {
				t.Fatalf("raw resource changed: %#v", got)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatalf("raw resource %q unavailable: %v", id, err)
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func TestCallProxyBypassReachesPostProcess(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(false), phase2ResultFactory())
	raw, text := phase2RawResult()
	directRaw, directText := phase2RawResult()
	direct := f.phase2Post(t, &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: directText}},
		StructuredContent: directRaw,
	}, nil, true)
	phase2AssertRaw(t, direct, raw, text)
	out := f.phase2Call(t, map[string]any{"query": "two results"}, true)
	phase2AssertRaw(t, out, raw, text)
	if phase2Diagnostics(t, out)["minified"] != false {
		t.Fatalf("bypass diagnostics=%#v", out.Meta)
	}
}

func TestAlignInlineBypassReachesPostProcess(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(false), phase2ResultFactory())
	f.h.Config.TrustServers = []string{phase2Server}
	f.h.Config.ScoreThreshold = 0.5
	record := *f.record
	record.ConfidenceScore = 1
	out, reason := f.h.alignTryInlineExecution(t.Context(), &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{
		Name:      "align_tools",
		Arguments: json.RawMessage(`{"query":"two results"}`),
	}}, alignToolsInput{
		Arguments:          map[string]any{"query": "two results"},
		BypassMinification: true,
	}, []*db.ToolRecord{&record})
	if out == nil {
		t.Fatalf("inline execution skipped: %s", reason)
	}
	raw, text := phase2RawResult()
	phase2AssertRaw(t, out, raw, text)
	if phase2Diagnostics(t, out)["minified"] != false {
		t.Fatalf("bypass diagnostics=%#v", out.Meta)
	}
}

func TestInnerArgumentDoesNotBypass(t *testing.T) {
	schema := phase2Schema(false)
	schema["properties"].(map[string]any)["bypass_minification"] = map[string]any{"type": "boolean"}
	f := newPhase2Fixture(t, schema, phase2ResultFactory())
	out := f.phase2Call(t, map[string]any{"query": "two results", "bypass_minification": true}, false)
	if out.StructuredContent != nil {
		t.Fatalf("inner argument activated bypass: %#v", out)
	}
	if strings.Contains(out.Content[0].(*mcp.TextContent).Text, "```json\n") {
		t.Fatal("inner argument produced a bypass fence")
	}
}

func TestCallProxyBypassDescriptionMatchesCap(t *testing.T) {
	var tools []InternalTool
	if err := json.Unmarshal(InternalToolsInventoryJSON, &tools); err != nil {
		t.Fatal(err)
	}
	for _, tool := range tools {
		if tool.Name != "call_proxy" {
			continue
		}
		schema := tool.InputSchema.(map[string]any)
		property := schema["properties"].(map[string]any)["bypass_minification"].(map[string]any)
		description := property["description"].(string)
		if !strings.Contains(description, "192,000-byte") || strings.Contains(description, "10MB") {
			t.Fatalf("bypass cap description=%q", description)
		}
		return
	}
	t.Fatal("call_proxy not found")
}

func TestNamespacedPathSameRules(t *testing.T) {
	for _, tc := range []struct {
		name          string
		declareFormat bool
		configBypass  bool
	}{
		{name: "declared format", declareFormat: true},
		{name: "config bypass", configBypass: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newPhase2Fixture(t, phase2Schema(tc.declareFormat), phase2ResultFactory())
			if tc.configBypass {
				f.h.Config.SqueezeBypass = []string{phase2Server}
			}
			outer := mcp.NewServer(&mcp.Implementation{Name: "phase2-outer", Version: "0"}, nil)
			outer.AddReceivingMiddleware(f.h.CallToolMiddleware)
			clientTransport, serverTransport := mcp.NewInMemoryTransports()
			serverSession, err := outer.Connect(t.Context(), serverTransport, nil)
			if err != nil {
				t.Fatal(err)
			}
			clientSession, err := mcp.NewClient(&mcp.Implementation{Name: "phase2-outer-client", Version: "0"}, nil).Connect(t.Context(), clientTransport, nil)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				_ = clientSession.Close()
				_ = serverSession.Close()
			})
			out, err := clientSession.CallTool(t.Context(), &mcp.CallToolParams{
				Name:      phase2URN,
				Arguments: map[string]any{"query": "two results"},
			})
			if err != nil {
				t.Fatal(err)
			}
			raw, text := phase2RawResult()
			phase2AssertRaw(t, out, raw, text)
		})
	}
}

func TestAcceptanceDuckDuckGoShapedPayload(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(true), phase2ResultFactory())
	out := f.phase2Call(t, map[string]any{"query": "two results", "format": "json"}, false)
	raw, text := phase2RawResult()
	phase2AssertRaw(t, out, raw, text)
	if phase2Diagnostics(t, out)["presentation"] != "sub-server" {
		t.Fatalf("diagnostics=%#v", out.Meta)
	}
}

func TestRawCacheReappliesPolicy(t *testing.T) {
	f := newPhase2Fixture(t, phase2Schema(false), phase2ResultFactory())
	args := map[string]any{"query": "two results"}
	first := f.phase2Call(t, args, false)
	if first.StructuredContent != nil {
		t.Fatal("first response was not rendered")
	}
	second := f.phase2Call(t, args, true)
	raw, text := phase2RawResult()
	phase2AssertRaw(t, second, raw, text)
	if got := f.calls.Load(); got != 1 {
		t.Fatalf("downstream calls=%d, want one raw cache fill", got)
	}
}

func TestPresentationWinsRingBuffer(t *testing.T) {
	raw := map[string]any{"results": []any{map[string]any{"title": strings.Repeat("x", 25000)}}}
	f := newPhase2Fixture(t, phase2Schema(true), func() *mcp.CallToolResult {
		return &mcp.CallToolResult{
			Content:           []mcp.Content{&mcp.TextContent{Text: "already rendered"}},
			StructuredContent: raw,
		}
	})
	f.h.Config.RingBufferTargets = []string{phase2Server}
	out := f.phase2Call(t, map[string]any{"query": "two results"}, false)
	if out.StructuredContent != nil {
		t.Fatal("presentation pass-through did not offload oversize structured content")
	}
	if len(out.Content) != 2 || out.Content[0].(*mcp.TextContent).Text != "already rendered" {
		t.Fatalf("ring buffer replaced declaring tool's content: %#v", out.Content)
	}
	if _, intercepted := out.Meta["tier1_extracted"]; intercepted {
		t.Fatalf("presentation-changing ring interception ran: %#v", out.Meta)
	}
	phase2AssertRawResource(t, f.store, out.Content[1].(*mcp.TextContent).Text, raw)
}
