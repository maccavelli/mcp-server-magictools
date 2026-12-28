// Package cssamcp is CSSA's go-mcp-lib adapter (0046-MADR sections 5 and 13):
// the observation middleware that records each tool call's server span and
// rpc.server.* metrics, W3C trace context taken from a tools/call's params
// _meta, and the get_internal_logs tool over a query.Reader.
//
// It is the only fleet/cssa package that imports go-mcp-lib (row X3). It
// calls only what go-mcp-lib v0.1.0 already has: Server.Observation and its
// "already installed" error, result _meta, and tool registration (row Y7).
package cssamcp

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	json "encoding/json/v2"
	"errors"
	"regexp"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/metric"
)

// methodToolsCall is the one method the middleware records.
const methodToolsCall = "tools/call"

// metaTraceparent is the unprefixed W3C Trace Context key of params _meta
// (MCP SEP-414; owner ruling Q8). tracestate travels beside it on the
// gateway's outbound call (row T1, CS4); a span record has no member for it.
const metaTraceparent = "traceparent"

// The bounded outcomes of a tool call (section 13; A.3's outcome values).
const (
	outcomeOK            = "ok"
	outcomeToolError     = "tool_error"
	outcomeProtocolError = "protocol_error"
	outcomeCancelled     = "cancelled"
)

// scope is the instrumentation scope of the records this package emits.
var scope = cssa.Scope{Name: "cssa.mcp"}

// traceparentPattern is the W3C traceparent of version 00: version, trace ID,
// parent span ID and flags, lowercase hex.
var traceparentPattern = regexp.MustCompile(`^00-([0-9a-f]{32})-([0-9a-f]{16})-([0-9a-f]{2})$`)

// traceContext is the trace a tool call's span joins.
type traceContext struct {
	traceID, parentSpanID, flags string
}

// allZero reports whether a hex identifier is all zeros, which W3C forbids.
func allZero(s string) bool {
	for i := range len(s) {
		if s[i] != '0' {
			return false
		}
	}
	return true
}

// inboundTrace returns the valid traceparent carried in a tools/call's params
// _meta, unprefixed. An absent, malformed or all-zero value reports false, so
// the call starts a new trace; it never fails the call (section 13).
func inboundTrace(request mcp.Request) (traceContext, bool) {
	params, ok := request.Parameters().(*p.CallToolRequestParams)
	if !ok || params == nil {
		return traceContext{}, false
	}
	raw, ok := params.Meta.Additional[metaTraceparent]
	if !ok {
		return traceContext{}, false
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return traceContext{}, false
	}
	m := traceparentPattern.FindStringSubmatch(value)
	if len(m) != 4 || allZero(m[1]) || allZero(m[2]) {
		return traceContext{}, false
	}
	return traceContext{traceID: m[1], parentSpanID: m[2], flags: m[3]}, true
}

// newID returns n random bytes as lowercase hex, never all zeros.
func newID(n int) string {
	b := make([]byte, n)
	for {
		_, _ = rand.Read(b)
		if s := hex.EncodeToString(b); !allZero(s) {
			return s
		}
	}
}

// toolName is a tools/call's tool, or "" when the request carries none.
func toolName(request mcp.Request) string {
	if params, ok := request.Parameters().(*p.CallToolRequestParams); ok && params != nil {
		return params.Name
	}
	return ""
}

// outcomeOf classifies a finished call (section 13): cancelled when its
// context ended, a protocol error for any other error (a gate,
// authentication or admission rejection included), a tool error for an
// isError result, else ok.
func outcomeOf(ctx context.Context, result any, err error) string {
	switch {
	case err != nil && (ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)):
		return outcomeCancelled
	case err != nil:
		return outcomeProtocolError
	}
	if r, ok := result.(*p.CallToolResult); ok && r != nil {
		if failed, _ := r.IsError.Get(); failed {
			return outcomeToolError
		}
	}
	return outcomeOK
}

// recorder records tool calls into one engine.
type recorder struct {
	e        *cssa.Engine
	now      func() time.Time
	requests *metric.Int64Counter
	duration *metric.Histogram
	// refused counts spans the engine refused.
	refused atomic.Int64
}

