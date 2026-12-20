package hfsc

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"sync"
	"time"
)

// object is a leased read handle. Its lease lasts at most five minutes and
// is never renewed; reads verify each part against .parts (row S13).
type object struct {
	s        *Store
	rec      *objRec
	digest   Digest
	desc     Descriptor
	audience string
	f        *os.File
	size     int64
	partSize int64
	parts    []string
	leaseEnd time.Time

	mu       sync.Mutex
	off      int64
	closed   bool
	cacheIdx int64
	cache    []byte
}

// Open returns a leased read handle on a readable publication. Revocation and
// expiry refuse new opens; a live lease runs to its end (rows R1, R2).
func (s *Store) Open(ctx context.Context, id PublicationID) (Object, error) {
	if err := s.checkOpen(opOpen); err != nil {
		return nil, err
	}
	s.sweep(lazyBatch)
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	s.mu.Lock()
	p, o, err := s.availableLocked(id, opOpen)
	if err != nil {
		s.mu.Unlock()
		return nil, err
	}
	now := s.clock()
	total, aud := 0, 0
	for l := range s.leases {
		if now.Before(l.leaseEnd) {
			total++
			if l.audience == p.Audience {
				aud++
			}
		}
	}
	if total >= s.quota.LeasesTotal || aud >= s.quota.LeasesPerAudience {
		s.mu.Unlock()
		return nil, busyErr(opOpen)
	}
	o.leases++
	h := &object{s: s, rec: o, digest: p.Digest, desc: p.descriptor(), audience: p.Audience, size: o.size,
		leaseEnd: now.Add(leaseMax), cacheIdx: -1}
	s.leases[h] = struct{}{}
	parts := o.parts
	s.mu.Unlock()
	if err := h.load(parts); err != nil {
		s.releaseLease(h)
		return nil, err
	}
	s.emit(Event{Kind: EventRead, Class: p.Class, Bytes: o.size})
	return h, nil
}

func (h *object) load(parts []string) error {
	f, fi, err := openLeaf(h.s.r, objectRel(h.digest))
	if err != nil {
		return opErr(opOpen, CodeIntegrityFailure, err)
	}
	if fi.Size() != h.size {
		discard(f.Close())
		h.s.markCorrupt(h.digest)
		return opErr(opOpen, CodeIntegrityFailure, ErrIntegrity)
	}
	if parts == nil {
		var pr partsRec
		if err := readJSON(h.s.r, partsRel(h.digest), &pr, 64<<20); err != nil {
			discard(f.Close())
			return opErr(opOpen, CodeIntegrityFailure, ErrIntegrity)
		}
		if pr.PartSize != h.s.partSize {
			discard(f.Close())
			return opErr(opOpen, CodeIntegrityFailure, ErrIntegrity)
		}
		parts = pr.Parts
		h.s.mu.Lock()
		h.rec.parts = parts
		h.s.mu.Unlock()
	}
	h.f, h.parts, h.partSize = f, parts, h.s.partSize
	return nil
}

func (s *Store) markCorrupt(d Digest) {
	s.mu.Lock()
	if o := s.objects[d]; o != nil {
		o.corrupt = true
	}
	s.mu.Unlock()
}

func (s *Store) releaseLease(h *object) {
	s.mu.Lock()
	if _, ok := s.leases[h]; ok {
		delete(s.leases, h)
		h.rec.leases--
		close(s.leaseCh)
		s.leaseCh = make(chan struct{})
	}
	s.mu.Unlock()
}

// Descriptor returns the publication's descriptor as of the open.
func (h *object) Descriptor() Descriptor { return h.desc }

func (h *object) usable() error {
	if h.closed {
		return &Error{Op: "read", Code: CodeStateConflict, Err: ErrClosed}
	}
	if !h.s.clock().Before(h.leaseEnd) {
		h.closeLocked()
		return opErr("read", CodeExpired, ErrExpired)
	}
	return nil
}

// part returns part idx, verified against its recorded digest.
func (h *object) part(idx int64) ([]byte, error) {
	if idx == h.cacheIdx {
		return h.cache, nil
	}
	start := idx * h.partSize
	n := min(h.partSize, h.size-start)
	if cap(h.cache) < int(n) {
		h.cache = make([]byte, n)
	}
	buf := h.cache[:n]
	h.cacheIdx = -1
	if _, err := h.f.ReadAt(buf, start); err != nil && (!errors.Is(err, io.EOF) || n != 0) {
		return nil, err
	}
	sum := sha256.Sum256(buf)
	if idx >= int64(len(h.parts)) || hex.EncodeToString(sum[:]) != h.parts[idx] {
		h.s.markCorrupt(h.digest)
		return nil, opErr("read", CodeIntegrityFailure, ErrIntegrity)
	}
	h.cache, h.cacheIdx = buf, idx
	return buf, nil
}

func (h *object) readAtLocked(p []byte, off int64) (int, error) {
	if err := h.usable(); err != nil {
		return 0, err
	}
	if off < 0 {
		return 0, errors.New("hfsc: negative offset")
	}
	n := 0
	for n < len(p) && off < h.size {
		idx := off / h.partSize
		b, err := h.part(idx)
		if err != nil {
			return n, err
		}
		c := copy(p[n:], b[off-idx*h.partSize:])
		n += c
		off += int64(c)
	}
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}

// ReadAt reads len(p) bytes at off, verifying every part it touches.
func (h *object) ReadAt(p []byte, off int64) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.readAtLocked(p, off)
}

// Read reads from the current offset.
func (h *object) Read(p []byte) (int, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if len(p) == 0 {
		return 0, h.usable()
	}
	n, err := h.readAtLocked(p, h.off)
	h.off += int64(n)
	if errors.Is(err, io.EOF) && n > 0 {
		err = nil
	}
	return n, err
}

// Seek sets the offset for the next Read.
func (h *object) Seek(offset int64, whence int) (int64, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return 0, &Error{Op: "seek", Code: CodeStateConflict, Err: ErrClosed}
	}
	switch whence {
	case io.SeekStart:
	case io.SeekCurrent:
		offset += h.off
	case io.SeekEnd:
		offset += h.size
	default:
		return 0, errors.New("hfsc: invalid whence")
	}
	if offset < 0 {
		return 0, errors.New("hfsc: negative position")
	}
	h.off = offset
	return offset, nil
}

// WriteTo writes the rest of the object to w, part by part.
func (h *object) WriteTo(w io.Writer) (int64, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	var total int64
	for h.off < h.size {
		if err := h.usable(); err != nil {
			return total, err
		}
		idx := h.off / h.partSize
		b, err := h.part(idx)
		if err != nil {
			return total, err
		}
		m, err := w.Write(b[h.off-idx*h.partSize:])
		total += int64(m)
		h.off += int64(m)
		if err != nil {
			return total, err
		}
	}
	return total, h.usable()
}

// Close releases the lease.
func (h *object) Close() error {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.closeLocked()
	return nil
}

func (h *object) closeLocked() {
	if h.closed {
		return
	}
	h.closed = true
	if h.f != nil {
		discard(h.f.Close())
	}
	h.s.releaseLease(h)
}

func (h *object) forceClose() {
	h.mu.Lock()
	h.closeLocked()
	h.mu.Unlock()
}
