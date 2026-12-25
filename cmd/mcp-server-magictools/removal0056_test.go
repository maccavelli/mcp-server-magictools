package main

import (
	"context"
	"os"
	"path/filepath"
	"sort"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/handler"
	"github.com/maccavelli/mcp-server-magictools/internal/intelligence"
	"github.com/maccavelli/mcp-server-magictools/internal/llm"
	"github.com/maccavelli/mcp-server-magictools/internal/prompt_registry"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// This file is on 0056 D43's exclusion list: it may name what the removal
// deleted.

// TestPromptsCapabilityAdvertised pins 0056 D3, D22 and D37: with the
// pipeline-start prompt and RegisterPrompts gone, a server built from the
// ServerOptions run uses still advertises the prompts capability, and
// prompts/list returns exactly the downstream prompts the cache holds.
func TestPromptsCapabilityAdvertised(t *testing.T) {
	ctx := context.Background()

	// A downstream server with two prompts fills the cache the way a sync does.
	down := mcp.NewServer(&mcp.Implementation{Name: "down", Version: "0"}, nil)
	for _, name := range []string{"alpha", "beta"} {
		down.AddPrompt(&mcp.Prompt{Name: name}, func(context.Context, *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			return &mcp.GetPromptResult{}, nil
		})
	}
	dct, dst := mcp.NewInMemoryTransports()
	dss, err := down.Connect(ctx, dst, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dss.Close() })
	dcs, err := mcp.NewClient(&mcp.Implementation{Name: "magictools", Version: "0"}, nil).Connect(ctx, dct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = dcs.Close() })

	h := newRemovalTestHandler(t)
	h.PromptCache = prompt_registry.NewCache(nil)
	h.PromptCache.Refresh(ctx, "down", dcs)

	s := mcp.NewServer(&mcp.Implementation{Name: "mcp-server-magictools", Version: "test"}, newServerOptions(nil))
	h.Register(s)
	ct, st := mcp.NewInMemoryTransports()
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = ss.Close() })
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c", Version: "0"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cs.Close() })

	ir := cs.InitializeResult()
	if ir == nil || ir.Capabilities == nil || ir.Capabilities.Prompts == nil {
		t.Fatalf("initialize does not advertise the prompts capability: %+v", ir)
	}

	res, err := cs.ListPrompts(ctx, nil)
	if err != nil {
		t.Fatalf("prompts/list: %v", err)
	}
	var got []string
	for _, p := range res.Prompts {
		got = append(got, p.Name)
	}
	sort.Strings(got)
	want := []string{"down:alpha", "down:beta"}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("prompts/list = %v, want exactly %v", got, want)
	}
	for _, name := range got {
		if name == "pipeline-start" {
			t.Fatal("prompts/list still names pipeline-start")
		}
	}
}

// TestHydratorDaemonGetsGlobalToolTracker pins 0056 D48's wiring: the daemon
// runHydratorDaemon starts is handed a calibration source, and that source
// reads telemetry.GlobalToolTracker. A nil source would stop calibration with
// no error; another tracker would calibrate from counts no dispatch feeds.
func TestHydratorDaemonGetsGlobalToolTracker(t *testing.T) {
	var (
		started bool
		source  intelligence.ToolStatsSource
	)
	prev := startHydratorDaemon
	startHydratorDaemon = func(_ context.Context, _ *db.Store, _ *config.Config, stats intelligence.ToolStatsSource, _ <-chan struct{}, _ *llm.Pool) {
		started, source = true, stats
	}
	t.Cleanup(func() { startHydratorDaemon = prev })

	(&OrchestratorApp{egCtx: context.Background()}).runHydratorDaemon()
	if !started {
		t.Fatal("runHydratorDaemon did not start the daemon")
	}
	if source == nil {
		t.Fatal("the daemon's calibration source is nil: calibration would never run")
	}

	// A probe URN no server owns: one dispatch error recorded on the global tracker.
	probe := "zz-0056-d48-probe:" + t.Name()
	telemetry.GlobalToolTracker.Record(probe, 1, true)
	m, ok := source()[probe]
	if !ok || m.Calls != 1 || m.Faults != 1 {
		t.Fatalf("the daemon's calibration source does not read telemetry.GlobalToolTracker: probe %q = %+v (present %v), want 1 call, 1 fault", probe, m, ok)
	}
}

func newRemovalTestHandler(t *testing.T) *handler.OrchestratorHandler {
	t.Helper()
	dir := t.TempDir()
	store, err := db.NewStore(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	pids := filepath.Join(dir, "pids")
	if err := os.MkdirAll(pids, 0o755); err != nil {
		t.Fatal(err)
	}
	cfg := &config.Config{
		ManagedServers:    []config.ServerConfig{{Name: "test-server", Command: "true"}},
		MaxResponseTokens: 1000,
		ScoreFusionAlpha:  0.5,
		SessionLRUSize:    30,
		PRFConfidenceSkip: 0.7,
		AlignMaxResults:   5,
	}
	return handler.NewHandler(store, client.NewWarmRegistry(pids, store, cfg), cfg)
}
