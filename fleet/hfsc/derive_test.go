package hfsc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"path/filepath"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// countingDeriver is a test Deriver: for an image source it lists "thumb",
// "small" and "slow" (which waits on hold inside Derive); for a video,
// "keyframes-4". Its view is a PNG-typed object of a fixed prefix plus the
// preset.
type countingDeriver struct {
	calls   atomic.Int32
	entered chan struct{}
	hold    chan struct{}
}

func newCountingDeriver() *countingDeriver {
	return &countingDeriver{entered: make(chan struct{}, 1), hold: make(chan struct{})}
}

func (d *countingDeriver) Presets(class MediaClass) []string {
	switch class {
	case ClassImage:
		return []string{"thumb", "small", "slow"}
	case ClassVideo:
		return []string{"keyframes-4"}
	}
	return nil
}

func (d *countingDeriver) Derive(_ context.Context, src Object, preset string) (io.ReadCloser, IngestSpec, error) {
	d.calls.Add(1)
	if preset == "slow" {
		d.entered <- struct{}{}
		<-d.hold
	}
	head := make([]byte, 4)
	if _, err := src.ReadAt(head, 0); err != nil {
		return nil, IngestSpec{}, err
	}
	view := append([]byte("view:"+preset+":"), head...)
	return io.NopCloser(bytes.NewReader(view)), IngestSpec{MediaType: "image/png"}, nil
}

// eventLog collects observer events in delivery order.
type eventLog struct {
	mu  sync.Mutex
	evs []Event
}

func (l *eventLog) add(ev Event) {
	l.mu.Lock()
	l.evs = append(l.evs, ev)
	l.mu.Unlock()
}

func (l *eventLog) count(kind EventKind) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	n := 0
	for _, ev := range l.evs {
		if ev.Kind == kind {
			n++
		}
	}
	return n
}

// waitFor waits until the log holds n events of kind; the bound detects a
// hang, it never measures timing.
func (l *eventLog) waitFor(t *testing.T, kind EventKind, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for l.count(kind) < n {
		if time.Now().After(deadline) {
			t.Fatalf("%d %s events never arrived (have %d)", n, kind, l.count(kind))
		}
		time.Sleep(5 * time.Millisecond)
	}
}

func deriveStore(t *testing.T, d Deriver, log *eventLog) (*Store, *storeEnv) {
	return newTestStore(t, func(e *storeEnv) {
		e.opts.Derivers = []Deriver{d}
		if log != nil {
			e.opts.Observer = log.add
		}
	})
}

func pngSpec(t *testing.T) IngestSpec {
	return IngestSpec{Name: "a.png", MediaType: "image/png", OperationKey: newOpKey(t), Audience: "aud-a"}
}

