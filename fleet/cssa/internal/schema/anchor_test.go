package schema

import (
	"strings"
	"testing"
)

// innerAnchorDoc is FuzzCatalog's CS1 pass 6 failing document (committed as
// the seed testdata/fuzz/FuzzCatalog/s28-inner-anchor). Member y's pattern
// ^$0$ has a $ before a literal, so no string matches it.
const innerAnchorDoc = `{"$schema":"https://json-schema.org/draft/2020-12/schema","$id":"A:","type":"object",` +
	`"additionalProperties":false,"properties":{"kind":{"type":"string","enum":["a","b"]},` +
	`"00000":{"type":"string","enum":["00000","000"]},"x":{"type":"integer"},` +
	`"y":{"type":"string","maxLength":10,"pattern":"^$0$"},"0":{"type":"boolean"},"1":{"type":"number"}},` +
	`"required":["kind"],"allOf":[{"title":"","oneOf":[{"title":"a","properties":{"kind":{"const":"a"},` +
	`"x":{"maximum":0},"y":false}},{"title":"b","required":["y"],"properties":{"kind":{"const":"b"},"x":true}}]}]}`

// TestPatternInnerAnchor pins row S28 (record pass 17): Parse refuses a ^ or
// $ anywhere but the pattern's first and last character, at <member>/pattern
// with 3005. An escaped \^ or \$ and a ^ or $ inside a bracket class are
// literals (section 3's escape and class rules), and a class's leading ^ is
// its negation: none is refused by this row. Each failure is a FAIL line; the
// run goes on.
func TestPatternInnerAnchor(t *testing.T) {
	member := func(p string) string {
		return doc(`"a":{"type":"string","maxLength":10,"pattern":"` + p + `"}`)
	}
	refused := []struct{ name, doc, pointer string }{
		{"fuzz regression: ^$0$", innerAnchorDoc, "/properties/y/pattern"},
		{"inner ^", member(`^a^b$`), "/properties/a/pattern"},
		{"inner $", member(`^a$b$`), "/properties/a/pattern"},
		{"doubled leading ^", member(`^^a$`), "/properties/a/pattern"},
		{"doubled trailing $", member(`^a$$`), "/properties/a/pattern"},
		{"^ opening a group", member(`^(^a)$`), "/properties/a/pattern"},
		{"$ as an alternative", member(`^(?:a|$)b$`), "/properties/a/pattern"},
	}
	for _, c := range refused {
		e := parseErr(t, c.doc)
		if e == nil {
			t.Errorf("FAIL %s: accepted", c.name)
			continue
		}
		if e.Code != 3005 || e.Pointer != c.pointer || !strings.Contains(e.Msg, "first and last character") {
			t.Errorf("FAIL %s: code %d pointer %q msg %q, want 3005 %q and the inner-anchor reason", c.name, e.Code, e.Pointer, e.Msg, c.pointer)
		}
	}
	accepted := []struct{ name, pattern string }{
		{"escaped ^ and $", `^\\^a\\$b$`},
		{"^ and $ inside a class", `^[a^$]$`},
		{"empty pattern", `^$`},
		{"alternation in a group", `^(?:a|b)$`},
	}
	for _, c := range accepted {
		if e := parseErr(t, member(c.pattern)); e != nil {
			t.Errorf("FAIL %s (%s): refused: %v", c.name, c.pattern, e)
		}
	}
	// A negated class's ^ is not an anchor, so row S28 never refuses it.
	// Row S29 refuses ^[^a]$ for another reason (TestPatternNegatedClassRefused);
	// this case pins only that the reason is not row S28's.
	if e := parseErr(t, member(`^[^a]$`)); e != nil && strings.Contains(e.Msg, "first and last character") {
		t.Errorf("FAIL negated class (^[^a]$): refused as an inner anchor: %v", e)
	}
}
