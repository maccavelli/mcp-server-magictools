//go:build unix

package hfsc

import (
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
)

// TestRemoveErrorKeepsCharge (row R9): an object delete that fails with an
// error other than absence (EACCES here, from a fan directory without write
// permission) keeps the index entry and the quota charge; a later sweep
// removes the object once the delete can succeed.
func TestRemoveErrorKeepsCharge(t *testing.T) {
	var armed atomic.Bool
	var fan string
	s, env := newTestStore(t, func(e *storeEnv) {
		e.hooks.beforeRemove = func(path string) {
			if armed.CompareAndSwap(true, false) {
				fan = filepath.Dir(path)
				if err := os.Chmod(fan, 0o500); err != nil {
					t.Error(err)
				}
			}
		}
	})
	data := []byte("undeletable for now")
	spec := textSpec(t)
	spec.TTL = time.Minute
	r := ingest(t, s, data, spec)
	obj := objectFile(s, r.Publication.Descriptor.Digest)
	env.clock.advance(2 * time.Minute)
	armed.Store(true)
	s.sweep(256)
	if fan == "" {
		t.Fatal("the sweep did not reach the removal")
	}
	t.Cleanup(func() { _ = os.Chmod(fan, 0o700) })
	if _, err := os.Lstat(obj); err != nil {
		t.Fatalf("precondition: the delete was meant to fail, but the object is gone: %v", err)
	}
	if u := s.Usage(); u.Objects != 1 || u.Committed != int64(len(data)) {
		t.Fatalf("usage after a failed delete = %+v, want the object indexed and its %d bytes charged", u, len(data))
	}
	if err := os.Chmod(fan, 0o700); err != nil {
		t.Fatal(err)
	}
	s.sweep(256)
	if _, err := os.Lstat(obj); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("a later sweep did not remove the object: %v", err)
	}
	if u := s.Usage(); u.Objects != 0 || u.Committed != 0 {
		t.Fatalf("usage after the retry = %+v, want nothing held", u)
	}
}
