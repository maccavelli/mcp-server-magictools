---
status: proposed
date: 2026-12-20
decision-makers: repository owner
consulted: "2026-12-20 design discussion (all sign-off points recorded as D-rows); pre-design code reads 2026-12-20: align_tools pipeline (internal/handler/align_tools_*.go, proxy_handlers.go), fusion search and its embedding site (internal/db/search_fusion_helpers.go), the dispatch choke point (executeProxyPipeline, reached by call_proxy and by align_tools inline execution), the Embedder interface and provider set (internal/vector/client.go: gemini/openai/voyage/ollama), vector engine and its already-called search path, TriggerMap/AnalyzeIntent (internal/db/badger.go:2615), and 0056-MADR (this record sequences after it). No user prompt is ever visible to this process; intent signals are the agent-supplied align_tools query, an optional user_prompt passthrough, or nothing."
informed: "0056-MADR and 0056-PLAN (this record lands after that removal); 0053 (no interaction); recall (unaffected)"
---

# Tool-call learning intelligence for align_tools ("call memory")

## Context and Problem Statement

MagicTools routes an agent's tool calls by embedding `align_tools` queries against a Bleve+HNSW hybrid and scoring by confidence. Nothing improves from experience: a tool that succeeds 95% of the time for a query class ranks no better than one that fails 80%. The removed pipeline had a learning loop, but it was bolted to the DAG executor, leaked into a synergy store, learned only from pipeline runs, and has been deliberately withdrawn by 0056. The owner wants a purpose-built replacement with three properties the old one lacked: **bounded and optional** (active only when an embedding model is configured), **schema-driven and red-first** (versioned records, tests written before implementation), and **targeted at what measurably matters here** — the `align_tools` fast path and intent inference — not a general learning framework.

## Decision Drivers

- Learning is worthless if it can regress routing silently: every effect must be bounded, gated, and observable, defaulting to zero effect (`shadow`).
- No generative model may sit in the dispatch path; embeddings only, and they already exist for search.
- Privacy posture: nothing that identifies the user's work may be persisted in recoverable form. Embeddings only — never the query text, never the user prompt text.
- One dispatch site (`executeProxyPipeline`) is reached by both `call_proxy` and inline execution; instrumenting anything else double-counts.
- Learned state is derived data: pruneable, re-derivable by replaying traffic, never authoritative.

## Considered Options

1. **Call memory (this record)** — local, bounded, embedding-keyed event log; boosts for ranking; Wilson lower bound for the inline gate; shadow-by-default.
2. **Revive and scope-down the 0056 synergy machinery** — smaller diff. Rejected: its storage layout, dual-purpose tool/DAG roles and test debt are exactly what 0056 removes; resurrecting it re-creates the ambiguity this record exists to avoid.
3. **LLM-in-the-loop re-ranking** — best-case quality, wrong cost shape and an availability dependency; also untestable deterministically.
4. **Nothing** — safest, and leaves the inline fast path as static heuristics forever.

## Decision Outcome

Chosen option: **Option 1**, with the owner's rulings folded in (2026-12-20): shadow-by-default with a config toggle, embeddings-only persistence, conservative defaults, raw-prompt capture in scope via explicit passthrough, and landing **after** 0056.

### D-rows (decided 2026-12-20 unless marked open)

