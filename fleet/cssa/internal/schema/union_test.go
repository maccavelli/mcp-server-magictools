package schema

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

// The test document: a "kind" tag and a "phase" tag over two facets.
const unionProps = `"kind":{"type":"string","enum":["a","b"]},` +
	`"phase":{"type":"string","enum":["start","end"]},` +
	`"x":{"type":"integer","minimum":0,"maximum":100},` +
	`"y":{"type":"string","maxLength":16,"pattern":"^[a-z]+$"},` +
	`"z":{"type":"boolean"},` +
	`"w":{"type":"number","minimum":0,"maximum":10}`

const goodFacets = `"allOf":[` +
	`{"title":"kind","oneOf":[` +
	`{"title":"a","required":["kind","x"],"properties":{"kind":{"const":"a"},"x":{"minimum":1,"maximum":50},"y":false}},` +
	`{"title":"b","required":["kind","y"],"properties":{"kind":{"const":"b"},"x":false,"y":true}}]},` +
	`{"title":"phase","oneOf":[` +
	`{"title":"start","properties":{"phase":{"enum":["start"]},"z":true,"w":false}},` +
	`{"title":"end","required":["phase","w"],"properties":{"phase":{"const":"end"},"z":false,"w":true}}]}]`

func unionDoc(facets string) string {
	return doc(unionProps, `"required":["kind"]`, facets)
}

func TestCatalogUnionRules(t *testing.T) {
	if e := parseErr(t, unionDoc(goodFacets)); e != nil {
		t.Fatalf("valid union refused: %v", e)
	}
	swap := func(old, new string) string {
		if !strings.Contains(goodFacets, old) {
			t.Fatalf("anchor %q not in the document", old)
		}
		return unionDoc(strings.Replace(goodFacets, old, new, 1))
	}
	cases := []struct{ name, doc, pointer string }{
		{"disjoint: two overlapping variants", swap(`"kind":{"const":"b"}`, `"kind":{"enum":["a","b"]}`), "/allOf/0/oneOf/1"},
		{"covering: a tag value no variant admits", doc(strings.Replace(unionProps, `["a","b"]`, `["a","b","c"]`, 1), `"required":["kind"]`, goodFacets), "/allOf/0"},
		{"covering: absent for an optional tag", unionDoc(strings.Replace(goodFacets, `{"title":"start","properties"`, `{"title":"start","required":["phase"],"properties"`, 1)), "/allOf/1"},
		{"owned once: a member owned by two facets", swap(`"z":true,"w":false}`, `"z":true,"w":false,"y":true}`), "/allOf/1"},
		{"total mention: an owned member missing from a variant", swap(`"kind":{"const":"b"},"x":false,"y":true`, `"kind":{"const":"b"},"y":true`), "/allOf/0/oneOf/1"},
		{"live: a variant no combination satisfies", unionDoc(strings.NewReplacer(
			`{"title":"a","required":["kind","x"],"properties":{"kind":{"const":"a"},`, `{"title":"a","required":["kind","x","phase"],"properties":{"kind":{"const":"a"},"phase":{"const":"end"},`,
			`"phase":{"enum":["start"]},`, `"phase":{"enum":["start"]},"kind":{"const":"a"},`).Replace(goodFacets)), "/allOf/1/oneOf/0"},
		{"base kept: a root-required member made false", swap(`"kind":{"const":"b"},"x":false`, `"kind":false,"x":false`), "/allOf/0/oneOf/1/properties/kind"},
		{"redaction-safe: an enum value the policy rewrites", doc(strings.Replace(unionProps, `["start","end"]`, `["start","end","secret_abcdef"]`, 1), `"required":["kind"]`, goodFacets), "/properties/phase/enum/2"},
		// Record pass 14 (the second CS1 review): an array member's items.enum
		// is held to the same rule as a member's enum.
		{"redaction-safe: an items.enum value the policy rewrites", doc(unionProps+`,"tags":{"type":"array","maxItems":4,"items":{"type":"string","enum":["ok","secret_abcdef"]}}`, `"required":["kind"]`, goodFacets), "/properties/tags/items/enum/1"},
		{"a variant names a member outside the root", swap(`"y":false}}`, `"y":false,"q":true}}`), "/allOf/0/oneOf/0/properties/q"},
		{"variant title pattern", swap(`{"title":"a",`, `{"title":"A",`), "/allOf/0/oneOf/0/title"},
		{"variant title duplicate", swap(`{"title":"b",`, `{"title":"a",`), "/allOf/0/oneOf/1/title"},
		{"const outside the root enum", swap(`"kind":{"const":"a"}`, `"kind":{"const":"q"}`), "/allOf/0/oneOf/0/properties/kind/const"},
		{"range outside the root bounds", swap(`"x":{"minimum":1,"maximum":50}`, `"x":{"minimum":1,"maximum":500}`), "/allOf/0/oneOf/0/properties/x/maximum"},
		{"facet keyword off the allowlist", swap(`{"title":"kind","oneOf"`, `{"title":"kind","description":"d","oneOf"`), "/allOf/0/description"},
		{"variant keyword off the allowlist", swap(`{"title":"a","required"`, `{"title":"a","type":"object","required"`), "/allOf/0/oneOf/0/type"},
		{"five facets", unionDoc(`"allOf":[` + strings.Repeat(`{"title":"f","oneOf":[{"title":"v","properties":{}}]},`, 4) + `{"title":"f","oneOf":[{"title":"v","properties":{}}]}]`), "/allOf"},
	}
	for _, c := range cases {
		e := parseErr(t, c.doc)
		if e == nil {
			t.Errorf("FAIL %s: accepted", c.name)
			continue
		}
		if e.Code != 3005 || e.Pointer != c.pointer {
			t.Errorf("FAIL %s: code %d pointer %q, want %q (%v)", c.name, e.Code, e.Pointer, c.pointer, e)
		}
	}
}

