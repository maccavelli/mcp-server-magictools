---
status: in-progress
date: 2026-12-29
associated-madr: "0057-MADR-tool-call-learning-intelligence.md"
---

# Implement tool-call learning intelligence for align_tools ("call memory")

Associated MADR: [0057-MADR-tool-call-learning-intelligence.md](0057-MADR-tool-call-learning-intelligence.md)
(`accepted` 2026-12-24, amended 2026-12-27 by the owner's rulings; 29 rows, D1 to D17 and D28 to D39: 27 decided with tests, D16 sequencing, D17 out of scope). Row IDs are that record's.
Research: [0057-REPORT-tool-learning-optimization-and-hardening-research.md](../reports/0057-REPORT-tool-learning-optimization-and-hardening-research.md).

Drafted on 2026-12-27 against `main` at `5fa32a3`, after
[0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md](0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md)
landed (its PLAN is `implemented`), as D16 requires. The owner's word on 2026-12-27, verbatim: "Draft the 0057 PLAN
(Recommended)", described as "Write 0057's PLAN against the post-0056 tree; it comes to you for approval before any build."

Nothing here runs until the owner approves this PLAN and says `proceed`, `execute the plan` or `do phase N`. Six
questions (Q1 to Q6) came from this draft's re-ground and missing-case reading; the owner ruled all six on 2026-12-27
(see "Owner rulings", below), and the MADR carries them as decided rows. This PLAN changes no decision of the MADR; where
the tree or another record disagrees with a decided row, the disagreement is a question, not an edit.

## Goal

- `internal/learning` exists, imports only the five packages D1 allows, and is active only under D2's gate, `shadow` by
  default (D2, D15).
- Every dispatch outcome at `executeProxyPipeline` is stored under `learn:evt:` with no text, a full-width int8 vector
  when the query-vector memo holds one, both rank fields, a TTL and a cap (D3, D4, D5, D8, D32, D33).
- One query vector per align call: a memo filled by the search path's own embed, single-flighted, reused by PRF (in
  vector space), retries, `user_prompt` and learning; learning never calls `Embed` (D5, D7, D30, D37).
- In `on` mode one decayed, kernel-weighted Beta posterior per (query, tool) boosts the discovery order after the align
  cache read and vetoes inline execution below a Wilson bound; learning never widens the gap (D9, D10, D28, D34, D35).
- Learning cannot slow, break or silently regress dispatch: latency budget, panic recovery, deterministic replay, an
  estimator, an automatic trip to `shadow` and an automatic recovery under D36(d)'s rule (D15, D33, D36).
- Invalid learning settings fail safe to `off` or the default with a warning in `self_check` (D39); learning metrics sit
  under a `learning` key of the telemetry snapshot (D12).
- Align output is reproducible: `AnalyzeIntent` returns a total order and align sorts break ties by URN (D29).
- `ClassifyError` checks typed errors first and matches whole words, for learning and `RecordToolError` (D38).
- The counters, the `self_check` section and the docs say what learning does (D12, D15).

## Scope

In scope: `internal/learning` (new); the touch points in `internal/handler`, `internal/db`, `internal/vector`,
`internal/intelligence`, `internal/telemetry`, `internal/config`, `internal/client` (snapshot) and
`cmd/mcp-server-magictools` (wiring); the replay fixture; docs; a root `CHANGELOG.md`; this repository's plants files.

Out of scope (D17, verbatim classes): argument prediction, per-host personalization, cross-install aggregation, any
LLM judge or generation, native-tool learning (`sync_servers` et al.: `server == magictools` loopback dispatches record
nothing), the deleted synergy machinery, a dashboard panel. Also out: new MCP tools (D12), an `update_config` key for
learning (D15 makes the flip a config edit), the vector engine's own search (the report's graph-versus-scan finding is a
follow-up, not a row), 0056's open follow-ups, and the go-mcp-lib runtime move (0053).

## Grounding Reference

### Re-ground at `5fa32a3` (Phase 0, done while drafting, 2026-12-27)

Every cite the MADR makes, read at `5fa32a3` with `git show 5fa32a3:<path>` (never the shared working tree, where
another agent is building 0046 CS3 in `fleet/`). The MADR's code facts were read at `79f01b8` and the report's at
`289b3c1`; both are ancestors of `5fa32a3`.

| # | MADR cite (row) | At `5fa32a3` | Status |
| :--- | :--- | :--- | :--- |
| 1 | `internal/handler/align_tools_*.go` (front matter) | `align_tools_fetch.go`, `align_tools_helpers.go`, `align_tools_resolve_helpers.go` | held |
| 2 | `proxy_handlers.go` (front matter) | `AlignTools` `:103-185`, `CallProxy` `:225-273` | held |
| 3 | `internal/db/search_fusion_helpers.go`, fusion and its embed site (front matter) | `runVectorSearchOverlay` `:18-34` | held |
| 4 | `executeProxyPipeline`, two callers (front matter, D8) | `proxy_handlers.go:314`; callers `CallProxy` `:272` and `alignTryInlineExecution` `align_tools_helpers.go:72` | held |
| 5 | Embedder interface, gemini/openai/voyage/ollama, `internal/vector/client.go` (front matter) | interface `:20`; `Embed` at `:85`, `:155`, `:208`, `:264` | held |
| 6 | the vector engine's already-called search path (front matter) | `SearchWithScores` `store.go:814` → `searchScored` `:762` | held |
| 7 | `TriggerMap`/`AnalyzeIntent`, `internal/db/badger.go:2615` (front matter) | `AnalyzeIntent` `:2410-2448`; the trigger map is `GetTriggers` `:2384` (no symbol `TriggerMap`) | moved |
| 8 | commit `79f01b8` (front matter) | ancestor of `5fa32a3` | held |
| 9 | commit `289b3c1` (D5, D7, research) | ancestor of `5fa32a3` | held |
| 10 | `internal/{db,vector,telemetry,config,intelligence}` (D1) | all five exist | held |
| 11 | `intelligence.vector_enabled` (D2) | `config.go:283` (`vector_enabled` under `intelligence:`) | held |
| 12 | `intelligence.learning_mode` (D2) | absent | absent, new as expected |
| 13 | Badger prefix `learn:evt:` (D3) | no `learn:` key anywhere | absent, new as expected; no collision |
| 14 | `search_fusion_helpers.go:28` (D5) | `e.SearchWithScores(ctx, query, searchRecallK)` | held |
| 15 | `store.go:678` at `289b3c1` (D5) | the search path's query embed is `store.go:773` in `searchScored` (task type `:770`); `:678` is the same call in `Search`, which only `query_compliance` and `analyze_system_logs` call (`diagnostic_handlers.go:82`, `:208`) | moved |
| 16 | the embedder sentinel hash (D5) | `computeSentinelHash` `store.go:55-58`, `dimensionSentinel` `:46-53` | held |
| 17 | `client.go:85`, `:155`, `:208` (D7) | `Embed` of Gemini, OpenAI, Voyage; network calls at `:116`, `:168`, `:217` | held |
| 18 | `search_fusion_helpers.go:41`, `:48`, `SearchQueryTrace` (D7) | held; the query also reaches `SearchQueryTrace` at `align_cache.go:40`, `search_fusion_helpers.go:278`, `:366` (stored at `search_tools_fusion.go:33`) and the collision ring (`search_fusion_helpers.go:72-81`) | held (more writers than cited; D7's rule covers them, and `TestUserPromptNeverInTrace` reads every one) |
| 19 | `executeProxyPipeline`'s paths: response-cache hit, lazy boot, token-budget breaker, downstream (D8) | `:351-363`, `:365-368`, `:396-398` (`proxyCheckTokenBudget`, `proxy_dispatch_helpers.go:106-118`), `:400`; also the post-boot revalidation rejection `:376-382` (0031 S4), which D8 does not name | held (the extra path is `SCHEMA_MISMATCH`, weight 0, by D8's own table) |
| 20 | `intelligence.ClassifyError` (D8, D38) | `self_correct.go:132-146`, `ClassifyError(errStr string)`; its one production caller passes `err.Error()` | held; takes a string, so D38's typed-first check needs it to take an `error` (Phase 1) |
| 21 | `ProxyReliability` (D8) | `search_fusion_helpers.go:345-347` | held |
| 22 | fusion and PRF (D9) | `alignApplyPRFExpansion` `align_tools_resolve_helpers.go:97-144`, second `SearchTools` `:121` | held |
| 23 | the align cache (D9, D30, D34) | key `alignBuildCacheKey` `:16-29` (raw `args.Query` at `:19`), read `:31-42`, store `:218-228`; LRU of 500 (`constants.go:68`, `handlers.go:65`) | held |
| 24 | self-check output (D12) | `SelfCheck` `diagnostic_handlers.go:335-399` | held |
| 25 | "one row in `get_metrics`" (D12) | magictools registers no `get_metrics` tool (`diagnostic_handlers.go:23-30`, `sync_handlers.go:162`, `inventory.go`), at `5fa32a3` or at `79f01b8`; the only `get_metrics` is recall's, which the snapshot calls (`internal/client/snapshot_helpers.go:54`) | **gone, changes D12; ruled 2026-12-27 (Q1): the snapshot `learning` key** |
| 26 | "selfcheck golden updated" (D12's test) | no `self_check` golden exists; the field tests are `TestSelfCheckVectorTelemetryFields` (`diagnostic_handlers_test.go:58`) and `TestSelfCheckListsUnknownKeys` | gone; replaced by `TestSelfCheckLearningSection` in that style (the row's outcome is unchanged) |
| 27 | `internal/telemetry` registration (D12) | the package exists; counters are atomic fields on registries (`search_metrics.go:24-64`) | held |
| 28 | `alignIsMutativeTool` and its 16 verbs, `align_tools_helpers.go:89-103` (D28) | absent | gone, as D28's note of 2026-12-25 records (0056 D51) |
| 29 | the ×0.75 relaxation `:44-47` (D28) | one gap at `align_tools_helpers.go:39-45` | gone, as recorded (0056 D51) |
| 30 | `h.Config.ConfidenceGap`, else `config.Intelligence.ConfidenceGap`, default 0.4 (D28) | `align_tools_helpers.go:40-43`; `constants.go:24` | held |
| 31 | `DynamicGapPassesSafe`, `search_metrics.go:61`, writer `:50-52` (D28) | absent | gone, as recorded (0056 D51) |
| 32 | `verbDelete`, `verbUpdate`, `cache_helpers.go:21` (D28) | `constants.go:74-75`; used at `cache_helpers.go:21` | held |
| 33 | the `scoreThreshold` test of the gate (D28) | `align_tools_helpers.go:47-51` (falls back to 0.5 when the setting is 0 or less) | held |
| 34 | `TestInlineGapSameForEveryTool` (D28) | built by 0056 in `internal/handler/removal0056_test.go` | held |
| 35 | `badger.go:2615` (D29) | `AnalyzeIntent` `:2410-2448`; it collects servers into a map (`:2416`) and returns its keys (`:2443-2447`) | moved |
| 36 | `proxy_handlers.go:151`, element `[0]` (D29) | the call `:151`, `[0]` at `:153` | held |
| 37 | `align_tools_resolve_helpers.go:246`, "kept by 0056 D38" (D29) | `alignSortByConfidence` `:233-240`, `sort.SliceStable` `:237`; 0056 D38's `TestAlignResultsSortedByConfidence` pins ties **in input order** | moved; conflicted with D29; ruled 2026-12-27 (Q2): D29 governs, URN order |
| 38 | `proxy_pipeline_helpers.go:190`, `RecordToolError` (D38) | file renamed `proxy_dispatch_helpers.go` (0056 D19); call `:102` in `proxyRecordDispatchFailure` `:84-104`; `RecordToolError` `badger.go:1037-1039` | moved |
| 39 | typed errors incl. MCP error codes (D38) | go-sdk v1.6.1 `jsonrpc.Error` (= `WireError`, field `Code`), `CodeInvalidParams` -32602 | held |
| 40 | `_meta` on the request and the result (D6, D7) | go-sdk v1.6.1 `CallToolParamsRaw.Meta`, `CallToolResult.Meta` (`mcp/protocol.go:57`, `:74`); a result `Meta` is already set at `proxy_handlers.go:732` | held |
| 41 | 0056 lands first (D16) | 0056 PLAN `implemented` (`94ec0e4`), MADR `accepted`; `5fa32a3` adds `internal/configtest` | held |
| 42 | `internal/learning`, `replay_test.go`, `testdata/` (D1, D14) | absent | absent, new as expected |
| 43 | the research report (Research) | `docs/reports/0057-REPORT-tool-learning-optimization-and-hardening-research.md` | held |

Counts: 43 cites. 30 held (4's caller line moved from `:79` to `:72` inside a held symbol cite); 5 moved (7, 15, 35, 37,
38); 3 gone as the MADR already records (28, 29, 31); 2 gone that the MADR does not record (25, which changes D12 and was
Q1; 26, whose equivalent test is named); 3 absent and new as expected (12, 13, 42). One moved cite (37) conflicted with
another record's decided test (Q2); the owner ruled both on 2026-12-27.

### Facts this PLAN rests on (read at `5fa32a3`; not MADR cites)

- The `intelligence:` block is restart-only: the watcher copies the top-level keys live and keeps `Intelligence` as
  started, warning through `noteRestartRequired` (`internal/config/watcher.go:221-228`, `restart_notice.go:8`). The
  learning keys live in that block, so a mode flip is a config edit plus a restart (D15 holds: no code change).
- Every Badger write in `internal/db` goes through the store's write gate (`Store.write`, `badger.go:403-432`), which
  refuses writes once `Close` begins. Learning's writes are `internal/db` methods through that gate.
- Badger v4.9.1 (`go.mod:11`) exposes `Entry.ExpiresAt` (`structs.go:132` in the module): TTL can be set from the
  injected clock, so D32's TTL test needs no wall-clock wait.
- `golang.org/x/sync v0.25.0` is a direct requirement (`go.mod:29`); `singleflight` adds no module.
- Sorts on the align path: `alignSortByConfidence` (`align_tools_resolve_helpers.go:233-240`), `sortResultsByConfidence`
  (`proxy_handlers.go:30-34`, used by PRF at `align_tools_resolve_helpers.go:141`), `rerankFusionResults`' two insertion
  sorts (`search_fusion_helpers.go:142-146`, `:166-170`), `sortRankedPairs` (`:234-245`), `rebuildRankedPairs`
  (`search_gates.go:104-115`), `recordSearchCollisionGap` (`search_fusion_helpers.go:64-68`), the fallback's sort
  (`fallback_helpers.go:77`) and `searchScored`'s (`store.go:805`). `collectFusedToolRecords` ranges over a map
  (`search_fusion_helpers.go:99`), so equal scores reach the stable sorts in map order.
- The `align_tools` input schema is `additionalProperties: false` (`internal/handler/inventory.go`, the `align_tools`
  entry); `user_prompt` must be declared there.
- `internal/configtest`'s `TestEveryReachingPackageIsolates` (`isolation_coverage_test.go:60`) fails any package whose
  tests reach the real configuration without a `TestMain` through `configtest.Isolate` and `Finish`; `internal/learning`
  imports `internal/config`, so it needs one (0056 PLAN deviation 16, passes 5 and 6).
- `TestDispatchCallersAllowlist` and `TestExecuteProxyCallersAllowlist` (0056 D35) allow only `CallProxy` and
  `alignTryInlineExecution` to reach dispatch; learning records inside `executeProxyPipeline` and never dispatches.
- The repository has no root `CHANGELOG.md` (only `fleet/CHANGELOG.md`); the latest root tag is `v1.7.1`.
- `make test` and `make race` run with `-tags magictoolstestseam` (`Makefile:63-69`).
- No `get_metrics` tool exists in magictools (cite 25; ruled, Q1); the telemetry snapshot (`internal/client/snapshot_helpers.go:66`
  onward) is the map 0046 CS4's inventory reads.

## Owner rulings (2026-12-27)

The six questions this draft raised were ruled by the owner on 2026-12-27. Each is now a decided row, or an amendment to
one, in the MADR (see its "Owner rulings 2026-12-27" table); the labels are verbatim. None is open.

| Q | Question (blocked phase) | Ruling | Row | PLAN effect |
| :--- | :--- | :--- | :--- | :--- |
| Q1 | Where D12's `get_metrics` row goes, cite 25 gone (6.6) | "Snapshot 'learning' key (Recommended)" (the owner first asked whether a tool could be hidden; MCP has no standard hidden-tool mechanism, so the snapshot was chosen) | D12 | every `learning_*` counter and gauge under a `learning` key of the telemetry snapshot; no new tool; step 6.6 and `TestSnapshotLearningKey` |
| Q2 | D29's URN tie-break against 0056 D38's input-order test, cite 37 (1.3) | "D29 governs (Recommended)" | D29 | step 1.3 changes `TestAlignResultsSortedByConfidence` to URN order and adds a dated note to 0056's MADR (D38) and PLAN in the same commit; this PLAN edits no 0056 file now |
| Q3 | What returns a tripped host to `on`, D15 against D36(d) (6.3, 6.4) | "Automatic recovery" (not the recommended option) | D15 (old text struck), D36, D12 | no marker key, no fingerprint: recovery by D36(d)'s rule, exactly as the MADR states it; steps 6.3 and 6.4 and seven tests |
| Q4 | What a "source" is, D35 against D3 (4.1, 5.6) | "Add a hashed session-id field (Recommended)" | D3, D35 | `source` in schema v1: keyed HMAC-SHA256 of the session id, first 8 bytes, 16 hex characters; the install key at `learn:key:source`; steps 4.1, 4.4 and 5.6 |
| Q5 | D31's `TestScoringLatencyAtCap` is wall-clock-decided (5.2) | "Work-bound test + benchmark (Recommended)" | D31 | a work-counting test hook and `BenchmarkScoringAtCap`; step 5.2 |
| Q6 | Invalid learning settings, a missing case (2.2) | "Fail safe to off/default + warn (Recommended)" | D39 (new) | four fallback rules, one warning each, `config_warnings` in `self_check`; step 2.2 |

## Prerequisites

