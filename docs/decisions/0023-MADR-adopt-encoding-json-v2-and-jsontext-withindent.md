---
status: accepted
date: 2026-11-29
decision-makers: MagicTools owner
---
# Replace goccy/go-json with encoding/json/v2, and render indented JSON through jsontext.WithIndent

## Context and Problem Statement

MagicTools requires `github.com/goccy/go-json v0.10.6` (`go.mod:14`).
The owner asks to replace it with the standard library's JSON v2 and to
use `jsontext.WithIndent` for indented output.

### Facts — toolchain (probed on go1.27.4, 2026-11-29)

* `encoding/json/v2` and `encoding/json/jsontext` are **stable API in
  Go 1.27**: 45 and 113 entries in `$(go env GOROOT)/api/go1.27.txt`.
  The `goexperiment.jsonv2` build tags remain in source but the
  experiment is baseline-on (`src/internal/buildcfg/exp.go:87`,
  `JSONv2: true`). A probe program importing `encoding/json/v2`
  compiled and ran with no GOEXPERIMENT set.
* The module's floor is already `go 1.27.4` (record 0019); no toolchain
  change is needed.
* v1 `encoding/json` is implemented on top of v2 with legacy options
  (`go doc encoding/json`, "Migrating to v2"). The 60 non-test files
  using v1 keep working unchanged.

### Facts — usage (read at HEAD `f82ea37`)

* **goccy/go-json is imported by exactly one file**:
  `cmd/mcp-server-magictools/proxy.go:22` — 6 Marshal/Unmarshal calls
  (the InboundMapping fallback and OutboundFilter), one
  `json.NewDecoder(os.Stdin)` (`:410`), one `json.RawMessage` (`:435`).
  `go mod why` shows no other module requires it; no sibling fleet
  library imports it.
* **`json.MarshalIndent` appears at 12 production call sites** in 9
  files, all with prefix `""` and indent `"  "` (grep at HEAD
  `f82ea37`, 2026-11-29; an earlier draft of this record said 14/10 —
  that count included two `slog.Warn` message strings, corrected
  here): `cmd/.../io_helpers.go:151`, `main.go:986`,
  `internal/handler/proxy_handlers.go:440`, `proxy_service.go:525,555`,
  `io_helpers.go:29`, `proxy_postprocess_helpers.go:104`,
  `diagnostic_handlers.go:35,159,396`,
  `internal/vector/init_helpers.go:73`, `store.go:352`. v2 has **no
  MarshalIndent**; the equivalent is
  `jsonv2.Marshal(v, jsontext.WithIndent("  "))` plus semantics options.

### Facts — behavior differences (probed, not assumed)

| Input / behavior | v1 / goccy | v2 default | Probe result |
| --- | --- | --- | --- |
| Duplicate object names | last wins | error | `duplicate object member name "x"` |
| Invalid UTF-8 in strings | U+FFFD replacement | error | `invalid UTF-8 within "/s"` |
| Struct field case-insensitive match | yes | no | `{"A":5}` left the field zero |
| `map[string]any` numbers | float64 | float64 | `42 → 42` round-trip identical |
| Large ints in `any` | float64 precision loss | same | `9007199254740993 → ...992` both |
| Indented map output | sorted keys | **unsorted** | `Deterministic(true)` restores byte-identical output |
| Nil map / nil slice | `null` | `{}` / `[]` | `FormatNilMapAsNull(true)` / `FormatNilSliceAsNull(true)` restore `null` |
| Empty map / slice indent | `{}` / `[]` | same | byte-identical with the options above |
| `<`, `>`, `&` in strings | escaped `\u003c` etc. | **literal** | the four-option form above is NOT byte-identical for HTML-sensitive content; `DefaultOptionsV1()` is |

### Facts — the v1 compatibility option set (probed 2026-11-29)

* `json.DefaultOptionsV1()` (v1 package, stable in `api/go1.27.txt:74`)
  is the full v1 semantics as a composable option set. Its source
  (`$GOROOT/src/encoding/json/v2_options.go:200-233`) enumerates 23
  options, including `Deterministic`, `FormatNilMapAsNull`,
  `FormatNilSliceAsNull`, `EscapeForHTML`, `EscapeForJS`,
  `CallMethodsWithLegacySemantics`, and the two `Allow*` tolerances.
* Probed: `jsonv2.Marshal(v, json.DefaultOptionsV1(),
  jsontext.WithIndent("  "))` is **byte-identical** to v1
  `MarshalIndent` for sorted maps, nil/empty collections, and
  HTML-sensitive strings. The four-option form
  (`WithIndent + Deterministic + FormatNil*`) fails the HTML case:
  v1 escapes `<`, `>`, `&`; bare v2 emits them literally.
* Options compose with per-setting overrides (last wins): probed
  `DefaultOptionsV1()` + `AllowDuplicateNames(false)` rejects
  duplicates while keeping every other v1 behavior.
