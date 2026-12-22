package logs_test

import (
	"context"
	"log/slog"
	"runtime"
	"testing"
	"time"
	"weak"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
)

// collected reports whether the engine w points at is garbage collected
// after a few cycles.
func collected(w weak.Pointer[cssa.Engine]) bool {
	for range 10 {
		runtime.GC()
		if w.Value() == nil {
			return true
		}
	}
	return false
}

// engineWithHandler builds an engine, makes a handler on it before or after
// its Shutdown, closes it, and returns only a weak pointer, so nothing in the
// test keeps the engine reachable.
func engineWithHandler(t *testing.T, after bool) weak.Pointer[cssa.Engine] {
	t.Helper()
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"},
		Root: t.TempDir(), Clock: newFakeClock(), CloseTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	if !after {
		_ = logs.NewHandler(e, cssa.Scope{Name: "before"}, logs.HandlerOptions{})
	}
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if after {
		_ = logs.NewHandler(e, cssa.Scope{Name: "after"}, logs.HandlerOptions{})
	}
	return weak.Make(e)
}

// TestHandlerAfterShutdownDoesNotPin is row X7 (record pass 14): a handler
// made during or after Shutdown leaves nothing that keeps the closed engine
// reachable; the control, a handler made before, leaves nothing either.
func TestHandlerAfterShutdownDoesNotPin(t *testing.T) {
	if w := engineWithHandler(t, false); !collected(w) {
		t.Errorf("FAIL control: an engine with a handler made before Shutdown is still reachable after it")
	}
	if w := engineWithHandler(t, true); !collected(w) {
		t.Errorf("FAIL a handler made after Shutdown keeps the closed engine reachable (row X7)")
	}
	// AddCollector after Shutdown adds nothing and returns nil (row X7).
	e := newEngine(t, newFakeClock(), nil)
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if rm := e.AddCollector(core.Mint(), nopCollector{}); rm != nil {
		t.Errorf("FAIL AddCollector after Shutdown added a collector")
	}
}

// nopCollector collects nothing.
type nopCollector struct{}

func (nopCollector) Collect(context.Context, time.Time) []cssa.Record { return nil }

// TestHandlerScopeVersion is row L22 (record pass 14; owner ruling "Section
// 4: typed Scope (Recommended)"): the handler takes a cssa.Scope, and every
// record it emits carries the scope's name and version, through NewHandler
// and NewLogger alike.
func TestHandlerScopeVersion(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	scope := cssa.Scope{Name: "svc.store", Version: "2.4.1"}
	logs.NewLogger(e, scope, logs.HandlerOptions{}).Info("from the logger")
	h := logs.NewHandler(e, scope, logs.HandlerOptions{AddSource: true})
	h2 := h.WithGroup("g").WithAttrs([]slog.Attr{slog.String("k", "v")})
	slog.New(h2).Warn("from a derived handler")
	recs := ringRecords(t, e, "logs")
	if len(recs) != 2 {
		t.Fatalf("FAIL %d log records, want 2", len(recs))
	}
	for _, r := range recs {
		if r.Scope != scope {
			t.Errorf("FAIL record %q has scope %+v, want %+v", r.Log.Body, r.Scope, scope)
		}
	}
}
