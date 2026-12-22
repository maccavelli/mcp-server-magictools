package hfsc

import (
	"bytes"
	"context"
	"io"
	"os"
	"sync"
	"testing"
)

// TestDedupConcurrentCommits (row S18): two uploads of the same bytes commit
// at once. The first committer stops between its link and its .parts write and
// starts the second commit; it goes on only once the second waits for the
// digest's place lock, or has returned. Both commit: one object file, two
// publications, the second deduplicated. No wall-clock wait decides.
func TestDedupConcurrentCommits(t *testing.T) {
	s, env := newTestStore(t, nil)
	ctx := context.Background()
	data := bytes.Repeat([]byte("same bytes at once "), 4096)
	newUpload := func() Upload {
		u, err := s.Create(ctx, textSpec(t))
		if err != nil {
			t.Fatalf("Create: %v", err)
		}
		if _, err := u.Write(data); err != nil {
			t.Fatalf("Write: %v", err)
		}
		return u
	}
	first, second := newUpload(), newUpload()

	type result struct {
		r   *Receipt
		err error
	}
	secondDone := make(chan result, 1)
	waiting := make(chan struct{}, 1)
	var once sync.Once
	var returnedEarly bool
	env.hooks.placeWait = func() { waiting <- struct{}{} }
	env.hooks.placeLinked = func(dedup bool) {
		if dedup {
			return
		}
		once.Do(func() {
			go func() {
				r, err := second.Commit(ctx)
				secondDone <- result{r, err}
			}()
			select {
			case <-waiting:
			case res := <-secondDone:
				returnedEarly = true
				secondDone <- res
			}
		})
	}

	r1, err := first.Commit(ctx)
	if err != nil {
		t.Fatalf("first Commit: %v", err)
	}
	res := <-secondDone
	if res.err != nil {
		t.Fatalf("second Commit of the same bytes, made while the first was placing: %v", res.err)
	}
	if returnedEarly {
		t.Fatal("the second commit finished while the first held step 4, without waiting for its digest's place lock")
	}
	r2 := res.r
	if r1.Deduplicated || !r2.Deduplicated {
		t.Errorf("Deduplicated = %v then %v, want false then true", r1.Deduplicated, r2.Deduplicated)
	}
	if r1.Publication.Descriptor.Digest != r2.Publication.Descriptor.Digest || r1.Publication.ID == r2.Publication.ID {
		t.Errorf("receipts %+v and %+v, want one digest and two publications", r1.Publication, r2.Publication)
	}
	if _, err := os.Lstat(objectFile(s, r1.Publication.Descriptor.Digest)); err != nil {
		t.Errorf("object file: %v", err)
	}
	if u := s.Usage(); u.Objects != 1 || u.Publications != 2 || u.Committed != int64(len(data)) {
		t.Errorf("usage = %+v, want 1 object, 2 publications, %d bytes", u, len(data))
	}
	for _, r := range []*Receipt{r1, r2} {
		o, err := s.Open(ctx, r.Publication.ID)
		if err != nil {
			t.Fatalf("Open %s: %v", r.Publication.ID, err)
		}
		got, err := io.ReadAll(o)
		_ = o.Close()
		if err != nil || !bytes.Equal(got, data) {
			t.Fatalf("read back %d bytes, err %v; want the %d committed", len(got), err, len(data))
		}
	}
	s.placeMu.Lock()
	left := len(s.placing)
	s.placeMu.Unlock()
	if left != 0 {
		t.Errorf("%d place locks left after both commits, want 0", left)
	}
}
