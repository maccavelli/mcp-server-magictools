package handler

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestRenderReplacesOrPreservesJSONText(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	t.Cleanup(func() {
		store.Close()
		_ = tmpDir
	})
	ps := NewProxyService(h)
	raw := map[string]any{"a": 1}
	compact, _ := json.Marshal(raw)
	padded := "{\"a\"" + strings.Repeat(" ", 4000) + ":1}"
	distinct := &mcp.TextContent{Text: "keep me"}
	cases := []struct {
		name      string
		content   []mcp.Content
		wantCount int
		wantFirst string
	}{
		{name: "replace-one-match", content: []mcp.Content{&mcp.TextContent{Text: padded}, distinct}, wantCount: 2},
		{name: "do-not-amplify", content: []mcp.Content{&mcp.TextContent{Text: string(compact)}}, wantCount: 1, wantFirst: string(compact)},
		{name: "structured-only", content: nil, wantCount: 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := &mcp.CallToolResult{StructuredContent: raw, Content: tc.content}
			out := ps.MinifyResponse(context.Background(), in, "srv", "tool", 10, 500, compact)
			if len(out.Content) != tc.wantCount {
				t.Fatalf("blocks=%d, want %d", len(out.Content), tc.wantCount)
			}
			if tc.wantFirst != "" {
				got := out.Content[0].(*mcp.TextContent).Text
				if got != tc.wantFirst {
					t.Fatalf("first block = %q", got)
				}
			}
		})
	}
}

func TestSignalOnlyBlockRemoved(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	t.Cleanup(func() {
		store.Close()
		_ = tmpDir
	})
	ps := NewProxyService(h)
	content := []mcp.Content{
		&mcp.TextContent{Text: `{"__orchestrator_signal":{"success":true}}`},
		&mcp.TextContent{Text: `{"__orchestrator_signal":{"success":false},"kept":1}`},
	}
	out := ps.stripOrchestratorSignals(content, "srv:tool")
	if len(out) != 1 {
		t.Fatalf("blocks=%d, want 1", len(out))
	}
	if strings.Contains(out[0].(*mcp.TextContent).Text, "__orchestrator_signal") || !strings.Contains(out[0].(*mcp.TextContent).Text, "kept") {
		t.Fatalf("remaining block = %s", out[0].(*mcp.TextContent).Text)
	}
}

func TestDiagnosticsMeasureWhatIsSent(t *testing.T) {
	res := &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: "abc"}},
		StructuredContent: map[string]any{"a": 1},
	}
	if got := measureResponseSize(res, nil); got != int64(len("abc")+len(`{"a":1}`)) {
		t.Fatalf("measured %d", got)
	}
}
