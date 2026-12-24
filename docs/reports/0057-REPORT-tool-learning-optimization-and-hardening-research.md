# Optimize and harden tool-call learning and align_tools: research

Date: 2026-12-24. Associated record:
[0057-MADR-tool-call-learning-intelligence.md](../decisions/0057-MADR-tool-call-learning-intelligence.md) (`proposed`, no PLAN).
Inherits from [0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md](../decisions/0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md) (`accepted`, not yet built).

This report records observations, measurements and candidate changes. It decides nothing. Each candidate
is offered to 0057 as a draft D-row; the owner rules on them in that record.

## Summary

Five optimization enhancements and five hardening improvements, each grounded in the tree at `289b3c1`
and in 0057 as written on 2026-12-20:

| ID | Kind | One line | 0057 rows |
| :--- | :--- | :--- | :--- |
| O1 | optimization | one query vector per align call: a memo shared by fusion, retry and learning, and vector-space PRF in place of a second embed | D5; new D18 |
| O2 | optimization | event memory as an in-memory per-tool int8 matrix, scanned exactly; Matryoshka width only where the model supports it | D3, D4, D13; new D19 |
| O3 | accuracy | one kernel-weighted Beta-Bernoulli posterior feeds both the boost and the inline gate, normalized for volume and decayed alike | D9, D10; new D20 |
| O4 | efficiency | Badger layout: time-ordered keys, native TTL for retention, cap deletes inside the flusher's batch | D4, D11, D13; new D21 |
| O5 | accuracy | shadow soak measured, not eyeballed: log the dispatched tool's rank, score the learned policy with a replay estimator | D12, D14, D15; new D22 |
| H1 | hardening | keep the static score for the inline gate; apply the learned boost after the align cache, never inside it | D9, D10; new D23 |
| H2 | hardening | feedback-loop, popularity and poisoning bounds: per-tool caps, attribution weights, loosening only for known read-only tools | D6, D9, D10; new D24 |
| H3 | hardening | label only routing-relevant outcomes; classify errors from typed errors before strings | D8; new D25 |
| H4 | hardening | latency budget, automatic trip to shadow, determinism (map-order server pick, clock, ties) | D2, D5, D11, D15; new D26 |
| H5 | hardening | privacy: stored query vectors are invertible, `user_prompt` leaves the host on remote providers, `query_hash` is guessable | D3, D7, Consequences; new D27 |

The ranked recommendation folds H1, H3, H5, O3, O1 and H4 into 0057 before it is accepted, and defers O2,
O4's cap mechanics, O5's propensity weighting and H2's allowlist source to the PLAN or a later record.

## Method and evidence

- Read in full: the 0057 MADR; 0056's MADR rows D10, D12, D35, D38 and D41 (what 0057 inherits).
- Read with line numbers at `289b3c1`: the align_tools handler and helpers, the proxy dispatch path, the
  fusion search, the vector engine and its embedder client, the Badger options and GC tick, `AnalyzeIntent`,
  `ClassifyError`, and the Badger v4.9.1 compaction source from the module cache.
- Measured on a scratch clone of `289b3c1` (never the working tree, never the installed binary or the live
  service): two scratch benchmark files, run on this Mac through `run-heavy`. The tree has one benchmark
  (`internal/redact/redact_test.go:148`) and none in `internal/vector` or `internal/handler`, so
  `go test -run '^$' -bench . ./internal/vector/... ./internal/handler/...` measures nothing as committed.
- Web research on bandits and learning to rank from implicit feedback, quantization, HNSW, fusion, drift,
  LSM expiry, label noise, poisoning, canarying and embedding inversion. Every source is listed under Sources.

## Grounding: align_tools today

The request path, in order (`internal/handler/proxy_handlers.go:103-185`, `align_tools_fetch.go:10-41`):

1. Empty query with no server or category is refused (`proxy_handlers.go:140-145`).
2. Intent pre-filter: `AnalyzeIntent` keyword triggers pick a preferred server and inject it as
   `ServerName` (`proxy_handlers.go:150-157`). `AnalyzeIntent` collects matches into a map and returns
   the map's keys (`internal/db/badger.go:2621-2652`); the caller takes element `[0]`.
3. Align LRU (500 entries, `constants.go:123`; `handlers.go:74`) keyed on the raw query string plus config
   values and a generation counter (`align_tools_resolve_helpers.go:16-29`). The cache is skipped, read and
   written, whenever `arguments` is present (`:32-34`, `:219`), so the inline-execution path never hits it.
4. On a miss: URN fast path and internal exact match (`:44-82`), then `SearchTools` (`:91-95`), which runs
   Bleve and the vector overlay (`internal/db/search_tools_fusion.go:10-17`; overlay
   `search_fusion_helpers.go:18-34`, `SearchWithScores(ctx, query, searchRecallK=20)`).
5. Pseudo-relevance feedback: when the top confidence is below `prfConfidenceSkip` (default 0.7,
   `internal/config/config.go:622-623`) a second `SearchTools` runs on the query plus up to five PRF terms
   (`align_tools_resolve_helpers.go:97-144`, the call at `:121`).
