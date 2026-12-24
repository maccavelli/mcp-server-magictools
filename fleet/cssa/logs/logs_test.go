package logs_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"strconv"
	"sync"
	"testing"
	"testing/slogtest"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/logs"
)

const logsChannel = core.ChannelLogs

// TestHandlerSlogtest is row L1: the handler passes testing/slogtest, with
// and without AddSource (the empty-PC case), groups kept as nested objects.
func TestHandlerSlogtest(t *testing.T) {
	for _, addSource := range []bool{false, true} {
		t.Run("addSource="+strconv.FormatBool(addSource), func(t *testing.T) {
			e := newEngine(t, newFakeClock(), nil)
			h := logs.NewHandler(e, cssa.Scope{Name: "slogtest"}, logs.HandlerOptions{AddSource: addSource})
			results := func() []map[string]any {
				var out []map[string]any
				for _, r := range ringRecords(t, e, logsChannel) {
					out = append(out, toMap(r))
				}
				return out
			}
			if err := slogtest.TestHandler(h, results); err != nil {
				t.Errorf("FAIL slogtest: %v", err)
			}
		})
	}
}

// TestReservedFields is row L1's other half: an attribute named like an
// envelope member never changes the envelope, and a record with a zero time
// has no time member at all.
func TestReservedFields(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	l := slog.New(logs.NewHandler(e, cssa.Scope{Name: "reserved"}, logs.HandlerOptions{}))
	at := time.Date(2026, 12, 20, 13, 14, 15, 0, time.FixedZone("x", 3600))
	h := l.Handler()
	rec := slog.NewRecord(at, slog.LevelWarn, "the body", 0)
	rec.AddAttrs(slog.String("msg", "evil"), slog.String("time", "evil"), slog.String("level", "evil"),
		slog.String("seq", "evil"), slog.String("kind", "evil"), slog.String("scope", "evil"), slog.String("log", "evil"),
		slog.String("name", "evil"), slog.String("severityNumber", "evil"), slog.String("traceId", "evil"))
	if err := h.Handle(context.Background(), rec); err != nil {
		t.Fatal(err)
	}
	if err := h.Handle(context.Background(), slog.NewRecord(time.Time{}, slog.LevelInfo, "no time", 0)); err != nil {
		t.Fatal(err)
	}
	bodies := ringBodies(t, e, logsChannel)
	recs := ringRecords(t, e, logsChannel)
	if len(recs) != 2 {
		t.Fatalf("got %d records, want 2", len(recs))
	}
	r := recs[0]
	if r.Log.Body != "the body" || r.Log.SeverityNumber != 13 || r.Kind != cssa.KindLog || r.Scope.Name != "reserved" ||
		!r.Time.Equal(at) || r.TraceID != "" || r.Seq != 0 {
		t.Errorf("FAIL envelope changed by an attribute: %+v log=%+v", r, r.Log)
	}
	for _, k := range []string{"msg", "time", "level", "seq", "kind", "scope", "log", "name", "severityNumber", "traceId"} {
		if v := attrOf(t, r, k); v.Str() != "evil" {
			t.Errorf("FAIL attribute %q = %q, want kept as an attribute", k, v.Str())
		}
	}
	if !bytes.Contains(bodies[0], []byte(`"time":"2026-12-20T12:14:15Z"`)) {
		t.Errorf("FAIL time not stored as UTC: %s", bodies[0])
	}
	if !recs[1].Time.IsZero() || bytes.Contains(bodies[1], []byte(`"time"`)) {
		t.Errorf("FAIL zero Record.Time stored as %v in %s, want no time member", recs[1].Time, bodies[1])
	}
}

