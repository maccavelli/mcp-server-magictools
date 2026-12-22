package hfsc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// expireAndArm ingests data with a one-minute TTL and moves the clock past
// it, so the next sweep marks the object for removal.
func expireAndArm(t *testing.T, s *Store, env *storeEnv, data []byte) *Receipt {
	t.Helper()
	spec := textSpec(t)
	spec.TTL = time.Minute
	r := ingest(t, s, data, spec)
	env.clock.advance(2 * time.Minute)
	return r
}

// assertReadable ingests data again and reads it back through a new
// publication.
func assertReadable(t *testing.T, s *Store, data []byte) {
	t.Helper()
	r := ingest(t, s, data, textSpec(t))
	o, err := s.Open(context.Background(), r.Publication.ID)
	if err != nil {
		t.Fatalf("Open after the race: %v", err)
	}
	defer o.Close()
	if b, err := io.ReadAll(o); err != nil || !bytes.Equal(b, data) {
		t.Fatalf("read after the race = %q, %v; want %q", b, err, data)
	}
}

// TestSweepVersusDedupCommit (row S15, scenario A of the P1 review): an
// Ingest of the same digest from inside the sweep's removal window is
// refused busy; it neither loses a committed object nor leaks the removed
// object's quota charge.
func TestSweepVersusDedupCommit(t *testing.T) {
	data := []byte("raced object")
	var s *Store
	var armed atomic.Bool
	var inner *Receipt
	var innerErr error
	s, env := newTestStore(t, func(e *storeEnv) {
		e.hooks.beforeRemove = func(string) {
			if armed.CompareAndSwap(true, false) {
				inner, innerErr = s.Ingest(context.Background(), bytes.NewReader(data), textSpec(t))
			}
		}
	})
	expireAndArm(t, s, env, data)
	armed.Store(true)
	s.sweep(256)
	if armed.Load() {
		t.Fatal("the sweep did not reach the removal window")
	}
	if innerErr == nil {
		_, oerr := s.Open(context.Background(), inner.Publication.ID)
		t.Fatalf("an Ingest during the removal committed (Open of its publication: %v); want ErrBusy", oerr)
	}
	wantCode(t, innerErr, ErrBusy, CodeBusy)
	if u := s.Usage(); u.Committed != 0 || u.Objects != 0 || u.Publications != 0 {
		t.Fatalf("usage after the sweep = %+v, want nothing held (a leaked charge or a lost object)", u)
	}
	assertReadable(t, s, data)
}

// TestHeldReservationVersusRemove (row S15, scenario B of the P1 review): a
// commit of the same digest that would hold its reservation across the
// removal is refused busy at the reservation, so the removal cannot drop the
// record the commit later finishes on.
func TestHeldReservationVersusRemove(t *testing.T) {
	data := []byte("held reservation")
	var s *Store
	var armed, holding atomic.Bool
	reserved := make(chan struct{})
	release := make(chan struct{})
	res := make(chan error, 1)
	s, env := newTestStore(t, func(e *storeEnv) {
		e.hooks.step = func(name string) error {
			if name == "reserved" && holding.CompareAndSwap(true, false) {
				close(reserved)
				<-release
			}
			return nil
		}
		e.hooks.beforeRemove = func(string) {
			if !armed.CompareAndSwap(true, false) {
				return
			}
			holding.Store(true)
			go func() {
				_, err := s.Ingest(context.Background(), bytes.NewReader(data), textSpec(t))
				res <- err
			}()
			select {
			case <-reserved: // the commit holds a reservation across the removal
			case err := <-res:
				res <- err
			}
		}
	})
	expireAndArm(t, s, env, data)
	armed.Store(true)
	s.sweep(256)
	close(release)
	var err error
	within(t, 10*time.Second, "the raced Ingest", func() { err = <-res })
	wantCode(t, err, ErrBusy, CodeBusy)
	if u := s.Usage(); u.Committed != 0 || u.Objects != 0 || u.Uploads != 0 || u.Staging != 0 {
		t.Fatalf("usage after the race = %+v, want nothing held", u)
	}
	assertReadable(t, s, data)
}

