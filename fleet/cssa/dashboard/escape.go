package dashboard

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Escape is the one function a renderer calls on text it did not write, such
// as a log body, an attribute, a title or a card, before the text reaches a
// terminal or a page (row L5). The result holds no control character and no
// byte that is not UTF-8, so a terminal cannot be driven by it, no character
// that reorders or splits text on screen, and no markup character, so a page
// cannot parse it. It is meant to be shown as text in either medium.
//
//   - newline, carriage return and tab become the two characters \n, \r and \t;
//     every other control character below U+0020, and DEL, becomes \xNN;
//   - the C1 controls (U+0080 to U+009F, which a terminal may read as CSI or
//     OSC), the bidirectional controls, the line and paragraph separators, and
//     the zero-width and format characters (U+200B to U+200D, U+2060 to
//     U+2064, U+FEFF) become \uNNNN; the tag characters (U+E0000 to U+E007F)
//     become \UNNNNNNNN;
//   - a byte that is not part of valid UTF-8 becomes \xNN;
//   - <, >, &, " and ' become the entities &lt;, &gt;, &amp;, &#34; and &#39;.
//
// A backslash is not escaped, so Escape is not reversible; it is a display
// form, and nothing parses it back.
func Escape(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		r, size := utf8.DecodeRuneInString(s[i:])
		if r == utf8.RuneError && size == 1 {
			fmt.Fprintf(&b, `\x%02x`, s[i])
			i++
			continue
		}
		i += size
		switch {
		case r == '\n':
			b.WriteString(`\n`)
		case r == '\r':
			b.WriteString(`\r`)
		case r == '\t':
			b.WriteString(`\t`)
		case r < 0x20 || r == 0x7f:
			fmt.Fprintf(&b, `\x%02x`, r)
		case needsUnicodeEscape(r) && r > 0xffff:
			fmt.Fprintf(&b, `\U%08x`, r)
		case needsUnicodeEscape(r):
			fmt.Fprintf(&b, `\u%04x`, r)
		case r == '<':
			b.WriteString("&lt;")
		case r == '>':
			b.WriteString("&gt;")
		case r == '&':
			b.WriteString("&amp;")
		case r == '"':
			b.WriteString("&#34;")
		case r == '\'':
			b.WriteString("&#39;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// needsUnicodeEscape reports the characters above ASCII that a terminal acts
// on or that change how the text around them is shown.
func needsUnicodeEscape(r rune) bool {
	switch {
	case r >= 0x80 && r <= 0x9f: // C1 controls
		return true
	case r == 0x061c || r == 0x200e || r == 0x200f: // Arabic letter mark, LRM, RLM
		return true
	case r >= 0x2028 && r <= 0x202e: // line and paragraph separators, bidi embeddings and overrides
		return true
	case r >= 0x2066 && r <= 0x2069: // bidi isolates
		return true
	// Record pass 14 (row L5, the second CS1 review): characters that hide
	// text or join it invisibly.
	case r >= 0x200b && r <= 0x200d: // zero-width space, non-joiner, joiner
		return true
	case r >= 0x2060 && r <= 0x2064: // word joiner, invisible operators
		return true
	case r == 0xfeff: // byte order mark, zero-width no-break space
		return true
	case r >= 0xe0000 && r <= 0xe007f: // tag characters
		return true
	}
	return false
}
