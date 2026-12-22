package schema

import (
	"strings"
	"testing"
)

// TestPatternNegatedClassRefused pins row S29 (record pass 18): Parse refuses
// a negated bracket class at <member>/pattern with 3005. Go stores a negated
// class as its complement up to U+10FFFF, so walkPattern's ASCII check refuses
// it; RE2 and non-u ECMA-262 can disagree on non-ASCII text, which is why the
// record refuses them. Each failure is a FAIL line; the run goes on.
func TestPatternNegatedClassRefused(t *testing.T) {
	member := func(p string) string {
		return doc(`"a":{"type":"string","maxLength":10,"pattern":"` + p + `"}`)
	}
	for _, c := range []struct{ name, pattern string }{
		{"single member", `^[^a]$`},
		{"range and digits", `^[^a-z0-9]$`},
		{"inside a group", `^(?:[^a]b)$`},
		{"with a quantifier", `^[^a]{2,3}$`},
	} {
		e := parseErr(t, member(c.pattern))
		if e == nil {
			t.Errorf("FAIL %s (%s): accepted", c.name, c.pattern)
			continue
		}
		if e.Code != 3005 || e.Pointer != "/properties/a/pattern" || !strings.Contains(e.Msg, "ASCII ranges only") {
			t.Errorf("FAIL %s (%s): code %d pointer %q msg %q, want 3005 /properties/a/pattern and the ASCII-ranges reason", c.name, c.pattern, e.Code, e.Pointer, e.Msg)
		}
	}
	// A non-negated class, and a ^ that is not first in a class, stay admitted.
	for _, p := range []string{`^[a-z0-9]$`, `^[a^]$`} {
		if e := parseErr(t, member(p)); e != nil {
			t.Errorf("FAIL class %s: refused: %v", p, e)
		}
	}
}
