package schema

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"testing"
)

// opts are the options the tests parse with: a redaction stub that rewrites
// any value holding "secret_", and a 600-byte envelope.
var opts = Options{
	Rewrites:       func(s string) bool { return strings.Contains(s, "secret_") },
	EnvelopeBytes:  600,
	MaxRecordBytes: 16 << 10,
}

const head = `"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"https://cssa.fleet/schema/1/test.event","type":"object","additionalProperties":false`

func doc(props string, extra ...string) string {
	s := `{` + head + `,"properties":{` + props + `}`
	for _, e := range extra {
		s += "," + e
	}
	return s + "}"
}

const okProps = `"tool":{"type":"string","maxLength":128},"outcome":{"type":"string","enum":["ok","tool_error"]},"n":{"type":"integer","minimum":0,"maximum":100}`

func parseErr(t *testing.T, d string) *Error {
	t.Helper()
	_, err := Parse([]byte(d), opts)
	if err == nil {
		return nil
	}
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("Parse error %v is not *Error", err)
	}
	return e
}

func TestRestrictedSchemaProfile(t *testing.T) {
	if e := parseErr(t, doc(okProps, `"required":["tool","outcome"]`)); e != nil {
		t.Fatalf("valid document refused: %v", e)
	}
	cases := []struct {
		name, doc, pointer string
	}{
		{"$schema draft-07", strings.Replace(doc(okProps), "draft/2020-12/schema", "draft-07/schema#", 1), "/$schema"},
		{"$schema missing", `{"$id":"https://x/y","type":"object","additionalProperties":false,"properties":{}}`, "/$schema"},
		{"$id missing", `{"$schema":"https://json-schema.org/draft/2020-12/schema","type":"object","additionalProperties":false,"properties":{}}`, "/$id"},
		{"$id relative", strings.Replace(doc(okProps), "https://cssa.fleet/schema/1/test.event", "test.event", 1), "/$id"},
		{"type missing", strings.Replace(doc(okProps), `"type":"object",`, "", 1), "/type"},
		{"additionalProperties missing", strings.Replace(doc(okProps), `,"additionalProperties":false`, "", 1), "/additionalProperties"},
		{"additionalProperties true", strings.Replace(doc(okProps), `"additionalProperties":false`, `"additionalProperties":true`, 1), "/additionalProperties"},
		{"$ref", doc(`"a":{"$ref":"#/x"}`), "/properties/a/$ref"},
		{"if", doc(okProps, `"if":{}`), "/if"},
		{"not", doc(`"a":{"type":"string","maxLength":3,"not":{}}`), "/properties/a/not"},
		{"anyOf", doc(okProps, `"anyOf":[]`), "/anyOf"},
		{"dependentRequired", doc(okProps, `"dependentRequired":{}`), "/dependentRequired"},
		{"unevaluatedProperties", doc(okProps, `"unevaluatedProperties":false`), "/unevaluatedProperties"},
		{"$comment", doc(`"a":{"type":"string","maxLength":3,"$comment":"x"}`), "/properties/a/$comment"},
		{"unknown keyword", doc(`"a":{"type":"string","maxLength":3,"x-foo":1}`), "/properties/a/x-foo"},
		{"nested object", doc(`"a":{"type":"object"}`), "/properties/a/type"},
		{"string without maxLength", doc(`"a":{"type":"string"}`), "/properties/a"},
		{"maxLength over 1024", doc(`"a":{"type":"string","maxLength":1025}`), "/properties/a/maxLength"},
		{"minLength 2", doc(`"a":{"type":"string","maxLength":9,"minLength":2}`), "/properties/a/minLength"},
		{"33 properties", doc(manyProps(33)), "/properties"},
		{"format uuid", doc(`"a":{"type":"string","maxLength":36,"format":"uuid"}`), "/properties/a/format"},
		{"date-time without the pattern", doc(`"a":{"type":"string","maxLength":30,"format":"date-time"}`), "/properties/a/format"},
		{"pattern unanchored", doc(`"a":{"type":"string","maxLength":64,"pattern":"^[0-9a-f]{32}"}`), "/properties/a/pattern"},
		{"pattern top-level alternation", doc(`"a":{"type":"string","maxLength":8,"pattern":"^a$|^b$"}`), "/properties/a/pattern"},
		{"pattern factored alternation", doc(`"a":{"type":"string","maxLength":8,"pattern":"^ab$|^ac$"}`), "/properties/a/pattern"},
		{"pattern dot", doc(`"a":{"type":"string","maxLength":8,"pattern":"^a.b$"}`), "/properties/a/pattern"},
		{"pattern \\d", doc(`"a":{"type":"string","maxLength":8,"pattern":"^\\d+$"}`), "/properties/a/pattern"},
		{"pattern lookahead", doc(`"a":{"type":"string","maxLength":8,"pattern":"^(?=a)a$"}`), "/properties/a/pattern"},
		{"pattern lazy", doc(`"a":{"type":"string","maxLength":8,"pattern":"^a+?$"}`), "/properties/a/pattern"},
		{"pattern non-ASCII", doc(`"a":{"type":"string","maxLength":8,"pattern":"^é$"}`), "/properties/a/pattern"},
		{"pattern does not compile", doc(`"a":{"type":"string","maxLength":8,"pattern":"^[a$"}`), "/properties/a/pattern"},
		{"pattern over 256 bytes", doc(`"a":{"type":"string","maxLength":8,"pattern":"^` + strings.Repeat("a", 256) + `$"}`), "/properties/a/pattern"},
		{"pattern on an integer", doc(`"a":{"type":"integer","pattern":"^1$"}`), "/properties/a/pattern"},
		{"pattern beside enum", doc(`"a":{"type":"string","enum":["x"],"pattern":"^x$"}`), "/properties/a/pattern"},
		{"enum of 65", doc(`"a":{"type":"string","enum":[` + enumValues(65) + `]}`), "/properties/a/enum"},
		{"enum value over 64 bytes", doc(`"a":{"type":"string","enum":["` + strings.Repeat("v", 65) + `"]}`), "/properties/a/enum/0"},
		{"enum duplicate", doc(`"a":{"type":"string","enum":["x","x"]}`), "/properties/a/enum/1"},
		{"maximum over I-JSON", doc(`"a":{"type":"integer","maximum":9007199254740992}`), "/properties/a/maximum"},
		{"array without maxItems", doc(`"a":{"type":"array","items":{"type":"integer"}}`), "/properties/a"},
		{"array of arrays", doc(`"a":{"type":"array","maxItems":2,"items":{"type":"array","maxItems":1,"items":{"type":"integer"}}}`), "/properties/a/items/type"},
		{"required names an undeclared member", doc(okProps, `"required":["zz"]`), "/required/0"},
		{"type list", doc(`"a":{"type":["string","null"],"maxLength":3}`), "/properties/a/type"},
		{"default", doc(`"a":{"type":"integer","default":1}`), "/properties/a/default"},
		{"$defs", doc(okProps, `"$defs":{}`), "/$defs"},
	}
	for _, c := range cases {
		e := parseErr(t, c.doc)
		if e == nil {
			t.Errorf("FAIL %s: accepted", c.name)
			continue
		}
		if e.Code != 3005 || e.Pointer != c.pointer {
			t.Errorf("FAIL %s: code %d pointer %q, want 3005 %q (%v)", c.name, e.Code, e.Pointer, c.pointer, e)
		}
	}
	// An enum member needs no maxLength (delta check, 2026-12-19).
	if e := parseErr(t, doc(`"s":{"type":"string","enum":["a","b"]}`)); e != nil {
		t.Errorf("enum member without maxLength refused: %v", e)
	}
	// The date-time form with A.1's pattern and maxLength 30 is accepted.
	if e := parseErr(t, doc(`"at":{"type":"string","format":"date-time","maxLength":30,"pattern":"`+jsonEscape(TimestampPattern)+`"}`)); e != nil {
		t.Errorf("A.1 timestamp member refused: %v", e)
	}
	// An anchored portable pattern is accepted.
	if e := parseErr(t, doc(`"id":{"type":"string","maxLength":64,"pattern":"^[0-9a-f]{32}$"}`)); e != nil {
		t.Errorf("anchored pattern refused: %v", e)
	}
}

