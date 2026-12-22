package redact

// This file is MagicTools' internal/redact engine (internal/redact/redact.go,
// itself ported from go-llmprovider-sdk), copied and never imported (0046
// MADR section 5; 0046-PLAN Phase CS1, pass 2, finding C2). Every pattern,
// anchor and exception is internal/redact's, with three changes: the
// replacement is a function of the replaced span, so Policy.Bounded can
// replace it without lengthening it (row S19); a PEM pass runs first, so no
// later pass splits a block (row L12); and the expressions are compiled on
// first use, not at import (row X1). Re-sync by hand when
// internal/redact changes; TestInternalRedactProbes runs its probe set here.

import (
	"bytes"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"sync"
)

// maxRedactBytes bounds the work for a single redaction call. A string larger
// than this is truncated with a marker before the regex passes run.
const maxRedactBytes = 256 * 1024

// marker returns the replacement of one secret span.
type marker func(secret []byte) []byte

// pass is one redaction pass: its name (Policy.Rules), the lower-case
// literals one of which every match contains, and the pass itself.
type pass struct {
	name    string
	anchors []string
	apply   func(s *seed, p []byte, mark marker) []byte
}

// seed is the compiled engine.
type seed struct {
	reAuth, reAuthAnchored         *regexp.Regexp
	reKV, reKVAnchored, reKVLong   *regexp.Regexp
	reCookie, reCookiePair         *regexp.Regexp
	reDiagnostic, reDiagnosticCode *regexp.Regexp
	reKiloToken, reDSN, rePEM      *regexp.Regexp
	reToken, reTokenFallback       *regexp.Regexp
	reWordBody, reOllamaKey        *regexp.Regexp
	passes                         []pass
	anchors                        []string
	passAnchors                    [][]int
	anchorRare                     []int
}

// The keywords several passes share.
const (
	kwToken         = "token"
	kwCode          = "code"
	kwKey           = "key"
	kwAuthorization = "authorization"
	kwSecret        = "secret"
	kwCookie        = "cookie"
)

const pemLabel = `(?:RSA |EC |OPENSSH |DSA |PGP |ENCRYPTED )?PRIVATE KEY`

// pemPattern is a PEM private-key block, from BEGIN to END; without an END,
// to the end of its base64 body (row L12).
const pemPattern = `-----BEGIN ` + pemLabel + `-----(?:[\s\S]*?-----END ` + pemLabel + `-----|[A-Za-z0-9+/=\s]*)`

// tokenAlternatives are reToken's standalone, self-identifying secrets; the
// whole match is redacted. Vendor prefixes stay case-sensitive; the legacy
// keyword prefixes are matched case-insensitively.
func tokenAlternatives() []string {
	return []string{
		`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]*`,      // JWT, signed or not
		`\bsk-[A-Za-z0-9]{20}T3BlbkFJ[A-Za-z0-9]{20}\b`,          // OpenAI, legacy
		`\bsk-(?:proj|svcacct|admin|None)-[A-Za-z0-9_-]{16,}`,    // OpenAI, typed
		`\bsk-ant-[a-z]{2,8}[0-9]{2}-[A-Za-z0-9_-]{16,}`,         // Anthropic api03, admin01, oat01, ort01
		`\bsk-or-v1-[0-9a-f]{64}\b`,                              // OpenRouter
		`\bsk-[A-Za-z0-9]{64}\b`,                                 // OpenCode Zen and Go
		`\bxai-[A-Za-z0-9]{80}\b`,                                // xAI
		`\btgp_v1_[A-Za-z0-9_-]{43}`,                             // Together
		`\btgp_[A-Za-z0-9_-]{16,}`,                               // Together, any other
		`\bhf_[A-Za-z0-9]{34}\b`,                                 // Hugging Face
		`\bhf_[A-Za-z0-9]{16,}`,                                  // Hugging Face, any other length
		`\bapi_org_[A-Za-z0-9]{34}\b`,                            // Hugging Face org
		`\bAQ\.Ab[0-9A-Za-z_-]{30,}`,                             // Gemini auth key
		`\bya29\.[0-9A-Za-z_-]{20,}`,                             // Google OAuth access token
		`\b1//0[0-9A-Za-z_-]{40,}`,                               // Google OAuth refresh token
		`\b(?:AKIA|ASIA|AGPA|AIDA|AROA|ANPA|ANVA)[0-9A-Z]{16}\b`, // AWS access key id
		`\bgh[posru]_[A-Za-z0-9]{20,}\b`,                         // GitHub token
		`\bgithub_pat_[A-Za-z0-9_]{20,}\b`,                       // GitHub fine-grained PAT
		`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`,                       // Slack token
		`\b(?:sk|rk|pk)_(?:live|test)_[A-Za-z0-9]{16,}\b`,        // Stripe key
		`\bAIza[0-9A-Za-z_-]{35}`,                                // Google API key, which may end in - or _
		pemPattern,                                               // PEM private key
		`\b(?i:token_|sk_|key_|secret_)[A-Za-z0-9._/+=-]{6,}`,    // legacy keyword prefixes
	}
}

