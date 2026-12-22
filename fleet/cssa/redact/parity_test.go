package redact_test

// TestDiagnosticsParity is row L2's parity case (record pass 14, 2026-12-21;
// the CS1 review's blocker 2): over fleet/diagnostics' own test inputs, the
// review's probes and a generated set over its keys and separators, every
// span fleet/diagnostics.Redact removes is gone from this policy's output too,
// but for internal/redact's three reviewed exceptions. fleet/cssa may not
// import fleet/diagnostics (row X3), so its four patterns are copied here as
// the oracle, and the test first checks that each copy is still, byte for
// byte, a literal in fleet/diagnostics/redact.go.

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// The oracle: fleet/diagnostics/redact.go's patterns, copied.
const (
	diagAuth       = `(?i)((?:authorization\s*[:=]\s*)?)(?:bearer|basic|token)\s+[A-Za-z0-9._~+/=-]{8,}`
	diagAssignment = `(?i)(\b(?:password|passwd|pwd|secret|api[_-]?key|access[_-]?key|client[_-]?secret|token|authorization)\b["']?\s*[:=]\s*["']?)[^"'\s,}]{4,}`
	diagDSN        = `(?i)\b([a-z][a-z0-9+.-]*://)[^:@/\s]*:[^@/\s]+@`
)

var diagTokens = []string{
	`eyJ[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+`,
	`\b(?:AKIA|ASIA|AGPA|AIDA|AROA|ANPA|ANVA)[0-9A-Z]{16}\b`,
	`\bgh[posru]_[A-Za-z0-9]{20,}\b`,
	`\bgithub_pat_[A-Za-z0-9_]{20,}\b`,
	`\bxox[baprs]-[A-Za-z0-9-]{10,}\b`,
	`\b(?:sk|rk|pk)_(?:live|test)_[A-Za-z0-9]{16,}\b`,
	`\bAIza[0-9A-Za-z_-]{35}\b`,
	`-----BEGIN (?:RSA |EC |OPENSSH |DSA |PGP |ENCRYPTED )?PRIVATE KEY-----`,
	`\b(?i:token_|sk_|key_|secret_)[A-Za-z0-9._/+=-]{6,}`,
}

var (
	reDiagAuth       = regexp.MustCompile(diagAuth)
	reDiagAssignment = regexp.MustCompile(diagAssignment)
	reDiagDSN        = regexp.MustCompile(diagDSN)
	reDiagToken      = regexp.MustCompile(strings.Join(diagTokens, "|"))
	reOrdinaryWord   = regexp.MustCompile(`^[A-Za-z][a-z]*$`)
	reTokenDiag      = regexp.MustCompile(`^(?:\d+|[a-z]+(?:_[a-z]+)+)$`)
)

// removed is one span the oracle redacts, with what the exceptions need.
type removed struct {
	span, pass, key string
	labelled        bool
}

// oracle applies fleet/diagnostics.Redact's passes in its order and returns
// its output and the spans each pass removed.
func oracle(line string) (string, []removed) {
	var spans []removed
	marker := "[REDACTED]"
	line = reDiagAuth.ReplaceAllStringFunc(line, func(m string) string {
		sub := reDiagAuth.FindStringSubmatch(m)
		rest := m[len(sub[1]):]
		value := rest[strings.LastIndexAny(rest, " \t\r\n\f\v")+1:]
		spans = append(spans, removed{span: value, pass: "auth", labelled: sub[1] != ""})
		return sub[1] + marker
	})
	line = reDiagAssignment.ReplaceAllStringFunc(line, func(m string) string {
		sub := reDiagAssignment.FindStringSubmatch(m)
		key := regexp.MustCompile(`(?i)^[a-z_-]+`).FindString(sub[1])
		spans = append(spans, removed{span: m[len(sub[1]):], pass: "assignment", key: strings.ToLower(key)})
		return sub[1] + marker
	})
	line = reDiagDSN.ReplaceAllStringFunc(line, func(m string) string {
		sub := reDiagDSN.FindStringSubmatch(m)
		cred := m[len(sub[1]) : len(m)-1]
		for _, part := range strings.SplitN(cred, ":", 2) {
			if part != "" {
				spans = append(spans, removed{span: part, pass: "dsn"})
			}
		}
		return sub[1] + marker + "@"
	})
	line = reDiagToken.ReplaceAllStringFunc(line, func(m string) string {
		spans = append(spans, removed{span: m, pass: "token"})
		return marker
	})
	return line, spans
}

