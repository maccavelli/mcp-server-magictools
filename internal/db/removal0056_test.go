package db

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/blevesearch/bleve/v2/mapping"
	badger "github.com/dgraph-io/badger/v4"

	"github.com/maccavelli/mcp-server-magictools/internal/vector"
)

// This file is on 0056 D43's exclusion list: it is the one place in the
// package that may name what the removal deleted.

// searchURNs runs the lexical leg in user land and returns the hit URNs.
func searchURNs(t *testing.T, s *Store, q string) map[string]bool {
	t.Helper()
	res, err := s.Index.Search(context.Background(), q, "", "", DomainUserLand)
	if err != nil {
		t.Fatalf("Search(%q): %v", q, err)
	}
	got := make(map[string]bool, len(res.Hits))
	for _, h := range res.Hits {
		got[h.ID] = true
	}
	return got
}

// TestBleveSchemaV8 pins 0056 D4 and D20: a new index records schema v8, and
// its mapping holds no role, requires or triggers field and no intent_cache
// document type.
func TestBleveSchemaV8(t *testing.T) {
	dir := t.TempDir()
	si, err := NewSearchIndex(dir)
	if err != nil {
		t.Fatalf("NewSearchIndex: %v", err)
	}
	defer si.Close()

	vb, err := os.ReadFile(filepath.Join(dir, "bleve_index", ".schema_version"))
	if err != nil {
		t.Fatalf("read .schema_version: %v", err)
	}
	if string(vb) != "v8" {
		t.Errorf(".schema_version = %q, want v8", vb)
	}

	im, ok := si.GetUnderlyingIndex().Mapping().(*mapping.IndexMappingImpl)
	if !ok {
		t.Fatalf("index mapping is %T, want *mapping.IndexMappingImpl", si.GetUnderlyingIndex().Mapping())
	}
	if _, found := im.TypeMapping["intent_cache"]; found {
		t.Error("the intent_cache document mapping is still registered")
	}
	tool, found := im.TypeMapping["tool"]
	if !found {
		t.Fatal("the tool document mapping is missing")
	}
	for _, field := range []string{"role", "requires", "triggers"} {
		if _, has := tool.Properties[field]; has {
			t.Errorf("the tool mapping still maps %q", field)
		}
	}
	if _, has := tool.Properties["urn"]; !has {
		t.Error("the tool mapping lost urn; the property check is not reading the mapping")
	}
}

// TestBleveSchemaV8Rebuild pins 0056 D29 and D44: a store whose index carries
// a v7 .schema_version is rebuilt on open; after a synchronous
// ReindexAllTools the version file reads v8 and a fixed query returns the tool
// seeded in Badger. It does not wait on NewStore's background reindex.
func TestBleveSchemaV8Rebuild(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	const urn = "fixture:quokka_lookup"
	if err := s.SaveTool(&ToolRecord{URN: urn, Name: "quokka_lookup", Server: "fixture",
		Description: "Finds a quokka by its burrow", Category: "fixture"}); err != nil {
		t.Fatalf("SaveTool: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	versionFile := filepath.Join(dir, "bleve_index", ".schema_version")
	if err := os.WriteFile(versionFile, []byte("v7"), 0o600); err != nil {
		t.Fatalf("write v7 version: %v", err)
	}

	s, err = NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore (reopen): %v", err)
	}
	defer s.Close()
	if err := s.ReindexAllTools(); err != nil {
		t.Fatalf("ReindexAllTools: %v", err)
	}

	vb, err := os.ReadFile(versionFile)
	if err != nil {
		t.Fatalf("read .schema_version: %v", err)
	}
	if string(vb) != "v8" {
		t.Errorf("schema_version after reopen = %q, want v8", vb)
	}
	if !searchURNs(t, s, "quokka")[urn] {
		t.Errorf("query %q did not return %s after the rebuild", "quokka", urn)
	}
}

// TestLegacyToolRecordDAGKeysIgnored pins 0056 D13: a stored record written
// before the removal, carrying the seven dropped keys, reads back with its
// other fields intact, and saving it again writes none of the dropped keys.
func TestLegacyToolRecordDAGKeysIgnored(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer s.Close()

	const urn = "legacy:compose"
	dropped := []string{"role", "phase", "requires", "triggers", "input_contract", "output_contract", "depends_on"}
	legacy := map[string]any{
		"urn": urn, "name": "compose", "server": "legacy",
		"description": "Composes things", "category": "legacy",
		"role": "MUTATOR", "phase": 3,
		"requires": []string{"legacy:discover"}, "triggers": []string{"legacy:review"},
		"input_contract": "in", "output_contract": "out",
		"depends_on": []string{"legacy:discover"},
	}
	raw, err := json.Marshal(legacy)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.DB.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte("tool:"+urn), raw)
	}); err != nil {
		t.Fatalf("seed legacy record: %v", err)
	}

	rec, err := s.GetTool(urn)
	if err != nil {
		t.Fatalf("GetTool on a legacy record: %v", err)
	}
	if rec.Name != "compose" || rec.Description != "Composes things" || rec.Server != "legacy" {
		t.Fatalf("legacy record read back as %+v", rec)
	}

	if err := s.SaveTool(rec); err != nil {
		t.Fatalf("SaveTool: %v", err)
	}
	var stored []byte
	if err := s.DB.View(func(txn *badger.Txn) error {
		item, gErr := txn.Get([]byte("tool:" + urn))
		if gErr != nil {
			return gErr
		}
		stored, gErr = item.ValueCopy(nil)
		return gErr
	}); err != nil {
		t.Fatalf("read stored record: %v", err)
	}
	var round map[string]any
	if err := json.Unmarshal(stored, &round); err != nil {
		t.Fatalf("decode stored record: %v", err)
	}
	for _, key := range dropped {
		if _, has := round[key]; has {
			t.Errorf("the re-saved record still writes %q: %s", key, stored)
		}
	}
	if round["name"] != "compose" {
		t.Errorf("the re-saved record lost its name: %s", stored)
	}
}

