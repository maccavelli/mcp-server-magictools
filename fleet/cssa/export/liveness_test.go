package export

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// idleBound is the most loop passes a lane with nothing due may make after it
// settles: a pending wake, or a timer value left from the settling pass, can
// cost one each (row D19).
const idleBound = 2

// passesWhileIdle settles a lane at the clock's current time, then counts its
// loop passes (its wait traces) with the clock fixed until the lane is seen
// waiting, or until the count passes idleBound. The caller makes sure nothing
// signals the lane while it is counted (no reply can arrive: the collector
// holds them, or there is no session), so a lane that waits makes at most
// idleBound passes and then none until the clock moves; a lane that does not
// wait never is seen waiting and passes the bound. No wall-clock window ends
// the count; the guard only bounds a hung test (0056 deviation 16, pass 3).
//
// Seen waiting reads the lane's state, the function its loop arms its timer
// with, so on its own it cannot see a loop that spins with that state idle:
// one that arms its timer for now, or signals its own wake. So the count also
// ends only if nothing woke the lane since a mark taken before the settling
// pass: no timer fired (on a fixed clock only one armed for now fires) and no
// wake was sent but the test's own (0056 deviation 16, pass 4). A pass arms
// its timer after its trace, so once the lane is seen waiting the helper
// settles it once more: that pass's trace comes after every pass counted, the
// settling pass's included, armed its timer and sent any wake, and only then
// is the check read.
func (r *rig) passesWhileIdle(profile string) int {
	r.t.Helper()
	b, f := r.tr.mark(), r.fc.fired()
	r.settle(profile) // the test's own wake
	m := r.tr.mark()
	l := r.lane(profile)
	hung := time.After(guard)
	for {
		ch := r.tr.changed()
		n := r.tr.countFrom(m, profile, "wait")
		if n > idleBound || r.wokenSince(profile, b, f, 1, n) {
			return n
		}
		if r.waiting(l) {
			r.settle(profile) // the test's second wake
			r.wokenSince(profile, b, f, 2, n)
			return n
		}
		select {
		case <-ch:
		case <-hung:
			r.t.Fatalf("FAIL timed out counting the %s lane's loop passes: it neither waited nor passed the bound of %d", profile, idleBound)
		}
	}
}

// wokenSince fails the test, and reports true, if anything but the test woke
// a lane since the trace mark from and the fire count fired, both taken with
// the clock fixed: a timer fire, or a wake sent beyond the test's own.
//
// Wakes are counted for the lane's profile only; timer fires on the whole
// clock, every lane's. That cannot pass a spinning lane (another lane's fires
// only add to the count), and cannot fail a waiting engine: with the clock
// fixed the only timer that fires is one reset for now or earlier, and the
// engine's timers are each lane's loop timer, reset from its next wake, and a
// call's request deadline, armed for 10 s. So a fire means some lane armed its
// loop timer for now, a busy wait; the message may then name the counted lane
// when another spun (0056 deviation 16, pass 5).
func (r *rig) wokenSince(profile string, from, fired, own, passes int) bool {
	r.t.Helper()
	fires := r.fc.fired() - fired
	wakes := r.tr.countFrom(from, profile, "wake") - own
	if fires > 0 || wakes > 0 {
		r.t.Errorf("FAIL the %s lane was woken with the clock fixed, counted at %d loop passes: %d timer fires (a timer armed for now) and %d wakes besides the test's own: it does not wait", profile, passes, fires, wakes)
		return true
	}
	return false
}

// waiting reports whether a lane is waiting at the clock's current time: its
// next wake is later than now, so the timer it sets will not fire until the
// clock moves, and no wake is pending. Read under the lane's lock.
func (r *rig) waiting(l *lane) bool {
	now := r.fc.Now()
	l.mu.Lock()
	next := l.nextWakeLocked(now)
	l.mu.Unlock()
	return next.After(now) && len(l.wake) == 0
}

