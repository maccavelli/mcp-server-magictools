package export

import (
	jsonv2 "encoding/json/v2"
	"strconv"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// policyEvent is one cssa.policy.changed read back from the default ring.
type policyEvent struct {
	at time.Duration // after t0
	p  wire.PolicyChanged
}

// policyEvents reads every cssa.policy.changed the engine admitted, in seq
// order.
func policyEvents(t *testing.T, r *rig) []policyEvent {
	t.Helper()
	page, err := r.e.Stores(core.Mint()).Rings[core.ChannelDefault].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	var out []policyEvent
	for _, rr := range page.Records {
		rec, err := cssa.DecodeRecord(rr.Body)
		if err != nil {
			t.Fatal(err)
		}
		if rec.Event == nil || rec.Event.Name != wire.EventPolicyChanged {
			continue
		}
		if rec.Scope.Name != "cssa" {
			t.Errorf("FAIL %s emitted with scope %q, want cssa", wire.EventPolicyChanged, rec.Scope.Name)
		}
		var p wire.PolicyChanged
		if err := jsonv2.Unmarshal(rec.Event.Payload, &p); err != nil {
			t.Fatal(err)
		}
		out = append(out, policyEvent{at: rec.Time.Sub(t0), p: p})
	}
	return out
}

// lastDefaultSeq is the seq of the last record in the default ring.
func lastDefaultSeq(t *testing.T, r *rig) uint64 {
	t.Helper()
	page, err := r.e.Stores(core.Mint()).Rings[core.ChannelDefault].Read(0, false, 100000, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Records) == 0 {
		t.Fatal("the default ring is empty")
	}
	rec, err := cssa.DecodeRecord(page.Records[len(page.Records)-1].Body)
	if err != nil {
		t.Fatal(err)
	}
	return rec.Seq
}

func outboxRecords(l *lane) int {
	n := 0
	for _, b := range l.outbox {
		n += b.count
	}
	return n
}

func (r *rig) pressure() int { return r.x.pressure.Pressure() }

// checkEvents fails unless the events are want, in order.
func checkEvents(t *testing.T, what string, got []policyEvent, want []policyEvent) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("FAIL %s: %d %s events %+v, want %d %+v", what, len(got), wire.EventPolicyChanged, got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("FAIL %s: event %d is %+v, want %+v", what, i, got[i], want[i])
		}
	}
}

func hw(at time.Duration, interval int, shedding bool) policyEvent {
	return policyEvent{at: at, p: wire.PolicyChanged{Trigger: triggerHighWater, AdmissionFloor: "info", ExportIntervalSeconds: interval, Shedding: shedding}}
}

func rec(at time.Duration, interval int) policyEvent {
	return policyEvent{at: at, p: wire.PolicyChanged{Trigger: triggerRecovered, AdmissionFloor: "info", ExportIntervalSeconds: interval}}
}

// TestAdaptivePressurePolicy is rows P2, P11 and P12 (record passes 25 and
// 26): each lane is judged on its own queue of 4,096 unsent records at its
// ticks, high water at 3,072, recovered below 2,048, no change between; the
// log lane's high water raises the pressure floor to INFO, the default lane's
// doubles its cadence at each export tick up to 30 s; each change emits one
// cssa.policy.changed with admissionFloor info, shedding whether the lane's
// queue is full, and the default lane's cadence.
func TestAdaptivePressurePolicy(t *testing.T) {
	t.Run("log lane marks", testLogLaneMarks)
	t.Run("shedding", testPolicyShedding)
	t.Run("default lane cadence", testDefaultLaneCadence)
}

