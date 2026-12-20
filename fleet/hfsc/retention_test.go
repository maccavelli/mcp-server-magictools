package hfsc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"reflect"
	"strconv"
	"testing"
	"testing/synctest"
	"time"
)

// TestExpiredUnavailable (row R1, synctest): past ExpiresAt every new Stat,
// Open and FS open is unavailable.
func TestExpiredUnavailable(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		s, _ := newTestStore(t, func(e *storeEnv) { e.opts.Clock = nil })
		spec := textSpec(t)
		spec.TTL = time.Minute
		r := ingest(t, s, []byte("short-lived"), spec)
		if _, err := s.Stat(context.Background(), r.Publication.ID); err != nil {
			t.Fatalf("Stat before expiry: %v", err)
		}
		time.Sleep(61 * time.Second)
		if _, err := s.Stat(context.Background(), r.Publication.ID); !errors.Is(err, ErrUnavailable) {
			t.Errorf("Stat after expiry = %v, want ErrUnavailable", err)
		}
		if o, err := s.Open(context.Background(), r.Publication.ID); !errors.Is(err, ErrUnavailable) {
			if o != nil {
				o.Close()
			}
			t.Errorf("Open after expiry = %v, want ErrUnavailable", err)
		}
		if _, err := s.FS().Open(string(r.Publication.ID)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("FS open after expiry = %v, want fs.ErrNotExist", err)
		}
		s.Close()
	})
}

// TestLeaseOutlivesExpiryAndRevoke (row R2): a read in progress at expiry or
// revocation finishes within its lease, then closes.
func TestLeaseOutlivesExpiryAndRevoke(t *testing.T) {
	s, env := newTestStore(t, nil)
	spec := textSpec(t)
	spec.TTL = time.Minute
	r := ingest(t, s, []byte("0123456789abcdef"), spec)
	o, err := s.Open(context.Background(), r.Publication.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer o.Close()
	if err := s.Revoke(context.Background(), r.Publication.ID); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 4)
	if _, err := io.ReadFull(o, buf); err != nil {
		t.Fatalf("read after Revoke: %v", err)
	}
	if o2, err := s.Open(context.Background(), r.Publication.ID); !errors.Is(err, ErrUnavailable) {
		if o2 != nil {
			o2.Close()
		}
		t.Errorf("new Open after Revoke = %v, want ErrUnavailable", err)
	}
	env.clock.advance(2 * time.Minute)
	if _, err := io.ReadFull(o, buf); err != nil {
		t.Fatalf("read after expiry, within the lease: %v", err)
	}
	env.clock.advance(4 * time.Minute)
	if _, err := io.ReadFull(o, buf); !errors.Is(err, ErrExpired) {
		t.Errorf("read past the lease = %v, want ErrExpired", err)
	}
}

func smallQuota(mod func(q *Quota)) func(*storeEnv) {
	return func(e *storeEnv) {
		q := DefaultQuota()
		mod(&q)
		e.opts.Quota = &q
	}
}

// TestLazySweepWithoutRun (row R3): without Run, Create and Open sweep lazy
// batches of at most 16, so the TTL and the quotas still hold.
func TestLazySweepWithoutRun(t *testing.T) {
	s, env := newTestStore(t, smallQuota(func(q *Quota) {
		q.Other, q.Total, q.PerAudiencePercent = 200, 200, 100
	}))
	var ids []PublicationID
	for i := 0; i < 20; i++ {
		spec := textSpec(t)
		spec.TTL = time.Minute
		r := ingest(t, s, []byte("content-"+strconv.Itoa(i+10)), spec)
		ids = append(ids, r.Publication.ID)
	}
	if u := s.Usage(); u.Committed != 200 {
		t.Fatalf("committed = %d, want 200", u.Committed)
	}
	env.clock.advance(2 * time.Minute)
	spec := textSpec(t)
	spec.Size = 10
	u, err := s.Create(context.Background(), spec)
	if err != nil {
		t.Fatalf("Create after expiry: %v (the lazy batch did not free the pool)", err)
	}
	u.Close()
	if n := s.Usage().Publications; n != 4 {
		t.Errorf("publications after Create's lazy batch = %d, want 4", n)
	}
	if _, err := s.Open(context.Background(), ids[0]); !errors.Is(err, ErrUnavailable) {
		t.Errorf("Open of an expired publication = %v", err)
	}
	if got := s.Usage(); got.Publications != 0 || got.Objects != 0 || got.Committed != 0 {
		t.Errorf("usage after Open's lazy batch = %+v, want empty", got)
	}
}

