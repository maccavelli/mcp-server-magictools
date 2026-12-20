package hfsc

import (
	"context"
	"errors"
	"os"
	"syscall"
	"testing"
	"time"
)

// pendingRemovals counts objects whose delete a sharing violation deferred.
func (s *Store) pendingRemovals() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, o := range s.objects {
		if o.pendingRemove {
			n++
		}
	}
	return n
}

// TestWindowsNative (row L5, P1's half, native Windows; amended 2026-12-20):
// committed objects carry the read-only attribute; an object is never removed
// while a live lease holds it; once the lease has ended, removal succeeds even
// with the lease's handle still open, because Go 1.27.5's os.Root opens files
// with FILE_SHARE_DELETE and deletes with POSIX semantics
// (internal/syscall/windows/at_windows.go:156,213,366-378); a delete that
// meets a real sharing violation (a foreign handle opened without
// FILE_SHARE_DELETE, set up in the beforeRemove hook) is retried by a later
// sweep, not lost; the attribute is cleared before removal.
func TestWindowsNative(t *testing.T) {
	isolateEnv(t)
	var cleared []string
	var foreign syscall.Handle
	holdOnce := false
	s, env := newTestStore(t, func(e *storeEnv) {
		e.hooks.beforeRemove = func(path string) {
			p, err := syscall.UTF16PtrFromString(path)
			if err != nil {
				return
			}
			attrs, err := syscall.GetFileAttributes(p)
			if err == nil && attrs&syscall.FILE_ATTRIBUTE_READONLY == 0 {
				cleared = append(cleared, path)
			}
			if holdOnce {
				holdOnce = false
				h, err := syscall.CreateFile(p, syscall.GENERIC_READ, syscall.FILE_SHARE_READ|syscall.FILE_SHARE_WRITE,
					nil, syscall.OPEN_EXISTING, syscall.FILE_ATTRIBUTE_NORMAL, 0)
				if err == nil {
					foreign = h
				}
			}
		}
	})
	spec := textSpec(t)
	spec.TTL = time.Minute
	r := ingest(t, s, []byte("windows object"), spec)
	path := objectFile(s, r.Publication.Descriptor.Digest)
	p, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		t.Fatal(err)
	}
	attrs, err := syscall.GetFileAttributes(p)
	if err != nil {
		t.Fatal(err)
	}
	if attrs&syscall.FILE_ATTRIBUTE_READONLY == 0 {
		t.Fatal("a committed object lacks the read-only attribute")
	}
	o, err := s.Open(context.Background(), r.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	env.clock.advance(2 * time.Minute) // the publication has ended; the lease runs on
	s.sweep(256)
	if _, err := os.Lstat(path); err != nil {
		t.Fatalf("the object was removed while a live lease held it: %v", err)
	}
	env.clock.advance(4 * time.Minute) // the lease has ended; its handle is still open
	s.sweep(256)
	if _, err := os.Lstat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("the object was not removed after its lease ended with the handle open: %v", err)
	}
	o.Close()
	if len(cleared) == 0 || cleared[len(cleared)-1] != path {
		t.Errorf("the read-only attribute was not cleared before removal (cleared: %v)", cleared)
	}
	if u := s.Usage(); u.Objects != 0 || u.Committed != 0 {
		t.Errorf("usage after removal = %+v", u)
	}

	// The retry path: a foreign handle without FILE_SHARE_DELETE makes the
	// delete fail with a sharing violation; a later sweep removes the object.
	spec2 := textSpec(t)
	spec2.TTL = time.Minute
	r2 := ingest(t, s, []byte("second windows object"), spec2)
	path2 := objectFile(s, r2.Publication.Descriptor.Digest)
	holdOnce = true
	env.clock.advance(6 * time.Minute)
	s.sweep(256)
	if foreign == 0 {
		t.Fatal("the beforeRemove hook did not open the foreign handle")
	}
	if _, err := os.Lstat(path2); err != nil {
		t.Fatalf("the object vanished under a foreign handle: %v", err)
	}
	if s.pendingRemovals() == 0 {
		t.Fatal("the sweep did not keep the object for a retry after the sharing violation")
	}
	if err := syscall.CloseHandle(foreign); err != nil {
		t.Fatal(err)
	}
	s.sweep(256)
	if _, err := os.Lstat(path2); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("object not removed after the foreign handle closed: %v", err)
	}
	if s.pendingRemovals() != 0 {
		t.Error("a removed object is still pending")
	}
}