// TestRoleTagStrippedFromIndex pins 0056 D21: a description carrying a
// [ROLE: ...] tag is indexed without the tag's tokens.
func TestRoleTagStrippedFromIndex(t *testing.T) {
	desc := "[ROLE: MUTATOR] Rewrites gizmo files"
	if got := ToBleveDoc(&ToolRecord{URN: "x:y", Description: desc}).Description; got != "Rewrites gizmo files" {
		t.Errorf("indexed description = %q, want the tag stripped", got)
	}

	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer s.Close()
	const urn = "fixture:gizmo_rewrite"
	if err := s.SaveTool(&ToolRecord{URN: urn, Name: "gizmo_rewrite", Server: "fixture",
		Description: desc, Category: "fixture"}); err != nil {
		t.Fatalf("SaveTool: %v", err)
	}
	if !searchURNs(t, s, "gizmo")[urn] {
		t.Fatalf("query %q did not return %s; the search check is not reading the index", "gizmo", urn)
	}
	if searchURNs(t, s, "mutator")[urn] {
		t.Errorf("query %q returned %s: the [ROLE:] tag was indexed", "mutator", urn)
	}
}

// TestUserLandSearchesBrainstormAndGoModernizer pins 0056 D40: in user land,
// a query that names neither server returns brainstorm's and go-modernizer's
// tools like any other server's.
func TestUserLandSearchesBrainstormAndGoModernizer(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer s.Close()
	tools := []*ToolRecord{
		{URN: serverBrainstorm + ":diverge", Name: "diverge", Server: serverBrainstorm,
			Description: "Generates divergent wombat ideas", Category: "thinking"},
		{URN: serverGoModernizer + ":modernize", Name: "modernize", Server: serverGoModernizer,
			Description: "Modernizes legacy wombat code", Category: "code"},
	}
	for _, rec := range tools {
		if err := s.SaveTool(rec); err != nil {
			t.Fatalf("SaveTool %s: %v", rec.URN, err)
		}
	}
	const q = "wombat"
	for _, rec := range tools {
		if strings.Contains(q, rec.Server) {
			t.Fatalf("the query %q names %s; the test needs a query that names neither", q, rec.Server)
		}
	}
	got := searchURNs(t, s, q)
	for _, rec := range tools {
		if !got[rec.URN] {
			t.Errorf("user-land query %q did not return %s (hits %v)", q, rec.URN, got)
		}
	}
}

// legacyToolRecords are the four native tool records the pipeline toolset left behind (0056 D41).
var legacyToolRecords = []string{
	"magictools:execute_pipeline",
	"magictools:validate_pipeline_step",
	"magictools:cross_server_quality_gate",
	"magictools:generate_audit_report",
}

