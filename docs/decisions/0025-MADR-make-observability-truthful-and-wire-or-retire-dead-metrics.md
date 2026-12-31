---
status: accepted
date: 2026-12-10
decision-makers: repository owner (seven batches ruled 2026-12-10; remaining rows ruled 2026-12-10, owner batch; status proposed until accepted)
consulted: "static trace of the repository at 2ee96e7: internal/telemetry, internal/db,
internal/client (health monitor, snapshot helpers, manager, lifecycle), internal/handler
(diagnostic handlers, proxy pipeline, align pipeline), internal/logging, internal/llm,
internal/hfsc, cmd/mcp-server-magictools (main, dashboard); the owner's report that the
poller counts against the DB misses counter"
informed: "docs/guides/dashboard-and-observability.md (the surface this record audits)"
---

# Make observability truthful: separate observation from measurement, and wire or retire every dead counter

## Context and Problem Statement

The owner reports that magictools' observability and metrics analytics — surfaced through
`self_check`, `get_session_stats`, the health-monitor snapshot, the UDP feed and the terminal
dashboard — are unreliable, and names one concrete symptom: the poller itself counts against
the DB misses counter. This record is a code-grounded audit of the whole monitoring path at
commit `2ee96e7`, from counter write sites through persistence to every read surface, and a
proposed decision for how to make the numbers trustworthy.

Nothing in this record was executed against the live service; every finding is a static trace
with file-and-line citations, and the ones that depend on runtime timing are marked as such.
Read-only investigation needs no MADR/PLAN pair; this record proposes the mutating work and
implements nothing.

Three structural causes produce most of the individual defects:

1. **Observation mutates measurement.** Diagnostic readers share the counted code paths of the
   hot path (`Cache.Get`, `computeThroughput`, `GetSystemProcessStats`, `PingAll`, a full-DB
   scan in `GetExtendedDiagnostics`), so watching the system changes the numbers being watched,
   and in several cases corrupts them for every other consumer.
2. **No single owner per metric.** Several derived gauges (throughput, token velocity, CPU
   percent, average search latency) are computed by whichever surface reads them first, with
   per-reader or global swap state, and several counters have two writers with different
   semantics (fallback rescues counted as fusion wins; latency-only deltas counted as calls).
3. **Declared-but-unwired surface.** A large set of counters, tracers and dashboard fields are
   declared, snapshotted, persisted and rendered, but never incremented or never read — the
   dashboards display zeros that look like health.

### Finding inventory (all citations at `2ee96e7`)

Severity: **H** = the number shown is wrong or misleading in normal operation; **M** = wrong
under a reachable condition, or a real gap with a workaround; **L** = cosmetic, dead code, or
hardening.

#### A. Cache metrics: observer pollution and the owner-reported poller miss

| ID | Sev | Finding |
| --- | --- | --- |
| A1 | H | **The poller counts against the DB misses counter (owner-reported; mechanism identified).** `Store.FlushMetrics` → `schedulePostFlushToolRefresh` calls `s.Cache.Delete("tool:"+urn)` then `s.GetTool(urn)` for every URN in the flushed batch (`internal/db/metrics_flush_helpers.go:139-146`). `GetTool` probes `s.Cache.Get` (`internal/db/badger.go:1312`), which increments the miss counter on the just-deleted key (`internal/db/cache.go:46-56`). Every GC-tick flush (default 30 min, `internal/db/badger.go:445-458`, plus the shutdown flush at `:469`) therefore adds one registry-cache miss per flushed tool — telemetry maintenance inflating the very counter `self_check` reports as `cache.registry_cache.misses` (`internal/handler/diagnostic_handlers.go:343,366-370`). The cache already has a non-counting probe, `Peek` (`internal/db/cache.go:105-115`), used by `SaveIntelligence` and `UpdateToolUsage` (`internal/db/badger.go:1148,1766`); the refresh path does not use it. |
| A2 | H | **Every cache-hit-ratio surface is polluted by internal lookups.** The same counted `Cache.Get` serves search-result hydration (one probe per fused candidate, `internal/db/search_fusion_helpers.go:217,335`, `internal/db/search_match_helpers.go:47`), the URN fast path (`internal/handler/align_tools_resolve_helpers.go:52`), pipeline stage resolution (`internal/handler/execute_pipeline.go:370,400`), the hydrator (`internal/intelligence/hydrator.go:185`), and schema lookups (`internal/db/badger.go:1283`). None of these is a user-facing registry request, yet all land in the same hits/misses pair reported by `self_check`, the 30 s `cache metrics` log line (`cmd/mcp-server-magictools/main.go:1239`) and the Recall heartbeat (`main.go:1262-1266`). The ratio measures internal plumbing churn, not cache efficacy. |
| A3 | M | **`items` is computed by copying every cached value.** `RegistryCache.GetMetrics` and `ResponseCache.GetMetrics` return `len(c.cache.Values())` (`internal/db/cache.go:65,216`); `Values()` walks both S3-FIFO queues and builds a full slice of up to 2048 pointers under RLock (`internal/util/s3fifo.go:108-125`). This runs on every health tick (`Store.GetMetrics` at `internal/db/badger.go:183-203`, called from `internal/client/health_monitor.go:421` and twice more inside one snapshot, `internal/client/snapshot_helpers.go:200,306`) purely to take a length. |
| A4 | M | **The TTL cleaners are empty stubs.** `RegistryCache.StartCleaner` and `ResponseCache.StartCleaner` have empty bodies (`internal/db/cache.go:123-124,251-252`); no production call site starts either (tests only, `internal/db/cache_test.go:27,77`). Expired entries are evicted only lazily on `Get`, so `items` includes expired entries indefinitely, and `TestRegistryCacheMetricsAndCleaner` (`cache_test.go:10-36`) passes only because the lazy `Get` already evicted the entry — the "cleaner sweep" it claims to test does nothing. |
| A5 | M | **Response-cache L2 hits ignore the persisted TTL and fabricate a new one.** The L2 read (`internal/db/cache.go:183-208`) never checks `item.ExpiresAt()`; a hit is promoted into L1 with a fresh `time.Now().Add(5*time.Minute)` regardless of the original TTL (`proxyResponseCacheTTL` is 60 s, `internal/handler/cache_helpers.go:12`). Badger TTL is enforced lazily, so within the window between the 60 s intent and Badger's GC the L2 read can resurrect a response up to 5 minutes past its intended freshness bound. |
| A6 | M | **Align-cache misses are over-counted for inline execution.** `alignToolsResolveResults` increments `AlignCacheMisses` whenever `fromCache` is false (`internal/handler/align_tools_fetch.go:22-23`), but `alignTryCacheHit` returns false without probing when `args.Arguments != nil` (`internal/handler/align_tools_resolve_helpers.go:31-34`). Inline-execution requests are never cache-eligible yet count as misses, depressing the L1 hit ratio shown in the dashboard (`cmd/mcp-server-magictools/dashboard_views_ext.go:458-467`). |
| A7 | L | **`self_check`'s align-cache `items` and hits/misses come from different clocks.** `items` is `h.AlignCache.Len()` (live LRU), hits/misses are lifetime atomics; fine as a convention, but nothing documents that `hits+misses` ≠ requests served after eviction, and A6 makes the pair internally inconsistent. |

#### B. Throughput, velocity and latency gauges: readers corrupt each other

