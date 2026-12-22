package wire

import (
	"bytes"
	"encoding/json"
	"flag"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
)

// The schema generator (MADR section 8 and Appendix A): jsonschema-go infers
// each DTO's types, required members and additionalProperties: false from the
// Go type; the post-processing step below adds the Appendix A.1 patterns,
// bounds and enums it cannot infer; -update writes the result to schema/.
// TestSchemasMatchAppendixA then holds the generated schemas to the committed
// files and both to appendixA, an independent transcription of A.3 (row W4).

var update = flag.Bool("update", false, "rewrite schema/*.json from the DTOs")

const draft202012 = "https://json-schema.org/draft/2020-12/schema"

func gen[T any]() (*jsonschema.Schema, error) { return jsonschema.For[T](nil) }

// generators lists every DTO of Appendix A.3 that has members or is a
// message (the reserved attach and route DTOs have neither).
func generators() map[string]func() (*jsonschema.Schema, error) {
	return map[string]func() (*jsonschema.Schema, error){
		"HelloParams":    gen[HelloParams],
		"HelloResult":    gen[HelloResult],
		"AuthParams":     gen[AuthParams],
		"AuthResult":     gen[AuthResult],
		"Limits":         gen[Limits],
		"BeginParams":    gen[BeginParams],
		"BeginResult":    gen[BeginResult],
		"WriteParams":    gen[WriteParams],
		"WriteResult":    gen[WriteResult],
		"StatusParams":   gen[StatusParams],
		"StatusResult":   gen[StatusResult],
		"CommitParams":   gen[CommitParams],
		"CommitResult":   gen[CommitResult],
		"AbortParams":    gen[AbortParams],
		"AbortResult":    gen[AbortResult],
		"StatParams":     gen[StatParams],
		"ReleaseParams":  gen[ReleaseParams],
		"StatResult":     gen[StatResult],
		"ReadParams":     gen[ReadParams],
		"ReadResult":     gen[ReadResult],
		"ReleaseResult":  gen[ReleaseResult],
		"WireDescriptor": gen[WireDescriptor],
		"WireReceipt":    gen[WireReceipt],
	}
}

// --- post-processing (the generator's step) ---

func fp(v float64) *float64 { return &v }
func ip(v int) *int         { return &v }

func pattern(p string) func(*jsonschema.Schema) {
	return func(s *jsonschema.Schema) { s.Pattern = p }
}

func intRange(lo, hi float64) func(*jsonschema.Schema) {
	return func(s *jsonschema.Schema) { s.Minimum, s.Maximum = fp(lo), fp(hi) }
}

func enum(vals ...any) func(*jsonschema.Schema) {
	return func(s *jsonschema.Schema) { s.Enum = vals }
}

func itemsEnum(vals ...any) func(*jsonschema.Schema) {
	return func(s *jsonschema.Schema) { s.Items.Enum = vals }
}

func helloList(s *jsonschema.Schema) {
	s.MinItems, s.MaxItems = ip(1), ip(8)
	s.Items.MinLength, s.Items.MaxLength = ip(1), ip(32)
}

var (
	classes     = []any{"image", "video", "audio", "document", "text", "json", "binary"}
	states      = []any{"new", "receiving", "verifying", "committing", "committed", "aborted", "expired"}
	profileEnum = []any{"jsonrpc", "spool"}
)

