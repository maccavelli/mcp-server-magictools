package intelligence

import (
	"context"
	"math"
	"os"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/llm"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
)

func TestUpdateToolStatus(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "magictools-intel-test")
	defer os.RemoveAll(tmpDir)

	store, err := db.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	tool := &db.ToolRecord{
		URN:        "plugin:foo",
		SchemaHash: "hash123",
	}

	updateToolStatus(store, tool, "failed")

	intel, err := store.GetIntelligence("plugin:foo")
	if err != nil {
		t.Fatal(err)
	}
	if intel == nil {
		t.Fatal("expected intelligence to be stored")
	}
	if intel.AnalysisStatus != "failed" {
		t.Errorf("expected 'failed', got %s", intel.AnalysisStatus)
	}
}

func TestNormalizeProxyScores(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "magictools-intel-test2")
	defer os.RemoveAll(tmpDir)

	store, err := db.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Setup native/non-native records in the store for the normalizer to read
	_ = store.SaveTool(&db.ToolRecord{URN: "p:t1", IsNative: false})
	_ = store.SaveTool(&db.ToolRecord{URN: "p:t2", IsNative: false})
	_ = store.SaveTool(&db.ToolRecord{URN: "p:t3", IsNative: false})
	_ = store.SaveTool(&db.ToolRecord{URN: "p:native", IsNative: true})

	store.SaveIntelligence("p:t1", &db.ToolIntelligence{Metrics: db.ToolMetrics{ProxyReliability: 0.1}})
	store.SaveIntelligence("p:t2", &db.ToolIntelligence{Metrics: db.ToolMetrics{ProxyReliability: 0.5}})
	store.SaveIntelligence("p:t3", &db.ToolIntelligence{Metrics: db.ToolMetrics{ProxyReliability: 0.9}})
	store.SaveIntelligence("p:native", &db.ToolIntelligence{Metrics: db.ToolMetrics{ProxyReliability: 1.5}})

	normalizeProxyScores(store)

	intel1, _ := store.GetIntelligence("p:t1")
	intelNative, _ := store.GetIntelligence("p:native")

	if intel1 != nil && intel1.Metrics.ProxyReliability == 0.1 {
		t.Errorf("expected score to be normalized, but remained 0.1")
	}
	if intelNative != nil && intelNative.Metrics.ProxyReliability != 1.5 {
		t.Errorf("expected native tool to retain 1.5, got %v", intelNative.Metrics.ProxyReliability)
	}
}

func TestProbeLLMUnknown(t *testing.T) {
	cfg := &config.Config{}
	cfg.Intelligence.Provider = "unknown_provider"
	err := probeLLMAvailability(context.Background(), cfg)
	if err == nil {
		t.Error("expected error for unknown provider")
	}
}

func TestInitProvidersUnknown(t *testing.T) {
	cfg := &config.Config{}
	cfg.Intelligence.Provider = "unknown_provider"
	cfg.Intelligence.Model = "fake-model"
	m := initProviders(context.Background(), cfg, nil)
	if len(m) != 0 {
		t.Error("expected empty map for unknown provider")
	}
}

func TestProcessPendingQueue(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "magictools-intel-test3")
	defer os.RemoveAll(tmpDir)

	store, err := db.NewStore(tmpDir)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	cfg := &config.Config{}
	cfg.Intelligence.Provider = "unknown_provider"

	store.PendingHydrations.Store(1)

	// Fast exit test
	RunSweep(context.Background(), store, cfg, nil)
}

func TestRunSweepShortCircuit(t *testing.T) {
	cfg := &config.Config{}
	cfg.Intelligence.Provider = ""

	// Should return instantly
	RunSweep(context.Background(), nil, cfg, nil)

	cfg.Intelligence.Provider = "test"
	cfg.Intelligence.APIKey = "123"

	// With a done context, should exit early
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	RunSweep(ctx, nil, cfg, nil)
}

func TestProcessPendingQueueNative(t *testing.T) {
	tmpDir, _ := os.MkdirTemp("", "magictools-intel-test4")
	defer os.RemoveAll(tmpDir)

	store, _ := db.NewStore(tmpDir)
	defer store.Close()

	cfg := &config.Config{}
	cfg.Intelligence.Provider = "unknown_provider"

	store.PendingHydrations.Store(1)

	tool := &db.ToolRecord{
		URN:      "plugin:native",
		IsNative: true,
	}
	// Manually inject a tool to bypass early return
	_ = store.SaveTool(tool)

	RunSweep(context.Background(), store, cfg, nil)
}

