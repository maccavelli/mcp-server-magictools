package intelligence

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// gateEmbedder notes, at each Embed, how many syncs hold the store's tool-sync gate, and fails when told to.
// hydrateVectorGraph calls it partway through its body; no clock decides anything.
type gateEmbedder struct {
	store *db.Store
	dims  int
	fail  bool
	mu    sync.Mutex
	seen  []int
}

func (g *gateEmbedder) Embed(_ context.Context, _ string) ([]float32, error) {
	g.mu.Lock()
	g.seen = append(g.seen, g.store.ToolSyncsRunning())
	g.mu.Unlock()
	if g.fail {
		return nil, errors.New("planted 0056 embed failure")
	}
	v := make([]float32, g.dims)
	v[0] = 1
	return v, nil
}

func (g *gateEmbedder) Provider() string { return "gate-mock" }

func (g *gateEmbedder) observed() []int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return append([]int(nil), g.seen...)
}

// TestHydrateVectorGraphHoldsToolSyncGate pins where the hydrator holds 0056 D41's tool-sync gate (PLAN deviation
// 14, the pass 4 review follow-up): hydrateVectorGraph, the only production writer of graph nodes, holds it while its
// body adds nodes and releases it when it returns, whether the node was added or every embed failed.
func TestHydrateVectorGraphHoldsToolSyncGate(t *testing.T) {
	t.Chdir(t.TempDir()) // the engine's best-effort Save writes to the working directory
	cfg := &config.Config{}
	cfg.Intelligence.EmbeddingProvider = "gate-mock"
	cfg.Intelligence.EmbeddingModel = "test"
	cfg.Intelligence.VectorEnabled = true
	prev := vector.GlobalEngine
	defer func() { vector.GlobalEngine = prev }()

	for _, leg := range []struct {
		name      string
		fail      bool
		wantAdded bool
	}{
		{name: "node added", wantAdded: true},
		{name: "every embed fails (error path)", fail: true},
	} {
		store, err := db.NewStore(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		tool := &db.ToolRecord{URN: "gate:fixture_tool", Name: "fixture_tool", Server: "gate",
			Description: "A tool the hydrator embeds"}
		if err := store.SaveTool(tool); err != nil {
			t.Fatal(err)
		}
		emb := &gateEmbedder{store: store, dims: 8, fail: leg.fail}
		e := vector.NewTestEngine(emb, 8)
		vector.GlobalEngine = e

		hydrateVectorGraph(context.Background(), store, cfg, []*db.ToolRecord{tool}, nil)

		seen := emb.observed()
		if len(seen) == 0 {
			t.Fatalf("%s: the embedder was never called inside hydrateVectorGraph", leg.name)
		}
		for _, n := range seen {
			if n < 1 {
				t.Errorf("%s: %d syncs held the gate while hydrateVectorGraph added nodes, want at least 1", leg.name, n)
			}
		}
		if got := e.HasDocument(tool.URN); got != leg.wantAdded {
			t.Fatalf("%s: node present %v, want %v; the leg did not take its path", leg.name, got, leg.wantAdded)
		}
		if n := store.ToolSyncsRunning(); n != 0 {
			t.Errorf("%s: %d syncs still hold the gate after hydrateVectorGraph returned, want 0: the orphan pass would never run", leg.name, n)
		}
		if err := store.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	}
}
