---
status: proposed
date: 2026-11-29
decision-makers: repository owner (pending review)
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
| C5 | M | **`analyze_system_logs` severity semantics are inconsistent.** The vector-enrichment and Recall-enrichment branches fire only for exactly `"ERROR"` (`internal/handler/diagnostic_handlers.go:207,215`), while `FilterLogs` upper-cases input (`internal/util/logutil/filter.go:13`); `severity: "error"` filters correctly but silently skips enrichment. `CRITICAL` matches substrings like `level=DPANIC` that the slog pipeline never emits (slog levels are TRACE..ERROR, `internal/logging/logging.go`), so the CRITICAL filter is dead. The `total_matches` metadata counts appended enrichment lines as matches (`diagnostic_handlers.go:210,222-224,234`). |
| C6 | M | **Historical-trend enrichment counts characters, not data.** `get_health_report` reports `boot_snapshots_available` by counting Recall entries (`internal/handler/diagnostic_handlers.go:140-155`), but `analyze_system_logs` appends "Cross-session diagnostic data available (N chars)" (`:222-224`) — a byte count presented as diagnostic context. Neither surfaces any actual historical values. |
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

### Proposed remediation shape (one MADR, several PLANs, phasing to be confirmed by the owner)

1. **Phase 1 — stop observer pollution (A1, A2, A6, B1, B2, B5, C1, C4).** Route internal probes
   through `Peek`/a non-counting accessor; count only user-facing registry requests; make
   `computeThroughput`/velocity pure functions of (last, current) state owned by the health tick;
   record `BootLatency` only when a boot actually happened; sample CPU with a persistent process
   handle; move `GetExtendedDiagnostics`' scan behind the health tick (cache the result for
   `self_check`) and remove its global-state write, or re-annotate `self_check` per 0015's
   standing rule (amendment to that record, not a silent hint flip).
2. **Phase 2 — wire or retire dead surface (E1–E8, F1, F2, D1, D7).** Each counter gets a writer
   and a reader in the same commit, or is deleted with its snapshot/dashboard fields. The CSSA
   dispatcher is deleted unless the owner names a consumer. `proxy_metrics:*`/`proxy:call:*` get a
   read surface (a `query_metrics`-shaped tool or dashboard tab) or their writers are retired.
3. **Phase 3 — history correctness (D2, D3, D4, B3, B4).** Store per-window deltas (or compute
   deltas from consecutive cumulative snapshots) for trending; fix the reverse-seek direction;
   align bucket and tool-history timestamps; split search-latency accounting per leg; rename or
   re-aggregate the last-value fields.
4. **Phase 4 — hardening (A3, A4, A5, B6, B7, B8, C2, C3, C5, C6, D5, D6, F3, F4, F5, G1, G2, G3).**
   Cheap `Len()`; real cleaners or honest lazy-eviction docs; L2 TTL respect; one token ledger or
   an explicit reconciliation; flush-tick runtime capture; `debug.SetMemoryLimit(-1)` read;
   flusher shutdown drain and a shed counter; gauge-size trimming for the ring; races.

Each phase's PLAN maps its tests one-to-one to the decided rows below, re-grounds the cited lines
at HEAD as its first step, and records planted breaks (a re-introduced counted probe, a
re-zeroed counter) caught by the guard tests.

### State table