// TestLegacyDataSweep pins 0056 D41's Badger half: a store written before the
// removal (no sweep marker) holding synergy: keys, the four old native tool
// records and live records is reopened; afterwards no synergy: key and none of
// the four records remain in Badger or Bleve, the live records do, and the
// marker is set; a later open deletes nothing.
func TestLegacyDataSweep(t *testing.T) {
	dir := t.TempDir()
	s, err := NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	// A store from before the removal carries the legacy data and no marker.
	if err := s.DB.Update(func(txn *badger.Txn) error {
		if dErr := txn.Delete([]byte(legacySweepMarker)); dErr != nil {
			return dErr
		}
		if sErr := txn.Set([]byte("synergy:success:it:abc"), []byte("7")); sErr != nil {
			return sErr
		}
		return txn.Set([]byte("synergy:penalty:pruned:srv:tool"), []byte("2"))
	}); err != nil {
		t.Fatalf("seed legacy keys: %v", err)
	}
	for _, urn := range legacyToolRecords {
		name := strings.TrimPrefix(urn, "magictools:")
		if err := s.SaveTool(&ToolRecord{URN: urn, Name: name, Server: "magictools",
			Description: "Legacy quagga orchestration " + name, Category: "orchestration"}); err != nil {
			t.Fatalf("SaveTool %s: %v", urn, err)
		}
	}
	live := []string{"magictools:align_tools", "fixture:quagga_count"}
	if err := s.SaveTool(&ToolRecord{URN: live[0], Name: "align_tools", Server: "magictools",
		Description: "Finds the quagga tool for a query", Category: "discovery"}); err != nil {
		t.Fatalf("SaveTool live native: %v", err)
	}
	if err := s.SaveTool(&ToolRecord{URN: live[1], Name: "quagga_count", Server: "fixture",
		Description: "Counts quagga herds", Category: "fixture"}); err != nil {
		t.Fatalf("SaveTool live fixture: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	s, err = NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore (reopen): %v", err)
	}
	if prefixPresent(t, s, "synergy:") {
		t.Error("a synergy: key survived the sweep")
	}
	hits := searchURNs(t, s, "quagga")
	for _, urn := range legacyToolRecords {
		if keyPresent(t, s, "tool:"+urn) {
			t.Errorf("Badger still holds %s", urn)
		}
		if hits[urn] {
			t.Errorf("the search index still returns %s", urn)
		}
	}
	for _, urn := range live {
		if !keyPresent(t, s, "tool:"+urn) {
			t.Errorf("the sweep removed the live record %s", urn)
		}
		if !hits[urn] {
			t.Errorf("the search index lost the live record %s (hits %v)", urn, hits)
		}
	}
	if !keyPresent(t, s, legacySweepMarker) {
		t.Error("the sweep marker was not written")
	}

	// Once marked, a later open deletes nothing.
	if err := s.DB.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte("synergy:success:late"), []byte("1"))
	}); err != nil {
		t.Fatalf("seed late key: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	s, err = NewStore(dir)
	if err != nil {
		t.Fatalf("NewStore (second reopen): %v", err)
	}
	defer s.Close()
	if !keyPresent(t, s, "synergy:success:late") {
		t.Error("the sweep ran again on a store that carries its marker")
	}
}

// TestLegacyFailNodesSwept pins 0056 D41's HNSW half: once the engine is up,
// one pass drops every fail: node and the old native tools' nodes, keeps the
// live tool's node, and SearchWithScores then returns the tool. Without an
// enabled engine (nil, or present with no embedder) the pass does nothing and
// writes no marker; it writes none either while the Badger half's marker is
// absent, or when the rebuilt graph could not be saved (Phase 3 pass 2,
// 2026-12-26); once marked, it does not run again. An orphan the by-name pass
// does not name is dropped by the orphan pass, no sync running (Phase 3 pass 4,
// deviation 14; pass 3 kept it for the GC tick).
func TestLegacyFailNodesSwept(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer s.Close()
	const tool = "fixture:okapi_lookup"
	if err := s.SaveTool(&ToolRecord{URN: tool, Name: "okapi_lookup", Server: "fixture",
		Description: "Looks up an okapi", Category: "fixture"}); err != nil {
		t.Fatalf("SaveTool: %v", err)
	}

	ctx := context.Background()
	if n := s.SweepLegacyVectorNodes(ctx, nil); n != 0 {
		t.Errorf("SweepLegacyVectorNodes(nil) = %d, want 0", n)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Fatal("the vector sweep marked itself done with no engine")
	}

	emb := &hashEmbedder{dims: 32}
	vec, err := emb.Embed(ctx, "okapi lookup")
	if err != nil {
		t.Fatal(err)
	}
	failNode := "fail:" + tool + ":abc123"
	// seeded returns an engine saving to graphPath that holds the live tool, a fail: node and an old native tool.
	seeded := func(graphPath string) *vector.Engine {
		t.Helper()
		e := vector.NewTestEngineAt(emb, 32, graphPath)
		for _, id := range []string{tool, failNode, legacyToolRecords[0]} {
			if err := e.AddVector(ctx, id, vec); err != nil {
				t.Fatalf("AddVector %s: %v", id, err)
			}
		}
		return e
	}

	// An engine that is present but disabled (no embedder) is no engine.
	if n := s.SweepLegacyVectorNodes(ctx, vector.NewTestEngine(nil, 32)); n != 0 {
		t.Errorf("SweepLegacyVectorNodes(disabled engine) = %d, want 0", n)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Fatal("the vector sweep marked itself done with a disabled engine")
	}

	// While the Badger half has not completed, the old records are still tool: keys: no pass, no marker.
	if err := s.DB.Update(func(txn *badger.Txn) error { return txn.Delete([]byte(legacySweepMarker)) }); err != nil {
		t.Fatalf("drop the Badger sweep marker: %v", err)
	}
	pending := seeded(filepath.Join(t.TempDir(), "graph.blob"))
	if n := s.SweepLegacyVectorNodes(ctx, pending); n != 0 || !pending.HasDocument(failNode) {
		t.Errorf("with the Badger half pending: pruned %d, fail: node present %v; want 0 and true", n, pending.HasDocument(failNode))
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Fatal("the vector sweep marked itself done before the Badger half")
	}
	if err := s.DB.Update(func(txn *badger.Txn) error {
		return txn.Set([]byte(legacySweepMarker), []byte("test"))
	}); err != nil {
		t.Fatalf("restore the Badger sweep marker: %v", err)
	}

	// A rebuilt graph that cannot be saved leaves the pass to run again at the next boot.
	unsaved := seeded(filepath.Join(t.TempDir(), "no-such-dir", "graph.blob"))
	if n := s.SweepLegacyVectorNodes(ctx, unsaved); n != 2 {
		t.Errorf("SweepLegacyVectorNodes(unsaveable engine) pruned %d nodes, want 2", n)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Fatal("the vector sweep marked itself done though its graph was not saved")
	}

	graphPath := filepath.Join(t.TempDir(), "graph.blob")
	e := seeded(graphPath)
	// An orphan D41's by-name pass does not name (no tool: key, neither fail: nor an old tool) is the orphan
	// pass's, which runs here because no sync is running (deviation 14; that the by-name pass alone keeps it is
	// TestLegacyOrphanPass's sync-held leg).
	const otherOrphan = "fixture:retired_tool"
	if err := e.AddVector(ctx, otherOrphan, vec); err != nil {
		t.Fatal(err)
	}
	if n := s.SweepLegacyVectorNodes(ctx, e); n != 3 {
		t.Errorf("SweepLegacyVectorNodes pruned %d nodes, want 3 (the fail: node and the old tool by name, the other orphan by the orphan pass)", n)
	}
	if _, err := os.Stat(graphPath); err != nil {
		t.Errorf("the rebuilt graph was not saved: %v", err)
	}
	if e.HasDocument(failNode) {
		t.Error("the fail: node survived the sweep")
	}
	if e.HasDocument(legacyToolRecords[0]) {
		t.Errorf("the node of %s survived the sweep", legacyToolRecords[0])
	}
	if !e.HasDocument(tool) {
		t.Fatal("the sweep pruned the live tool's node")
	}
	if e.HasDocument(otherOrphan) {
		t.Errorf("the orphan pass kept %s, which no tool: record names", otherOrphan)
	}
	res, err := e.SearchWithScores(ctx, "okapi lookup", 10)
	if err != nil {
		t.Fatalf("SearchWithScores: %v", err)
	}
	sawTool := false
	for _, r := range res {
		if strings.HasPrefix(r.Key, "fail:") {
			t.Errorf("SearchWithScores returned the fail: node %s", r.Key)
		}
		sawTool = sawTool || r.Key == tool
	}
	if !sawTool {
		t.Errorf("SearchWithScores = %v, want %s", res, tool)
	}
	if !keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the vector sweep marker was not written")
	}

	// Once marked, the pass does not run again.
	if err := e.AddVector(ctx, failNode, vec); err != nil {
		t.Fatal(err)
	}
	if n := s.SweepLegacyVectorNodes(ctx, e); n != 0 || !e.HasDocument(failNode) {
		t.Errorf("a marked store swept again: pruned %d, fail: node present %v", n, e.HasDocument(failNode))
	}
}