* Custom `MarshalJSON` methods exist in the tree
  (`internal/backplane/types.go:34,104`); v1 and v2 differ on when
  they are called (addressability, map keys). `DefaultOptionsV1()`
  carries `CallMethodsWithLegacySemantics`, so the helper keeps v1
  method-call behavior for any value that reaches it.

The proxy relays other processes' JSON-RPC by parsing and
re-marshaling, so v1's "tolerance" is actually silent mutation:
duplicate names resolve last-wins (the first member is dropped), and
invalid UTF-8 is replaced with U+FFFD. The surgical fast path
(`proxy.go:176-216`) rewrites the **first** `"id"` occurrence while the
full-parse fallback (`:221-228`) rewrites the **last** — on a
duplicate-id frame the two paths disagree. The owner ruled
(2026-11-29): **the wire moves to v2** — strict defaults, ambiguity
rejected through the existing error/restart machinery rather than
silently mutated.

## Decision Drivers

* One fewer dependency; the standard library owns JSON.
* Indented output goes through `jsontext.WithIndent` (owner direction,
  2026-11-29).
* The wire moves to v2 strict defaults (owner ruling, 2026-11-29):
  ambiguous frames fail loudly through the existing error path, never
  silently mutated.
* Indented artifacts (state files, diagnostic reports, sentinels) must
  stay byte-stable: sorted keys, `null` for nil maps/slices.

## Considered Options

* Swap proxy.go to jsonv2 with v2 strict defaults, convert the 12 MarshalIndent sites through json.DefaultOptionsV1() + jsontext.WithIndent
* Swap proxy.go to jsonv2 with v2 strict defaults, convert the 12 sites with a hand-picked four-option set (WithIndent + Deterministic + FormatNil*)
* Swap proxy.go to jsonv2 with explicit v1-tolerance options, convert the 12 MarshalIndent sites
* Keep goccy and stay on v1 everywhere

## Decision Outcome

Chosen option: "Swap proxy.go to jsonv2 with v2 strict defaults,
convert the 12 MarshalIndent sites through json.DefaultOptionsV1() +
jsontext.WithIndent", because the owner ruled the wire moves to v2,
and v1's tolerance was silent mutation with a fast-path/fallback
inconsistency on duplicate ids — strict rejection through the built
error/restart path is the correct transport behavior. For indented
output the owner asked to optimize for v2 while staying v1
backwards compatible (2026-11-29); `DefaultOptionsV1()` is the
standard library's own statement of v1 semantics, probed
byte-identical where a hand-picked option set was not (HTML escaping).

The decision, in parts:

1. **proxy.go → `encoding/json/v2` + `encoding/json/jsontext`, strict
   defaults.** Unmarshal/marshal of `map[string]any` payloads passes
   no tolerance options: duplicate names and invalid UTF-8 are
   errors, routed through the existing OutboundFilter error path
   (telemetry counter, truncated-raw log, `p.cancel()` → clean proxy
   restart). The stdin reader becomes a `jsontext.Decoder` reading
   `jsontext.Value` (the RawMessage equivalent); CRLF tolerance is
   unchanged (CR is legal JSON whitespace — syntax, not semantics).
   The surgical fast path in InboundMapping is untouched; on a
   duplicate-id frame the fallback now errors instead of disagreeing
   with the fast path about which id to rewrite.
2. **The 12 `json.MarshalIndent` sites →
   `jsonv2.Marshal(v, json.DefaultOptionsV1(),
   jsontext.WithIndent("  "))`**, wrapped in one shared
   `internal/util` helper so the option set is stated once.
   `DefaultOptionsV1()` carries deterministic ordering, nil-as-null,
   HTML/JS escaping, and legacy method-call semantics — probed
   byte-identical to v1 for sorted maps, empty collections, nil
   maps/slices, and HTML-sensitive strings. A hand-picked
   four-option set was considered and rejected: it misses
   `EscapeForHTML`/`EscapeForJS` and changes bytes for `<`, `>`, `&`.
3. **goccy/go-json leaves `go.mod`** in the same commit as the last
   import's removal; `go mod tidy` proves nothing else needs it.
4. **Everything else stays on v1 `encoding/json`** — it is v2
   underneath with legacy semantics, and converting 214 call sites
   buys nothing this record can verify.
5. **JSON Schema stays at 2020-12 with jsonschema/v5.** The validator
   already implements 2020-12 (record 0015); v6 is a breaking API
   change with no new draft capability. Out of scope.

### State table

