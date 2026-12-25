package collect

import (
	"sort"
	"sync"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/wire"
)

// The collector's batch limits and gap rules (sections 6 and 8; A.4).
const (
	// envelopeReserve is section 9's envelope reserve: a cssa.export batch
	// holds at most the frame minus it (row W5).
	envelopeReserve = 4 << 10
	// maxLogBatchBytes is A.4's bound on one cssa.logs.append batch.
	maxLogBatchBytes = 64 << 10
	// maxGaps is A.4's gaps bound per batch.
	maxGaps = 64
	// maxGapEntries bounds the gap labels kept per managed server and
	// channel; the lowest positions are dropped first (a choice of pass 4).
	maxGapEntries = 4096
	// skewLimit is section 8's clock-skew bound (rows D7, D14).
	skewLimit = 5 * time.Second
)

// Gap reasons (section 8): superseded and shed are the producer's; rejected
// the collector's; unknown a missing seq nobody reported.
const (
	gapSuperseded = "superseded"
	gapShed       = "shed"
	gapRejected   = "rejected"
	gapUnknown    = "unknown"
)

// streamKey is section 8's dedup key: (managed server, instanceId, channel)
// (rows D1 to D3, D15).
type streamKey struct{ managed, instance, channel string }

// slot is one dedup window entry: a seq and its content hash.
type slot struct {
	seq  uint64
	hash [32]byte
	used bool
}

// stream is one dedup key's state within a receiver generation: the last
// dedupWindow sequence numbers' hashes, the highest accepted seq, and the
// highest number known (accepted, duplicate, rejected or reported), from
// which an unreported missing seq is labelled unknown (rows D1 to D3, D15,
// W13, W17). Its mu is held across one batch.
type stream struct {
	mu       sync.Mutex
	slots    []slot
	high     uint64
	accepted bool
	frontier uint64
	known    bool
	// ignored counts gap numbers ignored because they were accepted in an
	// earlier batch (row W17).
	ignored int64
}

// tooOld reports whether seq lies below the window's low watermark (row D3).
func (s *stream) tooOld(seq uint64) bool {
	return s.accepted && s.high >= dedupWindow && seq <= s.high-dedupWindow
}

// lookup returns seq's hash when the window holds it.
func (s *stream) lookup(seq uint64) ([32]byte, bool) {
	if s.slots == nil {
		return [32]byte{}, false
	}
	sl := s.slots[seq%dedupWindow]
	if !sl.used || sl.seq != seq || s.tooOld(seq) {
		return [32]byte{}, false
	}
	return sl.hash, true
}

// isAccepted reports whether seq was accepted and is still in the window.
func (s *stream) isAccepted(seq uint64) bool {
	_, ok := s.lookup(seq)
	return ok
}

// accept records seq's hash.
func (s *stream) accept(seq uint64, hash [32]byte) {
	if s.slots == nil {
		s.slots = make([]slot, dedupWindow)
	}
	s.slots[seq%dedupWindow] = slot{seq: seq, hash: hash, used: true}
	if !s.accepted || seq > s.high {
		s.high, s.accepted = seq, true
	}
	s.see(seq)
}

// see raises the frontier to n.
func (s *stream) see(n uint64) {
	if !s.known || n > s.frontier {
		s.frontier, s.known = n, true
	}
}

// streamFor returns the key's stream, made at its first use. The streams
// are dropped at a restart (row D5) and an instance's when its credential is
// revoked (section 8).
func (c *Collector) streamFor(k streamKey) *stream {
	c.smu.Lock()
	defer c.smu.Unlock()
	s := c.streams[k]
	if s == nil {
		s = &stream{}
		c.streams[k] = s
	}
	return s
}

// dropStreams frees the dedup windows of managed's instances in instances
// (section 8: freed when the instance's credential is revoked).
func (c *Collector) dropStreams(managed string, instances map[string]bool) {
	c.smu.Lock()
	defer c.smu.Unlock()
	for k := range c.streams {
		if k.managed == managed && instances[k.instance] {
			delete(c.streams, k)
		}
	}
}

// span is an inclusive range of seq.
type span struct{ from, to uint64 }

func (a span) overlaps(b span) bool { return a.from <= b.to && b.from <= a.to }