// savedGraphCtx is a context whose Err reports context.Canceled once the graph
// file at path exists: the pass has saved, and the sweep's last check, before
// its marker, sees the cancel. No clock decides it.
type savedGraphCtx struct {
	context.Context
	path string
}

func (c savedGraphCtx) Err() error {
	if _, err := os.Stat(c.path); err == nil {
		return context.Canceled
	}
	return nil
}

// TestLegacyVectorSweepCancelAndBusy pins 0056 D41's background sweep (PLAN
// deviation 13): it writes no marker when its context has ended, before the
// pass or after the pass saved, nor when another prune pass holds the engine;
// each time it runs again at the next boot, and then marks itself done.
func TestLegacyVectorSweepCancelAndBusy(t *testing.T) {
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	defer s.Close()
	if !keyPresent(t, s, legacySweepMarker) {
		t.Fatal("the Badger half's marker is absent after NewStore")
	}
	// The live tool's record, so the orphan pass that follows the by-name pass keeps its node (deviation 14).
	if err := s.SaveTool(&ToolRecord{URN: "fixture:okapi_lookup", Name: "okapi_lookup", Server: "fixture",
		Description: "Looks up an okapi", Category: "fixture"}); err != nil {
		t.Fatalf("SaveTool: %v", err)
	}

	ctx := context.Background()
	emb := &hashEmbedder{dims: 32}
	vec, err := emb.Embed(ctx, "okapi lookup")
	if err != nil {
		t.Fatal(err)
	}
	failNode := "fail:fixture:okapi_lookup:abc123"
	seeded := func(graphPath string) *vector.Engine {
		t.Helper()
		e := vector.NewTestEngineAt(emb, 32, graphPath)
		for _, id := range []string{"fixture:okapi_lookup", failNode, legacyToolRecords[0]} {
			if err := e.AddVector(ctx, id, vec); err != nil {
				t.Fatalf("AddVector %s: %v", id, err)
			}
		}
		return e
	}

	// Cancelled before the pass: nothing pruned, nothing saved, no marker.
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	graphPath := filepath.Join(t.TempDir(), "graph.blob")
	e := seeded(graphPath)
	if n := s.SweepLegacyVectorNodes(cancelled, e); n != 0 || !e.HasDocument(failNode) {
		t.Errorf("a cancelled sweep: pruned %d, fail: node present %v; want 0 and true", n, e.HasDocument(failNode))
	}
	if _, statErr := os.Stat(graphPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("a cancelled sweep saved the graph: stat = %v", statErr)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Fatal("the vector sweep marked itself done though its context was cancelled before the pass")
	}

	// Cancelled after the pass saved: the graph is on disk, but the marker is not written.
	if n := s.SweepLegacyVectorNodes(savedGraphCtx{Context: ctx, path: graphPath}, e); n != 2 {
		t.Errorf("a sweep cancelled after its save pruned %d nodes, want 2", n)
	}
	if _, statErr := os.Stat(graphPath); statErr != nil {
		t.Errorf("the pass did not save the graph: %v", statErr)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Fatal("the vector sweep marked itself done though its context was cancelled before the marker")
	}

	// Busy: a pass tried while another prune pass holds the engine prunes nothing and writes no marker.
	busy := seeded(filepath.Join(t.TempDir(), "graph.blob"))
	var (
		ran      bool
		inside   int
		insideOK bool
	)
	restore := vector.SetPruneHeldHookForTest(func(held *vector.Engine) {
		if held != busy || ran {
			return
		}
		ran = true
		inside = s.SweepLegacyVectorNodes(ctx, busy)
		insideOK = busy.HasDocument(failNode)
	})
	busy.PruneOrphanedNodes(map[string]bool{"fixture:okapi_lookup": true, failNode: true, legacyToolRecords[0]: true})
	restore()
	if !ran {
		t.Fatal("the held-lock hook never ran")
	}
	if inside != 0 || !insideOK {
		t.Errorf("a sweep while another pass holds the engine: pruned %d, fail: node present %v; want 0 and true", inside, insideOK)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Fatal("the vector sweep marked itself done though another prune pass held the engine")
	}

	// The next boot's pass, free and live, completes and marks itself done.
	if n := s.SweepLegacyVectorNodes(ctx, busy); n != 2 {
		t.Errorf("the next boot's sweep pruned %d nodes, want 2", n)
	}
	if !keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the vector sweep marker was not written by the uncancelled, unbusy pass")
	}
}

