package main

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync/atomic"
	"testing"

	"golang.org/x/sync/errgroup"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/handler"
	"github.com/maccavelli/mcp-server-magictools/internal/intelligence"
	"github.com/maccavelli/mcp-server-magictools/internal/llm"
	"github.com/maccavelli/mcp-server-magictools/internal/prompt_registry"
	"github.com/maccavelli/mcp-server-magictools/internal/telemetry"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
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

// TestLegacyVectorSweepStartsAfterBoot pins where 0056 D41's HNSW half starts
// (owner ruling 2026-12-26, "Run it in the background after boot"; PLAN
// deviation 13). Parsing the package's non-test files: NewOrchestratorApp,
// which runs before the server answers, calls no part of the sweep; the one
// call of SweepLegacyVectorNodes is legacyVectorSweep's; the one call of
// legacyVectorSweep is in startLegacyVectorSweep; and the one call of
// startLegacyVectorSweep is in executeBootSequence, after IsSynced.Store(true).
func TestLegacyVectorSweepStartsAfterBoot(t *testing.T) {
	fset := token.NewFileSet()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	type site struct {
		fn  string // enclosing function, "" at package level
		pos token.Pos
	}
	calls := map[string][]site{}
	var syncedAt token.Pos
	for _, ent := range entries {
		name := ent.Name()
		if ent.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, name, nil, parser.SkipObjectResolution)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range f.Decls {
			fn := ""
			if fd, ok := decl.(*ast.FuncDecl); ok {
				fn = fd.Name.Name
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				switch fun := call.Fun.(type) {
				case *ast.Ident:
					calls[fun.Name] = append(calls[fun.Name], site{fn, call.Pos()})
				case *ast.SelectorExpr:
					calls[fun.Sel.Name] = append(calls[fun.Sel.Name], site{fn, call.Pos()})
					if inner, ok := fun.X.(*ast.SelectorExpr); ok && fn == "executeBootSequence" &&
						fun.Sel.Name == "Store" && inner.Sel.Name == "IsSynced" && len(call.Args) == 1 {
						if arg, ok := call.Args[0].(*ast.Ident); ok && arg.Name == "true" && syncedAt == token.NoPos {
							syncedAt = call.Pos()
						}
					}
				}
				return true
			})
		}
	}

	for _, name := range []string{"SweepLegacyVectorNodes", "legacyVectorSweep", "startLegacyVectorSweep"} {
		for _, c := range calls[name] {
			if c.fn == "NewOrchestratorApp" {
				t.Errorf("NewOrchestratorApp calls %s at %s: the sweep would run before the server answers", name, fset.Position(c.pos))
			}
		}
	}
	want := map[string]string{
		"SweepLegacyVectorNodes": "",
		"legacyVectorSweep":      "startLegacyVectorSweep",
		"startLegacyVectorSweep": "executeBootSequence",
	}
	for name, fn := range want {
		got := calls[name]
		if len(got) != 1 || got[0].fn != fn {
			var where []string
			for _, c := range got {
				where = append(where, fmt.Sprintf("%q at %s", c.fn, fset.Position(c.pos)))
			}
			t.Errorf("calls of %s = %v, want exactly one, in %q", name, where, fn)
		}
	}
	if syncedAt == token.NoPos {
		t.Fatal("executeBootSequence has no IsSynced.Store(true)")
	}
	if got := calls["startLegacyVectorSweep"]; len(got) == 1 && got[0].pos < syncedAt {
		t.Errorf("startLegacyVectorSweep is called at %s, before IsSynced.Store(true) at %s: before the server answers",
			fset.Position(got[0].pos), fset.Position(syncedAt))
	}
}

// goroutineID returns the running goroutine's number from its stack header.
func goroutineID() string {
	buf := make([]byte, 64)
	buf = buf[:runtime.Stack(buf, false)]
	if f := strings.Fields(string(buf)); len(f) >= 2 {
		return f[1]
	}
	return ""
}

// newSweepTestApp returns an app with only the errgroup and its context, the
// part startLegacyVectorSweep uses, and the cancel of that context.
func newSweepTestApp(t *testing.T) (*OrchestratorApp, *errgroup.Group, context.CancelFunc) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	eg, egCtx := errgroup.WithContext(ctx)
	return &OrchestratorApp{eg: eg, egCtx: egCtx}, eg, cancel
}