// TestStoreDerive (rows G46, X7): Derive derives once per (digest, preset),
// republishes a cached view without deriving, refuses an unlisted preset with
// ErrInvalid and a second derivation while one runs with ErrBusy, charges the
// view to the source's class pool, and emits one EventDerived per derivation.
func TestStoreDerive(t *testing.T) {
	ctx := context.Background()
	t.Run("cache_and_events", func(t *testing.T) {
		d, log := newCountingDeriver(), &eventLog{}
		s, _ := deriveStore(t, d, log)
		src := ingest(t, s, []byte("PNGSOURCE"), pngSpec(t))
		v1, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Derive: %v", err)
		}
		if v1.Descriptor.DerivedFrom != src.Publication.Descriptor.Digest || v1.Descriptor.MediaType != "image/png" {
			t.Fatalf("view: derived from %q, type %q", v1.Descriptor.DerivedFrom, v1.Descriptor.MediaType)
		}
		v2, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("second Derive: %v", err)
		}
		if d.calls.Load() != 1 || v2.Descriptor.Digest != v1.Descriptor.Digest || v2.ID == v1.ID {
			t.Fatalf("cached view: deriver calls %d, digests %q/%q, ids equal %v", d.calls.Load(), v1.Descriptor.Digest, v2.Descriptor.Digest, v2.ID == v1.ID)
		}
		v3, err := s.Derive(ctx, src.Publication.ID, "small", PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Derive small: %v", err)
		}
		if d.calls.Load() != 2 || v3.Descriptor.Digest == v1.Descriptor.Digest {
			t.Fatalf("a second preset of the same source: deriver calls %d, same digest %v", d.calls.Load(), v3.Descriptor.Digest == v1.Descriptor.Digest)
		}
		// Events are delivered in order: once this ingest's commit is seen,
		// every earlier EventDerived has been delivered.
		ingest(t, s, []byte("sentinel"), textSpec(t))
		log.waitFor(t, EventCommitted, 2)
		if n := log.count(EventDerived); n != 2 {
			t.Fatalf("EventDerived %d times, want 2 (one per derivation)", n)
		}
	})
	t.Run("unlisted_preset", func(t *testing.T) {
		d := newCountingDeriver()
		s, _ := deriveStore(t, d, nil)
		src := ingest(t, s, []byte("PNGSOURCE"), pngSpec(t))
		_, err := s.Derive(ctx, src.Publication.ID, "keyframes-4", PublishSpec{Audience: "aud-a"})
		if !errors.Is(err, ErrInvalid) || d.calls.Load() != 0 {
			t.Fatalf("unlisted preset: %v, deriver calls %d; want ErrInvalid and none", err, d.calls.Load())
		}
	})
	t.Run("one_at_a_time", func(t *testing.T) {
		d := newCountingDeriver()
		s, _ := deriveStore(t, d, nil)
		src := ingest(t, s, []byte("PNGSOURCE"), pngSpec(t))
		done := make(chan error, 1)
		go func() {
			_, err := s.Derive(ctx, src.Publication.ID, "slow", PublishSpec{Audience: "aud-a"})
			done <- err
		}()
		<-d.entered
		_, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{Audience: "aud-a"})
		wantCode(t, err, ErrBusy, CodeBusy)
		close(d.hold)
		if err := <-done; err != nil {
			t.Fatalf("the held derivation: %v", err)
		}
		if _, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{Audience: "aud-a"}); err != nil {
			t.Fatalf("Derive after the first finished: %v", err)
		}
	})
	t.Run("source_pool_charged", func(t *testing.T) {
		d := newCountingDeriver()
		s, _ := deriveStore(t, d, nil)
		data := []byte("MP4SOURCEBYTES")
		src := ingest(t, s, data, IngestSpec{Name: "c.mp4", MediaType: "video/mp4", OperationKey: newOpKey(t), Audience: "aud-a"})
		v, err := s.Derive(ctx, src.Publication.ID, "keyframes-4", PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Derive: %v", err)
		}
		wantPools(t, s, int64(len(data))+v.Descriptor.Size, 0)
	})
}

// TestDeriveAdmitsInSourcePool (row G51, record pass 25): admission checks the
// pool the view is charged to, its source's, not its own class's. With the
// image pool full, an image ingest is refused, and a PNG-typed view of a video
// is still admitted and charged to video.
func TestDeriveAdmitsInSourcePool(t *testing.T) {
	ctx := context.Background()
	full := []byte("PNGSOURCEPNGSRC!")
	s, _ := newTestStore(t, func(e *storeEnv) {
		q := DefaultQuota()
		q.Image, q.PerAudiencePercent = int64(len(full)), 100
		e.opts.Quota = &q
		e.opts.Derivers = []Deriver{newCountingDeriver()}
	})
	ingest(t, s, full, pngSpec(t))
	if _, err := s.Ingest(ctx, bytes.NewReader([]byte("x")), pngSpec(t)); codeOf(err) != CodeQuotaExceeded {
		t.Fatalf("an image ingest into the full image pool: %v; want quota_exceeded (the test proves nothing otherwise)", err)
	}
	data := []byte("MP4SOURCEBYTES")
	src := ingest(t, s, data, IngestSpec{Name: "c.mp4", MediaType: "video/mp4", OperationKey: newOpKey(t), Audience: "aud-a"})
	v, err := s.Derive(ctx, src.Publication.ID, "keyframes-4", PublishSpec{Audience: "aud-a"})
	if err != nil {
		t.Fatalf("a view of a video with the image pool full: %v; want it admitted against the video pool", err)
	}
	wantPools(t, s, int64(len(data))+v.Descriptor.Size, int64(len(full)))
}

