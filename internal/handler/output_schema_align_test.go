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

// TestAlignServesOutputSchema holds 0033 U3: align_tools full_schema=true
// prints the output schema after the input schema.
func TestAlignServesOutputSchema(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()

	out := map[string]any{
		"type": "object",
		"properties": map[string]any{
			"headline": map[string]any{"type": "string"},
		},
	}
	tool := &db.ToolRecord{
		URN:         "probe:declared",
		Name:        "declared",
		Server:      "probe",
		Description: "searches declared output",
		Category:    "search",
		InputSchema: map[string]any{
			"type":       "object",
			"properties": map[string]any{"q": map[string]any{"type": "string"}},
		},
		OutputSchema: out,
	}
	if err := store.SaveTool(tool); err != nil {
		t.Fatal(err)
	}
	// A zero ServerSession: its ID() is "" with no dereference (0052-MADR Amendment 1, W-F4 and row W7).
	req := &mcp.CallToolRequest{
		Session: &mcp.ServerSession{},
		Params: &mcp.CallToolParamsRaw{
			Name:      "align_tools",
			Arguments: json.RawMessage(`{"query":"declared output","full_schema":true}`),
		},
	}
	res, err := h.AlignTools(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	var text string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			text += tc.Text
		}
	}
	inAt := strings.Index(text, "InputSchema:")
	outAt := strings.Index(text, "OutputSchema:")
	if inAt < 0 || outAt < 0 || outAt < inAt {
		t.Fatalf("output schema not printed after input schema:\n%s", text)
	}
	if !strings.Contains(text[outAt:], `"headline"`) {
		t.Fatalf("printed output schema missing headline:\n%s", text[outAt:])
	}
}
