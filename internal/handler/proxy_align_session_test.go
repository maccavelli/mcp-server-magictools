package handler

import (
	"context"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/db"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestAlignTools_SessionlessWithSchema is the ALIGN-7 regression: a request with
// no session must not panic when rendering a tool that has a schema (the schema
// render path touches req.GetSession().ID()).
func TestAlignTools_SessionlessWithSchema(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()

	tool := &db.ToolRecord{
		URN:         "test:schematool",
		Name:        "schematool",
		Server:      "test",
		Description: "does a searchable thing",
		Category:    "search",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"x": map[string]any{"type": "string"}},
			"required":   []any{"x"},
		},
	}
	if err := store.SaveTool(tool); err != nil {
		t.Fatalf("save tool: %v", err)
	}

	// No session on the request — must not panic.
	req := &mcp.CallToolRequest{
		Params: &mcp.CallToolParamsRaw{
			Name:      "align_tools",
			Arguments: json.RawMessage(`{"query": "searchable thing"}`),
		},
	}
	res, err := h.AlignTools(context.Background(), req)
	if err != nil {
		t.Fatalf("AlignTools (sessionless) failed: %v", err)
	}
	if res == nil || len(res.Content) == 0 {
		t.Fatal("expected a non-empty result")
	}
}

// TestSafeSessionID_NilSessionGuarded pins 0052-MADR Amendment 1, row W6: a nil request and a request with no
// session give "" before ID() is called, so nothing is dereferenced and safeSessionID's recover does not fire; a zero
// ServerSession gives "" through the SDK's own ID().
func TestSafeSessionID_NilSessionGuarded(t *testing.T) {
	logs := captureLog(t)
	cases := []struct {
		name string
		req  *mcp.CallToolRequest
	}{
		{"nil request", nil},
		{"nil session", &mcp.CallToolRequest{}},
		{"zero session", &mcp.CallToolRequest{Session: &mcp.ServerSession{}}},
	}
	for _, c := range cases {
		if got := safeSessionID(c.req); got != "" {
			t.Errorf("%s: safeSessionID = %q, want \"\"", c.name, got)
		}
	}
	if strings.Contains(logs.String(), "recovered from panic") {
		t.Fatalf("safeSessionID recovered a panic instead of guarding the nil: %s", logs.String())
	}
}

// TestAlignTools_WrongTypedSessionCacheSkipped pins 0052-MADR Amendment 1, row W17: a value under the session id that
// is not a tool cache is skipped when align_tools caches a tool's schema. The call answers normally and the value is
// left in place.
func TestAlignTools_WrongTypedSessionCacheSkipped(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()

	tool := &db.ToolRecord{
		URN:         "test:schematool",
		Name:        "schematool",
		Server:      "test",
		Description: "does a searchable thing",
		Category:    "search",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"x": map[string]any{"type": "string"}},
			"required":   []any{"x"},
		},
	}
	if err := store.SaveTool(tool); err != nil {
		t.Fatalf("save tool: %v", err)
	}
	h.ActiveSessions.Store("active-session", "not a cache")

	req := &mcp.CallToolRequest{
		Session: &mcp.ServerSession{}, // ID() is "", so the cache key is active-session
		Params: &mcp.CallToolParamsRaw{
			Name:      "align_tools",
			Arguments: json.RawMessage(`{"query": "searchable thing"}`),
		},
	}
	res, err := h.AlignTools(context.Background(), req)
	if err != nil {
		t.Fatalf("AlignTools with a wrong-typed session cache failed: %v", err)
	}
	if res == nil || len(res.Content) == 0 {
		t.Fatal("expected a non-empty result")
	}
	if v, _ := h.ActiveSessions.Load("active-session"); v != "not a cache" {
		t.Fatalf("the wrong-typed value was replaced: %#v", v)
	}
}