// TestPoolIsolation (row R4): a full pool refuses its own admissions only, and
// nothing is evicted early.
func TestPoolIsolation(t *testing.T) {
	s, _ := newTestStore(t, smallQuota(func(q *Quota) {
		q.Video, q.Image, q.PerAudiencePercent = 100, 100, 100
	}))
	video := IngestSpec{Name: "v.mp4", MediaType: "video/mp4", Size: 100, OperationKey: newOpKey(t), Audience: "a"}
	rv := ingest(t, s, bytes.Repeat([]byte("v"), 100), video)
	video.OperationKey, video.Size = newOpKey(t), 1
	if u, err := s.Create(context.Background(), video); err == nil {
		u.Close()
		t.Fatal("a full video pool admitted a video")
	} else {
		wantCode(t, err, ErrQuota, CodeQuotaExceeded)
	}
	img := IngestSpec{Name: "i.png", MediaType: "image/png", Size: 100, OperationKey: newOpKey(t), Audience: "a"}
	ingest(t, s, bytes.Repeat([]byte("i"), 100), img)
	o, err := s.Open(context.Background(), rv.Publication.ID)
	if err != nil {
		t.Fatalf("video evicted: %v", err)
	}
	o.Close()
}

// TestTTLClampAndExtend (row R5): TTLs are clamped to [1 minute, MaxTTL];
// Extend is bounded by commit+MaxTTL and never shortens.
func TestTTLClampAndExtend(t *testing.T) {
	s, env := newTestStore(t, nil)
	t0 := env.clock.now()
	short := textSpec(t)
	short.TTL = 10 * time.Second
	if r := ingest(t, s, []byte("short"), short); !r.Publication.ExpiresAt.Equal(t0.Add(time.Minute)) || !r.Publication.Descriptor.ExpiresAt.Equal(t0.Add(time.Minute)) {
		t.Errorf("10 s TTL expires %v, want %v", r.Publication.ExpiresAt, t0.Add(time.Minute))
	}
	long := textSpec(t)
	long.TTL = 48 * time.Hour
	r := ingest(t, s, []byte("long"), long)
	if !r.Publication.ExpiresAt.Equal(t0.Add(24 * time.Hour)) {
		t.Errorf("48 h TTL expires %v, want %v", r.Publication.ExpiresAt, t0.Add(24*time.Hour))
	}
	mid := textSpec(t)
	mid.TTL = time.Hour
	r = ingest(t, s, []byte("mid"), mid)
	p, err := s.Extend(context.Background(), r.Publication.ID, t0.Add(30*time.Hour))
	if err != nil {
		t.Fatal(err)
	}
	if !p.ExpiresAt.Equal(t0.Add(24*time.Hour)) || !p.Descriptor.ExpiresAt.Equal(p.ExpiresAt) {
		t.Errorf("Extend past MaxTTL = %v, want %v", p.ExpiresAt, t0.Add(24*time.Hour))
	}
	p, err = s.Extend(context.Background(), r.Publication.ID, t0.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	if !p.ExpiresAt.Equal(t0.Add(24 * time.Hour)) {
		t.Errorf("Extend shortened the expiry to %v", p.ExpiresAt)
	}
	d, err := s.Stat(context.Background(), r.Publication.ID)
	if err != nil || !d.ExpiresAt.Equal(t0.Add(24*time.Hour)) {
		t.Errorf("Stat after Extend = %v, %v", d.ExpiresAt, err)
	}
}

// TestClockRollbackNoExtension (row R6, injected clock): a wall clock moved
// backwards after a restart never extends an expiry.
func TestClockRollbackNoExtension(t *testing.T) {
	s, env := newTestStore(t, nil)
	t0 := env.clock.now()
	spec := textSpec(t)
	spec.TTL = time.Hour
	r := ingest(t, s, []byte("persisted"), spec)
	id := s.instID
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	env.clock.set(t0.Add(-2 * time.Hour))
	s2 := reopen(t, env, id)
	d, err := s2.Stat(context.Background(), r.Publication.ID)
	if err != nil {
		t.Fatalf("Stat after restart: %v", err)
	}
	if !d.ExpiresAt.Equal(t0.Add(time.Hour)) {
		t.Errorf("expiry after a clock rollback = %v, want %v", d.ExpiresAt, t0.Add(time.Hour))
	}
}

// TestPerAudienceShare (row R7): one audience is capped at 50 % of a pool and
// others are still admitted.
func TestPerAudienceShare(t *testing.T) {
	s, _ := newTestStore(t, smallQuota(func(q *Quota) { q.Image = 100 }))
	img := func(aud string, size int64) IngestSpec {
		return IngestSpec{Name: "i.png", MediaType: "image/png", Size: size, OperationKey: newOpKey(t), Audience: aud}
	}
	ingest(t, s, bytes.Repeat([]byte("a"), 50), img("a", 50))
	if u, err := s.Create(context.Background(), img("a", 1)); err == nil {
		u.Close()
		t.Fatal("audience a was admitted past 50 % of the image pool")
	} else {
		wantCode(t, err, ErrQuota, CodeQuotaExceeded)
	}
	ingest(t, s, bytes.Repeat([]byte("b"), 50), img("b", 50))
}

// TestDefaultPoliciesAndQuotas (row P4): the owner-ruled numbers of sections 5
// and 6.
func TestDefaultPoliciesAndQuotas(t *testing.T) {
	const mib = 1 << 20
	want := []Policy{
		{ClassImage, []string{"image/jpeg", "image/png", "image/gif", "image/webp", "image/avif", "image/heic"}, 50_000_000, time.Hour, 24 * time.Hour, 6 * time.Minute, mib, 1568},
		{ClassVideo, []string{"video/mp4", "video/webm"}, 2_000_000_000, time.Hour, 24 * time.Hour, 30 * time.Minute, 0, 0},
		{ClassAudio, []string{"audio/mpeg", "audio/wav", "audio/wave", "audio/x-wav", "audio/ogg", "audio/mp4"}, 200_000_000, time.Hour, 24 * time.Hour, 10 * time.Minute, 0, 0},
		{ClassDocument, []string{"application/pdf"}, 100_000_000, time.Hour, 24 * time.Hour, 6 * time.Minute, 0, 0},
		{ClassText, []string{"text/plain", "text/markdown", "text/csv"}, 100_000_000, time.Hour, 24 * time.Hour, 6 * time.Minute, 16 << 10, 0},
		{ClassJSON, []string{"application/json", "application/x-ndjson"}, 100_000_000, time.Hour, 24 * time.Hour, 6 * time.Minute, 16 << 10, 0},
		{ClassBinary, []string{"application/octet-stream"}, 100_000_000, time.Hour, 24 * time.Hour, 6 * time.Minute, 0, 0},
	}
	if got := DefaultPolicies(); !reflect.DeepEqual(got, want) {
		t.Errorf("DefaultPolicies() =\n%+v\nwant\n%+v", got, want)
	}
	const gib = int64(1) << 30
	wantQ := Quota{
		Total: 8 * gib, Video: 4 * gib, Audio: gib, Image: 2 * gib, Other: gib, Staging: 4 * gib,
		PerAudiencePercent: 50, Objects: 10_000, Publications: 10_000, Journal: 10_000,
		FreeFloorBytes: gib, FreeFloorPercent: 5, ActiveUploads: 3, LeasesPerAudience: 4, LeasesTotal: 16,
	}
	if got := DefaultQuota(); got != wantQ {
		t.Errorf("DefaultQuota() = %+v, want %+v", got, wantQ)
	}
}
