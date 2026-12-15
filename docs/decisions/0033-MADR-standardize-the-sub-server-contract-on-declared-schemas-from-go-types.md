---
status: accepted
date: 2026-12-05
decision-makers: repository owner
consulted: "this repository at 7f7d955; mcp-server-duckduckgo at 0c11bc5; go-sdk v1.6.1 and v1.8.0, jsonschema-go v0.4.3 and mcplib v1.6.0 module source; go-mcp-lib at d3e08cc and go-shared (read only)"
informed: "every fleet sub-server behind this gateway; the go-mcp-lib session"
---

# Standardize the gateway–sub-server contract on declared schemas derived from Go types

## Context and Problem Statement

On 2026-12-05 the owner asked for three ways to standardise and improve
adherence and contract stability between this gateway and duckduckgo, covering
schema design, the use of types, and API optimisation. The two GitHub issues
(duckduckgo #1 and #2, this repository's #2) show what an unstated contract
costs:

* Each side invented its own name for "already rendered": `results_md`
  (duckduckgo `internal/models/models.go:35,68`) and `markdown_payload` (here,
  `internal/handler/proxy_handlers.go:682-690`).
* The gateway served a stale input schema for over an hour (0031).
* Two shapes exist for one kind of result (duckduckgo 0015 R9-R10).
* Data is duplicated at every hop (0030's scratch replay: 2-3 copies).

This record lives here because the gateway is the one party that meets every
sub-server's contract, and because the fleet's schema-adherence evidence is
already here
([0014-REPORT-mcp-tool-schema-and-description-adherence.md](../reports/0014-REPORT-mcp-tool-schema-and-description-adherence.md)).
duckduckgo's records cite it by repository and filename. The shared presentation
contract (SC) is one input. It is stated word for word in
[0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md)
and in duckduckgo `docs/decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`.

### Ground truth

| Topic | What the code and modules do today |
| :--- | :--- |
| Schema from types | jsonschema-go v0.4.3 infers from structs, closes objects (`additionalProperties: false`, `jsonschema/infer.go:248`), treats the `jsonschema` tag as description only, and maps a Go type to a fixed schema through `ForOptions.TypeSchemas` (`infer.go:26-42`). That map is how an enum can be carried by a typed constant set |
| Typed tools | go-sdk v1.8.0 `mcp.AddTool[In, Out]` (`mcp/server.go:603-609`) infers input and output schemas (`:374`, `:387-393`), validates input and applies defaults (`:402`), validates output (`:464-467`), and synthesises a text fallback only when `Content` is nil (`:477-485`). With `Out = any` there is no output schema. A nil pointer `Out` becomes a zero struct even on an error result (`:446-452`) |
| Declared output contract | MCP 2025-06-18 (cited at go-sdk `server.go:472`): declaring `outputSchema` obliges conforming `structuredContent` on every success; the JSON text fallback is a SHOULD |
| duckduckgo | typed `In` only; handlers return `Out = any` (`internal/handler/search/tools.go:67`, `media/tools.go:58`), so no output schema; the enum is set by hand (`internal/util/schema.go:27-29`) |
| This gateway | stores only `InputSchema` per tool (`internal/db/badger.go:99`); `hashSchema` excludes `outputSchema` on purpose (`internal/client/sync_helpers.go:21-35`); `align_tools` prints only `InputSchema` (`internal/handler/align_tools_helpers.go:243-256`); no code reads `OutputSchema`. It runs go-sdk v1.6.1 and mcplib v1.4.1 (`go.mod`) |
| go-mcp-lib | v0.1.0 and `fleet/v0.1.0` are tagged. Its accepted 0016 names duckduckgo (pilot), recall and this gateway as first consumers, with typed tools (FA01), a raw proxy tool with exact arguments (FA02), output validation only when declared (FA05), no injected text (FA06), the orchestrator signal in `_meta` (FA17, `fleet/orchestrator/orchestrator.go:27,75-76`), `list_changed` reception (FA23), exact numbers in forwarded `structuredContent` (FA25), and an output schema from a concrete `Out` (FA28). Another session owns it; this record proposes and does not edit |
| go-shared | a repository of Python scripts and tools (`README.md`: "Scripts and tools that the owner's Go repositories share"), with no Go module. A Python conformance checker fits there; a Go contract module does not |

## Decision Drivers

* One source of truth per contract surface. For a server, that is its Go types;
  for the gateway, the schemas the server declares.
* The gateway proxies arbitrary sub-servers, including third-party ones, so it
  cannot import their types.
* Drift is caught by a test in the repository that caused it, before release.
* Fewer bytes and fewer serialisations per call, without losing a feature.
* Build toward go-mcp-lib adoption, not against it.
* No backward-compatibility engineering: no in-payload version fields, no
  aliases, no old-shape readers.

## Considered Options

* 1 — Declared schemas from Go types; the gateway stores, revalidates, serves and trusts them
* 2 — A shared Go contract module of typed argument and result structs, imported by both repositories
* 3 — A written wire contract: JSON Schema files, golden captures and conformance tests in both repositories' CI
* For the home of the shared vocabulary (STD-HOME): a — a package proposed to go-mcp-lib; b — each repository declares the names; c — a new module, or go-shared

## Decision Outcome

Chosen option: "1 — Declared schemas from Go types; the gateway stores,
revalidates, serves and trusts them". It is the only option that works for a
gateway that cannot import its sub-servers' types. It needs no artefact beyond
what the MCP protocol already carries (`inputSchema`, `outputSchema`), and it is
the model go-mcp-lib already adopted (FA01, FA05, FA28). From option 3 it borrows
one practice: each server pins its own `tools/list` entries with a golden test in
its own repository. The owner accepted this record on 2026-12-05 and ruled on
STD, STD-HOME and SC (rows U9–U11).

### What option 1 means for each surface

* **Server (duckduckgo first).** `In` and `Out` are Go structs. Each enum is a
  named string type with constants, mapped to its `enum` through `TypeSchemas`.
  `query` gets `minLength: 1`; `max_results` is `integer`, 1-50, default 5;
  objects are closed. One `Out` type serves all five search tools and declares
  the `outputSchema`. Errors are Go `error` returns, so no zero-valued
  structured content appears. Before and after are concrete in duckduckgo 0015
  ("Shape after this record") and 0016.
* **Gateway (this repository).** At sync it stores each tool's `outputSchema`
  beside its input schema and includes it in the tool hash. It refreshes both on
  reconnect and on `list_changed` (0031). `align_tools` with `full_schema`
  serves both. It applies SC's presentation rule from the stored input schema
  (0030). On a pass-through it checks `structuredContent` against the stored
  output schema and reports a violation in `_diagnostics`.
* **Shared vocabulary.** Only the presentation property name (`format`), its
  values (`json`, `markdown`, `structured`) and SC's rule are fleet-wide. By the
  STD-HOME ruling they are proposed as a go-mcp-lib package (More Information);
  until a repository adopts it, that repository pins the names with its own
  conformance test.
* **Versioning.** No `version` field in payloads (duckduckgo's `"version":
  "2.0"` goes, 0015 R9). Contract identity is the declared schema's hash, which
  the gateway computes and stores, plus the server's `serverInfo.version` for
  humans.

### API optimisation findings

* **One representation per format.** duckduckgo: `json` text plus data,
  `markdown` text plus data, `structured` data only (0015). Gateway: pass-through
  for declaring tools, replace-not-prepend elsewhere, and never larger than the
  input except for a footer (0030 P1, P3, P5).
* **`structuredContent` versus text.** `structuredContent` is the data channel and
  text is the model's view. A rendering never goes inside `structuredContent`
  (SC). `call_proxy` forwards `structuredContent` on a pass-through instead of
  dropping it (today `proxy_service.go:517,536,572` set it to nil).
* **Double serialisation.** duckduckgo marshals the result once for the text
  (`internal/util/schema.go:96`) and the SDK marshals it again (`server.go:455`).
  The second marshal is accepted as microseconds of CPU, because the
  alternative (`Out = json.RawMessage`) gives up the inferred output schema. The
  gateway's render path serialises up to four times: `json.Marshal` at
  `proxy_service.go:435`, `MarshalIndent` at `:525`/`:555`, then unmarshal and
  `MarshalIndent` inside `transformToHybrid` (`proxy_handlers.go:381,440`). The
  pass-through branch does none of this.
* **Size targets.** For duckduckgo's fixed two-result fixture: `markdown` ≤
  `json`, and `structured` ≤ half of `json` + 64 B (0015 R11). For the gateway:
  `post_bytes ≤ raw_bytes` plus the footer (0030 P5, P16).
* **Squeeze budget versus the sub-server's own controls.** A declaring tool has
  its own size controls (duckduckgo: `max_results` ≤ 50, fetched content ≤ 15,000
  characters, `internal/engine/fetch.go:223-226`). The gateway then applies only
  its hard cap and offload (`MaxResponseBytes` 24,000 B, `internal/config/constants.go:12`),
  never the `maxResponseTokens` inline budget (0032 T10).
* **Schema caching and revalidation.** Per-tool hash with the existing skip gate
  (`sync_save_helpers.go:270-292`); refresh on reconnect and `list_changed` (0031);
  `outputSchema` added to the hash (U4 below).
* **`call_proxy` and `outputSchema`.** `call_proxy` is one generic tool, so it
  declares no output schema of its own (a per-target schema cannot sit on one
  tool). It forwards `structuredContent`, and `align_tools` serves the target's
  `outputSchema`.

### State table (gateway rows this record implements)

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| U1 | sync of a tool that declares `outputSchema` | decided — stored on the tool record (`OutputSchema`, beside `InputSchema`) | `TestSyncStoresOutputSchema` | drop it at `buildToolRecord` |
| U2 | sync of a tool without `outputSchema` | decided — no field; nothing validated | `TestSyncWithoutOutputSchema` | — |
| U3 | `align_tools` `full_schema=true` for a tool with an output schema | decided — the response includes it after the input schema | `TestAlignServesOutputSchema` | omit it |
| U4 | only the `outputSchema` changed | decided — the tool hash covers it, so 0031's refresh rewrites the record | `TestHashCoversOutputSchema` | restore the exclusion at `sync_helpers.go:21-35` |
| U5 | pass-through `structuredContent` violates the stored output schema | decided — forwarded unchanged; `_diagnostics.output_schema_violation` names the first failing location; warning logged; not rejected, because the sub-server owns its data and rejecting would hide results | `TestPassThroughOutputViolationReported` | skip the check |
| U6 | pass-through `structuredContent` conforms | decided — no diagnostic | `TestPassThroughOutputConforms` | — |
| U7 | `call_proxy`'s own `tools/list` entry | decided — declares no `outputSchema` | `TestCallProxyDeclaresNoOutputSchema` | add one |
| U8 | integers above 2^53 in forwarded `structuredContent` | out of scope — go-sdk v1.6.1 decodes `structuredContent` as `any`; exactness arrives with go-mcp-lib FA25 in this repository's migration record | — | — |
| U9 | standardisation approach (STD) | decided 2026-12-05, decision-maker: owner — "Go types define each tool's schemas; the gateway stores, refreshes and checks the declared schemas without importing server types (Recommended)" | U1–U7's tests; duckduckgo 0015 `TestOutputSchemaSharedAcrossTools` | import a server's types into this module |
| U10 | home of the shared vocabulary (STD-HOME) | decided 2026-12-05, decision-maker: owner — "Propose a package under go-mcp-lib to its owning session, without editing it (Recommended)". The proposal is under More Information; until adoption, each repository pins the names itself | `TestPresentationDeclarationRule` (here: `format`, string, `enum`); duckduckgo `TestSearchToolSchemaContract` | rename `format` on one side only |
| U11 | presentation rule (SC) | decided 2026-12-05, decision-maker: owner — "A tool that declares a 'format' enum owns its presentation; the gateway passes it through (Recommended)"; implemented by 0030 | 0030 P1, P2, P6, P7 | render a declaring tool |

The duckduckgo rows of this standard are duckduckgo 0015 R7, R9, R10, R12, R13,
R15 and R16, and 0016 V1-V5.

## Consequences

* Good, because each contract surface has one source of truth and one test that
  catches drift in the repository that caused it.
* Good, because the gateway gains a declared output contract for every
  conforming server without importing anyone's types.
* Good, because the per-issue pairs (duckduckgo 0015 and 0016, here 0030 and
  0031) are each a step toward this standard, not a detour.
* Neutral, because cross-repository drift in the shared vocabulary is caught by
  conformance tests on each side until the go-mcp-lib package gives it one home.
* Bad, because storing and checking output schemas adds work at sync and on each
  pass-through; the check runs only for tools that declare one.

## Pros and Cons of the Options

### 1 — Declared schemas from Go types; the gateway trusts them

* Good, because it works for arbitrary sub-servers, and it uses only protocol
  fields the MCP spec defines.
* Good, because it matches go-mcp-lib FA01, FA05 and FA28, so adoption is a
  dependency change, not a redesign.
* Bad, because the gateway's knowledge stays dynamic: a compile-time type check
  across the two repositories is not possible.
* Cost: medium. Most of the work is already in the per-issue pairs; this record
  adds U1-U7.

### 2 — Shared Go contract module

* Good, because two repositories that share types cannot disagree at compile time.
* Bad, because the gateway gains nothing for the other servers it proxies
  unless it imports each one's types, and it cannot import third-party types.
* Bad, because every field change needs a lockstep release of the module and
  both consumers. go-shared is not a Go module, so the home would be
  go-mcp-lib/fleet or a new repository.
* Cost: high (new module, release cadence, migration in both repositories).

### 3 — Written wire contract with conformance tests

* Good, because it is language-neutral and catches drift from either side.
* Bad, because the JSON Schema files duplicate the Go types: two sources of
  truth unless the files are generated, and if generated they are option 1 with
  an extra artefact.
* Bad, because cross-repository golden captures churn on every content change
  and need a shared fixture home.
* Cost: medium-high (schema files, fixture sync, CI in two repositories).

### Vocabulary home a — a package under go-mcp-lib (chosen for STD-HOME)

* Good, because one declaration serves every server and the gateway, in the
  module FA16 already made the home of fleet helpers.
* Bad, because adoption waits on another session's review and release.

### Vocabulary home b — each repository declares the names (considered, not chosen)

* Good, because there is no cross-repository dependency.
* Bad, because two declarations are kept equal only by tests.

### Vocabulary home c — a new module, or go-shared (considered, not chosen)

* Good, because nothing waits on go-mcp-lib.
* Bad, because it is a new artefact to release, and go-shared holds Python
  scripts, not Go code.

## More Information

### Owner rulings, 2026-12-05

Decision-maker: owner. The options not chosen stay under Considered Options and
Pros and Cons.

* **STD** (U9): "Go types define each tool's schemas; the gateway stores,
  refreshes and checks the declared schemas without importing server types
  (Recommended)".
* **STD-HOME** (U10): "Propose a package under go-mcp-lib to its owning session,
  without editing it (Recommended)".
* **SC** (U11): "A tool that declares a 'format' enum owns its presentation; the
  gateway passes it through (Recommended)".

*Note, 2026-12-15
([0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
row R2):* U10 chose "Propose a package under go-mcp-lib to its owning session,
without editing it (Recommended)", in the module go-mcp-lib's FA16 made the home of
the fleet helpers. FA16 is superseded and that module now lives in this
repository, so the proposed `fleet/presentation` package's home becomes
`github.com/maccavelli/mcp-server-magictools/fleet/presentation`. "Propose … to
its owning session" lapses: this repository owns the module, and the package is
built under its own later record. The proposal's contents below, and U9 and U11,
are unchanged (owner direction 2026-12-11, 0043 D7 item 5).

### Proposal to the go-mcp-lib session (for forwarding)

This repository does not edit go-mcp-lib. The text below is the proposal the
STD-HOME ruling asks for.

> **Proposed package:** `fleet/presentation` in the `fleet` module
> (`github.com/maccavelli/go-mcp-lib/fleet`, FA16), importing the core `mcp`
> package and never imported by it.
>
> **Contents:**
>
> - `const PropertyName = "format"`: the input property through which a tool
>   offers its caller a presentation choice.
> - `type Format string`, with the constants `FormatJSON = "json"`,
>   `FormatMarkdown = "markdown"` and `FormatStructured = "structured"`, and
>   `Formats() []Format` in that order.
> - A schema entry for `Format` (`{"type": "string", "enum": ["json",
>   "markdown", "structured"]}`), for use in schema inference, so that a server's
>   `format` enum comes from the type.
> - `func Declares(inputSchema map[string]any) bool`: true when the schema's
>   `properties.format` is a string with an `enum`. This is the gateway's
>   pass-through test (magictools 0030 P1, P6), and servers can assert it in
>   their own tests.
> - Doc comments stating the rule. A tool that declares the property owns its
>   presentation, and the gateway forwards its result unrendered. `json` sends
>   the compact JSON as text plus `structuredContent`; `markdown` sends a
>   rendering as text plus `structuredContent`; `structured` sends no text block,
>   with `content` empty (consistent with FA06). A rendering is never placed
>   inside `structuredContent`, so the package defines no rendered-field name;
>   `results_md` and `markdown_payload` are not part of the vocabulary.
> - Optional, for the session to weigh: a convention that a tool accepting the
>   fleet base input's `session_id` (FA16) echoes it as a top-level `session_id`
>   in `structuredContent` (duckduckgo 0016 V14).
>
> **Why:** the gateway and every sub-server must agree on one property name and
> three values, and today they agree only by copy. One declaration makes drift a
> compile error on the server side, and one predicate on the gateway side. The
> core stays free of fleet policy (FA16), and the vocabulary is small enough not
> to need a release of its own.
>
> **Consumers:** mcp-server-duckduckgo (records 0015 and 0016) and
> mcp-server-magictools (records 0030 and 0033), each adopting it in its
> go-mcp-lib migration record. Until then, each pins the names with its own test.

PLAN:
[0033-PLAN-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-PLAN-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md).