// postRules are the Appendix A.1 rules by member name.
func postRules() map[string]func(*jsonschema.Schema) {
	hex32 := pattern(`^[0-9a-f]{32}$`)
	hex64 := pattern(`^[0-9a-f]{64}$`)
	digest := pattern(`^sha256:[0-9a-f]{64}$`)
	timestamp := pattern(`^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$`)
	uint53 := intRange(0, maxInt53)
	return map[string]func(*jsonschema.Schema){
		"grantId":       hex32,
		"sessionId":     hex32,
		"operationKey":  hex32,
		"uploadId":      hex32,
		"epoch":         hex32,
		"publication":   hex32,
		"clientNonce":   hex64,
		"serverNonce":   hex64,
		"serverProof":   hex64,
		"clientProof":   hex64,
		"partSha256":    hex64,
		"digest":        digest,
		"derivedFrom":   digest,
		"expiresAt":     timestamp,
		"createdAt":     timestamp,
		"committed":     timestamp,
		"size":          uint53,
		"offset":        uint53,
		"nextOffset":    uint53,
		"maxFrameBytes": uint53,
		"maxPartBytes":  uint53,
		"maxBytes":      uint53,
		"maxObjects":    uint53,
		"readMax":       uint53,
		"partSize":      uint53,
		"partBytes":     uint53,
		"width":         uint53,
		"height":        uint53,
		"durationMs":    uint53,
		"pages":         uint53,
		"length":        intRange(1, maxInt53),
		"window":        intRange(1, 4),
		"maxWindow":     intRange(1, 4),
		"ttlSeconds":    intRange(60, 86400),
		"protocols":     helloList,
		"encodings":     helloList,
		"profiles": func(s *jsonschema.Schema) {
			s.MinItems, s.MaxItems = ip(1), ip(8)
			s.Items.Enum = profileEnum
		},
		"profile":  enum(profileEnum...),
		"protocol": func(s *jsonschema.Schema) { s.MinLength, s.MaxLength = ip(1), ip(32) },
		"name": func(s *jsonschema.Schema) {
			s.MinLength, s.MaxLength = ip(1), ip(255)
			s.Pattern = `^[^\x00-\x1F\x7F-\x9F/\\:]+$`
			s.Not = &jsonschema.Schema{Enum: []any{".", ".."}}
		},
		"mediaType": func(s *jsonschema.Schema) {
			s.MaxLength = ip(127)
			s.Pattern = `^[a-z0-9][a-z0-9!#$&^_.+-]*/[a-z0-9][a-z0-9!#$&^_.+-]*$`
		},
		"class":      enum(classes...),
		"classes":    itemsEnum(classes...),
		"state":      enum(states...),
		"durability": enum("process", "ephemeral"),
		"reason":     enum("cancelled", "source_error", "too_large", "media_type", "deadline", "shutdown"),
		"exports":    itemsEnum("image", "audio"),
		"annotations": func(s *jsonschema.Schema) {
			s.MaxProperties = ip(16)
			s.PropertyNames = &jsonschema.Schema{
				Pattern:   `^[a-z0-9]+(\.[a-z0-9-]+)+(/[a-zA-Z0-9._-]+)?$`,
				MaxLength: ip(128),
			}
		},
		"data": func(s *jsonschema.Schema) {
			s.ContentEncoding = "base64"
			s.Pattern = `^[A-Za-z0-9+/]*={0,2}$`
		},
	}
}

// zeroAllowed are the optional members whose zero value is a valid
// declaration (a pointer in the DTO).
func zeroAllowed() map[string]bool { return map[string]bool{"BeginParams.size": true} }

func constOf(v any) func(*jsonschema.Schema) {
	return func(s *jsonschema.Schema) { s.Const = &v }
}

// ownerRules override postRules for one DTO's member, as "<Type>.<member>"
// (record pass 12, row G17: a read result's length may be 0, and its eof is
// present only as true).
func ownerRules() map[string]func(*jsonschema.Schema) {
	return map[string]func(*jsonschema.Schema){
		"ReadResult.length": intRange(0, maxInt53),
		"ReadResult.eof":    constOf(true),
	}
}

// objectRules add a DTO's object-level conditions (record pass 12, row G17:
// a read result of length 0 must carry eof).
func objectRules() map[string]func(*jsonschema.Schema) {
	return map[string]func(*jsonschema.Schema){
		"ReadResult": func(s *jsonschema.Schema) {
			s.If = &jsonschema.Schema{Properties: map[string]*jsonschema.Schema{"length": {Const: new(any(0))}}}
			s.Then = &jsonschema.Schema{Required: []string{"eof"}}
		},
	}
}

func postProcess(name string, s *jsonschema.Schema) {
	s.Schema = draft202012
	s.ID = SchemaIDBase + name + ".json"
	walk(name, s, postRules(), zeroAllowed())
	if f, ok := objectRules()[name]; ok {
		f(s)
	}
}

