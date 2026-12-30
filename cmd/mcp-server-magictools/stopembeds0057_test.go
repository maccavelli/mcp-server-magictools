package main

// 0057 Phase 3, pass 8 (row T5): the server's stop cancels the prompt embeds in flight. The embed is held until its
// context ends, and what decides is that context's state when Stop has returned, not a clock.

import (
	"context"
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/sync/errgroup"

	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// heldPromptEmbedder holds the embed of the prompt until its context ends or release is closed; every other text is
// embedded at once.
type heldPromptEmbedder struct {
	entered chan context.Context
	release chan struct{}
}

func (e *heldPromptEmbedder) Provider() string { return "held" }

func (e *heldPromptEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	if text == "the held prompt" {
		e.entered <- ctx
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-e.release:
		}
	}
	return []float32{1, 0}, nil
}

func TestAppStopCancelsPromptEmbeds(t *testing.T) {
	h := newRemovalTestHandler(t)
	h.Config.Intelligence.VectorEnabled = true
	h.Config.Learning.Mode = "shadow"
	emb := &heldPromptEmbedder{entered: make(chan context.Context, 1), release: make(chan struct{})}
	t.Cleanup(func() { close(emb.release) })
	prev := vector.GlobalEngine
	vector.GlobalEngine = vector.NewTestEngineAt(emb, 2, filepath.Join(t.TempDir(), "graph.blob"))
	t.Cleanup(func() { vector.GlobalEngine = prev })

	args, err := json.Marshal(map[string]any{"query": "read a file", "user_prompt": "the held prompt"})
	if err != nil {
		t.Fatal(err)
	}
	req := &mcp.CallToolRequest{Params: &mcp.CallToolParamsRaw{Name: "align_tools", Arguments: args}}
	if _, err := h.AlignTools(context.Background(), req); err != nil {
		t.Fatalf("FAIL [T5] AlignTools: %v", err)
	}
	var embedCtx context.Context
	select {
	case embedCtx = <-emb.entered:
	case <-t.Context().Done():
		t.Fatal("FAIL [T5] the prompt was not embedded")
	}

	ctx, cancel := context.WithCancel(context.Background())
	eg, egCtx := errgroup.WithContext(ctx)
	app := &OrchestratorApp{eg: eg, egCtx: egCtx, cancel: cancel, reg: h.Registry, store: h.Store, handler: h}
	app.Stop()

	if embedCtx.Err() == nil {
		t.Error("FAIL [T5] the server stopped and the prompt's embed was not cancelled")
	}
}
