package wire

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// storedLine is a captured stderr line as the collector stores it (A.2, row
// L8): no seq, the spawn's child generation (here 0), scope stderr.
const storedLine = `{"time":"2026-12-21T10:00:00Z","scope":{"name":"stderr","version":""},"kind":"log",` +
	`"log":{"severityNumber":9,"severityText":"INFO","body":"panic: boom"},` +
	`"managedServer":"duckduckgo","childGeneration":0,"observedTime":"2026-12-21T10:00:00Z","channel":"logs","position":3}`

// committedRequired reads the required list of a committed schema document.
func committedRequired(t *testing.T, name string) []string {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("schema", "1", name+".json"))
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Required []string `json:"required"`
	}
	if err := jsonv2.Unmarshal(b, &doc); err != nil {
		t.Fatal(err)
	}
	return doc.Required
}

// TestStoredRecordOptionalMembers is row S8's stored-record case (record
// pass 14, 2026-12-21; the CS1 review): a stored captured stderr line has no
// seq, and a child generation of 0 is kept, in the DTO and in the committed
// schemas; the wire record still requires seq.
func TestStoredRecordOptionalMembers(t *testing.T) {
	var sr StoredRecord
	if err := jsonv2.Unmarshal([]byte(storedLine), &sr, jsonv2.RejectUnknownMembers(true)); err != nil {
		t.Fatalf("FAIL a stored stderr line does not decode: %v", err)
	}
	out, err := jsonv2.Marshal(sr)
	if err != nil {
		t.Fatal(err)
	}
	var members map[string]jsontext.Value
	if err := jsonv2.Unmarshal(out, &members); err != nil {
		t.Fatal(err)
	}
	if v, ok := members["seq"]; ok {
		t.Errorf("FAIL a stored stderr line re-encodes with seq %s (A.2: absent on a captured stderr line)", v)
	}
	if v, ok := members["childGeneration"]; !ok || string(v) != "0" {
		t.Errorf("FAIL childGeneration 0 re-encodes as %q (present %v), want 0", v, ok)
	}
	if slices.Contains(committedRequired(t, "StoredRecord"), "seq") {
		t.Errorf("FAIL StoredRecord.json requires seq")
	}
	if !slices.Contains(committedRequired(t, "Record"), "seq") {
		t.Errorf("FAIL Record.json no longer requires seq")
	}
	// A stored record with a seq keeps it, 0 included.
	withSeq := strings.Replace(storedLine, `"time"`, `"seq":0,"time"`, 1)
	withSeq = strings.Replace(withSeq, `"childGeneration":0,`, ``, 1)
	var sq StoredRecord
	if err := jsonv2.Unmarshal([]byte(withSeq), &sq, jsonv2.RejectUnknownMembers(true)); err != nil {
		t.Fatal(err)
	}
	out, err = jsonv2.Marshal(sq)
	if err != nil {
		t.Fatal(err)
	}
	members = nil
	if err := jsonv2.Unmarshal(out, &members); err != nil {
		t.Fatal(err)
	}
	if v, ok := members["seq"]; !ok || string(v) != "0" {
		t.Errorf("FAIL a stored record's seq 0 re-encodes as %q (present %v)", v, ok)
	}
	if _, ok := members["childGeneration"]; ok {
		t.Errorf("FAIL a producer's stored record carries childGeneration")
	}
}
