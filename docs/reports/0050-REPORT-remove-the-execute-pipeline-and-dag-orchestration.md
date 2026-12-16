---
status: complete
date: 2026-12-15
---

# Removing the execute_pipeline DAG orchestration: scope and risk

Pass 2, 2026-12-15: deepened after the owner ruled that mutator tool
identification goes (recorded in "Owner rulings" below). The dedicated
deletion set is unchanged; the entangled set is now traced to its leaves,
and the two riskiest side effects — the Bleve schema and the fail-closed
mutator firewall — are spelled out with a recommended handling.

## Purpose and authority

The owner wants the `execute_pipeline` machinery — the DAG-composing
`execute_pipeline` tool, its sibling pipeline tools, and the DAG
functionality they stand on — removed from this repository. This report
measures what that removal touches. It decides nothing and authorizes
nothing. The removal itself needs a MADR and a PLAN; this document is the
evidence those records would start from.

Everything below was verified by reading and grepping the tree on
2026-12-15. No build, test, or binary was run. Line counts are from
`wc -l` at the time of writing; treat them as ±a few percent. The working
tree carried the owner's uncommitted work for the 0045 smoke gate and the
0048 fleet move (per `docs/README.md`, 0048 is in progress with Phase 0
running); the Go sources cited here were not part of it. This report and its
`docs/README.md` row are the only files added by this analysis.

## Verdict up front

The removal is larger than "delete a tool." It is a mostly clean cut with a
small number of genuinely awkward joints, all now traced:

- A dedicated, self-contained core of **~8,100 lines across 37 files**
  (~9.3% of the 87,341 lines of Go in the module) can be deleted outright,
  carrying ~2,700 lines of tests with it.
- A second ring of code **references the pipeline but serves the general
  proxy path too** and must be edited, not deleted: the DAG telemetry calls
  on the proxy hot path, the `MUTATOR`-based fail-closed schema firewall and
  timeout floor, and the Bleve `requires`/`triggers`/`role` index fields.
- A third ring is **the DAG feedback loop**: recall-trace mining that turns
  past pipeline runs into "synthetic intents" fed back into search. It is
  not reachable without the pipeline and should go with it, including its
  Bleve `intent_cache` document type.
- Four MCP tools (`execute_pipeline`, `validate_pipeline_step`,
  `cross_server_quality_gate`, `generate_audit_report`) and one MCP prompt
  (`pipeline-start`) disappear; 18 native tools become 14.
- Nothing in CI, the smoke gates, or the release pipeline references the
  pipeline tools. Documentation in `README.md`, `docs/guides/` and
  `docs/README.md` does.

## Owner rulings

- **2026-12-15: mutator identification can go.** The `[ROLE: MUTATOR]`
  tag-reading machinery — `hydrateRoleAndPhase` and its `[PHASE:]` companion,
  the `roleMutator` constant, the 600 s timeout floor, the mutator log line,
  and the role leg of `alignIsMutativeTool` — is out of scope to keep.
  Consequences traced in §4.3, and one non-obvious consequence: the role is
  also the input to a **fail-closed schema firewall** (`PROXY-M2`,
  `failClosedForMutator`), so "mutator identification goes" forces a decision
  on that firewall, not just a deletion.
- **Standing direction: "gone gone."** The DAG scoring, the DAG telemetry
  tracker, the DAG feedback loop, and the DAG-aware index fields are all in
  scope, not just the four tools.

## 1. What exists today

`execute_pipeline` is one of four "pipeline" tools registered unconditionally
in `internal/handler/pipeline_tools.go` (`RegisterPipelineTools`, line 37),
called from `cmd/mcp-server-magictools/main.go:462`. They are gated at call
time by `PipelineEnabled` (`handlers.go:46`, set at `main.go:77, 1581-1609`),
true only when the Recall, Brainstorm and Go-Modernizer sub-servers are all
online (`checkPipelineServers`, `main.go:1623`). When disabled they return a
`pipeline_disabled` result. The gate exists but the tools are always
registered.

The four tools:

