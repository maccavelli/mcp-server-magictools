package handler

import (
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// phase2OutputSchema is the stored output contract for 0033 U5 and U6.
func phase2OutputSchema() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"results": map[string]any{"type": "array"},
		},
		"required":             []any{"results"},
		"additionalProperties": false,
	}
}

// TestPassThroughOutputViolationReported holds 0033 U5: a pass-through
// structuredContent that violates the stored output schema is forwarded
// unchanged, and _diagnostics.output_schema_violation names the first
// failing location. A warning is logged. The call is not rejected.
func TestPassThroughOutputViolationReported(t *testing.T) {
	logs := captureLog(t)
	f := newPhase2Fixture(t, phase2Schema(true), phase2ResultFactory())
	f.record.OutputSchema = phase2OutputSchema()
	raw := map[string]any{"results": "nope"}
	text := `{"results":"nope"}`
	out := f.phase2Post(t, &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: text}},
		StructuredContent: raw,
	}, map[string]any{"query": "q", "format": "json"}, false)
	phase2AssertRaw(t, out, raw, text)
	diag := phase2Diagnostics(t, out)
	if diag["output_schema_violation"] != "/results" {
		t.Fatalf("output_schema_violation=%#v", diag["output_schema_violation"])
	}
	if diag["presentation"] != "sub-server" {
		t.Fatalf("presentation=%#v", diag["presentation"])
	}
	if !strings.Contains(logs.String(), "output schema violation") || !strings.Contains(logs.String(), "/results") {
		t.Fatalf("warning log=%s", logs.String())
	}
	if f.h.schemaCache.Len() != 1 {
		t.Fatalf("compiled output schema cache len=%d, want 1", f.h.schemaCache.Len())
	}
	again := f.phase2Post(t, &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: text}},
		StructuredContent: raw,
	}, map[string]any{"query": "q", "format": "json"}, false)
	if phase2Diagnostics(t, again)["output_schema_violation"] != "/results" {
		t.Fatalf("repeat violation=%#v", phase2Diagnostics(t, again)["output_schema_violation"])
	}
	if f.h.schemaCache.Len() != 1 {
		t.Fatalf("cache grew on the same schema, len=%d", f.h.schemaCache.Len())
	}
}

// TestPassThroughOutputConforms holds 0033 U6: conforming pass-through
// structuredContent carries no output_schema_violation diagnostic.
func TestPassThroughOutputConforms(t *testing.T) {
	logs := captureLog(t)
	f := newPhase2Fixture(t, phase2Schema(true), phase2ResultFactory())
	f.record.OutputSchema = phase2OutputSchema()
	raw := map[string]any{"results": []any{}}
	text := `{"results":[]}`
	out := f.phase2Post(t, &mcp.CallToolResult{
		Content:           []mcp.Content{&mcp.TextContent{Text: text}},
		StructuredContent: raw,
	}, map[string]any{"query": "q"}, false)
	phase2AssertRaw(t, out, raw, text)
	diag := phase2Diagnostics(t, out)
	if _, ok := diag["output_schema_violation"]; ok {
		t.Fatalf("conforming pass-through set output_schema_violation: %#v", diag["output_schema_violation"])
	}
	if strings.Contains(logs.String(), "output schema violation") {
		t.Fatalf("warning on conform: %s", logs.String())
	}
}