// compiled is the engine, compiled on first use.
var compiled = sync.OnceValue(newSeed)

func newSeed() *seed {
	s := &seed{
		// "[Authorization:] (Bearer|Basic|Token) <credential>". Groups 1
		// and 3 are the optional label, groups 2 and 4 the credential.
		reAuth: regexp.MustCompile(`(?i)((?:authorization\s*[:=]\s*)?)(?:bearer|basic)\s+([A-Za-z0-9._~+/=-]{4,})|((?:authorization\s*[:=]\s*)?)token\s+([A-Za-z0-9._~+/=-]{8,})`),
		// key=value / "key": "value" secret assignments, in JSON (escaped
		// or not), form bodies and headers, in two alternatives tried in
		// order at each start. The first is a secret word's (groups 1-10):
		// group 1 is the key name (group 2) and separator; a quoted value
		// runs to its closing quote (groups 3-5 for ", 6-8 for '); any other
		// value, after an optional quote (group 9), runs to whitespace, a
		// quote, "," or "}" (group 10), as fleet/diagnostics.Redact's does,
		// so "password=abc&def12345" loses its whole value (row L2, record
		// pass 14). The second is a generic "..._key" name's (groups 11-19,
		// the same shape less group 9), whose unquoted value also ends at
		// "\", "&" or ";", as internal/redact's does.
		reKV: regexp.MustCompile(`(?i)(\b((?:[a-z0-9]+[_-]?)*(?:password|passwd|pwd|secret|api[_-]?key|access[_-]?key|client[_-]?secret|private[_-]?key|signature|token|authorization|code[_-]?verifier|device[_-]?code))\b\\?["']?\s*[:=]\s*)` +
			`(?:(\\?")([^"\\]{4,})(\\?")?|(')([^']{4,})(')?|(\\?["']?)([^"'\s,}]{4,}))` +
			`|(\b((?:[a-z0-9]+[_-])+key)\b\\?["']?\s*[:=]\s*)` +
			`(?:(\\?")([^"\\]{4,})(\\?")?|(')([^']{4,})(')?|([^"'\\\s,}&;]{4,}))`),
		// reKV for the bare names code and key, from 8 characters. Group 2
		// is the value.
		reKVLong: regexp.MustCompile(`(?i)(\b(?:code|key)\b\\?["']?\s*[:=]\s*\\?["']?)([^"'\\\s,}&]{8,})`),
		// A Cookie or Set-Cookie header's value; each name=value pair has
		// its value redacted.
		reCookie:     regexp.MustCompile(`(?i)(\b(?:set-)?cookie\s*:\s*)([^\r\n]+)`),
		reCookiePair: regexp.MustCompile(`([^\s=;]+\s*=\s*)([^;]*)`),
		// A diagnostic, not a secret: a plain number or a snake_case word.
		reDiagnostic: regexp.MustCompile(`^(?:\d+|[a-z]+(?:_[a-z]+)+)$`),
		// A bare code's diagnostic as well: letter-only words joined by -
		// or _, in any case.
		reDiagnosticCode: regexp.MustCompile(`^[A-Za-z]+(?:[-_][A-Za-z]+)+$`),
		// Kilo's URL-prefixed token, "{backend URL}:{secret}".
		reKiloToken: regexp.MustCompile(`(https?://[^\s:@/]+(?::\d+)?(?:/[^\s:@]*)?):[A-Za-z0-9._~=-]{16,}`),
		// Credentials in a connection string, scheme://user:pass@host.
		reDSN: regexp.MustCompile(`(?i)\b([a-z][a-z0-9+.-]*://)[^:@/\s]*:[^@/\s]+@`),
		rePEM: regexp.MustCompile(pemPattern),
		// Standalone, self-identifying secrets.
		reToken: regexp.MustCompile(strings.Join(tokenAlternatives(), "|")),
		// The generic sk- and xai- key, masked unless the body is
		// lower-case words joined by -.
		reTokenFallback: regexp.MustCompile(`\b(?:sk|xai)-[A-Za-z0-9_-]{16,}`),
		reWordBody:      regexp.MustCompile(`^[a-z]+(?:-[a-z]+)+$`),
		// Ollama's cloud key, looked for only in text that names Ollama.
		reOllamaKey: regexp.MustCompile(`\b[0-9a-f]{32}\.[A-Za-z0-9_-]{24}\b`),
	}
	s.reKVAnchored = regexp.MustCompile(`^(?:` + s.reKV.String() + `)`)
	s.reAuthAnchored = regexp.MustCompile(`^(?:` + s.reAuth.String() + `)`)
	s.passes = []pass{
		// The PEM block first, so no later pass splits it (row L12).
		{name: "pem", anchors: []string{"-----begin"}, apply: wholeMatch(func(s *seed) *regexp.Regexp { return s.rePEM })},
		{name: "auth", anchors: []string{"bearer", "basic", kwToken}, apply: (*seed).authPass},
		{name: kwCookie, anchors: []string{kwCookie}, apply: (*seed).cookiePass},
		{name: "kv", anchors: []string{"pass", "pwd", kwSecret, kwKey, "signature", kwToken, kwAuthorization, kwCode}, apply: (*seed).kvPass},
		{name: "kvlong", anchors: []string{kwCode, kwKey}, apply: (*seed).kvLongPass},
		{name: "kilo", anchors: []string{"http"}, apply: (*seed).kiloPass},
		{name: "dsn", anchors: []string{"://"}, apply: (*seed).dsnPass},
		{name: "token", anchors: []string{
			"eyj", "sk-", "xai-", "tgp_", "hf_", "akia", "asia", "agpa", "aida", "aroa", "anpa", "anva",
			"ghp_", "gho_", "ghs_", "ghr_", "ghu_", "github_pat_", "xox", "sk_", "rk_", "pk_", "aiza",
			"-----begin", "token_", "key_", "secret_", "api_org_", "aq.ab", "ya29.", "1//0",
		}, apply: wholeMatch(func(s *seed) *regexp.Regexp { return s.reToken })},
		{name: "token-fallback", anchors: []string{"sk-", "xai-"}, apply: (*seed).fallbackPass},
		{name: "ollama", anchors: []string{"ollama"}, apply: wholeMatch(func(s *seed) *regexp.Regexp { return s.reOllamaKey })},
	}
	s.anchors, s.passAnchors = indexAnchors(s.passes)
	s.anchorRare = rarestOffsets(s.anchors)
	return s
}

