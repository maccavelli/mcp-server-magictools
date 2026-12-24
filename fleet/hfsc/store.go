package hfsc

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"iter"
	"log/slog"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/sync/singleflight"
)

// hooks are the engine's seams to the operating system and its fault points.
// Production uses defaultHooks; tests replace single fields.
type hooks struct {
	diskFree     func(dir string) (free, total uint64, err error)
	ownUID       func() int
	tempDir      func() string
	write        func(p []byte) error    // before each staging write
	step         func(name string) error // at each commit step
	joined       func()                  // a waiter joined a single-flight transfer
	running      func()                  // Run marked the store running
	beforeRemove func(path string)       // just before an object file is removed
	lockPlaced   func()                  // a new instance's LOCK exists under its final name
	pubWrite     func()                  // Revoke or Extend is about to write a publication record
	afterUnindex func()                  // removeObject released the store lock after unindexing (row S15)
	placeLinked  func(dedup bool)        // place linked or met the object, before .parts (row S18)
	placeWait    func()                  // a committer is about to wait for its digest's place lock (row S18)
}

// defaultHooks also holds the janitor's os.TempDir, which row S14 compares
// recorded socket paths against.
func defaultHooks() *hooks {
	return &hooks{diskFree: diskFree, ownUID: os.Getuid, tempDir: os.TempDir}
}

// Store is a content-addressed, TTL-bounded object store with publications.
// Safe for concurrent use. Create one with New.
type Store struct {
	h           *hooks
	clock       func() time.Time
	log         *slog.Logger
	observer    func(Event)
	validator   Validator
	derivers    []Deriver
	deriving    atomic.Bool // a derivation is running (section 5, row G46)
	policies    map[MediaClass]Policy
	policyList  []Policy
	quota       Quota
	partSize    int64
	maxTTL      time.Duration
	dur         Durability
	root        string
	instID      string
	instDir     string
	ns          *os.Root
	r           *os.Root
	lock        *os.File
	sf          singleflight.Group
	events      chan Event
	evOnce      sync.Once
	dropped     atomic.Int64
	janitorLeft atomic.Int64
	done        chan struct{}

	mu        sync.Mutex
	closed    bool
	running   bool
	pubs      map[PublicationID]*pubRec
	objects   map[Digest]*objRec
	journal   map[OperationKey]*journalRec
	uploads   map[UploadID]*upload
	byOp      map[OperationKey]*upload
	leases    map[*object]struct{}
	leaseCh   chan struct{}
	committed int64
	pools     map[string]int64
	poolAud   map[string]map[string]int64
	staging   int64
	// spoolsLeft are dropped spool files a remove could not delete, by their
	// path relative to the instance, with the bytes each adds to staging
	// until a sweep removes it (row G29).
	spoolsLeft map[string]int64
	flights    map[string]*flight
	views      map[viewKey]Digest // the derivation cache, in memory (row G46)
	flightSeq  uint64
	renameMu   sync.Mutex

	placeMu sync.Mutex
	placing map[Digest]*placeLock // step 4's lock per digest (row S18)
}

type objRec struct {
	size          int64
	pool          string
	audience      string
	class         MediaClass
	refs          int
	committing    int
	leases        int
	parts         []string
	corrupt       bool
	removing      bool
	pendingRemove bool
	keepUntil     time.Time
	// probe is the object's validated media type and probe, kept in its .parts
	// record; a zero MediaType means untyped (row G52).
	probe Probe
}

type flight struct {
	ctx     context.Context
	cancel  context.CancelFunc
	key     string // the singleflight key: the source key and this flight's sequence number
	waiters int
}

// New validates opts, resolves and locks this instance's directory, recovers
// state, and returns a ready Store. It starts no goroutine.
func New(ctx context.Context, opts Options) (*Store, error) {
	return newStore(ctx, opts, nil, "")
}

func newStore(ctx context.Context, opts Options, h *hooks, instance string) (*Store, error) {
	if h == nil {
		h = defaultHooks()
	}
	s := &Store{h: h, clock: opts.Clock, log: opts.Logger, observer: opts.Observer, validator: opts.Validator,
		derivers: slices.Clone(opts.Derivers), dur: opts.Durability}
	if err := s.configure(opts); err != nil {
		return nil, err
	}
	if err := s.openRoot(); err != nil {
		return nil, err
	}
	if err := s.openInstance(instance); err != nil {
		discard(s.ns.Close())
		return nil, err
	}
	if err := s.recover(ctx); err != nil {
		s.release()
		return nil, err
	}
	if s.validator == nil {
		s.log.Warn("hfsc: no validator; declared media types are trusted")
	}
	s.reclaimDead()
	return s, nil
}

