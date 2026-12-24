package query

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"slices"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
)

// Derived-series expressions (A.6, A.8).
const (
	exprRatio        = "ratio"
	exprErrorRate    = "errorRate"
	exprAvailability = "availability"
)

// Outcomes of A.8's errorRate: errors over calls; cancelled counts in
// neither.
var (
	errorOutcomes = []string{"tool_error", "protocol_error"}
	callOutcomes  = []string{"ok", "tool_error", "protocol_error"}
)

// derivedDef is a manifest's derived-series definition (A.6).
type derivedDef struct {
	ID          string            `json:"id"`
	Expression  string            `json:"expression"`
	Numerator   cssa.DescriptorID `json:"numerator,omitempty"`
	Denominator cssa.DescriptorID `json:"denominator,omitempty"`
}

// manifestDerived is the part of a manifest that holds derived definitions:
// its top-level list (A.6). A panel names a definition by its ID; the
// dashboard package refuses a definition inside a panel's query, so none is
// read from there. Manifests reach the engine validated by the dashboard
// package; anything else in them is ignored here.
type manifestDerived struct {
	Derived []derivedDef `json:"derived"`
}

// findDerived returns the one definition of id across the registered
// manifests. Two different definitions of one ID are a conflict: a derived
// series is defined once (row B4).
func findDerived(manifests []jsontext.Value, id string) (derivedDef, error) {
	var found *derivedDef
	add := func(d derivedDef) error {
		if d.ID != id {
			return nil
		}
		if found != nil && *found != d {
			return qerr(opSeries, cssa.CodeConflict, cssa.ErrConflict, "derived series %q is defined twice, differently", id)
		}
		found = &d
		return nil
	}
	for _, raw := range manifests {
		var m manifestDerived
		if err := jsonv2.Unmarshal(raw, &m); err != nil {
			continue
		}
		for _, d := range m.Derived {
			if err := add(d); err != nil {
				return derivedDef{}, err
			}
		}
	}
	if found == nil {
		return derivedDef{}, invalid(opSeries, "no manifest defines derived series %q", id)
	}
	return *found, nil
}

// derivedSource is what a derived read takes from one source: its stores,
// the manifests its catalog holds and its descriptors. The local reader
// gives the engine's; the gateway gives a source's (row S34).
type derivedSource struct {
	manifests  []jsontext.Value
	descriptor func(cssa.DescriptorID) (cssa.Descriptor, bool)
}

// derived computes a derived series of the engine's own source (row B4).
func (r *reader) derived(st *core.Stores, q *SeriesQuery, length time.Duration) (*SeriesResult, error) {
	src := derivedSource{manifests: r.e.Catalog(core.Mint()).Manifests, descriptor: r.e.Descriptor}
	return src.derived(st, q, length)
}

// derived computes a derived series per A.8 over the window's reset-aware
// differences, never raw cumulative values, and returns it like a
// descriptor series: one point at the read's time per group (rows R13, B4).
func (r derivedSource) derived(st *core.Stores, q *SeriesQuery, length time.Duration) (*SeriesResult, error) {
	if q.Transform != TransformValue {
		return nil, invalid(opSeries, "a derived series is read with transform value")
	}
	def, err := findDerived(r.manifests, q.Derived)
	if err != nil {
		return nil, err
	}
	now := st.Now()
	switch def.Expression {
	case exprRatio:
		return r.ratio(st, q, &def, length, now)
	case exprErrorRate, exprAvailability:
		return r.errorRate(st, q, &def, length, now)
	}
	return nil, invalid(opSeries, "derived series %q: expression %q", def.ID, def.Expression)
}

// counter returns a derived series' input descriptor, which must be a sum
// whose dimensions hold the read's groupBy and filters.
func (r derivedSource) counter(id cssa.DescriptorID, q *SeriesQuery) (cssa.Descriptor, error) {
	d, ok := r.descriptor(id)
	if !ok {
		return d, qerr(opSeries, cssa.CodeUnknownDescriptor, cssa.ErrUnknownDescriptor, "%s", id)
	}
	if d.Instrument != "sum" {
		return d, invalid(opSeries, "derived input %s is a %s, not a sum", id, d.Instrument)
	}
	err := checkDims(&d, q)
	return d, err
}