| Tool | File:line (inventory) | Handler |
| --- | --- | --- |
| `execute_pipeline` | `internal/handler/inventory.go:401` | `handleExecutePipeline` (`execute_pipeline.go:39`) |
| `validate_pipeline_step` | `inventory.go:450` | `handleValidatePipelineStep` (`pipeline_tools.go:394`) |
| `cross_server_quality_gate` | `inventory.go:483` | `handleQualityGate` (`pipeline_tools.go:459`) |
| `generate_audit_report` | `inventory.go:513` | `handleGenerateAuditReport` (`generate_audit_report.go:16`) |

Execution path: argument gate (`execute_pipeline_gate.go`) → plan composition
by "swarm bidding" scoring over indexed tool records
(`pipeline_tools.go:64`, `pipeline_swarm_helpers.go`) → DAG construction and
resolution (`pipeline_dag_helpers.go`, `pipeline_dag_resolve_helpers.go`) →
`internal/dag` (BM25 scoring, edge weights, topological sort) → executor
(`execute_pipeline_run_helpers.go`) with session persistence
(`pipeline_session.go`, `execute_pipeline_session.go`,
`internal/db/pipeline_session.go`, BadgerDB prefix `pipeline-session:`) →
post-run audit (`generate_audit_report.go`, `audit_report_helpers.go`).
Session identity comes from `util.GeneratePipelineSessionID`
(`internal/util/pipeline_id.go`).

## 2. The dedicated, deletable set (~8,100 lines, 37 files)

Production code (~5,400 lines):

| File | Lines | Role |
| --- | ---: | --- |
| `internal/handler/execute_pipeline.go` | 1122 | Orchestrator entry point, run loop, build validation (`go build` via `mcpGoBinary`, `go_binary.go`) |
| `internal/handler/pipeline_tools.go` | 614 | Tool registration, swarm-bidding composition, `validate_pipeline_step`, `cross_server_quality_gate` |
| `internal/handler/pipeline_session.go` | 382 | Session + Socratic verdict model |
| `internal/handler/pipeline_swarm_helpers.go` | 386 | Swarm scoring/qualification; also the only caller of `SearchSyntheticIntents` |
| `internal/handler/execute_pipeline_run_helpers.go` | 339 | Step execution loop; calls `freshIndexSyntheticIntent` (DAG feedback) |
| `internal/handler/execute_pipeline_session.go` | 306 | Session lifecycle, continuation, reject path |
| `internal/handler/audit_report_helpers.go` | 251 | Audit-report assembly (used only by `generate_audit_report`); one `IndexSyntheticIntent` call |
| `internal/db/pipeline_session.go` | 395 | BadgerDB session store (`pipeline-session:` prefix), 50-session cap, 24 h planned lifetime |
| `internal/handler/execute_pipeline_gate.go` | 148 | Argument gate / mode classification |
| `internal/client/pipeline_taxonomy.go` | 156 | `[ROLE:]`/`[PHASE:]`/`[REQUIRES:]`/`[TRIGGERS:]`/`[INPUT:]`/`[OUTPUT:]` tag parser (`hydrateRoleAndPhase`) |
| `internal/dag/bm25.go` | 181 | Scoring (only consumer: pipeline composition) |
| `internal/handler/pipeline_dag_resolve_helpers.go` | 194 | DAG expansion (trifecta, mandatory planner/reporter, dependency loop) |
| `internal/handler/pipeline_dag_helpers.go` | 91 | Role-index and contract-mismatch helpers |
| `internal/handler/execute_pipeline_compose_helpers.go` | 88 | Compose-time search over `DomainPipelineOrchestration` |
| `internal/handler/generate_audit_report.go` | 88 | `generate_audit_report` |
| `internal/dag/dag.go` | 74 | DAG types + the only consumer of `ToolRecord.DependsOn` |
| `internal/dag/bm25_helpers.go` | 69 | BM25 helpers |
| `internal/dag/edge_weights.go` | 43 | Edge weighting |
| `internal/handler/execute_pipeline_session_testseam.go` | 48 | `magictoolstestseam` test seam |
| `internal/db/pipeline_session_testseam.go` | 45 | `magictoolstestseam` test seam |
| `internal/telemetry/dag_metrics.go` | 270 | `GlobalDAGTracker` — **see §4.1, entangled, not a clean delete** |
| `internal/handler/go_binary.go` | 115 | `go` binary resolution, exists only for pipeline build validation (`MCP_GO_BIN_PATH`) |
| `internal/util/pipeline_id.go` | 20 | Session ID generator |