// TestNoBusyWaitWithoutSession is row D19 (record pass 27): with no session a
// lane waits for its next connection attempt and, on the log lane, its
// pressure tick; the export tick and the log flush timer need a session. While
// the default session is down its lane is neither judged nor stepped, and the
// first export tick of its next session judges the queue as it finds it.
func TestNoBusyWaitWithoutSession(t *testing.T) {
	t.Run("log lane never connected", testIdleLogLaneNeverConnected)
	t.Run("default lane after its session is lost", testIdleDefaultLaneLost)
	t.Run("default lane at high water while down", testDefaultLaneNotJudgedWhileDown)
}

func testIdleLogLaneNeverConnected(t *testing.T) {
	r := newRig(t, rigOptions{logs: true, noStart: true})
	r.col.setRefuse(true)
	r.start()
	r.emit(logRec(cssa.LevelInfoNumber, "queued"))
	// 250 ms: past the record's 200 ms flush and the first retry (50-100 ms
	// after the first attempt), before the next (100-200 ms after this one).
	r.advance(250 * time.Millisecond)
	if n := r.passesWhileIdle(wire.ProfileLogs); n > idleBound {
		t.Errorf("FAIL the log lane, never connected, made %d loop passes with the clock fixed, over the bound of %d: it does not wait", n, idleBound)
	}
	if n := r.passesWhileIdle(wire.ProfileDefault); n > idleBound {
		t.Errorf("FAIL the default lane, never connected, made %d loop passes with the clock fixed, over the bound of %d", n, idleBound)
	}
	m := r.tr.mark()
	r.col.setRefuse(false)
	r.advance(backoffCeiling)
	r.connected(wire.ProfileLogs, m)
	r.col.waitFor(t, "the queued log record appended", func() bool { return len(r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend)) > 0 })
}

func testIdleDefaultLaneLost(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.connected(wire.ProfileDefault, 0)
	r.col.setRefuse(true)
	r.lost(wire.ProfileDefault)
	r.emit(gaugeRec(1))
	// 1 s: the export tick (one cadence after the connect) and the first
	// retry passed, the next retry 100-200 ms away.
	r.advance(time.Second)
	if n := r.passesWhileIdle(wire.ProfileDefault); n > idleBound {
		t.Errorf("FAIL the default lane, its session lost, made %d loop passes with the clock fixed, over the bound of %d: it does not wait", n, idleBound)
	}
	m := r.tr.mark()
	r.col.setRefuse(false)
	r.advance(backoffCeiling)
	r.connected(wire.ProfileDefault, m)
	r.advance(time.Second)
	r.col.waitFor(t, "the queued record exported", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) > 0 })
}

func testDefaultLaneNotJudgedWhileDown(t *testing.T) {
	r := newRig(t, rigOptions{})
	r.connected(wire.ProfileDefault, 0)
	r.col.setRefuse(true)
	r.lost(wire.ProfileDefault)
	for i := range highWater {
		r.emit(gaugeRec(int64(i)))
	}
	r.until(wire.ProfileDefault, "3,072 queued", func(l *lane) bool { return len(l.queue) == highWater })
	for range 3 {
		r.advance(time.Second) // three cadences, and failed reconnects
	}
	checkEvents(t, "while the default session is down", policyEvents(t, r), nil)
	if every := r.x.def.every(); every != time.Second {
		t.Errorf("FAIL the default lane's cadence is %v while its session is down, want 1s", every)
	}
	m := r.tr.mark()
	r.col.setRefuse(false)
	r.advance(time.Second) // past the retry (400-800 ms after 3 s): it connects at 4 s
	r.connected(wire.ProfileDefault, m)
	r.advance(time.Second) // the session's first export tick, one cadence on
	checkEvents(t, "the first export tick after the reconnect", policyEvents(t, r), []policyEvent{hw(5*time.Second, 1, false)})
}

// TestNoBusyWaitWithSession is rows D22 and D23 (record pass 28): with a
// session up, the heartbeat's wake counts only with nothing in flight, and the
// log flush's only while the outbox has room for the oldest queued record.
// The spin cases count loop passes with the clock fixed (D19's bound); the
// others read the lane's next wake, so a wake dropped altogether is seen too.
func TestNoBusyWaitWithSession(t *testing.T) {
	t.Run("heartbeat due with a request in flight", testHeartbeatDueInFlight)
	t.Run("flush due behind an outbox at its record limit", func(t *testing.T) { testFlushDueWithoutRoom(t, false) })
	t.Run("flush due behind an outbox at its byte limit", func(t *testing.T) { testFlushDueWithoutRoom(t, true) })
	t.Run("flush wake with room", testFlushWakeWithRoom)
}