// orphanPassFixture returns a store holding the tool: records of two live tools and an engine, saving to a fresh
// path, that holds those tools' nodes, the given extra nodes and an orphan no record names (0056 D41, PLAN
// deviation 14).
func orphanPassFixture(t *testing.T, extra ...string) (s *Store, e *vector.Engine, graphPath string) {
	t.Helper()
	s, err := NewStore(t.TempDir())
	if err != nil {
		t.Fatalf("NewStore: %v", err)
	}
	t.Cleanup(func() { _ = s.Close() })
	for _, urn := range orphanPassLive {
		name := strings.TrimPrefix(urn, "fixture:")
		if err := s.SaveTool(&ToolRecord{URN: urn, Name: name, Server: "fixture",
			Description: "Fixture tool " + name, Category: "fixture"}); err != nil {
			t.Fatalf("SaveTool %s: %v", urn, err)
		}
	}
	ctx := context.Background()
	emb := &hashEmbedder{dims: 32}
	graphPath = filepath.Join(t.TempDir(), "graph.blob")
	e = vector.NewTestEngineAt(emb, 32, graphPath)
	ids := append(append([]string{}, orphanPassLive...), extra...)
	ids = append(ids, orphanPassOrphan)
	for _, id := range ids {
		vec, err := emb.Embed(ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if err := e.AddVector(ctx, id, vec); err != nil {
			t.Fatalf("AddVector %s: %v", id, err)
		}
	}
	return s, e, graphPath
}

var (
	// orphanPassLive are the fixture's tools with a tool: record.
	orphanPassLive = []string{"fixture:okapi_lookup", "fixture:quoll_count"}
	// orphanPassOrphan is a node no tool: record names and the by-name pass does not name.
	orphanPassOrphan = "fixture:retired_tool"
	// orphanPassFail is a node the by-name pass drops.
	orphanPassFail = "fail:fixture:okapi_lookup:abc123"
)

// holdPrune starts a GC-path prune pass on e that keeps every node and holds the engine's prune lock until the
// returned func is called; the func waits for the pass to end. No clock: the pass parks in the held-lock hook.
func holdPrune(t *testing.T, e *vector.Engine) (release func()) {
	t.Helper()
	keep := make(map[string]bool)
	for _, k := range e.Keys() {
		keep[k] = true
	}
	held, rel, done := make(chan struct{}), make(chan struct{}), make(chan struct{})
	// Only the first pass parks; any later pass that reaches the hook (one that took no lock) goes straight on.
	var parked atomic.Bool
	restore := vector.SetPruneHeldHookForTest(func(h *vector.Engine) {
		if h != e || !parked.CompareAndSwap(false, true) {
			return
		}
		close(held)
		<-rel
	})
	go func() {
		defer close(done)
		e.PruneOrphanedNodes(keep)
	}()
	<-held
	var relOnce sync.Once
	return func() {
		relOnce.Do(func() {
			close(rel)
			<-done
			restore()
		})
	}
}

// assertLiveKept fails the test for each live tool whose node is gone.
func assertLiveKept(t *testing.T, e *vector.Engine, leg string) {
	t.Helper()
	for _, urn := range orphanPassLive {
		if !e.HasDocument(urn) {
			t.Errorf("%s: the node of %s, whose tool: record exists, was dropped", leg, urn)
		}
	}
}

// TestLegacyOrphanPass pins 0056 D41's full orphan pass (owner ruling 2026-12-26, "Both: by-name now, plus a full
// orphan pass only when no sync is running"; PLAN deviation 14). Idle, the sweep drops the by-name nodes and an
// orphan no tool: record names, keeps every node whose record exists, saves and marks itself done. With a sync
// running, the by-name pass runs and keeps the orphan, the orphan pass waits, and a context ending there leaves no
// marker; once the sync ends, the pass runs. A sync begun while the pass holds the engine stops it with nothing
// dropped, nothing saved and no marker. A record and its node written just before the pass takes the graph lock,
// outside the gate, are kept. No test leg waits on a clock: the hooks run at the wait and inside the held lock.
func TestLegacyOrphanPass(t *testing.T) {
	for _, leg := range []struct {
		name string
		run  func(*testing.T)
	}{
		{"idle", orphanPassIdle},
		{"sync running: waits, keeps the orphan, no marker when the context ends", orphanPassSyncRunningCancelled},
		{"sync running: runs once the sync ends", orphanPassSyncEnds},
		{"cancelled after the orphan pass saved", orphanPassCancelledAfterSave},
		{"busy orphan pass: no marker", orphanPassBusy},
		{"busy by-name pass ends the sweep", orphanPassByNameBusy},
		{"a sync begun during the pass stops it", orphanPassSyncBegins},
		{"a record written before the graph lock is kept", orphanPassFreshRecord},
	} {
		t.Run(leg.name, leg.run)
	}
}

// orphanPassIdle is TestLegacyOrphanPass's leg "idle".
func orphanPassIdle(t *testing.T) {
	ctx := context.Background()
	s, e, graphPath := orphanPassFixture(t, orphanPassFail, legacyToolRecords[0])
	if n := s.SweepLegacyVectorNodes(ctx, e); n != 3 {
		t.Errorf("an idle sweep pruned %d nodes, want 3 (the fail: node, the old tool, the orphan)", n)
	}
	if e.HasDocument(orphanPassOrphan) {
		t.Errorf("an idle sweep kept %s, which no tool: record names", orphanPassOrphan)
	}
	if e.HasDocument(orphanPassFail) || e.HasDocument(legacyToolRecords[0]) {
		t.Error("an idle sweep kept a node the by-name pass names")
	}
	assertLiveKept(t, e, "idle")
	if _, err := os.Stat(graphPath); err != nil {
		t.Errorf("the rebuilt graph was not saved: %v", err)
	}
	if !keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("an idle sweep did not mark itself done")
	}
}

