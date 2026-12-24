package ring

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

const gen = "0123456789abcdef0123456789abcdef"

func info(inst string, seq uint64) Header {
	return Header{InstanceID: inst, Seq: seq, HasSeq: true, Kind: 1, Severity: 9}
}

func errRec(inst string, seq uint64) Header {
	h := info(inst, seq)
	h.Severity, h.ErrorClass = 17, true
	return h
}

func body(n int) []byte { return []byte(strings.Repeat("x", n)) }

func TestRingAppendPositions(t *testing.T) {
	r := New(gen, 1<<20)
	for i := range 5 {
		pos, ok := r.Append(info("a", uint64(i)), body(10))
		if !ok || pos != uint64(i) {
			t.Fatalf("Append %d = %d, %v", i, pos, ok)
		}
	}
	p, err := r.Read(0, false, 100, nil)
	if err != nil || len(p.Records) != 5 || p.Next != 5 {
		t.Fatalf("Read = %+v, %v", p, err)
	}
	for i, rec := range p.Records {
		if rec.Position != uint64(i) || rec.Generation != gen || rec.Format != Format {
			t.Errorf("record %d header %+v", i, rec.Header)
		}
	}
}

func TestRingCursorExpired(t *testing.T) {
	// Ring of 10 KiB: main partition 9 KiB holds a few 1 KiB records.
	r := New(gen, 10<<10)
	for i := range 4 {
		r.Append(info("a", uint64(i)), body(1000))
	}
	p, err := r.Read(0, false, 2, nil)
	if err != nil || len(p.Records) != 2 {
		t.Fatalf("first page: %+v %v", p, err)
	}
	cursor := p.Next // 2
	for i := 4; i < 40; i++ {
		r.Append(info("a", uint64(i)), body(1000))
	}
	if _, err := r.Read(cursor, true, 10, nil); !errors.Is(err, ErrExpired) {
		t.Fatalf("overwritten cursor: err = %v, want ErrExpired", err)
	}
	// With no cursor the read starts at the oldest complete record.
	p, err = r.Read(0, false, 100, nil)
	if err != nil || len(p.Records) == 0 {
		t.Fatalf("restart read: %+v %v", p, err)
	}
	first := p.Records[0]
	if first.Position != r.Oldest() || len(first.Body) != 1000 {
		t.Errorf("read started at %d (oldest %d), body %d bytes", first.Position, r.Oldest(), len(first.Body))
	}
	for i := 1; i < len(p.Records); i++ {
		if p.Records[i].Position != p.Records[i-1].Position+1 {
			t.Errorf("positions not consecutive at %d", i)
		}
	}
	// A cursor at the oldest retained record is still good.
	if _, err := r.Read(r.Oldest(), true, 1, nil); err != nil {
		t.Errorf("cursor at oldest: %v", err)
	}
	// A cursor beyond the writer is refused.
	if _, err := r.Read(r.Next()+1, true, 1, nil); !errors.Is(err, ErrBadCursor) {
		t.Errorf("cursor beyond writer: %v, want ErrBadCursor", err)
	}
}

func TestRingCorruption(t *testing.T) {
	r := New(gen, 1<<20)
	for i := range 5 {
		r.Append(info("a", uint64(i)), body(20))
	}
	r.corrupt(2)
	p, err := r.Read(0, false, 10, nil)
	if err != nil || len(p.Records) != 2 || p.Next != 2 {
		t.Fatalf("read before the corrupt record: %+v %v", p, err)
	}
	_, err = r.Read(2, true, 10, nil)
	var ce *ResumeError
	if !errors.Is(err, ErrCorrupt) || !errors.As(err, &ce) || ce.Resume != 3 {
		t.Fatalf("corrupt record: err = %v, want ErrCorrupt resuming at 3", err)
	}
	p, err = r.Read(ce.Resume, true, 10, nil)
	if err != nil || len(p.Records) != 2 || p.Records[0].Position != 3 {
		t.Fatalf("resume after corrupt: %+v %v", p, err)
	}
	if got := r.Stats().Corrupt; got != 1 {
		t.Errorf("Stats().Corrupt = %d, want 1", got)
	}
}

func TestRingNewerFormat(t *testing.T) {
	r := New(gen, 1<<20)
	r.Append(info("a", 0), body(5))
	r.Append(info("a", 1), body(5))
	r.setFormat(0, Format+1)
	_, err := r.Read(0, false, 10, nil)
	var re *ResumeError
	if !errors.Is(err, ErrUnsupported) || !errors.As(err, &re) || re.Resume != 1 {
		t.Fatalf("newer format: %v, want ErrUnsupported resuming at 1", err)
	}
}

