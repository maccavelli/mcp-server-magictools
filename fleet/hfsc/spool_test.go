package hfsc

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

const spoolPart = 64 << 10

// spoolStore is a Store whose part size is 64 KiB, so a few hundred KiB spans
// several parts.
func spoolStore(t *testing.T, mod func(*storeEnv)) (*Store, *storeEnv) {
	t.Helper()
	return newTestStore(t, func(e *storeEnv) {
		e.opts.PartSize = spoolPart
		if mod != nil {
			mod(e)
		}
	})
}

func videoSpec(t *testing.T, size int64) IngestSpec {
	return IngestSpec{Name: "clip.mp4", MediaType: "video/mp4", Size: size, OperationKey: newOpKey(t), Audience: "aud-a"}
}

func pattern(n int, seed byte) []byte {
	b := make([]byte, n)
	for i := range b {
		b[i] = seed + byte(i%251)
	}
	return b
}

func digestOf(b []byte) Digest {
	sum := sha256.Sum256(b)
	return Digest("sha256:" + hex.EncodeToString(sum[:]))
}

// produce writes data to a spool path as a producer does: opened write-only
// without create, written sequentially, closed.
func produce(t *testing.T, path string, data []byte) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		t.Fatalf("producer open: %v", err)
	}
	if _, err := f.Write(data); err != nil {
		t.Fatalf("producer write: %v", err)
	}
	if err := f.Close(); err != nil {
		t.Fatalf("producer close: %v", err)
	}
}

func readObject(t *testing.T, s *Store, id PublicationID) ([]byte, error) {
	t.Helper()
	o, err := s.Open(context.Background(), id)
	if err != nil {
		return nil, err
	}
	defer o.Close()
	return io.ReadAll(o)
}

// TestCreateSpoolConfined (row G19): the spool file is the instance's
// staging/<id>.spool, created before any producer write with mode 0600, and
// Abort removes it and frees the operation key.
func TestCreateSpoolConfined(t *testing.T) {
	s, _ := spoolStore(t, nil)
	spec := videoSpec(t, 1000)
	sp, err := s.CreateSpool(context.Background(), spec)
	if err != nil {
		t.Fatalf("CreateSpool: %v", err)
	}
	path := sp.Path()
	staging := filepath.Join(filepath.Dir(s.RunDir()), "staging")
	if filepath.Dir(path) != staging || filepath.Ext(path) != ".spool" {
		t.Fatalf("spool path %q is not <instance>/staging/<id>.spool", path)
	}
	fi, err := os.Lstat(path)
	if err != nil || !fi.Mode().IsRegular() {
		t.Fatalf("spool file missing or not regular before any write: %v", err)
	}
	if runtime.GOOS != "windows" && fi.Mode().Perm() != 0o600 {
		t.Errorf("spool file mode %o, want 0600", fi.Mode().Perm())
	}
	if f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600); err == nil {
		_ = f.Close()
		t.Fatal("the spool file could be created again")
	}
	if err := sp.Abort(context.Background()); err != nil {
		t.Fatalf("Abort: %v", err)
	}
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("spool file left after Abort: %v", err)
	}
	if got := s.Usage().Staging; got != 0 {
		t.Errorf("staging reservation after Abort = %d, want 0", got)
	}
	again, err := s.CreateSpool(context.Background(), spec)
	if err != nil {
		t.Fatalf("CreateSpool with the aborted key: %v", err)
	}
	_ = again.Close()
}

