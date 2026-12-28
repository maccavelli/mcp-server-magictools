package orchestrator_test

import (
	"context"
	json "encoding/json/v2"
	"log/slog"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/query"
	"github.com/maccavelli/mcp-server-magictools/fleet/orchestrator"
)

const intentCanary = "canary-intent-5be21d"

// fileSink keeps every record a host sink (the log file's stand-in) is given.
type fileSink struct {
	mu   sync.Mutex
	recs [][]byte
}

func (s *fileSink) Name() string { return "file" }
func (s *fileSink) Write(_ context.Context, rs []cssa.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range rs {
		b, err := rs[i].Encode()
		if err != nil {
			return err
		}
		s.recs = append(s.recs, b)
	}
	return nil
}
func (s *fileSink) Close(context.Context) error { return nil }

// TestIntentContextNeverLoggedThroughInject is row K10's carry ruling, the
// half that drives Inject and Middleware (the PLAN's CS3 pass 1, deviation 1:
// row X3 keeps fleet/orchestrator out of fleet/cssa's tests). With a CSSA log
// handler as the process logger, a canary intent_context goes through Inject
// in a handler and through Middleware on a live session, and the host logs an
// attribute so keyed; the canary reaches neither the engine's rings nor its
// host sink, while the signal still carries it in _meta.
func TestIntentContextNeverLoggedThroughInject(t *testing.T) {
	sink := &fileSink{}
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc", ServiceVersion: "1.0.0"},
		Root: t.TempDir(), Sinks: []cssa.Sink{sink}, CloseTimeout: 5 * time.Second})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = e.Close() })
	prev := slog.Default()
	slog.SetDefault(logs.NewLogger(e, cssa.Scope{Name: "host"}, logs.HandlerOptions{}))
	t.Cleanup(func() { slog.SetDefault(prev) })

	session := searchServer(t, func(context.Context, *mcp.ToolRequest, searchInput) (*p.CallToolResult, any, error) {
		r := textResult(t, "hit")
		if err := orchestrator.Inject(r, orchestrator.Signal{Success: true, Confidence: 1, IntentContext: intentCanary, Category: "search"}); err != nil {
			return nil, nil, err
		}
		return r, nil, nil
	})
	result, err := session.CallTool(deadline(t), "search", map[string]any{"query": "q"})
	if err != nil {
		t.Fatal(err)
	}
	if v := mustDecodeV2(t, result); v.IntentContext != intentCanary {
		t.Fatalf("FAIL the signal lost its intent_context: %+v", v)
	}
	slog.Info("tool call", "intent_context", intentCanary, "keep", "visible")

	reader := query.NewReader(e)
	var stored []string
	for _, ch := range []string{query.ChannelLogs, query.ChannelDefault} {
		page, err := reader.Records(t.Context(), query.RecordsQuery{Channel: ch, Limit: 500})
		if err != nil {
			t.Fatal(err)
		}
		for _, r := range page.Records {
			b, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			stored = append(stored, string(b))
		}
	}
	_ = e.Close()
	visible := false
	for _, s := range stored {
		if strings.Contains(s, intentCanary) {
			t.Errorf("FAIL a ring record carries the canary: %s", s)
		}
		visible = visible || strings.Contains(s, "visible")
	}
	if !visible {
		t.Error("FAIL the host's log record was not stored: the scan is vacuous")
	}
	sink.mu.Lock()
	defer sink.mu.Unlock()
	if len(sink.recs) == 0 {
		t.Error("FAIL the host sink received nothing: the scan is vacuous")
	}
	for _, b := range sink.recs {
		if strings.Contains(string(b), intentCanary) {
			t.Errorf("FAIL the host sink carries the canary: %s", b)
		}
	}
}
