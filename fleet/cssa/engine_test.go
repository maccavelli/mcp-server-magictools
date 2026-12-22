package cssa_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

func TestDenyListDimensionsExempt(t *testing.T) {
	e := newEngine(t, nil)
	registerBasics(t, e)
	r := logRec(9, "x")
	r.Attributes = cssa.Attributes{cssa.String("auth_token", "v"), cssa.String("tool", "keep"), cssa.Int64("request.body", 1)}
	if err := e.Emit(ctx, r); err != nil {
		t.Fatal(err)
	}
	logs := ringRecords(t, e, core.ChannelLogs)
	if a := logs[0].Attributes; len(a) != 1 || a[0].Key != "tool" || logs[0].Log.DroppedAttributes != 2 {
		t.Errorf("deny list: attributes %+v, dropped %d", a, logs[0].Log.DroppedAttributes)
	}
	// A descriptor dimension named token survives: dimensions are exempt.
	if err := e.Emit(ctx, sumRec(1, t0.Add(-time.Second), t0, cssa.String("token", "in"))); err != nil {
		t.Fatal(err)
	}
	m := ringRecords(t, e, core.ChannelDefault)[0].Metric
	if len(m.Attributes) != 1 || m.Attributes[0].Key != "token" {
		t.Errorf("dimension named token dropped: %+v", m.Attributes)
	}
}

func TestStructuredTruncation(t *testing.T) {
	e := newEngine(t, nil)
	// The body is cut at a UTF-8 boundary, structured.
	body := strings.Repeat("é", 10000) // 20,000 bytes
	if err := e.Emit(ctx, logRec(9, body)); err != nil {
		t.Fatal(err)
	}
	// The worst case: 32 attributes of 256 control characters each.
	var attrs cssa.Attributes
	for i := range 32 {
		attrs = append(attrs, cssa.String("a"+strings.Repeat("x", i), strings.Repeat("\x01", 256)))
	}
	w := logRec(9, "short")
	w.Attributes = attrs
	w.Log.Error = &cssa.ErrorInfo{Type: "e", Message: strings.Repeat("\x02", 4096)}
	if err := e.Emit(ctx, w); err != nil {
		t.Fatal(err)
	}
	logs := ringRecords(t, e, core.ChannelLogs)
	for i, r := range logs {
		b, _ := r.Encode()
		if len(b) > cssa.MaxRecordBytes {
			t.Errorf("record %d encodes to %d bytes", i, len(b))
		}
	}
	first := logs[0].Log
	if !first.Truncated || first.OriginalLength != 20000 || !utf8Valid(first.Body) || len(first.Body) == 0 {
		t.Errorf("body truncation: truncated=%v original=%d valid=%v len=%d", first.Truncated, first.OriginalLength, utf8Valid(first.Body), len(first.Body))
	}
	worst := logs[1]
	if worst.Log.DroppedAttributes == 0 || len(worst.Attributes) == 32 {
		t.Errorf("worst case: %d attributes kept, %d dropped", len(worst.Attributes), worst.Log.DroppedAttributes)
	}
	if worst.Log.DroppedAttributes+len(worst.Attributes) != 32 {
		t.Errorf("dropped %d + kept %d != 32", worst.Log.DroppedAttributes, len(worst.Attributes))
	}
	if worst.Log.Error == nil || len(worst.Log.Error.Message) > cssa.MaxErrorMessage {
		t.Errorf("error message not bounded")
	}
	// Attributes beyond 32 are dropped and counted.
	var many cssa.Attributes
	for i := range 40 {
		many = append(many, cssa.Int64("k"+strings.Repeat("y", i), 1))
	}
	m := logRec(9, "x")
	m.Attributes = many
	_ = e.Emit(ctx, m)
	last := ringRecords(t, e, core.ChannelLogs)[2]
	if len(last.Attributes) != 32 || last.Log.DroppedAttributes != 8 {
		t.Errorf("40 attributes: kept %d, dropped %d", len(last.Attributes), last.Log.DroppedAttributes)
	}
}

