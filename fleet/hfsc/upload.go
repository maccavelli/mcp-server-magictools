package hfsc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type upload struct {
	s       *Store
	id      UploadID
	op      OperationKey
	spec    IngestSpec
	pol     Policy
	name    string
	f       *os.File
	epoch   string
	created time.Time
	reserve int64
	noPub   bool
	sp      *spool // the spool file of a CreateSpool upload (row G19), or nil
	probe   Probe  // the validated type and probe, set at commit (row G52)
	pool    string // the pool charged: its class's, or a view's source pool (row G51)

	mu      sync.Mutex
	state   State
	n       int64
	sum     hash.Hash
	part    hash.Hash
	partN   int64
	parts   []string
	receipt *Receipt
	err     error
	dedupEx bool
}

// resolve validates an IngestSpec and returns its class policy and display
// name. A host-supplied name is checked and refused, never rewritten (G1).
func (s *Store) resolve(spec IngestSpec) (Policy, error) {
	if !isHexID(string(spec.OperationKey)) {
		return Policy{}, fmt.Errorf("%w: operation key", ErrInvalid)
	}
	if err := checkName(spec.Name); err != nil {
		return Policy{}, err
	}
	if len(spec.Audience) > maxAudience {
		return Policy{}, fmt.Errorf("%w: audience over %d bytes", ErrInvalid, maxAudience)
	}
	if spec.Size < 0 {
		return Policy{}, fmt.Errorf("%w: negative size", ErrInvalid)
	}
	if spec.Digest != "" && !validDigest(spec.Digest) {
		return Policy{}, fmt.Errorf("%w: digest", ErrInvalid)
	}
	if err := checkAnnotations(spec.Annotations); err != nil {
		return Policy{}, err
	}
	class, ok := classOfType(s.policyList, spec.MediaType)
	if !ok || (spec.Class != "" && spec.Class != class) {
		return Policy{}, opErr("create", CodeMediaType, ErrMediaType)
	}
	pol := s.policies[class]
	if spec.Size > pol.MaxSize {
		return Policy{}, opErr("create", CodeTooLarge, ErrTooLarge)
	}
	return pol, nil
}

func validDigest(d Digest) bool {
	h, ok := strings.CutPrefix(string(d), "sha256:")
	if !ok || len(h) != 64 {
		return false
	}
	return strings.Trim(h, "0123456789abcdef") == ""
}

func checkAnnotations(a map[string]string) error {
	if len(a) > 16 {
		return fmt.Errorf("%w: more than 16 annotations", ErrInvalid)
	}
	total := 0
	for k, v := range a {
		total += len(k) + len(v)
		if len(k) > 128 || !validAnnotationKey(k) {
			return fmt.Errorf("%w: annotation key", ErrInvalid)
		}
	}
	if total > 4096 {
		return fmt.Errorf("%w: annotations over 4 KiB", ErrInvalid)
	}
	return nil
}

// validAnnotationKey matches ^[a-z0-9]+(\.[a-z0-9-]+)+(/[a-zA-Z0-9._-]+)?$.
func validAnnotationKey(k string) bool {
	domain, suffix, hasSuffix := strings.Cut(k, "/")
	labels := strings.Split(domain, ".")
	if len(labels) < 2 {
		return false
	}
	for i, l := range labels {
		if l == "" {
			return false
		}
		for _, c := range l {
			ok := c >= 'a' && c <= 'z' || c >= '0' && c <= '9' || (i > 0 && c == '-')
			if !ok {
				return false
			}
		}
	}
	if !hasSuffix {
		return true
	}
	if suffix == "" {
		return false
	}
	for _, c := range suffix {
		if (c < 'a' || c > 'z') && (c < 'A' || c > 'Z') && (c < '0' || c > '9') && c != '.' && c != '_' && c != '-' {
			return false
		}
	}
	return true
}

// Create admits an upload: quotas, pools, the free-space floor and the
// staging reservation are checked before any byte (rows S8, T11, R4, R7).
func (s *Store) Create(ctx context.Context, spec IngestSpec) (Upload, error) {
	if err := s.checkOpen("create"); err != nil {
		return nil, err
	}
	s.sweep(lazyBatch)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	pol, err := s.resolve(spec)
	if err != nil {
		return nil, s.refuse(err, pol.Class)
	}
	u, err := s.admit(spec, pol)
	if err != nil {
		return nil, s.refuse(err, pol.Class)
	}
	return u, nil
}

