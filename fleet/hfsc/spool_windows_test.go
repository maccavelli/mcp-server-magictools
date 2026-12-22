package hfsc

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"syscall"
	"testing"
)

// TestSpoolHeldByProducerCounted (row G29, native Windows): a spool file whose
// producer still holds it without FILE_SHARE_DELETE cannot be removed when
// the upload is aborted; it stays counted in the staging pool, a sweep with
// the handle open keeps it, and a sweep after the handle closes removes it
// and releases the count.
func TestSpoolHeldByProducerCounted(t *testing.T) {
	s, _ := spoolStore(t, nil)
	sp, err := s.CreateSpool(context.Background(), videoSpec(t, 0))
	if err != nil {
		t.Fatalf("CreateSpool: %v", err)
	}
	path := sp.Path()
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	// As Go's os.OpenFile does: shared for read and write, not for delete.
	h, err := syscall.CreateFile(p, syscall.GENERIC_WRITE, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE, nil,
		syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		t.Fatalf("producer open: %v", err)
	}
	producer := os.NewFile(uintptr(h), path)
	held := true
	defer func() {
		if held {
			_ = producer.Close()
		}
	}()
	data := pattern(5000, 8)
	if _, err := producer.Write(data); err != nil {
		t.Fatalf("producer write: %v", err)
	}
	if err := sp.Abort(context.Background()); err != nil {
		t.Fatalf("Abort: %v", err)
	}
	for _, when := range []string{"after Abort", "after a sweep with the handle open"} {
		if when != "after Abort" {
			s.sweep(256)
		}
		if _, err := os.Lstat(path); err != nil {
			t.Fatalf("%s: the held spool file is gone (%v); the producer's handle did not block the remove", when, err)
		}
		if got := s.Usage().Staging; got != int64(len(data)) {
			t.Fatalf("%s: staging = %d, want the held file's %d bytes counted", when, got, len(data))
		}
	}
	if err := producer.Close(); err != nil {
		t.Fatal(err)
	}
	held = false
	s.sweep(256)
	if _, err := os.Lstat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("the spool file was not removed by a sweep after its producer closed it: %v", err)
	}
	if got := s.Usage().Staging; got != 0 {
		t.Errorf("staging after the held file was removed = %d, want 0", got)
	}
}
