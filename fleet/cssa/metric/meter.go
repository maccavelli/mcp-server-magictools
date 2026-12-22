package metric

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
	"weak"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
)

const opMetric = "metric"

// Instrument and value-type names of A.3.
const (
	instSum       = "sum"
	instGauge     = "gauge"
	instHistogram = "histogram"
	valueInt      = "int"
	valueDouble   = "double"
)

// Drop reasons, counted in cssa.records{stage="metric", kind="metric"}.
const (
	reasonNegativeAdd  = "negative_add"
	reasonCounterReset = "counter_reset"
	reasonInvalid      = "invalid"
	reasonCardinality  = "cardinality"
)

// maxSets is the attribute sets one instrument keeps: the live-series cap
// (section 9).
const maxSets = 2000

// dropsScope is the scope of the cssa.records points this package reports.
var dropsScope = cssa.Scope{Name: "cssa.metric"}

// Observer receives an observable instrument's values during its callback
// (A.7). Values observed after the callback returns are ignored.
//
// ObserveUnavailable reports, for attrs, a figure the platform cannot supply
// (reason unsupported_os) or one not computed yet (not_ready): a gauge point
// with status unavailable and that reason, never a zero (row C5). It is for
// gauge instruments only; on a sum or counter, or with any other reason, the
// observation is dropped and counted invalid. collector_error is the
// engine's own, for a failed callback (row C2).
type Observer interface {
	ObserveInt64(v int64, attrs ...cssa.Attribute)
	ObserveFloat64(v float64, attrs ...cssa.Attribute)
	ObserveUnavailable(reason string, attrs ...cssa.Attribute)
}

// Registration removes an observable instrument (A.7).
type Registration interface{ Unregister() error }

// Meter creates instruments for one scope on one engine.
type Meter struct {
	scope cssa.Scope
	st    *engineState
	e     *cssa.Engine
}

// NewMeter returns a meter for scope on e. It starts nothing: the engine's
// sampler collects the instruments once the engine runs.
func NewMeter(e *cssa.Engine, scope cssa.Scope) *Meter {
	return &Meter{scope: scope, st: stateFor(e), e: e}
}

// instrument is one descriptor's aggregate, collected on the sampler.
type instrument interface {
	collect(ctx context.Context, now time.Time, out []cssa.Record) []cssa.Record
}

// engineState is one engine's instruments and drop counts. It holds no
// reference to the engine, so the registry's weak key can expire.
type engineState struct {
	now   func() time.Time
	start time.Time

	mu     sync.Mutex
	insts  map[cssa.DescriptorID]instrument
	counts map[string]int64
}

// registry maps each engine to its state; an entry is removed when its
// engine is collected.
var registry struct {
	mu sync.Mutex
	m  map[weak.Pointer[cssa.Engine]]*engineState
}

// stateFor returns e's state, creating it and adding it to e's sampler on
// first use.
func stateFor(e *cssa.Engine) *engineState {
	wp := weak.Make(e)
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if st, ok := registry.m[wp]; ok {
		return st
	}
	if registry.m == nil {
		registry.m = map[weak.Pointer[cssa.Engine]]*engineState{}
	}
	now := e.Stores(core.Mint()).Now
	st := &engineState{now: now, start: now(), insts: map[cssa.DescriptorID]instrument{}, counts: map[string]int64{}}
	e.AddCollector(core.Mint(), st)
	registry.m[wp] = st
	runtime.AddCleanup(e, func(k weak.Pointer[cssa.Engine]) {
		registry.mu.Lock()
		defer registry.mu.Unlock()
		delete(registry.m, k)
	}, wp)
	return st
}

func (s *engineState) count(reason string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counts[reason]++
}