| State or input | Disposition | Required outcome and proof |
| --- | --- | --- |
| Metrics-flush post-refresh probes the cache (A1) | open | Proposed: non-counting refresh (Peek + direct DB read or a counted-bypass GetTool variant); misses unchanged across a flush. Regression test: flush N tools, assert miss delta 0. |
| Search/pipeline/hydrator internal GetTool probes (A2) | open | Proposed: internal callers use a non-counting path; hits/misses count user-facing lookups only. Test pins both populations separately. |
| Inline-execution align request (A6) | open | Proposed: no miss increment when the cache was never probed. Test. |
| Two readers of throughput in one tick (B1) | open | Proposed: health tick computes once; surfaces read the stored value. Test: two consecutive reads return identical throughput. |
| Warm call with 1 ms overhead (B2) | open | Proposed: BootLatency recorded only on actual cold boot. Test. |
| CPU sampling (B5) | open | Proposed: persistent handle, interval-based percent. Test with a controlled busy loop or a fake clock seam. |
| self_check side effects (C1) | open | Owner must choose: cheap cached diagnostics + re-annotate, or keep the scan and amend 0015's hint. Either way the annotation and behaviour must agree. |
| get_health_report fleet ping (C4) | open | Proposed: report reads last-tick state; ping stays in the health loop. Owner may prefer freshness over cost. |
| Sync-state staleness and INDEX_ERROR asymmetry (C2) | open | Proposed: health tick owns the parity computation; all four outcomes map to explicit state. |
| Dead lifecycle/HFSC/CSSA counters (E1, E2, E3) | open | Proposed: wire restarts/OOM/reconnect/config-reload/hfsc-fail/swept; delete CSSA dispatcher and cssa_sync unless a consumer is named. Owner ruling needed on CSSA. |
| Unsurfaced ProxyOptimization/search counters (E4, E5) | open | Proposed: add to snapshot + self_check; guard test asserts every declared counter has a writer and a reader. |
| Panic counter coverage (E6) | open | Proposed: all recovery paths increment; surfaced in snapshot. |
| Boot/relay tracers (E7), StartReconciler (E8) | open | Proposed: wire boot spans into the boot sequence and relay samples into the stdio proxy, or delete. Owner ruling needed on scope. |
| Write-only proxy_metrics/proxy:call/telemetry:trace namespaces (D1, D7) | open | Owner must choose: build the read surface, or retire the writers. Disk-cost evidence should inform this. |
| Trending semantics (D2) | open | Proposed: windowed deltas from consecutive snapshots. Whether ranking may consume the corrected deltas is a separate owner ruling (default: display-only). |
| Reverse-seek window selection (D3) | open | Proposed: seek forward to the first bucket ≥ target (or nearest with explicit labelling). Test with sparse buckets. |
| Bucket/history timestamp alignment (D4) | open | Proposed: one timestamp source per flush. Test. |
| Flusher shutdown and shed visibility (D5) | open | Proposed: ctx-aware drain + shed counter. Test. |
| Flush retry idempotence (D6) | open | Proposed: make apply idempotent or collect-and-apply inside one retry-safe closure. Test with injected conflict. |
| Cache items cost and cleaners (A3, A4) | open | Proposed: O(1) Len; implement cleaners or document lazy-only eviction and fix the misleading test. |
| L2 TTL resurrection (A5) | open | Proposed: honour persisted ExpiresAt; promotion TTL = remaining TTL. Test. |
| Token ledgers (B6) | open | Owner must choose: unify, or document the two ledgers and exclude backplane spend from the breaker explicitly. |
| ReadMemStats cadence (B7), GOMEMLIMIT read (B8) | open | Proposed: flush-tick capture; read the effective limit. Tests. |
| Severity/enrichment mismatches (C5, C6) | open | Proposed: case-normalised enrichment gate; CRITICAL mapped to real levels or removed; metadata counts real matches. |
| EMATracker marshalling race (C7) | open | Proposed: snapshot method under RLock. Race test. |
| Dashboard recent_errors fields (F1), ring log rendering (F2) | open | Proposed: json tags + real fields; strip the 2-byte prefix and render logs or remove the transport. |
| Gauge overflow and UDP trim (F3, F4, F5) | open | Proposed: ring-side priority trim + visible overflow counter; UDP hard budget enforcement; reconnect semantics. |
| Config-limit and Servers-map races (G1, G2) | open | Proposed: lock or snapshot the fields. Race test. |
| Tracker fallback orphans (G3) | open | Proposed: store-back or panic-on-impossible; test. |
| Ranking/search behaviour | out of scope | This record changes measurement only; D2's display fix must not alter fused scores. Existing search tests stay green. |
| Store-close write gate | out of scope | Verified sound (0009); telemetry fixes ride the existing gate. |
| mcplib-owned get_internal_logs schema | out of scope | Dependency-owned; tracked by 0015 S5. |
| dash --find (F6) | out of scope | Already documented as a limitation in the guide; a feature, not a defect fix. |
| android stub cost (F7), O(n²) sorts (G5), ErrorRing ordering (G4) | out of scope | L-severity; recorded, no work proposed now. |

## Consequences

* Good, because the owner-reported symptom (A1) and its whole class (A2, B1, C1) are fixed at the
  root: observation stops mutating measurement.
* Good, because every rendered number either has a live writer or disappears; zeros stop
  masquerading as health.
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
* Bad, because `self_check` becoming cheap means it reports last-tick state rather than
  live-scan state; the payload must say so, or the tool keeps a `deep` argument — an open row.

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