func utf8Valid(s string) bool { return strings.ToValidUTF8(s, "\uFFFD") == s }

func TestStalledSinkIsolation(t *testing.T) {
	stall := &memSink{t: t, name: "stalled", block: make(chan struct{})}
	good := &memSink{t: t, name: "good"}
	e := newEngine(t, func(o *cssa.Options) {
		o.Sinks = []cssa.Sink{stall, good}
		o.Sizes.SinkQueue = 50
		o.Sizes.SinkDeadline = 50 * time.Millisecond
	})
	runCtx, cancel := context.WithCancel(ctx)
	done := make(chan error, 1)
	go func() { done <- e.Run(runCtx) }()
	emitted := make(chan struct{})
	go func() {
		for i := range 500 {
			_ = e.Emit(ctx, logRec(9, "n"+strings.Repeat("x", i%7)))
			for len(good.records()) != i+1 {
				time.Sleep(10 * time.Microsecond) // the good sink keeps up while the other stalls
			}
		}
		close(emitted)
	}()
	<-emitted // the caller was never blocked by the stalled sink
	h := e.Health()
	if h.Queues["sink:stalled"].Dropped == 0 || h.Dropped["log/INFO"] == 0 {
		t.Errorf("stalled sink drops not counted: %+v", h)
	}
	if h.Queues["sink:good"].Dropped != 0 {
		t.Errorf("good sink dropped records: %+v", h.Queues["sink:good"])
	}
	close(stall.block)
	cancel()
	if err := <-done; err != nil {
		t.Fatalf("Run: %v", err)
	}
}

func TestLogStormReservations(t *testing.T) {
	stall := &memSink{t: t, name: "stalled", block: make(chan struct{})}
	e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{stall}; o.Sizes.SinkQueue = 100 })
	// Not running: the queue fills. INFO stops at the reserved share.
	for range 200 {
		_ = e.Emit(ctx, logRec(9, "info"))
	}
	for range 5 {
		_ = e.Emit(ctx, logRec(17, "error"))
	}
	ev := cssa.Record{Time: t0, Scope: cssa.Scope{Name: "test"}, Kind: cssa.KindSpan, TraceID: strings.Repeat("ab", 16), SpanID: "0123456789abcdef",
		Span: &cssa.SpanBody{Name: "op", SpanKind: "client", Start: t0, End: t0, Status: "ok"}}
	_ = e.Emit(ctx, ev)
	h := e.Health()
	q := h.Queues["sink:stalled"]
	if q.Depth != 95 {
		t.Errorf("queue depth %d, want 90 INFO + 5 ERROR", q.Depth)
	}
	if h.Dropped["log/INFO"] != 110 || h.Dropped["log/ERROR"] != 0 || h.Dropped["span"] != 1 {
		t.Errorf("drops per kind and severity: %v", h.Dropped)
	}
	// The ring's error partition keeps ERROR records too (row R3).
	if n := len(ringRecords(t, e, core.ChannelLogs)); n != 205 {
		t.Errorf("ring holds %d log records", n)
	}
	close(stall.block)
}

