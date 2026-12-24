package query

import (
	"context"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
)

// Transforms of a series read (A.4).
const (
	TransformValue    = "value"
	TransformRate     = "rate"
	TransformIncrease = "increase"
	TransformQuantile = "quantile"
)

// Window bounds of a series read (A.4).
const (
	MinWindowSeconds = 10
	MaxWindowSeconds = 86400
)

const opSeries = "series.read"

// SeriesQuery is a series read (A.4, A.7): a source and exactly one of a
// descriptor and a derived series.
type SeriesQuery struct {
	Source        string            `json:"source"`
	DescriptorID  cssa.DescriptorID `json:"descriptorId,omitempty"`
	Derived       string            `json:"derived,omitempty"`
	Transform     string            `json:"transform"`
	Quantile      float64           `json:"quantile,omitempty"`
	WindowSeconds int               `json:"windowSeconds"`
	// GroupBy nil returns one series per dimension set; a non-nil list,
	// empty included, aggregates the series by those dimensions.
	GroupBy []string          `json:"groupBy,omitempty"`
	Filters map[string]string `json:"filters,omitempty"`
}

// Point is one point of a series: a value, a status with its reason, or a
// value with status lower_bound (A.1).
type Point struct {
	Time   time.Time `json:"time"`
	Value  *float64  `json:"value,omitempty"`
	Status string    `json:"status,omitempty"`
	Reason string    `json:"reason,omitempty"`
}

// Series is one dimension set's points. Under a source of "*",
// DescriptorHash and Sources name its hash group and the sources merged into
// it (row S11, record pass 30); a named source sets neither.
type Series struct {
	Dimensions     map[string]string `json:"dimensions"`
	Points         []Point           `json:"points"`
	DescriptorHash string            `json:"descriptorHash,omitempty"`
	Sources        []string          `json:"sources,omitempty"`
}

// SeriesResult is a series read's result (A.4). NotMerged is true when a
// source of "*" met sources whose descriptor hashes differ (row S11).
type SeriesResult struct {
	Series           []Series `json:"series"`
	InsufficientData bool     `json:"insufficientData,omitempty"`
	NotMerged        bool     `json:"notMerged,omitempty"`
}

// AllSources is the series read's source that merges across sources (row
// S11).
const AllSources = "*"

func valuePoint(t time.Time, v float64) Point { return Point{Time: t, Value: &v} }

// group is the series of one group-by key. A group merged across a
// gateway's sources (row S11) names each member's stores in stores; a
// group of one store leaves it nil.
type group struct {
	dims    map[string]string
	members []core.SeriesInfo
	stores  []*core.Stores
}

// at is the stores member i is read from.
func (g *group) at(i int, st *core.Stores) *core.Stores {
	if g.stores != nil {
		return g.stores[i]
	}
	return st
}

// checkDims refuses a filter or group-by dimension outside d's allowlist.
func checkDims(d *cssa.Descriptor, q *SeriesQuery) error {
	allowed := func(name string) bool {
		return slices.ContainsFunc(d.Dimensions, func(x cssa.Dimension) bool { return x.Name == name })
	}
	for _, g := range q.GroupBy {
		if !allowed(g) {
			return invalid(opSeries, "groupBy %q is not a dimension of %s", g, d.ID)
		}
	}
	for k := range q.Filters {
		if !allowed(k) {
			return invalid(opSeries, "filter %q is not a dimension of %s", k, d.ID)
		}
	}
	return nil
}

// groups returns id's series that pass the filters, grouped by groupBy (one
// group per series when groupBy is nil), in a stable order.
func groups(st *core.Stores, id cssa.DescriptorID, groupBy []string, filters map[string]string, keep func(core.SeriesInfo) bool) []*group {
	var out []*group
	index := map[string]*group{}
	for _, si := range st.Series() {
		if si.DescriptorID != string(id) || si.InstanceID != st.InstanceID {
			continue
		}
		pass := keep == nil || keep(si)
		for k, v := range filters {
			pass = pass && si.Dimensions[k] == v
		}
		if !pass {
			continue
		}
		dims := maps.Clone(si.Dimensions)
		key := si.Key
		if groupBy != nil {
			dims = map[string]string{}
			var b strings.Builder
			for _, g := range groupBy {
				dims[g] = si.Dimensions[g]
				b.WriteString(g + "=" + si.Dimensions[g] + "\x00")
			}
			key = b.String()
		}
		g := index[key]
		if g == nil {
			g = &group{dims: dims}
			index[key] = g
			out = append(out, g)
		}
		g.members = append(g.members, si)
	}
	return out
}

func checkSeriesQuery(q *SeriesQuery) error {
	if (q.DescriptorID == "") == (q.Derived == "") {
		return invalid(opSeries, "exactly one of descriptorId and derived")
	}
	if q.WindowSeconds < MinWindowSeconds || q.WindowSeconds > MaxWindowSeconds {
		return invalid(opSeries, "windowSeconds %d is outside %d-%d", q.WindowSeconds, MinWindowSeconds, MaxWindowSeconds)
	}
	return nil
}

// Series returns a windowed descriptor series, or a derived series computed
// by the engine per A.8 (rows R13, B4).
func (r *reader) Series(ctx context.Context, q SeriesQuery) (*SeriesResult, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := checkSeriesQuery(&q); err != nil {
		return nil, err
	}
	if q.Source == AllSources {
		// A local engine answers * with its own source, one group (row S11).
		return mergedSeries([]*core.Stores{r.stores()}, &q)
	}
	if !r.ownSource(q.Source) {
		return nil, unavailable(opSeries, "source %q has no series here", q.Source)
	}
	st := r.stores()
	length := time.Duration(q.WindowSeconds) * time.Second
	if q.Derived != "" {
		return r.derived(st, &q, length)
	}
	d, ok := r.e.Descriptor(q.DescriptorID)
	if !ok {
		return nil, qerr(opSeries, cssa.CodeUnknownDescriptor, cssa.ErrUnknownDescriptor, "%s", q.DescriptorID)
	}
	return seriesOf(st, &d, &q)
}

