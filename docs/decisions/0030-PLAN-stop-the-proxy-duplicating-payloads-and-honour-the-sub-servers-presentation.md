---
status: in-progress
date: 2026-12-07
associated-madr: "0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md"
---

# Implement the replace-not-prepend response stage, the explicit bypass flag, and the presentation rule

Associated MADR: [0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md)

## Goal

Every response path sends each piece of data once. `bypass_minification` on
`call_proxy` and `align_tools` reaches the stage. A tool that declares `format`
with an `enum` is forwarded as sent (the SC ruling). The signal-only block disappears,
and `_diagnostics` measures what is sent. Rows P1–P25 each have a test. New assertions are seen failing first; preserved behavior is recorded as baseline-green and then fails on its plant.

## Scope

In: `internal/handler/proxy_service.go` (`PostProcessResponse`,
`MinifyResponse`), `internal/handler/proxy_postprocess_helpers.go`,
`internal/handler/proxy_handlers.go` (call site, `executeProxyPipeline`),
`internal/handler/list_tools_handler.go` (call site),
`internal/handler/inventory.go` (`call_proxy` description),
`internal/handler/minify_golden_test.go` and
`internal/handler/testdata/minify_golden.txt`, new handler tests,
`docs/guides/mcp-tools.md`, `docs/architecture.md`, `docs/README.md`.

Out: schema refresh (0031), the `maxResponseTokens` setting (0032), output-schema storage and
validation (0033), and the go-mcp-lib migration (its own record). The response-cache and ring-buffer changes required by P24 and P25 are in scope.

## Grounding Reference

Re-ground at HEAD before Phase 1:

* `internal/handler/proxy_service.go:406-466` (`PostProcessResponse`;
  `_ = toolRecord` at `:428`; bypass resolved at `:430`), `:475-575`
  (`MinifyResponse`; prepends at `:516`, `:535`, `:571`).
* `internal/handler/proxy_postprocess_helpers.go:16-42`
  (`resolveBypassMinification`), `:44-85` (`stripOrchestratorSignals`),
  `:87-131` (`applyMinificationStage`, bypass fence at `:103-108`),
  `:133-149` (byte cap), `:151-165` (`_diagnostics`).
* `internal/handler/proxy_handlers.go:233-266` (`CallProxy`), `:269-377`
  (`executeProxyPipeline`; `:358`, `:368`), `:379-459` (`transformToHybrid`),
  `:519-560` (tier 1), `:682-690` (`extractMarkdownPayload`).
* `internal/handler/align_tools_helpers.go:79`;
  `internal/handler/list_tools_handler.go:200-231`.
* `internal/handler/inventory.go:238-241`; `internal/config/constants.go:12-14`.
* `internal/db/badger.go:1356-1383` (`ResolveToolSchema`, hydrate).
* mcplib v1.6.0 `signal.go:46-53`.

## Prerequisites

* The MADR is `accepted` (2026-12-05). The owner ruled SC: a tool that declares
  a `format` enum owns its presentation, and the gateway passes it through (P22).
  Phase 2 implements that rule.
* The owner approves this PLAN. It stays `proposed` until then.
* Tests in this module may run beside the live service (record 0010). A built
  binary of this module is never run on that machine.

## Phase 1 — golden red, replace, signal block (M1, M5, `{}`)

1. Re-ground. On a scratch clone, add the golden cases `json_text_and_struct`
   and `markdown_payload_with_json_text`, and the tests for P3, P4, P5, P9, P10,
   P16, P17, P19, P20 and P23. Run them against HEAD and record the red output. P20's
   expected red: two blocks, as in the MADR's scratch replay.
2. Replace: the rendering takes the place of the text block whose JSON equals
   `StructuredContent` (semantic comparison, after the signal strip). Other
   blocks are kept (P4). If the rendering is longer than the block it replaces,
   keep the block (P5). Apply this in all three `MinifyResponse` branches.
3. `stripOrchestratorSignals`: drop a block whose payload is empty after the
   signal is removed.
4. `_diagnostics`: one measuring function for raw and post (text plus marshalled
   `structuredContent`).
5. Regenerate the golden with `UPDATE_GOLDEN=1` only after the red run is
   recorded, and review the diff line by line in the execution record.
6. Exit criterion: Phase 1 rows green, every plant caught on a scratch copy.

## Phase 2 — explicit bypass, presentation rule, raw cache and precedence (M2, M3, M4)

1. Red tests for P1, P2, P6, P7, P8, P11, P12, P13, P14, P15, P18, P21, P24 and P25 on a
   scratch clone; record them.
2. `PostProcessResponse(ctx, res, server, tool, urn, toolRecord, args, bypass
   bool)`: `executeProxyPipeline` passes its resolved flag. The namespaced path
   passes the config-list result. `resolveBypassMinification` stops reading
   `args`.
3. Bypass returns the sub-server result unchanged apart from the signal strip
   and the byte cap. Delete the fence.
4. Presentation rule: if `toolRecord`'s resolved input schema has a string
   `format` property with an `enum`, take the pass-through branch (no
   rendering, no footer), with P8's offload when over the cap.
5. `inventory.go`: the `call_proxy.bypass_minification` description states the
   real cap.
6. Cache the raw downstream result and apply the current presentation and bypass policy on every cache hit (P24).
7. Skip presentation-changing ring-buffer interception for a declaring tool, while retaining cap and offload behavior (P25).
8. Exit criterion: Phase 2 rows green, plants caught.

## Phase 3 — docs, suite, gates

1. `docs/guides/mcp-tools.md`: the presentation contract (SC text), bypass
   semantics, the 192,000-byte bypass cap, and what `_diagnostics` means.
   `docs/architecture.md`: the response stage.
2. Full module suite through `pick-host` and `run-on-host` (a heavy run, one at a time).
3. `make check-records`, `make markdownlint`, `gofmt -l` and `golangci-lint
   run` (v2.15.0) over the touched packages.
4. Owner step (live): after the owner installs the build, one duckduckgo
   `search_web` per format through `call_proxy`, recording blocks and
   `_diagnostics`.
5. Exit criterion: no blocker, every decided row tested, plants caught,
   execution record written.

## Verification

Red and green output per phase; suite exit 0; gates exit 0; the golden diff
reviewed.

## Rollback

One commit per phase; revert. No stored format changes: the raw cache keeps its
key shape.

## Completion Criteria

1. P1–P25 green, with new assertions seen red first and preserved behavior pinned by plants; P22 carries the owner's ruling.
2. Guide and architecture updated; docs index lists this pair.
3. The MADR is `accepted`, and this PLAN is `complete` only when every
   criterion is met.

## Execution Record

Not started. Pre-execution evidence (2026-12-05, scratch clone, throwaway test):
the M5 fixture yields two blocks on today's code; see the MADR.

### 2026-12-07 — Phase 1 pass 1

Scratch clone at `0ba7aa6`: `TestPhase1ReplaceAndSignalRed` failed with `P3/P20: got 2 blocks, want 1` (`go test` exit 1). The implementation replaces one matching JSON text block when the rendering is no larger, inserts one rendering when no match exists, and drops a signal-only block. `go test -count=1 ./internal/handler` exited 0. `golangci-lint run -c .golangci.yml ./internal/handler` reported 0 issues. New golden cases `json_text_and_struct` and `markdown_payload_with_json_text` keep the original JSON text because the rendering is larger (P5). Plants and Phase 2 are not done.

### 2026-12-07 — readiness amendments

The owner approved the migration recommendation and the record amendments. This PLAN now includes P23–P25 and changes its completion status vocabulary to `complete`. No source implementation has started.
