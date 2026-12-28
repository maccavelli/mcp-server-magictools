package vector

import (
	"context"
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"
)

// TestSortTieBreakByURN (0057 D29): searchScored's sort breaks equal cosine scores by node key, so equal scores
// come back in key order whatever order the graph returns them in. Twenty nodes in four groups of identical
// vectors, inserted in a fixed-seed shuffled order; k covers every node, so the truncation drops none.
func TestSortTieBreakByURN(t *testing.T) {
	groups := [][]float32{
		{1, 0, 0, 0},
		{0.8, 0.6, 0, 0},
		{0.6, 0.8, 0, 0},
		{0, 1, 0, 0},
	}
	key := func(i int) string { return fmt.Sprintf("srv:tool_%02d", i) }
	e := &Engine{
		graph:        createHNSWGraph(),
		embedder:     &mockEmbedder{vector: []float32{1, 0, 0, 0}},
		expectedDims: 4,
	}
	e.initialized = true

	idx := make([]int, 20)
	for i := range idx {
		idx[i] = i
	}
	rand.New(rand.NewPCG(57, 29)).Shuffle(len(idx), func(i, j int) { idx[i], idx[j] = idx[j], idx[i] })
	for _, i := range idx {
		if err := e.AddVector(context.Background(), key(i), groups[i%len(groups)]); err != nil {
			t.Fatalf("AddVector %s: %v", key(i), err)
		}
	}

	// The oracle needs no sort: each group, nearest first, then its keys in ascending order.
	var want []string
	for g := range groups {
		for i := range 20 {
			if i%len(groups) == g {
				want = append(want, key(i))
			}
		}
	}

	res, err := e.SearchWithScores(context.Background(), "query", 20)
	if err != nil {
		t.Fatalf("SearchWithScores: %v", err)
	}
	got := make([]string, len(res))
	for i, r := range res {
		got[i] = r.Key
	}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v\nwant    %v (cosine descending, ties by key)", got, want)
	}
}
