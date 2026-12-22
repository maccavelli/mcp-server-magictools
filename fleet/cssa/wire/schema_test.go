package wire

import (
	"bytes"
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"flag"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa"
	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/internal/schema"
)

var update = flag.Bool("update", false, "rewrite the committed DTO schemas and the schema hash from the generator")

const hashFile = "schema/1/bundle.sha256"

// TestSchemasMatchAppendixA is row S8: the Go DTOs against Appendix A, the
// generated schemas against the committed ones, the bundle and its hash, the
// RFC 8785 vector, and the committed catalog documents (A.8, 0047 A.4)
// against the catalog dialect and their Go payload types. Every failure is
// one error naming its case; the run goes on.
func TestSchemasMatchAppendixA(t *testing.T) {
	t.Run("appendix", testAppendix)
	t.Run("generated", testGenerated)
	t.Run("hash", testHash)
	t.Run("rfc8785", testRFC8785)
	t.Run("catalog", testCatalogDocuments)
	t.Run("document-members", testDocumentMembers)
}

// testAppendix holds each generated document to its appendixA rows.
func testAppendix(t *testing.T) {
	if got, want := slices.Sorted(maps.Keys(documents)), slices.Sorted(maps.Keys(appendixA)); !slices.Equal(got, want) {
		t.Errorf("FAIL appendix: documents %v, Appendix A types %v", got, want)
	}
	for _, name := range slices.Sorted(maps.Keys(appendixA)) {
		t.Run(name, func(t *testing.T) {
			doc, err := generate(name)
			if err != nil {
				t.Fatalf("FAIL %s: %v", name, err)
			}
			got := map[string]member{}
			flatten("", doc, got)
			want := map[string]member{}
			for _, r := range appendixA[name] {
				if _, dup := want[r.path]; dup {
					t.Errorf("FAIL %s: the transcription names %s twice", name, r.path)
				}
				want[r.path] = member{req: r.req, spec: r.spec}
			}
			for _, p := range slices.Sorted(maps.Keys(want)) {
				g, ok := got[p]
				switch {
				case !ok:
					t.Errorf("FAIL %s.%s: Appendix A names it; the DTO has no such member", name, p)
				case g.req != want[p].req:
					t.Errorf("FAIL %s.%s: required %v in the DTO, %v in Appendix A", name, p, g.req, want[p].req)
				case g.spec != want[p].spec:
					t.Errorf("FAIL %s.%s: the DTO gives %q, Appendix A %q", name, p, g.spec, want[p].spec)
				}
			}
			for _, p := range slices.Sorted(maps.Keys(got)) {
				if _, ok := want[p]; !ok {
					t.Errorf("FAIL %s.%s: a DTO member Appendix A does not name (%q)", name, p, got[p].spec)
				}
			}
		})
	}
}

func encodeIndented(v any) ([]byte, error) {
	b, err := jsonv2.Marshal(v, jsonv2.Deterministic(true), jsontext.WithIndent("  "))
	if err != nil {
		return nil, err
	}
	return append(b, '\n'), nil
}