// subtract returns the parts of in outside cut.
func subtract(in []span, cut span) []span {
	var out []span
	for _, p := range in {
		if !p.overlaps(cut) {
			out = append(out, p)
			continue
		}
		if p.from < cut.from {
			out = append(out, span{p.from, cut.from - 1})
		}
		if p.to > cut.to {
			out = append(out, span{cut.to + 1, p.to})
		}
	}
	return out
}

// gapEntry is one gap label: an instance's range, its reason, and the ring
// position it precedes, which places it in a reader's page (rows W13, W17).
type gapEntry struct {
	instance string
	span
	reason string
	pos    uint64
}

// gapLog is one managed server's and channel's gap labels, in the order
// recorded. It survives a restart (its positions are the rings', which are
// kept) and is bounded by maxGapEntries.
type gapLog struct {
	mu      sync.Mutex
	entries []gapEntry
}

type gapKey struct{ managed, channel string }

func (c *Collector) gapLogFor(managed, channel string) *gapLog {
	c.smu.Lock()
	defer c.smu.Unlock()
	k := gapKey{managed, channel}
	g := c.gaps[k]
	if g == nil {
		g = &gapLog{}
		c.gaps[k] = g
	}
	return g
}

// trimLocked keeps the newest maxGapEntries entries.
func (g *gapLog) trimLocked() {
	if n := len(g.entries) - maxGapEntries; n > 0 {
		g.entries = append([]gapEntry(nil), g.entries[n:]...)
	}
}

// report records a producer's range with its reason (rows W13, W17): numbers
// accepted in an earlier batch keep their records and are ignored and
// counted; numbers already reported are ignored; numbers labelled unknown
// are re-labelled; the rest are new labels at pos.
func (g *gapLog) report(st *stream, inst string, r span, reason string, pos uint64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	pieces := []span{r}
	var keep []gapEntry
	for _, e := range g.entries {
		if e.instance != inst || !e.overlaps(r) {
			keep = append(keep, e)
			continue
		}
		ov := span{max(e.from, r.from), min(e.to, r.to)}
		pieces = subtract(pieces, ov)
		if e.reason != gapUnknown {
			keep = append(keep, e) // reported before: ignored
			continue
		}
		for _, rest := range subtract([]span{e.span}, ov) {
			keep = append(keep, gapEntry{instance: inst, span: rest, reason: gapUnknown, pos: e.pos})
		}
		keep = append(keep, gapEntry{instance: inst, span: ov, reason: reason, pos: e.pos})
	}
	g.entries = keep
	for _, p := range pieces {
		for _, q := range st.unaccepted(p) {
			g.entries = append(g.entries, gapEntry{instance: inst, span: q, reason: reason, pos: pos})
		}
	}
	g.trimLocked()
}

// unaccepted splits p around the numbers the window holds as accepted,
// counting each one in s.ignored (row W17).
func (s *stream) unaccepted(p span) []span {
	out := []span{p}
	if !s.accepted {
		return out
	}
	lo := p.from
	if s.high >= dedupWindow && lo <= s.high-dedupWindow {
		lo = s.high - dedupWindow + 1
	}
	hi := min(p.to, s.high)
	for n := lo; n <= hi && n >= lo; n++ {
		if s.isAccepted(n) {
			out = subtract(out, span{n, n})
			s.ignored++
		}
		if n == hi {
			break
		}
	}
	return out
}

// label records the collector's own label (rejected, unknown) for the parts
// of r no entry names yet.
func (g *gapLog) label(st *stream, inst string, r span, reason string, pos uint64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	pieces := []span{r}
	for _, e := range g.entries {
		if e.instance == inst && e.overlaps(r) {
			pieces = subtract(pieces, e.span)
		}
	}
	for _, p := range pieces {
		for _, q := range st.unaccepted(p) {
			g.entries = append(g.entries, gapEntry{instance: inst, span: q, reason: reason, pos: pos})
		}
	}
	g.trimLocked()
}

// clear drops seq from inst's labels: a record accepted after all.
func (g *gapLog) clear(inst string, seq uint64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	cut := span{seq, seq}
	var keep []gapEntry
	for _, e := range g.entries {
		if e.instance != inst || !e.overlaps(cut) {
			keep = append(keep, e)
			continue
		}
		for _, rest := range subtract([]span{e.span}, cut) {
			keep = append(keep, gapEntry{instance: inst, span: rest, reason: e.reason, pos: e.pos})
		}
	}
	g.entries = keep
}

