package cssamcp

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"sync/atomic"
	"testing"
	"unicode/utf8"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// rejectTool is a layer that refuses one tool by name, as an authorization
// or admission policy does, before the handler runs.
func rejectTool(name string) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, request mcp.Request) (any, error) {
			if method == methodToolsCall && toolName(request) == name {
				return nil, errors.New("refused by policy")
			}
			return next(ctx, method, request)
		}
	}
}

var hex32 = regexp.MustCompile(`^[0-9a-f]{32}$`)

// TestToolCallSignals is row T2: from the observation slot, every tool call
// gets one completed server span and the rpc.server.requests and
// rpc.server.duration points, with a bounded outcome: ok, tool_error,
// protocol_error (an authorization or admission rejection, and an unknown
// tool) and cancelled.
func TestToolCallSignals(t *testing.T) {
	r := newRig(t)
	s := newServer(t)
	addTool(t, s, "good", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "fine", false), nil })
	addTool(t, s, "bad", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "broke", true), nil })
	addTool(t, s, "denied", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "never", false), nil })
	addTool(t, s, "busy", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "never", false), nil })
	started := make(chan struct{})
	addTool(t, s, "slow", func(ctx context.Context) (*p.CallToolResult, error) {
		close(started)
		<-ctx.Done()
		return nil, ctx.Err()
	})
	if err := s.Authorize(rejectTool("denied")); err != nil {
		t.Fatal(err)
	}
	if err := s.Admission(rejectTool("busy")); err != nil {
		t.Fatal(err)
	}
	if err := Install(s, r.e); err != nil {
		t.Fatal(err)
	}
	session := connect(t, s)

	want := []struct{ tool, outcome string }{
		{"good", outcomeOK}, {"bad", outcomeToolError}, {"denied", outcomeProtocolError},
		{"busy", outcomeProtocolError}, {"nope", outcomeProtocolError},
	}
	for _, w := range want {
		_, _ = session.CallTool(deadline(t), w.tool, map[string]any{})
		span := r.nextSpan(t)
		if span.Span == nil || span.Span.SpanKind != "server" || attr(span, "tool") != w.tool || attr(span, "outcome") != w.outcome {
			t.Errorf("FAIL %s: span %+v attributes %v, want a server span with outcome %s", w.tool, span.Span, span.Attributes, w.outcome)
		}
		if !hex32.MatchString(span.TraceID) || span.SpanID == "" {
			t.Errorf("FAIL %s: span without a trace: %q %q", w.tool, span.TraceID, span.SpanID)
		}
		if wantStatus := map[bool]string{true: "ok", false: "error"}[w.outcome == outcomeOK]; span.Span != nil && span.Span.Status != wantStatus {
			t.Errorf("FAIL %s: span status %q, want %q", w.tool, span.Span.Status, wantStatus)
		}
	}
	ctx, cancel := context.WithCancel(deadline(t))
	go func() { <-started; cancel() }()
	_, _ = session.CallTool(ctx, "slow", map[string]any{})
	if span := r.nextSpan(t); attr(span, "tool") != "slow" || attr(span, "outcome") != outcomeCancelled {
		t.Errorf("FAIL slow: attributes %v, want outcome cancelled", span.Attributes)
	}
	want = append(want, struct{ tool, outcome string }{"slow", outcomeCancelled})

	recs := r.sample(t)
	for _, w := range want {
		if n := metricValue(recs, "rpc.server.requests", w.tool, w.outcome); n != 1 {
			t.Errorf("FAIL rpc.server.requests{tool=%s,outcome=%s} = %d, want 1", w.tool, w.outcome, n)
		}
		if n := metricValue(recs, "rpc.server.duration", w.tool, w.outcome); n != 1 {
			t.Errorf("FAIL rpc.server.duration{tool=%s,outcome=%s} count = %d, want 1", w.tool, w.outcome, n)
		}
	}
	select {
	case extra := <-r.spans:
		t.Errorf("FAIL an extra span: %+v %v", extra.Span, extra.Attributes)
	default:
	}
}

