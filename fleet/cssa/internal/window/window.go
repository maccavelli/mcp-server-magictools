// Package window holds CSSA's metric windows (0046 MADR section 9): bounded
// time buckets, 10 s for one hour and then 1 min for 24 hours, of reset-aware
// differences and merged histograms, under a byte budget. It holds numeric
// points by series key and no cssa type (row X5).
//
// A sum's or histogram's window holds differences between consecutive
// samples, never the cumulative values (row R6). A new start time is a reset:
// with a known start the new value counts from it; with an unknown start
// (start equal to time) it is a new baseline (rows R5, S15). A monotonic
// series whose value decreases with an unchanged start is refused (row S10).
// Rate needs two samples and a positive interval (row R4). Percentiles come
// from merged histograms, never averages (row R7), interpolated linearly
// within a bucket (row R10).
package window

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// Bucket geometry (section 9).
const (
	FineStep    = 10 * time.Second
	FineSpan    = time.Hour
	CoarseStep  = time.Minute
	CoarseSpan  = 24 * time.Hour
	FineCount   = int(FineSpan / FineStep)
	CoarseCount = int(CoarseSpan / CoarseStep)
	Buckets     = FineCount + CoarseCount
)

var (
	// ErrDecrease is a monotonic decrease with an unchanged start (3005).
	ErrDecrease = errors.New("window: monotonic sum decreased with an unchanged start")
	// ErrCardinality is a new series over the live-series cap (3007).
	ErrCardinality = errors.New("window: live series cap reached")
	// ErrBoundsDiffer is a merge of histograms whose bounds differ.
	ErrBoundsDiffer = errors.New("window: histogram bounds differ")
	// ErrShape is a sample whose shape does not fit its series.
	ErrShape = errors.New("window: sample does not fit the series")
	// ErrLate is a sample placed before the series' open buckets: the bucket
	// holding its newest placed sample and the one before it (row D8).
	ErrLate = errors.New("window: late sample, its bucket is closed")
)

// Kind is a series' instrument.
type Kind int

// Instruments.
const (
	Gauge Kind = iota
	Sum
	Histogram
)

// Spec describes a series.
type Spec struct {
	Kind      Kind
	Monotonic bool
	Bounds    []float64
}

// Hist is a histogram point: per-interval counts, len(Bounds)+1 of them.
type Hist struct {
	Bounds []float64
	Counts []uint64
	Count  uint64
	Sum    float64
}

// Sample is one observation. Place is its placement time, the bucket it
// falls in: its Time, or a skewed batch's receive time (row D7); zero means
// Time. Time and Start stay as sent and decide resets and differences.
type Sample struct {
	Time, Start time.Time
	Place       time.Time
	Value       float64
	Hist        Hist
	Status      string
	Reason      string
}

// Placed is the sample's placement time: Place, or Time when Place is zero.
func (smp *Sample) Placed() time.Time {
	if smp.Place.IsZero() {
		return smp.Time
	}
	return smp.Place
}

// Transform is a series read's transform.
type Transform int

// Transforms (A.4).
const (
	Value Transform = iota
	Rate
	Increase
	QuantileOf
)

// Point is one bucket's value, or its status.
type Point struct {
	Time   time.Time
	Value  float64
	Status string
	Reason string
}

// Result is a series read: the aggregate over the window, its per-bucket
// points for Value, and a series status when it has no window.
type Result struct {
	Value        float64
	Hist         Hist
	Points       []Point
	Insufficient bool
	Status       string
	Reason       string
}

// Budget is a byte budget, optionally nested in a parent (the gateway total).
type Budget struct {
	mu        sync.Mutex
	limit     int64
	used      int64
	exhausted int64
	parent    *Budget
}

// NewBudget returns a budget of limit bytes inside parent (nil for none).
func NewBudget(limit int64, parent *Budget) *Budget {
	return &Budget{limit: limit, parent: parent}
}

func (b *Budget) charge(n int64) bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.used+n > b.limit {
		b.exhausted++
		return false
	}
	if b.parent != nil && !b.parent.charge(n) {
		b.exhausted++
		return false
	}
	b.used += n
	return true
}

func (b *Budget) release(n int64) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.used -= n
	if b.parent != nil {
		b.parent.release(n)
	}
}