// walk applies the rules to an object schema's members, recursing into
// nested DTOs. A.1 rejects null, so the nullable types jsonschema-go infers
// for pointers, slices and maps are narrowed; an optional member that is
// present is never empty, so it gets a lower bound of one.
func walk(owner string, s *jsonschema.Schema, rules map[string]func(*jsonschema.Schema), zero map[string]bool) {
	dropNull(s)
	for name, p := range s.Properties {
		dropNull(p)
		if p.Items != nil {
			dropNull(p.Items)
		}
		if len(p.Properties) > 0 {
			walk(owner+"."+name, p, rules, zero)
		}
		if f, ok := rules[name]; ok {
			f(p)
		}
		if f, ok := ownerRules()[owner+"."+name]; ok {
			f(p)
		}
		if !slices.Contains(s.Required, name) && !zero[owner+"."+name] {
			nonEmpty(p)
		}
	}
}

func dropNull(s *jsonschema.Schema) {
	if len(s.Types) == 0 {
		return
	}
	ts := slices.DeleteFunc(slices.Clone(s.Types), func(t string) bool { return t == "null" })
	if len(ts) == 1 {
		s.Type, s.Types = ts[0], nil
		return
	}
	s.Types = ts
}

func nonEmpty(s *jsonschema.Schema) {
	switch s.Type {
	case "string":
		if s.MinLength == nil {
			s.MinLength = ip(1)
		}
	case "integer":
		if s.Minimum == nil || *s.Minimum < 1 {
			s.Minimum = fp(1)
		}
	case "array":
		if s.MinItems == nil {
			s.MinItems = ip(1)
		}
	case "object":
		if len(s.Properties) == 0 && s.MinProperties == nil {
			s.MinProperties = ip(1)
		}
	}
}

func generate(t *testing.T, name string, g func() (*jsonschema.Schema, error)) []byte {
	t.Helper()
	s, err := g()
	if err != nil {
		t.Fatalf("%s: jsonschema.For: %v", name, err)
	}
	postProcess(name, s)
	out, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		t.Fatalf("%s: marshal: %v", name, err)
	}
	return append(out, '\n')
}

// --- Appendix A.3, transcribed (the golden side) ---

type member struct {
	name string
	req  bool
	kind string // a fragment of expected below, or the name of a nested DTO
}