| ID | Prerequisite | Needed before | State at drafting |
| :--- | :--- | :--- | :--- |
| P1 | 0056 has landed (D16) | Phase 1 | met: `5fa32a3` |
| P2 | This PLAN approved, and the owner says `proceed` or `do phase N` | Phase 1 | met 2026-12-27 for Phases 0 and 1 only: "approved for 0057 P0 and P1" (owner); Phase 2 met 2026-12-28: "Start Phase 2 (Recommended)" (owner) |
| P3 | Q1 to Q6 ruled, and the MADR amended by dated note where a ruling changes a row | each phase | met 2026-12-27 (the MADR's "Owner rulings 2026-12-27" table and the amended rows) |
| P4 | Re-ground delta at the build's HEAD (step 0.2) shows no decided row contradicted | each phase | met for Phase 1 at `5fa32a3` (Phase 0, pass 3, 2026-12-27); repeated at each later phase |
| P5 | Q2 ruled "D29 governs": 0056's MADR (D38) and PLAN annotated by a dated note in the same commit as the test change | step 1.3 | ~~not yet (the step does it; 0056 is not edited before)~~ met 2026-12-27 by Phase 1, pass 1 (the notes ride in the phase commit) |

## State rows to tests

One line per decided row. "Plant" is the deliberately broken input each test must be seen to fail on, run on a scratch
copy (never the tree) through `go-shared/scripts/plant.py` and this repository's `scripts/plants/0057-pN.json`.

| Row | Tests (red first) | Phase | Plants |
| :--- | :--- | :--- | :--- |
| D1 | `TestLearningImportsAllowlist`: module-internal imports of every non-test file of `internal/learning` are a subset of `internal/{db,vector,telemetry,config,intelligence}`, and it imports no third-party module | 2 | an import of `internal/handler` fails it; an import of `internal/intelligence` passes (two-sided) |
| D2 | `TestLearningInactiveWithoutEmbedder`, `TestLearningOffHardStops` (2); `TestLearningShadowComputesButDoesNotApply` (5) | 2, 5 | the embedder check removed; `off` treated as `shadow`; shadow applying the boost |
| D3 | `TestEventRoundTrip` (static half 4, rank half 5; includes `source`), `TestEventSchemaVersionRefused` (v≠1 dropped and counted), `TestNoTextFields`; Q4: `TestSourceIsKeyedHash`, `TestNoRawSessionIDStored`, `TestSourceAbsentForURNOnly`, `TestSourceKeyPersistsAcrossRestart`, `TestSourceKeyNotAnAggregate` (all 4) | 4, 5 | a rank field not marshaled; v2 accepted; a `query` field added to the record; Q4: unkeyed SHA-256; the raw session id stored; `source` on a `urn_only` event; the key regenerated at boot |
| D4 | `TestRingCapPrunesOldest`; the model-change tests are D32's | 4 | the cap delete skipped |
| D5 | `TestNoDuplicateEmbedWhenFusionEmbeds`, `TestMemoInvalidatedOnModelChange` (3); `TestLearningNeverCallsEmbed`, `TestEventRecordedWithoutVectorOnMemoMiss`, `TestEventsWithoutVectorCountedByReason` (4) | 3, 4 | a fallback `Embed` in learning; the sentinel left out of the memo key; the reason increment skipped |
| D6 | `TestAttributionPrecedence`, `TestSessionFallbackExpiry` (injected clock), `TestTokenEchoRoundTrip` | 4 | session preferred over token; the TTL check removed; the token not emitted in `_meta` |
| D7 | `TestUserPromptOverridesQuery`, `TestUserPromptNeverLogged`, `TestUserPromptOverCapTruncated`, `TestNoPromptMetaNoBehaviorChange`, `TestUserPromptNeverInTrace`; `TestUserPromptIgnoredWhenLearningInactive` (2026-12-29) | 3 | `_meta` winning over the argument; the prompt logged at debug; the 1,024-byte cap skipped; the prompt passed into `SearchTools`; the gate check removed |
| D8 | `TestOutcomeClassificationTable`, `TestCacheHitRecordsOkCached`, `TestBothPathsInstrumented`, `TestOutcomeLabelTable`, `TestCacheHitCountedOnce` (4); `TestClassifyTypedErrorsFirst` (1, with D38) | 1, 4 | `SERVER_UNAVAILABLE` at −1; the cache-hit dedupe removed; the inline path uninstrumented; the budget breaker labelled `TOOL_ERROR` |
| D9 | `TestBoostMonotonicInSuccessRate`, `TestBoostCapped`, `TestShadowLeavesOrderUnchanged`, `TestBoostIgnoresLowSim`, `TestBoostPrefersRateOverVolume`, `TestGateAndBoostAgree`, `TestDecayHalvesWeightAt14Days`, `TestKernelZeroBelowThreshold` | 5 | the `n_eff` normalization removed; the 0.15 cap removed; the kernel threshold at 0.5; a 7-day half-life; shadow writing the order |
| D10 | `TestInlineVetoBelowLB`, `TestLearningNeverCreatesInline`, `TestGateAndBoostAgree` (with D9), `TestLearningNeverLoosensGap`, `TestBoostNeverWidensInlineGap` (with D28) | 5 | the veto skipped; a bound ≥ 0.90 inlining a gap-refused call; the gate reading the boosted score |
| D11 | `TestDropCounterIncrementsUnderFlood`, `TestDispatchNeverBlocks` | 4 | a blocking send; the drop increment skipped |
| D12 | `TestMetricsRegistered` (grows in 4, 5, 6: every counter, gauge and label of D12, including `learning_vectors_retired_total`, `learning_auto_recoveries_total` and `learning_mode_effective`); `TestSelfCheckLearningSection` (6); Q1: `TestSnapshotLearningKey` (6); `TestEventsWithoutVectorCountedByReason` (4, D5); `TestVectorsRetiredCounterMoves` (4, D32) | 4, 5, 6 | a counter never registered; the section missing a counter; the increments skipped; Q1: a counter missing from the snapshot key |
| D13 | `TestBootRehydratesFromEvents`, `TestNoAggregateKeysWritten` | 4 | rehydration skipping current-model vectors; an aggregate key written |
| D14 | `TestReplayHarness` (≥ 200 triples; top-1 and inline precision ≥ the static baseline after replay; fixed seed, injected clock, fake embedder) (2, gated from 5); `TestReplayPRFNoAccuracyLoss` (3) | 2, 3, 5 | the outcomes not applied; PRF with the Rocchio weight zeroed must fail the comparison |
| D15 | docs (7); rollback is one key (7); `TestSoakReportFromShadowEvents` (6, with D33); Q3: the recovery tests of D36 (6) | 6, 7 | the report reading `on`-mode events only |
| D16 | none: sequencing, met (P1) | — | — |
| D17 | none: out of scope, held by Scope above | — | — |
| D28 | `TestInlineGapSameForEveryTool` (0056-built; stays green); `TestLearningNeverLoosensGap`, `TestBoostNeverWidensInlineGap` (5); 0056 step 2.6a's exit grep re-run (7) | 5, 7 | the ×0.60 relaxation restored; the gate reading the boosted score; the counter restored makes the grep print |
| D29 | `TestAnalyzeIntentDeterministic` (three matching triggers, 100 calls, one answer; the plant run first to confirm 100 map-order calls disagree), `TestSortTieBreakByURN` (every sort of the facts list); Q2: `TestAlignResultsSortedByConfidence` (0056-built, tie leg changed to URN order) | 1 | map order returned; one sort's URN tie-break removed (one plant per sort, the final sort's included: input order returns and the tie leg fails) |
| D30 | `TestSingleFlightEmbed`, `TestPRFVectorSpaceNoSecondEmbed`, `TestReplayPRFNoAccuracyLoss`, `TestRetryReusesVector`, `TestAlignCacheKeyNormalized`; `TestPunctuationOnlyQueryKeptUnstripped` (2026-12-29) | 3 | the single-flight removed; the second embed restored; the Rocchio weight zeroed; the retry bypassing the memo; normalization off; stripping to empty (OPEN-1) |
| D31 | step 5.2's measurement and choice, recorded; `TestScoringLatencyAtCap` (Q5: a deterministic work bound by a dot-product counting hook, no clock); `BenchmarkScoringAtCap` (recorded, compared with the D36 budget by the gate step) | 5 | the scan reading every tool's rows fails the work bound; a recorded figure above the budget fails the gate step |
| D32 | `TestEventKeyTimeOrdered`, `TestRetentionByTTL`, `TestOtherModelEventKeptAndCountedInStats` (rate 4, posterior 5, estimator 6), `TestFlusherStripsStaleVector`, `TestModelChangeNoDelete`, `TestVectorsRetiredCounterMoves`, `TestModelFlipBackDoesNotRestore`, `TestRingCapPrunesOldest` | 4, 5, 6 | the MADR's named plants: the scoring filter removed; the stats path filtering on `emb_model`; the flusher deleting instead of rewriting; `DropPrefix` restored; the increment skipped; a strip that keeps `emb`; the TTL omitted |
| D33 | `TestEventCarriesBothRanks` (5); `TestEstimatorOnReplayFixture`, `TestSoakReportFromShadowEvents` (6) | 5, 6 | `learned_rank` left zero; ranks swapped flip the sign |
| D34 | `TestAlignCacheHoldsStaticOnly`, `TestBoostAppliedAfterCacheRead`, `TestBoostNeverWidensInlineGap` | 5 | the boost written into the cache |
| D35 | `TestURNOnlyNeverFeedsRouting`, `TestPerSourceCapBoundsContribution`, `TestQueryHashDedupe`; Q4: `TestPerSourceCapKeysOnSourceField`, `TestDedupeKeysOnSourceField` | 5 | URN-only events counted; the cap removed; the dedupe removed; the cap keyed on tool alone; the dedupe ignoring `source` |
| D36 | `TestReplayDeterministic`, `TestNoWallClockInLearning` (2); `TestLearningPanicRecovered` (record and flusher legs 4; score, boost and gate legs 5); `TestLearningBudgetFailsOpen` (5); `TestAutoTripToShadow`, `TestAutoTripHysteresis` (6); Q3 (6): `TestTripStaysThroughCooldown`, `TestRecoversAfterCooldownAndConditions`, `TestRecoveryNeedsBothConditions`, `TestReTripOnRecurrence`, `TestRecoveryDoesNotReuseTrippingEvidence`, `TestTripNotPersistedAcrossRestart`, `TestConfiguredModeNeverRewritten` | 2, 4, 5, 6 | a `time.Now` in `internal/learning`; recovery removed per entry point; no budget; the estimator's sign flipped; hysteresis removed; Q3: the dwell check removed; recovery never fired; either condition alone recovering; the window not reset at recovery; the window starting at boot; a trip marker persisted; the configured mode rewritten |
| D37 | `TestUserPromptEmbeddedOncePerAlignCall`, `TestUserPromptVectorFromMemo`, `TestUserPromptNeverInTrace` (3); `TestLearningNeverCallsEmbed` (4); `TestUserPromptIgnoredWhenLearningInactive` (3, 2026-12-29) | 3, 4 | a second embed of the prompt; the memo key holding the text; the gate check removed |
| D38 | `TestClassifyWordBoundary`, `TestClassifyTypedErrorsFirst`, `TestClassifyErrorTable`, `TestRecordToolErrorLabels` | 1 | the substring match restored; strings before types; one row's label changed |
| D39 | Q6: `TestLearningInvalidSettingsFailSafe`, `TestInvalidLearningSettingsLoadsAndWarnsOnce`, `TestSelfCheckListsLearningConfigWarnings` | 2 (the first two), 6 (the third) | an unknown mode treated as `shadow`; a boost above the cap used as written; the load refused; the section omitting `config_warnings` |

Each phase's exit includes `TestEveryReachingPackageIsolates`, `TestDispatchCallersAllowlist` and
`TestExecuteProxyCallersAllowlist` green.

## PLAN-stage decisions

The MADR leaves these to the PLAN (D14, D29, D31, D32, D35, D36) or is silent on a detail the build needs. Each is
recorded here; a value set on the fixture is entered by a dated amendment in the phase that sets it, before that
phase's tests are final.

1. **`AnalyzeIntent` order (D29).** Matched servers are sorted by the number of distinct trigger keywords matched,
   descending, then by server name, ascending.
2. **The query-vector memo (D5, D30, D37).** It lives in `internal/vector` beside the embed it wraps. Key: SHA-256 over
   the sentinel hash, the task type and the normalized text, so the memo holds no text (D37: "not memoized as text").
   Value: the `[]float32`. A bounded LRU of 512 entries, cleared when the sentinel changes. The embed input is the
   normalized text, so a memo value is a function of its key. Concurrent misses on one key share one `Embed` through
   `golang.org/x/sync/singleflight`. A last-outcome side table (same bound) records an embed error per key, so learning
   can tell `embed_failed` from `memo_miss`; it never stops a retry from embedding.
3. **Normalization (D30(d)).** Lower case, trim, collapse whitespace runs to one space, strip trailing `.?!,;:`. One
   function keys the align cache and the memo. *Amended 2026-12-29 (owner, "Keep it unstripped (Recommended)"):* it applies only where it leaves a non-empty string; otherwise the lower-cased, collapsed text is kept, and a text of only spaces is left as typed.
4. **Vector PRF (D30(b)).** `q' = unit(q + β · mean(v₁..v₃))` over the top three results' graph vectors (read as
   `SearchByNode` reads them, `store.go:855`), searched through a new `SearchWithVector`; the lexical leg keeps its term
   expansion. β is set on the fixture from {0.25, 0.5, 0.75}: the largest top-1 with no loss against embedded-string
   expansion; if none qualifies, the phase stops.
5. **Event layout (D31).** Provisionally the per-tool struct-of-arrays int8 matrix. Step 5.2 measures it at the cap on
   the fixture with `BenchmarkScoringAtCap` (Q5; `TestScoringLatencyAtCap` is the work bound, not a timing); the D36 budget is the smallest of 5, 10 and 20 ms that is at least three times the measured p99 per
   align call. If even 20 ms is not, the matrix is not adopted and the step stops for the owner (D31 keeps full-width
   int8 and exact results whatever is picked).
6. **Flusher batching (D11, D32).** A batch closes at 64 events or at a flush tick (an injected ticker; one second in
   production). One Badger write batch, through the store's write gate, holds: the puts, each with `ExpiresAt` = event
   time + retention on the injected clock; the cap deletes, oldest first from the in-memory time-ordered index, enough to
   bring the count to the cap; and up to 32 strip rewrites of other-model events (same key, same `ExpiresAt`, `emb` and
   `scale` removed). A write refused because the store is closing ends the flusher.
7. **The token table (D6).** `learning_token` is 128 random bits from a reader the handler injects; the table uses D6's
   session-map bounds (256 entries, 60 s on the injected clock). Inline execution inside an align call attributes to that
   call's own token.
8. **Kernel and boost (D9).** `K(c) = 0` for `c < 0.6`, else smoothstep of `(c − 0.6)/0.4`. The boost is
   `min(learning_boost, 0.15) · min(1, n_eff/n0) · clamp((μ − μ0)/max(μ0, 1 − μ0), −1, 1)` with `μ = α/(α+β)` and
   `μ0 = α0/(α0+β0)`. It is added to a ranking score used only for the discovery order (D34); the inline gate evaluates
   the static order and static scores (D28).
9. **The bound (D10).** Wilson lower bound at z = 1.96 on `p̂ = α/(α+β)`, `n = α+β`; veto when `n_eff ≥ 20` and the
   bound is below 0.90.
10. **Labels (D8).** The label table: `ok` +1; `TOOL_ERROR` −1; every other class 0 ("Only tool errors count"),
    including `CONTEXT_OVERFLOW`, which D8's list does not name. The path decides the class before any string: lazy boot
    `BOOT_FAILURE`, the token-budget breaker `BUDGET_BREAKER`, the post-boot revalidation rejection `SCHEMA_MISMATCH`;
    otherwise `ClassifyError`. A cached hit is counted once per response-cache key within the cache's TTL.
11. **Constants set on the fixture (D14, D30, D35, D36).** `α0 = β0` from {1, 2, 4} and `n0` from {5, 10, 20}: the
    highest top-1 with inline precision at or above the static baseline, ties to the smaller `n0`, then the smaller
    `α0`. The per-source cap from {2, 4, 8} effective weight per (query, tool, source): the largest that leaves the flood
    fixture's top-1 equal to the no-flood top-1. Trip: `τ_trip` (ΔMRR) from {0.03, 0.05, 0.10}, `τ_recover = τ_trip/3`,
    minimum events from {50, 100, 200}, dwell from {6 h, 24 h}: the smallest `τ_trip` and minimum that trip on the
    regression fixture and on neither the improvement nor the no-change fixture across 20 seeded reshuffles; dwell
    24 h unless the fixture flaps. Recovery uses D36(d)'s rule as the MADR states it (Q3): window from the last
    transition (at boot, `now − dwell`), recovery when `now − T ≥ dwell` and, over events since `T`, at least the
    minimum events and ΔMRR ≥ −`τ_recover`. The fixture check adds a recovery leg: the regression fixture trips, stays
    tripped through the dwell, recovers when the improvement fixture's events follow, and trips again when the
    regression recurs, across the same 20 seeded reshuffles with no flapping (more than one transition per dwell).
12. **The estimator (D33(b)).** Over events with attribution `token` or `session`, label ≠ 0 and both ranks > 0:
    `ΔMRR = mean(y · (1/learned_rank − 1/static_rank))` and `Δtop1 = mean(y · ([learned_rank = 1] − [static_rank = 1]))`,
    with the count. On the fixture, where the truth is known, an estimate more than 0.02 from it is a bias finding: the
    phase stops and the propensity-weighted variant goes to the owner.
13. **The budget check (D36(a)).** Cooperative: the scorer reads the injected clock between tools; over budget it stops,
    the static result stands and the counter moves.
14. **The source key (D3, D35; Q4).** `internal/db/learning_store.go` reads or creates `learn:key:source` (32 bytes from
    the injected random reader, no TTL) once at boot, through `Store.write`. `source = hex(HMAC-SHA256(key,
    sessionID)[:8])`. The token table (decision 7) stores the session id of the align call beside the token (in memory,
    inside the table's 256-entry and 60 s bounds), so an inline or echoed dispatch is attributed to that call's source.
    Neither the key nor the raw id is logged, put in an event, a counter label or the snapshot. `internal/learning` takes
    the reader as an interface, so the `math/rand` ban of `TestNoWallClockInLearning` still holds.
15. **Invalid settings (D39; Q6).** One function in `internal/config` normalizes the four learning settings after
    unmarshalling and returns the list of fallbacks (setting, value as written, value used); the config load logs one
    warning per fallback and keeps the list for `self_check` (`config_warnings`). *Amended 2026-12-29 (owner, "Max 3,650 days, above is invalid (Recommended)"):* `learning_retention_days` above 3,650 takes the default 90 the same way (`LearningRetentionDaysCap`).
16. **CHANGELOG.** The fleet ruling of 2026-11-14 ("a new changelog starts at the latest tag") applies: Phase 7 creates
    the root `CHANGELOG.md` at `v1.7.1` with an `Unreleased` section that lists 0056's removal (unreleased since
    `v1.7.1`) and this record's changes. *Note 2026-12-30 (Phase 3, pass 7):* pass 7 created the root
    `CHANGELOG.md` early, with an `Unreleased` entry only; Phase 7 adds the `v1.7.1` baseline and 0056's removal
    entry.
17. **The replay harness (D14; dated amendment, Phase 2, 2026-12-28).** The fixture is written by a generator in
    `internal/learning/replay_test.go` (seed 57, 64 dimensions, 21 tools on six servers, 63 phrasings, four rounds:
    252 main triples) and checked in as `testdata/replay_v1.json`; `TestReplayFixtureIsGenerated` keeps the two
    byte-equal. The fake embedder is the normalized sum of one SplitMix64 unit vector per token; the harness's static
    order is cosine against each tool's description, ties by URN (D29). Its static gate mirrors
    `alignTryInlineExecution` (lead greater than the gap, top score at or above the threshold) with the production
    threshold 0.3 and a gap of **0.2**, not the production 0.4: cosine sits on another scale than fusion confidence,
    and at 0.4 only 2 of 252 triples inline (2/2 correct), which leaves inline precision nothing to measure; at 0.2,
    50 inline. Top-1 accuracy is hits over the `ok` triples; inline precision is inlines that picked the dispatched
    tool with an `ok` outcome over all inlines. Each scenario uses query variants whose static top three are stable,
    sources `sNN` (one per session), and tools no other scenario uses, so scenarios replay independently.
18. **The feedback set (D14(b), D30(b); dated amendment, Phase 3, pass 2, 2026-12-29).** On the main triples the static
    order gets top-1 141/231 and the embedded-string expansion 88/231, so "no loss against the embedded string" held with the
    Rocchio weight zeroed. The fixture's `prf` set (`replay_prf_test.go`) is a corpus of twelve clusters, ranked apart from
    the main corpus: a decoy with the query's three words and four others, the intended tool with the three words and three of
    its own, and a helper with one query word and the intended tool's three. There the static order gets 7/12 and the embedded
    string 11/12; the test fails when the string does not gain, so the set cannot go vacuous unnoticed. Decision 4's rule is
    applied over both sets: beta 0.25 loses on `prf` (8/12); 0.50 and 0.75 lose nothing and tie at 146 top-1 hits (main 134,
    `prf` 12), and a tie goes to the smaller: **beta = 0.50**. The test drives the production `vector.ExpandQueryVector`
    and `vector.PRFBeta`. Its limit: the harness reranks a whole corpus by the vector leg alone; in `align_tools`, feedback only
    adds tools the first search did not return.

## Stop rule

Quoted for every brief: "An unexpected state, a cite that no longer holds at the phase's re-ground delta, an unruled
question the phase depends on, or the same step failing twice ends the phase: the agent records the state with its
evidence and stops." A third build pass of one phase is a record failure, reported to the owner. No workaround: no
loosened assertion, skipped test, discarded error or narrowed scope.

## Phase 0: re-ground

1. Done while drafting: the table under Grounding Reference (43 cites; Q1 and Q2 raised, both ruled 2026-12-27).
2. At the start of each later phase: `git rev-parse --short HEAD`, then `git diff --stat 5fa32a3 HEAD` over the files
   the Grounding Reference and the phase's Files name. Every cite in a changed file is read again and entered in the
   execution record as held, moved or changed; a changed fact that contradicts a decided row stops the phase.

Files: this PLAN's execution record only. Exit: the delta table is recorded and contradicts no decided row.

## Phase 1: deterministic order and error classes (D29, D38; part of D8)

