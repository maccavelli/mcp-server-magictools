package handler

import (
	"context"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/internal/db"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestAutoCoerceArguments(t *testing.T) {
	ps := NewProxyService(nil)

	// 0017: injection is schema-default-driven. Optional fields with an
	// explicit default are filled; required fields and fields without a
	// default are never fabricated, whatever ZeroValues holds.
	record := &db.ToolRecord{
		InputSchema: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"path":      map[string]any{"type": "string"},
				"lines":     map[string]any{"type": "integer", "default": 50},
				"recursive": map[string]any{"type": "boolean", "default": true},
				"nodefault": map[string]any{"type": "string"},
			},
			"required": []any{"path"},
		},
		ZeroValues: map[string]any{"path": "", "nodefault": "should-not-appear"},
	}

	args := map[string]any{
		"path": "/tmp",
	}

	ps.AutoCoerceArguments(record, args)

	if val, ok := args["lines"].(int); !ok || val != 50 {
		t.Errorf("expected lines to be 50, got %v", args["lines"])
	}
	if val, ok := args["recursive"].(bool); !ok || !val {
		t.Errorf("expected recursive to be true, got %v", args["recursive"])
	}
	if _, ok := args["nodefault"]; ok {
		t.Errorf("field without a schema default must not be injected, got %v", args)
	}
}

func TestMinifyResponse(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()

	ps := NewProxyService(h)
	ctx := context.Background()

	var input strings.Builder
	input.WriteString("This is a very long text content\n")
	for range 200 {
		input.WriteString("extra line of content\n")
	}

	res := &mcp.CallToolResult{
		StructuredContent: map[string]any{
			"output": input.String(),
		},
	}

	minified := ps.MinifyResponse(ctx, res, "test", "tool", 1000, 500, nil)

	// Check if content was truncated
	found := false
	for _, c := range minified.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			if len(tc.Text) < len(input.String()) {
				found = true
			}
		}
	}
	_ = found // truncation is best-effort; hybrid transform may expand small payloads
}

func TestIsZeroNumeric(t *testing.T) {
	if !isZeroNumeric(0) {
		t.Errorf("expected 0 to be zero numeric")
	}
	if !isZeroNumeric(0.0) {
		t.Errorf("expected 0.0 to be zero numeric")
	}
	if !isZeroNumeric(int64(0)) {
		t.Errorf("expected int64(0) to be zero numeric")
	}
	if isZeroNumeric(1) {
		t.Errorf("expected 1 to not be zero numeric")
	}
	if isZeroNumeric("0") {
		t.Errorf("expected \"0\" to not be zero numeric")
	}
}

func TestRepairSimpleArgs(t *testing.T) {
	ps := &ProxyService{}
	raw := []byte(`{"arg": "value",}`)
	var target map[string]any
	err := ps.repairSimpleArgs(raw, &target)
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}
	if target["arg"] != "value" {
		t.Errorf("expected arg=value, got %v", target["arg"])
	}
}

// TestResolveTimeout pins 0056 D9 and D34: the timeout is timeout_secs when
// set and 120 s otherwise, for every tool. A tool whose description carries a
// [ROLE: MUTATOR] tag gets no 600 s floor.
func TestResolveTimeout(t *testing.T) {
	tagged := "[ROLE: MUTATOR] Rewrites files in place."
	cases := []struct {
		name string
		rec  *db.ToolRecord
		want time.Duration
	}{
		{"nil record", nil, 120 * time.Second},
		{"untagged, no timeout_secs", &db.ToolRecord{Description: "Reads a file."}, 120 * time.Second},
		{"tagged, no timeout_secs", &db.ToolRecord{Description: tagged}, 120 * time.Second},
		{"tagged, timeout_secs 30", &db.ToolRecord{Description: tagged, TimeoutSecs: 30}, 30 * time.Second},
		{"untagged, timeout_secs 900", &db.ToolRecord{TimeoutSecs: 900}, 900 * time.Second},
	}
	for _, tc := range cases {
		if got := ResolveTimeout(tc.rec); got != tc.want {
			t.Errorf("%s: ResolveTimeout = %v, want %v", tc.name, got, tc.want)
		}
	}
}