func TestErrorPartitionSurvives(t *testing.T) {
	r := New(gen, 100<<10)
	pos, _ := r.Append(errRec("a", 0), body(500))
	for i := 1; i <= 2000; i++ {
		r.Append(info("a", uint64(i)), body(500))
	}
	p, err := r.Read(0, false, 500, func(h *Header) bool { return h.ErrorClass })
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Records) != 1 || p.Records[0].Position != pos {
		t.Fatalf("ERROR record lost under an INFO storm: %+v", p.Records)
	}
	st := r.Stats()
	if st.ErrorBytes == 0 || st.ErrorBytes > (100<<10)/10 {
		t.Errorf("error partition bytes %d outside (0, 10%%]", st.ErrorBytes)
	}
	// Only error-class records may occupy the partition.
	if st.MainBytes > (100<<10)-(100<<10)/10 {
		t.Errorf("main partition %d bytes exceeds 90%%", st.MainBytes)
	}
}

func TestEvictionGapsPerInstance(t *testing.T) {
	// An old ERROR record is retained while INFO records of two instances,
	// across a respawn boundary, are evicted: the read starting at the ERROR
	// record reports one evicted gap per instance in (instanceId, seq) terms.
	r := New(gen, 20<<10)
	r.Append(errRec("aaaa", 0), body(500))
	for i := 1; i <= 10; i++ {
		r.Append(info("aaaa", uint64(i)), body(1000))
	}
	for i := 0; i < 30; i++ {
		r.Append(info("bbbb", uint64(i)), body(1000))
	}
	p, err := r.Read(0, false, 1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Records) != 1 || p.Records[0].InstanceID != "aaaa" || !p.Records[0].ErrorClass {
		t.Fatalf("first record %+v", p.Records)
	}
	p2, err := r.Read(p.Next, true, 100, nil)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, g := range p2.Gaps {
		got = append(got, fmt.Sprintf("%s:%d-%d:%s", g.InstanceID, g.From, g.To, g.Reason))
	}
	if len(p2.Gaps) != 2 || p2.Gaps[0].InstanceID != "aaaa" || p2.Gaps[0].From != 1 || p2.Gaps[0].To != 10 ||
		p2.Gaps[1].InstanceID != "bbbb" || p2.Gaps[1].From != 0 || p2.Gaps[1].Reason != "evicted" {
		t.Fatalf("gaps = %v, want aaaa:1-10 and bbbb:0-n evicted", got)
	}
	first := p2.Records[0]
	if first.InstanceID != "bbbb" || first.Seq != p2.Gaps[1].To+1 {
		t.Errorf("first retained record %+v does not follow the gap", first.Header)
	}
	// A second read from the same cursor reports the same gaps; one past
	// them reports none.
	p3, _ := r.Read(p2.Next, true, 100, nil)
	if len(p3.Gaps) != 0 {
		t.Errorf("gaps repeated past the read: %+v", p3.Gaps)
	}
}

func TestInstanceBoundaryMarked(t *testing.T) {
	r := New(gen, 1<<20)
	r.Append(info("aaaa", 0), body(5))
	r.Append(info("aaaa", 1), body(5))
	r.Append(info("bbbb", 0), body(5))
	p, _ := r.Read(0, false, 10, nil)
	if p.Records[0].Boundary || p.Records[1].Boundary || !p.Records[2].Boundary {
		t.Errorf("boundary flags %v %v %v", p.Records[0].Boundary, p.Records[1].Boundary, p.Records[2].Boundary)
	}
}

func TestFilterAdvancesCursor(t *testing.T) {
	r := New(gen, 1<<20)
	for i := range 6 {
		h := info("a", uint64(i))
		h.Kind = uint8(i % 2)
		r.Append(h, body(5))
	}
	p, err := r.Read(0, false, 2, func(h *Header) bool { return h.Kind == 1 })
	if err != nil || len(p.Records) != 2 || p.Records[0].Position != 1 || p.Records[1].Position != 3 || p.Next != 4 {
		t.Fatalf("filtered page %+v %v", p, err)
	}
}

