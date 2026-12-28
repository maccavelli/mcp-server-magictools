package cssa_test

import (
	"context"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
)

// intentCanary is the free text a version 2 signal's intent_context carries
// (0046-MADR row K10); it must reach no CSSA output.
const intentCanary = "canary-intent-7f3a9c"

// captureExporter is an exporter that keeps every record it is handed, as an
// exported batch would carry it.
type captureExporter struct {
	mu   sync.Mutex
	recs [][]byte
}

func (x *captureExporter) Start(func(int, string)) {}
func (x *captureExporter) Enqueue(r cssa.Record, _ bool) {
	b, _ := r.Encode()
	x.mu.Lock()
	x.recs = append(x.recs, b)
	x.mu.Unlock()
}
func (x *captureExporter) Drain(context.Context) error { return nil }
func (x *captureExporter) Upstream() (string, time.Time) {
	return "connected", time.Time{}
}
func (x *captureExporter) batches() [][]byte {
	x.mu.Lock()
	defer x.mu.Unlock()
	return append([][]byte(nil), x.recs...)
}

// TestIntentContextNeverLogged is row K10's carry ruling, its attribute half:
// an attribute keyed intent_context, x.intent_context or x_intent_context, at
// any group depth, through the log handler and through Emit, reaches neither
// the ring, a host sink (the log file's stand-in until CS5's file writer), an
// exported batch nor the self-metrics, and each drop is counted. The half that
// drives orchestrator.Inject and Middleware is in fleet/orchestrator's tests,
// since row X3 refuses a fleet package outside fleet/cssa here (the PLAN's CS3
// pass 1, deviation 1).
func TestIntentContextNeverLogged(t *testing.T) {
	sink := &memSink{t: t, name: "file"}
	e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{sink} })
	exp := &captureExporter{}
	if err := e.AttachExporter(core.Mint(), exp); err != nil {
		t.Fatal(err)
	}
	logger := logs.NewLogger(e, cssa.Scope{Name: "test"}, logs.HandlerOptions{})
	logger.Info("call done",
		"intent_context", intentCanary,
		"x_intent_context", intentCanary,
		"keep", "visible")
	logger.WithGroup("x").Info("grouped", "intent_context", intentCanary)
	rec := logRec(9, "direct")
	rec.Attributes = cssa.Attributes{
		cssa.String("intent_context", intentCanary),
		cssa.Group("a", cssa.Group("b", cssa.String("intent_context", intentCanary), cssa.String("y_intent_context", intentCanary))),
		cssa.String("keep", "visible"),
	}
	if err := e.Emit(ctx, rec); err != nil {
		t.Fatal(err)
	}
	dropped := e.Health().DroppedFields
	_ = e.Close()

	scan := func(where string, b []byte) {
		t.Helper()
		if strings.Contains(string(b), intentCanary) {
			t.Errorf("FAIL %s carries the intent_context canary: %s", where, b)
		}
	}
	kept := 0
	for _, ch := range []string{core.ChannelLogs, core.ChannelDefault} {
		for _, r := range ringRecords(t, e, ch) {
			b, _ := r.Encode()
			scan("ring "+ch, b)
			if strings.Contains(string(b), "visible") {
				kept++
			}
		}
	}
	if kept < 2 {
		t.Errorf("FAIL the records carrying the canary were not stored with their other attributes (%d kept)", kept)
	}
	if len(sink.records()) == 0 {
		t.Error("FAIL the host sink received nothing: the scan is vacuous")
	}
	for _, r := range sink.records() {
		b, _ := r.Encode()
		scan("host sink", b)
	}
	if len(exp.batches()) == 0 {
		t.Error("FAIL the exporter received nothing: the scan is vacuous")
	}
	for _, b := range exp.batches() {
		scan("exported record", b)
	}
	if dropped < 6 {
		t.Errorf("FAIL %d dropped attributes counted, want at least 6", dropped)
	}
}
