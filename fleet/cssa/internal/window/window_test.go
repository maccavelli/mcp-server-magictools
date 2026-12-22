package window

import (
	"errors"
	"math"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func at(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }

func sum(s *Store, key string, start time.Time, sec int, v float64) error {
	return s.Observe(key, Spec{Kind: Sum, Monotonic: true}, Sample{Time: at(sec), Start: start, Value: v})
}

func TestRateNeedsTwoSamples(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	if err := sum(s, "k", t0, 10, 5); err != nil {
		t.Fatal(err)
	}
	r, err := s.Read("k", Rate, time.Hour, at(20), 0)
	if err != nil || !r.Insufficient {
		t.Fatalf("one sample: %+v %v, want insufficient data", r, err)
	}
	// Two samples at the same time: a zero interval.
	if err := sum(s, "k", t0, 10, 5); err != nil {
		t.Fatal(err)
	}
	r, _ = s.Read("k", Rate, time.Hour, at(20), 0)
	if !r.Insufficient {
		t.Fatalf("zero interval: %+v, want insufficient data", r)
	}
	if err := sum(s, "k", t0, 30, 25); err != nil {
		t.Fatal(err)
	}
	r, _ = s.Read("k", Rate, time.Hour, at(40), 0)
	if r.Insufficient || math.Abs(r.Value-1) > 1e-9 {
		t.Fatalf("two samples 20 s apart, +20: %+v, want rate 1", r)
	}
}

func TestResetAwareDifference(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	_ = sum(s, "k", t0, 10, 100)
	_ = sum(s, "k", t0, 20, 150)
	// Reset with a known new start: the new value counts from that start.
	_ = sum(s, "k", at(25), 30, 20)
	r, err := s.Read("k", Increase, time.Hour, at(40), 0)
	if err != nil || r.Insufficient || r.Value != 70 {
		t.Fatalf("increase across a reset: %+v %v, want 70", r, err)
	}
	r, _ = s.Read("k", Rate, time.Hour, at(40), 0)
	if r.Value < 0 {
		t.Fatalf("negative rate across a reset: %v", r.Value)
	}
}

func TestResetAtBoundAndUnknownStart(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	_ = sum(s, "k", t0, 10, 100)
	_ = sum(s, "k", t0, 20, 150)
	// Unknown start: startTime equals time, a new baseline, nothing counted.
	_ = sum(s, "k", at(30), 30, 40)
	_ = sum(s, "k", at(30), 40, 45)
	r, _ := s.Read("k", Increase, time.Hour, at(50), 0)
	if r.Value != 55 {
		t.Fatalf("increase = %v, want 50+5 (the unknown-start value not differenced against 150)", r.Value)
	}
	if s.Resets("k") != 1 {
		t.Errorf("resets = %d, want 1", s.Resets("k"))
	}
}

func TestMonotonicDecreaseRejected(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	_ = sum(s, "k", t0, 10, 100)
	if err := sum(s, "k", t0, 20, 90); !errors.Is(err, ErrDecrease) {
		t.Fatalf("decrease with an unchanged start: %v, want ErrDecrease", err)
	}
	if l, _ := s.Latest("k"); l.Value != 100 {
		t.Errorf("rejected sample stored: latest %v", l.Value)
	}
	// An up-down counter may decrease.
	if err := s.Observe("u", Spec{Kind: Sum}, Sample{Time: at(10), Start: t0, Value: 5}); err != nil {
		t.Fatal(err)
	}
	if err := s.Observe("u", Spec{Kind: Sum}, Sample{Time: at(20), Start: t0, Value: 3}); err != nil {
		t.Fatalf("up-down decrease: %v", err)
	}
}

func TestNoCumulativeSummation(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	for i := 1; i <= 3; i++ {
		_ = sum(s, "k", t0, i*10, 100)
	}
	r, _ := s.Read("k", Increase, time.Hour, at(40), 0)
	if r.Value != 0 {
		t.Fatalf("100+100+100 cumulative: increase %v, want 0", r.Value)
	}
}

func TestMergeNotAverage(t *testing.T) {
	bounds := []float64{1, 2, 4}
	a := Hist{Bounds: bounds, Counts: []uint64{100, 0, 0, 0}} // all fast
	b := Hist{Bounds: bounds, Counts: []uint64{0, 0, 2, 0}}   // two slow
	m, err := Merge(a, b)
	if err != nil {
		t.Fatal(err)
	}
	q, _ := Quantile(0.99, m)
	qa, _ := Quantile(0.99, a)
	qb, _ := Quantile(0.99, b)
	if avg := (qa + qb) / 2; math.Abs(q-avg) < 1e-9 {
		t.Fatalf("p99 of the merge equals the average of p99s (%v)", q)
	}
	// Rank 0.99*102 = 100.98 falls in (2,4]: 2 + 2*(0.98/2).
	if math.Abs(q-2.98) > 1e-9 {
		t.Fatalf("p99 of the merged histogram = %v, want 2.98", q)
	}
	if _, err := Merge(a, Hist{Bounds: []float64{1, 2, 5}, Counts: []uint64{0, 0, 0, 0}}); !errors.Is(err, ErrBoundsDiffer) {
		t.Fatalf("merge of different bounds: %v", err)
	}
}

func TestQuantileInterpolation(t *testing.T) {
	h := Hist{Bounds: []float64{1, 2, 4}, Counts: []uint64{0, 10, 0, 0}}
	v, st := Quantile(0.5, h)
	if st != "" || math.Abs(v-1.5) > 1e-9 {
		t.Fatalf("median inside (1,2]: %v %q, want 1.5", v, st)
	}
	h = Hist{Bounds: []float64{1, 2, 4}, Counts: []uint64{1, 0, 0, 9}}
	v, st = Quantile(0.9, h)
	if st != "lower_bound" || v != 4 || math.IsInf(v, 1) {
		t.Fatalf("rank in the overflow bucket: %v %q, want 4 lower_bound", v, st)
	}
	if _, st := Quantile(0.5, Hist{Bounds: []float64{1}, Counts: []uint64{0, 0}}); st != "insufficient" {
		t.Fatalf("empty histogram: %q", st)
	}
}

func TestHistogramWindowQuantile(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	sp := Spec{Kind: Histogram, Bounds: []float64{1, 2, 4}}
	obs := func(sec int, c []uint64) {
		var n uint64
		for _, x := range c {
			n += x
		}
		if err := s.Observe("h", sp, Sample{Time: at(sec), Start: t0, Hist: Hist{Bounds: sp.Bounds, Counts: c, Count: n}}); err != nil {
			t.Fatal(err)
		}
	}
	obs(10, []uint64{5, 0, 0, 0})
	obs(20, []uint64{5, 10, 0, 0})
	r, err := s.Read("h", QuantileOf, time.Hour, at(30), 0.5)
	if err != nil || math.Abs(r.Value-1.5) > 1e-9 {
		t.Fatalf("window median over the differences: %+v %v, want 1.5", r, err)
	}
}

func TestWindowBudget(t *testing.T) {
	per := SeriesCost(Spec{Kind: Sum})
	b := NewBudget(per*2, nil)
	s := NewStore(b, 2000)
	for _, k := range []string{"a", "b", "c"} {
		if err := sum(s, k, t0, 10, 1); err != nil {
			t.Fatal(err)
		}
		_ = sum(s, k, t0, 20, 2)
	}
	r, err := s.Read("c", Increase, time.Hour, at(30), 0)
	if err != nil || r.Status != "unavailable" || r.Reason != "window_budget" {
		t.Fatalf("third series beyond the budget: %+v %v", r, err)
	}
	if l, ok := s.Latest("c"); !ok || l.Value != 2 {
		t.Fatalf("series beyond the budget lost its latest value: %+v %v", l, ok)
	}
	if b.Exhausted() != 1 {
		t.Errorf("Exhausted = %d, want 1", b.Exhausted())
	}
	// A histogram is charged at its real bucket size.
	if SeriesCost(Spec{Kind: Histogram, Bounds: make([]float64, 16)}) <= per {
		t.Error("a histogram series costs no more than a sum")
	}
	// The shared total binds a source budget too.
	total := NewBudget(per, nil)
	src := NewBudget(per*4, total)
	s2 := NewStore(src, 2000)
	_ = sum(s2, "a", t0, 10, 1)
	_ = sum(s2, "b", t0, 10, 1)
	if r, _ := s2.Read("b", Increase, time.Hour, at(30), 0); r.Reason != "window_budget" {
		t.Errorf("total budget not enforced: %+v", r)
	}
}

func TestSeriesCap(t *testing.T) {
	s := NewStore(NewBudget(1<<40, nil), 3)
	for _, k := range []string{"a", "b", "c"} {
		if err := sum(s, k, t0, 10, 1); err != nil {
			t.Fatal(err)
		}
	}
	if err := sum(s, "d", t0, 10, 1); !errors.Is(err, ErrCardinality) {
		t.Fatalf("fourth series over a cap of 3: %v", err)
	}
	if err := sum(s, "a", t0, 20, 2); err != nil {
		t.Fatalf("existing series refused at the cap: %v", err)
	}
	if s.Overflow() != 1 {
		t.Errorf("Overflow = %d", s.Overflow())
	}
}

func TestOldBucketsRollToCoarse(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	for i := 0; i <= 2*3600; i += 10 {
		_ = sum(s, "k", t0, i, float64(i))
	}
	r, _ := s.Read("k", Increase, 2*time.Hour, at(2*3600), 0)
	if math.Abs(r.Value-float64(2*3600-10)) > 1e-6 && math.Abs(r.Value-float64(2*3600)) > 1e-6 {
		t.Fatalf("2 h increase over fine and coarse buckets = %v", r.Value)
	}
	if n := s.buckets("k"); n > Buckets {
		t.Errorf("series holds %d buckets, more than %d", n, Buckets)
	}
}
