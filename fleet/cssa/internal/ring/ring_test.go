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