func TestSchemaPatternMatch(t *testing.T) {
	d, err := Parse([]byte(doc(`"id":{"type":"string","maxLength":64,"pattern":"^[0-9a-f]{32}$"}`, `"required":["id"]`)), opts)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Validate([]byte(`{"id":"0123456789abcdef0123456789abcdef"}`)); err != nil {
		t.Errorf("matching payload refused: %v", err)
	}
	for _, p := range []string{`{"id":"0123456789abcdef0123456789abcdef0"}`, `{"id":"xyz"}`} {
		err := d.Validate([]byte(p))
		if err == nil || !strings.Contains(err.Error(), "id") {
			t.Errorf("non-matching payload %s: %v", p, err)
		}
	}
	// Ingress validates without pattern (row S22).
	if err := d.ValidatePatternFree([]byte(`{"id":"[REDACTED]"}`)); err != nil {
		t.Errorf("pattern-free form refused a redacted value: %v", err)
	}
	if err := d.ValidatePatternFree([]byte(`{"id":1}`)); err == nil {
		t.Errorf("pattern-free form accepted a wrong type")
	}
}

// TestValidateStrictJSON: a payload with a duplicate member name, invalid
// UTF-8 or data after its value is refused by both forms, before
// jsonschema-go sees it (0046-PLAN Phase CS1, pass 2, finding I2).
func TestValidateStrictJSON(t *testing.T) {
	d, err := Parse([]byte(doc(`"id":{"type":"string","maxLength":64}`, `"required":["id"]`)), opts)
	if err != nil {
		t.Fatal(err)
	}
	if err := d.Validate([]byte(`{"id":"ok"}`)); err != nil {
		t.Fatalf("valid payload refused: %v", err)
	}
	for name, p := range map[string]string{
		"duplicate member": `{"id":"a","id":"b"}`,
		"invalid UTF-8":    "{\"id\":\"\xff\"}",
		"trailing value":   `{"id":"a"} {"id":"b"}`,
	} {
		for form, validate := range map[string]func([]byte) error{"full": d.Validate, "pattern-free": d.ValidatePatternFree} {
			if err := validate([]byte(p)); err == nil || !strings.Contains(err.Error(), "not strict JSON") {
				t.Errorf("FAIL %s, %s form: %v, want a strict-JSON refusal", name, form, err)
			}
		}
	}
}

