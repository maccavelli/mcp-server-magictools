package hfsc

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

// TestTwoInstancesOneNamespace (row S4): two Stores on one namespace get
// separate instance directories and neither blocks the other.
func TestTwoInstancesOneNamespace(t *testing.T) {
	a, env := newTestStore(t, nil)
	var b *Store
	var err error
	within(t, 10*time.Second, "second New", func() {
		b, err = newStore(context.Background(), env.opts, env.hooks, "")
	})
	if err != nil {
		t.Fatalf("second New: %v", err)
	}
	defer b.Close()
	if a.instID == b.instID || a.instDir == b.instDir {
		t.Fatalf("instances share %q", a.instID)
	}
	ingest(t, a, []byte("one"), textSpec(t))
	ingest(t, b, []byte("one"), textSpec(t))
}

func objectFile(s *Store, d Digest) string {
	return filepath.Join(s.instDir, filepath.FromSlash(objectRel(d)))
}

func symlinkOrSkip(t *testing.T, target, link string) {
	t.Helper()
	if err := os.Symlink(target, link); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("precondition: symbolic-link privilege (SeCreateSymbolicLinkPrivilege or Developer Mode): %v", err)
		}
		t.Fatal(err)
	}
}

// TestRootEscapeRefused (row S5, native): a leaf that is a symbolic link out of
// the instance directory is refused.
func TestRootEscapeRefused(t *testing.T) {
	s, _ := newTestStore(t, nil)
	r := ingest(t, s, []byte("inside"), textSpec(t))
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("outside"), 0o600); err != nil {
		t.Fatal(err)
	}
	obj := objectFile(s, r.Publication.Descriptor.Digest)
	if err := os.Remove(obj); err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, outside, obj)
	if o, err := s.Open(context.Background(), r.Publication.ID); err == nil {
		b, _ := io.ReadAll(o)
		o.Close()
		t.Fatalf("Open followed a symbolic link out of the root and read %q", b)
	}
}

// TestInRootSymlinkRefused (row S5, native): a leaf that is a symbolic link to
// another file inside the root is refused by the leaf Lstat.
func TestInRootSymlinkRefused(t *testing.T) {
	s, _ := newTestStore(t, nil)
	a := ingest(t, s, []byte("alpha"), textSpec(t))
	b := ingest(t, s, []byte("bravo"), textSpec(t))
	objA := objectFile(s, a.Publication.Descriptor.Digest)
	if err := os.Remove(objA); err != nil {
		t.Fatal(err)
	}
	target, err := filepath.Rel(filepath.Dir(objA), objectFile(s, b.Publication.Descriptor.Digest))
	if err != nil {
		t.Fatal(err)
	}
	symlinkOrSkip(t, target, objA) // relative, so it stays inside the root
	if o, err := s.Open(context.Background(), a.Publication.ID); err == nil {
		o.Close()
		t.Fatal("Open accepted a leaf that is a symbolic link inside the root")
	}
}

// TestDedupTwoPublications (row S6): the same digest committed twice is one
// object file, linked without replacing, and two publications.
func TestDedupTwoPublications(t *testing.T) {
	s, _ := newTestStore(t, nil)
	data := []byte("same bytes twice")
	r1 := ingest(t, s, data, textSpec(t))
	before, err := os.Lstat(objectFile(s, r1.Publication.Descriptor.Digest))
	if err != nil {
		t.Fatal(err)
	}
	r2 := ingest(t, s, data, textSpec(t))
	after, err := os.Lstat(objectFile(s, r2.Publication.Descriptor.Digest))
	if err != nil {
		t.Fatal(err)
	}
	if !r2.Deduplicated || r1.Deduplicated {
		t.Errorf("Deduplicated = %v then %v, want false then true", r1.Deduplicated, r2.Deduplicated)
	}
	if r1.Publication.ID == r2.Publication.ID {
		t.Error("two commits share one publication")
	}
	if !os.SameFile(before, after) {
		t.Error("the second commit replaced the object file")
	}
	if u := s.Usage(); u.Objects != 1 || u.Publications != 2 || u.Committed != int64(len(data)) {
		t.Errorf("usage = %+v, want 1 object, 2 publications, %d bytes", u, len(data))
	}
}