func (s *Store) configure(opts Options) error {
	if s.clock == nil {
		s.clock = time.Now
	}
	if s.log == nil {
		s.log = slog.New(slog.DiscardHandler)
	}
	policies, err := mergePolicies(opts.Policies)
	if err != nil {
		return err
	}
	s.policies = policies
	for _, c := range []MediaClass{ClassImage, ClassVideo, ClassAudio, ClassDocument, ClassText, ClassJSON, ClassBinary} {
		s.policyList = append(s.policyList, policies[c])
	}
	s.maxTTL = maxTTLOf(policies)
	s.quota = DefaultQuota()
	if opts.Quota != nil {
		s.quota = *opts.Quota
	}
	if err := checkQuota(s.quota); err != nil {
		return err
	}
	s.partSize = opts.PartSize
	if s.partSize == 0 {
		s.partSize = defaultPart
	}
	if s.partSize < minPart || s.partSize > maxPart || s.partSize&(s.partSize-1) != 0 {
		return fmt.Errorf("%w: part size %d", ErrInvalid, s.partSize)
	}
	s.root = opts.Root
	if s.root == "" {
		root, d, err := DefaultRoot(opts.Namespace)
		if err != nil {
			return err
		}
		s.root, s.dur = root, d
	}
	if s.dur == "" {
		s.dur = DurabilityProcess
	}
	abs, err := filepath.Abs(s.root)
	if err != nil {
		return err
	}
	s.root = abs
	s.done = make(chan struct{})
	s.events = make(chan Event, 64)
	s.leaseCh = make(chan struct{})
	s.pubs = map[PublicationID]*pubRec{}
	s.objects = map[Digest]*objRec{}
	s.journal = map[OperationKey]*journalRec{}
	s.uploads = map[UploadID]*upload{}
	s.byOp = map[OperationKey]*upload{}
	s.leases = map[*object]struct{}{}
	s.pools = map[string]int64{}
	s.poolAud = map[string]map[string]int64{}
	s.flights = map[string]*flight{}
	s.views = map[viewKey]Digest{}
	s.spoolsLeft = map[string]int64{}
	return nil
}

// openRoot creates the namespace root if needed, checks its ownership and
// permissions (row S1), and applies the layout version gate before writing
// anything else (row S11).
func (s *Store) openRoot() error {
	if _, err := os.Lstat(s.root); errors.Is(err, fs.ErrNotExist) {
		if err := os.MkdirAll(s.root, 0o700); err != nil {
			return err
		}
	}
	if err := checkRootDir(s.root, s.h.ownUID()); err != nil {
		return err
	}
	ns, err := os.OpenRoot(s.root)
	if err != nil {
		return err
	}
	s.ns = ns
	if err := checkVersion(ns); err != nil {
		discard(ns.Close())
		return err
	}
	return nil
}

func checkVersion(ns *os.Root) error {
	b, err := ns.ReadFile("VERSION")
	switch {
	case err == nil:
		if strings.TrimSpace(string(b)) != layoutVer {
			return errors.New("hfsc: unsupported layout version")
		}
		return nil
	case !errors.Is(err, fs.ErrNotExist):
		return err
	}
	d, err := ns.Open(".")
	if err != nil {
		return err
	}
	names, err := d.Readdirnames(1)
	discard(d.Close())
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if len(names) > 0 {
		return errors.New("hfsc: root is not empty and has no VERSION")
	}
	return writeFileAtomic(ns, "VERSION", []byte(layoutVer+"\n"))
}

func newID() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func isHexID(v string) bool {
	if len(v) != 32 {
		return false
	}
	for i := 0; i < len(v); i++ {
		c := v[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return false
		}
	}
	return true
}

// openInstance creates (or, for a reopen, opens) this Store's instance
// directory and takes its LOCK.
func (s *Store) openInstance(instance string) error {
	if err := s.ns.MkdirAll("instances", 0o700); err != nil {
		return err
	}
	id := instance
	if id == "" {
		for i := 0; ; i++ {
			id = newID()
			err := s.ns.Mkdir(filepath.Join("instances", id), 0o700)
			if err == nil {
				break
			}
			if !errors.Is(err, fs.ErrExist) || i == 2 {
				return err
			}
		}
	}
	r, err := s.ns.OpenRoot(filepath.Join("instances", id))
	if err != nil {
		return err
	}
	f, err := takeLock(r, instance == "")
	if err != nil {
		discard(r.Close())
		return err
	}
	if instance == "" && s.h.lockPlaced != nil {
		s.h.lockPlaced()
	}
	for _, sub := range []string{"staging", "objects/sha256", "pubs", "journal", "run"} {
		if err := r.MkdirAll(filepath.FromSlash(sub), 0o700); err != nil {
			discard(unlockFile(f))
			discard(f.Close())
			discard(r.Close())
			return err
		}
	}
	s.instID, s.instDir, s.r, s.lock = id, filepath.Join(s.root, "instances", id), r, f
	return nil
}

