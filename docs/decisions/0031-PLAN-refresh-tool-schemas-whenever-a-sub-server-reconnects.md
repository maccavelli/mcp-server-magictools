---
status: implemented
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
  `docs/README.md`. Implementation added `internal/client/manager.go` for the
  per-registry single-flight group and `internal/client/sync_save_helpers.go`
  remains the existing purge path exercised by S6.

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
* The owner approved this PLAN on 2026-12-07. Execution is `in-progress`;
  this turn did not authorize a phase commit or push, so Phase 1 stops at that
  boundary with its changes ready.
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

### 2026-12-07 — Phase 1 pass 1, reconnect and list-change refresh

Provenance: primary gobble (Kimi; effort is not exposed by the harness), with
DuckDuckGo `0016` Phase 1 running in a separate gobble process. The owner
approved execution after the preceding plans' CI passed. No commit or push
permission was given in this turn; none was performed.

Starting HEAD was clean `2835a5e9b5ad8baabc98dd8c6970fc5d28fb449b`. The MADR
had no open rows. S6 was explicitly extended within its decided outcome to
cover removal of every tool, because the old empty-batch early return skipped
the purge. No output-schema work entered scope.

The scratch red command at HEAD was:

```text
go test -count=1 -timeout=60s -run '^(TestReconnectRefreshesChangedSchema|TestReconnectUnchangedListNoWrite|TestListChangedRefreshesOnce|TestRefreshFailureKeepsRecords|TestReconnectPurgesRemovedTool|TestReconnectSchemaUsesSemanticJSON)$' ./internal/client
```

It exited 1 in 14.298s. S1 retained the old schema with no enum; S2 made zero
`tools/list` calls; S3 retained the old schema after a real notification and
reported no `RefreshServerTools` method for the concurrent case; S5 made zero
failed-list attempts; both S6 removal cases retained two records. The fixture
uses a real in-memory MCP server over pipes and the production `createSession`,
with no spawned process.

Harness corrections before that counted red run: initial pipe endpoint reversal
was fixed; teardown closes raw pipes and the server session without a redundant
blocking client close. The fixed-tree schema assertion initially used the
record's nil embedded schema instead of the resolved schema and was corrected.
The unchanged-list seed now uses `parseAndSaveTools` so normalization and the
composite hash match production. The all-removed assertion uses the native
server-tool list rather than a possibly cached direct `GetTool` result.

Implementation: `RefreshServerTools` snapshots the session, finds the managed
config, lists tools, and uses `parseAndSaveTools` under a per-registry
single-flight group. `Connect` refreshes after successful connections, while
the internal sync connection path suppresses that refresh so `indexServer` does
not list twice. `ToolListChangedHandler` invokes the same refresh. Refresh
failure logs and preserves records. Empty lists pass through the batch path so
`scheduleStaleToolPurge` can remove every old record.

Focused fixed-tree tests exited 0 in 3.050s. Full `go test -count=1
-timeout=120s ./internal/client` exited 0 in 25.303s. The first lint run
reported a `Connect`/`connect` confusing-naming finding; renaming the private
method to `connectWithRefresh` and fixing its wrapper removed it. Final
`golangci-lint run -c .golangci.yml ./internal/client` reported `0 issues.`

Plants ran only in a scratch copy, restoring every source after each case:

| Row | Deliberate defect and observed catch |
| :--- | :--- |
| S1 | Public reconnect omitted refresh; changed-schema test retained the old schema |
| S2 | Bypassed unchanged gate; Badger observer counted one write instead of zero |
| S3 | Ignored the real notification; `TestListChangedRefreshesOnce/notification` failed |
| S5 | Purged records after a failed list; old record disappeared |
| S6 | Skipped stale purge; partial and complete removal tests failed |
| S7 | Returned early for the fixture's unchanged version; changed schema was not saved |

S6's first harness attempt used the wrong file and ran no test; correcting the
path to `sync_save_helpers.go` produced the behavioral catch above. The final
restored scratch control ran the full client package, exit 0 in 26.007s.

S4/S8 belong to Phase 2 and S9/S10 plus docs and the full-module suite belong
to Phase 3; none is claimed here. The PLAN remains `in-progress`. Changes are
left uncommitted for the owner's current-turn commit decision.

Phase 1 was later committed and pushed as `351b97e`. The sentence above
records the state at the end of that pass, not the tree this phase started from.

### 2026-12-09 — Phase 2 pass 1, first call after respawn

Starting HEAD was clean `351b97e`, level with `origin/main`. Phase 3 was not
started. No 0030, 0032, or 0033 implementation file was edited.