// testLogLaneMarks is P11's marks on the log lane and P2's floor: 3,071
// unfloored, 3,072 floored with one high_water event, 2,048 still floored,
// 2,047 cleared with one recovered event.
func testLogLaneMarks(t *testing.T) {
	lim := defaultLimits()
	lim.MaxOutboxRecords = 1024
	r := newRig(t, rigOptions{logs: true, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.col.setHold(wire.ProfileLogs, true)
	for i := range highWater - 1 + 1024 {
		r.emit(logRec(cssa.LevelInfoNumber, "p"+strconv.Itoa(i)))
	}
	r.until(wire.ProfileLogs, "3,071 queued behind a full outbox", func(l *lane) bool {
		return len(l.queue) == highWater-1 && outboxRecords(l) == 1024
	})
	r.advance(time.Second)
	if p := r.pressure(); p != 0 {
		t.Errorf("FAIL the log lane at 3,071 raised the floor to %d", p)
	}
	checkEvents(t, "at 3,071", policyEvents(t, r), nil)
	r.emit(logRec(cssa.LevelInfoNumber, "the 3,072nd"))
	r.advance(time.Second)
	if p := r.pressure(); p != cssa.LevelInfoNumber {
		t.Errorf("FAIL the log lane at 3,072: floor %d, want INFO (%d)", p, cssa.LevelInfoNumber)
	}
	checkEvents(t, "at 3,072", policyEvents(t, r), []policyEvent{hw(2*time.Second, 1, false)})
	r.advance(time.Second)
	if every := r.x.logs.every(); every != time.Second {
		t.Errorf("FAIL the log lane's cadence is %v at high water, want 1s", every)
	}
	r.col.release(wire.ProfileLogs, 4)
	r.until(wire.ProfileLogs, "drained to 2,048", func(l *lane) bool { return len(l.queue) == recoverBelow && outboxRecords(l) == 1024 })
	r.advance(time.Second)
	if p := r.pressure(); p != cssa.LevelInfoNumber {
		t.Errorf("FAIL the log lane drained to 2,048: floor %d, want still INFO", p)
	}
	checkEvents(t, "at 2,048", policyEvents(t, r), []policyEvent{hw(2*time.Second, 1, false)})
	r.col.mu.Lock()
	lim.MaxOutboxRecords = 1025
	r.col.limits[wire.ProfileLogs] = lim
	r.col.mu.Unlock()
	m := r.tr.mark()
	r.lost(wire.ProfileLogs)
	r.advance(100 * time.Millisecond)
	r.connected(wire.ProfileLogs, m)
	r.until(wire.ProfileLogs, "drained to 2,047", func(l *lane) bool { return len(l.queue) == recoverBelow-1 })
	r.advance(time.Second)
	if p := r.pressure(); p != 0 {
		t.Errorf("FAIL the log lane drained to 2,047: floor %d, want cleared", p)
	}
	checkEvents(t, "at 2,047", policyEvents(t, r), []policyEvent{hw(2*time.Second, 1, false), rec(5*time.Second+100*time.Millisecond, 1)})
}

// testPolicyShedding is P11's shedding member: false with the log lane's
// queue one short of full, true at full.
func testPolicyShedding(t *testing.T) {
	for _, n := range []int{queueRecords - 1, queueRecords} {
		t.Run(strconv.Itoa(n), func(t *testing.T) {
			lim := defaultLimits()
			lim.MaxOutboxRecords = 0
			r := newRig(t, rigOptions{logs: true, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
			r.connected(wire.ProfileDefault, 0)
			r.connected(wire.ProfileLogs, 0)
			for i := range n {
				r.emit(logRec(cssa.LevelErrorNumber, "e"+strconv.Itoa(i)))
			}
			r.until(wire.ProfileLogs, "the queue filled", func(l *lane) bool { return len(l.queue) == n })
			r.advance(time.Second)
			checkEvents(t, "queue "+strconv.Itoa(n), policyEvents(t, r), []policyEvent{hw(time.Second, 1, n == queueRecords)})
		})
	}
}

// queued is a lane's queue length and its pending gap ranges, read under its
// lock.
func queued(l *lane) (int, []wire.Gap) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.queue), append([]wire.Gap(nil), l.gaps...)
}

// TestErrorReserveOnLogLaneOnly is row P14 (record pass 28): the default lane
// keeps no reserve and admits records until its queue holds 4,096, so its
// cssa.policy.changed carries shedding true only when the queue is full; the
// log lane keeps P1's 10 % reserve for ERROR and FATAL. Enqueue is
// synchronous with Emit and no outbox has room, so each queue is read as the
// records left it.
func TestErrorReserveOnLogLaneOnly(t *testing.T) {
	for _, n := range []int{queueRecords - 1, queueRecords} {
		t.Run("default lane "+strconv.Itoa(n), func(t *testing.T) {
			lim := defaultLimits()
			lim.MaxOutboxRecords = 0
			r := newRig(t, rigOptions{limits: map[string]wire.Limits{wire.ProfileDefault: lim}})
			r.connected(wire.ProfileDefault, 0)
			emitted := n
			if n == queueRecords {
				emitted++ // one past full
			}
			for i := range emitted {
				r.emit(gaugeRec(int64(i)))
			}
			got, gaps := queued(r.lane(wire.ProfileDefault))
			if got != n {
				t.Fatalf("FAIL the default lane holds %d of %d records, want %d: it keeps no reserve", got, emitted, n)
			}
			shed := 0
			for _, g := range gaps {
				if g.Reason == reasonShed {
					shed += int(g.To - g.From + 1)
				}
			}
			if want := emitted - n; shed != want {
				t.Errorf("FAIL %d records pending as shed on the default lane, want %d (gaps %v)", shed, want, gaps)
			}
			if n == queueRecords {
				last := lastDefaultSeq(t, r)
				if len(gaps) == 0 {
					t.Errorf("FAIL the record past the full queue, seq %d, is not pending as shed (no gaps)", last)
				} else if g := gaps[len(gaps)-1]; g.Reason != reasonShed || g.From > last || g.To < last {
					t.Errorf("FAIL the record past the full queue, seq %d, is not pending as shed (gaps %v)", last, gaps)
				}
			}
			r.advance(time.Second)
			checkEvents(t, "the default lane at "+strconv.Itoa(n), policyEvents(t, r), []policyEvent{hw(time.Second, 1, n == queueRecords)})
		})
	}
	t.Run("log lane", func(t *testing.T) {
		lim := defaultLimits()
		lim.MaxOutboxRecords = 0
		r := newRig(t, rigOptions{logs: true, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
		r.connected(wire.ProfileDefault, 0)
		r.connected(wire.ProfileLogs, 0)
		reserve := queueRecords * reserveShare / 100
		for i := range queueRecords {
			r.emit(logRec(cssa.LevelInfoNumber, "i"+strconv.Itoa(i)))
		}
		if got, _ := queued(r.lane(wire.ProfileLogs)); got != queueRecords-reserve {
			t.Errorf("FAIL the log lane holds %d of %d INFO records, want %d: its 10 %% reserve is kept for ERROR and FATAL", got, queueRecords, queueRecords-reserve)
		}
		for i := range reserve + 1 {
			r.emit(logRec(cssa.LevelErrorNumber, "e"+strconv.Itoa(i)))
		}
		if got, _ := queued(r.lane(wire.ProfileLogs)); got != queueRecords {
			t.Errorf("FAIL the log lane holds %d after %d ERROR records, want %d: ERROR fills the reserve", got, reserve+1, queueRecords)
		}
	})
}

// testDefaultLaneCadence is P12's step on the default lane: intervals 1, 2,
// 4, 8, 16, 30 and 30 s, one event per change, the floor left unset, the
// log lane's event carrying the default lane's 4 s, the source live through
// the step, and recovery to 1 s.
func testDefaultLaneCadence(t *testing.T) {
	lim := defaultLimits()
	lim.MaxOutboxRecords = 0
	r := newRig(t, rigOptions{logs: true, interval: 2 * time.Second,
		limits: map[string]wire.Limits{wire.ProfileDefault: lim, wire.ProfileLogs: lim}})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	for i := range highWater {
		r.emit(gaugeRec(int64(i)))
	}
	r.until(wire.ProfileDefault, "3,072 queued", func(l *lane) bool { return len(l.queue) == highWater })
	hb0 := r.tr.mark()
	for s := 1; s <= 92; s++ {
		r.advance(time.Second)
		if s == 4 {
			if p := r.pressure(); p != 0 {
				t.Errorf("FAIL the default lane at high water raised the floor to %d", p)
			}
			for i := range highWater {
				r.emit(logRec(cssa.LevelInfoNumber, "l"+strconv.Itoa(i)))
			}
		}
	}
	sec := func(n int) time.Duration { return time.Duration(n) * time.Second }
	checkEvents(t, "the default lane held at high water", policyEvents(t, r), []policyEvent{
		hw(sec(1), 1, false), hw(sec(2), 2, false), hw(sec(4), 4, false),
		hw(sec(5), 4, false), // the log lane's, the default lane's cadence at 4 s
		hw(sec(8), 8, false), hw(sec(16), 16, false), hw(sec(32), 30, false),
	})
	d := r.lane(wire.ProfileDefault)
	d.mu.Lock()
	next := d.nextTick
	d.mu.Unlock()
	if want := t0.Add(sec(122)); !next.Equal(want) {
		t.Errorf("FAIL the default lane's next export tick is %v, want %v (ticks at 62 s and 92 s, 30 s apart)", next.Sub(t0), want.Sub(t0))
	}
	if every := r.x.logs.every(); every != time.Second {
		t.Errorf("FAIL the log lane's cadence is %v at high water, want 1s", every)
	}
	// The source stays live through the step: a heartbeat at least every
	// declared interval (2 s), as no export is in flight (section 8; D11).
	r.tr.mu.Lock()
	last := t0
	beats := 0
	for _, e := range r.tr.events[hb0:] {
		if e.profile != wire.ProfileDefault || e.name != "send:"+wire.MethodHeartbeat {
			continue
		}
		if gap := e.now.Sub(last); gap > 2*time.Second {
			t.Errorf("FAIL no heartbeat for %v before %v", gap, e.now.Sub(t0))
		}
		last = e.now
		beats++
	}
	r.tr.mu.Unlock()
	if gap := t0.Add(sec(92)).Sub(last); gap > 2*time.Second || beats < 45 {
		t.Errorf("FAIL %d heartbeats in 92 s, the last %v before the end", beats, gap)
	}
	// Recovery: the outbox given room, the queue drains at the next tick,
	// and the tick after it finds the queue below 2,048.
	r.col.mu.Lock()
	r.col.limits[wire.ProfileDefault] = defaultLimits()
	r.col.mu.Unlock()
	m := r.tr.mark()
	r.lost(wire.ProfileDefault)
	r.advance(100 * time.Millisecond)
	r.connected(wire.ProfileDefault, m)
	r.advance(30 * time.Second)
	r.empty(wire.ProfileDefault)
	if n := len(policyEvents(t, r)); n != 7 {
		t.Errorf("FAIL %d events after the draining tick, want 7: the queue was judged after forming", n)
	}
	r.advance(30 * time.Second)
	evs := policyEvents(t, r)
	checkEvents(t, "recovery", evs[len(evs)-1:], []policyEvent{rec(sec(152)+100*time.Millisecond, 1)})
	if every := r.x.def.every(); every != time.Second {
		t.Errorf("FAIL the default lane's cadence is %v after recovery, want 1s", every)
	}
}