| ID | Sev | Finding |
| --- | --- | --- |
| B1 | H | **Throughput is a swap-on-read gauge with three readers.** `serverNode.computeThroughput` mutates `lastBytes`/`lastTick` via `Swap` (`internal/telemetry/telemetry.go:182-202`) and is called from `GetMetrics`, `GetAll` and `GetSessionStats` (`:268,292,321`). One health tick calls `GetAll` and then `GetSessionStats` back-to-back (`internal/client/snapshot_helpers.go:160-161`), so the second read always sees a near-zero elapsed window and reports ~0; `self_check`-adjacent readers (`get_session_stats`) steal the delta from the snapshot. The gauge each surface shows depends on who read last, and concurrent readers race the swap pair non-atomically (two Swaps, no combined lock). |
| B2 | H | **`boot_latency` EMA measures warm-path overhead, not boots.** `EnsureServerReady` returns `time.Since(startBoot)` even when the server is already running (`internal/handler/proxy_service.go:371-393`); the caller records `BootLatency` whenever that value is `> 0` (`internal/handler/proxy_handlers.go:317-320`), which on a fast warm call is frequently 1 ms. The EMA advertised as "Cold-start boot latency (process spawn + handshake)" (`internal/telemetry/telemetry.go:109`) is dominated by warm no-ops. |
| B3 | H | **Average search latency divides mismatched populations.** `TotalSearches` counts align invocations (`internal/handler/align_tools_fetch.go:16`) plus pipeline-swarm searches (`internal/handler/pipeline_swarm_helpers.go:344`); `TotalLatencyMs` accumulates only inside `Store.SearchTools` (`internal/db/badger.go:1467-1470`), which a single align call may invoke several times (constrained retry, PRF, fallback) or zero times (cache hit, URN fast path). `AvgSearchLatencyMs = TotalLatencyMs/TotalSearches` (`internal/telemetry/fusion_wins.go:50-55`, wired at `cmd/mcp-server-magictools/main.go:272-274` and `internal/client/snapshot_search.go:14`) is therefore not a per-search average of anything. |
| B4 | M | **`total_confidence_score` is a last-value, not a total or average.** `vector/store.go:637-649,737-749,820-832` CAS-stores float bits of the newest confidence; the field name and its comment ("for moving avg", `internal/telemetry/search_metrics.go:32`) promise an aggregate, and the dashboard renders it as "Avg Confidence" (`cmd/mcp-server-magictools/dashboard_views_ext.go:435`). Same pattern for `BM25SquashDeltas` (`internal/db/search_gates.go:192`): a Store of the last delta under a plural "tracking" name. |
| B5 | M | **CPU percent is lifetime-average and multiply-sampled.** `GetSystemProcessStats` calls gopsutil `p.CPUPercent()` on a freshly constructed `Process` each time (`internal/telemetry/os_metrics.go:36-47`), which computes CPU since process start, not since last sample (the code comment claims rolling behaviour). Three independent callers sample it (health tick `internal/client/snapshot_helpers.go:187`, `self_check` `internal/handler/diagnostic_handlers.go:340`, heartbeat `cmd/mcp-server-magictools/main.go:1254`); the value barely moves and does not reflect current load. `util.GetProcessCPU` in `MonitorResources` is a separate implementation for sub-servers. |
| B6 | M | **Token velocity and IDE throughput are the same swap-on-read pattern as B1** (`internal/telemetry/ipc_metrics.go:17-37,62-82`), with a single production reader today (the health tick); any second reader (a future surface, a test against globals) silently zeroes the gauge. `GlobalTokenSpend` itself only counts `token_spend` signals embedded by downstream servers (`internal/handler/proxy_postprocess_helpers.go:57-67`) — the LLM backplane's own spend (`llm.Pool.total`, restored from `llm:quota:global` at `cmd/mcp-server-magictools/main.go:595-596`) never feeds it, so the `tokenSpendThresh` circuit breaker (`internal/handler/proxy_pipeline_helpers.go:179-191`) ignores the orchestrator's own LLM consumption and resets to zero on restart while the pool's persisted quota does not. Two token ledgers, no reconciliation. |
| B7 | M | **`runtime.ReadMemStats` runs every 10 s against its own contract.** `CaptureRuntime` stops the world (`internal/telemetry/runtime_metrics.go:23-25`) and its comment says "Should be called on flush ticks (60s)"; `attachRuntimeSnapshots` calls it on every health tick (10 s, `cmd/mcp-server-magictools/main.go:1118`, `internal/client/snapshot_helpers.go:175-176`). |
| B8 | M | **GOMEMLIMIT headroom is blind to the limit actually in force.** `main` sets `debug.SetMemoryLimit(2048<<20)` (`cmd/mcp-server-magictools/main.go:101`), but `CaptureRuntime` reads only the `GOMEMLIMIT` env var (`internal/telemetry/runtime_metrics.go:37-43`); with the env unset the snapshot reports `go_mem_limit_mb: -1`, `headroom_pct: 0` while a 2 GiB soft limit is active. `debug.SetMemoryLimit(-1)` returns the current limit and is not used. |

#### C. self_check and the diagnostic tools

| ID | Sev | Finding |
| --- | --- | --- |
| C1 | H | **`self_check` is not read-only, contradicting its own accepted annotation.** `GetExtendedDiagnostics` iterates every key in Badger (`internal/db/badger.go:2429-2455`) and then mutates global telemetry state (`telemetry.SyncOutOfSync.Store`, `:2476-2481`), which gates auto-heal on the next `align_tools`/`call_proxy` (`internal/handler/proxy_handlers.go:72-86`). A "diagnostic" call can trigger a full reindex. It also makes a live Recall network call (`internal/handler/diagnostic_selfcheck_helpers.go:55-59`). [0015-MADR](0015-MADR-carry-the-mcp-standards-title-annotations-and-constraint-keywords-on-every-own-tool.md) pinned `self_check` as `readOnlyHint: true` on the evidence "reads metrics, cache, diagnostics"; that evidence was incomplete. The full-DB scan on every call is also the single most expensive read in the tool surface, executed synchronously in the request path. |
| C2 | H | **Sync-state parity is stale-by-design and asymmetric.** `SyncOutOfSync` is only refreshed when someone calls `self_check` (C1); the health tick never recomputes it, so the dashboard's `sync_out_of_sync` gauge (`internal/client/snapshot_helpers.go:76`) reflects the last diagnostic call, not the current state. The `INDEX_ERROR`/`INDEX_UNAVAILABLE` outcomes leave the previous boolean untouched (`internal/db/badger.go:2476-2481` has no case for them), so an index failure can display as SYNCED. |
| C3 | M | **`DiagnosticStats.TotalKeys` counts only `tool:` keys under a total-sounding name** (`internal/db/badger.go:2439-2441`); TTL counters count all namespaces. A reader comparing `total_keys` with `lsm_size_bytes` or the TTL totals gets nonsense. The struct has no cache-miss field at all — the "database" block of `self_check` cannot show the misses the owner is complaining about; they live only in the separate `cache` block (A1/A2). |
| C4 | M | **`get_health_report` pings the whole fleet as a side effect of reading health.** `h.Registry.PingAll(ctx)` (`internal/handler/diagnostic_handlers.go:113`) sends MCP pings to every running server and can trigger restarts after 3 consecutive failures (`internal/client/health_monitor.go:144-159`) — a read tool that can restart processes. 0015 already annotated it non-read-only, but the 10 s health loop pings anyway; the report's ping adds load and latency (up to 5 s per server, bounded by a 10-wide semaphore) without adding freshness. |
| C5 | M | **`analyze_system_logs` severity semantics are inconsistent.** The vector-enrichment and Recall-enrichment branches fire only for exactly `"ERROR"` (`internal/handler/diagnostic_handlers.go:207,215`), while `FilterLogs` upper-cases input (`internal/util/logutil/filter.go:13`); `severity: "error"` filters correctly but silently skips enrichment. `CRITICAL` matches substrings like `level=DPANIC` that the slog pipeline never emits (slog levels are TRACE..ERROR, `internal/logging/logging.go`), so the CRITICAL filter is dead. The `total_matches` metadata counts appended enrichment lines as matches (`diagnostic_handlers.go:210,222-224,234`). *(Note, 2026-12-30: the Recall-enrichment leg is moot; [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md) RC10 and RC34 delete it. The vector-enrichment and `CRITICAL` legs are unchanged.)* |
| C6 | M | **Historical-trend enrichment counts characters, not data.** `get_health_report` reports `boot_snapshots_available` by counting Recall entries (`internal/handler/diagnostic_handlers.go:140-155`), but `analyze_system_logs` appends "Cross-session diagnostic data available (N chars)" (`:222-224`) — a byte count presented as diagnostic context. Neither surfaces any actual historical values. *(Note, 2026-12-30: moot; both enrichments read Recall, and [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md) RC9, RC10 and RC34 delete them: `get_health_report` has no `historical_trends` and `analyze_system_logs` no Recall history line.)* |
| C7 | L | **`self_check` marshals `EMATracker` structs while holding no lock.** `payload["handlers"]` embeds `telemetry.MetaLatencies.*` pointers (`internal/handler/diagnostic_handlers.go:354-359`); JSON marshalling reads `Count/TotalLatencies/EMA` without the tracker's `mu` (`internal/telemetry/telemetry.go:83-103`), racing concurrent `Record` calls. A torn read is possible (EMA from one call, Count from another); the race detector would flag it if a test exercised both paths concurrently. |