// TestFreeSpaceFloor (row S8): free space under the floor is ErrQuota before
// any byte.
func TestFreeSpaceFloor(t *testing.T) {
	s, env := newTestStore(t, nil)
	env.hooks.diskFree = func(string) (uint64, uint64, error) { return 2 << 30, 100 << 30, nil }
	u, err := s.Create(context.Background(), textSpec(t))
	if err == nil {
		u.Close()
		t.Fatal("Create admitted an upload under the free-space floor")
	}
	wantCode(t, err, ErrQuota, CodeQuotaExceeded)
	if names := listDir(t, filepath.Join(s.instDir, "staging")); len(names) != 0 {
		t.Errorf("staging written: %v", names)
	}
}

type chunkReader struct {
	chunks [][]byte
}

func (c *chunkReader) Read(p []byte) (int, error) {
	if len(c.chunks) == 0 {
		return 0, io.EOF
	}
	n := copy(p, c.chunks[0])
	c.chunks[0] = c.chunks[0][n:]
	if len(c.chunks[0]) == 0 {
		c.chunks = c.chunks[1:]
	}
	return n, nil
}

func assertNothingHeld(t *testing.T, s *Store) {
	t.Helper()
	u := s.Usage()
	if u.Staging != 0 || u.Uploads != 0 || u.Committed != 0 || u.Publications != 0 || u.Objects != 0 {
		t.Errorf("usage after abort = %+v, want all zero", u)
	}
	if names := listDir(t, filepath.Join(s.instDir, "staging")); len(names) != 0 {
		t.Errorf("staging left: %v", names)
	}
	for range s.All(context.Background()) {
		t.Error("a publication exists after an aborted upload")
	}
}

// TestENOSPCMidTransfer (row S10, fault-injected): ENOSPC during a write, the
// commit or the journal write aborts the upload, publishes nothing and
// releases every reservation.
func TestENOSPCMidTransfer(t *testing.T) {
	cases := map[string]func(h *hooks){
		"write": func(h *hooks) {
			var n atomic.Int32
			h.write = func([]byte) error {
				if n.Add(1) == 2 {
					return syscall.ENOSPC
				}
				return nil
			}
		},
		"commit": func(h *hooks) {
			h.step = func(name string) error {
				if name == "staged" {
					return syscall.ENOSPC
				}
				return nil
			}
		},
		"journal": func(h *hooks) {
			h.step = func(name string) error {
				if name == "journal" {
					return syscall.ENOSPC
				}
				return nil
			}
		},
	}
	for name, plant := range cases {
		t.Run(name, func(t *testing.T) {
			s, env := newTestStore(t, nil)
			plant(env.hooks)
			src := &chunkReader{chunks: [][]byte{bytes.Repeat([]byte("a"), 1000), bytes.Repeat([]byte("b"), 1000), bytes.Repeat([]byte("c"), 1000)}}
			if _, err := s.Ingest(context.Background(), src, textSpec(t)); !errors.Is(err, syscall.ENOSPC) {
				t.Fatalf("Ingest err = %v, want ENOSPC", err)
			}
			assertNothingHeld(t, s)
		})
	}
}

