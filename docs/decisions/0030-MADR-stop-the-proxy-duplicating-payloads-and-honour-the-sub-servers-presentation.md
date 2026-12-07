---
status: accepted
date: 2026-12-07
decision-makers: repository owner
consulted: "this repository at 7f7d955; mcp-server-duckduckgo at 0c11bc5; mcplib v1.6.0 and go-sdk v1.6.1 module source; a scratch-clone replay of PostProcessResponse on 2026-12-05"
informed: "agents that call sub-server tools through call_proxy, align_tools inline execution, or namespaced routing"
---

# Stop the proxy duplicating payloads, honour `bypass_minification`, and let a declaring sub-server own its presentation

## Context and Problem Statement

GitHub issue #2 of this repository reports that the response stage prepends a
rendered copy of every proxied payload instead of replacing it, that
`call_proxy.bypass_minification` is a no-op, that the bypass path duplicates
too, and that the gateway ignores the sub-server's `format` argument. The
report was grounded at `ec3a7f1`/v1.5.0.
`git diff --stat ec3a7f1..HEAD -- internal/handler internal/util internal/config`
touches only `internal/config/filelock_windows.go`, so every cited handler line
is unchanged at `7f7d955`. M6 (stale schemas) is
[0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md](0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md),
and M7 (`squeezeLevel`, now replaced by `maxResponseTokens`) is
[0032-MADR-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md](0032-MADR-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md).

### Findings re-verified at `7f7d955` (2026-12-05)

| Finding | Status | Evidence |
| :--- | :--- | :--- |
| M1 response stage prepends | holds | `internal/handler/proxy_service.go:571` (main path), `:535` (small-response path), `:516` (`markdown_payload` path): `res.Content = append([]mcp.Content{md}, res.Content...)` |
| M2 `bypass_minification` dropped | holds, and reaches further | parsed at `proxy_service.go:843-847`, passed at `proxy_handlers.go:266`, honoured for the ring buffer at `:358-366`, then dropped at `:368`; `PostProcessResponse` re-derives it from the inner arguments only (`proxy_postprocess_helpers.go:16-20`). The same drop hits `align_tools` inline execution (`align_tools_helpers.go:79`) |
| M3 bypass duplicates | holds, and is worse | `proxy_postprocess_helpers.go:103-108` prepends a fenced copy and leaves `StructuredContent` set, so the bypass result carries three copies; `_diagnostics` then reports `squeeze_ratio: 1` (scratch replay below). The schema text "Still protected by 10MB Slicer" (`inventory.go:240`) is false: the bypass cap is `MaxResponseBytes × 8` = 192,000 B (`internal/config/constants.go:12`, `proxy_postprocess_helpers.go:133-139`) |
| M4 no `format` awareness; `markdown_payload` | holds | `transformToHybrid` (`proxy_handlers.go:379-459`) renders any `StructuredContent`; `extractMarkdownPayload` (`:682-690`) reads only `markdown_payload`. `PostProcessResponse` receives the tool record and discards it (`proxy_service.go:428`: `_ = toolRecord`) |
| M5 golden test is blind | holds | every fixture in `internal/handler/minify_golden_test.go:28-41` sets only `StructuredContent`, or only `Content` |
| duckduckgo #1.7 trailing `{}` | origin found here | mcplib v1.6.0 `signal.go:46-53` appends `{"__orchestrator_signal":…}` as its own text block when `MCP_ORCHESTRATOR_OWNED=true`, which this gateway sets (`internal/client/lifecycle.go:56`); `stripOrchestratorSignals` deletes the key and re-marshals the empty map to `{}` (`proxy_postprocess_helpers.go:69-81`) |

Scratch replay (a scratch clone at `7f7d955` and a throwaway `_test.go` calling
the real `PostProcessResponse` and `MinifyResponse`; nothing in the tree
changed). The input was a duckduckgo-shaped two-result result: a JSON text block
and the same data as `StructuredContent`.

```text
json, no signal:              blocks=2 [700 B rendering, 432 B raw JSON]  squeeze_ratio 1.31  minified true
json, with signal block:      blocks=3 [700 B, 432 B, 2 B "{}"]            squeeze_ratio 1.31
inner-args bypass, signal:    blocks=3 [596 B fenced JSON, 432 B, "{}"], structuredContent kept, squeeze_ratio 1
MinifyResponse, M5 fixture:   blocks=2 [694 B rendering, 432 B raw JSON]
```