func (s *Store) refuse(err error, class MediaClass) error {
	s.emit(Event{Kind: EventRefused, Class: class, Code: codeOf(err)})
	return err
}

func (s *Store) admit(spec IngestSpec, pol Policy) (*upload, error) {
	return s.admitTimes(spec, pol, 1)
}

// admitTimes admits an upload whose staging reservation is times its size
// (the declared size, or the class MaxSize when unknown): 1 for an upload, 2
// for a spool, whose file and copy coexist (row T14).
func (s *Store) admitTimes(spec IngestSpec, pol Policy, times int64) (*upload, error) {
	return s.admitPool(spec, pol, times, "")
}

// admitPool is admitTimes charged to pool: empty means the class's pool, and
// a view passes its source's (row G51).
func (s *Store) admitPool(spec IngestSpec, pol Policy, times int64, pool string) (*upload, error) {
	if pool == "" {
		pool = poolOf(pol.Class)
	}
	reserve := spec.Size
	if reserve == 0 {
		reserve = pol.MaxSize
	}
	reserve *= times
	free, total, err := s.h.diskFree(s.instDir)
	if err != nil {
		return nil, err
	}
	floor := max(uint64(max(s.quota.FreeFloorBytes, 0)), total/100*uint64(max(s.quota.FreeFloorPercent, 0))) //nolint:gosec // G115: both operands are clamped to zero or above
	if free < uint64(reserve) || free-uint64(reserve) < floor {                                              //nolint:gosec // G115: reserve is a non-negative size
		return nil, opErr("create", CodeQuotaExceeded, ErrQuota)
	}
	u := &upload{s: s, id: UploadID(newID()), op: spec.OperationKey, spec: spec, pol: pol, name: spec.Name,
		epoch: newID(), created: s.clock(), reserve: reserve, state: StateReceiving, sum: sha256.New(), part: sha256.New(), pool: pool}
	s.mu.Lock()
	if err := s.admitLocked(u); err != nil {
		s.mu.Unlock()
		return nil, err
	}
	s.staging += reserve
	s.uploads[u.id] = u
	s.byOp[u.op] = u
	s.mu.Unlock()
	f, err := s.r.OpenFile(filepath.FromSlash(stagingRel(u.id)), os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		s.forget(u)
		return nil, err
	}
	u.f = f
	s.emit(Event{Kind: EventAdmitted, Class: pol.Class, Bytes: spec.Size})
	s.log.Debug("hfsc: upload admitted", "class", pol.Class, "declared", spec.Size)
	return u, nil
}

func (s *Store) admitLocked(u *upload) error {
	switch {
	case s.closed:
		return s.closedErr("create")
	case s.byOp[u.op] != nil || s.journal[u.op] != nil:
		return opErr("create", CodeOperationConflict, ErrConflict)
	case len(s.uploads) >= s.quota.ActiveUploads:
		return busyErr("create")
	case s.staging+u.reserve > s.quota.Staging:
		return busyErr("create")
	case len(s.objects) >= s.quota.Objects || len(s.pubs) >= s.quota.Publications || len(s.journal) >= s.quota.Journal:
		return opErr("create", CodeQuotaExceeded, ErrQuota)
	}
	need := max(u.spec.Size, 1)
	pool := u.pool
	limit := s.quota.poolCap(pool)
	if s.pools[pool]+need > limit || s.committed+need > s.quota.Total ||
		s.poolAud[pool][u.spec.Audience]+need > limit*int64(s.quota.PerAudiencePercent)/100 {
		return opErr("create", CodeQuotaExceeded, ErrQuota)
	}
	return nil
}

// forget releases an upload's staging reservation and its slot.
func (s *Store) forget(u *upload) {
	s.mu.Lock()
	if s.uploads[u.id] == u {
		delete(s.uploads, u.id)
		delete(s.byOp, u.op)
		s.staging -= u.reserve
	}
	s.mu.Unlock()
}