| Input / state | Treatment |
| --- | --- |
| Proxy inbound frame with duplicate names | decided — rejected by the fallback parse; error routed through the existing failure path; `TestProxyJSONv2_DuplicateNamesRejected` |
| Proxy frame with invalid UTF-8 | decided — rejected; same error path; `TestProxyJSONv2_InvalidUTF8Rejected` |
| Duplicate-id frame: fast path vs fallback | decided — fast path unchanged (first occurrence); fallback errors instead of rewriting the last; no silent disagreement; `TestProxyJSONv2_DuplicateIDNoSilentRewrite` |
| Proxy numeric/string/null IDs, CRLF framing | decided — unchanged; existing proxy tests stay green, plus `TestProxyJSONv2_IDRoundTrip` |
| InboundMapping fast path | decided — untouched; existing tests pin it |
| Indented map output | decided — DefaultOptionsV1() carries Deterministic; byte-identical to v1; `TestMarshalIndentV2_ByteIdentical` |
| Nil map / nil slice in indented output | decided — DefaultOptionsV1() carries FormatNil*AsNull → `null`; same test |
| Empty map / slice | decided — `{}` / `[]`, byte-identical; same test |
| HTML-sensitive strings (`<`, `>`, `&`) | decided — DefaultOptionsV1() carries EscapeForHTML/EscapeForJS; byte-identical; same test with an HTML fixture |
| Custom MarshalJSON values reaching the helper | decided — DefaultOptionsV1() carries CallMethodsWithLegacySemantics; fixture covers a marshaler type |
| Marshal error paths (12 sites) | decided — each site keeps its existing error handling; helper returns ([]byte, error) |
| Struct-typed v1 callers (60 files) | out of scope — v1 is v2 with legacy options; no change |
| jsonschema v5 → v6 | out of scope — no new draft; breaking API for nothing |
| GOEXPERIMENT dependency | decided — none: jsonv2 is baseline-on in 1.27.4 and stable API; CI's go-version-file pins the floor |

## Consequences

* Good, because goccy leaves the graph and JSON comes from the
  toolchain that already implements it.
* Good, because indented output is byte-stable and the option set is
  the standard library's own v1 definition, stated once — not a
  hand-picked subset that can silently miss a behavior (HTML escaping
  was missed by the first draft of this record).
* Good, because the proxy's tolerance is explicit in code instead of
  implicit in a third-party library's defaults.
* Good, because ambiguous frames fail loudly through built, tested
  machinery instead of being silently mutated.
* Good, because the fast-path/fallback duplicate-id disagreement
  cannot produce a wrong rewrite: the fallback refuses the frame.
* Bad, because a peer that persistently emits malformed frames will
  restart-loop the proxy instead of receiving corrupted forwarding;
  no fleet peer does this, and the corruption was worse.
* Bad, because v2's stable API is new (Go 1.27); any toolchain below
  the floor cannot build this module — already true since record 0019.

## Confirmation

* `grep -rn goccy cmd internal go.mod` returns nothing.
* The named tests pass, including byte-identical indent comparisons
  against v1 output captured before the swap.
* Full suite, race on touched packages, vet, lint, record checks green
  on all three CI platforms.

## Pros and Cons of the Options

### Tolerant v2 in the proxy (v1 wire behavior preserved)

* Good, because frames goccy accepted keep flowing.
* Bad, because "accepted" meant silently mutated: last-wins
  duplicates, U+FFFD corruption, and a fast-path/fallback
  disagreement on which id gets rewritten. Preserving that is
  preserving a bug.

### Strict v2 in the proxy, DefaultOptionsV1 indent everywhere

* Good, because ambiguity becomes an observable error through the
  existing restart machinery, and healthy traffic never hits it.
* Good, because no tolerance options exist on the wire to be
  misconfigured later.
* Good, because the indent helper inherits every v1 behavior from
  the standard library's own option set, including ones a
  hand-picked list would miss.

### Hand-picked four-option indent set

* Good, because it names only the behaviors it wants.
* Bad, because it was probed NOT byte-identical: v1 escapes `<`,
  `>`, `&` (EscapeForHTML/EscapeForJS) and the four-option set does
  not. Rejected on evidence.

### Keep goccy

* Good, because nothing changes.
* Bad, because a third-party JSON library stays in the graph while
  the standard library ships the same capability, and the owner asked
  for the swap.

## More Information

* Probe evidence: duplicate-name error, invalid-UTF-8 error,
  case-sensitivity, nil-map `{}` vs `null`, Deterministic byte-equality,
  DefaultOptionsV1 byte-equality incl. HTML escaping, option override
  composition — all run on go1.27.4 darwin/arm64, 2026-11-29.
* Amendment (2026-11-29, owner direction "optimize for jsonv2, stay
  v1 backwards compatible"): the indent helper moved from the
  four-option set to `json.DefaultOptionsV1()` + `jsontext.WithIndent`
  after the HTML-escaping probe; the site count was corrected from
  14/10 to 12/9 (two grep hits were log strings, not calls).
* Implementation:
  [0023-PLAN-adopt-encoding-json-v2-and-jsontext-withindent.md](0023-PLAN-adopt-encoding-json-v2-and-jsontext-withindent.md).