// within returns the labels whose position lies in [from, to), or at or
// above from when head is set, ordered by position.
func (g *gapLog) within(from, to uint64, head bool) []gapEntry {
	g.mu.Lock()
	defer g.mu.Unlock()
	var out []gapEntry
	for _, e := range g.entries {
		if e.pos >= from && (e.pos < to || head) {
			out = append(out, e)
		}
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].pos < out[j].pos })
	return out
}

// item is one record of a batch, with the seq the wire gave it.
type item struct {
	seq uint64
	rec cssa.Record
	// refused, when not zero, rejects the record before its check (a log
	// record on a default session, 3009; a bad scope index, 3005).
	refused cssa.Code
}

// batch is one cssa.export or cssa.logs.append, decoded.
type batch struct {
	channel string
	items   []item
	gaps    []wire.Gap
	sentAt  time.Time
	// bound is section 8's gap bound: the highest seq the batch carries, or
	// a gaps-only append's firstSeq.
	bound uint64
	// high is the highest number the batch accounts for: its highest seq, or
	// a gaps-only append's firstSeq - 1 (hasHigh false at firstSeq 0).
	high    uint64
	hasHigh bool
}

// checkGaps is section 8's gap report edges (row W17) and A.4's bound: a
// range that is reversed, has another reason, reaches the bound or includes
// a seq of the batch is 3005, and so is a 65th range.
func (b *batch) checkGaps() *rpcError {
	if len(b.gaps) > maxGaps {
		return cssaError(cssa.CodeInvalidRecord, "/gaps")
	}
	for _, g := range b.gaps {
		if g.From > g.To || (g.Reason != gapSuperseded && g.Reason != gapShed) || g.To >= b.bound {
			return cssaError(cssa.CodeInvalidRecord, "/gaps")
		}
		for _, it := range b.items {
			if it.seq >= g.From && it.seq <= g.To {
				return cssaError(cssa.CodeInvalidRecord, "/gaps")
			}
		}
	}
	return nil
}

// ingest stores one producer batch of the session's source (rows D1 to D3,
// D7, D15, W13, W17): the batch's gaps are recorded, then each record is
// deduplicated by seq and content hash in its (managed server, instanceId,
// channel) window, checked and stored through the managed server's ingress
// with the collector's stamp; a missing seq nobody reported is labelled
// unknown. Once a batch has stored a record, the gateway's total is trimmed
// (row D29). It returns the dispositions, or an error reply.
func (cn *conn) ingest(b *batch) (wire.ExportResult, *rpcError) {
	s, c := cn.sess, cn.c
	if e := b.checkGaps(); e != nil {
		return wire.ExportResult{}, e
	}
	now := c.now()
	skewed := skewOf(b.sentAt, now)
	c.mu.Lock()
	gen := c.generation
	c.mu.Unlock()
	c.seen(s, now, skewed)
	in, err := c.ingressFor(s.cred.managed)
	if err != nil {
		return wire.ExportResult{}, cssaError(codeOf(err), "")
	}
	st := c.streamFor(streamKey{s.cred.managed, s.instance, b.channel})
	gl := c.gapLogFor(s.cred.managed, b.channel)
	st.mu.Lock()
	defer st.mu.Unlock()
	pos := ringNext(in, b.channel)
	before, knew := st.frontier, st.known
	for _, g := range b.gaps {
		gl.report(st, s.instance, span{g.From, g.To}, g.Reason, pos)
		st.see(g.To)
	}
	res := wire.ExportResult{Generation: gen, Accepted: []wire.SeqRange{}, Duplicates: []wire.SeqRange{},
		Rejected: []wire.Rejection{}, Durability: "volatile"}
	kinds := map[cssa.Kind]bool{}
	for _, it := range b.items {
		code := c.store(in, st, s, b.channel, it, now, skewed)
		switch code {
		case 0:
			res.Accepted = addSeq(res.Accepted, it.seq)
			gl.clear(s.instance, it.seq)
			kinds[it.rec.Kind] = true
		case codeDuplicate:
			res.Duplicates = addSeq(res.Duplicates, it.seq)
		default:
			res.Rejected = append(res.Rejected, wire.Rejection{Seq: it.seq, Reason: wire.CodeName(code)})
			if code != cssa.CodeTooOld {
				gl.label(st, s.instance, span{it.seq, it.seq}, gapRejected, pos)
				st.see(it.seq)
			}
		}
	}
	if b.hasHigh {
		// Row W13: a seq below the batch's highest that nothing accounts for
		// is unknown, until a later report names it.
		// before < b.high - 1 cannot wrap: a frontier of 2^64-1, set by a
		// heartbeat, leaves nothing above it to label.
		if knew && b.high > 0 && before < b.high-1 {
			gl.label(st, s.instance, span{before + 1, b.high - 1}, gapUnknown, pos)
		}
		st.see(b.high)
	}
	if len(kinds) > 0 {
		c.changed(s.cred.managed, kinds)
	}
	if len(res.Accepted) > 0 {
		c.trimGateway() // row D29: once a batch that stored a record
	}
	return res, nil
}