6. Retry without the injected server when the constrained search is empty (`:162-175`, a third `SearchTools`).
7. Internal tool matches appended (`:177-216`); results cached (`:218-228`); failure-anchor penalty and the
   final confidence sort (`:230-249`). 0056 D12 deletes the anchor lookup; D38 keeps the sort.
8. Inline execution (`align_tools_helpers.go:30-87`) when `arguments` are present: gap is `confidenceGap`
   (default 0.4, `internal/config/constants.go:24`), relaxed to `max(gap×0.75, 0.10)` for tools whose name
   misses the mutative verb list (`:40-47`, `:89-104`); the top result must clear the gap, reach
   `scoreThreshold` (default 0.3, `config.go:1256-1257`), sit on a trusted server and not be native (`:48-61`).
   It then calls `executeProxyPipeline` (`:79`).

Scoring. Fusion blends cosine and atan-normalized BM25 with a monotone floor and a 0.05 corroboration bonus
(`internal/db/fusion.go:56-74`); RRF with k=60 is computed for shadow telemetry only (`fusion.go:76-88`).
After fusion every score is multiplied by `1 + (ProxyReliability-1)×0.15 + log1p(UsageCount)×0.02 (+0.10 native)`
(`search_fusion_helpers.go:327-356`; weights `fusion.go:18-25`). Usage is bumped on every `call_proxy`
(`proxy_handlers.go:246-250`) and every success (`:418`). The ranking therefore already rewards popularity.

Vector engine. HNSW from the in-tree fork with `M=32`, `EfSearch=100`, `Ml` left at the library's 0.25
(`internal/vector/store.go:73-86`), cosine via `vek32` (`internal/forks/hnsw/distance.go:14-16`). Every scored
search embeds the query first (`store.go:675-681`) and asks the graph for `k×5` nodes (`:696`), then re-scores
and sorts exactly (`:701-716`). With `searchRecallK=20` (`internal/db/search_domain.go:6`) that is 100
candidates, more than the ~80-tool corpus the ADR-0016 comment sizes for (`store.go:68-70`). No query
embedding is cached anywhere.

Embedder. Gemini, OpenAI, Voyage and Ollama over REST, default width 1536 (`internal/vector/client.go:29-69`).
One HTTP client with a 30 s timeout (`:316-318`) and up to three retries with 1, 2 and 4 s back-off
(`:324-391`): one `Embed` can take up to 4×30 s + 7 s = 127 s unless the caller's context ends first.

Dispatch. `executeProxyPipeline` (`proxy_handlers.go:314`) has two callers, `CallProxy` (`:272`) and inline
execution (`align_tools_helpers.go:79`), pinned by 0056 D35. Inside it: loopback for native tools
(`:338-347`), a response-cache hit returns early (`:349-365`), lazy boot can fail with an error (`:367-370`),
the token-budget breaker returns a result without dispatching (`:401-403`), the downstream call (`:406-411`).
Argument validation for `call_proxy` rejects before the dispatch path is entered (`:252-259`).

Storage. Badger v4.9.1 with `ValueThreshold` 1 MiB (values live in the LSM), `NumVersionsToKeep(1)`, 8 MiB
memtables, ZSTD, 32 MiB block cache (`internal/db/badger.go:494-509`); value-log GC on the GC tick
(`internal/db/gc_helpers.go:37-49`). Error classes come from substring matches (`internal/intelligence/self_correct.go:341-355`).

## Grounding: 0057 as proposed

0057 adds `internal/learning` (D1), active only with an embedder and `learning_mode != off`, `shadow` by default
(D2, D15). Each dispatch outcome at `executeProxyPipeline` (D8) is stored under `learn:evt:` with an int8
query embedding plus scale and no text (D3), capped at 20,000 events or 90 days, invalidated on a model
change (D4). The embedding reuses the fusion one through the context, else one extra `Embed` (D5). Attribution
is token, then a 60 s per-session map, then URN only (D6). An optional `user_prompt` (≤ 1024 bytes) replaces the
query for conditioning and is never logged or stored (D7). The boost sums `cos × decay(14 d) × ±1` over a
tool's events with `sim ≥ 0.6`, then `tanh(Σ) × 0.10`, capped at 0.15, applied after fusion and PRF and before
the cache store (D9). The inline gate vetoes below a Wilson lower bound of 0.90 over ≥ 20 attributable events
and relaxes the non-mutative gap factor from 0.75 to 0.60 above it (D10). Writes go through a 256-slot channel
and one flusher, dropping when full (D11). Aggregates are recomputed from events at boot (D13); a replay
harness of ≥ 200 synthetic triples gates CI (D14).

## Measurements

Scratch clone of `289b3c1`, the session Mac (darwin/arm64, Go 1.27.5), two single-package runs:
`go test -run TestInt8CosineError -bench . -benchtime 1s -count 1 -v ./internal/vector/` (exit 0, 36.4 s) and
`go test -run '^$' -bench . -benchmem -count 1 -v ./internal/handler/` (exit 0, 3.2 s). A first attempt through
`run-heavy` waited behind other sessions' runs for over nine minutes and was stopped before it started. Synthetic
unit vectors with fixed seeds; the numbers size the candidates and do not predict production latency.