| ID | Decision | Test (red first) |
| :--- | :--- | :--- |
| D1 | New package `internal/learning`. Imports `internal/{db,vector,telemetry,config}` only. No DAG-era types, no `ToolRecord` mutation | package compiles with the 0056 tree; import lint |
| D2 | Gate: learning is active iff `intelligence.vector_enabled` **and** an embedding provider is configured **and** `intelligence.learning_mode != "off"`. `learning_mode` ∈ `shadow` (default) \| `on` \| `off` | `TestLearningInactiveWithoutEmbedder`, `TestLearningOffHardStops`, `TestLearningShadowComputesButDoesNotApply` |
| D3 | Storage: Badger prefix `learn:evt:`; one record per event, schema v1: `{v, ts, tool_urn, server, outcome, error_class, latency_ms, emb []int8 + scale float, emb_model, intent_source, attribution, cached, query_hash}`. `query_hash` is sha256 of the normalized intent — dedup/debug only, not reversible to text. **No text of any kind is stored** | `TestEventRoundTrip`, `TestEventSchemaVersionRefused` (v≠1 ⇒ dropped + counted), `TestNoTextFields` (marshaled record contains no query-derived substrings) |
| D4 | Capacity & retention: ring cap `learning_max_events` (default 20,000 ≈ 30 MB), prune on write; age cap `learning_retention_days` (default 90). Events from a different `emb_model` are invalidated on load and on write | `TestRingCapPrunesOldest`, `TestRetentionPrune`, `TestModelChangeInvalidates` |
| D5 | Embedding source: reuse the fusion search embedding when learning is active and the fusion path ran (passed via context), else one extra `Embed` per `align_tools` call. No third embedding path is written | `TestNoDuplicateEmbedWhenFusionEmbeds`, `TestFallbackEmbedWhenFusionSkipped` |
| D6 | Attribution chain: (1) explicit `learning_token` returned in `align_tools` result `_meta`, echoed by the host in `call_proxy` `_meta["magictools/learning_token"]`; (2) per-session last-align map, TTL 60 s, cap 256 sessions; (3) URN-only fallback. Every event records `attribution ∈ {token, session, urn_only}` | `TestAttributionPrecedence`, `TestSessionFallbackExpiry`, `TestTokenEchoRoundTrip` |
| D7 | Raw prompt: `align_tools` accepts optional `user_prompt` (string, ≤ 1024 bytes, truncated) **and** honors `_meta["magictools/user_prompt"]`; argument wins. When present its embedding drives conditioning and the event is tagged `intent_source=user_prompt`; else `intent_source=query`. The text is used in-process for the embed call and discarded; never logged, never persisted | `TestUserPromptOverridesQuery`, `TestUserPromptNeverLogged`, `TestUserPromptOverCapTruncated`, `TestNoPromptMetaNoBehaviorChange` |
| D8 | Outcome classification at `executeProxyPipeline` only (covers `call_proxy` and inline execution): `err==nil && !res.IsError` ⇒ `ok`; `IsError` ⇒ `tool_error`; context/`timeout` ⇒ `timeout`; other err ⇒ `transport_error`; `error_class` via `intelligence.ClassifyError`. Cache hits are `ok` with `cached:true` | `TestOutcomeClassificationTable`, `TestCacheHitRecordsOkCached`, `TestBothPathsInstrumented` |
| D9 | Boost (on-mode only): after fusion/PRF, before cache store — for each candidate, sum `sim ≥ 0.6`-weighted `cos` × decay(age; half-life 14d) × ±1 over that tool's events; boost = `tanh(Σ) × learning_boost`, default `learning_boost=0.10`, hard cap 0.15. Shadow mode logs the would-be ordering and applies nothing | `TestBoostMonotonicInSuccessRate`, `TestBoostCapped`, `TestShadowLeavesOrderUnchanged`, `TestBoostIgnoresLowSim` |
| D10 | Inline gate (on-mode only): for non-verb-list tools, if ≥ 20 attributable events for the tool with `sim ≥ 0.6` exist and Wilson lower bound < 0.90, inline execution is vetoed (fall back to discovery) even if the static confidence rule passes; if LB ≥ 0.90, the non-mutative ×0.75 gap relaxation becomes ×0.60 (floor 0.10 retained). Off-mode/shadow: no effect. Learning can only tighten or modestly loosen within the existing floor — never create inline execution from nothing | `TestInlineVetoBelowLB`, `TestInlineLoosenAboveLB`, `TestBoostNeverBelowStaticFloor`, `TestLearningNeverCreatesInline` |
| D11 | Write path: bounded channel (capacity 256) + single flusher goroutine batching to Badger; when full, drop the event and increment `learning_events_dropped_total`; never blocks dispatch | `TestDropCounterIncrementsUnderFlood`, `TestDispatchNeverBlocks` |
| D12 | Telemetry (no new MCP tools, no new dashboard panels in v1): counters `learning_events_total{outcome,cached}`, `learning_boosts_applied`, `learning_inline_vetoed`, `learning_inline_relaxed`, `learning_events_dropped_total`; gauges `learning_events_stored`, `learning_oldest_event_age`; a `learning` section in self-check output; one row in `get_metrics` | `TestMetricsRegistered`, selfcheck golden updated |
| D13 | Persistence zones: events in Badger `learn:evt:*`; aggregate scores are recomputed in memory from events at boot (no persisted aggregates, no dual-write skew); prune-on-write keeps both within budget | `TestBootRehydratesFromEvents`, `TestNoAggregateKeysWritten` |
| D14 | Replay harness (CI-gated): a fixture of ≥ 200 synthetic (query → tool, outcome) triples; asserts top-1 accuracy and inline-precision ≥ static-gate baseline after replay with outcomes applied. Ships as `internal/learning/replay_test.go` + `testdata/` | the harness test itself |
| D15 | Rollout: default `shadow`; flip to `on` is a config edit, never a code change; docs state the recommended soak (≥ 7 days of shadow telemetry reviewed, then opt in per host). Deleting `internal/learning` + its `_meta` emission fully reverts to 0056 behavior | documented in guide; rollback is one config key |
| D16 | Sequencing: after 0056 lands (owner ruling 2026-12-20). This record's PLAN is written after 0056 executes | — |
| D17 | Out of scope, explicitly: argument prediction, per-host personalization, cross-install aggregation, any LLM judge or generation, native-tool (sync_servers et al.) learning, the deleted synergy machinery, a dashboard panel | — |