#### D. Persistence and history: write-only data and lossy windows

| ID | Sev | Finding |
| --- | --- | --- |
| D1 | H | **`proxy_metrics:*` is write-only.** `StartMetricsFlusher` persists every dispatch event under `proxy_metrics:` with a 30-day TTL (`internal/telemetry/proxy_metrics.go:56-77`, wired at `cmd/mcp-server-magictools/main.go:1101`), and no code reads that namespace back — no tool, no dashboard, no CLI. Same for `proxy:call:*` time-travel records (`internal/db/historical.go:112-124`, written from `internal/client/manager.go:308-321`): the advertised "Time Travel Debugging (Phase 2)" has a writer and no reader. Disk grows for 30 days per call; the analytics never surface. |
| D2 | H | **Trending windows compare cumulative counters as if they were rates.** `telemetry:tool:<urn>:<ts>` history stores the lifetime `GlobalToolTracker` totals at flush time (`internal/db/historical.go:59-83` from `snapshot["tools"]`, `internal/client/snapshot_helpers.go:70`). `trendReliability` computes `(calls-faults)/calls` on each snapshot (`internal/db/trending_helpers.go:101-106`), so `Delta30m` is the change in *lifetime* reliability, not the reliability *of the last 30 minutes* — a tool that failed heavily last month and is perfect today shows a tiny positive delta no matter what happens in the window. The scoreboard's "Deviation" (`internal/db/scoreboard_helpers.go:19-31`) likewise compares lifetime session reliability against a lifetime intel baseline; neither is windowed. |
| D3 | M | **`ComputeDatabaseTrending` seeks the wrong direction and mislabels windows.** With `opts.Reverse = true`, `it.Seek("telemetry:bucket:<target>")` lands on the greatest key ≤ target (`internal/db/badger.go:2809-2837`) — the bucket *at or before* the window start, i.e. data older than the window, labelled "5m"/"15m"/"1h". If the target key is absent and all buckets are newer, `ValidForPrefix` fails and the window silently vanishes. There is no interpolation or nearest-match; a flush missed by one minute shifts every window. |
| D4 | M | **Bucket flush keys truncate to the minute but tool-history keys do not.** `FlushMetricBucket` uses `time.Now().Truncate(time.Minute)` for the bucket (`internal/db/historical.go:20`) and raw `time.Now().Unix()` per tool (`:64`); two flushes inside one minute overwrite the bucket but append two tool-history points, so bucket history and tool history disagree about how many samples exist. The health monitor's flush gate is `now.Sub(lastFlush) >= 1*time.Minute` on 10 s ticks (`internal/client/health_monitor.go:54-63`), so flushes land at ~60–70 s spacing and drift across minute boundaries. |
| D5 | M | **The metrics flusher goroutine leaks and drops on shutdown.** `StartMetricsFlusher` ranges over a package-global channel that is never closed, with no ctx (`internal/telemetry/proxy_metrics.go:56-77`); events queued at shutdown are lost, and the goroutine outlives the store (writes then fail against a closed DB, logged per event). `DispatchProxyMetric` sheds silently at 4096 backlog with only a log line (`:43-50`) — no drop counter, so shed volume is invisible in exactly the overload scenario metrics exist for. |
| D6 | M | **`FlushMetrics` restore-on-failure can double-count.** `collectPendingMetrics` zeroes the deltas under lock, and on transaction failure `restoreLoadedMetrics` adds them back (`internal/db/metrics_flush_helpers.go:19-49,108-127`); a concurrent `IncrementToolCalls` between collect and restore is preserved, but a *retry that partially committed* (Badger conflict retries re-run the closure, `internal/db/badger.go:813-856`) re-applies `applyLoadedMetricToIntel` to intel already updated in the failed attempt's read — the apply is not idempotent. The e4 test pins the latency blend but not retry idempotence. |
| D7 | L | **`telemetry:trace:*` HFSC documents are indexed but only surfaced as a 10-entry RAM ring.** `FlushHFSCTrace` persists and Bleve-indexes every LLM trace (`internal/db/historical.go:86-99`, `internal/client/lifecycle.go:830-841`); `self_check` shows only `GetLLMTraces(10)` from the in-RAM ring (`internal/handler/diagnostic_handlers.go:391-393`). The persisted/indexed history has no query surface — same write-only pattern as D1, smaller volume. |

#### E. Counters declared, snapshotted, rendered — never incremented

