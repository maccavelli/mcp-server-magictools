package orchestrator_test

import (
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"math"
	"regexp"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
	"github.com/maccavelli/mcp-server-magictools/fleet/orchestrator"
)

// v2Value is A.10's closed object, as the gateway's reader (row T7, CS5)
// decodes it. The test decoder below is T7's rules on the producer side: a
// closed object of at most 1 KiB, v 2, the outcome and reason enums, the
// category pattern, and isError governing.
type v2Value struct {
	V             int      `json:"v"`
	Outcome       string   `json:"outcome"`
	Reason        string   `json:"reason,omitzero"`
	Category      string   `json:"category,omitzero"`
	Inferred      bool     `json:"inferred,omitzero"`
	Confidence    *float64 `json:"confidence,omitzero"`
	IntentContext string   `json:"intent_context,omitzero"`
}

var (
	errNoSignal  = errors.New("no signal")
	errVersion   = errors.New("not version 2")
	errMalformed = errors.New("malformed")
	errTooLarge  = errors.New("over 1 KiB")
	errIsError   = errors.New("a non-ok outcome on an isError result")
	categoryRE   = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)
	outcomes     = []string{"ok", "empty", "partial", "degraded"}
	reasons      = []string{"no_match", "filtered", "truncated", "rate_limited", "fallback_provider", "cache_only", "timeout_partial", "other"}
)

// decodeV2 is T7's decoder over a result's _meta only; content is never read.
func decodeV2(result *p.CallToolResult) (v2Value, error) {
	meta, ok := result.Meta.Get()
	if !ok {
		return v2Value{}, errNoSignal
	}
	raw, ok := meta.Additional[orchestrator.MetaKey]
	if !ok {
		return v2Value{}, errNoSignal
	}
	if len(raw) > 1024 {
		return v2Value{}, errTooLarge
	}
	var probe struct {
		V *int `json:"v"`
	}
	if err := json.Unmarshal(raw, &probe); err != nil {
		return v2Value{}, errMalformed
	}
	if probe.V == nil || *probe.V != 2 {
		return v2Value{}, errVersion
	}
	var v v2Value
	if err := json.Unmarshal(raw, &v, json.RejectUnknownMembers(true)); err != nil {
		return v2Value{}, errMalformed
	}
	if !slices.Contains(outcomes, v.Outcome) || (v.Reason != "" && !slices.Contains(reasons, v.Reason)) ||
		(v.Category != "" && !categoryRE.MatchString(v.Category)) ||
		(v.Confidence != nil && (math.IsNaN(*v.Confidence) || *v.Confidence < 0 || *v.Confidence > 1)) ||
		len(v.IntentContext) > 256 || !utf8.ValidString(v.IntentContext) {
		return v2Value{}, errMalformed
	}
	if failed, _ := result.IsError.Get(); failed && v.Outcome != "ok" {
		return v2Value{}, errIsError
	}
	return v, nil
}

func mustDecodeV2(t *testing.T, result *p.CallToolResult) v2Value {
	t.Helper()
	v, err := decodeV2(result)
	if err != nil {
		meta, _ := result.Meta.Get()
		t.Fatalf("FAIL the signal does not decode as version 2: %v (%s)", err, meta.Additional[orchestrator.MetaKey])
	}
	return v
}

func rawSignal(t *testing.T, result *p.CallToolResult) string {
	t.Helper()
	meta, _ := result.Meta.Get()
	return string(meta.Additional[orchestrator.MetaKey])
}