// TestSlogKindConversion is row L10: every slog.Kind, and the out-of-bound
// integers, convert as section 5 says.
func TestSlogKindConversion(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	l := slog.New(logs.NewHandler(e, cssa.Scope{Name: "kinds"}, logs.HandlerOptions{}))
	at := time.Date(2026, 12, 20, 13, 0, 0, 500, time.FixedZone("x", 2*3600))
	l.Info("kinds",
		slog.String("s", "str"), slog.Bool("b", true),
		slog.Int64("i", 42), slog.Int64("imax", cssa.IJSONMax), slog.Int64("ibig", cssa.IJSONMax+1), slog.Int64("ineg", -cssa.IJSONMax-1),
		slog.Uint64("u", 7), slog.Uint64("umax", cssa.IJSONMax), slog.Uint64("ubig", cssa.IJSONMax+1), slog.Uint64("uhuge", math.MaxUint64),
		slog.Float64("f", 1.5), slog.Float64("nan", math.NaN()), slog.Float64("inf", math.Inf(1)),
		slog.Duration("d", 1500*time.Millisecond), slog.Time("t", at),
		slog.Any("err", errors.New("boom")), slog.Any("struct", struct{ A, B int }{1, 2}),
		slog.Group("g", slog.Int("x", 1), slog.Group("h", slog.String("y", "z"))),
		slog.Any("valuer", valuer{}),
	)
	recs := ringRecords(t, e, logsChannel)
	if len(recs) != 1 {
		t.Fatalf("got %d records", len(recs))
	}
	r := recs[0]
	type want struct {
		kind cssa.ValueKind
		str  string
	}
	for key, w := range map[string]want{
		"s": {cssa.KindString, "str"}, "b": {cssa.KindBool, "true"},
		"i": {cssa.KindInt64, "42"}, "imax": {cssa.KindInt64, "9007199254740991"},
		"ibig": {cssa.KindString, "9007199254740992"}, "ineg": {cssa.KindString, "-9007199254740992"},
		"u": {cssa.KindInt64, "7"}, "umax": {cssa.KindInt64, "9007199254740991"},
		"ubig": {cssa.KindString, "9007199254740992"}, "uhuge": {cssa.KindString, "18446744073709551615"},
		"f": {cssa.KindFloat64, "1.5"}, "nan": {cssa.KindString, "NaN"}, "inf": {cssa.KindString, "+Inf"},
		"d": {cssa.KindFloat64, "1.5"}, "t": {cssa.KindString, "2026-12-20T11:00:00.0000005Z"},
		"err": {cssa.KindString, "boom"}, "struct": {cssa.KindString, "{1 2}"},
		"valuer": {cssa.KindString, "resolved"},
	} {
		v := attrOf(t, r, key)
		if v.Kind() != w.kind || v.Str() != w.str {
			t.Errorf("FAIL %s: kind %v text %q, want kind %v text %q", key, v.Kind(), v.Str(), w.kind, w.str)
		}
	}
	g := attrOf(t, r, "g")
	if g.Kind() != cssa.KindGroup || len(g.GroupValue()) != 2 || g.GroupValue()[0].Key != "x" ||
		g.GroupValue()[1].Value.Kind() != cssa.KindGroup || g.GroupValue()[1].Value.GroupValue()[0].Value.Str() != "z" {
		t.Errorf("FAIL group not kept as nested objects: %+v", g)
	}
}

type valuer struct{}

func (valuer) LogValue() slog.Value { return slog.StringValue("resolved") }

// TestSeverityMapping is row L11: clamp(level+9, 1, 24), with TRACE, FATAL and
// custom levels, and the severity text of the number's range.
func TestSeverityMapping(t *testing.T) {
	if logs.LevelTrace != slog.Level(-8) || logs.LevelFatal != slog.Level(12) {
		t.Fatalf("FAIL LevelTrace %d LevelFatal %d, want -8 and 12", logs.LevelTrace, logs.LevelFatal)
	}
	e := newEngine(t, newFakeClock(), nil)
	// A direct Handle is held to the handler's level floor (row P9), so the
	// handler is at the lowest level in the table and every case reaches the
	// mapping (row L11, record pass 26).
	h := logs.NewHandler(e, cssa.Scope{Name: "sev"}, logs.HandlerOptions{Level: slog.Level(math.MinInt)})
	cases := []struct {
		level slog.Level
		num   int
		text  string
	}{
		{logs.LevelTrace, 1, "TRACE"}, {slog.LevelDebug, 5, "DEBUG"}, {slog.LevelInfo, 9, "INFO"}, {slog.LevelWarn, 13, "WARN"},
		{slog.LevelError, 17, "ERROR"}, {logs.LevelFatal, 21, "FATAL"},
		{slog.LevelInfo + 2, 11, "INFO"}, {slog.LevelDebug + 1, 6, "DEBUG"}, {slog.LevelWarn + 3, 16, "WARN"},
		{logs.LevelTrace - 1, 1, "TRACE"}, {logs.LevelFatal + 12, 24, "FATAL"},
		{slog.Level(100), 24, "FATAL"}, {slog.Level(math.MinInt), 1, "TRACE"}, {slog.Level(math.MaxInt), 24, "FATAL"},
	}
	for _, c := range cases {
		if err := h.Handle(context.Background(), slog.NewRecord(t0, c.level, "m", 0)); err != nil {
			t.Fatal(err)
		}
	}
	recs := ringRecords(t, e, logsChannel)
	if len(recs) != len(cases) {
		t.Fatalf("got %d records, want %d", len(recs), len(cases))
	}
	for i, c := range cases {
		if got := recs[i].Log.SeverityNumber; got != c.num {
			t.Errorf("FAIL level %d: severityNumber %d, want %d", c.level, got, c.num)
		}
		if got := recs[i].Log.SeverityText; got != c.text {
			t.Errorf("FAIL level %d: severityText %q, want %q", c.level, got, c.text)
		}
	}
}