// seriesOf is a descriptor series read of one source's stores.
func seriesOf(st *core.Stores, d *cssa.Descriptor, q *SeriesQuery) (*SeriesResult, error) {
	if err := checkDims(d, q); err != nil {
		return nil, err
	}
	tr, err := transform(d, q)
	if err != nil {
		return nil, err
	}
	length := time.Duration(q.WindowSeconds) * time.Second
	now := st.Now()
	res := &SeriesResult{Series: []Series{}}
	for _, g := range groups(st, d.ID, q.GroupBy, q.Filters, nil) {
		pts, insufficient, err := groupPoints(st, d, g, tr, q.Quantile, length, now)
		if err != nil {
			return nil, err
		}
		res.InsufficientData = res.InsufficientData || insufficient
		res.Series = append(res.Series, Series{Dimensions: g.dims, Points: pts})
	}
	if len(res.Series) == 0 {
		res.InsufficientData = true
	}
	return res, nil
}

// transform checks q's transform against d (rate and increase need a sum or
// a histogram's count; quantile a histogram).
func transform(d *cssa.Descriptor, q *SeriesQuery) (window.Transform, error) {
	switch q.Transform {
	case TransformValue:
		if d.Instrument == "histogram" {
			return 0, invalid(opSeries, "value of histogram %s: read a quantile", d.ID)
		}
		return window.Value, nil
	case TransformRate, TransformIncrease:
		if d.Instrument == "gauge" {
			return 0, invalid(opSeries, "%s of gauge %s", q.Transform, d.ID)
		}
		if q.Transform == TransformRate {
			return window.Rate, nil
		}
		return window.Increase, nil
	case TransformQuantile:
		if d.Instrument != "histogram" || q.Quantile <= 0 || q.Quantile > 1 {
			return 0, invalid(opSeries, "quantile needs a histogram and a quantile in (0, 1]")
		}
		return window.QuantileOf, nil
	}
	return 0, invalid(opSeries, "transform %q", q.Transform)
}

// groupPoints computes one group's points. A value read is one series' own;
// rates and increases add the members' reset-aware differences; a quantile
// merges the members' histograms first, never averaging (row R7).
func groupPoints(st *core.Stores, d *cssa.Descriptor, g *group, tr window.Transform, q float64, length time.Duration, now time.Time) ([]Point, bool, error) {
	if tr == window.Value {
		if len(g.members) != 1 {
			return nil, false, invalid(opSeries, "value of %d series in one group: add their dimensions to groupBy", len(g.members))
		}
		return valuePoints(g.at(0, st), d, g.members[0].Key, length, now)
	}
	var total float64
	var merged *window.Hist
	sufficient := false
	for i, m := range g.members {
		res, err := g.at(i, st).Windows.Read(m.Key, tr, length, now, q)
		if err != nil {
			return nil, false, invalid(opSeries, "%s: %v", d.ID, err)
		}
		if res.Status != "" && res.Reason == "window_budget" {
			return []Point{{Time: now, Status: res.Status, Reason: res.Reason}}, false, nil
		}
		if tr == window.QuantileOf {
			if res.Hist.Counts == nil {
				continue
			}
			if merged == nil {
				h := res.Hist
				merged = &h
			} else if h, err := window.Merge(*merged, res.Hist); err == nil {
				merged = &h
			} else {
				return nil, false, invalid(opSeries, "%s: %v", d.ID, err)
			}
			continue
		}
		if res.Insufficient {
			continue
		}
		total += res.Value
		sufficient = true
	}
	if tr == window.QuantileOf {
		if merged == nil {
			return []Point{}, true, nil
		}
		v, status := window.Quantile(q, *merged)
		switch status {
		case "insufficient":
			return []Point{}, true, nil
		case "lower_bound":
			p := valuePoint(now, v)
			p.Status, p.Reason = "lower_bound", "overflow_bucket"
			return []Point{p}, false, nil
		}
		return []Point{valuePoint(now, v)}, false, nil
	}
	if !sufficient {
		return []Point{}, true, nil
	}
	return []Point{valuePoint(now, total)}, false, nil
}

// valuePoints is a value read of one series: a gauge's points over the
// window, a sum's latest cumulative value.
func valuePoints(st *core.Stores, d *cssa.Descriptor, key string, length time.Duration, now time.Time) ([]Point, bool, error) {
	if d.Instrument == "sum" {
		smp, ok := st.Windows.Latest(key)
		if !ok {
			return []Point{}, true, nil
		}
		return []Point{valuePoint(smp.Time, smp.Value)}, false, nil
	}
	res, err := st.Windows.Read(key, window.Value, length, now, 0)
	if err != nil {
		return nil, false, invalid(opSeries, "%s: %v", d.ID, err)
	}
	if res.Status != "" && res.Reason == "window_budget" {
		return []Point{{Time: now, Status: res.Status, Reason: res.Reason}}, false, nil
	}
	pts := make([]Point, 0, len(res.Points))
	for _, p := range res.Points {
		if p.Status != "" {
			pts = append(pts, Point{Time: p.Time, Status: p.Status, Reason: p.Reason})
			continue
		}
		pts = append(pts, valuePoint(p.Time, p.Value))
	}
	return pts, res.Insufficient, nil
}