| ID | Sev | Finding |
| --- | --- | --- |
| E1 | H | **Four lifecycle counters are permanently zero.** `RestartsHealth`, `RestartsOOM`, `Reconnections`, `ConfigReloads` (`internal/telemetry/lifecycle_events.go:9-13`) are snapshotted (`internal/client/snapshot_helpers.go:120-124`) and rendered, but no code increments any of them: `orchestrateRestart` bumps only `srv.RestartCount` (`internal/client/lifecycle.go:635`), the memory watchdog restarts without touching `RestartsOOM` (`internal/client/health_monitor.go:199-221`), and `PollConfigChanges` hot-reloads without touching `ConfigReloads` (`internal/client/health_monitor.go:370-411`). The dashboard cannot distinguish "no restarts" from "restart counting was never wired". |
| E2 | H | **`hfsc_fail` and `hfsc_swept` are permanently zero.** `HFSCReassemblyFails` and `HFSCSweptStale` (`internal/telemetry/optimization_metrics.go:13-14`) are snapshotted (`internal/client/snapshot_helpers.go:96-97`); the reassembly failure paths and the stale-artifact sweep (`internal/hfsc/registry.go:254-276`) never increment them. HFSC failure is invisible. |
| E3 | H | **`cssa_sync` is permanently zero; the CSSA dispatcher discards every packet.** `CSSASyncOperations` has no writer. Worse, `cssaWorker` drops every dispatched packet on the floor (`_ = packet`, `internal/telemetry/telemetry.go:54-59`), and `RingBufferHandler.Handle` dispatches every log record into those 8×2048 channels (`internal/telemetry/ringbuffer_handler.go:105`). The "8-shard multiplexer" is a lazy-initialized goroutine pool whose only function is to discard log payloads and silently shed at capacity (`telemetry.go:65-69`). |
| E4 | M | **`ProxyOptimization` counters are collected but never surfaced.** `TemplatesServed`, `Tier1AutoExecutions`, `Tier2StructuredErrs`, `InlineExecutions`, `InlineSkipped`, `ExtraFieldsStripped` are incremented (`internal/handler/align_tools_helpers.go:65-118,246`, `internal/handler/proxy_service.go:177,314`) but appear in no snapshot, no `self_check` block, no dashboard tab. The proxy-resilience story the counters were built for cannot be read anywhere. |
| E5 | M | **`IndexDriftHits`, `ActionVerbBoostsApplied`, `DynamicGapPassesSafe`, `BM25SquashDeltas`, `LearningWeight` are partially orphaned.** Writers exist (`internal/db/search_fusion_helpers.go:338`, `internal/db/badger.go:1546,293`, `internal/handler/align_tools_helpers.go:51`, `internal/db/search_gates.go:192`); of these only `learning_weight` reaches a surface (`internal/client/snapshot_search.go:39`). `IndexDriftHits` — the counter that would prove the Bleve/Badger drift the GC tick repairs — is readable nowhere. |
| E6 | M | **`PanicsRecovered` is incremented but never surfaced, and most panic paths don't increment it.** Only `list_tools_handler.go:53` calls `RecordPanic`; the align_tools recovery (`internal/handler/proxy_handlers.go:103-108`), `panicAudit` (`cmd/mcp-server-magictools/main.go:1631-1662`) and the SDK-level recoveries do not. No snapshot or tool reads `GetPanicCount` outside tests. |
| E7 | M | **`GlobalBootTracer` and `GlobalRelayTracker` are fully dead.** Declared with Record/Stats APIs (`internal/telemetry/boot_spans.go:25,79`), exercised only by their own tests; no production call site records a boot span or a relay sample, and no surface reads them. The dashboard's boot/relay latency panels can only ever show zeros. |
| E8 | L | **`StartReconciler` is a log line.** `WarmRegistry.StartReconciler` logs "actor registry online" and returns (`internal/client/lifecycle.go:348-350`); `main` runs it in a supervised errgroup goroutine with panic recovery (`cmd/mcp-server-magictools/main.go:1103-1111`) as if it were a loop. |

#### F. Dashboard and transport rendering

| ID | Sev | Finding |
| --- | --- | --- |
| F1 | H | **The dashboard's Logging tab reads fields that do not exist.** `buildLoggingTab` renders `recent_errors` entries via `str(e,"timestamp")`, `str(e,"category")` (`cmd/mcp-server-magictools/dashboard_views_ext.go:689-697`), but `ErrorRingEntry` marshals as `Timestamp` (int64 nanos), `Server`, `CorrelationID`, `Message` — no json tags, no `category` field (`internal/telemetry/error_taxonomy.go:24-30`). Time and Category columns render "-" for every row; the timestamp, even if keyed correctly, is raw nanoseconds. |
| F2 | H | **The ring buffer's log payload is read, transported, and thrown away.** `ReadDashboardSnapshot` parses up to 500 log lines from the ring (`cmd/mcp-server-magictools/dashboard_reader.go:63-75`), `metricsMsg` carries them, and `buildSummaryTab(snapshot, _ []string)` discards them (`cmd/mcp-server-magictools/dashboard_views.go:152`); the Logging tab uses only the snapshot (F1). The guide's advice to "use the dashboard Logging page" (`docs/guides/dashboard-and-observability.md:106-108`) points at a page that cannot show logs. Additionally the ring log records carry a 2-byte binary ToolID prefix (`internal/telemetry/ringbuffer_handler.go:99-104`) that the reader never strips, so even if rendered, each line begins with two garbage bytes and is not valid JSON. |
| F3 | M | **The gauge snapshot can silently exceed its 64 KB slot and stop updating.** `WriteGauges` refuses payloads over `RingHeaderSize-20` (~64 KB) with an error that the caller logs at Debug only (`internal/telemetry/ringbuffer.go:107-110`, `internal/client/snapshot_helpers.go:373-376`). The snapshot embeds per-tool metrics for every tracked tool, all server statuses, scores, collision events and config (`internal/client/snapshot_helpers.go:66-87`); a large fleet crosses the cap and the dashboard freezes on the last small snapshot with no visible error. The UDP path has priority trimming (`internal/telemetry/udp_server.go:128-153`); the ring path has none. |
| F4 | M | **`trimPayload` can still exceed the datagram budget.** After deleting the four trim-order keys it marshals whatever remains and sends it regardless of size (`internal/telemetry/udp_server.go:140-152`); with a large `tools` map the payload exceeds `BudgetBytes` and `WriteToUDP` fails per client, which *deletes the client* (`internal/telemetry/udp_server_helpers.go:82-89`) — an oversized snapshot disconnects every dashboard and counts it as `packets_dropped`. |
| F5 | M | **UDP `ReconnectCount` counts first contacts as reconnects** (`internal/telemetry/udp_server_helpers.go:24-27`), and stale-client reaping happens only inside `deliverPayload`, which is skipped when there are no clients — fine — but also when `snapshotFunc` returns nil (`udp_server_helpers.go:59-62`), so clients linger up to forever while the snapshot is unavailable and are then reaped in a burst. |
| F6 | L | **`dash --find` advertises a search it does not perform.** `runDashboardSearch` prints "Search capability initialized." and returns (`cmd/mcp-server-magictools/dashboard.go:36-39`); already documented as a limitation in the guide, listed here for completeness of the surface audit. |
| F7 | L | **The android ring-buffer stub makes `GlobalRingBuffer` non-nil with no-op writes** (`internal/telemetry/ringbuffer_stub.go:12-14`), so the `GlobalRingBuffer == nil` guards elsewhere take the "buffer present" branch on a platform where nothing is recorded; behaviour is consistent but the snapshot path pays full collection cost for a no-op sink. |

#### G. Concurrency and lifecycle hardening

| ID | Sev | Finding |
| --- | --- | --- |
| G1 | M | **`GetStatusReport` reads `LastUsed`/`LastLatency` etc. under RLock while `PingAll` writers hold the write lock — correct — but `MonitorResources` reads `snap.srv.MemoryLimitMB` outside any lock** (`internal/client/health_monitor.go:195-198`) while `PollConfigChanges` writes it under `m.mu.Lock` (`:401`). A config hot-reload concurrent with a resource tick is a data race on the limit fields. |
| G2 | M | **`attachSearchSnapshots` reads `len(m.Servers)` without the registry lock** (`internal/client/snapshot_helpers.go:314`); every other access takes `m.mu`. Race with connect/disconnect. |
| G3 | M | **`ToolTracker.Record`'s type-assertion fallback silently drops metrics.** On a failed `internalToolMetricsFromMapVal` it substitutes a fresh orphan struct (`internal/telemetry/tool_metrics.go:41-52`) that is never stored back — increments vanish. Same pattern in `Tracker.getOrAdd` (`internal/telemetry/telemetry.go:213-221`) at least stores the replacement; the tool tracker does not. (The failure branch is unreachable with today's writers; it is a landmine, not a live bug.) |
| G4 | L | **`ErrorRing.GetAll` ordering was checked and is correct.** It walks from `head` (oldest) forward and skips zero timestamps (`internal/telemetry/error_taxonomy.go:66-78`); before wrap-around the empty tail is skipped, after wrap-around the order is oldest-to-newest. Dismissed during audit; kept here so a future reader does not re-flag it. |
| G5 | L | **`collision topPairsLocked` and `capScoreBoardEntries` use O(n²) selection sorts** (`internal/telemetry/collision_metrics.go:164-171`, `internal/db/scoreboard_helpers.go:110-116`) on bounded sets (20 events, ≤ a few hundred tools); acceptable today, worth a `sort.Slice` when the caps grow. |

