package main

import (
	"strings"
	"testing"
)

func TestDashboardViews(t *testing.T) {
	snapshot := make(map[string]any)
	logs := []string{"test log"}

	// Test all tabs with empty snapshot
	content := buildSummaryTab(snapshot, logs)
	if len(content) == 0 {
		t.Error("buildSummaryTab failed")
	}

	content = buildToolIntelligenceTab(snapshot)
	if len(content) == 0 {
		t.Error("buildToolIntelligenceTab failed")
	}

	content = buildToolAnalyticsTab(snapshot)
	if len(content) == 0 {
		t.Error("buildToolAnalyticsTab failed")
	}

	res := buildSystemBackplaneTab(snapshot)
	if len(res) == 0 {
		t.Error("buildSystemBackplaneTab failed")
	}

	res = buildStorageTab(snapshot)
	if len(res) == 0 {
		t.Error("buildStorageTab failed")
	}

	res = buildLoggingTab(snapshot)
	if len(res) == 0 {
		t.Error("buildLoggingTab failed")
	}

	res = buildTracingTab(snapshot)
	if len(res) == 0 {
		t.Error("buildTracingTab failed")
	}

	res = buildOrchestrationTab(snapshot)
	if len(res) == 0 {
		t.Error("buildOrchestrationTab failed")
	}

	res = buildLLMTab(snapshot)
	if len(res) == 0 {
		t.Error("buildLLMTab failed")
	}
}

// TestTab3HasNoDAGPanel pins 0056 D16, D28 and D39 (j): tab 3 renders none of
// the four removed DAG panels, a stale dag_status key in the snapshot changes
// nothing in its output, and its label carries no "DAG". No card count is
// asserted: 0044's and 0046's tests own the cards.
func TestTab3HasNoDAGPanel(t *testing.T) {
	opt := map[string]any{
		"squeeze_bypass": 3, "squeeze_trunc": 1,
		"hfsc_success": 2, "hfsc_fail": 0, "hfsc_swept": 0, "hfsc_active": 1,
		"cssa_offload": 10, "cssa_sync": 4,
	}
	stale := map[string]any{
		"session_id": "ep-stale", "status": "EXECUTING", "total_nodes": 3, "current_node_index": 1,
		"global_latency": "12ms", "entropy_ratio": 1.7, "mutation_depth": 2, "total_edges": 4, "tree_depth": 2,
		"nodes":       []any{map[string]any{"name": "brainstorm:analyzer", "state": "DONE", "latency": "3ms"}},
		"active_node": map[string]any{"name": "go-modernizer:apply", "bytes_raw": 10, "faults": 2},
	}
	for _, tc := range []struct {
		name     string
		snapshot map[string]any
	}{
		{"empty", map[string]any{}},
		{"options only", map[string]any{"opt_metrics": opt}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			clean := buildOrchestrationTab(tc.snapshot)
			withStale := map[string]any{"dag_status": stale}
			for k, v := range tc.snapshot {
				withStale[k] = v
			}
			got := buildOrchestrationTab(withStale)
			if got != clean {
				t.Errorf("a stale dag_status key changed tab 3's output:\nwith:\n%s\nwithout:\n%s", got, clean)
			}
			for _, heading := range []string{
				"Execution Cascade", "Structural Entropy", "Payload Inspector", "Self-Healing Trajectory",
				"DAG Pipeline Status", "ep-stale", "brainstorm:analyzer",
			} {
				if strings.Contains(got, heading) {
					t.Errorf("tab 3 renders removed DAG content %q:\n%s", heading, got)
				}
			}
		})
	}
	if label := navItems[tabOrchestration]; strings.Contains(label, "DAG") {
		t.Errorf("tab 3 label %q still names the DAG", label)
	}
}
