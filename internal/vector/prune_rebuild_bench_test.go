package vector

import (
	"fmt"
	"math/rand/v2"
	"path/filepath"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/forks/hnsw"
)

// BenchmarkPruneOrphanedNodesAndSave measures the one-time cost 0056 D41's boot
// sweep adds (run in the background after boot since PLAN deviation 13, through
// TryPruneNodesAndSave, which shares this rebuild): one
// PruneOrphanedNodes rebuild of the whole HNSW graph plus its Save, on a
// synthetic graph of random vectors with 1% of nodes orphaned (the fail:
// nodes). Only the prune and the save are timed; building the starting graph
// is not. Run on demand, never by the suite:
//
//	go test -run '^$' -bench BenchmarkPruneOrphanedNodesAndSave -benchtime 1x ./internal/vector/
func BenchmarkPruneOrphanedNodesAndSave(b *testing.B) {
	for _, n := range []int{1_000, 10_000, 50_000} {
		for _, dims := range []int{384, 768} {
			b.Run(fmt.Sprintf("nodes=%d/dims=%d", n, dims), func(b *testing.B) {
				benchPruneAndSave(b, n, dims)
			})
		}
	}
}

func benchPruneAndSave(b *testing.B, n, dims int) {
	rng := rand.New(rand.NewPCG(56, uint64(n*dims)))
	orphans := n / 100
	nodes := make([]hnsw.Node[string], 0, n)
	valid := make(map[string]bool, n-orphans)
	for i := range n {
		key := fmt.Sprintf("tool:bench_%06d", i)
		if i < orphans {
			key = fmt.Sprintf("fail:bench_%06d", i)
		} else {
			valid[key] = true
		}
		nodes = append(nodes, hnsw.MakeNode(key, randomVector(rng, dims)))
	}
	for range b.N {
		b.StopTimer()
		e := NewTestEngineAt(&mockEmbedder{}, dims, filepath.Join(b.TempDir(), "graph.blob"))
		e.graph.Add(nodes...)
		b.StartTimer()
		pruned, err := e.PruneOrphanedNodesAndSave(valid)
		b.StopTimer()
		if err != nil {
			b.Fatalf("PruneOrphanedNodesAndSave: %v", err)
		}
		if pruned != orphans || e.Len() != n-orphans {
			b.Fatalf("pruned %d, %d left; want %d and %d", pruned, e.Len(), orphans, n-orphans)
		}
		b.StartTimer()
	}
}

// randomVector returns a Gaussian vector; the graph's cosine distance needs no normalising.
func randomVector(rng *rand.Rand, dims int) []float32 {
	v := make([]float32, dims)
	for i := range v {
		v[i] = float32(rng.NormFloat64())
	}
	return v
}