func TestCardinalityCapsEngine(t *testing.T) {
	e := newEngine(t, func(o *cssa.Options) { o.Sizes.MaxSeries = 3; o.Sizes.MaxEntities = 2 })
	registerBasics(t, e)
	for i := range 3 {
		if err := e.Emit(ctx, sumRec(1, t0.Add(-time.Second), t0, cssa.String("tool", string(rune('a'+i))))); err != nil {
			t.Fatal(err)
		}
	}
	wantCode(t, "series over the cap", e.Emit(ctx, sumRec(1, t0.Add(-time.Second), t0, cssa.String("tool", "z"))), cssa.ErrInvalid, cssa.CodeCardinality)
	for _, k := range []string{"a", "b"} {
		if err := e.Emit(ctx, stRec(k, 1, t0, `{"peer":"a","status":"connected"}`)); err != nil {
			t.Fatal(err)
		}
	}
	wantCode(t, "entity over the cap", e.Emit(ctx, stRec("c", 1, t0, `{"peer":"a","status":"connected"}`)), cssa.ErrInvalid, cssa.CodeCardinality)
	s := e.Stores(core.Mint())
	if s.Windows.Overflow() != 1 || s.State.Overflow() != 1 {
		t.Errorf("overflow counted %d series, %d entities", s.Windows.Overflow(), s.State.Overflow())
	}
}

// orderSink records the order of writes and closes against a shared log.
type orderSink struct {
	name string
	log  *[]string
	mu   *sync.Mutex
	shut bool
	late int
}

func (s *orderSink) Name() string { return s.name }
func (s *orderSink) Write(_ context.Context, rs []cssa.Record) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, r := range rs {
		if s.shut {
			s.late++
		}
		if r.Log != nil {
			*s.log = append(*s.log, "write:"+r.Log.Body)
		}
	}
	return nil
}
func (s *orderSink) Close(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.shut = true
	*s.log = append(*s.log, "close:"+s.name)
	return nil
}

// stallSink blocks its first Write until released, ignoring the write's
// context, and records any write that lands after its Close.
type stallSink struct {
	entered, release, closedCh chan struct{}
	once, closeOnce            sync.Once
	mu                         sync.Mutex
	closed                     bool
	writes, late, closes       int
}

func newStallSink() *stallSink {
	return &stallSink{entered: make(chan struct{}), release: make(chan struct{}), closedCh: make(chan struct{})}
}

func (s *stallSink) Name() string { return "stalled" }
func (s *stallSink) Write(_ context.Context, rs []cssa.Record) error {
	s.once.Do(func() { close(s.entered) })
	<-s.release
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		s.late += len(rs)
	}
	s.writes += len(rs)
	return nil
}
func (s *stallSink) Close(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.closes++
	s.closeOnce.Do(func() { close(s.closedCh) })
	return nil
}

// waitFor fails the test if ch is not closed within a minute; the bound
// only stops a hung test, it decides nothing.
func waitFor(t *testing.T, what string, ch <-chan struct{}) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(time.Minute):
		t.Fatalf("FAIL %s never happened", what)
	}
}

// testShutdownStalledSink is row X2 with a stalled sink (finding I3): when
// the Shutdown context ends, the queue is dropped and counted, Close waits
// for the in-flight write, and nothing is written after Close.
func testShutdownStalledSink(t *testing.T) {
	s := newStallSink()
	e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{s} })
	done := make(chan error, 1)
	go func() { done <- e.Run(ctx) }()
	if err := e.Emit(ctx, logRec(9, "first")); err != nil {
		t.Fatal(err)
	}
	waitFor(t, "the first write", s.entered)
	for range 20 {
		if err := e.Emit(ctx, logRec(9, "queued")); err != nil {
			t.Fatal(err)
		}
	}
	expired, cancel := context.WithCancel(ctx)
	cancel()
	if err := e.Shutdown(expired); !errors.Is(err, cssa.ErrUnavailable) {
		t.Errorf("FAIL Shutdown past its deadline: %v, want ErrUnavailable", err)
	}
	s.mu.Lock()
	early := s.closed
	s.mu.Unlock()
	if early {
		t.Errorf("FAIL the sink was closed while its write was in flight")
	}
	if q := e.Health().Queues["sink:stalled"]; q.Dropped != 20 || q.Depth != 0 {
		t.Errorf("FAIL abandoned queue: depth %d, dropped %d; want 0 and 20", q.Depth, q.Dropped)
	}
	close(s.release)
	waitFor(t, "the sink's Close", s.closedCh)
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.late != 0 || s.writes != 1 || s.closes != 1 {
		t.Errorf("FAIL %d records written after Close, %d written in all, %d Close calls; want 0, 1 and 1", s.late, s.writes, s.closes)
	}
	if err := <-done; err != nil {
		t.Errorf("Run: %v", err)
	}
}

