---
status: implemented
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

Phase 1 implementation landed at `4e1b765facb4058cfe2c92d57ea9ab734f18c174`;
Phase 2 executed on 2026-12-07. Phase 3 automated work executed on the same
day; its owner live step remains pending. Pre-execution evidence (2026-12-05, scratch clone,
throwaway test): the M5 fixture yields two blocks on today's code; see the MADR.

### 2026-12-07 — Phase 1 pass 1

Scratch clone at `0ba7aa6`: `TestPhase1ReplaceAndSignalRed` failed with `P3/P20: got 2 blocks, want 1` (`go test` exit 1). The implementation replaces one matching JSON text block when the rendering is no larger, inserts one rendering when no match exists, and drops a signal-only block. `go test -count=1 ./internal/handler` exited 0. `golangci-lint run -c .golangci.yml ./internal/handler` reported 0 issues. New golden cases `json_text_and_struct` and `markdown_payload_with_json_text` keep the original JSON text because the rendering is larger (P5). Plants and Phase 2 are not done.

### 2026-12-07 — readiness amendments

The owner approved the migration recommendation and the record amendments. This PLAN now includes P23–P25 and changes its completion status vocabulary to `complete`. The readiness statement that no source implementation had started was superseded by the Phase 1 pass 1 implementation and evidence above; it is not the current execution state.

### 2026-12-07 — Phase 1 pass 2 completion

Re-grounding confirmed a clean `main` at `4e1b765`, with Phase 1 code present
and no Phase 2 changes. A Python stdlib scratch harness used `<scratch>` for a
pre-change clone at `0ba7aa6d10a9f2345ef3a59575947f4a6845b7e1` and a current
clone at `4e1b765facb4058cfe2c92d57ea9ab734f18c174`. The harness added
`internal/handler/phase1_evidence_test.go` only in those clones; the real tree
received no source or test changes.

The pre-change red command was:

```text
go test -v -count=1 ./internal/handler -run '^TestPhase1Evidence$' > ../red-verbose.log 2>&1
```

It exited 1. `<scratch>/red-verbose.log` records P3 `blocks=2, want 1`, P4
`blocks=3`, P5 `blocks=2`, P9 `{}` retained, P16 `raw_bytes=10 post_bytes=3`,
P17 `blocks=2`, and P20 `blocks=2, want 1`. P10, P19 and P23 were
baseline-green, as required for preserved behavior. The golden red command was:

```text
go test -count=1 ./internal/handler -run '^(TestPhase1Evidence|TestMinifyResponse_Golden)$' > ../red.log 2>&1
```

It exited 1. `<scratch>/red.log` shows the new `json_text_and_struct` and
`markdown_payload_with_json_text` cases each emitting a rendering plus the
original JSON block, while the existing `error` and `nil_struct` sections stay
unchanged. Review of the committed golden diff at `4e1b765` found only those
two new sections, each retaining just the original JSON because the rendering
is larger; no existing golden section changed.

The unplanted current-clone control ran:

```text
go test -count=1 ./internal/handler -run '^(TestPhase1Evidence|TestRenderReplacesOrPreservesJSONText|TestSignalOnlyBlockRemoved|TestDiagnosticsMeasureWhatIsSent|TestMinifyResponse_Golden)$' > ../baseline-current.log 2>&1
```

It exited 0. Python `run_plants.py` then applied one anchored defect at a time,
restored the original source after every case, and ran that same focused
command. Every counted plant's `go test` exited 1:

| Row | Deliberate plant and observed catch | Log |
| :--- | :--- | :--- |
| P3, P23 | Restore the prepend; P3 `blocks=2, want 1`, and the existing `replace-one-match` test failed, proving exactly-one replacement is pinned | `<scratch>/plant-P3-P23.log` |
| P4 | Replace all content with the rendering; distinct block lost, `blocks=1` | `<scratch>/plant-P4.log` |
| P5 | Always render; original JSON not retained, `blocks=1` | `<scratch>/plant-P5.log` |
| P9 | Restore the empty-payload re-marshal; signal-only block remained `{}` | `<scratch>/plant-P9.log` |
| P10 | Retain the signal key; mixed block retained `__orchestrator_signal` | `<scratch>/plant-P10.log` |
| P16 | Use pre-final-response post size; `raw_bytes=10 post_bytes=3`, want 10 and 10 | `<scratch>/plant-P16.log` |
| P17 | Restore the markdown-path prepend; `blocks=2` | `<scratch>/plant-P17.log` |
| P19 | Minify an error result; error content and structured content changed | `<scratch>/plant-P19.log` |

P20 has no MADR plant and is pinned by its red and golden evidence above. The
first P3/P23 attempt was not counted: it failed compilation because the plant
left the loop index unused. Correcting only that plant produced the behavioral
catch recorded above on the second attempt.

