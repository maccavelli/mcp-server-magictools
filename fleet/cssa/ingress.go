package cssa

import (
	"context"
	"crypto/sha256"
	"sort"
	"sync"
	"sync/atomic"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/core"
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

	// mu guards the current instance and the keep state.
	mu       sync.Mutex
	current  string
	open     bool
	closedAt time.Time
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
	if e.ingresses[src.managed] == src {
		delete(e.ingresses, src.managed)
	}
}

func (e *Engine) newSource(managed string, now time.Time) *source {
	if e.gwBudget == nil {
		e.gwBudget = window.NewBudget(gatewayWindowBudget, nil)
	}
	gen := randomHex()
	size := e.ingressRingBytes
	if size == 0 {
		size = ingressRingBytes
	}
	half := size / 2
	return &source{managed: managed, generation: gen, cat: newCatalog(),
		rings:   [2]*ring.Ring{ring.New(gen, half), ring.New(gen, half)},
		windows: window.NewStore(window.NewBudget(ingressWindowBudget, e.gwBudget), e.sizes.MaxSeries),
		states:  state.New(e.sizes.MaxEntities, state.Collector), started: now, open: true, storeLock: make(chan struct{}, 1)}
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
	switch r.Kind {
	case KindMetric:
		// Row D28: the descriptor read and the series' record under the
		// store lock, which PutCatalog's prune also holds.
		src.storeLock <- struct{}{}
		err := observeMetric(src.cat, src.windows, &src.series, s.InstanceID, &r, in.e.storeHook)
		<-src.storeLock
		if err != nil {
			return err
		}
	case KindState:
		if err := putState(src.states, &r, in.e.clock.Now()); err != nil {
			return err
		}
	}
	body, err := r.Encode()
	if err != nil {
		return invalid("encode: %v", err)
	}
	if _, ok := src.rings[ch].Append(ring.Header{InstanceID: s.InstanceID, Seq: s.Seq, HasSeq: true, Kind: kindCode(r.Kind),
		Severity: sev, ErrorClass: errClass, Observed: s.Observed.UnixNano()}, body); !ok {
		return fail(op, ErrTooLarge, "a %s record larger than its ring partition (row R14)", r.Kind)
	}
	src.mu.Lock()
	src.current = s.InstanceID
	src.mu.Unlock()
	for _, sk := range in.e.sinks {
		sk.enqueue(r, errClass)
	}
	return nil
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
