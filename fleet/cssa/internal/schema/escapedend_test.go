package schema

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestPatternEscapedEnd pins row S30 (record pass 19): whether a pattern's
// final $ is the end anchor or an escaped literal depends on the parity of the
// backslash run before it. An even run (zero included) leaves the $ unescaped,
// so it is the anchor; an odd run escapes it, so the pattern has no end anchor
// and is refused. Each failure is a FAIL line; the run goes on.
func TestPatternEscapedEnd(t *testing.T) {
	member := func(p string) string {
		q, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		return doc(`"a":{"type":"string","maxLength":10,"pattern":` + string(q) + `}`)
	}
	for _, c := range []struct{ name, pattern string }{
		{"a literal backslash then the anchor", `^a\\$`},
		{"two literal backslashes then the anchor", `^\\\\$`},
		{"a literal backslash alone", `^\\$`},
		{"no backslash", `^a$`},
	} {
		if e := parseErr(t, member(c.pattern)); e != nil {
			t.Errorf("FAIL %s (%s): refused: %v", c.name, c.pattern, e)
		}
	}
	for _, c := range []struct{ name, pattern string }{
		{"an escaped $ ends the pattern", `^a\$`},
		{"a backslash pair then an escaped $", `^a\\\$`},
		{"an escaped $ alone", `^\$`},
	} {
		e := parseErr(t, member(c.pattern))
		if e == nil {
			t.Errorf("FAIL %s (%s): accepted", c.name, c.pattern)
			continue
		}
		if e.Code != 3005 || e.Pointer != "/properties/a/pattern" || !strings.Contains(e.Msg, "ends with $") {
			t.Errorf("FAIL %s (%s): code %d pointer %q msg %q, want 3005 /properties/a/pattern and the starts-with-^-ends-with-$ reason", c.name, c.pattern, e.Code, e.Pointer, e.Msg)
		}
	}
}
