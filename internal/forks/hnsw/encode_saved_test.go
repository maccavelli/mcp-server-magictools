package hnsw

import (
	"path/filepath"
	"testing"
)

// TestSavedGraph_RoundTrip saves a graph with Save and reloads it with
// LoadSavedGraph: the reloaded graph has the same size and dimensions and finds
// the same nearest key.
func TestSavedGraph_RoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "graph.bin")

	fresh, err := LoadSavedGraph[string](path)
	if err != nil {
		t.Fatalf("LoadSavedGraph on a new path: %v", err)
	}
	if fresh.Len() != 0 {
		t.Fatalf("a new path must load an empty graph, got %d nodes", fresh.Len())
	}

	fresh.Add(
		Node[string]{Key: "x", Value: []float32{1, 0, 0}},
		Node[string]{Key: "y", Value: []float32{0, 1, 0}},
		Node[string]{Key: "z", Value: []float32{0, 0, 1}},
	)
	if err := fresh.Save(); err != nil {
		t.Fatalf("Save: %v", err)
	}

	loaded, err := LoadSavedGraph[string](path)
	if err != nil {
		t.Fatalf("LoadSavedGraph on a saved path: %v", err)
	}
	if loaded.Path != path {
		t.Errorf("Path = %q, want %q", loaded.Path, path)
	}
	if got, want := loaded.Len(), fresh.Len(); got != want {
		t.Fatalf("Len = %d, want %d", got, want)
	}
	if got, want := loaded.Dims(), fresh.Dims(); got != want {
		t.Fatalf("Dims = %d, want %d", got, want)
	}

	near := []float32{0.1, 0.9, 0}
	want := fresh.Search(near, 1)
	got := loaded.Search(near, 1)
	if len(got) != 1 || len(want) != 1 {
		t.Fatalf("Search returned %d and %d nodes, want 1 each", len(got), len(want))
	}
	if got[0].Key != want[0].Key || got[0].Key != "y" {
		t.Errorf("nearest key = %q (before save %q), want %q", got[0].Key, want[0].Key, "y")
	}
}
