package broker

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"time"

	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc"
	"github.com/maccavelli/mcp-server-magictools/fleet/hfsc/wire"
)

// alloc is one upload allocated under a grant, keyed by its operation key.
// It is guarded by its grant's mutex.
type alloc struct {
	key      string
	params   wire.BeginParams
	uploadID string
	epoch    string
	session  *conn
	up       hfsc.Upload
	sp       hfsc.Spool
	plan     plan
	next     int64
	sum      hash.Hash
	ledger   map[int64]part
	expires  time.Time
	state    hfsc.State
	charged  int64
	receipt  *wire.WireReceipt
	commit   wire.CommitParams
	// uncertain is the commit declaration of a spool commit the engine
	// answered ErrUncertain and whose resolution was not committed (rows
	// G32, G43); nil for every other allocation.
	uncertain *wire.CommitParams
}

// part is one accepted part's receipt in the ledger (section 8, idempotency).
type part struct {
	length int64
	sha    string
}

func catalog(code hfsc.Code, sentinel error) error {
	return &hfsc.Error{Op: "broker", Code: code, Err: sentinel}
}

func errUnavailable() error { return catalog(hfsc.CodeUnavailable, hfsc.ErrUnavailable) }

// errNotFound is a method outside hfsc/1's table, or a reserved one.
var errNotFound = errors.New("broker: method not found")

// toWire maps an error to its JSON-RPC error object. A wire refusal is sent
// as it is; an engine invalid-argument refusal is -32602 (row G15); a catalog
// error keeps its code; anything else is -32603. No message quotes the input.
func toWire(err error) *wire.Error {
	var we *wire.Error
	switch {
	case errors.As(err, &we):
		return we
	case errors.Is(err, errNotFound):
		return &wire.Error{Code: wire.CodeMethodNotFound, Message: "method not found"}
	case errors.Is(err, hfsc.ErrInvalid):
		return &wire.Error{Code: wire.CodeInvalidParams, Message: "invalid params",
			Data: &wire.ErrorData{Reason: wire.ReasonInvalidValue}}
	}
	if ce, ok := wire.FromError(err); ok {
		return ce
	}
	return &wire.Error{Code: wire.CodeInternalError, Message: "internal error"}
}

// handle serves one post-authentication frame. It returns false when the
// connection must close.
func (c *conn) handle(body []byte) bool {
	if t := bytes.TrimLeft(body, " \t\r\n"); len(t) > 0 && t[0] == '[' {
		return c.reply(nil, nil, &wire.Error{Code: wire.CodeInvalidRequest, Message: "batches are not supported"})
	}
	req, note, ok := parseRequest(body)
	if !ok || note {
		return false // malformed, or a notification (W6)
	}
	if !c.s.usable(c.grant) {
		return false
	}
	switch req.method {
	case "hfsc.hello", "hfsc.auth":
		return false
	case "hfsc.attach", "hfsc.route":
		return c.reply(req.id, nil, errNotFound)
	}
	result, err := c.dispatch(req)
	return c.reply(req.id, result, err)
}

func (c *conn) dispatch(req request) (wire.Message, error) {
	switch req.method {
	case "hfsc.begin":
		var p wire.BeginParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.s.begin(c, &p)
	case "hfsc.write":
		var p wire.WriteParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.s.write(c, &p)
	case "hfsc.status":
		var p wire.StatusParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.s.status(c, &p)
	case "hfsc.commit":
		var p wire.CommitParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.s.commit(c, &p)
	case "hfsc.abort":
		var p wire.AbortParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.s.abort(c, &p)
	case "hfsc.stat":
		var p wire.StatParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.s.stat(c, &p)
	case "hfsc.read":
		var p wire.ReadParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.s.read(c, &p)
	case "hfsc.release":
		var p wire.ReleaseParams
		if err := wire.Decode(req.params, &p); err != nil {
			return nil, err
		}
		return c.release(&p), nil
	}
	return nil, errNotFound
}

func newHex() string {
	var b [16]byte
	_, _ = rand.Read(b[:])
	return hex.EncodeToString(b[:])
}

