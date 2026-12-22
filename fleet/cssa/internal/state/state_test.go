package state

import (
	"bytes"
	"errors"
	"fmt"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 20, 12, 0, 0, 0, time.UTC)

func ent(key string, rev uint64, sec float64) Entity {
	return Entity{Key: key, SchemaID: "peer.connection", Payload: []byte(`{"a":1}`), Revision: rev,
		Time: t0.Add(time.Duration(sec * float64(time.Second))), ExpiresAt: t0.Add(time.Hour)}
}

func TestStateUpdateRules(t *testing.T) {
	// Producer: two updates within 1 s are coalesced, only the latest kept.
	p := New(500, Producer)
	if _, err := p.Put(ent("e", 1, 0), t0); err != nil {
		t.Fatal(err)
	}
	c, err := p.Put(ent("e", 2, 0.5), t0)
	if err != nil || !c {
		t.Fatalf("second update within 1 s: coalesced=%v err=%v", c, err)
	}
	if got, _, _ := p.Get("peer.connection", "e", t0); got.Revision != 2 || p.Coalesced() != 1 {
		t.Fatalf("latest = %+v, coalesced %d", got, p.Coalesced())
	}
	// Collector: within 1 s of the stored record time is refused.
	col := New(500, Collector)
	_, _ = col.Put(ent("e", 1, 0), t0)
	if _, err := col.Put(ent("e", 2, 0.5), t0); !errors.Is(err, ErrTooSoon) {
		t.Fatalf("collector within 1 s: %v, want ErrTooSoon", err)
	}
	if _, err := col.Put(ent("e", 2, 1), t0); err != nil {
		t.Fatalf("collector at 1 s: %v", err)
	}
	// A revision not greater than the stored one is refused, in both modes.
	for _, s := range []*Store{p, col} {
		if _, err := s.Put(ent("e", 2, 10), t0); !errors.Is(err, ErrStale) {
			t.Fatalf("equal revision: %v, want ErrStale", err)
		}
	}
	// A payload over 4 KiB encoded is refused; exactly 4 KiB is kept.
	big := ent("b", 1, 0)
	big.Payload = bytes.Repeat([]byte("x"), MaxPayload+1)
	if _, err := p.Put(big, t0); !errors.Is(err, ErrTooLarge) {
		t.Fatalf("4 KiB + 1: %v, want ErrTooLarge", err)
	}
	big.Payload = big.Payload[:MaxPayload]
	if _, err := p.Put(big, t0); err != nil {
		t.Fatalf("exactly 4 KiB: %v", err)
	}
	// An expiresAt already past is stored as expired.
	old := ent("x", 1, 0)
	old.ExpiresAt = t0.Add(-time.Second)
	if _, err := p.Put(old, t0); err != nil {
		t.Fatal(err)
	}
	got, expired, ok := p.Get("peer.connection", "x", t0)
	if !ok || !expired || got.Revision != 1 {
		t.Fatalf("past expiresAt: %+v expired=%v ok=%v", got, expired, ok)
	}
}

func TestTombstone(t *testing.T) {
	s := New(500, Producer)
	_, _ = s.Put(ent("e", 1, 0), t0)
	tomb := Entity{Key: "e", SchemaID: "peer.connection", Revision: 2, Tombstone: true, Time: t0.Add(2 * time.Second), ExpiresAt: t0.Add(time.Hour)}
	if _, err := s.Put(tomb, t0); err != nil {
		t.Fatal(err)
	}
	got, _, ok := s.Get("peer.connection", "e", t0)
	if !ok || !got.Tombstone || got.Payload != nil {
		t.Fatalf("tombstone %+v", got)
	}
	bad := tomb
	bad.Revision, bad.Payload = 3, []byte(`{}`)
	if _, err := s.Put(bad, t0); !errors.Is(err, ErrInvalid) {
		t.Fatalf("tombstone with a payload: %v", err)
	}
}

