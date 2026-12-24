package handshake

// Row G42: schema.json is the one schema of the shared handshake messages
// (0044-MADR Appendix A.6.1), and each protocol's committed schema for them
// conforms. The protocols' files are read by path, so this package imports
// neither protocol.

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// protocolSchemas are each protocol's schema directory, relative to this
// package, and the member that fills A.6's credential slot.
var protocolSchemas = []struct {
	name, dir, credential string
}{
	{"hfsc", "../../hfsc/wire/schema", "grantId"},
	{"cssa", "../../cssa/wire/schema/1", "credentialId"},
}

// sharedMessages are the messages schema.json holds for both protocols.
var sharedMessages = []string{"HelloParams", "HelloResult", "AuthParams", "AuthResult"}

type jsonObject = map[string]any

func readJSON(t *testing.T, path string) jsonObject {
	t.Helper()
	raw, err := os.ReadFile(filepath.FromSlash(path))
	if err != nil {
		t.Fatalf("FAIL %s: %v", path, err)
	}
	var doc jsonObject
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatalf("FAIL %s: %v", path, err)
	}
	return doc
}

func obj(v any) jsonObject {
	o, _ := v.(jsonObject)
	return o
}

// num reads a numeric keyword, or def when it is absent.
func num(o jsonObject, key string, def float64) float64 {
	if f, ok := o[key].(float64); ok {
		return f
	}
	return def
}

func strs(v any) []string {
	var out []string
	for _, x := range anySlice(v) {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

func anySlice(v any) []any {
	a, _ := v.([]any)
	return a
}

// resolve follows a "#/$defs/<name>" reference in the shared schema.
func resolve(node jsonObject, defs jsonObject) jsonObject {
	if ref, ok := node["$ref"].(string); ok {
		name := ref[len("#/$defs/"):]
		return resolve(obj(defs[name]), defs)
	}
	return node
}

// stringConforms holds a protocol's string member to the shared one: a
// protocol enum or const must meet the shared pattern and lengths, and a
// free string the same pattern and lengths at least as tight.
func stringConforms(shared, proto jsonObject) string {
	var values []any
	if c, ok := proto["const"]; ok {
		values = []any{c}
	} else if e, ok := proto["enum"]; ok {
		values = anySlice(e)
	}
	pattern, _ := shared["pattern"].(string)
	if values != nil {
		for _, v := range values {
			s, ok := v.(string)
			if !ok {
				return fmt.Sprintf("value %v is not a string", v)
			}
			if pattern != "" && !regexp.MustCompile(pattern).MatchString(s) {
				return fmt.Sprintf("value %q breaks the shared pattern", s)
			}
			if float64(len(s)) < num(shared, "minLength", 0) || float64(len(s)) > num(shared, "maxLength", 1<<30) {
				return fmt.Sprintf("value %q breaks the shared length bounds", s)
			}
		}
		return ""
	}
	if pattern != "" && proto["pattern"] != pattern {
		return fmt.Sprintf("pattern %v is not the shared %q", proto["pattern"], pattern)
	}
	if num(proto, "minLength", 0) < num(shared, "minLength", 0) {
		return "minLength looser than shared"
	}
	if num(proto, "maxLength", 1<<30) > num(shared, "maxLength", 1<<30) {
		return "maxLength looser than shared"
	}
	return ""
}

// conforms holds one protocol member to its shared definition.
func conforms(shared, proto, defs jsonObject) string {
	shared = resolve(shared, defs)
	if shared["type"] != proto["type"] {
		return fmt.Sprintf("type %v is not the shared %v", proto["type"], shared["type"])
	}
	switch shared["type"] {
	case "string":
		return stringConforms(shared, proto)
	case "array":
		if num(proto, "minItems", 0) < num(shared, "minItems", 0) {
			return "minItems looser than shared"
		}
		if num(proto, "maxItems", 1<<30) > num(shared, "maxItems", 1<<30) {
			return "maxItems looser than shared"
		}
		return conforms(obj(shared["items"]), obj(proto["items"]), defs)
	}
	return ""
}

// conformanceFindings checks every protocol's shared messages; one line per
// failure, naming the protocol, message and member.
func conformanceFindings(t *testing.T) (findings []string, checked int) {
	t.Helper()
	shared := readJSON(t, "schema.json")
	defs := obj(shared["$defs"])
	for _, p := range protocolSchemas {
		for _, msg := range sharedMessages {
			doc := readJSON(t, p.dir+"/"+msg+".json")
			sdef := obj(defs[msg])
			if doc["additionalProperties"] != false {
				findings = append(findings, fmt.Sprintf("%s %s: the object is not closed", p.name, msg))
			}
			for _, member := range strs(sdef["required"]) {
				name := member
				if member == sdef["x-credential"] {
					name = p.credential
				}
				checked++
				if !slices.Contains(strs(doc["required"]), name) {
					findings = append(findings, fmt.Sprintf("%s %s.%s: not required", p.name, msg, name))
					continue
				}
				if why := conforms(obj(obj(sdef["properties"])[member]), obj(obj(doc["properties"])[name]), defs); why != "" {
					findings = append(findings, fmt.Sprintf("%s %s.%s: %s", p.name, msg, name, why))
				}
			}
		}
	}
	return findings, checked
}

// nullTypes reports every "type" in the shared schema that admits null:
// no shared member's type may (G42, record pass 21).
func nullTypes(v any, path string, out *[]string) {
	switch x := v.(type) {
	case jsonObject:
		for k, child := range x {
			if k == "type" {
				if s, ok := child.(string); !ok || s == "null" {
					*out = append(*out, path+"/type")
				}
			}
			nullTypes(child, path+"/"+k, out)
		}
	case []any:
		for i, child := range x {
			nullTypes(child, fmt.Sprintf("%s/%d", path, i), out)
		}
	}
}

// TestProtocolSchemasConform is row G42.
func TestProtocolSchemasConform(t *testing.T) {
	shared := readJSON(t, "schema.json")
	defs := obj(shared["$defs"])
	for _, name := range append(slices.Clone(sharedMessages), "Refusal") {
		d := obj(defs[name])
		if d == nil {
			t.Errorf("FAIL schema.json has no $defs/%s", name)
			continue
		}
		for _, r := range strs(d["required"]) {
			if _, ok := obj(d["properties"])[r]; !ok {
				t.Errorf("FAIL schema.json %s requires %s, which it does not define", name, r)
			}
		}
	}
	if obj(defs["HelloParams"])["x-credential"] != "credential" {
		t.Errorf("FAIL schema.json HelloParams names no credential slot")
	}
	var nulls []string
	nullTypes(shared, "#", &nulls)
	for _, p := range nulls {
		t.Errorf("FAIL schema.json %s admits null or is not one type name", p)
	}
	findings, checked := conformanceFindings(t)
	for _, f := range findings {
		t.Errorf("FAIL %s", f)
	}
	if checked != 24 {
		t.Errorf("FAIL %d member checks, want 24 (5+5+1+1 per protocol)", checked)
	}
}