func sameBegin(a, b *wire.BeginParams) bool {
	sizeEq := (a.Size == nil) == (b.Size == nil) && (a.Size == nil || *a.Size == *b.Size)
	return sizeEq && a.OperationKey == b.OperationKey && a.Name == b.Name && a.MediaType == b.MediaType &&
		a.Digest == b.Digest && a.TTLSeconds == b.TTLSeconds && a.Profile == b.Profile && a.PartBytes == b.PartBytes &&
		a.Window == b.Window
}

func (a *alloc) beginResult() *wire.BeginResult {
	r := &wire.BeginResult{UploadID: a.uploadID, Epoch: a.epoch, PartBytes: a.plan.part, Window: a.plan.window,
		NextOffset: a.next, ExpiresAt: stamp(a.expires)}
	if a.sp != nil {
		r.SpoolPath = a.sp.Path()
	}
	return r
}

// rebind gives an allocation a new epoch when a new session takes it over,
// fencing the old session's writer (section 7, rows T6, T9).
func (a *alloc) rebind(c *conn) {
	if a.session != c {
		a.session = c
		a.epoch = newHex()
	}
}

// begin allocates an upload under the session's grant. An identical retry
// returns the same allocation; changed members are operation_conflict (T16).
func (s *Server) begin(c *conn, p *wire.BeginParams) (wire.Message, error) {
	g := c.grant
	g.mu.Lock() // the begin idempotency map is read and written under this lock (row T16)
	defer g.mu.Unlock()
	if a := g.allocs[p.OperationKey]; a != nil {
		if !sameBegin(&a.params, p) {
			return nil, catalog(hfsc.CodeOperationConflict, hfsc.ErrConflict)
		}
		a.rebind(c)
		return a.beginResult(), nil
	}
	class, ok := s.byType[p.MediaType]
	if !ok || !classAllowed(g.classes, class) {
		return nil, catalog(hfsc.CodeMediaType, hfsc.ErrMediaType)
	}
	if !validPartRequest(p.PartBytes) {
		return nil, fmt.Errorf("%w: part size", hfsc.ErrInvalid)
	}
	var size int64
	if p.Size != nil {
		size = *p.Size
	}
	if g.maxObjects > 0 && g.begun >= g.maxObjects {
		return nil, catalog(hfsc.CodeQuotaExceeded, hfsc.ErrQuota)
	}
	if g.maxBytes > 0 && g.used+size > g.maxBytes {
		return nil, catalog(hfsc.CodeTooLarge, hfsc.ErrTooLarge) // the grant ceiling at begin (row A4)
	}
	pol := s.policies[class]
	pl := framePlan(c.spool && p.Profile == profileSpl, pol, size, p.PartBytes, p.Window)
	spec := hfsc.IngestSpec{Name: p.Name, MediaType: p.MediaType, Size: size, Digest: hfsc.Digest(p.Digest),
		Class: class, TTL: time.Duration(p.TTLSeconds) * time.Second, OperationKey: hfsc.OperationKey(p.OperationKey),
		Audience: g.audience}
	a := &alloc{key: p.OperationKey, params: *p, uploadID: newHex(), epoch: newHex(), session: c, plan: pl,
		sum: sha256.New(), ledger: map[int64]part{}, expires: s.now().Add(pol.Deadline), state: hfsc.StateReceiving,
		charged: size}
	var err error
	if pl.profile == profileSpl {
		a.sp, err = s.store.CreateSpool(context.Background(), spec)
	} else {
		a.up, err = s.store.Create(context.Background(), spec)
	}
	if err != nil {
		return nil, err
	}
	g.allocs[a.key] = a
	g.uploads[a.uploadID] = a
	g.used += size
	g.begun++
	return a.beginResult(), nil
}

func classAllowed(classes []hfsc.MediaClass, c hfsc.MediaClass) bool {
	for _, x := range classes {
		if x == c {
			return true
		}
	}
	return false
}