// takeLock returns the instance's LOCK, locked. A new instance's LOCK is
// created under a temporary name, locked, and only then renamed to LOCK, so
// the janitor never finds an unlocked LOCK in a starting instance (row S16);
// a reopened instance locks its existing LOCK.
func takeLock(r *os.Root, fresh bool) (*os.File, error) {
	if !fresh {
		f, err := r.OpenFile("LOCK", os.O_CREATE|os.O_RDWR, 0o600)
		if err != nil {
			return nil, err
		}
		if err := lockFile(f); err != nil {
			discard(f.Close())
			return nil, fmt.Errorf("hfsc: instance lock: %w", err)
		}
		return f, nil
	}
	tmp := "LOCK.new"
	nf, err := r.OpenFile(tmp, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockFile(nf); err != nil {
		discard(nf.Close())
		return nil, fmt.Errorf("hfsc: instance lock: %w", err)
	}
	if err := r.Rename(tmp, "LOCK"); err != nil {
		discard(unlockFile(nf))
		discard(nf.Close())
		return nil, fmt.Errorf("hfsc: instance lock: %w", err)
	}
	return nf, nil
}

func (s *Store) release() {
	discard(unlockFile(s.lock))
	discard(s.lock.Close())
	discard(s.r.Close())
	discard(s.ns.Close())
}

func (s *Store) hook(name string) error {
	if s.h.step != nil {
		return s.h.step(name)
	}
	return nil
}

// emit hands an event to the observer without ever blocking: when the
// delivery buffer is full the event is dropped and counted (row L4).
func (s *Store) emit(ev Event) {
	if s.observer == nil {
		return
	}
	s.evOnce.Do(func() { go s.deliver() })
	select {
	case s.events <- ev:
	default:
		s.dropped.Add(1)
	}
}

func (s *Store) deliver() {
	for {
		select {
		case ev := <-s.events:
			s.observer(ev)
		case <-s.done:
			return
		}
	}
}

func (s *Store) droppedEvents() int64 { return s.dropped.Load() }

// Run sweeps until ctx ends or Close is called. A second concurrent Run
// returns ErrRunning. Without Run, operations still sweep lazily.
func (s *Store) Run(ctx context.Context) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return ErrClosed
	}
	if s.running {
		s.mu.Unlock()
		return ErrRunning
	}
	s.running = true
	s.mu.Unlock()
	if s.h.running != nil {
		s.h.running()
	}
	defer func() {
		s.mu.Lock()
		s.running = false
		s.mu.Unlock()
	}()
	t := time.NewTicker(sweepEvery)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-s.done:
			return nil
		case <-t.C:
			s.sweep(runBatch)
			s.reclaimDead()
		}
	}
}

// Shutdown stops accepting work, aborts uncommitted uploads, waits for read
// leases until ctx is done, then releases the instance lock.
func (s *Store) Shutdown(ctx context.Context) error {
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	close(s.done)
	ups := make([]*upload, 0, len(s.uploads))
	for _, u := range s.uploads {
		ups = append(ups, u)
	}
	s.mu.Unlock()
	for _, u := range ups {
		u.mu.Lock()
		if u.state == StateReceiving {
			u.abortLocked(ErrClosed)
		}
		u.mu.Unlock()
	}
	var err error
	for err == nil {
		s.mu.Lock()
		n, ch := len(s.leases), s.leaseCh
		s.mu.Unlock()
		if n == 0 {
			break
		}
		select {
		case <-ch:
		case <-ctx.Done():
			err = ctx.Err()
		}
	}
	if err != nil {
		s.mu.Lock()
		held := make([]*object, 0, len(s.leases))
		for o := range s.leases {
			held = append(held, o)
		}
		s.mu.Unlock()
		for _, o := range held {
			o.forceClose()
		}
	}
	s.release()
	return err
}