func appendixA() map[string][]member {
	return map[string][]member{
		"HelloParams": {{"protocols", true, "helloList"}, {"profiles", true, "profiles"}, {"encodings", true, "helloList"},
			{"grantId", true, "hex32"}, {"clientNonce", true, "hex64"}},
		"HelloResult": {{"protocol", true, "protocol"}, {"profiles", true, "profiles"}, {"encodings", true, "helloList"},
			{"serverNonce", true, "hex64"}, {"serverProof", true, "hex64"}},
		"AuthParams": {{"clientProof", true, "hex64"}},
		"AuthResult": {{"sessionId", true, "hex32"}, {"limits", true, "Limits"}},
		"Limits": {{"maxFrameBytes", true, "uint53"}, {"maxPartBytes", true, "uint53"}, {"maxWindow", true, "window"},
			{"classes", true, "classes"}, {"maxBytes", true, "uint53"}, {"maxObjects", true, "uint53"},
			{"expiresAt", true, "timestamp"}},
		"BeginParams": {{"operationKey", true, "hex32"}, {"name", true, "name"}, {"mediaType", true, "mediaType"},
			{"size", false, "uint53"}, {"digest", false, "opt-digest"}, {"ttlSeconds", false, "ttl"},
			{"profile", true, "profile"}, {"partBytes", false, "opt-uint53"}, {"window", false, "window"}},
		"BeginResult": {{"uploadId", true, "hex32"}, {"epoch", true, "hex32"}, {"partBytes", true, "uint53"},
			{"window", true, "window"}, {"nextOffset", true, "uint53"}, {"expiresAt", true, "timestamp"},
			{"spoolPath", false, "opt-string"}},
		"WriteParams": {{"uploadId", true, "hex32"}, {"epoch", true, "hex32"}, {"offset", true, "uint53"},
			{"length", true, "length"}, {"partSha256", true, "hex64"}, {"data", true, "base64"}},
		"WriteResult":  {{"nextOffset", true, "uint53"}},
		"StatusParams": {{"operationKey", true, "hex32"}},
		"StatusResult": {{"state", true, "state"}, {"epoch", true, "hex32"}, {"nextOffset", true, "uint53"},
			{"expiresAt", true, "timestamp"}, {"receipt", false, "WireReceipt"}},
		"CommitParams": {{"uploadId", true, "hex32"}, {"epoch", true, "hex32"}, {"size", true, "uint53"},
			{"digest", true, "digest"}},
		"CommitResult":  {{"receipt", true, "WireReceipt"}},
		"AbortParams":   {{"uploadId", true, "hex32"}, {"epoch", true, "hex32"}, {"reason", true, "abortReason"}},
		"AbortResult":   {{"state", true, "state"}, {"receipt", false, "WireReceipt"}},
		"StatParams":    {{"publication", true, "hex32"}},
		"ReleaseParams": {{"publication", true, "hex32"}},
		"StatResult":    {{"descriptor", true, "WireDescriptor"}},
		"ReadParams":    {{"publication", true, "hex32"}, {"offset", true, "uint53"}, {"length", true, "length"}},
		// Record pass 12 (row G17): length may be 0, but only with eof.
		"ReadResult": {{"offset", true, "uint53"}, {"length", true, "readLength"}, {"partSha256", true, "hex64"},
			{"data", true, "base64"}, {"eof", false, "eof"}},
		"ReleaseResult": {},
		"WireDescriptor": {{"mediaType", true, "mediaType"}, {"digest", true, "digest"}, {"size", true, "uint53"},
			{"name", true, "name"}, {"class", true, "class"}, {"createdAt", true, "timestamp"},
			{"expiresAt", true, "timestamp"}, {"width", false, "opt-uint53"}, {"height", false, "opt-uint53"},
			{"durationMs", false, "opt-uint53"}, {"pages", false, "opt-uint53"}, {"codec", false, "opt-string"},
			{"charset", false, "opt-string"}, {"derivedFrom", false, "opt-digest"}, {"exports", false, "exports"},
			{"annotations", false, "annotations"}},
		"WireReceipt": {{"publication", true, "hex32"}, {"descriptor", true, "WireDescriptor"},
			{"uploadId", true, "hex32"}, {"committed", true, "timestamp"}, {"durability", true, "durability"},
			{"deduplicated", true, "bool"}, {"uri", true, "string"}, {"readMax", true, "uint53"},
			{"partSize", true, "uint53"}},
	}
}