// exception reports whether a span the oracle removes is one of
// internal/redact's reviewed exceptions, which this policy keeps.
func exception(r removed) bool {
	value := strings.TrimRight(r.span, ".")
	switch {
	case r.pass == "auth" && !r.labelled && len(value) < 20 && reOrdinaryWord.MatchString(value):
		return true // an ordinary word after Bearer, Basic or Token
	case r.pass == "assignment" && r.key == "token" && reTokenDiag.MatchString(r.span):
		return true // token: 128000, or a snake_case word
	}
	return false
}

// diagnosticsInputs are fleet/diagnostics' own test inputs
// (buffer_test.go: TestBufferRedaction, TestRedactLeavesCleanLines).
var diagnosticsInputs = []string{
	"password=hunter2hunter2",
	"Authorization: Bearer abcdefghijklmnop",
	"token AKIAABCDEFGHIJKLMNOP seen",
	"dsn postgres://user:pa55word@db/x",
	"jwt eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiIxIn0.c2lnbmF0dXJl",
	"api_key=sk_live_0123456789abcdefghij",
	"pending secret=abcdefgh",
	"password=visible",
	"",
	"level=INFO msg=started port=8080",
	"typeof value",
	"tokenizer ready",
}

// reviewProbes are the CS1 review's parity probes.
var reviewProbes = []string{
	"password=abc&def12345", "password=ab;cdefghij", `password=ab\cdefgh`, "Bearer abcdefghijklmnop",
	"token=abcd_efgh", "token: max_tokens_here", "Authorization: Token abcdefghij", "secret=xyzw", "api_key=1234",
	"AIza" + "SyA1234567890123456789012345678901x",
}

// generated crosses fleet/diagnostics' key words with its separators and
// value shapes that hold the bytes the two value classes disagree on.
func generated() []string {
	keys := []string{"password", "passwd", "pwd", "secret", "api_key", "api-key", "apikey", "access_key", "access-key",
		"client_secret", "client-secret", "token", "authorization", "PASSWORD", "Api_Key"}
	values := []string{"abc&def12345", "ab;cdefghij", `ab\cdefgh`, "hunter2hunter2", "Zq8vLm2n", "a1b2&c3d4", "x;y&z\\w99"}
	forms := []func(k, v string) string{
		func(k, v string) string { return "cfg " + k + "=" + v + " end" },
		func(k, v string) string { return "cfg " + k + ": " + v + " end" },
		func(k, v string) string { return "cfg " + k + "=" + v },
		func(k, v string) string { return "a=1&" + k + "=" + v },
		func(k, v string) string { return "{" + k + ":" + v + "}" },
		func(k, v string) string { return `{"` + k + `": "` + v + `"}` },
		func(k, v string) string { return k + "='" + v + "', next" },
	}
	var out []string
	for _, k := range keys {
		for _, v := range values {
			for _, f := range forms {
				out = append(out, f(k, v))
			}
		}
	}
	return out
}

func TestDiagnosticsParity(t *testing.T) {
	src, err := os.ReadFile(filepath.Join("..", "..", "diagnostics", "redact.go"))
	if err != nil {
		t.Fatalf("read fleet/diagnostics/redact.go: %v", err)
	}
	for _, lit := range append([]string{diagAuth, diagAssignment, diagDSN}, diagTokens...) {
		if !strings.Contains(string(src), "`"+lit+"`") {
			t.Errorf("FAIL oracle drift: %q is no longer a literal in fleet/diagnostics/redact.go", lit)
		}
	}
	p := redact.Default()
	inputs := append(append(append([]string{}, diagnosticsInputs...), reviewProbes...), generated()...)
	failed := 0
	for _, in := range inputs {
		diag, spans := oracle(in)
		got, _ := p.String(in)
		for _, r := range spans {
			if len(r.span) < 4 || exception(r) || !strings.Contains(got, r.span) || strings.Contains(diag, r.span) {
				continue
			}
			if failed < 40 {
				t.Errorf("FAIL %q: fleet/diagnostics removes %q (%s pass), this policy keeps it: %q", in, r.span, r.pass, got)
			}
			failed++
			break
		}
	}
	if failed > 0 {
		t.Errorf("FAIL %d of %d inputs keep a span fleet/diagnostics.Redact removes", failed, len(inputs))
	}
	// The exceptions are exceptions, not omissions: each is kept here and
	// removed by the oracle.
	for _, keep := range []string{"Bearer abcdefghijklmnop", "token: 128000", "token=max_tokens_here"} {
		if _, spans := oracle(keep); len(spans) == 0 {
			t.Errorf("FAIL exception %q: the oracle removes nothing, so the exception is untested", keep)
		}
		if got, changed := p.String(keep); changed {
			t.Errorf("FAIL exception %q changed to %q", keep, got)
		}
	}
}