Final focused checks in the real tree were `go test -count=1
./internal/handler` (exit 0; package `ok`, 8.977s) and `golangci-lint run -c
.golangci.yml ./internal/handler` (exit 0; `0 issues.`). No full-module suite,
remote run, service call or built-binary run was performed. Phase 1 rows are
green and every required plant is caught; Phase 2 and Phase 3 remain not done.

### 2026-12-07 — CI evidence

GitHub Actions run 47759962737 passed on `main` at `439c06a`: linux/amd64,
darwin/arm64 and windows/amd64 builds, vet and tests passed, together with the
Linux full test/lint/installer gates. Release, smoke, installer-check and
publishing jobs were skipped for the untagged push. No live acceptance was
performed.

### 2026-12-07 — Phase 2 pass 1, explicit bypass and presentation ownership

Provenance: the primary coordinator gobble (Kimi; effort is not exposed by the
harness) implemented this stream directly. The independent DuckDuckGo stream
used a separate gobble process and did not write this repository. The owner
approved Phase 2 and authorized commit and push to `main` in this turn.
Starting HEAD was clean `f993678e47879318c087c38ae613ad5d21636df0`.

A scratch clone at that HEAD received `phase2_contract_test.go` first. The red
command selected all thirteen Phase 2 tests with `go test -count=1 -run
'^(TestPassThroughWhenToolDeclaresFormat|TestPassThroughWhenFormatOmitted|TestFormatWithoutEnumIsRendered|TestNoSchemaIsRendered|TestOversizePassThroughOffloads|TestCallProxyBypassReachesPostProcess|TestAlignInlineBypassReachesPostProcess|TestInnerArgumentDoesNotBypass|TestCallProxyBypassDescriptionMatchesCap|TestNamespacedPathSameRules|TestAcceptanceDuckDuckGoShapedPayload|TestRawCacheReappliesPolicy|TestPresentationWinsRingBuffer)$'
./internal/handler`. It exited 1 in 5.311s. P1, P2, P11, P12, P21 and P24
observed nil structured content after unwanted rendering or a processed cache
hit; P8 had no raw-resource footer; P13 retained inner-argument bypass and its
fence; P15 retained `10MB`; P25 returned the ring-buffer replacement. P6 and
P7 were baseline-green because they pin preserved rendering behavior. P14's
existing `TestProxyEvaluateSqueezeBypass` was also baseline-green.

The direct P11 assertion was then added to the old scratch test and rerun with
`go test -count=1 -run '^TestCallProxyBypassReachesPostProcess$'
./internal/handler`: it exited 1 in 1.307s with `structured content changed:
<nil>`. The corresponding fixed-tree command exited 0 in 1.019s. Thus P11 is
pinned both at `PostProcessResponse` and through `executeProxyPipeline`.

The implementation adds the explicit bypass parameter at both call sites,
removes inner-argument bypass resolution and the bypass fence, resolves a
string `format` enum from the tool record, and adds the `sub-server`
presentation diagnostic. Declaring tools retain their content and structured
content below the cap; oversized text is capped and oversized structured
content is saved raw and replaced by a resource footer. The raw downstream
result is cloned before presentation and cached without changing the key or
storage shape; cache hits clone that raw value and reapply current policy.
Declaring tools skip presentation-changing ring interception.

P18 exposed an implementation deviation inside the already-named
`internal/handler/list_tools_handler.go`: go-sdk v1.6.1 receiving middleware
supplies `CallToolParamsRaw`, while the old assertion accepted only
`CallToolParams`, so the real in-memory namespaced call returned `unknown tool`.
`callToolRequestParts` now accepts both forms. This changes no MADR outcome and
needs no new dependency. The first lint run then reported cognitive complexity
54 (>50); extracting that helper removed the finding rather than suppressing
it.

Final plant evidence comes from a scratch copy of the final code. Each source
was restored after one anchored defect; every command was a focused `go test`
of `./internal/handler` and exited 1:

| Rows | Deliberate defect and observed catch |
| :--- | :--- |
| P1 | Ignore the schema; `TestPassThroughWhenToolDeclaresFormat` failed |
| P2 | Key presentation on call arguments; omitted-format test failed |
| P6 | Accept any `format`; `TestFormatWithoutEnumIsRendered` failed |
| P7 | Treat unknown records/schemas as declaring; `TestNoSchemaIsRendered` failed |
| P8 | Forward oversized structured content; `TestOversizePassThroughOffloads` failed |
| P11, P12, P18 | Drop the explicit flag; direct/call-proxy, align-inline and namespaced tests failed |
| P13 | Read inner `bypass_minification`; `TestInnerArgumentDoesNotBypass` failed |
| P15 | Restore the 10MB description; `TestCallProxyBypassDescriptionMatchesCap` failed |
| P24 | Cache the processed result; `TestRawCacheReappliesPolicy` failed |
| P25 | Restore ring interception; `TestPresentationWinsRingBuffer` failed |

