---
status: proposed
date: 2026-12-05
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

Not started.
