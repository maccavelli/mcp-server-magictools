package cssa

import (
	"context"
	"crypto/sha256"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/latest"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/ring"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/state"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/window"
)

// Ingress sizes (section 9): a gateway ring of 8 MiB per source, split
// evenly between its two channel rings; a window budget of 16 MiB per source
// and 256 MiB in total.
const (
	ingressRingBytes     = 8 << 20
	ingressWindowBudget  = 16 << 20
	gatewayWindowBudget  = 256 << 20
	maxManagedServerName = 128
	// KeepStores is how long a closed ingress's stores are kept (row D26,
	// D12's hour).
	KeepStores = time.Hour
	// InstanceExpiry is how long an exited instance's series are kept after
	// its last record (row D12).
	InstanceExpiry = time.Hour
	// sweepEvery bounds D12's sweep to once per 10 s of the engine's clock
	// per source.
	sweepEvery = 10 * time.Second
)

// source is one managed server's stores at the gateway: its catalog, beside
// the fleet templates (row S12), its two rings, its windows and its state.
// It outlives the Ingress that opened it by KeepStores (row D26).
type source struct {
	managed    string
	generation string
	cat        *catalog
	rings      [2]*ring.Ring
	windows    *window.Store
	states     *state.Store
	series     sync.Map
	attached   sync.Map
	started    time.Time
	// storeLock is the source's store lock (row D28): a Store of a metric
	// record holds it from its descriptor read until its series is recorded,
	// and PutCatalog from its scan of the held hashes through its prune, so
	// a store under way keeps the descriptor it read. A one-slot channel, not
	// a sync.Mutex, so a waiter is durably blocked under testing/synctest.
	storeLock chan struct{}
	// latest is the source's latest records (row S35), charged to the
	// gateway's total.
	latest *latest.Table
	// lastRecv is each series' last stored record's receive time, under
	// storeLock: D12's sweep reads it.
	lastRecv map[string]time.Time

	// mu guards the current instance, the keep state, the last sweep and
	// sweeps, the sweeps run past the 10 s limit (a count its test reads,
	// row D12).
	mu       sync.Mutex
	current  string
	open     bool
	closedAt time.Time
	swept    time.Time
	sweeps   int
}

// Ingress is the collector's path into one managed server's stores (row
// S31): its catalog puts, and each exported or appended record, checked by
// the code Emit uses and stored with the collector's stamp. Open one with
// Engine.OpenIngress. Safe for concurrent use.
type Ingress struct {
	e   *Engine
	src *source
	// mu guards closed.
	mu     sync.Mutex
	closed bool
}

// Checked is a record that passed an Ingress's Check, redacted: opaque. It
// belongs to the Ingress that made it, and stores once, whichever copy is
// given to Store (row S33).
type Checked struct {
	in   *Ingress
	rec  Record
	hash [32]byte
	used *atomic.Bool
}

// Hash is D15's content hash: the record after ingress redaction, before the
// collector stamps it.
func (c Checked) Hash() [32]byte { return c.hash }

// Stamp is the collector's stored members of A.2 for one record (row S31).
type Stamp struct {
	// Channel is "default" or "logs".
	Channel    string
	InstanceID string
	Seq        uint64
	Observed   time.Time
	Skewed     bool
}

