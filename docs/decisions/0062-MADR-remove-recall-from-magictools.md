---
status: accepted
date: 2026-12-30
decision-makers: repository owner
consulted: "the read-only assessment of 2026-12-27 (this repository at 5fa32a3, mcp-server-recall at 4f79a8c, mcplib v1.4.1 from the module cache, the sibling servers' serve.go); the 0053 re-open assessment of the same day; record pass 2026-12-30: the PLAN's re-ground of 2026-12-30 at 0b8e7c0, 0057 Phase 3's branch m0057-p3 at 4e26783 with its working copy of CHANGELOG.md and internal/db/vectorsearch0057_test.go, go-mcp-lib's tags, fleet/go.mod at 0b8e7c0, and 0053-MADR's record pass 3; record pass 2 (2026-12-30): the missing-case record review of 0062, 0053 and 0063 at 1237753 (cases C62-1 to C62-5) and the owner's rulings on it of 2026-12-30; record pass 4 (2026-12-30): Phase 2b's code review (G1's substring allowlist), Phase 2b pass 4's stopped evidence, and an inventory of the search feature's 'recall' term over the built Phase 2b tree; build pass 5 (2026-12-30): the owner's rulings on RC45, RC46 and RC47"
informed: "0053 (S4), whose R2 and R4 this record makes hold with no allowlist; 0061, superseded; 0056 (D25), 0025 (the self_check row, C5 and C6), 0046 (CSSA), 0057 (shared files); mcp-server-recall 0018"
---

# Remove all Recall functionality from MagicTools before the runtime move

## Context and Problem Statement

Two different things are both called "Recall" in MagicTools:

* **(A) MagicTools' own Recall client.** mcplib's `RecallClient`, a go-sdk
  Streamable-HTTP client opened to `MCP_REC_URL`. It feeds boot priming, a
  boot snapshot, a 5-minute heartbeat, a crash write and four tool extras.
  After 0053's rows R7, R9 and R10 it is the only mcplib use in the root that
  S4 has no row for, and it carries mcplib's own direct go-sdk requirement
  (mcplib v1.4.1 `go.mod:7`, `recall_client.go:15,28`).
* **(B) Recall as a sub-server.** `mcp-server-recall serve` spawned from
  `servers.yaml` like any other child and proxied generically, plus a set of
  recall-specific special cases: the template entries, a dashboard card fed
  by a `get_metrics` poll, a longer connect timeout, memory-query routing,
  and the copy of `MCP_REC_URL` into the service definition.

