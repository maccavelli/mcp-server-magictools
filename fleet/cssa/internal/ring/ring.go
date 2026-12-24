// Package ring is CSSA's bounded record ring: one per source and channel
// (0046 MADR section 9). It holds encoded records with their header fields
// and no cssa type (row X5).
//
// Each record carries a format version, its ring position, its instance and
// sequence identity, the kind, the generation and a CRC32C. Positions are
// assigned by the ring's single writer at append, strictly increasing, and
// never reset. Readers use logical positions, never byte offsets, so a read
// always starts at a complete record (row R1). An error partition of 10 % of
// the ring's bytes holds only error-class records, so an INFO storm cannot
// evict them (row R3).
package ring

import (
	"encoding/binary"
	"errors"
	"hash/crc32"
	"sort"
	"sync"
	"unsafe"
)

// Format is the record format this package writes and reads.
const Format uint8 = 1

// ErrorShare is the error partition's share of a ring's bytes, in percent.
const ErrorShare = 10

// overhead is the bytes charged per record beyond its body and instance ID.
const overhead = 64

var (
	// ErrExpired is a cursor whose records were overwritten (3011).
	ErrExpired = errors.New("ring: cursor expired")
	// ErrCorrupt is a record that failed its checksum (3013).
	ErrCorrupt = errors.New("ring: corrupt record")
	// ErrUnsupported is a record of a newer format (3014).
	ErrUnsupported = errors.New("ring: unsupported record format")
	// ErrBadCursor is a position the writer has not reached.
	ErrBadCursor = errors.New("ring: cursor beyond the writer")
)

// ResumeError is ErrCorrupt or ErrUnsupported with the position a read
// resumes at, just after the record.
type ResumeError struct {
	Err    error
	Resume uint64
}

func (e *ResumeError) Error() string { return e.Err.Error() }
func (e *ResumeError) Unwrap() error { return e.Err }

// Header is a ring record's header. Position, Generation, Format and
// Boundary are set by Append.
type Header struct {
	Format          uint8
	Position        uint64
	Generation      string
	InstanceID      string
	Seq             uint64
	HasSeq          bool
	ChildGeneration uint64
	Kind            uint8
	Severity        int
	ErrorClass      bool
	// Observed is the receive time, Unix nanoseconds.
	Observed int64
	// Boundary marks the first record of a new instance in this ring.
	Boundary bool
	// Skewed marks a record of a batch whose sentAt was more than 5 s from
	// its receive time: every read returns it as skewed (0046 row D7).
	Skewed bool
}

// Cost is the bytes a record of bodyLen bytes from instanceID is charged:
// its body, its instance ID and the per-record overhead. A kept copy outside
// the ring is charged the same (0046 row S35).
func Cost(bodyLen int, instanceID string) int { return overhead + bodyLen + len(instanceID) }

// Record is a header and its encoded body.
type Record struct {
	Header
	Body []byte
}

// Gap is a range of one instance's sequence numbers that a read will never
// see, in (instanceId, seq) terms.
type Gap struct {
	InstanceID string
	From, To   uint64
	Reason     string
}

// Page is one read's result.
type Page struct {
	Records []Record
	Next    uint64
	Gaps    []Gap
}

// MaxRuns is the most eviction runs one partition keeps (0046 row D25).
const MaxRuns = 4096

// RunCost is the bytes one eviction run is charged in Stats.RunBytes: its
// in-memory size (0046 row D27).
const RunCost = int(unsafe.Sizeof(evicted{}))

// Stats are the ring's counters. RunBytes is the run lists' charge, RunCost
// a run held; it counts toward a gateway's total only, never a partition's
// capacity (row D27). RunsDropped counts the runs dropped at MaxRuns (row
// D25).
type Stats struct {
	Records, MainBytes, ErrorBytes int
	RunBytes                       int
	Evicted, EvictedNoSeq          int64
	Corrupt, Refused               int64
	RunsDropped                    int64
}

type entry struct {
	hdr  Header
	body []byte
	crc  uint32
	cost int
}

