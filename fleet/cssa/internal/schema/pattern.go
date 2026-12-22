package schema

import (
	"regexp"
	"regexp/syntax"
	"strings"
)

// syntaxChars are the characters a backslash may escape: the only escapes
// both RE2 and ECMA-262 read the same way.
const syntaxChars = `\^$.|?*+()[]{}/-`

// checkPattern applies section 3's portability rule and returns the
// compiled pattern, or why it is refused. It reads both the source text and
// the regexp/syntax parse tree. An escaped \^ or \$ and a ^ or $ inside a
// bracket class are literals; any other ^ or $ is an anchor (row S28).
func checkPattern(p string) (*regexp.Regexp, string) {
	if why := checkPatternShape(p); why != "" {
		return nil, why
	}
	depth, inClass := 0, false
	for i := 0; i < len(p); i++ {
		c := p[i]
		switch {
		case c == '\\':
			if i+1 >= len(p) || !strings.ContainsRune(syntaxChars, rune(p[i+1])) {
				return nil, `a backslash only before a syntax character (no \d, \w, \s, \b or class escape)`
			}
			i++
		case inClass:
			if c == ']' {
				inClass = false
			} else if c == '[' && i+1 < len(p) && p[i+1] == ':' {
				return nil, "no POSIX class"
			}
		case c == '[':
			inClass = true
			if i+1 < len(p) && p[i+1] == '^' {
				i++
			}
			if i+1 < len(p) && p[i+1] == ']' {
				i++ // a literal ] first in a class
			}
		case c == '(':
			if i+1 < len(p) && p[i+1] == '?' {
				if i+2 >= len(p) || p[i+2] != ':' {
					return nil, "only (...) and (?:...) groups: no lookaround, flags or named group"
				}
			}
			depth++
		case c == ')':
			depth--
		case c == '|' && depth == 0:
			return nil, "no top-level alternation"
		case c == '.':
			return nil, ". is refused (line terminators differ)"
		case (c == '^' && i != 0) || (c == '$' && i != len(p)-1):
			// Row S28: an unescaped ^ or $ outside a bracket class is an
			// anchor, allowed only as the first and the last character.
			return nil, "^ and $ only as the pattern's first and last character (row S28)"
		case (c == '?' || c == '*' || c == '+' || c == '}') && i+1 < len(p) && p[i+1] == '?':
			return nil, "no lazy quantifier"
		}
	}
	re, err := syntax.Parse(p, syntax.Perl)
	if err != nil {
		return nil, "does not compile: " + err.Error()
	}
	if why := walkPattern(re); why != "" {
		return nil, why
	}
	compiled, err := regexp.Compile(p)
	if err != nil {
		return nil, "does not compile: " + err.Error()
	}
	return compiled, ""
}

// checkPatternShape holds section 3's whole-text rules: the length, printable
// ASCII, and the leading ^ and trailing $.
func checkPatternShape(p string) string {
	if len(p) > MaxPattern {
		return "a pattern is at most 256 bytes"
	}
	for i := 0; i < len(p); i++ {
		if p[i] < 0x20 || p[i] > 0x7e {
			return "a pattern is printable ASCII"
		}
	}
	if !strings.HasPrefix(p, "^") || !strings.HasSuffix(p, "$") || endsEscaped(p) {
		return "a pattern starts with ^ and ends with $"
	}
	return ""
}

// endsEscaped reports whether the final $ is escaped (row S30): an odd run of
// backslashes right before it. An even run, zero included, leaves it the anchor.
func endsEscaped(p string) bool {
	run := 0
	for i := len(p) - 2; i >= 0 && p[i] == '\\'; i-- {
		run++
	}
	return run%2 == 1
}

func walkPattern(re *syntax.Regexp) string {
	switch re.Op {
	case syntax.OpAnyChar, syntax.OpAnyCharNotNL:
		return ". is refused"
	case syntax.OpWordBoundary, syntax.OpNoWordBoundary:
		return `\b is refused`
	case syntax.OpRepeat:
		if re.Max > MaxRepeat {
			return "a repeat bound is at most 1000"
		}
	case syntax.OpCharClass:
		for _, r := range re.Rune {
			if r > 0x7e {
				return "bracket classes hold ASCII ranges only"
			}
		}
	}
	if re.Flags&syntax.NonGreedy != 0 && (re.Op == syntax.OpStar || re.Op == syntax.OpPlus || re.Op == syntax.OpQuest || re.Op == syntax.OpRepeat) {
		return "no lazy quantifier"
	}
	for _, s := range re.Sub {
		if why := walkPattern(s); why != "" {
			return why
		}
	}
	return ""
}

// shortestMatch is the length, in characters, of the shortest string the
// parse tree matches (row S26). It is exact for every construct checkPattern
// admits, except that an empty-width assertion (^, $) and a branch that can
// never match count as zero, so it is a lower bound: a pattern that cannot
// match at all is not caught by it. Go's parser caps nested repeats at 1000,
// so the sum cannot overflow.
func shortestMatch(re *syntax.Regexp) int {
	switch re.Op {
	case syntax.OpLiteral:
		return len(re.Rune)
	case syntax.OpCharClass:
		return 1
	case syntax.OpCapture, syntax.OpPlus:
		return shortestMatch(re.Sub[0])
	case syntax.OpRepeat:
		return re.Min * shortestMatch(re.Sub[0])
	case syntax.OpConcat:
		n := 0
		for _, s := range re.Sub {
			n += shortestMatch(s)
		}
		return n
	case syntax.OpAlternate:
		n := shortestMatch(re.Sub[0])
		for _, s := range re.Sub[1:] {
			n = min(n, shortestMatch(s))
		}
		return n
	}
	return 0 // star, quest, empty match, assertions, no match
}

// minimalMatch builds the shortest string the pattern's tree matches,
// choosing the first branch and the lowest character of each class.
func minimalMatch(p string) string {
	re, err := syntax.Parse(p, syntax.Perl)
	if err != nil {
		return ""
	}
	var b strings.Builder
	gen(&b, re.Simplify())
	return b.String()
}

func gen(b *strings.Builder, re *syntax.Regexp) {
	switch re.Op {
	case syntax.OpLiteral:
		for _, r := range re.Rune {
			b.WriteRune(r)
		}
	case syntax.OpCharClass:
		if len(re.Rune) > 0 {
			r := re.Rune[0]
			if r < 0x21 && re.Rune[1] >= 0x21 {
				r = 0x21
			}
			b.WriteRune(r)
		}
	case syntax.OpCapture, syntax.OpPlus:
		gen(b, re.Sub[0])
	case syntax.OpRepeat:
		for range re.Min {
			gen(b, re.Sub[0])
		}
	case syntax.OpConcat:
		for _, s := range re.Sub {
			gen(b, s)
		}
	case syntax.OpAlternate:
		gen(b, re.Sub[0])
	}
}