func TestEventSchemaBoundedByConstruction(t *testing.T) {
	// The payload bound: each string at maxLength bytes, six bytes each.
	one := doc(`"s":{"type":"string","maxLength":1000}`)
	d, err := Parse([]byte(one), opts)
	if err != nil {
		t.Fatal(err)
	}
	want := opts.EnvelopeBytes - 2 + len(`{"s":}`) + 2 + 1000*6
	if d.MaxEncoded != want {
		t.Fatalf("MaxEncoded = %d, want %d", d.MaxEncoded, want)
	}
	// Exactly at the bound is accepted; one byte under the need is refused
	// with the path.
	exact := doc(`"a":{"type":"string","maxLength":1000},"b":{"type":"integer"},"c":{"type":"array","maxItems":3,"items":{"type":"string","enum":["x","yy"]}}`)
	probe, err := Parse([]byte(exact), Options{Rewrites: opts.Rewrites, EnvelopeBytes: opts.EnvelopeBytes, MaxRecordBytes: 1 << 30})
	if err != nil {
		t.Fatal(err)
	}
	at := Options{Rewrites: opts.Rewrites, EnvelopeBytes: opts.EnvelopeBytes, MaxRecordBytes: probe.MaxEncoded}
	dd, err := Parse([]byte(exact), at)
	if err != nil {
		t.Fatalf("schema at the bound refused: %v", err)
	}
	wantMax := opts.EnvelopeBytes - 2 + len(`{"a":,"b":,"c":}`) + (2 + 6000) + len("-9007199254740991") + (2 + 3*len(`"yy"`) + 2)
	if dd.MaxEncoded != wantMax {
		t.Fatalf("MaxEncoded = %d, want %d", dd.MaxEncoded, wantMax)
	}
	over := at
	over.MaxRecordBytes--
	if _, err := Parse([]byte(exact), over); err == nil {
		t.Fatal("schema one byte over the bound accepted")
	} else {
		var e *Error
		if !errors.As(err, &e) || e.Code != 3005 || e.Pointer != "/properties/a" {
			t.Fatalf("over-bound error %v, want 3005 at /properties/a", err)
		}
	}
	// An instance at every cap, every string byte a control character, fits.
	big := map[string]any{"a": strings.Repeat("\x01", 1000), "b": -9007199254740991, "c": []string{"yy", "yy", "yy"}}
	b, _ := json.Marshal(big)
	if got := at.EnvelopeBytes - 2 + len(b); got > at.MaxRecordBytes {
		t.Fatalf("worst-case instance encodes to %d > %d", got, at.MaxRecordBytes)
	}
}

func manyProps(n int) string {
	var parts []string
	for i := range n {
		parts = append(parts, fmt.Sprintf(`"p%d":{"type":"boolean"}`, i))
	}
	return strings.Join(parts, ",")
}

func enumValues(n int) string {
	var parts []string
	for i := range n {
		parts = append(parts, fmt.Sprintf(`"v%d"`, i))
	}
	return strings.Join(parts, ",")
}

func jsonEscape(s string) string {
	b, _ := json.Marshal(s)
	return string(b[1 : len(b)-1])
}
