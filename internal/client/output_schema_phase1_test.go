package client

import (
	"bytes"
	"reflect"
	"testing"

	"github.com/dgraph-io/badger/v4"
	"github.com/maccavelli/mcp-server-magictools/internal/config"
	"github.com/maccavelli/mcp-server-magictools/internal/db"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func outputSchemaFixture() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"title": map[string]any{"type": "string"},
		},
		"required": []any{"title"},
	}
}

func inputSchemaFixture() map[string]any {
	return map[string]any{
		"type": "object",
		"properties": map[string]any{
			"q": map[string]any{"type": "string"},
		},
	}
}

func newOutputSchemaRegistry(t *testing.T) (*WarmRegistry, *db.Store, config.ServerConfig) {
	t.Helper()
	tempDir := t.TempDir()
	store, err := db.NewStore(tempDir)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	sc := config.ServerConfig{Name: "downstream"}
	return NewWarmRegistry(tempDir, store, &config.Config{}), store, sc
}

func rawToolJSON(t *testing.T, store *db.Store, urn string) []byte {
	t.Helper()
	var raw []byte
	err := store.DB.View(func(txn *badger.Txn) error {
		item, err := txn.Get([]byte("tool:" + urn))
		if err != nil {
			return err
		}
		return item.Value(func(val []byte) error {
			raw = append([]byte(nil), val...)
			return nil
		})
	})
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

// TestSyncStoresOutputSchema holds 0033 U1: a declared outputSchema is stored
// on the tool record beside the input schema.
func TestSyncStoresOutputSchema(t *testing.T) {
	m, store, sc := newOutputSchemaRegistry(t)
	out := outputSchemaFixture()
	tool := &mcp.Tool{
		Name:         "search",
		Description:  "finds pages",
		InputSchema:  inputSchemaFixture(),
		OutputSchema: out,
	}
	rec, schemaMap := m.buildToolRecord(sc, tool)
	if err := store.BatchSaveTools([]*db.ToolRecord{rec}, map[string]map[string]any{rec.SchemaHash: schemaMap}); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(rec.OutputSchema, out) {
		t.Fatalf("buildToolRecord OutputSchema = %#v, want %#v", rec.OutputSchema, out)
	}
	raw := rawToolJSON(t, store, rec.URN)
	if !bytes.Contains(raw, []byte(`"output_schema"`)) {
		t.Fatalf("stored record has no output_schema field: %s", raw)
	}
	saved, err := store.GetTool(rec.URN)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(saved.OutputSchema, out) {
		t.Fatalf("stored OutputSchema = %#v, want %#v", saved.OutputSchema, out)
	}
}

// TestSyncWithoutOutputSchema holds 0033 U2: a tool that declares no
// outputSchema stores no field.
func TestSyncWithoutOutputSchema(t *testing.T) {
	m, store, sc := newOutputSchemaRegistry(t)
	tool := &mcp.Tool{
		Name:        "search",
		Description: "finds pages",
		InputSchema: inputSchemaFixture(),
	}
	rec, schemaMap := m.buildToolRecord(sc, tool)
	if err := store.BatchSaveTools([]*db.ToolRecord{rec}, map[string]map[string]any{rec.SchemaHash: schemaMap}); err != nil {
		t.Fatal(err)
	}
	if rec.OutputSchema != nil {
		t.Fatalf("buildToolRecord set OutputSchema = %#v", rec.OutputSchema)
	}
	raw := rawToolJSON(t, store, rec.URN)
	if bytes.Contains(raw, []byte(`"output_schema"`)) {
		t.Fatalf("stored record has an output_schema field: %s", raw)
	}
}

// TestHashCoversOutputSchema holds 0033 U4: a change to only the outputSchema
// changes the tool hash.
func TestHashCoversOutputSchema(t *testing.T) {
	m, _, _ := newOutputSchemaRegistry(t)
	in := inputSchemaFixture()
	out := outputSchemaFixture()
	without := &mcp.Tool{Name: "search", Description: "finds pages", InputSchema: in}
	with := &mcp.Tool{Name: "search", Description: "finds pages", InputSchema: in, OutputSchema: out}
	same := &mcp.Tool{Name: "search", Description: "finds pages", InputSchema: in, OutputSchema: outputSchemaFixture()}
	if m.hashSchema(without) == m.hashSchema(with) {
		t.Fatal("hash ignores outputSchema")
	}
	if m.hashSchema(with) != m.hashSchema(same) {
		t.Fatal("identical output schemas hashed differently")
	}
}
