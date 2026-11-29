package main

import (
	"encoding/json/jsontext"
	jsonv2 "encoding/json/v2"
	"strings"
	"testing"
)

// Record 0023 J2: the proxy wire runs strict jsonv2. Duplicate names
// and invalid UTF-8 are errors routed through the existing failure
// path, never silently mutated the way the v1 encoder resolved them.

// forceFallback builds a frame the InboundMapping fast path refuses
// ("id" before "jsonrpc"), so the full-parse fallback runs.
func forceFallback(idJSON string) []byte {
	return []byte(`{"id":` + idJSON + `,"jsonrpc":"2.0","method":"tools/list"}`)
}

func TestProxyJSONv2_DuplicateNamesRejected(t *testing.T) {
	frame := []byte(`{"id":1,"id":2,"jsonrpc":"2.0","method":"tools/list"}`)
	if _, err := InboundMapping("c1", frame); err == nil {
		t.Fatal("InboundMapping fallback accepted duplicate names; want strict rejection")
	}
	ledger := NewProxyLedger()
	if err := OutboundFilter(frame, ledger); err == nil {
		t.Fatal("OutboundFilter accepted duplicate names; want strict rejection")
	}
}

func TestProxyJSONv2_InvalidUTF8Rejected(t *testing.T) {
	frame := []byte("{\"id\":1,\"jsonrpc\":\"2.0\",\"method\":\"x\",\"s\":\"\xff\"}")
	if _, err := InboundMapping("c1", frame); err == nil {
		t.Fatal("InboundMapping fallback accepted invalid UTF-8; want strict rejection")
	}
	ledger := NewProxyLedger()
	if err := OutboundFilter(frame, ledger); err == nil {
		t.Fatal("OutboundFilter accepted invalid UTF-8; want strict rejection")
	}
}

func TestProxyJSONv2_DuplicateIDNoSilentRewrite(t *testing.T) {
	// Fast path (jsonrpc first): rewrites the FIRST id occurrence —
	// unchanged behavior, pinned here.
	fast := []byte(`{"jsonrpc":"2.0","id":1,"id":2,"method":"x"}`)
	got, err := InboundMapping("c1", fast)
	if err != nil {
		t.Fatalf("fast path: %v", err)
	}
	if !strings.Contains(string(got), `"id":"c1::1"`) {
		t.Fatalf("fast path did not rewrite the first id: %s", got)
	}
	// Fallback (id first): must error, not rewrite the last id the way
	// v1 last-wins unmarshal did. No silent disagreement between paths.
	if _, err := InboundMapping("c1", forceFallback(`1,"id":2`)); err == nil {
		t.Fatal("fallback silently rewrote a duplicate-id frame; want rejection")
	}
}

func TestProxyJSONv2_IDRoundTrip(t *testing.T) {
	cases := []struct {
		name   string
		id     string
		wantID string
	}{
		{"numeric", "42", `"c1::42"`},
		{"string", `"abc"`, `"c1::abc"`},
		// Large ints lose precision in map[string]any under both v1 and
		// v2 (MADR fact table); v2 additionally formats the float64 in
		// scientific notation via %v. The fallback path is not
		// byte-faithful for such ids under either encoder — pinned here
		// as the known, unchanged limitation, not a regression.
		{"large_int", "9007199254740993", `"c1::9.007199254740992e+15"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			// Fallback path: full parse + re-marshal.
			rewritten, err := InboundMapping("c1", forceFallback(tc.id))
			if err != nil {
				t.Fatalf("InboundMapping: %v", err)
			}
			var payload map[string]any
			if err := jsonv2.Unmarshal(rewritten, &payload); err != nil {
				t.Fatalf("re-parse rewritten frame: %v", err)
			}
			if payload["id"] != strings.Trim(tc.wantID, `"`) {
				t.Fatalf("rewritten id = %v, want %s", payload["id"], tc.wantID)
			}
			// Outbound: restore and route to the client.
			ledger := NewProxyLedger()
			ch := ledger.AddClient("c1")
			if err := OutboundFilter(rewritten, ledger); err != nil {
				t.Fatalf("OutboundFilter: %v", err)
			}
			select {
			case routed := <-ch:
				var restored map[string]any
				if err := jsonv2.Unmarshal(routed, &restored); err != nil {
					t.Fatalf("parse routed frame: %v", err)
				}
				switch tc.name {
				case "numeric":
					if restored["id"] != float64(42) {
						t.Fatalf("restored id = %v (%T), want 42", restored["id"], restored["id"])
					}
				case "string":
					if restored["id"] != "abc" {
						t.Fatalf("restored id = %v, want abc", restored["id"])
					}
				case "large_int":
					// Atoi fails on the scientific-notation string, so the
					// id restores as a string — same outcome shape as v1
					// (which produced "9.007199254740992e+15" too).
					if restored["id"] != "9.007199254740992e+15" {
						t.Fatalf("restored id = %v, want scientific-notation string", restored["id"])
					}
				}
			default:
				t.Fatal("no frame routed to client")
			}
		})
	}
}

func TestProxyJSONv2_CRLFTolerated(t *testing.T) {
	// CR is legal JSON whitespace (syntax, not semantics): the stdin
	// decoder must keep tolerating ConPTY-injected CR bytes.
	dec := jsontext.NewDecoder(strings.NewReader("{\"a\":1}\r\n{\"b\":2}\r\n"))
	v1, err := dec.ReadValue()
	if err != nil || string(v1) != `{"a":1}` {
		t.Fatalf("first value: %s %v", v1, err)
	}
	v2, err := dec.ReadValue()
	if err != nil || string(v2) != `{"b":2}` {
		t.Fatalf("second value: %s %v", v2, err)
	}
}
