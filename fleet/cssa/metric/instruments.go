package metric

import (
	"context"
	"math"
	"slices"
	"sort"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
)

// Instrument kinds as bind sees them.
const (
	kindInt64Counter   = "int64Counter"
	kindFloat64Counter = "float64Counter"
	kindUpDown         = "int64UpDownCounter"
)

// sumPoint is one attribute set's cumulative value since start.
type sumPoint struct {
	attrs cssa.Attributes
	start time.Time
	i     int64
	f     float64
}

// sumInst is a synchronous sum: a monotonic counter (int or double) or an
// up-down counter (int). Its counting moment is the Add; it resets, with a
// new start time, when a value would leave the I-JSON bound (row S3).
type sumInst struct {
	st     *engineState
	d      cssa.Descriptor
	scope  cssa.Scope
	kind   string
	double bool

	mu  sync.Mutex
	pts map[string]*sumPoint
}

// point returns attrs' point, creating it under the cap; a refused set is
// counted. s.mu is held.
func (s *sumInst) point(attrs []cssa.Attribute) *sumPoint {
	set, ok := checkAttrs(&s.d, attrs)
	if !ok {
		s.st.count(reasonInvalid)
		return nil
	}
	p := s.pts[set.key]
	if p == nil {
		if len(s.pts) >= maxSets {
			s.st.count(reasonCardinality)
			return nil
		}
		p = &sumPoint{attrs: set.attrs, start: s.st.now()}
		s.pts[set.key] = p
	}
	return p
}