// redact removes every secret format from p, each secret span replaced by
// mark of it. p is never written; the result may share its array when
// nothing matched.
func (s *seed) redact(p []byte, mark marker) []byte {
	if len(p) > maxRedactBytes {
		// A 3-index slice caps capacity, so append allocates a fresh array.
		trunc := fmt.Sprintf("…[truncated %d bytes]\n", len(p)-maxRedactBytes)
		p = append(p[:maxRedactBytes:maxRedactBytes], trunc...)
	}
	p = foldLetters(p)
	// The anchors are looked up in the text as it was before any pass: a
	// replacement only removes text and adds a marker, so it never adds an
	// anchor.
	var stack [4 << 10]byte
	lower := asciiLower(stack[:0], p)
	var seen anchorsSeen
	for i, ps := range s.passes {
		if !seen.any(s, lower, s.passAnchors[i]) {
			continue
		}
		p = ps.apply(s, p, mark)
	}
	return p
}

// wholeMatch is a pass that replaces each match of re whole.
func wholeMatch(re func(*seed) *regexp.Regexp) func(*seed, []byte, marker) []byte {
	return func(s *seed, p []byte, mark marker) []byte {
		r := re(s)
		if !r.Match(p) {
			return p
		}
		return r.ReplaceAllFunc(p, func(m []byte) []byte { return mark(m) })
	}
}