Tests (~2,700 lines, deleted with the code):

`internal/dag/{dag_sort_test,bm25_test,edge_weights_test}.go`,
`internal/handler/{execute_pipeline_test,execute_pipeline_contract_test,execute_pipeline_extra_test,pipeline_tools_test,pipeline_tools_cycle_test,pipeline_session_test,pipeline_session_store_test,pipeline_schema_validator_test,go_binary_test}.go`,
`internal/db/pipeline_session_test.go`, `internal/telemetry/dag_metrics_test.go`.
`pipeline_schema_validator_test.go` defines `jsonschemaCompile`, used only by
`pipeline_session_store_test.go`; both go together.

## 3. The DAG feedback loop (delete with the pipeline)

This is the piece that is easy to miss because it lives in `internal/intelligence`.

- `hydrator.go:531-540` — `mineServerRecallPatterns(...)` runs in the recall
  sweep: it reads aggregate recall for brainstorm and go-modernizer
  (`recallMinerServers`, `hydrator_recall_helpers.go:16`) and feeds
  `extractDAGFromEntries` (`:26-46`), which reconstructs
  `intent + ordered stage URNs` from past `execute_pipeline` traces
  (tag `trace:execute_pipeline`), then calls `store.Index.IndexSyntheticIntent`
  (`:219`). Stages other than `execute_pipeline` / `generate_audit_report`
  are treated as DAG nodes.
- `hydrator_sweep_helpers.go:222-235` — `nativeToolSemantics` seeds static
  synthetic intents for native tools, including the
  `execute_pipeline → {dag, pipeline, execution plan, analysis graph}` entry.
  Remove that case with the tool; the rest stay.
- `hydrator_sweep_helpers.go:203,265` — sets `ToolRecord.SyntheticIntents`
  for hydrated tools. That field is **not** pipeline-specific (it is fed by
  deterministic generation too, see below) and stays.
- `internal/db/index.go:133-145,504-620` — `SyntheticIntent` type;
  `IndexSyntheticIntent` writes `intent_cache` documents
  (`{_type: intent_cache, prompt, dag, timestamp}`);
  `SearchSyntheticIntents` reads them back as `GhostResult`s. Callers of
  `SearchSyntheticIntents`: only `pipeline_swarm_helpers.go:35`. Callers of
  `IndexSyntheticIntent`: `execute_pipeline_run_helpers.go:293` (via
  `freshIndexSyntheticIntent`), `audit_report_helpers.go:178`, and the recall
  miner above. Nothing outside the pipeline consumes this data.
- The `intent_cache` Bleve mapping (`index.go:290-300`) and its `dag` keyword
  field exist only for this loop. `pruneSyntheticDocs`
  (`index.go:527-560`) bounds `intent_cache` **and** `hfsc_trace` documents
  through the shared `maxSyntheticDocsPerType` and the `pruneSyntheticDocsOrWarn`
  helper consumed by `internal/db/gc_helpers.go` (3 call sites) and
  `internal/db/io_helpers.go`. If `intent_cache` is dropped, pruning must be
  narrowed to `hfsc_trace`; the GC call sites stay unchanged.
- Tests: `internal/db/index_synthetic_test.go` (the whole file),
  `internal/intelligence/hydrator_recall_helpers_test.go` (recall-mining
  cases), `internal/handler/go_binary_test.go` reads `execute_pipeline.go`
  as source text and goes with the pipeline. `hydrator_sweep_*_test.go`
  cases that assert the `execute_pipeline` static-semantics entry lose that
  one case.