// orphanPassSyncRunningCancelled is TestLegacyOrphanPass's leg "sync running: waits, keeps the orphan, no marker when the context ends".
func orphanPassSyncRunningCancelled(t *testing.T) {
	ctx := context.Background()
	s, e, _ := orphanPassFixture(t, orphanPassFail)
	end := s.BeginToolSync()
	defer end()
	sweepCtx, cancel := context.WithCancel(ctx)
	defer cancel()
	var waited, orphanAtWait, failAtWait bool
	orphanPassWaitHook = func() {
		if waited {
			return
		}
		waited = true
		orphanAtWait = e.HasDocument(orphanPassOrphan)
		failAtWait = e.HasDocument(orphanPassFail)
		cancel()
	}
	defer func() { orphanPassWaitHook = nil }()

	n := s.SweepLegacyVectorNodes(sweepCtx, e)
	if !waited {
		t.Fatal("the orphan pass did not wait for the running sync")
	}
	if failAtWait {
		t.Error("the by-name pass had not dropped the fail: node when the orphan pass waited")
	}
	if !orphanAtWait {
		t.Errorf("the by-name pass dropped %s, an orphan it does not name, while a sync was running", orphanPassOrphan)
	}
	if n != 1 || !e.HasDocument(orphanPassOrphan) {
		t.Errorf("a sweep whose context ended while a sync ran: pruned %d, orphan present %v; want 1 and true",
			n, e.HasDocument(orphanPassOrphan))
	}
	assertLiveKept(t, e, "sync running")
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the sweep marked itself done though its orphan pass never ran")
	}
}