### What is actually correct (checked, so the fix does not break it)

* The store-close write gate and background-goroutine accounting (`internal/db/badger.go:666-810`) are
  sound and heavily tested (0009); telemetry writes ride `goBackground`/`updateOrWarn` correctly.
* `RegistryCache.Peek` exists and is the right primitive for A1/A2; `SaveIntelligence` and
  `UpdateToolUsage` already use it.
* The align cache-key generation counter (`alignGen`) correctly invalidates on sync; the L1 cache
  itself is coherent.
* `SearchIndex.ToolCount` filters `_type: tool` (`internal/db/index.go:679-695`), so synthetic
  intent docs do not pollute the parity check; `DocCount` (all types) is used only where all types
  are intended (`CacheMetrics.BleveDocs`).
* The `metricsBuf` batching design (collect → txn → restore-on-failure) is the right shape; D6 is
  about retry idempotence inside it, not the shape.
* 0011 already made two telemetry tests own their state under repeated rounds; the globals
  themselves remain process-wide by design.

## Decision Drivers

* A metric that changes when you look at it is worse than no metric: it manufactures incidents
  (the owner's poller-miss report) and hides real ones (E1–E7 zeros that read as health).
* Every counter must have exactly one writer semantics and at least one reader, or be deleted.
  Dead surface is not free: it is rendered, persisted, and trusted.
* Diagnostics must be cheap and side-effect-free by default. A full-DB scan, a fleet ping, or a
  global state mutation inside a "read-only" tool violates the annotation contract this
  repository already accepted in 0015.
* No new dependency (the module rule); the fixes are rewiring, not a metrics framework.
* The dashboard, UDP feed, `self_check` and the Recall heartbeat must agree because they derive
  from one snapshot computed once per tick, not from independent reads of swap-on-read state.
* Behaviour changes to scoring/search must be zero: this record touches measurement, not ranking.
  (D2's windowed trending changes what the scoreboard *displays*; whether it may also feed
  ranking is an open row.)
  **Amendment 2026-12-10 (owner):** that choice is decided. Windowed deltas are for display
  only; ranking and fused scores stay unchanged.

## Considered Options

* A. Accept this record as the defect inventory and remediation decision; implement in phases
  under PLANs sharing this number (proposed grouping below). Counters get one owner, readers stop
  mutating, dead surface is wired or deleted, and a guard test pins each fixed row.
* B. Record the findings as a REPORT only and decide fixes later, per-defect.
* C. Replace the hand-rolled telemetry with an established metrics library (Prometheus client or
  OpenTelemetry metrics) and rebuild the surfaces on it.
* D. Fix only the owner-reported symptom (A1) and the highest-severity items, leave the rest
  undocumented.

## Decision Outcome

Chosen option: "A. Accept this record as the defect inventory and remediation decision", *proposed
for the owner's review* — the audit is complete enough to decide against, the defects share three
root causes, and per-defect records (B) would repeat the same context thirty times. The decision
is not accepted until the owner rules on the open rows below.

**Amendment 2026-12-10 (owner).** Front matter date moves from 2026-11-29 to this date. Seven
owner-choice batches are decided in the state table (C1, E3, D1/D7, B6, E7/E8, C4, D2). Status
stays proposed while any row below is still open.

**Amendment 2026-12-10 (owner, batch).** Every state-table row is now ruled. The rows the phase
notes below left open take their proposed fix as the decided outcome, and B3, B4, and C3 have
rows. None remain open. Status stays `proposed` until the owner accepts.

### Proposed remediation shape (one MADR, several PLANs, phasing to be confirmed by the owner)

1. **Phase 1 — stop observer pollution (A1, A2, A6, B1, B2, B5, C1, C4).** Route internal probes
   through `Peek`/a non-counting accessor; count only user-facing registry requests; make
   `computeThroughput`/velocity pure functions of (last, current) state owned by the health tick;
   record `BootLatency` only when a boot actually happened; sample CPU with a persistent process
   handle; move `GetExtendedDiagnostics`' scan behind the health tick (cache the result for
   `self_check`) and remove its global-state write, or re-annotate `self_check` per 0015's
   standing rule (amendment to that record, not a silent hint flip).
   **Amendment 2026-12-10 (owner).** C1 is decided: serve the cached result from the last health
   tick; `readOnlyHint` stays truthful; no live Scan or Recall inside `self_check`. The
   re-annotate alternative above is closed. C4 is listed in this phase but is decided the other
   way from the draft: keep the live fleet ping in `get_health_report`. Do not move that ping
   onto last-tick state. The known cost is a consequence below.
2. **Phase 2 — wire or retire dead surface (E1–E8, F1, F2, D1, D7).** Each counter gets a writer
   and a reader in the same commit, or is deleted with its snapshot/dashboard fields. The CSSA
   dispatcher is deleted unless the owner names a consumer. `proxy_metrics:*`/`proxy:call:*` get a
   read surface (a `query_metrics`-shaped tool or dashboard tab) or their writers are retired.
   **Amendment 2026-12-10 (owner).** E7 and E8 are wired, not deleted: real boot spans in the
   boot sequence, relay samples in the stdio proxy, and a real reconciler loop replacing the
   log-only `StartReconciler` goroutine. Every wired counter needs a writer and a reader. The
   "or is deleted" alternative in this phase does not apply to E7/E8. E3 is delete `cssaWorker`
   and `cssa_sync`; no consumer was named, so the "unless" clause is closed. D1/D7 retire the
   writers of `proxy_metrics`, `proxy:call`, and `telemetry:trace`; the read-surface alternative
   is closed. E1, E2, F1, and F2 stay open.
3. **Phase 3 — history correctness (D2, D3, D4, B3, B4).** Store per-window deltas (or compute
   deltas from consecutive cumulative snapshots) for trending; fix the reverse-seek direction;
   align bucket and tool-history timestamps; split search-latency accounting per leg; rename or
   re-aggregate the last-value fields.
   **Amendment 2026-12-10 (owner).** D2's windowed deltas are for display only. Ranking and
   fused scores stay unchanged. D3, D4, B3, and B4 stay open.
4. **Phase 4 — hardening (A3, A4, A5, B6, B7, B8, C2, C3, C5, C6, D5, D6, F3, F4, F5, G1, G2, G3).**
   Cheap `Len()`; real cleaners or honest lazy-eviction docs; L2 TTL respect; one token ledger or
   an explicit reconciliation; flush-tick runtime capture; `debug.SetMemoryLimit(-1)` read;
   flusher shutdown drain and a shed counter; gauge-size trimming for the ring; races.
   **Amendment 2026-12-10 (owner).** B6 is unify, so the breaker includes backplane spend. The
   "or an explicit reconciliation" alternative is closed. The other rows in this phase stay open.
   **Amendment 2026-12-10 (owner, batch).** Those rows, and B3, B4, and C3, are ruled in the
   state table. The phase notes above that left a row open are superseded by that batch.