## Consequences

* Good: ranking and the inline gate improve from the host's own traffic; zero new network calls; the failure modes are observable (counters) and reversible with one config key.
* Good: memory bounded by construction (ring + retention); poisoning bounded by per-tool attribution (one noisy tool cannot swamp others; `query_hash` enables dedup of repeated identical submissions).
* Good: privacy posture is strictly stronger than the pre-0056 state (no intent strings persisted at all).
* Bad: ranking divergence between hosts (each learns its own traffic) — acceptable, documented; boosted reordering can surprise an agent that diffs `align_tools` outputs across runs.
* Bad: cold start is a no-op (by design); short-lived or ephemeral homes never accumulate events.
* Neutral: cache hits become learning-positive signals only when followed by success at dispatch; the alternative (never counting cached hits) was rejected as unmeasurable bias toward rarely-reused tools.

## Confirmation

Plan encodes: all D-row tests red-first; `go test ./...` green; replay harness passes with a ≥ 5-point top-1 improvement on the fixture (else the boost stays at 0.10 and the PLAN records why); a week of shadow telemetry reviewed before any host flips to `on`; `git grep` proves no query-text persistence path; docs/guide updated; this record flips to `implemented` in the closing commit.

## More Information

- 0056-MADR (why this replaces, not resurrects, the synergy store); 0056 is also the sequencing gate (D16).
- The `learning_token` is additive `_meta`; MCP hosts that drop unknown `_meta` degrade silently to session attribution — no error, no user-visible change.
- `user_prompt` is honored only from `align_tools` arguments or `_meta`; it is not logged at any level (D7). Hosts that cannot or will not pass it get `query`-conditioned learning, which is the documented default behavior for every MCP host today.

### Research (2026-12-24)

[0057-REPORT-tool-learning-optimization-and-hardening-research.md](../reports/0057-REPORT-tool-learning-optimization-and-hardening-research.md)
re-grounds this record against the tree at `289b3c1`, measures the candidate kernels on a scratch clone, and
proposes five optimization and five hardening candidates. **None is decided.** Each is a draft row below for the
owner to rule on; the rows above stand unchanged until then, and this record stays `proposed`. The report's
"Open questions for the owner" carries the seven rulings the drafts need.

| Draft | From | Proposed (not decided) | Rows it would amend |
| :--- | :--- | :--- | :--- |
| D18 | O1 | One query vector per align call: a memo keyed on the embedder sentinel, task type and normalized text, single-flight; learning reads it and never calls `Embed`; PRF expands in vector space (Rocchio) instead of embedding a second string; the align cache key is normalized | D5 |
| D19 | O2 | Events held in memory as a per-tool int8 matrix and scanned exactly; leading-256-dimension storage only for embedders declared Matryoshka-trained | D3, D4, D13 |
| D20 | O3 | One kernel-weighted, decayed Beta-Bernoulli posterior per (query, tool) feeds both the boost (volume-normalized) and the inline gate (Wilson bound on effective counts) | D9, D10 |
| D21 | O4 | Keys `learn:evt:<big-endian ts><seq>`, retention by Badger TTL, cap deletes in the flusher's batch, model change by `DropPrefix` | D4, D11, D13 |
| D22 | O5 | Shadow events carry the dispatched tool's static and learned ranks; the soak is judged by a replay estimate, not by review alone | D12, D14, D15 |
| D23 | H1 | The inline gate reads the static score; the learned boost is applied after the align cache read, never stored in it | D9, D10 |
| D24 | H2 | URN-only events never feed routing; per-source contribution caps and `query_hash` dedupe; relaxation only for tools on a read-only allowlist, veto only until one exists | D6, D9, D10 |
| D25 | H3 | A fixed outcome-to-label table: only `TOOL_ERROR` counts against routing; schema, availability, boot, timeout and budget outcomes weigh 0; a cached hit counts once; typed errors classified before strings | D8 |
| D26 | H4 | A fixed latency budget for learning on the request path, failing open; an automatic trip to `shadow` on a measured regression; deterministic `AnalyzeIntent` order, URN tie-breaks and an injected clock | D2, D5, D11, D15 |
| D27 | H5 | Stored vectors acknowledged as invertible; `user_prompt` embedded only by a local provider unless egress is enabled explicitly; `query_hash` keyed (HMAC) per install | D3, D7, Consequences |
