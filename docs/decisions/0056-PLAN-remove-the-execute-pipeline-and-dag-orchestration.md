---
status: accepted
date: 2026-12-24
associated-madr: "0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md"
---

# Plan: remove the execute_pipeline DAG orchestration

Associated MADR: [0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md](0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md) (the 2026-12-20 revision). Row ids D1–D26 are that record's (*record passes 2026-12-23:* D1 to D46 now; *2026-12-24:* D1 to D49).

**Nothing in this plan runs until** (a) 0056 is `accepted`, ~~(b) the owner has ruled the one open row (D26/O10, sequencing), and~~ (*Record pass 2026-12-23:* D26 was ruled on 2026-12-20; rows D27 to D33 are open instead, and the gates are listed under Prerequisites) (b) ~~the owner has ruled D27 to D33, and~~ (*Record pass 2026-12-23, rulings:* D27 to D33 were ruled the same day; none is open; *Record pass 2026-12-23 (missing-case review):* D46 was ruled the same day; *Record pass 2026-12-23, acceptance:* 0056 is `accepted` and this PLAN approved (status `accepted`, this repository's word for an approved PLAN); the build starts only after HFSC P5 and CSSA CS2 have committed their `Makefile` and `docs/README.md` changes, D33 and D45) and (c) the owner says `proceed` (repo convention: a PLAN is never self-activating). *Re-ground at `f7efcdf` (2026-12-24):* (a) is not met again: the re-ground found row D47, `open`, and the MADR is `proposed` until the owner rules it and re-accepts; this PLAN's approval is kept, and step 4.5 takes D47's ruling (deviation 2). *Owner ruling 2026-12-24:* D47 decided ("Add the lines + a docs grep gate (Recommended)") and the MADR `accepted` again, so (a) is met; the branch is built and fast-forwarded per deviation 3. *Phase 1 pass 1 stops, owner rulings 2026-12-24 (deviation 4):* ~~(a) is not met again: row D48 (the calibration's input source) is `open` and the MADR `proposed`; Phase 1 pass 2 runs, from the current tree, once the owner rules D48 and re-accepts.~~ *Owner ruling 2026-12-24 (deviation 5):* D48 decided ("GlobalToolTracker, no new collection (Recommended)") and the MADR `accepted` again (49 rows, 0 open), so the entry gate (a) is met; Phase 1 pass 2 runs from the current tree. D8 (the `PROXY-M2` deletion) is written as decided; the owner's veto window is MADR acceptance. If D8 is flipped to the verb-list option, Phase 2 step 6 changes shape and nothing else does.

Grounding: every claim below about the current tree was read or grep-verified on 2026-12-20 (see the MADR's consulted line). The 0050 census numbers are quoted, not re-derived; where this plan depends on them it says so. Line numbers drift; locate by symbol, not by line.

## Grounding Reference

*Record pass 2026-12-23.* Every file, line, symbol and count in the MADR and this PLAN, re-read at `b885a26` from a `git archive` of HEAD (the working tree carries other streams' uncommitted work and was not read for this). 68 cites: 51 held, 8 moved, 5 changed, 4 gone. Moved cites are updated in place with a dated note; changed and gone cites are the MADR's open rows D27 to D33. Line numbers drift: Phase 0 step 0.0 re-reads this table before any edit. *Re-ground at `f7efcdf` (2026-12-24):* every row was read again at `f7efcdf`; the results, and the rows annotated in place, are under "Re-ground at `f7efcdf`" below this section's tables.

| # | Where | Cite (2026-12-20) | At `b885a26` | HEAD location | Note |
| ---: | :--- | :--- | :--- | :--- | :--- |
| 1 | MADR consulted | `proxy_service.go:96-141` | held | calls :100-114, `failClosedForMutator` :124-133 |  |
| 2 | MADR consulted | `proxy_service_timeout.go` | held | MUTATOR branch :18-20, default 120 s :12 |  |
| 3 | MADR consulted | `align_tools_helpers.go:68-91` | held | `alignIsMutativeTool` :89, `Role` leg :90, call :44 | file touched by `fd95c63`; cite still inside |
| 4 | MADR consulted | `align_tools_resolve_helpers.go:230-245` | held | `CheckFailureProximityBatch` :238 |  |
| 5 | MADR consulted | `dashboard_views_mid.go:12-160` | held | tab 3 :12-156, renderers :14-118 |  |
| 6 | MADR consulted | `client/snapshot_helpers.go:70-90` | held | `dag_status` :84 |  |
| 7 | F1 | `pipeline_taxonomy.go:24,51` | moved | `hydrateRoleAndPhase` :87, `Role` writes :107, :129 | updated in place |
| 8 | F1 | `Role` has one writer | held | only :107 and :129 |  |
| 9 | F1 | every other `Role` reader is Tier 1 | moved | also Tier 2 (D8-D10 sites) and `db/index.go:123`, `db/badger.go:1578-1580` (lexical haystack with `Requires`, `Triggers`) | substance held; extra D4/D13 fallout sites named |
| 10 | F1, D8 | predicate `record.Role == roleMutator` | held | `proxy_service.go:129` |  |
| 11 | F2, D7 | mutation-mandate chain | held | `proxy_pipeline_helpers.go:104-168` (`IncrementMutationDepth` :134, `SpliceNodes` :146, `outcomeDAGState` :161); call `proxy_handlers.go:448`; `constants.go:56` | test `proxy_pipeline_helpers_test.go:60,192` not named in the PLAN |
| 12 | F3 | `RecordSynergy` callers | held | `execute_pipeline_run_helpers.go:101`, `audit_report_helpers.go:174` |  |
| 13 | F3, D12 | `GetSynergy` callers: `edge_weights.go`, `pipeline_swarm_helpers.go` | moved | `dag/edge_weights.go:28`; `self_correct.go:51` and `:336`; not `pipeline_swarm_helpers.go` | every caller still deleted; updated in place |
| 14 | F3 | `GetIntentToolScore` / `RecordIntentOutcome` callers | held | `pipeline_swarm_helpers.go:123`; `execute_pipeline_run_helpers.go:80` |  |
| 15 | F3 | `RecordFailureAnchor` caller `pipeline_swarm_helpers.go` | moved | `execute_pipeline_run_helpers.go:105`; `PruneFailureAnchors` at :113 | Tier 1 either way; updated in place |
| 16 | F3 | `CheckFailureProximity*` callers | held | `pipeline_swarm_helpers.go:349`, `align_tools_resolve_helpers.go:238` |  |
| 17 | F4, D16 | `renderPipelineOpt` reads only `opt_metrics` | changed | `dashboard_views_mid.go:15`; HFSC card :26-32, CSSA card :34-38 | 0044 P6 (U3) removes the HFSC card, 0046 CS4 (I2, I3) `cssa_sync` and the CSSA label: D28 |
| 18 | F4, D6 | `dag_status` written only at `snapshot_helpers.go:84` | held | :84; read at `dashboard_views_mid.go:119` |  |
| 19 | F5, D21 | `roleTagStripperIndex` | held | `db/index.go:35`, `:105` |  |
| 20 | D1, PLAN 1.1 | Tier 1 file set | held | all present; `internal/dag/` 4 files + 3 tests |  |
| 21 | PLAN 1.1 | `internal/handler/pipeline_session_testseam.go` | moved | `internal/db/pipeline_session_testseam.go` | path corrected in place |
| 22 | D2 | 18 tools, the four entries | changed | `inventory.go:401,450,483,512`; `inventory_test.go:18`, `inventory_schema_draft_test.go:24` assert 18 | 0044 I5 adds four HFSC tools: D27 |
| 23 | D2 | tool and `urn*` constants | held | `constants.go:12-14` (no `toolCrossServerQualityGate`), `:23-31` |  |
| 24 | D2 | `RegisterPipelineTools` | held | `pipeline_tools.go:37`; `main.go:462`; 4 tests |  |
| 25 | D3, D22 | `pipeline-start`, `RegisterPrompts` | held | `prompts.go:11-13`; `main.go:463` | the same file holds the downstream prompt middleware: D37 |
| 26 | D4 | `bleveSchemaVersion` v7 | held | `db/index.go:316`; `.schema_version` :346-351 |  |
| 27 | D4 | `role`/`requires`/`triggers` mappings | held | `db/index.go:254,264,268` |  |
| 28 | D4 | `intent_cache` mapping and pruning | held | `db/index.go:143,299,527-548`; `db/io_helpers.go:147` |  |
| 29 | PLAN 2.1 | `intentCacheType` wiring | moved | no such symbol; `SyntheticIntent` type :133-145 returns `intent_cache` at :143 | updated in place |
| 30 | D5 | recall miner | held | `hydrator_recall_helpers.go:14,26,205`; `hydrator.go:539-540` |  |
| 31 | D5 | intelligence constants | held | `intelligence/constants.go:5-10` |  |
| 32 | D5 | static `execute_pipeline` seed | held | `hydrator_sweep_helpers.go:226` (`case toolStageExecutePipeline`) |  |
| 33 | D5 | `IndexSyntheticIntent`, `SearchSyntheticIntents`, `GhostResult` | held | `db/index.go:505,576,582` |  |
| 34 | D6, PLAN 2.2 | tracker call sites | held | `proxy_handlers.go:362-363,405`; `proxy_pipeline_helpers.go:27,46-50,186-187,255-256` |  |
| 35 | D6 | surviving telemetry | held | `telemetry.go:224` `AddLatency`; `error_taxonomy.go:49` `RecentErrors` (a package var); `tool_metrics.go:23`; `route_metrics.go:22` |  |
| 36 | D8 | `proxy_service.go:124-133` | held | :124-133 |  |
| 37 | D8 | `proxy_handlers.go:392-394` | moved | :398-400 | `fd95c63` shifted it; updated in place |
| 38 | D9 | timeout MUTATOR branch | held | `proxy_service_timeout.go:18-20` |  |
| 39 | D10 | `alignIsMutativeTool` role leg | held | `align_tools_helpers.go:90` |  |
| 40 | D11 | `role*` constants, `hydrateRoleAndPhase` call | held | `constants.go:36-43`; `sync_save_helpers.go:211` |  |
| 41 | D12, PLAN 3.1 | `self_correct.go` symbols, keep-list | held | :20-46, :187-331; keep :83, :151, :173, :341 |  |
| 42 | D12, PLAN 3.4 | Badger synergy store, call at `badger.go:558` | held | `badger.go:63-64,207,301,322-337,390,558`; `db/io_helpers.go:105` |  |
| 43 | D12 | `pruneSynergyOnGCTick` | held | `gc_helpers.go:35,84` |  |
| 44 | D12, PLAN 3.5 | `vector/store.go`; two `searchScored` call sites revert | moved | :29, :446, :721, :729, :761-763; only :729 reverts, :762 is inside `SearchFailureAnchors` | annotated in place |
| 45 | D12 | grep-clean for `Synergy` | changed | `config.go:304-306,580-582,717-719,1292-1308`, `templates.go:151-153`, `watcher.go:216-218`; only reader `pipeline_swarm_helpers.go:149-154` | D30. *Re-ground at `f7efcdf`:* holds; also `templates.go:148-150` (the comment block), and `normalizeRRFBiases` keeps `:1311-1316` (`ScoreFusionAlpha`); tests `config_test.go:421-422`, `handler/common_test.go:34-36`, `handler/live_activation_test.go:220-256`, `:397-399`, `:434` |
| 46 | D13 | `ToolRecord` DAG fields | held | `badger.go:103-113` |  |
| 47 | D14 | `DomainPipelineOrchestration` | held | `badger.go:47-48`; `domain_visibility.go:40`; `db/index.go:440-446`; two tests |  |
| 48 | D16, PLAN 4.3 | four DAG renderers, `buildOrchestrationTab` | held | `dashboard_views_mid.go:43-118`; `dashboard.go:70,206`; `dashboard_views_extra_test.go:47` |  |
| 49 | D17 | `pipeline-session:` keys | held | `db/pipeline_session.go:28` |  |
| 50 | D18 | `fleet/recall` deletion | held | done in ~~`8c00030`~~ `1854ec7` (*re-ground at `f7efcdf`:* `8c00030` is not reachable from `main`; `fleet/v0.3.0` releases the removal); remaining text mentions in `fleet/CHANGELOG.md`, copy-diff script and fixtures, plants, as the slice intended |  |
| 51 | D19 | `proxy_pipeline_helpers.go` survivors | held | ring buffer :95, dispatch failure :170-187, breaker :194, trace :208-220, sizes :227 | 0044 and 0046 shared-file tables name this file: overlap |
| 52 | D20 | `buildDAGDiscoveryQueries` | held | `index_query.go:89-104`, call :192 |  |
| 53 | D20 | `SyntheticIntents` stays | held | `embedding_text.go`, `badger.go:1574` |  |
| 54 | D23, PLAN 4.5 | docs to edit | held | `README.md:56,190`; `CLAUDE.md:59`; `mcp-tools.md:92-114,193`; `getting-started.md:110,148`; `repository-assessment.md:48`; `dashboard-and-observability.md:34`; `Makefile:63`; ~~`configuration.md` none~~ (*re-ground at `f7efcdf`:* `configuration.md:58-59`, `:219-224` describe D30's keys; also `README.md:13`, `:162`, `mcp-tools.md:202`, `repository-assessment.md:99-101`, `:107`, `:112-115`, `:228`) | *Re-ground at `f7efcdf`:* changed: MADR row D47, open |
| 55 | D23, PLAN 5.4 | grep gate empty outside `docs/decisions`, `docs/reports` | changed | ~~`docs/README.md:133,158`~~ `docs/README.md:139`, `:164`, `:165` at `f7efcdf` (index rows of 0005, 0050 and 0056) | D31; *re-ground at `f7efcdf`:* moved, still excluded by D31's pathspec |
| 56 | D24 | templates | held | `templates.go:225` (DAG phrasing), `:990` (`[ROLE: MUTATOR]`) | ~~`MCP_GO_BIN_PATH` at :363-916 undecided (0050 section 5); follow-up~~ D39 (f) and open row D46 |
| 57 | D25 | recall survivors | held | heartbeat `main.go:1243-1338` |  |
| 58 | Context | `triggerKeywordPipeline` | held | `db/constants.go:35`; `badger.go:2509` |  |
| 59 | Confirmation, PLAN 5.7 | smoke `synthesize_proxy_call` via `scripts/magictools_smoke/` | gone | no such tool or symbol; the harness holds the configure smokes only | D29 |
| 60 | PLAN 0.3 | `check_records.py --check`, 18 tools and 1 prompt, go1.27.5 | held | `check_records.py:410`; `go.mod:3` |  |
| 61 | PLAN 0.4, 5.3, 5.6 | boot a scratch build with `MAGICTOOLS_HOME` | gone | no such variable (data dir from `os.UserConfigDir`, `config.go:179-196`); `CLAUDE.md:20-31` forbids a built binary beside the live service outside the smoke gate | D29 |
| 62 | PLAN 1.2 | `handlers.go` fields, `main.go` wiring | held | `handlers.go:46,62-67`; `main.go:77,396,462-463,1581-1635` |  |
| 63 | PLAN 2.3, 2.4 | tests of the deleted proxy code | held | `proxy_service_test.go:105-109`; `proxy_pipeline_helpers_test.go:60,192` | named in place |
| 64 | PLAN 3.4 | `store_close_*_test.go` use `RecordSynergy` | held | `store_close_gate_test.go:110`; `store_close_starts_test.go:50,115,152,235`; `badger_extra_test.go:40-41` | :152 also asserts the key `synergy:success:started` |
| 65 | PLAN 3.5 | anchor tests in `store_e_test.go` | held | :21-65 |  |
| 66 | PLAN 4.1 | literal `18 native` in `list_tools_handler.go` | gone | no literal; the count lives in `inventory_test.go:18`, `inventory_schema_draft_test.go:24` | updated in place; no option needed |
| 67 | PLAN 5.2 | full suite on this Mac plus one Linux host per phase | changed | fleet rule 2026-12-20: phase gates on one host via `run-on-host`; three hosts once before a push | annotated in place |
| 68 | PLAN order | `0 -> ... -> 6` | gone | there is no Phase 6 | annotated in place |

*Record pass 2026-12-23, missing-case review.* Cites the rulings add, each read at `b885a26` with `git show HEAD:<path>` (go-sdk from the module cache at the `go.mod:20` version; go-modernizer and recall at their own HEADs):

| # | Row | Cite | HEAD content |
| ---: | :--- | :--- | :--- |
| 69 | D34 | `internal/client/sync_save_helpers.go:211` | `hydrateRoleAndPhase(record)` on the sync save path |
| 70 | D34 | `internal/client/pipeline_taxonomy.go:103-107` | `[ROLE: X]` parsed; `record.Role = role` at :107 |
| 71 | D34 | `internal/handler/proxy_service.go:100-133` | `failClosedForMutator` calls :100-114; the predicate :128-134 |
| 72 | D34 | `internal/handler/proxy_service_timeout.go:18-21` | the 600 s MUTATOR floor at :19 |
| 73 | D34 | `internal/config/templates.go:990` | `[ROLE: MUTATOR]` in the description-override example |
| 74 | D34 | `internal/handler/required_fields_test.go:343-360` | `TestS10_SchemaInfraErrorRoleSplit`; the fail-closed leg :352-355 |
| 75 | D35 | `internal/handler/proxy_handlers.go:314`, callers `:272` (in `CallProxy`, :225) and `align_tools_helpers.go:79` (in `alignTryInlineExecution`, :30) | `executeProxyPipeline`; no other caller in the tree |
| 76 | D37 | `internal/handler/prompts.go:10-54`, `:56-80`, `:82-95` | `RegisterPrompts`; `MinifyPromptResponse`; `PromptsMiddleware` |
| 77 | D37 | `internal/handler/handlers.go:201`; `prompts_middleware_helpers.go:24-25`, `:30` | middleware wired; `PromptCache.List()` appended; `handlePromptsGet` |
| 78 | D37 | `cmd/mcp-server-magictools/main.go:407-410`, `:463` | `ServerOptions` with no `HasPrompts`; the `RegisterPrompts` call |
| 79 | D37 | go-sdk v1.6.1 `mcp/server.go:117-121`, `:563-571`, `:581` | `HasPrompts` deprecated; a set `Capabilities` replaces the default `Logging`; prompts advertised on `HasPrompts` or a registered prompt |
| 80 | D37 | `.golangci.yml:23` | `staticcheck` enabled |
| 81 | D38 | `internal/handler/align_tools_resolve_helpers.go:230-249`; `align_tools_fetch.go:36-38`; `align_tools_helpers.go:44` | guards :231, lookup :238, sort :246-248; called after collect and cache; top result read |
| 82 | D39 | `internal/handler/io_helpers.go:171`; `generate_audit_report.go:78`; `execute_pipeline_run_helpers.go:179` | `saveToRecallOrWarn` and its two callers |
| 83 | D39 | `run_test.sh:1-2` | a build and one run of `TestHandleGenerateAuditReport` |
| 84 | D39 | `internal/handler/handlers.go:46`; `main.go:77`, `:396`, `:1583-1584`, `:1620-1623` | `PipelineEnabled`; `activePipelineEnabled`; `checkPipelineServers` |
| 85 | D39 | `internal/handler/constants.go:6`, `:113`, `:118`, `:133-140`; `internal/client/constants.go:7-8` | `serverBrainstorm`; `planHash*`; `signal*` (users all Tier 1); client server names (sole user `pipeline_taxonomy.go:136`) |
| 86 | D39, D46 | `MCP_GO_BIN_PATH`: `execute_pipeline.go:904-911`; `templates.go:363`, `:542`, `:549`, `:586`, `:693`, `:872`, `:879`, `:916`; `README.md:163`; `mcp-tools.md:117`; `client-integration.md:100`; go-modernizer `internal/config/config.go:626`; recall: records only | magictools' reader; template entries under go-modernizer (:543 and its Windows twin) and recall (:580, :910); docs; go-modernizer reads it, recall does not |
| 87 | D39 | `scripts/go_pin_check.py:55`, `:67-69` | allowlist entries for `go_binary_test.go` and `go_binary.go` |
| 88 | D39 | `internal/db/blv8_test.go:11`, `:40-41` | `hitHasURN` (no other user); `InputContract`, `Requires` |
| 89 | D39 | `cmd/mcp-server-magictools/dashboard.go:70`; `dashboard_views_mid.go:12`; `docs/guides/dashboard-and-observability.md:34` | "Orchestration & DAG" |
| 90 | D40 | `internal/db/domain_visibility.go:14-16`, `:28-39`; `internal/db/index.go:425-439`; `domain_visibility_test.go:17`, `:20` | the user-land mask; the `mustNot` block; the two masked rows |
| 91 | D41 | `internal/db/badger.go:211-212`, `:377-378`, `:558` | `synergy:` keys with no TTL; the eviction deleter; the seed call |
| 92 | D41 | `internal/vector/store.go:29`, `:427-450`, `:726-729`; `internal/db/gc_helpers.go:30-31` | `FailureAnchorPrefix = "fail:"`; the prune keeps `fail:` (:446); the search filter; the GC-tick prune |
| 93 | D41 | `internal/client/sync_save_helpers.go:301-323`; `sync_manager.go:29-47`; `internal/db/badger.go:1938` | the asynchronous stale purge; `SyncNativeTools`; `PurgeStaleServerTools` |
| 94 | D41 (D17) | `internal/db/pipeline_session.go:30-34`, `:125`, `:372-376` | TTL 24 h plus a 1 h grace |
| 95 | D42 | `internal/db/index.go:357-366`, `:476`; `badger.go:560-563`; `historical.go:90-95` | `RemoveAll` and a new index; trace documents excluded from search; the background reindex; the 30-day TTL |
| 96 | D44 | `internal/db/badger.go:479`, `:1779` | `NewStore(path string, limitOpts ...int)`; `ReindexAllTools` |
| 97 | D45 | `git status --porcelain` of the working tree, 2026-12-23 | `Makefile` and `docs/README.md` modified by HFSC P5 and CSSA CS2 (*re-ground at `f7efcdf`, 2026-12-24:* committed; `git status --porcelain=v1` prints no file) |

### Re-ground at `f7efcdf` (2026-12-24)

Owner, verbatim: "for the magictools work, completely re-ground the madr/plan in the codebase facts and update the docs before proceeding." Read at `f7efcdf` with `git show f7efcdf:<path>`; the working tree was clean and `docs/README.md` equal to HEAD.

Method and counts:

* `git diff --stat b885a26 f7efcdf` over `cmd/`, `internal/`, `go.mod`, `go.sum`, `CLAUDE.md`, `README.md`, `.golangci.yml`, `scripts/go_pin_check.py`, `run_test.sh`, `docs/guides/`, `docs/architecture.md` and `Makefile`: one file, `Makefile` (`race` gains `-timeout 30m`; `:63` unchanged). HFSC P5 and P9, CSSA CS2 (with `95b94ad`), 0057, 0059 and the 0060 `plant.py` fix wrote only `fleet/`, `scripts/` and records.
* Every file:line cite of rows 1 to 97 and of the MADR, 242 in all, checked by a token at the cited lines: 240 hold, 2 moved (row 55). Go-sdk v1.6.1 cites (row 79) hold: `go.mod:20` is unchanged at v1.6.1. go-modernizer's reader (row 86) holds at its HEAD (`internal/config/config.go:626`; its README line 312).
* Step 1.1's deletion block: 33 paths present, none missing; `internal/dag/` holds 4 files and 3 tests; `internal/telemetry/dag_metrics.go` and its test are present.
* Inventory (step 0.3 (d), D27): 18 entries in `InternalToolsInventoryJSON`, asserted at `inventory_test.go:17-18` and `inventory_schema_draft_test.go:23-24`; one prompt (`prompts.go:12`). P6 has not landed: `nativeToolBaseline` is 18 if Phase 0 runs on this tree.
* Gates re-run read-only: 5.4's pattern outside the records and `docs/README.md` matches only `CLAUDE.md:59`, `getting-started.md:110`, `mcp-tools.md:92-95`, `:101`, `:114`, `:193` and `repository-assessment.md:48` among non-Go files; 5.5b matches exactly the 13 lines D46 names; 3.6c matches 26 Go files, all in the deletion set or named by D12 and D30 (row 45 names the three test files the PLAN did not); 5.5 as written (no pathspec) also matches the 0009, 0011, 0017, 0037 and 0056 records and 0050-REPORT, so step 5.5 is annotated with the pathspecs its prose implies.
* `dag_status`: written at `snapshot_helpers.go:84`, read at `dashboard_views_mid.go:119`; no file under `fleet/` names it.
* 0050-REPORT: its census (23 file rows) matches the line counts at `f7efcdf`; no fact in it is wrong now, so it gets no note.

Cites that changed (each annotated where it stands):

| Cite | Where | At `f7efcdf` |
| :--- | :--- | :--- |
| `docs/README.md:133,158` | MADR D31, row 55 | moved: `:139`, `:164`, and the 0056 row `:165` |
| `b885a26` as the grounding base | MADR record pass 2026-12-23, this section | moved: not reachable from `main`; `1935672` on `main` carries the same tree except two 0044 PLAN lines |
| `8c00030` (the D18 slice) | MADR D18, row 50, Prerequisites, Completion Criteria, execution record | moved: `1854ec7` on `main`, the same change |
| `d9a2463` (the slice's re-ground base) | MADR "Slice acceptance: D18" | moved: not reachable from `main` |
| "the removal is untagged" | MADR "Slice acceptance: D18" | changed: `fleet/v0.3.0` (tagged at `1177d96`) releases it |
| 0057 "untracked" | MADR, "Dependent record" below | changed: committed in `e0f617f` with its research report; still `proposed` |
| `configuration.md` none | row 54 | changed: `configuration.md:58-59`, `:219-224` describe D30's keys; with the other doc lines in row 54, MADR row D47 (open) |
| D45's dirty files | row 97, Prerequisites | changed: committed; gate met |

## Prerequisites

*Record pass 2026-12-23.* Entry gates, each checked again in Phase 0. *Re-ground at `f7efcdf` (2026-12-24):* each status is followed by its state at `f7efcdf`.

| Gate | Source | Status at `b885a26` |
| :--- | :--- | :--- |
| MADR `accepted`; rows D27 to D33 ruled | MADR state table | met: rows ruled 2026-12-23 (0 open); MADR `accepted` 2026-12-23. *`f7efcdf`:* ~~not met: row D47 is open and the MADR `proposed`~~ met: D47 ruled 2026-12-24 and the MADR `accepted` again (47 rows, 0 open) |
| Open row D47 ruled and the MADR re-accepted (*re-ground at `f7efcdf`, 2026-12-24*) | MADR row D47 | ~~not met: open~~ met: ruled 2026-12-24, "Add the lines + a docs grep gate (Recommended)" |
| This PLAN approved and the owner's `proceed` | repository convention | PLAN approved 2026-12-23 (status `accepted`); the owner's `proceed` is not given, and the build waits for P5 and CS2 (D45) |
| 0048 Phase 0 landed (D26) | 0048 PLAN | met: PLAN `implemented` (Phases 0 to 5, Phase 0 pass 1 on 2026-12-15 closed by Phase 1 step 0); `fleet/v0.2.0` tagged. *`f7efcdf`:* met; PLAN still `implemented`; `fleet/v0.3.0` also tagged |
| 0045 landed (D26) | 0045 PLAN | not met by its records: PLAN `in-progress`; Phase 16 committed (`906746b`); `v1.7.1` tagged 2026-12-22 at `c43562c` with no execution entry; Phases 12 to 14 not run (Phase 13 waits on go-llmprovider-sdk `v1.36.0`). ~~What "landed" means is open row D32~~ Met under D32 (ruled 2026-12-23): 0045's commits to the shared files (through `906746b`, with `v1.7.1` tagged at `c43562c`) have landed; its remaining phases touch the smoke harness, `CLAUDE.md` and `go.mod` only. *`f7efcdf`:* met: `906746b` and `c43562c` are ancestors (`git merge-base --is-ancestor`, exit 0 each); no commit after `906746b` names 0045; the 0045 PLAN is still `in-progress` |
| D18 slice | MADR "Slice acceptance: D18" | done: ~~`8c00030`~~ `1854ec7` on `main` (*re-ground at `f7efcdf`:* the same change; `8c00030` is not reachable from `main`) (execution record below) |
| `Makefile` and `docs/README.md` carry no other stream's uncommitted change (D45) | MADR row D45 | not met at 2026-12-23: the working tree carries HFSC P5's and CSSA CS2's changes to both. *`f7efcdf`:* met: `git status --porcelain=v1` prints no file |
| None of P6, CS4, CS5 landed (D33) | MADR row D33 | *`f7efcdf` (row added by the re-ground):* met: no commit names them, and nothing under `cmd/` or `internal/` changed since `b885a26`; CS2 (complete) and HFSC P5 and P9 wrote `fleet/` and `scripts/` only |
| Open row D46 ruled | MADR row D46 | met: ruled 2026-12-23, delete every mention |
| Open row D48 ruled and the MADR re-accepted (*Phase 1 pass 1 stops, 2026-12-24*) | MADR row D48 | ~~not met: open; the three options are in the MADR's "Record pass 2026-12-24: Phase 1 pass 1 stops"~~ met: ruled 2026-12-24, "GlobalToolTracker, no new collection (Recommended)"; the MADR `accepted` again (49 rows, 0 open) |

Shared files with in-flight streams (0044's and 0046's shared-file tables, read in the working tree):

| File | This PLAN | 0044 P6 (the S4 change) | 0046 CS4, CS5 (0047 LV3 inside CS5) |
| :--- | :--- | :--- | :--- |
| `cmd/mcp-server-magictools/main.go` | `:77`, `:396`, `:462-463`, `:1581-1635` | `:520-536` (boot order, L7) | CS4 `:243-248`; CS5 collector; LV2, LV3 |
| `internal/handler/proxy_pipeline_helpers.go` | D6, D7, D19 (renamed to `proxy_dispatch_helpers.go`) | its file list | CS5: the breaker at `:194-206` (T5) |
| `internal/handler/proxy_handlers.go`, `proxy_service.go` | D6 (`:362-363`, `:405`), D8 (`:96-141`, `:398-400`) | Tier-1 replacement (U5), structured diversion (U6) | CS4 spans (T1); CS5 the mmap ring's last reader |
| `internal/client/snapshot_helpers.go` | D6 (`dag_status`, `:84`) | U3's `hfsc_*` keys | CS4 measurement inventory (O4; 0046 I1 expects `dag_status` gone or mapped) |
| `cmd/mcp-server-magictools/dashboard_views_mid.go` | D16 (`:43-160`) | U3: HFSC card `:26-32` | CS4 `cssa_sync` `:36` (I2), CSSA label (I3); LV3 |
| `internal/telemetry/*` | D6 deletes `dag_metrics.go` | U3 counters | CS4 inventory; CS5 deletes three files |
| inventory files and tests | D2 (minus four tools) | I5 (plus four HFSC tools) | — |

Neither in-flight stream writes `fleet/` files this PLAN touches (none, after the D18 slice). ~~Proposed order for the owner (open row D33, option 1 recommended): 0045's close-out, then this PLAN, then the S4 change with P6, then CS4, then CS5.~~ Order, ruled as D33 (2026-12-23): this PLAN, then the S4 change with P6, then CS4, then CS5; 0045's shared files have landed (D32), so nothing waits on its close-out. The later phases rebase onto the smaller tree. The 0044 and 0046 rows written order-tolerant (0044 I1, I3, I4, I5; 0046 I1 to I4) then take their "removal landed" branch, and their tables get a dated note for D19's rename. 0053 stays order-free (D26).

*Re-ground at `f7efcdf` (2026-12-24):* read against 0044's and 0046's shared-file tables at `f7efcdf` (0044 PLAN "Shared-file ownership", 0046 PLAN "Shared-file ownership"). The rows above agree with theirs file by file and in order; their tables also list `dashboard_views_ext.go`, `internal/client/lifecycle.go`, `internal/testsafety/live_service_isolation_test.go`, `proxy_postprocess_helpers.go`, `internal/logging/*` and `diagnostic_handlers.go`, none of which this PLAN edits. Neither table names a 0056 writer yet, and 0044's `main.go` row still reads "0050-REPORT's removal may land in either order (I3)": the dated note D33 asks of their next record pass is still outstanding (MADR "Follow-ups"). No conflict, because their rows are order-tolerant.

Dependent record: 0057 (~~untracked~~ committed in `e0f617f`, re-ground at `f7efcdf`; `proposed`) lands after this PLAN executes (its D16), compiles against the 0056 tree (its D1) and rejects reviving the synergy store this PLAN deletes (its option 2).

## State rows to tests

*Record pass 2026-12-23.* One test or check per decided row; a phase's exit needs every row it carries tested and its plants caught. Rows D27 to D33 were ruled 2026-12-23 and are tested below.

*Deviation 4 (owner ruling 2026-12-24, "Phases 1 and 4 as one commit"):* a row whose phase below reads 1 or 4 is tested at the exit of the combined unit "Phase 1+4" and its plant caught there. D11 splits: `pipeline_taxonomy.go` and its test absent and the `sync_save_helpers.go:211` call gone at the unit's exit; the `role*` constants (`internal/handler/constants.go:36-43`) stay until Phase 2, whose D8 to D10 sites read `roleMutator`.

| Row | Test or check | Phase | Plant (scratch copy) |
| :--- | :--- | :--- | :--- |
| D1 | `go build ./...`; `TestNoPipelineSymbols` | 1, 5 | a scratch file naming `globalDAGTracker` fails `TestNoPipelineSymbols` (D43: a file not on step 5.5a's list) |
| D2, D22 | inventory lock; `TestInventoryPipelineToolsRemoved` (D27 below) | 4 | one pipeline tool re-registered fails the lock |
| D3 | ~~`prompts/list` empty~~ `TestPromptsCapabilityAdvertised` (D37) | 4 | `pipeline-start` re-added fails it; D37's plants |
| D4, D20 | `TestBleveSchemaV8`; `TestBleveSchemaV8Rebuild` (D29 below); query-builder test without the DAG boosts | 2 | `bleveSchemaVersion` left at v7 fails both |
| D5 | hydrator tests; `index_synthetic_test.go` deleted; *2026-12-24 (Stop A):* the recall grep gate of the MADR's D5 row (step 1.2b), empty | 1, 2 | ~~— (deletion; D1's grep covers it)~~ one `MineRecallPatterns` call restored in a scratch clone makes the recall gate print it |
| D6 | snapshot has no `dag_status` | 2 | `dag_status` restored fails it |
| D7 | `TestMutationRequiredPassthrough` | 2 | the mandate interception restored fails it |
| D8 | `TestSchemaInfraErrorProceeds` (D34: replaces `TestS10_SchemaInfraErrorRoleSplit`, on a `[ROLE: MUTATOR]`-described tool) | 2 | a fail-closed branch restored fails it |
| D9 | timeout unit test | 2 | a 600 s floor restored fails it |
| D10 | align tests with the verb list only; `TestAlignResultsSortedByConfidence` (D38) | 2, 3 | D38's plant |
| D11, D15 | `pipeline_taxonomy.go` absent; sync tests green | 2 | — |
| D12 | grep gate over `Synergy`, `FailureAnchor`, `IntentToolScore`, now including `SynthesisBias` (D30), outside step 5.5a's list (D43); `go test ./...` | 3 | `RecordSynergy` restored fails the grep |
| D13 | legacy-JSON round-trip test | 2 | a struct field restored with a reader fails the round trip's no-field assertion |
| D14 | domain tests after row removal | 2 | — |
| D16 | `dashboard_views_extra_test.go`; `TestTab3HasNoDAGPanel` (D28 below) | 4 | a DAG renderer restored fails it |
| D17 | none (tolerated; documented; D41: entries expire by TTL, kept out of the sweep) | 5 | — |
| D18 | done in the D18 slice | slice | — |
| D19 | build green; no `pipeline` filename in non-pipeline code | 2 | — |
| D21 | `[ROLE:]`-tagged description indexes clean tokens | 2 | the stripper removed fails it |
| D23 | docs grep gate, `docs/README.md` excluded (D31 below) | 4, 5 | a doc line naming `execute_pipeline` fails it |
| D24 | template-render tests | 4 | — |
| D25 | heartbeat and boot tests green | 5 | — |
| D26, D32 | Phase 0 step 0.1: `906746b` and `c43562c` are ancestors of the branch point; no later 0045 commit touches a shared file | 0 | a scratch branch point before `906746b` fails the ancestor check |
| D27 | `TestInventoryPipelineToolsRemoved`: the four names absent; count == `nativeToolBaseline` (Phase 0 count) minus 4 | 4 | one of the four re-registered fails the absence check; the count left at the baseline fails the count check |
| D28 | `TestTab3HasNoDAGPanel`: no removed panel heading, `dag_status` not read (a stale key changes nothing); no card count | 4 | a DAG renderer restored fails it |
| D29 | `TestBleveSchemaV8Rebuild` (~~v7 `.schema_version` in a `t.TempDir()` index rebuilt to v8, document found~~ rewritten by D44); `TestProxyDispatchPath`; `TestProxyDispatchFailureRecorded`; `TestTokenBudgetBreakerTrips` | 2, 4 | version left at v7 fails the rebuild test; the breaker check removed fails the breaker test; the failure recording removed fails the dispatch-failure test |
| D30 | `TestLegacyConfigSynthesisBiasKeysIgnored`; the D12 grep including `SynthesisBias` | 3 | a loader rejecting unknown keys fails the legacy-config test; one key restored in the struct fails the grep |
| D31 | the D23 grep and step 5.4 with `':!docs/README.md'`, empty | 4, 5 | a line naming `execute_pipeline` in the root `README.md`, and one in `docs/guides/`, each fail the gate |
| D33 | Phase 0 step 0.7: none of P6, CS4, CS5 has landed on the branch point | 0 | a scratch `main` carrying a P6 commit makes the step report and stop |
| D34 | `TestSchemaInfraErrorProceeds` (tagged and untagged tool both proceed); the timeout test (a tagged tool with no `timeout_secs` gets 120 s) | 2 | a fail-closed branch keyed on the tag fails the first; a 600 s floor for tagged tools fails the second |
| D35 | `TestDispatchCallersAllowlist` | 2 | a scratch third caller of `executeProxyPipeline` fails it |
| D36 | `TestDispatchCallersAllowlist`'s `CLAUDE.md` check | 2 | the rule's heading removed in a scratch copy fails it |
| D37 | `TestPromptsCapabilityAdvertised` (`cmd/mcp-server-magictools/removal0056_test.go`) | 4 | `HasPrompts` removed fails the capability leg; the middleware registration removed fails the list leg |
| D38 | `TestAlignResultsSortedByConfidence` | 3 | the sort removed fails it |
| D39 | `go build ./...`; `golangci-lint run`; D43's grep gates; `python3 scripts/go_pin_check_test.py` and the pin check; the label leg of `TestTab3HasNoDAGPanel` | 1, 4, 5 | `saveToRecallOrWarn` restored fails lint; the old label restored fails `TestTab3HasNoDAGPanel` |
| D40 | `TestUserLandSearchesBrainstormAndGoModernizer`; the two `domain_visibility_test.go` rows flipped | 2 | the `mustNot` block restored fails it |
| D41 | `TestLegacyDataSweep`; `TestLegacyFailNodesSwept` (`internal/db/removal0056_test.go`) | 3 | the `synergy:` delete, the record delete, the `fail:` pass: each removed fails its test |
| D42 | none (documented in the MADR's Consequences and this PLAN's Rollback); D44 proves the refill path | 5 | — (no behaviour added) |
| D43 | 3.6, 5.4, 5.5 and `TestNoPipelineSymbols` with step 5.5a's list, empty | 3, 5 | a forbidden name in a scratch `internal/handler/zz_plant.go` fails each |
| D44 | `TestBleveSchemaV8Rebuild` (rewritten; `-race -count=50`, `GOMAXPROCS=2`) | 2 | `bleveSchemaVersion` left at v7 fails it |
| D45 | Phase 0 step 0.8 | 0 | a scratch clone with a modified `Makefile` makes the step stop |
| D46 | `TestNoGoBinPathEnv` (`internal/handler/removal0056_test.go`) and the step 5.5b grep gate | 4, 5 | the name restored in a template line, and in a guide line, each fail both |
| D47 | *Re-ground at `f7efcdf` (2026-12-24):* ~~open; set by the owner's ruling~~ (*owner ruling 2026-12-24:*) step 4.5's added lines; the step 5.5c docs grep gate, empty | 4, 5 | the `configuration.md:221` drift bullet restored in a scratch clone makes 5.5c print it and fail |
| D48 | *2026-12-24 (Stop A; owner ruling, deviation 5):* `TestCalibrateFromToolTracker`, `TestCalibrateColdStart`, `TestCalibrateSkipsOtherServersAndMissingRecords`, `TestCalibrateConcurrentWithFlush` (the last under `-race -count=50`, `GOMAXPROCS=2`) | 1+4 | the 0.6 and 0.4 weights swapped; the 3-call guard removed; the scope filter removed; the source read through a plain map a second goroutine writes (race detector): each fails its test |
| D49 | *2026-12-24 (Stop C):* `python3 scripts/check_records.py --check-all` exits 0 with the four links as plain text (step 1.2d) | 1+4 | one of the four links restored in a scratch clone makes it exit 1 and name the line |

## Stop rule

*Record pass 2026-12-23.* An unexpected state, a cite that no longer holds at Phase 0, or the same step failing twice ends the phase: the agent records the state with its evidence and stops. No workaround (a loosened assertion, a skipped test, a caught and discarded error, a narrowed scope). A third build pass on one phase is a deviation for the owner.

## D18 slice: delete fleet/recall

*Added 2026-12-22 by dated deviation 1 (below). Authority: the MADR's "Slice acceptance: D18". This phase alone is approved to run ahead of Phase 0; nothing else in this plan is. It needs the owner's word to execute and the coordinator commits it.*

1. Re-ground at HEAD: `git grep` for `fleet/recall` and for the import path outside `fleet/recall/`; the sibling repositories for importers; `git tag` and `fleet/CHANGELOG.md` for a published carrier (`fleet/v0.2.0`).
2. `fleet/recall/**` deleted (four files). Not carried forward anywhere.
3. Still-live references fixed: `fleet/doc.go` and `docs/architecture.md` lose the recall row; `PACKAGES` in `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` and `scripts/fleet_boundary_check_test.py` loses `recall`, and the two tests that dropped one package (`PACKAGES[:3]`) now drop one of three (`PACKAGES[:2]`, expecting `stdio`); the plant G7 in `scripts/plants/0048-fleet-move.json` follows. The copy-diff check keeps its table, because it proves the copy at `fleet/v0.2.0`, which carries the package; its docstring says so. Its two fixtures that named a recall site (`site-fixed-another-way`, `source-not-c9`) are retargeted to C12 site 1 (`diagnostics/buffer.go`), so each still pins a real case; the other plants that named `recall.go` (two in `0048-fleet-move.json`) are retargeted to the same site with their line numbers kept.
4. `fleet/CHANGELOG.md` gets an "Unreleased" entry for the removal (a published tag carried the package).
5. Records: dated notes on 0048 and 0053 rows that cite the package; 0046 reported, not edited.
6. Re-tidy: `go mod tidy -diff` in `fleet/` (with `GOWORK=off`) and the root, expected empty (no requirement is used by `recall` alone).

Tests, one per decided row: D18 (zero importers) `go build ./...` and `go vet ./...` in `fleet/` and the root; `go test ./...` in `fleet/` on Linux, Windows and macOS with the package gone; the fault scan has no recall test to run; `python3 scripts/fleet_copy_diff_check_test.py`, `fleet_consumer_smoke_test.py`, `fleet_boundary_check_test.py` print no FAIL; the retargeted plants are CAUGHT (`scripts/plant.py scripts/plants/0048-fleet-move.json`, the four cases touched); `python3 scripts/check_records.py --check-all`.

Exit: no blocker, every row tested, plants caught, `fleet/` has no `recall` directory, tidy diff empty.

Rollback: `git revert` of the slice commit restores the package; nothing else depends on it.

Phase 4 step 4.4 below is carried out by this slice and is not repeated.

## Phase 0 — Baseline and safety net

0.0 *Record pass 2026-12-23:* Re-ground before any edit: re-read every row of the Grounding Reference at the Phase 0 head; a row that no longer holds stops the phase (Stop rule).
0.1 Confirm sequencing (~~O10~~ D26, ruled 2026-12-20; *record pass 2026-12-23, D32:* "0045 lands" means 0045's commits to the shared files have landed: check that `906746b` and `c43562c` (`v1.7.1`) are ancestors of the branch point with `git merge-base --is-ancestor`, and that no later 0045 commit touches a file in the shared-file table; re-check `go.mod`). ~~Default assumed: this work lands **after** 0048 Phase 0 and 0045 are merged and green on `main`. Phase 0 records the check (`git log --oneline main` for the 0048/0045 completion commits, CI status). If the owner ruled otherwise, the order of this plan's phases is unchanged; only the start date is.~~
0.2 Branch `remove/execute-pipeline-dag` from `main`. Never work on `main` directly. Do not stage the owner's in-flight 0044/0046 files. *Owner ruling 2026-12-24 (deviation 3):* "Branch, then fast-forward": the branch is made in the main working tree (no worktree) and every phase commits on it; after Phase 5's final gates, `main` is fast-forwarded to the branch (`git merge --ff-only`) and pushed under the session push grant. A `main` that has moved so that a fast-forward is impossible stops the phase (Stop rule).
0.3 Record the baseline: (a) `go build ./...`; (b) `go test ./...` — full pass/fail counts; (c) `python3 scripts/check_records.py --check`; (d) inventory count from `internal/handler/inventory.go` (expect 18 tools, 1 prompt; *record pass 2026-12-23, D27:* 22 if the S4 change landed first, which D33 says it has not; the number found is recorded and becomes `nativeToolBaseline`, the constant `TestInventoryPipelineToolsRemoved` subtracts four from; *re-ground at `f7efcdf`, 2026-12-24:* 18 tools and one prompt there); (e) `go version` (expect go1.27.5, `go.mod` floor).
0.4 ~~Capture the v7→v8 rebuild fixture: with a scratch build of the **current** binary and a scratch data dir (`MAGICTOOLS_HOME` or equivalent from `config`; no such variable, the data dir comes from `os.UserConfigDir`), create the index, shut down, then copy the index directory to a scratch location `baseline-bleve-v7/`. The PLAN does not depend on its format; Phase 5 uses it for the rebuild check. Delete it when done; it is never committed.~~ *Record pass 2026-12-23, D29 (owner ruling):* no binary is built or run; `CLAUDE.md` forbids it beside the live service, and `MAGICTOOLS_HOME` does not exist. The v7 fixture is made in-process: `TestBleveSchemaV8Rebuild` writes a v7 `.schema_version` and ~~one document into a `t.TempDir()` index~~ (D44: one Badger `tool:` record into a `t.TempDir()` store) at the pre-change head, and the step records that the test fails there only for the reason that v8 does not yet exist (it is first run green in Phase 2).
0.5 Snapshot the dashboard render: a golden of `renderPipelineOpt` output and of the current tab 3 (before deletion), produced in-process through `buildOrchestrationTab`, for comparison after Phase 4. *Record pass 2026-12-23, D28:* the comparison asserts the removed panels' absence and no `dag_status` read, not a card count.
0.6 Confirm the tree is otherwise clean of unrelated edits (`git status` — the 0044/0046 files must remain untouched and unstaged). *Record pass 2026-12-23 (missing-case review):* the shared `Makefile` and `docs/README.md` are step 0.8's gate (D45).
0.7 *Record pass 2026-12-23, D33:* confirm the landing order: `git log` on the branch point shows none of the S4 change (0044 P6), CS4 or CS5 landed. If one has, stop and report; the rows D2, D16, D19 are then re-grounded on that tree before any edit.
0.8 *Record pass 2026-12-23 (missing-case review):* D45 (owner ruling): confirm HFSC P5 and CSSA CS2 have committed their `Makefile` and `docs/README.md` changes: `git status --porcelain -- Makefile docs/README.md` prints nothing. If it prints a line, stop and report; 0056 waits (no hunk staging, no worktree). The step is first seen failing on a scratch clone with one modified `Makefile` line.

**Exit:** branch ready, baseline recorded in the execution record (appendix), no product files modified (0.4's fixture test is scratch until Phase 2 commits it).

## Phase 1 — Tier 1: delete the executor (D1)

*Owner ruling 2026-12-24 (deviation 4), "Phases 1 and 4 as one commit":* Phase 1 and Phase 4 are built as one unit, "Phase 1+4", and land as one commit. The unit runs steps 1.1 to 1.2e here, then Phase 4's steps 4.1 to 4.6, and ends at the exit below step 1.2e; 1.3, 1.4 and 4.7 are struck. Why one unit: deleting `pipeline_tools.go` (1.1) leaves `RegisterPipelineTools` calls in Phase 4's tests (`coverage_test.go:39`, `list_tools_register_test.go:24`, `register_inventory_lock_test.go:42`); removing them makes `TestListToolsThroughRegister` fail (14 registered, 18 in the inventory) until 4.1 removes the four entries, which moves the failure to the count assertions D27 edits in 4.1; and `TestNoPipelineSymbols` (D1) matches `CLAUDE.md:59` (4.5) and the inventory and hydrator tests (4.2) until Phase 4 edits them.

1.1 Delete the files (all verified present 2026-12-20):

```text
internal/dag/                                   (whole package: dag.go, bm25.go, bm25_helpers.go, edge_weights.go + 3 tests)
internal/handler/execute_pipeline.go
internal/handler/execute_pipeline_gate.go
internal/handler/execute_pipeline_run_helpers.go
internal/handler/execute_pipeline_session.go
internal/handler/execute_pipeline_compose_helpers.go
internal/handler/execute_pipeline_contract_test.go
internal/handler/execute_pipeline_extra_test.go
internal/handler/execute_pipeline_test.go
internal/handler/execute_pipeline_session_testseam.go
internal/handler/pipeline_tools.go
internal/handler/pipeline_tools_test.go
internal/handler/pipeline_tools_cycle_test.go
internal/handler/pipeline_session.go
internal/handler/pipeline_session_test.go
internal/handler/pipeline_session_store_test.go
internal/db/pipeline_session_testseam.go       (record pass 2026-12-23: was listed under internal/handler/)
internal/handler/pipeline_swarm_helpers.go
internal/handler/pipeline_dag_helpers.go
internal/handler/pipeline_dag_resolve_helpers.go
internal/handler/pipeline_schema_validator_test.go
internal/handler/go_binary.go
internal/handler/go_binary_test.go
internal/db/pipeline_session.go                 (and its `pipeline-session:` store)
internal/db/pipeline_session_test.go            (if present — verified list in 0.3's grep)
internal/util/pipeline_id.go
internal/client/pipeline_taxonomy.go
internal/client/pipeline_taxonomy_test.go       (deviation 4, 2026-12-24: tests of the file above; listed by no step)
internal/intelligence/hydrator_recall_helpers.go
internal/intelligence/hydrator_recall_helpers_test.go
internal/handler/generate_audit_report.go       (record pass 2026-12-23, D39 (a): was fallout in 1.2)
internal/handler/audit_report_helpers.go        (D39 (a))
internal/handler/generate_audit_report_test.go  (D39 (a))
internal/db/blv8_test.go                        (D39 (h))
run_test.sh                                     (D39 (c))
```

1.2 Fix compile fallout — only call sites of the deleted package/files. Expected fallout sites (from the D-table): `internal/handler/handlers.go` (struct fields `pipelineSessions`, `pipelineSessionsOnce`, `pipelineInstanceNonce`, `pipelineTestCountStep`, `pipelineTestInjectStage` and their init), `internal/handler/constants.go` (pipeline-only constants: `toolExecutePipeline`, `toolValidatePipelineStep`, `toolGenerateAuditReport`, the `urn*` orchestration URNs, `role*` consts it uses, `outcomeDAGState`), `internal/handler/inventory.go` (the four tool entries), `cmd/mcp-server-magictools/main.go` (the `RegisterPipelineTools`/`RegisterPrompts` calls and the `activePipelineEnabled`/`checkPipelineServers` wiring), ~~`internal/handler/prompts.go` (whole file — `pipeline-start` is the only prompt),~~ `internal/handler/prompts.go` (`RegisterPrompts` only, `:10-54`; the middleware stays: D37), `internal/handler/proxy_handlers.go` (`MUTATOR timeout escalation` log), `internal/handler/proxy_service_timeout.go` (MUTATOR branch), `internal/handler/align_tools_helpers.go` (`Role` leg), ~~`internal/handler/audit_report_helpers.go`, `internal/handler/generate_audit_report.go`,~~ (deleted in 1.1, D39 (a)), `internal/handler/execute_pipeline_*.go` remnants, `internal/telemetry/dag_metrics.go` + `dag_metrics_test.go`, `internal/db/badger.go` (see Phase 2/3), `internal/intelligence/hydrator.go` (the `mineServerRecallPatterns` call), `internal/intelligence/hydrator_sweep_helpers.go` (the static `execute_pipeline` seed entry only), `internal/intelligence/constants.go` (`toolStageExecutePipeline`, `toolStageGenerateAudit`, `tagOutcome*`, `serverBrainstorm`, `serverGoModernizer` — intelligence-local only), `internal/db/index.go` (comment mentions). *Record pass 2026-12-23 (missing-case review):* D39 also deletes `saveToRecallOrWarn` (`internal/handler/io_helpers.go:171`), `PipelineEnabled` (`handlers.go:46`), `activePipelineEnabled` and `checkPipelineServers` (`main.go:77`, `:396`, `:1583-1584`, `:1620-1635`), `planHashAutoApproved`, `planHashApprovalFmt` and `signal*` (`internal/handler/constants.go:113`, `:118`, `:133-140`), `serverBrainstorm` (`internal/handler/constants.go:6`) and `serverGoModernizer`, `serverBrainstorm` (`internal/client/constants.go:7-8`); none is kept.

1.2a *Deviation 4 (2026-12-24):* the `hydrateRoleAndPhase(record)` call at `internal/client/sync_save_helpers.go:211` goes here, not in 2.9, because 1.1 deletes the function's file; the handler fields of 1.2 go with it. The rest of 2.9 (the `phase` plumbing, with D13) stays in Phase 2.

1.2b *Deviation 4, Stop A (MADR D5 amended, D48):* in `internal/intelligence`, delete `MineRecallPatterns` (`hydrator.go:528-546`), the `RecallMiner` interface (`:520-526`), the daemon's `rc` parameter, its recall gate and both `MineRecallPatterns` calls (`hydrator_daemon.go:17`, `:62-76`), `tagOutcomeError` and `tagOutcomeFailed` (`constants.go`), and `main.go:1176-1186`'s `rc` wiring (the goroutine stays); the recall-reading helpers go with 1.1's file. The calibration follows D48's ruling (*2026-12-24, deviation 5:* option 1): it is renamed `CalibrateReliability`, its blend (HEAD `hydrator_recall_helpers.go:179-203`) moves into `hydrator.go`, it keeps `serverBrainstorm` and `serverGoModernizer`, and it reads per-URN `Calls` and `Faults` from a function the daemon receives, which `main.go` sets to `telemetry.GlobalToolTracker.GetAll`; the daemon's two ticks call it with no recall gate. Add D48's four tests, each seen failing on its plant; `TestCalibrateConcurrentWithFlush` repeats under `-race -count=50` with `GOMAXPROCS=2` through `run-on-host` before the commit. Rewrite or delete the tests that drive the deleted paths: `hydrator_extra_test.go:12-47`, `hydrator_sweep_extra_test.go:11-62`, `hydrator_test.go:153-184`. Then the MADR D5 recall gate, `git grep -n -E "MineRecallPatterns|CalibrateFromRecall|RecallMiner interface|intelligence\.RecallMiner|ListSessionsByFilter|AggregateSessionFromRecall|tagOutcome(Error|Failed)" -- '*.go'`, prints nothing, and its plant (one `MineRecallPatterns` call restored in a scratch clone) makes it print the line. ~~This step waits for D48's ruling.~~ (D48 ruled 2026-12-24.)

1.2c *Deviation 4, Stop C (MADR D39 (l), (m)):* delete `statusFailed`, `statusBlocked`, `statusDone`, `statusCompleted`, `statusError`, `statusFailedAlt` (`internal/handler/constants.go:48-53`), `verdictAdopt`, `verdictApprove`, `verdictAdoptWithMitigation`, `verdictReject` (`:62-65`), and `homeDirOrDot`, `relPathOrBase`, `schemaFromStoreOrWarn`, `searchToolsOrEmpty`, `walkDirOrWarn`, `combinedOutputOrEmpty` (`internal/handler/io_helpers.go:95-211`, with `saveToRecallOrWarn` of D39 (b)); `outcomeApproved` and `outcomeReportGenerated` (`:55`, `:57`) go in Phase 2 with `outcomeDAGState` (step 2.3).

1.2d *Deviation 4, Stop C (MADR D49):* the four links become plain code text with the dated note "(deleted by 0056, 2026-12-24)": `docs/reports/0036-REPORT-move-fleet-integration-into-magictools.md:381`, `:383`, `:463` and `docs/reports/0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md:247`; nothing else in either report changes. The one exception to 4.5's "historical records untouched".

1.2e Then Phase 4's steps 4.1 to 4.6 run inside this unit (deviation 4).

~~1.3 Phase-1 exit: `go build ./...` and `go vet ./...` clean; `go test ./internal/...` compiles (tests referencing deleted identifiers still fail — that is Phase 2/3's job, but the list of failing packages must exactly match the inventory in Phase 2/3 steps; any other failing package means an unlisted call site — stop and fix or re-plan).~~ *Deviation 4:* struck; no test may be left failing.

~~1.4 Commit 1: "refactor: delete the execute_pipeline DAG engine and its tests (0056 D1, D2, D3)". No pushes without owner instruction.~~ *Deviation 4:* struck; the unit's commit is below.

**Exit of Phase 1+4 (deviation 4, 2026-12-24):** no blocker, and each of these, run on the finished unit:

* `go build ./...` and `go vet ./...` exit 0; `gofmt -l` on the changed files prints nothing; `golangci-lint run` over the changed packages is clean, including D39 (b), (d), (e), (k), (l), (m).
* `go test ./... -count=1` exits 0, run through `run-on-host` (a heavy run; one at a time per host); D48's `TestCalibrateConcurrentWithFlush` also under `-race -count=50` with `GOMAXPROCS=2`.
* `python3 scripts/check_records.py --check-all` exits 0 (D49).
* The rows the unit carries tested and their plants caught (State rows to tests, phase 1 or 4): D1 (`TestNoPipelineSymbols`), D2, D22 and D27 (`TestInventoryPipelineToolsRemoved`), D3 and D37 (`TestPromptsCapabilityAdvertised`), D5 (the recall gate), D11 (the file, its test and the call gone), D16, D28 and D39 (j) (`TestTab3HasNoDAGPanel`), D23 and D31, D24, D39, D46 (`TestNoGoBinPathEnv`, step 5.5b), D47 (step 5.5c), D48 as ruled, D49.
* Step 5.4's pattern prints only `internal/intelligence/self_correct.go:32`, a comment inside a function step 3.1 deletes; step 5.5's pattern is Phase 2's and 3's to empty.

The docs edited in 4.5 describe the end state, including D30's keys and the DAG tracker that Phases 2 and 3 remove; nothing is pushed or fast-forwarded before Phase 5 (deviation 3).

**Commit 1 (Phase 1+4):** "feat!: delete the execute_pipeline DAG engine and drop the pipeline tools, prompt and dashboard DAG panel (0056 D1 to D3, D5, D16, D22 to D24, D37, D39, D46 to D49)". The `!` is honest: it breaks the MCP surface. No pushes without owner instruction.

## Phase 2 — Tier 2: proxy-path entanglement and the index

2.1 **Bleve v8 (D4, D20).** `internal/db/index.go`: set `bleveSchemaVersion = "v8"`; delete the `requires`/`triggers`/`role` keyword mappings and their comments; delete `intent_cache` document mapping and ~~`intentCacheType` wiring~~ (*Record pass 2026-12-23:* no such symbol: the `SyntheticIntent` type, `index.go:133-145`, and its mapping, `:290-299`); narrow `pruneSyntheticDocs` to `hfsc_trace` only; drop the `maxSyntheticDocsPerType` dual-type comment; delete `buildDAGDiscoveryQueries` and its three call sites (the `role`/`requires`/`triggers` boost legs at `index_query.go`); keep `roleTagStripperIndex` (D21). Delete/rewrite `internal/db/index_synthetic_test.go` (delete), add `TestBleveSchemaV8` and `TestBleveSchemaV8Rebuild` (D29: ~~the index in a `t.TempDir()` with a v7 `.schema_version` and one document is rebuilt, the file reads `v8`, a fixed query finds the document~~ *Record pass 2026-12-23 (missing-case review):* D44: a Badger `tool:` record seeded in a `t.TempDir()` store with a v7 `.schema_version`, opened with `NewStore`, then a synchronous `ReindexAllTools`; the version file reads `v8` and a fixed query returns the tool; the test does not wait on the background reindex, and because `NewStore` starts that goroutine it repeats under `-race -count=50` with `GOMAXPROCS=2` before its commit); adjust `e5_test.go` (rewrite `TestPruneSyntheticDocs_CapsGrowth` to cover `hfsc_trace` only; delete `TestPruneSynergyWeights_CapsCount`).
2.2 **DAG tracker removal (D6, D16 snapshot side).** Delete `internal/telemetry/dag_metrics.go` + test; strip `GlobalDAGTracker` calls at `proxy_handlers.go` (two sites), `proxy_pipeline_helpers.go` (MISS/HIT/size/fault sites), `proxy_pipeline_helpers.go` dispatch-failure tail; delete `"dag_status"` from `internal/client/snapshot_helpers.go`. *Record pass 2026-12-23, D29:* add the in-process handler tests `TestProxyDispatchPath` (a proxied call returns, and the snapshot has no `dag_status`), `TestProxyDispatchFailureRecorded` and `TestTokenBudgetBreakerTrips` (existing tests are kept where they already assert these paths, and named in the execution record); each is seen failing on its plant.
2.3 **Mutation mandate removal (D7).** In `proxy_pipeline_helpers.go`: delete `responseContainsMutationRequired`, `proxyHandleMutationMandate`, the call site in `proxy_handlers.go`, and the two `urn*` usages therein; delete `outcomeDAGState` from `constants.go` (*deviation 4, 2026-12-24, MADR D39 (l):* with `outcomeApproved` and `outcomeReportGenerated`, `:55`, `:57`, whose users step 1.1 deleted; owner ruling 2026-12-24, deviation 5: "Yes, delete them in Phase 2 (Recommended)"). Add `TestMutationRequiredPassthrough`: proxied response containing `{"mutation_required": true}` reaches the caller unmodified, and no recall write occurs (assert via a fake `sourceRecall` executor — if the proxy executor seam is awkward, assert on the absence of the code path by construction + the unit test on `responseContainsMutationRequired`'s absence; do not fake the whole proxy for this).
2.4 **PROXY-M2 removal (D8).** `proxy_service.go`: delete `failClosedForMutator`; the three call sites become `slog.Warn(...); return nil` (validation returns nil = proceed unvalidated, exactly today's read-only behavior). Delete the call-site `roleMutator` references. Update `TestValidateArguments*` if any test names the mutator branch (grep `failClosedForMutator`, `MUTATOR` in `*_test.go`). *Record pass 2026-12-23 (missing-case review):* D34: `TestS10_SchemaInfraErrorRoleSplit` (`required_fields_test.go:343-360`) is replaced by `TestSchemaInfraErrorProceeds`: a tool whose description carries `[ROLE: MUTATOR]`, and an untagged one, each with an unfetchable schema hash, both proceed with a nil error.
2.4a *Record pass 2026-12-23 (missing-case review):* D35 and D36 (owner ruling): add `TestDispatchCallersAllowlist` in `internal/handler`: it parses the package's non-test files with `go/parser` and fails when any function other than `CallProxy` and `alignTryInlineExecution` calls `executeProxyPipeline`; it also reads the repository's `CLAUDE.md` and fails if the rule's heading is absent. Add that rule to `CLAUDE.md` as its own section: unattended tool execution inside magictools (a new caller of the dispatch path, an agent loop, a revived executor) requires fail-closed-on-validation-error to be reintroduced first, decided in its own record; the rule names no removed tool (D31's gate). Both are seen failing on their plants (a scratch third caller; the heading removed in a scratch copy).
2.5 **Timeout escalation (D9).** `proxy_service_timeout.go`: delete the MUTATOR branch and `roleMutator` import if now unused; keep default 120 s / explicit `timeout_secs`. *Record pass 2026-12-23 (missing-case review):* D34: the timeout test asserts a `[ROLE: MUTATOR]`-described tool with no `timeout_secs` gets 120 s. Rename the file-level comment if it references MUTATOR.
2.6 **align_tools `Role` leg (D10).** `align_tools_helpers.go`: `alignIsMutativeTool` keeps the verb list only.
2.7 **Record fields (D13).** `internal/db/badger.go`: remove `Role`, `Phase`, `Requires`, `Triggers`, `InputContract`, `OutputContract`, `DependsOn` from the record struct and their comments; `internal/db/index.go` comments; add/adjust a round-trip test with a legacy JSON fixture containing the dropped keys → they are ignored on read.
2.8 **Domain visibility (D14).** Delete `DomainPipelineOrchestration` (`badger.go`), its `index.go` case, `domain_visibility.go` case, and the corresponding rows in `domain_visibility_test.go` / `search_domain_test.go`. *Record pass 2026-12-23 (missing-case review):* D40 (owner ruling): unmask brainstorm and go-modernizer: delete `isUserLandRestrictedServer` (`domain_visibility.go:14-16`), the `DomainUserLand` restriction (`:28-39`; the case returns true) and the `mustNot` block (`index.go:425-439`); flip the rows at `domain_visibility_test.go:17` and `:20` to visible; add `TestUserLandSearchesBrainstormAndGoModernizer`.
2.9 **Taxonomy (D11, D15).** ~~Delete `internal/client/pipeline_taxonomy.go` and its call in `sync_save_helpers.go`; the `hydrateRoleAndPhase` reference, its import,~~ (*deviation 4, 2026-12-24:* done in the Phase 1+4 unit, steps 1.1 and 1.2a) and the now-unused `phase` plumbing.
2.10 **File rename (D19).** `git mv internal/handler/proxy_pipeline_helpers.go internal/handler/proxy_dispatch_helpers.go` (*Record pass 2026-12-23 (missing-case review):* and `proxy_pipeline_helpers_test.go` to `proxy_dispatch_helpers_test.go`, D39 (i)); update any doc references; keep package `handler`.
2.10a *Record pass 2026-12-23:* the tests of the deleted proxy code, `proxy_pipeline_helpers_test.go:60,192` and `proxy_service_test.go:105-109`, are edited with 2.3 and 2.4 (D34: and `required_fields_test.go:343-360`).
2.11 **Commits 2 and 3** (split for bisect): Commit 2 = 2.1 + 2.7 + 2.8 (storage/index), Commit 3 = 2.2–2.6, 2.9, 2.10 (proxy path). Each independently builds.

**Exit (record pass 2026-12-23):** no blocker; D4, D6 to D11, D13, D14, D19 to D21 tested per State rows to tests; their plants caught (*Record pass 2026-12-23 (missing-case review):* and D34 to D36, D40, D44).

## Phase 3 — Tier 3: learned-feedback removal (D12)

3.1 `internal/intelligence/self_correct.go`: delete `NormalizeIntent` (check callers — `IntentToolHash` only), `IntentToolHash`, `RecordIntentOutcome`, `GetIntentToolScore`, `RecordFailureAnchor`, `CheckFailureProximity`, `CheckFailureProximityBatch`, `PruneFailureAnchors`, `isToolPruned`, `FailureAnchorPrefix`. Keep `ExtractPRFTerms`, `ComputeResultOverlap`, `tokenize`, `ClassifyError`. Retitle the file comment to describe PRF/classification only.
3.2 `internal/intelligence/self_correct_test.go` / `self_correct_extra_test.go`: delete the intent-score, anchor, and proximity tests; keep PRF/tokenize/overlap/ClassifyError tests. Add nothing new here.
3.3 `internal/handler/align_tools_resolve_helpers.go`: delete the `CheckFailureProximityBatch` penalty block and its variable; the surrounding rerank logic stands alone. *Record pass 2026-12-23 (missing-case review):* D38 (owner ruling): the function keeps its guards and its `sort.SliceStable` by `ConfidenceScore` (`:231`, `:246-248`) and is renamed `alignSortByConfidence` (call at `align_tools_fetch.go:38`); only the lookup (`:234-238`) and the multiplication (`:239-245`) go. Add `TestAlignResultsSortedByConfidence`.
3.4 `internal/db/badger.go`: delete `SynergySuccess`/`SynergyPenalty` fields, `synergyCounterOrNew` (and its home in `io_helpers.go`), `RecordSynergy`, `GetSynergy`, `PruneSynergyWeights`, `evictSynergyWeightsBeyondCap`, `maxSynergyHashes`, `seedSynergyWeights` and its call at `badger.go:558`, and the synergy seeding comment. `internal/db/gc_helpers.go`: delete `pruneSynergyOnGCTick` and its call. `internal/db/store_close_*_test.go` and `badger_extra_test.go`: replace `RecordSynergy` as a generic blocking write with another store call of equivalent async semantics (e.g. `RecordToolError`), keeping what those tests actually exercise (close-gate ordering). `e5_test.go` done in 2.1.
3.4a *Record pass 2026-12-23 (missing-case review):* D41 (owner ruling): add the one-time boot sweep in `internal/db/legacy_sweep0056.go`, called where `seedSynergyWeights` was (`badger.go:558`): prefix-delete `synergy:`; delete the four old native tool records (`magictools:execute_pipeline`, `magictools:validate_pipeline_step`, `magictools:cross_server_quality_gate`, `magictools:generate_audit_report`) synchronously through the path `PurgeStaleServerTools` uses (`badger.go:1938`); once the vector engine is up, one `PruneOrphanedNodes` pass over the `tool:` keys, which with 3.5's carve-out gone drops every `fail:` node; then write a marker key. A failed sweep writes no marker and retries next boot. `pipeline-session:` keys are not swept (D17; TTL). Add `TestLegacyDataSweep` and `TestLegacyFailNodesSwept` in `internal/db/removal0056_test.go`; each plant (the `synergy:` delete, the record delete, the `fail:` pass, each removed) is seen failing.
3.5 `internal/vector/store.go`: delete `SearchFailureAnchors`, `notFailureAnchor`, `FailureAnchorPrefix`, and the `|| strings.HasPrefix(key, FailureAnchorPrefix)` carve-out in the GC reconciliation (`validKeys` stands alone). SearchWithScores no longer needs the anchor filter reference. `internal/vector/store_e_test.go`: delete anchor tests; keep the rest.
3.6 Verification: `grep -ri "synergy\|failureanchor\|FailureAnchor\|IntentToolScore\|RecordIntentOutcome\|PruneSynergy" --include=*.go .` returns nothing outside docs.
3.6a *Record pass 2026-12-23:* `store_close_starts_test.go:152` asserts the key `synergy:success:started`; the replacement stimulus changes that expected key with it. The `synthesisBias*` keys are open row D30.
3.6b *Record pass 2026-12-23, D30 (owner ruling):* delete the config keys `synthesisBiasVector`, `synthesisBiasSynergy` and `synthesisBiasRole`: the struct fields, defaults, normaliser and watcher entries (`internal/config/config.go:304-306,580-582,717-719,1292-1308`, `watcher.go:216-218`), the template lines (`templates.go:151-153`), and their tests; `swarmSynthesisBiases` goes with Tier 1. Add `TestLegacyConfigSynthesisBiasKeysIgnored`: a config file naming the three keys loads without error and its other values survive. Extend 3.6's grep with `SynthesisBias`; it must return nothing.
3.6c *Record pass 2026-12-23 (missing-case review):* D43 (owner ruling): 3.6 runs as `git grep -n -i -E "synergy|failureanchor|IntentToolScore|RecordIntentOutcome|PruneSynergy|SynthesisBias" -- '*.go'` followed by step 5.5a's exclusion list, and prints nothing; the sweep and the tests that must name these live only in the listed files.
3.7 Commit 4: "refactor: remove the learned feedback loop (synergy store, failure anchors) (0056 D12, D30)" (*Record pass 2026-12-23 (missing-case review):* also D38, D41, D43).

**Exit (record pass 2026-12-23):** no blocker; D12 and D30 tested; the grep plant and the unknown-keys plant caught. *Record pass 2026-12-23 (missing-case review):* and D38, D41, D43 tested, their plants caught.

## Phase 4 — Tier 4: surfaces, inventory, docs

*Deviation 4 (owner ruling 2026-12-24):* steps 4.1 to 4.6 run inside the Phase 1+4 unit, after step 1.2d, and share its exit and its one commit (above); 4.7 is struck.

4.1 **Inventory and prompts (D2, D3, D22).** `inventory.go`: remove the four tool entries. ~~`prompts.go`: delete.~~ *Record pass 2026-12-23 (missing-case review):* D37 (owner ruling): `prompts.go`: delete `RegisterPrompts` (`:10-54`) only; keep `MinifyPromptResponse` and `PromptsMiddleware`; set `HasPrompts: true` in the `ServerOptions` at `main.go:409`, built through a small constructor the test can call, with `//nolint:staticcheck` and its reason (the field is deprecated in go-sdk v1.6.1); add `TestPromptsCapabilityAdvertised` in `cmd/mcp-server-magictools/removal0056_test.go`. `main.go`: delete `RegisterPrompts` call and `activePipelineEnabled`/`checkPipelineServers`/`pipelineTestCountStep` if they reference deleted symbols (they gate pipeline tools only — verify each; `activePipelineEnabled` also gates nothing else; *Record pass 2026-12-23 (missing-case review):* decided by D39 (d): all deleted). `internal/handler/constants.go`: `toolExecutePipeline` etc. if not already removed in Phase 1. `internal/handler/list_tools_handler.go` and friends: any literal tool-count strings updated (grep `18 native`; *Record pass 2026-12-23:* no such literal; the count is asserted in `inventory_test.go:18` and `inventory_schema_draft_test.go:24`, edited with the count D27 rules: add `TestInventoryPipelineToolsRemoved` (in `internal/handler/removal0056_test.go`, D43), which asserts the four names absent and the count equal to `nativeToolBaseline` (step 0.3) minus four, so the test holds whatever else has landed).
4.2 **Tests referencing the four tools / pipeline**: edit, don't blanket-delete:
`coverage_test.go`, `list_tools_register_test.go`, `register_inventory_lock_test.go`, `inventory_titles_test.go`, `inventory_annotations_test.go`, `schema_refresh_phase2_test.go` (comment), `list_tools_handler.go` comments, `hydrator_sweep_helpers_test.go` / `hydrator_sweep_extra_test.go` / `hydrator_extra_test.go` (drop the `execute_pipeline` static-seed case and its `SyntheticIntents` expectation *only if* it is the static-seed case; `ToolRecord.SyntheticIntents` stays), `golden`/`testdata` files mentioning the four tools if any (`grep -rn "execute_pipeline" testdata/`).
4.3 **Dashboard (D16).** `cmd/mcp-server-magictools/dashboard_views_mid.go`: tab 3 keeps `renderPipelineOpt`; delete `renderExecutionCascade`, `renderPayloadInspector`, `renderStructuralEntropy`, `renderSelfHealing` and their call sites; update header comment; keep `buildOrchestrationTab` (optionally rename to `buildOptimizationTab` — rename only if no test or string elsewhere references the old name; `dashboard_views_extra_test.go` references it — update together). Remove `"dag_status"` consumer path entirely (done in 2.2 for the producer). *Record pass 2026-12-23, D28:* add `TestTab3HasNoDAGPanel`: `buildOrchestrationTab` on a snapshot still carrying a stale `dag_status` renders none of the four removed panels and ignores the key; no card count is asserted (0044's and 0046's tests own the cards). *Record pass 2026-12-23 (missing-case review):* D39 (j): the tab label at `dashboard.go:70` and the header comment at `dashboard_views_mid.go:12` become "Optimization"; `TestTab3HasNoDAGPanel` asserts the label carries no "DAG".
4.4 ~~**fleet/recall (D18).** `git rm -r fleet/recall/`;~~ *Carried out ahead of this phase by the "D18 slice" (deviation 1, 2026-12-22); skip.* ~~nothing else references it (verified: no imports outside `fleet/recall/`). `fleet/go.mod`/`go.sum` unchanged (it is one module; removing a package changes nothing). Confirm with `go build ./...` and `go test ./...` inside `fleet/`.~~
4.5 **Config templates & docs (D24, D23).** `internal/config/templates.go`: remove the `[ROLE: MUTATOR]` example block and the "composing DAG pipelines" phrasing. Docs: `README.md` (drop the DAG pipeline feature line and the `pipeline_disabled` note; fix counts), `CLAUDE.md` (line ~59 tool list), `docs/guides/mcp-tools.md` (delete the Pipeline tools section and the prompt section; retarget the counts), `getting-started.md` ("18 native tools, one pipeline-start prompt" → "14 native tools, no prompts" (D37: no prompts of its own, the downstream prompts listed; the count per D27); drop the `pipeline_disabled` section), `repository-assessment.md`, `dashboard-and-observability.md` (tab 3 description), `configuration.md` if it mentions `MCP_GO_BIN_PATH`/`pipeline-start`. `Makefile` comment re pipeline test seams (D45: only once step 0.8 holds). Historical records untouched (*owner ruling 2026-12-24, D49:* except the four links of step 1.2d). *Record pass 2026-12-23 (missing-case review):* D39 also edits `dashboard-and-observability.md:34`'s tab label; `scripts/go_pin_check.py:55`, `:67-69` (the allowlist entries for the deleted files; `python3 scripts/go_pin_check_test.py` green); and the `MCP_GO_BIN_PATH` entries under `recall` (`templates.go:586`, `:916`). The go-modernizer entries, the generic `env` comments and `client-integration.md:100` wait for D46; `README.md:163` loses its "pipeline tool" wording under D23, and its `MCP_GO_BIN_PATH` example waits for D46. *Re-ground at `f7efcdf` (2026-12-24):* the "pipeline tool" wording is on `README.md:162`, and D46 is ruled (delete every mention, step 5.5b). D47 (open) holds the doc lines this step does not name: `configuration.md:58-59`, `:219-224` (D30's synthesis weights; "`configuration.md` if it mentions …" above does not reach them), `repository-assessment.md:99-101`, `:107`, `:112-115`, `:228`, `README.md:13` and `mcp-tools.md:202`; this step takes D47's ruling before Phase 4 runs (deviation 2). *Owner ruling 2026-12-24 (D47):* these lines are in this step's edit list: `configuration.md:58-59` and `:219-224` (the synthesis-weight link and the drift bullet, with D30's keys), `repository-assessment.md:99-101`, `:107`, `:112-115`, `:228`, `README.md:13`, `:162` and `mcp-tools.md:202`; step 5.5c gates them.
4.6 **Inventory-lock and registration tests recalibrated**; `go test ./...` fully green including `-count=1` on the handler and intelligence packages.
4.7 Commit 5: "feat!: drop the pipeline tools, prompt, and dashboard DAG panel~~; delete fleet/recall~~ (0056 D2, D3, D16, ~~D18,~~ D23, D24)" (struck per deviation 1; record pass 2026-12-23). Note the `!` is honest: it is a breaking change to the MCP surface. *Deviation 4 (2026-12-24): this step is struck; there is no Commit 5, and Phase 4 lands in Commit 1 (Phase 1+4).*

~~**Exit (record pass 2026-12-23):** no blocker; D2, D3, D16, D22 to D24 tested; their plants caught (*Record pass 2026-12-23 (missing-case review):* and D37, D39).~~ *Deviation 4:* replaced by the exit of Phase 1+4, which carries these rows.

## Phase 5 — Verification

5.1 `go build ./...`; `go vet ./...`; `go test ./... -count=1`; `golangci-lint run` if the repo config exists (check `.golangci.yml`).
5.2 Cross-compile: `GOOS=windows GOARCH=amd64 go build ./...` and darwin/arm64; CI on the PR covers the Windows test run — wait for it before merge; locally run the full suite on this Mac plus, if reachable via the `available-dev-hosts` skill, one Linux host (`owner` running the skill is optional to the PR; required before merge per house practice). (*Record pass 2026-12-23:* superseded by the fleet rule of 2026-12-20: the phase gate runs on one host picked by `run-on-host`, heavy runs through `run-on-host` or `run-heavy`; the three-host run happens once, before a push, by the coordinator.)
5.3 ~~**Bleve upgrade proof.** Using the `baseline-bleve-v7/` copy from 0.4: start the built binary against it, confirm the startup log reports an index rebuild from v7 to v8, confirm tool documents survive (search returns the same top-k for a fixed query pre/post rebuild), and confirm `.schema_version` now reads `v8`. Attach the log excerpt to the execution record.~~ *Record pass 2026-12-23, D29 (owner ruling):* no binary runs. `go test -count=1 -run 'TestBleveSchemaV8' ./internal/db/` passes, including `TestBleveSchemaV8Rebuild` (rebuild from a v7 version file, the document found, the file reading `v8`); the test output goes in the execution record.
5.4 Inventory assertions: ~~tool count 14;~~ `TestInventoryPipelineToolsRemoved` passes (four names absent, count the Phase 0 baseline minus four; D27); ~~zero prompts;~~ `TestPromptsCapabilityAdvertised` (D37); `git grep -n -i -E "execute_pipeline|validate_pipeline_step|cross_server_quality_gate|generate_audit_report|pipeline-start" -- . ':!docs/decisions' ':!docs/reports' ':!docs/README.md'` empty (*D31:* `docs/README.md`, the index, is excluded beside the two record directories). *Record pass 2026-12-23 (missing-case review):* D43: step 5.5a's list is appended.
5.5 `git grep -n -i -E "GlobalDAGTracker|FailureAnchor|RecordSynergy|GetSynergy|IntentToolScore|IndexSyntheticIntent|SearchSyntheticIntents|failClosedForMutator|roleMutator|mutation_required"` returns nothing (outside docs; *Record pass 2026-12-23 (missing-case review):* and outside step 5.5a's list, D43). Any hit fails the phase. *Re-ground at `f7efcdf` (2026-12-24):* "outside docs" is the pathspec `-- . ':!docs/decisions' ':!docs/reports' ':!docs/README.md'` placed before step 5.5a's list, as in 5.4; run as first written, with no pathspec, the command also matches the 0009, 0011, 0017, 0037 and 0056 records and 0050-REPORT.
5.5a *Record pass 2026-12-23 (missing-case review):* D43 (owner ruling): the one exclusion list for 3.6, 5.4, 5.5 and `TestNoPipelineSymbols`: `':!cmd/mcp-server-magictools/removal0056_test.go' ':!internal/handler/removal0056_test.go' ':!internal/db/removal0056_test.go' ':!internal/config/removal0056_test.go' ':!internal/db/legacy_sweep0056.go'`. The tests that must name a removed name (D1, D7, D27, D30, D37, D41) and the sweep that must name the legacy prefixes and tools (D41) live in those files and nowhere else. Plant: a forbidden name in a scratch `internal/handler/zz_plant.go` fails each gate.
5.5b *Record pass 2026-12-23 (D46, owner ruling):* `git grep -n MCP_GO_BIN_PATH -- . ':!docs/decisions' ':!docs/reports' ':!docs/README.md' ':!cmd/mcp-server-magictools/removal0056_test.go' ':!internal/handler/removal0056_test.go' ':!internal/db/removal0056_test.go' ':!internal/config/removal0056_test.go' ':!internal/db/legacy_sweep0056.go'` prints nothing, and `TestNoGoBinPathEnv` passes. The deletions are made where their rows say (D1 for the reader, D23 for `mcp-tools.md:117`) and in 4.5: `templates.go:363`, `:542`, `:549`, `:586`, `:693`, `:872`, `:879`, `:916`, `client-integration.md:100`, `README.md:163`. Plant: a line naming the variable in a scratch `internal/config/templates.go` copy and in a `docs/guides/` file each fail the gate. go-modernizer's own reader is a follow-up in its repository, not a step here.
5.5c *Owner ruling 2026-12-24 (D47):* `git grep -n -i -E "synthesisBias|synthesis (weights|values)|synergy|pipeline_disabled|pipeline tool|pipeline dry run|DAG" -- README.md CLAUDE.md docs/guides` prints nothing. Tried read-only at `f7efcdf`, it matches 13 lines, each one the removal makes false, and none of the generic uses (`CLAUDE.md:184`, `README.md:158`). Plant: in a scratch clone of the finished branch, the `configuration.md:221` drift bullet restored makes the gate print that line and exit 0 with output, so the step fails; the plant is recorded with its output.

5.6 ~~Dashboard: run the binary with a scratch config; render tab 3; confirm only the Squeeze/HFSC/CSSA cards appear; `dashboard_views_extra_test.go` green.~~ *Record pass 2026-12-23, D28 and D29 (owner rulings):* `TestTab3HasNoDAGPanel` and `dashboard_views_extra_test.go` green; no binary run and no card count.
5.7 ~~Smoke the proxy: `scripts/magictools_smoke/` (or the documented smoke path) for gate, proxy call, and dispatch failure path; confirm the token-budget breaker still trips; confirm no `dag_status` in the snapshot JSON.~~ *Record pass 2026-12-23, D29 (owner ruling):* `TestProxyDispatchPath`, `TestProxyDispatchFailureRecorded` and `TestTokenBudgetBreakerTrips` green in `internal/handler`; the `synthesize_proxy_call` reference is struck (no such tool). The release smokes (0045 PT1) remain the owner's binary check.
5.8 `python3 scripts/check_records.py --check` green; `docs/README.md` row updated for this PLAN and the 0056 MADR status flipped to `implemented` with a dated note.
5.9 Commit 6 (if any): docs/status only. Then stop and report; pushing/merging is the owner's call.

**Exit (record pass 2026-12-23):** no blocker; every Completion Criterion met or named as not met; D1, D17, D25 checked.

## Rollback

- Before merge: delete the branch; `main` untouched. The Bleve rebuild happened in the scratch copy, not in anyone's live index.
- After merge but before any downstream restart: `git revert` the merge commit; note that the rebuild to v8 is one-way in practice (revert triggers a v7 rebuild next boot — works, costs one reindex, loses nothing persistent).
- Data safety: deleting code loses no user data; `pipeline-session:*` keys linger harmlessly (D17); Bleve is derived and self-rebuilds.
- *Record pass 2026-12-23 (missing-case review):* D41 and D42: the boot sweep deletes the `synergy:` keys, the `fail:` vector nodes and the four old tool records; a revert does not restore them, and the reverted feedback loop then starts empty. On the first boot after the upgrade the rebuilt v8 index is empty or partial until the background reindex refills it, so `align_tools` may return fewer results for that interval; the `hfsc_trace` Bleve documents are dropped (their Badger copies keep their 30-day TTL).

## Completion Criteria

*Record pass 2026-12-23*, from the MADR's Confirmation (items that wait on an open row say which):

| Criterion | Evidence | State |
| :--- | :--- | :--- |
| `go build ./...`, `go vet ./...`, `go test ./... -count=1` green | Phase 5.1 | not started |
| `golangci-lint` clean over the changed packages | Phase 5.1 | not started |
| Cross-host runs green once before a push (Linux, Windows native, this macOS machine) | the coordinator's pre-push run | not started |
| Inventory: the four tools absent, the count the Phase 0 baseline minus four; ~~zero prompts~~ the `prompts` capability advertised with the downstream prompts (D27, D37) | Phase 4.6, 5.4 | not started |
| Bleve v8 rebuild proven from a v7 index, in process (D29) | Phase 5.3 | not started |
| `git grep` gates prove the deletion set, with `docs/README.md` excluded (D31) and `SynthesisBias` in the D12 grep (D30); old configs naming the keys load (D30) | Phase 5.4, 5.5 | not started |
| Tab 3 renders with no DAG panel and no `dag_status` read (D28, D29) | Phase 5.6 | not started |
| Surviving proxy paths (dispatch failure, token breaker) work with the tracker gone, in process (D29) | Phase 5.7 | not started |
| Landing order held and 0045's shared files landed (D32, D33) | Phase 0 steps 0.1, 0.7 | not started |
| Every decided row tested and every plant caught (State rows to tests) | each phase's exit | not started |
| Corrected security premise tested; the dispatch-caller guard and the `CLAUDE.md` rule in place (D34 to D36) | Phase 2 | not started |
| Prompts capability advertised and downstream prompts listed (D37); align result order kept (D38) | Phases 3, 4 | not started |
| Residue deleted, lint clean; brainstorm and go-modernizer searchable (D39, D40) | Phases 1, 2, 4, 5 | not started |
| Legacy data swept once at boot (D41); grep gates with the exclusion list (D43); rebuild test rewritten (D44) | Phases 2, 3, 5 | not started |
| `Makefile` and `docs/README.md` committed by P5 and CS2 before the build (D45) | Phase 0 step 0.8 | not started |
| D46 ruled: every mention of `MCP_GO_BIN_PATH` gone outside the records (4.5, 5.5b) | the owner | ruled 2026-12-23; not started |
| D47 ruled and the MADR re-accepted (*re-ground at `f7efcdf`, 2026-12-24*) | the owner | ~~open~~ ruled and re-accepted 2026-12-24 |
| D47's doc lines edited and the step 5.5c docs gate empty, its plant caught | Phase 4.5, 5.5c | not started |
| Built on `remove/execute-pipeline-dag`; `main` fast-forwarded to it after the final gates (deviation 3) | Phase 0.2, after Phase 5 | not started |
| D48 ruled and the MADR re-accepted (*Phase 1 pass 1 stops, 2026-12-24*) | the owner | ~~open~~ ruled and re-accepted 2026-12-24 (deviation 5) |
| Phase 1+4 exit met in one commit: build, vet, lint, full suite and records check green; D5's recall gate empty; D39 (l), (m) deleted; D49's links plain text; D48's four tests green, their plants caught (deviations 4, 5) | Phase 1+4 exit | not started (pass 1 stopped; pass 2 continues from the current tree) |
| D18 slice | ~~`8c00030`~~ `1854ec7` (re-ground at `f7efcdf`) | done |
| MADR `implemented` with a dated note; `docs/README.md` rows updated | Phase 5.8 | not started |

## Risks and mitigations

| Risk | Mitigation |
| :--- | :--- |
| A call site hides behind a string literal (e.g. `"execute_pipeline"` in config or dashboard text) | 5.4/5.5 grep gates; Phase 1.3 forces any missed compile site out immediately |
| Bleve rebuild fails on a production-sized index | 5.3 proves it on a copy; the rebuild path is the existing `.schema_version` mechanism, already exercised in production upgrades |
| Inventory lock test churn masks a real regression | recalibrated counts reviewed in diff, not blindly accepted |
| `store_close_*_test.go` semantics drift when swapping `RecordSynergy` | keep the asserted close-gate behavior identical; only the stimulus changes |
| Sequencing collision with 0048/0045 | Phase 0 gate; if they move, rebase before starting |
| Owner vetoes D8 mid-execution | only Phase 2 step 2.4 and one test change; the rest of the plan is independent of it |
| `HasPrompts` is deprecated in go-sdk v1.6.1 and `staticcheck` flags it (D37; owner ruled "HasPrompts + nolint (Recommended)", 2026-12-23; revisit when 0053 moves the runtime onto go-mcp-lib) | `//nolint:staticcheck` with its reason, as the repository already does at `dashboard_views_mid.go:259` and `internal/util/io_test.go:90`; moving to `Capabilities` must re-add the default `Logging` capability and is a later change |
| The boot sweep deletes data one-way (D41) | it deletes only keys no code reads after this PLAN, is marker-gated, and is pinned by its tests |

## Order of execution

~~0 → 1 → 2 → 3 → 4 → 5~~ ~~→ 6~~, ~~with 2 and 3 swappable~~ (*Record pass 2026-12-23:* there is no Phase 6; the D18 slice ran first). *Deviation 4 (owner ruling 2026-12-24), by the code's dependencies:* **0 → 1+4 → 2 → 3 → 5.** Phases 2 and 3 come after the unit, because each deletes symbols Tier 1 code still uses: `GlobalDAGTracker` (D6) is called by `audit_report_helpers.go:250` and `execute_pipeline_run_helpers.go:107`, `RecordIntentOutcome` (D12) by `execute_pipeline_run_helpers.go:80`, `IndexSyntheticIntent` (D5, D20) by the recall miner, and the `ToolRecord` fields of D13 by `pipeline_taxonomy.go`, `internal/dag/dag.go:30` and the `execute_pipeline*` and `pipeline_*` handler files. Nothing in the unit needs Phase 2 or 3 first: tab 3 reads `dag_status` as a map key (`dashboard_views_mid.go:119`) and D28's test feeds it a stale key. Phase 2 comes before Phase 3, no longer swappable: step 3.4 relies on 2.1 having deleted `TestPruneSynergyWeights_CapsCount` (`internal/db/e5_test.go:47`, which calls `RecordSynergy` at `:58`). Commits land on the branch per phase; nothing is pushed without the owner's instruction; merge only after CI green and owner approval.

## Execution record

### D18 slice, pass 1 (2026-12-22): landed as `8c00030`

*Re-ground at `f7efcdf` (2026-12-24):* `8c00030` is not reachable from `main`; the slice is on `main` as `1854ec7` (`git diff 8c00030 1854ec7` differs only in two lines of the 0044 PLAN), and `fleet/v0.3.0` releases it.

*Recorded 2026-12-23 from `git show --stat 8c00030`.* `fleet/recall/` deleted (four files, 1,291 lines); `fleet/doc.go` and `docs/architecture.md` rows removed; `fleet/CHANGELOG.md` "Unreleased" entry; `scripts/fleet_consumer_smoke.py`, its test, `scripts/fleet_boundary_check_test.py`, `scripts/fleet_copy_diff_check.py` and its test, and `scripts/plants/0048-fleet-move.json` follow step 3; 0048 and 0053 records annotated; this pair first committed in the same commit. At `b885a26`, `git grep fleet/recall` outside `docs/` matches only the CHANGELOG entry, the copy-diff script and its fixtures, and the plants file, as step 3 intended. The slice's gate outputs (step 6 and its test line) are not reproduced in this PLAN: they were run by the slice's builder and are not on record here. That gap is named, not filled.

(To be appended during execution: baseline outputs, commit hashes, the Bleve v8 rebuild log, cross-host results, and the final `git grep` evidence.)

### Phase 0 (2026-12-24)

Pass 1. Branch `remove/execute-pipeline-dag` created from `main` at `79f01b8` in the main working tree (step 0.2, deviation 3); the tree was clean. Stop rule, quoted: "An unexpected state, a cite that no longer holds at Phase 0, or the same step failing twice ends the phase: the agent records the state with its evidence and stops." No stop was hit. No product file was modified; the one tracked change is this entry.

* **0.0 re-ground:** `git diff --stat f7efcdf HEAD` over `cmd/`, `internal/`, `go.mod`, `go.sum`, `CLAUDE.md`, `README.md`, `.golangci.yml`, `scripts/go_pin_check.py`, `run_test.sh`, `docs/guides/`, `docs/architecture.md` and `Makefile` is empty, and the only commit after `f7efcdf` is `79f01b8` (records). The 242 cites verified at `f7efcdf` therefore hold unchanged at the Phase 0 head.
* **0.1:** `git merge-base --is-ancestor 906746b HEAD` exit 0; `c43562c` exit 0; no 0045 commit after `c43562c`.
* **0.3 baseline:** (a) `go build ./...` exit 0. (b) `go test ./...` exit 0 through `run-heavy` on this macOS machine: 24 packages `ok`, 0 failed, 2 with no test files; `go test -json` counts 1,472 tests and subtests passed, 0 failed. (c) `python3 scripts/check_records.py --check-all` and `--check` exit 0. (d) inventory: 18 tools in `InternalToolsInventoryJSON` (`"name":` count 18; `inventory_test.go:17-18` asserts 18) and 1 prompt (`prompts.go:12`): **`nativeToolBaseline` = 18**. (e) go1.27.5, darwin/arm64.
* **0.4:** the in-process v7 fixture was run in a scratch clone outside the tree (`TestBleveSchemaV8Rebuild`: one Badger tool record saved, store closed, `.schema_version` set to v7, store reopened, expects v8 and the document found). At this head it fails with `schema_version after reopen = "v7" ..., want v8`, only because `bleveSchemaVersion` is still v7 (`db/index.go:316`). It is not committed and is first run green in Phase 2.
* **0.5:** the dashboard golden was produced in-process in the scratch clone through `renderPipelineOpt` and `buildOrchestrationTab` (four renders: option metrics, option metrics empty, tab 3 empty, tab 3 with a populated `dag_status`); two runs gave identical bytes. It is kept outside the tree, for the Phase 4 absence comparison (D28).
* **0.6:** `git status --porcelain` on the branch prints nothing.
* **0.7:** `git log` over `cmd/` and `internal/` with a message search for P6, CS4, CS5, 0044 and 0046 finds no such commit, and nothing there changed since `f7efcdf`; D33 met.
* **0.8:** `git status --porcelain=v1 -- Makefile docs/README.md` prints nothing at the branch point. First seen failing on a scratch clone with one line appended to `Makefile`: it prints the line `M Makefile` (with a leading space), which the step treats as the stop.

Exit: branch ready, baseline recorded, no product file modified.

### Phase 1 (2026-12-24)

Pass 1, **stopped** at step 1.2. Stop rule, quoted: "An unexpected state, a cite that no longer holds at Phase 0, or the same step failing twice ends the phase: the agent records the state with its evidence and stops. No workaround (a loosened assertion, a skipped test, a caught and discarded error, a narrowed scope)." Nothing staged or committed.

* **1.1:** the 34 listed paths were present and are deleted in the working tree (`internal/dag/` with its 7 files, and the 33 others). Nothing else is edited.
* **1.2, first build:** `go build ./...` exit 1. `internal/intelligence/hydrator.go:539-540` (`recallMinerServers`, `mineServerRecallPatterns`, expected) and `:557`, `:562` (`collectRecallCalibrationStats`, `applyRecallCalibration`, not expected); `internal/client/sync_save_helpers.go:211` (`hydrateRoleAndPhase`, step 2.9's call, forced into Phase 1 by 1.1).
* **Stop A, a fact D5 does not hold.** `internal/intelligence/hydrator_recall_helpers.go` also holds the helpers of `CalibrateFromRecall` (`hydrator.go:552-567`), which blends recall session outcomes of brainstorm and go-modernizer into `ProxyReliability`; it is called beside `MineRecallPatterns` from `hydrator_daemon.go:67-68`, `:74-75`, a file no step names. It uses `recallMinerServers`, `tagOutcomeError`, `tagOutcomeFailed`, `serverBrainstorm` and `serverGoModernizer`, which D5 deletes as miner-only; the deleted test file holds its two tests (`TestRecallHelpers_ParseRecallSessionEnvelope`, `TestRecallHelpers_ApplyRecallCalibration`). No row decides whether it survives; the MADR's Context says the DAG feedback loop is "the only recall-reading code deleted".
* **Stop B, an unlisted file and a red Phase 1 exit.** Explored in a scratch copy (calibration helpers restored there, the taxonomy call and the handler fields of 1.2 removed): `go vet ./...` fails on `internal/client/pipeline_taxonomy_test.go` (tests of the deleted file; listed by no step) and on the `RegisterPipelineTools` calls in `coverage_test.go:39`, `list_tools_register_test.go:24` and `register_inventory_lock_test.go:42` (step 4.2's files). With those removed, vet is clean, and `go test` of `internal/handler`, `internal/client`, `internal/intelligence` and `cmd/...` fails one test, `TestListToolsThroughRegister` (`registered tools = 14, inventory = 18`); removing the four inventory entries (1.2) moves the failure to the count assertions of step 4.1 instead. Step 1.3 permits failures only in packages Phases 2 and 3 list; these are Phase 4's. `TestNoPipelineSymbols` (D1, Phase 1 in State rows to tests) would still match `CLAUDE.md:59`, the inventory tests and the hydrator test data at the Phase 1 exit.
* **Also found (D39 (k)):** `make lint` in the scratch copy flags, beyond the symbols D39 names, `statusFailed`, `statusBlocked`, `statusDone`, `statusCompleted`, `statusError`, `statusFailedAlt` and `verdictAdopt`, `verdictApprove`, `verdictAdoptWithMitigation`, `verdictReject` (`internal/handler/constants.go:48-53`, `:62-65`), and `homeDirOrDot`, `relPathOrBase`, `schemaFromStoreOrWarn`, `searchToolsOrEmpty`, `walkDirOrWarn`, `combinedOutputOrEmpty` (`internal/handler/io_helpers.go:95-202`), all unused once Tier 1 is gone.
* **Stop C, the records gate.** `python3 scripts/check_records.py --check-all` (exit 0 at Phase 0) exits 1 with the 1.1 deletions: four relative links in historical reports now point at deleted files, `0036-REPORT-move-fleet-integration-into-magictools.md:381`, `:383`, `:463` (`pipeline_tools.go`, `execute_pipeline_compose_helpers.go`, `generate_audit_report.go`) and `0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md:247` (`audit_report_helpers.go`). Step 4.5 keeps historical records untouched, and no step names these links.
* State left: the 1.1 deletions in the working tree, no other edit; the build fails as above. Gates not run: the build does not compile, so the suite, plants, lint, tidy and the host runs wait for the rulings.
* *Ruled 2026-12-24 (deviation 4):* Stop A, D5 amended and D48 open; Stop B, Phases 1 and 4 as one unit; Stop C, D49 and D39 (l), (m); next, "Record pass, then pass 2 from here (Recommended)". **Pass 2 continues from this tree:** it keeps pass 1's 40 file deletions (`internal/dag/`'s 7 files and the 33 other paths of 1.1) as they are, adds `pipeline_taxonomy_test.go`, and runs steps 1.2 to 1.2e and 4.1 to 4.6 to the Phase 1+4 exit, ~~once D48 is ruled~~ (D48 ruled 2026-12-24, deviation 5; the entry gate is met). Until pass 2 ends, the branch's working tree does not build.

### Deviations

1. *2026-12-22.* **D18 is split out and built first.** Found: `fleet/recall` `TestClose` fails under the CI fault scan at HEAD (reported in the 0046 execution record, deviation 4), and the package has no importer. Decision (owner, 2026-12-22): "I think I do not want to migrate /fleet/recall i want to do away with it", then "Delete it now as a slice of 0056 (Recommended)". Effect: the phase "D18 slice: delete fleet/recall" is added above and runs before everything else; step 4.4 is struck from Phase 4 by that slice; the rest of 0056 stays `proposed`. Added to scope beyond 4.4: the consumer-smoke, boundary-test and plants references, `fleet/doc.go`, `docs/architecture.md` and the CHANGELOG entry, none of which 4.4 named. ~~4.4 "`fleet/go.mod`/`go.sum` unchanged"~~ is confirmed by `go mod tidy -diff`, not assumed. The commit message of Phase 4's Commit 5 drops "delete fleet/recall" and "D18".
2. *2026-12-24, re-ground at `f7efcdf` (records only; before any build).* **Found:** the user docs that describe D30's synthesis weights (`configuration.md:58-59`, `:219-224`; `repository-assessment.md:99-101`) and generic pipeline text outside D23's cited lines (`README.md:13`, `:162`; `mcp-tools.md:202`; `repository-assessment.md:107`, `:112-115`, `:228`) are named by no step, and no gate catches them (D31's gate matches the four tool names and the prompt; D30's grep reads `*.go`). Step 5.5's command lacks the pathspec its prose ("outside docs") implies. **Decision:** step 5.5 is annotated with the pathspec of 5.4 (wording, no new behaviour); the doc lines are MADR row D47, `open`, with three options put to the owner. **Effect:** Phase 4 step 4.5, and possibly a new step 5.5c, change once D47 is ruled; the MADR is `proposed` until then, so the entry gate "MADR `accepted`" is not met. No other phase changes, and this PLAN's approval is kept.
3. *2026-12-24, the owner's rulings on D47 and step 0.2 (records only).* Owner, verbatim: D47 "Add the lines + a docs grep gate (Recommended)"; step 0.2 "Branch, then fast-forward". **Effect:** step 4.5 gains D47's lines; step 5.5c (new) is the docs grep gate with its plant; step 0.2 builds on `remove/execute-pipeline-dag` in the main working tree (no worktree) and, after the final gates, fast-forwards `main` to it under the session push grant (the earlier "merge only after CI green and owner approval" in "Order of execution" reads as this fast-forward). The MADR is `accepted` again (47 rows, 0 open); this PLAN's approval is kept.
4. *2026-12-24, Phase 1 pass 1's three stops (records only).* **Found:** (A) `hydrator_recall_helpers.go`, deleted by 1.1, also holds `CalibrateFromRecall`'s helpers; (B) `pipeline_taxonomy_test.go` is listed by no step, the `RegisterPipelineTools` test calls and the inventory count make Phase 1's exit red until Phase 4's edits, and `TestNoPipelineSymbols` matches Phase 4 files; (C) `check_records.py --check-all` fails on four historical-report links to deleted files, and lint flags unused symbols D39 did not list. Evidence: "Phase 1 (2026-12-24)" above. **Decision**, owner, verbatim: Stop A "This functionality should be in magictools not in recall", then "Re-source it from magictools (Recommended)"; Stop B "Phases 1 and 4 as one commit"; Stop C "Plain-text paths + delete the leftovers (Recommended)"; next "Record pass, then pass 2 from here (Recommended)". **Effect:** MADR D1, D5, D23, D25, D39 amended, D49 decided, D48 `open` (the calibration's input; the outcome data magictools records cannot supply it without new collection), so the MADR is `proposed` and the entry gate is not met until D48 is ruled. Steps added: 1.1's `pipeline_taxonomy_test.go`, 1.2a to 1.2e, the Phase 1+4 exit and Commit 1; struck: 1.3, 1.4, 4.7 and Phase 4's own exit; amended: 2.3, 2.9, 4.5, the Phase 4 preamble, "State rows to tests", Prerequisites, Completion Criteria and "Order of execution" (now 0 → 1+4 → 2 → 3 → 5). Files added to the unit's scope: `pipeline_taxonomy_test.go`, `hydrator_daemon.go`, `hydrator_extra_test.go`, `hydrator_sweep_extra_test.go`, `hydrator_test.go`, `main.go:1176-1186`, the two reports of D49. Pass 2 continues from the current tree.
5. *2026-12-24, D48 and the leftover constants ruled (records only).* Owner, verbatim: D48 "GlobalToolTracker, no new collection (Recommended)"; `outcomeApproved` and `outcomeReportGenerated` "Yes, delete them in Phase 2 (Recommended)". **Effect:** step 1.2b takes option 1 (`CalibrateReliability` reads `GlobalToolTracker`; formula and scope unchanged; four tests and plants); step 2.3 keeps the two constants; the cost is recorded in MADR D48 (a failure means a dispatch error only; the counts reset at boot). The MADR is `accepted` again (49 rows, 0 open), so the entry gate is met; this PLAN's approval is kept, and Phase 1 pass 2 continues from the current tree.

### Record passes

1. *2026-12-23, re-ground and completion (records only).* Owner: "start the 0056 review now". Re-grounded at `b885a26` (51 held, 8 moved, 5 changed, 4 gone); placeholders Grounding Reference, Prerequisites and Completion Criteria filled; State rows to tests, per-phase exits, step 0.0 and the Stop rule added; the D18 slice's execution entry recorded from git; O10 struck. Seven open rows (D27 to D33) go to the owner. No code; nothing staged.
2. *2026-12-23, the owner's rulings on D27 to D33 (records only).* Owner, verbatim: D27 "Baseline minus 4 (Recommended)"; D28 and D29 "Behaviour asserts + in-process tests (Recommended)"; D30 and D31 "Delete keys + exclude the index (Recommended)"; D32 and D33 "0045's shared files landed; 0056 next (Recommended)". Seven rows decided, each with a test or gate and a plant (State rows to tests); steps changed: 0.1, 0.3, 0.4, 0.5, 0.7 (new), 2.1, 2.2, 3.6b (new), 3.7, 4.1, 4.3, 5.3, 5.4, 5.6, 5.7; Prerequisites, shared-file order and Completion Criteria updated. 33 rows, 0 open. The MADR stays `proposed` pending the missing-case review. No code; nothing staged. The follow-up for the 0044 and 0046 records is in the MADR's "Follow-ups".
3. *2026-12-23, the owner's rulings on the missing-case review, M1 to M8 (records only).* Owner, verbatim: M3 "Delete, with corrected note + guards (Recommended)"; M1 and M2 "Preserve both (Recommended)"; M5 and M6 "Delete residue; sweep data at boot (Recommended)"; M4, M7 and M8 "Exclusions, rewrite test, wait for HFSC/CSSA (Recommended)". Rows added: D34 to D45, decided, each with a test or check and a plant where behaviour changes; D46 (`MCP_GO_BIN_PATH` where go-modernizer reads it), found by this pass, open. Rows amended: D1 to D4, D7 to D10, D12, D14, D16, D17, D19, D22, D27, D29, D30. Steps changed: 0.4, 0.6, 0.8 (new), 1.1, 1.2, 2.1, 2.4, 2.4a (new), 2.5, 2.8, 2.10, 2.10a, the Phase 2 exit, 3.3, 3.4a (new), 3.6c (new), 3.7, the Phase 3 exit, 4.1, 4.3, 4.5, the Phase 4 exit, 5.4, 5.5, 5.5a (new); Grounding Reference rows 69 to 97 (new), Prerequisites, State rows to tests, Rollback, Completion Criteria, Risks. 46 rows: 45 decided, 1 open. The MADR stays `proposed`. No code; nothing staged.
4. *2026-12-23, D46, D37 and acceptance (records only).* Owner, verbatim: D46 "Delete every mention" (not the recommended option: delete `MCP_GO_BIN_PATH` everywhere in this repository, including go-modernizer's template entries and `README.md:163`; cost: template users lose go-modernizer's explicit Go path and it falls back to `PATH`; go-modernizer's reader is a follow-up in its own repository; `TestNoGoBinPathEnv` and step 5.5b added); D37 "HasPrompts + nolint (Recommended)"; acceptance "Accept; build after P5/CS2 (Recommended)". The MADR is `accepted` and this PLAN `accepted` (approved) as of 2026-12-23; the build starts only after HFSC P5 and CSSA CS2 have committed `Makefile` and `docs/README.md` (D33, D45), and the owner's `proceed`. 46 rows: 46 decided, 0 open. No code; nothing staged.
5. *2026-12-24, re-ground at `f7efcdf` (records only).* Owner, verbatim: "for the magictools work, completely re-ground the madr/plan in the codebase facts and update the docs before proceeding." Every cite read again at `f7efcdf`: 242 file:line cites (240 hold, 2 moved), commit cites (3 hold, 3 moved: `b885a26`, `8c00030`, `d9a2463` are not on `main`), facts (4 changed: `fleet/v0.3.0` releases the D18 removal, 0057 committed, D45 met, "`configuration.md` none"), none gone. No file under `cmd/` or `internal/` changed since `b885a26`; CS2 and HFSC P5 and P9 change no row. Prerequisites: 0048 and 0045's shared files landed, none of P6, CS4, CS5 landed, D45 met. One new case, D47, `open`; the MADR is `proposed`; deviation 2. `docs/README.md`'s two 0056 rows updated; `docs/architecture.md` and the guides describe the code at `f7efcdf` truly (the pipeline still exists there) and are not edited; 0050-REPORT's facts hold and it gets no note. No code; nothing staged.
6. *2026-12-24, D47 and step 0.2 ruled (records only).* Owner, verbatim: D47 "Add the lines + a docs grep gate (Recommended)"; step 0.2 "Branch, then fast-forward". D47 decided (MADR state table, "Owner rulings (2026-12-24)"); steps changed: 0.2, 4.5, 5.5c (new); Prerequisites, State rows to tests and Completion Criteria updated; deviation 3. The MADR is `accepted` (47 rows, 0 open); this PLAN stays approved. No code; nothing staged.
7. *2026-12-24, Phase 1 pass 1's stops ruled (records only).* The four rulings of deviation 4 recorded; the calibration grounded at HEAD (`33905e9`) with `git show` and `git grep`, and the sibling repositories searched for `__orchestrator_signal` (none of five emits it); D39's leftovers and D49's links re-grounded at HEAD. MADR: D1, D5, D23, D25, D39 amended; D48 (open, three options) and D49 (decided) added; the section "Record pass 2026-12-24: Phase 1 pass 1 stops (proposed)"; status `proposed` (49 rows, 48 decided, 1 open). PLAN: deviation 4. `docs/README.md`'s two 0056 rows updated. The working tree keeps pass 1's deletions; no code edited; nothing staged.
8. *2026-12-24, D48 and the leftover constants ruled (records only).* Deviation 5's two rulings recorded: MADR D48 decided (option 1, its cost stated), D39 (l) and Consequences annotated, "Owner rulings (2026-12-24, D48 and the leftover constants)" added; status `accepted` (49 rows, 0 open). PLAN: steps 1.2b, 2.3 and the Phase 1+4 exit, the entry gate, Prerequisites, State rows to tests and Completion Criteria updated. `docs/README.md`'s two 0056 rows updated. No code; nothing staged.