// Exhausted counts the series refused a window by this budget.
func (b *Budget) Exhausted() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.exhausted
}

// Used is the bytes charged to this budget.
func (b *Budget) Used() int64 {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.used
}

// SeriesCost is the bytes a series' window is charged: every bucket at its
// real size, a histogram's bucket counts included.
func SeriesCost(sp Spec) int64 {
	per := int64(16)
	switch sp.Kind {
	case Sum:
		per = 32
	case Histogram:
		per = 32 + 8*int64(len(sp.Bounds)+3)
	}
	return per * int64(Buckets)
}

type bucket struct {
	start       time.Time
	step        time.Duration
	n           int
	first, last time.Time
	delta       []float64 // sum of reset-aware deltas of the bucket's samples
	firstDelta  []float64 // the delta of its first sample, against the sample before
	value       float64   // a gauge's last value
	status      string
	reason      string
}

type series struct {
	spec   Spec
	latest Sample
	prev   *Sample
	// newest is the placement time of the newest placed sample, once one is
	// placed (has): it decides the open buckets (row D8).
	newest  time.Time
	has     bool
	window  bool
	cost    int64
	resets  int64
	buckets []*bucket
}

// Store is one source's windows and live series. Safe for concurrent use.
type Store struct {
	mu        sync.Mutex
	budget    *Budget
	maxSeries int
	overflow  int64
	series    map[string]*series
}

// NewStore returns a store charging b, holding at most maxSeries series.
func NewStore(b *Budget, maxSeries int) *Store {
	return &Store{budget: b, maxSeries: maxSeries, series: map[string]*series{}}
}

// Used is the bytes the store's budget holds charged: a source's windows at
// the gateway (row D12's sweep gives a dropped window's bytes back).
func (s *Store) Used() int64 { return s.budget.Used() }

// Overflow counts new series refused at the cap (row P4).
func (s *Store) Overflow() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.overflow
}

// Resets counts the series' resets.
func (s *Store) Resets(key string) int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sr := s.series[key]; sr != nil {
		return sr.resets
	}
	return 0
}

// Latest returns the series' latest sample.
func (s *Store) Latest(key string) (Sample, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr := s.series[key]
	if sr == nil {
		return Sample{}, false
	}
	return sr.latest, true
}

// Keys returns the store's series keys.
func (s *Store) Keys() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]string, 0, len(s.series))
	for k := range s.series {
		out = append(out, k)
	}
	slices.Sort(out)
	return out
}

// Drop removes a series and releases its budget.
func (s *Store) Drop(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sr := s.series[key]; sr != nil {
		if sr.window {
			s.budget.release(sr.cost)
		}
		delete(s.series, key)
	}
}

func (s *Store) buckets(key string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	if sr := s.series[key]; sr != nil {
		return len(sr.buckets)
	}
	return 0
}

func vector(sp Spec, smp Sample) ([]float64, error) {
	switch sp.Kind {
	case Histogram:
		if len(smp.Hist.Counts) != len(sp.Bounds)+1 || !slices.Equal(smp.Hist.Bounds, sp.Bounds) {
			return nil, ErrShape
		}
		v := make([]float64, 0, len(smp.Hist.Counts)+2)
		v = append(v, float64(smp.Hist.Count), smp.Hist.Sum)
		for _, c := range smp.Hist.Counts {
			v = append(v, float64(c))
		}
		return v, nil
	default:
		return []float64{smp.Value}, nil
	}
}

// Late reports whether a sample placed at place is late for a series whose
// newest placed sample is at newest (row D8): the bucket holding newest and
// the one before it are open, and a sample before the start of the one
// before is late.
func Late(newest, place time.Time) bool {
	return place.Before(newest.Truncate(FineStep).Add(-FineStep))
}