// OpenIngress opens the ingress of one managed server (rows S31, D26). It is
// gated as AttachExporter is: a Key that did not come from core.Mint, an
// empty managed, "*" (S11's wildcard) or a name over 128 bytes (A.3) opens
// nothing and returns ErrInvalid; a second open while the first is open is
// ErrConflict; once Shutdown has begun, ErrClosed. An open within KeepStores
// of the last Close reattaches that source's stores, the same rings and ring
// generation; after it, the stores are new.
func (e *Engine) OpenIngress(k core.Key, managed string) (*Ingress, error) {
	const op = "open ingress"
	if !k.Valid() || managed == "" || managed == "*" || len(managed) > maxManagedServerName {
		return nil, fail(op, ErrInvalid, "")
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.lc == lcShutdown {
		return nil, fail(op, ErrClosed, "")
	}
	now := e.clock.Now()
	// Sources closed KeepStores ago or more are released first, this one
	// included, so an open after the hour makes new stores (row D26).
	for _, s := range e.ingresses {
		if !s.kept(now) {
			e.releaseLocked(s)
		}
	}
	src := e.ingresses[managed]
	if src != nil {
		src.mu.Lock()
		open := src.open
		src.open = true
		src.mu.Unlock()
		if open {
			return nil, fail(op, ErrConflict, "an ingress of %q is open", managed)
		}
		e.sweep(src) // row D12: at OpenIngress
	} else {
		src = e.newSource(managed, now)
		e.ingresses[managed] = src
	}
	return &Ingress{e: e, src: src}, nil
}

// releaseLocked releases a source whose KeepStores has passed (row D26): its
// windows give their bytes back to the gateway's budget, and its entry
// leaves e.ingresses. e.mu is held.
func (e *Engine) releaseLocked(src *source) {
	src.series.Range(func(k, _ any) bool {
		if key, ok := k.(string); ok {
			src.windows.Drop(key)
		}
		src.series.Delete(k)
		return true
	})
	// Row S35: the kept records' charge goes back to the gateway's total.
	src.latest.Clear()
	if e.ingresses[src.managed] == src {
		delete(e.ingresses, src.managed)
	}
}

func (e *Engine) newSource(managed string, now time.Time) *source {
	if e.gwBudget == nil {
		e.gwBudget = window.NewBudget(gatewayWindowBudget, nil)
	}
	if e.gwLatest == nil {
		e.gwLatest = latest.NewBudget(orDefault(e.latestGatewayBytes, latest.GatewayBytes), nil)
	}
	gen := randomHex()
	size := e.ingressRingBytes
	if size == 0 {
		size = ingressRingBytes
	}
	half := size / 2
	src := &source{managed: managed, generation: gen, cat: newCatalog(),
		rings:   [2]*ring.Ring{ring.New(gen, half), ring.New(gen, half)},
		windows: window.NewStore(window.NewBudget(ingressWindowBudget, e.gwBudget), e.sizes.MaxSeries),
		states:  state.New(e.sizes.MaxEntities, state.Collector), started: now, open: true, storeLock: make(chan struct{}, 1),
		latest:   latest.New(latest.NewBudget(orDefault(e.latestSourceBytes, latest.SourceBytes), e.gwLatest)),
		lastRecv: map[string]time.Time{}}
	// Row S35: an entity evicted at the cap (row P8) takes its record with it.
	src.states.OnEvict(func(schemaID, entity string) { src.latest.Drop(latest.Entity(schemaID, entity)) })
	return src
}

// orDefault is n, or def when n is 0 (a test seam unset).
func orDefault(n, def int64) int64 {
	if n == 0 {
		return def
	}
	return n
}

// sweep is row D12's expiry, on the engine's clock, at most once per
// sweepEvery a source: each series of an instance that is not the source's
// current one, whose last record was received InstanceExpiry ago or more,
// leaves with its window (its bytes back to the budget) and its latest
// record (row S35); then each kept descriptor no held series names is
// dropped (row D26), all under the store lock (row D28). A current
// instance's series are never swept.
func (e *Engine) sweep(src *source) {
	now := e.clock.Now()
	src.mu.Lock()
	if !src.swept.IsZero() && now.Sub(src.swept) < sweepEvery {
		src.mu.Unlock()
		return
	}
	src.swept = now
	src.sweeps++
	cur := src.current
	src.mu.Unlock()
	src.storeLock <- struct{}{}
	defer func() { <-src.storeLock }()
	dropped := false
	held := map[string]bool{}
	src.series.Range(func(k, v any) bool {
		key, isKey := k.(string)
		si, ok := v.(core.SeriesInfo)
		if !isKey || !ok {
			return true
		}
		last, seen := src.lastRecv[key]
		if si.InstanceID == cur || !seen || now.Sub(last) < InstanceExpiry {
			held[si.DescriptorHash] = true
			return true
		}
		src.windows.Drop(key)
		src.series.Delete(k)
		src.latest.Drop(latest.Series(key))
		delete(src.lastRecv, key)
		dropped = true
		return true
	})
	if dropped {
		src.cat.pruneKept(held)
	}
}

// usable gates PutCatalog, Check and Store: a zero or closed Ingress is
// ErrInvalid; from Shutdown's step 2, as for Emit, ErrClosed (row S31).
func (in *Ingress) usable(op string) error {
	if in == nil || in.e == nil {
		return fail(op, ErrInvalid, "")
	}
	in.mu.Lock()
	closed := in.closed
	in.mu.Unlock()
	if closed {
		return fail(op, ErrInvalid, "the ingress is closed")
	}
	if in.e.callersClosed.Load() {
		return fail(op, ErrClosed, "")
	}
	return nil
}

// PutCatalog runs Register's steps against this source's catalog, with the
// putting producer instance (rows S31, D26): a changed descriptor hash from
// the instance that registered it is 3004, and from another instance it
// replaces the descriptor for this source, which keeps the replaced one
// under its hash while series stored under that hash are held. Each put then
// drops the kept descriptors no held series names (record pass 33), under
// the store lock, so a store under way keeps the descriptor it read (row
// D28).
func (in *Ingress) PutCatalog(_ context.Context, instanceID string, c Catalog) error {
	if err := in.usable(opCatalogPut); err != nil {
		return err
	}
	if err := in.e.registerInto(in.src.cat, instanceID, c); err != nil {
		return err
	}
	in.src.storeLock <- struct{}{}
	defer func() { <-in.src.storeLock }()
	held := map[string]bool{}
	in.src.series.Range(func(_, v any) bool {
		if si, ok := v.(core.SeriesInfo); ok {
			held[si.DescriptorHash] = true
		}
		return true
	})
	in.src.cat.pruneKept(held)
	return nil
}

// Check runs Emit's validation against this source's catalog, its payloads
// against the pattern-free documents (row S22), then the same redaction
// (L2), and returns the record checked (row S31).
func (in *Ingress) Check(r Record) (Checked, error) {
	if err := in.usable("check"); err != nil {
		return Checked{}, err
	}
	pr, err := in.e.prepare(in.src.cat, r, true)
	if err != nil {
		return Checked{}, err
	}
	body, err := pr.Encode()
	if err != nil {
		return Checked{}, invalid("encode: %v", err)
	}
	return Checked{in: in, rec: pr, hash: sha256.Sum256(body), used: new(atomic.Bool)}, nil
}

// Store is ingest's tail into this source's stores (row S31): series, state
// under the collector's rules (S21), the source's ring and the engine's
// sinks, with the collector's stamp. A Checked of another Ingress, or one
// stored before, is ErrInvalid and stores nothing (row S33). A record its
// ring partition cannot hold is 3008 (R14).
func (in *Ingress) Store(c Checked, s Stamp) error {
	const op = "store"
	if in == nil || in.e == nil || c.in != in || c.used == nil {
		return fail(op, ErrInvalid, "a Checked of another ingress, or none")
	}
	// The use mark is taken before any other check, so a Checked given to
	// Store once is refused the next time, whatever the first call returned
	// (row S33).
	if !c.used.CompareAndSwap(false, true) {
		return fail(op, ErrInvalid, "the Checked was given to Store before")
	}
	if err := in.usable(op); err != nil {
		return err
	}
	ch := 0
	switch s.Channel {
	case core.ChannelDefault:
	case core.ChannelLogs:
		ch = 1
	default:
		return fail(op, ErrInvalid, "channel %q", s.Channel)
	}
	src := in.src
	r := c.rec
	r.Seq = s.Seq
	_, sev, errClass := channelOf(&r)
	if !src.rings[ch].Fits(errClass, s.InstanceID, encodedLen(&r)) {
		return fail(op, ErrTooLarge, "a %s record larger than its ring partition (row R14)", r.Kind)
	}
	body, err := r.Encode()
	if err != nil {
		return invalid("encode: %v", err)
	}
	in.e.sweep(src) // row D12: at Store
	// Row D7: a skewed batch's metric sample is placed at its receive time,
	// its time kept as sent.
	place := r.Time
	if s.Skewed {
		place = s.Observed
	}
	hdr := ring.Header{InstanceID: s.InstanceID, Seq: s.Seq, HasSeq: true, Kind: kindCode(r.Kind),
		Severity: sev, ErrorClass: errClass, Observed: s.Observed.UnixNano(), Skewed: s.Skewed}
	if r.Kind == KindMetric || r.Kind == KindState {
		// Rows D28 and S35: the descriptor read, the series' or entity's
		// store, the append and the latest record under the store lock,
		// which PutCatalog's prune and D12's sweep also hold.
		src.storeLock <- struct{}{}
		err = in.storeLocked(ch, &r, s, hdr, body, place)
		<-src.storeLock
	} else {
		_, err = in.appendLocked(ch, r.Kind, hdr, body)
	}
	if err != nil {
		return err
	}
	src.mu.Lock()
	src.current = s.InstanceID
	src.mu.Unlock()
	for _, sk := range in.e.sinks {
		sk.enqueue(r, errClass)
	}
	return nil
}

// storeLocked is a metric or state record's step, append and latest record
// at an ingress (rows S31, S35, D7, D8, D12), under the store lock.
func (in *Ingress) storeLocked(ch int, r *Record, s Stamp, hdr ring.Header, body []byte, place time.Time) error {
	src, e := in.src, in.e
	st := &stores{cat: src.cat, windows: src.windows, series: &src.series, states: src.states, latest: src.latest}
	sp, err := storeStep(st, r, s.InstanceID, ring.Cost(len(body), s.InstanceID), place, e.clock.Now(), e.storeHook)
	if err != nil {
		return err
	}
	if sp.late {
		e.late.Add(1) // row D8: the gateway's engine counts it
	}
	stored, err := in.appendLocked(ch, r.Kind, hdr, body)
	if err != nil {
		if sp.fresh {
			src.latest.Cancel(sp.key)
		}
		return err
	}
	if sp.series != "" {
		src.lastRecv[sp.series] = s.Observed // row D12's last record
	}
	sp.keep(src.latest, ring.Record{Header: stored, Body: body})
	return nil
}

// appendLocked appends one record to the source's ring of channel ch.
func (in *Ingress) appendLocked(ch int, kind Kind, hdr ring.Header, body []byte) (ring.Header, error) {
	stored, ok := in.src.rings[ch].AppendHeader(hdr, body)
	if !ok {
		return ring.Header{}, fail("store", ErrTooLarge, "a %s record larger than its ring partition (row R14)", kind)
	}
	return stored, nil
}

// Close closes the Ingress. Its source's stores are kept KeepStores, read by
// the gateway, and an OpenIngress of the same managed server within it
// reattaches them (row D26). A second Close, or a zero Ingress, is
// ErrInvalid.
func (in *Ingress) Close() error {
	if in == nil || in.e == nil {
		return fail("close ingress", ErrInvalid, "")
	}
	in.mu.Lock()
	defer in.mu.Unlock()
	if in.closed {
		return fail("close ingress", ErrInvalid, "the ingress is closed")
	}
	in.closed = true
	in.src.mu.Lock()
	in.src.open = false
	in.src.closedAt = in.e.clock.Now()
	in.src.mu.Unlock()
	return nil
}

// kept reports whether the source's stores are kept at now: open, or closed
// less than KeepStores ago (row D26).
func (s *source) kept(now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.open || now.Sub(s.closedAt) < KeepStores
}

// Stores returns this source's stores to the fleet/cssa packages, gated as
// Engine.Stores is (row S32): a Key that did not come from core.Mint, a zero
// Ingress, or one whose stores were released (row D26) gets nil.
func (in *Ingress) Stores(k core.Key) *core.Stores {
	if !k.Valid() || in == nil || in.e == nil {
		return nil
	}
	e, src := in.e, in.src
	if !src.kept(e.clock.Now()) {
		e.mu.Lock()
		e.releaseLocked(src)
		e.mu.Unlock()
		return nil
	}
	e.sweep(src) // row D12: at a reader's take of the stores
	src.mu.Lock()
	cur := src.current
	src.mu.Unlock()
	base := e.Stores(k)
	return &core.Stores{
		Generation:  src.generation,
		ServiceName: src.managed,
		InstanceID:  cur,
		Rings:       map[string]*ring.Ring{core.ChannelDefault: src.rings[0], core.ChannelLogs: src.rings[1]},
		Windows:     src.windows,
		State:       src.states,
		Latest:      src.latest,
		Now:         e.clock.Now,
		Clock:       e.clock,
		Started:     src.started,
		Series: func() []core.SeriesInfo {
			var out []core.SeriesInfo
			src.series.Range(func(_, v any) bool {
				if si, ok := v.(core.SeriesInfo); ok {
					out = append(out, si)
				}
				return true
			})
			sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
			return out
		},
		Attached:     &src.attached,
		Floor:        e.floor,
		Source:       src.managed,
		Descriptor:   src.cat.descriptorAny,
		DescriptorAt: src.cat.descriptorAt,
		Manifests:    src.cat.manifestList,
		LockReady:    base.LockReady,
		LockErr:      base.LockErr,
	}
}
