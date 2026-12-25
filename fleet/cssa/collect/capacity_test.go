package collect

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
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

// errorOnly is a 1 MiB ring holding n error-class records of 1,000 bytes:
// its error partition only, which no Trim frees.
func errorOnly(t *testing.T, n int) *ring.Ring {
	t.Helper()
	r := ring.New(gen, 1<<20)
	for i := range n {
		if _, ok := r.Append(hdr("e", uint64(i), true), []byte(strings.Repeat("e", 1000))); !ok {
			t.Fatalf("error record %d refused", i)
		}
	}
	return r
}

// TestGatewayTrimUntrimmable is rows D13 and D29's recomputed share (record
// pass 37's delta review): a ring that frees nothing leaves the trimmable
// pool and the share is recomputed over the rings left. The review's case:
// ring A, 90 error records (95,850 bytes), larger than ring B, 60 main
// records (63,900 bytes), with the cap 30,000 below their sum, ends at or
// under the cap with A's error bytes kept and B trimmed. Two error-only
// rings with the cap below their sum: the trim returns, nothing changed.
func TestGatewayTrimUntrimmable(t *testing.T) {
	a := errorOnly(t, 90)
	b := ring.New(gen, 1<<20)
	fill(t, b, "a", 60, 1000)
	rings := []*ring.Ring{a, b}
	before := totalOf(rings)
	if sa, sb := a.Stats(), b.Stats(); sa.MainBytes != 0 || sa.ErrorBytes <= sb.MainBytes || sb.ErrorBytes != 0 {
		t.Fatalf("the case's rings: a %+v, b %+v; want a error-only and larger than b, b main-only", sa, sb)
	}
	total := before - 30000
	errBefore := a.Stats().ErrorBytes
	trimRings(rings, 0, total)
	if got := totalOf(rings); got > total {
		t.Errorf("FAIL the total after the trim: %d, over the cap %d (was %d); b's main bytes %d still trimmable",
			got, total, before, b.Stats().MainBytes)
	}
	if got := a.Stats().ErrorBytes; got != errBefore {
		t.Errorf("FAIL a's error partition trimmed: %d bytes, was %d", got, errBefore)
	}

	x, y := errorOnly(t, 50), errorOnly(t, 40)
	both := []*ring.Ring{x, y}
	held := totalOf(both)
	trimRings(both, 0, held/2) // returns: nothing above its share can free a byte
	if got := totalOf(both); got != held {
		t.Errorf("FAIL two error-only rings: %d bytes after the trim, want all %d kept", got, held)
	}
}

// gatewayCharge is the gateway's total as row D29 counts it, over every kept
// source: both rings' records and run lists and the kept latest records; with
// the latest records kept and the evictions, by source.
func gatewayCharge(r *rig) (total, kept int, evicted map[string]int64) {
	stores := r.c.sourceStores()
	total = latestBytes(stores)
	evicted = map[string]int64{}
	for _, st := range stores {
		kept += len(st.Latest.SeriesRecords())
		for _, rg := range st.Rings {
			s := rg.Stats()
			total += charged(s)
			evicted[st.Source] += s.Evicted
		}
	}
	return total, kept, evicted
}

// gaugeBatch is 100 svc.level samples from seq from, over the series k=a, b
// and c.
func gaugeBatch(instance, managed string, from uint64) wire.ExportParams {
	rs := make([]cssa.Record, 0, 100)
	for i := range uint64(100) {
		rs = append(rs, level(from+i, []string{"a", "b", "c"}[i%3], int64(i)))
	}
	return exportOf(instance, managed, rs...)
}

// TestGatewayTotalTrimmed is row D29 (record pass 37): the collector trims
// the gateway's rings after each batch that stored a record, over every kept
// source, so after each reply the total (both sources' rings and their kept
// latest records) is at or under it, the latest records all kept; both
// sources' rings have evicted by the end. Two producers exporting at once end
// under it too. Unset, the total is GatewayRingTotal.
func TestGatewayTotalTrimmed(t *testing.T) {
	if c := (&Collector{}); c.gatewayTotal() != 128<<20 {
		t.Errorf("FAIL the unset total: %d, want 128 MiB", c.gatewayTotal())
	}
	const total = 64 << 10
	r := newRig(t, func(c *Collector) { c.ringTotal = total })
	open := func(managed, instance string) *client {
		cl, _ := r.session(producerHello(r.producer(managed), wire.ProfileDefault, instance))
		putCatalog(t, cl)
		return cl
	}
	alpha, beta := open("alpha", instA), open("beta", instB)
	stored := 0
	for i := range uint64(10) {
		for _, p := range []struct {
			cl                *client
			instance, managed string
		}{{alpha, instA, "alpha"}, {beta, instB, "beta"}} {
			res := exportParams(t, p.cl, gaugeBatch(p.instance, p.managed, 1+100*i))
			if len(res.Accepted) != 1 || res.Accepted[0] != (wire.SeqRange{1 + 100*i, 100 + 100*i}) {
				t.Fatalf("FAIL %s's batch %d: %+v, want all 100 accepted", p.managed, i, res)
			}
			got, kept, _ := gatewayCharge(r)
			if got > total {
				t.Errorf("FAIL after %s's batch %d the gateway holds %d bytes, over its total %d", p.managed, i, got, total)
			}
			want := 6 // three series a source
			if stored == 0 {
				want = 3
			}
			if kept != want {
				t.Errorf("FAIL after %s's batch %d %d latest records kept, want %d, every series' record", p.managed, i, kept, want)
			}
			stored++
		}
	}
	if got, _, ev := gatewayCharge(r); ev["alpha"] == 0 || ev["beta"] == 0 {
		t.Errorf("FAIL evictions by source %v after %d batches (%d bytes held): want both sources' rings trimmed", ev, stored, got)
	}

	// Concurrent: both producers export ten batches at once.
	var wg sync.WaitGroup
	errs := make(chan string, 20)
	for _, p := range []struct {
		cl                *client
		instance, managed string
	}{{alpha, instA, "alpha"}, {beta, instB, "beta"}} {
		wg.Go(func() {
			for i := range uint64(10) {
				m, _, err := p.cl.call(wire.MethodExport, gaugeBatch(p.instance, p.managed, 1001+100*i))
				if err != nil || m.Error != nil {
					errs <- fmt.Sprintf("%s's concurrent batch %d: %+v %v", p.managed, i, m.Error, err)
					return
				}
			}
		})
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Errorf("FAIL %s", e)
	}
	if got, kept, _ := gatewayCharge(r); got > total || kept != 6 {
		t.Errorf("FAIL after the concurrent batches: %d bytes over the total %d, or %d latest records kept, want 6", got, total, kept)
	}
}