Event-memory scan, all 20,000 events (D4's cap), one query, time per scan:

| Width | float32 loop | float32 `vek32.Dot` | int8 | binary (popcount) |
| ---: | ---: | ---: | ---: | ---: |
| 1536 | 39.5 ms | 38.9 ms | 11.2 ms | 0.30 ms |
| 768 | 19.4 ms | 18.6 ms | 5.6 ms | 0.15 ms |
| 256 | 5.7 ms | 4.9 ms | 2.0 ms | 0.057 ms |

- int8 with one scale per vector (D3's encoding): the largest cosine error over 2,000 random pairs at 1536
  dimensions was 0.00104, far below D9's 0.6 similarity cut and D10's 0.90 bound resolution.
- Wilson lower bound: 3.3 ns per evaluation.
- Tool-corpus search, the graph with `store.go`'s parameters against an exact `vek32.Dot` scan, 1536 dimensions:
  n=100 tools, graph 0.39 ms vs exact 0.20 ms; n=500, 0.50 ms vs 0.99 ms; n=2000, 0.65 ms vs 3.94 ms. The exact
  top-5 was found among the graph's 25 candidates (k×5 for k=5) in 51.6%, 18.0% and 5.6% of 50 queries. Random
  isotropic vectors are the worst case for graph search, so these recall figures say nothing firm about real
  tool embeddings; they do say the recall has never been measured on this fork, and that below about 500 tools an
  exact scan is both faster and exact. Production asks for k×5 = 100 candidates (`searchRecallK=20`), which at
  n ≤ 100 returns the whole graph.
- Align cache hit path: building the key costs 377 ns and 2 allocations; key, LRU get and the clone of ten
  records cost 2.26 µs, 6.6 KB and 13 allocations. A case and whitespace variant of a cached query misses.

## Optimization enhancements

### O1. One query vector per align call

- **Problem.** An align miss embeds the query once in fusion (`search_fusion_helpers.go:28` →
  `store.go:678`), again for the PRF query when the top confidence is under 0.7 (`align_tools_resolve_helpers.go:121`),
  and a third time when the retry runs (`:174`). Each is a network round trip with the 127 s worst case above.
  0057 D5 adds a fourth path ("one extra `Embed`") whenever fusion did not run. The align LRU keys on the raw
  string (`:18`), so `Read a file` and `read a  file` (case and spacing variants) miss each other (measured below), and the inline path
  (`arguments` present) never uses the cache (`:32`), which is the path D10 gates.
- **Technique.** (a) A process-local memo of query vectors keyed on `(embedder sentinel hash, task type,
  normalized text)`, bounded LRU, with single-flight so concurrent identical queries embed once
  (`golang.org/x/sync` is already required at `go.mod:29`). Learning reads the vector from the memo and never
  calls `Embed` itself. (b) PRF in vector space: Rocchio's update, `q' = α·q + β·mean(top-k doc vectors)`,
  uses document vectors already in the graph (`Lookup`, zero API calls, as `SearchByNode` does at
  `store.go:769-781`) instead of embedding an expanded string. The lexical leg keeps its term expansion.
  (c) Normalize the align cache key (case fold, whitespace collapse) as the memo does.
- **Expected effect.** Embeds per align miss fall from 1-3 today (plus D5's) to 0-1: 0 on a memo hit, 1 on a
  cold query whether or not PRF fires. D5's fallback embed disappears. With a remote provider, each avoided
  embed is one avoided round trip (provider latency, not measured here).
- **Cost and risk.** ~150 lines plus tests. Vector PRF changes ranking, so it ships behind the replay harness
  and a config switch; Rocchio weights need tuning on D14's fixture. The memo must be invalidated with the
  sentinel (`store.go:61-64`) on a model change.
- **Test.** Red first with a counting fake embedder: `TestAlignMissEmbedsOnce` (PRF firing, retry firing:
  exactly one `Embed`), `TestLearningNeverCallsEmbed`, `TestMemoInvalidatedOnModelChange`,
  `TestAlignCacheKeyNormalized`. Plants: a second `Embed` in the PRF branch; the sentinel left out of the memo key.
- **0057 rows.** Amends D5; adds D18.

### O2. Event memory as an in-memory per-tool int8 matrix

- **Problem.** D9 sums over "that tool's events" for each candidate and D10 counts them; D3 fixes int8 at the
  embedder's width (1536 by default, `client.go:41-43`) and D4 sizes 20,000 events at about 30 MB. The record
  does not say how the scan is organized, and an index (a second HNSW) would add the corruption and rebuild
  machinery `store.go:549-570` already carries.
- **Technique.** Exact scan over a struct-of-arrays per tool: contiguous `[]int8` rows, one `float32` scale per
  row, timestamps and labels beside them, rebuilt from Badger at boot (D13). Optional width reduction for
  models trained with Matryoshka representation learning (OpenAI `text-embedding-3` takes a `dimensions`
  argument; Gemini an output dimensionality): store the leading 256 dimensions, renormalized. Binary codes with
  int8 rescoring are the next step if the scan ever dominates.
- **Expected effect.** From the measurements: scanning all 20,000 events costs 39.5 ms in float32, 11.2 ms in
  int8 at 1536 dimensions, 2.0 ms in int8 at 256, and 0.30 ms as binary codes at 1536. Grouping rows by tool
  means only the candidates' rows are read, a fraction of the total. D3's int8 encoding costs at most about
  0.001 in cosine. Storage at 256 dimensions is 1/6 of D4's 30 MB. The same measurements show the tool corpus
  itself (hundreds of tools, not thousands) is served faster and exactly by a scan than by the graph; that is a
  separate follow-up for the vector engine, not a 0057 row.
- **Cost and risk.** Low for full-width int8 (it is D3 as written, organized). Truncation is wrong for
  models without Matryoshka training (most Ollama models), so it must be keyed on a declared capability, and a
  width change is a model change under D4. Binary codes lose more accuracy (the Hugging Face and
  Sentence-Transformers write-ups report about 92-96% retrieval retention with rescoring) and are not needed at
  this scale.
- **Test.** `TestScanMatchesFloatReference` (int8 kernel sums within the measured error of a float64
  reference), `TestTruncationOnlyForDeclaredModels`, a benchmark with a budget asserted in CI only as a
  regression ratio. Plant: a scale factor dropped in dequantization fails the reference test.
- **0057 rows.** Amends D3, D4 and D13; adds D19.

### O3. One kernel-weighted Beta posterior for the boost and the gate

- **Problem.** D9's boost is `tanh(Σ sim·decay·±1)`: an unnormalized sum, so a tool with 300 weak positive
  events saturates at the cap whatever its failure rate, and a rarely used tool never can (a volume, not a
  quality, signal). D10 counts events with a hard `sim ≥ 0.6` cut, with no decay, and applies a Wilson bound to
  raw counts. The two rows score the same evidence two different ways, so the boost and the gate can disagree
  about the same tool.
- **Technique.** For a candidate tool and query vector `q`, weight each event `i` by
  `w_i = K(cos(q, e_i)) · 2^(-age_i/14d)` with a smooth kernel `K` (zero below 0.6, rising to 1). Then
  `α = α0 + Σ w_i·[ok]`, `β = β0 + Σ w_i·[fail]`, `n_eff = Σ w_i`. The boost is a bounded function of the
  posterior mean minus the prior mean, scaled by `min(1, n_eff/n0)`; the gate uses the Wilson lower bound (or
  the Beta 5% quantile) on `(α, β)` with `n_eff ≥ 20`. This is the Beta-Bernoulli model of the Thompson
  sampling tutorial used for scoring, not for exploration, and the lower bound is Miller's ranking rule
  applied to decayed counts. Exponential decay is the standard forgetting mechanism for gradual drift (Gama et al.).
- **Expected effect.** A 95% tool outranks a 60% tool at equal or lower volume, which D9 does not guarantee;
  the gate and the boost agree by construction. Per-candidate cost is the O2 scan plus O(1) arithmetic
  (the Wilson benchmark row).
- **Cost and risk.** Smaller code than two scorers. Priors `α0, β0` and `n0` are new constants; they need the
  replay fixture to set. The 0.15 cap stays.
- **Test.** `TestBoostPrefersRateOverVolume` (300 events at 60% vs 30 at 95%), `TestGateAndBoostAgree`,
  `TestDecayHalvesWeightAt14Days` with an injected clock, `TestKernelZeroBelowThreshold`. Plant: the
  `n_eff` normalization removed fails the first.
- **0057 rows.** Amends D9 and D10; adds D20.

### O4. Badger layout: ordered keys, native TTL, cap deletes in the batch

- **Problem.** D4 prunes by age and by count "on write". An age prune needs a scan or an index, and it never
  runs while no events arrive, so old events outlive the 90 days on an idle host. Every insert at the cap writes
  one value and one delete marker. D11's flusher and D4's prune are not tied together.
- **Technique.** Key `learn:evt:<big-endian unix-nanos><4-byte sequence>`, so a prefix iteration is oldest
  first and boot rehydration (D13) is one pass. Write each event with `WithTTL(retention)`: Badger hides an
  expired key on read (`isDeletedOrExpired`, badger v4.9.1 `iterator.go:590-598`) and drops it during
  compaction (`levels.go:750` and the skip branch after it), with no delete write. Enforce the count cap in the
  flusher from the in-memory count (O2), deleting the oldest keys in the same `WriteBatch` as the new ones.
  A model change (D4) clears the prefix with one `DropPrefix` (`db.go:1754`) instead of per-key deletes.
- **Expected effect.** Retention costs zero writes and works on an idle host; cap enforcement costs one delete
  per insert only at the cap, batched; model invalidation is one call. Values of about 1.6 KB stay in the LSM
  under the 1 MiB `ValueThreshold` (`badger.go:498`), so value-log GC (`gc_helpers.go:37-49`) is not involved.
- **Cost and risk.** Small. TTL expiry depends on the wall clock: a clock stepped forward expires events early,
  which is acceptable for derived data. Expired data occupies disk until compaction reaches it.
- **Test.** `TestEventKeysIterateOldestFirst`, `TestRetentionByTTLWithoutWrites` (a fake clock past the TTL; a
  read returns nothing; no delete was issued), `TestCapDeletesInSameBatch`, `TestModelChangeDropsPrefix`.
  Plant: the TTL omitted fails the retention test.
- **0057 rows.** Amends D4, D11 and D13; adds D21.

### O5. A measured shadow soak

- **Problem.** D15 asks for seven days of shadow telemetry "reviewed" and D12's counters count events, boosts
  and vetoes; none says whether the learned ordering would have been better. The logged data is biased: an event
  exists only for the tool the agent chose, which depended on the rank align_tools showed it (position bias and
  selection bias). D14's synthetic replay has no such bias, so it cannot predict the live effect.
- **Technique.** In shadow mode, log for each attributable event the rank the static ordering gave the
  dispatched tool and the rank the learned ordering would have given it (two small integers, no text). Score
  the learned policy with the replay method of Li et al. (count only events where the learned top-1 equals the
  logged top-1; unbiased when the logging policy's choices are random, and a documented approximation here) and
  report agreement and the success rate on agreeing and disagreeing events. Weighting by inverse examination
  propensity (Joachims et al.) and doubly robust estimates (Dudík et al.) become possible once ranks are logged;
  they need a propensity model, so they are deferred.
- **Expected effect.** D15's soak gains a number to judge: on-mode is enabled only when the learned top-1's
  success rate on disagreements beats the static top-1's by a margin with enough events.
- **Cost and risk.** Two integer fields on the event (schema v1 is not yet written) and a self-check section.
  The estimate is biased without randomization; the report states it as a guard, not a guarantee.
- **Test.** `TestShadowLogsBothRanks`, `TestReplayEstimatorOnFixture` (a fixture with a known answer),
  `TestSelfCheckReportsAgreement`. Plant: ranks swapped fails the estimator test.
- **0057 rows.** Amends D12, D14 and D15; adds D22.

## Hardening improvements

### H1. The inline gate reads the static score; the boost lives outside the cache

- **Problem.** D9 adds the boost to the confidence score "after fusion/PRF, before cache store". Inline
  execution reads that same score for its gap and threshold tests (`align_tools_helpers.go:48-58`). With the
  non-mutative gap at 0.30 (0.4 × 0.75), a +0.15 boost turns a 0.20 lead into 0.35: learning creates an inline
  execution the static rule refused, which D10's own invariant ("never create inline execution from nothing")
  forbids. Boosted results are also cached under a key that holds no learning state (`align_tools_resolve_helpers.go:16-29`),
  so a `learning_mode` flip or new evidence is not seen until the 500-entry LRU turns over or `alignGen` moves.
- **Technique.** Carry two numbers per result: the static score (fusion and record boosts, as today) and the
  ranking score (static plus learned boost). Cache only static results; apply the boost after the cache read
  and before the final sort (D38's `alignSortByConfidence`). The gate's gap and threshold use static scores;
  learning reaches the gate only through D10's veto and relaxation, as the record intends.
- **Expected effect.** D10's invariant holds by construction; shadow and on modes share one cache.
- **Cost and risk.** One field on the result and a reordering of two calls. None found.
- **Test.** `TestBoostNeverWidensInlineGap` (static lead 0.20, boost 0.15: no inline), `TestCacheHoldsStaticScores`,
  `TestModeFlipSeenWithoutCacheChurn`. Plant: the gate reading the ranking score fails the first.
- **0057 rows.** Amends D9 and D10; adds D23.

### H2. Bounds on feedback loops, popularity and poisoning

- **Problem.** Ranking already rewards popularity through `log1p(UsageCount)` and `ProxyReliability`
  (`search_fusion_helpers.go:344-354`). D9 adds a second success-driven boost, so a tool that wins early is
  shown first, is chosen more, and wins more: the feedback loop that homogenizes recommender output (Chaney et
  al.). Any MCP client can call `call_proxy` repeatedly with a chosen URN and a successful no-op, and URN-only
  attribution (D6 level 3) carries no align query, so its query vector is undefined. D10's relaxation applies to
  every tool missing the mutative verb list (`align_tools_helpers.go:89-104`); that list misses `exec`, `run`,
  `send`, `push`, `kill`, `move`, `rename`, `commit`, `install` and `deploy`, so a destructive tool with a
  benign name gets the looser gap. Its substring test also matches `rm` in `format` and `put` in `input`, which
  errs the safe way.
- **Technique.** (a) URN-only events count for availability telemetry and never for routing scores.
  (b) Per tool, per session and per day, cap the weight any one source contributes, which bounds what crafted
  traffic can move (the injected-profile attack Li et al. 2016 model for collaborative filtering), and
  dedupe by `query_hash` within a window. (c) Compute the boost on the posterior (O3), which is
  volume-normalized, so it does not pay again for the popularity the usage boost already rewards. (d) D10's relaxation applies only to
  tools on an explicit read-only list, which the tree lacks today (no MCP annotations reach `ToolRecord`);
  until one exists, learning may only veto (conservative exploration in the sense of Wu et al.: never fall
  below the static baseline).
- **Expected effect.** One client or one session cannot move a tool's score past the cap; a misnamed mutator
  never gets a looser gate from learning.
- **Cost and risk.** The allowlist needs an owner (config key or annotation import). Caps slow learning for a
  single-user host; the replay fixture sets them.
- **Test.** `TestURNOnlyEventsIgnoredForRouting`, `TestSessionContributionCapped` (1,000 identical successes
  from one session move the score no more than the cap), `TestRelaxationOnlyForAllowlisted`
  (`git_push`-style name with a strong record: veto possible, relaxation refused). Plants: the cap removed; the
  allowlist check removed.
- **0057 rows.** Amends D6, D9 and D10; adds D24.

### H3. Routing-relevant labels and typed error classes

- **Problem.** D8 labels every failure against the tool: `IsError`, timeouts and transport errors. Many are not
  routing errors: a lazy boot failure (`proxy_handlers.go:367-370`), the token-budget breaker (`:401-403`,
  which returns a result without dispatching), a server that is down, and schema mismatches caused by the
  agent's arguments. Response-cache hits (`:349-365`) replay one earlier success and would count it again on
  every hit. `ClassifyError` matches substrings (`self_correct.go:341-355`): any message containing `eof`
  (`thereof`) is `SERVER_UNAVAILABLE`, and a tool whose error text mentions "timeout" is `TIMEOUT`.
  Systematic mislabelling of this kind is class-conditional label noise, which biases any estimator trained
  on it (Natarajan et al.; Frénay and Verleysen).
- **Technique.** A fixed mapping, recorded in the row: `ok` is +1; `tool_error` classed `TOOL_ERROR` is −1;
  `SCHEMA_MISMATCH`, `SERVER_UNAVAILABLE`, boot failure, `TIMEOUT` and the budget breaker are stored with
  their class but weigh 0 for routing (availability already has `ProxyReliability`). A cached hit counts once
  per cache entry, not per hit. Classification tries `errors.Is(err, context.DeadlineExceeded)`,
  `errors.Is(err, io.EOF)`, `syscall.ECONNREFUSED` and `*url.Error` before any string match, and string
  matches use word boundaries.
- **Expected effect.** The posterior measures "was this the right tool for the intent", not "was the server up".
- **Cost and risk.** Small. Some genuine routing errors surface as schema mismatches (the right server, the
  wrong tool); they are lost to learning, which errs toward no effect.
- **Test.** `TestOutcomeLabelTable` (every class, its weight), `TestCacheHitCountedOnce`,
  `TestClassifyTypedErrorsFirst`, `TestClassifyWordBoundary` (`thereof` is not EOF). Plants: a
  `SERVER_UNAVAILABLE` weight of −1; the cache-hit dedupe removed.
- **0057 rows.** Amends D8; adds D25.

### H4. Latency budget, automatic trip, determinism

- **Problem.** (a) Learning work sits on the align path: D5's fallback embed inherits the 127 s worst case
  (`client.go:316-391`). (b) D15 makes `on` a config edit and rollback a config edit, but nothing trips back to
  shadow when the learned ordering does worse. (c) The align result is not reproducible: `AnalyzeIntent`
  returns map keys in random order (`badger.go:2621-2652`) and align takes the first (`proxy_handlers.go:151-154`),
  so with two matching triggers the injected server, the cache key and the results vary from call to call;
  D9's decay reads the wall clock; ties in the final sort keep input order, which depends on map iteration in
  fusion (`computeFusedScores` builds maps, `search_fusion_helpers.go:301-325`).
- **Technique.** (a) Learning never embeds (O1); all learning work on the request path runs under a fixed
  budget sized from O2's scan (for example 5 ms, which a full 1536-wide int8 scan of all 20,000 events at
  11.2 ms would exceed, and per-tool rows or 256-wide codes meet) and fails open to the static order, counted. (b) An ops kill switch with an
  automatic leg (Hodgson's ops toggle; a canary judged against its baseline, Google SRE): when O5's
  live estimate of the learned top-1's success rate falls below the static top-1's by a margin over a window,
  the mode drops to `shadow` and a counter and a log line say why; only an owner edit returns it to `on`.
  The flusher recovers panics and stops on store close. (c) `AnalyzeIntent` returns its matches sorted
  (or by trigger weight, then name); every sort breaks ties by URN; learning takes an injected clock;
  the replay harness uses a fixed seed and a fake embedder.
- **Expected effect.** Learning cannot slow `align_tools` by more than its budget; a regression reverts itself
  to zero effect; identical inputs give identical outputs, which D14's CI gate needs.
- **Cost and risk.** The trip needs O5's estimator; without it, only the manual switch exists. Sorting
  `AnalyzeIntent` changes which server is injected when several match, a behaviour change outside learning
  that the owner rules on.
- **Test.** `TestLearningBudgetFailsOpen` (a slow fake scorer: static order returned, counter bumped),
  `TestAutoTripToShadow`, `TestAnalyzeIntentDeterministic` (100 calls, one answer), `TestSortTieBreakByURN`.
  Plants: the budget check removed; `AnalyzeIntent` returning map order (Go randomizes map iteration, so 100
  calls with three matching triggers are expected to disagree; the plant run confirms it before the test is trusted).
- **0057 rows.** Amends D2, D5, D11 and D15; adds D26.

### H5. Privacy: what the stored vectors and the prompt path reveal

- **Problem.** D3 stores the query embedding as int8 and states that no text is stored; the drivers ask that
  nothing identifying the user's work be persisted "in recoverable form", and Consequences call the posture
  strictly stronger than before. Embeddings are invertible: Vec2Text recovers 92% of 32-token inputs exactly
  from their embeddings (Morris et al., EMNLP 2023), and zero-shot inversion needs no per-model training
  (ZSInvert). Align queries are short, the regime where inversion works best. Second, D7 says `user_prompt` is
  "used in-process for the embed call and discarded", but for Gemini, OpenAI and Voyage the embed call sends
  the text to the provider (`client.go:85`, `:155`, `:208`): the user's prompt leaves the host, which no row
  states. Third, `query_hash` is an unsalted SHA-256 of the normalized query: short queries can be confirmed by
  hashing guesses.
- **Technique.** (a) Correct the record's claims: vectors are a lossy, invertible form. (b) Reduce what is
  kept: the leading 256 dimensions for Matryoshka models (O2), int8, which lowers inversion fidelity
  (not measured here); or per-tool, per-cluster centroids if the owner prefers aggregates (this reverses D13).
  (c) `user_prompt` is embedded only by a local provider (Ollama) unless the owner sets an explicit egress
  key; the D7 row states the egress. (d) `query_hash` becomes an HMAC under a per-install key stored beside
  the database. (e) The learning keys are covered by `TestNoTextFields` and by a new test that the
  `user_prompt` value never reaches `slog` or `SearchQueryTrace` (which stores the query today,
  `search_fusion_helpers.go:41`, `:48`).
- **Expected effect.** The record's privacy claims match what is stored and sent.
- **Cost and risk.** Low. Truncation costs some accuracy (OpenAI's figure, quoted on Microsoft's Azure SQL blog:
  `text-embedding-3-large` cut to 256 dimensions still beats `ada-002` at 1536 on MTEB).
- **Test.** `TestUserPromptNotSentToRemoteProvider` (a recording fake per provider kind), `TestQueryHashKeyed`,
  `TestUserPromptNeverInTrace`. Plants: the provider check removed; an unkeyed hash.
- **0057 rows.** Amends D3, D7 and the Consequences; adds D27.

## Ranked recommendation

Fold into 0057 before it is accepted (each changes a row's meaning or a claim, and costs little to decide now):

1. **H1**: without it, D9 breaks D10's stated invariant. Smallest change, largest correctness gain.
2. **H3**: label quality bounds every later estimate; the mapping is a table in D8.
3. **H5**: corrects two claims (no recoverable form; prompt discarded) and adds the egress rule.
4. **O3**: one scorer for D9 and D10; the tests D9 and D10 list change, so decide before red tests are written.
5. **O1**: removes D5's extra embed and the PRF embed; changes D5's tests.
6. **H4**: the latency budget and determinism parts; the automatic trip waits for O5.

Fold in part: O4's TTL retention and key order (D4's prune method), O5's two rank fields (cheap only before schema
v1 is written), H2 (a), (b) and (d)'s "veto only until an allowlist exists".

Defer to the PLAN or a later record: O2's truncation and binary codes (measure after shadow), O4's batch mechanics
(PLAN detail), O5's propensity and doubly robust estimators, H2's allowlist source, H4's automatic trip.

## Open questions for the owner

1. **`user_prompt` egress (H5).** (a) Embed `user_prompt` only with a local provider unless an explicit egress
   key is set (Recommended; cost: hosts on remote providers get query conditioning only). (b) Allow it with any
   provider and state the egress in D7 (cost: the prompt reaches a third party). (c) Drop D7 (cost: the
   prompt-conditioned signal is lost).
2. **Stored vectors (H5, O2).** (a) int8, leading 256 dimensions for Matryoshka models and full width otherwise,
   keyed `query_hash`, corrected wording (Recommended; cost: a capability flag per provider). (b) Keep D3 and
   correct the wording only (cost: full-fidelity vectors on disk). (c) Persist per-tool aggregates only
   (cost: reverses D13; no re-derivation).
3. **Scoring (O3).** (a) One kernel-weighted Beta posterior for D9 and D10 (Recommended; cost: three new
   constants set on the fixture). (b) Keep D9's sum, use decayed counts in D10 (cost: two scorers that can
   disagree). (c) Keep both as written (cost: volume beats rate).
4. **D10 relaxation (H2).** (a) Veto only in v1; relaxation waits for a read-only allowlist (Recommended; cost:
   no loosening gain at first). (b) Relax only for tools on a configured allowlist now (cost: a new config key).
   (c) As written, every tool missing the verb list (cost: misnamed mutators get the looser gap).
5. **Outcome labels (H3).** (a) Route-relevant classes only, the rest stored with weight 0 (Recommended; cost:
   some routing errors hidden behind schema errors). (b) Every failure −1 with class weights (cost: weights to
   tune; availability leaks into routing). (c) As written (cost: infrastructure failures punish tools).
6. **Embedding on the learning path (O1, H4).** (a) Learning never embeds; it reads the memo or records no vector
   (Recommended; cost: events from a path with no align query carry no vector). (b) One extra embed under a
   250 ms deadline (cost: added latency on misses). (c) As written in D5 (cost: up to the 127 s worst case).
7. **`AnalyzeIntent` order (H4).** (a) Sort matches deterministically in this record's PLAN (Recommended; cost:
   a behaviour change outside learning, with its own test). (b) A separate small record (cost: one more record).
   (c) Leave it (cost: non-reproducible align results and cache keys).

## Sources

- Joachims, Swaminathan, Schnabel, "Unbiased Learning-to-Rank with Biased Feedback", WSDM 2017: <https://arxiv.org/abs/1608.04468>
- Agarwal et al., "Estimating Position Bias without Intrusive Interventions", WSDM 2019: <https://arxiv.org/abs/1812.05161>
- Li, Chu, Langford, Schapire, "A Contextual-Bandit Approach to Personalized News Article Recommendation" (LinUCB), WWW 2010: <https://arxiv.org/abs/1003.0146>
- Li, Chu, Langford, Wang, "Unbiased Offline Evaluation of Contextual-bandit-based News Article Recommendation Algorithms", WSDM 2011: <https://arxiv.org/abs/1003.5956>
- Dudík, Langford, Li, "Doubly Robust Policy Evaluation and Learning", ICML 2011: <https://arxiv.org/abs/1103.4601>
- Russo, Van Roy, Kazerouni, Osband, Wen, "A Tutorial on Thompson Sampling": <https://arxiv.org/abs/1707.02038>
- Wu, Shariff, Lattimore, Szepesvári, "Conservative Bandits", ICML 2016: <https://arxiv.org/abs/1602.04282>
- Evan Miller, "How Not To Sort By Average Rating": <https://evanmiller.org/how-not-to-sort-by-average-rating.html>
- Evan Miller, "Bayesian Average Ratings": <https://evanmiller.org/bayesian-average-ratings.html>
- Cormack, Clarke, Büttcher, "Reciprocal Rank Fusion outperforms Condorcet and individual rank learning methods", SIGIR 2009: <https://plg.uwaterloo.ca/~gvcormac/cormacksigir09-rrf.pdf>
- Manning, Raghavan, Schütze, "Introduction to Information Retrieval", the Rocchio algorithm: <https://nlp.stanford.edu/IR-book/html/htmledition/the-rocchio-algorithm-for-relevance-feedback-1.html>
- Malkov, Yashunin, "Efficient and robust approximate nearest neighbor search using HNSW graphs": <https://arxiv.org/abs/1603.09320>
- Kusupati et al., "Matryoshka Representation Learning", NeurIPS 2022: <https://arxiv.org/abs/2205.13147>
- OpenAI, embeddings guide (the `dimensions` parameter): <https://developers.openai.com/api/docs/guides/embeddings.md>
- Microsoft Azure SQL blog, "Embedding models and dimensions": <https://devblogs.microsoft.com/azure-sql/embedding-models-and-dimensions-optimizing-the-performance-resource-usage-ratio>
- Hugging Face and mixedbread.ai, "Binary and Scalar Embedding Quantization": <https://huggingface.co/blog/embedding-quantization>
- Sentence-Transformers, "Embedding Quantization": <https://sbert.net/examples/applications/embedding-quantization/README.html>
- Gama, Žliobaitė, Bifet, Pechenizkiy, Bouchachia, "A Survey on Concept Drift Adaptation", ACM CSUR 46(4), 2014: <https://doi.org/10.1145/2523813>
- Chaney, Stewart, Engelhardt, "How Algorithmic Confounding in Recommendation Systems Increases Homogeneity and Decreases Utility", RecSys 2018: <https://arxiv.org/abs/1710.11214>
- Li, Wang, Singh, Vorobeychik, "Data Poisoning Attacks on Factorization-Based Collaborative Filtering", NeurIPS 2016: <https://arxiv.org/abs/1608.08182>
- Natarajan, Tewari, Dhillon, Ravikumar, "Learning with Noisy Labels", NeurIPS 2013: <https://bigdata.oden.utexas.edu/publication/learning-with-noisy-labels-2/>
- Frénay, Verleysen, "Classification in the Presence of Label Noise: a Survey", IEEE TNNLS 25(5), 2014: <https://research.dial.uclouvain.be/handle/2078.5/254107>
- Morris, Kuleshov, Shmatikov, Rush, "Text Embeddings Reveal (Almost) As Much As Text", EMNLP 2023: <https://arxiv.org/abs/2310.06816>
- "Universal Zero-shot Embedding Inversion" (ZSInvert), 2025: <https://arxiv.org/abs/2504.00147>
- Google SRE Workbook, "Canarying Releases": <https://sre.google/workbook/canarying-releases/>
- Pete Hodgson, "Feature Toggles (aka Feature Flags)", ops toggles and kill switches: <https://martinfowler.com/articles/feature-toggles.html>
- Badger v4.9.1 source (module cache): `iterator.go:590-598` (`isDeletedOrExpired`), `levels.go:750` (compaction
  skips expired keys), `db.go:1754` (`DropPrefix`): <https://github.com/dgraph-io/badger/tree/v4.9.1>
- `golang.org/x/sync/singleflight`: <https://pkg.go.dev/golang.org/x/sync/singleflight>
