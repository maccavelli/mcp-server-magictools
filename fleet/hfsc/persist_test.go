package hfsc

import (
	"bytes"
	"context"
	"sync/atomic"
	"testing"
)

// TestRetriedIngestAfterSweepUnlock (row S15; Phase P2 step 0 of the 0044
// PLAN): an identical Ingest retried after the sweep has unindexed an object
// and released the store lock commits a new record and writes its own part
// digests. The sweep must not remove those afterwards, so that Ingest, every
// later identical Ingest, and a read of the object all succeed.
func TestRetriedIngestAfterSweepUnlock(t *testing.T) {
	data := []byte("retried after the unlock")
	var s *Store
	var armed atomic.Bool
	var inner *Receipt
	var innerErr error
	s, env := newTestStore(t, func(e *storeEnv) {
		e.hooks.afterUnindex = func() {
			if armed.CompareAndSwap(true, false) {
				inner, innerErr = s.Ingest(context.Background(), bytes.NewReader(data), textSpec(t))
			}
		}
	})
	expireAndArm(t, s, env, data)
	armed.Store(true)
	s.sweep(256)
	if armed.Load() {
		t.Fatal("the sweep did not reach the window after its unlock")
	}
	if innerErr != nil {
		t.Fatalf("the Ingest retried after the unlock: %v", innerErr)
	}
	if inner.Deduplicated {
		t.Fatal("the Ingest retried after the unlock deduplicated against the removed object")
	}
	for i := range 2 {
		if _, err := s.Ingest(context.Background(), bytes.NewReader(data), textSpec(t)); err != nil {
			t.Fatalf("identical Ingest %d after the sweep: %v", i+1, err)
		}
	}
	assertReadable(t, s, data)
}