// TestSpoolCopyVerifies (row T2): Commit copies the spool file from the
// engine's own descriptor while hashing, writes .parts at the store's part
// size, and the object reads back exactly.
func TestSpoolCopyVerifies(t *testing.T) {
	s, _ := spoolStore(t, nil)
	data := pattern(3*spoolPart+1234, 7)
	sp, err := s.CreateSpool(context.Background(), videoSpec(t, int64(len(data))))
	if err != nil {
		t.Fatalf("CreateSpool: %v", err)
	}
	produce(t, sp.Path(), data)
	r, err := sp.Commit(context.Background(), int64(len(data)), digestOf(data))
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if r.Publication.Descriptor.Digest != digestOf(data) || r.Publication.Descriptor.Size != int64(len(data)) {
		t.Fatalf("receipt %v, want the producer's digest and size", r.Publication.Descriptor)
	}
	var pr partsRec
	if err := readJSON(s.r, partsRel(digestOf(data)), &pr, 1<<20); err != nil {
		t.Fatalf(".parts not written: %v", err)
	}
	if pr.PartSize != spoolPart || len(pr.Parts) != 4 {
		t.Fatalf(".parts = %d parts at %d, want 4 at %d", len(pr.Parts), pr.PartSize, spoolPart)
	}
	for i := range pr.Parts {
		end := min((i+1)*spoolPart, len(data))
		sum := sha256.Sum256(data[i*spoolPart : end])
		if pr.Parts[i] != hex.EncodeToString(sum[:]) {
			t.Errorf("part %d digest differs", i)
		}
	}
	got, err := readObject(t, s, r.Publication.ID)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("object read back (%d bytes, %v) differs from the spool bytes", len(got), err)
	}
	if _, err := os.Lstat(sp.Path()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("spool file left after Commit: %v", err)
	}
	if got := s.Usage().Staging; got != 0 {
		t.Errorf("staging reservation after Commit = %d, want 0", got)
	}
}

// TestSpoolLateWriteIgnored (row T3): a producer that writes after Commit
// changes no committed byte: through a handle it kept open (Linux, macOS),
// the write lands in the removed spool file; through the path, there is no
// file to open.
func TestSpoolLateWriteIgnored(t *testing.T) {
	s, _ := spoolStore(t, nil)
	data := pattern(2*spoolPart, 3)
	sp, err := s.CreateSpool(context.Background(), videoSpec(t, int64(len(data))))
	if err != nil {
		t.Fatalf("CreateSpool: %v", err)
	}
	var kept *os.File
	if runtime.GOOS == "windows" {
		produce(t, sp.Path(), data)
	} else {
		kept, err = os.OpenFile(sp.Path(), os.O_WRONLY, 0)
		if err != nil {
			t.Fatal(err)
		}
		defer kept.Close()
		if _, err := kept.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	r, err := sp.Commit(context.Background(), int64(len(data)), digestOf(data))
	if err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if kept != nil {
		if _, err := kept.WriteAt(bytes.Repeat([]byte{0xee}, 512), 100); err != nil {
			t.Fatalf("late write through the kept handle: %v", err)
		}
	}
	if f, err := os.OpenFile(sp.Path(), os.O_WRONLY, 0); err == nil {
		_, _ = f.WriteAt([]byte("late"), 0)
		_ = f.Close()
		t.Error("the spool path still opened after Commit")
	}
	got, err := readObject(t, s, r.Publication.ID)
	if err != nil || !bytes.Equal(got, data) {
		t.Fatalf("committed object changed by a late write (%d bytes, %v)", len(got), err)
	}
}

// TestSpoolCommitHonoursContext (row G30): a context that ends during the
// spool copy stops it before the file's end; Commit returns the context's
// error, and the upload is aborted with nothing committed or held.
func TestSpoolCommitHonoursContext(t *testing.T) {
	const chunks = 8 // the copy reads 32 KiB at a time
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	writes := 0
	s, _ := spoolStore(t, func(e *storeEnv) {
		e.hooks.write = func([]byte) error {
			writes++
			cancel()
			return nil
		}
	})
	data := pattern(chunks*32<<10, 6)
	sp, err := s.CreateSpool(ctx, videoSpec(t, int64(len(data))))
	if err != nil {
		t.Fatalf("CreateSpool: %v", err)
	}
	produce(t, sp.Path(), data)
	if _, err := sp.Commit(ctx, int64(len(data)), digestOf(data)); !errors.Is(err, context.Canceled) {
		t.Fatalf("Commit with its context cancelled during the copy = %v, want context.Canceled", err)
	}
	if writes >= chunks {
		t.Errorf("the copy made %d of %d staging writes after its context ended", writes, chunks)
	}
	if u := s.Usage(); u.Objects != 0 || u.Publications != 0 || u.Staging != 0 || u.Uploads != 0 {
		t.Errorf("usage after a cancelled spool commit = %+v, want nothing committed or held", u)
	}
	if _, err := os.Lstat(sp.Path()); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("spool file left after a cancelled Commit: %v", err)
	}
}

