---
status: accepted
date: 2026-12-30
decision-makers: repository owner
consulted: "the read-only assessment of 2026-12-27 (this repository at 5fa32a3, mcp-server-recall at 4f79a8c, mcplib v1.4.1 from the module cache, the sibling servers' serve.go); the 0053 re-open assessment of the same day; record pass 2026-12-30: the PLAN's re-ground of 2026-12-30 at 0b8e7c0, 0057 Phase 3's branch m0057-p3 at 4e26783 with its working copy of CHANGELOG.md and internal/db/vectorsearch0057_test.go, go-mcp-lib's tags, fleet/go.mod at 0b8e7c0, and 0053-MADR's record pass 3; record pass 2 (2026-12-30): the missing-case record review of 0062, 0053 and 0063 at 1237753 (cases C62-1 to C62-5) and the owner's rulings on it of 2026-12-30"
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
"recall" in its information-retrieval sense.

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

~~This record is `proposed`: no row is open (RC27 and RC28 were ruled on
2026-12-27, see "Owner rulings"), and it awaits the missing-case record review
before it can be `accepted`.~~ *Record pass 2, 2026-12-30:* the missing-case
record review ran (cases C62-1 to C62-5), the owner ruled each case, and the
rulings are rows RC39 to RC43. No row is open, so this record is `accepted`.
Nothing is built until the owner approves the PLAN and says `proceed` or
`do phase N`.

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
| RC12 | `config.ResolveRecallURL`, the three handler constants, and any constant RC7 to RC11 leave unused | decided: deleted | G1; golangci-lint `unused` |
| RC13 | `MCP_REC_URL` in MagicTools' own environment | decided: MagicTools never reads it. It is not stripped from a child's environment: `prepareProcessEnvironment` passes MagicTools' environment and then `servers[].env` to every child, and stripping one name would itself be recall-specific code | `TestChildEnvironmentInheritsThenOverlays`: a neutral variable set in the test process reaches the child's environment, and the same key in `servers[].env` overrides it |
| RC14 | The template entries (`templates.go:565-583`, `:891-909`) | decided (owner Q3): deleted with their header comments. New `servers.yaml` files have no `recall` entry | G1; the existing `init` tests that seed `DefaultServersTemplate()` stay green |
| RC15 | The commented `MCP_REC_URL` lines, the two key descriptions and socratic's "Integrates with Recall …" sentence | decided (owner Q3): deleted; the socratic description keeps its first sentence | G1 |
| RC16 | The dashboard "Memory DB (Recall)" card and its data | decided (owner Q3): the card, `recallSess`, `fetchRecallDBMetrics` and the `databases.recall` key deleted; no child is polled for `get_metrics`; the "Orchestrator DB (MagicTools)" card is unchanged | `TestSnapshotDatabasesHoldOnlyOrchestrator`: `buildBaseSnapshot`'s `databases` keys are `magictools`, `is_healing`, `sync_out_of_sync`. `TestRenderDatabasesShowsOrchestratorOnly`: a snapshot that also carries another key under `databases` renders the MagicTools card alone |
| RC17 | The connect timeout | decided (owner Q3): 10 s for every server | G1 (no server-name check in `internal/client`) |
| RC18 | A server's category from its name | decided: a name containing "recall" no longer maps to `memory`; a name containing "memory" still does | `TestDeriveCategory`, amended: `mcp-server-recall` → `plugin`; `memory-store` → `memory` |
| RC19 | Synonyms and exclusion phrases | decided: the `recall` synonym entry deleted and "recall" dropped from the `memory` synonyms; the phrase "recall memory" becomes "store memory" and "recall context" becomes "remember context", so every exclusion list keeps six phrases. ~~Tool intents are re-derived at each tool's next sync~~ *(record pass 2, 2026-12-30: false for a tool whose schema has not changed, review C62-3; stored records reach the new derivation through RC41)* | `TestGenerateNegativeTriggers` (six per category, unchanged); G1 |
| RC20 | Default triggers, and triggers stored by an earlier release | decided: the four `recall` defaults deleted. `PopulateDefaultTriggers` replaces the stored set: in its one transaction it deletes every `trigger:` key not in the defaults, then writes the defaults. Valid because `SaveTrigger` has no production caller; a future caller needs its own record. Owner, 2026-12-27, "Accept both (Recommended)": the stored set is replaced on upgrade, so the old `trigger:memory`, `:recall`, `:remember` and `:context` keys that point at `recall` go. *Record pass 2, 2026-12-30:* "on upgrade" assumed a seeding at boot that does not exist (review C62-1); RC39 adds it, and RC40 runs the replacement with conflict retry | `TestPopulateDefaultTriggersReplacesSet`: a stale `trigger:` key, a non-default key and each of the four old recall keys are gone, every default is present; plant PL20 |
| RC21 | Tool schema examples (`inventory.go:25`, `:192`, `:232`) | decided: `'ddg-search'` and `'ddg-search:search_web'` | G1; the existing schema and inventory tests |
| RC22 | Comments naming recall (`proxy_handlers.go:46`, `main.go:1461-1462`, `boot_spans.go:9`) | decided: reworded without it | G1 |
| RC23 | An existing `servers.yaml` with a `recall` entry | decided: it starts and is proxied like any server: 10 s connect, `plugin` category unless its name contains "memory", no dashboard card | G1 (no name check left); the existing generic sync and proxy tests |
| RC24 | A sibling's `servers[].env.MCP_REC_URL` | decided: passed to that child like any other key | RC13's test |
| RC25 | The service definitions and `serviceEnvKeys` | decided (owner Q3): `MCP_REC_URL` removed from the systemd unit, the launchd environment, the Windows task arguments, `serviceEnvKeys` and `serve`'s flag help; `resolveRecallURL` and the `RecallURL` template fields deleted. `MCP_SOC_URL` unchanged (socratic's, not in this record) | `TestServiceEnvKeysExact`: the list is `MCP_SERVICE_MODE`, `MCP_ENDPOINT_IDE_PORT`, `MCP_SOC_URL`; the fixtures at `service_task_definition_test.go:157`, `:235`, `:277`, `:294`, `service_task_phase3_test.go:320-322` and `service_hardening_test.go:44` move to `MCP_SOC_URL` or go |
| RC26 | A definition installed by an earlier release that still holds `MCP_REC_URL` | decided (no-compatibility ruling): launchd and systemd keep setting it, so it keeps reaching MagicTools and its children, until the definition is re-rendered; ~~`service update` runs the new binary's `service refresh`, which drops it~~ *(record pass 2, 2026-12-30: no `service update` command exists, and `update`'s reconcile does not run `service refresh`, review C62-4; the definition is re-rendered by the operator step of RC42)*. A Windows task's `--service-env MCP_REC_URL=` is refused by `serve` like any unlisted key (0026 D4), so that task does not start until `service refresh` has run. No alias or ignore path | the existing refusal test (an unlisted key is refused before any value is set); `TestServiceEnvKeysExact`. ~~The PLAN's Phase 0 confirms `service update` refreshes before it restarts~~ *(2026-12-30: RC42's test instead)* |
| RC27 | How a user of the five sibling servers learns that the service definition no longer carries `MCP_REC_URL` | decided (owner, 2026-12-27, "Docs only (Recommended)"): no code. The CHANGELOG's `### Removed` entry names recall, the five servers and the fix (set `MCP_REC_URL` in each server's `servers[].env`; add recall as an ordinary entry if it should run under MagicTools); the guide carries RC29's generic sentence; the PLAN's operator checklist moves the value on the owner's hosts before the upgrade. Cost accepted: a host that skips the note loses sibling recall silently | `TestChangelogNamesRecallRemoval`: `CHANGELOG.md` has `## Unreleased`, `### Removed`, the words `MCP_REC_URL` and `servers[].env`, and the five server names; G1 over `docs/guides/` holds RC29's sentence; plants PL22 (sentence removed from the CHANGELOG) and PL5 |
| RC28 | Test fixtures that use `recall` as a sample server name | decided (owner, 2026-12-27, "Rename all", not the recommended option): every such fixture, about 150 lines in the 18 test files that name it at `5fa32a3` (listed in the PLAN's Files), is renamed to one neutral name that matches no category rule (not "recall", not containing "memory"; Phase 0 fixes it). G1 scans `_test.go` files with the production rule: "recall" and `MCP_REC_URL` fail there too, apart from RC35's tokens and the gate file itself. A search golden that changes is re-baselined with a dated note in the PLAN's execution record explaining why (the name's text fed the ranking, not a behaviour change). *(Record pass 2, 2026-12-30: the rename lands in its own commit before RC18 and RC19, so a golden's change can be attributed; RC43.)* `proxy_handlers_test.go` is also edited by 0057: whichever of 0057 and 0062 lands later rebases onto the other's file (RC33's rule); the same holds for `removal0056_test.go`, which 0057's Q2 touches. *Note, 2026-12-30 (the PLAN's re-ground of 2026-12-30; the landing order in 0053's record pass 3, 0057 Phase 3 before this record):* 0057 Phase 3 adds `internal/db/vectorsearch0057_test.go`, which names `recall:get_metrics` as a fixture URN three times (`:47`, `:49`, `:63` on 0057's branch `m0057-p3` at `4e26783`). It joins the renamed files, 19 in all: the URN's server part takes the same neutral name, and its tests pass unchanged apart from the name | G1 `TestNoRecallInRoot` with the test-file scope; the renamed files' own tests pass unchanged apart from the name; plant PL24 |
| RC29 | User docs | decided: `configuration.md:206` row deleted, and the `servers[].env` section gains: "A sub-server that needs another service's URL reads it from its own environment: set it in that server's `servers[].env`." `mcp-tools.md:69` drops "or Recall fallback"; `cli-reference.md:136` reads "Socratic endpoint"; `services-and-transports.md:83` names `MCP_SOC_URL` only; `getting-started.md:57-58`'s example becomes `ddg-search` / `mcp-server-duckduckgo` | G1 over `docs/guides/` |
| RC30 | The changelog | decided (owner, 2026-11-14, "Docs kept current across the fleet"): the repository has no root `CHANGELOG.md`; this record creates one, starting at the latest tag `v1.7.1`, with `## Unreleased` / `### Removed` naming every user-visible change in RC3 to RC11, RC14 to RC21, RC25 and RC26, and the sibling-server consequence. If another record has created it first, the entry is added there. Owner, 2026-12-27, "Accept both (Recommended)". *Note, 2026-12-30 (the PLAN's re-ground of 2026-12-30; landing order, 0053 record pass 3):* 0057 Phase 3 lands before this record and creates the root `CHANGELOG.md`, so the "created first" branch above is the one built. As 0057 Phase 3 leaves it (branch `m0057-p3` at `4e26783`, with its working copy of 2026-12-30), the file is `# Changelog`, then `## Unreleased` holding `### Changed` and `### Breaking changes`, and no `## v1.7.1` or other version heading. This record adds a `### Removed` subsection inside `## Unreleased`, after the subsections already there, with the entry; it adds no `## v1.7.1` heading and does not edit 0057's entries | `TestChangelogNamesRecallRemoval` ~~(also asserts a `## v1.7.1` heading after `## Unreleased`)~~ *(2026-12-30:)* asserts a `## Unreleased` heading, a `### Removed` heading after it and before the next level-2 heading or the end of the file, and RC27's words inside that subsection; G1 excludes `CHANGELOG.md`; plants PL22 and PL23 ~~(the `## v1.7.1` heading removed)~~ *(2026-12-30:* the `### Removed` subsection moved below a new `## v1.7.1` heading after `## Unreleased`, so it is no longer unreleased) |
| RC31 | `go.mod` and `go.sum` | decided: unchanged. mcplib stays required until S4 | `go mod tidy -diff` empty |
| RC32 | 0053 | decided: after this record, every root mcplib importer is one of S4's: `main.go` (`NewStdioPipeline`, R7), `diagnostic_handlers.go` (`RegisterDiagnosticTool`, R9), `sync_save_helpers.go` (R10), `internal/logging/buffer.go` (R9), `internal/util/io_test.go` (R7). 0053's R8 note of 2026-12-22 and its PLAN deviation 1 are superseded; S4 replaces G2 with R2's `TestNoMcplibImports` | G2 |
| RC33 | Files shared with 0057, HFSC P6, CSSA CS4, 0025 Phase 6 and 0047 LV3 (`main.go`, `diagnostic_handlers.go`, `inventory.go`, `proxy_handlers.go`, `badger.go`, `dashboard_views_mid.go`, `snapshot_helpers.go`, `health_monitor.go`) | decided: whichever lands later rebases (0046's shared-file rule). No `fleet/` file is touched | Phase 0 records the overlap at its start head |
| RC34 | Other records | decided: 0061 superseded (dated notes in its MADR and PLAN); 0056 D25's clause and its scope line `:24` superseded for the heartbeat, priming, boot snapshot and the `get_metrics` poll; 0025's `self_check` row met for its Recall half, C5 and C6's Recall legs moot; dated notes on 0056 and 0025 added by the PLAN. mcp-server-recall `0018-MADR-serve-http-endpoints-on-api.md` is another repository's; its tag stays the owner's call | `make check-records` |
| RC35 | "recall" in its information-retrieval sense | out of scope: not Recall. G1 allows exactly the tokens `semantic_recall`, `semanticRecall`, `SemanticRecall`, `searchRecallK` and the three comment phrases in `internal/vector/store.go` | G1's allowlist plant (PLAN) |
| RC36 | mcplib mentions that are not Recall (S4's rows, `fleet/` comments, `internal/redact`, `internal/provider`, the publish pin, the installers' comments) | out of scope: 0053 and 0055 own them | none |
| RC37 | `fleet/` (the `recall persistence engine` test domain, `fleet/CHANGELOG.md`) | out of scope: another module, where CS3 is building; no `fleet/` file changes | G1 excludes `fleet/` |
| RC38 | Cross-restart health history (what the heartbeat, boot snapshot and crash write gave) | out of scope now (owner Q2): a follow-up for CSSA's store (0046). *Note, 2026-12-30 (record review contradiction 8; 0063 row C63-3):* after 0063 deletes the Badger metric-history writer and its trend helpers, nothing in MagicTools keeps cross-restart history until CSSA's store holds it; the rebuilt dashboard's trends come from CSSA series windows (0063 O2) | none |
| RC39 | Stored `trigger:` keys after an upgrade, when no global sync runs (record pass 2; review C62-1: `PopulateDefaultTriggers` has one caller, `SyncEcosystem` at `internal/client/sync_manager.go:81`, reached only from `sync_servers` and a no-name `reload_servers`; boot calls `SyncServer` per server, `cmd/mcp-server-magictools/main.go:1506`, `:1587`, which never seeds triggers) | decided (owner ruling, 2026-12-30, verbatim: "Seed at boot (Recommended)") — `executeBootSequence` calls `PopulateDefaultTriggers` before the per-server syncs; the global-sync call stays. The stored set is therefore replaced at every boot, so the four old recall keys go at the first boot of the new binary. The Consequences' "at each boot" now holds; the Rollback text is corrected (the old binary re-seeds only at a global sync) | `TestBootReplacesStaleTriggers`: a store holding a stale `trigger:` key and the four old recall keys, after the boot sequence runs with no global sync, holds exactly the defaults. Plant PL25: the boot call removed |
| RC40 | Two global syncs at once (`sync_servers` and `reload_servers` take no lock, `internal/handler/sync_handlers.go:24-41`, `:228-242`), now that RC20's replacement reads and deletes inside one transaction (record pass 2; review C62-2: `s.update` has no conflict retry, `internal/db/badger.go:436-438`; a conflict is only logged, `:2377-2378`) | decided (owner ruling, 2026-12-30, verbatim: "Retry like other sweeps (Recommended)") — the replacement runs through `UpdateWithRetry`, as `PruneOrphanedIntelligence` does (`badger.go:1921`; retry loop `:564-589`); a conflicting run retries and both runs end with exactly the defaults stored | `TestPopulateDefaultTriggersConcurrent`: two goroutines replace the set at once from a stale store; both return nil and the store holds exactly the defaults; repeated under `-race -count=50` with `GOMAXPROCS=2`. Plant PL26: the replacement back on `s.update`, so one run returns `ErrConflict` |
| RC41 | Stored `Category`, `Intent` (the expanded synonyms) and `NegativeTriggers` of a tool whose schema has not changed (record pass 2; review C62-3: the sync skips purge and save on an unchanged composite hash, `internal/client/sync_save_helpers.go:281-288`, built from `SchemaHash` only, `:270-279`; static hydration returns early on `hydrated:v3` with a matching schema hash, `:378-381`; `ReindexAllTools` at boot, `main.go:1448`, rebuilds Bleve from those records) | decided (owner ruling, 2026-12-30, verbatim: "Version the derivation (Recommended)") — `hydratorVersion` moves to `hydrated:v4` (`internal/client/sync_helpers.go:321`), and a derivation version is folded into `compositeSyncHash`, so every tool re-indexes and re-hydrates once after the upgrade and RC18 and RC19 reach existing stores. LLM-hydrated intelligence is kept. Cost accepted: one full re-index on the first sync | `TestStaleDerivationRehydrates`: a stored record of a recall-named server with category `memory`, a "recall" synonym in its intent and "recall memory" among its negative triggers, synced with an unchanged schema, is stored with RC18's category, RC19's synonyms and phrases, and its LLM-hydrated fields unchanged. Plants PL27 (the derivation version left out of the hash) and PL28 (`hydratorVersion` left at `hydrated:v3`) |
| RC42 | The upgrade path RC26 relies on (record pass 2; review C62-4: no `service update` command exists, `docs/guides/cli-reference.md:113-126`; `update` reconciles the service and "does not spawn service refresh", `cmd/mcp-server-magictools/update_service.go:128-139`; on Windows the new `serve` refuses the old task's `--service-env MCP_REC_URL=`, the health wait fails and `update` rolls back, `update_service.go:17-23`, `:108-126`) | decided (owner ruling, 2026-12-30, verbatim: "Operator step, docs only (Recommended)") — no code. Before `update`, the operator runs `service refresh` from a shell with `MCP_REC_URL` unset, which drops the argument; or runs `service reinstall` after it. RC26's text, the PLAN's Phase 0 step 4, the Rollout checklist and the CHANGELOG entry say so and name no `service update` | `TestChangelogNamesRecallRemoval`, extended: the `### Removed` entry names `service refresh` and `service reinstall`, and the file nowhere contains `service update`. Plant PL29: the entry says "upgrade with `service update`" |
| RC43 | Two Phase 2 changes that can each move the search goldens: RC19's synonyms and phrases (a ranking change) and RC28's fixture rename (record pass 2; review C62-5) | decided (owner ruling, 2026-12-30, verbatim: "Separate commits (Recommended)") — RC28's rename lands as its own step and commit before RC18 and RC19, and the goldens are re-baselined only there, with RC28's dated note. RC19's later commit either leaves every golden unchanged or carries its own dated re-baseline note naming RC19 as the cause, with the old and new expected values | none of its own: a commit-order row. The execution record shows the rename commit before the RC18 and RC19 commit, each with its own golden run (`search_golden_test.go`, `search_integration_test.go`, `search_domain_test.go`, `domain_visibility_test.go`, `embedding_text_test.go`, `snapshot_search_test.go`) and its own re-baseline note or none; no plant |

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
