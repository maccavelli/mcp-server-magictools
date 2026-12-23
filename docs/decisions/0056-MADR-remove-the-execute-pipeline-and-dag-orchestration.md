---
status: proposed
date: 2026-12-20
decision-makers: repository owner
consulted: "0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md (read in full; its census and file:line map re-grounded against this tree on 2026-12-20); a full-tree sweep on 2026-12-20 (`grep -ri 'pipeline|dag|mutator|mutation|synergy|failure.anchor|synthetic.intent' --include=*.go` plus every doc/CI/config reference) which found one cluster 0050 did not cover — the learned intent→tool feedback loop (see H1–H6); PROXY-M2's dataflow read end-to-end at internal/handler/proxy_service.go:96-141, internal/handler/proxy_service_timeout.go, internal/handler/align_tools_helpers.go:68-91 and internal/handler/align_tools_resolve_helpers.go:230-245; the dashboard tab at cmd/mcp-server-magictools/dashboard_views_mid.go:12-160; the snapshot writer at internal/client/snapshot_helpers.go:70-90. Working tree carries the in-flight 0044/0046 changes; this record does not touch them"
informed: "0053, which is written to be order-tolerant against this removal; 0044, 0045, 0048 in flight; mcp-server-recall is not changed by this record; fleet/recall is deleted by this record (D12)"
---

# Remove the execute_pipeline DAG orchestration and the pipeline toolset

## Context and Problem Statement

The owner directed that the `execute_pipeline` machinery — the DAG-composing `execute_pipeline` tool, its siblings (`validate_pipeline_step`, `cross_server_quality_gate`, `generate_audit_report`), and the DAG functionality they stand on — be removed from this repository. The standing direction, recorded in 0050-REPORT, is “gone gone”: the DAG scoring, the DAG telemetry tracker, the DAG feedback loop, and the DAG-aware index fields are all in scope, not just the four tools. 0050 measured the removal and enumerated its entanglements; this record decides it, and extends it where a full-tree sweep found further machinery that exists only to serve the pipeline.

The removal has four tiers:

- **Tier 1 — the dedicated core (0050 §2).** ~8,100 lines across 37 files, plus ~2,700 test lines: `internal/dag/`, the executor, session store, `pipeline_tools.go`, `pipeline_session.go`, the gate, the swarm compose, `go_binary.go`, `pipeline_id.go`, and their tests.
- **Tier 2 — the proxy-path entanglement (0050 §4).** The DAG tracker calls, the mutation-mandate block in `proxy_pipeline_helpers.go`, the `MUTATOR` branches in the proxy path and in `align_tools`, the `PROXY-M2` fail-closed predicate, the Bleve `role`/`requires`/`triggers` mapping and the `intent_cache` type.
- **Tier 3 — the learned-feedback cluster (found 2026-12-20, not in 0050).** The intent→tool synergy store, the failure-anchor vector path, and the DAG feedback loop are one machine: they exist to re-rank and re-route calls toward what a previous pipeline run found useful. No consumer survives Tier 1.
- **Tier 4 — surfaces and docs.** Four MCP tools, the `pipeline-start` prompt, inventory, dashboard tab 3's DAG panels, config templates, README/guides/CLAUDE.md, the `fleet/recall` client (owner direction, 2026-12-20).

What this record does **not** decide or touch:

- The recall integration as a whole: `primeFromRecall`, the five-minute telemetry heartbeat, the boot diagnostic snapshot, and the dashboard `get_metrics` poll (which reads via the orchestrator session, not mcplib) all survive. The DAG feedback loop is the only recall-reading code deleted.
- The proxy path itself: ring-buffer targeting, dispatch failure recording, the token-budget circuit breaker, dispatch tracing, `align_tools` search/rerank, and HFSC/CSSA observability all survive.
- The `triggerKeywordPipeline` steering keyword ("pipeline" → glab) and all `pipeline` mentions that name the generic concept (stdio pipelines, sync pipelines, CI nouns in docs) — none of these are pipeline machinery.

## Decision Drivers

