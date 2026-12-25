package db

import (
	"fmt"
	"testing"
)

// TestPruneSyntheticDocs_CapsGrowth is the BLV-11 regression: synthetic
// (hfsc_trace) documents must be trimmed to the retention cap instead of
// accreting in the Bleve index forever.
func TestPruneSyntheticDocs_CapsGrowth(t *testing.T) {
	si, err := NewSearchIndex(t.TempDir())
	if err != nil {
		t.Fatalf("NewSearchIndex: %v", err)
	}
	defer si.Close()

	for i := range 5 {
		if err := si.IndexHFSCTrace(HFSCTraceDocument{
			ID: fmt.Sprintf("trace-%d", i), Server: "a", ReceivedAt: int64(i + 1),
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Keep 2 → 3 are deleted.
	deleted, err := si.pruneSyntheticDocs(2)
	if err != nil {
		t.Fatalf("pruneSyntheticDocs: %v", err)
	}
	if deleted != 3 {
		t.Errorf("expected 3 deleted, got %d", deleted)
	}

	// Idempotent: now at the cap, a second prune deletes nothing.
	if deleted2, _ := si.pruneSyntheticDocs(2); deleted2 != 0 {
		t.Errorf("expected 0 on second prune, got %d", deleted2)
	}
}