// upload finds a receiving or committed allocation by upload ID, fenced by
// epoch and session: anything else of this grant's is stale_epoch, and an
// upload of another grant is unavailable (rows T6, A12).
func (g *grant) upload(c *conn, uploadID, epoch string) (*alloc, error) {
	a := g.uploads[uploadID]
	if a == nil {
		return nil, errUnavailable()
	}
	if a.epoch != epoch || a.session != c {
		return nil, catalog(hfsc.CodeStaleEpoch, hfsc.ErrConflict)
	}
	return a, nil
}

// expiredLocked aborts an allocation past its class deadline (row T10). An
// allocation left by an uncertain spool commit is first asked of the engine
// once more: committed, it is recorded as G32 says and keeps its charge, and
// the call goes on as for a committed upload; not committed, it is dropped and
// refunded; when the engine cannot say, it is kept, charge and key held, and
// the call gets T17's ErrUncertain, to ask again at the next call (row G43).
func (s *Server) expiredLocked(g *grant, a *alloc) error {
	if a.state != hfsc.StateReceiving || s.now().Before(a.expires) {
		return nil
	}
	if a.uncertain != nil {
		st, err := s.engineStatus(a.key)
		if err != nil {
			return &hfsc.Error{Op: "status", Code: hfsc.CodeStateConflict, Err: hfsc.ErrUncertain}
		}
		if st.State == hfsc.StateCommitted && st.Receipt != nil {
			s.committedLocked(g, a, st.Receipt, a.uncertain)
			return nil
		}
	}
	g.dropLocked(a)
	return catalog(hfsc.CodeExpired, hfsc.ErrExpired)
}

// engineStatus asks the engine for an operation's state with a context of its
// own, since the session's has ended (rows G32, G43). A test seam replaces it.
func (s *Server) engineStatus(key string) (*hfsc.Status, error) {
	if s.statusSeam != nil {
		return s.statusSeam(context.Background(), hfsc.OperationKey(key))
	}
	return s.store.Status(context.Background(), hfsc.OperationKey(key))
}

// write appends one part. A replay of an accepted part with the same bytes is
// a no-op; other bytes at an accepted offset are integrity_failure; any other
// offset but the next is offset_conflict; nothing is appended on a refusal
// (rows T4, T5, T6).
func (s *Server) write(c *conn, p *wire.WriteParams) (wire.Message, error) {
	g := c.grant
	g.mu.Lock()
	defer g.mu.Unlock()
	a, err := g.upload(c, p.UploadID, p.Epoch)
	if err != nil {
		return nil, err
	}
	if a.state != hfsc.StateReceiving || a.sp != nil {
		return nil, catalog(hfsc.CodeStateConflict, hfsc.ErrConflict)
	}
	if err := s.expiredLocked(g, a); err != nil {
		return nil, err
	}
	if p.Length > a.plan.part {
		return nil, fmt.Errorf("%w: part length", hfsc.ErrInvalid)
	}
	data := p.Payload()
	sum := sha256.Sum256(data)
	if hex.EncodeToString(sum[:]) != p.PartSha256 {
		return nil, catalog(hfsc.CodeIntegrityFailure, hfsc.ErrIntegrity)
	}
	if p.Offset < a.next {
		prev, ok := a.ledger[p.Offset]
		switch {
		case !ok:
			return nil, catalog(hfsc.CodeOffsetConflict, hfsc.ErrConflict)
		case prev.length == p.Length && prev.sha == p.PartSha256:
			return &wire.WriteResult{NextOffset: a.next}, nil // a replay: no I/O, no quota change (row T4)
		default:
			return nil, catalog(hfsc.CodeIntegrityFailure, hfsc.ErrIntegrity) // changed bytes (row T5)
		}
	}
	if p.Offset != a.next {
		return nil, catalog(hfsc.CodeOffsetConflict, hfsc.ErrConflict)
	}
	end := a.next + p.Length
	if extra := end - a.charged; extra > 0 {
		if g.maxBytes > 0 && g.used+extra > g.maxBytes {
			g.dropLocked(a)
			return nil, catalog(hfsc.CodeTooLarge, hfsc.ErrTooLarge) // the first excess byte (row A4)
		}
		g.used += extra
		a.charged += extra
	}
	if _, err := a.up.Write(data); err != nil {
		g.dropLocked(a)
		return nil, err
	}
	a.ledger[p.Offset] = part{length: p.Length, sha: p.PartSha256}
	a.sum.Write(data)
	a.next = end
	return &wire.WriteResult{NextOffset: a.next}, nil
}