// tagCapDoc is a facet tagging n enum members, each with two values split
// over two variants by the first tag only.
func tagCapDoc(n int) string {
	var props, va, vb []string
	for i := range n {
		props = append(props, fmt.Sprintf(`"t%d":{"type":"string","enum":["p","q"]}`, i))
		if i == 0 {
			va = append(va, `"t0":{"const":"p"}`)
			vb = append(vb, `"t0":{"const":"q"}`)
			continue
		}
		va = append(va, fmt.Sprintf(`"t%d":{"enum":["p","q"]}`, i))
		vb = append(vb, fmt.Sprintf(`"t%d":{"enum":["p","q"]}`, i))
	}
	req := `"required":["t0"]`
	facet := fmt.Sprintf(`"allOf":[{"title":"f","oneOf":[{"title":"a","properties":{%s}},{"title":"b","properties":{%s}}]}]`,
		strings.Join(va, ","), strings.Join(vb, ","))
	return doc(strings.Join(props, ","), req, facet)
}

func TestCatalogUnionTagCap(t *testing.T) {
	if e := parseErr(t, tagCapDoc(5)); e != nil {
		t.Fatalf("FAIL facet of 5 tags refused: %v", e)
	}
	e := parseErr(t, tagCapDoc(6))
	if e == nil || e.Pointer != "/allOf/0" {
		t.Fatalf("FAIL facet of 6 tags: %v, want refused at /allOf/0", e)
	}
}

func TestCatalogUnionErrorNamesVariant(t *testing.T) {
	d, err := Parse([]byte(unionDoc(goodFacets)), opts)
	if err != nil {
		t.Fatal(err)
	}
	err = d.Validate([]byte(`{"kind":"a","x":1,"y":"abc"}`))
	var ve *ValidationError
	if !errors.As(err, &ve) || ve.Facet != "kind" || ve.Variant != "a" || ve.Member != "y" {
		t.Fatalf("error %v does not name facet kind, variant a, member y", err)
	}
	err = d.Validate([]byte(`{"kind":"a","x":1,"q":1}`))
	if !errors.As(err, &ve) || ve.Member != "q" {
		t.Fatalf("undeclared member: %v", err)
	}
	if err := d.Validate([]byte(`{"kind":"b","y":"abc","phase":"end","w":1.5}`)); err != nil {
		t.Fatalf("valid payload refused: %v", err)
	}
}