// expected holds each A.1 kind as the literal schema fragment it must be.
func expected() map[string]string {
	const classEnum = `["image","video","audio","document","text","json","binary"]`
	return map[string]string{
		"hex32":       `{"type":"string","pattern":"^[0-9a-f]{32}$"}`,
		"hex64":       `{"type":"string","pattern":"^[0-9a-f]{64}$"}`,
		"digest":      `{"type":"string","pattern":"^sha256:[0-9a-f]{64}$"}`,
		"opt-digest":  `{"type":"string","pattern":"^sha256:[0-9a-f]{64}$","minLength":1}`,
		"timestamp":   `{"type":"string","pattern":"^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$"}`,
		"uint53":      `{"type":"integer","minimum":0,"maximum":9007199254740991}`,
		"opt-uint53":  `{"type":"integer","minimum":1,"maximum":9007199254740991}`,
		"length":      `{"type":"integer","minimum":1,"maximum":9007199254740991}`,
		"readLength":  `{"type":"integer","minimum":0,"maximum":9007199254740991}`,
		"eof":         `{"type":"boolean","const":true}`,
		"window":      `{"type":"integer","minimum":1,"maximum":4}`,
		"ttl":         `{"type":"integer","minimum":60,"maximum":86400}`,
		"name":        `{"type":"string","minLength":1,"maxLength":255,"pattern":"^[^\\x00-\\x1F\\x7F-\\x9F/\\\\:]+$","not":{"enum":[".",".."]}}`,
		"mediaType":   `{"type":"string","maxLength":127,"pattern":"^[a-z0-9][a-z0-9!#$\u0026^_.+-]*/[a-z0-9][a-z0-9!#$\u0026^_.+-]*$"}`,
		"helloList":   `{"type":"array","minItems":1,"maxItems":8,"items":{"type":"string","minLength":1,"maxLength":32}}`,
		"profiles":    `{"type":"array","minItems":1,"maxItems":8,"items":{"type":"string","enum":["jsonrpc","spool"]}}`,
		"profile":     `{"type":"string","enum":["jsonrpc","spool"]}`,
		"protocol":    `{"type":"string","minLength":1,"maxLength":32}`,
		"class":       `{"type":"string","enum":` + classEnum + `}`,
		"classes":     `{"type":"array","items":{"type":"string","enum":` + classEnum + `}}`,
		"state":       `{"type":"string","enum":["new","receiving","verifying","committing","committed","aborted","expired"]}`,
		"durability":  `{"type":"string","enum":["process","ephemeral"]}`,
		"abortReason": `{"type":"string","enum":["cancelled","source_error","too_large","media_type","deadline","shutdown"]}`,
		"exports":     `{"type":"array","minItems":1,"items":{"type":"string","enum":["image","audio"]}}`,
		"annotations": `{"type":"object","minProperties":1,"maxProperties":16,"additionalProperties":{"type":"string"},"propertyNames":{"pattern":"^[a-z0-9]+(\\.[a-z0-9-]+)+(/[a-zA-Z0-9._-]+)?$","maxLength":128}}`,
		"base64":      `{"type":"string","contentEncoding":"base64","pattern":"^[A-Za-z0-9+/]*={0,2}$"}`,
		"opt-string":  `{"type":"string","minLength":1}`,
		"string":      `{"type":"string"}`,
		"bool":        `{"type":"boolean"}`,
	}
}

// conditions holds the object-level if/then of the types that have one, as
// literal schema fragments (record pass 12, row G17); every other type has
// none.
func conditions() map[string]string {
	return map[string]string{
		"ReadResult": `{"if":{"properties":{"length":{"const":0}}},"then":{"required":["eof"]}}`,
	}
}

// matchConditions holds a generated object schema's if and then to
// conditions().
func matchConditions(t *testing.T, path string, got map[string]any, typ string) {
	t.Helper()
	gotCond := map[string]any{}
	for _, k := range []string{"if", "then", "else"} {
		if v, ok := got[k]; ok {
			gotCond[k] = v
		}
	}
	want := map[string]any{}
	if frag, ok := conditions()[typ]; ok {
		want = decodeAny(t, typ+" conditions", []byte(frag))
	}
	if !reflect.DeepEqual(gotCond, want) {
		gb, _ := json.Marshal(gotCond)
		wb, _ := json.Marshal(want)
		t.Errorf("%s: conditions %s, want %s (Appendix A.3)", path, gb, wb)
	}
}

func decodeAny(t *testing.T, what string, b []byte) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("%s: %v", what, err)
	}
	return m
}

