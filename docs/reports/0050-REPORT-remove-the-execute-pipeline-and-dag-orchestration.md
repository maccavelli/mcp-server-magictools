---
status: complete
date: 2026-12-15
---

# Removing the execute_pipeline DAG orchestration: scope and risk

## Purpose and authority

The owner wants the `execute_pipeline` machinery — the DAG-composing `execute_pipeline`
tool, its sibling pipeline tools, and the DAG functionality they stand on —
removed from this repository. This report measures what that removal touches.
It decides nothing and authorizes nothing. The removal itself needs a MADR and
a PLAN; this document is the evidence those records would start from.

Everything below was verified by reading and grepping the tree on
2026-12-15. No build, test, or binary was run. Line counts are from
`wc -l` at the time of writing; treat them as ±a few percent. The working
tree carried the owner's uncommitted work for the 0045 smoke gate and the
0048 fleet move (per `docs/README.md`, 0048 is in progress with Phase 0
running); the Go sources cited here were not part of it. This report and its
`docs/README.md` row are the only files added.

## Verdict up front

The removal is larger than "delete a tool." It is a clean architectural cut
with a small number of genuinely awkward joints.

- A dedicated, self-contained core of **~8,112 lines across 37 files**
  (~9.3% of the 87,341 lines of Go in the module) can be deleted outright,
  carrying ~2,700 lines of tests with it.
- A second, smaller ring of code **references the pipeline but serves the
  general proxy path too** and must be edited, not deleted: the DAG telemetry
  counter on the proxy hot path, the `MUTATOR` role special cases, the Bleve
  `requires`/`triggers`/`role` index fields, and the dashboard tab.
- Four MCP tools (`execute_pipeline`, `validate_pipeline_step`,
  `cross_server_quality_gate`, `generate_audit_report`) and one MCP prompt
  (`pipeline-start`) disappear from the tool surface; 18 native tools become
  14.
- Nothing in CI, the smoke gates, or Dependabot-style automation references
  the pipeline tools. Documentation in `README.md`, `docs/guides/` and
  `docs/README.md` does.
- The two risky residues are (a) the `GlobalDAGTracker` counter calls wired
  into every proxied call and (b) the Bleve DAG-field queries feeding general
  tool search. Both need an explicit owner decision, not a drive-by edit.

## 1. What exists today

`execute_pipeline` is one of four "pipeline" tools registered unconditionally
in `internal/handler/pipeline_tools.go` (`RegisterPipelineTools`, line 37),
called from `cmd/mcp-server-magictools/main.go:462`. They are gated at call
time by `PipelineEnabled` (`handlers.go:46`, set at `main.go:77, 1581-1609`),
which is true only when the Recall, Brainstorm and Go-Modernizer sub-servers
are all online (`checkPipelineServers`, `main.go:1623`). When disabled they
return a `pipeline_disabled` result.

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
Session identity uses `util.GeneratePipelineSessionID` (`internal/util/pipeline_id.go`).

## 2. The dedicated, deletable set (~8,112 lines, 37 files)

Production code (~5,425 lines):

| File | Lines | Role |
| --- | ---: | --- |
| `internal/handler/execute_pipeline.go` | 1122 | Orchestrator entry point, run loop, build validation (`go build` via `mcpGoBinary`) |
| `internal/handler/pipeline_tools.go` | 614 | Tool registration, swarm-bidding composition, `validate_pipeline_step`, `cross_server_quality_gate` |
| `internal/handler/pipeline_session.go` | 382 | Session + Socratic verdict model |
| `internal/handler/pipeline_swarm_helpers.go` | 386 | Swarm scoring/qualification |
| `internal/handler/execute_pipeline_run_helpers.go` | 339 | Step execution loop |
| `internal/handler/execute_pipeline_session.go` | 306 | Session lifecycle, continuation, reject path |
| `internal/handler/audit_report_helpers.go` | 251 | Audit-report assembly (used only by `generate_audit_report`) |
| `internal/db/pipeline_session.go` | 395 | BadgerDB session store (`pipeline-session:` prefix), 50-session cap, 24 h planned lifetime |
| `internal/handler/execute_pipeline_gate.go` | 148 | Argument gate / mode classification |
| `internal/client/pipeline_taxonomy.go` | 156 | `[ROLE:]`/`[PHASE:]` tag parser hydrating tool records at sync time |
| `internal/dag/bm25.go` | 181 | Scoring (only consumer: pipeline composition) |
| `internal/handler/pipeline_dag_resolve_helpers.go` | 194 | DAG expansion (trifecta, mandatory planner/reporter, dependency loop) |
| `internal/handler/proxy_pipeline_helpers.go` (partial — see §3) | 264 | loopback dispatch, response-cache helpers, mutation mandate |
| `internal/handler/pipeline_dag_helpers.go` | 91 | Role-index/contract-mismatch helpers |
| `internal/handler/execute_pipeline_compose_helpers.go` | 88 | Compose-time search over `DomainPipelineOrchestration` |
| `internal/handler/generate_audit_report.go` | 88 | `generate_audit_report` |
| `internal/dag/dag.go` | 74 | DAG types |
| `internal/dag/bm25_helpers.go` | 69 | BM25 helpers |
| `internal/dag/edge_weights.go` | 43 | Edge weighting |
| `internal/handler/execute_pipeline_session_testseam.go` | 48 | Test seam (`magictoolstestseam` tag) |
| `internal/db/pipeline_session_testseam.go` | 45 | Test seam (`magictoolstestseam` tag) |
| `internal/telemetry/dag_metrics.go` | 270 | `GlobalDAGTracker` (see §3.1 — entangled) |
| `internal/handler/go_binary.go` | 115 | `go` binary resolution, exists solely for pipeline build validation |
| `internal/util/pipeline_id.go` | 20 | Session ID generator |