// TestCatalogUnionVectors runs the generic vector generator over the test
// document: every vector's verdict from jsonschema-go must equal the
// reference model's, and the plants must be invalid. Each failure is a FAIL
// line; the run goes on.
func TestCatalogUnionVectors(t *testing.T) {
	d, err := Parse([]byte(unionDoc(goodFacets)), opts)
	if err != nil {
		t.Fatal(err)
	}
	vs := Vectors(d)
	valid, plants := 0, 0
	for _, v := range vs {
		if failure := CheckVector(d, v); failure != "" {
			t.Errorf("FAIL %s: %s", v.Name, failure)
		}
		if v.Valid {
			valid++
		} else {
			plants++
		}
	}
	// Live combinations: kind a or b, phase start or end, all compatible.
	if valid != 4 || plants < 12 {
		t.Fatalf("generator built %d valid vectors and %d plants", valid, plants)
	}
	for _, kind := range []string{"required-removed", "forbidden-added", "bound-broken", "pattern-broken", "tag-outside", "undeclared"} {
		found := false
		for _, v := range vs {
			if strings.Contains(v.Name, kind) {
				found = true
			}
		}
		if !found {
			t.Errorf("FAIL generator built no %s plant", kind)
		}
	}
}

func TestCatalogSchemasAdditive(t *testing.T) {
	old, err := Parse([]byte(unionDoc(goodFacets)), opts)
	if err != nil {
		t.Fatal(err)
	}
	ok := []struct{ name, doc string }{
		{"unchanged", unionDoc(goodFacets)},
		{"new optional member, true in its owning facet", doc(unionProps+`,"note":{"type":"string","maxLength":8}`, `"required":["kind"]`,
			strings.Replace(strings.Replace(goodFacets, `"z":true,"w":false}`, `"z":true,"w":false,"note":true}`, 1), `"z":false,"w":true}`, `"z":false,"w":true,"note":true}`, 1))},
		{"variant widened", unionDoc(strings.Replace(goodFacets, `"x":{"minimum":1,"maximum":50}`, `"x":{"minimum":0,"maximum":60}`, 1))},
		{"new tag value with its variant", doc(strings.Replace(unionProps, `["a","b"]`, `["a","b","c"]`, 1), `"required":["kind"]`,
			strings.Replace(goodFacets, `"x":false,"y":true}}]}`, `"x":false,"y":true}},{"title":"c","required":["kind"],"properties":{"kind":{"const":"c"},"x":false,"y":false}}]}`, 1))},
	}
	for _, c := range ok {
		nd, err := Parse([]byte(c.doc), opts)
		if err != nil {
			t.Errorf("FAIL %s: parse: %v", c.name, err)
			continue
		}
		if err := CheckAdditive(old, nd); err != nil {
			t.Errorf("FAIL %s: refused: %v", c.name, err)
		}
	}
	bad := []struct{ name, doc string }{
		{"an enum value removed", doc(strings.Replace(unionProps, `["start","end"]`, `["start","end","mid"]`, 1), `"required":["kind"]`, strings.Replace(goodFacets, `"phase":{"enum":["start"]}`, `"phase":{"enum":["start","mid"]}`, 1))},
		{"a member made false in a variant", unionDoc(strings.Replace(goodFacets, `{"title":"b","required":["kind","y"],"properties":{"kind":{"const":"b"},"x":false,"y":true}}`, `{"title":"b","required":["kind"],"properties":{"kind":{"const":"b"},"x":false,"y":false}}`, 1))},
		{"a maxLength lowered", ""},
		{"a member removed", doc(strings.Replace(unionProps, `,"w":{"type":"number","minimum":0,"maximum":10}`, "", 1), `"required":["kind"]`,
			strings.Replace(strings.Replace(strings.Replace(goodFacets, `,"w":false`, "", 1), `,"w"]`, `]`, 1), `,"w":true`, "", 1))},
		{"a member made required", doc(unionProps, `"required":["kind","phase"]`, goodFacets)},
	}
	// The removed-enum case reads backwards: old has "mid", new does not.
	bad[0], bad[2] = struct{ name, doc string }{"an enum value removed", bad[0].doc}, struct{ name, doc string }{"a maxLength lowered",
		doc(strings.Replace(unionProps, `"maxLength":16`, `"maxLength":15`, 1), `"required":["kind"]`, goodFacets)}
	for i, c := range bad {
		o, n := old, (*Doc)(nil)
		nd, err := Parse([]byte(c.doc), opts)
		if err != nil {
			t.Errorf("FAIL %s: parse: %v", c.name, err)
			continue
		}
		n = nd
		if i == 0 {
			o, n = nd, old
		}
		if err := CheckAdditive(o, n); err == nil {
			t.Errorf("FAIL %s: accepted as additive", c.name)
		}
	}
}
