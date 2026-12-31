package main

// 0062 rows RC16 and RC39: the dashboard renders the orchestrator's database alone, and boot replaces the stored
// trigger set.

import (
	"context"
	"log/slog"
	"maps"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"golang.org/x/sync/errgroup"

	"github.com/maccavelli/mcp-server-magictools/internal/client"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

func TestRenderDatabasesShowsOrchestratorOnly(t *testing.T) {
	only := map[string]any{"magictools": map[string]any{"Hits": 3.0}}
	extra := map[string]any{"magictools": map[string]any{"Hits": 3.0}, "atlas": map[string]any{"db_hits": 9.0}}

	got := renderDatabases(map[string]any{"databases": extra})

	if n := strings.Count(got, " DB ("); n != 1 {
		t.Errorf("FAIL [RC16] %d database cards, want the orchestrator's alone:\n%s", n, got)
	}
	if want := renderDatabases(map[string]any{"databases": only}); got != want {
		t.Errorf("FAIL [RC16] another key under databases changed the rendering:\n%s\nwant:\n%s", got, want)
	}
}

// bootDone is a slog handler that closes done at the boot summary's last figure, which is logged once every task
// the boot sequence started has ended.
type bootDone struct {
	slog.Handler
	once sync.Once
	done chan struct{}
}

func (h *bootDone) Enabled(context.Context, slog.Level) bool { return true }

func (h *bootDone) Handle(_ context.Context, r slog.Record) error {
	if strings.HasPrefix(r.Message, "Boot duration:") {
		h.once.Do(func() { close(h.done) })
	}
	return nil
}

func TestBootReplacesStaleTriggers(t *testing.T) {
	fresh, err := db.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	fresh.PopulateDefaultTriggers()
	want, err := fresh.GetTriggers()
	if err != nil {
		t.Fatal(err)
	}
	if err := fresh.Close(); err != nil {
		t.Fatal(err)
	}

	dir := t.TempDir()
	store, err := db.NewStore(filepath.Join(dir, "db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	for _, kw := range []string{"atlas", "zephyr", "memory", "remember", "context"} {
		if err := store.SaveTrigger(kw, "atlas"); err != nil {
			t.Fatal(err)
		}
	}

	replaceLegacyVectorSweep(t, func(context.Context, *db.Store, *vector.Engine) {})
	done := &bootDone{Handler: slog.DiscardHandler, done: make(chan struct{})}
	prev := slog.Default()
	slog.SetDefault(slog.New(done))
	t.Cleanup(func() { slog.SetDefault(prev) })

	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	eg, egCtx := errgroup.WithContext(ctx)
	cfg := &config.Config{}
	app := &OrchestratorApp{
		cfg: cfg, reg: client.NewWarmRegistry(filepath.Join(dir, "pids"), store, cfg),
		server: mcp.NewServer(&mcp.Implementation{Name: "boot-fixture", Version: "0"}, nil),
		eg:     eg, egCtx: egCtx, hydratorSignal: make(chan struct{}, 1), ProcessStartTime: time.Now(),
	}

	app.executeBootSequence() // no managed server, and no global sync
	if err := eg.Wait(); err != nil {
		t.Fatal(err)
	}
	<-done.done

	got, err := store.GetTriggers()
	if err != nil {
		t.Fatal(err)
	}
	if !maps.Equal(got, want) {
		t.Errorf("FAIL [RC39] triggers after boot %v, want exactly the defaults %v", got, want)
	}
}