[0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
decides that no root file imports mcplib (R2) and that go-sdk is reached only
indirectly, through go-mcp-lib (R4). Its 2026-12-22 ruling on R8 ("Keep
mcplib's RecallClient, drop R8 (Recommended)") kept (A), which breaks R2 and
R4 as written. No record proposed removing Recall from MagicTools until the
owner's rulings of 2026-12-27, recorded below as rows.

### Inventory

Read at `5fa32a3` (`main`, 2026-12-27) through `git grep` and `git show`. The
PLAN's Phase 0 re-reads every line at the head it starts from.

**(A) MagicTools' own client**

| Touchpoint | Where | What it does |
| :--- | :--- | :--- |
| Import | `cmd/mcp-server-magictools/main.go:43`; `internal/handler/handlers.go:23` | `handlers.go` imports mcplib for `RecallClient` only (`:45`) |
| Field, construction, close | `main.go:75`; `:386-395` (`config.ResolveRecallURL()`, `mcplib.NewRecallClient(url, "magictools")`, `h.RecallClient = …` at `:395`); `:353-355` | nil when `MCP_REC_URL` is unset |
| Connect loop | `main.go:1385-1386` (call), `:1389-1411` `establishStreamingClient` | logs "standalone mode" when unset (`:1394`); `Start` retries 1 s to 30 s |
| Boot priming | goroutine `main.go:1235-1270` (panic label `RecallPriming`, 30 s delay); `primeFromRecall` `:1689-1750` | raises `TokenSpendThresh` (`:1722`) and `LRULimit` (`:1747`); warns on failure rates. The only runtime writers of those two fields outside `internal/config` |
| Boot snapshot | `main.go:1253-1268` | writes `boot_snapshot` to recall's `server_status` |
| Heartbeat | `main.go:1281-1283` (ticker), `:1301-1380` (case) | writes a system, cache, vector, store, sub-server and latency snapshot. Every counter it reads has another reader (`snapshot_search.go:12-13,62-63`, `diagnostic_handlers.go:364-365`) |
| Crash write | `panicAudit` step 3, `main.go:1665-1686` | best-effort `save_to_recall`; steps 1 (stderr) and 2 (slog) stay |
| `query_compliance` | `internal/handler/diagnostic_handlers.go:52-79`; vector-path note `:105` | with vector search off, a keyword answer from recall's standards; else the error "Vector Intelligence Offline and Recall Unreachable …" (`:78`) |
| `get_health_report` | `diagnostic_handlers.go:124-158` | adds `historical_trends.boot_snapshots_available` |
| `analyze_system_logs` | `diagnostic_handlers.go:214-225` | `ERROR` severity appends "Historical Context (from Recall): … (N chars)" |
| `self_check` | `diagnostic_handlers.go:388-390`; `diagnostic_selfcheck_helpers.go:45-88` | adds `session_memory`, a live network call inside `self_check` |
| Config | `internal/config/config.go:32-39` `ResolveRecallURL` | |
| Handler constants | `internal/handler/constants.go:42-45`, `:69` | `sourceRecallFallbackBM25`, `sourceRecall`, `defaultRecallLimit` |
| Tests | `cmd/mcp-server-magictools/main_test.go:23-29` `TestPrimeFromRecallNoClient` | the only test of (A); nothing tests the heartbeat, snapshot, crash write or the four extras |

**(B) Recall as a sub-server, and `MCP_REC_URL` handling**

| Touchpoint | Where | Note |
| :--- | :--- | :--- |
| Template entries | `internal/config/templates.go:565-583` (Unix), `:891-909` (Windows) | `mcp-server-recall serve`, `disabled: true` |
| Commented `MCP_REC_URL` and Recall text in templates | `templates.go:354`, `:404-405`, `:540`, `:577`, `:605`, `:680`, `:728-729`, `:866`, `:903`, `:931` | key descriptions, brainstorm and go-modernizer examples, socratic's "Integrates with Recall …" sentence |
| Dashboard card | `cmd/mcp-server-magictools/dashboard_views_mid.go:93-177`; `internal/client/snapshot_helpers.go:18-74` (`recallSess`, `fetchRecallDBMetrics`, the `databases.recall` key); `internal/client/health_monitor.go:580-581` | `get_metrics` called on the child session every snapshot |
| Connect timeout | `internal/client/sync_manager.go:215-216` | 15 s for a server named `recall`, 10 s for every other |
| Memory routing | `internal/client/constants.go:6`, `:37`, `:43`; `internal/client/sync_helpers.go:93`, `:151`, `:159`, `:508-535`; `internal/db/badger.go:2339-2342`; `internal/db/constants.go:22` | category by name, synonyms, exclusion phrases, and four default `trigger:` keys pointing at `recall` |
| Stored triggers | `internal/db/badger.go:2297-2381` `PopulateDefaultTriggers` | upserts, never deletes: a store seeded by an earlier release keeps `trigger:memory`, `:recall`, `:remember`, `:context` → `recall`, read by `AnalyzeIntent` (`:2410-2448`). `SaveTrigger` (`:2283`) has no production caller |
| Tool schema examples | `internal/handler/inventory.go:25`, `:192`, `:232` | "e.g. 'recall'", "e.g. 'recall:get'" |
| Comments | `internal/handler/proxy_handlers.go:46`; `main.go:1461-1462`; `internal/telemetry/boot_spans.go:9` | |
| Service env copy | `cmd/mcp-server-magictools/service.go:271-272`, `:325`, `:332`, `:666-670`; `service_definition.go:37-38`; `service_refresh.go:212`, `:219`; `service_task_definition.go:48` (`serviceEnvKeys`), `:75-76`; `serve.go:46` | copies the installing shell's `MCP_REC_URL` into launchd, systemd and the Windows task. `serve` refuses a `--service-env` key not in `serviceEnvKeys` (`service_task_definition.go:216-235`) |
| Docs | `docs/guides/configuration.md:206`; `mcp-tools.md:69`; `cli-reference.md:136`; `services-and-transports.md:83`; `getting-started.md:57-58` | |
| Test fixtures | `service_task_definition_test.go:157`, `:235`, `:277`, `:294`; `service_task_phase3_test.go:320-322`; `service_hardening_test.go:44`; `sync_helpers_test.go:18`; `removal0056_test.go:243-260`; and about 150 lines across `reap_*_test.go`, `proxy_*_test.go`, `domain_visibility_test.go`, `search_*_test.go`, `dashboard_render_test.go`, `diagnostic_handlers_test.go`, `snapshot_search_test.go`, `embedding_text_test.go` | the first group models recall behaviour or `MCP_REC_URL`; the rest use `recall` as a sample server name |

**Not Recall.** `semantic_recall` (`dashboard_views.go:577`,
`snapshot_helpers.go:306`, `snapshot_search.go:71`), `searchRecallK`
(`internal/db/search_domain.go:5-6`, `index.go:394`,
`search_fusion_helpers.go:28`) and `internal/vector/store.go:62-68` use
"recall" in its information-retrieval sense. *(Record pass 4, 2026-12-30: the
owner ruled "Rename the whole term" (RC44), so these are renamed or reworded
rather than allowed. Read on the built Phase 2b tree: `snapshot_helpers.go:278`,
`snapshot_search.go:71`, `snapshot_search_test.go:31-32`,
`dashboard_views.go:577`, `dashboard_render_test.go:29`, `search_domain.go:5-6`,
`index.go:394`, `search_fusion_helpers.go:28`, `store.go:62`, `:63`, `:68`;
13 lines, listed in the PLAN's "Phase 2b, pass 4" entry.)*

### Who else uses Recall

brainstorm, go-modernizer, socratic-thinker, magicdev and evolve-plan each
build their own mcplib `RecallClient` from `MCP_REC_URL` (their `serve.go`;
all five are on hold under the focus list). A child of MagicTools gets its
environment from `prepareProcessEnvironment`
(`internal/client/lifecycle.go:714-718`): MagicTools' own environment
(`os.Environ()`), then that server's `servers[].env`. On a host that relies
on the service definition's copy of `MCP_REC_URL`, those five servers receive
recall's URL only by inheriting it from MagicTools.

## Decision Drivers

* The owner, 2026-12-13 (coordinator `fleet/rulings.md`, "The /fleet move and
  go-sdk"): "mcp-server-magictools will migrate from mcplib to go-mcp-lib to
  support its mcp protocol functionality as part of its own refactoring, and
  mcp-server-magictools will not import the go-sdk directly, rather, leverage
  go-mcp-lib."
* 0053's R2 (no root file imports mcplib) and R4 (go-sdk indirect, through
  go-mcp-lib) must hold as written, with no allowlist.
* S4 is one change that cannot be split (0044 K1) and waits on CS3's fleet
  tags and ~~go-mcp-lib v0.2.2~~ go-mcp-lib `v0.3.0` *(corrected 2026-12-30,
  from the PLAN's re-ground: no `v0.2.2` exists; go-mcp-lib's tags are
  `v0.1.0`, `v0.2.0` and `v0.2.1`, `fleet/go.mod` requires `v0.2.0` at
  `0b8e7c0`, and the owner ruled on 2026-12-30, "v0.3.0 (Recommended)", that
  S4's code phases wait for `v0.3.0`, 0053 R14)*; a removal folded into it
  would grow it and wait with it.
* (A) is untested apart from one nil-client case, so the removal needs gates
  of its own.
* No backward-compatibility engineering (owner, 2026-11-12, reaffirmed
  2026-12-05): no shim, alias or migration path for old configurations.
* 0025's accepted row forbids a live Recall call inside `self_check`.
* The owner's rulings of 2026-12-27, verbatim:
  * Q1: "New record 0062, before S4 (Recommended)".
  * Q2: "Nothing now; CSSA later (Recommended)".
  * Q3: "Remove everything", chosen with the stated cost "the other five
    servers silently lose recall".
  * Q4: "Supersede 0061".
  * RC27: "Docs only (Recommended)".
  * RC28: "Rename all" (not the recommended option).
  * The two drafter calls: "Accept both (Recommended)".
* The owner's rulings of 2026-12-30 on Phase 2b's code review, verbatim: on its
  two minor findings, "Fix first, then commit"; on how to fix G1's allowlist,
  "Rename the whole term", chosen with its stated cost (the largest change; a
  config key rename may need its own row for existing user configs). Rows RC44
  to RC49.
* The owner's rulings of 2026-12-30 on rows RC45 to RC47, verbatim: RC45,
  "search_index (Recommended)"; RC46, "searchCandidateK (Recommended)"; RC47,
  "No compatibility (Recommended)"; and on the build, "Build pass 5
  (Recommended)".

## Considered Options

* Remove (A) and every recall-specific part of (B) in a record of its own, before S4
* Remove (A) only; keep recall as a managed child and `MCP_REC_URL` as a service-env pass-through
* Remove (A) inside S4, as a re-ruled R8
* Keep `RecallClient` behind an R2/R4 allowlist

## Decision Outcome

Chosen option: "Remove (A) and every recall-specific part of (B) in a record
of its own, before S4", because it is what the owner ruled (Q1, Q3), it lets
0053's R2 and R4 hold with no allowlist, and it can land now: it touches no
`fleet/` file and needs no new fleet or go-mcp-lib tag.

What this record decides:

* MagicTools has no Recall client, reads no `MCP_REC_URL`, writes nothing to
  recall, and has no code path that names recall. Nothing replaces the lost
  behaviours now (Q2); cross-restart health history is a CSSA follow-up.
* Recall remains installable as an ordinary `servers.yaml` entry. MagicTools
  starts and proxies it like any other server, with no special case.
* The five sibling servers keep recall when their own `servers[].env` sets
  `MCP_REC_URL`, or when MagicTools' own process environment carries it
  (generic inheritance, not stripped). They lose it on a host that relied on
  the service definition's copy, at that host's next ~~`service update`,~~
  `refresh` or `reinstall`. A user is told by docs only (row RC27, decided).
  *(Record pass 2, 2026-12-30: there is no `service update` command, and
  `update` does not refresh the definition; row RC42.)*
* After this record, the root's mcplib importers are exactly S4's rows (R7,
  R9, R10 and the `io_test.go` helpers). mcplib, and the direct go-sdk edge it
  brings, leave `go.mod` when S4 lands.
* 0061 is superseded entirely (Q4).
* *Record pass 4, 2026-12-30:* nothing in the scanned tree says "recall" in any
  sense, the search feature's included (RC44), so G1 has no allowed list
  (RC49).

~~This record is `proposed`: no row is open (RC27 and RC28 were ruled on
2026-12-27, see "Owner rulings"), and it awaits the missing-case record review
before it can be `accepted`.~~ *Record pass 2, 2026-12-30:* the missing-case
record review ran (cases C62-1 to C62-5), the owner ruled each case, and the
rulings are rows RC39 to RC43. No row is open, so this record is `accepted`.
Nothing is built until the owner approves the PLAN and says `proceed` or
`do phase N`. *Record pass 4, 2026-12-30:* the owner's "Rename the whole term"
adds rows RC44 to RC49; RC45, RC46 and RC47 are open (the new names, and the
old snapshot key at a live reader), so the record is `proposed` again until
they are ruled. Phases 1 and 2a, committed, are unaffected; Phase 2b is not
committed. *Build pass 5, 2026-12-30:* the owner ruled RC45 ("search_index
(Recommended)"), RC46 ("searchCandidateK (Recommended)") and RC47 ("No
compatibility (Recommended)"). No row is open, so this record is `accepted`
again.

### State table

Every row names its test or gate. G1, G2 and G3 are static tests in one new
file, `internal/handler/recall_removal_test.go`, in a package that already
isolates through `configtest.Isolate` (0056).

| ID | Input or state | Outcome | Test |
| :--- | :--- | :--- | :--- |
| RC1 | MagicTools' `RecallClient`: the field, its construction, `Close`, `h.RecallClient` and `handlers.go`'s mcplib import | decided (owner Q1, Q3): deleted | G2 `TestMcplibOnlyInS4Files`; G1 `TestNoRecallInRoot` |
| RC2 | The connect loop and its "standalone mode" log | decided: `establishStreamingClient` and its call deleted | G1 |
| RC3 | Boot priming | decided (owner Q2): the goroutine and `primeFromRecall` deleted, with `TestPrimeFromRecallNoClient`. `TokenSpendThresh` and `LRULimit` keep the values `internal/config` and its watcher set; nothing in `cmd/` writes either at run time | G3 `TestBootDoesNotRetune`: no assignment to either field in a non-test file under `cmd/mcp-server-magictools` |
| RC4 | The boot snapshot | decided: deleted with RC3's goroutine | G1 |
| RC5 | The heartbeat | decided: the 5-minute ticker and its case deleted. The 30 s `cache metrics` log case in the same loop is unchanged | G1; the loop's other case is untouched code |
| RC6 | The crash write | decided: `panicAudit`'s step 3 deleted; steps 1 (stderr) and 2 (slog) unchanged; `panicAudit` loses its now-unused `app` parameter | `TestPanicAuditWritesStderrAndLog`: stderr holds `PANIC [name]` and the stack; the log holds the `func` and `panic` attributes |
| RC7 | `query_compliance` with vector search off | decided (owner Q2): returns `IsError: true` with exactly "Vector Intelligence Offline. Set LLM API Environment Variables securely to unlock Hydrator Database mapping." No keyword fallback | `TestQueryComplianceVectorOffIsError` |
| RC8 | `query_compliance` with vector search on | decided: unchanged, except its closing note reads "(Note: Full document fetching from these identifiers requires direct filesystem interaction.)" | G1 (the old note names recall) |
| RC9 | `get_health_report` | decided: no `historical_trends` key; `servers` unchanged | `TestHealthReportHasNoHistoricalTrends` |
| RC10 | `analyze_system_logs` with `severity=ERROR` | decided: no "Historical Context" lines; the filtered log lines unchanged | `TestAnalyzeSystemLogsErrorHasNoHistoricalContext` |
| RC11 | `self_check` | decided: no `session_memory` key and no network call (0025's row met for its Recall half) | `TestSelfCheckHasNoSessionMemory` |
| RC12 | `config.ResolveRecallURL`, the three handler constants, and any constant RC7 to RC11 leave unused *(2026-12-30, the PLAN's Deviations 1 and 3: also any helper that any row's deletion leaves unused, wherever it lives: `sliceAnyOrWarn` in `internal/handler/io_helpers.go`, orphaned by RC9 and RC11, and `mapFromAny` in `cmd/mcp-server-magictools/io_helpers.go`, orphaned by RC16)* | decided: deleted | G1; golangci-lint `unused` |
| RC13 | `MCP_REC_URL` in MagicTools' own environment | decided: MagicTools never reads it. It is not stripped from a child's environment: `prepareProcessEnvironment` passes MagicTools' environment and then `servers[].env` to every child, and stripping one name would itself be recall-specific code | `TestChildEnvironmentInheritsThenOverlays`: a neutral variable set in the test process reaches the child's environment, and the same key in `servers[].env` overrides it |
| RC14 | The template entries (`templates.go:565-583`, `:891-909`) | decided (owner Q3): deleted with their header comments. New `servers.yaml` files have no `recall` entry | G1; the existing `init` tests that seed `DefaultServersTemplate()` stay green |
| RC15 | The commented `MCP_REC_URL` lines, the two key descriptions and socratic's "Integrates with Recall …" sentence | decided (owner Q3): deleted; the socratic description keeps its first sentence | G1 |
| RC16 | The dashboard "Memory DB (Recall)" card and its data | decided (owner Q3): the card, `recallSess`, `fetchRecallDBMetrics` and the `databases.recall` key deleted; no child is polled for `get_metrics`; the "Orchestrator DB (MagicTools)" card is unchanged | `TestSnapshotDatabasesHoldOnlyOrchestrator`: `buildBaseSnapshot`'s `databases` keys are `magictools`, `is_healing`, `sync_out_of_sync`. `TestRenderDatabasesShowsOrchestratorOnly`: a snapshot that also carries another key under `databases` renders the MagicTools card alone |
| RC17 | The connect timeout | decided (owner Q3): 10 s for every server | G1 (no server-name check in `internal/client`) |
| RC18 | A server's category from its name | decided: a name containing "recall" no longer maps to `memory`; a name containing "memory" still does | `TestDeriveCategory`, amended: `mcp-server-recall` → `plugin`; `memory-store` → `memory` *(2026-12-30, D2: neutral inputs; see the ruling below the owner rulings)* |
| RC19 | Synonyms and exclusion phrases | decided: the `recall` synonym entry deleted and "recall" dropped from the `memory` synonyms; the phrase "recall memory" becomes "store memory" and "recall context" becomes "remember context", so every exclusion list keeps six phrases. ~~Tool intents are re-derived at each tool's next sync~~ *(record pass 2, 2026-12-30: false for a tool whose schema has not changed, review C62-3; stored records reach the new derivation through RC41)* | `TestGenerateNegativeTriggers` (six per category, unchanged); G1 |
| RC20 | Default triggers, and triggers stored by an earlier release | decided: the four `recall` defaults deleted. `PopulateDefaultTriggers` replaces the stored set: in its one transaction it deletes every `trigger:` key not in the defaults, then writes the defaults. Valid because `SaveTrigger` has no production caller; a future caller needs its own record. Owner, 2026-12-27, "Accept both (Recommended)": the stored set is replaced on upgrade, so the old `trigger:memory`, `:recall`, `:remember` and `:context` keys that point at `recall` go. *Record pass 2, 2026-12-30:* "on upgrade" assumed a seeding at boot that does not exist (review C62-1); RC39 adds it, and RC40 runs the replacement with conflict retry | `TestPopulateDefaultTriggersReplacesSet`: a stale `trigger:` key, a non-default key and each of the four old recall keys are gone, every default is present; plant PL20 *(2026-12-30, D2: neutral inputs; see the ruling below the owner rulings)* |
| RC21 | Tool schema examples (`inventory.go:25`, `:192`, `:232`) | decided: `'ddg-search'` and `'ddg-search:search_web'` | G1; the existing schema and inventory tests |
| RC22 | Comments naming recall (`proxy_handlers.go:46`, `main.go:1461-1462`, `boot_spans.go:9`) | decided: reworded without it | G1 |
| RC23 | An existing `servers.yaml` with a `recall` entry | decided: it starts and is proxied like any server: 10 s connect, `plugin` category unless its name contains "memory", no dashboard card | G1 (no name check left); the existing generic sync and proxy tests |
| RC24 | A sibling's `servers[].env.MCP_REC_URL` | decided: passed to that child like any other key | RC13's test |
| RC25 | The service definitions and `serviceEnvKeys` | decided (owner Q3): `MCP_REC_URL` removed from the systemd unit, the launchd environment, the Windows task arguments, `serviceEnvKeys` and `serve`'s flag help; `resolveRecallURL` and the `RecallURL` template fields deleted. `MCP_SOC_URL` unchanged (socratic's, not in this record) | `TestServiceEnvKeysExact`: the list is `MCP_SERVICE_MODE`, `MCP_ENDPOINT_IDE_PORT`, `MCP_SOC_URL`; the fixtures at `service_task_definition_test.go:157`, `:235`, `:277`, `:294`, `service_task_phase3_test.go:320-322` and `service_hardening_test.go:44` move to `MCP_SOC_URL` or go |
| RC26 | A definition installed by an earlier release that still holds `MCP_REC_URL` | decided (no-compatibility ruling): launchd and systemd keep setting it, so it keeps reaching MagicTools and its children, until the definition is re-rendered; ~~`service update` runs the new binary's `service refresh`, which drops it~~ *(record pass 2, 2026-12-30: no `service update` command exists, and `update`'s reconcile does not run `service refresh`, review C62-4; the definition is re-rendered by the operator step of RC42)*. A Windows task's `--service-env MCP_REC_URL=` is refused by `serve` like any unlisted key (0026 D4), so that task does not start until `service refresh` has run. No alias or ignore path | the existing refusal test (an unlisted key is refused before any value is set); `TestServiceEnvKeysExact`. ~~The PLAN's Phase 0 confirms `service update` refreshes before it restarts~~ *(2026-12-30: RC42's test instead)* |
| RC27 | How a user of the five sibling servers learns that the service definition no longer carries `MCP_REC_URL` | decided (owner, 2026-12-27, "Docs only (Recommended)"): no code. The CHANGELOG's `### Removed` entry names recall, the five servers and the fix (set `MCP_REC_URL` in each server's `servers[].env`; add recall as an ordinary entry if it should run under MagicTools); the guide carries RC29's generic sentence; the PLAN's operator checklist moves the value on the owner's hosts before the upgrade. Cost accepted: a host that skips the note loses sibling recall silently | `TestChangelogNamesRecallRemoval`: `CHANGELOG.md` has `## Unreleased`, `### Removed`, the words `MCP_REC_URL` and `servers[].env`, and the five server names; G1 over `docs/guides/` holds RC29's sentence; plants PL22 (sentence removed from the CHANGELOG) and PL5 |
| RC28 | Test fixtures that use `recall` as a sample server name | decided (owner, 2026-12-27, "Rename all", not the recommended option): every such fixture, about 150 lines in the 18 test files that name it at `5fa32a3` (listed in the PLAN's Files), is renamed to one neutral name that matches no category rule (not "recall", not containing "memory"; Phase 0 fixes it). G1 scans `_test.go` files with the production rule: "recall" and `MCP_REC_URL` fail there too, apart from ~~RC35's tokens and~~ the gate file itself *(record pass 4, 2026-12-30: RC35's tokens are renamed, RC44, and G1 has no allowed list, RC49)*. A search golden that changes is re-baselined with a dated note in the PLAN's execution record explaining why (the name's text fed the ranking, not a behaviour change). *(Record pass 2, 2026-12-30: the rename lands in its own commit before RC18 and RC19, so a golden's change can be attributed; RC43.)* `proxy_handlers_test.go` is also edited by 0057: whichever of 0057 and 0062 lands later rebases onto the other's file (RC33's rule); the same holds for `removal0056_test.go`, which 0057's Q2 touches. *Note, 2026-12-30 (the PLAN's re-ground of 2026-12-30; the landing order in 0053's record pass 3, 0057 Phase 3 before this record):* 0057 Phase 3 adds `internal/db/vectorsearch0057_test.go`, which names `recall:get_metrics` as a fixture URN three times (`:47`, `:49`, `:63` on 0057's branch `m0057-p3` at `4e26783`). It joins the renamed files, 19 in all: the URN's server part takes the same neutral name, and its tests pass unchanged apart from the name | G1 `TestNoRecallInRoot` with the test-file scope; the renamed files' own tests pass unchanged apart from the name; plant PL24 |
| RC29 | User docs | decided: `configuration.md:206` row deleted, and the `servers[].env` section gains: "A sub-server that needs another service's URL reads it from its own environment: set it in that server's `servers[].env`." `mcp-tools.md:69` drops "or Recall fallback"; `cli-reference.md:136` reads "Socratic endpoint"; `services-and-transports.md:83` names `MCP_SOC_URL` only; `getting-started.md:57-58`'s example becomes `ddg-search` / `mcp-server-duckduckgo` | G1 over `docs/guides/` |
| RC30 | The changelog | decided (owner, 2026-11-14, "Docs kept current across the fleet"): the repository has no root `CHANGELOG.md`; this record creates one, starting at the latest tag `v1.7.1`, with `## Unreleased` / `### Removed` naming every user-visible change in RC3 to RC11, RC14 to RC21, RC25 and RC26, and the sibling-server consequence. If another record has created it first, the entry is added there. Owner, 2026-12-27, "Accept both (Recommended)". *Note, 2026-12-30 (the PLAN's re-ground of 2026-12-30; landing order, 0053 record pass 3):* 0057 Phase 3 lands before this record and creates the root `CHANGELOG.md`, so the "created first" branch above is the one built. As 0057 Phase 3 leaves it (branch `m0057-p3` at `4e26783`, with its working copy of 2026-12-30), the file is `# Changelog`, then `## Unreleased` holding `### Changed` and `### Breaking changes`, and no `## v1.7.1` or other version heading. This record adds a `### Removed` subsection inside `## Unreleased`, after the subsections already there, with the entry; it adds no `## v1.7.1` heading and does not edit 0057's entries | `TestChangelogNamesRecallRemoval` ~~(also asserts a `## v1.7.1` heading after `## Unreleased`)~~ *(2026-12-30:)* asserts a `## Unreleased` heading, a `### Removed` heading after it and before the next level-2 heading or the end of the file, and RC27's words inside that subsection; G1 excludes `CHANGELOG.md`; plants PL22 and PL23 ~~(the `## v1.7.1` heading removed)~~ *(2026-12-30:* the `### Removed` subsection moved below a new `## v1.7.1` heading after `## Unreleased`, so it is no longer unreleased) |
| RC31 | `go.mod` and `go.sum` | decided: unchanged. mcplib stays required until S4 | `go mod tidy -diff` empty |
| RC32 | 0053 | decided: after this record, every root mcplib importer is one of S4's: `main.go` (`NewStdioPipeline`, R7), `diagnostic_handlers.go` (`RegisterDiagnosticTool`, R9), `sync_save_helpers.go` (R10), `internal/logging/buffer.go` (R9), `internal/util/io_test.go` (R7). 0053's R8 note of 2026-12-22 and its PLAN deviation 1 are superseded; S4 replaces G2 with R2's `TestNoMcplibImports` | G2 |
| RC33 | Files shared with 0057, HFSC P6, CSSA CS4, 0025 Phase 6 and 0047 LV3 (`main.go`, `diagnostic_handlers.go`, `inventory.go`, `proxy_handlers.go`, `badger.go`, `dashboard_views_mid.go`, `snapshot_helpers.go`, `health_monitor.go`) | decided: whichever lands later rebases (0046's shared-file rule). No `fleet/` file is touched | Phase 0 records the overlap at its start head |
| RC34 | Other records | decided: 0061 superseded (dated notes in its MADR and PLAN); 0056 D25's clause and its scope line `:24` superseded for the heartbeat, priming, boot snapshot and the `get_metrics` poll; 0025's `self_check` row met for its Recall half, C5 and C6's Recall legs moot; dated notes on 0056 and 0025 added by the PLAN. mcp-server-recall `0018-MADR-serve-http-endpoints-on-api.md` is another repository's; its tag stays the owner's call | `make check-records` |
| RC35 | "recall" in its information-retrieval sense | ~~out of scope: not Recall. G1 allows exactly the tokens `semantic_recall`, `semanticRecall`, `SemanticRecall`, `searchRecallK` and the three comment phrases in `internal/vector/store.go`~~ *Superseded, record pass 4, 2026-12-30 (owner, verbatim: "Rename the whole term"):* the allowlist is removed. Phase 2b's code review found G1 strips the tokens as substrings, so it was not token-exact as this row claimed (pass 4: a planted `newSemanticRecallClient` passed G1). The term is renamed everywhere (RC44) and G1 has no allowed list (RC49) | ~~G1's allowlist plant (PLAN)~~ RC49's G1; PL3, PL30 |
| RC36 | mcplib mentions that are not Recall (S4's rows, `fleet/` comments, `internal/redact`, `internal/provider`, the publish pin, the installers' comments) | out of scope: 0053 and 0055 own them | none |
| RC37 | `fleet/` (the `recall persistence engine` test domain, `fleet/CHANGELOG.md`) | out of scope: another module, where CS3 is building; no `fleet/` file changes | G1 excludes `fleet/` |
| RC38 | Cross-restart health history (what the heartbeat, boot snapshot and crash write gave) | out of scope now (owner Q2): a follow-up for CSSA's store (0046). *Note, 2026-12-30 (record review contradiction 8; 0063 row C63-3):* after 0063 deletes the Badger metric-history writer and its trend helpers, nothing in MagicTools keeps cross-restart history until CSSA's store holds it; the rebuilt dashboard's trends come from CSSA series windows (0063 O2) | none |
| RC39 | Stored `trigger:` keys after an upgrade, when no global sync runs (record pass 2; review C62-1: `PopulateDefaultTriggers` has one caller, `SyncEcosystem` at `internal/client/sync_manager.go:81`, reached only from `sync_servers` and a no-name `reload_servers`; boot calls `SyncServer` per server, `cmd/mcp-server-magictools/main.go:1506`, `:1587`, which never seeds triggers) | decided (owner ruling, 2026-12-30, verbatim: "Seed at boot (Recommended)") — `executeBootSequence` calls `PopulateDefaultTriggers` before the per-server syncs; the global-sync call stays. The stored set is therefore replaced at every boot, so the four old recall keys go at the first boot of the new binary. The Consequences' "at each boot" now holds; the Rollback text is corrected (the old binary re-seeds only at a global sync) | `TestBootReplacesStaleTriggers`: a store holding a stale `trigger:` key and the four old recall keys, after the boot sequence runs with no global sync, holds exactly the defaults. Plant PL25: the boot call removed *(2026-12-30, D2: neutral inputs; see the ruling below the owner rulings)* |
| RC40 | Two global syncs at once (`sync_servers` and `reload_servers` take no lock, `internal/handler/sync_handlers.go:24-41`, `:228-242`), now that RC20's replacement reads and deletes inside one transaction (record pass 2; review C62-2: `s.update` has no conflict retry, `internal/db/badger.go:436-438`; a conflict is only logged, `:2377-2378`) | decided (owner ruling, 2026-12-30, verbatim: "Retry like other sweeps (Recommended)") — the replacement runs through `UpdateWithRetry`, as `PruneOrphanedIntelligence` does (`badger.go:1921`; retry loop `:564-589`); a conflicting run retries and both runs end with exactly the defaults stored | `TestPopulateDefaultTriggersConcurrent`: two goroutines replace the set at once from a stale store; both return nil and the store holds exactly the defaults; repeated under `-race -count=50` with `GOMAXPROCS=2`. Plant PL26: the replacement back on `s.update`, so one run returns `ErrConflict` |
| RC41 | Stored `Category`, `Intent` (the expanded synonyms) and `NegativeTriggers` of a tool whose schema has not changed (record pass 2; review C62-3: the sync skips purge and save on an unchanged composite hash, `internal/client/sync_save_helpers.go:281-288`, built from `SchemaHash` only, `:270-279`; static hydration returns early on `hydrated:v3` with a matching schema hash, `:378-381`; `ReindexAllTools` at boot, `main.go:1448`, rebuilds Bleve from those records) | decided (owner ruling, 2026-12-30, verbatim: "Version the derivation (Recommended)") — `hydratorVersion` moves to `hydrated:v4` (`internal/client/sync_helpers.go:321`), and a derivation version is folded into `compositeSyncHash`, so every tool re-indexes and re-hydrates once after the upgrade and RC18 and RC19 reach existing stores. LLM-hydrated intelligence is kept. Cost accepted: one full re-index on the first sync | `TestStaleDerivationRehydrates`: a stored record of a recall-named server with category `memory`, a "recall" synonym in its intent and "recall memory" among its negative triggers, synced with an unchanged schema, is stored with RC18's category, RC19's synonyms and phrases, and its LLM-hydrated fields unchanged. Plants PL27 (the derivation version left out of the hash) and PL28 (`hydratorVersion` left at `hydrated:v3`) *(2026-12-30, D2: neutral inputs; see the ruling below the owner rulings)* |
| RC42 | The upgrade path RC26 relies on (record pass 2; review C62-4: no `service update` command exists, `docs/guides/cli-reference.md:113-126`; `update` reconciles the service and "does not spawn service refresh", `cmd/mcp-server-magictools/update_service.go:128-139`; on Windows the new `serve` refuses the old task's `--service-env MCP_REC_URL=`, the health wait fails and `update` rolls back, `update_service.go:17-23`, `:108-126`) | decided (owner ruling, 2026-12-30, verbatim: "Operator step, docs only (Recommended)") — no code. Before `update`, the operator runs `service refresh` from a shell with `MCP_REC_URL` unset, which drops the argument; or runs `service reinstall` after it. RC26's text, the PLAN's Phase 0 step 4, the Rollout checklist and the CHANGELOG entry say so and name no `service update` | `TestChangelogNamesRecallRemoval`, extended: the `### Removed` entry names `service refresh` and `service reinstall`, and the file nowhere contains `service update`. Plant PL29: the entry says "upgrade with `service update`" |
| RC43 | Two Phase 2 changes that can each move the search goldens: RC19's synonyms and phrases (a ranking change) and RC28's fixture rename (record pass 2; review C62-5) | decided (owner ruling, 2026-12-30, verbatim: "Separate commits (Recommended)") — RC28's rename lands as its own step and commit before RC18 and RC19, and the goldens are re-baselined only there, with RC28's dated note. RC19's later commit either leaves every golden unchanged or carries its own dated re-baseline note naming RC19 as the cause, with the old and new expected values | none of its own: a commit-order row. The execution record shows the rename commit before the RC18 and RC19 commit, each with its own golden run (`search_golden_test.go`, `search_integration_test.go`, `search_domain_test.go`, `domain_visibility_test.go`, `embedding_text_test.go`, `snapshot_search_test.go`) and its own re-baseline note or none; no plant |
| RC44 | The search feature's "recall" term in the scanned tree (record pass 4; 13 lines on the built Phase 2b tree): the snapshot block's key `semantic_recall` (writer `internal/client/snapshot_helpers.go:278`, reader `cmd/mcp-server-magictools/dashboard_views.go:577`, fixture `dashboard_render_test.go:29`); `semanticRecallSnapshot` (`internal/client/snapshot_search.go:71`, `snapshot_search_test.go:32`) and `TestSemanticRecallSnapshotFields` (`:31`); `searchRecallK` (`internal/db/search_domain.go:5-6`, `index.go:394`, `search_fusion_helpers.go:28`); three HNSW-tuning comments (`internal/vector/store.go:62`, `:63`, `:68`) | decided (owner ruling, 2026-12-30, verbatim: "Rename the whole term") — each line is renamed (RC45's term for the snapshot block, RC46's name for the constant) or reworded (the three comments say "nearest-neighbour accuracy"). No behaviour changes: the block's members, the constant's value (20) and the HNSW parameters are unchanged. 0057 Phase 3's `searchRecallK` (`internal/db/search_tools_helpers.go:39` on `m0057-p3`), and any `store.go` comment it rewrites, take the new names in whichever rebase brings the two together (RC33's rule). `0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md:411`, which lists `semantic_recall` among the keys its PLAN maps, gets a dated note naming the new key. Records citing the old names as history (0057's PLAN and REPORT, this record) are unchanged; G1 does not scan them | G1 (RC49); the renamed fields test; `TestBuildToolIntelligenceTabWithFixture` also asserts the fixture's index path and size render (today it asserts labels only, so a reader on another key passes); a writer test asserts `attachSearchSnapshots` stores the index block under RC45's key *(build pass 5, 2026-12-30: `TestSearchIndexSnapshotFields` and `TestAttachSearchSnapshotsWritesSearchIndexKey`, `internal/client/snapshot_search_test.go`. Note, 2026-12-30, the PLAN's Deviation 4, owner verbatim "Drop the dead result (Recommended)": that writer test made golangci-lint `unparam` report `attachSearchSnapshots`' `int64` result, which no caller has ever used; the result is dropped, no behaviour changes)*; plants PL31 (the reader's key changed), PL32 (the writer's key changed); the search goldens unchanged (RC43's run) |
| RC45 | The new term for the snapshot block: its key, function and test. The block is the search index's inventory, not a search or a hit count: `index_path`, `index_size_mb`, `bleve_doc_count`, `hnsw_node_count`, `doc_count` (alias), `schema_mutations` (`snapshot_search.go:71-83`), shown as "Index Path", "Index Size", "Bleve Documents", "HNSW Nodes", "Schema Mutations" (`dashboard_views.go:614-618`) | decided (owner ruling, 2026-12-30, verbatim: "search_index (Recommended)") — the key is `search_index`, the function `searchIndexSnapshot`, the test `TestSearchIndexSnapshotFields`. The options as put, ~~**open**~~: (1) `search_index` / `searchIndexSnapshot` / `TestSearchIndexSnapshotFields` (recommended: names what the block describes, matching the dashboard's "Index" labels, beside the existing `search` key); (2) `index_stats` / `indexStatsSnapshot` / `TestIndexStatsSnapshotFields` (neutral, but does not say which index); (3) `semantic_index` / `semanticIndexSnapshot` / `TestSemanticIndexSnapshotFields` (closest to the old name; "semantic" misdescribes the Bleve lexical half). Each costs the same six lines; none collides with an existing name in `cmd/`, `internal/` or `docs/guides/` | RC44's |
| RC46 | The new name for `searchRecallK`, the per-leg candidate pool size for the Bleve and HNSW retrieval legs (`search_domain.go:5`) | decided (owner ruling, 2026-12-30, verbatim: "searchCandidateK (Recommended)") — the constant is `searchCandidateK`, its value (20) unchanged. The options as put, ~~**open**~~: (1) `searchCandidateK` (recommended: its own comment calls it the candidate pool size, and it keeps the `K` the retrieval calls take); (2) `searchPoolSize` (plain, drops the `k` convention); (3) `searchLegK` (says it is per leg; "leg" is fusion-code jargon). Each costs four lines on `main` and one in 0057 Phase 3's rebase | RC44's |
| RC47 | The old snapshot key at a live reader: a dashboard (`dash`, through `telemetry.ReadState`, `dashboard_reader.go:29`) reading the ring buffer of a server running another version (a binary swapped before the service restarts). The inventory found no config key, environment variable, flag, MCP tool parameter or output field, metric name or log field carrying the term, so the config-key cost the ruling named does not arise; this key is the only user-visible surface | decided (owner ruling, 2026-12-30, verbatim: "No compatibility (Recommended)") — no fallback and no notice: the dashboard reads `search_index` alone, and across a mixed-version window its index rows show empty or zero (0063 DB8). No code. The options as put, ~~**open**~~: (1) No compatibility (recommended): the dashboard reads the new key alone; during a skew its index rows show empty or zero until both sides run one binary. 0063 DB8 builds no compatibility for an existing dashboard data source or view; this record's own upgrade rows upgrade stored state rather than read old forms (RC39 replaces the stored triggers at boot, RC41 re-derives stored tools), and RC26 and RC42 leave an old service definition to an operator step. The 2026-11-12 ruling covers configurations; this row does not extend it, it cites 0063's dashboard ruling. Cost: no code; a cosmetic gap during a skew. (2) A generic notice: when the index block is absent, the tab says the server's version differs. Cost: about 10 lines and a test; new dashboard behaviour that 0063 rewrites. (3) Read the old key as a fallback (migrate on read). Cost: about 3 lines, and the old key in code needs a G1 exemption, which "no allowed list" rules out | RC44's tests (option 1); ~~(2) a test of the notice and a plant; (3) a fallback test and an exemption, against RC49~~ not chosen |
| RC48 | Badger `telemetry:bucket:<minute>` records written before the upgrade with the old key (30-day TTL, `internal/db/historical.go:15-57`), and the UDP snapshot broadcast, which carries the same map | out of scope: nothing reads either. `ComputeDatabaseTrending` (`internal/db/badger.go:2623-2672`), the buckets' only reader, copies `databases` and `llm_backplane` alone; the UDP sender binds loopback and has no consumer (0063, "Who reads the UDP path"), and 0063 DB11 deletes it. Stored records expire by their TTL; nothing migrates them | none |
| RC49 | G1's rule once the allowlist goes (record pass 4) | decided (owner ruling, 2026-12-30, "Rename the whole term": G1 needs no allowed list) — `recallAllowed`, `recallStorePhrases` and their stripping loop (`internal/handler/recall_removal_test.go:198-202`, `:229-236`) are deleted. Every line of a scanned file that matches `(?i)recall\|mcp_rec_url` fails, in production code, tests, templates, scripts and guides alike, whatever identifier embeds it. The scan's scope is unchanged (Phase 0 step 2's excluded paths and `CHANGELOG.md`, RC30); among scanned files the one exemption is the gate file itself (D2, ruled 2026-12-30) | G1 `TestNoRecallInRoot`, red on the built Phase 2b tree before RC44 (its 13 lines); plants PL3 (a `store.go` comment; no phrase exemption remains) and PL30 (`func newSemanticRecallClient() {}` in `internal/handler/diagnostic_handlers.go`, which the substring allowlist let through, pass 4) |

### Owner rulings, 2026-12-27 (RC27, RC28 and the two drafter calls)

* **RC27**, "Docs only (Recommended)". On a host that relied on the service
  definition's copy, the five servers lose `MCP_REC_URL` at the next `service
  update`, `refresh` or `reinstall`; their own logs then show recall disabled
  or unreachable, and MagicTools says nothing. Ruled: a CHANGELOG entry, a
  guide sentence and an operator checklist; no code, and nothing left for G1
  to allow. Not chosen: a one-line notice from the service commands (about 30
  lines, one recall-named constant in `cmd/`, against "Remove everything"), and
  a generic `service_env_passthrough` setting (a new feature in a removal
  record).
* **RC28**, "Rename all" (not the recommended option). Every fixture that uses
  `recall` as a server name is renamed, and G1 scans test files with the
  production rule. Not chosen: keeping the name in tests with G1 scanning them
  only for removed identifiers (recommended; no churn in search goldens or in
  files 0057 edits), and renaming only the four recall-like files. Cost
  accepted: about 150 lines over 18 test files, a possible re-baseline of
  search goldens (dated note in the PLAN's execution record), and a rebase
  with 0057 on `proxy_handlers_test.go` (whichever lands later rebases).
* **Drafter calls**, "Accept both (Recommended)": (1) the stored trigger set is
  replaced on upgrade, so the old `trigger:memory`, `:recall`, `:remember` and
  `:context` keys go (RC20); (2) the PLAN creates a root `CHANGELOG.md` starting
  at `v1.7.1` under the 2026-11-14 docs ruling (RC30). *(Note, 2026-12-30:
  0057 Phase 3 creates the file first, so RC30's "created first" branch
  applies and no `## v1.7.1` heading is added; see RC30.)*

**Ruling on the upgrade rows' test inputs, 2026-12-30.** The owner, verbatim: "why can't we remove them and clean the
code up". Read by the coordinator and recorded as the ruling: no recall-named inputs in tests at all; G1 keeps its
single exemption, the gate's own file. It amends the Test column of these rows, whose outcomes are unchanged:

* RC18: `TestDeriveCategory` asserts `mcp-server-atlas` to `plugin`; G1 proves the name clause is gone.
* RC20: the stale set is `atlas`, `zephyr`, `memory`, `remember`, `context` and `git`, each pointing at `atlas`,
  in place of the four old recall keys.
* RC39: the same kind of stale set, seeded before the boot sequence.
* RC41: the stored record is of a neutral-named server `atlas`, with a stale category, intent and negative
  triggers; a second leg holds LLM intelligence unchanged.

## Consequences

* Good, because 0053's R2 and R4 hold as written, and S4 carries no Recall call
  site.
* Good, because MagicTools makes no outbound network call it was not asked
  for, `self_check` stops making a live call, and one background connection
  and its retry logging go.
* Good, because a code path no test pinned leaves rather than being ported.
* Bad, because the five sibling servers lose recall, silently, on a host that
  relied on the service definition's copy of `MCP_REC_URL`, at that host's
  next definition refresh: the cost the owner accepted with Q3. RC27 (docs
  only) is how a user is told.
* Bad, because `query_compliance` with vector search off now always errors,
  `get_health_report`, `analyze_system_logs` and `self_check` lose their Recall
  counters, and `LRULimit` no longer self-tunes. `TokenSpendThresh`'s tuning
  had no producer.
* Bad, because new `servers.yaml` files offer no recall entry, and nothing
  records MagicTools' own health across restarts until CSSA does.
* Neutral, because a Windows task registered by an earlier release does not
  start after a bare binary swap until `service refresh` runs; ~~`service
  update` already runs it.~~ *(record pass 2, 2026-12-30: no `service update`
  exists and `update` does not run it; the operator runs `service refresh`
  before `update`, or `service reinstall` after it, RC42.)*
* Neutral, because stored triggers are replaced by the defaults at each boot,
  which matters only to a future `SaveTrigger` caller. *(Record pass 2,
  2026-12-30: true from RC39 on; before it, only at a global sync.)*
* *Record pass 2, 2026-12-30:* Bad, because every tool re-indexes and
  re-hydrates once on the first sync after the upgrade (RC41), and the
  operator has one more step per host (RC42).

### Confirmation

* Rows RC27 and RC28 were ruled on 2026-12-27; ~~the missing-case record review
  runs before the record is accepted.~~ *(record pass 2, 2026-12-30:)* the
  missing-case record review ran, and its five cases are rows RC39 to RC43,
  ruled by the owner the same day.
* Every decided row's test exists, failed on the tree before the change,
  passes after it, and catches its plant
  ([0062-PLAN-remove-recall-from-magictools.md](0062-PLAN-remove-recall-from-magictools.md)).
* G1, G2 and G3 pass on the changed tree, and each fails on a planted
  reference in a scratch copy.
* `go mod tidy -diff` is empty; `make check-records` and `make markdownlint`
  pass.

## Pros and Cons of the Options

### Remove (A) and every recall-specific part of (B) in a record of its own, before S4

* Good, because it is the owner's ruling (Q1, Q3), and mcplib's last
  unplanned use leaves before S4.
* Good, because it touches no `fleet/` file and waits on no tag.
* Bad, because it removes the template's recall entry and the service-env
  copy that the sibling servers rely on.

### Remove (A) only; keep recall as a managed child and `MCP_REC_URL` as a service-env pass-through

The assessment's recommendation before the owner ruled.

* Good, because sibling servers keep inheriting recall's URL.
* Bad, because recall-specific code stays (the card, the timeout, routing,
  the template entry), which the owner ruled out ("Remove everything").

### Remove (A) inside S4, as a re-ruled R8

* Good, because no extra record cycle.
* Bad, because it grows a change that cannot be split, and waits on CS3's tags
  and ~~go-mcp-lib v0.2.2~~ go-mcp-lib `v0.3.0` *(corrected 2026-12-30, as in
  Decision Drivers)*.

### Keep `RecallClient` behind an R2/R4 allowlist

* Good, because nothing user-visible changes.
* Bad, because mcplib and its direct go-sdk edge stay in the root, against the
  2026-12-13 ruling, and a later record still owes the move.

## More Information

**Rulings, 2026-12-27, verbatim, with what each was asked.**

* Q1 "New record 0062, before S4 (Recommended)": remove MagicTools' own
  `RecallClient` in its own record before 0053 (S4), so R2 and R4 hold with
  no allowlist.
* Q2 "Nothing now; CSSA later (Recommended)": no replacement; the keyword
  fallback goes, the three history counters go, `LRULimit` stops self-tuning;
  CSSA's store may hold health history later.
* Q3 "Remove everything": (A) and every recall-specific part of (B),
  including `MCP_REC_URL` handling and pass-through, with the stated cost "the
  other five servers silently lose recall".
* Q4 "Supersede 0061".
* RC27 "Docs only (Recommended)", RC28 "Rename all", and the two drafter calls
  "Accept both (Recommended)": see "Owner rulings, 2026-12-27" above.

**Relationships.**

* Supersedes [0061-MADR-point-recall-templates-at-api.md](0061-MADR-point-recall-templates-at-api.md)
  and its PLAN, neither built.
* Lands before [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md);
  resolves that record's question of R2 against `RecallClient`.
* Supersedes, in part, [0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md](0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md)
  row D25 and its scope line.
* Meets, in part, [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md)
  (the `self_check` row; C5 and C6).
* mcp-server-recall `0018-MADR-serve-http-endpoints-on-api.md` (pushed,
  untagged) serves the five sibling servers and recall's own CLI; this record
  neither blocks nor supersedes it.

**Follow-ups.**

* Cross-restart health history (the heartbeat, boot snapshot and crash
  record) in CSSA's store, if wanted: 0046, after CS4.
* The five sibling servers reach recall through their own configuration until
  their own go-mcp-lib records (owner, 2026-12-13: "we will address the mcp
  sub servers … in their own records on their own timelines").
* recall's 0018 tag: the owner's call, in that repository.

**Grounding.** Read at `5fa32a3` on 2026-12-27, from `git grep` and `git
show` only. No binary, service or live configuration was read.

**Record pass, 2026-12-30 (the PLAN's re-ground fixes).** The status stays
`proposed`. Each change cites the PLAN's "Re-ground, 2026-12-30" entry and the
landing order recorded in
[0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md)
record pass 3 (0057 Phase 3, then this record, then S4's code phases, then a
re-ground).

* RC30 and its test and plant PL23 follow the `CHANGELOG.md` 0057 Phase 3
  creates: a `### Removed` subsection inside `## Unreleased`, no `## v1.7.1`
  heading. The drafter call's "starting at `v1.7.1`" is not reached, because
  RC30's own "created first" branch applies.
* RC28 gains `internal/db/vectorsearch0057_test.go` (`recall:get_metrics`),
  19 files in all.
* The stale "go-mcp-lib v0.2.2" text (Decision Drivers; the third option's
  Bad line) reads `v0.3.0`. Re-read 2026-12-30: go-mcp-lib's tags are
  `v0.1.0`, `v0.2.0` and `v0.2.1`; `fleet/go.mod` requires `v0.2.0`
  (`fleet/go.mod:8`); the owner ruled on 2026-12-30, "v0.3.0 (Recommended)",
  that S4's code phases wait for `v0.3.0` (0053 R14).
* No decided row changes outcome; this record still needs no fleet or
  go-mcp-lib tag.

**Record pass 2, 2026-12-30 (the missing-case record review and the owner's
rulings on it).** The review read this record against the code at `1237753`
and found five missing cases, C62-1 to C62-5, with two contradictions (RC20
and the Consequences assumed a seeding at boot; RC26 named a `service update`
command that does not exist). The owner ruled each case on 2026-12-30,
verbatim:

* C62-1 (Q1): "Seed at boot (Recommended)". Row RC39.
* C62-2 (Q2): "Retry like other sweeps (Recommended)". Row RC40.
* C62-3 (Q3): "Version the derivation (Recommended)". Row RC41.
* C62-4 (Q4): "Operator step, docs only (Recommended)". Row RC42.
* C62-5 (Q5): "Separate commits (Recommended)". Row RC43.

Changed: the frontmatter (`status: accepted`, `date`, `consulted`); the
Decision Outcome's sibling-server bullet and its status paragraph; rows RC19,
RC20, RC26 and RC28 (struck text and dated notes, no outcome reversed); row
RC38 (a note on 0063's C63-3); rows RC39 to RC43 added; Consequences;
Confirmation. Not changed: every other row's outcome. No row is open, so the
record is `accepted`. Its PLAN maps one test to each new row and stays
`proposed` until the owner approves it.

**Record pass 3, 2026-12-30 (the PLAN's Deviation 3).** The owner, verbatim:
"Re-plan Phase 2's file list". RC12 named constants orphaned by RC7 to RC11
only, while the build found helpers orphaned by RC9, RC11 (Deviation 1,
ruled "Delete it, add the file (Recommended)") and RC16 (Deviation 3). RC12's
input now covers any helper any row's deletion leaves unused; its outcome
(deleted) and gate (golangci-lint `unused`) are unchanged. No other row
changes, and no row is open. The PLAN's Deviation 3 entry lists the files
added to Phase 2b and the evidence for each.

**Record pass 4, 2026-12-30 (Phase 2b's code review and the rename ruling).**
Phase 2b's code review approved the phase with two minor findings: G1's
allowlist strips RC35's tokens as substrings (`recall_removal_test.go:229-231`),
so it is not token-exact as RC35 and the PLAN's PL3 claim; and the PLAN's RC18
map row and Phase 2 step 1 predate D2's neutral inputs. The owner, verbatim:
"Fix first, then commit". Pass 4 confirmed the first finding on a scratch copy:
a planted `func newSemanticRecallClient() {}` passes G1, and whole-identifier
matching catches it but also fails four existing lines whose compounds
(`semanticRecallSnapshot`, `TestSemanticRecallSnapshotFields`) RC35 did not
list. The owner, verbatim: "Rename the whole term".

Changed: the frontmatter (`status: proposed`, `consulted`); the Inventory's "Not
Recall" paragraph, RC28 and RC35 (dated notes, struck text); the Decision
Drivers and Decision Outcome; rows RC44 to RC49 added. Open: RC45 (the
snapshot block's new term), RC46 (the constant's new name) and RC47 (the old key
at a live reader). The record returns to `accepted` when they are ruled. Not
changed: every other row's outcome. The inventory found the term in 13 scanned
lines, all internal identifiers or comments apart from one telemetry snapshot
key, and no config key, environment variable, flag, tool field, metric or log
field.

**Build pass 5, 2026-12-30 (the rulings on RC45 to RC47).** The owner,
verbatim: RC45, "search_index (Recommended)"; RC46, "searchCandidateK
(Recommended)"; RC47, "No compatibility (Recommended)"; and "Build pass 5
(Recommended)". Changed: the frontmatter (`status: accepted`, `consulted`); the
Decision Drivers; the Decision Outcome's status paragraph; rows RC45, RC46 and
RC47 (decided, the options kept as put); RC44's Test column (the two test
names). Not changed: every other row's outcome. No row is open, so the record
is `accepted`. The PLAN's "Phase 2b, pass 5" entry carries the build.
