package hfsc

import (
	"bytes"
	"context"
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
