package schema

import (
	"strings"
	"testing"
)

// optionalTagDoc is FuzzCatalog's pass 5 failing document (committed as the
// seed testdata/fuzz/FuzzCatalog/s27-optional-tag-removed). Facet "00000"'s
// variant a0000 admits its tag phase absent; variant a00 requires phase
// "end" and nothing else.
const optionalTagDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"A:00000000000000000000000000000000",` +
	`"type":"object","additionalProperties":false,"properties":{"kind":{"type":"string","enum":["a","b"]},` +
	`"phase":{"type":"string","enum":["start","end"]},"x":{"type":"integer","minimum":0,"maximum":100},` +
	`"y":{"type":"string","maxLength":10,"pattern":"^000000$"},"z":{"type":"boolean"},` +
	`"w":{"type":"number","minimum":0,"maximum":10}},"required":["kind"],"allOf":[` +
	`{"title":"0000","oneOf":[{"title":"a","required":["kind","x"],"properties":{"kind":{"const":"a"},"x":{"minimum":0,"maximum":10},"y":false}},` +
	`{"title":"b","required":["kind","y"],"properties":{"kind":{"const":"b"},"x":false,"y":true}}]},` +
	`{"title":"00000","oneOf":[{"title":"a0000","properties":{"phase":{"enum":["start"]},"z":true,"w":false}},` +
	`{"title":"a00","required":["phase"],"properties":{"phase":{"const":"end"},"z":false,"w":true}}]}]}`

// TestCatalogVectorsOptionalTagRemoved pins row S27 (record pass 16): removing
// a tag member the root does not require sets that tag to "absent", one of
// its values (row S23), so the vector is a tag-value vector whose verdict is
// the variant the tags then select, not a required-member plant. Each failure
// is a FAIL line; the run goes on.
func TestCatalogVectorsOptionalTagRemoved(t *testing.T) {
	cases := []struct {
		name, doc, vector string
		valid             bool
	}{
		// The fuzz regression: absent phase selects a0000, which {"kind":"a","x":0} satisfies.
		{"fuzz regression: a+a00 without phase", optionalTagDoc, "a+a00/tag-absent/phase", true},
		// The test document: variant "end" also requires w, which "start" forbids.
		{"test document: a+end without phase", unionDoc(goodFacets), "a+end/tag-absent/phase", false},
	}
	for _, c := range cases {
		d, err := Parse([]byte(c.doc), opts)
		if err != nil {
			t.Errorf("FAIL %s: parse: %v", c.name, err)
			continue
		}
		found := false
		for _, v := range Vectors(d) {
			if failure := CheckVector(d, v); failure != "" {
				t.Errorf("FAIL %s: vector %s: %s", c.name, v.Name, failure)
			}
			if strings.Contains(v.Name, "required-removed/phase") {
				t.Errorf("FAIL %s: vector %s plants the optional tag's removal as a required member", c.name, v.Name)
			}
			if v.Name == c.vector {
				found = true
				if v.Valid != c.valid {
					t.Errorf("FAIL %s: vector %s built valid=%v, want %v", c.name, v.Name, v.Valid, c.valid)
				}
			}
		}
		if !found {
			t.Errorf("FAIL %s: generator built no vector %s", c.name, c.vector)
		}
	}
}
