package db

import (
	"sync"
	"time"
)

// toolCacheTTL is how long a cached tool:<urn> entry lives.
const toolCacheTTL = 2 * time.Hour

// toolCacheGuard serialises every write of the RegistryCache's tool:<urn> entries (0056 D53, PLAN deviation 16), so
// that no writer can replace a newer entry with an older copy. A cache hit in GetTool takes no lock.
//
// There are three kinds of writer:
//   - a write after a commit, or a delete (BatchSaveTools, SaveTool, the purges, the post-flush refresh, the wipes'
//     clear): it records a write of the URN and sets, deletes or clears, all under mu;
//   - an overlay (publishIntelligence, UpdateToolUsage): it peeks the entry, builds its copy outside mu, and sets
//     the copy only if the entry is still the pointer it peeked (a compare-and-set); when the compare loses it
//     deletes the newer entry instead, which may lack the overlay's effect; it records a write either way;
//   - a fill (GetTool's cold read, WarmCache): it takes a stamp before its Badger read and sets only if no write of
//     that URN, and no clear, was recorded after the stamp.
//
// Lock order: mu is a leaf. It is held only around RegistryCache calls and the counters below: never across a Badger
// transaction, the search index, the vector engine (its pruneMu or graph lock), the tool-sync gate (BeginToolSync)
// or the write gate, and never while a test hook runs. It may be taken inside a Badger transaction's callback (both
// purges delete entries there); nothing taken under it opens a transaction, so the reverse order cannot occur.
// RegistryCache's own locks are taken under it and call nothing back.
type toolCacheGuard struct {
	mu      sync.Mutex
	seq     uint64            // the number of writes recorded; a fill's stamp is its value before the fill's read
	written map[string]uint64 // urn -> seq of the last write recorded for its entry; reset by a clear
	cleared uint64            // seq of the last clear of the whole cache
}

// toolCacheStamp is the guard's sequence number taken by a fill before its Badger read.
type toolCacheStamp uint64

// recordLocked records a write of urn's entry. The caller holds mu.
func (g *toolCacheGuard) recordLocked(urn string) {
	g.seq++
	if g.written == nil {
		g.written = make(map[string]uint64)
	}
	g.written[urn] = g.seq
}

// cacheToolSet publishes a record that has just been committed to Badger.
func (s *Store) cacheToolSet(record *ToolRecord) {
	g := &s.toolCache
	g.mu.Lock()
	defer g.mu.Unlock()
	g.recordLocked(record.URN)
	s.Cache.Set("tool:"+record.URN, record, toolCacheTTL)
}

// cacheToolDelete drops the entries of urns, recording a write of each, so that a fill whose read began earlier
// cannot put them back.
func (s *Store) cacheToolDelete(urns ...string) {
	g := &s.toolCache
	g.mu.Lock()
	defer g.mu.Unlock()
	for _, urn := range urns {
		g.recordLocked(urn)
		s.Cache.Delete("tool:" + urn)
	}
}

// cacheToolClear drops every cache entry, recording a clear that fails every fill whose read began earlier.
func (s *Store) cacheToolClear() {
	g := &s.toolCache
	g.mu.Lock()
	defer g.mu.Unlock()
	g.seq++
	g.cleared = g.seq
	g.written = nil
	s.Cache.Clear()
}

// cacheToolStamp returns the stamp a fill takes before its Badger read.
func (s *Store) cacheToolStamp() toolCacheStamp {
	g := &s.toolCache
	g.mu.Lock()
	defer g.mu.Unlock()
	return toolCacheStamp(g.seq)
}

// cacheToolFill caches record, read from Badger after stamp was taken, only if no write of its URN and no clear was
// recorded since. It reports whether it set the entry.
func (s *Store) cacheToolFill(record *ToolRecord, stamp toolCacheStamp) bool {
	if hook := s.toolCacheFillHook.Load(); hook != nil {
		(*hook)()
	}
	g := &s.toolCache
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.cleared > uint64(stamp) || g.written[record.URN] > uint64(stamp) {
		return false
	}
	s.Cache.Set("tool:"+record.URN, record, toolCacheTTL)
	return true
}

// cacheToolOverlay applies apply to a private copy of urn's cached record and sets the copy only if the entry is
// still the record it read (compare-and-set). It returns the copy it set, or nil when the entry was absent, was not
// a record, or was replaced meanwhile; then it sets nothing, and an entry that replaced the one it read is deleted,
// so the next read loads the full record from Badger. Either way it records a write of urn, so that a fill whose
// read began before this overlay's commit cannot set its older copy.
func (s *Store) cacheToolOverlay(urn string, apply func(cp *ToolRecord)) *ToolRecord {
	key := "tool:" + urn
	g := &s.toolCache
	g.mu.Lock()
	val, ok := s.Cache.Peek(key)
	read, isRecord := val.(*ToolRecord)
	if !ok || !isRecord {
		g.recordLocked(urn)
		g.mu.Unlock()
		return nil
	}
	g.mu.Unlock()

	cp := *read
	apply(&cp)
	if hook := s.toolCacheCASHook.Load(); hook != nil {
		(*hook)()
	}

	g.mu.Lock()
	defer g.mu.Unlock()
	g.recordLocked(urn)
	current, ok := s.Cache.Peek(key)
	currentRecord, isRecord := current.(*ToolRecord)
	if !ok || !isRecord || currentRecord != read {
		// A lost compare: the newer entry's writer may have read Badger before this overlay's commit, so it can lack
		// this overlay's effect. Drop it; the next read loads the full record (owner ruling 2026-12-26, "Delete on a
		// lost compare").
		s.Cache.Delete(key)
		return nil
	}
	s.Cache.Set(key, &cp, toolCacheTTL)
	return &cp
}
