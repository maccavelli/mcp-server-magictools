package client

import (
	"maps"
	"slices"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
)

func TestIntentRoutingSnapshotCacheRatio(t *testing.T) {
	telemetry.SearchMetrics.AlignCacheHits.Store(8)
	telemetry.SearchMetrics.AlignCacheMisses.Store(2)
	telemetry.SearchMetrics.TotalSearches.Store(100)
	telemetry.SearchMetrics.TotalLatencyMs.Store(500)

	snap := intentRoutingSnapshot(100)
	ratio, ok := snap["cache_hit_ratio"].(float64)
	if !ok {
		t.Fatalf("cache_hit_ratio missing or wrong type")
	}
	if ratio != 0.8 {
		t.Fatalf("expected 0.8 cache ratio, got %v", ratio)
	}
	avg, ok := snap["avg_latency_ms"].(float64)
	if !ok || avg != 5 {
		t.Fatalf("expected avg latency 5, got %v", avg)
	}
}

func TestSearchIndexSnapshotFields(t *testing.T) {
	snap := searchIndexSnapshot("/data/db", 12.5, 133, 120)
	if snap["index_path"] != "/data/db" {
		t.Fatalf("unexpected index_path: %v", snap["index_path"])
	}
	if snap["bleve_doc_count"] != int64(133) {
		t.Fatalf("unexpected bleve_doc_count: %v", snap["bleve_doc_count"])
	}
	if snap["hnsw_node_count"] != 120 {
		t.Fatalf("unexpected hnsw_node_count: %v", snap["hnsw_node_count"])
	}
}

func TestSearchSnapshotFromMetricsIncludesLastQuery(t *testing.T) {
	telemetry.SearchMetrics.LastQueryTrace.Store(&telemetry.SearchQueryTrace{
		Query:        "atlas metrics",
		FusionWinner: "vector",
		FastPath:     "urn",
	})
	block := searchSnapshotFromMetrics("Hybrid (α=0.50)", "Hybrid (α=0.50)", []string{"a:1"}, []string{"a:2"})
	last, ok := block["last_query"].(map[string]any)
	if !ok {
		t.Fatal("expected last_query block")
	}
	if last["query"] != "atlas metrics" {
		t.Fatalf("unexpected query: %v", last["query"])
	}
}

// 0062 rows RC44 and RC45: attachSearchSnapshots stores the search index's inventory under search_index.
func TestAttachSearchSnapshotsWritesSearchIndexKey(t *testing.T) {
	snapshot := map[string]any{}
	attachSearchSnapshots(snapshot, &WarmRegistry{})
	block, ok := snapshot["search_index"].(map[string]any)
	if !ok {
		t.Fatalf("FAIL [RC45] no search_index block; snapshot keys %q", slices.Sorted(maps.Keys(snapshot)))
	}
	if block["index_path"] != "unknown" {
		t.Errorf("FAIL [RC45] search_index.index_path = %v, want unknown (no DBPath configured)", block["index_path"])
	}
}

// 0062 row RC16: the snapshot carries the orchestrator's database alone; no child is polled for another.
func TestSnapshotDatabasesHoldOnlyOrchestrator(t *testing.T) {
	dbs, ok := buildBaseSnapshot(snapshotContext{}, nil, nil)["databases"].(map[string]any)
	if !ok {
		t.Fatal("FAIL [RC16] databases missing")
	}
	want := []string{"is_healing", "magictools", "sync_out_of_sync"}
	if got := slices.Sorted(maps.Keys(dbs)); !slices.Equal(got, want) {
		t.Errorf("FAIL [RC16] databases keys %q, want %q", got, want)
	}
}