func TestOversizeRecordRefused(t *testing.T) {
	r := New(gen, 10<<10)
	if _, ok := r.Append(info("a", 0), body(20<<10)); ok {
		t.Fatal("a record larger than its partition was accepted")
	}
	if r.Stats().Refused != 1 {
		t.Errorf("Refused = %d", r.Stats().Refused)
	}
}

// runCounts is the number of eviction runs each partition holds.
func (r *Ring) runCounts() (main, errp int) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.main.evictions), len(r.errp.evictions)
}

// logged is what a test wrote at one position.
type logged struct {
	inst       string
	seq        uint64
	errorClass bool
}

// expectGaps is the gap list a read over [from, next-1] must report: every
// position the page did not return, in (instanceId, seq) terms, merged as
// the ring merges runs. A position with no log entry is a failure.
func expectGaps(t *testing.T, log map[uint64]logged, p Page, from uint64) []Gap {
	t.Helper()
	got := map[uint64]bool{}
	for _, rec := range p.Records {
		got[rec.Position] = true
	}
	var out []Gap
	for pos := from; pos < p.Next; pos++ {
		if got[pos] {
			continue
		}
		l, ok := log[pos]
		if !ok {
			t.Fatalf("FAIL position %d was never written", pos)
		}
		if n := len(out); n > 0 && out[n-1].InstanceID == l.inst && out[n-1].To+1 == l.seq {
			out[n-1].To = l.seq
			continue
		}
		out = append(out, Gap{InstanceID: l.inst, From: l.seq, To: l.seq, Reason: "evicted"})
	}
	return out
}

func sameGaps(a, b []Gap) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// TestRingTrim (0046 row D13, record pass 30): Trim evicts the main
// partition's oldest records until n bytes are freed, net of the run bytes it
// adds (row D27), records each eviction as a run, and never touches the error
// partition; n of 0 or less frees nothing.
func TestRingTrim(t *testing.T) {
	r := New(gen, 100<<10)
	log := map[uint64]logged{}
	pos, _ := r.Append(errRec("e", 0), body(100))
	log[pos] = logged{"e", 0, true}
	for i := range 40 {
		pos, _ := r.Append(info("a", uint64(i)), body(1000))
		log[pos] = logged{"a", uint64(i), false}
	}
	st0 := r.Stats()
	for _, n := range []int{0, -1} {
		if got := r.Trim(n); got != 0 || r.Stats() != st0 {
			t.Errorf("FAIL Trim(%d) = %d, stats %+v, want 0 and %+v", n, got, r.Stats(), st0)
		}
	}
	cost := overhead + 1000 + 1
	got := r.Trim(3000)
	st := r.Stats()
	if st.ErrorBytes != st0.ErrorBytes {
		t.Errorf("FAIL Trim touched the error partition: %d bytes, was %d", st.ErrorBytes, st0.ErrorBytes)
	}
	if freed := st0.MainBytes - st.MainBytes; freed != 3*cost {
		t.Errorf("FAIL Trim(3000) freed %d main bytes, want %d (three records)", freed, 3*cost)
	}
	if want := (st0.MainBytes + st0.RunBytes) - (st.MainBytes + st.RunBytes); got != want || got < 3000 {
		t.Errorf("FAIL Trim(3000) = %d, want the net %d and at least 3000", got, want)
	}
	if st.RunBytes != RunCost {
		t.Errorf("FAIL RunBytes = %d after one run, want RunCost %d", st.RunBytes, RunCost)
	}
	p, err := r.Read(0, false, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Records) != 2 || p.Records[0].Position != 0 || p.Records[1].Position != 4 || p.Records[1].Seq != 3 {
		t.Fatalf("FAIL the oldest records were not the ones trimmed: %+v", p.Records)
	}
	if want := []Gap{{InstanceID: "a", From: 0, To: 2, Reason: "evicted"}}; !sameGaps(p.Gaps, want) {
		t.Errorf("FAIL gaps across the trimmed range %+v, want %+v", p.Gaps, want)
	}
	if got := r.Trim(1 << 30); got <= 0 {
		t.Errorf("FAIL Trim above the main partition returned %d", got)
	}
	st = r.Stats()
	if st.MainBytes != 0 || st.ErrorBytes != st0.ErrorBytes {
		t.Errorf("FAIL Trim above the main partition: main %d, error %d (was %d)", st.MainBytes, st.ErrorBytes, st0.ErrorBytes)
	}
	p, err = r.Read(0, false, 10, nil)
	if err != nil {
		t.Fatal(err)
	}
	if want := expectGaps(t, log, p, 0); len(p.Records) != 1 || !sameGaps(p.Gaps, want) {
		t.Errorf("FAIL after emptying: records %d, gaps %+v, want 1 and %+v", len(p.Records), p.Gaps, want)
	}
	if got := r.Trim(1000); got != 0 {
		t.Errorf("FAIL Trim of an empty main partition = %d, want 0", got)
	}
}