// Ingest stores everything r yields as one object and publishes it. It never
// closes r. A spec with a SourceKey is refused: a shared transfer must own
// the reader it reads, so it goes through IngestFrom (section 3, amended
// 2026-12-20).
func (s *Store) Ingest(ctx context.Context, r io.Reader, spec IngestSpec) (*Receipt, error) {
	if err := s.checkOpen("ingest"); err != nil {
		return nil, err
	}
	s.sweep(lazyBatch)
	pol, err := s.resolve(spec)
	if err != nil {
		return nil, s.refuse(err, pol.Class)
	}
	if spec.SourceKey != "" {
		return nil, s.refuse(fmt.Errorf("%w: a SourceKey needs IngestFrom", ErrInvalid), pol.Class)
	}
	return s.transfer(ctx, func(context.Context) (io.ReadCloser, error) { return io.NopCloser(r), nil }, spec, pol, false, "")
}

// IngestFrom opens the source with open, stores everything it yields as one
// object and publishes it; the reader is closed before IngestFrom returns. A
// spec with a SourceKey shares one transfer with concurrent identical ingests
// (section 12, row N5), and only the first waiter's open is called.
func (s *Store) IngestFrom(ctx context.Context, open Source, spec IngestSpec) (*Receipt, error) {
	if err := s.checkOpen("ingest"); err != nil {
		return nil, err
	}
	s.sweep(lazyBatch)
	if open == nil {
		return nil, fmt.Errorf("%w: nil source", ErrInvalid)
	}
	pol, err := s.resolve(spec)
	if err != nil {
		return nil, s.refuse(err, pol.Class)
	}
	if spec.SourceKey != "" {
		return s.ingestShared(ctx, open, spec, pol)
	}
	return s.transfer(ctx, open, spec, pol, false, "")
}

// transfer admits an upload, then opens the source under ctx, reads it
// through ContextReader, closes it, and commits.
func (s *Store) transfer(ctx context.Context, open Source, spec IngestSpec, pol Policy, noPub bool, pool string) (*Receipt, error) {
	u, err := s.admitPool(spec, pol, 1, pool)
	if err != nil {
		return nil, s.refuse(err, pol.Class)
	}
	u.noPub = noPub
	rc, err := open(ctx)
	if err != nil {
		err = fmt.Errorf("hfsc: source: %w", err)
		u.abortWith(err)
		return nil, err
	}
	src := ContextReader(ctx, rc)
	_, err = u.copyFrom(ctx, src)
	discard(src.Close())
	if err != nil {
		return nil, err
	}
	return u.Commit(ctx)
}

// ingestShared runs one transfer per (source key, policy) under a context
// detached from every waiter and bounded by the class deadline from the
// flight's start; each waiter gets the shared digest and its own publication,
// and a waiter that cancels leaves only itself. Each flight has its own
// singleflight key, so a waiter that arrives after every earlier waiter has
// left starts a new transfer and never joins one bound to a cancelled
// context.
func (s *Store) ingestShared(ctx context.Context, open Source, spec IngestSpec, pol Policy) (*Receipt, error) {
	key := spec.SourceKey + "\x00" + string(pol.Class) + "\x00" + spec.MediaType
	s.mu.Lock()
	fl := s.flights[key]
	if fl == nil {
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), pol.Deadline)
		s.flightSeq++
		fl = &flight{ctx: fctx, cancel: cancel, key: key + "\x00" + strconv.FormatUint(s.flightSeq, 10)}
		s.flights[key] = fl
	}
	fl.waiters++
	s.mu.Unlock()
	if s.h.joined != nil {
		s.h.joined()
	}
	leave := func() {
		s.mu.Lock()
		fl.waiters--
		last := fl.waiters == 0
		if last && s.flights[key] == fl {
			delete(s.flights, key)
		}
		s.mu.Unlock()
		if last {
			fl.cancel()
		}
	}
	ch := s.sf.DoChan(fl.key, func() (any, error) {
		shared := spec
		shared.OperationKey = OperationKey(newID())
		rec, err := s.transfer(fl.ctx, open, shared, pol, true, "")
		if err != nil {
			return nil, err
		}
		// The shared commit's journal record holds the type and probe the
		// flight validated for the declared type its key includes (row G52).
		res := &sharedResult{rec: rec}
		s.mu.Lock()
		if j := s.journal[shared.OperationKey]; j != nil {
			res.probe = j.Pub.Probe
			res.probe.MediaType = j.Pub.MediaType
		}
		s.mu.Unlock()
		return res, nil
	})
	select {
	case <-ctx.Done():
		leave()
		return nil, ctx.Err()
	case res := <-ch:
		leave()
		if res.Err != nil {
			return nil, res.Err
		}
		sr, ok := res.Val.(*sharedResult)
		if !ok {
			return nil, errors.New("hfsc: shared transfer returned no receipt")
		}
		return s.publishFor(spec, sr.rec, sr.probe)
	}
}