// TestRemoveKeepsAReplacedRecord (row S15): when the index holds a different
// record for the digest by the time the removal retakes the lock, the
// removal leaves that record and its charge alone and returns only the
// charge of the record it marked.
func TestRemoveKeepsAReplacedRecord(t *testing.T) {
	data := []byte("replaced record")
	var s *Store
	var armed atomic.Bool
	var replacement *objRec
	s, env := newTestStore(t, func(e *storeEnv) {
		e.hooks.beforeRemove = func(string) {
			if !armed.CompareAndSwap(true, false) {
				return
			}
			s.mu.Lock()
			for d, o := range s.objects {
				replacement = &objRec{size: 7, pool: o.pool, audience: o.audience, class: o.class, refs: 1}
				s.objects[d] = replacement
				s.charge(replacement)
			}
			s.mu.Unlock()
		}
	})
	r := expireAndArm(t, s, env, data)
	armed.Store(true)
	s.sweep(256)
	s.mu.Lock()
	got := s.objects[r.Publication.Descriptor.Digest]
	committed := s.committed
	s.mu.Unlock()
	if replacement == nil || got != replacement {
		t.Fatalf("the removal dropped the record that replaced the one it marked (index holds %p, replacement %p)", got, replacement)
	}
	if committed != replacement.size {
		t.Fatalf("committed = %d, want %d: only the marked record's charge is returned", committed, replacement.size)
	}
}

// ownedSource is a reader the shared transfer opens through a Source; Read
// waits for release and Close is counted.
type ownedSource struct {
	data    *strings.Reader
	started chan struct{}
	release chan struct{}
	once    sync.Once
	closes  atomic.Int32
}

func newOwnedSource(content string) *ownedSource {
	return &ownedSource{data: strings.NewReader(content), started: make(chan struct{}), release: make(chan struct{})}
}

func (o *ownedSource) Read(p []byte) (int, error) {
	o.once.Do(func() { close(o.started) })
	<-o.release
	return o.data.Read(p)
}

func (o *ownedSource) Close() error {
	o.closes.Add(1)
	return nil
}

// TestSharedSourceOwnedByFlight (row N8, the source-factory ruling of
// 2026-12-20): a shared transfer opens the starting waiter's Source under the
// flight's context and owns the reader. The leader's return closes nothing,
// so the other waiters complete; the flight closes the reader once, after
// the transfer; the other waiters' Sources are never opened; Ingest with a
// SourceKey is refused.
func TestSharedSourceOwnedByFlight(t *testing.T) {
	joined := make(chan struct{}, 8)
	s, _ := newTestStore(t, func(e *storeEnv) { e.hooks.joined = func() { joined <- struct{}{} } })
	spec := func() IngestSpec {
		sp := textSpec(t)
		sp.SourceKey = "https://example.test/owned.txt"
		return sp
	}
	src := newOwnedSource("owned content")
	var openCtx context.Context
	var leadOpens, otherOpens atomic.Int32
	leadOpen := func(ctx context.Context) (io.ReadCloser, error) {
		leadOpens.Add(1)
		openCtx = ctx
		return src, nil
	}
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	lead := make(chan error, 1)
	go func() { _, err := s.IngestFrom(ctx1, leadOpen, spec()); lead <- err }()
	<-src.started
	<-joined
	res := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := s.IngestFrom(context.Background(), sourceOf(&otherOpens, strings.NewReader("other")), spec())
			res <- err
		}()
	}
	<-joined
	<-joined
	cancel1()
	var err error
	within(t, 10*time.Second, "the leader", func() { err = <-lead })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("leader: %v, want context.Canceled", err)
	}
	if n := src.closes.Load(); n != 0 {
		t.Fatalf("the leader's return closed the shared reader %d times", n)
	}
	if openCtx == nil || openCtx.Err() != nil {
		t.Fatal("the Source was not opened under the flight's own context")
	}
	close(src.release)
	for i := range 2 {
		within(t, 10*time.Second, "a waiter", func() { err = <-res })
		if err != nil {
			t.Fatalf("waiter %d after the leader returned: %v", i, err)
		}
	}
	if n := src.closes.Load(); n != 1 {
		t.Errorf("the flight closed the reader it opened %d times, want 1", n)
	}
	if n, m := leadOpens.Load(), otherOpens.Load(); n != 1 || m != 0 {
		t.Errorf("Source calls: leader %d, others %d; want 1 and 0", n, m)
	}
	if _, err := s.Ingest(context.Background(), strings.NewReader("x"), spec()); !errors.Is(err, ErrInvalid) {
		t.Errorf("Ingest with a SourceKey: %v, want the invalid-argument refusal", err)
	}
}

// stuckSource ignores Close: its Read returns only after release, as a
// source whose I/O does not observe cancellation.
type stuckSource struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	closed  chan struct{}
	cOnce   sync.Once
}

func (s *stuckSource) Read([]byte) (int, error) {
	s.once.Do(func() { close(s.started) })
	<-s.release
	return 0, errors.New("stuck source released")
}

func (s *stuckSource) Close() error {
	s.cOnce.Do(func() { close(s.closed) })
	return nil
}

