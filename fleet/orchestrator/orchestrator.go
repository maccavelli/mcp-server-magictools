// Package orchestrator detects orchestrator-owned processes and attaches the
// orchestrator signal to tool results.
//
// mcplib appended the signal to a result's content as an extra text block,
// where every client and model saw it as tool output. Under 0016 FA17 the
// signal travels only in the result's _meta, under the prefixed key MetaKey,
// so the orchestrator reads it from metadata and the content stays the tool's
// own. Since 0046-MADR Appendix A.10 the value is version 2,
// {v: 2, outcome, reason?, category?, inferred?, confidence?, intent_context?}:
// a tool declares its outcome with SetOutcome, Inject maps a Signal to it, and
// Middleware infers one from Classify only when the handler set none.
package orchestrator

import (
	"context"
	"encoding/json/jsontext"
	json "encoding/json/v2"
	"errors"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/maccavelli/go-mcp-lib/mcp"
	p "github.com/maccavelli/go-mcp-lib/protocol"
)

// EnvOwned is set to "true" by the orchestrator on every server it spawns.
const EnvOwned = "MCP_ORCHESTRATOR_OWNED"

// MetaKey is the result _meta key that carries the Signal (FA17).
const MetaKey = "io.github.maccavelli/orchestratorSignal"

// Owned reports whether the orchestrator spawned this process: EnvOwned is
// exactly "true". The variable is read on every call; nothing is cached.
func Owned() bool {
	return os.Getenv(EnvOwned) == "true"
}

// Signal is Inject's input: the telemetry a handler correlates with its tool
// call. Its members are mcplib's OrchestratorSignal's; since 0046-MADR row K10
// Inject writes them as the version 2 value (A.10), never as this struct, so
// the json tags no longer describe the wire.
type Signal struct {
	Success       bool    `json:"success"`
	Confidence    float64 `json:"confidence"`
	IntentContext string  `json:"intent_context"`
	Category      string  `json:"category"`
}

// Kind is the version 2 signal's outcome (0046-MADR Appendix A.10).
type Kind string

// The outcomes A.10 admits. isError stays the only failure bit; a Kind says
// how much of what was asked the tool did.
const (
	OutcomeOK       Kind = "ok"       // the tool did what was asked
	OutcomeEmpty    Kind = "empty"    // it ran and found nothing
	OutcomePartial  Kind = "partial"  // some of what was asked
	OutcomeDegraded Kind = "degraded" // a fallback path was used
)

// Reason is the version 2 signal's optional reason (A.10).
type Reason string

// The reasons A.10 admits.
const (
	ReasonNoMatch          Reason = "no_match"
	ReasonFiltered         Reason = "filtered"
	ReasonTruncated        Reason = "truncated"
	ReasonRateLimited      Reason = "rate_limited"
	ReasonFallbackProvider Reason = "fallback_provider"
	ReasonCacheOnly        Reason = "cache_only"
	ReasonTimeoutPartial   Reason = "timeout_partial"
	ReasonOther            Reason = "other"
)

// Outcome is what a tool declares with SetOutcome: a Kind, and optionally a
// Reason and a Category (A.10: at most 64 bytes, ^[a-z][a-z0-9_.-]{0,63}$).
type Outcome struct {
	Kind     Kind
	Reason   Reason
	Category string
}

// IntentContextMax is the most bytes of Signal.IntentContext that Inject
// carries (row K10's cap, cut on a UTF-8 rune boundary).
const IntentContextMax = 256

// ValueMax is the most bytes of the encoded version 2 value (A.10: the whole
// encoded value is at most 1 KiB). Inject cuts intent_context further, on a
// rune boundary, until the value fits (row K10, ruling of 2026-12-27).
const ValueMax = 1024

// value is A.10's version 2 value. confidence and intent_context are written
// only by Inject (row K10); intent_context is never logged.
type value struct {
	V             int      `json:"v"`
	Outcome       Kind     `json:"outcome"`
	Reason        Reason   `json:"reason,omitzero"`
	Category      string   `json:"category,omitzero"`
	Inferred      bool     `json:"inferred,omitzero"`
	Confidence    *float64 `json:"confidence,omitzero"`
	IntentContext string   `json:"intent_context,omitzero"`
}