var castagnoli = crc32.MakeTable(crc32.Castagnoli)

// twosComplement is v's 64-bit two's complement, the bits uint64(v) has.
func twosComplement(v int64) uint64 {
	if v < 0 {
		return ^twosComplement(-(v + 1))
	}
	return uint64(v)
}

func (e *entry) checksum() uint32 {
	var b [8 * 6]byte
	binary.LittleEndian.PutUint64(b[0:], uint64(e.hdr.Format))
	binary.LittleEndian.PutUint64(b[8:], e.hdr.Position)
	binary.LittleEndian.PutUint64(b[16:], e.hdr.Seq)
	binary.LittleEndian.PutUint64(b[24:], e.hdr.ChildGeneration)
	binary.LittleEndian.PutUint64(b[32:], uint64(e.hdr.Kind))
	binary.LittleEndian.PutUint64(b[40:], twosComplement(int64(e.hdr.Severity)))
	c := crc32.Update(0, castagnoli, b[:])
	binary.LittleEndian.PutUint64(b[0:], twosComplement(e.hdr.Observed))
	c = crc32.Update(c, castagnoli, b[:8])
	c = crc32.Update(c, castagnoli, []byte(e.hdr.InstanceID))
	c = crc32.Update(c, castagnoli, []byte(e.hdr.Generation))
	return crc32.Update(c, castagnoli, e.body)
}

// evicted is a run of evicted records of one partition that are contiguous
// in both position and sequence, so a position maps to its seq exactly.
type evicted struct {
	instance       string
	posFrom, posTo uint64
	seqFrom        uint64
}

type partition struct {
	cap, bytes int
	entries    []*entry
	evictions  []evicted
}

// Ring is safe for concurrent use.
type Ring struct {
	mu         sync.Mutex
	generation string
	next       uint64
	lastInst   string
	hasEvicted bool
	maxEvicted uint64
	main, errp partition
	// runs is the runs both partitions hold, charged in Stats.RunBytes.
	runs  int
	stats Stats
}

// New returns a ring of capBytes for the given receiver generation.
func New(generation string, capBytes int) *Ring {
	errCap := capBytes * ErrorShare / 100
	return &Ring{
		generation: generation,
		main:       partition{cap: capBytes - errCap},
		errp:       partition{cap: errCap},
	}
}

// Next is the position the next append takes.
func (r *Ring) Next() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.next
}

// Oldest is the oldest retained position, or Next when the ring is empty.
func (r *Ring) Oldest() uint64 {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.oldestLocked()
}

func (r *Ring) oldestLocked() uint64 {
	o := r.next
	if len(r.main.entries) > 0 && r.main.entries[0].hdr.Position < o {
		o = r.main.entries[0].hdr.Position
	}
	if len(r.errp.entries) > 0 && r.errp.entries[0].hdr.Position < o {
		o = r.errp.entries[0].hdr.Position
	}
	return o
}

// Stats returns the ring's counters.
func (r *Ring) Stats() Stats {
	r.mu.Lock()
	defer r.mu.Unlock()
	s := r.stats
	s.Records = len(r.main.entries) + len(r.errp.entries)
	s.MainBytes, s.ErrorBytes = r.main.bytes, r.errp.bytes
	s.RunBytes = r.runs * RunCost
	return s
}

// chargedLocked is what the ring counts toward a gateway's total: its
// records and its run lists (row D27).
func (r *Ring) chargedLocked() int { return r.main.bytes + r.errp.bytes + r.runs*RunCost }

// Trim evicts the main partition's oldest records until at least n bytes are
// freed, net of the run bytes the evictions add, or the partition is empty,
// and returns the net bytes freed (0046 rows D13, D27). Each eviction is
// recorded as Append's is, under MaxRuns (row D25); the error partition is
// not trimmed, except as D25's cap evicts it. n of 0 or less frees nothing.
// The ring's capacity does not change.
func (r *Ring) Trim(n int) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	if n <= 0 {
		return 0
	}
	before := r.chargedLocked()
	for len(r.main.entries) > 0 && before-r.chargedLocked() < n {
		r.evictOldest(&r.main)
	}
	return before - r.chargedLocked()
}

