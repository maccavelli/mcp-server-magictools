package db

import (
	"errors"
	"testing"

	"github.com/dgraph-io/badger/v4"
)

// 0056 D53 (PLAN deviation 16): no writer of the cache's tool:<urn> entries may replace a newer entry with an older
// copy. Each leg forces the losing order with a tests-only hook, so no clock decides the outcome.

const (
	guardServer = "guard-srv"
	guardURN    = guardServer + ":search"
)

func openGuardStore(t *testing.T) *Store {
	t.Helper()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	return s
}

// saveGuardTool saves the guard tool through BatchSaveTools with the given schema hash; the "new" build carries an
// enum, as the refreshed schema of TestReconnectRefreshesChangedSchema does.
func saveGuardTool(t *testing.T, s *Store, hash string) {
	t.Helper()
	format := map[string]any{"type": "string"}
	record := &ToolRecord{URN: guardURN, Name: "search", Server: guardServer, SchemaHash: hash}
	if hash == "new" {
		format["enum"] = []any{"json"}
		record.EnumValues = []string{"json"}
	}
	schema := map[string]any{"type": "object", "properties": map[string]any{"format": format}}
	if err := s.BatchSaveTools([]*ToolRecord{record}, map[string]map[string]any{hash: schema}); err != nil {
		t.Fatalf("BatchSaveTools(%s): %v", hash, err)
	}
}

// cachedGuardTool returns the cached guard record, or nil when the entry is absent.
func cachedGuardTool(t *testing.T, s *Store) *ToolRecord {
	t.Helper()
	val, ok := s.Cache.Peek("tool:" + guardURN)
	if !ok {
		return nil
	}
	record, isRecord := val.(*ToolRecord)
	if !isRecord {
		t.Fatalf("cache entry for %s is %T, want *ToolRecord", guardURN, val)
	}
	return record
}

// onceHook installs fn in hook for one run and returns a pointer that reports whether it ran.
func onceHook(t *testing.T, hook interface{ Store(*func()) }, fn func()) *bool {
	t.Helper()
	ran := new(bool)
	wrapped := func() {
		hook.Store(nil)
		*ran = true
		fn()
	}
	hook.Store(&wrapped)
	t.Cleanup(func() { hook.Store(nil) })
	return ran
}

func requireNewGuardTool(t *testing.T, s *Store, why string) *ToolRecord {
	t.Helper()
	if cached := cachedGuardTool(t, s); cached == nil || cached.SchemaHash != "new" {
		hash := "<absent>"
		if cached != nil {
			hash = cached.SchemaHash
		}
		t.Fatalf("stale cache: the cached entry has schema hash %q after %s, want \"new\"", hash, why)
	}
	got, err := s.GetTool(guardURN)
	if err != nil {
		t.Fatalf("GetTool: %v", err)
	}
	if got.SchemaHash != "new" || len(got.EnumValues) != 1 {
		t.Fatalf("stale cache: GetTool returns schema hash %q, EnumValues %v, after %s", got.SchemaHash, got.EnumValues, why)
	}
	return got
}

// requireNewGuardToolFromBadger checks that GetTool, after the entry was dropped, gives the newer record and fills
// the entry with it.
func requireNewGuardToolFromBadger(t *testing.T, s *Store, why string) *ToolRecord {
	t.Helper()
	got, err := s.GetTool(guardURN)
	if err != nil {
		t.Fatalf("GetTool: %v", err)
	}
	if got.SchemaHash != "new" || len(got.EnumValues) != 1 {
		t.Fatalf("stale read: GetTool returns schema hash %q, EnumValues %v, after %s", got.SchemaHash, got.EnumValues, why)
	}
	if cached := cachedGuardTool(t, s); cached == nil || cached.SchemaHash != "new" {
		t.Fatalf("GetTool did not fill the entry with the newer record after %s: cached %+v", why, cached)
	}
	return got
}

