package export

import (
	"context"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// Section 6 and 8 sizes the exporter applies.
const (
	envelopeReserve = 4 << 10                // the frame minus this bounds a batch (row W5)
	maxBatchRecords = 256                    // records per batch (rows W5, W7)
	logBatchBytes   = 64 << 10               // a log batch's encoded bound (row W7)
	logFlush        = 200 * time.Millisecond // the log batch timer (row W7)
	exportCadence   = time.Second            // the default channel's export cadence
	logWindow       = 4                      // appends in flight per log session (row W8)
	maxGaps         = 64                     // gap ranges per batch (A.4)
	maxScopes       = 32                     // scopes per log batch (A.4)
	backoffFloor    = 100 * time.Millisecond // section 8's backoff, doubling
	backoffCeiling  = 30 * time.Second
	logEnvelope     = 512 // a log append's members other than its records and scopes, bounded
)

// Builder's sizes, which no row fixes (recorded in the PLAN's pass 3 entry):
// each channel's queue of unsent records holds 4,096, and a request
// unanswered for 10 s on the engine's clock ends its session, so its batch
// replays. On the log channel 10 % of the queue is reserved for ERROR and
// FATAL as the sinks' queues are (row P1); the default channel, which carries
// no error-class record, has no reserve (row P14).
const (
	queueRecords    = 4096
	reserveShare    = 10
	requestDeadline = 10 * time.Second
)

// Row P11's marks on a lane's queue of unsent records, and row P12's bound on
// the default lane's cadence (A.8's exportIntervalSeconds, 1-30).
const (
	highWater    = queueRecords * 3 / 4 // 3,072: high water at or above
	recoverBelow = queueRecords / 2     // 2,048: recovered below
	maxCadence   = 30 * time.Second
	// policyFloor is cssa.policy.changed's admissionFloor on an exporter with
	// no log session: no engine-wide level floor exists then, and a handler's
	// default level is INFO (row P11, record pass 26). With a log session it
	// is the floor in force (0047 LV1).
	policyFloor = "info"
)

// Triggers of cssa.policy.changed that CS2 emits (A.8; row P11).
const (
	triggerHighWater = "high_water"
	triggerRecovered = "recovered"
)

// Gap reasons a producer reports (section 8; row W13).
const (
	reasonSuperseded = "superseded"
	reasonShed       = "shed"
)

// item is one admitted record waiting in a channel's queue, encoded size
// known.
type item struct {
	seq      uint64
	rec      cssa.Record   // the default channel's
	entry    wire.LogEntry // the log channel's; Scope set when batched
	scope    cssa.Scope
	size     int
	key      string // the coalescing key; "" for none
	errClass bool
	at       time.Time
}

// batch is one formed batch: immutable once formed (row D10) except sentAt,
// re-stamped at every send.
type batch struct {
	records     []cssa.Record
	firstSeq    uint64
	entries     []wire.LogEntry
	scopes      []cssa.Scope
	gaps        []wire.Gap
	catalogHash string
	count       int
	bytes       int
	inflight    bool
	sentClock   time.Time
}

// lane is one channel: its queue, its outbox of formed batches not yet
// acknowledged, its pending gap reports and its session.
type lane struct {
	x       *Exporter
	profile string // wire.ProfileDefault or wire.ProfileLogs
	logs    bool
	window  int

	mu         sync.Mutex
	queue      []item
	queueBytes int
	outbox     []*batch
	gaps       []wire.Gap
	seen       bool
	high       uint64 // the highest seq seen
	next       uint64 // the log channel's next unsent seq
	conn       *conn
	limits     wire.Limits
	catHash    string // the collector's catalogHash for catSum
	catSum     string // the encoded catalog last put
	backoff    time.Duration
	retryAt    time.Time
	lastSend   time.Time
	nextTick   time.Time
	gapsSince  time.Time
	closed     bool // no more records: the channel's drain has begun
	draining   bool
	started    bool
	drainedCh  chan struct{}
	// pressured is row P11's state: set at high water, cleared at recovery.
	pressured bool
	// policyAt is the log lane's next pressure judgment, one cadence after
	// the last; the default lane judges at its export tick (rows P11, P12).
	policyAt time.Time

	// cadence is the lane's export cadence in nanoseconds: 1 s, doubled on
	// the default lane at each export tick at high water up to 30 s (row
	// P12); the log lane's never changes. Written by the lane's sender, read
	// by the other lane's for its event (row P11).
	cadence atomic.Int64

	// opening is the session connect is opening, not yet installed; halted
	// is set by the drain, after which no session is opened or installed
	// (row X9).
	opening *conn
	halted  bool
	// ctx bounds the lane's dials and handshakes; the drain cancels it
	// (row X9).
	ctx    context.Context
	cancel context.CancelFunc

	wake chan struct{}
	stop chan struct{}
	done chan struct{}
}

func newLane(x *Exporter, profile string) *lane {
	l := &lane{x: x, profile: profile, logs: profile == wire.ProfileLogs, window: 1,
		wake: make(chan struct{}, 1), stop: make(chan struct{}), done: make(chan struct{}), drainedCh: make(chan struct{})}
	l.ctx, l.cancel = context.WithCancel(context.Background())
	if l.logs {
		l.window = logWindow
	}
	l.cadence.Store(int64(exportCadence))
	return l
}

// every is the lane's export cadence.
func (l *lane) every() time.Duration { return time.Duration(l.cadence.Load()) }

// judgeLocked is row P11's judgment of the lane's queue of unsent records at
// one of its ticks: high water at 3,072 or more, recovery below 2,048, no
// change between. On the log lane high water raises the engine's pressure
// floor to INFO (row P9) and recovery clears it; on the default lane each tick
// at high water doubles the cadence up to 30 s, and recovery returns it to
// 1 s (row P12). It reports the change to emit, if any, and whether the queue
// is full (row P11's shedding).
func (l *lane) judgeLocked() (trigger string, shedding bool) {
	n := len(l.queue)
	shedding = n >= queueRecords
	switch {
	case !l.pressured && n >= highWater:
		l.pressured = true
		if l.logs {
			l.x.pressure.SetPressure(cssa.LevelInfoNumber)
		}
		return triggerHighWater, shedding
	case l.pressured && n < recoverBelow:
		l.pressured = false
		if l.logs {
			l.x.pressure.SetPressure(0)
		} else {
			l.cadence.Store(int64(exportCadence))
		}
		return triggerRecovered, shedding
	case l.pressured && !l.logs && l.every() < maxCadence:
		l.cadence.Store(int64(min(2*l.every(), maxCadence)))
		return triggerHighWater, shedding
	}
	return "", shedding
}

// logPolicy is the log lane's pressure tick: once a cadence while records are
// queued or the lane is at high water, whether or not its session is up, so
// the floor holds while the collector is away (rows P9, P11).
func (l *lane) logPolicy(now time.Time) {
	if !l.logs {
		return
	}
	l.mu.Lock()
	if l.draining || (len(l.queue) == 0 && !l.pressured) || now.Before(l.policyAt) {
		l.mu.Unlock()
		return
	}
	l.policyAt = now.Add(l.every())
	trigger, shedding := l.judgeLocked()
	l.mu.Unlock()
	if trigger != "" {
		l.emitPolicy(trigger, shedding, now)
	}
}

// emitPolicy emits one cssa.policy.changed through Engine.Emit with scope
// name cssa (rows P11, P13): exportIntervalSeconds is the default lane's
// cadence at the change, from either lane; admissionFloor is the floor in
// force (0047 LV1), or info with no log session.
// The lane's lock is not held: the event is enqueued on the default lane. A
// refusal (an engine shutting down) is reported as a diagnostic.
func (l *lane) emitPolicy(trigger string, shedding bool, now time.Time) {
	x := l.x
	floor := policyFloor
	if x.levels != nil {
		floor = levelName(x.levels.inForce())
	}
	p := wire.PolicyChanged{Trigger: trigger, AdmissionFloor: floor,
		ExportIntervalSeconds: int(x.def.every() / time.Second), Shedding: shedding}
	b, err := jsonMarshal(p)
	if err == nil {
		err = x.e.Emit(context.Background(), cssa.Record{Time: now, Scope: cssa.Scope{Name: "cssa"}, Kind: cssa.KindEvent,
			Event: &cssa.EventBody{Name: wire.EventPolicyChanged, Payload: b}})
	}
	if err != nil {
		x.diagf(cssa.LevelWarnNumber, "cssa export: the %s channel's %s event was refused: %v", l.profile, wire.EventPolicyChanged, err)
	}
}

// signal wakes the lane's sender. Each call is traced as "wake" (a test seam,
// nil in production), so a test can see what woke the lane.
func (l *lane) signal() {
	l.x.traceEvent(l.profile, "wake", time.Time{})
	select {
	case l.wake <- struct{}{}:
	default:
	}
}

// addGapLocked records seq as never sent, merged into the last pending range
// of the same reason when adjacent.
func (l *lane) addGapLocked(seq uint64, reason string) {
	if n := len(l.gaps); n > 0 && l.gaps[n-1].Reason == reason && l.gaps[n-1].To+1 == seq {
		l.gaps[n-1].To = seq
		return
	}
	l.gaps = append(l.gaps, wire.Gap{From: seq, To: seq, Reason: reason})
}

// enqueue takes one record; it never blocks (rows D9, W8). A record the full
// queue cannot hold is shed, and its seq reported (row W13); on the log
// channel a record that is not error class is shed once only the reserve is
// left (rows P1, P14). On the default channel a queued record with the same
// coalescing key is replaced, and its seq reported as superseded (row D10).
func (l *lane) enqueue(it item) {
	l.mu.Lock()
	defer l.signal()
	defer l.mu.Unlock()
	if l.closed {
		return
	}
	if !l.seen || it.seq > l.high {
		l.high, l.seen = it.seq, true
	}
	if it.key != "" {
		for i := range l.queue {
			if l.queue[i].key == it.key {
				l.queueBytes -= l.queue[i].size
				l.addGapLocked(l.queue[i].seq, reasonSuperseded)
				l.queue = slices.Delete(l.queue, i, i+1)
				break
			}
		}
	}
	n := len(l.queue)
	reserve := max(1, queueRecords*reserveShare/100)
	if n >= queueRecords || (l.logs && !it.errClass && n >= queueRecords-reserve) {
		l.addGapLocked(it.seq, reasonShed)
		return
	}
	i := len(l.queue)
	for i > 0 && l.queue[i-1].seq > it.seq {
		i--
	}
	l.queue = slices.Insert(l.queue, i, it)
	l.queueBytes += it.size
}

// outboxRoomLocked is how many records and bytes the outbox may still take
// under the session's limits (section 8; row D4).
func (l *lane) outboxRoomLocked() (int, int) {
	recs, bytes := l.limits.MaxOutboxRecords, l.limits.MaxOutboxBytes
	if w := l.limits.DedupWindowRecords; w < recs {
		recs = w
	}
	for _, b := range l.outbox {
		recs -= b.count
		bytes -= b.bytes
	}
	return recs, bytes
}

// fitOutboxLocked drops the oldest unacknowledged batches until the outbox
// fits the session's limits, reporting their numbers as shed (row D4; section
// 8, "Gap report edges").
func (l *lane) fitOutboxLocked() int {
	dropped := 0
	for len(l.outbox) > 0 {
		recs, bytes := l.outboxRoomLocked()
		if recs >= 0 && bytes >= 0 {
			break
		}
		b := l.outbox[0]
		l.outbox = l.outbox[1:]
		dropped += b.count
		for _, s := range batchSeqs(b) {
			l.addGapLocked(s, reasonShed)
		}
	}
	return dropped
}

func batchSeqs(b *batch) []uint64 {
	if b.entries != nil || b.records == nil {
		out := make([]uint64, 0, len(b.entries))
		for i := range b.entries {
			out = append(out, b.firstSeq+uint64(i)) //nolint:gosec // G115: i is a batch index, at most 256
		}
		return out
	}
	out := make([]uint64, 0, len(b.records))
	for i := range b.records {
		out = append(out, b.records[i].Seq)
	}
	return out
}

// takeGapsLocked removes and returns up to 64 pending ranges that lie wholly
// below bound (section 8, "Gap report edges"; row W17).
func (l *lane) takeGapsLocked(bound uint64) []wire.Gap {
	var out, keep []wire.Gap
	for _, g := range l.gaps {
		if g.To < bound && len(out) < maxGaps {
			out = append(out, g)
			continue
		}
		keep = append(keep, g)
	}
	l.gaps = keep
	return out
}

// formDefaultLocked closes batches of the default channel from the queue: at
// 256 records or the frame minus the reserve, whichever comes first (row W5),
// within the outbox's room.
func (l *lane) formDefaultLocked(catalogHash string) {
	maxRecs := min(maxBatchRecords, l.limits.MaxBatchRecords)
	maxBytes := l.limits.MaxFrameBytes - envelopeReserve
	for len(l.queue) > 0 {
		roomRecs, roomBytes := l.outboxRoomLocked()
		b := &batch{catalogHash: catalogHash}
		var high uint64
		for len(l.queue) > 0 && b.count < maxRecs && b.count < roomRecs {
			it := l.queue[0]
			if (l.limits.MaxRecordBytes > 0 && it.size > l.limits.MaxRecordBytes) || it.size+1 > maxBytes {
				l.queue = l.queue[1:]
				l.queueBytes -= it.size
				l.addGapLocked(it.seq, reasonShed) // it can never be sent
				continue
			}
			if b.bytes+it.size+1 > maxBytes || b.bytes+it.size+1 > roomBytes {
				break
			}
			l.queue = l.queue[1:]
			l.queueBytes -= it.size
			b.records = append(b.records, it.rec)
			b.count++
			b.bytes += it.size + 1
			high = max(high, it.seq)
		}
		if b.count == 0 {
			return
		}
		b.gaps = l.takeGapsLocked(high)
		l.outbox = append(l.outbox, b)
	}
}

// logFlushLocked reports whether everything queued is to be batched now:
// an ERROR or FATAL record queued, or the oldest record queued for 200 ms
// (row W7), or the channel draining. Otherwise only full batches close: 256
// records or 64 KiB.
func (l *lane) logFlushLocked(now time.Time) bool {
	if len(l.queue) == 0 {
		return false
	}
	if l.draining || !now.Before(l.queue[0].at.Add(logFlush)) {
		return true
	}
	for i := range l.queue {
		if l.queue[i].errClass {
			return true
		}
	}
	return false
}

// logFullLocked reports whether the queue holds a full batch.
func (l *lane) logFullLocked() bool {
	return len(l.queue) >= maxBatchRecords || l.queueBytes >= logBatchBytes-logEnvelope
}

// skipShedLocked moves the next unsent seq past pending shed ranges that
// start at it: those numbers will never be sent.
func (l *lane) skipShedLocked() {
	for moved := true; moved; {
		moved = false
		for _, g := range l.gaps {
			if g.From <= l.next && l.next <= g.To {
				l.next = g.To + 1
				moved = true
			}
		}
	}
}

// formLogsLocked closes log batches: a contiguous run of the log sequence
// from the next unsent seq, record i at firstSeq+i (row W7), at 256 records,
// 64 KiB encoded, 32 scopes or the frame minus the reserve. With all false,
// only full batches close.
func (l *lane) formLogsLocked(all bool) {
	maxRecs := min(maxBatchRecords, l.limits.MaxBatchRecords)
	maxBytes := l.logMaxBytes()
	for {
		l.skipShedLocked()
		if len(l.queue) == 0 || l.queue[0].seq != l.next || (!all && !l.logFullLocked()) {
			return
		}
		roomRecs, roomBytes := l.outboxRoomLocked()
		b := &batch{firstSeq: l.next, entries: []wire.LogEntry{}, scopes: []cssa.Scope{}}
		scopeIdx := map[cssa.Scope]int{}
		for len(l.queue) > 0 && l.queue[0].seq == l.next && b.count < maxRecs && b.count < roomRecs {
			it := l.queue[0]
			if l.shedsLocked(it) {
				l.queue = l.queue[1:]
				l.queueBytes -= it.size
				l.addGapLocked(it.seq, reasonShed)
				if b.count > 0 {
					break // a shed record ends the batch (section 6)
				}
				l.next++
				b.firstSeq = l.next
				continue
			}
			idx, known := scopeIdx[it.scope]
			extra := 0
			if !known {
				if len(b.scopes) == maxScopes {
					break
				}
				extra = scopeBytes(it.scope)
				idx = len(b.scopes)
			}
			if b.bytes+it.size+extra+1 > maxBytes || b.bytes+it.size+extra+1 > roomBytes {
				break
			}
			if !known {
				scopeIdx[it.scope] = idx
				b.scopes = append(b.scopes, it.scope)
			}
			e := it.entry
			e.Scope = idx
			l.queue = l.queue[1:]
			l.queueBytes -= it.size
			b.entries = append(b.entries, e)
			b.count++
			b.bytes += it.size + extra + 1
			l.next++
		}
		if b.count == 0 {
			return
		}
		b.gaps = l.takeGapsLocked(b.firstSeq)
		l.outbox = append(l.outbox, b)
	}
}

// logMaxBytes is the most a log batch's records and scopes may encode to: 64
// KiB, or the frame minus the reserve, less the envelope.
func (l *lane) logMaxBytes() int {
	return min(logBatchBytes, l.limits.MaxFrameBytes-envelopeReserve) - logEnvelope
}

// shedsLocked reports whether a log record can never be sent: over the
// collector's record limit, or too large to fit a batch alone with its own
// scope and a separator (row D24). formLogsLocked sheds it, and logRoomLocked
// counts it as work, so the lane never waits on a record it cannot send.
func (l *lane) shedsLocked(it item) bool {
	if l.limits.MaxRecordBytes > 0 && it.size > l.limits.MaxRecordBytes {
		return true
	}
	return it.size+scopeBytes(it.scope) >= l.logMaxBytes() // its size, its scope and a separator over the limit
}

// scopeBytes bounds a scope's encoded size in a log batch's scopes.
func scopeBytes(s cssa.Scope) int { return len(s.Name) + len(s.Version) + 32 }

// logRoomLocked reports whether the outbox has room for the log queue's
// oldest record, in records and in bytes, as formLogsLocked counts a batch's
// first record: only then is its flush work the lane can do (row D23).
func (l *lane) logRoomLocked() bool {
	recs, bytes := l.outboxRoomLocked()
	it := l.queue[0]
	// a record that will be shed needs no byte room; one that is sent needs its
	// size, its scope and a separator
	return recs > 0 && (l.shedsLocked(it) || it.size+scopeBytes(it.scope) < bytes)
}

// formGapsOnlyLocked sends the trailing shed's report when the log channel
// has nothing else to send: a gaps-only append, firstSeq the next unsent
// seq, on the 200 ms flush timer (row W15).
func (l *lane) formGapsOnlyLocked(now time.Time) {
	l.skipShedLocked()
	if len(l.queue) > 0 || len(l.outbox) > 0 {
		l.gapsSince = time.Time{}
		return
	}
	pending := false
	for _, g := range l.gaps {
		if g.To < l.next {
			pending = true
		}
	}
	if !pending {
		l.gapsSince = time.Time{}
		return
	}
	if l.gapsSince.IsZero() {
		l.gapsSince = now
	}
	if !l.draining && now.Before(l.gapsSince.Add(logFlush)) {
		return
	}
	gaps := l.takeGapsLocked(l.next)
	l.outbox = append(l.outbox, &batch{firstSeq: l.next, entries: []wire.LogEntry{}, scopes: []cssa.Scope{}, gaps: gaps})
	l.gapsSince = time.Time{}
}

// params encodes a batch's request, sentAt re-stamped now (A.1; row D10).
func (l *lane) params(b *batch, now time.Time) any {
	if l.logs {
		return wire.LogsAppendParams{SentAt: now, FirstSeq: b.firstSeq, Scopes: b.scopes, Records: b.entries, Gaps: b.gaps}
	}
	return wire.ExportParams{CatalogHash: b.catalogHash, Source: l.x.src, SentAt: now, Records: b.records, Gaps: b.gaps}
}

func (l *lane) method() string {
	if l.logs {
		return wire.MethodLogsAppend
	}
	return wire.MethodExport
}

func (l *lane) inflightLocked() int {
	n := 0
	for _, b := range l.outbox {
		if b.inflight {
			n++
		}
	}
	return n
}

// growBackoffLocked schedules the next attempt: 100 ms doubling to 30 s, with
// jitter in its upper half (section 8).
func (l *lane) growBackoffLocked(now time.Time) {
	l.backoff = min(backoffCeiling, max(backoffFloor, 2*l.backoff))
	half := l.backoff / 2
	l.retryAt = now.Add(half + rand.N(half+1)) //nolint:gosec // G404: backoff jitter, not a secret
}

// connect dials and authenticates the lane's session, then, on the default
// channel, puts the catalog. A failure schedules the next attempt; there is
// no other carrier (row A8).
func (l *lane) connect(now time.Time) {
	x := l.x
	if l.ctx.Err() != nil {
		return // the drain has ended the lane's sessions (row X9)
	}
	if !l.logs {
		x.setState(cssa.UpstreamConnecting)
	}
	ctx, cancel := context.WithTimeout(l.ctx, handshakeDeadline)
	defer cancel()
	c, ar, err := x.open(ctx, l.profile)
	if err == nil {
		go c.readLoop(func(method string, params jsontext.Value) { l.onNote(c, method, params) },
			func(id jsontext.Value, method string, params jsontext.Value) bool {
				return l.onRequest(c, id, method, params)
			},
			func() { l.onLost(c) })
		l.mu.Lock()
		halted := l.halted
		if !halted {
			l.opening = c // the drain closes it (row X9)
		}
		l.mu.Unlock()
		switch {
		case halted:
			err = errTransport
		case !l.logs:
			err = l.putCatalog(c, true)
		}
	}
	l.mu.Lock()
	l.opening = nil
	if l.halted {
		l.mu.Unlock()
		if c != nil {
			c.close()
		}
		return
	}
	if err == nil && c.isDead() {
		err = errTransport // the session ended before it was installed
	}
	if err != nil {
		l.growBackoffLocked(now)
		l.mu.Unlock()
		if c != nil {
			c.close()
		}
		if !l.logs {
			x.setState(cssa.UpstreamUnavailable)
		}
		x.diagf(cssa.LevelWarnNumber, "cssa export: the %s session could not be opened: %v", l.profile, err)
		return
	}
	l.conn, l.limits, l.backoff, l.retryAt = c, ar.Limits, 0, time.Time{}
	for _, b := range l.outbox {
		b.inflight = false // every unacknowledged batch replays, unchanged (row D10)
	}
	dropped := l.fitOutboxLocked()
	l.lastSend, l.nextTick = now, now.Add(l.every())
	l.mu.Unlock()
	if !l.logs {
		x.setState(cssa.UpstreamLive)
	}
	x.traceEvent(l.profile, "connected", now)
	if dropped > 0 {
		x.diagf(cssa.LevelWarnNumber, "cssa export: %d unacknowledged %s records dropped to fit the session's limits", dropped, l.profile)
	}
}

// putCatalog puts the engine's catalog when it changed since the last put,
// or always when force (a new session): descriptors before samples (section
// 8).
func (l *lane) putCatalog(c *conn, force bool) error {
	cat := l.x.catalog()
	p := wire.CatalogPutParams{Descriptors: cat.Descriptors, EventSchemas: cat.EventSchemas, StateSchemas: cat.StateSchemas, Manifests: cat.Manifests}
	sum, err := jsonv2.Marshal(p)
	if err != nil {
		return err
	}
	l.mu.Lock()
	same := !force && string(sum) == l.catSum
	l.mu.Unlock()
	if same {
		return nil
	}
	raw, err := l.call(c, wire.MethodCatalogPut, p)
	if err != nil {
		return err
	}
	var res wire.CatalogPutResult
	if err := jsonv2.Unmarshal(raw, &res); err != nil {
		return err
	}
	l.mu.Lock()
	l.catHash, l.catSum = res.CatalogHash, string(sum)
	l.mu.Unlock()
	return nil
}

// call sends a request on c and waits for its reply, bounded by the request
// deadline on the engine's clock as a batch's request is: unanswered for 10 s,
// the session is closed (row D20). The drain ends the wait by closing c (row
// X9).
func (l *lane) call(c *conn, method string, params any) (jsontext.Value, error) {
	ch := make(chan reply, 1)
	t := l.x.clock.NewTimer(requestDeadline)
	defer t.Stop()
	if err := c.send(method, params, func(r reply) { ch <- r }); err != nil {
		return nil, err
	}
	select {
	case r := <-ch:
		return r.result, r.err
	case <-t.C():
		c.close()
		return nil, errTransport
	}
}

// onLost is the reader's end of a session: every batch in flight replays on
// the next session, after the backoff. Only the installed default session's
// loss sets Upstream to connecting (rows D16, D21).
func (l *lane) onLost(c *conn) {
	now := l.x.clock.Now()
	l.mu.Lock()
	installed := l.conn == c
	if installed {
		l.conn = nil
		for _, b := range l.outbox {
			b.inflight = false
		}
		if l.retryAt.Before(now) {
			l.growBackoffLocked(now)
		}
	}
	l.mu.Unlock()
	if installed && !l.logs {
		l.x.setState(cssa.UpstreamConnecting)
	}
	l.x.traceEvent(l.profile, "lost", now)
	l.signal()
}

// onNote handles the collector's notification: cssa.closing backs off, and
// is never answered (crypto review K4).
func (l *lane) onNote(c *conn, method string, params jsontext.Value) {
	if method != wire.MethodClosing {
		c.close()
		return
	}
	var p wire.ClosingParams
	if jsonv2.Unmarshal(params, &p) != nil {
		p = wire.ClosingParams{}
	}
	now := l.x.clock.Now()
	l.mu.Lock()
	if p.RetryAfterMs > 0 {
		l.retryAt = now.Add(time.Duration(p.RetryAfterMs) * time.Millisecond)
	} else {
		l.growBackoffLocked(now)
	}
	l.mu.Unlock()
}

// onRequest answers the collector's request on the log session: 0047's
// cssa.logs.setLevel, with A.2's result or 3005 when the params are not one
// of its forms (row V13). Any other request, or one on the default session,
// closes the session. The level is applied here, in arrival order; the reply
// is written on its own goroutine, so the reader goes on reading while it
// waits: a collector writing a batch's reply at the same moment would
// otherwise wait for this reader while this reader waits for it (seen over
// net.Pipe under -race in CS3 pass 2). A failed write closes the session.
func (l *lane) onRequest(c *conn, id jsontext.Value, method string, params jsontext.Value) bool {
	lv := l.x.levels
	if !l.logs || lv == nil || method != wire.MethodLogsSetLevel {
		return false
	}
	res, err := lv.apply(params)
	code := 0
	if err != nil {
		code = int(cssa.CodeInvalidRecord)
	}
	go func() {
		if c.respond(id, res, code) != nil {
			c.close()
		}
	}()
	return true
}

// onReply settles one batch: a result acknowledges it, rejected records
// included, which are never retried (row W9); a retryable error (busy) puts
// it back to replay unchanged after the collector's retryAfterMs; any other
// error drops it.
func (l *lane) onReply(c *conn, b *batch, r reply) {
	now := l.x.clock.Now()
	var msg string
	l.mu.Lock()
	i := slices.Index(l.outbox, b)
	switch {
	case i < 0 || l.conn != c || errors.Is(r.err, errTransport):
	case r.err == nil:
		l.outbox = slices.Delete(l.outbox, i, i+1)
		if !l.logs {
			l.x.last.Store(now.UnixNano()) // the default session's only, the one Upstream reports (rows D16, D18)
		}
		var res wire.ExportResult
		if jsonv2.Unmarshal(r.result, &res) == nil && len(res.Rejected) > 0 {
			msg = fmt.Sprintf("cssa export: the collector rejected %d %s records; they are not retried", len(res.Rejected), l.profile)
		}
	default:
		var re *rpcError
		if !errors.As(r.err, &re) {
			re = nil
		}
		d := wire.ErrorData{}
		if re != nil {
			d = re.data()
		}
		if re != nil && (re.Code == int(cssa.CodeBusy) || (d.Retryable != nil && *d.Retryable)) {
			b.inflight = false
			if d.RetryAfterMs > 0 {
				l.retryAt = now.Add(time.Duration(d.RetryAfterMs) * time.Millisecond)
			} else {
				l.growBackoffLocked(now)
			}
		} else {
			l.outbox = slices.Delete(l.outbox, i, i+1)
			msg = fmt.Sprintf("cssa export: a %s batch of %d records was refused: %v", l.profile, b.count, r.err)
		}
	}
	l.mu.Unlock()
	if msg != "" {
		l.x.diagf(cssa.LevelWarnNumber, "%s", msg)
	}
	l.signal()
}

// pump does the lane's due work at now: request deadlines, batches, sends,
// the heartbeat and the gaps-only append.
func (l *lane) pump(now time.Time) {
	l.mu.Lock()
	c := l.conn
	if c == nil {
		l.mu.Unlock()
		return
	}
	for _, b := range l.outbox {
		if b.inflight && !now.Before(b.sentClock.Add(requestDeadline)) {
			l.mu.Unlock()
			c.close() // its batches replay on the next session
			return
		}
	}
	// The default lane's export tick; at high water it also ticks with an
	// empty queue, so recovery is judged (rows P11, P12).
	tick := !l.logs && (len(l.queue) > 0 || l.pressured) && (l.draining || !now.Before(l.nextTick))
	var trigger string
	var shedding bool
	if tick && !l.draining {
		trigger, shedding = l.judgeLocked() // the queue as the tick finds it, before forming
	}
	l.mu.Unlock()
	if trigger != "" {
		l.emitPolicy(trigger, shedding, now) // enqueued here, so formed at this tick
	}
	if tick {
		l.mu.Lock()
		formDefault := len(l.queue) > 0
		l.mu.Unlock()
		if formDefault {
			if err := l.putCatalog(c, false); err != nil {
				c.close()
				return
			}
		}
		l.mu.Lock()
		l.formDefaultLocked(l.catHash)
		l.nextTick = now.Add(l.every())
		l.mu.Unlock()
	}
	l.mu.Lock()
	if l.logs {
		l.formLogsLocked(l.logFlushLocked(now))
		l.formGapsOnlyLocked(now)
	}
	var sends []*batch
	if !now.Before(l.retryAt) {
		free := l.window - l.inflightLocked()
		for _, b := range l.outbox {
			if free == 0 {
				break
			}
			if !b.inflight {
				b.inflight, b.sentClock = true, now
				sends = append(sends, b)
				free--
			}
		}
	}
	full := l.inflightLocked() == l.window && len(l.outbox) > l.window
	hb := l.heartbeatEveryLocked()
	heartbeat := hb > 0 && len(sends) == 0 && l.inflightLocked() == 0 && !now.Before(l.lastSend.Add(hb))
	if len(sends) > 0 || heartbeat {
		l.lastSend = now
	}
	high := l.high
	l.mu.Unlock()
	for _, b := range sends {
		l.x.traceEvent(l.profile, "send:"+l.method(), now)
		if err := c.send(l.method(), l.params(b, l.x.clock.Now()), func(r reply) { l.onReply(c, b, r) }); err != nil {
			l.onLost(c)
			return
		}
	}
	if full {
		l.x.traceEvent(l.profile, "window-full", now)
	}
	if heartbeat {
		l.x.traceEvent(l.profile, "send:"+wire.MethodHeartbeat, now)
		if err := c.send(wire.MethodHeartbeat, wire.HeartbeatParams{InstanceID: l.x.src.InstanceID, SeqHighWater: high, SentAt: now}, nil); err != nil {
			l.onLost(c)
		}
	}
}

// heartbeatEveryLocked is how often an idle session heartbeats: the
// session's limits.heartbeatSeconds on the default session, the interval its
// hello declared (rows W14, D11); never on a log session, whose
// heartbeatSeconds is 0 (A.9 step 6).
func (l *lane) heartbeatEveryLocked() time.Duration {
	if l.logs {
		return 0
	}
	return time.Duration(l.limits.HeartbeatSeconds) * time.Second
}

// nextWakeLocked is the earliest moment the lane has due work.
func (l *lane) nextWakeLocked(now time.Time) time.Time {
	next := now.Add(time.Hour)
	earlier := func(t time.Time) {
		if !t.IsZero() && t.Before(next) {
			next = t
		}
	}
	if l.conn == nil || now.Before(l.retryAt) {
		earlier(l.retryAt)
	}
	if l.logs && !l.draining && (len(l.queue) > 0 || l.pressured) {
		earlier(l.policyAt) // the log lane's pressure tick, with or without a session (row P11)
	}
	// The rest is a session's work. With no session the lane waits for its
	// next attempt and its pressure tick only, never looping (row D19). A
	// wake counts only when it can do work: the log flush with outbox room
	// for the oldest record (row D23), the heartbeat with nothing in flight
	// (row D22); otherwise a reply, a lost session or a new record signals.
	if l.conn != nil {
		inflight := false
		for _, b := range l.outbox {
			if b.inflight {
				inflight = true
				earlier(b.sentClock.Add(requestDeadline))
			}
		}
		switch {
		case l.logs && len(l.queue) > 0:
			if l.logRoomLocked() {
				earlier(l.queue[0].at.Add(logFlush))
			}
		case l.logs && !l.gapsSince.IsZero():
			earlier(l.gapsSince.Add(logFlush))
		case !l.logs && (len(l.queue) > 0 || l.pressured):
			earlier(l.nextTick)
		}
		if hb := l.heartbeatEveryLocked(); hb > 0 && !inflight {
			earlier(l.lastSend.Add(hb))
		}
	}
	if next.Before(now) {
		return now
	}
	return next
}

// run is the lane's sender: it opens the session, forms and sends batches
// and heartbeats, and waits on the engine's clock.
func (l *lane) run() {
	defer close(l.done)
	t := l.x.clock.NewTimer(time.Hour)
	defer t.Stop()
	for {
		select {
		case <-l.stop:
			return
		default:
		}
		now := l.x.clock.Now()
		l.mu.Lock()
		needConn := l.conn == nil && !now.Before(l.retryAt)
		l.mu.Unlock()
		if needConn {
			l.connect(now)
		}
		l.logPolicy(now)
		l.pump(now)
		l.mu.Lock()
		if l.draining && len(l.queue) == 0 && len(l.outbox) == 0 {
			select {
			case <-l.drainedCh:
			default:
				close(l.drainedCh)
			}
		}
		next := l.nextWakeLocked(now)
		l.mu.Unlock()
		l.x.traceEvent(l.profile, "wait", now)
		t.Reset(next.Sub(now))
		select {
		case <-l.stop:
			return
		case <-l.wake:
		case <-t.C():
		}
	}
}

// drain is section 12's step 3 for this channel: no record is taken after it
// begins; what is queued is batched at once and sent; it returns when every
// batch is acknowledged, or when ctx ends. Then it ends any dial or handshake
// in progress, closes the lane's session and any session being opened, and
// only then waits for the sender, which may be blocked on one of them, so it
// returns by ctx (row X9). It reports the records left unsent.
func (l *lane) drain(ctx context.Context) int {
	l.mu.Lock()
	l.closed, l.draining = true, true
	started := l.started
	l.mu.Unlock()
	if started {
		l.signal()
		select {
		case <-l.drainedCh:
		case <-ctx.Done():
		}
	}
	l.cancel()
	l.mu.Lock()
	l.halted = true
	cs := []*conn{l.conn, l.opening}
	l.conn, l.opening = nil, nil
	l.mu.Unlock()
	for _, c := range cs {
		if c != nil {
			c.close()
		}
	}
	if started {
		close(l.stop)
		<-l.done
	}
	for _, c := range cs {
		if c != nil {
			<-c.done
		}
	}
	l.mu.Lock()
	unsent := 0
	for _, b := range l.outbox {
		unsent += b.count
	}
	unsent += len(l.queue)
	l.mu.Unlock()
	return unsent
}