// TestReadVerifiesParts (row S13): a part digest mismatch on read is
// ErrIntegrity, and the publication becomes unavailable.
func TestReadVerifiesParts(t *testing.T) {
	s, _ := newTestStore(t, func(e *storeEnv) { e.opts.PartSize = 64 << 10 })
	data := make([]byte, 200<<10)
	if _, err := rand.Read(data); err != nil {
		t.Fatal(err)
	}
	spec := textSpec(t)
	spec.MediaType, spec.Name = "application/octet-stream", "blob.bin"
	r := ingest(t, s, data, spec)
	path := objectFile(s, r.Publication.Descriptor.Digest)
	if err := os.Chmod(path, 0o600); err != nil {
		t.Fatal(err)
	}
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.WriteAt([]byte{data[70000] ^ 0xff}, 70000); err != nil {
		t.Fatal(err)
	}
	f.Close()
	o, err := s.Open(context.Background(), r.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4096)
	if _, err := o.ReadAt(buf, 0); err != nil {
		t.Fatalf("part 0: %v", err)
	}
	if _, err := o.ReadAt(buf, 65536); !errors.Is(err, ErrIntegrity) {
		t.Fatalf("part 1 err = %v, want ErrIntegrity", err)
	}
	o.Close()
	if _, err := s.Stat(context.Background(), r.Publication.ID); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Stat after corruption = %v, want ErrUnavailable", err)
	}
}

type failingReader struct{ err error }

func (f failingReader) Read(p []byte) (int, error) {
	return copy(p, "partial"), f.err
}

// TestSourceErrorNeverCommits (row T8): a source read returning n>0 bytes and
// a non-EOF error aborts; no receipt, no publication.
func TestSourceErrorNeverCommits(t *testing.T) {
	s, _ := newTestStore(t, nil)
	boom := errors.New("source failed")
	r, err := s.Ingest(context.Background(), failingReader{err: boom}, textSpec(t))
	if !errors.Is(err, boom) || r != nil {
		t.Fatalf("Ingest = %v, %v; want nil and the source error", r, err)
	}
	assertNothingHeld(t, s)
}

// TestFourthUploadBusy (row T11): the fourth concurrent upload is busy with a
// retry hint, and nothing waits.
func TestFourthUploadBusy(t *testing.T) {
	s, _ := newTestStore(t, nil)
	var ups []Upload
	for i := 0; i < 3; i++ {
		u, err := s.Create(context.Background(), textSpec(t))
		if err != nil {
			t.Fatalf("upload %d: %v", i+1, err)
		}
		ups = append(ups, u)
	}
	var err error
	within(t, 10*time.Second, "the fourth Create", func() {
		var u Upload
		if u, err = s.Create(context.Background(), textSpec(t)); err == nil {
			u.Close()
		}
	})
	wantCode(t, err, ErrBusy, CodeBusy)
	var he *Error
	if !errors.As(err, &he) || he.RetryAfter <= 0 {
		t.Errorf("busy without a retry hint: %v", err)
	}
	ups[0].Close()
	u, err := s.Create(context.Background(), textSpec(t))
	if err != nil {
		t.Fatalf("Create after a slot freed: %v", err)
	}
	u.Close()
	for _, u := range ups[1:] {
		u.Close()
	}
}