Tests (~2,687 lines, removed with the code):

`internal/dag/{dag_sort_test,bm25_test,edge_weights_test}.go`,
`internal/handler/{execute_pipeline_test,execute_pipeline_contract_test,execute_pipeline_extra_test,pipeline_tools_test,pipeline_tools_cycle_test,pipeline_session_test,pipeline_session_store_test,pipeline_schema_validator_test,go_binary_test}.go`,
`internal/db/pipeline_session_test.go`, `internal/telemetry/dag_metrics_test.go`.
`pipeline_schema_validator_test.go` also defines `jsonschemaCompile`, used by
`pipeline_session_store_test.go`; both go together.

## 3. Entangled code: edit, don't delete

### 3.1 `GlobalDAGTracker` is wired into the general proxy hot path

`internal/telemetry/dag_metrics.go` is not pipeline-only. Call sites outside
the pipeline:

- `internal/handler/proxy_handlers.go:356-357,399` — every cache HIT/MISS on a
  proxied call increments DAG counters; `proxy_handlers.go` lines around 356
  are in the shared `executeProxyPipeline` path, not pipeline-only.
- `internal/handler/proxy_pipeline_helpers.go:27,46-50,255-256` — same for the
  loopback dispatch path (`proxyExecuteLoopback`), which serves any
  `call_proxy` targeting a magictools-native tool, not just the pipeline.
- `internal/handler/proxy_pipeline_helpers.go:134-150` — the
  `IncrementMutationDepth` "Topological Evolution" guard: any downstream
  response containing `"mutation_required":true` bumps a depth counter capped
  at 3, after which the mutation is dropped and logged. **This is a safety
  bound on the general proxy path, not pipeline machinery.** Deleting
  `dag_metrics.go` removes it.
- `internal/client/snapshot_helpers.go:84` — exports `dag_status` into the
  dashboard snapshot.
- `internal/handler/proxy_pipeline_helpers.go` also holds
  `proxyExecuteLoopback`, `cloneProxyResult`, `proxyCheckResponseCache`,
  `proxyEvaluateSqueezeBypass`, `proxyIsRingBufferTarget`,
  `responseContainsMutationRequired`, `proxyHandleMutationMandate` — the
  filename lies; only the `telemetry.GlobalDAGTracker.*` calls and the
  mutation-depth block belong to the DAG world. The rest must stay.

Decision needed: (a) delete the tracker and the mutation-depth guard with it,
(b) keep a small replacement counter for the mutation-mandate bound, or
(c) strip the tracker to a no-op. Related: `dashboard_views_mid.go:119-152`
(`buildOrchestrationTab`) renders `dag_status`; the tab's other cards
(Squeeze Writer, HFSC Fragmenter, CSSA Offload via `renderPipelineOpt`) are
live HFSC/CSSA telemetry and must move or the tab dies with the DAG.
`cmd/mcp-server-magictools/dashboard.go:70` labels tab 3 "Orchestration & DAG".

### 3.2 The `MUTATOR` role leaks into the general path

`ToolRecord.Role` is hydrated at sync time by
`client/sync_save_helpers.go:211` (`hydrateRoleAndPhase`, from
`pipeline_taxonomy.go`). Consumers outside the pipeline:

- `internal/handler/proxy_service_timeout.go:19` — `Role == roleMutator`
  raises the proxy timeout floor to 600 s.
- `internal/handler/proxy_handlers.go:392` — logs a line when a MUTATOR-tagged
  tool is dispatched.
- `internal/handler/align_tools_helpers.go:88-100` — `alignIsMutativeTool`
  prefers `Role == roleMutator`, else falls back to a verb list.

If the taxonomy hydration is deleted, these silently degrade to "no record
has a role" (timeout never escalates; the align_tools fallback still works via
verbs). Either keep `hydrateRoleAndPhase` + the role constants, or replace the
timeout rule with the verb heuristic. Not a delete-and-forget.