func TestToolCacheOverlayKeepsNewerEntry(t *testing.T) {
	overlays := []struct {
		name    string
		overlay func(t *testing.T, s *Store)
		effect  func(r *ToolRecord) bool // the overlay's own effect, which the newer save reads from Badger
		strip   func(r *ToolRecord)      // removes that effect from a record
		want    string
		// refills: the overlay's background re-index reads the record after a lost compare (publishIntelligence),
		// and that GetTool may fill the entry afresh from Badger before the test looks.
		refills bool
	}{
		{
			name: "SaveIntelligence",
			overlay: func(t *testing.T, s *Store) {
				if err := s.SaveIntelligence(guardURN, &ToolIntelligence{AnalysisStatus: "hydrated:v3"}); err != nil {
					t.Fatal(err)
				}
			},
			effect:  func(r *ToolRecord) bool { return r.AnalysisStatus == "hydrated:v3" },
			strip:   func(r *ToolRecord) { r.AnalysisStatus = "" },
			want:    `AnalysisStatus "hydrated:v3"`,
			refills: true,
		},
		{
			name:    "UpdateToolUsage",
			overlay: func(_ *testing.T, s *Store) { s.UpdateToolUsage(guardURN) },
			effect:  func(r *ToolRecord) bool { return r.UsageCount == 1 },
			strip:   func(r *ToolRecord) { r.UsageCount = 0 },
			want:    "UsageCount 1",
		},
	}
	// requireLostCompareDropped checks the entry after a lost compare (owner ruling 2026-12-26, "Delete on a lost
	// compare"): the overlay deleted it, or, where the overlay re-reads the record, a fresh fill holds the newer
	// schema with the overlay's effect; then GetTool gives both.
	requireLostCompareDropped := func(t *testing.T, s *Store, refills bool, effect func(*ToolRecord) bool, want, why string) {
		t.Helper()
		cached := cachedGuardTool(t, s)
		switch {
		case cached == nil:
		case !refills:
			t.Fatalf("the overlay lost its compare-and-set but left the entry cached (schema hash %q, %+v) after %s, want it deleted", cached.SchemaHash, cached, why)
		case cached.SchemaHash != "new" || !effect(cached):
			t.Fatalf("stale cache: after a lost compare-and-set the cached entry is %+v after %s, want it deleted or a fresh fill with schema hash \"new\" and %s", cached, why, want)
		}
		got := requireNewGuardToolFromBadger(t, s, why)
		if !effect(got) {
			t.Fatalf("GetTool lacks the overlay's committed effect (%s) after %s: got %+v", want, why, got)
		}
	}
	for _, o := range overlays {
		t.Run(o.name+", newer save between peek and set", func(t *testing.T) {
			s := openGuardStore(t)
			saveGuardTool(t, s, "old")
			if cachedGuardTool(t, s) == nil {
				t.Fatal("fixture: BatchSaveTools left no cache entry to overlay")
			}
			ran := onceHook(t, &s.toolCacheCASHook, func() { saveGuardTool(t, s, "new") })
			o.overlay(t, s)
			if !*ran {
				t.Fatal("the hook did not run: the overlay never reached its compare-and-set")
			}
			requireLostCompareDropped(t, s, o.refills, o.effect, o.want,
				"the newer BatchSaveTools committed between the overlay's peek and its set")
		})
		t.Run(o.name+", newer entry lacking the overlay's effect", func(t *testing.T) {
			s := openGuardStore(t)
			saveGuardTool(t, s, "old")
			if cachedGuardTool(t, s) == nil {
				t.Fatal("fixture: BatchSaveTools left no cache entry to overlay")
			}
			// The newer save's own intel: and usage: read (badger.go, BatchSaveTools) landed before the overlay's
			// commit, so the entry it set lacks the overlay's effect; Badger holds both.
			ran := onceHook(t, &s.toolCacheCASHook, func() {
				saveGuardTool(t, s, "new")
				lagging := *cachedGuardTool(t, s)
				o.strip(&lagging)
				s.cacheToolSet(&lagging)
			})
			o.overlay(t, s)
			if !*ran {
				t.Fatal("the hook did not run: the overlay never reached its compare-and-set")
			}
			requireLostCompareDropped(t, s, o.refills, o.effect, o.want,
				"a newer entry lacking the overlay's effect was set between the overlay's peek and its set")
		})
		t.Run(o.name+", no interleaving", func(t *testing.T) {
			s := openGuardStore(t)
			saveGuardTool(t, s, "old")
			o.overlay(t, s)
			cached := cachedGuardTool(t, s)
			if cached == nil || cached.SchemaHash != "old" || !o.effect(cached) {
				t.Fatalf("the overlay did not land in the cached entry (want %s on schema hash \"old\"): got %+v", o.want, cached)
			}
		})
	}
}