// TestZeroByteObject (row T12): a zero-byte object issues no write, gets the
// empty digest, and is a valid publication.
func TestZeroByteObject(t *testing.T) {
	var writes atomic.Int32
	s, _ := newTestStore(t, func(e *storeEnv) {
		e.hooks.write = func([]byte) error { writes.Add(1); return nil }
	})
	empty := sha256.Sum256(nil)
	want := Digest("sha256:" + hex.EncodeToString(empty[:]))
	u, err := s.Create(context.Background(), textSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.Write(nil); err != nil {
		t.Fatal(err)
	}
	r, err := u.Commit(context.Background())
	if err != nil {
		t.Fatalf("Commit of a zero-byte object: %v", err)
	}
	r2 := ingest(t, s, nil, textSpec(t))
	for _, rc := range []*Receipt{r, r2} {
		if d := rc.Publication.Descriptor; d.Digest != want || d.Size != 0 {
			t.Errorf("descriptor = %s %d, want %s 0", d.Digest, d.Size, want)
		}
		o, err := s.Open(context.Background(), rc.Publication.ID)
		if err != nil {
			t.Fatal(err)
		}
		if b, err := io.ReadAll(o); err != nil || len(b) != 0 {
			t.Errorf("read = %q, %v", b, err)
		}
		o.Close()
	}
	if n := writes.Load(); n != 0 {
		t.Errorf("zero-byte uploads issued %d staging writes, want 0", n)
	}
}

type blockingSource struct {
	once    sync.Once
	closed  chan struct{}
	started chan struct{}
	sOnce   sync.Once
}

func newBlockingSource() *blockingSource {
	return &blockingSource{closed: make(chan struct{}), started: make(chan struct{})}
}

func (b *blockingSource) Read([]byte) (int, error) {
	b.sOnce.Do(func() { close(b.started) })
	<-b.closed
	return 0, errors.New("source closed")
}

func (b *blockingSource) Close() error {
	b.once.Do(func() { close(b.closed) })
	return nil
}

// TestBlockedSourceCancels (row T15): ContextReader closes a blocked source
// when the context ends, and the upload aborts within 1 s.
func TestBlockedSourceCancels(t *testing.T) {
	s, _ := newTestStore(t, nil)
	src := newBlockingSource()
	t.Cleanup(func() { src.Close() })
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		_, err := s.Ingest(ctx, ContextReader(ctx, src), textSpec(t))
		done <- err
	}()
	<-src.started
	cancel()
	select {
	case err := <-done:
		if err == nil {
			t.Fatal("Ingest succeeded after cancellation")
		}
	case <-time.After(time.Second):
		t.Fatal("the upload did not abort within 1 s of cancellation")
	}
	select {
	case <-src.closed:
	default:
		t.Error("ContextReader did not close the source")
	}
	assertNothingHeld(t, s)
}

// TestCancelDuringCommit (row T17): a context cancelled during commit leaves
// the commit whole; the caller gets ErrUncertain, and Status resolves it.
func TestCancelDuringCommit(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	s, _ := newTestStore(t, func(e *storeEnv) {
		e.hooks.step = func(name string) error {
			if name == "linked" {
				cancel()
			}
			return nil
		}
	})
	spec := textSpec(t)
	u, err := s.Create(ctx, spec)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.Write([]byte("hello")); err != nil {
		t.Fatal(err)
	}
	r, err := u.Commit(ctx)
	if !errors.Is(err, ErrUncertain) || r != nil {
		t.Fatalf("Commit = %v, %v; want ErrUncertain", r, err)
	}
	st, err := s.Status(context.Background(), spec.OperationKey)
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if st.State != StateCommitted || st.Receipt == nil {
		t.Fatalf("Status = %+v, want committed with a receipt", st)
	}
	o, err := s.Open(context.Background(), st.Receipt.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	if b, _ := io.ReadAll(o); string(b) != "hello" {
		t.Errorf("content = %q", b)
	}
}

func smallText(maxSize int64) func(*storeEnv) {
	return func(e *storeEnv) {
		p := DefaultPolicies()
		for i := range p {
			if p[i].Class == ClassText {
				p[i].MaxSize = maxSize
			}
		}
		e.opts.Policies = p
	}
}

// TestClassCap (row X3): counted bytes over MaxSize abort at byte MaxSize+1.
func TestClassCap(t *testing.T) {
	s, _ := newTestStore(t, smallText(10))
	u, err := s.Create(context.Background(), textSpec(t))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := u.Write([]byte("0123456789")); err != nil {
		t.Fatalf("MaxSize bytes refused: %v", err)
	}
	if _, err := u.Write([]byte("x")); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("byte MaxSize+1: err = %v, want ErrTooLarge", err)
	}
	if _, err := u.Commit(context.Background()); err == nil {
		t.Fatal("Commit after the cap succeeded")
	}
	if _, err := s.Ingest(context.Background(), strings.NewReader("0123456789x"), textSpec(t)); !errors.Is(err, ErrTooLarge) {
		t.Errorf("Ingest of MaxSize+1 bytes: %v, want ErrTooLarge", err)
	}
	ingest(t, s, []byte("0123456789"), textSpec(t))
	spec := textSpec(t)
	spec.Size = 11
	if _, err := s.Create(context.Background(), spec); !errors.Is(err, ErrTooLarge) {
		t.Errorf("declared MaxSize+1: %v, want ErrTooLarge", err)
	}
}

