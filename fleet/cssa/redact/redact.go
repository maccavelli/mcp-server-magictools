// Package redact is the fleet redaction policy: one implementation for every
// CSSA sink and for collector ingress (0046 MADR section 5).
//
// The patterns are MagicTools' internal/redact's, all of them, copied and
// never imported (seed.go), with a PEM pass first that redacts a private-key
// block's header, body and footer (row L12). Every span
// fleet/diagnostics.Redact removes, this policy removes too
// (TestDiagnosticsParity), but for internal/redact's three reviewed
// exceptions: an ordinary word after Bearer, Basic or Token with no
// Authorization label, a plain number after "token" ("token: 128000"), and a
// snake_case word after "token". To that end a secret word's unquoted value
// ends where fleet/diagnostics' does, at whitespace, a quote, "," or "}",
// not at "&", ";" or "\" as internal/redact's does (row L2, record pass 14).
// Each pass names the span it removes: an authorization keeps its
// label and loses its scheme and credential; an assignment keeps its key and
// loses its value; a self-identifying token is removed whole.
package redact

import "strings"

// Marker replaces a secret in log, span and metric strings.
const Marker = "[REDACTED]"

// Policy is a redaction policy. The zero value redacts nothing; use Default.
type Policy struct {
	s    *seed
	deny map[string]bool
}

// denyList is the default-deny attribute list (section 5): paths, tokens,
// secrets, passwords, queries, request and response bodies, prompts and
// cookies, and the version 2 tool-outcome signal's intent_context, which is
// never logged (0046-MADR row K10). A key matches on its last dot-separated
// segment, compared case-insensitively, when it equals an entry or ends with
// "_" and the entry.
var denyList = [...]string{"path", kwToken, kwSecret, "password", "query", "body", "prompt", kwCookie, "intent_context"}

// Default returns the fleet default policy.
func Default() *Policy {
	p := &Policy{s: compiled(), deny: map[string]bool{}}
	for _, d := range denyList {
		p.deny[d] = true
	}
	return p
}

// Rules returns the names of the policy's passes, in order.
func (p *Policy) Rules() []string {
	if p == nil || p.s == nil {
		return nil
	}
	out := make([]string, len(p.s.passes))
	for i, ps := range p.s.passes {
		out[i] = ps.name
	}
	return out
}

func markFull([]byte) []byte { return []byte(Marker) }

// markBounded never lengthens: a span of 10 bytes or more becomes Marker, a
// shorter one '*' repeated to its length (row S19).
func markBounded(m []byte) []byte {
	if len(m) >= len(Marker) {
		return []byte(Marker)
	}
	return []byte(strings.Repeat("*", len(m)))
}

// String redacts s for a log, span or metric string: each secret becomes
// Marker. It reports whether anything changed.
func (p *Policy) String(s string) (string, bool) { return p.apply(s, markFull) }

// Bounded redacts s for an event or state payload string, never lengthening
// it (row S19): a match of 10 bytes or more becomes Marker, a shorter one
// "*" repeated to its length. It reports whether anything changed.
func (p *Policy) Bounded(s string) (string, bool) { return p.apply(s, markBounded) }

// Rewrites reports whether the policy would change s (row S23's
// redaction-safe rule over enum values).
func (p *Policy) Rewrites(s string) bool {
	_, changed := p.String(s)
	return changed
}

func (p *Policy) apply(s string, mark marker) (string, bool) {
	if p == nil || p.s == nil {
		return s, false
	}
	out := string(p.s.redact([]byte(s), mark))
	return out, out != s
}

// Denied reports whether an attribute key is on the deny list (row L9).
// Descriptor dimensions are exempt: callers never ask for them.
func (p *Policy) Denied(key string) bool {
	if p == nil {
		return false
	}
	seg := key
	if i := strings.LastIndexByte(key, '.'); i >= 0 {
		seg = key[i+1:]
	}
	seg = strings.ToLower(seg)
	if p.deny[seg] {
		return true
	}
	for d := range p.deny {
		if strings.HasSuffix(seg, "_"+d) {
			return true
		}
	}
	return false
}