func (s *sumInst) addInt(n int64, attrs []cssa.Attribute) {
	if n > cssa.IJSONMax || n < -cssa.IJSONMax {
		s.st.count(reasonInvalid)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.point(attrs)
	if p == nil {
		return
	}
	next := p.i + n // both within ±(2^53-1): no int64 overflow
	if next > cssa.IJSONMax || next < -cssa.IJSONMax {
		// The counter would leave the bound: it resets with a new start,
		// counting from this Add; what it held since the last export is lost
		// and the reset is counted (section 3, review R32; rows S3, S15).
		p.i, p.start = n, s.st.now()
		s.st.count(reasonCounterReset)
		return
	}
	p.i = next
}

func (s *sumInst) addFloat(v float64, attrs []cssa.Attribute) {
	s.mu.Lock()
	defer s.mu.Unlock()
	p := s.point(attrs)
	if p == nil {
		return
	}
	next := p.f + v
	if math.IsInf(next, 0) {
		p.f, p.start = v, s.st.now()
		s.st.count(reasonCounterReset)
		return
	}
	p.f = next
}

func (s *sumInst) collect(_ context.Context, now time.Time, out []cssa.Record) []cssa.Record {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, k := range sortedKeys(s.pts) {
		p := s.pts[k]
		v := cssa.IntNum(p.i)
		if s.double {
			v = cssa.DoubleNum(p.f)
		}
		out = append(out, metricRecord(s.scope, now, &cssa.MetricBody{DescriptorID: s.d.ID, Attributes: slices.Clone(p.attrs),
			StartTime: notAfter(p.start, now), Sum: &cssa.SumPoint{Value: v}}))
	}
	return out
}

func (m *Meter) sum(id cssa.DescriptorID, kind string, w want) (*sumInst, error) {
	d, err := m.descriptor(id, w)
	if err != nil {
		return nil, err
	}
	in, err := m.st.bind(id, true, kind, func() instrument {
		return &sumInst{st: m.st, d: d, scope: m.scope, kind: kind, double: d.ValueType == valueDouble, pts: map[string]*sumPoint{}}
	})
	if err != nil {
		return nil, err
	}
	s, ok := in.(*sumInst)
	if !ok {
		return nil, conflict("descriptor %s is bound to another instrument", id)
	}
	return s, nil
}

// Int64Counter is a monotonic cumulative sum of integers.
type Int64Counter struct{ s *sumInst }

// Int64Counter returns the counter of a monotonic integer sum descriptor.
func (m *Meter) Int64Counter(d cssa.DescriptorID) (*Int64Counter, error) {
	s, err := m.sum(d, kindInt64Counter, want{instrument: instSum, valueType: valueInt, monotonic: 1})
	if err != nil {
		return nil, err
	}
	return &Int64Counter{s}, nil
}

// Add adds n. A negative n is ignored and counted in
// cssa.records{reason="negative_add"} (review R20).
func (c *Int64Counter) Add(_ context.Context, n int64, attrs ...cssa.Attribute) {
	if n < 0 {
		c.s.st.count(reasonNegativeAdd)
		return
	}
	c.s.addInt(n, attrs)
}

// Float64Counter is a monotonic cumulative sum of doubles, such as
// process.cpu.time in seconds.
type Float64Counter struct{ s *sumInst }

// Float64Counter returns the counter of a monotonic double sum descriptor.
func (m *Meter) Float64Counter(d cssa.DescriptorID) (*Float64Counter, error) {
	s, err := m.sum(d, kindFloat64Counter, want{instrument: instSum, valueType: valueDouble, monotonic: 1})
	if err != nil {
		return nil, err
	}
	return &Float64Counter{s}, nil
}

// Add adds v. A negative v is ignored and counted (negative_add); a
// non-finite v is ignored and counted (invalid).
func (c *Float64Counter) Add(_ context.Context, v float64, attrs ...cssa.Attribute) {
	switch {
	case math.IsNaN(v) || math.IsInf(v, 0):
		c.s.st.count(reasonInvalid)
	case v < 0:
		c.s.st.count(reasonNegativeAdd)
	default:
		c.s.addFloat(v, attrs)
	}
}

// Int64UpDownCounter is a non-monotonic cumulative sum of integers.
type Int64UpDownCounter struct{ s *sumInst }

// Int64UpDownCounter returns the counter of a non-monotonic integer sum
// descriptor.
func (m *Meter) Int64UpDownCounter(d cssa.DescriptorID) (*Int64UpDownCounter, error) {
	s, err := m.sum(d, kindUpDown, want{instrument: instSum, valueType: valueInt, monotonic: 0})
	if err != nil {
		return nil, err
	}
	return &Int64UpDownCounter{s}, nil
}

// Add adds n, which may be negative.
func (c *Int64UpDownCounter) Add(_ context.Context, n int64, attrs ...cssa.Attribute) {
	c.s.addInt(n, attrs)
}

// gaugeInst is a synchronous gauge: the last value per attribute set.
type gaugeInst struct {
	st    *engineState
	d     cssa.Descriptor
	scope cssa.Scope

	mu  sync.Mutex
	pts map[string]*gaugePoint
}

type gaugePoint struct {
	attrs cssa.Attributes
	v     cssa.Num
}

// checkNum reports whether v fits the descriptor's value type and bounds.
func checkNum(d *cssa.Descriptor, v cssa.Num) bool {
	if d.ValueType == valueDouble {
		return v.Double && !math.IsNaN(v.F) && !math.IsInf(v.F, 0)
	}
	return !v.Double && v.I <= cssa.IJSONMax && v.I >= -cssa.IJSONMax
}

// Gauge is a synchronous gauge.
type Gauge struct{ g *gaugeInst }

// Gauge returns the gauge of a gauge descriptor.
func (m *Meter) Gauge(d cssa.DescriptorID) (*Gauge, error) {
	desc, err := m.descriptor(d, want{instrument: instGauge, monotonic: -1})
	if err != nil {
		return nil, err
	}
	in, err := m.st.bind(d, true, instGauge, func() instrument {
		return &gaugeInst{st: m.st, d: desc, scope: m.scope, pts: map[string]*gaugePoint{}}
	})
	if err != nil {
		return nil, err
	}
	g, ok := in.(*gaugeInst)
	if !ok {
		return nil, conflict("descriptor %s is bound to another instrument", d)
	}
	return &Gauge{g}, nil
}

// Record sets the gauge's value for attrs: cssa.IntNum for an int
// descriptor, cssa.DoubleNum for a double one. A value of the other type, or
// a non-finite one, is ignored and counted (invalid); nothing is guessed.
func (g *Gauge) Record(_ context.Context, v cssa.Num, attrs ...cssa.Attribute) {
	gi := g.g
	if !checkNum(&gi.d, v) {
		gi.st.count(reasonInvalid)
		return
	}
	set, ok := checkAttrs(&gi.d, attrs)
	if !ok {
		gi.st.count(reasonInvalid)
		return
	}
	gi.mu.Lock()
	defer gi.mu.Unlock()
	p := gi.pts[set.key]
	if p == nil {
		if len(gi.pts) >= maxSets {
			gi.st.count(reasonCardinality)
			return
		}
		p = &gaugePoint{attrs: set.attrs}
		gi.pts[set.key] = p
	}
	p.v = v
}

func (g *gaugeInst) collect(_ context.Context, now time.Time, out []cssa.Record) []cssa.Record {
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, k := range sortedKeys(g.pts) {
		p := g.pts[k]
		v := p.v
		out = append(out, metricRecord(g.scope, now, &cssa.MetricBody{DescriptorID: g.d.ID, Attributes: slices.Clone(p.attrs),
			Gauge: &cssa.GaugePoint{Value: &v}}))
	}
	return out
}

// histInst is a synchronous cumulative histogram over the descriptor's
// bounds; upper bounds are inclusive, except the overflow bucket (row S14).
type histInst struct {
	st    *engineState
	d     cssa.Descriptor
	scope cssa.Scope

	mu  sync.Mutex
	pts map[string]*histPoint
}

type histPoint struct {
	attrs           cssa.Attributes
	start           time.Time
	counts          []uint64
	count           uint64
	sum, minV, maxV float64
}

// Histogram is a synchronous histogram.
type Histogram struct{ h *histInst }

// Histogram returns the histogram of a histogram descriptor.
func (m *Meter) Histogram(d cssa.DescriptorID) (*Histogram, error) {
	desc, err := m.descriptor(d, want{instrument: instHistogram, monotonic: -1})
	if err != nil {
		return nil, err
	}
	in, err := m.st.bind(d, true, instHistogram, func() instrument {
		return &histInst{st: m.st, d: desc, scope: m.scope, pts: map[string]*histPoint{}}
	})
	if err != nil {
		return nil, err
	}
	h, ok := in.(*histInst)
	if !ok {
		return nil, conflict("descriptor %s is bound to another instrument", d)
	}
	return &Histogram{h}, nil
}

// bucket is the index of the bucket v falls in: the first bound at or above
// v, so a value equal to a bound is counted in the bucket that bound closes;
// above every bound, the overflow bucket (row S14).
func bucket(bounds []float64, v float64) int { return sort.SearchFloat64s(bounds, v) }

// Record adds v. A non-finite v is ignored and counted (invalid). ctx would
// carry the trace context an exemplar records; no exemplar is recorded until
// a trace-context carrier exists (CS3).
func (h *Histogram) Record(_ context.Context, v float64, attrs ...cssa.Attribute) {
	hi := h.h
	if math.IsNaN(v) || math.IsInf(v, 0) {
		hi.st.count(reasonInvalid)
		return
	}
	set, ok := checkAttrs(&hi.d, attrs)
	if !ok {
		hi.st.count(reasonInvalid)
		return
	}
	hi.mu.Lock()
	defer hi.mu.Unlock()
	p := hi.pts[set.key]
	if p == nil {
		if len(hi.pts) >= maxSets {
			hi.st.count(reasonCardinality)
			return
		}
		p = &histPoint{attrs: set.attrs, start: hi.st.now(), counts: make([]uint64, len(hi.d.Buckets)+1)}
		hi.pts[set.key] = p
	}
	if p.count >= cssa.IJSONMax || math.IsInf(p.sum+v, 0) {
		// The count or the sum would leave its bound: reset, as a counter does.
		*p = histPoint{attrs: p.attrs, start: hi.st.now(), counts: make([]uint64, len(hi.d.Buckets)+1)}
		hi.st.count(reasonCounterReset)
	}
	p.counts[bucket(hi.d.Buckets, v)]++
	if p.count == 0 || v < p.minV {
		p.minV = v
	}
	if p.count == 0 || v > p.maxV {
		p.maxV = v
	}
	p.count++
	p.sum += v
}

func (h *histInst) collect(_ context.Context, now time.Time, out []cssa.Record) []cssa.Record {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, k := range sortedKeys(h.pts) {
		p := h.pts[k]
		hp := &cssa.HistogramPoint{Count: p.count, Bounds: slices.Clone(h.d.Buckets), BucketCounts: slices.Clone(p.counts)}
		if p.count > 0 {
			sum, lo, hi := p.sum, p.minV, p.maxV
			hp.Sum, hp.Min, hp.Max = &sum, &lo, &hi
		}
		out = append(out, metricRecord(h.scope, now, &cssa.MetricBody{DescriptorID: h.d.ID, Attributes: slices.Clone(p.attrs),
			StartTime: notAfter(p.start, now), Histogram: hp}))
	}
	return out
}
