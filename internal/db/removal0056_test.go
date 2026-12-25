package db

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blevesearch/bleve/v2/mapping"
	badger "github.com/dgraph-io/badger/v4"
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