The last line is the M5 red result: on today's code, a fixture with a JSON
`TextContent` and `StructuredContent` yields two blocks, where one block is
correct.

### Shared presentation contract (identical in both repositories)

This block appears word for word in mcp-server-duckduckgo
`docs/decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`
and mcp-server-magictools
`docs/decisions/0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md`.
A change to one is a change to both. Owner decision **SC**: decided on
2026-12-05 by the owner, who chose "A tool that declares a 'format' enum owns
its presentation; the gateway passes it through (Recommended)", which is
Option A below.

Question: when a sub-server offers its caller a presentation choice, who renders
the response on its way to the agent, and which field, if any, marks a response
as already rendered?

* **Option A (chosen): the declaring tool owns presentation; no rendered
  field.** A tool declares that it renders its own output by declaring an input
  property named `format` whose schema has an `enum`. For such a tool the gateway
  forwards `content` and `structuredContent` as received, whether the call set
  `format` or left the tool to apply its own default. It applies only its byte cap
  and raw-payload offload, never `transformToHybrid` and never a prepended block.
  A tool that declares no such property gets the gateway's rendering, which
  replaces the text block that serialises `structuredContent` instead of
  prepending to it. A rendering travels only in `content` text. No field inside
  `structuredContent` carries one, so the fleet documents no rendered-field name;
  duckduckgo removes `results_md`. The key the contract depends on is the `format`
  property with its `enum`: duckduckgo pins it in a `tools/list` schema test, and
  magictools pins the rule with one fixture tool that declares `format` and one
  that does not. Cost: the gateway reads the stored input schema on each call,
  which `ResolveToolSchema` already does (magictools `internal/db/badger.go:1356-1370`).
  A third-party tool whose `format` means something else is forwarded unrendered;
  nothing is lost. The gateway's `markdown_payload` fast path stays for its
  current producers (brainstorm and go-modernizer, per `proxy_handlers.go:679-681`)
  until a record in those repositories retires it.
* **Option B (considered, not chosen): the gateway owns presentation; one
  standard field, `markdown_payload`.** Sub-servers return data. A server that pre-renders puts the
  rendering in a top-level `markdown_payload` string inside `structuredContent`,
  the key the gateway already reads. duckduckgo renames `results_md` to
  `markdown_payload`, and `format` stops having any effect behind the gateway.
  Cost: the rendering stays in the data channel, which D2 identifies as the
  defect, and `format: json` still comes back as markdown through the gateway
  (M4 unresolved).