### 3.3 Badger/Bleve index fields exist for the DAG — and for search

- `internal/db/index.go` — `BleveToolDocument` carries `requires`, `triggers`,
  `role` ("DAG discovery fields wired into the lexical query");
  `ToolRecord` carries `Role`, `Phase`, `Requires`, `Triggers`,
  `Input/OutputContract` (lines ~80-140).
- `internal/db/index_query.go:90-104,192` — `buildDAGDiscoveryQueries` adds
  `requires`/`triggers`/`role` match queries (boost 2.0/2.0/1.5) to **every**
  lexical tool search. `internal/handler/align_tools_*` and `searchTools` use
  this path. Removing the fields changes general search ranking, not just
  pipeline composition.
- `internal/db/badger.go:47-48` (`DomainPipelineOrchestration`),
  `internal/db/domain_visibility.go:40`, `internal/db/index.go:440-446`
  (domain-visible server filter), consumed by
  `execute_pipeline_compose_helpers.go:30` only. Removable as a domain.
- `internal/db/badger.go:103,107` — `DependsOn` comment and taxonomy comment.
  `badger.go:2509` (`triggerKeywordPipeline: serverGlab`) is the GitLab
  "pipeline" keyword for tool discovery — **unrelated, keep**.
- Synthetic intents: `index.go` `SyntheticIntent`, `IndexSyntheticIntent`,
  `SearchSyntheticIntents`; fed by (a) deterministic `generateSyntheticIntents`
  in `sync_save_helpers.go` (keep) and (b) the recall-trace feedback loop in
  `intelligence/hydrator_recall_helpers.go:26-46,215-220` and stage keywords in
  `hydrator_sweep_helpers.go:203,226` — both keyed on `execute_pipeline` /
  `generate_audit_report` stage names. Removing the pipeline stops the (b)
  feed; the sweep code becomes dead for new data. Historical recall entries
  with `trace:execute_pipeline` tags remain readable.

Keeping the three Bleve fields costs nothing and keeps search ranking stable;
dropping them is a reindexing decision with a search-quality A/B problem on
top. Recommend keeping the fields and hydration, dropping only
`DomainPipelineOrchestration` (used solely by pipeline compose) — but that is
an owner call for the MADR.

### 3.4 Registration, naming, and wiring to cut

- `cmd/mcp-server-magictools/main.go`: `activePipelineEnabled` (77, 1581-1609),
  `checkPipelineServers` (~1620-1635), `RegisterPipelineTools` call (462),
  comment at 395-396.
- `internal/handler/handlers.go`: `PipelineEnabled`, `pipelineSessions`,
  `pipelineSessionsOnce`, `pipelineInstanceNonce`, `pipelineTestCountStep`,
  `pipelineTestInjectStage` (46, 61-67). `loopbackHandlers` stays.
- `internal/handler/constants.go`: `toolExecutePipeline`,
  `toolValidatePipelineStep`, `toolGenerateAuditReport`, `urnMagictoolsGenerateAuditReport`,
  `role*` constants (36-43, used elsewhere — keep or narrow per §3.2),
  `phase*` if present, `KeyPipeline*` if any.
- `internal/handler/inventory.go`: 4 tool entries (roughly lines 400-543) →
  own-tool surface drops 18 → 14.
- `internal/handler/prompts.go:13-40` — the `pipeline-start` prompt (the only
  prompt). `RegisterPrompts` becomes empty or disappears.
- `internal/handler/prompts.go` and `main.go:463` must agree.

### 3.5 Tests that reference the pipeline but stay (edited)

`coverage_test.go:39`, `list_tools_register_test.go:13,24`,
`register_inventory_lock_test.go:42` call `RegisterPipelineTools`;
`inventory_titles_test.go:27-30`, `inventory_annotations_test.go:36-37` carry
the four tools' rows; `hydrator_*_test.go` exercise the stage-tag feedback
path; `db/domain_visibility_test.go` and `db/search_domain_test.go` use
`DomainPipelineOrchestration`. These shrink or move with the cut. The
`magictoolstestseam` build tag is used outside the pipeline too (LLM pool
seam, titles/annotations tests) — the tag stays; only the
`pipeline_*_testseam.go` files go.

## 4. What goes with the tools (and what doesn't)

Removed from the MCP surface: the four tools above and the `pipeline-start`
prompt. `docs/guides/mcp-tools.md` (Pipeline tools section, ~lines 88-118,
and the prompt count at line ~193), `docs/guides/getting-started.md` (18
tools / "one pipeline-start prompt"), `docs/guides/repository-assessment.md`
("18 native tools, a pipeline-start prompt"), `docs/guides/dashboard-and-observability.md`
(tab 3), `README.md` (lines ~56 and ~190: "multi-server DAG pipeline",
`pipeline_disabled` note), and `docs/README.md` rows referencing
0005/0013 need updating. `docs/decisions/0005*`, `0013*` and the mention in
`0014`, `0025`, `0036`, `0039`, `0044`, `0048` are historical records — they
are not rewritten; the new MADR supersedes forward references.