// status reports an operation of this grant only; from a new session it
// issues a new epoch (section 7, row T9).
func (s *Server) status(c *conn, p *wire.StatusParams) (wire.Message, error) {
	g := c.grant
	g.mu.Lock()
	defer g.mu.Unlock()
	a := g.allocs[p.OperationKey]
	if a == nil {
		return nil, errUnavailable()
	}
	if err := s.expiredLocked(g, a); err != nil {
		return nil, err
	}
	a.rebind(c)
	return &wire.StatusResult{State: a.state, Epoch: a.epoch, NextOffset: a.next, ExpiresAt: stamp(a.expires),
		Receipt: a.receipt}, nil
}

// commit seals an upload. A retry with the same declaration returns the
// retained receipt; another declaration is operation_conflict (row T7).
func (s *Server) commit(c *conn, p *wire.CommitParams) (wire.Message, error) {
	g := c.grant
	g.mu.Lock()
	defer g.mu.Unlock()
	a, err := g.upload(c, p.UploadID, p.Epoch)
	if err != nil {
		return nil, err
	}
	// The expiry check comes first: past an uncertain commit's deadline it can
	// commit the allocation (row G43), and the retry is then compared with the
	// retained declaration like any other (row T7, record pass 20).
	if err := s.expiredLocked(g, a); err != nil {
		return nil, err
	}
	if a.state == hfsc.StateCommitted {
		if a.commit.Size == p.Size && a.commit.Digest == p.Digest {
			return &wire.CommitResult{Receipt: *a.receipt}, nil
		}
		return nil, catalog(hfsc.CodeOperationConflict, hfsc.ErrConflict)
	}
	var r *hfsc.Receipt
	if a.sp != nil {
		// A spool upload sends no write, so its bytes are charged here, before
		// Spool.Commit can publish them: size, which Commit requires to equal
		// the bytes it counts (rows A4, G26).
		if extra := p.Size - a.charged; extra > 0 {
			if g.maxBytes > 0 && g.used+extra > g.maxBytes {
				g.dropLocked(a)
				return nil, catalog(hfsc.CodeTooLarge, hfsc.ErrTooLarge)
			}
			g.used += extra
			a.charged += extra
		}
		// The copy stops when the session closes, so RevokeGrant and Shutdown,
		// which close it first, do not wait behind it for this lock (row G30).
		// A close after the copy is T17's uncertain commit, resolved below
		// (row G32).
		if s.spoolCommitting != nil {
			s.spoolCommitting(c.ctx)
		}
		r, err = a.sp.Commit(c.ctx, p.Size, hfsc.Digest(p.Digest))
	} else {
		if p.Size != a.next {
			return nil, catalog(hfsc.CodeStateConflict, hfsc.ErrConflict)
		}
		if "sha256:"+hex.EncodeToString(a.sum.Sum(nil)) != p.Digest {
			g.dropLocked(a)
			return nil, catalog(hfsc.CodeIntegrityFailure, hfsc.ErrIntegrity)
		}
		r, err = a.up.Commit(context.Background())
	}
	if errors.Is(err, hfsc.ErrUncertain) {
		// The session's context ended once the copy was done: the engine ran
		// the commit as one unit and cannot say how it ended. It is not an
		// abort; the charge and the key stay, and the engine resolves it. The
		// caller gets ErrUncertain, and status resolves it (rows T17, G32).
		if st, serr := s.engineStatus(a.key); serr == nil &&
			st.State == hfsc.StateCommitted && st.Receipt != nil {
			s.committedLocked(g, a, st.Receipt, p)
		} else {
			// Not resolved as committed: the allocation stays, and past its
			// class deadline the engine is asked once more (row G43).
			cp := *p
			a.uncertain = &cp
		}
		return nil, err
	}
	if err != nil {
		if !errors.Is(err, hfsc.ErrInvalid) {
			g.dropLocked(a) // the engine aborted it; its key is free (row G20)
		}
		return nil, err
	}
	return &wire.CommitResult{Receipt: s.committedLocked(g, a, r, p)}, nil
}