// nextWake is the lane's next wake at the clock's current time, read under
// its lock.
func (r *rig) nextWake(profile string) time.Time {
	l := r.lane(profile)
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.nextWakeLocked(r.fc.Now())
}

func heartbeatAt(at time.Time) func(event) bool {
	return func(e event) bool {
		return e.profile == wire.ProfileDefault && e.name == "send:"+wire.MethodHeartbeat && e.now.Equal(at)
	}
}

func testHeartbeatDueInFlight(t *testing.T) {
	r := newRig(t, rigOptions{interval: 2 * time.Second})
	r.connected(wire.ProfileDefault, 0)
	r.col.setHold(wire.ProfileDefault, true)
	r.emit(gaugeRec(1))
	r.advance(time.Second) // the export tick: the batch sent at 1 s, its reply held
	r.col.waitFor(t, "the export", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) == 1 })
	m := r.tr.mark()
	r.advance(2 * time.Second) // 3 s: the heartbeat due, the export in flight
	if n := r.passesWhileIdle(wire.ProfileDefault); n > idleBound {
		t.Errorf("FAIL the default lane, a heartbeat due with an export in flight, made %d loop passes with the clock fixed, over the bound of %d: it does not wait", n, idleBound)
	}
	if n := r.tr.countFrom(m, wire.ProfileDefault, "send:"+wire.MethodHeartbeat); n != 0 {
		t.Errorf("FAIL %d heartbeats sent with an export in flight, want 0", n)
	}
	if got, want := r.nextWake(wire.ProfileDefault), t0.Add(time.Second+requestDeadline); !got.Equal(want) {
		t.Errorf("FAIL the default lane's next wake with an export in flight is %v, want its request deadline %v", got.Sub(t0), want.Sub(t0))
	}
	m = r.tr.mark()
	r.col.setHold(wire.ProfileDefault, false)
	r.col.release(wire.ProfileDefault, -1)
	r.tr.wait(t, m, "the heartbeat due when the reply came", heartbeatAt(t0.Add(3*time.Second)))
	if got, want := r.nextWake(wire.ProfileDefault), t0.Add(5*time.Second); !got.Equal(want) {
		t.Errorf("FAIL the default lane's next wake after the heartbeat is %v, want one interval on, %v", got.Sub(t0), want.Sub(t0))
	}
}

