---
status: proposed
date: 2026-12-05
associated-madr: "0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md"
---

# Implement schema refresh on reconnect and on list change

Associated MADR: [0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md](0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md)

## Goal

A respawned sub-server's tools are re-listed and changed records rewritten.
`tools/list_changed` triggers the same refresh. The first call after a respawn
is validated against the fresh record. Report 0014 F6 carries the correction.

## Scope

In: `internal/client/lifecycle.go` (`Connect` tail, `ToolListChangedHandler`),
`internal/client/sync_manager.go` (a `RefreshServerTools` entry point that
reuses `parseAndSaveTools`), `internal/handler/proxy_handlers.go`
(re-resolve after boot), client and handler tests,
`docs/reports/0014-REPORT-mcp-tool-schema-and-description-adherence.md`
(dated note), `docs/architecture.md`, `docs/guides/mcp-tools.md`,
`docs/README.md`.

Out: storing or hashing `outputSchema` (0033).

## Grounding Reference

* `internal/client/sync_manager.go:153-261`, `:263-283`.
* `internal/client/sync_save_helpers.go:270-292`, `:294-322`.
* `internal/client/lifecycle.go:242-256`, `:259-298`.
* `internal/handler/proxy_service.go:371-394`.
* `internal/handler/proxy_handlers.go:233-266`, `:313-320`.
* `internal/client/sync_schema_refresh_test.go` (existing pattern).

## Prerequisites

* The MADR is `accepted` (2026-12-05; MT-M6 ruled: re-list on every connect and
  honour `tools/list_changed`). Phase 1 implements both triggers.
* The owner approves this PLAN. It stays `proposed` until then.
* Module tests may run beside the live service (record 0010); the built binary is never run there.

## Phase 1 — refresh on connect and on list change (red first)

1. Re-ground. On a scratch clone, write S1–S3 and S5–S7 using an in-memory
   go-sdk server as the sub-server (no process spawned). Record the red output.
2. Add `RefreshServerTools(ctx, name)`: snapshot the session, `ListTools`, then
   `parseAndSaveTools`, single-flight per server name. Call it at the end of a
   successful `Connect`, and from `ToolListChangedHandler`.
3. Plants on a scratch copy; record that each is caught.
4. Exit criterion: rows green, plants caught.

## Phase 2 — first call after respawn (red first)

1. Red test S4 on a scratch clone.
2. In `executeProxyPipeline`, when `bootLatency > 0`, re-run `ResolveURN`,
   then validation (or coerce-and-strip when validation is off), before
   `ExecuteProxy`.
3. Exit criterion: S4 green, plant caught; S8 under `-race` (heavy: through `run-on-host --race`).

## Phase 3 — report note, docs, suite, gates, owner check

1. Dated note under report 0014 F6 (S9).
2. Docs: architecture (when schemas refresh) and the `align_tools` guide.
3. Full suite through `pick-host` and `run-on-host`; `make check-records`,
   `make markdownlint`, `gofmt -l`, `golangci-lint` v2.15.0.
4. Owner step S10 (live, scripted): with the gateway running, install a
   duckduckgo build whose schema differs, cause a respawn (an idle stop or
   `wake_servers` by the owner), then call `align_tools` with `full_schema=true`
   for `search_web`. Record the served `format` schema. No `sync_servers` call.
5. Exit criterion: no blocker, every row tested, plants caught, S10 evidence recorded.

## Verification

Red and green output per phase; suite exit 0; gates exit 0; owner evidence for S10.

## Rollback

One commit per phase; revert. Records written by a refresh are the same records
a manual sync writes.

## Completion Criteria

1. S1–S9 green or done, each test seen red; S10 recorded; S11's tests green.
2. Docs and report note landed; the docs index lists this pair.
3. The MADR is `accepted`, and this PLAN is `implemented` only when every
   criterion is met.

## Execution Record

Not started.