// TestHandlerLevelAndEnabled keeps the admission floor: INFO by default, a
// Leveler honoured when it changes.
func TestHandlerLevelAndEnabled(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	def := logs.NewHandler(e, cssa.Scope{Name: "lvl"}, logs.HandlerOptions{})
	if def.Enabled(context.Background(), slog.LevelDebug) || !def.Enabled(context.Background(), slog.LevelInfo) {
		t.Errorf("FAIL default floor is not INFO")
	}
	var lv slog.LevelVar
	lv.Set(slog.LevelError)
	h := logs.NewHandler(e, cssa.Scope{Name: "lvl"}, logs.HandlerOptions{Level: &lv})
	if h.Enabled(context.Background(), slog.LevelWarn) {
		t.Errorf("FAIL WARN enabled under an ERROR floor")
	}
	lv.Set(logs.LevelTrace)
	if !h.Enabled(context.Background(), logs.LevelTrace) {
		t.Errorf("FAIL TRACE not enabled after the floor moved")
	}
}

// TestHandlerPassesThroughPolicy checks the handler adds no producer code of
// its own: redaction and the deny list happen at Emit (rows L2, L9).
func TestHandlerPassesThroughPolicy(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	l := slog.New(logs.NewHandler(e, cssa.Scope{Name: "policy"}, logs.HandlerOptions{}))
	l.Info("Authorization: Bearer abcDEF123456789xyz", "auth_token", "zzz", "note", errors.New("key=Zq8vLm2nPx4w"))
	r := ringRecords(t, e, logsChannel)[0]
	for _, s := range []string{r.Log.Body, attrOf(t, r, "note").Str()} {
		if bytes.Contains([]byte(s), []byte("abcDEF123456789xyz")) || bytes.Contains([]byte(s), []byte("Zq8vLm2nPx4w")) {
			t.Errorf("FAIL secret survived: %q", s)
		}
	}
	if r.Log.DroppedAttributes != 1 || len(r.Attributes) != 1 {
		t.Errorf("FAIL deny-listed attribute kept: dropped=%d attrs=%+v", r.Log.DroppedAttributes, r.Attributes)
	}
}

// TestHandlerInvalidUTF8 keeps a record whose text is not UTF-8: the bytes
// are replaced, the record is not lost to an encoding error.
func TestHandlerInvalidUTF8(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	l := slog.New(logs.NewHandler(e, cssa.Scope{Name: "utf8"}, logs.HandlerOptions{}))
	l.Info("bad \xff body", "k\xfe", "v\xfd", "plain", "x\xffy")
	recs := ringRecords(t, e, logsChannel)
	if len(recs) != 1 {
		t.Fatalf("FAIL a record with invalid UTF-8 was lost: %d records", len(recs))
	}
	if recs[0].Log.Body != "bad \uFFFD body" || attrOf(t, recs[0], "plain").Str() != "x\uFFFDy" {
		t.Errorf("FAIL not replaced: %q %q", recs[0].Log.Body, attrOf(t, recs[0], "plain").Str())
	}
}