// testFlushDueWithoutRoom fills the log outbox to its record limit (4) or its
// byte limit with the replies held, leaving records queued past their flush.
func testFlushDueWithoutRoom(t *testing.T, byBytes bool) {
	lim := defaultLimits()
	what := "record"
	if byBytes {
		lim.MaxOutboxBytes = 600
		what = "byte"
	} else {
		lim.MaxOutboxRecords = 4
	}
	r := newRig(t, rigOptions{logs: true, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.col.setHold(wire.ProfileLogs, true)
	const n = 8
	for i := range n {
		r.emit(logRec(cssa.LevelInfoNumber, "r"+strconv.Itoa(i)))
	}
	r.advance(250 * time.Millisecond) // every record past its 200 ms flush
	r.until(wire.ProfileLogs, "the outbox at its "+what+" limit, records left queued", func(l *lane) bool {
		if len(l.queue) == 0 || len(l.outbox) == 0 {
			return false
		}
		recs, bytes := l.outboxRoomLocked()
		if byBytes {
			return recs > 0 && bytes <= l.queue[0].size
		}
		return recs == 0
	})
	if n := r.passesWhileIdle(wire.ProfileLogs); n > idleBound {
		t.Errorf("FAIL the log lane, a flush due behind an outbox at its %s limit, made %d loop passes with the clock fixed, over the bound of %d: it does not wait", what, n, idleBound)
	}
	if got := r.nextWake(wire.ProfileLogs); !got.After(r.fc.Now()) {
		t.Errorf("FAIL the log lane's next wake behind a full outbox is %v, the present: it does not wait", got.Sub(t0))
	}
	r.col.setHold(wire.ProfileLogs, false)
	r.col.release(wire.ProfileLogs, -1)
	r.col.waitFor(t, "every record appended once the replies free room", func() bool {
		got := 0
		for _, p := range decodeAppends(t, r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend)) {
			got += len(p.Records)
		}
		return got == n
	})
}

func testFlushWakeWithRoom(t *testing.T) {
	r := newRig(t, rigOptions{logs: true})
	r.connected(wire.ProfileDefault, 0)
	r.connected(wire.ProfileLogs, 0)
	r.emit(logRec(cssa.LevelInfoNumber, "alone")) // queued at t0, the outbox empty
	if got, want := r.nextWake(wire.ProfileLogs), t0.Add(logFlush); !got.Equal(want) {
		t.Errorf("FAIL the log lane's next wake with room is %v, want the record's flush at %v", got.Sub(t0), want.Sub(t0))
	}
}

// TestLogRecordWithScopeShed is row D24 (record pass 29): a log record that
// fits a batch alone but not with its scope's bytes can never be sent, so it
// is shed with a gap, as one too large alone is. With the collector's frame at
// 5,000 bytes a batch holds 392 bytes. A record whose size, scope and separator
// make exactly 392 is sent; one byte more is shed, its gap reported, and the
// lane waits: its loop passes with the clock fixed stay at D19's bound.
func TestLogRecordWithScopeShed(t *testing.T) {
	lim := defaultLimits()
	lim.MaxFrameBytes = 5000
	lim.MaxRecordBytes = 0
	newLogRig := func() *rig {
		r := newRig(t, rigOptions{logs: true, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
		r.connected(wire.ProfileDefault, 0)
		r.connected(wire.ProfileLogs, 0)
		return r
	}
	sizeOf := func(r *rig, i int) int {
		l := r.lane(wire.ProfileLogs)
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.queue[i].size
	}
	cal := newLogRig()
	cal.emit(logRec(cssa.LevelInfoNumber, "x"))
	cal.until(wire.ProfileLogs, "the calibration record queued", func(l *lane) bool { return len(l.queue) == 1 })
	base := sizeOf(cal, 0)
	r := newLogRig()
	ln := r.lane(wire.ProfileLogs)
	maxBytes := min(logBatchBytes, lim.MaxFrameBytes-envelopeReserve) - logEnvelope // 392 here
	room := maxBytes - scopeBytes(cssa.Scope{Name: "test"}) - 1                     // the largest size that fits with its scope
	pad := func(size int) string { return strings.Repeat("x", 1+size-base) }
	r.emit(logRec(cssa.LevelInfoNumber, pad(room)))   // seq 0: fits exactly
	r.emit(logRec(cssa.LevelInfoNumber, pad(room+1))) // seq 1: fits alone, not with its scope
	r.emit(logRec(cssa.LevelInfoNumber, "after"))     // seq 2
	r.until(wire.ProfileLogs, "three records queued", func(l *lane) bool { return len(l.queue) == 3 })
	if a, b := sizeOf(r, 0), sizeOf(r, 1); a != room || b != room+1 {
		t.Fatalf("FAIL the records' sizes are %d and %d, want %d and %d", a, b, room, room+1)
	}
	// The replies are held while the passes are counted: each reply signals the
	// lane, and a pass it causes is not a busy wait.
	r.col.setHold(wire.ProfileLogs, true)
	r.advance(250 * time.Millisecond) // every record past its 200 ms flush
	if n := r.passesWhileIdle(wire.ProfileLogs); n > idleBound {
		t.Errorf("FAIL the log lane, a record that fits alone but not with its scope, made %d loop passes with the clock fixed, over the bound of %d: it does not wait", n, idleBound)
	}
	r.col.setHold(wire.ProfileLogs, false)
	r.col.release(wire.ProfileLogs, -1)
	r.col.waitFor(t, "the two sendable records appended", func() bool {
		got := 0
		for _, p := range decodeAppends(t, r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend)) {
			got += len(p.Records)
		}
		return got == 2
	})
	var gaps []wire.Gap
	for _, p := range r.appends() {
		gaps = append(gaps, p.Gaps...)
	}
	if len(gaps) != 1 || gaps[0].From != 1 || gaps[0].To != 1 || gaps[0].Reason != reasonShed {
		t.Errorf("FAIL the gaps reported are %+v, want one shed gap at seq 1", gaps)
	}
	ln.mu.Lock()
	q := len(ln.queue)
	ln.mu.Unlock()
	if q != 0 {
		t.Errorf("FAIL %d records remain queued, want 0", q)
	}
}

// TestLogShedNeedsNoOutboxRoom is row D24's second half (record pass 29): a
// record that will be shed needs no byte room, so a byte-full outbox does not
// hold the shed back. With the first batch unanswered and its bytes leaving
// less room than the next record needs, the next record, over the collector's
// record limit, is shed at its flush and its gap held, with no reply and the
// clock fixed; the gap is reported once the reply frees the outbox.
func TestLogShedNeedsNoOutboxRoom(t *testing.T) {
	lim := defaultLimits()
	lim.MaxRecordBytes = 300
	lim.MaxOutboxBytes = 600
	newLogRig := func() *rig {
		r := newRig(t, rigOptions{logs: true, limits: map[string]wire.Limits{wire.ProfileLogs: lim}})
		r.connected(wire.ProfileDefault, 0)
		r.connected(wire.ProfileLogs, 0)
		return r
	}
	sizeOf := func(r *rig, i int) int {
		l := r.lane(wire.ProfileLogs)
		l.mu.Lock()
		defer l.mu.Unlock()
		return l.queue[i].size
	}
	cal := newLogRig()
	cal.emit(logRec(cssa.LevelInfoNumber, "x"))
	cal.until(wire.ProfileLogs, "the calibration record queued", func(l *lane) bool { return len(l.queue) == 1 })
	base := sizeOf(cal, 0)
	pad := func(size int) string { return strings.Repeat("x", 1+size-base) }

	r := newLogRig()
	r.col.setHold(wire.ProfileLogs, true)
	r.emit(logRec(cssa.LevelInfoNumber, pad(290))) // seq 0: sendable; its batch takes most of the outbox's bytes
	r.advance(250 * time.Millisecond)
	r.col.waitFor(t, "the first batch sent", func() bool { return len(r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend)) == 1 })
	r.emit(logRec(cssa.LevelInfoNumber, pad(400))) // seq 1: over the 300-byte record limit, to be shed
	r.until(wire.ProfileLogs, "the second record queued", func(l *lane) bool { return len(l.queue) == 1 })
	l := r.lane(wire.ProfileLogs)
	l.mu.Lock()
	recs, bytes := l.outboxRoomLocked()
	need := l.queue[0].size + scopeBytes(l.queue[0].scope)
	l.mu.Unlock()
	if recs <= 0 || bytes >= need {
		t.Fatalf("FAIL the outbox has room for %d records and %d bytes, want records and fewer than the %d bytes the queued record needs", recs, bytes, need)
	}
	r.settle(wire.ProfileLogs) // the lane waits, its timer set from its next wake
	l.mu.Lock()
	flushAt := l.queue[0].at.Add(logFlush)
	l.mu.Unlock()
	if got := r.nextWake(wire.ProfileLogs); !got.Equal(flushAt) {
		t.Errorf("FAIL the log lane's next wake behind a byte-full outbox is %v, want the shed record's flush at %v: the wake waits for room the shed does not need", got.Sub(t0), flushAt.Sub(t0))
	}
	r.advance(250 * time.Millisecond) // the second record past its flush, the reply still held
	r.until(wire.ProfileLogs, "the record shed at its flush, no reply", func(l *lane) bool { return len(l.queue) == 0 && len(l.gaps) == 1 })
	if n := r.passesWhileIdle(wire.ProfileLogs); n > idleBound {
		t.Errorf("FAIL the log lane made %d loop passes with the clock fixed, over the bound of %d", n, idleBound)
	}
	r.col.setHold(wire.ProfileLogs, false)
	r.col.release(wire.ProfileLogs, -1)
	r.empty(wire.ProfileLogs)
	// The gaps-only timer must be started before the clock moves, as in W15's
	// test: an advance that races the lane's pass sets the timer one step late.
	r.until(wire.ProfileLogs, "the gaps-only timer", func(l *lane) bool { return !l.gapsSince.IsZero() })
	r.advance(logFlush)
	r.col.waitFor(t, "the shed reported", func() bool {
		for _, p := range decodeAppends(t, r.col.requests(wire.ProfileLogs, wire.MethodLogsAppend)) {
			for _, g := range p.Gaps {
				if g.From == 1 && g.To == 1 && g.Reason == reasonShed {
					return true
				}
			}
		}
		return false
	})
}

// TestCatalogPutDeadline is row D20 (record pass 27): a cssa.catalog.put the
// collector never answers is bounded by the 10 s request deadline on the
// engine's clock; the session is closed and the next follows the backoff.
func TestCatalogPutDeadline(t *testing.T) {
	t.Run("at connect", func(t *testing.T) {
		r := newRig(t, rigOptions{noStart: true})
		r.col.setHoldCatalog(wire.ProfileDefault, true)
		r.start()
		r.col.waitFor(t, "the catalog put", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodCatalogPut)) == 1 })
		m := r.tr.mark()
		r.fc.Advance(requestDeadline)
		r.tr.wait(t, m, "the unanswered session closed", func(e event) bool { return e.profile == wire.ProfileDefault && e.name == "lost" })
		r.col.setHoldCatalog(wire.ProfileDefault, false)
		r.advance(backoffFloor)
		r.connected(wire.ProfileDefault, m)
		r.col.mu.Lock()
		dials := len(r.col.dials)
		r.col.mu.Unlock()
		if dials != 2 {
			t.Errorf("FAIL %d dials, want 2: the held session and the one after the backoff", dials)
		}
	})
	t.Run("at an export tick", func(t *testing.T) {
		r := newRig(t, rigOptions{})
		r.connected(wire.ProfileDefault, 0)
		heldAtTick(t, r)
		m := r.tr.mark()
		r.fc.Advance(requestDeadline)
		r.tr.wait(t, m, "the unanswered session lost", func(e event) bool { return e.profile == wire.ProfileDefault && e.name == "lost" })
		r.col.setHoldCatalog(wire.ProfileDefault, false)
		r.advance(backoffFloor)
		r.connected(wire.ProfileDefault, m)
		r.advance(time.Second)
		r.col.waitFor(t, "the queued record exported on the next session", func() bool {
			return len(r.col.requests(wire.ProfileDefault, wire.MethodExport)) > 0
		})
	})
}