// fallbackPass masks each generic sk- or xai- key, unless its body, after
// the prefix, is lower-case words joined by -.
func (s *seed) fallbackPass(p []byte, mark marker) []byte {
	if !s.reTokenFallback.Match(p) {
		return p
	}
	return s.reTokenFallback.ReplaceAllFunc(p, func(m []byte) []byte {
		if s.reWordBody.Match(m[bytes.IndexByte(m, '-')+1:]) {
			return m
		}
		return mark(m)
	})
}

// kiloPass keeps a Kilo token's URL and redacts its secret.
func (s *seed) kiloPass(p []byte, mark marker) []byte {
	if !s.reKiloToken.Match(p) {
		return p
	}
	return replaceSubmatches(s.reKiloToken, p, func(sub [][]byte) []byte {
		return slices.Concat(sub[1], []byte(":"), mark(sub[0][len(sub[1])+1:]))
	})
}

// dsnPass keeps a connection string's scheme and redacts user:pass.
func (s *seed) dsnPass(p []byte, mark marker) []byte {
	if !s.reDSN.Match(p) {
		return p
	}
	return replaceSubmatches(s.reDSN, p, func(sub [][]byte) []byte {
		m := sub[0]
		return slices.Concat(sub[1], mark(m[len(sub[1]):len(m)-1]), []byte("@"))
	})
}

// cookiePass redacts the value of each pair in a cookie header.
func (s *seed) cookiePass(p []byte, mark marker) []byte {
	if !s.reCookie.Match(p) {
		return p
	}
	return replaceSubmatches(s.reCookie, p, func(sub [][]byte) []byte {
		pairs := replaceSubmatches(s.reCookiePair, sub[2], func(pair [][]byte) []byte {
			return slices.Concat(pair[1], mark(pair[2]))
		})
		return slices.Concat(sub[1], pairs)
	})
}

// kvLongPass redacts a bare code's or key's value, unless it is a
// diagnostic.
func (s *seed) kvLongPass(p []byte, mark marker) []byte {
	if !s.reKVLong.Match(p) {
		return p
	}
	return replaceSubmatches(s.reKVLong, p, func(sub [][]byte) []byte {
		if s.reDiagnostic.Match(sub[2]) {
			return sub[0]
		}
		if len(sub[1]) >= 4 && bytes.EqualFold(sub[1][:4], []byte(kwCode)) && len(sub[2]) <= diagnosticCodeLimit &&
			s.reDiagnosticCode.Match(sub[2]) {
			return sub[0]
		}
		return slices.Concat(sub[1], mark(sub[2]))
	})
}

// diagnosticCodeLimit bounds a code reDiagnosticCode keeps.
const diagnosticCodeLimit = 40

// redactAuth redacts one reAuth match's scheme and credential, keeping its
// label. After an Authorization label the value is a credential, whatever
// its shape; without one, an ordinary word stays, so "Invalid bearer token"
// and "Basic authentication is not supported" keep their meaning.
func redactAuth(sub [][]byte, mark marker) []byte {
	m := sub[0]
	label, value := sub[1], sub[2]
	if value == nil {
		label, value = sub[3], sub[4]
	}
	if len(label) == 0 && !credentialShaped(value) {
		return m
	}
	return slices.Concat(label, mark(m[len(label):]))
}

// credentialShaped reports whether v looks like a credential rather than a
// word: it holds a digit, token punctuation or a capital after its first
// letter, or it is longer than an ordinary word. A full stop that ends a
// sentence does not count.
func credentialShaped(v []byte) bool {
	v = bytes.TrimRight(v, ".")
	if len(v) >= 20 {
		return true
	}
	for i, c := range v {
		switch {
		case '0' <= c && c <= '9', strings.IndexByte("._~+/=-", c) >= 0, i > 0 && 'A' <= c && c <= 'Z':
			return true
		}
	}
	return false
}

// redactKV redacts one reKV match's value, keeping its quotes. A bare token
// key keeps a diagnostic value, such as "token: 128000".
func (s *seed) redactKV(sub [][]byte, mark marker) []byte {
	m := sub[0]
	if sub[1] == nil { // the generic name's alternative: shift to its groups
		g := sub[10:]
		value := firstNonNil(g[4], g[7], g[9])
		return slices.Concat(g[1], g[3], g[6], mark(value), g[5], g[8])
	}
	value := firstNonNil(sub[4], sub[7], sub[10])
	if bytes.EqualFold(sub[2], []byte(kwToken)) && s.reDiagnostic.Match(value) {
		return m
	}
	return slices.Concat(sub[1], sub[3], sub[6], sub[9], mark(value), sub[5], sub[8])
}