// sharedResult is what a single-flight transfer gives its waiters: the
// shared commit's receipt and the type and probe its flight validated.
type sharedResult struct {
	rec   *Receipt
	probe Probe
}

// publishFor gives one single-flight waiter its own publication, carrying the
// flight's validated type and probe (row G52), and a journal record for its
// own operation key.
func (s *Store) publishFor(spec IngestSpec, shared *Receipt, typed Probe) (*Receipt, error) {
	p, err := s.newPublication(shared.Publication.Descriptor.Digest, spec.Name, spec.Audience, spec.TTL, "", spec.Annotations, &typed)
	if err != nil {
		return nil, err
	}
	now := s.clock()
	j := &journalRec{Op: spec.OperationKey, State: StateCommitted, At: now, Upload: shared.UploadID, Pub: *p,
		Dedup: true, PartSize: s.partSize, Committed: now}
	if err := writeJSON(s.r, journalRel(spec.OperationKey), j); err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.journal[j.Op] = j
	s.mu.Unlock()
	return s.receiptOf(j), nil
}

// Status resolves an operation (ErrUncertain when nothing is known of it).
func (s *Store) Status(ctx context.Context, op OperationKey) (*Status, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	u := s.byOp[op]
	j := s.journal[op]
	s.mu.Unlock()
	if u != nil {
		u.mu.Lock()
		st := &Status{State: u.state, Epoch: u.epoch, NextOffset: u.n, ExpiresAt: u.created.Add(u.pol.Deadline), Receipt: u.receipt}
		u.mu.Unlock()
		return st, nil
	}
	if j == nil {
		return nil, &Error{Op: "status", Code: CodeStateConflict, Err: ErrUncertain}
	}
	st := &Status{State: j.State, NextOffset: j.Pub.Size}
	if j.State == StateCommitted {
		st.Receipt = s.receiptOf(j)
		st.ExpiresAt = j.Pub.ExpiresAt
	}
	return st, nil
}

func (u *upload) stateErr(op string) error {
	if u.err != nil {
		return u.err
	}
	if u.state == StateAborted {
		return &Error{Op: op, Code: CodeStateConflict, Err: ErrClosed}
	}
	return opErr(op, CodeStateConflict, ErrConflict)
}

// Write appends p to the staging file. Byte MaxSize+1 aborts the upload (row
// X3); a zero-length write issues no staging write (row T12).
func (u *upload) Write(p []byte) (int, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	return u.writeLocked(p)
}

// writeLocked is Write with u.mu held.
func (u *upload) writeLocked(p []byte) (int, error) {
	if u.state != StateReceiving {
		return 0, u.stateErr("write")
	}
	if len(p) == 0 {
		return 0, nil
	}
	next := u.n + int64(len(p))
	if next > u.pol.MaxSize || (u.spec.Size > 0 && next > u.spec.Size) {
		err := opErr("write", CodeTooLarge, ErrTooLarge)
		u.abortLocked(err)
		return 0, err
	}
	if h := u.s.h.write; h != nil {
		if err := h(p); err != nil {
			err = fmt.Errorf("hfsc: write: %w", err)
			u.abortLocked(err)
			return 0, err
		}
	}
	n, err := u.f.Write(p)
	u.account(p[:n])
	if err != nil {
		err = fmt.Errorf("hfsc: write: %w", err)
		u.abortLocked(err)
		return n, err
	}
	return n, nil
}