func newRecorder(e *cssa.Engine) (*recorder, error) {
	if e == nil {
		return nil, errors.New("cssamcp: engine is required")
	}
	st := e.Stores(core.Mint())
	m := metric.NewMeter(e, scope)
	requests, err := m.Int64Counter("rpc.server.requests")
	if err != nil {
		return nil, err
	}
	duration, err := m.Histogram("rpc.server.duration")
	if err != nil {
		return nil, err
	}
	return &recorder{e: e, now: st.Now, requests: requests, duration: duration}, nil
}

// spanNameMax is the most bytes of a span name (A.1's 256-byte string cap).
const spanNameMax = 256

// cutName cuts a span name to at most spanNameMax bytes at the last UTF-8
// rune start, so a long multi-byte tool name never leaves a partial rune that
// the json/v2 encoder refuses ("jsontext: invalid UTF-8") in a sink or an
// export batch (CS3 pass 2, the pass 1 review).
func cutName(name string) string {
	if len(name) <= spanNameMax {
		return name
	}
	cut := spanNameMax
	for cut > 0 && !utf8.RuneStart(name[cut]) {
		cut--
	}
	return name[:cut]
}

// record emits the call's completed server span and counts it.
func (r *recorder) record(ctx context.Context, tool, outcome string, tc traceContext, start, end time.Time) {
	attrs := []cssa.Attribute{cssa.String("tool", tool), cssa.String("outcome", outcome)}
	seconds := end.Sub(start).Seconds()
	r.requests.Add(ctx, 1, attrs...)
	r.duration.Record(ctx, seconds, attrs...)
	status := "ok"
	if outcome != outcomeOK {
		status = "error"
	}
	name := "tools/call"
	if tool != "" {
		name += " " + tool
	}
	name = cutName(name)
	err := r.e.Emit(ctx, cssa.Record{
		Time: end, Scope: scope, Kind: cssa.KindSpan,
		TraceID: tc.traceID, SpanID: newID(8), ParentSpanID: tc.parentSpanID, TraceFlags: tc.flags,
		Attributes: cssa.Attributes(attrs),
		Span:       &cssa.SpanBody{Name: name, SpanKind: "server", Start: start, End: end, DurationSeconds: seconds, Status: status},
	})
	if err != nil {
		// A span the engine refuses (closed, or over a cap) never fails the
		// call; it is counted here.
		r.refused.Add(1)
	}
}

// middleware is the observation layer: it surrounds next and records every
// tools/call, whatever rejected or answered it.
func (r *recorder) middleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, request mcp.Request) (any, error) {
		if method != methodToolsCall || request == nil {
			return next(ctx, method, request)
		}
		tc, ok := inboundTrace(request)
		if !ok {
			tc = traceContext{traceID: newID(16)}
		}
		start := r.now()
		result, err := next(ctx, method, request)
		end := r.now()
		if end.Before(start) {
			end = start
		}
		r.record(ctx, toolName(request), outcomeOf(ctx, result, err), tc, start, end)
		return result, err
	}
}

// Install installs CSSA's observation middleware in s's observation slot,
// which surrounds every user-visible operation, rejections by the gate,
// authentication and admission included, recording into e. It never replaces
// an installed observer: it returns go-mcp-lib's error. A host that already
// uses the slot composes with Wrap instead.
func Install(s *mcp.Server, e *cssa.Engine) error {
	if s == nil {
		return errors.New("cssamcp: server is required")
	}
	r, err := newRecorder(e)
	if err != nil {
		return err
	}
	return s.Observation(r.middleware)
}

// Wrap returns the same middleware, recording into e, composed in front of
// next, a host's own observer (nil means none). A nil engine records nothing
// and returns next, or a pass-through when next is nil.
func Wrap(e *cssa.Engine, next mcp.Middleware) mcp.Middleware {
	r, err := newRecorder(e)
	if err != nil {
		if next != nil {
			return next
		}
		return func(h mcp.MethodHandler) mcp.MethodHandler { return h }
	}
	return func(h mcp.MethodHandler) mcp.MethodHandler {
		if next != nil {
			h = next(h)
		}
		return r.middleware(h)
	}
}