// TestInjectWritesVersion2 is row K10: Inject writes A.10's version 2 form,
// keeps every other _meta member, and maps Success with isError governing.
func TestInjectWritesVersion2(t *testing.T) {
	cases := []struct {
		success, isError bool
		want             string
	}{
		{true, false, "ok"},
		{true, true, "ok"},
		{false, false, "empty"},
		{false, true, "ok"},
	}
	for _, c := range cases {
		result := textResult(t, "body")
		result.Meta = p.Present(p.ResultMetaObject{Additional: map[string]jsontext.Value{"example.com/other": jsontext.Value(`{"a":1}`)}})
		if c.isError {
			result.IsError = p.Present(true)
		}
		if err := orchestrator.Inject(result, orchestrator.Signal{Success: c.success, Confidence: 1, IntentContext: "find", Category: "search"}); err != nil {
			t.Fatal(err)
		}
		v, err := decodeV2(result)
		if err != nil {
			t.Errorf("FAIL success=%v isError=%v: %v (%s)", c.success, c.isError, err, rawSignal(t, result))
			continue
		}
		if v.Outcome != c.want || !v.Inferred || v.Category != "search" {
			t.Errorf("FAIL success=%v isError=%v: %+v, want outcome %s, inferred, category search", c.success, c.isError, v, c.want)
		}
		if meta, _ := result.Meta.Get(); string(meta.Additional["example.com/other"]) != `{"a":1}` {
			t.Errorf("FAIL success=%v isError=%v: another _meta member lost: %v", c.success, c.isError, meta.Additional)
		}
	}
	// A category outside A.10's pattern is omitted, never written.
	for _, bad := range []string{"Search", "", "9x", strings.Repeat("a", 65), "a b"} {
		result := textResult(t, "body")
		if err := orchestrator.Inject(result, orchestrator.Signal{Success: true, Category: bad}); err != nil {
			t.Fatal(err)
		}
		if v := mustDecodeV2(t, result); v.Category != "" {
			t.Errorf("FAIL category %q carried: %+v", bad, v)
		}
	}
}

// TestInjectConfidenceIntentMembers is row K10's carry ruling: the two
// optional members are written only by Inject, and only when valid.
func TestInjectConfidenceIntentMembers(t *testing.T) {
	result := textResult(t, "body")
	if err := orchestrator.Inject(result, orchestrator.Signal{Success: true, Confidence: 0.75, IntentContext: "find the file"}); err != nil {
		t.Fatal(err)
	}
	v := mustDecodeV2(t, result)
	if v.Confidence == nil || *v.Confidence != 0.75 || v.IntentContext != "find the file" {
		t.Errorf("FAIL members not carried: %s", rawSignal(t, result))
	}
	for _, c := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.01, 1.01} {
		result := textResult(t, "body")
		if err := orchestrator.Inject(result, orchestrator.Signal{Success: true, Confidence: c}); err != nil {
			t.Errorf("FAIL confidence %v: Inject failed: %v", c, err)
			continue
		}
		raw := rawSignal(t, result)
		if strings.Contains(raw, "confidence") {
			t.Errorf("FAIL confidence %v written: %s", c, raw)
		}
		if strings.Contains(raw, "intent_context") {
			t.Errorf("FAIL an empty intent_context written: %s", raw)
		}
		if v := mustDecodeV2(t, result); v.Outcome != "ok" {
			t.Errorf("FAIL confidence %v: outcome %q", c, v.Outcome)
		}
	}
	// SetOutcome and Middleware write neither member.
	set := textResult(t, "body")
	if err := orchestrator.SetOutcome(set, orchestrator.Outcome{Kind: orchestrator.OutcomePartial, Reason: orchestrator.ReasonTruncated, Category: "search"}); err != nil {
		t.Fatal(err)
	}
	if raw := rawSignal(t, set); strings.Contains(raw, "confidence") || strings.Contains(raw, "intent_context") {
		t.Errorf("FAIL SetOutcome wrote an Inject-only member: %s", raw)
	}
	mw := runMiddleware(t, func() *p.CallToolResult { return textResult(t, "hit") })
	if raw := rawSignal(t, mw); strings.Contains(raw, "confidence") || strings.Contains(raw, "intent_context") {
		t.Errorf("FAIL Middleware wrote an Inject-only member: %s", raw)
	}
	// A value without the members decodes as ok with no error.
	bare := textResult(t, "body")
	bare.Meta = p.Present(p.ResultMetaObject{Additional: map[string]jsontext.Value{orchestrator.MetaKey: jsontext.Value(`{"v":2,"outcome":"ok"}`)}})
	if v, err := decodeV2(bare); err != nil || v.Outcome != "ok" || v.Confidence != nil || v.IntentContext != "" {
		t.Errorf("FAIL a value without the optional members: %+v, %v", v, err)
	}
}