// orphanPassSyncEnds is TestLegacyOrphanPass's leg "sync running: runs once the sync ends".
func orphanPassSyncEnds(t *testing.T) {
	ctx := context.Background()
	s, e, _ := orphanPassFixture(t)
	end := s.BeginToolSync()
	var waits int
	orphanPassWaitHook = func() {
		waits++
		end()
	}
	defer func() { orphanPassWaitHook = nil }()

	if n := s.SweepLegacyVectorNodes(ctx, e); n != 1 || e.HasDocument(orphanPassOrphan) {
		t.Errorf("a sweep after the sync ended: pruned %d, orphan present %v; want 1 and false", n, e.HasDocument(orphanPassOrphan))
	}
	if waits != 1 {
		t.Errorf("the orphan pass waited %d times, want 1", waits)
	}
	assertLiveKept(t, e, "after the sync")
	if !keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the sweep did not mark itself done once its orphan pass ran")
	}
}

// orphanPassCancelledAfterSave is TestLegacyOrphanPass's leg "cancelled after the orphan pass saved".
func orphanPassCancelledAfterSave(t *testing.T) {
	ctx := context.Background()
	// The by-name pass has nothing to drop and saves nothing, so the graph file is the orphan pass's.
	s, e, graphPath := orphanPassFixture(t)
	if n := s.SweepLegacyVectorNodes(savedGraphCtx{Context: ctx, path: graphPath}, e); n != 1 {
		t.Errorf("a sweep cancelled after its orphan pass saved pruned %d nodes, want 1", n)
	}
	if _, statErr := os.Stat(graphPath); statErr != nil {
		t.Errorf("the orphan pass did not save the graph: %v", statErr)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the vector sweep marked itself done though its context was cancelled before the marker")
	}
}

// orphanPassBusy is TestLegacyOrphanPass's leg "busy orphan pass: no marker".
func orphanPassBusy(t *testing.T) {
	ctx := context.Background()
	s, e, graphPath := orphanPassFixture(t)
	end := s.BeginToolSync()
	var release func()
	orphanPassWaitHook = func() {
		if release != nil {
			return
		}
		// Another prune pass takes the engine while the orphan pass waits; then the sync ends.
		release = holdPrune(t, e)
		end()
	}
	defer func() { orphanPassWaitHook = nil }()
	n := s.SweepLegacyVectorNodes(ctx, e)
	if release == nil {
		t.Fatal("the orphan pass did not wait for the running sync")
	}
	release()
	if n != 0 || !e.HasDocument(orphanPassOrphan) {
		t.Errorf("an orphan pass on a busy engine: pruned %d, orphan present %v; want 0 and true", n, e.HasDocument(orphanPassOrphan))
	}
	if _, statErr := os.Stat(graphPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("an orphan pass on a busy engine saved the graph: stat = %v", statErr)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the sweep marked itself done though another prune pass held the engine for its orphan pass")
	}
}

// orphanPassByNameBusy is TestLegacyOrphanPass's leg "busy by-name pass ends the sweep".
func orphanPassByNameBusy(t *testing.T) {
	ctx := context.Background()
	s, e, _ := orphanPassFixture(t, orphanPassFail)
	release := holdPrune(t, e)
	end := s.BeginToolSync()
	var waited bool
	orphanPassWaitHook = func() {
		if waited {
			return
		}
		// Reached only if the sweep went on past a busy by-name pass: free the engine and end the sync.
		waited = true
		release()
		end()
	}
	defer func() { orphanPassWaitHook = nil }()
	n := s.SweepLegacyVectorNodes(ctx, e)
	if !waited {
		release()
		end()
	}
	if waited || n != 0 || !e.HasDocument(orphanPassFail) || !e.HasDocument(orphanPassOrphan) {
		t.Errorf("a sweep whose by-name pass found the engine busy went on: orphan pass reached %v, pruned %d, fail: node present %v, orphan present %v; want false, 0, true, true",
			waited, n, e.HasDocument(orphanPassFail), e.HasDocument(orphanPassOrphan))
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the sweep marked itself done though its by-name pass found the engine busy")
	}
}

// orphanPassSyncBegins is TestLegacyOrphanPass's leg "a sync begun during the pass stops it".
func orphanPassSyncBegins(t *testing.T) {
	ctx := context.Background()
	s, e, graphPath := orphanPassFixture(t)
	var (
		calls int
		end   func()
	)
	restore := vector.SetPruneHeldHookForTest(func(held *vector.Engine) {
		if held != e {
			return
		}
		calls++
		if calls == 2 { // the by-name pass is the first; the orphan pass the second
			end = s.BeginToolSync()
		}
	})
	n := s.SweepLegacyVectorNodes(ctx, e)
	restore()
	if end == nil {
		t.Fatalf("the held-lock hook ran %d times, want 2", calls)
	}
	end()
	if n != 0 || !e.HasDocument(orphanPassOrphan) {
		t.Errorf("a pass a sync interrupted: pruned %d, orphan present %v; want 0 and true", n, e.HasDocument(orphanPassOrphan))
	}
	assertLiveKept(t, e, "interrupted")
	if _, statErr := os.Stat(graphPath); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("a pass a sync interrupted saved the graph: stat = %v", statErr)
	}
	if keyPresent(t, s, legacyVectorSweepMarker) {
		t.Error("the sweep marked itself done though a sync stopped its orphan pass")
	}
}