// firstNonNil is the first of vs that is not nil.
func firstNonNil(vs ...[]byte) []byte {
	for _, v := range vs {
		if v != nil {
			return v
		}
	}
	return nil
}

// kvKeywords are literals one of which every reKV name contains.
var kvKeywords = [...]string{"password", "passwd", "pwd", kwSecret, kwKey, "signature", kwToken, kwAuthorization, "verifier", kwCode}

// kvPass is the reKV pass, keyword first: every match's name holds a
// keyword and starts at a word boundary in the run of name bytes that holds
// it, so the pass tries reKV anchored at each boundary in that run, in order,
// taking the first that matches. Text with a byte outside ASCII takes the
// regex's own search, since (?i) folds letters such as the Kelvin sign.
func (s *seed) kvPass(p []byte, mark marker) []byte {
	if !isASCII(p) {
		if !s.reKV.Match(p) {
			return p
		}
		return replaceSubmatches(s.reKV, p, func(sub [][]byte) []byte { return s.redactKV(sub, mark) })
	}
	var stack [4 << 10]byte
	lower := asciiLower(stack[:0], p)
	var out []byte
	last, pos := 0, 0
	for _, ks := range keywordStarts(lower, kvKeywords[:]) {
		if ks < pos {
			continue
		}
		run := ks
		for run > pos && isNameByte(p[run-1]) {
			run--
		}
		for st := run; st <= ks; st++ {
			// \b before a word character: the byte before is not one.
			if !isWordByte(p[st]) || (st > 0 && isWordByte(p[st-1])) {
				continue
			}
			loc := s.reKVAnchored.FindSubmatchIndex(p[st:])
			if loc == nil {
				continue
			}
			end := st + loc[1]
			out = append(out, p[last:st]...)
			out = append(out, s.redactKV(submatches(p[st:], loc), mark)...)
			last, pos = end, end
			break
		}
	}
	if out == nil {
		return p
	}
	return append(out, p[last:]...)
}

// authKeywords are the literals one of which begins every reAuth match.
var authKeywords = [...]string{kwAuthorization, "bearer", "basic", kwToken}

// authPass is the reAuth pass, keyword first, as kvPass is reKV's.
func (s *seed) authPass(p []byte, mark marker) []byte {
	if !isASCII(p) {
		if !s.reAuth.Match(p) {
			return p
		}
		return replaceSubmatches(s.reAuth, p, func(sub [][]byte) []byte { return redactAuth(sub, mark) })
	}
	var stack [4 << 10]byte
	lower := asciiLower(stack[:0], p)
	var out []byte
	last, pos := 0, 0
	for _, st := range keywordStarts(lower, authKeywords[:]) {
		if st < pos {
			continue
		}
		loc := s.reAuthAnchored.FindSubmatchIndex(p[st:])
		if loc == nil {
			continue
		}
		out = append(out, p[last:st]...)
		out = append(out, redactAuth(submatches(p[st:], loc), mark)...)
		last, pos = st+loc[1], st+loc[1]
	}
	if out == nil {
		return p
	}
	return append(out, p[last:]...)
}

// keywordStarts are the offsets in lower of every keywords occurrence, in
// order, each once.
func keywordStarts(lower []byte, keywords []string) []int {
	var starts []int
	for _, kw := range keywords {
		for i := 0; ; {
			j := bytes.Index(lower[i:], []byte(kw))
			if j < 0 {
				break
			}
			starts = append(starts, i+j)
			i += j + 1
		}
	}
	slices.Sort(starts)
	return slices.Compact(starts)
}

// isWordByte is regexp's ASCII \w.
func isWordByte(c byte) bool {
	return 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || c == '_'
}

// isNameByte is a byte reKV's name can hold.
func isNameByte(c byte) bool { return isWordByte(c) || c == '-' }

// isASCII reports whether p holds only ASCII bytes.
func isASCII(p []byte) bool {
	for _, c := range p {
		if c >= 0x80 {
			return false
		}
	}
	return true
}