// heldAtTick registers a descriptor, queues a record and moves the clock to
// the export tick, whose catalog put the collector holds: the default lane's
// sender is then blocked in it.
func heldAtTick(t *testing.T, r *rig) {
	t.Helper()
	r.col.setHoldCatalog(wire.ProfileDefault, true)
	if err := r.e.Register(context.Background(), cssa.Catalog{Descriptors: []cssa.Descriptor{
		{ID: "svc.extra", Name: "svc.extra", Instrument: "gauge", Unit: "1", ValueType: "int"},
	}}); err != nil {
		t.Fatal(err)
	}
	r.emit(gaugeRec(1))
	r.fc.Advance(time.Second)
	r.col.waitFor(t, "the export tick's catalog put", func() bool {
		return len(r.col.requests(wire.ProfileDefault, wire.MethodCatalogPut)) == 2
	})
}

// TestShutdownReturnsByItsContext is row X9 (record pass 27): with a lane's
// sender blocked on an unanswered catalog put, before its session is
// installed or at an export tick, Shutdown returns once its context has
// ended. The guard decides nothing: a test that reaches it has hung.
func TestShutdownReturnsByItsContext(t *testing.T) {
	for _, tc := range []struct {
		name   string
		atTick bool
	}{{"at connect", false}, {"at an export tick", true}} {
		t.Run(tc.name, func(t *testing.T) {
			r := newRig(t, rigOptions{noStart: !tc.atTick})
			if tc.atTick {
				r.connected(wire.ProfileDefault, 0)
				heldAtTick(t, r)
			} else {
				r.col.setHoldCatalog(wire.ProfileDefault, true)
				r.start()
				r.emit(gaugeRec(1))
				r.col.waitFor(t, "the catalog put", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodCatalogPut)) == 1 })
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			done := make(chan error, 1)
			go func() { done <- r.e.Shutdown(ctx) }()
			select {
			case err := <-done:
				if !errors.Is(err, cssa.ErrUnavailable) {
					t.Errorf("FAIL Shutdown returned %v, want ErrUnavailable for the unsent record", err)
				}
			case <-time.After(guard):
				t.Fatalf("FAIL Shutdown still blocked %v after its context ended, a catalog put unanswered %s", guard, tc.name)
			}
			if st, _ := r.x.Upstream(); st != string(cssa.UpstreamUnavailable) {
				t.Errorf("FAIL Upstream %q after Shutdown, want %q", st, cssa.UpstreamUnavailable)
			}
		})
	}
}