Each phase's PLAN maps its tests one-to-one to the decided rows below, re-grounds the cited lines
at HEAD as its first step, and records planted breaks (a re-introduced counted probe, a
re-zeroed counter) caught by the guard tests.

### State table

| State or input | Disposition | Required outcome and proof |
| --- | --- | --- |
| Metrics-flush post-refresh probes the cache (A1) | decided 2026-12-10 (owner, batch) | Non-counting refresh (Peek + direct DB read or a counted-bypass GetTool variant); misses unchanged across a flush. `TestFlushMissDeltaZero`: flush N tools, assert miss delta 0. |
| Search/pipeline/hydrator internal GetTool probes (A2) | decided 2026-12-10 (owner, batch) | Internal callers use a non-counting path; hits/misses count user-facing lookups only. `TestCachePopulationsSeparate` pins both populations separately. |
| Inline-execution align request (A6) | decided 2026-12-10 (owner, batch) | No miss increment when the cache was never probed. `TestInlineAlignSkipsMiss`. |
| Align-cache items and hit/miss clocks (A7) | decided 2026-12-10 (owner) | `self_check` reads the align-cache item count, hits and misses from one snapshot, and labels the clocks: `items` is the live entry count, hits and misses are lifetime totals. `TestSelfCheckAlignCacheOneSnapshot`. |
| Two readers of throughput in one tick (B1) | decided 2026-12-10 (owner, batch) | Health tick computes once; surfaces read the stored value. `TestThroughputIdenticalAcrossReads`: two consecutive reads return identical throughput. |
| Warm call with 1 ms overhead (B2) | decided 2026-12-10 (owner, batch) | BootLatency recorded only on actual cold boot. `TestBootLatencyColdBootOnly`. |
| Average search latency populations (B3) | decided 2026-12-10 (owner, batch) | Split search-latency accounting per leg so `AvgSearchLatencyMs` divides a matching population (`TotalLatencyMs` from `Store.SearchTools` is not divided by align-plus-swarm `TotalSearches`). `TestSearchLatencySplitPerLeg`. |
| Last-value confidence and BM25 fields (B4) | decided 2026-12-10 (owner, batch); amended 2026-12-10 (owner) — rename, not re-aggregate | Rename `total_confidence_score` and `BM25SquashDeltas` to last-value names so the name matches the value; a last value is not rendered as an average or a total. `TestLastValueFieldsMatchName`. |
| CPU sampling (B5) | decided 2026-12-10 (owner, batch) | Persistent handle, interval-based percent. `TestCPUPercentInterval` with a controlled busy loop or a fake clock seam. |
| self_check side effects (C1) | decided 2026-12-10, decision-maker: owner — "serve the cached result from the last health tick; readOnlyHint stays truthful; no live Scan/Recall inside self_check"; amended 2026-12-10 (owner) — the payload says it is last-tick state | `TestSelfCheckServesCachedHealthTick`: returns the last health-tick result with an as-of timestamp of that tick in the payload, performs no live Scan or Recall, and `readOnlyHint` stays true. *(Note, 2026-12-30: the Recall half is met by [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md) RC11 and RC34: `self_check` has no `session_memory` key and makes no Recall call, `TestSelfCheckHasNoSessionMemory`. The cached-health-tick half is unchanged by it.)* |
| get_health_report fleet ping (C4) | decided 2026-12-10, decision-maker: owner — "keep the live fleet ping in the report" | `TestHealthReportKeepsFleetPing`: the report still pings the fleet, and its annotation and description state the known cost (up to 5 s per server; a server can restart after 3 consecutive failures). |
| Sync-state staleness and INDEX_ERROR asymmetry (C2) | decided 2026-12-10 (owner, batch) | Health tick owns the parity computation; all four outcomes map to explicit state. `TestSyncParityOwnedByHealthTick`. |
| DiagnosticStats.TotalKeys scope (C3) | decided 2026-12-10 (owner, batch); amended 2026-12-10 (owner) — rename | `TotalKeys` counts only `tool:` keys under a total-sounding name; rename it to say it counts `tool:` keys, so it is not read against the TTL totals, which count all namespaces. Cache misses stay in the cache block. `TestTotalKeysMatchesItsName`. |
| Dead lifecycle/HFSC counters (E1, E2) | decided 2026-12-10 (owner, batch); E2 amended 2026-12-15, re-approved by the owner on 2026-12-15 (see "Amendment 2026-12-15") | Wire restarts, OOM, reconnect, config-reload, ~~hfsc-fail, and swept~~. `TestLifecycleAndHFSCCountersWired`. *Amendment 2026-12-15:* E2 (`hfsc_fail`, `hfsc_swept`) is not wired; it is discharged when 0044's phase P6 deletes the legacy HFSC registry with those counters, their snapshot keys and the dashboard's HFSC cards (0044 rows U3 and U8). |
| CSSA dispatcher and cssa_sync (E3) | decided 2026-12-10, decision-maker: owner — "delete cssaWorker and cssa_sync" | `TestCSSAWorkerAndCssaSyncDeleted`: no `cssaWorker` and no `cssa_sync` writer or surface remain. |
| Unsurfaced ProxyOptimization/search counters (E4, E5) | decided 2026-12-10 (owner, batch) | Add to snapshot and `self_check`. `TestDeclaredCounterHasWriterAndReader` asserts every declared counter has a writer and a reader. |
| Panic counter coverage (E6) | decided 2026-12-10 (owner, batch) | All recovery paths increment; surfaced in the snapshot. `TestPanicsRecoveredSurfaced`. |
| Boot/relay tracers (E7), StartReconciler (E8) | decided 2026-12-10, decision-maker: owner — "wire real boot spans into the boot sequence, relay samples into the stdio proxy, and a real reconciler loop (replace the log-only StartReconciler goroutine). Every wired counter needs a writer and a reader" | `TestBootRelayAndReconcilerWired`: production boot spans, stdio-proxy relay samples, and a real reconciler loop each have a writer and a reader. |
| Write-only proxy_metrics/proxy:call/telemetry:trace namespaces (D1, D7) | decided 2026-12-10, decision-maker: owner — "retire the writers of proxy_metrics, proxy:call, and telemetry:trace"; amended 2026-12-10 (owner) — the flusher queue stays | `TestWriteOnlyMetricWritersRetired`: no production writer remains for `proxy_metrics`, `proxy:call`, or `telemetry:trace`. The Badger writes stop; the dispatch queue and its flusher stay, so D5 still drains it and counts sheds. If D1 can pass only by deleting that queue, execution stops for an amendment. |
| Trending semantics (D2) | decided 2026-12-10, decision-maker: owner — "windowed deltas for display only; ranking/fused scores unchanged"; superseded 2026-12-30 by the owner's dashboard direction (see "Amendment 2026-12-30") | ~~`TestTrendingDeltasDisplayOnly`: windowed deltas change the display only; ranking and fused scores stay unchanged.~~ *Amendment 2026-12-30:* not built; the trend history serves only today's dashboard tabs. |
| Reverse-seek window selection (D3) | decided 2026-12-10 (owner, batch); amended 2026-12-10 (owner) — seek forward; superseded 2026-12-30 (see "Amendment 2026-12-30") | ~~Seek forward to the first bucket ≥ target. `TestTrendingWindowSparseBuckets` with sparse buckets.~~ *Amendment 2026-12-30:* not built. |
| Bucket/history timestamp alignment (D4) | decided 2026-12-10 (owner, batch); superseded 2026-12-30 (see "Amendment 2026-12-30") | ~~One timestamp source per flush. `TestFlushTimestampAligned`.~~ *Amendment 2026-12-30:* not built. |
| Flusher shutdown and shed visibility (D5) | decided 2026-12-10 (owner, batch) | Ctx-aware drain and a shed counter. `TestFlusherDrainAndShedCounter`. |
| Flush retry idempotence (D6) | decided 2026-12-10 (owner, batch) | Make apply idempotent or collect-and-apply inside one retry-safe closure. `TestFlushRetryIdempotent` with an injected conflict. |
| Cache items cost and cleaners (A3, A4) | decided 2026-12-10 (owner, batch); amended 2026-12-10 (owner) — real cleaners | O(1) Len; implement the TTL cleaners, start them in production, and fix the misleading test. `TestCacheLenAndCleaners`. |
| L2 TTL resurrection (A5) | decided 2026-12-10 (owner, batch) | Honour persisted ExpiresAt; promotion TTL equals the remaining TTL. `TestL2HonoursExpiresAt`. |
| Token ledgers (B6) | decided 2026-12-10, decision-maker: owner — "unify so the breaker includes backplane spend"; superseded 2026-12-15 by 0046 row T5, re-approved by the owner on 2026-12-15 (see "Amendment 2026-12-15") | `TestBreakerIncludesBackplaneSpend`: one ledger; the breaker counts backplane spend together with downstream token spend. *Amendment 2026-12-15:* not built here. 0046 row T5 (`TestBreakerReadsPoolLedger`) keeps the ruling's one ledger including backplane spend, the breaker reading the LLM pool's total with its persisted quota, and retires downstream `token_spend` per 0046's Q6 L1 instead of adding it. |
| ReadMemStats cadence (B7), GOMEMLIMIT read (B8) | decided 2026-12-10 (owner, batch) | Flush-tick capture; read the effective limit. `TestRuntimeFlushAndMemoryLimit`. |
| Severity/enrichment mismatches (C5, C6) | decided 2026-12-10 (owner, batch) | Case-normalised enrichment gate; CRITICAL mapped to real levels or removed; metadata counts real matches. `TestSeverityEnrichmentMatches`. *(Note, 2026-12-30: the Recall legs of C5 and C6 are moot, [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md) RC34; the gate applies to the vector enrichment alone.)* |
| EMATracker marshalling race (C7) | decided 2026-12-10 (owner, batch) | Snapshot method under RLock. `TestEMATrackerMarshallingRace`. |
| Dashboard recent_errors fields (F1), ring log rendering (F2) | decided 2026-12-10 (owner, batch); amended 2026-12-10 (owner) — render, not remove; superseded 2026-12-15 by 0046 rows J1 and Y10, re-approved by the owner on 2026-12-15 (see "Amendment 2026-12-15") | JSON tags and real fields; strip the 2-byte prefix and render logs. `TestDashboardLogFieldsAndRingPrefix`. *Amendment 2026-12-15:* not built here. 0046's step 2 renders log records, with their time and fields, through its read API (`TestDashboardLogsFromReadAPI`, 0046 row J1), and its step 3 deletes the ring slog handler and its prefix (0046 row Y10). |
| Gauge overflow and UDP trim (F3, F4, F5) | decided 2026-12-10 (owner, batch); superseded 2026-12-15 by 0046 rows P5, R13 and Y10, re-approved by the owner on 2026-12-15 (see "Amendment 2026-12-15") | Ring-side priority trim and a visible overflow counter; UDP hard budget enforcement; reconnect semantics. `TestGaugeOverflowAndUDPTrim`. *Amendment 2026-12-15:* not built here. 0046's read API serves bounded snapshots and pages (its rows P5, R13) from its step 2, and its step 3 deletes the mmap gauge slot and the UDP server (its row Y10, `TestNoLegacyTelemetryPaths`). |
| Config-limit and Servers-map races (G1, G2) | decided 2026-12-10 (owner, batch) | Lock or snapshot the fields. `TestConfigLimitAndServersMapRace`. |
| Tracker fallback orphans (G3) | decided 2026-12-10 (owner, batch) | Store-back or panic-on-impossible. `TestTrackerFallbackStored`. |
| Ranking/search behaviour | out of scope | This record changes measurement only; D2's display fix must not alter fused scores. Existing search tests stay green. |
| Store-close write gate | out of scope | Verified sound (0009); telemetry fixes ride the existing gate. |
| mcplib-owned get_internal_logs schema | out of scope | Dependency-owned; tracked by 0015 S5. |
| dash --find (F6) | out of scope | Already documented as a limitation in the guide; a feature, not a defect fix. |
| android stub cost (F7), O(n²) sorts (G5), ErrorRing ordering (G4) | out of scope | L-severity; recorded, no work proposed now. |

