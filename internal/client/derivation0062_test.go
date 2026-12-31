package client

// 0062 row RC41: a stored tool whose schema has not changed is re-derived once after the derivation changes, and
// LLM-hydrated intelligence is kept.

import (
	"context"
	"crypto/sha256"
	"fmt"
	"log/slog"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const (
	derivServer   = "atlas"
	derivStale    = derivServer + ":lookup"
	derivSentinel = derivServer + ":zz_sentinel" // sorts last: hydrated after every other tool of the sync
)

// derivProbe records log messages and closes done when the sentinel tool has been hydrated.
type derivProbe struct {
	slog.Handler
	mu   sync.Mutex
	msgs []string
	once sync.Once
	done chan struct{}
}

func (p *derivProbe) Enabled(context.Context, slog.Level) bool { return true }

func (p *derivProbe) Handle(_ context.Context, r slog.Record) error {
	p.mu.Lock()
	p.msgs = append(p.msgs, r.Message)
	p.mu.Unlock()
	if r.Message == "sync: static hydrated tool intelligence" || r.Message == "sync: marked tool for LLM hydration" {
		r.Attrs(func(a slog.Attr) bool {
			if a.Key == "urn" && a.Value.String() == derivSentinel {
				p.once.Do(func() { close(p.done) })
			}
			return true
		})
	}
	return nil
}

func (p *derivProbe) logged(msg string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()
	return slices.Contains(p.msgs, msg)
}

func derivTools() *mcp.ListToolsResult {
	tool := func(name string) *mcp.Tool {
		return &mcp.Tool{
			Name: name, Description: "Looks a memory fixture up",
			InputSchema: map[string]any{
				"type": "object", "required": []any{"q"},
				"properties": map[string]any{"q": map[string]any{"type": "string"}},
			},
		}
	}
	return &mcp.ListToolsResult{Tools: []*mcp.Tool{tool("lookup"), tool("zz_sentinel")}}
}

func TestStaleDerivationRehydrates(t *testing.T) {
	for _, leg := range []struct {
		name  string
		llm   bool
		stale db.ToolIntelligence
	}{
		{name: "static intelligence is re-derived", stale: db.ToolIntelligence{
			AnalysisStatus: "hydrated:v3", NegativeTriggers: []string{"zzstale phrase"},
		}},
		{name: "LLM intelligence is kept", llm: true, stale: db.ToolIntelligence{
			AnalysisStatus: "hydrated", SyntheticIntents: []string{"zzllm intent"},
			LexicalTokens: []string{"zzllm"}, NegativeTriggers: []string{"zzllm trigger"},
		}},
	} {
		t.Run(leg.name, func(t *testing.T) {
			store, err := db.NewStore(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			ctx, cancel := context.WithCancel(context.Background())
			t.Cleanup(func() {
				cancel()
				_ = store.Close()
			})
			sc := config.ServerConfig{Name: derivServer}
			cfg := &config.Config{ManagedServers: []config.ServerConfig{sc}}
			if leg.llm {
				cfg.Intelligence.Provider = "gemini"
				cfg.Intelligence.APIKey = "fixture-key"
			}
			m := NewWarmRegistry(t.TempDir(), store, cfg)

			// The store as an earlier release left it: the same schemas, the old derivation, the old sync hash.
			records, schemas, _ := m.buildSyncBatchRecords(sc, derivTools(), nil)
			oldHash := sha256.New()
			for _, rec := range records { // lookup, then zz_sentinel: URN order
				oldHash.Write([]byte(rec.SchemaHash))
			}
			old := *records[0]
			old.Category = "memory"
			old.Intent = "zzstale synonym"
			if err := store.BatchSaveTools([]*db.ToolRecord{&old}, schemas); err != nil {
				t.Fatal(err)
			}
			store.SaveServerSyncHash(derivServer, fmt.Sprintf("%x", oldHash.Sum(nil)))
			stale := leg.stale
			stale.SchemaHash = old.SchemaHash
			if err := store.SaveIntelligence(derivStale, &stale); err != nil {
				t.Fatal(err)
			}

			probe := &derivProbe{Handler: slog.DiscardHandler, done: make(chan struct{})}
			prev := slog.Default()
			slog.SetDefault(slog.New(probe))
			t.Cleanup(func() { slog.SetDefault(prev) })

			if _, err := m.parseAndSaveTools(ctx, sc, &SubServer{Name: derivServer, Status: StatusReady}, derivTools()); err != nil {
				t.Fatal(err)
			}
			if probe.logged("sync: tool list unchanged, skipping purge+save") {
				t.Fatal("FAIL [RC41] the sync skipped an unchanged schema: the old derivation stays stored")
			}
			<-probe.done

			got, err := store.GetTool(derivStale)
			if err != nil {
				t.Fatal(err)
			}
			if got.Category != "plugin" {
				t.Errorf("FAIL [RC41] category %q, want the re-derived %q", got.Category, "plugin")
			}
			if want := m.extractIntent("lookup", "Looks a memory fixture up"); got.Intent != want {
				t.Errorf("FAIL [RC41] intent %q, want the re-derived %q", got.Intent, want)
			}
			intel, err := store.GetIntelligence(derivStale)
			if err != nil {
				t.Fatal(err)
			}
			if leg.llm {
				if !reflect.DeepEqual(*intel, stale) {
					t.Errorf("FAIL [RC41] LLM intelligence changed: %+v, want %+v", *intel, stale)
				}
				return
			}
			if want := generateNegativeTriggers("lookup", "plugin"); !reflect.DeepEqual(intel.NegativeTriggers, want) {
				t.Errorf("FAIL [RC41] negative triggers %q, want the re-derived %q", intel.NegativeTriggers, want)
			}
			if intel.AnalysisStatus != "hydrated:v4" {
				t.Errorf("FAIL [RC41] analysis status %q, want %q", intel.AnalysisStatus, "hydrated:v4")
			}
		})
	}
}