// codeDuplicate is store's outcome for a replayed seq with the same hash.
const codeDuplicate cssa.Code = -1

// store is one record's dedup, check and store (rows D1 to D3, D15): too old,
// a duplicate, a conflict (3005), the check's code, the store's code, or 0.
func (c *Collector) store(in *cssa.Ingress, st *stream, s *session, channel string, it item, now time.Time, skewed bool) cssa.Code {
	if st.tooOld(it.seq) {
		return cssa.CodeTooOld
	}
	if it.refused != 0 {
		return it.refused
	}
	chk, err := in.Check(it.rec)
	if err != nil {
		return codeOf(err)
	}
	if h, ok := st.lookup(it.seq); ok {
		if h == chk.Hash() {
			return codeDuplicate
		}
		return cssa.CodeInvalidRecord // the same seq with another hash (row D2)
	}
	if err := in.Store(chk, cssa.Stamp{Channel: channel, InstanceID: s.instance, Seq: it.seq, Observed: now, Skewed: skewed}); err != nil {
		return codeOf(err)
	}
	st.accept(it.seq, chk.Hash())
	return 0
}

// skewOf is section 8's skew test: sentAt more than 5 s from the receive
// time.
func skewOf(sentAt, now time.Time) bool {
	d := now.Sub(sentAt)
	return d > skewLimit || d < -skewLimit
}

// ringNext is the next position of managed's ring of channel.
func ringNext(in *cssa.Ingress, channel string) uint64 {
	st := in.Stores(core.Mint())
	if st == nil {
		return 0
	}
	if rg := st.Rings[channel]; rg != nil {
		return rg.Next()
	}
	return 0
}

// export is cssa.export on a producer's default session (rows A3, A4, W5,
// W10, W12, W13, W17): the batch's source must carry the instanceId bound at
// hello, and its serviceName is a claim only; a batch over 256 records or
// over the frame minus the 4 KiB reserve is 3008; a log record is refused
// 3009, since a default session accepts none; the rest is ingest's.
func (cn *conn) export(req request, frameLen int) bool {
	// The byte bound is checked before the batch is decoded.
	if frameLen > frameBytes-envelopeReserve {
		return cn.reply(req.id, nil, cssaError(cssa.CodeTooLarge, "/records"))
	}
	var p wire.ExportParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	s := cn.sess
	if p.Source.InstanceID != s.instance {
		return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, "/source/instanceId"))
	}
	if len(p.Records) > maxBatchRecords {
		return cn.reply(req.id, nil, cssaError(cssa.CodeTooLarge, "/records"))
	}
	if len(p.Records) == 0 {
		return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, "/records"))
	}
	cn.c.mu.Lock()
	s.claim = p.Source.ServiceName
	cn.c.mu.Unlock()
	b := &batch{channel: core.ChannelDefault, gaps: p.Gaps, sentAt: p.SentAt, hasHigh: true}
	for i, r := range p.Records {
		it := item{seq: r.Seq, rec: r}
		if r.Kind == cssa.KindLog {
			it.refused = cssa.CodeForbidden
		}
		b.items = append(b.items, it)
		if i == 0 || r.Seq > b.high {
			b.high = r.Seq
		}
	}
	b.bound = b.high
	res, e := cn.ingest(b)
	if e != nil {
		return cn.reply(req.id, nil, e)
	}
	return cn.reply(req.id, res, nil)
}

