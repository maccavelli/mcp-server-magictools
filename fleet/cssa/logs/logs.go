package logs

import (
	"context"
	"fmt"
	"log/slog"
	"math"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

// The levels slog has no name for (row L11): TRACE is four below DEBUG, FATAL
// four above ERROR, so that clamp(level+9, 1, 24) gives the OpenTelemetry
// severity numbers 1 and 21.
const (
	LevelTrace = slog.Level(-8)
	LevelFatal = slog.Level(12)
)

// HandlerOptions configure a Handler (A.7). ReplaceAttr is not offered:
// redaction and reserved-field protection must not be bypassed.
type HandlerOptions struct {
	// Level is the admission floor; nil means INFO.
	Level slog.Leveler
	// AddSource adds a "source" group (function, file, line) to a record
	// that has a program counter.
	AddSource bool
}

// layer is one open group of a handler: its name ("" for the root) and the
// attributes added under it with WithAttrs before the next group opened.
type layer struct {
	name  string
	attrs []cssa.Attribute
}

// Handler is a slog.Handler over an engine. It is immutable after
// construction: WithAttrs and WithGroup copy, so derived handlers and their
// parents are safe for concurrent use.
type Handler struct {
	e         *cssa.Engine
	scope     cssa.Scope
	level     slog.Leveler
	addSource bool
	vol       *volume
	// floor is the engine's admission floor, read on every call (row P9):
	// the pointer, never a copy of its value.
	floor  *core.AdmissionFloor
	layers []layer // never empty: layers[0] is the root
}

// NewHandler returns a handler that emits log records of the given scope on
// e, its name and its version both (section 4; row L22, owner ruling
// "Section 4: typed Scope (Recommended)"). The zero HandlerOptions are the
// defaults.
func NewHandler(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *Handler {
	return &Handler{e: e, scope: scope, level: opts.Level, addSource: opts.AddSource, vol: volumeFor(e),
		floor: e.Stores(core.Mint()).Floor, layers: []layer{{}}}
}

// NewLogger is slog.New(NewHandler(e, scope, opts)).
func NewLogger(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *slog.Logger {
	return slog.New(NewHandler(e, scope, opts))
}

// Enabled reports whether level is at or above the floor in force: the
// quieter of the level floor and the engine's pressure floor (rows P9, P10).
// The level floor is the engine's (0047's dial floor: the configured floor
// from LogExportOptions.InitialFloor, or a dial louder than it) while the
// engine has a log session, and the handler's own (HandlerOptions.Level, INFO
// by default) otherwise.
func (h *Handler) Enabled(_ context.Context, level slog.Level) bool {
	return h.admits(level)
}

// admits is the check Enabled and Handle both make (row P9): level at or above
// the level floor and not below the engine's pressure floor.
func (h *Handler) admits(level slog.Level) bool {
	if lv := h.floor.Level(); lv > 0 {
		return severity(level) >= lv && !h.floored(level)
	}
	floor := slog.LevelInfo
	if h.level != nil {
		floor = h.level.Level()
	}
	return level >= floor && !h.floored(level)
}

// floored reports whether the engine's pressure floor refuses level (row P9).
func (h *Handler) floored(level slog.Level) bool {
	p := h.floor.Pressure()
	return p > 0 && severity(level) < p
}

// severity is row L11's mapping, clamp(level+9, 1, 24), computed without
// overflow for any slog.Level.
func severity(l slog.Level) int {
	switch {
	case l <= slog.Level(cssa.LevelTraceNumber-9):
		return cssa.LevelTraceNumber
	case l >= slog.Level(24-9):
		return 24
	}
	return int(l) + 9
}

// Handle converts r to a cssa.Record and emits it. The record is counted in
// cssa.log.records whether or not the engine accepts it (row L6). Handle
// first makes the same check as Enabled: a record below the handler's level
// floor or the engine's pressure floor is returned nil, emitted and counted
// nowhere, so it takes no seq and needs no gap report (row P9, record pass
// 26: "Handle checks both").
func (h *Handler) Handle(ctx context.Context, r slog.Record) error {
	if !h.admits(r.Level) {
		return nil
	}
	n := severity(r.Level)
	h.vol.count(n)
	rec := cssa.Record{
		Scope: h.scope,
		Kind:  cssa.KindLog,
		Log:   &cssa.LogBody{SeverityNumber: n, SeverityText: cssa.SeverityText(n), Body: validUTF8(r.Message)},
	}
	if !r.Time.IsZero() {
		rec.Time = r.Time.UTC()
	}
	var own []cssa.Attribute
	r.Attrs(func(a slog.Attr) bool {
		own = appendAttr(own, a)
		return true
	})
	rec.Attributes = h.nest(own)
	if h.addSource && r.PC != 0 {
		// At the root, whatever groups are open, as slog's own handlers do.
		rec.Attributes = append(rec.Attributes, sourceAttr(r.PC))
	}
	return h.e.Emit(ctx, rec)
}

// nest places the record's own attributes under the handler's open groups.
// The result shares nothing with the handler.
func (h *Handler) nest(own []cssa.Attribute) cssa.Attributes {
	last := len(h.layers) - 1
	res := append(append(cssa.Attributes(nil), h.layers[last].attrs...), own...)
	for i := last - 1; i >= 0; i-- {
		up := append(cssa.Attributes(nil), h.layers[i].attrs...)
		if len(res) > 0 {
			up = append(up, cssa.Group(h.layers[i+1].name, res...))
		}
		res = up
	}
	return res
}

// WithAttrs returns a handler whose records carry attrs under the groups
// open at this point.
func (h *Handler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var conv []cssa.Attribute
	for _, a := range attrs {
		conv = appendAttr(conv, a)
	}
	if len(conv) == 0 {
		return h
	}
	nh := h.clone()
	last := len(nh.layers) - 1
	nh.layers[last].attrs = append(append([]cssa.Attribute(nil), nh.layers[last].attrs...), conv...)
	return nh
}

// WithGroup returns a handler that nests what follows under name; an empty
// name returns h.
func (h *Handler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	nh := h.clone()
	nh.layers = append(nh.layers, layer{name: validUTF8(name)})
	return nh
}

func (h *Handler) clone() *Handler {
	nh := *h
	nh.layers = append([]layer(nil), h.layers...)
	return &nh
}

var _ slog.Handler = (*Handler)(nil)

// appendAttr converts a to its cssa form and appends it to out. An empty
// Attr and an empty group are ignored, and a group with an empty key is
// inlined, as slog's contract asks.
func appendAttr(out []cssa.Attribute, a slog.Attr) []cssa.Attribute {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return out
	}
	key := validUTF8(a.Key)
	if a.Value.Kind() == slog.KindGroup {
		var inner []cssa.Attribute
		for _, g := range a.Value.Group() {
			inner = appendAttr(inner, g)
		}
		switch {
		case len(inner) == 0:
			return out
		case key == "":
			return append(out, inner...)
		}
		return append(out, cssa.Group(key, inner...))
	}
	return append(out, value(key, a.Value))
}

// value converts one non-group value as section 5's "slog value kinds" say.
func value(key string, v slog.Value) cssa.Attribute {
	switch v.Kind() {
	case slog.KindBool:
		return cssa.Bool(key, v.Bool())
	case slog.KindInt64:
		return integer(key, v.Int64())
	case slog.KindUint64:
		u := v.Uint64()
		if u > cssa.IJSONMax {
			return cssa.String(key, strconv.FormatUint(u, 10))
		}
		return cssa.Int64(key, int64(u))
	case slog.KindFloat64:
		f := v.Float64()
		if math.IsNaN(f) || math.IsInf(f, 0) {
			return cssa.String(key, strconv.FormatFloat(f, 'g', -1, 64))
		}
		return cssa.Float64(key, f)
	case slog.KindDuration:
		return cssa.Float64(key, v.Duration().Seconds())
	case slog.KindTime:
		return cssa.String(key, v.Time().UTC().Format(time.RFC3339Nano))
	case slog.KindString:
		return cssa.String(key, validUTF8(v.String()))
	}
	// KindAny, and KindLogValuer left unresolved: an error's text, or the
	// value's %v text. fmt recovers a panic in the value's own method.
	return cssa.String(key, validUTF8(fmt.Sprintf("%v", v.Any())))
}

// integer keeps an int64 inside the I-JSON bound as a number and turns any
// other into its decimal string, so its digits are kept and its type is not.
func integer(key string, n int64) cssa.Attribute {
	if n > cssa.IJSONMax || n < -cssa.IJSONMax {
		return cssa.String(key, strconv.FormatInt(n, 10))
	}
	return cssa.Int64(key, n)
}

func sourceAttr(pc uintptr) cssa.Attribute {
	f, _ := runtime.CallersFrames([]uintptr{pc}).Next()
	return cssa.Group("source",
		cssa.String("function", validUTF8(f.Function)),
		cssa.String("file", validUTF8(f.File)),
		cssa.Int64("line", int64(f.Line)))
}

// validUTF8 replaces bytes that are not UTF-8, so the record is not lost to
// an encoding error.
func validUTF8(s string) string { return strings.ToValidUTF8(s, "\uFFFD") }