func (u *upload) account(p []byte) {
	u.n += int64(len(p))
	u.sum.Write(p)
	ps := u.s.partSize
	for len(p) > 0 {
		take := min(int64(len(p)), ps-u.partN)
		u.part.Write(p[:take])
		u.partN += take
		p = p[take:]
		if u.partN == ps {
			u.finishPart()
		}
	}
}

func (u *upload) finishPart() {
	if u.partN == 0 {
		return
	}
	u.parts = append(u.parts, hex.EncodeToString(u.part.Sum(nil)))
	u.part.Reset()
	u.partN = 0
}

// ReadFrom copies r into the upload until EOF.
func (u *upload) ReadFrom(r io.Reader) (int64, error) {
	return u.copyFrom(context.Background(), r)
}

func (u *upload) copyFrom(ctx context.Context, r io.Reader) (int64, error) {
	buf := make([]byte, 32<<10)
	var total int64
	for {
		if err := ctx.Err(); err != nil {
			u.abortWith(err)
			return total, err
		}
		n, rerr := r.Read(buf)
		eof := errors.Is(rerr, io.EOF)
		if rerr != nil && !eof {
			err := fmt.Errorf("hfsc: source: %w", rerr)
			if cerr := ctx.Err(); cerr != nil {
				err = fmt.Errorf("hfsc: source: %w", errors.Join(cerr, rerr))
			}
			u.abortWith(err)
			return total, err
		}
		if n > 0 {
			w, werr := u.Write(buf[:n])
			total += int64(w)
			if werr != nil {
				return total, werr
			}
		}
		if eof {
			return total, nil
		}
	}
}

func (u *upload) abortWith(err error) {
	u.mu.Lock()
	if u.state == StateReceiving {
		u.abortLocked(err)
	}
	u.mu.Unlock()
}

// abortLocked discards the staging file and releases the reservation; it is
// called with u.mu held, in state receiving.
func (u *upload) abortLocked(err error) {
	if u.f != nil {
		discard(u.f.Close())
		u.f = nil
	}
	u.sp.drop()
	discard(u.s.r.Remove(filepath.FromSlash(stagingRel(u.id))))
	u.s.forget(u)
	u.state = StateAborted
	if u.err == nil {
		u.err = err
	}
	u.s.emit(Event{Kind: EventAborted, Class: u.pol.Class, Code: codeOf(err)})
	u.s.log.Debug("hfsc: upload aborted", "class", u.pol.Class, "code", int(codeOf(err)))
}

// Abort discards an uncommitted upload; it never deletes a committed object.
func (u *upload) Abort(context.Context) error {
	u.abortWith(&Error{Op: "abort", Code: CodeStateConflict, Err: ErrClosed})
	return nil
}

// Close aborts if uncommitted; it is idempotent.
func (u *upload) Close() error { return u.Abort(context.Background()) }

// Commit runs the commit protocol of section 4 as one unit. A context ended
// during the commit does not interrupt it: the caller gets ErrUncertain and
// Status resolves the outcome (row T17).
func (u *upload) Commit(ctx context.Context) (*Receipt, error) {
	u.mu.Lock()
	defer u.mu.Unlock()
	switch u.state {
	case StateCommitted:
		return u.receipt, nil
	case StateReceiving:
	default:
		return nil, u.stateErr("commit")
	}
	r, err := u.s.commit(ctx, u)
	if err != nil {
		return nil, err
	}
	if ctx.Err() != nil {
		u.s.emit(Event{Kind: EventUncertain, Class: u.pol.Class})
		return nil, &Error{Op: "commit", Code: CodeStateConflict, Err: ErrUncertain}
	}
	return r, nil
}

