package schema

import (
	"regexp/syntax"
	"testing"
)

// TestPatternShortestMatch pins the shortest-match bound row S13's
// satisfiable-member rule uses (record pass 15): exact for every construct the
// dialect admits except those the record lists as bounded.
func TestPatternShortestMatch(t *testing.T) {
	for _, c := range []struct {
		pattern string
		want    int
	}{
		{`^0000000$`, 7},
		{`^$`, 0},
		{`^a*$`, 0},
		{`^a?$`, 0},
		{`^a+$`, 1},
		{`^a{4}$`, 4},
		{`^a{2,9}$`, 2},
		{`^(ab){2}$`, 4},
		{`^(?:ab|c)d$`, 2},
		{`^(a|bcd)$`, 1},
		{`^[a-f]{3}$`, 3},
		{`^[0-9a-f]{32}$`, 32},
		{`^a(b+c?)d$`, 3},
		{`^(?:a|b)+c{3}$`, 4},
		{`^a{1000}$`, 1000},
	} {
		re, err := syntax.Parse(c.pattern, syntax.Perl)
		if err != nil {
			t.Fatalf("FAIL %s: %v", c.pattern, err)
		}
		if got := shortestMatch(re); got != c.want {
			t.Errorf("FAIL %s: shortest match %d, want %d", c.pattern, got, c.want)
		}
	}
}

// TestSatisfiableStringMember: a string member whose pattern needs more
// characters than its maxLength admits is refused at its pattern (row S13,
// record pass 15); the fuzz regression is the first case.
func TestSatisfiableStringMember(t *testing.T) {
	refused := []struct{ name, doc, pointer string }{
		{"fuzz regression: maxLength 0, ^0000000$", doc(`"y":{"type":"string","maxLength":0,"pattern":"^0000000$"}`), "/properties/y/pattern"},
		{"one over", doc(`"a":{"type":"string","maxLength":3,"pattern":"^a{4}$"}`), "/properties/a/pattern"},
		{"group repeat", doc(`"a":{"type":"string","maxLength":3,"pattern":"^(ab){2}$"}`), "/properties/a/pattern"},
		{"plus and literal", doc(`"a":{"type":"string","maxLength":1,"pattern":"^a+b$"}`), "/properties/a/pattern"},
		{"every alternative too long", doc(`"a":{"type":"string","maxLength":1,"pattern":"^(?:ab|cde)$"}`), "/properties/a/pattern"},
	}
	for _, c := range refused {
		e := parseErr(t, c.doc)
		if e == nil {
			t.Errorf("FAIL %s: accepted", c.name)
			continue
		}
		if e.Code != 3005 || e.Pointer != c.pointer {
			t.Errorf("FAIL %s: code %d pointer %q, want 3005 %q", c.name, e.Code, e.Pointer, c.pointer)
		}
	}
	accepted := []struct{ name, doc string }{
		{"exactly maxLength", doc(`"a":{"type":"string","maxLength":7,"pattern":"^0000000$"}`)},
		{"star under maxLength 0", doc(`"a":{"type":"string","maxLength":0,"pattern":"^a*$"}`)},
		{"optional under maxLength 0", doc(`"a":{"type":"string","maxLength":0,"pattern":"^a?$"}`)},
		{"one alternative fits", doc(`"a":{"type":"string","maxLength":1,"pattern":"^(?:a|bcd)$"}`)},
	}
	for _, c := range accepted {
		if e := parseErr(t, c.doc); e != nil {
			t.Errorf("FAIL %s: refused: %v", c.name, e)
		}
	}
}