### Amendment 2026-12-15: Phases 12 and 13 superseded, Phase 7 cut

**Status of this amendment: re-approved by the owner on 2026-12-15
("Accept all; draft PLANs (Recommended)").**

* **Rulings.** The owner ruled on 2026-12-15, on row J1 of
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md),
  verbatim: "Split: 0025 keeps 6-8 (Recommended)"; and on row U3 of
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md),
  verbatim: "Remove cards, drop 7's HFSC (Recommended)" (its row U8 records
  the effect here).
* **What stays here.** The PLAN keeps Phases 6, 7 and 8, the live-defect
  fixes (E3; E1, E4/E5, E6; E7/E8), and runs soon. 0046's step 2 verifies
  Phase 6 rather than executing it (0046 row J2). Phases 0 to 5, 9 to 11, 14
  and 15 are unchanged.
* **Phase 7's scope cut.** Its HFSC half is dropped: it wires neither
  `HFSCReassemblyFails` nor `HFSCSweptStale`, starts no sweep, and leaves
  `internal/hfsc/registry.go` alone. Row E2 is discharged when 0044's P6
  deletes the legacy registry with those counters, their snapshot keys and
  the dashboard's HFSC cards (0044 rows U3, U8). Until then
  `TestDeclaredCounterHasWriterAndReader` carries the two writerless
  counters on its explicit allow-list (Confirmation item 4), and the S4
  change that carries 0044's P6 removes the entry.
* **Phases 12 and 13 superseded** by
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md).
  The rows they carry now point there:

  | Row here | PLAN phase | 0046 rows | Where it lands in 0046 |
  | --- | --- | --- | --- |
  | B6, token ledger | 12 | T5 (and Q6 L1) | Step 3 (CS5): the breaker reads the LLM pool's total with its persisted quota, keeping this record's one-ledger ruling including backplane spend; downstream `token_spend` is retired, not added |
  | B6, velocity read by the tick | 12 | C1, O4 | Step 2 (CS4): reads never mutate collection; the inventory maps the gauge to a descriptor or a recorded retirement |
  | F1, F2, Logging tab and ring prefix | 13 | J1, L5, Y10 | Step 2 renders log records through the read API (`TestDashboardLogsFromReadAPI`); step 3 deletes the ring slog handler and its prefix |
  | F3, gauge overflow | 13 | P5, R13, Y10 | Step 2's bounded snapshots and pages; step 3 deletes the mmap gauge slot |
  | F4, F5, UDP trim and reconnects | 13 | Y10 | Step 3 deletes the UDP server; the dashboard no longer reads it after step 2 |

* **Cost.** The defects of B6 and F1–F5 stay live until 0046's steps 2 and
  3, which follow 0044's P6 in the S4 change (0046 row K1); accepted rows of
  this record move to a `proposed` one.
* **Unchanged.** Every other row, every ruling of 2026-12-10, and the
  inventory above.

### Amendment 2026-12-30: trend-history rows D2, D3 and D4 superseded (drafted; not yet approved)