// TestJoinAfterCancelledFlight (row N7, scenario C of the P1 review): once
// every waiter of a flight has left and the flight is cancelled, a new,
// never-cancelled waiter starts its own transfer; it does not join the old
// call bound to the cancelled context.
func TestJoinAfterCancelledFlight(t *testing.T) {
	joined := make(chan struct{}, 8)
	s, _ := newTestStore(t, func(e *storeEnv) { e.hooks.joined = func() { joined <- struct{}{} } })
	spec := func() IngestSpec {
		sp := textSpec(t)
		sp.SourceKey = "https://example.test/c.txt"
		return sp
	}
	old := &stuckSource{started: make(chan struct{}), release: make(chan struct{}), closed: make(chan struct{})}
	defer func() {
		select {
		case <-old.release:
		default:
			close(old.release)
		}
	}()
	ctx1, cancel1 := context.WithCancel(context.Background())
	w1 := make(chan error, 1)
	go func() {
		_, err := s.IngestFrom(ctx1, func(context.Context) (io.ReadCloser, error) { return old, nil }, spec())
		w1 <- err
	}()
	<-old.started
	<-joined
	cancel1()
	var err error
	within(t, 10*time.Second, "the cancelled waiter", func() { err = <-w1 })
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("W1: %v, want context.Canceled", err)
	}
	w2 := make(chan error, 1)
	var opens atomic.Int32
	go func() {
		_, err := s.IngestFrom(context.Background(), sourceOf(&opens, strings.NewReader("fresh content")), spec())
		w2 <- err
	}()
	<-joined
	close(old.release) // the old call may now finish, under its cancelled context
	within(t, 10*time.Second, "the new waiter", func() { err = <-w2 })
	if err != nil {
		t.Fatalf("W2, never cancelled, got %v", err)
	}
	if n := opens.Load(); n != 1 {
		t.Errorf("W2's Source opened %d times, want 1 (its own transfer)", n)
	}
	within(t, 10*time.Second, "the old flight closing its reader", func() { <-old.closed })
}

// TestExtendCannotUndoRevoke (row R8): a publication record is written under
// the store lock, so an Extend that copied the record before a Revoke cannot
// write its older copy over the revoked flag.
func TestExtendCannotUndoRevoke(t *testing.T) {
	var s *Store
	var pubID PublicationID
	var armed atomic.Bool
	revoked := make(chan error, 1)
	s, env := newTestStore(t, func(e *storeEnv) {
		e.hooks.pubWrite = func() {
			if !armed.CompareAndSwap(true, false) {
				return
			}
			go func() { revoked <- s.Revoke(context.Background(), pubID) }()
			// Give a Revoke that can run now the time to finish; under the
			// lock it cannot, and the outcome is checked on disk below.
			select {
			case err := <-revoked:
				revoked <- err
			case <-time.After(500 * time.Millisecond):
			}
		}
	})
	spec := textSpec(t)
	spec.TTL = time.Minute
	r := ingest(t, s, []byte("revoke me"), spec)
	pubID = r.Publication.ID
	armed.Store(true)
	if _, err := s.Extend(context.Background(), r.Publication.ID, env.clock.now().Add(5*time.Minute)); err != nil {
		t.Fatalf("Extend: %v", err)
	}
	var err error
	within(t, 10*time.Second, "Revoke", func() { err = <-revoked })
	if err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	var onDisk pubRec
	if err := readJSON(s.r, pubRel(r.Publication.ID), &onDisk, 1<<20); err != nil {
		t.Fatal(err)
	}
	if !onDisk.Revoked {
		t.Fatal("the publication record on disk lost its revoked flag to an Extend's older copy")
	}
}

// TestJanitorSparesAStartingInstance (row S16): a janitor that runs while a
// new instance has just placed its LOCK finds it locked and leaves the
// instance alone; New succeeds and the instance works.
func TestJanitorSparesAStartingInstance(t *testing.T) {
	a, env := newTestStore(t, nil)
	var armed atomic.Bool
	env.hooks.lockPlaced = func() {
		if armed.CompareAndSwap(true, false) {
			a.reclaimDead()
		}
	}
	armed.Store(true)
	b, err := newStore(context.Background(), env.opts, env.hooks, "")
	if err != nil {
		t.Fatalf("New while the janitor ran: %v", err)
	}
	defer b.Close()
	if armed.Load() {
		t.Fatal("the lockPlaced hook did not run")
	}
	if _, err := os.Stat(b.instDir); err != nil {
		t.Fatalf("the janitor removed a starting instance: %v", err)
	}
	ingest(t, b, []byte("started"), textSpec(t))
}
