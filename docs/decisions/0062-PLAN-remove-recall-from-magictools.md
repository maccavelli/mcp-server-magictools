---
status: in-progress
date: 2026-12-30
associated-madr: "0062-MADR-remove-recall-from-magictools.md"
---

# Implement: Remove all Recall functionality from MagicTools before the runtime move

Associated MADR: [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md)

## Goal

Delete MagicTools' own Recall client and every recall-specific code path,
template line, service-env copy and doc line (MADR rows RC1 to RC26 and RC29
to RC34), so that the root's only mcplib uses are 0053's S4 rows, and record
the user-visible change in a root CHANGELOG.

## Scope

In: the files listed under each phase. Out: `fleet/` (CS3 is building there),
the S4 runtime move, `MCP_SOC_URL`, information-retrieval "recall" (RC35), and
mcplib uses that S4 owns (RC36).

## Grounding Reference

The MADR's Inventory, read at `5fa32a3` on 2026-12-27. Phase 0 re-reads every
line at the head it starts from.

## Prerequisites

* MADR `accepted` (RC27 and RC28 were ruled on 2026-12-27; ~~the missing-case
  record review is still owed~~ *2026-12-30:* the missing-case record review
  ran and its rulings are rows RC39 to RC43; the MADR is `accepted`); this
  PLAN approved; the owner's `proceed` or `do phase N`.
* Build on a branch from `main` as the owner directs. Other work in the tree
  (CS3 under `fleet/`, 0057's records) is not touched; staging lists come
  from `git status --porcelain`.
* No dependency is added; `go.mod` and `go.sum` do not change (RC31).

## Implementation Steps

Each phase writes its tests first and runs them on the phase's start tree.
A test that can fail there is seen failing, and the output goes in the
execution record. A test that cannot fail there (a removed key the old code
added only with a live Recall client) is proven by its plant instead, and the
record says so.

### Phase 0: re-ground (read-only)

1. Re-read every MADR citation at the start head; tabulate HELD, MOVED,
   CHANGED, GONE. Correct a moved line in this PLAN with the date.
2. `git grep -n -I -i -E 'recall|MCP_REC_URL'` over the root, excluding
   `fleet/`, `internal/forks/`, `docs/decisions/`, `docs/reports/`,
   `docs/README.md`, `scripts/plants/` and `scripts/fleet_copy_diff_check*.py`;
   redirect to a scratch file and capture the exit status before reading.
   Every hit maps to a state-table row; a hit with no row stops the phase for
   the owner.
3. Confirm `handlers.go` imports mcplib only for `RecallClient`, and list the
   root's mcplib importers (RC32's five files plus `handlers.go`).
