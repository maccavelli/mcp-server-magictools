---
status: implemented
date: 2026-12-09
associated-madr: "0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md"
---

# Implement declared output schemas in the gateway and sequence the fleet standard

Associated MADR: [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)

## Goal

The gateway stores, hashes, refreshes and serves each tool's `outputSchema`. It
checks pass-through `structuredContent` against it, and `call_proxy` declares
none of its own. The per-issue pairs land in an order that builds toward the
standard.

## Scope

In: `internal/db/badger.go` (`ToolRecord.OutputSchema`),
`internal/client/sync_save_helpers.go` (`buildToolRecord`),
`internal/client/sync_helpers.go` (`hashSchema`),
`internal/handler/align_tools_helpers.go` (full-schema text),
`internal/handler/proxy_service.go` (pass-through check), tests,
`docs/guides/mcp-tools.md`, `docs/architecture.md`, `docs/README.md`.

Out: the presentation rule (0030), the refresh triggers (0031), the duckduckgo
rows (duckduckgo 0015 and 0016), and the go-mcp-lib package. By the STD-HOME
ruling, that package is only proposed (the MADR's More Information); this PLAN
never edits go-mcp-lib.

## Grounding Reference

* `internal/db/badger.go:99-125` (`ToolRecord`), `:1356-1383`.
* `internal/client/sync_save_helpers.go:196-219`.
* `internal/client/sync_helpers.go:21-50`.
* `internal/handler/align_tools_helpers.go:200-260`.
* `internal/handler/inventory.go:215-249` (`call_proxy`).
* go-sdk v1.6.1 `mcp.Tool.OutputSchema` (the type this repository compiles against).

## Prerequisites

* The MADR is `accepted` (2026-12-05; STD, STD-HOME and SC ruled as
  recommended).
* The owner approves this PLAN. It stays `proposed` until then.
* 0030 Phase 2 (the pass-through branch) and 0031 Phase 1 (the refresh) have
  landed; U4 and U5 depend on them.

## Order across the pairs

1. duckduckgo 0015, Phase 1 (typed `Out`, declared `outputSchema`), and
   magictools 0030, Phase 1 (replace, signal block): independent, either order.
2. magictools 0031 (refresh) and 0030 Phase 2 (pass-through): independent.
3. This PLAN's phases (need 1 and 2).
4. duckduckgo 0016, and magictools 0032: independent of the rest.
5. go-mcp-lib adoption in each repository, under its own record. duckduckgo's
   SEQ ruling builds 0015 and 0016 on go-sdk v1.8.0 first.

## Phase 1 — store, hash, serve (red first)

1. Re-ground. On a scratch clone, write U1-U4, U7 and U10's
   `TestPresentationDeclarationRule`, then record the red output. U10's test
   pins the declaration rule locally (`format`, a string, with an `enum`) until
   the proposed go-mcp-lib package is adopted.
2. Add `OutputSchema` to `ToolRecord`, populate it in `buildToolRecord`, add it
   to the `hashSchema` canonical struct, and print it in the `align_tools`
   full-schema text.
3. Plants on a scratch copy; record each one caught.
4. Exit criterion: rows green, plants caught.

## Phase 2 — pass-through check (red first)

1. Red tests U5 and U6 on a scratch clone.
2. Compile the stored output schema (cached by hash) and validate a pass-through
   `structuredContent`. On a violation, add `_diagnostics.output_schema_violation`
   and log a warning; do not reject.
3. Exit criterion: rows green, plants caught.

## Phase 3 — docs, suite, gates

1. `docs/guides/mcp-tools.md`: the contract (declared schemas, output schema in
   `align_tools`, pass-through check). `docs/architecture.md`: the sync record.
2. Full suite through `pick-host` and `run-on-host`; `make check-records`,
   `make markdownlint`, `gofmt -l`, `golangci-lint` v2.15.0.
3. Exit criterion: no blocker, every decided row tested, plants caught.

## Verification

Red and green output per phase; suite exit 0; gates exit 0.

## Rollback

One commit per phase; revert. Records written with an `OutputSchema` field
decode in a reverted build, which ignores the unknown field. The hash change
causes one re-index on the next sync, the same as any schema change.

## Completion Criteria

1. U1-U7 and U10 green, each seen red; plants caught; U9 and U11 met by their
   tests; U8 referenced to the migration record.
2. Docs updated; the docs index lists this pair.
3. The MADR is `accepted`, and this PLAN is `implemented` only when every
   criterion is met.

## Execution Record

### 2026-12-09 — Phase 1 pass 1, store, hash, serve

Started at clean `8f9d476`, then level with `origin/main`. Before commit, HEAD
was `6f1c59f` (docs only). `git diff 8f9d476 6f1c59f` on the files this phase
edits is empty, so the red run still matches the parent. Owner approved this
PLAN for this session. Phase 2 and Phase 3 were not started. No presentation
(0030), refresh (0031), duckduckgo, or go-mcp-lib file was edited.

Re-ground at that HEAD: `ToolRecord.InputSchema` is `internal/db/badger.go:99`
(struct at `:94`). `ResolveToolSchema` is `:1356-1371`. `buildToolRecord` is
`internal/client/sync_save_helpers.go:196-219`. `hashSchema` excludes
`outputSchema` at `internal/client/sync_helpers.go:21-35`. `alignWriteToolDescription`
prints only `InputSchema` at `internal/handler/align_tools_helpers.go:253-256`.
`call_proxy` is `internal/handler/inventory.go:215-249` and has no `outputSchema`.
The cited ranges still name those symbols.

Tests were written on scratch clone `/tmp/mt-0033-phase1-scratch` (that HEAD)
before any production edit there.

Red, before the implementation:

* U1 and U2: `go test -count=1 -timeout=180s -run 'TestSyncStoresOutputSchema|TestSyncWithoutOutputSchema|TestHashCoversOutputSchema' ./internal/client` exited 1, build failed. `rec.OutputSchema undefined (type *db.ToolRecord has no field or method OutputSchema)` at `output_schema_phase1_test.go:79`.
* U4 alone, store tests moved aside so the package compiled: the same `-run '^TestHashCoversOutputSchema$'` exited 1. `output_schema_phase1_test.go:52: hash ignores outputSchema`.
* U3: `go test -count=1 -timeout=60s -run '^TestAlignServesOutputSchema$' ./internal/handler` exited 1, build failed. `unknown field OutputSchema in struct literal of type db.ToolRecord` at `output_schema_align_test.go:37`.
* U7 and U10, run before U3 was in the package: `go test -count=1 -timeout=180s -run 'TestCallProxyDeclaresNoOutputSchema|TestPresentationDeclarationRule' ./internal/handler` exited 0 in 1.524s. Both outcomes already held (inventory declares none; 0030's `toolOwnsPresentation` already requires `format`, type string, with an enum). Their red is the plant below, not a pre-change failure.

Green, after `OutputSchema` on `ToolRecord` (`json:"output_schema,omitempty"`), set in `buildToolRecord` from `toSchemaMap(st.OutputSchema)`, included on the `hashSchema` canonical struct as `outputSchema,omitempty` (a nil schema stays omitted, so a tool that declares none keeps its previous hash), and printed after `InputSchema` when `full_schema` text is written and the map is non-empty:

* The three client tests exited 0 in 1.122s.
* The three handler tests exited 0 in 1.146s.
* Scratch package tests `go test -count=1 -timeout=180s ./internal/client ./internal/db ./internal/handler` exited 0 (client 25.733s, db 33.892s, handler 12.247s).
* `golangci-lint run -c .golangci.yml ./internal/db ./internal/client ./internal/handler` on the scratch tree reported `0 issues.`

The same package command on the real tree after the copy exited 0 (client 26.317s, db 34.664s, handler 16.235s). The same lint command reported `0 issues.` `gofmt -l` on the seven copied files printed nothing.

Plants ran only on the scratch copy. Each source file was restored to its pre-plant bytes before the next case. Logs: `/tmp/mt-0033-plant-logs/U1.txt`, `U3.txt`, `U4.txt`, `U7.txt`, `U10.txt`. U2 has no plant.

| Row | Deliberate defect and observed catch |
| :--- | :--- |
| U1 | Dropped the `buildToolRecord` assignment. `TestSyncStoresOutputSchema` exited 1: `OutputSchema = map[string]interface {}(nil)` |
| U3 | Omitted the full-schema print. `TestAlignServesOutputSchema` exited 1: `output schema not printed after input schema` |
| U4 | Removed `OutputSchema` from the canonical struct. `TestHashCoversOutputSchema` exited 1: `hash ignores outputSchema` |
| U7 | Set `call_proxy`'s registered `OutputSchema` to `{"type":"object"}`. `TestCallProxyDeclaresNoOutputSchema` exited 1: `call_proxy declares outputSchema` |
| U10 | Renamed the detector property from `format` to `presentation`. `TestPresentationDeclarationRule` exited 1: `format string with an enum does not declare presentation` |

U5, U6, docs, and the full-module suite are Phase 2 and Phase 3. None is claimed here. The PLAN stays `in-progress`.

### 2026-12-09 — Phase 2 pass 1, pass-through check

Started at clean `a4514d6` (`0033` Phase 1 is `0722837`; `a4514d6` is `0032` Phase 1). The owner authorized this phase only, including commit and push to `main`. Phase 3 was not started. No `0032` file and no `docs/guides/mcp-tools.md` was edited.

The pass-through branch is `PostProcessResponse` in `internal/handler/proxy_service.go`. It forwards `structuredContent` when the tool owns presentation.

Red, on scratch clone `/tmp/mt-0033-phase2-scratch` at that HEAD, before any production edit:

* U5 and U6 together: `go test -count=1 -timeout=180s -run 'TestPassThroughOutputViolationReported|TestPassThroughOutputConforms' ./internal/handler` exited 1. `output_schema_phase2_test.go:39: output_schema_violation=<nil>`.
* U6 alone: `go test -count=1 -timeout=180s -run 'TestPassThroughOutputConforms$' ./internal/handler` exited 0 in 0.521s. A conforming pass-through already carried no `output_schema_violation`, so that row's pre-change result is green. The violation row is the pre-change failure.

Green, after the pass-through branch compiles the stored `OutputSchema` (SHA-256 of its JSON, cache key `output-schema:` plus that hash, separate from the input-schema slot), validates `structuredContent`, and on a violation sets `_diagnostics.output_schema_violation` to the first failing instance location (`/results` for the U5 fixture) and logs `gateway: output schema violation`. The result is still returned.

* The two tests exited 0 in 1.264s on the scratch tree.
* Those tests plus `TestPassThroughWhenToolDeclaresFormat`, `TestPassThroughWhenFormatOmitted`, `TestFormatWithoutEnumIsRendered`, `TestNoSchemaIsRendered`, and `TestOversizePassThroughOffloads` exited 0 in 1.423s on the scratch tree and 1.904s on the real tree.
* `go test -count=1 -timeout=180s ./internal/handler` on the real tree exited 0 in 9.511s.
* `golangci-lint run -c .golangci.yml ./internal/handler` reported `0 issues.` on the scratch tree and on the real tree. `gofmt -l` on the two copied files printed nothing.

The plant ran only on the scratch copy. The call was restored before the next command. Log: `/tmp/mt-0033-plant-logs/U5.txt`. U6 has no plant.

| Row | Deliberate defect and observed catch |
| :--- | :--- |
| U5 | Replaced the check with an empty violation. `TestPassThroughOutputViolationReported` exited 1: `output_schema_violation=<nil>` |

Docs and the full-module suite remain Phase 3. The PLAN stays `in-progress`.

### 2026-12-09 — Phase 3 pass 1, docs, suite, gates

Started at clean `1bbd2bf` (`0033` Phase 2 is `ce12823`). The owner authorized this phase only, including commit and push to `main`. No `0032` file was edited.

`docs/guides/mcp-tools.md` now states the contract: Go types on the sub-server declare the schemas; the gateway stores, refreshes, and checks them and does not import those types; `call_proxy` declares no output schema of its own. With `full_schema: true`, `align_tools` prints `OutputSchema` after `InputSchema` when the stored record has one. The stored hash covers the output schema. On a presentation pass-through, `structuredContent` is checked against that schema; a violation is forwarded, a warning is logged, and `_diagnostics.output_schema_violation` names the first failing location.

`docs/architecture.md` records `ToolRecord.OutputSchema` (`output_schema`) on the sync path, the hash coverage (a nil output schema stays omitted), and the same pass-through check (`output-schema:` plus the SHA-256 of the schema JSON).

Gates, all exit 0:

* `gofmt -l .` printed nothing.
* `golangci-lint` v2.15.0 `run -c .golangci.yml ./...` reported `0 issues.`
* `make check-records` and `make markdownlint` (94 files, 0 issues) after these doc edits.
* Full suite `CGO_ENABLED=0 go test ./...` through `run-on-host --need linux` exited 0. `run-heavy` status 0, elapsed 52s. Every package with tests reported `ok`, including `internal/client` 22.591s, `internal/db` 20.314s, and `internal/handler` 5.221s.

U1–U7 and U10 were seen red and then green in Phases 1 and 2, and the plants named there were caught. U2 and U6 have no plant. U9 is met by those tests (this module imports no sub-server types). U11 is met by 0030's presentation tests. U8 stays out of scope, referenced to this repository's go-mcp-lib migration record in the MADR. The MADR is `accepted`. Every completion criterion is met, so this PLAN is `implemented`. `docs/README.md` lists the pair with that status.
