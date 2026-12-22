package hfsc

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
)

// Spool is an upload whose bytes a producer writes to a file the engine
// created (MADR section 7, the spool profile; row G19). Commit copies from the
// engine's own descriptor and never re-opens the path. Close without a
// successful Commit aborts.
type Spool interface {
	// Path is the spool file's absolute path, inside the instance directory.
	Path() string
	// Commit copies the spool file from the engine's descriptor through the
	// upload's counting, hashing and part-digest path, checks the counted
	// size against size and the SHA-256 against digest, and runs the commit
	// protocol of section 4. A ctx that ends during the copy aborts the
	// upload and Commit returns its error; once the copy is done, the
	// commit runs as one unit (rows G30, T17).
	Commit(ctx context.Context, size int64, digest Digest) (*Receipt, error)
	Abort(ctx context.Context) error
	Close() error
}

type spool struct {
	u    *upload
	f    *os.File // the engine's descriptor, opened O_RDWR; nil once dropped
	rel  string
	path string
}

func spoolRel(id UploadID) string { return path.Join("staging", string(id)+".spool") }

// CreateSpool admits an upload as Create does, reserving twice its size in the
// staging pool (row T14), and creates its spool file through the instance's
// os.Root, O_CREATE|O_EXCL|O_RDWR with mode 0600, keeping the descriptor. The
// producer opens Path write-only without create; nothing outside the os.Root
// is opened here (section 4).
func (s *Store) CreateSpool(ctx context.Context, spec IngestSpec) (Spool, error) {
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
	u, err := s.admitTimes(spec, pol, 2)
	if err != nil {
		return nil, s.refuse(err, pol.Class)
	}
	rel := filepath.FromSlash(spoolRel(u.id))
	f, err := s.r.OpenFile(rel, os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		u.abortWith(err)
		return nil, err
	}
	sp := &spool{u: u, f: f, rel: rel, path: filepath.Join(s.instDir, rel)}
	u.mu.Lock()
	u.sp = sp
	u.mu.Unlock()
	return sp, nil
}

func (sp *spool) Path() string { return sp.path }

// drop closes the engine's descriptor and removes the spool file. It is
// called with the upload's lock held, or before the spool is shared, and is
// a no-op once done or on a nil spool. A file the remove cannot delete (on
// Windows, one its producer still holds without FILE_SHARE_DELETE) is kept,
// counted at its size, for a later sweep (row G29).
func (sp *spool) drop() {
	if sp == nil || sp.f == nil {
		return
	}
	var size int64
	if fi, err := sp.f.Stat(); err == nil {
		size = fi.Size()
	}
	discard(sp.f.Close())
	sp.f = nil
	sp.u.s.removeSpool(sp.rel, size, sp.u.pol.Class)
}

// removeSpool removes a dropped spool file. One whose remove fails for any
// reason but absence stays in staging, counted in the staging pool at size,
// and every sweep retries it; New's recovery removes any left at a restart
// (row G29).
func (s *Store) removeSpool(rel string, size int64, class MediaClass) {
	err := s.r.Remove(rel)
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return
	}
	s.mu.Lock()
	if _, ok := s.spoolsLeft[rel]; !ok {
		s.spoolsLeft[rel] = size
		s.staging += size
	}
	s.mu.Unlock()
	s.log.Debug("hfsc: spool file still held; kept for a later sweep", "class", class, "bytes", size)
}

// retrySpools removes the spool files removeSpool kept, releasing each one's
// count once it is gone (row G29).
func (s *Store) retrySpools() {
	s.mu.Lock()
	left := maps.Clone(s.spoolsLeft)
	s.mu.Unlock()
	for rel := range left {
		if err := s.r.Remove(rel); err != nil && !errors.Is(err, fs.ErrNotExist) {
			continue
		}
		s.mu.Lock()
		if size, ok := s.spoolsLeft[rel]; ok {
			delete(s.spoolsLeft, rel)
			s.staging -= size
		}
		s.mu.Unlock()
	}
}

func (sp *spool) Commit(ctx context.Context, size int64, digest Digest) (*Receipt, error) {
	u := sp.u
	u.mu.Lock()
	defer u.mu.Unlock()
	switch u.state {
	case StateCommitted:
		return u.receipt, nil
	case StateReceiving:
	default:
		return nil, u.stateErr("commit")
	}
	if size < 0 || !validDigest(digest) {
		return nil, fmt.Errorf("%w: commit size or digest", ErrInvalid)
	}
	if err := sp.copyLocked(ctx); err != nil {
		if u.state == StateReceiving {
			u.abortLocked(err)
		}
		return nil, err
	}
	sp.drop()
	if u.n != size {
		return nil, u.fail(opErr("commit", CodeStateConflict, ErrConflict))
	}
	u.spec.Digest = digest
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

// copyLocked reads the spool file through the engine's own descriptor, from
// offset 0 to its end, into the upload's staging file. It never opens the
// path, so a producer that replaced it wrote to another inode (row T18). It
// stops with ctx's error once ctx ends (row G30).
func (sp *spool) copyLocked(ctx context.Context) error {
	if sp.f == nil {
		return opErr("commit", CodeStateConflict, ErrClosed)
	}
	buf := make([]byte, 32<<10)
	var off int64
	for {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("hfsc: spool: %w", err)
		}
		n, rerr := sp.f.ReadAt(buf, off)
		if n > 0 {
			if _, err := sp.u.writeLocked(buf[:n]); err != nil {
				return err
			}
			off += int64(n)
		}
		if errors.Is(rerr, io.EOF) {
			return nil
		}
		if rerr != nil {
			return fmt.Errorf("hfsc: spool: %w", rerr)
		}
	}
}

// Abort discards an uncommitted spool, its file and its reservation; it never
// deletes a committed object.
func (sp *spool) Abort(context.Context) error {
	sp.u.abortWith(&Error{Op: "abort", Code: CodeStateConflict, Err: ErrClosed})
	return nil
}

// Close aborts if uncommitted; it is idempotent.
func (sp *spool) Close() error { return sp.Abort(context.Background()) }