// commit is called with u.mu held. It takes s.mu only for accounting, never
// across file I/O or a hook.
func (s *Store) commit(ctx context.Context, u *upload) (*Receipt, error) {
	u.state = StateVerifying
	u.finishPart()
	d := Digest("sha256:" + hex.EncodeToString(u.sum.Sum(nil)))
	if u.spec.Size > 0 && u.n != u.spec.Size {
		return nil, u.fail(opErr("commit", CodeStateConflict, ErrConflict))
	}
	if u.spec.Digest != "" && u.spec.Digest != d {
		return nil, u.fail(opErr("commit", CodeIntegrityFailure, ErrIntegrity))
	}
	probe, err := s.validate(ctx, u)
	if err != nil {
		return nil, u.fail(err)
	}
	u.probe = probe
	now := s.clock()
	ttl := clampTTL(u.pol, u.spec.TTL)
	pub := &pubRec{ID: PublicationID(newID()), Digest: d, Size: u.n, Class: u.pol.Class, MediaType: probe.MediaType,
		Name: u.name, Audience: u.spec.Audience, CreatedAt: now, ExpiresAt: now.Add(ttl),
		MaxExpiry: now.Add(u.pol.MaxTTL), TTLSeconds: int64(ttl / time.Second), Annotations: u.spec.Annotations, Probe: probe}
	// Step 2: reserve the committed bytes in the class pool.
	if err := s.reserveCommit(u, pub); err != nil {
		return nil, u.fail(err)
	}
	if err := s.hook("reserved"); err != nil {
		return nil, s.rollback(u, d, false, err)
	}
	// Step 3: sync and close the staging file; journal "committing".
	u.state = StateCommitting
	serr := u.f.Sync()
	cerr := u.f.Close()
	u.f = nil
	if err := errors.Join(serr, cerr); err != nil {
		return nil, s.rollback(u, d, false, err)
	}
	if err := s.hook("staged"); err != nil {
		return nil, s.rollback(u, d, false, err)
	}
	j := &journalRec{Op: u.op, State: StateCommitting, At: now, Upload: u.id, Pub: *pub, NoPub: u.noPub, PartSize: s.partSize}
	if err := s.hook("journal"); err != nil {
		return nil, s.rollback(u, d, false, err)
	}
	if err := writeJSON(s.r, journalRel(u.op), j); err != nil {
		return nil, s.rollback(u, d, false, err)
	}
	if err := s.hook("journaled"); err != nil {
		return nil, s.rollback(u, d, true, err)
	}
	// Step 4: publish the bytes without replacing.
	dedup, err := s.place(u, d)
	if err != nil {
		return nil, s.rollback(u, d, true, err)
	}
	if err := s.hook("linked"); err != nil {
		return nil, s.rollback(u, d, true, err)
	}
	// Step 5: the publication record, then the journal "committed".
	if !u.noPub {
		if err := writeJSON(s.r, pubRel(pub.ID), pub); err != nil {
			return nil, s.rollback(u, d, true, err)
		}
	}
	j.State, j.Dedup, j.Committed = StateCommitted, dedup || u.dedupEx, now
	if err := writeJSON(s.r, journalRel(u.op), j); err != nil {
		return nil, s.rollback(u, d, true, err)
	}
	if err := s.hook("published"); err != nil {
		return nil, s.rollback(u, d, true, err)
	}
	// Step 6: release the staging reservation and return the receipt.
	s.finishCommit(u, pub, j)
	rec := s.receiptOf(j)
	u.state, u.receipt = StateCommitted, rec
	kind := EventCommitted
	if j.Dedup {
		kind = EventDeduplicated
	}
	s.emit(Event{Kind: kind, Class: u.pol.Class, Bytes: u.n})
	s.log.Debug("hfsc: upload committed", "class", u.pol.Class, "bytes", u.n, "deduplicated", j.Dedup)
	return rec, nil
}

func (s *Store) validate(ctx context.Context, u *upload) (Probe, error) {
	if s.validator == nil {
		return Probe{MediaType: u.spec.MediaType}, nil
	}
	// The staging file is open read-write; the validator reads the bytes being
	// committed through it, after the last write and before step 4 (row G45).
	p, err := s.validator.Validate(context.WithoutCancel(ctx), u.pol, u.spec.MediaType, io.NewSectionReader(u.f, 0, u.n), u.n)
	if errors.Is(err, ErrNotMedia) {
		return Probe{}, opErr("commit", CodeNotMedia, err)
	}
	if err != nil {
		return Probe{}, opErr("commit", CodeMediaType, fmt.Errorf("%w: %w", ErrMediaType, err))
	}
	if p.MediaType == "" {
		p.MediaType = u.spec.MediaType
	}
	if c, ok := classOfType(s.policyList, p.MediaType); !ok || c != u.pol.Class {
		return Probe{}, opErr("commit", CodeMediaType, ErrMediaType)
	}
	return p, nil
}