4. ~~Confirm `service update` runs the new binary's `service refresh` before it
   restarts the service, on Unix and Windows (RC26). If it does not, stop for
   the owner.~~ *Amended 2026-12-30 (RC42, "Operator step, docs only
   (Recommended)"):* no `service update` command exists and `update` does not
   run `service refresh` (review C62-4). Confirm instead that
   `cmd/mcp-server-magictools/update_service.go:128-139` still does not spawn
   `service refresh`, and that `service refresh` and `service reinstall` still
   exist as `docs/guides/cli-reference.md` lists them. A change in either is a
   CHANGED fact for the owner.

   *Added 2026-12-30 (RC39 to RC41):* confirm that `PopulateDefaultTriggers` still
   has one caller (`internal/client/sync_manager.go:81`) and that
   `executeBootSequence` does not call it; that `badger.go`'s trigger write
   still runs through `s.update` and `UpdateWithRetry` still exists; and that
   `hydratorVersion` is still `hydrated:v3` and `compositeSyncHash` still
   hashes `SchemaHash` only. Record each line.
5. Confirm `SaveTrigger` still has no production caller (RC20), and that the
   repository still has no root `CHANGELOG.md` (RC30). *(Amended 2026-12-30,
   from the re-ground: 0057 Phase 3 lands first and creates it. Confirm
   instead that `CHANGELOG.md` exists with `## Unreleased`, that it has no
   `### Removed` subsection yet, and record its headings; a version heading
   or a `### Removed` subsection already there is a CHANGED fact for the
   owner.)*
6. Record which RC33 files changed since `5fa32a3` (0057, HFSC P6, CS4,
   0025 Phase 6, 0047 LV3), and which of them are renamed-fixture test files
   (RC28: `proxy_handlers_test.go` and `removal0056_test.go` are also edited
   by 0057; whichever of the two records lands later rebases). Pick the one
   neutral fixture name for RC28: it matches no `deriveCategory` rule and
   contains neither "recall" nor "memory".
7. Re-run `git grep -c -i recall -- '*_test.go'` (excluding `fleet/` and
   `internal/forks/`) and list every test file that names a recall server;
   a file not in the Files list below is a deviation.

Exit: the table is in the execution record; no CHANGED fact contradicts a
decided row; no unmapped hit.

### Phase 1: MagicTools' own client (rows RC1 to RC13, RC32)

Size: about 10 files, about 330 lines deleted, about 180 test lines added.

1. **Tests first.** In `internal/handler/recall_removal_test.go` (package
   `handler`, already isolated through `configtest.Isolate`): G2
   `TestMcplibOnlyInS4Files` and G3 `TestBootDoesNotRetune`, both by
   `go/parser` over the root's Go files. In `internal/handler`:
   `TestQueryComplianceVectorOffIsError`, `TestHealthReportHasNoHistoricalTrends`,
   `TestAnalyzeSystemLogsErrorHasNoHistoricalContext`,
   `TestSelfCheckHasNoSessionMemory`. In `cmd/mcp-server-magictools`:
   `TestPanicAuditWritesStderrAndLog`. In `internal/client`:
   `TestChildEnvironmentInheritsThenOverlays` (a neutral variable name, set
   with `t.Setenv`). Run them on the start tree; G2, G3 and the
   `query_compliance` test must fail there.
2. **`cmd/mcp-server-magictools/main.go`.** Delete the field (`:75`), the
   construction and wiring (`:386-395`), `Close` (`:353-355`), the priming and
   boot-snapshot goroutine (`:1235-1270`), the heartbeat ticker and case
   (`:1281-1283`, `:1301-1380`; keep the `cache metrics` case),
   `establishStreamingClient` and its call (`:1385-1411`), `panicAudit`'s step 3
   (`:1665-1686`) and its `app` parameter (update every caller), and
   `primeFromRecall` (`:1689-1750`). Keep the mcplib import for
   `NewStdioPipeline` (S4's R7).
3. **`cmd/mcp-server-magictools/main_test.go`.** Delete
   `TestPrimeFromRecallNoClient`.
4. **`internal/handler/handlers.go`.** Delete the `RecallClient` field and the
   mcplib import.
5. **`internal/handler/diagnostic_handlers.go`.** `query_compliance`: delete
   the fallback branch; the vector-off result is RC7's exact text; the
   vector-on note is RC8's. Delete the `get_health_report` and
   `analyze_system_logs` enrichments and the `session_memory` line.
6. **`internal/handler/diagnostic_selfcheck_helpers.go`.** Delete
   `selfCheckRecallPayload` and imports it alone used.
7. **`internal/handler/constants.go`.** Delete `sourceRecallFallbackBM25`,
   `sourceRecall`, `defaultRecallLimit`, and any constant left unused (lint
   decides). `internal/handler/removal0056_test.go`'s `sourceRecall` use
   becomes a string literal, or follows RC28's ruling.
8. **`internal/config/config.go`.** Delete `ResolveRecallURL`.
9. Gates (below), plants PL6 to PL15, commit.

Exit: no blocker; RC1 to RC13 and RC32 tested; G2, G3 and RC7's test seen red
on the start tree; plants PL6 to PL15 caught.

### Phase 2: recall as a sub-server, the service env, docs (rows RC14 to RC26, RC29, RC30, RC34)

Size: about 20 files, about 150 production lines and about 60 fixture lines
changed, about 15 doc lines, one new CHANGELOG.

*Amended 2026-12-30 (RC43, "Separate commits (Recommended)"; rows RC39 to
RC42 added).* Phase 2 is two commits. **Phase 2a** is step 9 alone (RC28's
fixture rename): its re-baseline of any search golden, with RC28's dated note,
its gates (the renamed files' packages only) and its commit. **Phase 2b** is
every other step below, on top of 2a. A golden that moves in 2b is RC19's
ranking change: 2b's execution record either shows every golden unchanged or
carries its own dated re-baseline note naming RC19, with the old and new
expected values. A golden that moves in 2b for any other reason is a
deviation: stop. G1 is written in 2b (step 1), not in 2a, because it fails on
production code until 2b's deletions.

1. **Tests first** *(Phase 2b)*. Add G1 `TestNoRecallInRoot` to
   `internal/handler/recall_removal_test.go`. It scans production files,
   templates, docs, scripts and `_test.go` files alike (RC28, "Rename all"),
   excluding the paths of Phase 0 step 2, `CHANGELOG.md` and the gate file
   itself, allowing exactly RC35's tokens. Add `TestChangelogNamesRecallRemoval`
   (RC27, RC30), `TestServiceEnvKeysExact`,
   `TestSnapshotDatabasesHoldOnlyOrchestrator`,
   `TestRenderDatabasesShowsOrchestratorOnly`,
   `TestPopulateDefaultTriggersReplacesSet` (it seeds the four old recall
   keys, RC20); amend `TestDeriveCategory`
   (`mcp-server-recall` → `plugin`). *2026-12-30:* also
   `TestBootReplacesStaleTriggers` (RC39), `TestPopulateDefaultTriggersConcurrent`
   (RC40), `TestStaleDerivationRehydrates` (RC41), and RC42's extension of
   `TestChangelogNamesRecallRemoval` (`service refresh` and `service
   reinstall` named; `service update` absent from the file). Run them on the
   start tree; each must fail there (G1 lists every remaining hit).
2. **Templates** (`internal/config/templates.go`): delete both recall entries
   with their headers (`:565-583`, `:891-909`), the commented `MCP_REC_URL`
   lines and descriptions (`:354`, `:404-405`, `:540`, `:680`, `:728-729`,
   `:866`), and socratic's second sentence (`:605`, `:931`).
3. **Dashboard and snapshot**: `dashboard_views_mid.go:93-177` keeps the
   MagicTools card only; `snapshot_helpers.go` drops `recallSess`,
   `fetchRecallDBMetrics` and the `databases.recall` key;
   `health_monitor.go:580-581` follows.
4. **Sync and routing** (`internal/client`): `sync_manager.go:215-216` deleted
   (10 s for all); `constants.go` drops `serverRecall`, `synonymRecall`, and
   renames `phraseRecallMemory` to a "store memory" constant; `sync_helpers.go`
   per RC18 and RC19. *2026-12-30 (RC41):* `hydratorVersion` becomes
   `hydrated:v4` (`sync_helpers.go:321`), and `compositeSyncHash`
   (`sync_save_helpers.go:270-279`) folds in a derivation version constant, so
   each stored tool re-indexes and re-hydrates once; LLM-hydrated fields are
   kept.
5. **Triggers** (`internal/db`): `badger.go` drops the four recall defaults and
   `PopulateDefaultTriggers` deletes non-default `trigger:` keys in its
   transaction (RC20); `constants.go` drops `serverRecall`. *2026-12-30:* that
   transaction runs through `UpdateWithRetry`, not `s.update` (RC40); and
   `executeBootSequence` (`cmd/mcp-server-magictools/main.go`) calls
   `PopulateDefaultTriggers` before the per-server syncs, keeping the
   global-sync call (RC39).
6. **Schema examples and comments**: `inventory.go:25`, `:192`, `:232` (RC21);
   `proxy_handlers.go:46`, `main.go:1461-1462`, `boot_spans.go:9` (RC22).
7. **Service env** (`cmd/mcp-server-magictools`): `service.go:271-272`,
   `:325`, `:332`, `:666-670`; `service_definition.go:37-38`;
   `service_refresh.go:212`, `:219`; `service_task_definition.go:48`, `:75-76`;
   `serve.go:46`. Fixtures per RC25.
8. **RC27** (docs only): no code. The CHANGELOG entry, guide sentence and
   operator checklist below carry it. *2026-12-30 (RC42):* so does the
   operator step before `update` (`service refresh` with `MCP_REC_URL` unset,
   or `service reinstall` after it); no record or doc names `service update`.
9. **Fixture rename (RC28, "Rename all")** *(Phase 2a, its own commit before
   every other step of this phase; RC43)*. Rename every test fixture that
   uses `recall` as a server name to the neutral name fixed in Phase 0, in the
   ~~18~~ 19 test files of the Files list (about 150 lines; *2026-12-30:*
   0057 Phase 3's `internal/db/vectorsearch0057_test.go` added, its
   `recall:get_metrics` URN taking the neutral name, RC28). Run each file's tests
   before and after. A search golden whose expected order or score changes
   (`search_golden_test.go`, `search_integration_test.go`,
   `search_domain_test.go`, `domain_visibility_test.go`,
   `embedding_text_test.go`, `snapshot_search_test.go`) is re-baselined with a
   dated entry in the execution record: the old and new expected values, and
   why (the name's text fed the ranking; no behaviour changed). A golden that
   changes for any other reason is a deviation: stop. `proxy_handlers_test.go`
   and `removal0056_test.go` are also edited by 0057: the later lander
   rebases.
10. **Docs**: the five guide lines of RC29; root `CHANGELOG.md` per RC30 (text
    below; ~~the file starts at `v1.7.1`~~ *2026-12-30:* the file is 0057
    Phase 3's, and this step adds the `### Removed` subsection inside its
    `## Unreleased`).
11. **Records**: dated notes on 0056 MADR row D25 and its scope line `:24`,
    and on 0025 MADR's `self_check` row and C5/C6 (RC34); this PLAN's execution
    record; `docs/README.md` rows for 0062, 0061 and 0053.
12. Gates, plants PL1 to PL5 and PL16 to PL24, commit. *2026-12-30:* plus
    PL25 to PL29; Phase 2a commits first (step 9), Phase 2b here (RC43).

Exit: no blocker; RC14 to RC30 and RC34 tested; the step-1 tests
seen red on the start tree; plants caught. *2026-12-30:* also RC39 to RC42
tested and RC43's commit order shown in the execution record.

## Files

| Phase | Files |
| :--- | :--- |
| 1 | `cmd/mcp-server-magictools/main.go`, `main_test.go`, a test file for `panicAudit`; `internal/handler/handlers.go`, `diagnostic_handlers.go`, `diagnostic_selfcheck_helpers.go`, `constants.go`, `removal0056_test.go`, `recall_removal_test.go` (new), a test file for the four handler rows; `internal/config/config.go`; `internal/client` test file for RC13; *2026-12-30 (Deviation 1, RC12):* `internal/handler/io_helpers.go` |
| 2 | `internal/config/templates.go`; `cmd/mcp-server-magictools/dashboard_views_mid.go`, `service.go`, `service_definition.go`, `service_refresh.go`, `service_task_definition.go`, `serve.go`, `main.go` (comment), `service_task_definition_test.go`, `service_task_phase3_test.go`, `service_hardening_test.go`; `internal/client/snapshot_helpers.go`, `health_monitor.go`, `sync_manager.go`, `constants.go`, `sync_helpers.go`, `sync_helpers_test.go`; `internal/db/badger.go`, `constants.go`, a trigger test file; `internal/handler/inventory.go`, `proxy_handlers.go` (comment), `recall_removal_test.go`; `internal/telemetry/boot_spans.go`; RC28's renamed fixture files (the 18 test files that name a recall server at `5fa32a3`, Phase 0 step 7 re-lists them): `cmd/mcp-server-magictools/dashboard_render_test.go`, `main_test.go`, `service_hardening_test.go`; `internal/client/reap_hazard_test.go`, `reap_helpers_test.go`, `reap_rules_test.go`, `snapshot_search_test.go`, `sync_helpers_test.go`; `internal/db/domain_visibility_test.go`, `embedding_text_test.go`, `search_domain_test.go`, `search_golden_test.go`, `search_integration_test.go`, `vectorsearch0057_test.go` (*2026-12-30:* added by 0057 Phase 3, which lands first; RC28's 19th file); `internal/handler/diagnostic_handlers_test.go`, `proxy_handlers_test.go` (also 0057's), `proxy_helpers_test.go`, `proxy_service_resolve_test.go`, `removal0056_test.go` (also 0057's); `docs/guides/configuration.md`, `mcp-tools.md`, `cli-reference.md`, `services-and-transports.md`, `getting-started.md`; `CHANGELOG.md` ~~(new)~~ (*2026-12-30:* created by 0057 Phase 3; edited here, RC30); `docs/decisions/0056-MADR-…`, `0025-MADR-…`, this PLAN; `docs/README.md`. *2026-12-30 (RC39 to RC41):* also `internal/client/sync_save_helpers.go` (`compositeSyncHash`), a test file in `internal/client` for RC41, a test file in `cmd/mcp-server-magictools` for RC39, and the trigger test file in `internal/db` for RC40. Phase 2a (RC43) touches only RC28's renamed fixture files and this PLAN |

A file outside this list is a deviation: stop, amend, re-approve.

## Row-to-test map

| Row | Test or gate | Red first on the start tree | Plant |
| :--- | :--- | :--- | :--- |
| RC1 | G2 `TestMcplibOnlyInS4Files`; G1 | G2 yes | PL6, PL7 |
| RC2, RC4, RC5, RC8, RC12, RC14, RC15, RC17, RC21, RC22, RC23 | G1 `TestNoRecallInRoot` | yes (Phase 2) | PL1, PL2, PL5 |
| RC3 | G3 `TestBootDoesNotRetune` | yes | PL8 |
| RC6 | `TestPanicAuditWritesStderrAndLog` | no (kept behaviour) | PL9 |
| RC7 | `TestQueryComplianceVectorOffIsError` | yes | PL10 |
| RC9 | `TestHealthReportHasNoHistoricalTrends` | no (needs a live client) | PL11 |
| RC10 | `TestAnalyzeSystemLogsErrorHasNoHistoricalContext` | no (needs a live client) | PL12 |
| RC11 | `TestSelfCheckHasNoSessionMemory` | no (needs a live client) | PL13 |
| RC13, RC24 | `TestChildEnvironmentInheritsThenOverlays` | no (kept behaviour) | PL14, PL15 |
| RC16 | `TestSnapshotDatabasesHoldOnlyOrchestrator`; `TestRenderDatabasesShowsOrchestratorOnly` | yes | PL16, PL17 |
| RC18 | `TestDeriveCategory` (amended) | yes | PL18 |
| RC19 | `TestGenerateNegativeTriggers`; G1 | G1 yes | PL19 |
| RC20 | `TestPopulateDefaultTriggersReplacesSet` | yes | PL20 |
| RC25, RC26 | `TestServiceEnvKeysExact`; the existing unlisted-key refusal test | yes | PL21 |
| RC27 | `TestChangelogNamesRecallRemoval`; G1 over `docs/guides/` | yes (~~no CHANGELOG at the start head~~ *2026-12-30:* 0057 Phase 3's CHANGELOG has no `### Removed` under `## Unreleased` at the start head) | PL22, PL5 |
| RC28 | G1's test-file rule (test files held to the production rule) | yes | PL4, PL24 |
| RC29 | G1 over `docs/guides/` | yes | PL5 |
| RC30 | `TestChangelogNamesRecallRemoval`; `make markdownlint` | yes | PL22, PL23 |
| RC31 | `go mod tidy -diff` empty | n/a | none |
| RC32 | G2 | yes | PL6 |
| RC33 | Phase 0 step 6 | n/a | none |
| RC34 | `make check-records` | n/a | none |
| RC35 | G1's allowlist | n/a | PL3 |
| RC39 | `TestBootReplacesStaleTriggers` | yes (boot does not seed at the start head) | PL25 |
| RC40 | `TestPopulateDefaultTriggersConcurrent` (`-race -count=50`, `GOMAXPROCS=2`) | yes (the stale key stays at the start head) | PL26 |
| RC41 | `TestStaleDerivationRehydrates` | yes | PL27, PL28 |
| RC42 | `TestChangelogNamesRecallRemoval` (extended) | yes | PL29 |
| RC43 | the execution record: Phase 2a's commit before Phase 2b's, each with its own golden run and re-baseline note or none | n/a | none (a commit-order row) |

## Plants

Each plant is applied to a scratch copy, never the tree, listed in
`scripts/plants/0062-recall-removal.json` for go-shared's `plant.py`, and run
as the coordinator's standing plant-run ruling routes it at the time. Each
must make its named test fail; the failing line goes in the execution record.

| ID | Change in the scratch copy | Must fail |
| :--- | :--- | :--- |
| PL1 | add `# MCP_REC_URL: http://localhost:47669/api` to `templates.go` | G1, naming `templates.go` |
| PL2 | add a `// recall` comment to `diagnostic_handlers.go` | G1 |
| PL3 | add "recall client" to a comment in `internal/vector/store.go` | G1 (the allowlist is token-exact, not per file) |
| PL4 | add the string `"MCP_REC_URL"` to a `_test.go` file | G1 |
| PL24 | add a fixture server named `recall` to `internal/db/search_golden_test.go` | G1 (a test file held to the production rule) |
| PL5 | add "Recall" to `docs/guides/configuration.md` | G1 |
| PL6 | re-add an mcplib import to `handlers.go` | G2, naming `handlers.go` |
| PL7 | add `var _ = mcplib.NewRecallClient` to `main.go` (an allowed importer) | G2 (a Recall API name in an allowed file) |
| PL8 | add `cfg.LRULimit = 1` to a non-test file in `cmd/mcp-server-magictools` | G3 |
| PL9 | delete `panicAudit`'s stderr write | `TestPanicAuditWritesStderrAndLog` |
| PL10 | restore "and Recall Unreachable" in the vector-off text | `TestQueryComplianceVectorOffIsError` |
| PL11 | set `report["historical_trends"]` unconditionally | `TestHealthReportHasNoHistoricalTrends` |
| PL12 | append a "Historical Context" line for every `ERROR` call | `TestAnalyzeSystemLogsErrorHasNoHistoricalContext` |
| PL13 | set `payload["session_memory"]` unconditionally | `TestSelfCheckHasNoSessionMemory` |
| PL14 | start the child environment from an empty list instead of `os.Environ()` | `TestChildEnvironmentInheritsThenOverlays` |
| PL15 | skip the `servers[].env` overlay | `TestChildEnvironmentInheritsThenOverlays` |
| PL16 | re-add a second child key under `databases` in `buildBaseSnapshot` | `TestSnapshotDatabasesHoldOnlyOrchestrator` |
| PL17 | render a second database card | `TestRenderDatabasesShowsOrchestratorOnly` |
| PL18 | restore the name clause in `deriveCategory` | `TestDeriveCategory` |
| PL19 | drop one phrase from an exclusion list | `TestGenerateNegativeTriggers` |
| PL20 | remove the delete step from `PopulateDefaultTriggers` | `TestPopulateDefaultTriggersReplacesSet` |
| PL21 | re-add `MCP_REC_URL` to `serviceEnvKeys` | `TestServiceEnvKeysExact` |
| PL22 | delete the `MCP_REC_URL` / `servers[].env` sentence from `CHANGELOG.md` | `TestChangelogNamesRecallRemoval` |
| PL23 | ~~delete the `## v1.7.1` heading from `CHANGELOG.md`~~ *2026-12-30 (RC30, amended):* insert a `## v1.7.1` heading after `## Unreleased`'s other subsections and before `### Removed`, so the entry sits under a released version | `TestChangelogNamesRecallRemoval` |
| PL25 | *2026-12-30 (RC39):* remove the `PopulateDefaultTriggers` call from `executeBootSequence` | `TestBootReplacesStaleTriggers` |
| PL26 | *2026-12-30 (RC40):* run the replacement through `s.update` instead of `UpdateWithRetry` | `TestPopulateDefaultTriggersConcurrent` (one run returns `ErrConflict`, or the stale key survives) |
| PL27 | *2026-12-30 (RC41):* leave the derivation version out of `compositeSyncHash` | `TestStaleDerivationRehydrates` |
| PL28 | *2026-12-30 (RC41):* leave `hydratorVersion` at `hydrated:v3` | `TestStaleDerivationRehydrates` |
| PL29 | *2026-12-30 (RC42):* write "upgrade with `service update`" into the `### Removed` entry | `TestChangelogNamesRecallRemoval` |

## Verification

### Phase gates (one host each run)

Per the owner's ruling of 2026-12-20 (coordinator `fleet/rulings.md`, "Full
host runs before pushes"): "not every single commit requires that, use that
sparingly before pushes". A phase gates on one host that `pick-host` chooses;
the record names the host by its role ("this macOS machine", "the Linux
machine", "the Windows laptop"), never by name.

1. `gofmt -l` on the changed Go files (empty), and `golangci-lint run` with the
   repository's `.golangci.yml` and pinned version over the changed packages.
   The repository defines no pre-add wrapper.
2. `go build ./...` and `go vet` on the changed packages.
3. The changed packages' tests through
   `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any
   --no-wsl -- go test <packages>`, output redirected to a file and the exit
   status captured before any filter. Phase 1: `./cmd/mcp-server-magictools
   ./internal/handler ./internal/config ./internal/client`. Phase 2: the same
   plus `./internal/db ./internal/telemetry`.
4. `-race` on the same packages through `run-on-host --need linux --no-wsl
   --race -- go test -race <packages>`. No new test waits on goroutines or
   timers; one that is added repeats under `GOMAXPROCS=2 go test -race
   -count=50` on this macOS machine before the commit. *2026-12-30:* RC40's
   `TestPopulateDefaultTriggersConcurrent` is such a test: it repeats there
   through `~/.agents/skills/available-dev-hosts/scripts/run-heavy`, and on
   the Linux machine in the pre-push run.
5. `internal/configtest`'s `TestEveryReachingPackageIsolates` passes. No new
   test package is planned; a new one follows 0056's rule (a `TestMain` through
   `configtest.Isolate` and `Finish` wherever that test requires one).
6. The phase's plants, as above.
7. `go mod tidy -diff` empty (RC31).
8. `make check-records` and `make markdownlint`.

### Before the push (the coordinator, once, over everything outgoing)

* The suite on the three hosts (this macOS machine, the Linux machine, the
  native Windows laptop) and the Linux race run, one heavy run per host at a
  time, through `run-on-host` (never WSL).
* The local smoke gate as `CLAUDE.md` requires it at that time; the PT1
  dispatch smokes before the next tag (0056 ruling "Merge; PT1 before next tag
  (Recommended)").
* The pre-push disclosure guard over the outgoing commits.
* A tag, and a push that triggers a release, each need the owner's word in
  that turn.

## CHANGELOG

*Amended 2026-12-30 (RC30; the re-ground below; landing order, 0053 record pass 3).* 0057 Phase 3 lands first and
creates the root `CHANGELOG.md`. As it leaves the file, its headings are `# Changelog`, `## Unreleased`,
`### Changed` and `### Breaking changes`, with no version heading. This record adds its entry as a `### Removed`
subsection at the end of `## Unreleased`, after 0057's subsections, with the same bullets as below, and adds no
`## v1.7.1` heading. The file then reads, with 0057's entries elided:

```markdown
# Changelog

## Unreleased

### Changed

(0057 Phase 3's entries, unchanged)

### Breaking changes

(0057 Phase 3's entries, unchanged)

### Removed

(the six bullets below, unchanged)
```

~~Root `CHANGELOG.md`, new (RC30), starting at `v1.7.1`:~~ The bullets, as first drafted (2026-12-27); the `# Changelog`
and `## Unreleased` lines and the `## v1.7.1` heading in this block are superseded by the block above:

```markdown
# Changelog

## Unreleased

### Removed

- Recall integration (0062). MagicTools no longer connects to mcp-server-recall,
  reads `MCP_REC_URL`, or writes boot snapshots, heartbeats or crash records to it.
- `query_compliance` with vector search off returns an error instead of a
  keyword answer from Recall.
- `get_health_report` loses `historical_trends`; `analyze_system_logs` loses its
  Recall history line; `self_check` loses `session_memory`.
- `TokenSpendThresh` and `LRULimit` are no longer tuned at boot.
- New `servers.yaml` templates have no `recall` entry and no `MCP_REC_URL`
  examples; the dashboard has no Recall card; a server named `recall` gets no
  special connect timeout, category or routing.
- Service definitions no longer carry `MCP_REC_URL`, and `serve` refuses
  `--service-env MCP_REC_URL=`. Run `service refresh` after replacing the
  binary by hand. brainstorm, go-modernizer, socratic-thinker, magicdev and
  evolve-plan read `MCP_REC_URL` themselves: set it in each one's
  `servers[].env`. Recall itself can be added as an ordinary server entry.

## v1.7.1
```

RC27 (docs only, ruled 2026-12-27) is this entry, RC29's guide sentence and the
operator checklist below; no code carries it.

*Amended 2026-12-30 (RC42, "Operator step, docs only (Recommended)").* The last
bullet's sentence "Run `service refresh` after replacing the binary by hand."
is replaced, in the file Phase 2b writes, by: "`update` does not refresh the
service definition: before `update`, run `service refresh` from a shell with
`MCP_REC_URL` unset, or run `service reinstall` after it." The entry names no
`service update` command (PL29).

## Rollout

**Operator checklist** (the owner, per host, before installing the release
that carries 0062):

- [ ] For each of brainstorm, go-modernizer, socratic-thinker, magicdev and
  evolve-plan that should reach recall, set `servers[].env.MCP_REC_URL` in
  `servers.yaml`.
- [ ] If recall should keep running under MagicTools, keep or add an ordinary
  `recall` entry.
- [ ] ~~Upgrade with `service update` (it refreshes the definition); after a
  manual binary swap, run `service refresh`.~~ *2026-12-30 (RC42):* before
  `update`, run `service refresh` from a shell with `MCP_REC_URL` unset, so
  the definition no longer carries it; or run `service reinstall` after
  `update`. After a manual binary swap, run `service refresh`.

## Rollback

Revert the phase commits. The old `PopulateDefaultTriggers`
re-seeds its recall triggers ~~at the next boot~~ *(2026-12-30, RC39: at the
next global sync; the old binary does not seed at boot)*; *(2026-12-30, RC41:
records stamped `hydrated:v4` do not match the old `hydrated:v3`, so each tool
re-hydrates once more under the old binary)*; a service definition regains
`MCP_REC_URL` at its next `refresh` from a shell that sets it; recall's stored
data is untouched; no `servers.yaml` is rewritten either way.

## Completion Criteria

* MADR accepted (RC27 and RC28 ruled 2026-12-27; RC39 to RC43 ruled 2026-12-30); no blocker; every decided row's test
  exists and passes; the red-first tests failed on their start tree; every
  plant caught; phase gates exit 0; `go.mod` and `go.sum` unchanged.
* The pre-push run passes before the push.
* The operator checklist is ticked by the owner.

## Owner rulings, 2026-12-27

* RC27, "Docs only (Recommended)": CHANGELOG entry, guide sentence, operator
  checklist; no code.
* RC28, "Rename all" (not the recommended option): every recall fixture name
  renamed (18 test files, about 150 lines; *2026-12-30:* 19 with 0057 Phase
  3's `vectorsearch0057_test.go`); G1 holds test files to the
  production rule; search goldens re-baselined with a dated note if they
  change; `proxy_handlers_test.go` (and `removal0056_test.go`) shared with
  0057: the later lander rebases. Phase 2 steps 1 and 9, the Files list, plant
  PL24 and the row map carry it.
* "Accept both (Recommended)": the stored trigger set is replaced on upgrade
  (RC20, PL20); the root `CHANGELOG.md` starts at `v1.7.1` (RC30, PL22, PL23).
  *(Note, 2026-12-30: 0057 Phase 3 creates the file first, so RC30's "created
  first" branch applies: a `### Removed` subsection in its `## Unreleased`, no
  `## v1.7.1` heading; PL23 amended.)*

## Owner rulings, 2026-12-30 (the missing-case record review)

Verbatim, each mapped in the MADR's record pass 2:

* C62-1, "Seed at boot (Recommended)": RC39; Phase 2 steps 1 and 5; PL25.
* C62-2, "Retry like other sweeps (Recommended)": RC40; Phase 2 steps 1 and 5;
  PL26; the repeat-race run.
* C62-3, "Version the derivation (Recommended)": RC41; Phase 2 steps 1 and 4;
  PL27, PL28.
* C62-4, "Operator step, docs only (Recommended)": RC42; Phase 0 step 4; Phase
  2 steps 1 and 8; the CHANGELOG section; the Rollout checklist; PL29.
* C62-5, "Separate commits (Recommended)": RC43; Phase 2 split into 2a (step 9)
  and 2b.

## Execution record

~~Not started.~~ *2026-12-30:* the owner approved this PLAN, verbatim: "Approve, build now (Recommended)" (build
phase by phase, red-first, in a scratch clone; 0057 Phase 3 is not on `main` yet, and this record re-grounds when it
lands). Built on branch `r0062` from `main` at `51aeee5`. The phase entries follow the re-ground below.

### Re-ground, 2026-12-30 (read-only; not Phase 0)

Read at `main` `0b8e7c0` against `5fa32a3`, before any phase, for the S4 records work ("Start s4.", owner,
2026-12-30). No decided row changes; amendments are proposed for the owner. Phase 0 still runs at its own start head.

**Method.** Each of 97 cited ranges in the MADR's Inventory and rows was mapped from `5fa32a3` to `HEAD` by a
line-level diff (`git show`, Python `difflib`; the scratch tool was checked against five known answers and seen failing
on a planted copy). Phase 0 step 2's search was run at both commits with its exclusions and compared per file.
`cmd/mcp-server-magictools/` has no change since `5fa32a3`.

**Result.** 91 held, 5 moved, 1 changed, 0 gone.

| Old citation (`5fa32a3`) | At `0b8e7c0` | Effect |
| :--- | :--- | :--- |
| `internal/config/config.go:32-39` (`ResolveRecallURL`) | moved: `:34-41` | Phase 1 step 8 reads `:34-41` |
| `internal/db/badger.go:2339-2342` (the four recall triggers) | moved: `:2340-2343` | Phase 2 step 5 |
| `badger.go:2297-2381` (`PopulateDefaultTriggers`) | moved: `:2298-2382` | Phase 2 step 5 |
| `badger.go:2283` (`SaveTrigger`) | moved: `:2284` | Phase 0 step 5 |
| `badger.go:2410-2448` (`AnalyzeIntent`) | changed: `:2413-2457`. 0057 D29 orders matched servers by distinct keywords matched, descending, then name | a store still holding the four old recall triggers ranks `recall` first for a message that matches several of them; RC20's replacement of the stored set removes them. No row contradicted |
| `internal/handler/proxy_handlers.go:46` (comment) | moved: `:55` | Phase 2 step 6 |
| every other citation | held (`main.go`, `handlers.go`, `diagnostic_handlers.go`, `templates.go`, the service files, the dashboard card, the client and db files, the docs and the fixtures) | none |
| Phase 0 step 2's search | 54 files, 324 lines at both commits, identical per file | no unmapped hit on `main` |
| Root `CHANGELOG.md` (RC30) | still absent on `main` | RC30's "this record creates one" holds on `main` today |

**Found against the landing order.** 0057 Phase 3 (scratch branch `m0057-p3`, not on `main`) lands before S4 and
may land before this record:

* It creates the root `CHANGELOG.md` with `## Unreleased`, `### Changed` and `### Breaking changes`, and no
  `## v1.7.1` heading. RC30 then adds this record's entry there, but `TestChangelogNamesRecallRemoval`'s assertion of
  a `## v1.7.1` heading after `## Unreleased`, and plant PL23, assume the file this record would create.
* It adds `internal/db/vectorsearch0057_test.go`, which names `recall:get_metrics` as a fixture URN three times
  (`:47`, `:49`, `:63` on that branch). That file is not in RC28's 18-file list: Phase 0 step 7 stops on it as written,
  and G1's test-file rule fails on it. Its other new hit, `searchRecallK` in `search_tools_helpers.go:39`, is RC35's
  allowed token.
* It edits `handlers.go`, `main.go`, `inventory.go`, `proxy_handlers.go`, `internal/config/config.go` and
  `internal/vector/store.go` (RC33's shared files; RC35's allowlist file); none of its edits touches a recall line, but
  line numbers move.

**Stale text.** The Decision Drivers say S4 "waits on CS3's fleet tags and go-mcp-lib v0.2.2". No `v0.2.2` exists:
go-mcp-lib has `v0.2.0` and `v0.2.1`, and its next release is `v0.3.0` (0029, pending).

**Dashboard ruling (2026-12-30).** [0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md)
(`proposed`): dashboards are refactored onto CSSA channels with no compatibility. RC16's deletion of the Recall card
is consistent with it (0063 DB6). Its tests `TestSnapshotDatabasesHoldOnlyOrchestrator` and
`TestRenderDatabasesShowsOrchestratorOnly` pin a snapshot key and a view that the refactor replaces; how long they
live is 0063's open row O7.

**Proposed amendments (for the owner; none applied).**

1. RC30 and `TestChangelogNamesRecallRemoval`: if 0057 Phase 3's `CHANGELOG.md` exists first, assert only the
   `### Removed` entry under `## Unreleased`, and drop or reword PL23.
2. RC28 and the Files list: add `internal/db/vectorsearch0057_test.go` (rename `recall:get_metrics`), or exempt it,
   once 0057 Phase 3 lands.
3. Correct the five moved lines above, and the "go-mcp-lib v0.2.2" driver.
4. RC16: note 0063's ruling beside the two dashboard tests.

**Disposition, 2026-12-30 (record pass).** Applied from this re-ground, each with a dated note: item 1, RC30, its test
and PL23 follow 0057 Phase 3's `CHANGELOG.md` (MADR RC30; Phase 0 step 5; Phase 2 step 10; the Files list; the row
map; the CHANGELOG section); item 2, `internal/db/vectorsearch0057_test.go` joins RC28 (MADR RC28; Phase 2 step 9; the
Files list); item 3's driver, "go-mcp-lib v0.2.2" reads `v0.3.0` (MADR Decision Drivers and the third option), re-read
against go-mcp-lib's tags (`v0.1.0`, `v0.2.0`, `v0.2.1`), `fleet/go.mod:8` (`v0.2.0`) and the owner's 2026-12-30 ruling
on 0053 R14. Not applied: item 3's five moved lines, which Phase 0 corrects at its own start head after 0057 Phase 3
lands; item 4, left to 0063's O7. The landing order is 0057 Phase 3, then this record, then S4's code phases, then a
re-ground (0053 record pass 3).

Ruled, 2026-12-30, the owner, verbatim: "Delete it, add the file (Recommended)". `sliceAnyOrWarn` is deleted under
RC12 ("any constant or helper" RC7 to RC11 leave unused) and `internal/handler/io_helpers.go` is in Phase 1's Files
list. After the deletion golangci-lint over the four packages exits 0 for darwin, windows and linux (the last two
with `CGO_ENABLED=0`).

### Deviation 2, ruling (2026-12-30)

The owner, 2026-12-30, verbatim: "why can't we remove them and clean the code up". The coordinator's reading,
recorded as the ruling: **no recall-named inputs in tests at all**. G1 keeps its single exemption (the gate's own
file). The upgrade rows prove their mechanisms with neutral stale inputs: RC39 (boot seeding replaces any stale
trigger set) uses made-up stale trigger keys; RC41 (the derivation version re-derives every stored tool) uses a
neutral stale stored record; RC18's server-name derivation and RC20 use neutral names. Where a row's mechanism is
recall-specific (code that special-cases a recall name, which the removal deletes), the row asserts the special case
is gone with neutral inputs, and G1 proves no recall text remains.

### Phase 0, pass 1 (2026-12-30)

Read-only, at `main` `51aeee5`, in a scratch clone on branch `r0062`. The hooks path resolves to the global hooks
directory.

1. **Citations.** Between the re-ground's head `0b8e7c0` and `51aeee5` no Go file, template or fixture changed: the
   only non-record changes are `README.md`, `docs/guides/cli-reference.md` and `docs/guides/platform-installation.md`
   (`git diff --stat 0b8e7c0 51aeee5`). The re-ground's table therefore stands for every code citation (91 held, 5
   moved, 1 changed), and the five moved lines were re-read here: `internal/config/config.go:34-41`
   (`ResolveRecallURL`), `internal/db/badger.go:2340-2343` (the four recall triggers), `:2298-2382`
   (`PopulateDefaultTriggers`), `:2284` (`SaveTrigger`), `internal/handler/proxy_handlers.go:55` (the comment). One
   more MOVED: `docs/guides/cli-reference.md:136` (RC29) is now `:162`, text unchanged ("omits service binds, Recall
   and Socratic endpoints").
2. **Search.** Phase 0 step 2's `git grep`, exit 0, 324 lines in 54 files, identical to the re-ground's count; every
   hit maps to a row (the re-ground's mapping, plus `cli-reference.md:162` to RC29). No unmapped hit.
3. **mcplib.** `handlers.go` imports mcplib for `RecallClient` only (`:23`, `:45`). Root importers: `main.go`,
   `handlers.go`, `diagnostic_handlers.go`, `internal/client/sync_save_helpers.go`, `internal/logging/buffer.go`,
   `internal/util/io_test.go`. HELD.
4. **Upgrade path and RC39 to RC41 facts.** `update_service.go:128-129` still says the reconcile "does not spawn service
   refresh"; `service refresh` and `service reinstall` are listed at `cli-reference.md:113-126`. `PopulateDefaultTriggers`
   has one caller (`internal/client/sync_manager.go:81`); `executeBootSequence` (`main.go:1413`) does not call it; its
   write runs through `s.update` (`badger.go:2369`); `UpdateWithRetry` exists (`:607`). `hydratorVersion` is
   `hydrated:v3` (`sync_helpers.go:321`); `compositeSyncHash` hashes `SchemaHash` only (`sync_save_helpers.go:270-279`).
   All HELD.
5. **SaveTrigger and CHANGELOG.** `SaveTrigger` has no production caller (callers are tests only). HELD. **CHANGED
   against step 5 as amended:** there is no root `CHANGELOG.md` at `51aeee5`, because 0057 Phase 3 (branch `m0057-p3`)
   is not on `main`. The owner's approval of 2026-12-30 directs this build onto `main` as it is, with a re-ground when
   0057 Phase 3 lands; RC30's "this record creates one" branch therefore applies here (no `## v1.7.1` heading, so the
   file matches the amended `TestChangelogNamesRecallRemoval` and PL23), and the rebase onto 0057 Phase 3 merges the
   two new files (an add/add conflict, resolved by moving this record's `### Removed` subsection after 0057's
   subsections inside its `## Unreleased`).
6. **Overlap with 0057 Phase 3** (`m0057-p3` at `4e26783`, plus its working copy of 2026-12-30): it changes
   `cmd/mcp-server-magictools/main.go`, `internal/handler/handlers.go`, `inventory.go`, `proxy_handlers.go`,
   `internal/config/config.go`, `docs/guides/configuration.md` and `CHANGELOG.md` (new), all files this record edits;
   none of its hunks touches a recall line (`git diff 0b8e7c0 -G` over its Go files, the CHANGELOG and the guides shows
   recall text only in `search_fusion_helpers.go` and `search_tools_helpers.go`, both `searchRecallK`, RC35's allowed
   token, and in its new `internal/db/vectorsearch0057_test.go`). That test reads `goldenSearchTools()` from
   `search_golden_test.go`, whose `recall:get_metrics` fixture RC28 renames, and names `recall:get_metrics` itself
   three times: after the rebase it must take the neutral name in the same change, or it fails (no vector for the old
   URN) and G1 fails on it. `proxy_handlers_test.go` and `removal0056_test.go` are not touched by 0057 Phase 3's diff
   from `0b8e7c0`.
7. **Fixture name and test files.** The neutral name is `atlas`: it matches no `deriveCategory` rule, contains
   neither "recall" nor "memory", is no synonym key, and occurs nowhere in the tree (`git grep -n -i -w atlas`, empty;
   control `git grep -c -w module -- go.mod` printed 1). `git grep -c -i recall -- '*_test.go'` lists exactly the 18
   files of the Files list (`vectorsearch0057_test.go` is not on `main`).

Exit: met. No CHANGED fact contradicts a decided row (step 5's is the landing order the owner's approval names); no
unmapped hit.

### Phase 1, pass 1 (2026-12-30)

Built in the scratch clone on `r0062` (start head `51aeee5`); **not committed**: one gate fails on a file outside
this phase's Files list (Deviation 1 below), and the phase waits for the owner's ruling.

**Tests first, run on the start tree** (`go test -count=1 -run '<the eight tests>'` per package, this macOS machine):

| Test (row) | File | Start tree | Changed tree |
| :--- | :--- | :--- | :--- |
| G2 `TestMcplibOnlyInS4Files` (RC1, RC32) | `internal/handler/recall_removal_test.go` | FAIL: `main.go: uses mcplib.NewRecallClient`, `uses mcplib.RecallClient` (x2), `handlers.go: imports github.com/maccavelli/mcplib, and it is not one of S4's files` | ok |
| G3 `TestBootDoesNotRetune` (RC3) | same | FAIL: `main.go: assigns .LRULimit`, `assigns .TokenSpendThresh` | ok |
| `TestQueryComplianceVectorOffIsError` (RC7) | `internal/handler/diagnostics0062_test.go` | FAIL: text "Vector Intelligence Offline and Recall Unreachable. …" | ok |
| `TestHealthReportHasNoHistoricalTrends` (RC9) | same | pass (needs a live client; PL11 proves it) | ok |
| `TestAnalyzeSystemLogsErrorHasNoHistoricalContext` (RC10) | same | pass (needs a live client; PL12) | ok |
| `TestSelfCheckHasNoSessionMemory` (RC11) | same | pass (needs a live client; PL13) | ok |
| `TestChildEnvironmentInheritsThenOverlays` (RC13, RC24) | `internal/client/childenv0062_test.go` | pass (kept behaviour; PL14, PL15) | ok |
| `TestPanicAuditWritesStderrAndLog` (RC6) | `cmd/mcp-server-magictools/panicaudit0062_test.go` | does not compile: `not enough arguments in call to panicAudit` (written against RC6's signature without `app`; kept behaviour, PL9 proves it) | ok |

G2 holds each S4 file to the mcplib names its row uses (`NewStdioPipeline`; `RegisterDiagnosticTool`;
`IsOptionalTelemetryField`; `NewLogBuffer`; the four `io_test.go` helpers), which is how PL7 (a Recall API name in an
allowed file) fails it. No new test waits on a goroutine or a timer, so no repeat-race run is owed in this phase.

**Changes.** `main.go`: the `recallClient` field, its construction and handler wiring, its `Close`, the priming and
boot-snapshot goroutine, the heartbeat ticker and case (the 30 s `cache metrics` case kept), the connect loop and
`establishStreamingClient`, `panicAudit`'s step 3 and its `app` parameter (nine callers), and `primeFromRecall`;
the mcplib import stays for `NewStdioPipeline`. `main_test.go`: `TestPrimeFromRecallNoClient` deleted.
`handlers.go`: the field and the mcplib import. `diagnostic_handlers.go`: RC7's text, RC8's note, the
`get_health_report` and `analyze_system_logs` enrichments, the `session_memory` line. `diagnostic_selfcheck_helpers.go`:
`selfCheckRecallPayload` and its `context` and `encoding/json` imports. `constants.go`: `sourceRecallFallbackBM25`,
`sourceRecall`, `defaultRecallLimit`, and `keyNamespace`, `keyLimit`, `namespaceServerStatus`, which RC9 to RC11
left unused. `removal0056_test.go`: `sourceRecall` becomes the literal `"recall"` (step 7; Phase 2a renames it).
`config.go`: `ResolveRecallURL`. Plants: `scripts/plants/0062-recall-removal.json`, PL6 to PL15.

**Gates (this macOS machine).** `go build ./...` and `go vet` on the four packages: exit 0. `gofmt -l` on the twelve
changed Go files: empty. `go mod tidy -diff`: exit 0, empty (RC31). golangci-lint v2 with `.golangci.yml` over
`./cmd/mcp-server-magictools/... ./internal/handler/... ./internal/config/... ./internal/client/...`, for darwin,
and for windows and linux with `CGO_ENABLED=0`: exit 1 on each, one finding, the same on all three:
`internal/handler/io_helpers.go:47:6: func sliceAnyOrWarn is unused (unused)`. Its only callers were the RC9 and RC11
code this phase deletes. That is Deviation 1.

**Plants** (go-shared `scripts/plant.py` at `6597b8c`, `--repo` the scratch clone, this macOS machine): first run
exit 1, 9 of 10 caught. PL15 (the `servers[].env` overlay skipped) made `TestChildEnvironmentInheritsThenOverlays`
fail with its own line, and also the existing `TestSeamSpawnEnvironmentCarriesTheOwner` (`stamp_environment_test.go:88`,
"the server's own configured environment was lost"), which pins the same overlay; the judge refuses a failure outside
the plant's tests, so PL15 names both tests, and its `want` stays the new test's line. Re-run of PL15 alone: exit 0,
caught. Result: 10 of 10, each on the named test's assertion:

| Plant | Failing line |
| :--- | :--- |
| PL6 | `FAIL [RC32] internal/handler/handlers.go: imports github.com/maccavelli/mcplib, and it is not one of S4's files` |
| PL7 | `FAIL [RC32] cmd/mcp-server-magictools/main.go: uses mcplib.NewRecallClient, not one of S4's names NewStdioPipeline` |
| PL8 | `FAIL [RC3] cmd/mcp-server-magictools/main.go: assigns .LRULimit` |
| PL9 | `FAIL [RC6] stderr does not hold the PANIC line and the stack` |
| PL10 | `FAIL [RC7] IsError=true text "Vector Intelligence Offline and Recall Unreachable. …"` |
| PL11 | `FAIL [RC9] report carries historical_trends` |
| PL12 | `FAIL [RC10] answer carries a Historical Context line` |
| PL13 | `FAIL [RC11] self_check carries session_memory: map[connected:false]` |
| PL14 | `FAIL [RC13] MAGICTOOLS_0062_INHERITED = "" (present false), want the parent's value inherited` |
| PL15 | `FAIL [RC24] MAGICTOOLS_0062_OVERLAID = "from-parent" (present true), want servers[].env to override the parent` |

**Suites (this macOS machine, through `run-heavy`).** Root module, `go test -count=1 -tags magictoolstestseam ./...`:
exit 0, 25 packages ok. The fleet module's suite was queued and then cancelled behind a long shared queue: the phase is
not being committed now, `fleet/go.mod` does not require the root module, and no `fleet/` file changed (RC37), so it
runs at the commit after Deviation 1's ruling. Race: no new concurrent test in this phase.

### Phase 2a, pass 1 (2026-12-30): the fixture rename (RC28, RC43)

On top of Phase 1's commit. The neutral name is `atlas`. Renamed in 15 test files: `dashboard_render_test.go`;
`reap_hazard_test.go`, `reap_helpers_test.go`, `reap_rules_test.go`, `snapshot_search_test.go`;
`domain_visibility_test.go`, `embedding_text_test.go`, `search_domain_test.go`, `search_golden_test.go`,
`search_integration_test.go`; `diagnostic_handlers_test.go`, `proxy_handlers_test.go`, `proxy_helpers_test.go`,
`proxy_service_resolve_test.go`, `removal0056_test.go` (two comments about the old recall write reworded, not
renamed). Not renamed here: `sync_helpers_test.go`'s `mcp-server-recall` expectation (RC18, Phase 2b), the three
service test files' `MCP_REC_URL` and `RecallURL` fixtures (RC25, Phase 2b) and RC35's `semantic_recall` tokens.
`main_test.go` holds no recall name since Phase 1; `vectorsearch0057_test.go` is not on `main`.

**Golden re-baseline (RC28, RC43), before and after on this macOS machine.** `go test -count=1 -tags
magictoolstestseam` on `./internal/db`, `./internal/client`, `./internal/handler` and
`./cmd/mcp-server-magictools`: exit 0 each, before and after; the `Golden|Search|Fallback|Domain|Embedding|Snapshot`
tests of db and client, `-v`: 43 passing results, 0 failing. The only expected values that changed are the fixture's
own URN, old `recall:get_metrics`, new `atlas:get_metrics` (`search_golden_test.go`, `search_integration_test.go`,
`domain_visibility_test.go`), with the queries that spell the name (`recall metrics` to `atlas metrics`, `metrics
recall` to `metrics atlas`). No ranking order changed and no score is asserted by value. Cause: the name's text is
both the fixture and the query; no behaviour changed.

**Gates.** golangci-lint over the four packages for darwin, windows and linux (`CGO_ENABLED=0`): exit 0. `go vet`:
exit 0. `gofmt -l cmd internal`: empty. `go mod tidy -diff`: empty. No production file changed.

**Overlap with 0057 Phase 3.** `proxy_handlers_test.go` and `removal0056_test.go` are on 0057's shared list but not
in its Phase 3 diff from `0b8e7c0`. Its new `internal/db/vectorsearch0057_test.go` reads `goldenSearchTools()`,
whose fixture is now `atlas:get_metrics`, and names `recall:get_metrics` itself (`:47`, `:49`, `:63`): it must be
renamed to `atlas:get_metrics` in the same rebase that brings the two together, or it fails.

### Deviation 1 (2026-12-30): an orphaned helper outside Phase 1's Files list (~~open, for the owner~~ ruled)

Found: RC9 and RC11 delete the only two callers of `sliceAnyOrWarn` (`internal/handler/io_helpers.go:47-54`, at
`51aeee5` called from `diagnostic_handlers.go:138` and `diagnostic_selfcheck_helpers.go:68`), so golangci-lint's
`unused` fails on it for darwin, windows and linux. RC12 deletes "any constant RC7 to RC11 leave unused", with
golangci-lint `unused` as its gate, but names constants only, and `io_helpers.go` is not in Phase 1's Files list ("A
file outside this list is a deviation: stop, amend, re-approve"). Not pre-existing: the helper is used at `51aeee5`.
Phase 1 is built and verified but not committed; Phase 2a waits behind it (RC43's order).

### Deviation 2 (2026-12-30): G1's test-file rule against four rows' own fixtures (~~open, for the owner~~ ruled)

Found while reading Phase 2b's rows before building them. RC28 holds every `_test.go` file to G1's production rule
("recall" and `MCP_REC_URL` fail there too, apart from RC35's tokens and the gate file itself). Four decided rows
require a recall-named input in a test that cannot live in the gate file (`internal/handler/recall_removal_test.go`):

* RC18: `TestDeriveCategory` amended to `mcp-server-recall` → `plugin` (`internal/client/sync_helpers_test.go:18`,
  package `client`; `deriveCategory` is unexported).
* RC20: `TestPopulateDefaultTriggersReplacesSet` seeds the four old recall keys (`trigger:recall`, and three keys
  whose stored value is `recall`), package `db`.
* RC39: `TestBootReplacesStaleTriggers` seeds the same four keys and runs `executeBootSequence`, package `main`, which
  no other package can import.
* RC41: `TestStaleDerivationRehydrates` stores a recall-named server, a "recall" synonym and the phrase "recall memory",
  package `client` (`compositeSyncHash` and the hydrator are unexported).

As written, G1 fails on each of these tests, or the tests cannot hold the inputs their rows name. Spelling the names
so the scan misses them would defeat the gate. Phase 2b is not started.