// matchObject holds one generated object schema to its A.3 transcription.
func matchObject(t *testing.T, path string, got map[string]any, typ string, table map[string][]member, want map[string]string) {
	t.Helper()
	if got["type"] != "object" || got["additionalProperties"] != false {
		t.Errorf("%s: type %v, additionalProperties %v; want an object with additionalProperties false", path, got["type"], got["additionalProperties"])
	}
	matchConditions(t, path, got, typ)
	props, _ := got["properties"].(map[string]any)
	var names, reqWant []string
	for _, m := range table[typ] {
		names = append(names, m.name)
		if m.req {
			reqWant = append(reqWant, m.name)
		}
	}
	var gotNames []string
	for n := range props {
		gotNames = append(gotNames, n)
	}
	sort.Strings(names)
	sort.Strings(gotNames)
	if !slices.Equal(names, gotNames) {
		t.Errorf("%s: members %v, want %v (Appendix A.3)", path, gotNames, names)
	}
	var reqGot []string
	if r, ok := got["required"].([]any); ok {
		for _, v := range r {
			reqGot = append(reqGot, v.(string))
		}
	}
	sort.Strings(reqWant)
	sort.Strings(reqGot)
	if !slices.Equal(reqWant, reqGot) {
		t.Errorf("%s: required %v, want %v (Appendix A.3)", path, reqGot, reqWant)
	}
	for _, m := range table[typ] {
		p, ok := props[m.name].(map[string]any)
		if !ok {
			continue
		}
		if _, nestedDTO := table[m.kind]; nestedDTO {
			matchObject(t, path+"."+m.name, p, m.kind, table, want)
			continue
		}
		frag, ok := want[m.kind]
		if !ok {
			t.Fatalf("%s.%s: no expected fragment for kind %q", path, m.name, m.kind)
		}
		if w := decodeAny(t, m.kind, []byte(frag)); !reflect.DeepEqual(p, w) {
			gb, _ := json.Marshal(p)
			t.Errorf("%s.%s: schema %s, want %s (Appendix A.1, kind %s)", path, m.name, gb, frag, m.kind)
		}
	}
}

// TestSchemasMatchAppendixA (row W4): every generated schema equals its
// committed and embedded file, and each one's members, required members and
// A.1 constraints equal the A.3 transcription above. With -update it first
// rewrites schema/ from the DTOs.
func TestSchemasMatchAppendixA(t *testing.T) {
	gens := generators()
	table := appendixA()
	want := expected()
	var names []string
	for n := range gens {
		names = append(names, n)
	}
	sort.Strings(names)
	var tableNames []string
	for n := range table {
		tableNames = append(tableNames, n)
	}
	sort.Strings(tableNames)
	if !slices.Equal(names, tableNames) {
		t.Fatalf("generated types %v, Appendix A.3 types %v", names, tableNames)
	}
	if *update {
		writeSchemas(t, names, gens)
	}
	files, err := filepath.Glob(filepath.Join("schema", "*.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fileNames []string
	for _, f := range files {
		fileNames = append(fileNames, strings.TrimSuffix(filepath.Base(f), ".json"))
	}
	sort.Strings(fileNames)
	if !slices.Equal(fileNames, names) {
		t.Errorf("schema/ holds %v, want %v", fileNames, names)
	}
	if got := SchemaNames(); !slices.Equal(got, names) {
		t.Errorf("SchemaNames() = %v, want %v", got, names)
	}
	for _, n := range names {
		g := generate(t, n, gens[n])
		committed, err := os.ReadFile(filepath.Join("schema", n+".json"))
		if err != nil {
			t.Errorf("%s: %v (run go generate ./hfsc/wire)", n, err)
			continue
		}
		if !bytes.Equal(g, committed) {
			t.Errorf("%s: the generated schema differs from schema/%s.json (DTO or post-processing drift)", n, n)
		}
		if emb, err := Schema(n); err != nil || !bytes.Equal(emb, committed) {
			t.Errorf("%s: the embedded schema differs from schema/%s.json (%v)", n, n, err)
		}
		got := decodeAny(t, n, g)
		if got["$schema"] != draft202012 || got["$id"] != SchemaIDBase+n+".json" {
			t.Errorf("%s: $schema %v, $id %v", n, got["$schema"], got["$id"])
		}
		matchObject(t, n, got, n, table, want)
	}
}

func writeSchemas(t *testing.T, names []string, gens map[string]func() (*jsonschema.Schema, error)) {
	t.Helper()
	if err := os.MkdirAll("schema", 0o755); err != nil {
		t.Fatal(err)
	}
	old, _ := filepath.Glob(filepath.Join("schema", "*.json"))
	for _, f := range old {
		if !slices.Contains(names, strings.TrimSuffix(filepath.Base(f), ".json")) {
			if err := os.Remove(f); err != nil {
				t.Fatal(err)
			}
		}
	}
	for _, n := range names {
		if err := os.WriteFile(filepath.Join("schema", n+".json"), generate(t, n, gens[n]), 0o644); err != nil { //nolint:gosec // G306: committed source files
			t.Fatal(err)
		}
	}
}