// Fits reports whether a record of bodyLen bytes from instanceID fits the
// partition errorClass names; one that does not is counted as refused, as
// Append counts one. A partition's capacity never changes, so a writer that
// asks first, under its own lock, is never refused by Append for that record
// with a body no longer than bodyLen (row R14).
func (r *Ring) Fits(errorClass bool, instanceID string, bodyLen int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := &r.main
	if errorClass {
		p = &r.errp
	}
	if overhead+bodyLen+len(instanceID) > p.cap {
		r.stats.Refused++
		return false
	}
	return true
}

// Append stores one record and returns its position. A record larger than
// its partition is refused, counted, and takes no position.
func (r *Ring) Append(h Header, body []byte) (uint64, bool) {
	hdr, ok := r.AppendHeader(h, body)
	return hdr.Position, ok
}

// AppendHeader is Append returning the header as stored: its position,
// generation, format and boundary set (row S35 keeps a copy of it).
func (r *Ring) AppendHeader(h Header, body []byte) (Header, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := &r.main
	if h.ErrorClass {
		p = &r.errp
	}
	e := &entry{hdr: h, body: body, cost: Cost(len(body), h.InstanceID)}
	if e.cost > p.cap {
		r.stats.Refused++
		return Header{}, false
	}
	for p.bytes+e.cost > p.cap {
		r.evictOldest(p)
	}
	e.hdr.Format = Format
	e.hdr.Position = r.next
	e.hdr.Generation = r.generation
	e.hdr.Boundary = h.InstanceID != "" && r.lastInst != "" && h.InstanceID != r.lastInst
	if h.InstanceID != "" {
		r.lastInst = h.InstanceID
	}
	e.crc = e.checksum()
	r.next++
	p.entries = append(p.entries, e)
	p.bytes += e.cost
	return e.hdr, true
}

func (r *Ring) evictOldest(p *partition) {
	e := p.entries[0]
	p.entries[0] = nil
	p.entries = p.entries[1:]
	p.bytes -= e.cost
	r.recordEviction(p, e)
}

// recordEviction counts an evicted record and records it in its
// partition's run list.
func (r *Ring) recordEviction(p *partition, e *entry) {
	r.stats.Evicted++
	r.hasEvicted, r.maxEvicted = true, max(r.maxEvicted, e.hdr.Position)
	if !e.hdr.HasSeq {
		r.stats.EvictedNoSeq++
		return
	}
	if n := len(p.evictions); n > 0 {
		last := &p.evictions[n-1]
		if last.instance == e.hdr.InstanceID && e.hdr.Position == last.posTo+1 &&
			e.hdr.Seq == last.seqFrom+(last.posTo-last.posFrom)+1 {
			last.posTo = e.hdr.Position
			return
		}
	}
	p.evictions = append(p.evictions, evicted{instance: e.hdr.InstanceID, posFrom: e.hdr.Position, posTo: e.hdr.Position, seqFrom: e.hdr.Seq})
	r.runs++
	if len(p.evictions) > MaxRuns {
		r.dropRun(p)
	}
	r.prune()
}

// dropRun drops p's oldest run at MaxRuns and evicts every record of either
// partition at or below its last position, each recorded as a run of its own
// partition (0046 row D25, record pass 31). The oldest retained position then
// lies above the dropped run, so prune drops every run at or below it and
// R1's rule holds unchanged: a cursor in the dropped range is expired, and no
// read crosses it without a run.
func (r *Ring) dropRun(p *partition) {
	d := p.evictions[0]
	p.evictions = p.evictions[1:]
	r.runs--
	r.stats.RunsDropped++
	for _, q := range []*partition{&r.main, &r.errp} {
		for len(q.entries) > 0 && q.entries[0].hdr.Position <= d.posTo {
			r.evictOldest(q)
		}
	}
}