// gatedClock is the exporter's clock with a gate: while it is closed, Now
// blocks. It orders the reader's end after a failed connect (row D21).
type gatedClock struct {
	cssa.Clock
	mu   sync.Mutex
	gate chan struct{}
}

func (g *gatedClock) Now() time.Time {
	g.mu.Lock()
	ch := g.gate
	g.mu.Unlock()
	if ch != nil {
		<-ch
	}
	return g.Clock.Now()
}

func (g *gatedClock) close() {
	g.mu.Lock()
	g.gate = make(chan struct{})
	g.mu.Unlock()
}

func (g *gatedClock) open() {
	g.mu.Lock()
	ch := g.gate
	g.gate = nil
	g.mu.Unlock()
	if ch != nil {
		close(ch)
	}
}

// TestLostBeforeInstallKeepsUnavailable is row D21 (record pass 27): a default
// session lost before it was installed leaves Upstream at the unavailable its
// failed connect set; the installed session's loss reads connecting (D16).
func TestLostBeforeInstallKeepsUnavailable(t *testing.T) {
	r := newRig(t, rigOptions{noStart: true})
	gc := &gatedClock{Clock: r.x.clock}
	r.x.clock = gc
	r.col.setHoldCatalog(wire.ProfileDefault, true)
	r.start()
	r.col.waitFor(t, "the catalog put", func() bool { return len(r.col.requests(wire.ProfileDefault, wire.MethodCatalogPut)) == 1 })
	// The reader's end reads the exporter's clock first, so with the gate
	// closed it waits; the connect's failure diagnostic, sent after its
	// state, opens the gate.
	failed := make(chan struct{})
	var once sync.Once
	r.x.diagMu.Lock()
	orig := r.x.diag
	r.x.diag = func(severity int, msg string) {
		if strings.Contains(msg, "the default session could not be opened") {
			once.Do(func() { gc.open(); close(failed) })
		}
		orig(severity, msg)
	}
	r.x.diagMu.Unlock()
	m := r.tr.mark()
	gc.close()
	r.col.kill(wire.ProfileDefault)
	select {
	case <-failed:
	case <-time.After(guard):
		gc.open()
		t.Fatalf("FAIL timed out waiting for the connect's failure")
	}
	r.tr.wait(t, m, "the reader's end", func(e event) bool { return e.profile == wire.ProfileDefault && e.name == "lost" })
	if st, _ := r.x.Upstream(); st != string(cssa.UpstreamUnavailable) {
		t.Errorf("FAIL Upstream %q after a session lost before it was installed, want %q", st, cssa.UpstreamUnavailable)
	}
	r.col.setHoldCatalog(wire.ProfileDefault, false)
	m = r.tr.mark()
	r.advance(backoffFloor)
	r.connected(wire.ProfileDefault, m)
	r.lost(wire.ProfileDefault)
	if st, _ := r.x.Upstream(); st != string(cssa.UpstreamConnecting) {
		t.Errorf("FAIL Upstream %q after the installed session was lost, want %q", st, cssa.UpstreamConnecting)
	}
}