func TestShutdownOrdering(t *testing.T) {
	t.Run("stalled sink", testShutdownStalledSink)
	var log []string
	var mu sync.Mutex
	sink := &orderSink{name: "file", log: &log, mu: &mu}
	e := newEngine(t, func(o *cssa.Options) { o.Sinks = []cssa.Sink{sink} })
	done := make(chan error, 1)
	go func() { done <- e.Run(ctx) }()
	for { // Run has claimed the engine once its instance directory exists
		if _, err := os.Stat(filepath.Join(e.Stores(core.Mint()).InstanceDir, "VERSION")); err == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	var order []string
	e.OnShutdown("first", func(context.Context) error {
		order = append(order, "first")
		return e.Emit(ctx, logRec(9, "flusher-first"))
	})
	e.OnShutdown("second", func(context.Context) error {
		order = append(order, "second")
		if err := e.Emit(ctx, logRec(9, "flusher-second")); err != nil {
			t.Errorf("FAIL a flusher's log was refused: %v", err)
		}
		return nil
	})
	e.OnShutdown("slow", func(c context.Context) error { <-c.Done(); return c.Err() })
	if err := e.Shutdown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatalf("Run after Shutdown: %v", err)
	}
	if strings.Join(order, ",") != "second,first" {
		t.Errorf("flushers ran %v, want LIFO", order)
	}
	if err := e.Emit(ctx, logRec(9, "late")); !errors.Is(err, cssa.ErrClosed) {
		t.Errorf("late Emit: %v, want ErrClosed", err)
	}
	if e.Health().ClosedEmits != 1 {
		t.Errorf("late Emit not counted")
	}
	mu.Lock()
	defer mu.Unlock()
	joined := strings.Join(log, " ")
	if !strings.Contains(joined, "write:flusher-second") || !strings.Contains(joined, "write:flusher-first") {
		t.Errorf("flusher logs lost: %s", joined)
	}
	if !strings.Contains(joined, "timed out") {
		t.Errorf("the slow flusher's timeout was not reported before the sink closed: %s", joined)
	}
	if log[len(log)-1] != "close:file" {
		t.Errorf("sink closed before the last write: %s", joined)
	}
	if sink.late != 0 {
		t.Errorf("FAIL %d records written after the sink closed", sink.late)
	}
}

func TestEngineLifecycle(t *testing.T) {
	e := newEngine(t, nil)
	// Emit before Run is queued.
	if err := e.Emit(ctx, logRec(9, "early")); err != nil {
		t.Fatalf("Emit before Run: %v", err)
	}
	// Two concurrent Runs: exactly one returns ErrRunning at once.
	runCtx, cancel := context.WithCancel(ctx)
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- e.Run(runCtx) }()
	}
	if err := <-results; !errors.Is(err, cssa.ErrRunning) {
		t.Fatalf("second concurrent Run: %v, want ErrRunning", err)
	}
	cancel() // cancelling Run's context starts Shutdown
	if err := <-results; err != nil {
		t.Fatalf("Run after cancel: %v", err)
	}
	if err := e.Run(ctx); !errors.Is(err, cssa.ErrClosed) {
		t.Errorf("Run after Shutdown: %v, want ErrClosed", err)
	}
	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := e.Close(); err != nil {
				t.Errorf("concurrent Close: %v", err)
			}
		}()
	}
	wg.Wait()
	if logs := ringRecords(t, e, core.ChannelLogs); len(logs) == 0 || logs[0].Log.Body != "early" {
		t.Errorf("early record lost")
	}
}