// orphanPassFreshRecord is TestLegacyOrphanPass's leg "a record written before the graph lock is kept".
func orphanPassFreshRecord(t *testing.T) {
	ctx := context.Background()
	s, e, _ := orphanPassFixture(t)
	const newcomer = "fixture:newcomer_tool"
	var calls int
	restore := vector.SetPruneHeldHookForTest(func(held *vector.Engine) {
		if held != e {
			return
		}
		calls++
		if calls != 2 {
			return
		}
		// A writer outside the gate: the record, then its node, as the hydrator orders them.
		if err := s.SaveTool(&ToolRecord{URN: newcomer, Name: "newcomer_tool", Server: "fixture",
			Description: "Arrived during the pass", Category: "fixture"}); err != nil {
			t.Errorf("SaveTool %s: %v", newcomer, err)
		}
		vec, err := (&hashEmbedder{dims: 32}).Embed(ctx, newcomer)
		if err != nil {
			t.Error(err)
			return
		}
		if err := e.AddVector(ctx, newcomer, vec); err != nil {
			t.Errorf("AddVector %s: %v", newcomer, err)
		}
	})
	n := s.SweepLegacyVectorNodes(ctx, e)
	restore()
	if calls < 2 {
		t.Fatalf("the held-lock hook ran %d times, want 2", calls)
	}
	if !e.HasDocument(newcomer) {
		t.Errorf("the orphan pass dropped %s, whose record was written before it read the key set", newcomer)
	}
	if n != 1 || e.HasDocument(orphanPassOrphan) {
		t.Errorf("pruned %d, orphan present %v; want 1 and false", n, e.HasDocument(orphanPassOrphan))
	}
	assertLiveKept(t, e, "fresh record")
}

// TestLegacyOrphanPassKeySetRefused pins 0056 D52: the orphan pass's key-set read returns its error, and an error, or
// a read that finds no tool: record, stops the pass with nothing dropped, nothing saved and no marker.
func TestLegacyOrphanPassKeySetRefused(t *testing.T) {
	ctx := context.Background()

	t.Run("read error", func(t *testing.T) {
		s, e, graphPath := orphanPassFixture(t)
		orig := readToolKeys
		// A failure partway through the scan: the keys read so far and the error, as viewOrWarn would see it.
		readToolKeys = func(*Store) (map[string]bool, error) {
			return map[string]bool{orphanPassLive[0]: true}, errors.New("planted 0056 key read failure")
		}
		defer func() { readToolKeys = orig }()

		if n := s.SweepLegacyVectorNodes(ctx, e); n != 0 {
			t.Errorf("a sweep whose key read failed pruned %d nodes, want 0", n)
		}
		assertLiveKept(t, e, "read error")
		if !e.HasDocument(orphanPassOrphan) {
			t.Error("a sweep whose key read failed dropped the orphan")
		}
		if _, statErr := os.Stat(graphPath); !errors.Is(statErr, os.ErrNotExist) {
			t.Errorf("a sweep whose key read failed saved the graph: stat = %v", statErr)
		}
		if keyPresent(t, s, legacyVectorSweepMarker) {
			t.Error("the sweep marked itself done though its orphan pass's key read failed")
		}
	})

	t.Run("no tool: record", func(t *testing.T) {
		s, err := NewStore(t.TempDir())
		if err != nil {
			t.Fatalf("NewStore: %v", err)
		}
		defer s.Close()
		if prefixPresent(t, s, "tool:") {
			t.Fatal("a new store already holds a tool: record")
		}
		emb := &hashEmbedder{dims: 32}
		e := vector.NewTestEngineAt(emb, 32, filepath.Join(t.TempDir(), "graph.blob"))
		for _, id := range []string{orphanPassOrphan, "fixture:ghost_tool"} {
			vec, vErr := emb.Embed(ctx, id)
			if vErr != nil {
				t.Fatal(vErr)
			}
			if aErr := e.AddVector(ctx, id, vec); aErr != nil {
				t.Fatalf("AddVector %s: %v", id, aErr)
			}
		}
		if n := s.SweepLegacyVectorNodes(ctx, e); n != 0 || e.Len() != 2 {
			t.Errorf("a sweep over an empty tool: key set: pruned %d, %d nodes left; want 0 and 2", n, e.Len())
		}
		if keyPresent(t, s, legacyVectorSweepMarker) {
			t.Error("the sweep marked itself done over an empty tool: key set")
		}
	})
}
