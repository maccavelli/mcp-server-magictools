package cssa

import (
	"encoding/json/jsontext"
	"testing"
)

// TestRedactPayloadStrict: redactPayload returns its decoder's error and no
// output for a payload that is not strict JSON, never a partial payload
// (finding I2); a member name is never redacted.
func TestRedactPayloadStrict(t *testing.T) {
	pol := defaultPolicy()
	for name, raw := range map[string]string{
		"duplicate member": `{"a":"x","a":"y"}`,
		"invalid UTF-8":    "{\"a\":\"\xff\"}",
		"truncated":        `{"a":"x"`,
		"trailing value":   `{"a":1} {}`,
	} {
		out, n, err := redactPayload(jsontext.Value(raw), pol)
		if err == nil || out != nil || n != 0 {
			t.Errorf("FAIL %s: redactPayload = %q, %d, %v; want an error and no output", name, out, n, err)
		}
	}
	out, n, err := redactPayload(jsontext.Value(`{"pwd=abcd":"pwd=abcd","l":["pwd=abcd",{"pwd=abcd":1}]}`), pol)
	if want := `{"pwd=abcd":"pwd=****","l":["pwd=****",{"pwd=abcd":1}]}`; err != nil || string(out) != want || n != 2 {
		t.Errorf("FAIL names and values: %s, %d, %v; want %s, 2", out, n, err, want)
	}
}