type countingReader struct {
	reads atomic.Int32
	r     io.Reader
}

func (c *countingReader) Read(p []byte) (int, error) {
	c.reads.Add(1)
	return c.r.Read(p)
}

type gatedReader struct {
	started chan struct{}
	release chan struct{}
	once    sync.Once
	data    *strings.Reader
}

func (g *gatedReader) Read(p []byte) (int, error) {
	g.once.Do(func() { close(g.started) })
	<-g.release
	return g.data.Read(p)
}

// sourceOf is a Source that returns r and counts its calls.
func sourceOf(calls *atomic.Int32, r io.Reader) Source {
	return func(context.Context) (io.ReadCloser, error) {
		calls.Add(1)
		return io.NopCloser(r), nil
	}
}

// TestSingleflightIngest (row N5): concurrent identical ingests share one
// transfer and get separate publications; a cancelling waiter, the leader
// here, leaves the others unaffected. Amended 2026-12-20 (section 3, the
// source-factory ruling): the shared transfer goes through IngestFrom, and
// only the leader's Source is opened.
func TestSingleflightIngest(t *testing.T) {
	joined := make(chan struct{}, 8)
	s, _ := newTestStore(t, func(e *storeEnv) { e.hooks.joined = func() { joined <- struct{}{} } })
	lead := &gatedReader{started: make(chan struct{}), release: make(chan struct{}), data: strings.NewReader("shared content")}
	spec := func() IngestSpec {
		sp := textSpec(t)
		sp.SourceKey = "https://example.test/a.txt"
		return sp
	}
	type result struct {
		r   *Receipt
		err error
	}
	ctx1, cancel1 := context.WithCancel(context.Background())
	defer cancel1()
	res1 := make(chan result, 1)
	var leadOpens atomic.Int32
	go func() { r, err := s.IngestFrom(ctx1, sourceOf(&leadOpens, lead), spec()); res1 <- result{r, err} }()
	<-lead.started
	<-joined
	others := []*countingReader{{r: strings.NewReader("x")}, {r: strings.NewReader("y")}}
	var otherOpens atomic.Int32
	res := make(chan result, 2)
	for _, cr := range others {
		go func() {
			r, err := s.IngestFrom(context.Background(), sourceOf(&otherOpens, cr), spec())
			res <- result{r, err}
		}()
	}
	<-joined
	<-joined
	cancel1()
	var r1 result
	within(t, 10*time.Second, "the cancelled waiter", func() { r1 = <-res1 })
	if !errors.Is(r1.err, context.Canceled) {
		t.Fatalf("cancelled waiter: %v, want context.Canceled", r1.err)
	}
	close(lead.release)
	var got []*Receipt
	for i := 0; i < 2; i++ {
		var r result
		within(t, 10*time.Second, "a waiter", func() { r = <-res })
		if r.err != nil {
			t.Fatalf("waiter %d: %v", i, r.err)
		}
		got = append(got, r.r)
	}
	if got[0].Publication.Descriptor.Digest != got[1].Publication.Descriptor.Digest {
		t.Error("waiters got different digests")
	}
	if got[0].Publication.ID == got[1].Publication.ID {
		t.Error("waiters share one publication")
	}
	for _, cr := range others {
		if n := cr.reads.Load(); n != 0 {
			t.Errorf("a waiter's own source was read %d times", n)
		}
	}
	if n, m := leadOpens.Load(), otherOpens.Load(); n != 1 || m != 0 {
		t.Errorf("Source calls: leader %d, others %d; want 1 and 0", n, m)
	}
	if u := s.Usage(); u.Objects != 1 || u.Publications != 2 {
		t.Errorf("usage = %+v, want 1 object and 2 publications", u)
	}
}