Size: small to medium (about 8 production files, 6 new tests, one 0056 test changed per Q2, a dated note in 0056's records). No learning code.

1. Red: `TestAnalyzeIntentDeterministic` and `TestSortTieBreakByURN` (`internal/db`, `internal/handler`,
   `internal/vector`); run the map-order plant first and record that 100 calls disagree.
2. `AnalyzeIntent` returns PLAN-stage decision 1's order (`internal/db/badger.go`).
3. Every sort in the facts list breaks score ties by URN (`sortRankedPairs` and `rebuildRankedPairs` by URN key,
   `searchScored` by node key). The final sort (`alignSortByConfidence`) breaks ties by URN too (Q2, "D29 governs"): in
   the same commit, the tie leg of 0056's `TestAlignResultsSortedByConfidence` (`internal/handler/removal0056_test.go`)
   changes to expect URN order (red first against the unchanged sort), its plant becomes "the URN tie-break removed",
   and a dated note is added to 0056's MADR (D38) and PLAN saying the tie expectation moved to URN order by 0057 D29
   (owner, 2026-12-27). This is the only edit to 0056's records, made at this step and not before.
4. Red: `TestClassifyWordBoundary`, `TestClassifyTypedErrorsFirst`, `TestClassifyErrorTable`,
   `TestRecordToolErrorLabels`. Then `ClassifyError(err error) string` (`internal/intelligence/self_correct.go`): typed
   first (`context.DeadlineExceeded`, `io.EOF`, `syscall.ECONNREFUSED`, `*url.Error`, `*jsonrpc.Error` codes), then the
   word-bounded match. `proxyRecordDispatchFailure` passes the error (`internal/handler/proxy_dispatch_helpers.go:102`);
   the existing `TestClassifyError` table moves into `TestClassifyErrorTable`.
5. List in the execution record every message class whose `RecordToolError` label changes (D38: "the PLAN lists the
   changed labels"), with the before and after label, from the table's rows.

Files: `internal/db/badger.go`, `internal/db/search_fusion_helpers.go`, `internal/db/search_gates.go`,
`internal/db/fallback_helpers.go`, `internal/vector/store.go`, `internal/handler/proxy_handlers.go`,
`internal/handler/align_tools_resolve_helpers.go`, `internal/handler/proxy_dispatch_helpers.go`,
`internal/intelligence/self_correct.go`, their tests, `internal/handler/removal0056_test.go` (Q2), 0056's MADR and
PLAN (a dated note, Q2), `scripts/plants/0057-p1.json`.

Exit: no blocker; D29 and D38 rows tested; every plant caught; gates below green.

## Phase 2: package, settings, gate and replay harness (D1, D2, D14, D36(c))

Size: medium (about 10 files, 6 new tests plus D39's two).

1. `internal/learning` with `doc.go`, a `Clock` and a `Ticker` interface (D36(c)), and `main_test.go` whose `TestMain`
   runs `configtest.Isolate` and `Finish`. Red: `TestLearningImportsAllowlist`, `TestNoWallClockInLearning` (a source
   scan of non-test files for `time.Now`, `time.Since`, `time.After`, `time.Tick`, `time.NewTimer`, `time.NewTicker`,
   `math/rand` and `math/rand/v2`).
2. Settings under `intelligence:`: `learning_mode` (`shadow` | `on` | `off`, default `shadow`), `learning_max_events`
   (20,000), `learning_retention_days` (90), `learning_boost` (0.10, hard cap 0.15), through `config.go`, `patch.go`,
   `patch_yaml.go` (byte-for-byte saves, 0058) and `restart_notice.go` (a learning difference warns "restart required").
   Invalid values per D39 (Q6, decision 15): unknown mode to `off`; non-positive `learning_max_events` or
   `learning_retention_days` to 20,000 and 90; `learning_boost` clamped to 0 to 0.15, a non-number to 0.10; one
   warning each, and the fallback list kept for `self_check`. Red: `TestLearningInvalidSettingsFailSafe`,
   `TestInvalidLearningSettingsLoadsAndWarnsOnce`.
3. The gate (D2): active iff `vector_enabled`, an embedding provider and `learning_mode != off`. Red:
   `TestLearningInactiveWithoutEmbedder`, `TestLearningOffHardStops`.
4. The replay harness (D14): `internal/learning/replay_test.go`, `testdata/replay_v1.json` (at least 200 synthetic
   query, tool and outcome triples over a synthetic tool corpus, plus the improvement, regression, no-change and flood
   fixtures D33, D35 and D36 need), a fake embedder (deterministic vectors from a fixed seed), an injected clock. In this
   phase it measures and records the static baseline (top-1, inline precision). Red: `TestReplayHarness` (static
   baseline only, outcomes applied once Phase 5 lands), `TestReplayDeterministic` (two runs byte-identical).

Files: `internal/learning/{doc.go,clock.go,gate.go,main_test.go,imports_test.go,wallclock_test.go,gate_test.go,replay_test.go}`,
`internal/learning/testdata/`, `internal/config/{config.go,patch.go,patch_yaml.go,restart_notice.go}` and tests,
`scripts/plants/0057-p2.json`.

Exit: no blocker; D1, D2 (two tests), D14 (harness), D36(c), D39 (two tests) tested; plants caught (including `main_test.go` removed
failing `TestEveryReachingPackageIsolates`).

## Phase 3: one query vector per align call (D5 memo, D7, D30, D37)

**Status: complete 2026-12-30** (pass 12; execution record below).

Size: medium to large (about 9 production files, 14 new tests). Behaviour change outside learning: vector PRF and the
normalized align cache key apply whatever the learning mode.

1. Red: `TestNoDuplicateEmbedWhenFusionEmbeds`, `TestMemoInvalidatedOnModelChange`, `TestSingleFlightEmbed`,
   `TestRetryReusesVector`, `TestAlignCacheKeyNormalized` (counting fake embedder).
2. The memo, single-flight and last-outcome table in `internal/vector` (PLAN-stage decisions 2 and 3); `searchScored`
   embeds through it; `alignBuildCacheKey` uses the normalized query.
3. Red: `TestPRFVectorSpaceNoSecondEmbed`, `TestReplayPRFNoAccuracyLoss`. Then `SearchWithVector` in `internal/vector`, a
   vector-carrying search in `internal/db`, and `alignApplyPRFExpansion` on it (decision 4); β set on the fixture and
   recorded.
4. `user_prompt` (D7, D37): the argument (≤ 1,024 bytes, truncated at a rune boundary) and
   `_meta["magictools/user_prompt"]`, argument first; declared in the `align_tools` schema (`inventory.go`); embedded once
   per align call through the memo under its own key; never logged, never passed to `SearchTools`, never in a trace or
   the collision ring. Red first: `TestUserPromptOverridesQuery`, `TestUserPromptNeverLogged` (a capturing `slog`
   handler at TRACE), `TestUserPromptOverCapTruncated`, `TestNoPromptMetaNoBehaviorChange`, `TestUserPromptNeverInTrace`,
   `TestUserPromptEmbeddedOncePerAlignCall`, `TestUserPromptVectorFromMemo` (also asserts no memo key or value holds the
   text).

Files: `internal/vector/{store.go,memo.go}` and tests, `internal/db/{search_tools_fusion.go,search_fusion_helpers.go}`
and tests, `internal/handler/{proxy_handlers.go,align_tools_resolve_helpers.go,align_tools_helpers.go,inventory.go}` and
tests, `internal/learning/replay_test.go`, `scripts/plants/0057-p3.json`.

Exit: no blocker; D5 (memo half), D7, D30, D37 (three tests) tested; plants caught; the single-flight test passes
`GOMAXPROCS=2 go test -race -count=50`.

## Phase 4: event capture and storage (D3, D4, D5 rest, D6, D8, D11, D13, D32; D33 static half; D36(b) first legs)

Size: large (about 12 production files, 33 tests). Q4 is ruled: the schema carries `source` from the first write.

1. Schema v1 (D3, D33, Q4) in `internal/learning/event.go`: `{v, ts, tool_urn, server, outcome, error_class,
   latency_ms, emb []int8, scale, emb_model, intent_source, attribution, cached, query_hash, static_rank, learned_rank,
   source}` (`source` per Q4, decision 14; absent for `urn_only`); JSON, no text. Red: `TestEventRoundTrip`,
   `TestEventSchemaVersionRefused`, `TestNoTextFields`, `TestSourceIsKeyedHash`, `TestNoRawSessionIDStored`,
   `TestSourceAbsentForURNOnly`, `TestSourceKeyPersistsAcrossRestart`, `TestSourceKeyNotAnAggregate`.
2. Storage through `internal/db/learning_store.go` (new): put, delete, strip-rewrite and prefix scan, every write through
   `Store.write`; keys `learn:evt:<big-endian ts><seq>`; `ExpiresAt` from the injected clock. Learning holds the store
   behind an interface so a spy can see every call. Red: `TestEventKeyTimeOrdered`, `TestRetentionByTTL` (the injected
   clock years in the past: gone; years ahead: present; no wait), `TestRingCapPrunesOldest`,
   `TestModelChangeNoDelete`, `TestFlusherStripsStaleVector`, `TestVectorsRetiredCounterMoves`,
   `TestModelFlipBackDoesNotRestore`, `TestOtherModelEventKeptAndCountedInStats` (rate leg).
3. The write path (D11): channel of 256, one flusher (decision 6), drop and count when full, recover and count panics
   (D36(b), record and flusher). Red: `TestDropCounterIncrementsUnderFlood`, `TestDispatchNeverBlocks`,
   `TestLearningPanicRecovered` (record and flusher legs).
4. Capture (D5, D6, D8): one deferred recorder in `executeProxyPipeline` with named results classifies every return
   (decision 10); `_meta["magictools/learning_token"]` on the align result and read from `call_proxy`'s `_meta`; the
   session map; URN-only fallback; the vector from the memo or none, with D5's reason. Red:
   `TestOutcomeClassificationTable`, `TestCacheHitRecordsOkCached`, `TestBothPathsInstrumented`, `TestOutcomeLabelTable`,
   `TestCacheHitCountedOnce`, `TestAttributionPrecedence`, `TestSessionFallbackExpiry`, `TestTokenEchoRoundTrip`,
   `TestLearningNeverCallsEmbed`, `TestEventRecordedWithoutVectorOnMemoMiss`, `TestEventsWithoutVectorCountedByReason`.
5. Boot (D13): rehydrate from `learn:evt:` once the store and the vector engine are up, on the app's errgroup context;
   per-tool rates from every event, vectors only for the current model. Red: `TestBootRehydratesFromEvents`,
   `TestNoAggregateKeysWritten`.
6. Counters introduced here, registered in `internal/telemetry/learning_metrics.go` (new): `learning_events_total{outcome,cached}`,
   `learning_events_dropped_total`, `learning_events_stored`, `learning_oldest_event_age`,
   `learning_events_without_vector_total{reason}`, `learning_vectors_retired_total`, `learning_panics_recovered_total`.
   `TestMetricsRegistered` covers them.

Files: `internal/learning/{event.go,store.go,recorder.go,flusher.go,attribution.go,labels.go,rehydrate.go}` and tests,
`internal/db/learning_store.go` and test, `internal/handler/{proxy_handlers.go,align_tools_helpers.go,handlers.go}` and
tests, `internal/telemetry/learning_metrics.go` and test, `cmd/mcp-server-magictools/main.go` (wiring),
`scripts/plants/0057-p4.json`.

Exit: no blocker; D3 (static half), D4, D5, D6, D8, D11, D13, D32 (except the posterior and estimator legs) tested;
plants caught; every new goroutine or timer test (flusher, flood, never-blocks, panic legs, strip, cap) passes
`GOMAXPROCS=2 go test -race -count=50`.

## Phase 5: scoring, boost and veto (D9, D10, D28 learning half, D31, D33 learned rank, D34, D35, D36(a), D36(b) rest)

Size: large (about 8 production files, 24 tests and one benchmark). Q4 and Q5 are ruled (steps 5.6 and 5.2).

1. The posterior (D9) over the per-tool matrix (decision 5), kernel and decay on the injected clock (decision 8). Red:
   `TestKernelZeroBelowThreshold`, `TestDecayHalvesWeightAt14Days`, `TestBoostMonotonicInSuccessRate`,
   `TestBoostCapped`, `TestBoostIgnoresLowSim`, `TestBoostPrefersRateOverVolume`,
   `TestOtherModelEventKeptAndCountedInStats` (posterior leg).
2. D31's measurement: `BenchmarkScoringAtCap` at 20,000 events on the fixture, run on one host; figures, the layout
   choice and the D36 budget (decision 5) entered in this PLAN by dated amendment. `TestScoringLatencyAtCap` is the
   deterministic work bound (Q5): a test hook counts dot products and rows read, and one align call at the 20,000-event
   cap reads exactly the candidate tools' rows and no other tool's; no clock is read. The benchmark is run once, on one
   host named by role, and its figure is compared with the D36 budget by this step; both are recorded.
3. The gate (D10, D28): the static order's top tool, vetoed when decision 9 says so; nothing else changes. Red:
   `TestInlineVetoBelowLB`, `TestLearningNeverCreatesInline`, `TestGateAndBoostAgree`, `TestLearningNeverLoosensGap`,
   `TestBoostNeverWidensInlineGap`.
4. The boost after the align cache read (D34): cached entries stay static; the ranking score orders the discovery
   response only. Red: `TestAlignCacheHoldsStaticOnly`, `TestBoostAppliedAfterCacheRead`,
   `TestShadowLeavesOrderUnchanged`, `TestLearningShadowComputesButDoesNotApply`.
5. Ranks (D33(a)): the align call stores the static and learned orders with its token; the event takes the dispatched
   tool's ranks. Red: `TestEventCarriesBothRanks`, `TestEventRoundTrip` (rank leg).
6. Eligibility (D35, Q4): URN-only events excluded; per-source cap and `query_hash` dedupe per (tool, source), where
   source is the event's `source` field; exclusions counted. Red: `TestURNOnlyNeverFeedsRouting`,
   `TestPerSourceCapBoundsContribution`, `TestQueryHashDedupe`, `TestPerSourceCapKeysOnSourceField`,
   `TestDedupeKeysOnSourceField`.
7. Rails (D36(a), (b)): the budget (decision 13); recovery around score, boost and gate read. Red:
   `TestLearningBudgetFailsOpen` (a fake clock advancing per tool), `TestLearningPanicRecovered` (remaining legs).
8. The constants of decision 11 (`α0`, `β0`, `n0`, the per-source cap) set on the fixture and recorded; `TestReplayHarness`
   now applies outcomes and asserts top-1 and inline precision at or above the static baseline. The Confirmation's
   five-point top-1 gain is measured and recorded; short of it, `learning_boost` stays 0.10 and the record says why.
9. Counters: `learning_boosts_applied`, `learning_inline_vetoed`, `learning_budget_exceeded_total`,
   `learning_events_excluded_total{reason}`; `TestMetricsRegistered` extended.

Files: `internal/learning/{posterior.go,matrix.go,kernel.go,gate.go,boost.go,eligibility.go,budget.go}` and tests,
`internal/learning/replay_test.go`, `internal/handler/{align_tools_fetch.go,align_tools_helpers.go,align_tools_resolve_helpers.go,proxy_handlers.go}`
and tests, `internal/telemetry/learning_metrics.go`, `scripts/plants/0057-p5.json`.

Exit: no blocker; D2 (third test), D9, D10, D28, D31, D33 (rank half), D34, D35, D36(a) and (b) tested; constants
recorded; plants caught; the budget and panic tests pass `GOMAXPROCS=2 go test -race -count=50`.

## Phase 6: estimator, trip and surfaces (D33(b), D36(d), D15 soak report, D12 surfaces)

Size: medium (about 7 files, 15 tests). Q1 and Q3 are ruled (steps 6.6, 6.3, 6.4).

1. The estimator (decision 12) over stored events and the fixture. Red: `TestEstimatorOnReplayFixture`,
   `TestOtherModelEventKeptAndCountedInStats` (estimator leg).
2. The soak report (D15): the estimate over shadow events, shown in `self_check`. Red: `TestSoakReportFromShadowEvents`.
3. The trip (D36(d), rules 1 to 4) in the flusher on the injected clock; the configured mode is never rewritten; trip
   state in memory only. Red: `TestAutoTripToShadow`, `TestTripNotPersistedAcrossRestart`,
   `TestConfiguredModeNeverRewritten`.
4. Hysteresis and automatic recovery (D15 as amended, Q3: no marker key, no config edit; D36(d) rules 5 to 7). Red:
   `TestAutoTripHysteresis`, `TestTripStaysThroughCooldown`, `TestRecoversAfterCooldownAndConditions`,
   `TestRecoveryNeedsBothConditions`, `TestReTripOnRecurrence`, `TestRecoveryDoesNotReuseTrippingEvidence`. The trip
   constants of decision 11 (recovery leg included) set and recorded.
5. Counters: `learning_auto_trips_total`, `learning_auto_recoveries_total`, gauge `learning_mode_effective`;
   `TestMetricsRegistered` final.
6. Surfaces (D12): the `learning` section of `self_check`, with D39's `config_warnings` (`TestSelfCheckLearningSection`,
   after `TestSelfCheckVectorTelemetryFields`; `TestSelfCheckListsLearningConfigWarnings`), and the `learning` key of
   the telemetry snapshot (Q1; `internal/client/snapshot_helpers.go`, beside `search` and `intent_routing`), red first:
   `TestSnapshotLearningKey`. No tool is added.
7. 0046 K11: if CS4 has landed, add each `learning_*` field to CS4's measurement inventory and run
   `TestMagicToolsMeasurementInventory` green; if not, record that CS4 maps them when it lands.

Files: `internal/learning/{estimator.go,trip.go}` and tests, `internal/handler/diagnostic_handlers.go` and test,
`internal/client/snapshot_helpers.go` and test (Q1), `internal/telemetry/learning_metrics.go`, CS4's inventory
files (step 6.7, if landed), `scripts/plants/0057-p6.json`.

Exit: no blocker; D12, D15 (report and recovery), D33, D36(d), D39 (third test) tested; plants caught; the trip tests pass
`GOMAXPROCS=2 go test -race -count=50`.

## Phase 7: docs, CHANGELOG, confirmation and close-out

Size: small (docs and records).

1. Docs, in the same phase as the facts they describe (fleet ruling 2026-11-14): `docs/guides/configuration.md` (the four
   settings, restart-only, D39's fallback rules), `docs/guides/mcp-tools.md` (`user_prompt`, the `_meta` token and its echo,
   boost and veto, the deterministic order, the outcome labels), `docs/guides/dashboard-and-observability.md` (counters,
   the `self_check` section, the snapshot `learning` key), `docs/guides/operations-and-security.md` (what the stored vectors reveal,
   D3, and the keyed `source` digest and its key; the prompt's egress to the embedding provider, D7; the soak, opt-in and
   automatic trip and recovery, D15; rollback), `docs/architecture.md`
   (`internal/learning`). Any other user doc the change makes false is fixed by dated deviation.
2. `CHANGELOG.md` (decision 14). *Amended 2026-12-30 (Phase 3 review):* it lists every change Phase 3 makes visible in every learning mode, not only PRF and the cache key: the query-vector memo and single-flight; the normalized query text being what is embedded; vector-space PRF; the normalized align cache key; the `user_prompt` property in the `align_tools` schema; the redaction of `user_prompt` in wire and failure logs; and the embedding provider's error body no longer being logged or returned.
3. Confirmation: `git grep` shows no path that persists query or prompt text (the `learn:` writers, the traces, `slog`
   calls in `internal/learning` and the `user_prompt` path), output recorded; 0056 step 2.6a's grep prints nothing.
4. The MADR's status becomes `implemented` in the closing commit; this PLAN's becomes `implemented` only when the
   Completion Criteria hold; `docs/README.md` rows updated.

Files: the docs above, `CHANGELOG.md`, this PLAN, the MADR, `docs/README.md`.

Exit: `make check-records` and `make markdownlint` exit 0; every Completion Criterion holds.

## Gates

Per phase, on one host (owner rulings 2026-12-20, coordinator `fleet/rulings.md`, "Full host runs before pushes"):

- Pre-add: `gofmt -l` on the changed files prints nothing; `make lint` (golangci-lint v2.15.0) exits 0; `make vet`.
- The changed packages' tests with `-tags magictoolstestseam`, and `-race` on them; heavy runs through
  `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need any --no-wsl` (race: `--need linux --no-wsl --race`),
  or `run-heavy` for a darwin-only step, one heavy run per host; the host's role (not its name) in the record.
- Every new goroutine or timer test: `GOMAXPROCS=2 go test -race -count=50` before the phase commit. No wall-clock
  deadline decides a test; a `go test -timeout` is a hang guard only.
- New test packages that reach config: a `TestMain` through `configtest.Isolate` and `Finish`
  (`TestEveryReachingPackageIsolates` green).
- The phase's plants file through `go-shared/scripts/plant.py`, every plant `CAUGHT`, on one host as the coordinator's
  plant-run rule then in force directs.
- `make check-records`, `make markdownlint`.
- Long output to a scratch file, exit status captured before any filter.

Before a push (once, over everything outgoing): the three-host run (this macOS machine, the Linux machine, the native
Windows laptop): `go test ./...`, `make race` on Linux, the repeat-race tests on Linux (a lower count only if the Linux
host cannot finish 50 inside its cap), `go mod tidy` leaves `go.mod` and `go.sum` unchanged, the local smoke gate as
`CLAUDE.md` then requires, and the disclosure guard. No built binary of this module runs outside the smoke gate.

## Interactions

- **0046 (CSSA).** CS3, in the tree now, writes `fleet/` and scripts only: no shared file. CS4 starts after 0053's S4
  and shares `internal/telemetry/*`, `internal/handler/diagnostic_handlers.go`, `internal/handler/proxy_*.go` and
  `internal/client/snapshot_helpers.go` with Phases 4 to 6. K11 (revisited 2026-12-26, "revisit K11 so 0057 doesn't wait
  for CS4"): whichever lands later maps the `learning_*` fields into CS4's inventory (step 6.7 here, CS4's step 2
  there). 0046's shared-file table does not name 0057; its next record pass should (the coordinator carries the note;
  this PLAN edits no 0046 file).
- **0053 (S4, the go-mcp-lib runtime move; `proposed`).** The MADR's earlier "no interaction" claim was wrong and is
  corrected (owner, on 0053, 2026-12-27: "Later one rebases; fix the claim (Recommended)"). 0057 and S4 both edit
  `internal/handler/proxy_handlers.go` and `internal/handler/align_tools_helpers.go` (Phases 1, 3, 4 and 5 here; S4
  rewrites both). Whichever lands later rebases onto the other and re-runs its own tests; it does not merge by hand
  around the other's phase. Phases 3 to 5 also add go-sdk uses in `internal/handler` (`req.Params.Meta`,
  `CallToolResult.Meta`) and Phase 1 one in `internal/intelligence` (`jsonrpc.Error`): if S4 lands first, this build uses
  go-mcp-lib's types; if this lands first, S4's S0 recount includes these sites. `internal/learning` imports no MCP SDK
  (D1's test), so the port never reaches it. The coordinator carries the matching correction into 0053's records.
- **0044 (HFSC).** The tier-2 returns of `executeProxyPipeline` are classified like any result (decision 10).
- **0056.** Q2 ruled: Phase 1 step 1.3 changes `TestAlignResultsSortedByConfidence` and adds a dated note to 0056's MADR
  (D38) and PLAN; D28's 0056-built test and exit grep stay green.
- **0058.** The new settings go through the byte-for-byte save path.

## Rollout

Default `shadow`: events, ranks and the estimate accumulate; routing is unchanged. The owner reviews at least seven days
of shadow telemetry and the soak report (D15, D33) per host, then sets `intelligence.learning_mode: on` and restarts
(the block is restart-only). The automatic trip (D36(d)) returns a regressing host to `shadow`, and it returns to `on` by itself when D36(d)'s
recovery rule holds (Q3, "Automatic recovery"); the owner reads `learning_mode_effective`, `learning_auto_trips_total` and
`learning_auto_recoveries_total` (self_check and the snapshot `learning` key). Nothing is tagged
by this PLAN; the push and any tag are the owner's.

Commits: one per phase after its gates (the owner commits or grants it). Phase 1 and Phase 3 change behaviour outside
learning (align order, error labels, vector PRF, the normalized cache key) and are reverted independently if needed.

## Rollback

- Operational: `intelligence.learning_mode: off` and a restart stops recording, scoring and the trip; stored events
  expire by TTL within `learning_retention_days`.
- Code: revert Phases 4 to 6 (`internal/learning`, the `_meta` emission and read, the wiring, the counters): the
  dispatch path returns to 0056's behaviour (D15). `learn:evt:` keys left behind have no reader and expire by TTL.
- Phase 3's or Phase 1's behaviour changes revert by their own commits; Phase 1's revert restores the substring
  classifier and map order, and with Q2's ruling, 0056's tie expectation (its dated note stays, with a second note that
  the revert restored input order).

## Completion Criteria

- Every decided row is tested as the map says, each test seen red first, every plant caught, per phase.
- Q1 to Q6 ruled (2026-12-27) and their rows amended by dated note; the fixture constants, the layout and the budget recorded here.
- `TestReplayHarness` green; the top-1 change against the static baseline recorded (five points or the reason).
- The Confirmation greps recorded; docs and `CHANGELOG.md` true; `docs/README.md` rows updated.
- The pre-push three-host run green before any push.
- The MADR is `implemented`; this PLAN's status moves to `implemented` only when all of the above hold.

## Execution record

Passes are numbered as they run: `Phase <n>, pass <m> (<date>)`, each with the commands, exit codes and output that
verify it, the plants' `CAUGHT` lines, and a dated deviation entry for every departure from this PLAN, recorded before
the work continues.

### Phase 0, pass 1 (2026-12-27): re-ground while drafting

Read at `5fa32a3` with `git show`; the table under Grounding Reference is the output. 43 cites: 30 held, 5 moved,
3 gone as the MADR records, 2 gone that it does not (25, 26), 3 absent and new as expected. Raised: Q1 (cite 25) and
Q2 (cite 37); Q3 to Q6 come from reading the decided rows against each other and the tree. No MADR row edited.

### Phase 0, pass 2 (2026-12-27): owner rulings recorded (records only)

The owner ruled Q1 to Q6 (labels verbatim in "Owner rulings" above and in the MADR's table). The MADR was amended by dated
note: D3 and D35 (`source`, Q4), D12 (snapshot `learning` key, `learning_auto_recoveries_total`, Q1 and Q3), D15 (old
text struck, Q3), D29 (Q2), D31 (Q5), D36 (the recovery rule, Q3), D39 added (Q6), and the "no interaction" claim about
0053 corrected. Q3 is the one ruling that is not the recommended option. This PLAN gained: the rulings section in place
of the questions, rows and plants for every new test, PLAN-stage decisions 14 and 15, steps 1.3, 2.2, 4.1, 5.2, 5.6, 6.3
to 6.6 and 7.1 amended, and the Interactions entry for 0053 corrected. No code, no 0056 file and no `docs/README.md`
edit. This PLAN remains `proposed`, awaiting the owner's approval.

### Phase 0, pass 3 (2026-12-27): approval recorded and re-ground delta

Owner's word, verbatim, 2026-12-27: "approved for 0057 P0 and P1". It approves this PLAN and authorizes Phases 0 and 1
only; Phases 2 to 7 need their own word. Status moves `proposed` to `in-progress`; P2 and P4 marked in Prerequisites.

Delta (step 0.2), read from a scratch clone at `5fa32a3` (`git clone --no-local`), so the shared tree's uncommitted work
is not read:

- `git rev-parse --short HEAD` prints `5fa32a3`, the drafting commit; `git diff --stat 5fa32a3 HEAD` is empty by
  construction. All 43 cites are unchanged from pass 1 (30 held, 5 moved, 3 gone as recorded, 2 gone unrecorded, 3 absent
  and new). Spot re-read of the symbols Phases 1 to 3 edit: `AnalyzeIntent` `badger.go:2410`, `GetTriggers` `:2384`,
  `executeProxyPipeline` `proxy_handlers.go:314` with callers `:272` and `align_tools_helpers.go:72`, `ClassifyError(errStr
  string)` `self_correct.go:132`, `searchScored` `store.go:762`, `SearchWithScores` `:814`, `SearchWithScores` call
  `search_fusion_helpers.go:28`, `vector_enabled` `config.go:283`; no `learn:` key and no `learning_mode` anywhere in
  `internal/`. Two line shifts inside held symbols: `RecordToolError` starts at `badger.go:1039` (was `:1037-1039`),
  `Store.write` at `:416` (was `:403-432`).
- Dependency premises, read in the module source: go-sdk v1.6.1 `CallToolParamsRaw` embeds `Meta` (`mcp/protocol.go:54-57`,
  so `req.Params.Meta`) and `CallToolResult` embeds `Meta` (`:71-74`); `jsonrpc.Error = jsonrpc2.WireError`
  (`jsonrpc/jsonrpc.go:21`) with `CodeInvalidParams = -32602` (`:53`); `golang.org/x/sync v0.25.0` (`go.mod:29`) ships
  `singleflight`; Badger v4.9.1 (`go.mod:11`) `Entry.ExpiresAt uint64` (`structs.go:132`).
- Verdict: no decided row contradicted, no premise failed. Phase 1 may start. The MADR gained a dated citation note
  (More Information); no row edited.

### Phase 1, pass 1 (2026-12-27)

Owner's word, verbatim, 2026-12-27: "approved for 0057 P0 and P1". Built in a scratch clone (`git clone --no-local`) on
branch `m0057-p1` from `a70cfe1` (Phase 0), so the shared tree's uncommitted work is not read or written.

**Re-ground delta (step 0.2).** `git diff --stat 5fa32a3 HEAD` at `a70cfe1` lists `docs/README.md` and this record's two
files only: no source file named by the Grounding Reference or by Phase 1's Files changed, so every cite stands as Phase
0, pass 3 recorded it. No decided row contradicted.

**Step 1.1 (red first).** `TestAnalyzeIntentDeterministic` (`internal/db/order0057_test.go`; triggers `deploy` and
`ship` on one server, `build` and `release` on two others, one unrelated) run against the unchanged map-order code: "100
calls gave 6 different answers", the six permutations of the three servers. That run is the map-order plant run first, as
the row asks. `TestSortTieBreakByURN` in each of the three packages (20 records, four tied scores, a fixed-seed shuffle
that the fixture checks leaves a tie group out of URN order; each oracle built without a sort) failed on every sort of
the facts list: `internal/db` subtests `sortRankedPairs`, `rebuildRankedPairs`, `recordSearchCollisionGap`,
`rerankFusionResults without usage`, `rerankFusionResults with usage`, `sortToolRecordsByConfidence` (the fallback's sort);
`internal/vector` (`searchScored` through `SearchWithScores`, 20 nodes in four groups of identical vectors, k = 20);
`internal/handler` subtests `sortResultsByConfidence` (PRF's merge) and `alignSortByConfidence` (the final sort).

**Step 1.2.** `AnalyzeIntent` (`internal/db/badger.go`) counts the distinct trigger keywords matched per server and
returns the servers by that count, descending, then by name, ascending (PLAN-stage decision 1). Green.

**Step 1.3.** One comparison, score descending then URN ascending: `rankedBefore` in `internal/db/search_fusion_helpers.go`
for the five insertion sorts (`sortRankedPairs`, `rebuildRankedPairs`, `recordSearchCollisionGap`, both of
`rerankFusionResults`'), and `sortToolRecordsByConfidence`; `confidenceThenURN` in `internal/handler/proxy_handlers.go`
for `sortResultsByConfidence` and `alignSortByConfidence` (still `sort.SliceStable`); `searchScored` breaks equal cosine by
node key (`internal/vector/store.go`). Q2: the 20-record leg of `TestAlignResultsSortedByConfidence`
(`internal/handler/removal0056_test.go`) now carries URNs shuffled against input order (a fixed permutation) and expects
confidence descending, ties by URN; red first against the unchanged `sort.SliceStable`: "tie order on 20 records =
[tie:00 tie:15 tie:14 ...], want [tie:00 tie:14 tie:15 ...]"; the five-record leg, whose one tie is already in URN order,
passes before and after. Dated notes added to 0056's MADR (D38 row) and PLAN (step 3.3) in this commit, the only edit to
0056's records. All green.

**Step 1.4.** `ClassifyError(err error) string` (`internal/intelligence/self_correct.go`): `nil` has no class (`""`); typed
first: `errors.Is` `context.DeadlineExceeded` → `TIMEOUT`; `io.EOF` or `syscall.ECONNREFUSED` → `SERVER_UNAVAILABLE`;
`*jsonrpc.Error` with code `CodeInvalidParams` (-32602) → `SCHEMA_MISMATCH`; `*url.Error` → `TIMEOUT` when it reports
`Timeout()`, else `SERVER_UNAVAILABLE`; then the old phrase list, each phrase whole-word (`\b...\b`) on the lower-cased
message, in the old order, else `TOOL_ERROR`. Other JSON-RPC codes fall through to the message match (the PLAN names
"`*jsonrpc.Error` codes" and re-grounded only -32602, cite 39; mapping more codes is a follow-up, not a row). The signature
change went in first with the old body, so the four tests failed on assertions, not on compile: `TestClassifyWordBoundary`
5 rows ("thereof", "geoffrey", `set_timeout_policy`, `timeoutMs`, `timeouts_total`), `TestClassifyTypedErrorsFirst` all 6
rows, `TestClassifyErrorTable` 7 rows then a nil-error panic, `TestRecordToolErrorLabels` 7 rows. `proxyRecordDispatchFailure`
(`internal/handler/proxy_dispatch_helpers.go`) submits `dispatchFailurePersist`, which passes the error itself;
`TestRecordToolErrorLabels` runs that task on a real store, flushes, and reads each row's `LastErrorClass` back. The old
`TestClassifyError` table is the first five rows of `TestClassifyErrorTable`. All green.

**Step 1.5: `RecordToolError` labels that change** (from the table rows; the "before" is the red run's output):

| Message or error | Before | After |
| :--- | :--- | :--- |
| a word containing `eof` ("... part thereof", "... geoffrey") | `SERVER_UNAVAILABLE` | `TOOL_ERROR` |
| a name containing `timeout` (`set_timeout_policy`, `timeoutMs`, `timeouts_total`) | `TIMEOUT` | `TOOL_ERROR` |
| `*url.Error` naming no class phrase ("Post ...: dial failed") | `TOOL_ERROR` | `SERVER_UNAVAILABLE` |
| `*url.Error` whose cause reports a timeout | `TOOL_ERROR` | `TIMEOUT` |
| `*jsonrpc.Error` -32602 ("invalid params") | `TOOL_ERROR` | `SCHEMA_MISMATCH` |
| a typed error whose message names another class (the six `TestClassifyTypedErrorsFirst` rows) | the message's class | the type's class |
| *added pass 2:* a class phrase touched by a word character ("request exceeds limits", "input does not match schemas", "write: broken pipes", "payload too large_error") | the phrase's class | `TOOL_ERROR` |

~~Unchanged: the whole-word phrases (`context deadline exceeded`, `i/o timeout`, `unexpected EOF`, `broken pipe`, `epipe`,
`connection refused`, `missing properties`, `does not match schema`, `too large`, `exceeds limit`), wrapped
`context.DeadlineExceeded`, `io.EOF`, wrapped `syscall.ECONNREFUSED`, other JSON-RPC codes, unclassified messages.~~ Corrected in pass 2: unchanged are the phrases as whole words, and the rest
of that list; a phrase with a letter, digit or `_` touching it changed (last row above).

**Plants** (`scripts/plants/0057-p1.json`, go-shared `scripts/plant.py` at `6597b8c`, shipped as an extra; through
`run-on-host --need any --no-wsl`, on the native Windows laptop): 15 plants, one per sort (~~eight sorts~~ nine sorts: 9 + 1 + 5 = 15, corrected in pass 2), the map order, and
D38's: substring match restored, strings read before types, one row's label changed (table, and `RecordToolError`), and
`RecordToolError` fed the message instead of the error. First run "plants: 15 run, 14 caught, 1 not caught": the map-order
plant deleted `AnalyzeIntent`'s only use of `sort`, so `internal/db` "failed outside any test" (an unused import). The plant
(not the code or the test) was corrected to keep the import used (`_ = sort.Slice`), mutation unchanged, and re-run alone:
"CAUGHT D29 AnalyzeIntent returns map order [D29]: ... 100 calls gave 6 different answers", "plants: 1 run, 1 caught".
Every other line `CAUGHT`, for example "D29 Q2 final confidence sort URN tie-break removed" (input order returned, the tie
leg fails) and "D38 RecordToolError classifies the message, not the error: row 18 (... dial failed): RecordToolError label
= "TOOL_ERROR", want "SERVER_UNAVAILABLE"".

**Gates.**

- `gofmt -l` on the four changed packages: nothing, exit 0. `make vet`: exit 0. `make lint` (golangci-lint v2.15.0) on this
  macOS machine for darwin, and with `CGO_ENABLED=0 GOOS=linux` and `CGO_ENABLED=0 GOOS=windows`: exit 0 each, "0 issues."
  for the root module and `fleet/` (cgo on makes the linux typecheck fail importing `net` through gopsutil, a host matter,
  not this change).
- Changed packages' tests: `run-on-host --need any --no-wsl -- go test -tags magictoolstestseam -count=1 ./internal/db
  ./internal/vector ./internal/intelligence ./internal/handler ./internal/configtest`, on the native Windows laptop: exit 0,
  five packages `ok` (`TestEveryReachingPackageIsolates`, `TestDispatchCallersAllowlist`, `TestExecuteProxyCallersAllowlist`
  and D28's `TestInlineGapSameForEveryTool` among them).
- `-race`: `run-on-host --need linux --no-wsl --race -- go test -race -tags magictoolstestseam -count=1` over the same five
  packages, on the Linux machine: exit 0, five packages `ok`, no `DATA RACE`.
- New goroutine or timer tests: none (the new tests start no goroutine and arm no timer), so no `-race -count=50` run.
- D28: `TestInlineGapSameForEveryTool` green (above); 0056 step 2.6a's grep prints nothing (exit 1, no match).
- `go mod tidy`: `go.mod` and `go.sum` unchanged. `make check-records`: exit 0. `make markdownlint`: exit 0, "0 issues in
  0 files" over 148 files. Both re-run after this entry was written, before the commit.

**Not done here.** Phase 2 onward needs the owner's word. Follow-ups, not rows: ~~`ExtractPRFTerms` ranks terms with an
unstable `sort.Slice` by frequency alone (`self_correct.go`), outside D29's facts list, so equal-frequency PRF terms can
still vary~~ (pulled into pass 2 by the owner); JSON-RPC codes other than -32602 are classed by message.

### Phase 1, pass 2 (2026-12-27)

The code review of pass 1 found the code correct and asked for three record or test fixes; the owner ruled one scope
question. Owner's word, verbatim, 2026-12-27: "Pull it in (Recommended)" (`ExtractPRFTerms` joins Phase 1; D29 amended,
dated, in the MADR).

**Review fixes.**

1. Step 1.5's table is completed: a row "a class phrase touched by a word character → `TOOL_ERROR`" (examples:
   "request exceeds limits", "input does not match schemas", "write: broken pipes", "payload too large_error"), and the
   "Unchanged" line is struck through and corrected. Under D8 these labels carry the −1 weight now, where they carried
   their class's weight before.
2. `TestClassifyWordBoundary` gains the rows "request exceeds limits", "input does not match schemas", "payload too
   large_error" and "write: broken pipes" (each `TOOL_ERROR`) and one whole-word schema row. Two plants, one per
   previously unpinned pattern, each with only that pattern's `\b` removed: "D38 schema pattern word boundary removed"
   and "D38 overflow pattern word boundary removed". Each is caught alone (`ClassifyError("input does not match
   schemas") = SCHEMA_MISMATCH, want TOOL_ERROR`; `ClassifyError("request exceeds limits") = CONTEXT_OVERFLOW, want
   TOOL_ERROR`). A first plants run was 17 of 18: a positive overflow row ("the request exceeds limit") added in this
   pass made the "one row's label changed (table)" plant fail `TestClassifyWordBoundary` as well as its own test, so
   that plant's failure was "not the row's". That new row was removed before the commit (the match itself is covered by
   `TestClassifyErrorTable`, and the two boundary plants do not need it) and the plants were re-run.
3. Step 1.5's plants line says nine sorts (9 + 1 + 5 = 15), the old text struck through.

**Scope ruling: `ExtractPRFTerms` (D29).** `ExtractPRFTerms` (`internal/intelligence/self_correct.go`) breaks
equal-frequency ties by term ascending (it was a frequency-only `sort.Slice`). `TestExtractPRFTermsTieOrder`: twenty
terms of frequency one and two of frequency two (`maxTerms` 5, 100 calls) must give exactly `[yankee zulus alpha bravo
charlie]` every time. Plant "D29 ExtractPRFTerms frequency ties left to sort order" (the term tie-break removed):
caught, "call 0: ExtractPRFTerms = [yankee zulus delta charlie golfs], want [yankee zulus alpha bravo charlie]". The two
plants runs gave different wrong orders for it (`[zulus yankee papaa oscar novem]` in the first), which shows the
instability.

**Plants.** `scripts/plants/0057-p1.json` now holds 18 plants (the 15 plus these 3), run by go-shared
`scripts/plant.py` at `6597b8c` with `run-on-host`: "plants: 18 run, 18 caught, 0 not caught".

**Gates.** `gofmt -l internal/intelligence`: nothing. `make vet`: exit 0. `make lint` on this macOS machine for darwin,
and with `CGO_ENABLED=0` for linux and for windows: exit 0 each. Tests with the seam tag over `internal/db`,
`internal/vector`, `internal/intelligence`, `internal/handler`, `internal/configtest` (one host, chosen by
`run-on-host`, a Windows laptop): exit 0, five `ok`; that run preceded the removal of the one row above, and the plants
run and the race run exercise the final tree. `-race` (`run-on-host --need any --no-wsl --race`, a Windows laptop):
exit 0, five `ok`, no `DATA RACE`. A first `-race` request pinned to the Linux machine was cancelled while queued:
that machine's queue was twelve deep. `go mod tidy`: `go.mod` and `go.sum` unchanged. `make check-records`: exit 0.
`make markdownlint`: exit 0, 0 issues. 0056 step 2.6a's grep: no match, exit 1. No goroutine or timer test was added.

**Follow-ups (not rows, not fixed).**

- On Windows the typed `syscall.ECONNREFUSED` check in `ClassifyError` never fires: a refused dial returns
  `WSAECONNREFUSED`, a different errno. Such an error falls to the message match ("connection refused").
- `telemetry.ErrorTaxonomy.Classify` (`internal/telemetry/error_taxonomy.go:87`), at the same call site, still uses
  substring matching.

### Phase 1, pass 3 (2026-12-27)

The pass 2 delta review found the word-boundary tests covered only a word character after a phrase, so removing just a
pattern's leading `\b` passed on three of the four patterns. Owner's word, verbatim, 2026-12-27: "Pass 3: add leading
cases (Recommended)".

1. `TestClassifyWordBoundary` gains four rows with a word character only in front, each `TOOL_ERROR`: "call
   set_timeout", "field_missing properties", "body_too large", "stream got_eof". Every existing row is kept.
2. Four plants, each removing only one pattern's leading `\b`: "D38 timeout pattern leading word boundary removed",
   "D38 schema ...", "D38 overflow ...", "D38 server ...". The first three are caught by `TestClassifyWordBoundary`
   alone (`ClassifyError("call set_timeout") = TIMEOUT, want TOOL_ERROR`; `("field_missing properties") =
   SCHEMA_MISMATCH`; `("body_too large") = CONTEXT_OVERFLOW`). The server pattern was already pinned in front by the
   "thereof" rows, which sit in both `TestClassifyWordBoundary` and `TestClassifyErrorTable`: the first run reported
   "a failure is not the row's" because that plant named only the first test. Its `test` now lists both, as the
   "substring match restored" plant does; caught: `ClassifyError("could not parse the request or any part thereof") =
   SERVER_UNAVAILABLE, want TOOL_ERROR`. The "stream got_eof" row is therefore a second pin on that pattern.
3. Plants: `scripts/plants/0057-p1.json` holds 22; the full run was 21 of 22 (the server plant, above); that plant re-run
   alone: "plants: 1 run, 1 caught, 0 not caught". The other 21 are `CAUGHT`.

**Gates.** `gofmt -l internal/intelligence`: nothing. `make vet`: exit 0. `make lint` on this macOS machine for darwin,
and with `CGO_ENABLED=0` for linux and for windows: exit 0 each, "0 issues." Tests with the seam tag over
`internal/intelligence` (`run-on-host`, a Windows laptop): exit 0. `-race` over it (`run-on-host --race`, a Windows
laptop): exit 0, no `DATA RACE`. `go mod tidy`: `go.mod` and `go.sum` unchanged. `make check-records`: exit 0.
`make markdownlint`: exit 0, 0 issues. 0056 step 2.6a's grep: no match, exit 1. No goroutine or timer test was added.

### Phase 2, pass 1 (2026-12-28)

Owner's word, verbatim, 2026-12-28: "Start Phase 2 (Recommended)" (P2 updated). Built in a scratch clone
(`git clone --no-local`) on branch `m0057-p2` from `e8fe1e1`, so the shared tree's uncommitted work is not read or
written. Gates ran on this macOS machine through `run-heavy` (the coordinator assigned the other hosts to other streams).

**Re-ground delta (step 0.2).** `git diff --stat 40d6311 HEAD` (Phase 1's last commit to `e8fe1e1`) lists `docs/`,
`fleet/`, `scripts/` and `internal/testsafety/allowlist.go` (0046 CS3 and 0047 LV1): no file under `internal/config`,
`internal/configtest`, `internal/vector` or `internal/learning`, and no `go.mod` change. Dependency premises read in the
module source: `go-viper/mapstructure/v2` v2.4.0 `decodeStructFromMap` leaves a map key that matches no field in
`Metadata.Unused` (so the learning keys, read by `LoadFromViper` itself, are dropped from the unknown-key list there);
`configtest.Isolate` and `Guard.Finish` as `configtest.go:98` and `:193`; `TestEveryReachingPackageIsolates` finds a
package through its imports of `internal/config`. Viper reads YAML's bare `on` as the string `"on"` (seen in the
`valid` leg of `TestInvalidLearningSettingsLoadsAndWarnsOnce`). No decided row contradicted.

**Step 2.1.** `internal/learning`: `doc.go` (the two source rules), `clock.go` (`Clock` with `Now`; `Ticker` with `C`
and `Stop`), `main_test.go` (`TestMain` through `configtest.Isolate` and `Finish`). Red first, against stub checkers that
reported nothing: `TestLearningImportsAllowlist` failed its six refused synthetic legs (`internal/handler`, aliased,
`internal/configtest`, the module root, `github.com/spf13/viper`, `golang.org/x/sync/singleflight`);
`TestNoWallClockInLearning` failed its fourteen refused legs. Both checkers parse with `go/parser`: D1 compares every
non-test file's imports with the five allowed packages and refuses any non-standard-library module; D36(c) refuses
`time.Now`, `Since`, `Until`, `After`, `AfterFunc`, `Tick`, `NewTimer` and `NewTicker` through any name the file gives
package `time` (a dot import of `time` is refused), and the imports `math/rand`, `math/rand/v2` and `crypto/rand`.
`time.Until`, `time.AfterFunc` and `crypto/rand` are three more than step 2.1 lists; D36(c)'s "no wall clock or global
random source" covers them, and decision 14 already injects the random reader. Green, and each test also passes its
allowed synthetic legs (`internal/intelligence` and the other four, the standard library; `time.Duration`, `time.Unix`,
the `time.Ticker` type, an injected clock's `Now`, a comment or string naming `time.Now`).

**Step 2.2.** The four settings under `configuration.intelligence` (`internal/config/config.go`): `Config.Learning`
(`LearningSettings`: mode, max events, retention days, boost, and `Fallbacks`), read by `LoadFromViper` with `v.Get`
as written and normalized by `normalizeLearningSettings` (decision 15), so a value of the wrong type never fails the
decode; the four keys are dropped from the unknown-key list. D39 as built: an absent or null key takes its default
silently; `learning_mode` is matched after folding case and trimming space, anything else (a non-string included) is
`off`; `learning_max_events` and `learning_retention_days` accept a whole number above 0 (an integer, a float with no
fraction as JSON decodes numbers, or a string holding one as environment variables are strings), else the default;
`learning_boost` accepts any number or numeric string, below 0 is 0, above 0.15 (and `+Inf`) is 0.15, `NaN` or a
non-number is 0.10. Each fallback is logged once per process ("config: invalid learning setting; using a safe value",
with setting, written and used) and kept in `Fallbacks` for Phase 6's `config_warnings`. Getters
`GetLearningSettings` and `GetVectorEnabled` read under the config lock (`update_config` writes `vector_enabled`
there). `patch.go` gains `LearningPatch` (and `IsEmpty` covers it) and `patch_yaml.go` its four key operations, so the
keys go through 0058's byte-for-byte save; no `update_config` key is added (Scope). `restart_notice.go` gains
`noteLearningRestartRequired`. Red first, against a stub that returned the defaults, a no-op warner, an unfiltered
unknown-key list, no patch operations and a `learningDiffers` that returned false: `TestLearningInvalidSettingsFailSafe`
failed 27 of its 30 rows (the three that expect the defaults passed); `TestInvalidLearningSettingsLoadsAndWarnsOnce` failed (settings not normalized, 0 warnings,
all four keys reported as unknown in both the invalid and the valid leg); `TestLearningChangeWarnsRestartRequired` and
`TestLearningPatchSplicesByteForByte` failed on their assertions. The last two pin the restart notice (D15) and the save
path, which step 2.2 names but no row test covers. All green.

**Step 2.3.** `Evaluate(cfg, embedder)` (`internal/learning/gate.go`) returns `Decision{Active, Mode, Reason}`: `off`
first, and any mode other than `shadow` or `on` (the empty mode of a hand-built configuration included) is `off` with
reason `mode_off`; then `vector_disabled`; then `no_embedder` (the embedder the process built, `nil` when none). Red
first against a stub that always returned active: `TestLearningInactiveWithoutEmbedder` failed its five inactive rows,
`TestLearningOffHardStops` all six (four hand-built, two loaded from a `config.yaml` whose mode is `off` or an unknown
word). Green.

**Step 2.4.** The replay harness as PLAN-stage decision 17 (added by this pass) describes. Red first: with no fixture,
`TestReplayHarness`, `TestReplayDeterministic` and `TestReplayFixtureIsGenerated` failed reading it. The first generated
fixture, at the production gap 0.4, failed `TestReplayHarness`'s headroom check ("inline 2/2 leaves the veto nothing to
show"); the fixture gap became 0.2 (decision 17). A first fixture also let three scenarios share `files:move_file`; the
generator now gives each scenario its own tools and `TestReplayHarness` checks it. Green. **Static baseline** (252 main
triples): top-1 **141/231 (61.0%)**, inline precision **47/50 (94.0%)**, recorded in the fixture's `baseline` and
compared by `TestReplayHarness`. Scenarios: improvement 80 triples (`files:move_file` always `TOOL_ERROR`,
`files:write_file` always `ok`, the intended tool at static rank 2); regression 120 (`files:read_file` against
`web:fetch_page`, phase 1 teaches the alternative, phase 2 reverses, phase 2 on other sources); no_change 80
(`git:git_log` and `git:git_commit`, one `TOOL_ERROR` in five each); flood 160 (40 honest triples on ten sources for
`search:grep_code`, 120 from source `flood` claiming `search:symbol_lookup`, static rank 3). `TestReplayDeterministic`
replays all 692 triples twice and compares the records byte for byte.

**Plants** (`scripts/plants/0057-p2.json`, go-shared `scripts/plant.py` at `6597b8c`, through `run-heavy` on this macOS
machine): "plants: 27 run, 27 caught, 0 not caught", first run. Among them: the MADR's named plants (D1 an import of
`internal/handler`, caught "gate.go imports .../internal/handler: not one of ..."; D39 an unknown mode treated as
`shadow`; D39 a boost above the cap used as written; D39 the load refused, "load 1 refused a configuration with invalid
learning values"; D2 the embedder check removed; D2 `off` treated as `shadow`), the exit's `main_test.go` removed
(caught by `TestEveryReachingPackageIsolates`, which names `internal/learning`), `time.Now` in `clock.go`, `time.Since`
through an aliased import, `math/rand/v2`, the allowlist without `internal/intelligence` (the positive leg: "refused =
true, want false"), the warning repeated per load ("8 ... warnings over two loads, want 4"), the learning keys reported
as unknown, the watcher applying learning live, the restart notice silenced, the patch operation dropped, the loader
keeping 150 triples ("150 main triples, want at least 200"), a fixture triple edited by hand, and the replay stamped
with the wall clock ("two replays of the fixture differ ... first difference at byte 45"). For the two fixture plants
whose first reported line is the baseline log, the kept clones were re-run: "scenario improvement: triple 0:
files:move_file gave ok, want TOOL_ERROR" and "scenarios improvement and flood share the tool files:write_file".

**Gates** (this macOS machine).

- `gofmt -l internal/config internal/learning`: nothing. `go vet ./...`: exit 0. golangci-lint v2.15.0 with
  `.golangci.yml` over the root module: `GOOS=darwin CGO_ENABLED=0` exit 0; `GOOS=windows CGO_ENABLED=0` exit 0;
  `GOOS=linux` with cgo on exit 1 on one `typecheck` issue in `internal/serviceidentity` (`gopsutil` → `net`, "cgo
  preprocessing failed": the host matter Phase 1 recorded, in a file this pass does not touch); `GOOS=linux
  CGO_ENABLED=0` exit 0.
- `run-heavy -- go test -tags magictoolstestseam -count=1 ./...` (the root module): exit 0, 25 packages `ok`, among them
  `internal/learning`, `internal/config`, `internal/configtest` (`TestEveryReachingPackageIsolates`) and
  `internal/testsafety`.
- `run-heavy -- go test -race -tags magictoolstestseam -count=1 ./internal/config ./internal/learning
  ./internal/configtest`: exit 0, three `ok`, no `DATA RACE`.
- New goroutine or timer tests: none (no test starts a goroutine or arms a timer), so no `-race -count=50` run.
- `go mod tidy`: `go.mod` and `go.sum` unchanged. 0056 step 2.6a's grep: no match, exit 1. `make check-records`: exit 0.
  `make markdownlint`: exit 0. Both run after this entry was written, before the commit.

**Deviation (2026-12-28): `internal/config/watcher.go` added to Phase 2's files.** Step 2.2 asks that "a learning
difference warns 'restart required'" through `restart_notice.go`, but the notice only fires when the watcher calls it:
`handleChange` now reads the running and desired learning settings under the lock it already holds and calls
`noteLearningRestartRequired` (four lines). The watcher still never copies `Learning`, so the settings stay restart-only.
No decision changes; the MADR is not amended.

**Not done here.** Outcomes are not applied in the replay (Phase 5); the scenario fixtures are built and checked for
their static order and outcome pattern, and their estimator, cap and trip legs are Phases 5 and 6. Nothing calls
`Evaluate` yet (wiring is Phase 4). Follow-ups, not rows: none.

### Phase 2, pass 2 (2026-12-28)

The code review of pass 1 found one Important issue (confidence 90): the D36(c) clock-and-random scan could be
bypassed, against `doc.go`'s "No file reads the wall clock". A scratch copy of the checker returned "not refused" for
`context.WithTimeout` and `context.WithDeadline` (each arms a real timer), `time.Sleep`, `hash/maphash.MakeSeed()` (a
global random seed) and a `//go:linkname now time.now` directive; `time.Now` was refused.

**Fix** (`internal/learning/wallclock_test.go` and the plants file only). The banned functions are now a table by import
path: package `time` gains `Sleep`; package `context` bans `WithTimeout`, `WithDeadline`, `WithTimeoutCause` and
`WithDeadlineCause`, through any name the file gives the package (an alias) and a dot import of it is refused, as for
`time`. `hash/maphash` joins the banned imports. Any `//go:linkname` directive in a non-test file is refused (the scan
now parses with `parser.ParseComments`; without it the directive is invisible). Red first: with nine new synthetic legs
(each bypass, an aliased and a dot-imported `context`) and the old checker, `TestNoWallClockInLearning` failed those nine
legs and passed the two new allowed legs (`context.WithCancel`; the word `//go:linkname` inside a string). Green after
the fix.

**Plants** (`scripts/plants/0057-p2.json`, go-shared `scripts/plant.py`, `run-on-host --host mac420-laptop`, native
Windows): "plants: 36 run, 36 caught, 0 not caught". The 27 existing plants are unchanged and still caught. Nine new,
each caught by `TestNoWallClockInLearning` with the row's tag: `Sleep`, `WithTimeout`, `WithDeadline` and the two
`...Cause` constructors each left out of the table ("context.WithTimeout: refused = false ([]), want true" and the
like); `hash/maphash` left out of the imports; the linkname check disabled; the scan parsing without comments (both
"go:linkname: refused = false"); only package `time` recognized, not `context` ("aliased context import: refused =
false"); and `context.WithTimeout` written into `clock.go` ("clock.go:8:12 uses context.WithTimeout, the wall clock or a
real timer").

**Gates.**

- This macOS machine: `go test -count=1 ./internal/learning`: exit 0. `gofmt -l internal/learning`: nothing. `go vet
  ./internal/learning`: exit 0. golangci-lint over `./internal/learning/...` with `CGO_ENABLED=0`: `GOOS=darwin` exit 0,
  `GOOS=windows` exit 0, "0 issues."
- Native Windows laptop (`run-on-host --host mac420-laptop --no-wsl --with-git`): the plants run above, exit 0; and
  `go test -count=1 ./internal/learning ./internal/config`: exit 0, both `ok`.
- No goroutine or timer test was added.
- `make check-records` and `make markdownlint`: run after this entry was written, before the commit.

**Follow-ups (not rows, not fixed; to be decided before the phase named).**

1. **Closed 2026-12-29** (owner, "Max 3,650 days, above is invalid (Recommended)"; D39 amended, built in Phase 3, pass 1). ~~**Retention days overflow `time.Duration` (decide before Phase 4).** `learningPositiveInt` (`internal/config/config.go`)
   accepts `learning_retention_days` up to `math.MaxInt32`, but days times 24 hours overflows `time.Duration` (an int64
   of nanoseconds) above about 106,751 days. D39 sets no upper bound, so the cap, or a refusal above one, is a decision
   for the owner before Phase 4 turns days into a duration.~~
2. **The replay harness copies the production inline gate's logic rather than calling it.** The two can drift; Phase 4
   or 5, when the production gate exists, should have the harness call it.
3. **Phase 4 must use the injected clock on every `db` write** (D36(c)): no write stamps `time.Now`, so the scan above
   covers `internal/learning` and the `db` write path takes its time from the injected `Clock`.

### Phase 3, pass 1 (2026-12-29)

Owner's words, verbatim, 2026-12-29: "Approve Phase 3 (Recommended)" and, on `learning_retention_days`, "Max 3,650
days, above is invalid (Recommended)". Built in a scratch clone (`git clone --no-local`) on branch `m0057-p3` from
`0b8e7c0`.

**Retention ruling (D39 amended).** Red first: the new rows of `TestLearningInvalidSettingsFailSafe` (3,651 and
MaxInt32 were used as written; the MaxInt32 duration wrapped to `1454224h17m9.329846272s`) and the subtest "retention
above the cap" of `TestInvalidLearningSettingsLoadsAndWarnsOnce` (3,651 loaded as written, 0 warnings over two loads)
failed. `LearningRetentionDaysCap = 3650` in `internal/config/config.go`. Green.

**Phase 3 input/state table, written before any Phase 3 code.** "Detail" is a case the rows are silent on, settled
here as a PLAN-stage detail. "OPEN" needs the owner.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| S1 | memo miss, one caller | one `Embed` of the normalized text; the vector is stored and a copy returned | `TestNoDuplicateEmbedWhenFusionEmbeds` | decided (D5, decision 2) |
| S2 | memo hit (repeat, retry, unconstrained retry) | no `Embed` | `TestRetryReusesVector` | decided (D30(c)) |
| S3 | concurrent misses on one key | one shared `Embed`, every caller gets its result | `TestSingleFlightEmbed` | decided (D30(a)) |
| S4 | concurrent misses on different keys | one `Embed` each, none waits on another | `TestSingleFlightEmbed` | detail |
| S5 | `Embed` fails | every waiter gets the error; nothing memoized; the last-outcome table holds it; the search is BM25-only as today | `TestEmbedErrorNotMemoized` | decided (decision 2) |
| S6 | retry after a failure | embeds again; success clears the recorded error | `TestEmbedErrorNotMemoized` | decided (decision 2) |
| S7 | `Embed` returns no vector, or one of the wrong size, without an error | not memoized | `TestEmbedErrorNotMemoized` | detail |
| S8 | one waiting caller is cancelled | it returns its own context error at once; the others still get the result | `TestCancelledCallerLeavesFlight` | detail |
| S9 | every waiting caller is cancelled | the shared `Embed` is cancelled, nothing is recorded as a failure, the next call starts a new one | `TestCancelledCallerLeavesFlight` | detail |
| S10 | more than 512 keys (memo and last-outcome table) | least recently used evicted; an evicted key embeds again | `TestMemoEviction` | decided (decision 2) |
| S11 | sentinel changes while idle | memo and last-outcome table cleared | `TestMemoInvalidatedOnModelChange` | decided (D5) |
| S12 | sentinel changes while a flight is running | the flight's result reaches its own callers and is not stored; later calls embed under the new key | `TestMemoInvalidatedOnModelChange` | detail (the `intelligence:` block is restart-only, so no running process reaches it today) |
| S13 | same text, different task type | separate keys | `TestRetryReusesVector` | decided (decision 2) |
| S14 | no embedder, or `vector_enabled` false | no memo use, no `Embed` | existing BM25 tests | decided (D2) |
| S15 | case, surrounding or repeated whitespace, trailing `.?!,;:` | one align cache key and one memo key | `TestAlignCacheKeyNormalized` | decided (D30(d), decision 3); a case-only variant of a URN therefore shares the URN's entry |
| S16 | a query made only of whitespace and `.?!,;:` (for example `???`) | ~~decision 3 leaves an empty string~~ normalization applies only where it leaves a non-empty string: the punctuation is kept (`?` and `??` are two keys and embed as typed); spaces alone are left as typed | `TestPunctuationOnlyQueryKeptUnstripped`, `TestAlignCacheKeyNormalized` | ~~OPEN-1~~ decided 2026-12-29 (owner, "Keep it unstripped (Recommended)") |
| S17 | expanded search (PRF), query vector in the memo | `unit(q + beta * mean(v1..v3))` over the top three results' graph vectors; no `Embed` | `TestPRFVectorSpaceNoSecondEmbed` | decided (D30(b), decision 4) |
| S18 | a top-three result has no graph vector (native, BM25-only, tombstoned) | the mean is over those that have one; with none, `q' = q` | `TestPRFVectorSpaceNoSecondEmbed` | detail |
| S19 | PRF with no query vector (the first search failed to embed, or took a bypass path) | PRF does not embed: the expanded search is lexical only | `TestPRFVectorSpaceNoSecondEmbed` | detail |
| S20 | beta on the fixture | from {0.25, 0.5, 0.75}; none without loss stops the phase | `TestReplayPRFNoAccuracyLoss` | decided (decision 4) |
| P1 | no `user_prompt` in the arguments or `_meta` | nothing changes | `TestNoPromptMetaNoBehaviorChange` | decided (D7) |
| P2 | argument and `_meta` both present | the argument | `TestUserPromptOverridesQuery` | decided (D7) |
| P3 | empty or whitespace-only argument or `_meta` value; a `_meta` value that is not a string | treated as absent | `TestUserPromptOverridesQuery` | detail |
| P4 | over 1,024 bytes, from either source | truncated at a rune boundary | `TestUserPromptOverCapTruncated` | decided (D7) |
| P5 | the call is answered by the align cache, a fast path or an internal match | the prompt is still embedded, once | `TestUserPromptEmbeddedOncePerAlignCall` | decided (D37) |
| P6 | the same prompt again, or concurrently | the memo and single-flight serve it | `TestUserPromptVectorFromMemo` | decided (D30, D37) |
| P7 | the prompt's `Embed` fails | the align call is unaffected; the error is recorded for the prompt's key | `TestUserPromptEmbeddedOncePerAlignCall` | decided (D5 `embed_failed`, D36 fail open) |
| P8 | a call refused before searching (no query, server or category) | no `Embed` | `TestUserPromptEmbeddedOncePerAlignCall` | detail |
| P9 | `learning_mode: off` or the D2 gate otherwise closed, and a call carries a prompt | the prompt is ignored: not embedded, logged, traced or stored | `TestUserPromptIgnoredWhenLearningInactive` | ~~OPEN-2~~ decided 2026-12-29 (owner, "Only when learning is active (Recommended)") |
| P10 | the prompt in logs, traces, the collision ring, `SearchTools` | never | `TestUserPromptNeverLogged`, `TestUserPromptNeverInTrace` | decided (D7) |

**Stopped on the open rows (stop rule); no Phase 3 code was written.** Questions, recommended first:

- **OPEN-1** (S16). (a) *Recommended:* when stripping would leave nothing, keep the lower-cased, collapsed text
  unstripped; cost: `?` and `??` stay separate keys. (b) Strip to empty, and give such a query no vector leg and no
  align cache entry; cost: one more branch in both, BM25 only. (c) Decision 3 as written; cost: an empty string goes to
  the provider, and `???` shares a cache entry with the no-query listing of the same server or category.
- **OPEN-2** (P9). (a) *Recommended:* embed the prompt only when the D2 gate is active, else drop it unread; cost:
  `internal/handler` calls `learning.Evaluate` from Phase 3, and one more test leg. (b) Embed whenever an embedder is
  configured; cost: with `off`, the raw prompt still goes to the provider for no use. (c) Declare the argument now and
  embed it from Phase 4; cost: D37's two embed tests move to Phase 4.

**Risk, not measured.** The Phase 2 harness ranks every tool of the corpus and has no lexical leg, so the D14 plant for
`TestReplayPRFNoAccuracyLoss` (Rocchio weight zeroed must fail) holds only if embedded-string expansion gains on the
fixture. If it does not, the step stops again.

**Plants** (`scripts/plants/0057-p3.json`, go-shared `scripts/plant.py`, through `run-heavy` on this macOS machine):
"plants: 2 run, 2 caught, 0 not caught" (no upper bound on the retention days; 3,650 itself refused).

**Gates** (this macOS machine; the retention change only).

- `gofmt -l internal/config`: nothing. `go vet ./...`: exit 0. golangci-lint v2.15.0 over the root module with
  `CGO_ENABLED=0` for darwin, windows and linux: exit 0 each.
- `run-heavy -- go test -tags magictoolstestseam -count=1 ./...` (the root module): exit 0, 25 packages `ok`.
- `run-heavy -- go test -race -tags magictoolstestseam -count=1 ./internal/config ./internal/configtest`: exit 0, two
  `ok`, no `DATA RACE`.
- No goroutine or timer test was added, so no `-race -count=50` run and no Linux run.
- `go mod tidy`: `go.mod` and `go.sum` unchanged. `make check-records` and `make markdownlint`: exit 0, run again after
  this entry was written, before the commit.

### Phase 3, pass 2 (2026-12-29)

Owner's rulings, verbatim, 2026-12-29: on OPEN-1, "Keep it unstripped (Recommended)"; on OPEN-2, "Only when learning is
active (Recommended)". The MADR's D7, D30 and D37 are amended by dated note; S16 and P9 above are decided rows. Built in
pass 1's scratch clone on `m0057-p3` from `0b3fc8b`.

**The D14 plant could not fail (pass 1's risk, measured before any Phase 3 code).** On the Phase 2 harness, over the 252
main triples: no expansion gets top-1 141/231 and inline precision 47/50; the embedded-string expansion 88/231 and
9/25; vector feedback at 0.25, 0.50, 0.75 gets 139, 134, 134 top-1 hits. "No loss against the embedded string" therefore
held with the Rocchio weight zeroed. PLAN-stage decision 18 is the redesign; D14 carries the dated note. **beta = 0.50**.
Follow-up, not a row: on the main triples every expansion, vector feedback included, gets fewer top-1 hits than none.
The harness is synthetic and reranks by the vector leg alone, so this says nothing certain about production.

**Rows added while building (details; no MADR row changes).**

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| S21 | a feedback comparison that passes with no feedback | the `prf` set, where the embedded string must gain (decision 18) | `TestReplayPRFNoAccuracyLoss` | detail |
| S22 | the embedder panics inside the shared flight | an error, recorded as a failed embed; without the recover, the single-flight goroutine would end the process | `TestEmbedErrorNotMemoized` | detail |
| S23 | the log level is TRACE and a frame carries `user_prompt` | **not met:** the stdio wire tap logs the raw frame | none | **OPEN-3** |

**OPEN-3 (D7, "never logged"; found while building, not fixed).** `cmd/mcp-server-magictools/main.go` wraps stdin in
`logging.WireTapReader`, which logs every read, raw, at TRACE (`internal/logging/logging.go`, `[WIRE-IN]`). A frame
with a `user_prompt`, argument or `_meta`, is therefore logged at that level, whatever `align_tools` does. Seen in a
scratch clone: a frame read through the tap put the prompt in the captured TRACE log. `TestUserPromptNeverLogged`
calls the handler, so it cannot see the tap. The fix is outside this phase's files and changes what the wire log holds,
so it waits for the owner. Recommended first:

- (a) *Recommended:* the reading tap works by line (MCP stdio is one message per line) and replaces the two prompt
  values before logging; a line that names `user_prompt` and does not parse is logged as its size only. Cost: the tap
  buffers to the newline, and one test and plant.
- (b) The reading tap logs only the size of any read or line that names `user_prompt`. Cost: smaller, but a marker
  split across two reads needs the same line buffering, and the whole frame is lost to debugging.
- (c) D7 is narrowed by dated note to what `align_tools` itself logs, and the docs say TRACE wire logging holds raw
  frames. Cost: none in code; the prompt is on disk whenever TRACE is on.

**Step 3.2.** `internal/vector/memo.go`: `NormalizeQuery`, the 512-entry memo keyed on SHA-256 over sentinel, task type
and normalized text, one flight per key through `singleflight` with a count of waiting callers (the shared context is
cancelled when the last leaves), and the last-outcome table, which holds keys only, never the provider's error.
`searchScored` embeds through it; the boot path sets the sentinel; `alignBuildCacheKey` uses the normalized query.

**Step 3.3.** `internal/vector/prf.go` (`PRFBeta`, `ExpandQueryVector`, `ActiveVector`, `SearchWithVector`),
`Store.SearchToolsWithVector` (lexical leg on the expanded string, vector leg on the given vector, lexical only with
none), and `alignApplyPRFExpansion` on it through `prfQueryVector`.

**Step 3.4.** `userPrompt` and `alignEmbedUserPrompt` (`align_tools_helpers.go`), called once per `align_tools` call after
the refusal of an empty call and before any search; `user_prompt` in the input schema. A provider error on the prompt is
not logged: it can quote its input.

**Files beyond the phase's list (dated deviation, 2026-12-29; no decision changes).** `internal/vector/prf.go`,
`internal/vector/init_helpers.go` (the boot sets the memo's sentinel) and `internal/db/search_tools_helpers.go`
(`SearchToolsWithVector`).

**Red first.** Against stubs that behaved as before: the vector tests failed on their assertions (S1 to S3, S5 to
S13, S15 to S18; S4 hung on the stub's waiter count and is shown by its plant), `TestSearchToolsWithVector` failed
S17 and S19, `TestReplayPRFNoAccuracyLoss` failed with no `prf` set, and the handler tests failed S1, S15, S17 to S19
and P1 to P9. `TestUserPromptNeverLogged` and `TestUserPromptNeverInTrace` pass with no prompt read at all, so their
plants are what shows them failing.

**Plants** (`scripts/plants/0057-p3.json`, go-shared `scripts/plant.py` at `6597b8c`, `run-heavy` on this macOS machine):
"plants: 43 run, 43 caught, 0 not caught". The first run caught 30: in the other 13 the break also failed tests the
plant did not name, which the tool refuses; each plant now names every test its break fails, one `want` was corrected,
and two breaks were narrowed (the prompt joined to the query only when there is one; the raw memo key keeps task type
and sentinel after the text). The retention ruling's two plants of pass 1 are among the 43. The D14 plants: weight 0 and
0.25 lose on the `prf` set; 0.75 is refused by decision 4's rule.

**Gates.**

- This macOS machine: `gofmt -l cmd internal`: nothing. `go vet -tags magictoolstestseam ./...`: exit 0. golangci-lint
  v2.15.0 over the root module with `CGO_ENABLED=0` for darwin, windows and linux: exit 0 each ("0 issues."; a first run
  found four errcheck findings, fixed). `go mod tidy`: `go.mod` and `go.sum` unchanged.
- This macOS machine, `run-heavy`: `go test -tags magictoolstestseam -count=1 ./...` (the root module,
  `internal/testsafety` included): exit 0. `-race -count=1` over `internal/vector`, `internal/db`, `internal/handler`,
  `internal/learning`, `internal/configtest`: exit 0. The new memo, prompt, key and PRF tests of `internal/vector` and
  `internal/handler` with `GOMAXPROCS=2 -race -count=50`: exit 0.
- The Linux machine (`run-on-host --race --with-git`), the same tests with `GOMAXPROCS=2 -race -count=50`: exit 0
  (`internal/vector` 4 s, `internal/handler` 1,433 s). A first dispatch failed at once: its script was not in the copied
  tree (exit 2, no test ran).
- `make check-records` and `make markdownlint`: run after this entry was written, before the commit.

**Not done.** OPEN-3 (above): D7's "never logged" is not met at TRACE level, so Phase 3 is not closed. Nothing reads the
prompt's vector until Phase 4 (`intent_source`).

### Phase 3, pass 3 (2026-12-29)

Owner's rulings, verbatim, 2026-12-29: on OPEN-3, "Tap redacts by line (Recommended)"; on the PRF finding of pass 2,
"Follow-up after Phase 3 (Recommended)". The owner approved this third pass. Built in the same scratch clone on
`m0057-p3` from `2330095`. S23 above is decided by W1 to W16.

**Input/state table, written before the code.** The tap is `logging.WireTapReader` (stdin). "The rules" are W1 to W8.
"Names the prompt" means the text, with `\uXXXX` escapes decoded, contains `user_prompt` in any letter case. "Detail"
is a case the ruling is silent on, settled here.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| W1 | a member `user_prompt` or `magictools/user_prompt` at any depth: `params.arguments`, `_meta`, nested objects, a batch array | only its value is replaced by `"[REDACTED]"`; every other byte of the line is logged as received | `TestWireTapRedactsUserPrompt` | decided (OPEN-3, D7) |
| W2 | the name spelled with escapes (`user\u005fprompt`) | the line is parsed as JSON, not text-matched, so it is redacted | `TestWireTapRedactsUserPrompt` | detail |
| W3 | the name in another letter case (`User_Prompt`, a long s) | redacted: `align_tools`'s decoder accepts those spellings | `TestWireTapRedactsUserPrompt` | detail |
| W4 | the value is not a string | the whole value is replaced | `TestWireTapRedactsUserPrompt` | detail |
| W5 | a repeated name, or the prompt under a member that a later duplicate shadows | every occurrence is replaced | `TestWireTapRedactsUserPrompt` | detail |
| W6 | a string value that is itself JSON (stringified arguments, which the gateway repairs) | redacted inside and re-quoted; a string that names the prompt and is not JSON is replaced whole | `TestWireTapRedactsUserPrompt` | detail; cost: prose that says `user_prompt` is hidden |
| W7 | a line that is not exactly one JSON value (broken, two values, invalid UTF-8) and names the prompt | its size only | `TestWireTapUnparsedLine` | detail (option (a) of OPEN-3) |
| W8 | a line that does not name the prompt, JSON or not | logged unchanged | `TestWireTapUnparsedLine`, `TestWireTapRedactsUserPrompt` | decided (OPEN-3: TRACE otherwise keeps full detail) |
| W9 | a line split across reads, or several lines in one read | one log record per line, under the rules | `TestWireTapLineFraming` | decided (OPEN-3, by line) |
| W10 | a line over 1 MiB | the buffer is dropped and nothing of the line is logged but its size; the next line is logged as usual | `TestWireTapOverLongLine` | detail |
| W11 | a partial last line when the read ends in an error (EOF, closed) | logged under the rules, once | `TestWireTapLineFraming` | detail |
| W12 | CRLF line ends | the CR is not part of the line | `TestWireTapLineFraming` | detail |
| W13 | any read | the reader's bytes, count and error are passed through unchanged | `TestWireTapPassThrough` | decided (the tap changes nothing) |
| W14 | `Close` while a `Read` is blocked | `Close` touches no tap state; the unblocked `Read` logs what was buffered, under the rules | `TestWireTapCloseDuringRead` | detail |
| W15 | TRACE turned on or off in the middle of a line | the tap always buffers and asks the level when the line ends, so the tail of a line is never logged on its own | `TestWireTapLevelChangeMidLine` | detail |
| W16 | stdout (`WireTapWriter`) | ~~unchanged: the server writes no prompt into a response or an error, and redacting there would hide the `user_prompt` schema of `tools/list`~~ *Amended 2026-12-29 (pass 4):* the premise is false (a validation error returns the caller its arguments); decided by W20. The reading tap and a real server leave no prompt in the log | `TestUserPromptNeverOnTheWire` (both taps, a real server) | detail |
| W17 | `call_proxy` arguments that every repair refuses, holding a `user_prompt` | the ERROR record holds the payload through the tap's redactor (`logging.RedactUserPrompt`): the prompt's value replaced, the rest kept | `TestUserPromptNeverOnTheWire`, `TestRedactUserPrompt` | ~~OPEN-4~~ decided 2026-12-29 (owner, "Redact via the tap's redactor (Recommended)") |
| W18 | the redactor's other inputs | a payload that does not name the prompt is logged as received; one that names it and is not one JSON value is logged as its size | `TestRedactUserPrompt`, `TestUserPromptNeverOnTheWire` | decided (same ruling, option (a) of OPEN-4) |
| W19 | `call_proxy` to `magictools:align_tools` refused by schema validation: the error holds `your_arguments`, and was logged at WARN | the record holds the error through the redactor; the error is not one JSON value, so one that names the prompt is logged as its size | `TestUserPromptNeverOnTheWire`, `TestRedactUserPrompt` | decided (same ruling) |
| W20 | that error returned to the caller, on `[WIRE-OUT]` at TRACE | the record is redacted by the same rules; the bytes written to the client are unchanged. Cost: the TRACE record of `tools/list` shows the `user_prompt` property's schema as `"[REDACTED]"` | `TestWireTapWriterRedactsUserPrompt`, `TestUserPromptNeverOnTheWire` | detail (D7 "never logged"; OPEN-3's tap rules) |

**Red first.** `TestUserPromptNeverOnTheWire` against the old tap: all five prompts in `[WIRE-IN]` records. The
`internal/logging` tests against the old reader with only the new field and bound declared: every one failed on its
assertions (W15 showed a line's tail logged on its own).

**After the change** (`internal/logging/wiretap.go`): the `internal/logging` tap tests pass, also with
`GOMAXPROCS=2 -race -count=50`; `gofmt -l cmd internal` lists nothing and `go vet` of the two packages exits 0.
`TestUserPromptNeverOnTheWire` passes four prompts and **fails on the fifth**.

**OPEN-4 (D7, "never logged"; found by W16's test, not fixed).** A `call_proxy` whose `arguments` are one JSON string
holding `{"urn":"magictools:align_tools",…,"user_prompt":…}` is refused by every repair, and
`internal/handler/proxy_service.go` (`unmarshalCallProxyArgs`, "all argument repair strategies exhausted") logs the raw
payload at ERROR, so at every log level. The line predates this branch. It is not the wire tap, so the OPEN-3 ruling
does not cover it. Recommended first:

- (a) *Recommended:* that record logs the payload through the tap's redactor (exported from `internal/logging`); a
  payload that names the prompt and is not JSON is logged as its size. Cost: one export, one call, one plant.
- (b) That record logs the payload's size only. Cost: one line; the payload is lost to debugging for every failed repair.
- (c) D7 is narrowed by dated note and the test's fifth frame goes. Cost: none in code; the prompt can reach the log at
  any level.

**PRF follow-up (owner, "Follow-up after Phase 3 (Recommended)"; no code change now).** On the Phase 2 harness's main
triples every expansion gets fewer top-1 hits than none (none 141/231, embedded-string expansion 88/231). Before 0057
closes, measure whether PRF should ship on by default.

**Stopped on OPEN-4 (stop rule).** Not committed; the full gates and the plants of this pass have not run. Phase 3 is
not closed.

### Phase 3, pass 4 (2026-12-29)

Owner's ruling on OPEN-4, verbatim, 2026-12-29: "Redact via the tap's redactor (Recommended)". The owner approved this
fourth pass. Built in the same scratch clone on `m0057-p3` from `2330095`, pass 3's files kept. OPEN-4 is decided by
W17; rows W18 to W20 are above.

**Log calls that can emit a request payload or arguments, scanned before the code** (`cmd/` and `internal/`, every
level).

| Site | What it can hold | Outcome |
| :--- | :--- | :--- |
| `internal/handler/proxy_service.go:983` (ERROR) | the raw `call_proxy` payload | fixed, W17 |
| `internal/handler/proxy_handlers.go:270` (WARN) | the validation error, with the arguments, `align_tools`' among them | fixed, W19 |
| `internal/logging/logging.go:460` (`[WIRE-OUT]`, TRACE) | that error as returned to the caller | fixed, W20 |
| `internal/logging/wiretap.go` (`[WIRE-IN]`, TRACE) | every frame read | pass 3, W1 to W15 |
| `internal/handler/proxy_handlers.go:314` (WARN), `list_tools_handler.go:234` (WARN) | a sub-server tool's arguments only: `magictools` tools are dispatched in-process before a boot, and the namespaced form `magictools:align_tools` is refused before validation (frame 8 of the wire test) | not `align_tools`' prompt; unchanged |
| `internal/client/transport.go:196` (TRACE) | arguments sent to a sub-server; `align_tools` is never dispatched there | unchanged |
| `internal/client/transport.go:114`, `:129`, `internal_processor.go:30`, `:34`, `:91`, `lifecycle.go:832`, `proxy_service.go:611`, `:660`, `:675`, `intelligence/hydrator.go:513` | what a sub-server or a model sent back | not a request; unchanged |

A sub-server tool's own argument that happens to be named `user_prompt` is not D7's prompt and is logged as before. The
audit and trace writers (`SearchQueryTrace`, the trace ring, telemetry spans and metrics) hold no payload or arguments
(D7, `TestUserPromptNeverInTrace`).

**Red first.** Against a `RedactUserPrompt` that returned its input: `TestRedactUserPrompt` (W17, W18, W19) and
`TestWireTapWriterRedactsUserPrompt` (W20) failed, and `TestUserPromptNeverOnTheWire` failed on W17, on W19 (the WARN
record held the prompt) and on W20 (`[WIRE-OUT]` held it). W19 and W20 were found by the scan and seen failing before
their fix.

**Lint in pass 3's files, fixed here.** gosec G115 in `wiretap.go` (the `\u` escape is now parsed as 16 bits) and
gocognit 56 in `TestUserPromptNeverOnTheWire` (split into `hasRecord` and `wireSecretsAbsent`).

**Plants** (`scripts/plants/0057-p3.json`, go-shared `scripts/plant.py` at `6597b8c`, `run-heavy` on this macOS
machine): "plants: 64 run, 64 caught, 0 not caught", each on an assertion, on the final code. The 21 new ones cover W1
to W20 (W20 has two: the record unredacted, and the client's bytes redacted). Three of pass 2's plants now name
`TestUserPromptNeverOnTheWire` too, which their break also fails.

**Gates** (this macOS machine; passes 3 and 4 together).

- `gofmt -l cmd internal`: nothing. `go vet -tags magictoolstestseam ./...`: exit 0. golangci-lint v2.15.0 over the root
  module with `CGO_ENABLED=0` for darwin, windows and linux: exit 0 each. `go mod tidy`: `go.mod` and `go.sum`
  unchanged.
- `run-heavy -- go test -tags magictoolstestseam -count=1 ./...` (the root module): exit 0, 25 packages `ok`.
- `GOMAXPROCS=2`, `run-heavy -- go test -race -tags magictoolstestseam -count=50` of the tap, redactor and wire tests
  (`internal/logging`, `internal/handler`): exit 0, no `DATA RACE`. The Linux run happens before a push.
- `make check-records` and `make markdownlint`: run after this entry was written, before the commit.

**Exit.** No blocker; every row (S1 to S23, P1 to P10, W1 to W20) is decided and tested; every plant is caught. Phase 3
is complete. Open, and not this phase's: the PRF follow-up of pass 3.

### Phase 3, pass 5 (2026-12-30)

Code review of passes 1 to 4: FIX REQUIRED. (1) `internal/vector/client.go` logged the embedding provider's error body
at WARN and returned it in the error, so a provider that echoes its input put `user_prompt` in the default log (D7
decides it; no new ruling). (2) The prompt was embedded synchronously before any search. Owner's ruling, verbatim,
2026-12-30: "Embed beside the search (Recommended)". The owner approved this fifth pass. MADR D12 and D37 are amended
by dated note.

**Input/state table, written before the code.** "Detail" is a case the ruling is silent on, settled here.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| W21 | the embedding provider answers an error, its body echoing the input | the log record and the error hold the status and the number of body bytes read (at most 2,048), never the body | `TestEmbedErrorBodyNeverLoggedOrReturned`, `TestUserPromptNeverLoggedByEmbeddingClient` | decided (D7) |
| W22 | service mode: the stdio bridge cannot parse an answer and logs its first 128 bytes | redacted by the tap's rules (W1 to W8) before it is cut | `TestProxyUnparsedResponseNeverLogsPrompt` | decided (D7); found by this pass's scan |
| W23 | service mode: the service answers another status and the bridge's error, which it logs, holds the body | the body goes through the tap's redactor | `TestProxyErrorStatusNeverReturnsPrompt` | decided (D7); found by this pass's scan |
| X1 | the search ends before the prompt's embed | the call is answered; the embed goes on | `TestUserPromptEmbedNeverDelaysAlign`, `TestUserPromptEmbedsBounded` | decided (ruling) |
| X2 | that embed ends after the call was answered | a vector is memoized, its place is freed, and nothing else is written (no store) | `TestUserPromptEmbedNeverDelaysAlign` | decided (ruling; D37) |
| X3 | the prompt's embed fails, however long the provider's retries took | dropped; `learning_prompt_embeds_dropped_total{reason="embed_failed"}` +1; recorded in the last-outcome table; the result unchanged | `TestUserPromptEmbedNeverDelaysAlign` | decided (ruling; counter name: detail, D12) |
| X4 | the prompt's embed ends before the search | memoized; the same result as with no prompt | `TestUserPromptEmbedNeverDelaysAlign` | decided (ruling) |
| X5 | the caller cancels before the call is answered | the embed is cancelled (as S9); not counted, not recorded as a failure | `TestUserPromptEmbedCallerCancelled` | detail (S8, S9) |
| X6 | the request's context ends after the call was answered | the embed goes on | `TestUserPromptEmbedCallerCancelled` | detail (without it the ruling's embed would end with every answer) |
| X7 | 4 prompt embeds are in flight on the server and another prompt arrives | dropped, not queued; `...{reason="saturated"}` +1; an ended embed frees its place | `TestUserPromptEmbedsBounded` | decided ("bounded"); the value 4: detail |
| X8 | the prompt's vector is already memoized | no embed, no place taken, nothing counted | `TestUserPromptEmbedsBounded` | detail |
| X9 | learning off or the D2 gate closed; shadow mode | off: no embed and no goroutine (P9); shadow: as `on` | `TestUserPromptIgnoredWhenLearningInactive`; every X test runs in shadow | decided (OPEN-2) |
| X10 | the server stops while an embed is in flight | it ends with the process; it holds no store, so nothing is written | ~~none~~ *pass 6:* `TestUserPromptEmbedAtServerStop` | detail |

P7 and S14 keep their wording; each now has a plant. S14's is on the new `TestNoEmbedderNoMemo`. S5's panic case now
calls the flight directly first, so the lost recover is an assertion failure, not a dead test binary.

**Log sites scanned again** (HTTP and service mode, the hfsc paths, the log buffer and store sinks). New: the two
bridge sites, W22 and W23, in `cmd/mcp-server-magictools/proxy.go`; pass 4's scan table omits them, and the embedding
client. The log buffer, the store log writer and the trace ring are sinks of the same records, so a redaction at the
call covers them. The HTTP handlers and their middleware log no body. The hfsc records hold what a sub-server sent
(pass 4's row), not the request.

**Red first.** With the names the tests use added and the old synchronous behaviour kept: X1 in every X test, X3, X6,
X7, X8, W21 (both tests), W22 and W23 failed on their assertions. `TestNoEmbedderNoMemo` passes unchanged code; its
plant shows it failing.

**Open, not this pass's** (both predate the branch). A transport error from the embedding client is a `url.Error`
holding the request URL, and Gemini's URL carries the API key as a query parameter. `doWithRetry` honours a
`Retry-After` of any size, so a provider can hold one of the 4 places that long.

**Plants** (`scripts/plants/0057-p3.json`, go-shared `scripts/plant.py` at `6597b8c`, `run-heavy` on this macOS
machine, on the final code): "plants: 78 run, 78 caught, 0 not caught". The 14 new ones cover W21 (two), W22, W23, X1,
X3, X5 (two), X6, X7 (two), X8, P7 and S14. A first run caught 72 of 78. Four breaks (two of D7,
"the prompt not embedded", P7) also failed new tests they did not name; they name them now. S12's also tripped the new
direct-flight check, which had not built the memo's tables; it builds them now. "A second embed of the prompt" hung a
new test on a full channel; the channel has room now. X1's break, which waited on the WaitGroup and could end the
binary with a panic, now waits for its own embed and fails on assertions.

**Gates** (this macOS machine).

- `gofmt -l cmd internal`: nothing. `go vet -tags magictoolstestseam ./...`: exit 0. golangci-lint v2.15.0 over the root
  module with `CGO_ENABLED=0` for darwin, windows and linux: exit 0 each. `go mod tidy`: `go.mod` and `go.sum`
  unchanged.
- `run-heavy -- go test -tags magictoolstestseam -count=1 ./...` (the root module): exit 0, 25 packages `ok`.
- `GOMAXPROCS=2`, `run-heavy -- go test -race -tags magictoolstestseam -count=50` of the prompt-embed, echo, bridge and
  S5 and S14 tests (`internal/handler`, `internal/vector`, `cmd/mcp-server-magictools`): exit 0, no `DATA RACE`. The
  Linux run happens before a push.
- `make check-records` and `make markdownlint`: exit 0, run again after this entry was written, before the commit.

**Exit.** No blocker; every row (S1 to S23, P1 to P10, W1 to W23, X1 to X10) is decided; each is tested but X10; every
plant is caught. Phase 3 is complete. Open, and not this phase's: the PRF follow-up of pass 3, and the two embedding
client items above.


### Phase 3, pass 6 (2026-12-30)

Owner's ruling, verbatim, 2026-12-30: "Pass 6: X10 test + key leak (Recommended)". The option read: test X10
red-first; strip the key from every transport error and log (redact the query, or send the key in a header if Gemini
allows); a test and a plant.

**Input/state table.** "Detail" is a case the ruling is silent on, settled here. ADR 007: no secrets in logs.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| W24 | an embedding request fails in transport, on the first attempt or after the retry path has logged | neither the error nor a log record holds the API key or anything of `embedding_api_url` but its scheme and host; the error stays a `*url.Error` with its cause. Gemini's key goes in `x-goog-api-key`, not the query | `TestEmbedTransportErrorNeverHoldsSecret` (all four providers) | decided (ruling) |
| W25 | Gemini answers a redirect that leaves its host, or leaves https | the key's header is dropped; on the same host it is kept. `net/http` strips `Authorization` itself but forwards any other header | `TestEmbedKeyNeverFollowsRedirect` | detail (without it the header form would send the key where the query form did not) |
| W26 | Ollama's `embedding_api_url` does not parse | the error says only that the setting is not a valid URL: `net/url` quotes the URL, or parts of it | `TestEmbedUnparsedURLNeverHoldsSecret` | detail (ruling: every error) |
| W27 | a key that cannot be a header value (a newline in it) | the request fails and no error or record holds the key; `net/http` names the header only | `TestEmbedUnsendableKeyNeverHeld` | detail (ruling: every error) |
| X10 | the server stops while an answered call's embed is in flight | pass 5's row: nothing waits for it, it ends without a store write, and it is not counted as a drop | `TestUserPromptEmbedAtServerStop` (no store write; the store closing while the embed is held) | detail (pass 5) |

**Providers.** Gemini's key was in the URL query: fixed at the source (W24). The header is the form the Gemini provider
of `go-llmprovider-sdk` v1.35.0 (`llmprovider/providers/gemini`) and Google's `genai` v1.63.0 (`api_client.go`) send.
OpenAI and Voyage send their key only in `Authorization`, over constant URLs: not affected, and covered by W24 and W27.
Ollama's configured URL could put user information, a path or a query in the error: fixed (W24, W26).

**Red first.** On the pass 5 code: W24 (Gemini: the key in the error and the query; Ollama: the URL's user name, path
and query), W25 (no key header), W26 (all three URLs) and W27 (Gemini: the parse error quoted the key) failed on their
assertions. X10 decides what the code already does, so its test passed at once; its two plants show it failing.

**Open, a case the ruling does not settle** (the LLM tiers, outside `internal/vector`; no code changed). Their keys
travel in headers. A hand-edited `api_url` or `thinking_api_url` holding a credential is different: the SDK's transport
error quotes the URL with its user name and query (its password shows as `***`), seen with synthetic values on the
`openai` and `gemini` providers. The setup wizard refuses such a URL. Options: (1) refuse or ignore such a URL when
the configuration loads, with a warning that does not show it (recommended; one rule, but a deployment that relies on
it stops working); (2) redact the URL in `internal/llm`'s errors (keeps it working; every error path must pass through
it); (3) leave it, as an unsupported form. Also still open from pass 5: `Retry-After` of any size.

**Plants** (`scripts/plants/0057-p3.json`): 11 new, for W24 (four), W25 (three), W26, W27 and X10 (two).

**Gates** (this macOS machine). Pass 6's own run: the module's tests and race x50 of the new tests exit 0; the plant
run caught 87 of 89. The two misses were wrong entries in the plants file, not code: "D37 the prompt not embedded"
lacked `TestUserPromptEmbedAtServerStop` in its test list, and "X10 the prompt's embed writes to the store" wanted
text the test does not print. Pass 7 fixed both; its full run below is pass 6's too.

### Phase 3, pass 7 (2026-12-30)

Owner's ruling, verbatim, 2026-12-30: "Refuse at config load (Recommended)". The problem it rules on is pass 6's open
case: a hand-edited `api_url` or `thinking_api_url` holding a credential is quoted in SDK transport errors. The rule: a
configured URL carrying userinfo or a credential-bearing query is rejected when the configuration loads, with an error
that never shows the credential; the user moves the key to the key field.

**Fields.** The three that take a provider URL: `configuration.intelligence.api_url`, `.thinking_api_url` and
`.embedding_api_url`, each checked whether or not its tier's provider is set.

**Query rule: any query is refused**, not a list of names. Every consumer appends its path to the URL as text (the
SDK's providers: `baseURL + "/responses"` and alike; the Ollama embedder: `+ "/api/embed"`), so a base URL with a query
never worked, and refusing all of them breaks nothing that did. A list of names (`key`, `api_key`, `token`, ...) can
never be complete.

**Input/state table.** "Detail" is a case the ruling is silent on, settled here. The check reads the text, after
trimming space, so it also decides a URL that does not parse, and no parser error can quote one.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| W28 | `user@`, `user:pw@`, with or without `http://`; a password that keeps the URL from parsing | refused | `TestProviderURLCredentialRefused` | decided (ruling: userinfo) |
| W29 | an empty userinfo (`http://@host`, `http://:@host`) | refused: it is userinfo, and nobody needs it | the same | detail |
| W30 | a percent-encoded `@` (`%40`) before the first `/`, `?` or `#` of the authority | refused: no host name holds one, so it encodes user information | the same | detail |
| W31 | a `@` after that point when the authority holds a `:` (`http://user:12/pw@host`, a password with a `/`; also `host:8080/a@b`) | refused | the same | detail (the reading ruled for the same shape in go-llmprovider-sdk 0107; no provider base path holds a `@`) |
| W32 | a `?` anywhere: `key=`, `api_key=`, `token=`, any other name, a bare `?` | refused | the same | decided (ruling); "any query": detail, above |
| W33 | a clean URL: empty, host and port, a path, IPv6, no scheme; `@` or `%40` in the path of a URL with no port | accepted, value unchanged | `TestProviderURLAccepted` | detail |
| W34 | any of the three fields, or several at once, at `Load`, `New` or `Reload` (all go through `LoadFromViper`) | a load error naming the file, each bad field and its key field, never any part of the URL | `TestProviderURLEveryFieldNamed` | decided (ruling) |
| W35 | the value comes from `MAGIC_TOOLS_CONFIGURATION_INTELLIGENCE_*_API_URL` over a key in the file | refused the same way, and the error names the variable. A variable for a key the file lacks is not read, as before | `TestProviderURLFromEnvironment` | detail |
| W36 | an existing file holds such a URL at upgrade | `serve`, `configure` and every other command that loads the configuration stop with W34's error (`failed to load config: ...`); the user edits the file by hand. `init --force` also replaces it. The CHANGELOG says so | `TestProviderURLFromEnvironment` (`New`, the commands' loader) | decided (ruling: rejected at load) |
| W37 | the file gains such a URL while the service runs | the reload fails, is logged without the URL, and the booted configuration stays, the reload's other settings included | `TestProviderURLHotReloadKeepsRunning` | detail (the existing failed-reload path) |
| W38 | a write would put such a URL in the file (`configure`'s save, through `Store.Apply`) | the save fails; the file is unchanged | `TestProviderURLNeverSaved` | detail (otherwise the next start fails) |

**Open, outside the ruling; no code.** A secret in a URL's path or fragment is neither userinfo nor a query, so it
loads as before, and an SDK transport error can quote it. Options: (1) leave it, and say in the configuration guide
that keys go in the key fields only (recommended: a path is a normal part of a base URL, and no rule can tell a token
from a route); (2) refuse any `#` too (a fragment never works, by the same appending; paths stay open); (3) cut the
path and fragment from `internal/llm`'s errors.

**CHANGELOG.** The root `CHANGELOG.md` did not exist; decision 16 creates it at `v1.7.1`. This pass creates it with
this breaking change; Phase 7 adds the rest of decision 14's and 16's entries.

**Red first.** With the tests and no check, W28 to W32 and W34 to W38 failed on their assertions (the configuration
loaded, the reload applied, the file saved). W33 pins what already held; its plant shows it failing.

**Plants:** 19 new, for W28 to W38. A quick run of them with the two repaired entries found faults in the new entries
and test lists (the tool judges an untagged `[row]` line by the plant's own test list, and two edits did not build or
did not isolate their row); fixed, it caught 21 of 21.

**Gates** (this macOS machine, one `run-heavy` run): all plants in `scripts/plants/0057-p3.json` in one run, 108 of
108 caught; `go test -tags magictoolstestseam ./...` exit 0; race x50 with `GOMAXPROCS=2` of pass 6's concurrent
tests and the reload test exit 0; `go vet` exit 0; `gofmt -l` empty; `golangci-lint` for darwin, windows and linux
with `CGO_ENABLED=0` exit 0; `go mod tidy -diff` empty; `make check-records` and `make markdownlint` exit 0.

### Phase 3, pass 8 (2026-12-30)

Owner's rulings, verbatim, 2026-12-30: "Cap it and cancel on stop (Recommended)" and "Document keys-only
(Recommended)". The first option read: a `Retry-After` above a fixed cap (for example 60 s, recorded) fails the embed
and counts it as dropped; server stop cancels in-flight embeds; a test and a plant each; no clock decides. The problem:
prompt embeds obeyed a `Retry-After` of any length and, since pass 5, outlived their call, so four long 429 answers
held all 4 places until restart.

**Cap: 60 s** (`vector.RetryAfterCap`). Provider rate-limit windows are commonly counted per minute; a longer ask
points at a quota that three retries will not outlast, and the prompt's vector is learning data only.

**Scope: per wait, ~~prompt embeds only~~** (*2026-12-30, pass 9: every embed, by the owner's ruling "Same cap for all embeds"*)**.** Each `Retry-After` is compared with the cap by itself; there is no total. With
at most 3 waits of 60 s and 4 requests of 30 s (the client's timeout), a place is held for a bounded time. The ruling
is about the prompt's embed ("counts it as dropped"), so `doWithRetry`, which the align query's embed and document
indexing also use, keeps its waits for them; `doWithRetry` only reports a long ask to a caller that listens for it
(`Engine.PromptVector`).

**Input/state table, written before the code.** "Detail" is a case the ruling is silent on, settled here.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| R1 | a 429 asks 61 s or more (also a number too large for 64 bits) for a prompt embed | the embed fails at once, no retry; `...{reason="embed_failed"}` +1; recorded in the last-outcome table; its place is free | `TestPromptRetryAfterCap`, `TestLongRetryAfterNeverHoldsPromptPlaces` | decided (ruling) |
| R2 | it asks exactly 60 s, or less | waited, as before | `TestPromptRetryAfterCap` | decided (ruling: "above") |
| R3 | zero, negative or unparseable | not obeyed: the backoff, as before | `TestPromptRetryAfterCap` | detail |
| R4 | an HTTP date more than 60 s ahead | as R1 | `TestPromptRetryAfterCap` | detail (it is a `Retry-After` above the cap) |
| R5 | an HTTP date 60 s ahead or less, or past | the backoff, as before: a date was never obeyed | `TestPromptRetryAfterCap` | detail |
| R6 | several asks, each 60 s or less, their sum above 60 s | all waited; not dropped | `TestPromptRetryAfterCapPerWait` | detail (per wait) |
| R7 | a `Retry-After` on a 5xx, or on the last attempt | not waited on, as before: no cap to apply | existing | detail |
| ~~R8~~ | ~~the align query's embed, or a document's, asked for 61 s~~ | ~~waited, as before~~ | ~~`TestRetryAfterCapOnlyForPrompts`~~ | superseded by pass 9 |
| ~~R9~~ | ~~the prompt shares a flight with a query of the same text, which started first~~ | ~~a long ask drops the prompt, also when it joins during the wait; the query goes on and gets the vector, which is memoized~~ | ~~`TestPromptRetryAfterSharedFlight`~~ | superseded by pass 9 |
| ~~R10~~ | ~~as R9, the prompt's embed started the flight~~ | ~~the same: the flight lives while the query waits~~ | ~~`TestPromptRetryAfterSharedFlight`~~ | superseded by pass 9 |
| R11 | the drop's label | `embed_failed`, no new label: the provider's answer failed the embed | R1's tests | detail (D12 unchanged) |
| T1 | server stop during a `Retry-After` wait | the embed is cancelled, no further request, its place is free; stop waits for it; not counted, not recorded as a failure | `TestStopCancelsPromptEmbeds` | decided (ruling) |
| T2 | server stop while the request is in flight | the request is cancelled; as T1 | `TestStopCancelsPromptEmbeds` | decided (ruling) |
| T3 | server stop with no embed in flight, and a second stop | returns; nothing else | `TestStopWithNoPromptEmbeds` | detail |
| T4 | a prompt arrives after the stop, or while it runs | after: no embed, nothing counted. While: it is cancelled or never starts | `TestStopWithNoPromptEmbeds`, `TestStopRacesPromptStarts` | detail |
| T5 | which stop | `OrchestratorApp.Stop`, which every orderly exit runs, calls `StopPromptEmbeds` before the store closes. The stdio path's `exitFunc(2)` ends the process, and the embeds with it | `TestAppStopCancelsPromptEmbeds` | detail |
| T6 | the other embeds at a stop | unchanged: each ends with its own context. Only the prompt's embed outlives its call | existing | detail (scope) |

X10 (passes 5 and 6) now reads: ~~nothing waits for it~~ a server stop cancels it and waits for it to leave; it
still writes nothing to the store and is not counted as a drop.

**Also.** Decision 16 gets a dated note; the refusal of `http://h:8080/a@b` says what was refused (review Minor 1 and
2); `docs/guides/configuration.md` says that keys go only in key fields and that a secret in a URL's path or fragment
is not detected.

**Red first.** With the new names added and the old behaviour kept: R1, R4, R9, R10, T1, T2, T4 and T5 failed on their
assertions. R2, R3, R5, R6 and R8 pin what already held; their plants show them failing.

**Plants** (`scripts/plants/0057-p3.json`, go-shared `scripts/plant.py` at `6597b8c`): 12 new, for R1 (four), R2, R4, R8,
T1 (two), T4, T5 and W31; "plants: 120 run, 120 caught, 0 not caught". Three older plants were re-anchored on moved text.
Older plants whose break a new test also sees name that test now; a first full run caught 108 of 120 and a second 118
for that reason.

**Gates** (this macOS machine, under `run-heavy`): `go test -tags magictoolstestseam -count=1 ./...` exit 0; race x50
with `GOMAXPROCS=2` of the new and changed concurrent tests (`internal/vector`, `internal/handler`,
`cmd/mcp-server-magictools`) exit 0; `go vet` exit 0; `gofmt -l cmd internal` empty; golangci-lint for darwin, windows
and linux with `CGO_ENABLED=0` exit 0 (a first run refused five naked returns, now named); `go mod tidy -diff` empty;
`make check-records` and `make markdownlint` exit 0, run again after this entry. The Linux run happens before a push.

**Exit.** No blocker; rows R1 to R11 and T1 to T6 are decided. Open, outside the ruling: the align query's embed and
document indexing still wait out a `Retry-After` of any length (R8).

### Phase 3, pass 9 (2026-12-30)

Owner's ruling, verbatim, 2026-12-30: "Same cap for all embeds (Recommended)". The option read: the 60 s per-wait cap
applies to every `doWithRetry` caller; over the cap, the align query falls back as it does today on a provider error;
document embeds fail and retry later; a test and a plant per caller. It supersedes pass 8's "prompt embeds only".

**Callers.** `doWithRetry` is called by the four embedders' `Embed` (Gemini, OpenAI, Voyage, Ollama). No other code in
this repository waits on an embedding provider's `Retry-After`. Their users:

| User of the embed | Over the cap, before | After |
| :--- | :--- | :--- |
| the align query (`searchScored`, through the memo) | waited the whole `Retry-After` on the user's call | the vector leg errors at once and the search is BM25 only, as on any provider error |
| the prompt (`alignEmbedUserPrompt`) | dropped at once, `embed_failed` (pass 8) | the same |
| a document (`UpsertDocument` from the hydrator; `AddDocument` has no production caller) | waited, at most until the sweep's 2-minute context ended, holding the tools behind it | fails at once, logged; the next sweep embeds it |
| `Engine.Search` (the semantic search tool, the log analysis) | waited the whole `Retry-After` | errors at once: the tool returns its provider error, the analysis omits its correlation |

**The retry-later mechanism** exists: a failed embed stores no hash, and `collectVectorBackfillTargets` and
`collectHNSWBackfillCandidate` (`internal/intelligence`) pick every tool that is not in the graph or whose stored
`EmbeddingHash` differs. Sweeps run at boot, at each `sync_servers`, and, with no LLM configured and more than 10
tools pending, again every 2.5 s. As on any provider error, `UpsertDocument` has already deleted a changed tool's old
vector, so the tool is out of vector search until a sweep succeeds.

**Change.** `doWithRetry` itself ends the request (`errRetryAfterAboveCap`). Pass 8's `Engine.PromptVector`, its
context value and the flight's long-wait channel are removed; the prompt calls `QueryVector`.

**Input/state table, written before the code.** R2 to R7 and R11 stand and now hold for every caller.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| N1 | the align query's embed is asked for more than 60 s | the call returns without waiting; its result is that of any other provider error; the key is recorded as failed, not memoized | `TestRetryAfterCapAlignQueryLeg`, `TestAlignQueryRetryAfterAboveCap` | decided (ruling) |
| N2 | the prompt's embed, the same | R1, unchanged | `TestLongRetryAfterNeverHoldsPromptPlaces` | decided (ruling) |
| N3 | a document's embed, the same | fails at once; no vector, no stored hash | `TestRetryAfterCapDocument`, `TestVectorBackfill_RetryAfterAboveCapIsRetried` | decided (ruling) |
| N4 | the sweep after N3, the provider answering | the document is embedded | `TestVectorBackfill_RetryAfterAboveCapIsRetried` | decided (ruling: "retry later") |
| N5 | `Engine.Search`, the same | errors at once | `TestRetryAfterCapSearch` | decided (ruling: every caller) |
| N6 | each of the four embedders | errors after one request | `TestRetryAfterCapEveryProvider` | decided (ruling) |
| N7 | a prompt and a query share one embed | both fail at once, one request | `TestRetryAfterCapSharedFlight` | detail |
| N8 | exactly 60 s; zero, negative, unparseable; an HTTP date above, at or past the cap | R2 to R5 | `TestRetryAfterCap` | decided (ruling: "above") |
| N9 | the caller's context is cancelled during a wait | it leaves at once with the context's error; no further request | `TestRetryWaitCancelled` | detail |

**Open, outside the ruling; no code.** In the vector-only mode with more than 10 tools pending, the sweep's 2.5 s
continuation repeats while the first 10 keep failing, so a provider asking a long wait now gets about 10 requests every
2.5 s until it answers (before, each embed waited, up to 2 minutes a sweep). The loop already behaves so on any other
provider error. Options: (1) a sweep in which every embed failed reports no more work, so the next boot or sync retries
(recommended: a few lines and one test, and it covers other errors too); (2) the sweep waits 60 s after a refused wait
before it continues; (3) leave it.

**Red first.** With the tests and pass 8's code: N1, N3, N5, N6, N7 and R1 and R4 failed on their assertions. N9 and
R2, R3, R5 and R6 pin what already held; their plants show them failing.

**Plants** (`scripts/plants/0057-p3.json`): per caller, the cap bypassed for that caller alone (the four embedders, the
align query, the prompt, documents, the search), and one each for N1's result, N4, N7 and N9. Three of pass 8's plants
of removed code are dropped, and its "cap removed" plant is replaced by these.

**Gates** (this macOS machine, one `run-heavy` run started after the last edit of this pass): all plants in
`scripts/plants/0057-p3.json` in one run (go-shared `scripts/plant.py` at `6597b8c`), 128 of 128 caught;
`go test -tags magictoolstestseam -count=1 ./...` exit 0; race x50 with `GOMAXPROCS=2` of the new and changed
concurrent tests (`internal/vector`, `internal/handler`, `internal/intelligence`, `cmd/mcp-server-magictools`) exit 0
(`-timeout 40m`: a first run stopped at go test's 10-minute default in `internal/handler`, which pass 8 had used 475 s of);
`go vet` exit 0; `gofmt -l cmd internal` empty; golangci-lint for darwin, windows and linux with `CGO_ENABLED=0`
exit 0; `go mod tidy -diff` empty; `make check-records` and `make markdownlint` exit 0. The Linux run happens before a
push. A first plant run caught 121 of 128: six older or new plants also failed a test missing from their list, and the
N4 plant broke an earlier test's sweep instead of its own; both were fixed.

**Exit.** No blocker; rows N1 to N9 are decided. Open: the vector-only sweep's repeat, above.

### Phase 3, pass 10 (2026-12-30)

Owner's ruling, verbatim, 2026-12-30: "Stop when a whole sweep fails (Recommended)". The option read: if every embed
in a sweep fails, the hydrator pauses until the next scheduled trigger instead of re-looping; a few lines and a test;
the stale-vector gap becomes a follow-up. It closes pass 9's open item.

**The next trigger** is the next send on the daemon's `triggerChan` (`StartHydratorDaemon`,
`internal/intelligence/hydrator_daemon.go`): the end of the boot sync (`cmd/mcp-server-magictools/main.go`) and each
`sync_servers`, whole or targeted (`internal/handler/sync_handlers.go`). No timer starts a sweep; the daemon's
calibration ticker does not. This is pass 9's option (1), "the next boot or sync retries".

**Input/state table, written before the code.** Rows are about the vector-only sweep (no LLM configured).

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| ~~H1~~ | ~~every embed in a sweep fails, for any error, with more tools pending~~ | ~~one warning; no more work reported; no further request until a trigger~~ | ~~`TestHydratorPausesAfterWholeSweepFails`, `TestVectorSweepMoreWork`~~ | superseded by pass 11 |
| ~~H2~~ | ~~some embeds fail, at least one succeeds~~ | ~~unchanged: the sweep continues after 2.5 s while more than 10 are pending~~ | ~~`TestVectorSweepMoreWork`~~ | superseded by pass 11 |
| H3 | nothing pending | unchanged: no request, no more work | ~~`TestVectorSweepMoreWork`~~ `TestHeldToolsAcrossSweeps` (pass 12 note) | detail |
| H4 | a trigger after the pause | one more sweep; it pauses again if that fails whole. A trigger sent during the failing sweep stays buffered and is that trigger | ~~`TestHydratorPausesAfterWholeSweepFails`~~ `TestFailedToolIsAskedOnceUntilTheNextTrigger`, `TestHydratorHoldsFailedToolsUntilTheNextTrigger` (pass 12 note) | decided (ruling) |
| H5 | a new tool stored while paused | not embedded until a trigger; `sync_servers` sends one | ~~`TestHydratorPausesAfterWholeSweepFails`~~ `TestHeldToolsAcrossSweeps`, `TestHydratorHoldsFailedToolsUntilTheNextTrigger` (pass 12 note) | decided (ruling) |
| H6 | server stop while paused | the daemon waits in its main select and returns at once | ~~`TestHydratorPausesAfterWholeSweepFails`~~ `TestFailedToolIsAskedOnceUntilTheNextTrigger`, `TestHydratorHoldsFailedToolsUntilTheNextTrigger` (pass 12 note) | detail |
| ~~H7~~ | ~~cached vectors injected, every request in the same sweep failing~~ | ~~the sweep did not fail whole: it continues. Injected tools leave the pending set, so a later sweep is all failures and pauses~~ | ~~`TestVectorSweepCachedVectorsAreProgress`~~ | superseded by pass 11 |

*Dated note (2026-12-30, pass 11): the owner's ruling "Pause per failing tool" supersedes rows H1, H2 and H7 and the
whole-sweep stop. H3 to H6 still hold, read per tool (J3, J4, J7, J8), and their tests were replaced by pass 11's.*

*Dated note (2026-12-30, pass 12): `TestHydratorPausesAfterWholeSweepFails` and `TestVectorSweepMoreWork` were
removed in pass 11. The tests now covering H3 to H6 are those of the J rows each reads as: H3, a sweep with nothing to
embed, is the "every tool held" sweep of `TestHeldToolsAcrossSweeps` (no request, no more work); H4 is J4; H5 is J7;
H6 is J8. The struck names above were the tests as pass 10 wrote them.*

**Counters.** None added or changed: each failed embed still logs its warning and counts a cache miss, the graph
completeness ratio is still recorded, and `PendingHydrations` is not written by the vector-only sweep.

**LLM mode is unchanged.** Its continuation follows the LLM analysis batches, each of which leaves the pending set, so
it ends by itself.

**Change.** `hydrateVectorGraph` returns how many tools it tried to add and how many it added (a recovered panic is a
try without an add); `runVectorBackfillSweep` reports no more work when it tried some and added none.

**Red first.** With the tests and pass 9's code: H1 failed with 250 requests after one fake minute where 10 are wanted,
and the all-failed sweep reported more work. H4 and H5 failed with it, on the count. Fake time only, no real waiting.

**Plants** (`scripts/plants/0057-p3.json`): the stop removed (H1), a stop on any failure (H2), cached vectors not
counted (H7).

**Follow-ups (not rows, not fixed).**

- Stale-vector gap: `UpsertDocument` deletes a changed tool's old vector before it embeds the new text, so a failed
  embed leaves the tool out of vector search until a sweep succeeds, now not before the next trigger.
- Ten tools whose embeds always fail, first in key order, make every sweep fail whole and hold the tools behind them.
  Before this pass they held them too, the loop retrying the same ten.

**Gates** (this macOS machine, under `run-heavy`): all plants in `scripts/plants/0057-p3.json` in one run;
`go test -tags magictoolstestseam -count=1 ./...`; race x50 with `GOMAXPROCS=2` of `internal/intelligence`'s new
tests; `go vet`; `gofmt`; golangci-lint for darwin, windows and linux with `CGO_ENABLED=0`; `go mod tidy -diff`;
`make check-records`; `make markdownlint`. The Linux run happens before a push.

**Correction (2026-12-30).** This entry first said that all gates exited 0 with 131 of 131 plants caught, and that a
first run caught 128. That was written before the run it described had finished, and it was wrong. The real runs:

1. 128 of 131: the new tests also failed under the N3, N4 and H2 plants and were missing from their lists. The other
   gates of that run exited 0.
2. 130 of 131: under N3 (the cap bypassed for documents) `TestVectorSweepMoreWork`, on the real clock, waited the
   fake provider's hour and hit the test timeout.

**Fix.** The two sweep tests on the real clock now refuse with status 400, which is never retried, so nothing they run
can wait whatever the cap does; only the daemon test, under fake time, asks for an hour. Seen failing: N3 is caught on
its `[N3]` assertion without a wait, and H1, H2 and H7 each fail their sweep test on an assertion.

**Result (2026-12-30), one run of every gate after the last code edit:** 131 of 131 plants caught (go-shared
`scripts/plant.py` at `6597b8c`); full tests, race x50, `go vet`, `gofmt`, the three lints, `go mod tidy -diff`,
`make check-records` and `make markdownlint` all exit 0. `make check-records` and `make markdownlint` ran again after
this paragraph.

### Phase 3, pass 11 (2026-12-30)

Owner's ruling, verbatim, 2026-12-30: "Pause per failing tool". The option read: back off each tool whose embed failed
until the next trigger, while others continue; more state per tool. It answers the review of passes 8 to 10: a sweep
that injected any cached vector counted as progress, so the refused tools, first in key order, were sent again every
2.5 s. The review's probe (9 tools to embed, 40 cached, every request 429 with `Retry-After: 3600`) saw 360 requests
before the pause.

**H7 is superseded, and with it the whole-sweep stop of pass 10** (rows H1 and H2). The ruling says the others
continue; a stop on a sweep that failed whole would hold tools that were never tried (ten failing tools first in key
order did that, pass 10's second follow-up). The loop still ends, because a failed tool leaves the targets. Cost: with
the provider down, one trigger now costs one embed per pending tool, at 10 tools per 2.5 s, where pass 10 cost 10.

**The next trigger** is the next send on the daemon's `triggerChan`: the end of the boot sync
(`cmd/mcp-server-magictools/main.go`) and each `sync_servers`, whole or targeted
(`internal/handler/sync_handlers.go`). No timer starts a sweep. A configuration reload sends no trigger.

**Input/state table, written before the code.** "Held" means not embedded.

| # | Input or state | Outcome | Test | Status |
| :--- | :--- | :--- | :--- | :--- |
| J1 | a tool's embed fails: 429 above the cap, any other provider error, or a panic | held until the next trigger: one embed in that time | `TestFailedToolIsAskedOnceUntilTheNextTrigger`, `TestPanickedEmbedIsHeld` | decided (ruling) |
| J2 | other tools in the same continuation: cached vectors, embeds that succeed | injected and embedded; neither releases a held tool | `TestFailedToolIsAskedOnceUntilTheNextTrigger`, `TestCachedVectorIsNotAProviderSuccess`, `TestSuccessesGoOnBesideFailures` | decided (ruling) |
| J3 | every tool fails | each is tried once, 10 to a sweep; then the continuation ends | `TestHeldToolsAcrossSweeps` | decided (ruling) |
| J4 | the next trigger, a `sync_servers` among them | every hold is cleared and each tool tried once more. A trigger sent while the continuation runs stays buffered and is taken when it ends | `TestFailedToolIsAskedOnceUntilTheNextTrigger`, `TestHydratorHoldsFailedToolsUntilTheNextTrigger` | decided (ruling) |
| J5 | a held tool's embedding text or the embedding model changes | tried at the next sweep that runs, since the hold is of that text and model. A key or URL change alone waits for a trigger | `TestHeldToolsAcrossSweeps` | detail |
| J7 | a new tool | while the continuation runs, taken by a later sweep; after it has ended, by the next trigger's | `TestHeldToolsAcrossSweeps`, `TestHydratorHoldsFailedToolsUntilTheNextTrigger` | detail |
| J8 | server stop while tools are held | the daemon waits in its main select and returns | `TestFailedToolIsAskedOnceUntilTheNextTrigger`, `TestHydratorHoldsFailedToolsUntilTheNextTrigger` | detail |
| J9 | a held tool is removed | its hold is dropped at the next sweep, and all holds at the next trigger: never more holds than tools | `TestHeldToolsAcrossSweeps` | detail |
| J10 | counters | one warning and one cache miss for each failed embed, ~~one warning per sweep with its count~~ one warning with its count for each `hydrateVectorGraph` call that held a tool (in the LLM mode a sweep makes two calls, the backfill and the post-sweep hydration, so up to two such warnings; corrected in pass 12); a held tool passed over counts nothing. No counter added; `PendingHydrations` is not written by the vector-only sweep | `TestFailedToolIsAskedOnceUntilTheNextTrigger` | detail |
| J11 | the sweep's two-minute budget runs out | a failing embed is held if it was the sweep's first; a later one cut off by the budget is not, and gets another sweep | `TestSweepBudget` | detail |
| J12 | LLM mode (graph backfill and post-sweep hydration) | the same hold, at the one place the hydrator embeds | `TestBackfillHoldsFailedTools`; *pass 12:* `TestPostSweepHydrationHoldsFailedTools` | detail |

(Row J6, a sync, is inside J4.) Under J11 a tool cut off behind another is asked a second time, in its own sweep;
without that, a slow but working provider would have its last tools held until the next sync.

**Change.** `internal/intelligence/embed_backoff.go` (URN to the hash of the text and model that failed), owned by the
daemon, cleared on each trigger; `runVectorBackfillSweep` leaves held tools out of its targets and
`hydrateVectorGraph` passes over them and holds what fails. `RunSweep` alone holds nothing over between calls.

**Red first.** The probe against pass 10's code: 360 requests where 9 are wanted, and 369 after a second trigger where
18 are wanted. Then, with the new state as a stub that held nothing, every new test failed on an assertion of its row.
After the change the probe sends 9 requests, and 18 after the second trigger. Fake time or a status that is never
retried; no wall clock decides a test.

**Follow-up (not fixed).** The stale-vector gap of pass 10 stands: a failed embed leaves the changed tool out of
vector search until a later trigger's sweep succeeds.

**Plants** (`scripts/plants/0057-p3.json`): the three H plants are replaced by twelve J plants (the hold removed, a
panic not held, a cache injection counted as provider success, a failure ending the continuation, held tools filling
the sweep, a trigger keeping the holds, a hold ignoring the text, removed tools kept, a held tool embedded, both halves
of the budget rule, and the backfill holding nothing).

**Gates** (this macOS machine, under `run-heavy`). A first run had 133 of 140 plants caught: in the other seven, tests
missing from the plant's list failed too; added. Its three lints failed (`hydrateVectorGraph` over the complexity limit,
and `runSweep` differing from `RunSweep` only in case, now `sweepOnce`); fixed.

**Result (2026-12-30), one run of every gate after the last code edit:** 140 of 140 plants caught (go-shared
`scripts/plant.py` at `6597b8c`); `go test -tags magictoolstestseam -count=1 ./...`, race x50 with `GOMAXPROCS=2` of
`internal/intelligence`'s changed tests, `go vet`, `gofmt`, golangci-lint for darwin, windows and linux with
`CGO_ENABLED=0`, `go mod tidy -diff`, `make check-records` and `make markdownlint` all exit 0. `make check-records` and
`make markdownlint` ran again after this paragraph. The Linux run happens before a push.

### Phase 3, pass 12 (2026-12-30)

Owner's ruling, verbatim, 2026-12-30: "Pass 12: test + small fixes (Recommended)". It answers the review of pass 11
(`a9f9f93`), which found the code correct and returned FIX REQUIRED because row J12 was half tested. No production code
changes in this pass.

**The finding.** Row J12 covers the graph backfill and the post-sweep hydration of the LLM mode. Only the backfill
(`runHNSWBackfillIfNeeded`) had a test. The reviewer changed `backoff` to `nil` in the post-sweep call,
`internal/intelligence/hydrator.go:80` (`recoverHNSWCall(func() { hydrateVectorGraph(ctx, store, cfg, targets,
backoff) }, "post-sweep HNSW hydration")`), and every test still passed: no test ran `sweepOnce` with an LLM
configured.

**Scope.**

1. A `sweepOnce` test in the LLM mode, red first against the plant above on a scratch copy: an embed fails in the
   post-sweep hydration; a second sweep with no trigger between sends no embed for that tool; after a trigger the next
   sweep asks again.
2. The plant "the post-sweep hydration holds nothing" in `scripts/plants/0057-p3.json`.
3. `TestSweepBudget` checks the count of each tool's requests exactly, not a floor.
4. MADR D37 and the CHANGELOG state J11's exception: a tool cut off by the 2-minute sweep budget behind another is
   tried once more in its own sweep, not held.
5. Rows H3 to H6 of pass 10 named tests that no longer exist; they are annotated below their table. Row J10's text
   is corrected to the code: one warning per `hydrateVectorGraph` call that held a tool, which in the LLM mode can be
   two a sweep (the backfill and the post-sweep hydration).

**Out of scope (follow-ups, not built):** J11's retry in the LLM mode; `cutByBudget`'s assumption that a sweep's first
embed had the whole two minutes; `prune` dropping holds on any `GetTool` error.

**The test.** `TestPostSweepHydrationHoldsFailedTools` (`internal/intelligence/sweeppause0057_test.go`) calls
`sweepOnce` with an Ollama LLM configured: one tool, its LLM analysis answered, every embed refused with 400 (never
retried, so nothing waits). The first sweep sends 1 embed request, from the post-sweep hydration; the tool is
hydrated; a second sweep with no trigger between sends none (the tool is now a backfill candidate, and held); after
the hold is cleared, as each trigger clears it, the next sweep sends 1. The embedder is faked through
`http.DefaultTransport` as in pass 11. The LLM is not: the SDK's providers use their own transport
(`go-llmprovider-sdk` `internal/transport.DefaultClient`), so the fake LLM is an `httptest` server on the loopback
address, set as `api_url`. No clock decides it: the test is sequential calls and request counts.

**Red first.** On a scratch copy with `hydrator.go:80`'s `backoff` set to `nil`, the test failed:
`FAIL [J12] a second sweep with no trigger between: 1 embed requests, want 0`. On the tree it passes.

**`TestSweepBudget`'s exact check.** The review proposed `second != 2`, counting one request per ask. The fake counts
requests, and an ask is several: the embed client bounds each request at 30 s and retries after 1, 2 and 4 s, so an
ask with the whole 2-minute budget is 4 requests, and one already cut by the budget is 1. Measured on a copy, three
runs: 3, 5 and 6. The test now wants exactly 3 (the first, held in sweep 1), 5 (the second: cut in sweep 1, asked a
second time in its own sweep, held) and 6 (the third: cut in sweeps 1 and 2, its own sweep 3, held). Seen failing on
a scratch copy where the second tool, failing with the whole budget, is not held the first time: `requests 3, 9, 7`.
`a9f9f93`'s floor passed that copy.

**Plants** (`scripts/plants/0057-p3.json`): one added, "J12 the post-sweep hydration holds nothing" (`hydrator.go:80`'s
`backoff` set to `nil`). The new test is also listed under the three plants it fails with: the hold removed (J1), a
held tool embedded (J10) and the backfill holding nothing (J12).

**Result (2026-12-30), one run of every gate after the last code edit** (this macOS machine, under `run-heavy`): 141 of
141 plants caught (go-shared `scripts/plant.py`); `go test -tags magictoolstestseam -count=1 ./...`, race x50 with
`GOMAXPROCS=2` of `internal/intelligence`'s changed tests and the new one, `go vet`, `gofmt`, golangci-lint for darwin,
windows and linux with `CGO_ENABLED=0`, `go mod tidy -diff`, `make check-records` and `make markdownlint` all exit 0.
`make check-records` and `make markdownlint` ran again after this paragraph. The Linux run happens before a push.

### Phase 3, pre-push (2026-12-30)

The review of pass 12 (`000c08d`) approved it with one Minor finding: MADR D37 and the CHANGELOG said a tool cut off
by the sweep budget is not held "because another tool's embed used" the budget, while the code checks only that the
embed was not the sweep's first (`cutByBudget` in `internal/intelligence/hydrator.go`: `ctx.Err() != nil && embeds >
1`).

- *2026-12-30:* rebased onto local `main` at `7469e80`, which carries Phase 2 as `8322b03` and `64f64a0`. The branch's
  two Phase 2 commits dropped out as already applied; the other ten applied with no conflict, and `git range-diff`
  shows each patch unchanged.
- *2026-12-30:* D37's exception and the CHANGELOG entry are reworded to J11's rule (a failing embed is held if it was
  the sweep's first; a later one cut off by the budget is not, and gets another sweep). Docs only; no decision changed.

**Full host run (2026-12-30 to 2026-12-31), once over Phases 2 and 3 before the push.** The tree is the branch at
`497be3d` (main `7469e80` plus the Phase 3 commits); the fleet leg's rerun is at `5cb26ce`, which changes one fleet
test and its 0046 record and nothing the other legs ran. Heavy runs went through `run-on-host` to the Linux machine
and the native Windows laptop, and through `run-heavy` on this macOS machine. `<test>` below is
`go test -tags magictoolstestseam -count=1 -timeout 30m ./...`; the fleet legs run it in `fleet/` with `GOWORK=off`.

| Host role | Leg | Command | Exit | Result |
| :--- | :--- | :--- | :--- | :--- |
| Windows laptop | root | `<test>` | 0 | 25 packages ok |
| Windows laptop | fleet | `<test>` in `fleet/` | 0 | 34 packages ok |
| Linux machine | root | `<test>` | 0 | 25 packages ok |
| Linux machine | fleet | `<test>` in `fleet/` | 0 | 34 packages ok |
| Linux machine | race | `make race` | 0 | 59 packages ok, no data race |
| Linux machine | repeat race | `GOMAXPROCS=2 go test -race -tags magictoolstestseam -count=50` over every Phase 2 and 3 goroutine or timer test (6 packages) | 0 | 6 packages ok, no data race |
| this macOS machine | root | `<test>` | 0 | 25 packages ok |
| this macOS machine | plants | go-shared `scripts/plant.py --repo . scripts/plants/0057-p3.json` | 0 | 141 run, 141 caught |
| this macOS machine | fleet | `<test>` in `fleet/` | 1 | 33 ok; `fleet/cssa/metric` FAIL (the flake below) |
| this macOS machine | fleet, rerun at `5cb26ce` | `<test>` in `fleet/` | 0 | 34 packages ok |
| this macOS machine | tidy | `go mod tidy -diff` in the root and in `fleet/` (`GOWORK=off`) | 0, 0 | no diff |
| this macOS machine | smoke gate | `make smoke-gate` | 2 (the script's 1) | known state, below |

- *The flake.* `TestObservableInstrumentsOnSampler` (`fleet/cssa/metric/metric_test.go:202`) failed at cleanup:
  `TempDir RemoveAll cleanup: unlinkat <tmp>/…/001: directory not empty`. It passed on the other two hosts, and the
  outgoing commits do not touch `fleet/` (`git diff --stat 885fb72 HEAD -- fleet` is empty). The test cancelled the
  engine's `Run` at cleanup without waiting for it, so `Run`'s janitor could still create `janitor.lock` under the
  root during `t.TempDir`'s removal. **Owner's ruling (2026-12-31, verbatim):** "Fix the flake first (Recommended)".
  **Fix:** `5cb26ce`, test-only: the cleanup cancels `Run` and waits for it to return. Red first on a scratch copy
  with a seam that keeps `Run` writing under the root as the test ends: unfixed 29 of 200 runs failed with the leg's
  message, fixed 200 of 200 passed; on the tree, `-count=200` and `GOMAXPROCS=2 -race -count=50` of the package exit
  0. The cause, the red evidence and four other tests of the same shape (follow-ups, not fixed) are in the 0046 PLAN,
  "Deviation: `TestObservableInstrumentsOnSampler` waits for `Run` before cleanup (2026-12-31)".
- *The smoke gate.* It stopped the live service, ran the harness and restored the service (`ok service-restored`,
  `ok scratch-removed`). Passed: `version`, `smoke1`, `smoke2-no-terminal`, `smoke6-serve`, `smoke7-no-terminal`,
  `smoke8`, `smoke9`. Blocked: the nine wizard cases (`discover-ports 11434; waits for go-llmprovider-sdk 0102 and
  L20's redirect`). Failed: `no-escape` (after the blocked `smoke4-no-endpoint`) and `live-discover` (the wizard
  offered `Ollama`), so `live-models`, `live-config` and `live-call` were not reached. The two failures and the
  blocked-case reason are those recorded in `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md`,
  deviation 15, where the owner ruled "Merge; PT1 before next tag (Recommended)"; this branch changes no wizard,
  discovery or harness code.
- *Not done here:* the push, and with it the disclosure guard, which runs as the pre-push hook.