func TestCardinalityCaps(t *testing.T) {
	s := New(500, Producer)
	for i := range 500 {
		if _, err := s.Put(ent(fmt.Sprintf("e%d", i), 1, 0), t0); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := s.Put(ent("e500", 1, 0), t0); !errors.Is(err, ErrCardinality) {
		t.Fatalf("entity 501: %v, want ErrCardinality", err)
	}
	if s.Overflow() != 1 {
		t.Errorf("Overflow = %d", s.Overflow())
	}
	if _, err := s.Put(ent("e0", 2, 5), t0); err != nil {
		t.Fatalf("update at the cap: %v", err)
	}
	if n := len(s.List(t0)); n != 500 {
		t.Errorf("List = %d", n)
	}
}

// TestEntityCapEviction is row P8: at the cap, a new entity evicts an
// expired or tombstoned one, oldest first; a live entity is never evicted.
func TestEntityCapEviction(t *testing.T) {
	now := t0.Add(time.Minute)
	s := New(4, Producer)
	live := ent("live", 1, 0) // the oldest of all, and live: never evicted
	tomb := Entity{Key: "tomb", SchemaID: "peer.connection", Revision: 1, Tombstone: true, Time: t0.Add(20 * time.Second), ExpiresAt: t0.Add(time.Hour)}
	expired := ent("expired", 1, 10) // older than the tombstone, so evicted first
	expired.ExpiresAt = t0.Add(30 * time.Second)
	fresh := ent("fresh", 1, 40) // expires later than now: live
	fresh.ExpiresAt = now.Add(time.Second)
	for _, e := range []Entity{live, tomb, expired, fresh} {
		if _, err := s.Put(e, now); err != nil {
			t.Fatalf("put %s: %v", e.Key, err)
		}
	}
	keys := func() string {
		var out []string
		for _, v := range s.List(now) {
			out = append(out, v.Key)
		}
		return fmt.Sprint(out)
	}
	if _, err := s.Put(ent("n1", 1, 50), now); err != nil {
		t.Fatalf("FAIL a new entity at the cap with an expired one present: %v", err)
	}
	if got := keys(); got != "[fresh live n1 tomb]" {
		t.Errorf("FAIL first eviction: entities %s, want the expired one gone", got)
	}
	if _, err := s.Put(ent("n2", 1, 51), now); err != nil {
		t.Fatalf("FAIL a new entity at the cap with a tombstone present: %v", err)
	}
	if got := keys(); got != "[fresh live n1 n2]" {
		t.Errorf("FAIL second eviction: entities %s, want the tombstone gone", got)
	}
	if _, err := s.Put(ent("n3", 1, 52), now); !errors.Is(err, ErrCardinality) {
		t.Errorf("FAIL every entity live: %v, want ErrCardinality", err)
	}
	if got := keys(); got != "[fresh live n1 n2]" {
		t.Errorf("FAIL a live entity was evicted: entities %s", got)
	}
	if s.Evicted() != 2 || s.Overflow() != 1 {
		t.Errorf("FAIL evicted %d, overflow %d; want 2 and 1", s.Evicted(), s.Overflow())
	}
	// Equal times: the lower key goes first.
	// Sixteen tied entries, many rounds: map iteration order is random, so a
	// reversed or missing tie-break fails every round or nearly every round
	// (a missing one keeps the lowest key with probability 1/16 per round,
	// so 64 rounds miss it with probability (15/16)^64 ~ 0.016), never by luck
	// of one order (pass 3, finding P8).
	keysOf := func(q *Store) []string {
		var out []string
		for _, v := range q.List(now) {
			out = append(out, v.Key)
		}
		return out
	}
	for round := 0; round < 64; round++ {
		q := New(16, Producer)
		for i := 15; i >= 0; i-- {
			e := ent(fmt.Sprintf("k%02d", i), 1, 0)
			e.ExpiresAt = t0
			if _, err := q.Put(e, now); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := q.Put(ent("new", 1, 1), now); err != nil {
			t.Fatal(err)
		}
		if _, _, ok := q.Get("peer.connection", "k00", now); ok {
			t.Fatalf("FAIL equal times, round %d: %q kept, want the lower key evicted; entities %v", round, "k00", keysOf(q))
		}
		if _, _, ok := q.Get("peer.connection", "k01", now); !ok {
			t.Fatalf("FAIL equal times, round %d: %q evicted too, want one eviction; entities %v", round, "k01", keysOf(q))
		}
	}
}