// TestDeriveSourceRevokedMidway (row G54): the source is revoked while the
// deriver runs, so the view's publication fails; the view's object is removed
// and its charge returned at once, before any sweep.
func TestDeriveSourceRevokedMidway(t *testing.T) {
	ctx := context.Background()
	d := newCountingDeriver()
	s, _ := deriveStore(t, d, nil)
	data := []byte("PNGSOURCE")
	src := ingest(t, s, data, pngSpec(t))
	done := make(chan error, 1)
	go func() {
		_, err := s.Derive(ctx, src.Publication.ID, "slow", PublishSpec{Audience: "aud-a"})
		done <- err
	}()
	<-d.entered
	if err := s.Revoke(ctx, src.Publication.ID); err != nil {
		t.Fatalf("Revoke: %v", err)
	}
	close(d.hold)
	err := <-done
	wantCode(t, err, ErrUnavailable, CodeUnavailable)
	wantPools(t, s, 0, int64(len(data)))
	s.mu.Lock()
	n, views := len(s.objects), len(s.views)
	s.mu.Unlock()
	if n != 1 || views != 0 {
		t.Fatalf("after the failed publication: %d objects, %d cached views; want only the source and none", n, views)
	}
}

// wantPools checks the video and image pools' charges.
func wantPools(t *testing.T, s *Store, video, image int64) {
	t.Helper()
	s.mu.Lock()
	gotV, gotI := s.pools[poolVideo], s.pools[poolImage]
	s.mu.Unlock()
	if gotV != video || gotI != image {
		t.Fatalf("pools: video %d, image %d; want %d, %d", gotV, gotI, video, image)
	}
}

// TestDerivedViewKeepsPoolAfterReopen (row G51): a view of a video stays
// charged to the video pool after a restart; a publication record with no
// pool, written before G51, is charged by its class.
func TestDerivedViewKeepsPoolAfterReopen(t *testing.T) {
	ctx := context.Background()
	t.Run("view_of_video", func(t *testing.T) {
		s, env := deriveStore(t, newCountingDeriver(), nil)
		data := []byte("MP4SOURCEBYTES")
		src := ingest(t, s, data, IngestSpec{Name: "c.mp4", MediaType: "video/mp4", OperationKey: newOpKey(t), Audience: "aud-a"})
		v, err := s.Derive(ctx, src.Publication.ID, "keyframes-4", PublishSpec{Audience: "aud-a"})
		if err != nil {
			t.Fatalf("Derive: %v", err)
		}
		want := int64(len(data)) + v.Descriptor.Size
		wantPools(t, s, want, 0)
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		wantPools(t, reopen(t, env, s.instID), want, 0)
	})
	t.Run("record_without_pool", func(t *testing.T) {
		s, env := newTestStore(t, nil)
		data := []byte("PNGSOURCE")
		r := ingest(t, s, data, pngSpec(t))
		if err := s.Close(); err != nil {
			t.Fatal(err)
		}
		stripJSON(t, filepath.Join(s.instDir, filepath.FromSlash(pubRel(r.Publication.ID))), "pool")
		s2 := reopen(t, env, s.instID)
		wantPools(t, s2, 0, int64(len(data)))
		s2.mu.Lock()
		keys := make([]string, 0, len(s2.pools))
		for k, v := range s2.pools {
			if v != 0 {
				keys = append(keys, k)
			}
		}
		s2.mu.Unlock()
		if !slices.Equal(keys, []string{poolImage}) {
			t.Fatalf("charged pools %v, want only image", keys)
		}
	})
}
