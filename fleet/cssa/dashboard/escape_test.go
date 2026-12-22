package dashboard_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/dashboard"
)

// TestPresentationEscaping is row L5: log text reaches a terminal or a page
// only through Escape, which leaves nothing a terminal would act on and
// nothing a page would parse as markup.
func TestPresentationEscaping(t *testing.T) {
	for _, c := range []struct{ name, in, want string }{
		{"ESC sequence", "\x1b[31mred\x1b[0m", `\x1b[31mred\x1b[0m`},
		{"OSC title with BEL", "\x1b]0;title\x07", `\x1b]0;title\x07`},
		{"script tag", "<script>alert(1)</script>", `&lt;script&gt;alert(1)&lt;/script&gt;`},
		{"ampersand and quotes", `a&b "q" 'r'`, `a&amp;b &#34;q&#34; &#39;r&#39;`},
		{"newline CR tab NUL", "a\nb\r\tc\x00", `a\nb\r\tc\x00`},
		{"DEL", "a\x7fb", `a\x7fb`},
		{"C1 CSI", "\u009b31m", `\u009b31m`},
		{"bidi override", "a\u202eb", `a\u202eb`},
		{"line separators", "\u2028\u2029", `\u2028\u2029`},
		{"invalid UTF-8", "a\xff\xfeb", `a\xff\xfeb`},
		// Record pass 14 (the second CS1 review): zero-width and format
		// characters, and the tag characters, which hide or smuggle text.
		{"zero-width space and joiners", "a\u200b\u200c\u200db", `a\u200b\u200c\u200db`},
		{"word joiner and invisible operators", "a\u2060\u2061\u2062\u2063\u2064b", `a\u2060\u2061\u2062\u2063\u2064b`},
		{"byte order mark", "a\ufeffb", `a\ufeffb`},
		{"tag characters", "a\U000E0001\U000E0041\U000E007Fb", `a\U000e0001\U000e0041\U000e007fb`},
		{"plain text", "héllo 日本語 😀 plain.", "héllo 日本語 😀 plain."},
		{"empty", "", ""},
	} {
		if got := dashboard.Escape(c.in); got != c.want {
			t.Errorf("FAIL %s: Escape(%q) = %q, want %q", c.name, c.in, got, c.want)
		}
	}
}

var entities = strings.NewReplacer("&lt;", "", "&gt;", "", "&amp;", "", "&#34;", "", "&#39;", "")

// TestPresentationEscapingEveryRune is row L5 as a property: no code point
// of the first 768, and no byte, survives as a control character or a markup
// character, and the output is always valid UTF-8.
func TestPresentationEscapingEveryRune(t *testing.T) {
	bad := func(r rune) bool {
		return r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || strings.ContainsRune(`<>&"'`, r) ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) || r == 0x2028 || r == 0x2029
	}
	for r := rune(0); r < 0x300; r++ {
		out := dashboard.Escape("a" + string(r) + "b")
		if !utf8.ValidString(out) {
			t.Errorf("FAIL U+%04X: invalid UTF-8 output %q", r, out)
		}
		for _, o := range entities.Replace(out) { // an entity is the one way '&' may appear
			if bad(o) {
				t.Errorf("FAIL U+%04X: output %q holds U+%04X", r, out, o)
				break
			}
		}
		if !bad(r) && out != "a"+string(r)+"b" {
			t.Errorf("FAIL U+%04X: a printable rune changed: %q", r, out)
		}
	}
	for b := 0x80; b < 0x100; b++ {
		out := dashboard.Escape("a" + string([]byte{byte(b)}) + "b")
		if !utf8.ValidString(out) || strings.ContainsRune(out, utf8.RuneError) {
			t.Errorf("FAIL byte %#x: output %q", b, out)
		}
	}
	for _, r := range []rune{0x202a, 0x202b, 0x202c, 0x202d, 0x202e, 0x2066, 0x2067, 0x2068, 0x2069, 0x2028, 0x2029} {
		for _, o := range entities.Replace(dashboard.Escape(string(r))) {
			if bad(o) {
				t.Errorf("FAIL U+%04X survived: %q", r, dashboard.Escape(string(r)))
			}
		}
	}
}