* **Direction.** The owner wrote on 2026-12-30, verbatim: "Im not
  prioritizing keeping existing mcp server dashboards working, many of them
  will go away, eg: magictools DAG and pipeline related dashboards have no
  use now. The dashboards refactoring and redesign will be a separate effort
  once the cssa transport and its logging/telemetry channels are in place
  and fully integrated. The high level view is that magictools will have a
  dashboard structure with the nav bar listing only active, configured
  subservers, with relevant dashboards per sub server, and each subserver
  will have its own dashboards for observability when running in standalone
  mode. Since dashboards will all be consumers of the cssa channels in
  orchestrator mode the subservers cssa transports will connect to the cssa
  endpoint on magic tools and pass the telemetry and log data across the
  backplane." Recorded in
  [0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md)
  (record pass 4, row DB22).
* **Why D2, D3 and D4.** They correct the Badger trend history:
  `FlushMetricBucket` (`internal/db/historical.go:14-83`) and the trend
  helpers `ComputeTrending`, `ComputeDatabaseTrending` and
  `ComputeScoreBoard` (`internal/db/badger.go:2552-2627`). At `7469e80` the
  helpers' only caller is the health tick, which passes their results to
  `WriteSnapshot` (`internal/client/health_monitor.go:72-88`), so their only
  readers are today's dashboard tabs. They exist only to keep today's
  dashboard trends right, and 0063 row DB19 deletes the writer and the
  helpers. Rows D2, D3 and D4 are superseded; their three tests are not
  written, and Phase 11 of the PLAN carries B3 and B4 only.
* **Not changed.** D5 and D6 (the flusher's drain and the tool-intel
  retry), B3, B4 and every other row. B4's test still checks the dashboard
  label of the renamed fields; this amendment does not change it.
* **Status.** Drafted by a records pass on 2026-12-30; it takes effect when
  the owner approves it, as the 2026-12-15 amendment did.

## Consequences

* Good, because the owner-reported symptom (A1) and its whole class (A2, B1, C1) are fixed at the
  root: observation stops mutating measurement.
* Good, because every rendered number either has a live writer or disappears; zeros stop
  masquerading as health.
  **Amendment 2026-12-10 (owner):** E7 and E8 take the live-writer side (boot spans, relay
  samples, a real reconciler). They are not deleted.
* Good, because the guard-test shape (every counter has a writer and a reader; readers are pure)
  makes future telemetry drift a build failure instead of a dashboard mystery.
* Good, because no new dependency and no ranking change; the blast radius is measurement code.
* Neutral, because the phasing serialises on `snapshot_helpers.go` and `diagnostic_handlers.go`;
  the PLANs must sequence like 0015's did.
* Bad, because some history semantics change (D2, D3): dashboards comparing old and new trending
  values across the upgrade will see a discontinuity; the PLAN must note the cutover.
* Bad, because retiring write-only namespaces (if the owner chooses retirement) deletes the only
  copy of time-travel data; the ruling must be explicit, and the 30-day TTL means nothing older
  than 30 days is lost either way.
  **Amendment 2026-12-10 (owner):** retirement is chosen. The writers of `proxy_metrics`,
  `proxy:call`, and `telemetry:trace` go, and that time-travel copy is deleted.
* Bad, because `self_check` becoming cheap means it reports last-tick state rather than
  live-scan state; the payload must say so, or the tool keeps a `deep` argument — an open row.
  **Amendment 2026-12-10 (owner):** the deep-argument alternative is closed, and this is no
  longer an open row. `self_check` serves the cached result from the last health tick;
  `readOnlyHint` stays truthful; there is no live Scan or Recall inside `self_check`.
  **Amendment 2026-12-10 (owner):** the payload says so. It carries the as-of timestamp of the
  health tick it reports, and `TestSelfCheckServesCachedHealthTick` asserts it.
* Bad, because `get_health_report` keeps its live fleet ping (C4, decided 2026-12-10,
  decision-maker: owner — "keep the live fleet ping in the report"). Known cost: up to 5 s per
  server, and the ping can restart a server after 3 consecutive failures. The annotation and
  description must state that, and `TestHealthReportKeepsFleetPing` pins both the ping and the
  statement.

### Confirmation

1. Per-phase guard tests mapped one-to-one to the decided state-table rows, each with a planted
   break seen to fail (counted probe re-introduced; counter re-zeroed; reader re-mutating).
2. A flush-cycle regression test: N tools flushed, registry-cache miss delta 0 (A1).
3. A double-read test: two consecutive `GetSessionStats`/`GetAll` calls in one tick return
   identical throughput values (B1).
4. An inventory test enumerating every exported counter/tracer in `internal/telemetry` and
   asserting a production writer and a production reader (E-class), with an explicit allow-list
   for any the owner rules to keep dead.
5. `go test ./...` green under the process-safety rules (0010); race detector on the touched
   packages; `make check-records` and `make markdownlint` on the records.

## Pros and Cons of the Options

### A. One MADR, phased PLANs (proposed)

* Good, because the three root causes are decided once; the thirty-odd defects inherit one
  contract (one writer, one reader, pure readers) instead of thirty bespoke rulings.
* Good, because the state table gives the owner a single surface to rule on the genuinely open
  choices (CSSA, write-only namespaces, token ledgers, self_check depth).
  **Amendment 2026-12-10 (owner):** those four are ruled (E3 delete, D1/D7 retire the writers,
  B6 unify, C1 cached `self_check`). E7/E8 are wired, C4 keeps the live ping, and D2 is
  display-only. Rows still marked open were not part of this ruling.
* Bad, because the record is large; a reviewer must read the whole inventory to rule on any row.

### B. REPORT only, decide later

* Good, because reports are ungated and this could land today without a decision.
* Bad, because the owner asked for an MADR, and the findings already imply architectural choices
  (who owns each gauge, what self_check may do) that a report cannot decide; the work would stall
  at the first mutating step anyway.

### C. Adopt a metrics library

* Good, because histograms, registries and race-free gauges come for free.
* Bad, because it needs a dependency MADR of its own, rewrites every surface at once, and does
  not by itself fix the semantic defects (windowed trending, dead writers, write-only namespaces)
  — the hard parts of this inventory survive the swap.

### D. Fix A1 and the H-severity items only

* Good, because smallest diff.
* Bad, because the M/L items are the same root causes; without the inventory and the guard test
  the class regrows, and the owner explicitly asked for thoroughness.

## More Information

* Owner symptom: "the poller itself counts against the db misses counter" — mechanism at A1.
* Related records:
  [0015-MADR-carry-the-mcp-standards-title-annotations-and-constraint-keywords-on-every-own-tool.md](0015-MADR-carry-the-mcp-standards-title-annotations-and-constraint-keywords-on-every-own-tool.md)
  (the self_check read-only annotation C1 contradicts; its standing rule requires an amendment),
  [0009-MADR-stop-store-close-racing-background-writes.md](0009-MADR-stop-store-close-racing-background-writes.md)
  (the write gate telemetry rides),
  [0011-MADR-make-two-telemetry-tests-own-their-state-under-repeated-rounds.md](0011-MADR-make-two-telemetry-tests-own-their-state-under-repeated-rounds.md)
  (test-state precedent),
  [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)
  (verification constraints).
* Surface guide: [dashboard-and-observability.md](../guides/dashboard-and-observability.md).
* Method: static trace only, at `2ee96e7`; no live-service calls, no test runs. Runtime-timing
  claims (B1's near-zero second read, B2's warm 1 ms, D4's flush drift) follow from the cited
  code paths but were not measured; the PLANs' first steps re-ground every citation at HEAD.