- The owner's standing ruling (0050 “Owner rulings”): DAG scoring, tracker, feedback loop, index fields are all in scope; `[ROLE: MUTATOR]` machinery is out.
- Dead machinery that looks live is worse than no machinery: a fail-closed security predicate whose trigger no longer exists is not a safety net, it is a comment that lies.
- 0053 (runtime onto go-mcp-lib) is order-tolerant with respect to this removal; both touch `generate_audit_report.go`, and neither is blocked by the other.
- The Bleve index is derived data rebuilt from Badger; dropping three keyword fields and one document type is bounded and automatic.
- Tier 3 was built exclusively for the pipeline's self-improvement loop. Keeping any piece of it means keeping a learning system with no teacher and no students.

## Considered Options

1. **Full removal, Tiers 1–4** — delete everything the pipeline used, including the learned-feedback cluster and the mutation-mandate apparatus; rename the file whose contents survive.
2. **0050 as written** — Tiers 1, 2 (with the firewall repurposed to a verb list), 4; leave the synergy/anchor learning loop in place as “possibly useful later”.
3. **Soft-disable** — keep code, permanently gate the tools off.

Option 3 fails the owner's ruling and leaves dead predicates in the hot path. Option 2 keeps a self-improving reranker whose only writer was the executor being deleted: the data it ranks from (`synergy:*` Badger keys, `fail:*` HNSW nodes) would never be written again, so the machinery would silently decay into a permanent no-op that still costs search-path latency and review surface. There is no partial option that leaves Tier 3 honest.

## Decision Outcome

Chosen option: **Option 1 — full removal (Tiers 1–4).** The former open items are resolved below; two decisions (O1, O2) go further than 0050 proposed, per the findings below and the owner's 2026-12-20 direction. O10 (sequencing) remains open and is the owner's call.

### Findings that settle the former open items

