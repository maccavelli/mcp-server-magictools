package db

// 0057 D30(b): the search that carries its own query vector, so query expansion never embeds.

import (
	"context"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

type countingHashEmbedder struct {
	hashEmbedder
	texts []string
}

func (c *countingHashEmbedder) Embed(ctx context.Context, text string) ([]float32, error) {
	c.texts = append(c.texts, text)
	return c.hashEmbedder.Embed(ctx, text)
}

func TestSearchToolsWithVector(t *testing.T) {
	store, cleanup := setupHybridSearchHarness(t)
	defer cleanup()
	const dims = 32
	emb := &countingHashEmbedder{hashEmbedder: hashEmbedder{dims: dims}}
	vector.GlobalEngine = vector.NewTestEngine(emb, dims)
	ctx := context.Background()
	for _, tool := range goldenSearchTools() {
		if err := vector.GlobalEngine.UpsertDocument(ctx, tool.URN, BuildEmbeddingText(tool), tool.URN); err != nil {
			t.Fatal(err)
		}
	}
	emb.texts = nil
	urns := func(rs []*ToolRecord) []string {
		out := make([]string, len(rs))
		for i, r := range rs {
			out[i] = r.URN
		}
		return out
	}

	// The vector points at one tool, the text at the other: the vector leg must follow the vector.
	vec, ok := vector.GlobalEngine.ActiveVector("recall:get_metrics")
	if !ok {
		t.Fatal("no vector for recall:get_metrics")
	}
	before := telemetry.SearchMetrics.VectorSearches.Load()
	got, err := store.SearchToolsWithVector(ctx, "read file", "", "", 0, 0.5, DomainSystem, vec)
	if err != nil {
		t.Fatalf("FAIL [S17] SearchToolsWithVector: %v", err)
	}
	trace := telemetry.SearchMetrics.LastQueryTrace.Load()
	if len(emb.texts) != 0 {
		t.Errorf("FAIL [S17] embedded %q, want no embed", emb.texts)
	}
	if n := telemetry.SearchMetrics.VectorSearches.Load() - before; n != 1 {
		t.Errorf("FAIL [S17] %d vector searches, want 1", n)
	}
	if !slices.Contains(urns(got), "recall:get_metrics") || !strings.Contains(trace.Query, "read file") || trace.TopCosine < 0.99 {
		t.Errorf("FAIL [S17] results %v, trace %q top cosine %v: the vector leg did not use the given vector",
			urns(got), trace.Query, trace.TopCosine)
	}

	before = telemetry.SearchMetrics.VectorSearches.Load()
	got, err = store.SearchToolsWithVector(ctx, "read file", "", "", 0, 0.5, DomainSystem, nil)
	if err != nil {
		t.Fatalf("FAIL [S19] SearchToolsWithVector without a vector: %v", err)
	}
	if len(emb.texts) != 0 || telemetry.SearchMetrics.VectorSearches.Load() != before {
		t.Errorf("FAIL [S19] with no vector: embeds %q, a vector search ran; want lexical only", emb.texts)
	}
	if !slices.Equal(urns(got), []string{"filesystem:read_file"}) {
		t.Errorf("FAIL [S19] lexical results %v, want [filesystem:read_file]", urns(got))
	}
}