// runsScenario writes one error-class record, then 6,000 main-partition
// records of two interleaved instances, so every eviction starts a run, with
// an error-class record after every 1,000: the error records keep the ring's
// oldest position below the main partition's runs, so the runs pass MaxRuns
// (row D25). It fails at the first append after which a partition holds more
// than MaxRuns runs.
func runsScenario(t *testing.T) (*Ring, map[uint64]logged) {
	t.Helper()
	r := New(gen, 100<<10)
	log := map[uint64]logged{}
	add := func(h Header) {
		pos, ok := r.Append(h, body(100))
		if !ok {
			t.Fatalf("append refused")
		}
		log[pos] = logged{h.InstanceID, h.Seq, h.ErrorClass}
		if m, e := r.runCounts(); m > MaxRuns || e > MaxRuns {
			t.Fatalf("FAIL a partition holds %d and %d runs, over MaxRuns %d, at position %d", m, e, MaxRuns, pos)
		}
	}
	add(errRec("e", 0))
	for i := range 6000 {
		inst := []string{"a", "b"}[i%2]
		add(info(inst, uint64(i/2)))
		if (i+1)%1000 == 0 {
			add(errRec("e", uint64((i+1)/1000)))
		}
	}
	return r, log
}

// TestEvictionRunsBounded (0046 row D25, record passes 30 and 31): each
// partition keeps at most MaxRuns runs. Dropping the oldest evicts every
// record of either partition at or below it, so the oldest retained position
// rises past it: a cursor in the dropped range is expired, and no read
// crosses a dropped range without its run.
func TestEvictionRunsBounded(t *testing.T) {
	t.Run("main", func(t *testing.T) {
		r, log := runsScenario(t)
		if r.Stats().RunsDropped == 0 {
			t.Fatalf("FAIL RunsDropped = 0: the scenario never reached the cap")
		}
		// Position 1 is the first record evicted, so it lies in the first
		// run dropped.
		if _, err := r.Read(1, true, 10, nil); !errors.Is(err, ErrExpired) {
			t.Errorf("FAIL a cursor inside a dropped run's range: %v, want ErrExpired", err)
		}
		from := r.Oldest()
		p, err := r.Read(from, true, 500, nil)
		if err != nil {
			t.Fatalf("FAIL a cursor at the oldest retained record: %v", err)
		}
		if want := expectGaps(t, log, p, from); !sameGaps(p.Gaps, want) {
			t.Errorf("FAIL gaps above the dropped runs %+v, want %+v", p.Gaps, want)
		}
		if len(p.Gaps) == 0 {
			t.Errorf("FAIL the read above the dropped runs reports no gap; the scenario keeps some")
		}
	})
	t.Run("error class", func(t *testing.T) {
		r, log := runsScenario(t)
		oldest := r.Oldest()
		if oldest <= 1 {
			t.Fatalf("FAIL Oldest() = %d, not above the first dropped run", oldest)
		}
		if _, err := r.Read(0, true, 10, nil); !errors.Is(err, ErrExpired) {
			t.Errorf("FAIL a cursor at the first error record, below the dropped run: %v, want ErrExpired", err)
		}
		p, err := r.Read(0, false, 500, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(p.Records) == 0 || p.Records[0].Position != oldest {
			t.Fatalf("FAIL a read with no cursor starts at %+v, want the oldest retained record %d", p.Records, oldest)
		}
		if want := expectGaps(t, log, p, oldest); !sameGaps(p.Gaps, want) {
			t.Errorf("FAIL a read with no cursor reports gaps %+v, want %+v", p.Gaps, want)
		}
		ep, err := r.Read(0, false, 500, func(h *Header) bool { return h.ErrorClass })
		if err != nil {
			t.Fatal(err)
		}
		var want []uint64
		for pos, l := range log {
			if l.errorClass && pos >= oldest {
				want = append(want, pos)
			}
		}
		if len(want) == 0 || len(ep.Records) != len(want) {
			t.Errorf("FAIL error records above the dropped run: read %d, want %d (positions %v)", len(ep.Records), len(want), want)
		}
	})
}