// reserveCommit charges the object's bytes to its class pool, its audience
// and the total, or, when this instance already holds the digest, takes a
// reference instead (step 2).
func (s *Store) reserveCommit(u *upload, p *pubRec) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return s.closedErr("commit")
	}
	if !u.noPub && len(s.pubs) >= s.quota.Publications {
		return opErr("commit", CodeQuotaExceeded, ErrQuota)
	}
	if o := s.objects[p.Digest]; o != nil && o.removing {
		// A sweep is deleting this digest's bytes: neither a new record nor a
		// reference may be taken until it has finished (row S15).
		return busyErr("commit")
	}
	if o := s.objects[p.Digest]; o != nil && !o.corrupt {
		o.committing++
		u.dedupEx = true
		p.Pool = o.pool
		return nil
	}
	pool := u.pool
	limit := s.quota.poolCap(pool)
	if len(s.objects) >= s.quota.Objects || s.pools[pool]+p.Size > limit || s.committed+p.Size > s.quota.Total ||
		s.poolAud[pool][p.Audience]+p.Size > limit*int64(s.quota.PerAudiencePercent)/100 {
		return opErr("commit", CodeQuotaExceeded, ErrQuota)
	}
	o := &objRec{size: p.Size, pool: pool, audience: p.Audience, class: p.Class, committing: 1, parts: u.parts, probe: u.probe}
	s.objects[p.Digest] = o
	p.Pool = pool
	s.charge(o)
	return nil
}

// placeLock serializes step 4 for one digest (row S18). holders counts the
// committers holding or waiting for it, under Store.placeMu.
type placeLock struct {
	mu      sync.Mutex
	holders int
}

// lockPlace takes d's place lock and returns its release. Commits of other
// digests never wait on it.
func (s *Store) lockPlace(d Digest) func() {
	s.placeMu.Lock()
	if s.placing == nil {
		s.placing = map[Digest]*placeLock{}
	}
	l := s.placing[d]
	if l == nil {
		l = &placeLock{}
		s.placing[d] = l
	}
	l.holders++
	waits := l.holders > 1
	s.placeMu.Unlock()
	if waits && s.h.placeWait != nil {
		s.h.placeWait()
	}
	l.mu.Lock()
	return func() {
		l.mu.Unlock()
		s.placeMu.Lock()
		l.holders--
		if l.holders == 0 {
			delete(s.placing, d)
		}
		s.placeMu.Unlock()
	}
}

// place is step 4: a hard link that fails on an existing target, so the
// existing object is compared and reported deduplicated; Rename, serialized,
// where hard links are unsupported. Then .parts, the read-only object, and
// the staging file removed. The whole step holds the digest's place lock, so
// a second committer of the same digest meets either no object or one whose
// .parts is written (row S18).
func (s *Store) place(u *upload, d Digest) (bool, error) {
	unlock := s.lockPlace(d)
	defer unlock()
	obj := filepath.FromSlash(objectRel(d))
	staged := filepath.FromSlash(stagingRel(u.id))
	if err := s.r.MkdirAll(filepath.Dir(obj), 0o700); err != nil {
		return false, err
	}
	dedup := false
	err := s.r.Link(staged, obj)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrExist):
		dedup = true
	case linkUnsupported(err):
		s.renameMu.Lock()
		if _, lerr := s.r.Lstat(obj); lerr == nil {
			dedup = true
		} else if err := s.r.Rename(staged, obj); err != nil {
			s.renameMu.Unlock()
			return false, err
		}
		s.renameMu.Unlock()
	default:
		return false, err
	}
	if s.h.placeLinked != nil {
		s.h.placeLinked(dedup)
	}
	if dedup {
		pr, err := s.sameObject(d, u.n, u.parts)
		if err != nil {
			return false, err
		}
		if err := s.typeObject(d, pr, u.probe); err != nil {
			return false, err
		}
	} else {
		probe := u.probe
		if err := writeJSON(s.r, partsRel(d), partsRec{PartSize: s.partSize, Parts: u.parts, MediaType: probe.MediaType, Probe: &probe}); err != nil {
			return false, err
		}
		if err := s.r.Chmod(obj, 0o400); err != nil {
			return false, err
		}
	}
	if err := s.r.Remove(staged); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return false, err
	}
	return dedup, syncDir(s.r, filepath.Dir(obj))
}