// TestInjectIntentContextCap is row K10's 256-byte cap, cut on a rune
// boundary after invalid bytes are removed.
func TestInjectIntentContextCap(t *testing.T) {
	inject := func(s string) string {
		t.Helper()
		result := textResult(t, "body")
		if err := orchestrator.Inject(result, orchestrator.Signal{Success: true, Confidence: 1, IntentContext: s, Category: strings.Repeat("c", 64)}); err != nil {
			t.Fatal(err)
		}
		if raw := rawSignal(t, result); len(raw) > 1024 {
			t.Errorf("FAIL the value is %d bytes, over 1 KiB", len(raw))
		}
		return mustDecodeV2(t, result).IntentContext
	}
	if got := inject(strings.Repeat("a", 256)); got != strings.Repeat("a", 256) {
		t.Errorf("FAIL 256 bytes not kept whole: %d bytes", len(got))
	}
	if got := inject(strings.Repeat("a", 257)); got != strings.Repeat("a", 256) {
		t.Errorf("FAIL 257 bytes not cut to 256: %d bytes", len(got))
	}
	// A 3-byte rune at bytes 255..257 straddles the cap and is dropped whole.
	straddle := strings.Repeat("a", 255) + "€" + "tail"
	got := inject(straddle)
	if got != strings.Repeat("a", 255) || !utf8.ValidString(got) {
		t.Errorf("FAIL the straddling rune: %d bytes, valid %v", len(got), utf8.ValidString(got))
	}
	// Escaped text: the inner 1 KiB check holds for control bytes and quotes
	// too (2026-12-27; the encoded bound is TestInjectIntentContextEncodedBound).
	for _, escaped := range []string{strings.Repeat("\x01", 256), strings.Repeat(`"`, 256)} {
		if got := inject(escaped); got == "" || len(got) > 256 {
			t.Errorf("FAIL escaped text cut to %d bytes", len(got))
		}
	}
	if got := inject("ab\xffcd\xfe"); got != "abcd" {
		t.Errorf("FAIL invalid bytes not removed: %q", got)
	}
	if got := inject(strings.Repeat("\xff", 300)); got != "" {
		t.Errorf("FAIL only invalid bytes: %q, want the member omitted", got)
	}
}