// Collect is the sampler's collection: every instrument's points, then the
// drop counts (core.Collector).
func (s *engineState) Collect(ctx context.Context, now time.Time) []cssa.Record {
	s.mu.Lock()
	ids := make([]cssa.DescriptorID, 0, len(s.insts))
	for id := range s.insts {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	insts := make([]instrument, len(ids))
	for i, id := range ids {
		insts[i] = s.insts[id]
	}
	s.mu.Unlock()
	var out []cssa.Record
	for _, in := range insts {
		out = in.collect(ctx, now, out)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	reasons := make([]string, 0, len(s.counts))
	for r := range s.counts {
		reasons = append(reasons, r)
	}
	slices.Sort(reasons)
	for _, r := range reasons {
		out = append(out, cssa.Record{Time: now, Scope: dropsScope, Kind: cssa.KindMetric, Metric: &cssa.MetricBody{
			DescriptorID: "cssa.records", StartTime: notAfter(s.start, now), Sum: &cssa.SumPoint{Value: cssa.IntNum(s.counts[r])},
			Attributes: cssa.Attributes{cssa.String("kind", "metric"), cssa.String("reason", r), cssa.String("stage", "metric")},
		}})
	}
	return out
}

// bind returns the instrument bound to id, binding mk's when there is none.
// An existing instrument of another kind, or any existing one when shared is
// false, is a conflict.
func (s *engineState) bind(id cssa.DescriptorID, shared bool, kind string, mk func() instrument) (instrument, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if old, ok := s.insts[id]; ok {
		if shared && kindOf(old) == kind {
			return old, nil
		}
		return nil, conflict("descriptor %s is already bound to an instrument", id)
	}
	in := mk()
	s.insts[id] = in
	return in, nil
}

func (s *engineState) unbind(id cssa.DescriptorID, in instrument) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.insts[id] == in {
		delete(s.insts, id)
	}
}

func kindOf(in instrument) string {
	switch v := in.(type) {
	case *sumInst:
		return v.kind
	case *gaugeInst:
		return instGauge
	case *histInst:
		return instHistogram
	}
	return "observable"
}

func conflict(format string, a ...any) error {
	return &cssa.Error{Op: opMetric, Code: cssa.CodeConflict, Err: fmt.Errorf("%w: "+format, append([]any{cssa.ErrConflict}, a...)...)}
}

// want is what an instrument requires of its descriptor.
type want struct {
	instrument string
	valueType  string // "" for either
	monotonic  int    // -1 either, 0 not monotonic, 1 monotonic
}

// descriptor returns id's descriptor if it fits w: ErrUnknownDescriptor when
// it is missing, ErrConflict when it is of another instrument, value type or
// monotonicity.
func (m *Meter) descriptor(id cssa.DescriptorID, w want) (cssa.Descriptor, error) {
	d, ok := m.e.Descriptor(id)
	if !ok {
		return d, &cssa.Error{Op: opMetric, Code: cssa.CodeUnknownDescriptor, Err: fmt.Errorf("%w: %s", cssa.ErrUnknownDescriptor, id)}
	}
	if d.Instrument != w.instrument || (w.valueType != "" && d.ValueType != w.valueType) ||
		(w.monotonic == 0 && d.Monotonic) || (w.monotonic == 1 && !d.Monotonic) {
		return d, conflict("descriptor %s is a %s %s (monotonic %t), not what this instrument records", id, d.ValueType, d.Instrument, d.Monotonic)
	}
	return d, nil
}

// notAfter returns start, or now when start is after now.
func notAfter(start, now time.Time) time.Time {
	if start.After(now) {
		return now
	}
	return start
}

// attrSet is a checked attribute set: sorted by key, with its map key.
type attrSet struct {
	key   string
	attrs cssa.Attributes
}

// checkAttrs returns attrs as a set if every key is in d's allowlist, once,
// with a scalar value the dimension allows.
func checkAttrs(d *cssa.Descriptor, attrs []cssa.Attribute) (attrSet, bool) {
	if len(attrs) > cssa.MaxDimensions {
		return attrSet{}, false
	}
	set := slices.Clone(cssa.Attributes(attrs))
	sort.SliceStable(set, func(i, j int) bool { return set[i].Key < set[j].Key })
	var b strings.Builder
	for i, a := range set {
		if i > 0 && set[i-1].Key == a.Key {
			return attrSet{}, false
		}
		j := slices.IndexFunc(d.Dimensions, func(x cssa.Dimension) bool { return x.Name == a.Key })
		if j < 0 || a.Value.Kind() == cssa.KindGroup || a.Value.Kind() == 0 {
			return attrSet{}, false
		}
		if vals := d.Dimensions[j].Values; vals != nil && !slices.Contains(vals, a.Value.Str()) {
			return attrSet{}, false
		}
		b.WriteString(a.Key)
		b.WriteByte(0)
		b.WriteString(strconv.Itoa(int(a.Value.Kind())))
		b.WriteString(a.Value.Str())
		b.WriteByte(0)
	}
	return attrSet{key: b.String(), attrs: set}, true
}

// sortedKeys returns m's keys in order, so collection is deterministic.
func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	return keys
}

func metricRecord(scope cssa.Scope, now time.Time, body *cssa.MetricBody) cssa.Record {
	return cssa.Record{Time: now, Scope: scope, Kind: cssa.KindMetric, Metric: body}
}