What stays: the deterministic per-tool synthetic intents
(`generateSyntheticIntents`, `client/sync_helpers.go:419`, applied in
`sync_save_helpers.go:396`), the `ToolRecord.SyntheticIntents` field and its
consumers (`internal/db/embedding_text.go:28`, `badger.go` boost/token paths,
`self_correct.go:109`). Those are search enrichment, not DAG machinery.
Note the shared name — only the `db.SyntheticIntent` type and the
`intent_cache` document type are pipeline artefacts.

## 4. Entangled but general-purpose code — edit, don't delete

### 4.1 `GlobalDAGTracker` on the proxy hot path

`internal/telemetry/dag_metrics.go` (`DAGTracker`) is called from:

- `proxy_handlers.go:356-357,399` — every cache HIT/MISS on a proxied call;
- `proxy_pipeline_helpers.go:27,46-50` (loopback dispatch — serves **any**
  `call_proxy` targeting a magictools-native tool, not just the pipeline) and
  `:255-256`;
- `proxy_pipeline_helpers.go:134-150` — the "Topological Evolution"
  mutation-mandate guard: any downstream response containing
  `"mutation_required":true` increments a depth counter, hard-capped at 3,
  after which the mutation is dropped with an error log;
- `client/snapshot_helpers.go:84` — exported to the dashboard snapshot as
  `dag_status`.

Deleting `dag_metrics.go` therefore also deletes the mutation-mandate depth
bound. The mutation-mandate response path
(`responseContainsMutationRequired` / `proxyHandleMutationMandate`) is
otherwise independent of the pipeline. Options: (a) drop it with the tracker,
(b) replace the tracker with a 15-line atomic counter for the depth bound,
(c) keep the tracker dormant. Owner call; the MADR should name one. The
dashboard tab (§6) is the other consumer of the tracker's output.

### 4.2 Bleve schema: `requires` / `triggers` / `role` and the schema version

`BleveToolDocument` (`internal/db/index.go:62-90`) maps three DAG-purpose
fields, indexed as keyword fields (`index.go:253-269`) and queried by
`buildDAGDiscoveryQueries` (`index_query.go:90-104`), wired into **every**
lexical tool search at `index_query.go:192` (boosts 2.0/2.0/1.5). These fields
do double duty today:

- `role` matches query text against the role keywords — a small boost for
  tools tagged `[ROLE: MUTATOR]` etc. when the query contains that word.
  With mutator identification removed (owner ruling), the `role` field has no
  writer left and no meaning; the query leg should go.
- `requires`/`triggers` exist solely to feed DAG expansion. `Requires`/
  `Triggers` have exactly one consumer: `internal/dag/`. Gone with it.

Dropping the three fields and the `intent_cache` type is a Bleve mapping
change, and the index has a built-in upgrade path: `bleveSchemaVersion`
(`"v7"` at `index.go:307`) is compared against a `.schema_version` file next
to the index, and a mismatch **deletes and rebuilds the index automatically**
at startup (`index.go:350-377`). Bump to `v8` and existing deployments
reindex from Badger on next boot. No migration, no persisted-data risk; cost
is one full reindex (seconds at this corpus size) plus the loss of any
`intent_cache` documents that only the pipeline ever wrote. Note the
`BLV-8` discipline: `toolMapping` is deliberately non-dynamic
(`index.go:281-286`), so unmapped leftover JSON keys in existing documents
are simply not indexed after the bump — stale `role` data cannot linger in
the new index.

`ToolRecord` keeps whatever fields you want for provenance, but the
DAG-only ones (`DependsOn` — read only by `internal/dag/dag.go:30`;
`Requires`, `Triggers`, `Phase`, `InputContract`, `OutputContract`, `Role`)
have no remaining reader once §2–§4 land, and the `hydrateRoleAndPhase` call
(`sync_save_helpers.go:211`) is the only writer. Existing Badger records keep
the stale JSON keys harmlessly (no migration needed; unknown keys are
ignored).

### 4.3 The mutator identification chain — ruled for removal, with one catch