// Close is Shutdown with an already-expired context. It implements io.Closer,
// is safe to call more than once, and returns nil after the first call.
func (s *Store) Close() error {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := s.Shutdown(ctx); err != nil && !errors.Is(err, context.Canceled) {
		return err
	}
	return nil
}

func (s *Store) closedErr(op string) error {
	return &Error{Op: op, Code: CodeStateConflict, Err: ErrClosed}
}

// RunDir returns the absolute path of this instance's run/ directory, created
// 0700 by New, where a broker puts broker.sock and endpoint and the janitor
// reads them (MADR section 3, row G18). It is the only path of the instance
// directory the engine exports.
func (s *Store) RunDir() string { return filepath.Join(s.instDir, "run") }

// Policies returns the policy set this Store enforces: DefaultPolicies()
// with Options.Policies laid over it, one entry per class, in the class order
// of DefaultPolicies(). The slice and each AllowTypes are copies (MADR section
// 3, row G23).
func (s *Store) Policies() []Policy {
	out := make([]Policy, 0, len(s.policyList))
	for _, p := range s.policyList {
		p.AllowTypes = slices.Clone(p.AllowTypes)
		out = append(out, p)
	}
	return out
}

// Usage returns a snapshot of the instance's consumption.
func (s *Store) Usage() Usage {
	s.mu.Lock()
	defer s.mu.Unlock()
	u := Usage{Committed: s.committed, Staging: s.staging, Pools: map[MediaClass]int64{}, Objects: len(s.objects),
		Publications: len(s.pubs), Uploads: len(s.uploads)}
	now := s.clock()
	for o := range s.leases {
		if now.Before(o.leaseEnd) {
			u.Leases++
		}
	}
	for _, o := range s.objects {
		u.Pools[o.class] += o.size
	}
	return u
}

func (s *Store) checkOpen(op string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closedErr(op)
	}
	return nil
}

// available returns the publication and its object when both may be read
// now; otherwise ErrUnavailable, uniformly (rows R1, S13, G82).
func (s *Store) availableLocked(id PublicationID, op string) (*pubRec, *objRec, error) {
	p, _, o, err := s.availableSourceLocked(id, op)
	return p, o, err
}

// availableSourceLocked is availableLocked that also returns the source
// readableLocked resolved for a derived publication (nil for one that is not
// derived), so Extend caps from it with no lookup of its own (row G81).
func (s *Store) availableSourceLocked(id PublicationID, op string) (*pubRec, *pubRec, *objRec, error) {
	p := s.pubs[id]
	src, ok := s.readableLocked(p, s.clock())
	if !ok {
		return nil, nil, nil, unavailable(op)
	}
	o := s.objects[p.Digest]
	if o == nil || o.corrupt || o.removing {
		return nil, nil, nil, unavailable(op)
	}
	return p, src, o, nil
}

// readableLocked reports, under s.mu, whether the publication p may be read
// at now: present, not revoked and not expired, and, when it is derived, its
// recorded source readable in turn, followed through a view of a view to its
// root (rows G82, G83). The source is the publication the record names, never
// another publication of the same digest. A derived record with no source
// (written at fleet/v0.3.0) fails closed, and so does a chain longer than the
// index, which only a cycle in records edited on disk can make. When p may be
// read, it also returns p's own recorded source, which is non-nil exactly when
// p is derived.
func (s *Store) readableLocked(p *pubRec, now time.Time) (*pubRec, bool) {
	var first *pubRec
	for i := range len(s.pubs) + 1 {
		if p == nil || p.Revoked || !now.Before(p.ExpiresAt) {
			return nil, false
		}
		if p.DerivedFrom == "" {
			return first, true
		}
		if p.Source == "" {
			return nil, false
		}
		next := s.pubs[p.Source]
		if i == 0 {
			first = next
		}
		p = next
	}
	return nil, false
}

