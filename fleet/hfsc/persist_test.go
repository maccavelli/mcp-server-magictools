package hfsc

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"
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

// recordField returns one JSON field of a publication record as it is
// written (pubRec's own encoding), or "" when the record omits it.
func recordField(t *testing.T, p *pubRec, key string) string {
	t.Helper()
	b, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	v, _ := m[key].(string)
	return v
}

// diskField returns one JSON field of the publication record on disk, or ""
// when the record omits it.
func diskField(t *testing.T, s *Store, id PublicationID, key string) string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(s.instDir, filepath.FromSlash(pubRel(id))))
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	v, _ := m[key].(string)
	return v
}

// TestDerivedRecordCarriesSource (row G83): a derived publication's record
// carries the publication it came from as source: a view made by Derive names
// the publication asked for, and a Publish with DerivedFrom (row G75) names the
// publication sourceOf chose. The link is on disk and survives a reopen; a
// publication that is not derived carries none.
func TestDerivedRecordCarriesSource(t *testing.T) {
	ctx := context.Background()
	s, env := deriveStore(t, newCountingDeriver(), nil)
	src := ingest(t, s, bytes.Repeat([]byte("pixels"), 100), pngSpec(t))
	view, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	other := ingest(t, s, bytes.Repeat([]byte("other"), 100), pngSpec(t))
	g75, err := s.Publish(ctx, other.Publication.Descriptor.Digest, PublishSpec{
		TTL: 10 * time.Minute, DerivedFrom: src.Publication.Descriptor.Digest})
	if err != nil {
		t.Fatalf("Publish with DerivedFrom: %v", err)
	}
	want := map[PublicationID]string{view.ID: string(src.Publication.ID), g75.ID: string(src.Publication.ID),
		src.Publication.ID: ""}
	for id, w := range want {
		if got := diskField(t, s, id, "source"); got != w {
			t.Errorf("FAIL the record of %s on disk: source %q, want %q", id, got, w)
		}
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	s2 := reopen(t, env, s.instID)
	for id, w := range want {
		s2.mu.Lock()
		p := s2.pubs[id]
		s2.mu.Unlock()
		if p == nil {
			t.Errorf("FAIL %s is not indexed after the reopen", id)
			continue
		}
		if got := recordField(t, p, "source"); got != w {
			t.Errorf("FAIL after the reopen, %s: source %q, want %q", id, got, w)
		}
		if _, err := s2.Stat(ctx, id); err != nil {
			t.Errorf("FAIL after the reopen, Stat(%s): %v", id, err)
		}
	}
}

// TestLegacyDerivedRecordFailsClosed (row G83): a derived record written
// before the source link (fleet/v0.3.0: derivedFrom and no source) fails
// closed: Open, Stat and Extend are ErrUnavailable, and the record is not
// rewritten. Its source publication, which is not derived, stays readable.
func TestLegacyDerivedRecordFailsClosed(t *testing.T) {
	ctx := context.Background()
	s, env := deriveStore(t, newCountingDeriver(), nil)
	src := ingest(t, s, bytes.Repeat([]byte("pixels"), 100), pngSpec(t))
	view, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{})
	if err != nil {
		t.Fatalf("Derive: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(s.instDir, filepath.FromSlash(pubRel(view.ID)))
	stripJSON(t, file, "source")
	before, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var legacy map[string]any
	if err := json.Unmarshal(before, &legacy); err != nil {
		t.Fatal(err)
	}
	if legacy["derivedFrom"] != string(src.Publication.Descriptor.Digest) || legacy["source"] != nil {
		t.Fatalf("the hand-written record is not a v0.3.0 derived record: %s", before)
	}
	s2 := reopen(t, env, s.instID)
	if o, err := s2.Open(ctx, view.ID); !errors.Is(err, ErrUnavailable) {
		if o != nil {
			_ = o.Close()
		}
		t.Errorf("FAIL Open of a legacy derived record = %v, want ErrUnavailable", err)
	}
	if _, err := s2.Stat(ctx, view.ID); !errors.Is(err, ErrUnavailable) {
		t.Errorf("FAIL Stat of a legacy derived record = %v, want ErrUnavailable", err)
	}
	if _, err := s2.Extend(ctx, view.ID, env.clock.now().Add(time.Hour)); !errors.Is(err, ErrUnavailable) {
		t.Errorf("FAIL Extend of a legacy derived record = %v, want ErrUnavailable", err)
	}
	if after, err := os.ReadFile(file); err != nil || !bytes.Equal(after, before) {
		t.Errorf("FAIL the legacy record was rewritten (err %v)", err)
	}
	if _, err := s2.Stat(ctx, src.Publication.ID); err != nil {
		t.Errorf("FAIL the source, not derived, after the reopen: %v", err)
	}
}