var (
	categoryPattern = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,63}$`)
	validKinds      = [...]Kind{OutcomeOK, OutcomeEmpty, OutcomePartial, OutcomeDegraded}
	validReasons    = [...]Reason{ReasonNoMatch, ReasonFiltered, ReasonTruncated, ReasonRateLimited, ReasonFallbackProvider, ReasonCacheOnly, ReasonTimeoutPartial, ReasonOther}
)

// failurePhrases are the text markers mcplib's ClassifySuccess treated as a
// soft failure.
var failurePhrases = [...]string{"no matches found", "target not identified", "could not find"}

// Classify estimates whether a tool result succeeded. An isError result is a
// certain failure (false, 1). Text content containing one of mcplib's failure
// phrases is a probable failure (false, 0.5). Anything else is a success
// (true, 1). A nil result is (false, 0).
func Classify(result *p.CallToolResult) (success bool, confidence float64) {
	if result == nil {
		return false, 0
	}
	if failed, _ := result.IsError.Get(); failed {
		return false, 1
	}
	for _, block := range result.Content {
		text, err := block.AsTextContent()
		if err != nil {
			continue
		}
		lower := strings.ToLower(text.Text)
		for _, phrase := range failurePhrases {
			if strings.Contains(lower, phrase) {
				return false, 0.5
			}
		}
	}
	return true, 1
}

// isError reports the result's MCP failure bit.
func isError(result *p.CallToolResult) bool {
	failed, _ := result.IsError.Get()
	return failed
}

// kindOf maps a success estimate to an outcome, isError governing (A.10: a
// non-ok outcome on an isError result is ignored, so an isError result is ok).
func kindOf(result *p.CallToolResult, success bool) Kind {
	if success || isError(result) {
		return OutcomeOK
	}
	return OutcomeEmpty
}

// capIntent removes invalid UTF-8 bytes, then cuts s to at most
// IntentContextMax bytes at the last rune boundary (row K10).
func capIntent(s string) string {
	s = strings.ToValidUTF8(s, "")
	if len(s) <= IntentContextMax {
		return s
	}
	cut := IntentContextMax
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut]
}

// fitValue cuts v.IntentContext, rune-safe, to the longest prefix whose
// encoded value is at most ValueMax bytes (row K10, 2026-12-27: the cap bounds
// the encoded size, since escaping can grow 256 raw bytes past A.10's 1 KiB).
// The value without intent_context always fits: its other members are bounded
// far below ValueMax.
func fitValue(v value) (value, error) {
	body, err := json.Marshal(v)
	if err != nil || len(body) <= ValueMax {
		return v, err
	}
	s := v.IntentContext
	bounds := make([]int, 0, len(s)+1)
	for i := range s {
		bounds = append(bounds, i)
	}
	bounds = append(bounds, len(s))
	// bounds[lo] fits (the empty prefix); bounds[hi] does not.
	lo, hi := 0, len(bounds)-1
	for hi-lo > 1 {
		mid := (lo + hi) / 2
		v.IntentContext = s[:bounds[mid]]
		body, err := json.Marshal(v)
		if err != nil {
			return v, err
		}
		if len(body) <= ValueMax {
			lo = mid
		} else {
			hi = mid
		}
	}
	v.IntentContext = s[:bounds[lo]]
	return v, nil
}

// put stores v in result's _meta under MetaKey, replacing an earlier signal
// and keeping every other _meta member. Content is never changed.
func put(result *p.CallToolResult, v value) error {
	v.V = 2
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	meta, _ := result.Meta.Get()
	additional := maps.Clone(meta.Additional)
	if additional == nil {
		additional = map[string]jsontext.Value{}
	}
	additional[MetaKey] = jsontext.Value(body)
	meta.Additional = additional
	result.Meta = p.Present(meta)
	return nil
}

// Inject stores signal in result's _meta under MetaKey as the version 2 value
// (0046-MADR row K10, Appendix A.10), replacing an earlier signal and keeping
// every other _meta member. Content is never changed.
//
// Success maps to the outcome ok, its absence to empty, except that an
// isError result is ok (isError governs). Category is carried when it matches
// A.10's pattern and omitted otherwise. Confidence is carried when finite and
// within [0, 1]; IntentContext is carried cut to IntentContextMax bytes on a
// rune boundary, then cut further on a rune boundary until the encoded value
// is at most ValueMax bytes (escaped control bytes and quotes grow it), and
// omitted when that leaves nothing. inferred is true.
// IntentContext is never logged: Inject logs nothing, and CSSA's redaction
// drops any record attribute so keyed.
func Inject(result *p.CallToolResult, signal Signal) error {
	if result == nil {
		return errors.New("orchestrator: result is required")
	}
	v := value{Outcome: kindOf(result, signal.Success), Inferred: true, IntentContext: capIntent(signal.IntentContext)}
	if categoryPattern.MatchString(signal.Category) {
		v.Category = signal.Category
	}
	if c := signal.Confidence; !math.IsNaN(c) && !math.IsInf(c, 0) && c >= 0 && c <= 1 {
		v.Confidence = &c
	}
	v.V = 2
	v, err := fitValue(v)
	if err != nil {
		return err
	}
	return put(result, v)
}

// SetOutcome declares the tool's outcome: it stores the version 2 value
// {v: 2, outcome, reason?, category?} in result's _meta under MetaKey,
// replacing an earlier signal and keeping every other _meta member. Content
// is never changed. A Kind or Reason A.10 does not admit, or a Category
// outside its pattern, is an error and writes nothing.
func SetOutcome(result *p.CallToolResult, o Outcome) error {
	if result == nil {
		return errors.New("orchestrator: result is required")
	}
	if !slices.Contains(validKinds[:], o.Kind) {
		return fmt.Errorf("orchestrator: outcome %q is not one of ok, empty, partial, degraded", o.Kind)
	}
	if o.Reason != "" && !slices.Contains(validReasons[:], o.Reason) {
		return fmt.Errorf("orchestrator: reason %q is not one A.10 admits", o.Reason)
	}
	if o.Category != "" && !categoryPattern.MatchString(o.Category) {
		return fmt.Errorf("orchestrator: category %q does not match %s", o.Category, categoryPattern)
	}
	return put(result, value{Outcome: o.Kind, Reason: o.Reason, Category: o.Category})
}

// hasVersion2 reports whether result already carries a version 2 signal.
func hasVersion2(result *p.CallToolResult) bool {
	meta, ok := result.Meta.Get()
	if !ok {
		return false
	}
	raw, ok := meta.Additional[MetaKey]
	if !ok {
		return false
	}
	var probe struct {
		V int `json:"v"`
	}
	return json.Unmarshal(raw, &probe) == nil && probe.V == 2
}

// Middleware attaches the version 2 signal {v: 2, outcome, inferred: true}
// (A.10), from Classify, to every tools/call result whose handler set no
// version 2 value itself, through SetOutcome or Inject. It writes no text
// form, and never changes content (rows T7, T9). Results that ask for input,
// and every other method, pass through unchanged. Install it only on an
// orchestrator-owned process:
//
//	if orchestrator.Owned() {
//		err = server.UseMiddleware(orchestrator.Middleware())
//	}
func Middleware() mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, request mcp.Request) (any, error) {
			result, err := next(ctx, method, request)
			if err != nil || method != "tools/call" {
				return result, err
			}
			toolResult, ok := result.(*p.CallToolResult)
			if !ok || toolResult == nil || hasVersion2(toolResult) {
				return result, err
			}
			success, _ := Classify(toolResult)
			if err := put(toolResult, value{Outcome: kindOf(toolResult, success), Inferred: true}); err != nil {
				return nil, err
			}
			return toolResult, nil
		}
	}
}