func TestToolCacheFillSkipsAfterWrite(t *testing.T) {
	purge := func(t *testing.T, s *Store) {
		t.Helper()
		if err := s.PurgeStaleServerTools(guardServer, nil); err != nil {
			t.Fatalf("PurgeStaleServerTools: %v", err)
		}
	}
	requirePurged := func(t *testing.T, s *Store) {
		t.Helper()
		if cached := cachedGuardTool(t, s); cached != nil {
			t.Fatalf("stale cache: the purged record is cached again (schema hash %q) after the purge committed between the fill's read and its set", cached.SchemaHash)
		}
		if got, err := s.GetTool(guardURN); !errors.Is(err, badger.ErrKeyNotFound) {
			t.Fatalf("GetTool after the purge: record %+v, err %v, want badger.ErrKeyNotFound", got, err)
		}
	}
	getTool := getOldGuardTool

	t.Run("GetTool, newer save between read and set", func(t *testing.T) {
		s := openGuardStore(t)
		saveGuardTool(t, s, "old")
		s.Cache.Delete("tool:" + guardURN) // an eviction: the next GetTool reads Badger
		ran := onceHook(t, &s.toolCacheFillHook, func() { saveGuardTool(t, s, "new") })
		getTool(t, s)
		if !*ran {
			t.Fatal("the hook did not run: GetTool never reached its fill")
		}
		requireNewGuardTool(t, s, "the newer BatchSaveTools committed between the fill's read and its set")
	})

	t.Run("GetTool, purge between read and set", func(t *testing.T) {
		s := openGuardStore(t)
		saveGuardTool(t, s, "old")
		s.Cache.Delete("tool:" + guardURN)
		ran := onceHook(t, &s.toolCacheFillHook, func() { purge(t, s) })
		getTool(t, s)
		if !*ran {
			t.Fatal("the hook did not run: GetTool never reached its fill")
		}
		requirePurged(t, s)
	})

	t.Run("GetTool, intelligence saved between read and set", func(t *testing.T) {
		s := openGuardStore(t)
		saveGuardTool(t, s, "old")
		s.Cache.Delete("tool:" + guardURN)
		ran := onceHook(t, &s.toolCacheFillHook, func() {
			if err := s.SaveIntelligence(guardURN, &ToolIntelligence{AnalysisStatus: "hydrated:v3"}); err != nil {
				t.Error(err)
			}
		})
		getTool(t, s)
		if !*ran {
			t.Fatal("the hook did not run: GetTool never reached its fill")
		}
		// The intelligence save's background re-index may fill the entry afresh; it must never hold the fill's copy,
		// read before the intelligence committed.
		if cached := cachedGuardTool(t, s); cached != nil && cached.AnalysisStatus != "hydrated:v3" {
			t.Fatalf("stale cache: the cached entry has AnalysisStatus %q after the intelligence committed between the fill's read and its set, want \"hydrated:v3\" or no entry", cached.AnalysisStatus)
		}
		got, err := s.GetTool(guardURN)
		if err != nil {
			t.Fatalf("GetTool: %v", err)
		}
		if got.AnalysisStatus != "hydrated:v3" {
			t.Fatalf("stale cache: GetTool returns AnalysisStatus %q, want \"hydrated:v3\"", got.AnalysisStatus)
		}
	})

	t.Run("GetTool, second fill then intelligence overlay between read and set", testFillSecondFillThenOverlay)

	t.Run("GetTool, wipe between read and set", func(t *testing.T) {
		s := openGuardStore(t)
		saveGuardTool(t, s, "old")
		s.Cache.Delete("tool:" + guardURN)
		ran := onceHook(t, &s.toolCacheFillHook, func() {
			if err := s.WipeDatabase(); err != nil {
				t.Error(err)
			}
		})
		getTool(t, s)
		if !*ran {
			t.Fatal("the hook did not run: GetTool never reached its fill")
		}
		if cached := cachedGuardTool(t, s); cached != nil {
			t.Fatalf("stale cache: the wiped record is cached again (schema hash %q) after the wipe ran between the fill's read and its set", cached.SchemaHash)
		}
		if got, err := s.GetTool(guardURN); !errors.Is(err, badger.ErrKeyNotFound) {
			t.Fatalf("GetTool after the wipe: record %+v, err %v, want badger.ErrKeyNotFound", got, err)
		}
	})

	t.Run("WarmCache, purge between read and set", func(t *testing.T) {
		s := openGuardStore(t)
		saveGuardTool(t, s, "old")
		s.Cache.Delete("tool:" + guardURN)
		ran := onceHook(t, &s.toolCacheFillHook, func() { purge(t, s) })
		if warmed := s.WarmCache(); warmed != 0 {
			t.Fatalf("WarmCache warmed %d records, want 0: its only record was purged before its set", warmed)
		}
		if !*ran {
			t.Fatal("the hook did not run: WarmCache never reached its fill")
		}
		requirePurged(t, s)
	})

	t.Run("GetTool and WarmCache, no interleaving", func(t *testing.T) {
		s := openGuardStore(t)
		saveGuardTool(t, s, "old")
		s.Cache.Delete("tool:" + guardURN)
		getTool(t, s)
		if cached := cachedGuardTool(t, s); cached == nil || cached.SchemaHash != "old" {
			t.Fatalf("GetTool's fill did not land: cached %+v", cached)
		}
		s.Cache.Delete("tool:" + guardURN)
		if warmed := s.WarmCache(); warmed != 1 {
			t.Fatalf("WarmCache warmed %d records, want 1", warmed)
		}
		if cached := cachedGuardTool(t, s); cached == nil || cached.SchemaHash != "old" {
			t.Fatalf("WarmCache's fill did not land: cached %+v", cached)
		}
	})
}