// newCalibrationStore opens a scratch store holding one intel: record per
// entry of scores (0056 D48).
func newCalibrationStore(t *testing.T, scores map[string]float64) *db.Store {
	t.Helper()
	store, err := db.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	for urn, score := range scores {
		if err := store.SaveIntelligence(urn, &db.ToolIntelligence{Metrics: db.ToolMetrics{ProxyReliability: score}}); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

// recordCalls feeds a tracker calls dispatches for urn, the first faults of
// them dispatch errors.
func recordCalls(tracker *telemetry.ToolTracker, urn string, calls, faults int) {
	for i := range calls {
		tracker.Record(urn, 1, i < faults)
	}
}

func storedReliability(t *testing.T, store *db.Store, urn string) float64 {
	t.Helper()
	intel, err := store.GetIntelligence(urn)
	if err != nil || intel == nil {
		t.Fatalf("GetIntelligence(%q) = %v, %v", urn, intel, err)
	}
	return intel.Metrics.ProxyReliability
}

// TestCalibrateFromToolTracker pins D48's formula: 10 calls with 2 dispatch
// errors on a stored 1.0 gives 0.6*1.0 + 0.4*0.8 = 0.92.
func TestCalibrateFromToolTracker(t *testing.T) {
	const urn = serverGoModernizer + ":modernize"
	store := newCalibrationStore(t, map[string]float64{urn: 1.0})
	tracker := &telemetry.ToolTracker{}
	recordCalls(tracker, urn, 10, 2)

	if got := CalibrateReliability(store, tracker.GetAll); got != 1 {
		t.Fatalf("CalibrateReliability calibrated %d tools, want 1", got)
	}
	if got := storedReliability(t, store, urn); math.Abs(got-0.92) > 1e-9 {
		t.Fatalf("ProxyReliability = %v, want 0.92", got)
	}
}

// TestCalibrateColdStart pins D48's cold start: nil inputs, an empty source
// and a tool under three calls write nothing.
func TestCalibrateColdStart(t *testing.T) {
	const urn = serverBrainstorm + ":think"
	store := newCalibrationStore(t, map[string]float64{urn: 1.0})

	if got := CalibrateReliability(nil, (&telemetry.ToolTracker{}).GetAll); got != 0 {
		t.Fatalf("nil store: calibrated %d, want 0", got)
	}
	if got := CalibrateReliability(store, nil); got != 0 {
		t.Fatalf("nil source: calibrated %d, want 0", got)
	}
	empty := &telemetry.ToolTracker{}
	if got := CalibrateReliability(store, empty.GetAll); got != 0 {
		t.Fatalf("empty source: calibrated %d, want 0", got)
	}

	tracker := &telemetry.ToolTracker{}
	recordCalls(tracker, urn, 2, 2)
	if got := CalibrateReliability(store, tracker.GetAll); got != 0 {
		t.Fatalf("2-call tool: calibrated %d, want 0", got)
	}
	if got := storedReliability(t, store, urn); got != 1.0 {
		t.Fatalf("ProxyReliability = %v, want 1.0 unchanged", got)
	}
}

// TestCalibrateSkipsOtherServersAndMissingRecords pins D48's scope: another
// server's tool keeps its score, and a calibration-server tool with no intel:
// record gets none.
func TestCalibrateSkipsOtherServersAndMissingRecords(t *testing.T) {
	const other = "glab:list_issues"
	const missing = serverBrainstorm + ":no_record"
	store := newCalibrationStore(t, map[string]float64{other: 1.0})
	tracker := &telemetry.ToolTracker{}
	recordCalls(tracker, other, 10, 10)
	recordCalls(tracker, missing, 10, 0)

	if got := CalibrateReliability(store, tracker.GetAll); got != 0 {
		t.Fatalf("calibrated %d tools, want 0", got)
	}
	if got := storedReliability(t, store, other); got != 1.0 {
		t.Fatalf("other server's ProxyReliability = %v, want 1.0 unchanged", got)
	}
	if intel, err := store.GetIntelligence(missing); err == nil && intel != nil {
		t.Fatalf("tool with no intel: record gained one: %+v", intel)
	}
}

// TestCalibrateConcurrentWithFlush runs calibration beside dispatch recording
// and FlushMetrics on the same tool; it is run under -race (0056 D48).
func TestCalibrateConcurrentWithFlush(t *testing.T) {
	const urn = serverGoModernizer + ":fmt"
	const rounds = 50
	store := newCalibrationStore(t, map[string]float64{urn: 1.0})
	tracker := &telemetry.ToolTracker{}
	recordCalls(tracker, urn, 3, 0)

	var wg sync.WaitGroup
	wg.Go(func() {
		for i := range rounds {
			tracker.Record(urn, 1, i%3 == 0)
			_ = store.UpdateToolMetrics(urn, i%3 != 0)
			store.FlushMetrics()
		}
	})
	wg.Go(func() {
		for range rounds {
			CalibrateReliability(store, tracker.GetAll)
		}
	})
	wg.Wait()

	if got := storedReliability(t, store, urn); got < 0.5 || got > 2.0 {
		t.Fatalf("ProxyReliability = %v, outside [0.5, 2.0]", got)
	}
}

// TestCalibrateClampsToFloorAndCeiling pins D48's clamp to [0.5, 1.3]: each
// case's unclamped blend falls outside it.
func TestCalibrateClampsToFloorAndCeiling(t *testing.T) {
	cases := []struct {
		name          string
		stored        float64
		calls, faults int
		want          float64 // the unclamped blend is in the comment
	}{
		{"floor", 0.6, 10, 10, 0.5},  // 0.6*0.6 + 0.4*0.0 = 0.36; a write is needed
		{"ceiling", 2.0, 10, 0, 1.3}, // 0.6*2.0 + 0.4*1.0 = 1.6
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			const urn = serverBrainstorm + ":clamp"
			store := newCalibrationStore(t, map[string]float64{urn: tc.stored})
			tracker := &telemetry.ToolTracker{}
			recordCalls(tracker, urn, tc.calls, tc.faults)

			if n := CalibrateReliability(store, tracker.GetAll); n != 1 {
				t.Fatalf("CalibrateReliability calibrated %d tools, want 1", n)
			}
			if got := storedReliability(t, store, urn); math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("ProxyReliability = %v, want %v (stored %v, %d calls, %d faults)", got, tc.want, tc.stored, tc.calls, tc.faults)
			}
		})
	}
}