// Stat returns the descriptor of a readable publication.
func (s *Store) Stat(ctx context.Context, id PublicationID) (Descriptor, error) {
	if err := ctx.Err(); err != nil {
		return Descriptor{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return Descriptor{}, s.closedErr("stat")
	}
	p, _, err := s.availableLocked(id, "stat")
	if err != nil {
		return Descriptor{}, err
	}
	return p.descriptor(), nil
}

// Publish adds a publication of an object already stored in this instance.
func (s *Store) Publish(ctx context.Context, d Digest, spec PublishSpec) (Publication, error) {
	if err := s.checkOpen("publish"); err != nil {
		return Publication{}, err
	}
	s.sweep(lazyBatch)
	if err := ctx.Err(); err != nil {
		return Publication{}, err
	}
	if len(spec.Audience) > maxAudience {
		return Publication{}, fmt.Errorf("%w: audience over %d bytes", ErrInvalid, maxAudience)
	}
	if spec.Name != "" {
		if err := checkName(spec.Name); err != nil {
			return Publication{}, err
		}
	}
	p, err := s.newPublication(d, spec.Name, spec.Audience, spec.TTL, spec.DerivedFrom, nil, nil)
	if err != nil {
		return Publication{}, err
	}
	return p.publication(), nil
}

// newPublication creates, persists and indexes one publication of a stored
// object. Its media type and probe are typed when given (a single-flight
// waiter's own, validated by its flight), else the object's (row G52); they
// are never copied from another publication. A derived publication's source
// is the latest publication of the derived digest (Publish with DerivedFrom
// set names no publication); Derive names its own with newPublicationFrom.
func (s *Store) newPublication(d Digest, name, audience string, ttl time.Duration, derived Digest, ann map[string]string, typed *Probe) (*pubRec, error) {
	return s.newPublicationFrom(d, name, audience, ttl, derived, "", ann, typed)
}

// newPublicationFrom is newPublication with the source publication named: a
// view takes the audience of from, the publication it was asked for, and
// expires no later than from (row G67).
func (s *Store) newPublicationFrom(d Digest, name, audience string, ttl time.Duration, derived Digest, from PublicationID, ann map[string]string, typed *Probe) (*pubRec, error) {
	s.mu.Lock()
	o := s.objects[d]
	if o == nil || o.corrupt || o.removing {
		s.mu.Unlock()
		return nil, unavailable("publish")
	}
	if len(s.pubs) >= s.quota.Publications {
		s.mu.Unlock()
		return nil, opErr("publish", CodeQuotaExceeded, ErrQuota)
	}
	now := s.clock()
	pol := s.policies[o.class]
	ttl = clampTTL(pol, ttl)
	p := &pubRec{ID: PublicationID(newID()), Digest: d, Size: o.size, Class: o.class, Audience: audience,
		CreatedAt: now, ExpiresAt: now.Add(ttl), MaxExpiry: now.Add(pol.MaxTTL), TTLSeconds: int64(ttl / time.Second),
		DerivedFrom: derived, Annotations: ann, Pool: o.pool}
	if src := s.sourceOf(derived, from); derived != "" {
		if src == nil {
			s.mu.Unlock()
			return nil, unavailable("publish")
		}
		p.Audience = src.Audience
		p.Source = src.ID
		p.ExpiresAt = minTime(p.ExpiresAt, src.ExpiresAt)
		p.MaxExpiry = minTime(p.MaxExpiry, src.MaxExpiry)
	}
	pr := o.probe
	if typed != nil {
		pr = *typed
	}
	p.MediaType, p.Probe = pr.MediaType, pr
	if base := s.anyPubOf(d); base != nil && name == "" {
		name = base.Name
	}
	if name == "" {
		name = NameFromOrigin("", o.class, p.MediaType)
	}
	p.Name = name
	o.refs++
	s.mu.Unlock()
	if err := writeJSON(s.r, pubRel(p.ID), p); err != nil {
		s.mu.Lock()
		o.refs--
		s.mu.Unlock()
		return nil, err
	}
	s.mu.Lock()
	s.pubs[p.ID] = p
	s.mu.Unlock()
	return p, nil
}

func minTime(a, b time.Time) time.Time {
	if b.Before(a) {
		return b
	}
	return a
}

// sourceOf returns a derived publication's source under s.mu: the publication
// from when it is given, readable (its whole source chain too) and of the
// digest d (rows G67, G84), else the latest readable publication of d. Nil when
// there is none. Derive calls it after the deriver ran, so a source revoked
// meanwhile, a view's own source included, is refused here (row G84).
func (s *Store) sourceOf(d Digest, from PublicationID) *pubRec {
	if from == "" {
		return s.latestOf(d)
	}
	p := s.pubs[from]
	if p == nil || p.Digest != d {
		return nil
	}
	if _, ok := s.readableLocked(p, s.clock()); !ok {
		return nil
	}
	return p
}

// latestOf returns the readable publication of d that expires last, readable
// meaning its whole source chain is (row G84).
func (s *Store) latestOf(d Digest) *pubRec {
	var best *pubRec
	now := s.clock()
	for _, p := range s.pubs {
		if p.Digest != d || (best != nil && !p.ExpiresAt.After(best.ExpiresAt)) {
			continue
		}
		if _, ok := s.readableLocked(p, now); ok {
			best = p
		}
	}
	return best
}

func (s *Store) anyPubOf(d Digest) *pubRec {
	for _, p := range s.pubs {
		if p.Digest == d {
			return p
		}
	}
	return nil
}

// Revoke refuses new opens of a publication; live leases run to their end.
func (s *Store) Revoke(ctx context.Context, id PublicationID) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	p := s.pubs[id]
	if s.closed || p == nil {
		s.mu.Unlock()
		return unavailable("revoke")
	}
	p.Revoked = true
	cp := *p
	class := p.Class
	// The record is written under the lock, so a concurrent Extend's older
	// copy can never overwrite the revoked flag on disk.
	if s.h.pubWrite != nil {
		s.h.pubWrite()
	}
	err := writeJSON(s.r, pubRel(id), &cp)
	s.mu.Unlock()
	s.emit(Event{Kind: EventRevoked, Class: class})
	return err
}

