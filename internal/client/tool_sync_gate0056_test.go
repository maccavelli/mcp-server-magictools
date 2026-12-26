package client

import (
	"context"
	"io"
	"log/slog"
	"sync"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
)

// gateProbe is a slog handler that, at each "boot milestone" record (parseAndSaveTools logs one for its server
// partway through its body), notes how many syncs hold the store's tool-sync gate. No clock: the probe runs on the
// sync's own goroutine, in its body.
type gateProbe struct {
	slog.Handler
	store  *db.Store
	server string
	mu     sync.Mutex
	seen   []int
	msgs   []string
}

func (p *gateProbe) Handle(ctx context.Context, r slog.Record) error {
	p.mu.Lock()
	p.msgs = append(p.msgs, r.Message)
	p.mu.Unlock()
	if r.Message == "boot milestone" {
		forServer := false
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == "server" && a.Value.String() == p.server {
				forServer = true
				return false
			}
			return true
		})
		if forServer {
			p.mu.Lock()
			p.seen = append(p.seen, p.store.ToolSyncsRunning())
			p.mu.Unlock()
		}
	}
	return p.Handler.Handle(ctx, r)
}

func (p *gateProbe) Enabled(context.Context, slog.Level) bool { return true }

func (p *gateProbe) observed() []int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return append([]int(nil), p.seen...)
}

func (p *gateProbe) logged(from int, msg string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, m := range p.msgs[from:] {
		if m == msg {
			return true
		}
	}
	return false
}

func (p *gateProbe) msgCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return len(p.msgs)
}

// TestParseAndSaveToolsHoldsToolSyncGate pins where a sync holds 0056 D41's tool-sync gate (PLAN deviation 14, the
// pass 4 review follow-up): parseAndSaveTools holds it while its body runs and releases it when it returns, on a
// saved list, on an unchanged list (its early return) and on a failed save (its error return).
func TestParseAndSaveToolsHoldsToolSyncGate(t *testing.T) {
	const server = "gate-fixture"
	store, err := db.NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	closed := false
	defer func() {
		if !closed {
			_ = store.Close()
		}
	}()
	registry := NewWarmRegistry(t.TempDir(), store, &config.Config{ManagedServers: []config.ServerConfig{{Name: server}}})
	srv := &SubServer{Name: server, Status: StatusReady}
	sc := config.ServerConfig{Name: server}
	tools := func() *mcp.ListToolsResult {
		return &mcp.ListToolsResult{Tools: []*mcp.Tool{{
			Name: "lookup", Description: "Looks a gate fixture up",
			InputSchema: map[string]any{"type": "object", "properties": map[string]any{"q": map[string]any{"type": "string"}}},
		}}}
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// A fresh handler, not slog.Default()'s: wrapping the default handler and then setting it as the default loops
	// through the log package and deadlocks.
	probe := &gateProbe{Handler: slog.NewTextHandler(io.Discard, nil), store: store, server: server}
	prev := slog.Default()
	slog.SetDefault(slog.New(probe))
	defer slog.SetDefault(prev)

	for _, leg := range []struct {
		name    string
		before  func()
		wantErr bool
		wantLog string // a line the leg's path logs, so the leg is known to take it
	}{
		{name: "saved"},
		{name: "unchanged list (early return)", wantLog: "sync: tool list unchanged, skipping purge+save"},
		{name: "failed save (error return)", before: func() {
			cancel() // the background goroutines a save starts end before the store closes
			if err := store.Close(); err != nil {
				t.Fatalf("Close: %v", err)
			}
			closed = true
		}, wantErr: true},
	} {
		if leg.before != nil {
			leg.before()
		}
		start, msgStart := len(probe.observed()), probe.msgCount()
		_, err := registry.parseAndSaveTools(ctx, sc, srv, tools())
		if (err != nil) != leg.wantErr {
			t.Fatalf("%s: parseAndSaveTools error = %v, want an error %v", leg.name, err, leg.wantErr)
		}
		if leg.wantLog != "" && !probe.logged(msgStart, leg.wantLog) {
			t.Fatalf("%s: parseAndSaveTools did not log %q; the leg did not take its path", leg.name, leg.wantLog)
		}
		seen := probe.observed()[start:]
		if len(seen) == 0 {
			t.Fatalf("%s: the probe never ran inside parseAndSaveTools", leg.name)
		}
		for _, n := range seen {
			if n < 1 {
				t.Errorf("%s: %d syncs held the gate while parseAndSaveTools ran, want at least 1", leg.name, n)
			}
		}
		if n := store.ToolSyncsRunning(); n != 0 {
			t.Errorf("%s: %d syncs still hold the gate after parseAndSaveTools returned, want 0: the orphan pass would never run", leg.name, n)
		}
	}
}