Grounding at that HEAD: `CallProxy` still resolves and validates at
`internal/handler/proxy_handlers.go:233-266`. `EnsureServerReady` is called
from `executeProxyPipeline` at `:322`, and `bootLatency` is recorded at
`:327-329`. The PLAN's boot citation `:313-320` has drifted; the function
moved down. `EnsureServerReady` itself is still
`internal/handler/proxy_service.go:371-394`.

S4 was written only on a scratch clone of that HEAD and run before any
production edit. `go test -count=1 -timeout=60s -run '^TestFirstCallAfterRespawnUsesFreshSchema$' ./internal/handler`
exited 1. The fresh enum was stored, and the assertion was:
`first call after respawn used the pre-boot record: calls=1 err=<nil> isError=false text="dispatched"`.

The fix is in `executeProxyPipeline`: when `bootLatency > 0`, resolve the URN
again and validate, or coerce and strip when validation is off, before
`ExecuteProxy`. The same command then exited 0. A lint finding (more than
five results) was fixed by returning one struct; the test exited 0 again and
`golangci-lint run -c .golangci.yml ./internal/handler` reported `0 issues.`

The plant, on the scratch copy only, deleted the post-boot call so the
pre-boot record was used. The same test exited 1 with the same assertion
(`calls=1`, text `dispatched`). The scratch file was restored and compared
equal to the real tree.

S8 is `TestReconnectRefreshesChangedSchema` under `-race`, run as
`run-on-host --race --need any -- go test -count=1 -timeout=180s -race -run '^TestReconnectRefreshesChangedSchema$' ./internal/client`.
The wrapper exited 0. The package line was `ok` in 1.475s. No race was reported.

`bootLatency > 0` is the PLAN's gate. It is also the warm-path condition
recorded in `0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md`:
a fast already-running call can report 1ms and now re-resolves. A boot that
finishes in under a millisecond does not. Product docs are Phase 3; this pass
does not edit them. The PLAN stays `in-progress`.

### 2026-12-09 — Phase 3 pass 1, report note, docs, suite; S10 pending

Starting HEAD was clean `8f9d476`, level with `origin/main`. No Go file was
edited. S1–S8 stay as recorded in the passes above. S9 is the dated note under
report 0014 F6: the prose `,enum=` suffix was fixed in duckduckgo `738b253`;
gateway staleness is this record.

Docs now say when stored schemas refresh: `docs/architecture.md` (section
"When tool schemas refresh") and `docs/guides/mcp-tools.md` (subsection
"Schemas `align_tools` returns"). `docs/README.md` keeps this PLAN
`in-progress` and points at that architecture section.

The full suite was `run-on-host --need linux -- sh -c 'CGO_ENABLED=0 go test ./...'`.
The wrapper exited 0. The remote command exited 0 in 80s (`run-heavy`
status 0). Every package line was `ok` or `[no test files]`. The host's
toolchain probe was `go1.27.4` and git 2.56.1. `make check-records` exited 0.
`make markdownlint` exited 0 (0 issues in 94 files). `gofmt -l .` printed
nothing and exited 0. `golangci-lint` v2.15.0 `run -c .golangci.yml ./...`
reported `0 issues.` and exited 0.

S10 is pending. `align_tools` with `query=search_web`, `full_schema=true`, and
`server_name=ddg-search` returned `ddg-search:search_web`. Its `format`
property is a string enum `hybrid`, `json`, `markdown`, description
`Output format: 'hybrid', 'json', or 'markdown'.` The duckduckgo tree's
`FormatValues` are `json`, `markdown`, and `structured`. No differing build
was installed, no respawn was caused, and `sync_servers` was not called. No
built binary of this module was run. The PLAN stays `in-progress` until S10
is recorded as done.

### 2026-12-09 — Phase 3 pass 2, S10 live acceptance

Owner directed `make install` in both repositories, then
`mcp-server-magictools service stop`, wait, and `service start`. Service
status after start: PID 20022, Version `1.6.0-16-g55fc79d`, Binary
`~/.local/bin/mcp-server-magictools`. Installed duckduckgo was
`1.4.0-14-g4d5e189`.

Without calling `sync_servers`, `align_tools` (`query=search_web`,
`full_schema=true`, `server_name=ddg-search`) returned `ddg-search:search_web`
with `format` enum `json`, `markdown`, `structured` (description matches) and
an `OutputSchema` for the shared search response. That is S10: the gateway
served the new sub-server schema after install and gateway restart/reconnect,
with no manual sync. The PLAN is `implemented`.

