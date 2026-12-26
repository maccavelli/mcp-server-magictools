package vector

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// buildMockEngine builds an in-memory engine with a mock embedder, mirroring the
// pattern in TestStore_EngineOperations.
func buildMockEngine() *Engine {
	e := &Engine{
		graph:        createHNSWGraph(),
		embedder:     &mockEmbedder{vector: []float32{1, 0, 0}},
		expectedDims: 3,
	}
	e.initialized = true
	return e
}

// TestRebuildGraph_ReapsRedundantTombstones is the HNW-7 regression: after a
// rebuild, tombstones for keys absent from the rebuilt graph (deleted nodes and
// delete-of-absent phantoms) must be reclaimed, not leaked forever.
func TestRebuildGraph_ReapsRedundantTombstones(t *testing.T) {
	e := buildMockEngine()
	ctx := context.Background()

	if err := e.AddVector(ctx, "a", []float32{1, 0, 0}); err != nil {
		t.Fatal(err)
	}
	if err := e.AddVector(ctx, "b", []float32{0, 1, 0}); err != nil {
		t.Fatal(err)
	}

	e.DeleteDocuments("b")              // tombstone a real node
	e.tombstones.Store("phantom", true) // tombstone for an id never in the graph

	e.corrupt.Store(true)
	e.healIfCorrupt()

	if _, ok := e.tombstones.Load("b"); ok {
		t.Error("tombstone for deleted node not reaped")
	}
	if _, ok := e.tombstones.Load("phantom"); ok {
		t.Error("phantom tombstone not reaped")
	}
	if e.HasDocument("b") {
		t.Error("b should be gone after rebuild")
	}
	if !e.HasDocument("a") {
		t.Error("a should remain after rebuild")
	}
}

// TestAddVector_ClearsTombstoneOnReadd is the INT-4 regression: re-adding a
// tombstoned id must resurrect it (clear the tombstone), not leave it shadowed
// from search and then dropped by the next rebuild.
func TestAddVector_ClearsTombstoneOnReadd(t *testing.T) {
	e := buildMockEngine()
	ctx := context.Background()

	if err := e.AddVector(ctx, "x", []float32{1, 0, 0}); err != nil {
		t.Fatal(err)
	}
	// Delete tombstones the node (deferred-corrupt path; node stays in graph).
	if !e.DeleteDocument("x") {
		t.Fatal("delete failed")
	}
	if _, dead := e.tombstones.Load("x"); !dead {
		t.Fatal("expected tombstone after delete")
	}

	// Re-add the same id BEFORE any heal — hits the early-return (node still present).
	if err := e.AddVector(ctx, "x", []float32{1, 0, 0}); err != nil {
		t.Fatal(err)
	}
	if _, dead := e.tombstones.Load("x"); dead {
		t.Error("INT-4: tombstone not cleared on re-add; node is shadowed from search")
	}

	// It must survive a rebuild — a leaked tombstone would physically drop it.
	e.corrupt.Store(true)
	e.healIfCorrupt()
	if !e.HasDocument("x") {
		t.Error("re-added node was dropped by rebuild (tombstone leaked)")
	}
}

// TestSearchByNode_SortedByScore is the HNW-1 regression: SearchByNode must
// return results sorted by descending cosine, not raw heap order, and must yield
// the true top-k rather than k arbitrary near nodes.
func TestSearchByNode_SortedByScore(t *testing.T) {
	e := buildMockEngine()
	ctx := context.Background()

	// target identical to "a"; decreasing similarity through b, d, c.
	vecs := map[string][]float32{
		"t": {1, 0, 0},     // self (skipped)
		"a": {1, 0, 0},     // cosine 1.0
		"b": {0.8, 0.6, 0}, // cosine 0.8
		"d": {0.6, 0.8, 0}, // cosine 0.6
		"c": {0, 1, 0},     // cosine 0.0
	}
	for id, v := range vecs {
		if err := e.AddVector(ctx, id, v); err != nil {
			t.Fatalf("AddVector %s: %v", id, err)
		}
	}

	res, err := e.SearchByNode(ctx, "t", 10)
	if err != nil {
		t.Fatalf("SearchByNode: %v", err)
	}
	if len(res) != 4 {
		t.Fatalf("expected 4 results (all but self), got %d", len(res))
	}
	// Self must be excluded.
	for _, r := range res {
		if r.Key == "t" {
			t.Error("self node leaked into results")
		}
	}
	// Monotonic non-increasing scores.
	for i := 1; i < len(res); i++ {
		if res[i-1].Score < res[i].Score {
			t.Errorf("results not sorted descending: [%d]=%.4f < [%d]=%.4f",
				i-1, res[i-1].Score, i, res[i].Score)
		}
	}
	// Nearest neighbor (identical vector) must rank first.
	if res[0].Key != "a" {
		t.Errorf("expected nearest neighbor 'a' first, got %q", res[0].Key)
	}

	// True top-k: with k=2 we must get the two highest-scoring, not arbitrary nodes.
	top2, err := e.SearchByNode(ctx, "t", 2)
	if err != nil {
		t.Fatalf("SearchByNode k=2: %v", err)
	}
	if len(top2) != 2 {
		t.Fatalf("expected 2 results, got %d", len(top2))
	}
	if top2[0].Key != "a" || top2[1].Key != "b" {
		t.Errorf("expected top-2 [a b], got [%s %s]", top2[0].Key, top2[1].Key)
	}
}

