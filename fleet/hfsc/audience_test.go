package hfsc

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"testing"
	"time"
)

// TestDerivedViewTakesRequestedPublication (row G67): a view takes the
// audience of the publication it was asked for, and expires no later than
// that publication, on the derive path and on the cached-view path, even when
// another audience's publication of the same bytes expires later.
func TestDerivedViewTakesRequestedPublication(t *testing.T) {
	s, env := deriveStore(t, newCountingDeriver(), nil)
	ctx := context.Background()
	data := bytes.Repeat([]byte("pixels"), 100)
	specA := pngSpec(t)
	specA.TTL = 10 * time.Minute
	a := ingest(t, s, data, specA)
	env.clock.advance(5 * time.Minute)
	specB := pngSpec(t)
	specB.Audience, specB.TTL = "aud-b", 3*time.Hour
	b := ingest(t, s, data, specB)
	if a.Publication.Descriptor.Digest != b.Publication.Descriptor.Digest {
		t.Fatal("the two publications do not share one object")
	}
	recOf := func(id PublicationID) pubRec {
		s.mu.Lock()
		defer s.mu.Unlock()
		return *s.pubs[id]
	}
	ra, rb := recOf(a.Publication.ID), recOf(b.Publication.ID)
	for _, c := range []struct {
		leg string
		src *Receipt
		rec pubRec
	}{
		{"from A, the derive path", a, ra},
		{"from B, the cached path", b, rb},
		{"from A again, the cached path", a, ra},
	} {
		v, err := s.Derive(ctx, c.src.Publication.ID, "thumb", PublishSpec{})
		if err != nil {
			t.Fatalf("FAIL %s: Derive: %v", c.leg, err)
		}
		got := recOf(v.ID)
		if got.Audience != c.rec.Audience || v.Audience != c.rec.Audience {
			t.Errorf("FAIL %s: the view's audience is %q (publication %q), want the requested publication's %q",
				c.leg, got.Audience, v.Audience, c.rec.Audience)
		}
		if got.ExpiresAt.After(c.rec.ExpiresAt) {
			t.Errorf("FAIL %s: the view expires at %s, after the requested publication's %s", c.leg, got.ExpiresAt, c.rec.ExpiresAt)
		}
		if got.MaxExpiry.After(c.rec.MaxExpiry) {
			t.Errorf("FAIL %s: the view's MaxExpiry %s is after the requested publication's %s", c.leg, got.MaxExpiry, c.rec.MaxExpiry)
		}
	}
	s.mu.Lock()
	n := len(s.views)
	s.mu.Unlock()
	if n != 1 {
		t.Errorf("FAIL %d cached views, want 1 (one derivation, two republications)", n)
	}
}

// TestViewUnreadableAfterSourceRevoked (row G82): a derived publication is
// readable only while its recorded source is. After the source's Revoke, a
// view opened before reads to its end (R2); a new Open, Stat and FS Open of the
// view are refused; ReadDir omits it; All reports it revoked; a derive from it
// is refused, and a view of it made before is refused too (the chain is
// followed to its root). The same bytes published for a second audience keep
// that audience's view readable: the check is by the recorded publication, not
// by the digest.
func TestViewUnreadableAfterSourceRevoked(t *testing.T) {
	ctx := context.Background()
	s, _ := deriveStore(t, newCountingDeriver(), nil)
	data := bytes.Repeat([]byte("pixels"), 100)
	a := ingest(t, s, data, pngSpec(t))
	specB := pngSpec(t)
	specB.Audience = "aud-b"
	b := ingest(t, s, data, specB)
	va, err := s.Derive(ctx, a.Publication.ID, "thumb", PublishSpec{})
	if err != nil {
		t.Fatalf("Derive(A): %v", err)
	}
	vb, err := s.Derive(ctx, b.Publication.ID, "thumb", PublishSpec{})
	if err != nil {
		t.Fatalf("Derive(B): %v", err)
	}
	vv, err := s.Derive(ctx, va.ID, "thumb", PublishSpec{})
	if err != nil {
		t.Fatalf("Derive(view of A): %v", err)
	}
	o, err := s.Open(ctx, va.ID)
	if err != nil {
		t.Fatalf("Open(view of A) before the Revoke: %v", err)
	}
	defer func() { _ = o.Close() }()
	if err := s.Revoke(ctx, a.Publication.ID); err != nil {
		t.Fatal(err)
	}
	if got, err := io.ReadAll(o); err != nil || int64(len(got)) != va.Descriptor.Size {
		t.Errorf("FAIL the view opened before the Revoke read %d bytes, %v; want %d", len(got), err, va.Descriptor.Size)
	}
	// Stat, ReadDir and All do not sweep, so this first check runs while the
	// revoked A is still indexed; the last runs after Open's sweep removed it.
	checkListings(t, s, "before a sweep", []PublicationID{va.ID, vv.ID}, vb.ID)
	for _, c := range []struct {
		leg string
		id  PublicationID
	}{{"the view of A", va.ID}, {"the view of the view of A", vv.ID}} {
		if o2, err := s.Open(ctx, c.id); !errors.Is(err, ErrUnavailable) {
			if o2 != nil {
				_ = o2.Close()
			}
			t.Errorf("FAIL Open(%s) after A's Revoke = %v, want ErrUnavailable", c.leg, err)
		}
		if _, err := s.Stat(ctx, c.id); !errors.Is(err, ErrUnavailable) {
			t.Errorf("FAIL Stat(%s) after A's Revoke = %v, want ErrUnavailable", c.leg, err)
		}
		if f, err := s.FS().Open(string(c.id)); !errors.Is(err, fs.ErrNotExist) {
			if f != nil {
				_ = f.Close()
			}
			t.Errorf("FAIL FS().Open(%s) after A's Revoke = %v, want fs.ErrNotExist", c.leg, err)
		}
	}
	if _, err := s.Derive(ctx, va.ID, "small", PublishSpec{}); !errors.Is(err, ErrUnavailable) {
		t.Errorf("FAIL Derive from the view of A after A's Revoke = %v, want ErrUnavailable", err)
	}
	s.mu.Lock()
	_, indexed := s.pubs[a.Publication.ID]
	s.mu.Unlock()
	if indexed {
		t.Fatal("the revoked A is still indexed after Open's sweep (the absent-source leg proves nothing)")
	}
	checkListings(t, s, "after a sweep", []PublicationID{va.ID, vv.ID}, vb.ID)
	if o3, err := s.Open(ctx, vb.ID); err != nil {
		t.Errorf("FAIL Open(the second audience's view): %v", err)
	} else {
		_ = o3.Close()
	}
}