// testGenerated compares each generated document with its committed copy,
// in canonical form, and refuses a committed document the generator does
// not make. With -update it first rewrites the committed copies.
func testGenerated(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(documents)) {
		doc, err := generate(name)
		if err != nil {
			t.Errorf("FAIL generated %s: %v", name, err)
			continue
		}
		b, err := encodeIndented(doc)
		if err != nil {
			t.Errorf("FAIL generated %s: %v", name, err)
			continue
		}
		file := filepath.Join("schema", "1", name+".json")
		if *update {
			if err := os.WriteFile(file, b, 0o644); err != nil {
				t.Fatal(err)
			}
		}
		committed, err := os.ReadFile(file)
		if err != nil {
			t.Errorf("FAIL generated %s: no committed document: %v", name, err)
			continue
		}
		cg, err1 := Canonical(b)
		cc, err2 := Canonical(committed)
		if err1 != nil || err2 != nil {
			t.Errorf("FAIL generated %s: canonical form: %v, %v", name, err1, err2)
			continue
		}
		if !bytes.Equal(cg, cc) {
			t.Errorf("FAIL generated %s: the committed document differs from the generator's:\ncommitted %s\ngenerated %s", name, cc, cg)
		}
	}
	files, err := filepath.Glob(filepath.Join("schema", "1", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range files {
		if _, ok := documents[strings.TrimSuffix(filepath.Base(f), ".json")]; !ok {
			t.Errorf("FAIL generated: %s is committed but not generated", f)
		}
	}
}

// testHash checks the bundle (every embedded DTO document keyed by $id, in
// canonical form) and pins its SHA-256 to the committed hash: schema-hash
// drift fails here.
func testHash(t *testing.T) {
	b, err := SchemaBundle()
	if err != nil {
		t.Fatalf("FAIL hash: bundle: %v", err)
	}
	var bundle map[string]map[string]any
	if err := jsonv2.Unmarshal(b, &bundle); err != nil {
		t.Fatalf("FAIL hash: the bundle is not an object of documents: %v", err)
	}
	if got, want := len(bundle), len(documents); got != want {
		t.Errorf("FAIL hash: the bundle holds %d documents, want %d", got, want)
	}
	for id, doc := range bundle {
		if doc["$id"] != id {
			t.Errorf("FAIL hash: member %q holds $id %v", id, doc["$id"])
		}
	}
	if again, err := Canonical(b); err != nil || !bytes.Equal(again, b) {
		t.Errorf("FAIL hash: the bundle is not in canonical form (err %v)", err)
	}
	h, err := SchemaHash()
	if err != nil {
		t.Fatalf("FAIL hash: %v", err)
	}
	if *update {
		if err := os.WriteFile(hashFile, []byte(h+"\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	want, err := os.ReadFile(hashFile)
	if err != nil {
		t.Fatalf("FAIL hash: no committed hash: %v", err)
	}
	if got := h; got != strings.TrimSpace(string(want)) {
		t.Errorf("FAIL hash: the schema hash is %s, the committed hash %s: a schema changed without the hash", got, bytes.TrimSpace(want))
	}
}

// testRFC8785 pins the canonical form to the committed RFC 8785 vector: the
// examples of RFC 8785 sections 3.2.2 (numbers and strings) and 3.2.3
// (member order by UTF-16 code units), in one document.
func testRFC8785(t *testing.T) {
	in, err := os.ReadFile(filepath.Join("testdata", "rfc8785", "input.json"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join("testdata", "rfc8785", "output.json"))
	if err != nil {
		t.Fatal(err)
	}
	want = bytes.TrimSuffix(want, []byte("\n"))
	got, err := Canonical(in)
	if err != nil {
		t.Fatalf("FAIL rfc8785: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Errorf("FAIL rfc8785: canonical form differs from the committed vector:\n got %q\nwant %q", got, want)
	}
	if again, err := Canonical(got); err != nil || !bytes.Equal(again, got) {
		t.Errorf("FAIL rfc8785: the canonical form is not stable (err %v)", err)
	}
}

// catalogDocs lists the committed catalog documents by "<kind>/<name>".
func catalogDocs(t *testing.T) map[string][]byte {
	t.Helper()
	out := map[string][]byte{}
	for _, kind := range []string{"events", "states"} {
		files, err := filepath.Glob(filepath.Join("schema", "1", kind, "*.json"))
		if err != nil {
			t.Fatal(err)
		}
		for _, f := range files {
			b, err := os.ReadFile(f)
			if err != nil {
				t.Fatal(err)
			}
			out[kind+"/"+strings.TrimSuffix(filepath.Base(f), ".json")] = b
		}
	}
	return out
}

// testCatalogDocuments checks each committed catalog document against the
// catalog dialect (ParseSchema: rows S13, S17, S23), its $id and title
// against its path, every valid and invalid vector of its union through
// jsonschema-go (row S23's generator), and the embedded copies the package
// serves against the files.
func testCatalogDocuments(t *testing.T) {
	docs := catalogDocs(t)
	if len(docs) != len(payloadTypes) {
		t.Errorf("FAIL catalog: %d committed documents, %d payload types", len(docs), len(payloadTypes))
	}
	for _, name := range slices.Sorted(maps.Keys(docs)) {
		raw := docs[name]
		kind, id, _ := strings.Cut(name, "/")
		if _, err := cssa.ParseSchema(cssa.SchemaID(id), raw); err != nil {
			t.Errorf("FAIL catalog %s: ParseSchema: %v", name, err)
			continue
		}
		var head struct {
			ID    string `json:"$id"`
			Title string `json:"title"`
		}
		if err := jsonv2.Unmarshal(raw, &head, jsonv2.RejectUnknownMembers(false)); err != nil {
			t.Errorf("FAIL catalog %s: %v", name, err)
			continue
		}
		if want := SchemaIDBase + kind + "/" + id + ".json"; head.ID != want || head.Title != id {
			t.Errorf("FAIL catalog %s: $id %q title %q, want %q and %q", name, head.ID, head.Title, want, id)
		}
		d, err := schema.Parse(raw, schema.Options{})
		if err != nil {
			t.Errorf("FAIL catalog %s: %v", name, err)
			continue
		}
		for _, v := range schema.Vectors(d) {
			if why := schema.CheckVector(d, v); why != "" {
				t.Errorf("FAIL catalog %s vector %s: %s", name, v.Name, why)
			}
		}
	}
	for kind, get := range map[string]func() ([]cssa.Schema, error){"events": FleetEventSchemas, "states": FleetStateSchemas} {
		served, err := get()
		if err != nil {
			t.Errorf("FAIL catalog: %s: %v", kind, err)
			continue
		}
		var names []string
		for _, s := range served {
			names = append(names, kind+"/"+string(s.ID))
			if !bytes.Equal(s.Document, docs[kind+"/"+string(s.ID)]) {
				t.Errorf("FAIL catalog %s/%s: the embedded document differs from the file", kind, s.ID)
			}
		}
		var want []string
		for n := range docs {
			if strings.HasPrefix(n, kind+"/") {
				want = append(want, n)
			}
		}
		slices.Sort(want)
		if !slices.Equal(names, want) {
			t.Errorf("FAIL catalog: %s served %v, committed %v", kind, names, want)
		}
	}
}

// payloadTypes maps each committed catalog document to its Go payload type.
var payloadTypes = map[string]reflect.Type{
	"events/cssa.policy.changed":     reflect.TypeFor[PolicyChanged](),
	"events/tool.completed":          reflect.TypeFor[ToolCompleted](),
	"events/provider.fallback":       reflect.TypeFor[ProviderFallback](),
	"events/provider.captcha":        reflect.TypeFor[ProviderCaptcha](),
	"events/source.lifecycle":        reflect.TypeFor[SourceLifecycle](),
	"events/cssa.control.audit":      reflect.TypeFor[ControlAudit](),
	"events/cssa.session.superseded": reflect.TypeFor[SessionSuperseded](),
	"states/workflow.stage":          reflect.TypeFor[WorkflowStage](),
	"states/peer.connection":         reflect.TypeFor[PeerConnection](),
	"states/provider.availability":   reflect.TypeFor[ProviderAvailability](),
	"states/storage.index_status":    reflect.TypeFor[StorageIndexStatus](),
}

// jsonType is the document type a Go payload member's type encodes as.
func jsonType(t reflect.Type) string {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Bool:
		return "boolean"
	case reflect.Int, reflect.Int32, reflect.Int64, reflect.Uint32, reflect.Uint64:
		return "integer"
	case reflect.Float64:
		return "number"
	case reflect.Slice:
		return "array"
	}
	return t.String()
}

// testDocumentMembers is S8's document-members case: each Go payload type's
// JSON members are its document's properties, required exactly where the
// root requires them, each of the document's type.
func testDocumentMembers(t *testing.T) {
	docs := catalogDocs(t)
	for _, name := range slices.Sorted(maps.Keys(payloadTypes)) {
		t.Run(name, func(t *testing.T) {
			raw, ok := docs[name]
			if !ok {
				t.Fatalf("FAIL %s: no committed document", name)
			}
			var doc struct {
				Required   []string `json:"required"`
				Properties map[string]struct {
					Type string `json:"type"`
				} `json:"properties"`
			}
			if err := jsonv2.Unmarshal(raw, &doc, jsonv2.RejectUnknownMembers(false)); err != nil {
				t.Fatalf("FAIL %s: %v", name, err)
			}
			goMembers := map[string]field{}
			for _, f := range fields(payloadTypes[name]) {
				goMembers[f.name] = f
			}
			for _, p := range slices.Sorted(maps.Keys(doc.Properties)) {
				f, ok := goMembers[p]
				switch {
				case !ok:
					t.Errorf("FAIL %s: the document declares %q; %s has no such member", name, p, payloadTypes[name].Name())
				case f.optional == slices.Contains(doc.Required, p):
					t.Errorf("FAIL %s.%s: optional %v in Go, required %v in the document", name, p, f.optional, slices.Contains(doc.Required, p))
				case jsonType(f.sf.Type) != doc.Properties[p].Type:
					t.Errorf("FAIL %s.%s: Go type %s, document type %s", name, p, f.sf.Type, doc.Properties[p].Type)
				}
			}
			for _, m := range slices.Sorted(maps.Keys(goMembers)) {
				if _, ok := doc.Properties[m]; !ok {
					t.Errorf("FAIL %s: %s has member %q the document does not declare", name, payloadTypes[name].Name(), m)
				}
			}
		})
	}
}

// TestCanonicalRefusesInvalidJSON: the canonical form is defined only for
// one valid JSON value.
func TestCanonicalRefusesInvalidJSON(t *testing.T) {
	for _, in := range []string{``, `{`, `{"a":1}{}`, `{"a":1,"a":2}`, "\"\xff\""} {
		if out, err := Canonical([]byte(in)); err == nil {
			t.Errorf("FAIL canonical %q: accepted as %q", in, out)
		}
	}
	in := []byte(`{"b":1, "a":2}`)
	keep := bytes.Clone(in)
	if _, err := Canonical(in); err != nil || !bytes.Equal(in, keep) {
		t.Errorf("FAIL canonical: the input was changed (err %v)", err)
	}
}

// TestCodeNames: A.5's names, one per code.
func TestCodeNames(t *testing.T) {
	want := map[cssa.Code]string{
		3001: "busy", 3002: "schema_mismatch", 3003: "unknown_descriptor", 3004: "conflict",
		3005: "invalid_record", 3006: "too_old", 3007: "cardinality", 3008: "too_large", 3009: "forbidden",
		3010: "unavailable", 3011: "cursor_expired", 3012: "generation_changed", 3013: "corrupt_record",
		3014: "unsupported",
	}
	for c := cssa.Code(3000); c <= 3015; c++ {
		if got := CodeName(c); got != want[c] {
			t.Errorf("FAIL CodeName(%d) = %q, want %q", c, got, want[c])
		}
	}
}
