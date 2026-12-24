package logs_test

import (
	"context"
	"log/slog"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
)

// sampledCounts runs one sampler cycle and returns the last cssa.log.records
// total of each severity. The engine must be running.
func sampledCounts(t *testing.T, e *cssa.Engine, clk *fakeClock) map[string]int64 {
	t.Helper()
	before := e.Health().Samples
	clk.Advance(2 * time.Second)
	// A sample is counted after its records are in the default ring, so
	// nothing below waits on a deadline; the bound only stops a hang.
	for deadline := time.Now().Add(60 * time.Second); e.Health().Samples <= before; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the sampler did not run")
		}
	}
	got := map[string]int64{}
	for _, r := range ringRecords(t, e, core.ChannelDefault) {
		if r.Metric != nil && r.Metric.DescriptorID == "cssa.log.records" {
			got[r.Metric.Attributes[0].Value.Str()] = r.Metric.Sum.Value.I
		}
	}
	return got
}

// TestHandlerPressureFloor is row P9 (record pass 25; owner ruling "Floor in
// logs.Handler"; record pass 26, "Handle checks both"): a direct Handle below
// the handler's own level emits and counts nothing; the engine's pressure
// floor at INFO makes Enabled(DEBUG)
// false on a DEBUG handler made before the floor was set; a direct Handle of
// a DEBUG record emits and counts nothing and takes no seq; a WARN handler
// stays WARN; a DEBUG record through Emit is admitted; cleared, DEBUG is
// admitted again.
func TestHandlerPressureFloor(t *testing.T) {
	clk := newFakeClock()
	e := newEngine(t, clk, nil)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- e.Run(ctx) }()
	defer func() {
		cancel()
		<-done
	}()
	select {
	case <-clk.created:
	case <-time.After(30 * time.Second):
		t.Fatal("the sampler made no timer")
	}
	bg := context.Background()
	h := logs.NewHandler(e, cssa.Scope{Name: "floor"}, logs.HandlerOptions{Level: slog.LevelDebug})
	warn := logs.NewHandler(e, cssa.Scope{Name: "floor"}, logs.HandlerOptions{Level: slog.LevelWarn})
	if !h.Enabled(bg, slog.LevelDebug) {
		t.Fatalf("FAIL control: a DEBUG handler refuses DEBUG with no pressure")
	}
	// Record pass 26 (owner ruling "Handle checks both"): with no pressure
	// floor, a direct Handle of a DEBUG record on a default (INFO) handler
	// emits nothing, is not counted and takes no seq; on the DEBUG handler the
	// same record is admitted.
	def := logs.NewHandler(e, cssa.Scope{Name: "floor"}, logs.HandlerOptions{})
	if err := def.Handle(bg, slog.NewRecord(t0, slog.LevelDebug, "below the handler's level", 0)); err != nil {
		t.Fatalf("FAIL Handle(DEBUG) on a default handler = %v", err)
	}
	if err := h.Handle(bg, slog.NewRecord(t0, slog.LevelDebug, "debug handler", 0)); err != nil {
		t.Fatalf("FAIL Handle(DEBUG) on a DEBUG handler = %v", err)
	}
	floor := e.Stores(core.Mint()).Floor
	floor.SetPressure(cssa.LevelInfoNumber)
	if p := floor.Pressure(); p != cssa.LevelInfoNumber {
		t.Fatalf("FAIL Pressure() = %d after SetPressure(%d)", p, cssa.LevelInfoNumber)
	}
	if h.Enabled(bg, slog.LevelDebug) {
		t.Errorf("FAIL Enabled(DEBUG) on a DEBUG handler under the INFO pressure floor")
	}
	if !h.Enabled(bg, slog.LevelInfo) {
		t.Errorf("FAIL Enabled(INFO) false under the INFO pressure floor")
	}
	if warn.Enabled(bg, slog.LevelInfo) || !warn.Enabled(bg, slog.LevelWarn) {
		t.Errorf("FAIL a WARN handler is not WARN under the INFO pressure floor")
	}
	for _, m := range []struct {
		level slog.Level
		body  string
	}{{slog.LevelInfo, "first"}, {slog.LevelDebug, "floored"}, {slog.LevelInfo, "second"}} {
		if err := h.Handle(bg, slog.NewRecord(t0, m.level, m.body, 0)); err != nil {
			t.Fatalf("FAIL Handle(%s) = %v", m.body, err)
		}
	}
	debug := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "direct"}, Kind: cssa.KindLog,
		Log: &cssa.LogBody{SeverityNumber: cssa.LevelDebugNumber, SeverityText: "DEBUG", Body: "through Emit"}}
	if err := e.Emit(bg, debug); err != nil {
		t.Fatalf("FAIL a DEBUG record through Emit refused: %v", err)
	}
	floor.SetPressure(0)
	if !h.Enabled(bg, slog.LevelDebug) {
		t.Errorf("FAIL Enabled(DEBUG) false after the pressure floor was cleared")
	}
	if err := h.Handle(bg, slog.NewRecord(t0, slog.LevelDebug, "after", 0)); err != nil {
		t.Fatal(err)
	}
	recs := ringRecords(t, e, logsChannel)
	var bodies []string
	for _, r := range recs {
		bodies = append(bodies, r.Log.Body)
	}
	want := []string{"debug handler", "first", "second", "through Emit", "after"}
	if len(bodies) != len(want) {
		t.Fatalf("FAIL the log ring holds %q, want %q", bodies, want)
	}
	for i := range want {
		if bodies[i] != want[i] {
			t.Errorf("FAIL log record %d is %q, want %q (all: %q)", i, bodies[i], want[i], bodies)
		}
		if recs[i].Seq != uint64(i) { //nolint:gosec // G115: a small index
			t.Errorf("FAIL %q has seq %d, want %d: a floored record took a seq", bodies[i], recs[i].Seq, i)
		}
	}
	counts := sampledCounts(t, e, clk)
	if counts["INFO"] != 2 || counts["DEBUG"] != 2 {
		t.Errorf("FAIL cssa.log.records %v, want INFO 2 and DEBUG 2: a floored record counted", counts)
	}
}