// TestLongMultiByteToolNameSpan is row T2's span name under A.1's 256-byte
// cap (CS3 pass 2, the pass 1 review): a tool name whose 256th byte falls
// inside a multi-byte rune is cut at the last rune start, so the span stays
// valid UTF-8 and is stored and delivered, never refused by the encoder. A
// short call after it fixes the order: the long call's span must arrive
// first, so no wait decides the outcome.
func TestLongMultiByteToolNameSpan(t *testing.T) {
	r := newRig(t)
	s := newServer(t)
	addTool(t, s, "marker", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "fine", false), nil })
	if err := Install(s, r.e); err != nil {
		t.Fatal(err)
	}
	session := connect(t, s)
	// "tools/call a" is 12 bytes; the 82nd three-byte rune starts at byte 255,
	// so byte 256 falls inside it.
	long := "a" + strings.Repeat("€", 82) + "tail"
	_, _ = session.CallTool(deadline(t), long, map[string]any{})
	_, _ = session.CallTool(deadline(t), "marker", map[string]any{})
	span := r.nextSpan(t)
	if span.Span == nil || attr(span, "tool") == "marker" {
		t.Fatalf("FAIL the long tool name's span was refused; the first span is %+v", span.Span)
	}
	name := span.Span.Name
	if !utf8.ValidString(name) || len(name) > 256 || !strings.HasPrefix("tools/call "+long, name) {
		t.Errorf("FAIL span name %q (%d bytes, valid %v), want a valid rune-boundary prefix of at most 256 bytes", name, len(name), utf8.ValidString(name))
	}
	if len(name) != 255 {
		t.Errorf("FAIL span name is %d bytes, want 255 (the rune across byte 256 dropped whole)", len(name))
	}
	if next := r.nextSpan(t); attr(next, "tool") != "marker" {
		t.Errorf("FAIL the marker span is missing: %+v", next.Span)
	}
}

// TestObservationSlotNotReplaced is rows T2 and Y7: Install never replaces an
// installed observer and returns go-mcp-lib's error; Wrap composes in front
// of a host's observer, and both see each call.
func TestObservationSlotNotReplaced(t *testing.T) {
	r := newRig(t)
	var hostSaw atomic.Int64
	host := func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, request mcp.Request) (any, error) {
			if method == methodToolsCall {
				hostSaw.Add(1)
			}
			return next(ctx, method, request)
		}
	}
	s := newServer(t)
	addTool(t, s, "good", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "fine", false), nil })
	if err := s.Observation(host); err != nil {
		t.Fatal(err)
	}
	err := Install(s, r.e)
	if err == nil || !strings.Contains(err.Error(), "observation already installed") {
		t.Fatalf("FAIL Install over an installed observer: %v, want go-mcp-lib's \"observation already installed\"", err)
	}
	if _, err := connect(t, s).CallTool(deadline(t), "good", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if hostSaw.Load() != 1 {
		t.Errorf("FAIL the host's observer saw %d calls, want 1: it was replaced", hostSaw.Load())
	}
	select {
	case span := <-r.spans:
		t.Errorf("FAIL a span was recorded through a refused Install: %v", span.Attributes)
	default:
	}

	// Install twice: the second is refused, the first stays.
	s2 := newServer(t)
	addTool(t, s2, "good", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "fine", false), nil })
	if err := Install(s2, r.e); err != nil {
		t.Fatal(err)
	}
	if err := Install(s2, r.e); err == nil {
		t.Error("FAIL a second Install was accepted")
	}
	if _, err := connect(t, s2).CallTool(deadline(t), "good", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if span := r.nextSpan(t); attr(span, "tool") != "good" {
		t.Errorf("FAIL the first Install's span: %v", span.Attributes)
	}
	select {
	case span := <-r.spans:
		t.Errorf("FAIL two observers recorded one call: %v", span.Attributes)
	default:
	}

	// Wrap composes with the host's observer.
	s3 := newServer(t)
	addTool(t, s3, "good", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "fine", false), nil })
	if err := s3.Observation(Wrap(r.e, host)); err != nil {
		t.Fatal(err)
	}
	if _, err := connect(t, s3).CallTool(deadline(t), "good", map[string]any{}); err != nil {
		t.Fatal(err)
	}
	if span := r.nextSpan(t); attr(span, "tool") != "good" || attr(span, "outcome") != outcomeOK {
		t.Errorf("FAIL Wrap's span: %v", span.Attributes)
	}
	if hostSaw.Load() != 2 {
		t.Errorf("FAIL the wrapped host observer saw %d calls in all, want 2", hostSaw.Load())
	}
	if err := Install(nil, r.e); err == nil {
		t.Error("FAIL Install accepted a nil server")
	}
	if err := Install(newServer(t), nil); err == nil {
		t.Error("FAIL Install accepted a nil engine")
	}
}