// TestInjectIntentContextEncodedBound is row K10's cap as ruled on
// 2026-12-27 ("Bound the encoded size"): text that JSON escaping grows
// (control bytes, quotes, backslashes, mixed with multi-byte runes) is cut on
// a rune boundary until the encoded value is at most 1,024 bytes, so T7's
// reader never ignores the signal; the cut keeps as much as fits.
func TestInjectIntentContextEncodedBound(t *testing.T) {
	cases := []struct{ name, in string }{
		{"256 control bytes", strings.Repeat("\x01", 256)},
		{"256 quotes", strings.Repeat(`"`, 256)},
		{"256 backslashes", strings.Repeat(`\`, 256)},
		{"control bytes and euro signs", strings.Repeat("\x1f€", 64)},
		{"quotes and four-byte runes", strings.Repeat("\"\U0001F600", 51)},
		{"tabs and newlines", strings.Repeat("\t\n", 128)},
		{"plain text stays whole", strings.Repeat("a", 256)},
	}
	for _, c := range cases {
		result := textResult(t, "body")
		signal := orchestrator.Signal{Success: true, Confidence: 0.123456789, IntentContext: c.in, Category: strings.Repeat("c", 64)}
		if err := orchestrator.Inject(result, signal); err != nil {
			t.Errorf("FAIL %s: Inject failed: %v", c.name, err)
			continue
		}
		raw := rawSignal(t, result)
		if len(raw) > orchestrator.ValueMax {
			t.Errorf("FAIL %s: the value is %d bytes, over 1 KiB", c.name, len(raw))
			continue
		}
		v, err := decodeV2(result)
		if err != nil {
			t.Errorf("FAIL %s: T7's reader ignores the signal: %v", c.name, err)
			continue
		}
		got := v.IntentContext
		if !utf8.ValidString(got) || !strings.HasPrefix(c.in, got) {
			t.Errorf("FAIL %s: %q is not a valid rune-boundary prefix of the input", c.name, got)
			continue
		}
		capped := c.in
		if len(capped) > orchestrator.IntentContextMax {
			cut := orchestrator.IntentContextMax
			for cut > 0 && !utf8.RuneStart(capped[cut]) {
				cut--
			}
			capped = capped[:cut]
		}
		if got == capped {
			continue
		}
		// The cut is the longest that fits: one more rune is over 1 KiB.
		_, size := utf8.DecodeRuneInString(capped[len(got):])
		v.IntentContext = capped[:len(got)+size]
		longer, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if len(longer) <= orchestrator.ValueMax {
			t.Errorf("FAIL %s: cut to %d bytes, but %d bytes still fit (%d encoded)", c.name, len(got), len(got)+size, len(longer))
		}
	}
}

func searchServer(t *testing.T, handler func(context.Context, *mcp.ToolRequest, searchInput) (*p.CallToolResult, any, error)) *mcp.ClientSession {
	t.Helper()
	server, err := mcp.NewServer(&mcp.ServerOptions{Implementation: &p.Implementation{Name: "orchestrated", Version: "1"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := mcp.AddTool(server, &mcp.ToolRegistration{Name: "search", Description: "search"}, handler); err != nil {
		t.Fatal(err)
	}
	if err := server.UseMiddleware(orchestrator.Middleware()); err != nil {
		t.Fatal(err)
	}
	return liveSession(t, server)
}

// runMiddleware runs one tools/call through Middleware over a live session.
func runMiddleware(t *testing.T, build func() *p.CallToolResult) *p.CallToolResult {
	t.Helper()
	session := searchServer(t, func(context.Context, *mcp.ToolRequest, searchInput) (*p.CallToolResult, any, error) {
		return build(), nil, nil
	})
	result, err := session.CallTool(deadline(t), "search", map[string]any{"query": "q"})
	if err != nil {
		t.Fatal(err)
	}
	return result
}

// TestOutcomeSignalFromMetaOnly is row T7's producer half and row K10's
// extension: the signal is version 2 in _meta, SetOutcome keeps every other
// _meta member, and Middleware never replaces a handler's version 2 value.
func TestOutcomeSignalFromMetaOnly(t *testing.T) {
	// Middleware infers version 2 when the handler set nothing.
	hit := runMiddleware(t, func() *p.CallToolResult { return textResult(t, "hit") })
	if v := mustDecodeV2(t, hit); v != (v2Value{V: 2, Outcome: "ok", Inferred: true}) {
		t.Errorf("FAIL inferred value %+v, want {v:2 outcome:ok inferred:true}", v)
	}
	miss := runMiddleware(t, func() *p.CallToolResult { return textResult(t, "no matches found") })
	if v := mustDecodeV2(t, miss); v.Outcome != "empty" || !v.Inferred {
		t.Errorf("FAIL inferred soft failure %+v", v)
	}
	// SetOutcome keeps other members and is kept by Middleware.
	declared := runMiddleware(t, func() *p.CallToolResult {
		r := textResult(t, "two of three")
		r.Meta = p.Present(p.ResultMetaObject{Additional: map[string]jsontext.Value{"example.com/other": jsontext.Value(`[1]`)}})
		if err := orchestrator.SetOutcome(r, orchestrator.Outcome{Kind: orchestrator.OutcomePartial, Reason: orchestrator.ReasonTruncated, Category: "search"}); err != nil {
			t.Fatal(err)
		}
		return r
	})
	if v := mustDecodeV2(t, declared); v != (v2Value{V: 2, Outcome: "partial", Reason: "truncated", Category: "search"}) {
		t.Errorf("FAIL a declared outcome replaced or changed: %+v", v)
	}
	if meta, _ := declared.Meta.Get(); string(meta.Additional["example.com/other"]) != `[1]` {
		t.Errorf("FAIL SetOutcome dropped another _meta member: %v", meta.Additional)
	}
	// A handler calling Inject, then Middleware: the handler's value stays.
	injected := runMiddleware(t, func() *p.CallToolResult {
		r := textResult(t, "no matches found")
		if err := orchestrator.Inject(r, orchestrator.Signal{Success: true, Confidence: 0.5, Category: "mine"}); err != nil {
			t.Fatal(err)
		}
		return r
	})
	if v := mustDecodeV2(t, injected); v.Outcome != "ok" || v.Category != "mine" || v.Confidence == nil {
		t.Errorf("FAIL Middleware replaced the handler's Inject value: %+v", v)
	}
	// SetOutcome refuses what A.10 does not admit.
	for _, bad := range []orchestrator.Outcome{
		{Kind: "fine"},
		{Kind: orchestrator.OutcomeOK, Reason: "because"},
		{Kind: orchestrator.OutcomeOK, Category: "Not Valid"},
	} {
		if err := orchestrator.SetOutcome(textResult(t, "x"), bad); err == nil {
			t.Errorf("FAIL SetOutcome accepted %+v", bad)
		}
	}
	if err := orchestrator.SetOutcome(nil, orchestrator.Outcome{Kind: orchestrator.OutcomeOK}); err == nil {
		t.Error("FAIL SetOutcome accepted a nil result")
	}
}

// TestResultContentNeverRewritten is row T7's producer half: no producer path
// changes a result's content.
func TestResultContentNeverRewritten(t *testing.T) {
	texts := []string{`{"__orchestrator_signal":{"success":false}}`, "no matches found", "plain"}
	check := func(name string, r *p.CallToolResult) {
		t.Helper()
		if got := contentTexts(t, r); !slices.Equal(got, texts) {
			t.Errorf("FAIL %s rewrote content: %q", name, got)
		}
	}
	r := textResult(t, texts...)
	if err := orchestrator.Inject(r, orchestrator.Signal{Success: true}); err != nil {
		t.Fatal(err)
	}
	check("Inject", r)
	r = textResult(t, texts...)
	if err := orchestrator.SetOutcome(r, orchestrator.Outcome{Kind: orchestrator.OutcomeDegraded}); err != nil {
		t.Fatal(err)
	}
	check("SetOutcome", r)
	check("Middleware", runMiddleware(t, func() *p.CallToolResult { return textResult(t, texts...) }))
}

// TestTextSignalOnlyBeforeVersion2 is row T9's producer half: the version 2
// Middleware writes no text form; signal-shaped content passes untouched.
func TestTextSignalOnlyBeforeVersion2(t *testing.T) {
	r := runMiddleware(t, func() *p.CallToolResult { return textResult(t, "hit") })
	got := contentTexts(t, r)
	if len(got) != 1 || got[0] != "hit" {
		t.Errorf("FAIL Middleware added or changed content: %q", got)
	}
	body, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(body), "__orchestrator_signal") {
		t.Errorf("FAIL the version 2 Middleware wrote the text form: %s", body)
	}
	mustDecodeV2(t, r)
}
