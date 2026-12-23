---
status: proposed
date: 2026-12-20
associated-madr: "0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md"
---

# Plan: remove the execute_pipeline DAG orchestration

Associated MADR: [0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md](0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md) (the 2026-12-20 revision). Row ids D1–D26 are that record's.

**Nothing in this plan runs until** (a) 0056 is `accepted`, (b) the owner has ruled the one open row (D26/O10, sequencing), and (c) the owner says `proceed` (repo convention: a PLAN is never self-activating). D8 (the `PROXY-M2` deletion) is written as decided; the owner's veto window is MADR acceptance. If D8 is flipped to the verb-list option, Phase 2 step 6 changes shape and nothing else does.

Grounding: every claim below about the current tree was read or grep-verified on 2026-12-20 (see the MADR's consulted line). The 0050 census numbers are quoted, not re-derived; where this plan depends on them it says so. Line numbers drift; locate by symbol, not by line.

## Grounding Reference

The grounding is the "Grounding:" paragraph above, and the MADR's consulted line and its "Slice acceptance: D18" table. A fuller reference list is to be written when 0056 is reviewed (2026-12-22).

## Prerequisites

The gating paragraph above ("Nothing in this plan runs until") and Phase 0 state the prerequisites, with one exception: the D18 slice below, which the owner approved on 2026-12-22. A separate list is to be written when 0056 is reviewed (2026-12-22).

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

0.1 Confirm sequencing (O10). Default assumed: this work lands **after** 0048 Phase 0 and 0045 are merged and green on `main`. Phase 0 records the check (`git log --oneline main` for the 0048/0045 completion commits, CI status). If the owner ruled otherwise, the order of this plan's phases is unchanged; only the start date is.
0.2 Branch `remove/execute-pipeline-dag` from `main`. Never work on `main` directly. Do not stage the owner's in-flight 0044/0046 files.
0.3 Record the baseline: (a) `go build ./...`; (b) `go test ./...` — full pass/fail counts; (c) `python3 scripts/check_records.py --check`; (d) inventory count from `internal/handler/inventory.go` (expect 18 tools, 1 prompt); (e) `go version` (expect go1.27.5, `go.mod` floor).
0.4 Capture the v7→v8 rebuild fixture: with a scratch build of the **current** binary and a scratch data dir (`MAGICTOOLS_HOME` or equivalent from `config`), create the index, shut down, then copy the index directory to a scratch location `baseline-bleve-v7/`. The PLAN does not depend on its format; Phase 5 uses it for the rebuild check. Delete it when done; it is never committed.
0.5 Snapshot the dashboard render: a golden of `renderPipelineOpt` output and of the current tab 3 (before deletion) for comparison after Phase 4.
0.6 Confirm the tree is otherwise clean of unrelated edits (`git status` — the 0044/0046 files must remain untouched and unstaged).

**Exit:** branch ready, baseline recorded in the execution record (appendix), no product files modified.

## Phase 1 — Tier 1: delete the executor (D1)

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
internal/handler/pipeline_session_testseam.go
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
internal/intelligence/hydrator_recall_helpers.go
internal/intelligence/hydrator_recall_helpers_test.go
```

1.2 Fix compile fallout — only call sites of the deleted package/files. Expected fallout sites (from the D-table): `internal/handler/handlers.go` (struct fields `pipelineSessions`, `pipelineSessionsOnce`, `pipelineInstanceNonce`, `pipelineTestCountStep`, `pipelineTestInjectStage` and their init), `internal/handler/constants.go` (pipeline-only constants: `toolExecutePipeline`, `toolValidatePipelineStep`, `toolGenerateAuditReport`, the `urn*` orchestration URNs, `role*` consts it uses, `outcomeDAGState`), `internal/handler/inventory.go` (the four tool entries), `cmd/mcp-server-magictools/main.go` (the `RegisterPipelineTools`/`RegisterPrompts` calls and the `activePipelineEnabled`/`checkPipelineServers` wiring), `internal/handler/prompts.go` (whole file — `pipeline-start` is the only prompt), `internal/handler/proxy_handlers.go` (`MUTATOR timeout escalation` log), `internal/handler/proxy_service_timeout.go` (MUTATOR branch), `internal/handler/align_tools_helpers.go` (`Role` leg), `internal/handler/audit_report_helpers.go`, `internal/handler/generate_audit_report.go`, `internal/handler/execute_pipeline_*.go` remnants, `internal/telemetry/dag_metrics.go` + `dag_metrics_test.go`, `internal/db/badger.go` (see Phase 2/3), `internal/intelligence/hydrator.go` (the `mineServerRecallPatterns` call), `internal/intelligence/hydrator_sweep_helpers.go` (the static `execute_pipeline` seed entry only), `internal/intelligence/constants.go` (`toolStageExecutePipeline`, `toolStageGenerateAudit`, `tagOutcome*`, `serverBrainstorm`, `serverGoModernizer` — intelligence-local only), `internal/db/index.go` (comment mentions).

1.3 Phase-1 exit: `go build ./...` and `go vet ./...` clean; `go test ./internal/...` compiles (tests referencing deleted identifiers still fail — that is Phase 2/3's job, but the list of failing packages must exactly match the inventory in Phase 2/3 steps; any other failing package means an unlisted call site — stop and fix or re-plan).

1.4 Commit 1: "refactor: delete the execute_pipeline DAG engine and its tests (0056 D1, D2, D3)". No pushes without owner instruction.

## Phase 2 — Tier 2: proxy-path entanglement and the index

2.1 **Bleve v8 (D4, D20).** `internal/db/index.go`: set `bleveSchemaVersion = "v8"`; delete the `requires`/`triggers`/`role` keyword mappings and their comments; delete `intent_cache` document mapping and `intentCacheType` wiring; narrow `pruneSyntheticDocs` to `hfsc_trace` only; drop the `maxSyntheticDocsPerType` dual-type comment; delete `buildDAGDiscoveryQueries` and its three call sites (the `role`/`requires`/`triggers` boost legs at `index_query.go`); keep `roleTagStripperIndex` (D21). Delete/rewrite `internal/db/index_synthetic_test.go` (delete), adjust `e5_test.go` (rewrite `TestPruneSyntheticDocs_CapsGrowth` to cover `hfsc_trace` only; delete `TestPruneSynergyWeights_CapsCount`).
2.2 **DAG tracker removal (D6, D16 snapshot side).** Delete `internal/telemetry/dag_metrics.go` + test; strip `GlobalDAGTracker` calls at `proxy_handlers.go` (two sites), `proxy_pipeline_helpers.go` (MISS/HIT/size/fault sites), `proxy_pipeline_helpers.go` dispatch-failure tail; delete `"dag_status"` from `internal/client/snapshot_helpers.go`.
2.3 **Mutation mandate removal (D7).** In `proxy_pipeline_helpers.go`: delete `responseContainsMutationRequired`, `proxyHandleMutationMandate`, the call site in `proxy_handlers.go`, and the two `urn*` usages therein; delete `outcomeDAGState` from `constants.go`. Add `TestMutationRequiredPassthrough`: proxied response containing `{"mutation_required": true}` reaches the caller unmodified, and no recall write occurs (assert via a fake `sourceRecall` executor — if the proxy executor seam is awkward, assert on the absence of the code path by construction + the unit test on `responseContainsMutationRequired`'s absence; do not fake the whole proxy for this).
2.4 **PROXY-M2 removal (D8).** `proxy_service.go`: delete `failClosedForMutator`; the three call sites become `slog.Warn(...); return nil` (validation returns nil = proceed unvalidated, exactly today's read-only behavior). Delete the call-site `roleMutator` references. Update `TestValidateArguments*` if any test names the mutator branch (grep `failClosedForMutator`, `MUTATOR` in `*_test.go`).
2.5 **Timeout escalation (D9).** `proxy_service_timeout.go`: delete the MUTATOR branch and `roleMutator` import if now unused; keep default 120 s / explicit `timeout_secs`. Rename the file-level comment if it references MUTATOR.
2.6 **align_tools `Role` leg (D10).** `align_tools_helpers.go`: `alignIsMutativeTool` keeps the verb list only.
2.7 **Record fields (D13).** `internal/db/badger.go`: remove `Role`, `Phase`, `Requires`, `Triggers`, `InputContract`, `OutputContract`, `DependsOn` from the record struct and their comments; `internal/db/index.go` comments; add/adjust a round-trip test with a legacy JSON fixture containing the dropped keys → they are ignored on read.
2.8 **Domain visibility (D14).** Delete `DomainPipelineOrchestration` (`badger.go`), its `index.go` case, `domain_visibility.go` case, and the corresponding rows in `domain_visibility_test.go` / `search_domain_test.go`.
2.9 **Taxonomy (D11, D15).** Delete `internal/client/pipeline_taxonomy.go` and its call in `sync_save_helpers.go`; the `hydrateRoleAndPhase` reference, its import, and the now-unused `phase` plumbing.
2.10 **File rename (D19).** `git mv internal/handler/proxy_pipeline_helpers.go internal/handler/proxy_dispatch_helpers.go`; update any doc references; keep package `handler`.
2.11 **Commits 2 and 3** (split for bisect): Commit 2 = 2.1 + 2.7 + 2.8 (storage/index), Commit 3 = 2.2–2.6, 2.9, 2.10 (proxy path). Each independently builds.

## Phase 3 — Tier 3: learned-feedback removal (D12)

3.1 `internal/intelligence/self_correct.go`: delete `NormalizeIntent` (check callers — `IntentToolHash` only), `IntentToolHash`, `RecordIntentOutcome`, `GetIntentToolScore`, `RecordFailureAnchor`, `CheckFailureProximity`, `CheckFailureProximityBatch`, `PruneFailureAnchors`, `isToolPruned`, `FailureAnchorPrefix`. Keep `ExtractPRFTerms`, `ComputeResultOverlap`, `tokenize`, `ClassifyError`. Retitle the file comment to describe PRF/classification only.
3.2 `internal/intelligence/self_correct_test.go` / `self_correct_extra_test.go`: delete the intent-score, anchor, and proximity tests; keep PRF/tokenize/overlap/ClassifyError tests. Add nothing new here.
3.3 `internal/handler/align_tools_resolve_helpers.go`: delete the `CheckFailureProximityBatch` penalty block and its variable; the surrounding rerank logic stands alone.
3.4 `internal/db/badger.go`: delete `SynergySuccess`/`SynergyPenalty` fields, `synergyCounterOrNew` (and its home in `io_helpers.go`), `RecordSynergy`, `GetSynergy`, `PruneSynergyWeights`, `evictSynergyWeightsBeyondCap`, `maxSynergyHashes`, `seedSynergyWeights` and its call at `badger.go:558`, and the synergy seeding comment. `internal/db/gc_helpers.go`: delete `pruneSynergyOnGCTick` and its call. `internal/db/store_close_*_test.go` and `badger_extra_test.go`: replace `RecordSynergy` as a generic blocking write with another store call of equivalent async semantics (e.g. `RecordToolError`), keeping what those tests actually exercise (close-gate ordering). `e5_test.go` done in 2.1.
3.5 `internal/vector/store.go`: delete `SearchFailureAnchors`, `notFailureAnchor`, `FailureAnchorPrefix`, and the `|| strings.HasPrefix(key, FailureAnchorPrefix)` carve-out in the GC reconciliation (`validKeys` stands alone). SearchWithScores no longer needs the anchor filter reference. `internal/vector/store_e_test.go`: delete anchor tests; keep the rest.
3.6 Verification: `grep -ri "synergy\|failureanchor\|FailureAnchor\|IntentToolScore\|RecordIntentOutcome\|PruneSynergy" --include=*.go .` returns nothing outside docs.
3.7 Commit 4: "refactor: remove the learned feedback loop (synergy store, failure anchors) (0056 D12)".

## Phase 4 — Tier 4: surfaces, inventory, docs

4.1 **Inventory and prompts (D2, D3, D22).** `inventory.go`: remove the four tool entries. `prompts.go`: delete. `main.go`: delete `RegisterPrompts` call and `activePipelineEnabled`/`checkPipelineServers`/`pipelineTestCountStep` if they reference deleted symbols (they gate pipeline tools only — verify each; `activePipelineEnabled` also gates nothing else). `internal/handler/constants.go`: `toolExecutePipeline` etc. if not already removed in Phase 1. `internal/handler/list_tools_handler.go` and friends: any literal tool-count strings updated (grep `18 native`).
4.2 **Tests referencing the four tools / pipeline**: edit, don't blanket-delete:
`coverage_test.go`, `list_tools_register_test.go`, `register_inventory_lock_test.go`, `inventory_titles_test.go`, `inventory_annotations_test.go`, `schema_refresh_phase2_test.go` (comment), `list_tools_handler.go` comments, `hydrator_sweep_helpers_test.go` / `hydrator_sweep_extra_test.go` / `hydrator_extra_test.go` (drop the `execute_pipeline` static-seed case and its `SyntheticIntents` expectation *only if* it is the static-seed case; `ToolRecord.SyntheticIntents` stays), `golden`/`testdata` files mentioning the four tools if any (`grep -rn "execute_pipeline" testdata/`).
4.3 **Dashboard (D16).** `cmd/mcp-server-magictools/dashboard_views_mid.go`: tab 3 keeps `renderPipelineOpt`; delete `renderExecutionCascade`, `renderPayloadInspector`, `renderStructuralEntropy`, `renderSelfHealing` and their call sites; update header comment; keep `buildOrchestrationTab` (optionally rename to `buildOptimizationTab` — rename only if no test or string elsewhere references the old name; `dashboard_views_extra_test.go` references it — update together). Remove `"dag_status"` consumer path entirely (done in 2.2 for the producer).
4.4 ~~**fleet/recall (D18).** `git rm -r fleet/recall/`;~~ *Carried out ahead of this phase by the "D18 slice" (deviation 1, 2026-12-22); skip.* ~~nothing else references it (verified: no imports outside `fleet/recall/`). `fleet/go.mod`/`go.sum` unchanged (it is one module; removing a package changes nothing). Confirm with `go build ./...` and `go test ./...` inside `fleet/`.~~
4.5 **Config templates & docs (D24, D23).** `internal/config/templates.go`: remove the `[ROLE: MUTATOR]` example block and the "composing DAG pipelines" phrasing. Docs: `README.md` (drop the DAG pipeline feature line and the `pipeline_disabled` note; fix counts), `CLAUDE.md` (line ~59 tool list), `docs/guides/mcp-tools.md` (delete the Pipeline tools section and the prompt section; retarget the counts), `getting-started.md` ("18 native tools, one pipeline-start prompt" → "14 native tools, no prompts"; drop the `pipeline_disabled` section), `repository-assessment.md`, `dashboard-and-observability.md` (tab 3 description), `configuration.md` if it mentions `MCP_GO_BIN_PATH`/`pipeline-start`. `Makefile` comment re pipeline test seams. Historical records untouched.
4.6 **Inventory-lock and registration tests recalibrated**; `go test ./...` fully green including `-count=1` on the handler and intelligence packages.
4.7 Commit 5: "feat!: drop the pipeline tools, prompt, and dashboard DAG panel; delete fleet/recall (0056 D2, D3, D16, D18, D23, D24)". Note the `!` is honest: it is a breaking change to the MCP surface.

## Phase 5 — Verification

5.1 `go build ./...`; `go vet ./...`; `go test ./... -count=1`; `golangci-lint run` if the repo config exists (check `.golangci.yml`).
5.2 Cross-compile: `GOOS=windows GOARCH=amd64 go build ./...` and darwin/arm64; CI on the PR covers the Windows test run — wait for it before merge; locally run the full suite on this Mac plus, if reachable via the `available-dev-hosts` skill, one Linux host (`owner` running the skill is optional to the PR; required before merge per house practice).
5.3 **Bleve upgrade proof.** Using the `baseline-bleve-v7/` copy from 0.4: start the built binary against it, confirm the startup log reports an index rebuild from v7 to v8, confirm tool documents survive (search returns the same top-k for a fixed query pre/post rebuild), and confirm `.schema_version` now reads `v8`. Attach the log excerpt to the execution record.
5.4 Inventory assertions: tool count 14; zero prompts; `git grep -n -i -E "execute_pipeline|validate_pipeline_step|cross_server_quality_gate|generate_audit_report|pipeline-start"` empty outside `docs/decisions/` and `docs/reports/`.
5.5 `git grep -n -i -E "GlobalDAGTracker|FailureAnchor|RecordSynergy|GetSynergy|IntentToolScore|IndexSyntheticIntent|SearchSyntheticIntents|failClosedForMutator|roleMutator|mutation_required"` returns nothing (outside docs). Any hit fails the phase.
5.6 Dashboard: run the binary with a scratch config; render tab 3; confirm only the Squeeze/HFSC/CSSA cards appear; `dashboard_views_extra_test.go` green.
5.7 Smoke the proxy: `scripts/magictools_smoke/` (or the documented smoke path) for gate, proxy call, and dispatch failure path; confirm the token-budget breaker still trips; confirm no `dag_status` in the snapshot JSON.
5.8 `python3 scripts/check_records.py --check` green; `docs/README.md` row updated for this PLAN and the 0056 MADR status flipped to `implemented` with a dated note.
5.9 Commit 6 (if any): docs/status only. Then stop and report; pushing/merging is the owner's call.

## Rollback

- Before merge: delete the branch; `main` untouched. The Bleve rebuild happened in the scratch copy, not in anyone's live index.
- After merge but before any downstream restart: `git revert` the merge commit; note that the rebuild to v8 is one-way in practice (revert triggers a v7 rebuild next boot — works, costs one reindex, loses nothing persistent).
- Data safety: deleting code loses no user data; `pipeline-session:*` keys linger harmlessly (D17); Bleve is derived and self-rebuilds.

## Completion Criteria

The exit of each phase, and Phase 5's verification steps 5.1 to 5.9, are the criteria. A consolidated list is to be written when 0056 is reviewed (2026-12-22).

## Risks and mitigations

| Risk | Mitigation |
| :--- | :--- |
| A call site hides behind a string literal (e.g. `"execute_pipeline"` in config or dashboard text) | 5.4/5.5 grep gates; Phase 1.3 forces any missed compile site out immediately |
| Bleve rebuild fails on a production-sized index | 5.3 proves it on a copy; the rebuild path is the existing `.schema_version` mechanism, already exercised in production upgrades |
| Inventory lock test churn masks a real regression | recalibrated counts reviewed in diff, not blindly accepted |
| `store_close_*_test.go` semantics drift when swapping `RecordSynergy` | keep the asserted close-gate behavior identical; only the stimulus changes |
| Sequencing collision with 0048/0045 | Phase 0 gate; if they move, rebase before starting |
| Owner vetoes D8 mid-execution | only Phase 2 step 2.4 and one test change; the rest of the plan is independent of it |

## Order of execution

0 → 1 → 2 → 3 → 4 → 5 → 6, with 2 and 3 swappable. Commits land on the branch per phase; nothing is pushed without the owner's instruction; merge only after CI green and owner approval.

## Execution record

(To be appended during execution: baseline outputs, commit hashes, the Bleve v8 rebuild log, cross-host results, and the final `git grep` evidence.)

### Deviations

1. *2026-12-22.* **D18 is split out and built first.** Found: `fleet/recall` `TestClose` fails under the CI fault scan at HEAD (reported in the 0046 execution record, deviation 4), and the package has no importer. Decision (owner, 2026-12-22): "I think I do not want to migrate /fleet/recall i want to do away with it", then "Delete it now as a slice of 0056 (Recommended)". Effect: the phase "D18 slice: delete fleet/recall" is added above and runs before everything else; step 4.4 is struck from Phase 4 by that slice; the rest of 0056 stays `proposed`. Added to scope beyond 4.4: the consumer-smoke, boundary-test and plants references, `fleet/doc.go`, `docs/architecture.md` and the CHANGELOG entry, none of which 4.4 named. ~~4.4 "`fleet/go.mod`/`go.sum` unchanged"~~ is confirmed by `go mod tidy -diff`, not assumed. The commit message of Phase 4's Commit 5 drops "delete fleet/recall" and "D18".