* **Option C (considered, not chosen): per-call steering plus one standard
  field (the issue author's M4 (c)+(b)).** The gateway skips re-rendering only when the call carries a value for
  the tool's declared `format`. `markdown_payload` is the standard key for servers
  without `format`, and duckduckgo renames `results_md`. Cost: a call that omits
  `format` is still rendered twice, the contract has two mechanisms, and a
  rendering still sits in `structuredContent` for servers that use the key.

Why A: it makes `format` authoritative from end to end, including
when it is omitted. It needs no vocabulary beyond one property name, keeps
renderings out of the data channel, and meets every acceptance criterion in
duckduckgo #2 and magictools #2.

### Fleet standard this record builds toward

[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
adopts (owner ruling, 2026-12-05) declared schemas derived from Go types as the fleet contract, which
this gateway stores, revalidates, serves and trusts. Option A of the contract
above is that standard's presentation rule. The rows below implement it on the
response path.

## Decision Drivers

* The agent receives each piece of data once. The stage never ships a larger
  payload than the sub-server sent, unless it adds a footer.
* An advertised parameter does what its description says.
* `_diagnostics` measures what goes out on the wire, the same way on every path.
* A sub-server that offers presentation control keeps it behind the gateway (SC).
* Tests see the real input shape that go-sdk sub-servers send.
* No backward-compatibility engineering: inner-argument bypass, prepend and the
  emptied signal block are removed, not kept beside their replacements.

## Considered Options

* Replace instead of prepend, carry the flag explicitly, and pass declaring tools through
* Replace instead of prepend and carry the flag, with no presentation rule
* Keep prepending, and suppress only the exact duplicate block

## Decision Outcome

Chosen option: "Replace instead of prepend, carry the flag explicitly, and pass
declaring tools through". M1–M3 and the trailing `{}` are local defects with one
correct fix each. The presentation rule is the owner's SC ruling of 2026-12-05
(row P22). The owner accepted this record on the same date.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| P1 | tool declares string `format` with an `enum`; the call sets `format` | decided (SC, P22) — `content` and `structuredContent` forwarded as received (minus a signal-only block); no rendering, no footer; `_diagnostics.presentation: "sub-server"`, `squeeze_ratio: 1` | `TestPassThroughWhenToolDeclaresFormat` | ignore the schema and always render |
| P2 | tool declares string `format` with an `enum`; the call omits it | decided (SC, P22) — forwarded as in P1 (the sub-server applied its own default) | `TestPassThroughWhenFormatOmitted` | key on the call's arguments only |
| P3 | tool declares no string `format` enum; the result has `StructuredContent` and one text block that is its JSON serialisation (semantically equal) | decided — the rendering replaces that one block; nothing is prepended | `TestRenderReplacesJSONTextBlock`; golden case `json_text_and_struct` | restore the prepend |
| P4 | as P3, plus non-JSON text, image or resource blocks | decided — those blocks are kept after the rendering | `TestRenderKeepsDistinctBlocks` | replace all content with the rendering |
| P5 | as P3, but the rendering is larger than the JSON text it would replace | decided — the JSON text block stays, no rendering; `squeeze_ratio ≤ 1` | `TestRenderNeverAmplifies` | always render |
| P6 | `format` declared without `enum`, or not a string | decided — not a declaration; P3 applies | `TestFormatWithoutEnumIsRendered` | accept any `format` |
| P7 | no tool record, or no resolvable schema (empty `SchemaHash`) | decided — no declaration known; P3 applies | `TestNoSchemaIsRendered` | treat unknown as declaring |
| P8 | forwarded result over `MaxResponseBytes` (24,000 B) | decided — text centre-truncated as today (`applyResponseByteCap`); `structuredContent` cached raw, then removed, with a footer pointing to `mcp://magictools/raw/<id>` | `TestOversizePassThroughOffloads` | forward the oversize structured content |
| P9 | a text block that is only `{"__orchestrator_signal":…}` | decided — telemetry recorded, block removed; never `{}` | `TestSignalOnlyBlockRemoved` | today's re-marshal |
| P10 | signal key inside a JSON block that has other keys | decided — key deleted, rest kept (unchanged) | existing behaviour, new case in `TestSignalOnlyBlockRemoved` | — |
| P11 | `call_proxy` with `bypass_minification: true` | decided — the resolved flag is a `PostProcessResponse` parameter; the result is exactly what the sub-server sent (no fence, no rendering, `structuredContent` kept); `minified: false` | `TestCallProxyBypassReachesPostProcess` (at `PostProcessResponse` and through `executeProxyPipeline`) | drop the parameter |
| P12 | `align_tools` inline execution with `bypass_minification: true` | decided — same path as P11 | `TestAlignInlineBypassReachesPostProcess` | — |
| P13 | `bypass_minification` inside `arguments` | decided — no longer read by the gateway; it belongs to the downstream tool and is forwarded untouched | `TestInnerArgumentDoesNotBypass` | restore `proxy_postprocess_helpers.go:17-20` |
| P14 | URN in the `squeezeBypass` config list | decided — bypass, as P11 (unchanged) | existing `proxy_pipeline_helpers_test.go:74-82` | — |
| P15 | bypass byte cap | decided — the cap stays `MaxResponseBytes × 8`; the `call_proxy` description states 192,000 bytes, not 10MB | `TestCallProxyBypassDescriptionMatchesCap` | restore the 10MB text |
| P16 | `_diagnostics` on any path | decided — `raw_bytes` and `post_bytes` both count text blocks plus marshalled `structuredContent`; the ratio is post over raw | `TestDiagnosticsMeasureWhatIsSent` | today's measure (bypass reports 1 while sending 2.2×) |
| P17 | `markdown_payload` fast path (`proxy_service.go:508-519`, `proxy_handlers.go:536-547`) | decided — kept for its current producers; replaces instead of prepending (`:516`) | golden case `markdown_payload_with_json_text` | restore the prepend |
| P18 | namespaced path (`list_tools_handler.go:231`) | decided — same rules; bypass comes only from the config list | `TestNamespacedPathSameRules` | — |
| P19 | `IsError` result, or text-only result | decided — unchanged (`proxy_service.go:476-478`) | existing golden cases `error`, `nil_struct` | — |
| P20 | golden fixture with a JSON `TextContent` and `StructuredContent` | decided — added, and red on today's code first (scratch evidence above: two blocks), then regenerated | `TestMinifyResponse_Golden` case `json_text_and_struct` | — |
| P21 | acceptance: duckduckgo two-result `format: json` through `call_proxy` | decided — for a declaring tool, output equals sub-server wire (P1); without the declaration, output ≤ wire + footer (P5) | `TestAcceptanceDuckDuckGoShapedPayload` | — |
| P22 | gateway presentation rule (SC) | decided 2026-12-05, decision-maker: owner — "A tool that declares a 'format' enum owns its presentation; the gateway passes it through (Recommended)" | `TestPassThroughWhenToolDeclaresFormat`, `TestPassThroughWhenFormatOmitted`, `TestFormatWithoutEnumIsRendered`, `TestNoSchemaIsRendered` | render a declaring tool |
| P23 | structured content with no matching JSON text block | decided 2026-12-07, decision-maker: owner — render structured-only content once; preserve distinct existing content; replace exactly one matching block | `TestRenderStructuredOnlyOnce`, `TestRenderPreservesDistinctContent` | prepend a rendering |
| P24 | response cache and a later bypass or presentation-policy change | decided 2026-12-07, decision-maker: owner — cache the raw downstream result and apply the current policy on every call | `TestRawCacheReappliesPolicy` | cache the processed result |
| P25 | ring-buffer target whose tool declares presentation ownership | decided 2026-12-07, decision-maker: owner — presentation ownership wins; skip presentation-changing interception and retain cap/offload behavior | `TestPresentationWinsRingBuffer` | return the ring-buffer result before postprocessing |

### Confirmation

Each test is written first on a scratch clone, run against `7f7d955` and
recorded red; P20's red result is already shown above. Plants are run on a
scratch copy. `docs/guides/mcp-tools.md` gains the contract text (SC), the
bypass semantics and the real cap.

## Consequences

* Good, because every path ships each piece of data once, and the
  already-minimal case is never amplified.
* Good, because `bypass_minification` works where it is advertised, and
  `_diagnostics` tells the truth.
* Good, because under the SC ruling `format` is honoured end to end for any declaring
  sub-server, without the gateway knowing that server's vocabulary.
* Bad, because a caller that put `bypass_minification` inside `arguments` loses
  the bypass; by the standing principle, nothing depends on it.
* Bad, because `PostProcessResponse` changes signature; both call sites are in
  this package.

## Pros and Cons of the Options

### Replace, carry the flag, and pass declaring tools through

* Good, because it closes M1–M4 and the `{}` together.
* Bad, because it reads the tool schema on each response; the record is already
  resolved at that point.

### Replace and carry the flag, with no presentation rule

* Good, because it is smaller.
* Bad, because `format: json` still comes back as markdown (M4), and a declaring
  tool is rendered a second time.

### Keep prepending and suppress only the exact duplicate

* Good, because it is the smallest diff.
* Bad, because it keeps the prepend shape that hid the defect and leaves M2, M3 and M4 open.

## More Information

### Owner ruling, 2026-12-05

Decision-maker: owner. **SC** (P22): "A tool that declares a 'format' enum owns
its presentation; the gateway passes it through (Recommended)". Options B and C
stay in the shared contract block as considered and not chosen.

Issue: GitHub issue #2 of this repository. Sub-server half: mcp-server-duckduckgo
`docs/decisions/0015-MADR-make-format-authoritative-with-one-shared-result-shape.md`.

### Owner rulings, 2026-12-07

Decision-maker: owner. These rows resolve cases found during readiness review:

* **P23:** render structured-only content once, preserve distinct existing content, and replace exactly one matching block.
* **P24:** cache the raw downstream result and apply the current policy on every call.
* **P25:** presentation ownership wins over presentation-changing ring-buffer interception; documented cap and offload behavior remains.