const (
	upTrace = "4bf92f3577b34da6a3ce929d0e0e4736"
	upSpan  = "00f067aa0ba902b7"
)

// TestTraceparentPropagation is rows T1 and S7 (CS3's case): the unprefixed
// traceparent in params _meta puts the tool's server span in the caller's
// trace, as the caller span's child, with its flags; a prefixed key is not
// read; an invalid traceparent starts a new trace and never fails the call.
func TestTraceparentPropagation(t *testing.T) {
	r := newRig(t)
	s := newServer(t)
	addTool(t, s, "good", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "fine", false), nil })
	if err := Install(s, r.e); err != nil {
		t.Fatal(err)
	}
	session := connect(t, s)
	if _, err := callWithMeta(t, session, "good", map[string]string{"traceparent": "00-" + upTrace + "-" + upSpan + "-01", "tracestate": "vendor=x"}); err != nil {
		t.Fatal(err)
	}
	span := r.nextSpan(t)
	if span.TraceID != upTrace || span.ParentSpanID != upSpan || span.TraceFlags != "01" || span.SpanID == upSpan {
		t.Errorf("FAIL the propagated trace: trace %q parent %q flags %q span %q", span.TraceID, span.ParentSpanID, span.TraceFlags, span.SpanID)
	}
	invalid := []map[string]string{
		{"io.github.maccavelli/traceparent": "00-" + upTrace + "-" + upSpan + "-01"},
		{"traceparent": "00-" + strings.ToUpper(upTrace) + "-" + upSpan + "-01"},
		{"traceparent": "00-" + strings.Repeat("0", 32) + "-" + upSpan + "-01"},
		{"traceparent": "00-" + upTrace + "-" + strings.Repeat("0", 16) + "-01"},
		{"traceparent": "ff-" + upTrace + "-" + upSpan + "-01"},
		{"traceparent": "garbage"},
	}
	for _, meta := range invalid {
		result, err := callWithMeta(t, session, "good", meta)
		if err != nil {
			t.Errorf("FAIL %v failed the call: %v", meta, err)
			continue
		}
		if failed, _ := result.IsError.Get(); failed {
			t.Errorf("FAIL %v made the call a tool error", meta)
		}
		span := r.nextSpan(t)
		if span.TraceID == upTrace || span.ParentSpanID != "" || !hex32.MatchString(span.TraceID) || attr(span, "outcome") != outcomeOK {
			t.Errorf("FAIL %v: span trace %q parent %q outcome %q, want a new trace", meta, span.TraceID, span.ParentSpanID, attr(span, "outcome"))
		}
	}
}

// TestInboundTraceContinued is row T1: calls carrying one valid inbound
// traceparent each continue that trace; calls without one each start their
// own.
func TestInboundTraceContinued(t *testing.T) {
	r := newRig(t)
	s := newServer(t)
	addTool(t, s, "good", func(context.Context) (*p.CallToolResult, error) { return okResult(t, "fine", false), nil })
	if err := Install(s, r.e); err != nil {
		t.Fatal(err)
	}
	session := connect(t, s)
	var spans []cssa.Record
	for range 2 {
		if _, err := callWithMeta(t, session, "good", map[string]string{"traceparent": "00-" + upTrace + "-" + upSpan + "-00"}); err != nil {
			t.Fatal(err)
		}
		spans = append(spans, r.nextSpan(t))
	}
	for i, sp := range spans {
		if sp.TraceID != upTrace || sp.ParentSpanID != upSpan || sp.TraceFlags != "00" {
			t.Errorf("FAIL call %d did not continue the inbound trace: %q %q %q", i, sp.TraceID, sp.ParentSpanID, sp.TraceFlags)
		}
	}
	if spans[0].SpanID == spans[1].SpanID {
		t.Errorf("FAIL two calls share span %s", spans[0].SpanID)
	}
	var fresh []string
	for range 2 {
		if _, err := session.CallTool(deadline(t), "good", map[string]any{}); err != nil {
			t.Fatal(err)
		}
		sp := r.nextSpan(t)
		if sp.ParentSpanID != "" || sp.TraceID == upTrace {
			t.Errorf("FAIL a call with no traceparent joined a trace: %q %q", sp.TraceID, sp.ParentSpanID)
		}
		fresh = append(fresh, sp.TraceID)
	}
	if fresh[0] == fresh[1] {
		t.Errorf("FAIL two calls with no traceparent share trace %s", fresh[0])
	}
}