// TestHandlerDerivedHandlersDoNotAlias: WithAttrs and WithGroup never write
// into their parent, and concurrent derived loggers never race (-race).
func TestHandlerDerivedHandlersDoNotAlias(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	root := logs.NewHandler(e, cssa.Scope{Name: "alias"}, logs.HandlerOptions{})
	a := root.WithAttrs([]slog.Attr{slog.String("a", "1")})
	b := a.WithAttrs([]slog.Attr{slog.String("b", "2")})
	c := a.WithAttrs([]slog.Attr{slog.String("c", "3")})
	g := a.WithGroup("grp").WithAttrs([]slog.Attr{slog.String("d", "4")})
	var wg sync.WaitGroup
	for _, h := range []slog.Handler{root, a, b, c, g} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 50 {
				_ = h.Handle(context.Background(), slog.NewRecord(t0, slog.LevelInfo, "x", 0))
			}
		}()
	}
	wg.Wait()
	counts := map[string]int{}
	for _, r := range ringRecords(t, e, logsChannel) {
		counts[fmt.Sprint(len(r.Attributes))+":"+firstKeys(r)]++
	}
	want := map[string]int{"0:": 50, "1:a": 50, "2:ab": 50, "2:ac": 50, "2:agrp": 50}
	for k, v := range want {
		if counts[k] != v {
			t.Errorf("FAIL %s: %d records, want %d (all: %v)", k, counts[k], v, counts)
		}
	}
}

func firstKeys(r cssa.Record) string {
	s := ""
	for _, a := range r.Attributes {
		s += a.Key
	}
	return s
}

// TestLogVolumeCounter is row L6: the handler counts every record by
// severity with no producer code, as one cumulative series per severity on
// the engine however many loggers share it, and the sampler emits it.
func TestLogVolumeCounter(t *testing.T) {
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
	one := slog.New(logs.NewHandler(e, cssa.Scope{Name: "vol"}, logs.HandlerOptions{}))
	two := slog.New(logs.NewHandler(e, cssa.Scope{Name: "vol2"}, logs.HandlerOptions{})).With("k", "v")
	one.Info("a")
	one.Info("b")
	two.Info("c")
	one.Warn("d")
	two.Error("e")
	one.Debug("filtered below the floor: not a record")
	clk.Advance(2 * time.Second)
	// One sampler cycle has run when Health counts a sample; its records are
	// in the default ring by then, so nothing below waits on a deadline.
	for deadline := time.Now().Add(60 * time.Second); e.Health().Samples < 1; time.Sleep(time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatal("the sampler did not run")
		}
	}
	got := map[string]int64{}
	for _, r := range ringRecords(t, e, core.ChannelDefault) {
		if r.Metric == nil || r.Metric.DescriptorID != "cssa.log.records" {
			continue
		}
		if len(r.Metric.Attributes) != 1 || r.Metric.Attributes[0].Key != "severity" {
			t.Fatalf("FAIL dimensions %+v, want severity only", r.Metric.Attributes)
		}
		sev := r.Metric.Attributes[0].Value.Str()
		if _, dup := got[sev]; dup {
			t.Fatalf("FAIL two series for severity %s in one sample", sev)
		}
		got[sev] = r.Metric.Sum.Value.I
		if r.Metric.StartTime.After(r.Time) || r.Metric.StartTime.IsZero() {
			t.Errorf("FAIL startTime %v not at or before time %v", r.Metric.StartTime, r.Time)
		}
	}
	want := map[string]int64{"INFO": 3, "WARN": 1, "ERROR": 1}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("FAIL cssa.log.records{severity=%s} = %d, want %d (got %v)", k, got[k], v, got)
		}
	}
	if len(got) != len(want) {
		t.Errorf("FAIL unexpected series: %v", got)
	}
}

// TestHandleAfterClose: a record handed to the handler after the engine's
// Close is refused with ErrClosed, never lost silently.
func TestHandleAfterClose(t *testing.T) {
	e := newEngine(t, newFakeClock(), nil)
	l := slog.New(logs.NewHandler(e, cssa.Scope{Name: "end"}, logs.HandlerOptions{}))
	l.Info("x")
	if err := e.Close(); err != nil {
		t.Fatal(err)
	}
	if err := l.Handler().Handle(context.Background(), slog.NewRecord(t0, slog.LevelInfo, "after", 0)); !errors.Is(err, cssa.ErrClosed) {
		t.Errorf("FAIL Handle after Close = %v, want ErrClosed", err)
	}
}