// Observe adds one sample to the series key, creating it under the cap. A
// late sample (row D8) is refused with ErrLate and changes nothing: the
// window, the series' previous sample and its latest sample are kept, so the
// next cumulative sample still carries the total. A series' first sample is
// never late, nor is one at or after its newest.
func (s *Store) Observe(key string, sp Spec, smp Sample) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	place := smp.Placed()
	if sr := s.series[key]; sr != nil && sr.has && Late(sr.newest, place) {
		return ErrLate
	}
	sr := s.series[key]
	if sr == nil {
		if len(s.series) >= s.maxSeries {
			s.overflow++
			return ErrCardinality
		}
		sr = &series{spec: sp, cost: SeriesCost(sp)}
		sr.window = s.budget.charge(sr.cost)
		s.series[key] = sr
	}
	if sp.Kind == Gauge || smp.Status != "" {
		sr.latest = smp
		sr.placedAt(place)
		if sr.window {
			b := sr.bucketFor(place)
			b.value, b.status, b.reason = smp.Value, smp.Status, smp.Reason
			b.note(place)
		}
		return nil
	}
	cur, err := vector(sr.spec, smp)
	if err != nil {
		return err
	}
	delta := make([]float64, len(cur))
	if sr.prev != nil {
		prev, err := vector(sr.spec, *sr.prev)
		if err != nil {
			return err
		}
		switch {
		case smp.Start.Equal(sr.prev.Start):
			for i := range cur {
				delta[i] = cur[i] - prev[i]
				if delta[i] < 0 && (sr.spec.Monotonic || sr.spec.Kind == Histogram) && i != 1 {
					return ErrDecrease
				}
			}
		case smp.Start.Equal(smp.Time):
			sr.resets++ // unknown start: a new baseline, nothing counted
		default:
			sr.resets++
			copy(delta, cur) // counted from the new start
		}
	}
	p := smp
	sr.prev, sr.latest = &p, smp
	sr.placedAt(place)
	if sr.window {
		b := sr.bucketFor(place)
		if b.delta == nil {
			b.delta = make([]float64, len(cur))
		}
		if b.n == 0 {
			b.firstDelta = slices.Clone(delta)
		}
		for i := range delta {
			b.delta[i] += delta[i]
		}
		b.note(place)
	}
	return nil
}

// placedAt records a placed sample's placement time.
func (sr *series) placedAt(place time.Time) {
	if !sr.has || place.After(sr.newest) {
		sr.newest, sr.has = place, true
	}
}

func (b *bucket) note(t time.Time) {
	if b.n == 0 || t.Before(b.first) {
		b.first = t
	}
	if b.n == 0 || t.After(b.last) {
		b.last = t
	}
	b.n++
}

// bucketFor returns the fine bucket of t, rolling buckets older than the
// fine span into coarse ones and dropping those older than both spans.
func (sr *series) bucketFor(t time.Time) *bucket {
	start := t.Truncate(FineStep)
	if n := len(sr.buckets); n > 0 && sr.buckets[n-1].start.Equal(start) {
		return sr.buckets[n-1]
	}
	b := &bucket{start: start, step: FineStep}
	i, _ := slices.BinarySearchFunc(sr.buckets, start, func(x *bucket, s time.Time) int { return x.start.Compare(s) })
	if i < len(sr.buckets) && sr.buckets[i].start.Equal(start) {
		return sr.buckets[i]
	}
	sr.buckets = slices.Insert(sr.buckets, i, b)
	sr.roll(t)
	return b
}

func (sr *series) roll(now time.Time) {
	fineFrom := now.Add(-FineSpan)
	coarseFrom := now.Add(-FineSpan - CoarseSpan)
	var out []*bucket
	for _, b := range sr.buckets {
		switch {
		case b.start.Before(coarseFrom):
			continue
		case b.step == FineStep && b.start.Before(fineFrom):
			cs := b.start.Truncate(CoarseStep)
			if n := len(out); n > 0 && out[n-1].step == CoarseStep && out[n-1].start.Equal(cs) {
				mergeBucket(out[n-1], b)
				continue
			}
			c := &bucket{start: cs, step: CoarseStep}
			mergeBucket(c, b)
			out = append(out, c)
		default:
			out = append(out, b)
		}
	}
	sr.buckets = out
}

func mergeBucket(dst, b *bucket) {
	if b.n == 0 {
		return
	}
	if dst.n == 0 {
		dst.firstDelta = slices.Clone(b.firstDelta)
		dst.first = b.first
	}
	if b.delta != nil {
		if dst.delta == nil {
			dst.delta = make([]float64, len(b.delta))
		}
		for i := range b.delta {
			dst.delta[i] += b.delta[i]
		}
	}
	dst.value, dst.status, dst.reason = b.value, b.status, b.reason
	dst.last = b.last
	dst.n += b.n
}