- **F1 (PROXY-M2 has no remaining predicate).** `failClosedForMutator` fails closed only when `record.Role == roleMutator`. `Role` is written by exactly one function, `hydrateRoleAndPhase` (`internal/client/pipeline_taxonomy.go:24,51`), fed by `[ROLE: …]` description tags, which is deleted in Tier 1. Every other `Role` reader is pipeline code (Tier 1). After removal the predicate is constant-false; options (a)-with-verb-list rebuilds a second predicate (`alignIsMutativeTool`'s list) to guard a path whose only remaining unattended caller (`align_tools` inline execution) already fails *safe* — it falls back to discovery on any validation error rather than executing unvalidated. Direct proxied calls rely on the downstream server's own validation, as they do today for every non-mutator tool.
- **F2 (the mutation mandate is an executor-protocol, not a safety device).** `proxyHandleMutationMandate` reacts to `mutation_required:true` by (i) incrementing a DAG-tracker depth counter, (ii) splicing Socratic nodes into the DAG tracker, (iii) persisting "dag_state" to recall for the orchestrator's next iteration. All three exist for one reader: the `execute_pipeline` loop. With no loop, the only observable effects are a dead counter, dead node splices, and orphan `outcome: dag_state` records in recall. The "cascade" the depth bound limited was a cascade *inside the executor*; it cannot occur once the executor is gone.
- **F3 (the learned-feedback loop is unreachable post-removal).** Writers/callers, all Tier 1: `RecordSynergy` ← `execute_pipeline_run_helpers.go`, `audit_report_helpers.go`; `GetSynergy` ← `internal/dag/edge_weights.go`, `pipeline_swarm_helpers.go`; `GetIntentToolScore`/`RecordIntentOutcome` ← same; `RecordFailureAnchor`/`CheckFailureProximity*` ← `pipeline_swarm_helpers.go`, with `align_tools_resolve_helpers.go` as the one non-pipeline reader (a penalty term, applied to zero anchors that will never be written again).
- **F4 (dashboard tab 3 decomposes cleanly).** `renderPipelineOpt` reads only `snapshot["opt_metrics"]` (Squeeze/HFSC/CSSA — all independent of the DAG). The other four renderers consume `dag_status`, written only by `snapshot_helpers.go:84` from `GlobalDAGTracker.Snapshot()`.
- **F5 (roleTagStripperIndex still has a job).** Tool descriptions in existing Badger records and in upstream servers may still carry `[ROLE: …]` text; the stripper keeps those tokens out of the Bleve corpus. Kept.

### State table

| ID | Input or state | Outcome | Test (planned for the PLAN) |
| :--- | :--- | :--- | :--- |
| D1 | Tier 1 deletion set (0050 §2, files verified present 2026-12-20) | decided — delete all of it, including `internal/dag/`, `go_binary.go`, `pipeline_id.go`, `execute_pipeline_session_testseam.go`, `pipeline_session_testseam.go`, `go_binary_test.go` | `go build ./...`; `TestNoPipelineSymbols` (new; greps for `execute_pipeline\|ExecutePipeline\|pipeline_session\|globalDAGTracker` outside docs) |
| D2 | The four tools and their constants | decided — removed from `inventory.go` (18 → 14), `RegisterPipelineTools`, `toolExecutePipeline`/`toolValidatePipelineStep`/`toolGenerateAuditReport`/`toolCrossServerQualityGate` if present, `urn*` orchestration URNs, `IPipeline*` remnants none | inventory lock test updated; `tools/list` fixture shows 14 |
| D3 | The `pipeline-start` prompt | decided — deleted; `RegisterPrompts` and its call removed; the server then registers no prompts (valid MCP) | `prompts/list` returns `[]`; grep for `pipeline-start` empty outside history |
| D4 | Bleve schema | decided — `bleveSchemaVersion` v7 → **v8**; drop `role`/`requires`/`triggers` keyword mappings, the `intent_cache` mapping, and the `intent_cache` branch of `pruneSyntheticDocs` and `maxSyntheticDocsPerType` accounting (`hfsc_trace` only). Rebuild is automatic on next boot | `TestBleveSchemaV8`; rebuild observed on a copied production-like index in the PLAN's verification step |
| D5 | DAG feedback loop (0050 §3 + `hydrator_recall_helpers.go`) | decided — delete `mineServerRecallPatterns`, `extractDAGFromEntries`, `recallMinerServers`, `intelligence/constants.go`'s `toolStage*`/`tagOutcome*`/`serverBrainstorm`/`serverGoModernizer` (intelligence-local), the static `execute_pipeline` seed in `hydrator_sweep_helpers.go`, `IndexSyntheticIntent`, `SearchSyntheticIntents`, `GhostResult`, `pruneSyntheticDocs` narrowing (with D4), `intent_cache`, and `index.go`'s DAG-only comments | `index_synthetic_test.go` deleted; hydrator tests updated; `go test ./...` green |
| D6 | `GlobalDAGTracker` and its proxy call sites | decided — delete `internal/telemetry/dag_metrics.go`, its calls at `proxy_handlers.go` (HIT/MISS/`CompleteNode`), `proxy_pipeline_helpers.go` (MISS/HIT/size/fault), `proxy_pipeline_helpers.go` dispatch-failure tail, and `snapshot_helpers.go`'s `dag_status` key. No replacement telemetry; `h.Telemetry` (`AddLatency`, `RecentErrors`, `GlobalToolTracker`, `GlobalRouteTracker`) already covers the operational need | snapshot no longer contains `dag_status`; grep for `GlobalDAGTracker` empty outside this record |
| D7 | `proxyHandleMutationMandate` + `responseContainsMutationRequired` + `IncrementMutationDepth` + `SpliceNodes` + `outcomeDAGState` | **decided — delete the entire chain; no depth-bound replacement** (F2). This removes the proxy's only special-case reaction to `mutation_required:true`; the field passes through to callers untouched | `TestMutationRequiredPassthrough`: a proxied response containing `mutation_required:true` reaches the caller unmodified and writes nothing to recall |
| D8 | `PROXY-M2` / `failClosedForMutator` (`proxy_service.go:124-133`) and the mutator log at `proxy_handlers.go:392-394` | **decided (owner ratified 2026-12-20) — delete the fail-closed branch; infrastructure schema errors log-and-proceed for every tool** (F1). See the security note below; the veto window is closed | `TestSchemaInfraErrorProceeds`; the `PROXY-M2` comment is removed with the code |
| D9 | `proxy_service_timeout.go` MUTATOR branch | decided — removed; `timeout_secs` or the 120 s default applies uniformly (mutation tools must set `timeout_secs` if they need more) | timeout unit test updated |
| D10 | `align_tools_helpers.go` | decided — drop the `Role == roleMutator` leg of `alignIsMutativeTool`; the verb list stays (it also serves the inline-execution confidence relaxation) | existing align tests green with verb list only |
| D11 | DAG taxonomy constants (`pipeline_taxonomy.go`, `role*` consts, `hydrateRoleAndPhase` call in `sync_save_helpers.go`) | decided — deleted wholesale; downstream `[ROLE: …]` tags become inert text, still stripped from the index by D4's retained `roleTagStripperIndex` (F5) | `pipeline_taxonomy.go` absent; sync tests green |
| D12 | Learned-feedback cluster (new — 0050 missed it) | decided — delete `NormalizeIntent`, `IntentToolHash`, `RecordIntentOutcome`, `GetIntentToolScore` (self_correct.go), `RecordFailureAnchor`, `CheckFailureProximity`, `CheckFailureProximityBatch`, `PruneFailureAnchors`, `isToolPruned`, `FailureAnchorPrefix`; in `align_tools_resolve_helpers.go` drop the failure-anchor penalty block; in `internal/db/badger.go` delete `SynergySuccess`/`SynergyPenalty`, `RecordSynergy`, `GetSynergy`, `synergyCounterOrNew`, `seedSynergyWeights`, `PruneSynergyWeights`, `evictSynergyWeightsBeyondCap`, `maxSynergyHashes`, and the `seedSynergyWeights` call at `badger.go:558`; delete `pruneSynergyOnGCTick` and its call in `gc_helpers.go`; in `internal/vector/store.go` delete `SearchFailureAnchors`, `notFailureAnchor`, the `HasPrefix(key, FailureAnchorPrefix)` carve-out in key GC (stale anchor nodes then fail the validKeys test and are swept), and its two `searchScored` call sites revert to unfiltered; `internal/dag/edge_weights.go` (sole other `GetSynergy` caller) is deleted with Tier 1 | grep-clean for `Synergy`, `FailureAnchor`, `IntentToolScore`; `go test ./...` green |
| D13 | `ToolRecord` DAG fields | decided — remove `Role`, `Phase`, `Requires`, `Triggers`, `InputContract`, `OutputContract`, `DependsOn` and their Badger comments/`index.go` field comments. Stale keys in existing records are ignored on read (non-dynamic mapping) | record round-trip test passes with an old-format JSON fixture containing the dropped keys |
| D14 | `DomainPipelineOrchestration` + visibility cases + rows in `domain_visibility_test.go`, `search_domain_test.go` | decided — delete | tests green after row removal |
| D15 | `pipeline_taxonomy.go`, `HydrateRoleAndPhase` call site | decided — see D11 | see D11 |
| D16 | Dashboard tab 3 | decided — keep the tab; keep `renderPipelineOpt` (Squeeze/HFSC/CSSA — reads `opt_metrics`, unaffected); delete `renderExecutionCascade`, `renderStructuralEntropy`, `renderPayloadInspector`, `renderSelfHealing`; drop `"dag_status"` from `snapshot_helpers.go` | `dashboard_views_extra_test.go` updated; tab renders with `opt_metrics` only |
| D17 | Stale `pipeline-session:` Badger keys | decided — tolerate and document; no sweep code | no code; noted in PLAN's verification notes |
| D18 | `fleet/recall` module | decided — **delete** (owner direction 2026-12-20: “the recall client will not even be needed in /fleet”); it has zero in-tree importers (re-verified 2026-12-20: `git grep fleet/recall` matches only its own tests) | `fleet/` builds; `fleet/go.sum` tidy; CI green. **Accepted on its own, 2026-12-22, and built ahead of the rest of 0056 as the PLAN's "D18 slice" (section "Slice acceptance: D18" below); this row's test is then the slice's, not Phase 4 step 4.4's** |
| D19 | `proxy_pipeline_helpers.go` survivors | decided — keep ring-buffer targeting, dispatch-failure recording (minus its DAG-tracker tail), token-budget breaker, dispatch tracing, diagnostic sizes; **rename file to `proxy_dispatch_helpers.go`**; update all references | build green; no `pipeline` filename remains in non-pipeline code |
| D20 | Bleve `intent_cache` + DAG boosts (`buildDAGDiscoveryQueries`, `requires`/`triggers`/`role` boosts, index.go comment blocks) | decided — removed with D4; `ToolRecord.SyntheticIntents` (deterministic path) stays, feeding `embedding_text.go`/badger boosts as today | search tests green; boost query absent from query builder tests |
| D21 | `roleTagStripperIndex`, `hydrateRoleAndPhase` removal fallout | decided — stripper stays (F5) | search test fixture with a `[ROLE:]`-tagged description asserts clean tokens |
| D22 | Prompts | decided — `pipeline-start` deleted; `RegisterPrompts` removed (D3) | `prompts/list` empty |
| D23 | Docs | decided — update `README.md`, `CLAUDE.md`, `docs/guides/{mcp-tools,getting-started,repository-assessment,configuration,dashboard-and-observability}.md`, `Makefile` comment; historical records untouched; this record is the forward reference | `git grep -in "execute_pipeline\|pipeline-start\|cross_server_quality_gate\|validate_pipeline_step" -- ':!docs/decisions' ':!docs/reports'` empty |
| D24 | Config templates | decided — `internal/config/templates.go`: drop the `[ROLE: MUTATOR] …` example block and the “composing DAG pipelines” comment (nothing parses the tag after D11/D14); `[ROLE:]`-bearing downstream descriptions remain legal prose | template-render tests green |
| D25 | `recall` as a product | decided — unchanged: recall the server is untouched; magictools keeps heartbeat, priming, boot snapshot, and the dashboard `get_metrics` poll. The DAG feedback loop (D5) is the only deleted consumer. | heartbeat/boot tests green |
| D26 | Sequencing | **decided (owner ruling 2026-12-20) — land after 0048 Phase 0 and 0045 land** (report §8.8). 0053 may land before or after; both orders are valid for it | PLAN Phase 0 checks for both before any edit |

### Security note on D8 (read before accepting)

D8 removes the only fail-closed branch in the proxy. Before this change, an infrastructure failure during pre-flight schema validation of a *mutator* aborted the call; now every tool proceeds with a warning, and argument validation for that call is best-effort. This is safe here because (i) the removed predicate had no possible true input after Tier 1 (its only data source is deleted), so the branch was already unreachable — deleting it changes no runtime behavior, only removes a lying comment; (ii) every downstream MCP server validates arguments against its own schema, and (iii) the remaining unattended caller (`align_tools` inline) already fell back to discovery on validation failure. If a future change re-introduces unattended tool execution (a pipeline revival, or an agent loop inside magictools), fail-closed-on-validation-error MUST be reintroduced as a precondition of that feature; that is a hard requirement, stated here so it cannot be lost. The owner ratified this deletion on 2026-12-20 (see Owner rulings); the verb-list alternative is recorded here for completeness and is not under consideration unless the ruling is explicitly reopened.

## Consequences

* Good, because ~9,000 lines of production code and ~2,800 of tests leave; every deleted line was verified reachable only from deleted code.
* Good, because the hot proxy path sheds two side-channel effects (DAG-tracker updates, mutation-mandate interception) that existed only for the executor.
* Good, because the learned-feedback cluster stops silently decaying: today it can never learn again (its writers are pipeline-only) yet it still costs embeddings, HNSW nodes and Badger keys.
* Good, because Bleve v8 is a one-time, automatic rebuild; no data migration.
* Bad, because D8 widens the theoretical failure mode of the pre-flight firewall to “warn and proceed” for all tools; see the security note.
* Bad, because a one-time index rebuild and a one-time (cosmetic) cache invalidation ride along on next start.
* Bad, because the align-tools rerank loses a penalty term; in practice it never fired (anchors were only written by the pipeline), but the search ranking may shift microscopically for high-failure tools.
* Neutral, because recall-derived recall assist for tools (tool intelligence hydration) is untouched: hydration, vector backfill, domain visibility and search all remain; only the DAG-specific inputs are removed.
* Neutral, because the four tools disappear from `tools/list` with no replacement; clients that call them get the protocol's unknown-tool error, which is the intended behaviour.

## Confirmation

The PLAN encodes: `go build ./...` and `go test ./...` green; `golangci-lint` clean; cross-host runs (the repository's Linux/Windows/macOS gates) green; inventory lock showing 14 tools and zero prompts; a boot of the built binary against a copied v7 index observing the v8 rebuild; `git grep` proving the deletion set; the dashboard rendering tab 3 with only the three CSSA/HFSC/Squeeze cards; and an end-to-end smoke of `synthesize_proxy_call → proxy execute → dispatch failure path → token budget breaker` to prove the surviving code paths still work with the tracker gone.

## Pros and Cons of the Options

### Option 1 — Full removal (chosen)

* Good: matches “gone gone”; leaves no dead predicates, no unreachable learning loop, one less file class to read.
* Good: every security-relevant deletion is enumerated above with its rationale (D7, D8, D12), not bundled silently.
* Bad: largest diff; touches the security-adjacent firewall (D8) and the search path (D12).

### Option 2 — 0050 as written

* Good: smaller diff; keeps the verb-list firewall.
* Bad: retains unreachable machinery; the verb list re-creates a mutator concept the rest of the change deletes — two sources of truth for “dangerous”, neither authoritative; keeps a synergy store that can never learn again.

### Option 3 — Soft-disable

* Good: trivially reversible.
* Bad: violates the ruling; every cost of Options 1/2 minus none of the benefit; keeps the fail-closed lie in the tree.

## Owner rulings (2026-12-20)

* D8 ruled: the `PROXY-M2` fail-closed predicate is deleted (not replaced with a verb-list heuristic). The security note below records the consequence and the condition under which it must be revisited.
* D26 ruled: sequence after 0048 Phase 0 and 0045 land; 0053 is order-free relative to this change.
* D1–D25 otherwise stand as written; no objections recorded.

## Slice acceptance: D18 (2026-12-22)

Row D18 is decided and accepted on its own, and `fleet/recall` is deleted ahead of the rest of this record. **This record stays `proposed`**: every other row, and Phases 0 to 3 and 5 of the PLAN (Phase 4 minus step 4.4), wait for their own acceptance and the owner's word, exactly as before. Nothing else in 0056 is accepted, built or implied by this slice.

Owner words, verbatim:

* "I think I do not want to migrate /fleet/recall i want to do away with it"
* chosen from three options: "Delete it now as a slice of 0056 (Recommended)". The option read: "Split D18 into its own small phase: review and accept just that row, delete fleet/recall and its copy-diff test references, and commit before CSSA CS2 lands. Its TestClose failure goes with it. The rest of 0056 stays proposed."

Re-grounded at `d9a2463` on 2026-12-22 (read-only `git grep`, and a search of the sibling repositories under the go source directory):

| Check | Result |
| :--- | :--- |
| Importers of `mcp-server-magictools/fleet/recall` in this repository | none; `git grep` for the path matches only records, `docs/architecture.md`, the copy-diff script's tests (string fixtures, no import) and a plants file |
| Importers in the sibling repositories | none; the one hit is `fleet/recall/recall_test.go` itself |
| Published tag that carries it | `fleet/v0.2.0` does and stays in the module proxy; the removal is untagged, so `fleet/CHANGELOG.md` gets an "Unreleased" entry; a consumer pinned to `fleet/v0.2.0` is unaffected |
| `fleet/go.mod` requirements that become unused | none: `go mod tidy -diff` in `fleet/` and at the root prints nothing after the deletion (`diagnostics`, `orchestrator` and `stdio` still import go-mcp-lib) |
| What else mentioned the package | `fleet/doc.go`'s list and `docs/architecture.md`'s table (rows removed); `scripts/fleet_consumer_smoke.py`, its test, and `scripts/fleet_boundary_check_test.py` (`PACKAGES` lost `recall`); `scripts/plants/0048-fleet-move.json` (two cases retargeted from `recall.go` to `diagnostics/buffer.go`, same line numbers); `scripts/fleet_copy_diff_check_test.py` (two fixtures retargeted, see the PLAN) |
| `fleet/recall` `TestClose` failure under the fault scan (0046-PLAN execution record, deviation 4) | goes with the package; the scan has no recall test left to run |

Notes on records that cite the package. `0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md` and its PLAN describe the package as carried at `fleet/v0.2.0` and stay true of that tag; each row that cites it carries a dated note. `0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md` row R8 and its PLAN (rewrite Recall call sites onto `fleet/recall`) are overtaken and carry a dated note; 0053 is not otherwise changed and its Recall rewrite needs its own ruling before it runs. `0046` cites the package only in its execution record (the TestClose finding); no 0046 row depends on it, and 0046's files are not edited here.

## More Information

- 0050-REPORT — the evidence base; every line reference above re-verified against this tree on 2026-12-20 except where marked “(report)”.
- Delta vs the 2026-12-20 first draft of this record: former O1–O9 are resolved per F1–F5 and owner direction; the learned-feedback cluster (D12) is new; O10 (sequencing) remains open; dashboard tab keeps Squeeze/HFSC/CSSA (was already the draft's recommendation); `fleet/recall` deletion (D18) is new with the owner's same-day direction.
- 0053 is order-tolerant: with D-adjacent deletions landing first, 0053's `generate_audit_report.go` handling simply takes the “already absent” branch.
- This record decides; the PLAN implements. No code changes until accepted.
