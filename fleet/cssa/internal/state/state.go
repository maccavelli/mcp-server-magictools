// Package state is CSSA's latest-state store (0046 MADR section 9): entities
// with revisions, expiry and tombstones, capped per source. It holds encoded
// payloads by entity and no cssa type (row X5).
//
// The update rules are row S21's: a producer coalesces updates of one entity
// faster than 1 per second, keeping the latest; a collector refuses a
// revision whose time is within 1 s of the stored one's; a revision not
// greater than the stored one is refused; a payload over 4 KiB is refused;
// an expiresAt already past is stored as expired.
package state

import (
	"errors"
	"slices"
	"sync"
	"time"
)

// MaxPayload is the largest encoded payload (4 KiB).
const MaxPayload = 4 << 10

// MinInterval is the shortest interval between two updates of one entity.
const MinInterval = time.Second

var (
	// ErrStale is a revision not greater than the stored one (3005).
	ErrStale = errors.New("state: revision not greater than the stored one")
	// ErrTooSoon is a collector update within 1 s of the stored one (3005).
	ErrTooSoon = errors.New("state: update within 1 s of the stored one")
	// ErrTooLarge is a payload over 4 KiB (ErrTooLarge at Emit, 3008 at ingress).
	ErrTooLarge = errors.New("state: payload over 4 KiB")
	// ErrCardinality is a new entity over the cap (3007).
	ErrCardinality = errors.New("state: entity cap reached")
	// ErrInvalid is a tombstone with a payload, or a live entity without one.
	ErrInvalid = errors.New("state: tombstone and payload disagree")
)

// Mode selects the producer's or the collector's update rule.
type Mode int

// Modes.
const (
	Producer Mode = iota
	Collector
)

// Entity is one entity's latest state.
type Entity struct {
	Key       string
	SchemaID  string
	Payload   []byte
	Tombstone bool
	Revision  uint64
	Time      time.Time
	ExpiresAt time.Time
}

// View is an entity as a reader sees it.
type View struct {
	Entity
	Expired bool
}

// key is an entity's identity: its schema and its entity value together,
// so two schemas reporting one entity value never meet (row S25, owner
// ruling "Key by (schemaId, entity) (Recommended)").
type key struct{ schemaID, entity string }

func keyOf(e Entity) key { return key{e.SchemaID, e.Key} }

// less orders keys by schema, then entity: the list's order and row P8's
// tie-break.
func (k key) less(o key) bool {
	if k.schemaID != o.schemaID {
		return k.schemaID < o.schemaID
	}
	return k.entity < o.entity
}

// Store is safe for concurrent use.
type Store struct {
	mu        sync.Mutex
	limit     int
	mode      Mode
	entities  map[key]Entity
	overflow  int64
	coalesced int64
	evicted   int64
	// onEvict is told each entity row P8 evicts, under mu, so the latest
	// record kept for it leaves with it (row S35).
	onEvict func(schemaID, entity string)
}

// OnEvict sets the function told each entity evicted at the cap (rows P8,
// S35). It runs under the store's lock and must not call the store.
func (s *Store) OnEvict(f func(schemaID, entity string)) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.onEvict = f
}

// New returns a store of at most limit entities.
func New(limit int, mode Mode) *Store {
	return &Store{limit: limit, mode: mode, entities: map[key]Entity{}}
}

// Put stores e and reports whether it replaced an update within 1 s
// (producer mode). An entity is keyed by (SchemaID, Key) (row S25). A new
// entity at the cap first evicts one expired or tombstoned entity, the
// oldest by time, then the lowest (SchemaID, Key); a live entity
// is never evicted, and with none to evict the new one is refused (row P8).
func (s *Store) Put(e Entity, now time.Time) (bool, error) {
	if len(e.Payload) > MaxPayload {
		return false, ErrTooLarge
	}
	if e.Tombstone != (e.Payload == nil) {
		return false, ErrInvalid
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	k := keyOf(e)
	old, ok := s.entities[k]
	if !ok {
		if len(s.entities) >= s.limit && !s.evictOne(now) {
			s.overflow++
			return false, ErrCardinality
		}
		s.entities[k] = e
		return false, nil
	}
	if e.Revision <= old.Revision {
		return false, ErrStale
	}
	soon := e.Time.Sub(old.Time) < MinInterval
	if soon && s.mode == Collector {
		return false, ErrTooSoon
	}
	if soon {
		s.coalesced++
	}
	s.entities[k] = e
	return soon, nil
}

// evictOne removes the oldest expired or tombstoned entity at now and
// reports whether there was one (row P8). s.mu is held.
func (s *Store) evictOne(now time.Time) bool {
	var victim *Entity
	for _, e := range s.entities {
		if !e.Tombstone && now.Before(e.ExpiresAt) {
			continue // live: never evicted
		}
		if victim == nil || e.Time.Before(victim.Time) || (e.Time.Equal(victim.Time) && keyOf(e).less(keyOf(*victim))) {
			v := e
			victim = &v
		}
	}
	if victim == nil {
		return false
	}
	delete(s.entities, keyOf(*victim))
	s.evicted++
	if s.onEvict != nil {
		s.onEvict(victim.SchemaID, victim.Key)
	}
	return true
}

// Evicted counts expired or tombstoned entities evicted for a new one (row
// P8).
func (s *Store) Evicted() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.evicted
}

// Get returns the entity of schemaID and entity value k, and whether it has
// expired at now (row S25).
func (s *Store) Get(schemaID, k string, now time.Time) (Entity, bool, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.entities[key{schemaID, k}]
	return e, ok && !now.Before(e.ExpiresAt), ok
}

// List returns every entity, sorted by schema, then entity (row S25), with
// its expiry at now.
func (s *Store) List(now time.Time) []View {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]View, 0, len(s.entities))
	for _, e := range s.entities {
		out = append(out, View{Entity: e, Expired: !now.Before(e.ExpiresAt)})
	}
	slices.SortFunc(out, func(a, b View) int {
		switch ka, kb := keyOf(a.Entity), keyOf(b.Entity); {
		case ka.less(kb):
			return -1
		case kb.less(ka):
			return 1
		}
		return 0
	})
	return out
}

// Overflow counts new entities refused at the cap (row P4).
func (s *Store) Overflow() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.overflow
}

// Coalesced counts producer updates that replaced one within 1 s.
func (s *Store) Coalesced() int64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.coalesced
}