Every use of `roleMutator` outside the deletable files:

| Site | What it does | Removal consequence |
| --- | --- | --- |
| `proxy_service_timeout.go:19` | `Role == MUTATOR` ⇒ timeout floor 600 s | Floor gone; mutators fall back to `timeout_secs` or 120 s default |
| `proxy_handlers.go:392` | Logs "MUTATOR timeout escalation" context line | Gone |
| `proxy_service.go:129` (`failClosedForMutator`, "PROXY-M2") | If schema firewall cannot run (fetch/compile error) and the tool is a mutator → hard error; else warn and proceed | **A fail-closed security gate loses its predicate** |
| `align_tools_helpers.go:44,89-111` | `alignIsMutativeTool`: `Role == MUTATOR` wins; else verb list (`delete`, `write`, `create`, …) | Role leg gone; verb-list leg survives |

The catch is PROXY-M2. "Mutator identification can go" forces a decision on
the fail-closed branch. Options: (a) keep the verb list as the mutator test
for the firewall (keeps fail-closed for obviously-mutating tools, drops the
tag dependency); (b) drop the role leg and fail closed for **all** tools on
firewall infrastructure error (strictest; may block read-only tools during an
outage); (c) drop the role leg and revert to warn-and-proceed for all (the
pre-PROXY-M2 behaviour; weakest). The report does not pick; the MADR must.

`alignIsMutativeTool`'s other use (`align_tools_helpers.go:44`): non-mutative
top hits get the confidence-gap relaxed (`gap * 0.75`) to encourage inline
execution. With the role leg gone, the verb list still drives that
relaxation. Fine as-is; just note the behaviour change for tagged-but-verbless
mutators (they no longer get the stricter gap).

`Phase`, `InputContract`, `OutputContract`, `Requires`, `Triggers` have no
non-pipeline readers at all (verified across `internal/`); they are covered
by §4.2.

### 4.4 DAG role/label plumbing in the client sync path

`client/sync_save_helpers.go:211` calls `hydrateRoleAndPhase(record)` at sync
time; deleting `pipeline_taxonomy.go` removes the writer. The regex set
(`\[ROLE:…\]` etc.) is also what strips role tags from `Role:`-tagged
descriptions for Bleve? No — Bleve has its own `roleTagStripperIndex`
(`index.go`, `ToBleveDoc`) which stays unless the role field goes entirely;
if `role` is dropped from the doc mapping (§4.2), the stripper still earns
its keep only if tags would otherwise leak into `description` terms — they
would (the tag text is part of `Description`), so keep the stripper, or drop
it deliberately and accept "[ROLE: X]" tokens in the search corpus. Decide in
the MADR.

### 4.5 `DomainPipelineOrchestration`

`internal/db/badger.go:47-48` defines it; `domain_visibility.go:40-44`
restricts it to magictools/brainstorm/go-modernizer; consumed **only** by
`execute_pipeline_compose_helpers.go:30` (the deleted file) and its tests.
`DomainUserLand` and `DomainSystem` are used by align_tools, proxy fallback
search, and the semantic-similarity tools — untouched. Delete the domain, its
case in `index.go:440-456`, `domain_visibility.go`, and rows in
`domain_visibility_test.go` / `search_domain_test.go`.

### 4.6 Registration, prompt, and wiring

- `cmd/mcp-server-magictools/main.go`: `activePipelineEnabled` (`:77`,
  `:1581-1609`), `checkPipelineServers` (`:1620-1635`),
  `RegisterPipelineTools(app.server)` (`:462`, comment "PM TOOLS" at
  `:461-462`), RECALL wiring comment at `:395`.
- `internal/handler/handlers.go:46,62-67`: `PipelineEnabled`,
  `pipelineSessions`, `pipelineSessionsOnce`, `pipelineInstanceNonce`,
  `pipelineTestCountStep`, `pipelineTestInjectStage`. `loopbackHandlers`
  stays (used by the general proxy loopback dispatch).
