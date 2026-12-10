package handler

import (
	"context"
	"os"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// TestCallProxyDeclaresNoOutputSchema holds 0033 U7: call_proxy's own
// tools/list entry declares no outputSchema.
func TestCallProxyDeclaresNoOutputSchema(t *testing.T) {
	h, store, _, tmpDir := newTestHandler(t)
	defer os.RemoveAll(tmpDir)
	defer store.Close()

	ctx := context.Background()
	s := mcp.NewServer(&mcp.Implementation{Name: "magictools-test", Version: "0"}, nil)
	h.Register(s)
	ct, st := mcp.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	var found *mcp.Tool
	for _, tl := range res.Tools {
		if tl.Name == "call_proxy" {
			found = tl
			break
		}
	}
	if found == nil {
		t.Fatal("call_proxy not listed")
	}
	if found.OutputSchema != nil {
		t.Fatalf("call_proxy declares outputSchema: %#v", found.OutputSchema)
	}
}

// TestPresentationDeclarationRule holds 0033 U10: the local pin is a property
// named format, type string, with an enum.
func TestPresentationDeclarationRule(t *testing.T) {
	ps := &ProxyService{}
	declared := &db.ToolRecord{InputSchema: map[string]any{
		"properties": map[string]any{
			"format": map[string]any{
				"type": "string",
				"enum": []any{"json", "markdown", "structured"},
			},
		},
	}}
	if !ps.toolOwnsPresentation(declared) {
		t.Fatal("format string with an enum does not declare presentation")
	}
	for _, bad := range []map[string]any{
		{"type": "string"},
		{"type": "integer", "enum": []any{"json"}},
		{"enum": []any{"json"}},
	} {
		rec := &db.ToolRecord{InputSchema: map[string]any{
			"properties": map[string]any{"format": bad},
		}}
		if ps.toolOwnsPresentation(rec) {
			t.Fatalf("non-declaration owned presentation: %#v", bad)
		}
	}
	renamed := &db.ToolRecord{InputSchema: map[string]any{
		"properties": map[string]any{
			"presentation": map[string]any{
				"type": "string",
				"enum": []any{"json", "markdown", "structured"},
			},
		},
	}}
	if ps.toolOwnsPresentation(renamed) {
		t.Fatal("a property other than format declared presentation")
	}
}