// prune drops eviction runs entirely below the oldest retained position: no
// cursor that is not expired can reach them.
func (r *Ring) prune() {
	o := r.oldestLocked()
	for _, p := range []*partition{&r.main, &r.errp} {
		i := 0
		for i < len(p.evictions) && p.evictions[i].posTo < o {
			i++
		}
		p.evictions = p.evictions[i:]
		r.runs -= i
	}
}

func (p *partition) search(pos uint64) int {
	return sort.Search(len(p.entries), func(i int) bool { return p.entries[i].hdr.Position >= pos })
}

func (r *Ring) find(pos uint64) *entry {
	for _, p := range []*partition{&r.main, &r.errp} {
		if i := p.search(pos); i < len(p.entries) && p.entries[i].hdr.Position == pos {
			return p.entries[i]
		}
	}
	return nil
}

// Read returns up to limit records at or after from (or from the oldest
// retained record when haveFrom is false) that keep accepts. A record keep
// refuses advances Next. A cursor before the oldest retained record, with a
// record at or after it evicted, is ErrExpired. A corrupt or newer-format
// record ends the page before it; met first, it is the error, resuming
// after it.
func (r *Ring) Read(from uint64, haveFrom bool, limit int, keep func(*Header) bool) (Page, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !haveFrom {
		from = r.oldestLocked()
	}
	if from > r.next {
		return Page{}, ErrBadCursor
	}
	if haveFrom && from < r.oldestLocked() && r.hasEvicted && from <= r.maxEvicted {
		return Page{}, ErrExpired
	}
	mi, ei := r.main.search(from), r.errp.search(from)
	page := Page{Next: from}
	for len(page.Records) < limit {
		var e *entry
		switch {
		case mi < len(r.main.entries) && (ei >= len(r.errp.entries) || r.main.entries[mi].hdr.Position < r.errp.entries[ei].hdr.Position):
			e = r.main.entries[mi]
			mi++
		case ei < len(r.errp.entries):
			e = r.errp.entries[ei]
			ei++
		}
		if e == nil {
			page.Next = r.next
			break
		}
		var bad error
		switch {
		case e.hdr.Format > Format:
			bad = ErrUnsupported
		case e.crc != e.checksum():
			bad = ErrCorrupt
		}
		if bad != nil {
			if len(page.Records) > 0 {
				page.Next = e.hdr.Position
				break
			}
			if errors.Is(bad, ErrCorrupt) {
				r.stats.Corrupt++ // counted once, where it is skipped
			}
			return Page{}, &ResumeError{Err: bad, Resume: e.hdr.Position + 1}
		}
		page.Next = e.hdr.Position + 1
		if keep != nil && !keep(&e.hdr) {
			continue
		}
		page.Records = append(page.Records, Record{Header: e.hdr, Body: e.body})
	}
	if page.Next > from {
		page.Gaps = r.gaps(from, page.Next-1)
	}
	return page, nil
}

// gaps maps the eviction runs inside [from, to] to (instanceId, seq) ranges,
// merging contiguous runs of one instance, one gap per instance run.
func (r *Ring) gaps(from, to uint64) []Gap {
	var runs []evicted
	for _, p := range []*partition{&r.main, &r.errp} {
		for _, ev := range p.evictions {
			lo, hi := max(ev.posFrom, from), min(ev.posTo, to)
			if lo > hi {
				continue
			}
			runs = append(runs, evicted{instance: ev.instance, posFrom: lo, posTo: hi, seqFrom: ev.seqFrom + (lo - ev.posFrom)})
		}
	}
	sort.Slice(runs, func(i, j int) bool { return runs[i].posFrom < runs[j].posFrom })
	var out []Gap
	for _, ev := range runs {
		seqTo := ev.seqFrom + (ev.posTo - ev.posFrom)
		if n := len(out); n > 0 && out[n-1].InstanceID == ev.instance && out[n-1].To+1 == ev.seqFrom {
			out[n-1].To = seqTo
			continue
		}
		out = append(out, Gap{InstanceID: ev.instance, From: ev.seqFrom, To: seqTo, Reason: "evicted"})
	}
	return out
}