// replaceLegacyVectorSweep puts fake in legacyVectorSweep's place for the test.
func replaceLegacyVectorSweep(t *testing.T, fake func(context.Context, *db.Store, *vector.Engine)) {
	t.Helper()
	prev := legacyVectorSweep
	legacyVectorSweep = fake
	t.Cleanup(func() { legacyVectorSweep = prev })
}

// TestLegacyVectorSweepDoesNotBlockServing pins that the sweep runs off its
// caller's goroutine (PLAN deviation 13): with a fake sweep that blocks until
// released, startLegacyVectorSweep returns, and a server built as run builds it
// answers tools/list while the sweep is still running. The fake returns at
// once when it finds itself on the caller's goroutine, so a synchronous start
// fails the test instead of hanging it.
func TestLegacyVectorSweepDoesNotBlockServing(t *testing.T) {
	caller := goroutineID()
	entered := make(chan string, 1)
	release := make(chan struct{})
	var finished atomic.Bool
	replaceLegacyVectorSweep(t, func(ctx context.Context, _ *db.Store, _ *vector.Engine) {
		id := goroutineID()
		entered <- id
		if id == caller {
			return
		}
		select {
		case <-release:
		case <-ctx.Done():
		}
		finished.Store(true)
	})

	app, eg, _ := newSweepTestApp(t)
	app.startLegacyVectorSweep()
	if id := <-entered; id == caller {
		t.Fatal("startLegacyVectorSweep ran the sweep on its caller's goroutine: the server would wait for it")
	}

	ctx := context.Background()
	h := newRemovalTestHandler(t)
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
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("tools/list while the sweep runs: %v", err)
	}
	if len(res.Tools) == 0 {
		t.Fatal("tools/list while the sweep runs returned no tools")
	}
	if finished.Load() {
		t.Fatal("the blocking fake sweep finished before it was released")
	}

	close(release)
	if err := eg.Wait(); err != nil {
		t.Fatalf("errgroup: %v", err)
	}
	if !finished.Load() {
		t.Fatal("the sweep did not finish once released")
	}
}

// TestLegacyVectorSweepUsesAppContext pins that the app's context bounds the
// sweep (PLAN deviation 13): the context it gets is app.egCtx, which ends
// once shutdown cancels the app.
func TestLegacyVectorSweepUsesAppContext(t *testing.T) {
	var got context.Context
	replaceLegacyVectorSweep(t, func(ctx context.Context, _ *db.Store, _ *vector.Engine) { got = ctx })

	app, eg, cancel := newSweepTestApp(t)
	app.startLegacyVectorSweep()
	cancel()
	if err := eg.Wait(); err != nil {
		t.Fatalf("errgroup: %v", err)
	}
	if got == nil {
		t.Fatal("the sweep was not run")
	}
	if got != app.egCtx {
		t.Fatal("the sweep does not get app.egCtx: shutdown's cancel would not stop it")
	}
	if got.Err() == nil {
		t.Fatal("the sweep's context did not end when the app was cancelled")
	}
}

// TestLegacyVectorSweepPanicRecovered pins that a panic in the sweep is
// recovered and audited as in the other background workers (PLAN deviation
// 13): the errgroup ends with no error and panicAudit logs the worker's name.
func TestLegacyVectorSweepPanicRecovered(t *testing.T) {
	var buf bytes.Buffer
	prevLog := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&buf, nil)))
	t.Cleanup(func() { slog.SetDefault(prevLog) })
	replaceLegacyVectorSweep(t, func(context.Context, *db.Store, *vector.Engine) {
		panic("planted 0056 sweep panic")
	})

	app, eg, _ := newSweepTestApp(t)
	app.startLegacyVectorSweep()
	if err := eg.Wait(); err != nil {
		t.Fatalf("errgroup: %v", err)
	}
	out := buf.String()
	if !strings.Contains(out, "errgroup: panic in background goroutine") || !strings.Contains(out, "func=LegacyVectorSweep") {
		t.Fatalf("panicAudit did not log the sweep's panic; log:\n%s", out)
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