- `internal/handler/constants.go`: `toolExecutePipeline`,
  `toolValidatePipelineStep`, `toolGenerateAuditReport`,
  `urnMagictoolsGenerateAuditReport` and the `urn*` orchestration
  constants (`urnGoModernizer*`, `urnBrainstorm*`). Verified 2026-12-15: the
  only non-pipeline reader is the mutation-mandate block in
  `proxy_pipeline_helpers.go:142-145` (`urnBrainstormAntithesisSkeptic`,
  `urnGoModernizerGenerateImplPlan`), which §4.1/§8.2 may drop — if it
  survives, those two constants stay with it. Everything else lives in
  deleted files.
- `internal/handler/inventory.go`: the four tool entries
  (~lines 400-543). Own-tool surface drops 18 → 14.
- `internal/handler/prompts.go:13-40`: the `pipeline-start` prompt; after
  removal `RegisterPrompts` registers nothing (decide: delete the function +
  its call at `main.go:463`, or leave the empty shell — MADR to decide).
- `internal/handler/prompts_middleware_helpers.go` — verified 2026-12-15:
  no reference to the pipeline (zero grep hits); it stays untouched.

### 4.7 Tests that reference the pipeline but stay (edited)

`coverage_test.go:39`, `list_tools_register_test.go:13,24`,
`register_inventory_lock_test.go:42` (register the four tools to satisfy
"every registered tool is exercised" assertions); `inventory_titles_test.go:27-30`,
`inventory_annotations_test.go:36-37` (per-tool rows); `hydrator_*_test.go`
(stage-tag cases); `db/domain_visibility_test.go`, `db/search_domain_test.go`
(domain rows); `schema_refresh_phase2_test.go` (comment only);
`common_test.go` does not reference it (verified). The `magictoolstestseam`
build tag stays (used by the LLM-pool seam and inventory tests); only the
`pipeline_*_testseam.go` files go.

## 5. Documentation and records to touch

- `README.md` — "multi-server DAG pipeline" (line ~56), "Pipeline tools are
  visible but return `pipeline_disabled`…" (line ~190).
- `docs/guides/mcp-tools.md` — "Pipeline tools" section (~lines 88-118),
  prompt mention (~line 193), and the `pipeline_disabled` guidance.
- `docs/guides/getting-started.md` — "18 native tools, one `pipeline-start`
  prompt" → 14 tools, zero prompts (line ~110).
- `docs/guides/repository-assessment.md` — "18 native tools, a
  `pipeline-start` prompt" (line ~48).
- `docs/guides/dashboard-and-observability.md` — tab 3 "Orchestration & DAG"
  (line ~34).
- `docs/guides/mcp-tools.md` / `configuration.md` — `MCP_GO_BIN_PATH`
  documentation (used only by pipeline build validation via `go_binary.go`;
  the env var is also named in `config/templates.go` comments as an
  AST-tools knob — reconcile or delete those comments).
- `docs/README.md` — no new rows needed beyond this report's row; guides are
  edited in place.
- Historical records (`0005`, `0009`, `0013`, `0014`, `0015`, `0025`, `0036`,
  `0039`, `0044`, `0048`) cite the pipeline; they are **not** rewritten. The
  new MADR supersedes forward references.
- `Makefile` — comment at `:63` mentions "pipeline test seams"; reword.

Not touched: `.github/workflows/*`, `scripts/`, `scripts/magictools_smoke/`
(no references, verified), `.golangci.yml`, `docs/decisions/*` history.

## 6. The dashboard tab

`cmd/mcp-server-magictools/dashboard_views_mid.go` — tab 3 "Orchestration &
DAG" (`dashboard.go:70`) renders `renderPipelineOpt` (Squeeze/HFSC/CSSA
metrics — **live, pipeline-independent**), `renderExecutionCascade`,
`renderStructuralEntropy`, `renderPayloadInspector`, `renderSelfHealing`
(all fed by `dag_status`, i.e. dead once the tracker goes), and a static
"Waiting for real-time compose_pipeline DAG data…" empty state. Options:
(a) delete the tab and its renderer, (b) keep the tab, keep only the
Squeeze/HFSC/CSSA cards, drop `dag_status` from `snapshot_helpers.go:84`.
(b) is less throwaway and matches what the tab actually shows that is still
real. Owner call; the PLAN should pick one explicitly.

