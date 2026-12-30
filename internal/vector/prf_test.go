package vector

// 0057 D30(b) and PLAN-stage decision 4: vector-space PRF's arithmetic and the search that takes a vector.

import (
	"context"
	"math"
	"slices"
	"testing"
)

func closeTo(a, b []float32) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if math.Abs(float64(a[i]-b[i])) > 1e-6 {
			return false
		}
	}
	return true
}

func TestExpandQueryVector(t *testing.T) {
	q := []float32{1, 0, 0, 0}
	n1, n2 := []float32{0, 1, 0, 0}, []float32{0, 0, 1, 0}
	// q + 0.5 * mean(n1, n2) = (1, 0.25, 0.25, 0), then unit length.
	norm := math.Sqrt(1.125)
	want := []float32{float32(1 / norm), float32(0.25 / norm), float32(0.25 / norm), 0}
	if got := ExpandQueryVector(q, 0.5, [][]float32{n1, n2}); !closeTo(got, want) {
		t.Errorf("FAIL [S17] unit(q + beta*mean) = %v, want %v", got, want)
	}
	// A neighbor of another size is left out of the mean.
	if got := ExpandQueryVector(q, 0.5, [][]float32{n1, {1, 1}, nil, n2}); !closeTo(got, want) {
		t.Errorf("FAIL [S18] mean over the usable vectors = %v, want %v", got, want)
	}
	for name, ns := range map[string][][]float32{"none": nil, "unusable": {nil, {1}}} {
		got := ExpandQueryVector(q, 0.5, ns)
		if !slices.Equal(got, q) {
			t.Errorf("FAIL [S18] %s: q' = %v, want q %v", name, got, q)
		}
		got[0] = 9
		if q[0] != 1 {
			t.Fatalf("FAIL [S18] %s: q' shares q's memory", name)
		}
	}
	if PRFBeta != 0.25 && PRFBeta != 0.5 && PRFBeta != 0.75 {
		t.Errorf("FAIL [S20] PRFBeta = %v, want one of 0.25, 0.5, 0.75", PRFBeta)
	}
}

func TestSearchWithVector(t *testing.T) {
	ctx := context.Background()
	emb := &memoEmbedder{}
	e := memoEngine(emb)
	for id, v := range map[string][]float32{"s:x": {1, 0, 0, 0}, "s:y": {0, 1, 0, 0}, "s:z": {0, 0.8, 0.6, 0}} {
		if err := e.AddVector(ctx, id, v); err != nil {
			t.Fatal(err)
		}
	}
	res, err := e.SearchWithVector(ctx, []float32{0, 1, 0, 0}, 2)
	if err != nil {
		t.Fatalf("FAIL [S17] SearchWithVector: %v", err)
	}
	var keys []string
	for _, r := range res {
		keys = append(keys, r.Key)
	}
	if !slices.Equal(keys, []string{"s:y", "s:z"}) || emb.calls() != 0 {
		t.Errorf("FAIL [S17] keys %v after %d embeds, want [s:y s:z] with no embed", keys, emb.calls())
	}
	if _, err := e.SearchWithVector(ctx, []float32{1}, 2); err == nil {
		t.Error("FAIL [S17] a vector of the wrong size was searched")
	}
	if v, ok := e.ActiveVector("s:y"); !ok || !slices.Equal(v, []float32{0, 1, 0, 0}) {
		t.Errorf("FAIL [S17] ActiveVector = %v, %v", v, ok)
	}
	e.tombstones.Store("s:y", true)
	if _, ok := e.ActiveVector("s:y"); ok {
		t.Error("FAIL [S18] a tombstoned node gave a vector")
	}
	if _, ok := e.ActiveVector("s:none"); ok {
		t.Error("FAIL [S18] an unknown node gave a vector")
	}
}
