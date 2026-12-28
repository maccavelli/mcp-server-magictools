package redact_test

import (
	"testing"

	"github.com/maccavelli/mcp-server-magictools/fleet/cssa/redact"
)

// TestDenyListIntentContext is row K10's carry ruling: the version 2 signal's
// intent_context is on the default-deny attribute list, at any group depth and
// as a suffix, so no record attribute carries it; intent alone is not denied.
func TestDenyListIntentContext(t *testing.T) {
	p := redact.Default()
	for _, k := range []string{"intent_context", "x.intent_context", "x_intent_context", "a.b.Intent_Context"} {
		if !p.Denied(k) {
			t.Errorf("FAIL Denied(%q) = false, want true", k)
		}
	}
	for _, k := range []string{"intent", "context", "intent_contexts"} {
		if p.Denied(k) {
			t.Errorf("FAIL Denied(%q) = true, want false", k)
		}
	}
}
