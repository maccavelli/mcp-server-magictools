package window

import (
	"errors"
	"testing"
	"time"
)

// TestLateSamples is row D8 in the window (record pass 36): the bucket
// holding a series' newest placed sample and the one before it are open, and
// a sample placed before them is late: refused with ErrLate, the window, the
// previous sample and the latest sample unchanged, so the next cumulative
// sample still carries the total. A series' first sample is never late.
func TestLateSamples(t *testing.T) {
	s := NewStore(NewBudget(16<<20, nil), 2000)
	if err := sum(s, "k", t0, 100, 10); err != nil {
		t.Fatal(err)
	}
	// The newest is in [100 s, 110 s): 85 s is before 90 s, the start of
	// the bucket before it.
	if err := sum(s, "k", t0, 85, 12); !errors.Is(err, ErrLate) {
		t.Fatalf("FAIL a sample at 85 s after one at 100 s: %v, want ErrLate", err)
	}
	if got, _ := s.Latest("k"); !got.Time.Equal(at(100)) || got.Value != 10 {
		t.Errorf("FAIL the latest sample after a late one: %+v, want 10 at 100 s", got)
	}
	if err := sum(s, "k", t0, 120, 20); err != nil {
		t.Fatal(err)
	}
	r, err := s.Read("k", Increase, time.Hour, at(120), 0)
	if err != nil || r.Insufficient || r.Value != 10 {
		t.Errorf("FAIL the increase from 100 s to 120 s: %+v %v, want 10 (the late sample neither counted nor moved the base)", r, err)
	}
	// A gauge: no bucket before 90 s holds a point; 95 s, in the bucket
	// before the newest, is placed; 89.9 s is late.
	g := Spec{Kind: Gauge}
	obs := func(at time.Time, v float64) error { return s.Observe("g", g, Sample{Time: at, Value: v}) }
	if err := obs(at(100), 1); err != nil {
		t.Fatal(err)
	}
	if err := obs(at(90).Add(-100*time.Millisecond), 2); !errors.Is(err, ErrLate) {
		t.Errorf("FAIL a gauge sample at 89.9 s: %v, want ErrLate", err)
	}
	if err := obs(at(95), 3); err != nil {
		t.Errorf("FAIL a gauge sample at 95 s, in the bucket before the newest: %v, want placed", err)
	}
	gv, err := s.Read("g", Value, time.Hour, at(120), 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range gv.Points {
		if p.Time.Before(at(90)) {
			t.Errorf("FAIL a point at %v, before 90 s: the late sample was placed", p.Time)
		}
	}
	if len(gv.Points) != 2 {
		t.Errorf("FAIL the gauge's points: %+v, want 95 s and 100 s", gv.Points)
	}
	// A series' first sample is placed whatever its time.
	if err := s.Observe("first", g, Sample{Time: at(5), Value: 1}); err != nil {
		t.Errorf("FAIL a series' first sample at 5 s: %v, want placed", err)
	}
	// A placement time (row D7) decides, not the sample's own time.
	if err := s.Observe("g", g, Sample{Time: at(10), Place: at(100), Value: 4}); err != nil {
		t.Errorf("FAIL a sample sent at 10 s placed at 100 s: %v, want placed", err)
	}
}