// getOldGuardTool runs a cold GetTool whose read precedes the fill hook, so it reads the "old" build.
func getOldGuardTool(t *testing.T, s *Store) {
	t.Helper()
	got, err := s.GetTool(guardURN)
	if err != nil {
		t.Fatalf("GetTool: %v", err)
	}
	if got.SchemaHash != "old" {
		t.Fatalf("fixture: the cold GetTool read schema hash %q, want \"old\" (its read precedes the hook)", got.SchemaHash)
	}
}

// testFillSecondFillThenOverlay is review finding 1 of deviation 16 pass 2: the overlay's record of a write at its
// compare-and-set. Fill B sets the entry that fill A's read predates, and the intelligence overlay replaces B's
// entry by compare-and-set; only that record keeps A's older copy, read before the intelligence committed, from
// overwriting the overlaid entry.
func testFillSecondFillThenOverlay(t *testing.T) {
	s := openGuardStore(t)
	saveGuardTool(t, s, "old")
	s.Cache.Delete("tool:" + guardURN)
	ran := onceHook(t, &s.toolCacheFillHook, func() {
		// B: a cold GetTool that fills the entry (the hook is already cleared, so B's fill runs no hook).
		if _, err := s.GetTool(guardURN); err != nil {
			t.Errorf("fill B: GetTool: %v", err)
			return
		}
		if cachedGuardTool(t, s) == nil {
			t.Error("fixture: fill B left no cache entry for the overlay to replace")
			return
		}
		if err := s.SaveIntelligence(guardURN, &ToolIntelligence{AnalysisStatus: "hydrated:v3"}); err != nil {
			t.Error(err)
			return
		}
		if cached := cachedGuardTool(t, s); cached == nil || cached.AnalysisStatus != "hydrated:v3" {
			t.Errorf("fixture: the overlay did not replace fill B's entry by compare-and-set: cached %+v", cached)
		}
	})
	getOldGuardTool(t, s)
	if !*ran {
		t.Fatal("the hook did not run: GetTool never reached its fill")
	}
	cached := cachedGuardTool(t, s)
	if cached == nil || cached.AnalysisStatus != "hydrated:v3" {
		status := "<absent>"
		if cached != nil {
			status = cached.AnalysisStatus
		}
		t.Fatalf("stale cache: the cached entry has AnalysisStatus %q after fill B and the intelligence overlay ran between fill A's read and its set, want \"hydrated:v3\" (fill A's older copy overwrote the overlaid entry)", status)
	}
	got, err := s.GetTool(guardURN)
	if err != nil {
		t.Fatalf("GetTool: %v", err)
	}
	if got.AnalysisStatus != "hydrated:v3" {
		t.Fatalf("stale cache: GetTool returns AnalysisStatus %q, want \"hydrated:v3\"", got.AnalysisStatus)
	}
}