// TestCalibrateKeepsConcurrentSyncMark pins D50: a sync that saves the tool's
// intel: record between calibration's read and its write is not overwritten.
// The hook does the sync's save on the first attempt only; the conflict makes
// calibration read again and blend the sync's score, keeping its pending mark.
func TestCalibrateKeepsConcurrentSyncMark(t *testing.T) {
	const urn = serverGoModernizer + ":vet"
	store := newCalibrationStore(t, map[string]float64{urn: 1.0})
	tracker := &telemetry.ToolTracker{}
	recordCalls(tracker, urn, 10, 2) // rate 0.8

	var runs atomic.Int32
	hook := func(u string) {
		if u != urn || runs.Add(1) != 1 {
			return
		}
		resynced := &db.ToolIntelligence{AnalysisStatus: "pending", Metrics: db.ToolMetrics{ProxyReliability: 1.2}}
		if err := store.SaveIntelligence(urn, resynced); err != nil {
			t.Errorf("the sync's save: %v", err)
		}
	}
	calibrationReadHook.Store(&hook)
	t.Cleanup(func() { calibrationReadHook.Store(nil) })

	if got := CalibrateReliability(store, tracker.GetAll); got != 1 {
		t.Fatalf("CalibrateReliability calibrated %d tools, want 1", got)
	}
	intel, err := store.GetIntelligence(urn)
	if err != nil || intel == nil {
		t.Fatalf("GetIntelligence(%q) = %v, %v", urn, intel, err)
	}
	if intel.AnalysisStatus != "pending" {
		t.Errorf("AnalysisStatus = %q, want the sync's \"pending\": calibration overwrote the sync's record", intel.AnalysisStatus)
	}
	if want := 0.6*1.2 + 0.4*0.8; math.Abs(intel.Metrics.ProxyReliability-want) > 1e-9 {
		t.Errorf("ProxyReliability = %v, want %v, the blend of the sync's score", intel.Metrics.ProxyReliability, want)
	}
	if n := runs.Load(); n < 2 {
		t.Errorf("the hook ran %d times, want at least 2: calibration did not read again after the sync's save", n)
	}
}

func TestHydrateVectorGraphNilEngine(t *testing.T) {
	hydrateVectorGraph(context.Background(), nil, nil, []*db.ToolRecord{
		{URN: "test:tool"},
	}, nil)
}

func TestApplySemanticAugmentationNilProvider(t *testing.T) {
	cfg := &config.Config{}
	cfg.Intelligence.Provider = "test"

	_, err := applySemanticAugmentation(context.Background(), &db.ToolRecord{}, cfg, map[string]llm.Provider{})
	if err == nil {
		t.Error("expected error for missing provider")
	}
}

func TestRunSweep(t *testing.T) {
	// Call RunSweep with nil dependencies to ensure it bails out cleanly.
	cfg := &config.Config{}
	cfg.Intelligence.Provider = "test"
	cfg.Intelligence.APIKey = "test"
	RunSweep(context.Background(), nil, cfg, nil)
}