// sameObject compares an existing object's size and part digests with an
// upload's, and returns the object's .parts record.
func (s *Store) sameObject(d Digest, size int64, parts []string) (partsRec, error) {
	fi, err := s.r.Lstat(filepath.FromSlash(objectRel(d)))
	if err != nil || !fi.Mode().IsRegular() || fi.Size() != size {
		return partsRec{}, opErr("commit", CodeIntegrityFailure, ErrIntegrity)
	}
	var pr partsRec
	if err := readJSON(s.r, partsRel(d), &pr, 64<<20); err != nil || pr.PartSize != s.partSize || len(pr.Parts) != len(parts) {
		return partsRec{}, opErr("commit", CodeIntegrityFailure, ErrIntegrity)
	}
	for i := range parts {
		if pr.Parts[i] != parts[i] {
			return partsRec{}, opErr("commit", CodeIntegrityFailure, ErrIntegrity)
		}
	}
	return pr, nil
}

// typeObject gives an untyped object the type and probe of a deduplicating
// commit, in its .parts record and in memory; a typed object keeps its own
// (row G52). It runs under the digest's place lock.
func (s *Store) typeObject(d Digest, pr partsRec, probe Probe) error {
	if pr.MediaType != "" || probe.MediaType == "" {
		return nil
	}
	pr.MediaType, pr.Probe = probe.MediaType, &probe
	if err := writeJSON(s.r, partsRel(d), pr); err != nil {
		return err
	}
	s.mu.Lock()
	if o := s.objects[d]; o != nil && o.probe.MediaType == "" {
		o.probe = probe
	}
	s.mu.Unlock()
	return nil
}

// rollback undoes a commit that failed before its receipt: the staging file
// removed, the journal marked aborted when one was written, the pool charge or
// reference returned, the staging reservation released.
func (s *Store) rollback(u *upload, d Digest, journaled bool, cause error) error {
	if u.f != nil {
		discard(u.f.Close())
		u.f = nil
	}
	u.sp.drop()
	discard(s.r.Remove(filepath.FromSlash(stagingRel(u.id))))
	if journaled {
		discard(writeJSON(s.r, journalRel(u.op), &journalRec{Op: u.op, State: StateAborted, At: s.clock(), Upload: u.id, PartSize: s.partSize}))
	}
	s.mu.Lock()
	if o := s.objects[d]; o != nil {
		o.committing--
		if !u.dedupEx && o.refs == 0 && o.committing == 0 {
			delete(s.objects, d)
			s.uncharge(o)
			obj := filepath.FromSlash(objectRel(d))
			discard(s.r.Chmod(obj, 0o600))
			discard(s.r.Remove(obj))
			discard(s.r.Remove(filepath.FromSlash(partsRel(d))))
		}
	}
	if journaled {
		s.journal[u.op] = &journalRec{Op: u.op, State: StateAborted, At: s.clock(), Upload: u.id}
	}
	s.mu.Unlock()
	s.forget(u)
	u.state = StateAborted
	u.err = cause
	s.emit(Event{Kind: EventAborted, Class: u.pol.Class, Code: codeOf(cause)})
	return cause
}

// fail ends an upload that failed verification before step 2.
func (u *upload) fail(err error) error {
	if u.f != nil {
		discard(u.f.Close())
		u.f = nil
	}
	u.sp.drop()
	discard(u.s.r.Remove(filepath.FromSlash(stagingRel(u.id))))
	u.s.forget(u)
	u.state = StateAborted
	u.err = err
	u.s.emit(Event{Kind: EventAborted, Class: u.pol.Class, Code: codeOf(err)})
	return err
}

func (s *Store) finishCommit(u *upload, p *pubRec, j *journalRec) {
	s.mu.Lock()
	defer s.mu.Unlock()
	o := s.objects[p.Digest]
	o.committing--
	if u.noPub {
		o.keepUntil = s.clock().Add(time.Minute)
	} else {
		o.refs++
		s.pubs[p.ID] = p
	}
	s.journal[j.Op] = j
	delete(s.uploads, u.id)
	delete(s.byOp, u.op)
	s.staging -= u.reserve
}