// committedLocked records a receipt on its allocation: the receipt with the
// broker's upload ID and the Link option applied, retained for a retried
// commit or a status (rows T7, T9), and its publication made the grant's
// (row A12). It is called with g.mu held.
func (s *Server) committedLocked(g *grant, a *alloc, r *hfsc.Receipt, p *wire.CommitParams) wire.WireReceipt {
	if s.opts.Link != nil {
		s.opts.Link(r)
	}
	wr := wireReceipt(r, a.uploadID)
	a.state, a.receipt, a.commit = hfsc.StateCommitted, &wr, *p
	a.next = p.Size
	g.pubs[r.Publication.ID] = struct{}{}
	return wr
}

// abort abandons an upload. A committed one is never deleted: its receipt is
// returned. An uncommitted one is aborted and its operation key freed, so a
// begin with the same key is a new allocation (row G20).
func (s *Server) abort(c *conn, p *wire.AbortParams) (wire.Message, error) {
	g := c.grant
	g.mu.Lock()
	defer g.mu.Unlock()
	a, err := g.upload(c, p.UploadID, p.Epoch)
	if err != nil {
		return nil, err
	}
	if a.state == hfsc.StateCommitted {
		return &wire.AbortResult{State: hfsc.StateCommitted, Receipt: a.receipt}, nil
	}
	g.dropLocked(a) // frees the operation key (row G20)
	return &wire.AbortResult{State: hfsc.StateAborted}, nil
}

// owned reports whether a publication was created under the session's grant
// (row A12).
func (g *grant) owned(id string) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	_, ok := g.pubs[hfsc.PublicationID(id)]
	return ok
}

func (s *Server) stat(c *conn, p *wire.StatParams) (wire.Message, error) {
	if !c.grant.owned(p.Publication) {
		return nil, errUnavailable()
	}
	d, err := s.store.Stat(context.Background(), hfsc.PublicationID(p.Publication))
	if err != nil {
		return nil, err
	}
	return &wire.StatResult{Descriptor: wireDescriptor(d)}, nil
}

// read serves part bytes of a publication of this grant, under a lease the
// session takes on its first read and keeps until release (section 8).
func (s *Server) read(c *conn, p *wire.ReadParams) (wire.Message, error) {
	id := hfsc.PublicationID(p.Publication)
	if !c.grant.owned(p.Publication) {
		return nil, errUnavailable()
	}
	if p.Length > largePart {
		return nil, fmt.Errorf("%w: read length", hfsc.ErrInvalid)
	}
	o := c.leases[id]
	if o == nil {
		var err error
		if o, err = s.store.Open(context.Background(), id); err != nil {
			return nil, err
		}
		c.leases[id] = o
	}
	size := o.Descriptor().Size
	if p.Offset > size {
		return nil, fmt.Errorf("%w: read offset", hfsc.ErrInvalid)
	}
	buf := make([]byte, min(p.Length, size-p.Offset))
	n, err := o.ReadAt(buf, p.Offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	buf = buf[:n]
	sum := sha256.Sum256(buf)
	return &wire.ReadResult{Offset: p.Offset, Length: int64(n), PartSha256: hex.EncodeToString(sum[:]),
		Data: b64(buf), EOF: p.Offset+int64(n) == size}, nil
}

func (c *conn) release(p *wire.ReleaseParams) wire.Message {
	id := hfsc.PublicationID(p.Publication)
	if o := c.leases[id]; o != nil {
		discard(o.Close())
		delete(c.leases, id)
	}
	return &wire.ReleaseResult{}
}