func TestEngineDefaultRoot(t *testing.T) {
	// Every test that resolves CSSA's default root sets the fourteen
	// variables to t.TempDir() values (K3).
	dir := t.TempDir()
	for _, v := range []string{"TMPDIR", "HOME", "USERPROFILE", "XDG_CACHE_HOME", "XDG_CONFIG_HOME", "XDG_RUNTIME_DIR",
		"LOCALAPPDATA", "APPDATA", "TMP", "TEMP", "MCP_MAGIC_TOOLS_PIPE_NAME", "MCP_MAGIC_TOOLS_CONFIG_DIR", "MCP_MAGIC_TOOLS_DB_PATH"} {
		t.Setenv(v, filepath.Join(dir, strings.ToLower(v)))
	}
	t.Setenv("MCP_MAGIC_TOOLS_CONFIG", filepath.Join(dir, "cfg", "config.yaml"))
	e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Clock: newFakeClock()})
	if err != nil {
		t.Fatal(err)
	}
	defer e.Close()
	cache, _ := os.UserCacheDir()
	if want := filepath.Join(cache, "mcp-test", "cssa"); e.Root() != want || !strings.HasPrefix(e.Root(), dir) {
		t.Errorf("root %q, want %q under the temporary directory", e.Root(), want)
	}
}

func TestNewRejectsInstanceID(t *testing.T) {
	_, err := cssa.New(cssa.Options{Namespace: "n", Service: cssa.Source{ServiceName: "s", InstanceID: "0123456789abcdef0123456789abcdef"}, Root: t.TempDir()})
	if !errors.Is(err, cssa.ErrInvalid) {
		t.Errorf("caller InstanceID: %v", err)
	}
	e := newEngine(t, nil)
	if id := e.Source().InstanceID; len(id) != 32 {
		t.Errorf("InstanceID %q", id)
	}
}

func TestRestartStartsEmpty(t *testing.T) {
	root := t.TempDir()
	mk := func() *cssa.Engine {
		e, err := cssa.New(cssa.Options{Namespace: "mcp-test", Service: cssa.Source{ServiceName: "svc"}, Root: root, Clock: newFakeClock()})
		if err != nil {
			t.Fatal(err)
		}
		return e
	}
	a := mk()
	registerBasics(t, a)
	_ = a.Emit(ctx, logRec(9, "before"))
	_ = a.Emit(ctx, sumRec(5, t0.Add(-time.Second), t0))
	_ = a.Emit(ctx, stRec("p", 1, t0, `{"peer":"a","status":"connected"}`))
	gen := a.Stores(core.Mint()).Generation
	ran := make(chan error, 1)
	go func() { ran <- a.Run(ctx) }()
	for { // Run has claimed the engine once its instance directory exists
		if _, err := os.Stat(filepath.Join(a.Stores(core.Mint()).InstanceDir, "VERSION")); err == nil {
			break
		}
		time.Sleep(time.Millisecond)
	}
	if err := a.Close(); err != nil {
		t.Fatal(err)
	}
	if err := <-ran; err != nil {
		t.Fatalf("Run: %v", err)
	}
	b := mk()
	defer b.Close()
	s := b.Stores(core.Mint())
	if s.Generation == gen || b.Source().InstanceID == a.Source().InstanceID {
		t.Error("restart kept the generation or the instance")
	}
	if len(ringRecords(t, b, core.ChannelLogs)) != 0 || len(ringRecords(t, b, core.ChannelDefault)) != 0 ||
		len(s.State.List(t0)) != 0 || len(s.Windows.Keys()) != 0 {
		t.Error("a restarted engine is not empty")
	}
	if entries, _ := os.ReadDir(filepath.Join(root, "instances")); len(entries) != 0 {
		t.Errorf("instance directories left behind: %d", len(entries))
	}
	if _, ok := b.Descriptor("svc.requests"); ok {
		t.Error("catalog restored across a restart")
	}
}
