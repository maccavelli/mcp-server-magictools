package hfsc

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"
)

// TestSourceChoiceSkipsUnreadableChain (row G84): sourceOf and latestOf choose
// only a publication whose whole source chain is readable (readableLocked), not
// one whose own flags alone pass.
//
//   - Publish with DerivedFrom: view V (an hour) and a readable publication P
//     (five minutes) carry the digest D; once V's source is revoked, the new
//     publication's source is P (its audience, a readable result), not the
//     later-expiring V. With P revoked too, no candidate is readable and the
//     outcome is ErrUnavailable.
//   - Derive from a view whose own source is revoked while the deriver runs is
//     ErrUnavailable, and the new view's object is dropped (rows G54, G84).
func TestSourceChoiceSkipsUnreadableChain(t *testing.T) {
	ctx := context.Background()
	t.Run("publish_latest", func(t *testing.T) {
		s, _ := deriveStore(t, newCountingDeriver(), nil)
		spec := pngSpec(t)
		spec.TTL = time.Hour
		spec.Audience = "aud-s"
		src := ingest(t, s, bytes.Repeat([]byte("pixels"), 100), spec)
		v, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{TTL: time.Hour})
		if err != nil {
			t.Fatalf("Derive: %v", err)
		}
		d := v.Descriptor.Digest
		p, err := s.Publish(ctx, d, PublishSpec{TTL: 5 * time.Minute, Audience: "aud-p"})
		if err != nil {
			t.Fatalf("Publish(D): %v", err)
		}
		if err := s.Revoke(ctx, src.Publication.ID); err != nil {
			t.Fatal(err)
		}
		other := ingest(t, s, bytes.Repeat([]byte("other"), 100), pngSpec(t))
		g, err := s.Publish(ctx, other.Publication.Descriptor.Digest, PublishSpec{TTL: time.Hour, DerivedFrom: d})
		if err != nil {
			t.Fatalf("FAIL Publish with DerivedFrom, a readable publication of D existing: %v", err)
		}
		if g.Audience != "aud-p" {
			t.Errorf("FAIL the new publication's audience = %q, want %q (the readable publication's; the view's is %q)", g.Audience, "aud-p", v.Audience)
		}
		if _, err := s.Stat(ctx, g.ID); err != nil {
			t.Errorf("FAIL Stat(new publication) = %v, want it readable", err)
		}
		s.mu.Lock()
		got := s.pubs[g.ID].Source
		s.mu.Unlock()
		if got != p.ID {
			t.Errorf("FAIL the new publication's source = %s, want the readable publication %s", got, p.ID)
		}
		if err := s.Revoke(ctx, p.ID); err != nil {
			t.Fatal(err)
		}
		third := ingest(t, s, bytes.Repeat([]byte("third"), 100), pngSpec(t))
		if _, err := s.Publish(ctx, third.Publication.Descriptor.Digest, PublishSpec{TTL: time.Hour, DerivedFrom: d}); !errors.Is(err, ErrUnavailable) {
			t.Errorf("FAIL Publish with DerivedFrom with no readable publication of D = %v, want ErrUnavailable", err)
		}
	})
	t.Run("derive_midway", func(t *testing.T) {
		d := newCountingDeriver()
		s, _ := deriveStore(t, d, nil)
		src := ingest(t, s, bytes.Repeat([]byte("pixels"), 100), pngSpec(t))
		v, err := s.Derive(ctx, src.Publication.ID, "thumb", PublishSpec{})
		if err != nil {
			t.Fatalf("Derive(source): %v", err)
		}
		done := make(chan error, 1)
		go func() {
			_, err := s.Derive(ctx, v.ID, "slow", PublishSpec{})
			done <- err
		}()
		<-d.entered
		if err := s.Revoke(ctx, src.Publication.ID); err != nil {
			t.Fatalf("Revoke: %v", err)
		}
		close(d.hold)
		if err := <-done; !errors.Is(err, ErrUnavailable) {
			t.Errorf("FAIL Derive from a view whose source was revoked midway = %v, want ErrUnavailable", err)
		}
		s.mu.Lock()
		n, views := len(s.objects), len(s.views)
		s.mu.Unlock()
		if n != 2 || views != 1 {
			t.Errorf("FAIL after the refused derive: %d objects, %d cached views; want the source and the first view, and one cached view", n, views)
		}
	})
}