// logsAppend is cssa.logs.append on a producer's log session (rows W5, W12,
// W15, W17): record i has seq firstSeq+i, its scope from the batch's table;
// the collector stamps the managed server and the hello-bound instanceId. A
// batch over 256 records or 64 KiB is 3008; one with neither records nor
// gaps is 3005.
func (cn *conn) logsAppend(req request, frameLen int) bool {
	// The byte bound is checked before the batch is decoded.
	if frameLen > maxLogBatchBytes {
		return cn.reply(req.id, nil, cssaError(cssa.CodeTooLarge, "/records"))
	}
	var p wire.LogsAppendParams
	if decodeParams(req.params, &p) != nil {
		cn.close(reasonMalformed)
		return false
	}
	if len(p.Records) > maxBatchRecords {
		return cn.reply(req.id, nil, cssaError(cssa.CodeTooLarge, "/records"))
	}
	if len(p.Records) == 0 && len(p.Gaps) == 0 {
		return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, "/records"))
	}
	if !seqsInBound(p.FirstSeq, len(p.Records)) {
		return cn.reply(req.id, nil, cssaError(cssa.CodeInvalidRecord, "/firstSeq"))
	}
	b := &batch{channel: core.ChannelLogs, gaps: p.Gaps, sentAt: p.SentAt}
	for i, le := range p.Records {
		b.items = append(b.items, logItem(p.FirstSeq+uint64(i), le, p.Scopes))
	}
	switch {
	case len(p.Records) > 0:
		b.high, b.hasHigh = p.FirstSeq+uint64(len(p.Records))-1, true
		b.bound = b.high
	default:
		b.bound = p.FirstSeq
		if p.FirstSeq > 0 {
			b.high, b.hasHigh = p.FirstSeq-1, true
		}
	}
	res, e := cn.ingest(b)
	if e != nil {
		return cn.reply(req.id, nil, e)
	}
	return cn.reply(req.id, wire.LogsAppendResult(res), nil)
}

// seqsInBound is row W18: an append's seqs firstSeq to firstSeq+n-1 (n
// records), or a gaps-only append's firstSeq (n 0), lie within A.1's seq
// bound, checked before any sum is formed, so none wraps.
func seqsInBound(firstSeq uint64, n int) bool {
	const bound = uint64(cssa.IJSONMax)
	if firstSeq > bound {
		return false
	}
	return n == 0 || uint64(n-1) <= bound-firstSeq //nolint:gosec // G115: n is a record count, at most 256, and above 0 here
}

// logItem is one LogEntry as a wire log record (section 6, "Log channel").
func logItem(seq uint64, le wire.LogEntry, scopes []cssa.Scope) item {
	it := item{seq: seq}
	if le.Scope < 0 || le.Scope >= len(scopes) {
		it.refused = cssa.CodeInvalidRecord
		return it
	}
	it.rec = cssa.Record{Seq: seq, Time: le.Time, Scope: scopes[le.Scope], Kind: cssa.KindLog, TraceID: le.TraceID,
		SpanID: le.SpanID, ParentSpanID: le.ParentSpanID, TraceFlags: le.TraceFlags, SessionID: le.SessionID,
		OperationID: le.OperationID, Attributes: le.Attributes,
		Log: &cssa.LogBody{SeverityNumber: le.SeverityNumber, SeverityText: le.SeverityText, Body: le.Body,
			EventName: le.EventName, Error: le.Error, Truncated: le.Truncated, OriginalLength: le.OriginalLength,
			DroppedAttributes: le.DroppedAttributes}}
	return it
}

// heartbeat applies a producer's heartbeat (rows A4, D6, D14, W13): the
// source is seen, its skew noted, and a seq up to seqHighWater the collector
// never saw is labelled unknown.
func (cn *conn) heartbeat(p wire.HeartbeatParams) {
	s, c := cn.sess, cn.c
	now := c.now()
	c.seen(s, now, skewOf(p.SentAt, now))
	c.mu.Lock()
	in := c.ingresses[s.cred.managed]
	c.mu.Unlock()
	if in == nil {
		return
	}
	st := c.streamFor(streamKey{s.cred.managed, s.instance, core.ChannelDefault})
	st.mu.Lock()
	defer st.mu.Unlock()
	if st.known && p.SeqHighWater > st.frontier {
		gl := c.gapLogFor(s.cred.managed, core.ChannelDefault)
		gl.label(st, s.instance, span{st.frontier + 1, p.SeqHighWater}, gapUnknown, ringNext(in, core.ChannelDefault))
		st.see(p.SeqHighWater)
	}
}