// TestSpoolDoubleReservation (row T14): a spool reserves twice its size in
// the staging pool (twice the class MaxSize when the size is unknown), is
// refused busy when only one size fits, and releases all of it at commit.
func TestSpoolDoubleReservation(t *testing.T) {
	s, _ := spoolStore(t, nil)
	const size = 300_000
	sp, err := s.CreateSpool(context.Background(), videoSpec(t, size))
	if err != nil {
		t.Fatalf("CreateSpool: %v", err)
	}
	if got := s.Usage().Staging; got != 2*size {
		t.Errorf("staging reservation = %d, want %d", got, 2*size)
	}
	data := pattern(size, 1)
	produce(t, sp.Path(), data)
	if _, err := sp.Commit(context.Background(), size, digestOf(data)); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if got := s.Usage().Staging; got != 0 {
		t.Errorf("staging reservation after Commit = %d, want 0", got)
	}
	unknown, err := s.CreateSpool(context.Background(), videoSpec(t, 0))
	if err != nil {
		t.Fatalf("CreateSpool, unknown size: %v", err)
	}
	if got, want := s.Usage().Staging, 2*s.policies[ClassVideo].MaxSize; got != want {
		t.Errorf("staging reservation, unknown size = %d, want %d", got, want)
	}
	_ = unknown.Close()

	q := DefaultQuota()
	q.Staging = 3 * size / 2
	tight, _ := spoolStore(t, func(e *storeEnv) { e.opts.Quota = &q })
	if _, err := tight.CreateSpool(context.Background(), videoSpec(t, size)); !errors.Is(err, ErrBusy) {
		t.Fatalf("CreateSpool with room for one size only = %v, want ErrBusy", err)
	}
	if _, err := tight.Create(context.Background(), videoSpec(t, size)); err != nil {
		t.Fatalf("Create with room for one size: %v", err)
	}
}

// TestSpoolPathSwapIgnored (row T18): a producer that replaces the spool path
// (a symbolic link to another file on Linux and macOS, a new file created at
// the removed path on Windows) wrote to another inode; Commit reads only the engine's descriptor,
// so it fails the size or digest check and no byte of the other file is
// committed.
func TestSpoolPathSwapIgnored(t *testing.T) {
	s, _ := spoolStore(t, nil)
	other := pattern(spoolPart+99, 42)
	sp, err := s.CreateSpool(context.Background(), videoSpec(t, int64(len(other))))
	if err != nil {
		t.Fatalf("CreateSpool: %v", err)
	}
	outside := filepath.Join(t.TempDir(), "other.bin")
	if err := os.WriteFile(outside, other, 0o600); err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		// Windows refuses a rename over a file the engine holds open, so the
		// producer swaps by removing the path and creating a new file there.
		if err := os.Remove(sp.Path()); err != nil {
			t.Fatalf("remove the open spool path: %v", err)
		}
		if err := os.WriteFile(sp.Path(), other, 0o600); err != nil {
			t.Fatalf("create a new file at the spool path: %v", err)
		}
	} else {
		if err := os.Remove(sp.Path()); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, sp.Path()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := sp.Commit(context.Background(), int64(len(other)), digestOf(other)); err == nil {
		t.Fatal("Commit accepted the bytes of a swapped path")
	}
	for p, err := range s.All(context.Background()) {
		if err != nil {
			t.Fatal(err)
		}
		if p.Descriptor.Digest == digestOf(other) {
			t.Fatal("the swapped file's bytes were published")
		}
	}
	if got := s.Usage().Staging; got != 0 {
		t.Errorf("staging reservation after a refused Commit = %d, want 0", got)
	}
}
