package collect

import (
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
)

const gen = "0123456789abcdef0123456789abcdef"

func hdr(inst string, seq uint64, errClass bool) ring.Header {
	return ring.Header{InstanceID: inst, Seq: seq, HasSeq: true, Kind: 1, Severity: 9, ErrorClass: errClass}
}

func fill(t *testing.T, r *ring.Ring, inst string, n, size int) {
	t.Helper()
	for i := range n {
		if _, ok := r.Append(hdr(inst, uint64(i), false), []byte(strings.Repeat("x", size))); !ok {
			t.Fatalf("append refused")
		}
	}
}

func totalOf(rings []*ring.Ring) int {
	sum := 0
	for _, r := range rings {
		sum += charged(r.Stats())
	}
	return sum
}

// TestGatewayRingCapEviction (0046 row D13): at the gateway's total, the
// largest ring above its share is trimmed oldest first, with evicted gaps
// in exact seq, and no error partition is trimmed.
func TestGatewayRingCapEviction(t *testing.T) {
	big, mid, small := ring.New(gen, 1<<20), ring.New(gen, 1<<20), ring.New(gen, 1<<20)
	rings := []*ring.Ring{big, mid, small}
	for i, r := range rings {
		if _, ok := r.Append(hdr("e", 0, true), []byte(strings.Repeat("e", 500))); !ok {
			t.Fatal("error record refused")
		}
		fill(t, r, "a", []int{400, 120, 40}[i], 1000)
	}
	before := make([]ring.Stats, len(rings))
	for i, r := range rings {
		before[i] = r.Stats()
	}
	total := totalOf(rings) - 100<<10
	trimRings(rings, 0, total)
	if got := totalOf(rings); got > total {
		t.Errorf("FAIL the total is %d after the trim, over %d", got, total)
	}
	for i, r := range rings {
		st := r.Stats()
		if st.ErrorBytes != before[i].ErrorBytes {
			t.Errorf("FAIL ring %d's error partition trimmed: %d bytes, was %d", i, st.ErrorBytes, before[i].ErrorBytes)
		}
		if i > 0 && st.MainBytes != before[i].MainBytes {
			t.Errorf("FAIL ring %d trimmed; only the largest is above its share", i)
		}
	}
	if big.Stats().MainBytes >= before[0].MainBytes {
		t.Fatalf("FAIL the largest ring was not trimmed")
	}
	p, err := big.Read(0, false, 2, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Gaps) != 1 || p.Gaps[0].InstanceID != "a" || p.Gaps[0].From != 0 || p.Gaps[0].Reason != "evicted" ||
		len(p.Records) != 2 || p.Records[1].Seq != p.Gaps[0].To+1 {
		t.Errorf("FAIL the trimmed range is not its oldest records in exact seq: records %+v, gaps %+v", p.Records, p.Gaps)
	}
}

// TestGatewayCapCountsRuns (0046 row D27): run lists count toward the
// gateway's total at RunCost a run. With every eviction starting a run, the
// records alone stay under the total and the run bytes take it over, so the
// trim runs; RunBytes is the runs held times RunCost, and falls when prune
// drops runs.
func TestGatewayCapCountsRuns(t *testing.T) {
	r := ring.New(gen, 100<<10)
	if _, ok := r.Append(hdr("e", 0, true), []byte(strings.Repeat("e", 100))); !ok {
		t.Fatal("error record refused")
	}
	for i := range 2000 {
		inst := []string{"a", "b"}[i%2]
		r.Append(hdr(inst, uint64(i/2), false), []byte(strings.Repeat("x", 100)))
	}
	runsHeld := func() int {
		p, err := r.Read(0, false, 100000, nil)
		if err != nil {
			t.Fatal(err)
		}
		return len(p.Gaps)
	}
	st := r.Stats()
	if want := runsHeld() * ring.RunCost; st.RunBytes != want || st.RunBytes == 0 {
		t.Fatalf("FAIL RunBytes = %d, want the %d runs held times RunCost", st.RunBytes, want/ring.RunCost)
	}
	records := st.MainBytes + st.ErrorBytes
	total := records + st.RunBytes/2
	trimRings([]*ring.Ring{r}, 0, total)
	after := r.Stats()
	if got := charged(after); got > total {
		t.Errorf("FAIL the run bytes took the total over and no trim ran: %d over %d", got, total)
	}
	if after.MainBytes >= st.MainBytes {
		t.Errorf("FAIL no record was trimmed: main %d, was %d", after.MainBytes, st.MainBytes)
	}
	// Error records evict the first one, the oldest position rises, and
	// prune drops the runs below it.
	held := after.RunBytes
	for i := 1; i < 200; i++ {
		r.Append(hdr("e", uint64(i), true), []byte(strings.Repeat("e", 100)))
	}
	if got := r.Stats().RunBytes; got >= held || got != runsHeld()*ring.RunCost {
		t.Errorf("FAIL RunBytes = %d after prune, was %d; want the runs held (%d) times RunCost", got, held, runsHeld())
	}
}