// Read returns the window ending at now of the given length. A series with
// no window reports status "unavailable", reason "window_budget" (row P6).
func (s *Store) Read(key string, tr Transform, length time.Duration, now time.Time, q float64) (Result, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	sr := s.series[key]
	if sr == nil {
		return Result{}, errors.New("window: unknown series")
	}
	if !sr.window {
		return Result{Status: "unavailable", Reason: "window_budget"}, nil
	}
	from := now.Add(-length)
	var in []*bucket
	for _, b := range sr.buckets {
		if !b.start.Before(from) && !b.start.After(now) && b.n > 0 {
			in = append(in, b)
		}
	}
	if tr == Value {
		var r Result
		for _, b := range in {
			r.Points = append(r.Points, Point{Time: b.last, Value: b.value, Status: b.status, Reason: b.reason})
		}
		r.Insufficient = len(r.Points) == 0
		if !r.Insufficient {
			last := r.Points[len(r.Points)-1]
			r.Value, r.Status, r.Reason = last.Value, last.Status, last.Reason
		}
		return r, nil
	}
	if len(in) == 0 || in[0].delta == nil {
		return Result{Insufficient: true}, nil
	}
	total := make([]float64, len(in[0].delta))
	n := 0
	for i, b := range in {
		for j := range b.delta {
			total[j] += b.delta[j]
			if i == 0 {
				total[j] -= b.firstDelta[j] // the delta into the window is not inside it
			}
		}
		n += b.n
	}
	span := in[len(in)-1].last.Sub(in[0].first)
	switch tr {
	case Rate:
		if n < 2 || span <= 0 {
			return Result{Insufficient: true}, nil
		}
		return Result{Value: total[0] / span.Seconds()}, nil
	case Increase:
		if n < 2 {
			return Result{Insufficient: true}, nil
		}
		return Result{Value: total[0]}, nil
	case QuantileOf:
		if sr.spec.Kind != Histogram {
			return Result{}, ErrShape
		}
		h := Hist{Bounds: sr.spec.Bounds, Count: uint64(total[0]), Sum: total[1]}
		for _, c := range total[2:] {
			h.Counts = append(h.Counts, uint64(c))
		}
		v, st := Quantile(q, h)
		if st == "insufficient" {
			return Result{Insufficient: true, Hist: h}, nil
		}
		r := Result{Value: v, Hist: h}
		if st != "" {
			r.Status, r.Reason = st, "overflow_bucket"
		}
		return r, nil
	}
	return Result{}, ErrShape
}

// Merge adds two histograms with identical bounds (rows R7, S6).
func Merge(a, b Hist) (Hist, error) {
	if !slices.Equal(a.Bounds, b.Bounds) || len(a.Counts) != len(b.Counts) {
		return Hist{}, ErrBoundsDiffer
	}
	out := Hist{Bounds: slices.Clone(a.Bounds), Count: a.Count + b.Count, Sum: a.Sum + b.Sum, Counts: make([]uint64, len(a.Counts))}
	for i := range a.Counts {
		out.Counts[i] = a.Counts[i] + b.Counts[i]
	}
	return out, nil
}

// Quantile interpolates q linearly within the bucket that holds its rank, as
// Prometheus' histogram_quantile does. A rank in the overflow bucket returns
// the last finite bound with status "lower_bound"; an empty histogram is
// "insufficient".
func Quantile(q float64, h Hist) (float64, string) {
	var total uint64
	for _, c := range h.Counts {
		total += c
	}
	if total == 0 || len(h.Bounds) == 0 {
		return 0, "insufficient"
	}
	rank := q * float64(total)
	var cum float64
	for i, c := range h.Counts {
		next := cum + float64(c)
		if next >= rank && c > 0 {
			if i == len(h.Bounds) {
				return h.Bounds[len(h.Bounds)-1], "lower_bound"
			}
			upper := h.Bounds[i]
			lower := 0.0
			if i > 0 {
				lower = h.Bounds[i-1]
			} else if upper <= 0 {
				return upper, ""
			}
			return lower + (upper-lower)*(rank-cum)/float64(c), ""
		}
		cum = next
	}
	return h.Bounds[len(h.Bounds)-1], "lower_bound"
}