Not affected: FD/HFSC (0044), CSSA (0046), the fleet module move (0048 —
`execute_pipeline` does not appear there), the proxy/loopback machinery,
HFSC dispatch, align_tools, the recall client, or any downstream sub-server.
`grep` finds no reference to the four tools in `scripts/`, `.github/workflows`,
the smoke suites, or `scripts/magictools_smoke/`. The Makefile mentions only
the `magictoolstestseam` tag in a comment ("pipeline test seams") — reword.

## 5. Data persistence residue

- BadgerDB keys with prefix `pipeline-session:` (and the `pipeline-session-nonce`
  style instance markers, if any) remain in existing deployments. Removal
  leaves them as dead bytes. A one-off cleanup (delete by prefix, or leave and
  document) is a decision for the PLAN; nothing else reads them after removal.
- Bleve holds `role`/`requires`/`triggers` field data for every indexed tool;
  whether to keep indexing them is §3.3.
- No schema migration is otherwise required: no `pipeline_*` tables exist
  outside the one prefix.

## 6. Risks and open questions for the owner

1. **Mutation-mandate bound.** Removing `GlobalDAGTracker` deletes the
   3-deep "Topological Evolution" fuse on downstream `mutation_required:true`
   responses. Is that acceptable, or should a 20-line replacement counter
   survive? (Silence here means the fuse goes.)
2. **Dashboard tab.** Tab 3 ("Orchestration & DAG") is mostly non-DAG content
   (HFSC/CSSA/Squeeze metrics) rendered next to the DAG cards. Delete the tab,
   or re-skin it as "Pipeline-free" telemetry with the DAG cards removed?
3. **`generate_audit_report` / `cross_server_quality_gate` /
   `validate_pipeline_step`.** They are registered only inside the pipeline
   group and depend on its types; the report treats all four as in scope.
   Keeping any of them standalone is possible but is scope expansion, not
   removal — say so explicitly if wanted.
4. **Bleve fields and hydration** (§3.3): keep `role`/`requires`/`triggers`
   indexing with unchanged search behavior (recommended), or drop and reindex.
5. **`MUTATOR` timeout escalation** (§3.2): keep the role check (requires
   keeping `hydrateRoleAndPhase` and the role constants) or fall back to the
   verb heuristic in `align_tools_helpers.go:90`.
6. **Recall feedback loop** (§3.3): removing `extractDAGFromEntries` and the
   stage keywords loses the "learn from past pipeline runs" path; that path is
   inert once the pipeline never emits the stage tags. Confirm deletion rather
   than dormancy.
7. **Stale data**: delete `pipeline-session:*` keys in the same change, or
   tolerate them forever?
8. **`go_binary.go`** exists only for pipeline build validation
   (`MCP_GO_BIN_PATH`); `docs/guides/mcp-tools.md` and `config/templates.go`
   comments mention it in pipeline/AST context. Deleting it changes the
   documented `MCP_GO_BIN_PATH` contract — confirm no other consumer.
9. **Ordering vs. the 0045/0048 work in flight**: the uncommitted 0045
   smoke-gate changes and the 0048 fleet move (Phase 0 in progress as of this
   writing) are orthogonal to this removal, but they touch `main.go`-adjacent
   wiring, `Makefile`, docs and tests — sequencing this removal after that
   lands avoids conflicts and double-touching `docs/README.md` and the tool
   inventory. The removal itself must not start before its MADR/PLAN pair
   exists (repo rule).

## 7. Effort estimate (not a plan)

Mechanical deletion is 1–2 days: delete the §2 set, fix compile errors at the
§3 edit points, regenerate inventory snapshots, run `go build`, `go vet`,
`make test`, `golangci-lint`. The real work is §3 and §6: the proxy hot path,
the dashboard tab, search-index semantics, and the doc sweep — call it
2–4 days including review and record updates. Follow the repo's gates: MADR
first, then PLAN, and every number above re-verified at PLAN time (file set
and line counts will drift).

## 8. Verification of this report

- Facts: `grep`/`git grep` over the working tree on 2026-12-15; `wc -l` for counts;
  `git ls-files` for totals (87,341 Go lines; 275 test files); inventory of
  tools from `internal/handler/inventory.go` (18 entries); no pipeline
  references found in `.github/`, `scripts/`, or `scripts/magictools_smoke/`.
- Not done: no build or test run; no check of the live service (none was
  needed and none was attempted); line numbers will rot.
- Absence claims ("no CI reference") are bounded by the greps shown, not by
  exhaustive proof.