// Extend pushes a publication's expiry out, bounded by commit+MaxTTL and, for
// a derived publication, by its source's expiry at the call (row G81); it
// never shortens one. A derived publication whose source cannot be read is
// ErrUnavailable and nothing is written.
func (s *Store) Extend(ctx context.Context, id PublicationID, until time.Time) (Publication, error) {
	if err := ctx.Err(); err != nil {
		return Publication{}, err
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return Publication{}, s.closedErr("extend")
	}
	p, src, _, err := s.availableSourceLocked(id, "extend")
	if err != nil {
		s.mu.Unlock()
		return Publication{}, err
	}
	until = minTime(until, p.MaxExpiry)
	if src != nil {
		// Row G81: capped at the recorded source readableLocked resolved.
		until = minTime(until, src.ExpiresAt)
	}
	if until.After(p.ExpiresAt) {
		p.ExpiresAt = until
	}
	cp := *p
	// Written under the lock: see Revoke.
	if s.h.pubWrite != nil {
		s.h.pubWrite()
	}
	err = writeJSON(s.r, pubRel(id), &cp)
	s.mu.Unlock()
	if err != nil {
		return Publication{}, err
	}
	return cp.publication(), nil
}

// All is the in-process admin view: every unexpired publication of every
// audience, revoked ones included, in creation order of a snapshot. A derived
// publication whose source cannot be read is reported revoked (row G82).
func (s *Store) All(ctx context.Context) iter.Seq2[Publication, error] {
	s.mu.Lock()
	now := s.clock()
	snap := make([]Publication, 0, len(s.pubs))
	for _, p := range s.pubs {
		if now.Before(p.ExpiresAt) {
			pub := p.publication()
			_, ok := s.readableLocked(p, now)
			pub.Revoked = !ok
			snap = append(snap, pub)
		}
	}
	s.mu.Unlock()
	slices.SortFunc(snap, func(a, b Publication) int {
		if c := a.Descriptor.CreatedAt.Compare(b.Descriptor.CreatedAt); c != 0 {
			return c
		}
		return strings.Compare(string(a.ID), string(b.ID))
	})
	return func(yield func(Publication, error) bool) {
		for _, p := range snap {
			if err := ctx.Err(); err != nil {
				yield(Publication{}, err)
				return
			}
			if !yield(p, nil) {
				return
			}
		}
	}
}

func objectRel(d Digest) string {
	h := strings.TrimPrefix(string(d), "sha256:")
	return path.Join("objects", "sha256", h[:2], h)
}

func partsRel(d Digest) string       { return objectRel(d) + ".parts" }
func pubRel(id PublicationID) string { return path.Join("pubs", string(id)+".json") }
func journalRel(op OperationKey) string {
	return path.Join("journal", string(op)+".json")
}
func stagingRel(id UploadID) string { return path.Join("staging", string(id)+".part") }

// ContextReader closes rc when ctx ends, so a blocked Read returns. Ingest
// never closes the reader it is given; sources that can block must be wrapped
// with this.
func ContextReader(ctx context.Context, rc io.ReadCloser) io.ReadCloser {
	stop := context.AfterFunc(ctx, func() { discard(rc.Close()) })
	return &ctxReader{rc: rc, stop: stop}
}

type ctxReader struct {
	rc   io.ReadCloser
	stop func() bool
}

func (c *ctxReader) Read(p []byte) (int, error) { return c.rc.Read(p) }

func (c *ctxReader) Close() error {
	c.stop()
	return c.rc.Close()
}