// replaceSubmatches replaces each match of re in p with f of its groups, read
// from the match where it stands.
func replaceSubmatches(re *regexp.Regexp, p []byte, f func([][]byte) []byte) []byte {
	locs := re.FindAllSubmatchIndex(p, -1)
	if locs == nil {
		return p
	}
	var out []byte
	last := 0
	for _, loc := range locs {
		out = append(out, p[last:loc[0]]...)
		out = append(out, f(submatches(p, loc))...)
		last = loc[1]
	}
	return append(out, p[last:]...)
}

// submatches are the groups of p that loc locates; a group that did not take
// part is nil.
func submatches(p []byte, loc []int) [][]byte {
	sub := make([][]byte, len(loc)/2)
	for i := range sub {
		if loc[2*i] >= 0 {
			sub[i] = p[loc[2*i]:loc[2*i+1]:loc[2*i+1]]
		}
	}
	return sub
}

// foldLetters returns p with the long s (U+017F) and the Kelvin sign
// (U+212A), which (?i) folds into s and k, replaced by those ASCII letters,
// in a new array; p itself when it holds neither. Every regex then sees the
// same boundaries around them.
func foldLetters(p []byte) []byte {
	longS, kelvin := []byte("\u017f"), []byte("\u212a")
	if !bytes.Contains(p, longS) && !bytes.Contains(p, kelvin) {
		return p
	}
	return bytes.ReplaceAll(bytes.ReplaceAll(p, longS, []byte("s")), kelvin, []byte("k"))
}

// asciiLower appends p to dst with ASCII letters lower-cased.
func asciiLower(dst, p []byte) []byte {
	for _, c := range p {
		if 'A' <= c && c <= 'Z' {
			c += 'a' - 'A'
		}
		dst = append(dst, c)
	}
	return dst
}

// byteCommonness ranks bytes from the most common in English prose and error
// messages; a byte not listed is rarer than any listed.
const byteCommonness = " etaoinsrhldcumfpgwyb.,v-k:\"x/0123456789jqz_"

// rarestOffsets returns, for each literal, the offset of its rarest byte.
func rarestOffsets(literals []string) []int {
	at := make([]int, len(literals))
	for i, l := range literals {
		best := -1
		for k := range len(l) {
			r := strings.IndexByte(byteCommonness, l[k])
			if r < 0 {
				r = len(byteCommonness)
			}
			if r > best {
				best, at[i] = r, k
			}
		}
	}
	return at
}

// anchorIn reports whether s holds lit, searching for lit's byte at offset
// rare and checking the whole of lit around each one found.
func anchorIn(s []byte, lit string, rare int) bool {
	c := lit[rare]
	for i := 0; i < len(s); {
		j := bytes.IndexByte(s[i:], c)
		if j < 0 {
			return false
		}
		j += i
		if start := j - rare; start >= 0 && start+len(lit) <= len(s) && string(s[start:start+len(lit)]) == lit {
			return true
		}
		i = j + 1
	}
	return false
}

// maxAnchors bounds the distinct anchors, so anchorsSeen lives on the stack.
const maxAnchors = 64

// indexAnchors numbers the distinct anchors of ps.
func indexAnchors(ps []pass) ([]string, [][]int) {
	var distinct []string
	byPass := make([][]int, len(ps))
	for i, p := range ps {
		for _, a := range p.anchors {
			j := slices.Index(distinct, a)
			if j < 0 {
				j = len(distinct)
				distinct = append(distinct, a)
			}
			byPass[i] = append(byPass[i], j)
		}
	}
	if len(distinct) > maxAnchors {
		panic("redact: more than maxAnchors anchors")
	}
	return distinct, byPass
}

// anchorsSeen records, for one redaction call, what each anchor's lookup
// found.
type anchorsSeen [maxAnchors]uint8

// The states of an anchorsSeen entry.
const (
	anchorUnknown uint8 = iota
	anchorPresent
	anchorAbsent
)

// any reports whether lower holds any of the anchors indexed by idx, looking
// each up at most once per call.
func (seen *anchorsSeen) any(s *seed, lower []byte, idx []int) bool {
	for _, j := range idx {
		if seen[j] == anchorUnknown {
			seen[j] = anchorAbsent
			if anchorIn(lower, s.anchors[j], s.anchorRare[j]) {
				seen[j] = anchorPresent
			}
		}
		if seen[j] == anchorPresent {
			return true
		}
	}
	return false
}