P6's first plant was invalid because it redeclared `ok` and failed compilation;
it was not counted. Correcting only that plant produced the behavioral failure
above. The final unplanted scratch control ran `go test -count=1
./internal/handler`, exit 0 in 12.878s.

Real-tree verification: the focused Phase 2 selection exited 0 in 3.995s;
`go test -count=1 ./internal/handler` exited 0 in 16.104s and again after the
lint refactor in 17.437s; `go test -count=2 -shuffle=on ./internal/handler`
exited 0 in 25.954s. `golangci-lint run -c .golangci.yml ./internal/handler`
reported `0 issues.` The existing byte-cap test now restores
`config.Proxy.MaxResponseBytes` with `t.Cleanup`, removing order dependence for
the new cap tests.

`make check-records` exited 0. `make markdownlint` linted 94 files with zero
issues. `gofmt -l` over every touched Go file produced no paths, and `git diff
--check` exited 0. This repository has no `make disclosure-check` target; that
attempt exited 2 without scanning, so the configured global pre-push disclosure
hook must be run directly over the outgoing commit before `git push`.

Docs rows: this execution record is updated. The existing docs index already
lists the pair. The guide and architecture response documentation remain in
Phase 3. No local full-module suite, live acceptance, built-binary run, tag or
release was performed in Phase 2. The PLAN remains `in-progress`.

Phase 2 landed as `39bbc6dff9b1333d117c22bbef7129f4593a5299`. GitHub Actions
run 47847263697 ultimately passed on attempt 4: the owner's automated runner
retry recovered the Darwin allocation failure, and Darwin build, vet and tests
passed. Linux and Windows also passed. Tag-only release, smoke, installer-check
and publishing jobs remained skipped.

### 2026-12-07 — Phase 3 pass 1, docs, suite and gates

Provenance: the primary coordinator gobble (Kimi; effort is not exposed by the
harness) executed this stream. The owner approved the remaining plan work and
authorized `main` commits and final pushes in this turn, with no intermediate
push between phases. Starting HEAD was clean `39bbc6d`, level with
`origin/main`. No MADR state changed and no production or test Go file was
edited.

Documentation now matches the implementation:

* `docs/guides/mcp-tools.md` describes string `format` enum ownership,
  replace-not-prepend behavior, raw-cache policy reapplication, explicit and
  configured bypass, the 192,000-byte bypass cap, raw offload and every
  `_diagnostics` field. It distinguishes the outer bypass flag from an
  identically named downstream argument.
* `docs/architecture.md` describes the shared `PostProcessResponse` path and
  removes the stale statement that replacement and presentation precedence are
  unimplemented.
* `docs/README.md` already indexed the pair. The `0030` PLAN status is now
  `in-progress`, and the task row links to the guide as well as the MADR.

The full-module command was:

```text
run-on-host --need linux -- sh -c 'CGO_ENABLED=0 go test ./...'
```

`run-on-host` selected a Linux/amd64 WSL target through its normal `pick-host`
placement. The command exited 0 in 34s. All listed packages passed;
`internal/prompt_registry` and `internal/serviceidentity` reported no test
files. No built service binary or live acceptance was run.

`gofmt -l cmd internal` produced no paths. `golangci-lint run -c .golangci.yml
./internal/handler` reported `0 issues.` On a scratch copy, `make check-records`
exited 0 and `make markdownlint` linted 94 files with zero issues; `git diff
--check` exited 0. These gates are rerun after this execution entry before the
local Phase 3 commit. This repository has no `make disclosure-check` target;
the configured global pre-push hook scans the outgoing commit before the final
push.

Phase 3 automated work is complete after those final gates and the local
commit. The PLAN stays `in-progress`: the owner must install the build and run
one DuckDuckGo `search_web` per format through `call_proxy`, recording blocks
and `_diagnostics`. No tag, release or intermediate push is part of this phase.

### 2026-12-09 — Phase 3 pass 2, live acceptance

After `make install` and `service stop` / `service start` (gateway
`1.6.0-16-g55fc79d`), `call_proxy` on `ddg-search:search_web` with
`max_results=1` and query `golang mcp`:

| format | Observed through the gateway |
| :--- | :--- |
| `json` | One JSON object: `summary`, `query`, `search_type`, `total_count`, `results` (title/url/description/source). No second JSON text block prepended. |
| `markdown` | Markdown text block (`# web Search Results…`, numbered result). |
| `structured` | Empty content payload at the MCP client surface (presentation owned by the tool; structured body is not re-rendered as text). |

`sync_servers` was not used. The PLAN is `implemented`.