// prunePassEngine returns an engine saving to graphPath that holds n "keep:" nodes and two "drop:" nodes.
func prunePassEngine(t *testing.T, graphPath string, n int) *Engine {
	t.Helper()
	e := NewTestEngineAt(&mockEmbedder{vector: []float32{1, 0, 0}}, 3, graphPath)
	ctx := context.Background()
	for i := range n {
		if err := e.AddVector(ctx, fmt.Sprintf("keep:%02d", i), []float32{1, float32(i), 0}); err != nil {
			t.Fatal(err)
		}
	}
	for _, id := range []string{"drop:a", "drop:b"} {
		if err := e.AddVector(ctx, id, []float32{0, 0, 1}); err != nil {
			t.Fatal(err)
		}
	}
	return e
}

func isDropKey(key string) bool { return strings.HasPrefix(key, "drop:") }

// TestTryPruneNodesAndSaveBusy pins 0056 D41's exclusion (PLAN deviation 13):
// while another prune pass holds the engine, TryPruneNodesAndSave returns
// ErrPruneBusy and changes nothing, in memory or on disk.
func TestTryPruneNodesAndSaveBusy(t *testing.T) {
	graphPath := filepath.Join(t.TempDir(), "graph.blob")
	e := prunePassEngine(t, graphPath, 3)

	e.pruneMu.Lock()
	n, err := e.TryPruneNodesAndSave(context.Background(), isDropKey)
	e.pruneMu.Unlock()
	if !errors.Is(err, ErrPruneBusy) || n != 0 {
		t.Fatalf("TryPruneNodesAndSave with the prune lock held = %d, %v; want 0, ErrPruneBusy", n, err)
	}
	if !e.HasDocument("drop:a") || e.Len() != 5 {
		t.Errorf("a busy pass changed the graph: drop:a present %v, %d nodes; want true, 5", e.HasDocument("drop:a"), e.Len())
	}
	if _, statErr := os.Stat(graphPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("a busy pass saved the graph: stat = %v", statErr)
	}

	// Free again, the same call drops the two nodes and saves.
	if n, err := e.TryPruneNodesAndSave(context.Background(), isDropKey); err != nil || n != 2 {
		t.Fatalf("TryPruneNodesAndSave on a free engine = %d, %v; want 2, nil", n, err)
	}
	if _, statErr := os.Stat(graphPath); statErr != nil {
		t.Errorf("the pass did not save the graph: %v", statErr)
	}
}

// TestPrunePassesExcludeEachOther pins that the pass the GC tick and the sync
// paths run (PruneOrphanedNodes) holds the same prune lock: a second pass tried
// from inside it is refused, and the first still completes.
func TestPrunePassesExcludeEachOther(t *testing.T) {
	e := prunePassEngine(t, filepath.Join(t.TempDir(), "graph.blob"), 3)

	var (
		calls      int
		nestedN    int
		nestedErr  error
		nestedTook bool
	)
	restore := SetPruneHeldHookForTest(func(held *Engine) {
		if held != e {
			return
		}
		calls++
		if calls > 1 {
			return
		}
		nestedTook = true
		nestedN, nestedErr = e.TryPruneNodesAndSave(context.Background(), isDropKey)
	})
	defer restore()

	valid := map[string]bool{"keep:00": true, "keep:01": true, "keep:02": true}
	if n := e.PruneOrphanedNodes(valid); n != 2 {
		t.Fatalf("PruneOrphanedNodes pruned %d, want 2", n)
	}
	if !nestedTook {
		t.Fatal("the held-lock hook never ran")
	}
	if !errors.Is(nestedErr, ErrPruneBusy) || nestedN != 0 {
		t.Errorf("a pass tried inside a PruneOrphanedNodes pass = %d, %v; want 0, ErrPruneBusy", nestedN, nestedErr)
	}
}

// errAfterCtx is a context whose Err reports context.Canceled from its
// (live+1)th call on, so a test can end a pass partway through its rebuild
// without a clock.
type errAfterCtx struct {
	context.Context
	live  int
	calls int
}

func (c *errAfterCtx) Err() error {
	c.calls++
	if c.calls > c.live {
		return context.Canceled
	}
	return nil
}

// TestTryPruneNodesAndSaveCancelled pins 0056 D41's cancel (PLAN deviation
// 13): a context that ends during the rebuild leaves the engine's graph as it
// was, saves nothing, and returns the context's error.
func TestTryPruneNodesAndSaveCancelled(t *testing.T) {
	graphPath := filepath.Join(t.TempDir(), "graph.blob")
	e := prunePassEngine(t, graphPath, 8)

	ctx := &errAfterCtx{Context: context.Background(), live: 2}
	n, err := e.TryPruneNodesAndSave(ctx, isDropKey)
	if !errors.Is(err, context.Canceled) || n != 0 {
		t.Fatalf("TryPruneNodesAndSave cancelled mid-rebuild = %d, %v; want 0, context.Canceled", n, err)
	}
	if e.Len() != 10 || !e.HasDocument("drop:a") || !e.HasDocument("keep:07") {
		t.Errorf("a cancelled pass changed the graph: %d nodes, drop:a %v, keep:07 %v; want 10, true, true",
			e.Len(), e.HasDocument("drop:a"), e.HasDocument("keep:07"))
	}
	if _, statErr := os.Stat(graphPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("a cancelled pass saved the graph: stat = %v", statErr)
	}
	if res, sErr := e.SearchWithScores(context.Background(), "x", 10); sErr != nil || len(res) == 0 {
		t.Errorf("the kept graph does not answer a search: %d results, %v", len(res), sErr)
	}
}