## 7. Data persistence residue

- BadgerDB `pipeline-session:*` keys from prior runs survive deletion of the
  store. Nothing will read them (keys are only read via
  `db.PipelineSessionStore`). Decide in the MADR: delete-on-startup sweep,
  one-off `magictools admin`-style cleanup, or leave (harmless bytes).
  Badger has no per-prefix delete in the codebase today; adding one is new
  code.
- Bleve: bump `bleveSchemaVersion` v7 → v8 (§4.2); the index rebuilds itself.
- No other on-disk formats change. Badger JSON for `ToolRecord` gains no
  required fields; dropped fields are ignored on read.

## 8. Risks and open questions for the owner

1. **PROXY-M2 fail-closed firewall** (§4.3): with the role tag gone, either
   the verb list becomes the mutator test, or the firewall fails closed for
   all tools on infrastructure error, or it reverts to warn-and-proceed.
   This is a security posture choice, not a refactor detail.
2. **Mutation-mandate depth bound** (§4.1): keep a small replacement counter,
   or drop the bound with the tracker. Dropping it removes the only hard cap
   on `mutation_required` cascades in the proxy path.
3. **Bleve v8 rebuild** (§4.2): accepted? It forces a one-time full reindex
   at next start and retires the `role`/`requires`/`triggers` match legs
   from general search (small ranking change; "MUTATOR" as a query word
   stops matching tagged tools — which no longer exist anyway).
4. **Dashboard tab** (§6): delete tab, or keep the live Squeeze/HFSC/CSSA
   cards and drop the DAG half?
5. **Synthetic-intent feedback loop** (§3): delete `IndexSyntheticIntent` /
   `SearchSyntheticIntents` / `intent_cache` / `mineServerRecallPatterns`
   outright (recommended — dead without the pipeline), or keep the machinery
   dormant? Deleting also simplifies `pruneSyntheticDocs` to `hfsc_trace`.
6. **`Prompt` surface**: zero MCP prompts after removing `pipeline-start`.
   Any client relying on it breaks loudly at list time (acceptable?).
7. **`validate_pipeline_step` / `cross_server_quality_gate` /
   `generate_audit_report`** are in scope per "DAG-related shit gone gone".
   Confirm all three go (they cannot function without the pipeline types).
8. **Sequencing**: do this after the in-flight 0048 Phase 0 and 0045 work
   land, to avoid fighting over `docs/README.md`, `Makefile` comments and
   `main.go`. The removal touches `main.go`, `Makefile` and the tool
   inventory; doing it mid-flight invites conflicts.
9. **Stale `pipeline-session:*` Badger keys** (§7): sweep, or tolerate.

## 9. Effort estimate (not a plan)

Mechanical deletion (§2): 1–2 days. Entangled edits (§4.1–4.6) plus Bleve
v8 bump and docs (§5): 2–4 days including verification, with the PROXY-M2
decision (§8.1) as the only potentially design-flavored task. Total
~3–6 days plus review. The MADR should carry a state table with one row per
§4/§8 decision; the PLAN maps one-to-one onto those rows. Report the actual
numbers in the PLAN's execution record — do not trust this estimate over the
verified file list.

## 10. Verification of this report

- Facts: `grep`/`git grep` over the working tree on 2026-12-15; `wc -l`;
  `git ls-files` (87,341 Go lines; 275 test files); inventory count from
  `internal/handler/inventory.go` (18 tools); no references to the four tools
  or `pipeline-start` in `.github/`, `scripts/`, `scripts/magictools_smoke/`,
  or the Makefile beyond a comment.
- `bleveSchemaVersion` mechanism read at `internal/db/index.go:307,350-377`.
- Not done: no build or test run; no service interaction; line numbers will
  rot; the tree is moving under 0048/0045 as this is written.
- Absence claims are bounded by the greps shown, not by exhaustive proof.