// checkListings checks, at stage, that ReadDir omits each of refused and lists
// kept, that All reports each of refused revoked and kept not, and that Stat
// reads kept.
func checkListings(t *testing.T, s *Store, stage string, refused []PublicationID, kept PublicationID) {
	t.Helper()
	entries, err := fs.ReadDir(s.FS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	listed := map[PublicationID]bool{}
	for _, e := range entries {
		listed[PublicationID(e.Name())] = true
	}
	revoked := map[PublicationID]bool{}
	for p, err := range s.All(context.Background()) {
		if err != nil {
			t.Fatal(err)
		}
		revoked[p.ID] = p.Revoked
	}
	for _, id := range refused {
		if listed[id] {
			t.Errorf("FAIL %s: ReadDir lists %s, a view of the revoked A", stage, id)
		}
		if r, ok := revoked[id]; !ok || !r {
			t.Errorf("FAIL %s: All reports %s listed %v, revoked %v; want listed and revoked", stage, id, ok, r)
		}
	}
	if !listed[kept] {
		t.Errorf("FAIL %s: ReadDir omits the second audience's view", stage)
	}
	if revoked[kept] {
		t.Errorf("FAIL %s: All reports the second audience's view revoked", stage)
	}
	if _, err := s.Stat(context.Background(), kept); err != nil {
		t.Errorf("FAIL %s: Stat(the second audience's view): %v", stage, err)
	}
}

// TestPublishDerivedFromTakesLatest (row G75): Publish with DerivedFrom names no
// publication, so the new publication takes the audience of the latest-expiring
// readable publication of the derived digest, and expires no later than it.
func TestPublishDerivedFromTakesLatest(t *testing.T) {
	s, env := deriveStore(t, newCountingDeriver(), nil)
	src := bytes.Repeat([]byte("pixels"), 100)
	specA := pngSpec(t)
	specA.TTL = 10 * time.Minute
	a := ingest(t, s, src, specA)
	env.clock.advance(5 * time.Minute)
	specB := pngSpec(t)
	specB.Audience, specB.TTL = "aud-b", 3*time.Hour
	b := ingest(t, s, src, specB)
	view := ingest(t, s, bytes.Repeat([]byte("view"), 100), pngSpec(t))
	pub, err := s.Publish(context.Background(), view.Publication.Descriptor.Digest, PublishSpec{
		Audience: "aud-own", TTL: 24 * time.Hour, DerivedFrom: a.Publication.Descriptor.Digest})
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if pub.Audience != "aud-b" {
		t.Errorf("FAIL the audience is %q, want the latest-expiring publication's %q", pub.Audience, "aud-b")
	}
	if pub.ExpiresAt.After(b.Publication.ExpiresAt) {
		t.Errorf("FAIL the publication expires at %s, after the latest publication's %s", pub.ExpiresAt, b.Publication.ExpiresAt)
	}
}

// TestDescriptorCarriesAudience (row G61): the descriptor that Stat, an open
// Object and All return carries the audience the publication was made with,
// so an adapter can check a reader's principal against it (A6).
func TestDescriptorCarriesAudience(t *testing.T) {
	s, _ := newTestStore(t, nil)
	ctx := context.Background()
	for _, aud := range []string{"aud-a", "aud-b"} {
		spec := textSpec(t)
		spec.Audience = aud
		r := ingest(t, s, []byte("content for "+aud), spec)
		id := r.Publication.ID
		if got := r.Publication.Descriptor.Audience; got != aud {
			t.Errorf("FAIL receipt descriptor audience = %q, want %q", got, aud)
		}
		d, err := s.Stat(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if d.Audience != aud {
			t.Errorf("FAIL Stat audience = %q, want %q", d.Audience, aud)
		}
		o, err := s.Open(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if got := o.Descriptor().Audience; got != aud {
			t.Errorf("FAIL Open(...).Descriptor() audience = %q, want %q", got, aud)
		}
		_ = o.Close()
		seen := false
		for p, err := range s.All(ctx) {
			if err != nil {
				t.Fatal(err)
			}
			if p.ID != id {
				continue
			}
			seen = true
			if p.Descriptor.Audience != aud || p.Audience != aud {
				t.Errorf("FAIL All: descriptor audience %q, publication audience %q, want %q", p.Descriptor.Audience, p.Audience, aud)
			}
		}
		if !seen {
			t.Errorf("FAIL All does not list %s", id)
		}
	}
}