// deltas adds the window increases of each group's series, by group key.
// A series with too few samples adds nothing.
func deltas(st *core.Stores, id cssa.DescriptorID, q *SeriesQuery, keep func(core.SeriesInfo) bool, length time.Duration, now time.Time) (map[string]float64, map[string]map[string]string, error) {
	sums, dims := map[string]float64{}, map[string]map[string]string{}
	gb := q.GroupBy
	if gb == nil {
		gb = []string{}
	}
	for _, g := range groups(st, id, gb, q.Filters, keep) {
		key := groupKey(g.dims, gb)
		dims[key] = g.dims
		for _, m := range g.members {
			res, err := st.Windows.Read(m.Key, window.Increase, length, now, 0)
			if err != nil {
				return nil, nil, invalid(opSeries, "%s: %v", id, err)
			}
			if !res.Insufficient && res.Status == "" {
				sums[key] += res.Value
			}
		}
	}
	return sums, dims, nil
}

func groupKey(dims map[string]string, groupBy []string) string {
	var b strings.Builder
	for _, g := range groupBy {
		b.WriteString(g + "=" + dims[g] + "\x00")
	}
	return b.String()
}

// ratioResult builds the result of num/den per group; a zero denominator is
// insufficient data, never a zero or an infinity.
func ratioResult(num, den map[string]float64, dims map[string]map[string]string, now time.Time, f func(n, d float64) float64) *SeriesResult {
	res := &SeriesResult{Series: []Series{}}
	keys := make([]string, 0, len(dims))
	for k := range dims {
		keys = append(keys, k)
	}
	slices.Sort(keys)
	for _, k := range keys {
		if den[k] == 0 {
			res.InsufficientData = true
			res.Series = append(res.Series, Series{Dimensions: dims[k], Points: []Point{}})
			continue
		}
		res.Series = append(res.Series, Series{Dimensions: dims[k], Points: []Point{valuePoint(now, f(num[k], den[k]))}})
	}
	if len(keys) == 0 {
		res.InsufficientData = true
	}
	return res
}

// ratio is A.8's ratio(n, d) = Δn / Δd over the window.
func (r derivedSource) ratio(st *core.Stores, q *SeriesQuery, def *derivedDef, length time.Duration, now time.Time) (*SeriesResult, error) {
	if _, err := r.counter(def.Numerator, q); err != nil {
		return nil, err
	}
	if _, err := r.counter(def.Denominator, q); err != nil {
		return nil, err
	}
	num, ndims, err := deltas(st, def.Numerator, q, nil, length, now)
	if err != nil {
		return nil, err
	}
	den, ddims, err := deltas(st, def.Denominator, q, nil, length, now)
	if err != nil {
		return nil, err
	}
	for k, v := range ndims {
		if _, ok := ddims[k]; !ok {
			ddims[k] = v
		}
	}
	return ratioResult(num, den, ddims, now, func(n, d float64) float64 { return n / d }), nil
}

// errorRate is A.8's errorRate(requests) = Δ(tool_error, protocol_error) /
// Δ(ok, tool_error, protocol_error), cancelled in neither; availability is 1
// minus it. The requests descriptor is the definition's numerator, or its
// denominator when only that is named; it needs the outcome dimension.
func (r derivedSource) errorRate(st *core.Stores, q *SeriesQuery, def *derivedDef, length time.Duration, now time.Time) (*SeriesResult, error) {
	reqID := def.Numerator
	if reqID == "" {
		reqID = def.Denominator
	}
	if def.Numerator != "" && def.Denominator != "" && def.Numerator != def.Denominator {
		return nil, invalid(opSeries, "derived series %q: %s names one requests descriptor", def.ID, def.Expression)
	}
	d, err := r.counter(reqID, q)
	if err != nil {
		return nil, err
	}
	if !slices.ContainsFunc(d.Dimensions, func(x cssa.Dimension) bool { return x.Name == "outcome" }) {
		return nil, invalid(opSeries, "derived series %q: %s has no outcome dimension", def.ID, reqID)
	}
	if slices.Contains(q.GroupBy, "outcome") {
		return nil, invalid(opSeries, "derived series %q cannot be grouped by outcome", def.ID)
	}
	outcome := func(set []string) func(core.SeriesInfo) bool {
		return func(si core.SeriesInfo) bool { return slices.Contains(set, si.Dimensions["outcome"]) }
	}
	num, _, err := deltas(st, reqID, q, outcome(errorOutcomes), length, now)
	if err != nil {
		return nil, err
	}
	den, dims, err := deltas(st, reqID, q, outcome(callOutcomes), length, now)
	if err != nil {
		return nil, err
	}
	f := func(n, d float64) float64 { return n / d }
	if def.Expression == exprAvailability {
		f = func(n, d float64) float64 { return 1 - n/d }
	}
	return ratioResult(num, den, dims, now, f), nil
}
