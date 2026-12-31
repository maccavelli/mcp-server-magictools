---
status: accepted
date: 2026-12-15
associated-madr: "0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md"
---

# Implement truthful observability, and wire or retire every dead counter

Associated MADR: [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md)

## Goal

Every rendered metric has one writer semantics and at least one reader, or it is gone. Diagnostic reads stop changing the numbers they report. `self_check` serves the last health tick. `get_health_report` keeps its live fleet ping and states the cost. Token accounting is one ledger, and the circuit breaker includes backplane spend. Boot spans, stdio relay samples, and the reconciler are real. Trending windows are display-only.

## Scope

In: the cache, telemetry, health-tick, diagnostic, dashboard, UDP, and history paths named by the decided state-table rows, plus the guide those surfaces are documented in (`docs/guides/dashboard-and-observability.md`). Tests named by those rows. No new dependency.

Out, matching the MADR state table. These rows are not done:

* Ranking and search behaviour. This work changes measurement. Windowed deltas stay on the display. Fused scores and ranking stay as they are. Existing search tests stay green.
* Store-close write gate. [0009-MADR-stop-store-close-racing-background-writes.md](0009-MADR-stop-store-close-racing-background-writes.md) already covers it. Telemetry writes keep riding that gate.
* mcplib-owned `get_internal_logs` schema. Dependency-owned, tracked by [0015-MADR-carry-the-mcp-standards-title-annotations-and-constraint-keywords-on-every-own-tool.md](0015-MADR-carry-the-mcp-standards-title-annotations-and-constraint-keywords-on-every-own-tool.md) S5.
* `dash --find` (F6). The guide already documents the limitation. It is a feature, and this plan does not build the search.
* Android ring-buffer stub cost (F7), the O(n²) selection sorts (G5), and `ErrorRing` ordering (G4). Recorded at L severity, with no work in this plan.

Where a decided row once named two mechanisms, the owner's 2026-12-10 amendment to the MADR kept the first clause, which is also what the test name describes:

* A3/A4: O(1) `Len` and real cleaners, started in production.
* B4: rename the last-value fields so the name matches the value.
* C3: rename `TotalKeys` so the name matches a `tool:`-only count. Cache misses stay in the cache block.
* D3: seek forward to the first bucket at or after the target.
* F1/F2: JSON tags, real fields, strip the 2-byte prefix, and render the log lines.

The same amendment added row A7 (align-cache clocks) to Phase 5, and made C1's payload carry the as-of timestamp of the health tick it reports.

## Grounding Reference

* The MADR inventory cites commit `2ee96e7`. Phase 0 re-reads every one of those files and lines at the HEAD the work starts from, and writes the drift into the execution record.
* An authoring read at `aaa1f61` is the baseline in Phase 0. The behaviour is still present. Line numbers that have moved are listed there.
* Packages the decided rows touch: `internal/db`, `internal/telemetry`, `internal/client`, `internal/handler`, `internal/hfsc`, `internal/llm`, `internal/intelligence`, `internal/vector`, `internal/util`, and `cmd/mcp-server-magictools`.

## Prerequisites

* The MADR is `accepted`.
* The owner approves this plan before Phase 0 runs. *Amendment 2026-12-15:* the owner re-approved the plan as amended (status `accepted`); each phase still waits for the owner's `do phase N`.
* No built binary of this module is run. Tests stay inside `go test`, per [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md).

## Amendment 2026-12-15

**Status of this amendment: re-approved by the owner on 2026-12-15 ("Accept all; draft PLANs (Recommended)"). The plan is `accepted` for Phases 0 to 11, 14 and 15 as amended; each phase waits for the owner's `do phase N`, and no phase runs before it.**

The MADR's "Amendment 2026-12-15" records the rulings: on row J1 of [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md), verbatim, "Split: 0025 keeps 6-8 (Recommended)", and on row U3 of [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md), verbatim, "Remove cards, drop 7's HFSC (Recommended)". In this plan:

* Phases 6, 7 and 8 stay and run soon. Phase 6 must be done before 0046's step 2 (CS4) starts, which verifies it (0046 row J2).
* Phase 7 drops its HFSC half: row E2, the `internal/hfsc/registry.go` file, and the HFSC cases of `TestLifecycleAndHFSCCountersWired` (struck below). E2 is discharged by 0044's P6 (0044 rows U3, U8). `TestDeclaredCounterHasWriterAndReader` allow-lists `HFSCReassemblyFails` and `HFSCSweptStale` until the S4 change that carries 0044's P6 removes them and the entry.
* Phases 12 and 13 are superseded by 0046 and do not run here. Their rows point at 0046's: B6 to T5 (and C1, O4 for the velocity read); F1 and F2 to J1 and Y10; F3 to P5, R13 and Y10; F4 and F5 to Y10. Their three tests leave this plan.
* Every other phase, row and test is unchanged.

## Amendment 2026-12-30

**Status of this amendment: drafted by a records pass on 2026-12-30; it waits for the owner's approval.**

The owner wrote on 2026-12-30, verbatim: "Im not prioritizing keeping existing mcp server dashboards working, many of them will go away, eg: magictools DAG and pipeline related dashboards have no use now. The dashboards refactoring and redesign will be a separate effort once the cssa transport and its logging/telemetry channels are in place and fully integrated. The high level view is that magictools will have a dashboard structure with the nav bar listing only active, configured subservers, with relevant dashboards per sub server, and each subserver will have its own dashboards for observability when running in standalone mode. Since dashboards will all be consumers of the cssa channels in orchestrator mode the subservers cssa transports will connect to the cssa endpoint on magic tools and pass the telemetry and log data across the backplane." The MADR's "Amendment 2026-12-30" records the effect. In this plan:

* Rows D2, D3 and D4 are superseded: the Badger trend history they correct is read only by today's dashboard tabs (`internal/client/health_monitor.go:72-88` at `7469e80`), and [0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md) row DB19 deletes the writer and the trend helpers. Their tests, `TestTrendingDeltasDisplayOnly`, `TestTrendingWindowSparseBuckets` and `TestFlushTimestampAligned`, are struck below and are not written.
* Phase 11 carries B3 and B4 only. Its files are re-grounded at its start, and a file it names only for D2 to D4 leaves the phase; the re-ground records which.
* The counts "thirty-three" and "thirty-four" in this plan are not rewritten; with this amendment, three fewer rows and tests are built here.
* Rollout's Phase 11 trend cut no longer lands.
* Every other phase, row and test is unchanged.

## Implementation Steps

### Row to test to phase

Thirty-four decided rows, thirty-four tests, each row in exactly one phase. *Amendment 2026-12-15 (re-approved):* the lines for B6, F1/F2 and F3/F4/F5 leave this plan for 0046, and E2 leaves Phase 7's line; the rest stand.

| Row | Test | Phase |
| --- | --- | --- |
| A1 | `TestFlushMissDeltaZero` | 1 |
| A2 | `TestCachePopulationsSeparate` | 1 |
| A6 | `TestInlineAlignSkipsMiss` | 1 |
| A3, A4 | `TestCacheLenAndCleaners` | 1 |
| A5 | `TestL2HonoursExpiresAt` | 1 |
| B1 | `TestThroughputIdenticalAcrossReads` | 2 |
| B2 | `TestBootLatencyColdBootOnly` | 2 |
| B5 | `TestCPUPercentInterval` | 2 |
| B7, B8 | `TestRuntimeFlushAndMemoryLimit` | 2 |
| C1 | `TestSelfCheckServesCachedHealthTick` | 3 |
| C2 | `TestSyncParityOwnedByHealthTick` | 3 |
| C7 | `TestEMATrackerMarshallingRace` | 3 |
| C4 | `TestHealthReportKeepsFleetPing` | 4 |
| A7 | `TestSelfCheckAlignCacheOneSnapshot` | 5 |
| C3 | `TestTotalKeysMatchesItsName` | 5 |
| C5, C6 | `TestSeverityEnrichmentMatches` | 5 |
| E3 | `TestCSSAWorkerAndCssaSyncDeleted` | 6 |
| E1, ~~E2~~ | `TestLifecycleAndHFSCCountersWired` (E1 only; E2 discharged by 0044's P6, amendment 2026-12-15) | 7 |
| E4, E5 | `TestDeclaredCounterHasWriterAndReader` | 7 |
| E6 | `TestPanicsRecoveredSurfaced` | 7 |
| E7, E8 | `TestBootRelayAndReconcilerWired` | 8 |
| D1, D7 | `TestWriteOnlyMetricWritersRetired` | 9 |
| D5 | `TestFlusherDrainAndShedCounter` | 10 |
| D6 | `TestFlushRetryIdempotent` | 10 |
| D2 | ~~`TestTrendingDeltasDisplayOnly`~~ superseded: owner's dashboard direction (amendment 2026-12-30) | ~~11~~ |
| D3 | ~~`TestTrendingWindowSparseBuckets`~~ superseded (amendment 2026-12-30) | ~~11~~ |
| D4 | ~~`TestFlushTimestampAligned`~~ superseded (amendment 2026-12-30) | ~~11~~ |
| B3 | `TestSearchLatencySplitPerLeg` | 11 |
| B4 | `TestLastValueFieldsMatchName` | 11 |
| B6 | ~~`TestBreakerIncludesBackplaneSpend`~~ superseded: 0046 row T5 (amendment 2026-12-15) | ~~12~~ |
| F1, F2 | ~~`TestDashboardLogFieldsAndRingPrefix`~~ superseded: 0046 rows J1, Y10 (amendment 2026-12-15) | ~~13~~ |
| F3, F4, F5 | ~~`TestGaugeOverflowAndUDPTrim`~~ superseded: 0046 rows P5, R13, Y10 (amendment 2026-12-15) | ~~13~~ |
| G1, G2 | `TestConfigLimitAndServersMapRace` | 14 |
| G3 | `TestTrackerFallbackStored` | 14 |

### Phase recipe

Every code phase follows this recipe. Phase 0 and Phase 15 say where they differ.

1. Re-read this phase's citations against the Phase 0 record.
2. On a scratch clone outside this working tree, add only this phase's tests and run them against unchanged production code. Record the command, the exit status, and the failing test names. A test that already passes does not pin the defect: stop, and do not weaken it.
3. Add those tests to the working tree and implement until they pass.
4. On a fresh copy of that green tree, apply each plant below one at a time. Run that test, record the failure, and restore the copy before the next plant. Plants never touch the working tree.
5. `gofmt -l` on the phase's Go files prints nothing. `golangci-lint run` over the packages that contain them, using the repository `.golangci.yml`, exits 0.
6. `make check-records` and `make markdownlint` exit 0.
7. Stage the phase's files and commit with `git commit --no-edit`. Pass no `-m`, `-F`, or `--amend`.

A single-package `go test` without `-race` may run on the session host. Any `-race` run, and `go test ./...`, goes through `~/.agents/skills/available-dev-hosts/scripts/pick-host` and `scripts/run-on-host`, or `~/.agents/skills/available-dev-hosts/scripts/run-heavy` when the run stays on the session host. One heavy run at a time. Run no built binary of this module (`make run`, `serve`, `go run`, or a bare binary), per [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md).

Exit criterion for every code phase: no blocker, every row in the phase tested, plants caught.

### Phase 0 — Re-ground citations at HEAD

Read-only, plus one docs commit of the execution record. No production code, and no test.

Re-read every file and line the MADR cites, at the HEAD this phase starts from. Record, in the execution record, each citation whose lines no longer contain the statement the MADR makes. Behaviour that has moved is drift. A citation whose behaviour is gone, or now contradicts a decided row, stops the plan: amend the MADR before Phase 1.

Already read while authoring this plan, at `aaa1f61`. Phase 0 confirms or replaces this list:

* `internal/db/badger.go:445-458` is `ResolveGCInterval`. The GC loop is `StartBackgroundGC` at 463-475, and the shutdown `FlushMetrics` is line 470.
* `GetTool`'s counted `Cache.Get` is `internal/db/badger.go:1313`. `SaveIntelligence` peeks at 1149 (function starts at 1120). `UpdateToolUsage` peeks at 1767 (function starts at 1724).
* `EnsureServerReady` is `internal/handler/proxy_service.go:374-396`, and the warm path still returns `time.Since`. `BootLatency` is recorded at `internal/handler/proxy_handlers.go:366-367` when that value is greater than 0.
* `computeThroughput` is still `internal/telemetry/telemetry.go:182-202`. `GetAll` is line 273 and `GetSessionStats` is line 300. The health tick reads both back to back at `internal/client/snapshot_helpers.go:155-156`.
* Downstream `token_spend` is handled at `internal/handler/proxy_postprocess_helpers.go:33-43`. The breaker is `proxyCheckTokenBudget` at `internal/handler/proxy_pipeline_helpers.go:194-198`.
* `cmd/mcp-server-magictools/main.go`: `SetMemoryLimit` is 104; quota restore is 598-599; `StartMetricsFlusher` is 1114; the reconciler goroutine is 1116-1123; the 10s health monitor starts at 1131; the registry cache-metrics log is 1252; the heartbeat samples CPU at 1267; the search-latency division is 275-276; `panicAudit` starts at 1644.
* `StartReconciler` is `internal/client/lifecycle.go:359-361` and still logs and returns. `RestartCount.Add` is line 646. The `FlushHFSCTrace` call is line 843.
* `SelfCheck` reports registry misses at `internal/handler/diagnostic_handlers.go:364`. Line 343 is the `GetExtendedDiagnostics` call. `GetSystemProcessStats` in `SelfCheck` is line 336.
* Extra `GetMetrics` calls in one snapshot are `internal/client/snapshot_helpers.go:195` and `:301`. `len(m.Servers)` is line 309. `CaptureRuntime` is called at line 171. The ring write logs at 369-371.
* `topPairsLocked` starts at `internal/telemetry/collision_metrics.go:149`. `capScoreBoardEntries` starts at `internal/db/scoreboard_helpers.go:90`.
* The confidence CAS sites are `internal/vector/store.go:637-649`, `:737-749`, and `:820-832`. The MADR's `vector/store.go` path is this file.
* `proxy:call` TTL is 7 days at `internal/db/historical.go:120`. `proxy_metrics` TTL is 30 days at `internal/telemetry/proxy_metrics.go:72`. `StartMetricsFlusher` detaches via `context.WithoutCancel` at line 58 and still ranges an unclosed channel.

Citations checked in the same pass whose lines still contain the described statement include the post-flush `Delete`/`GetTool` loop (`internal/db/metrics_flush_helpers.go:140-141`), `alignTryCacheHit` (`internal/handler/align_tools_resolve_helpers.go:31-34`), `get_health_report`'s `PingAll` (`internal/handler/diagnostic_handlers.go:113`), the three-failure restart (`internal/client/health_monitor.go:144-159`), and the reverse bucket seek (`internal/db/badger.go:2813-2818`).

Exit criterion: the execution record lists the drift at this phase's HEAD, and any citation that removes a decided behaviour has stopped the plan.

Then `make check-records`, `make markdownlint`, and `git commit --no-edit` for the execution-record edit.

### Phase 1 — Stop cache observers from counting

Rows A1, A2, A6, A3/A4, A5.

#### Files

* `internal/db/metrics_flush_helpers.go`, `internal/db/cache.go`, `internal/db/badger.go`
* `internal/db/search_fusion_helpers.go`, `internal/db/search_match_helpers.go`
* `internal/handler/align_tools_fetch.go`, `internal/handler/align_tools_resolve_helpers.go`, `internal/handler/execute_pipeline.go`, `internal/handler/cache_helpers.go`
* `internal/intelligence/hydrator.go`
* `internal/util/s3fifo.go` only if `Len` cannot be O(1) without it

#### Tests and plants

* `TestFlushMissDeltaZero` (`internal/db`): flush N tools and the registry-cache miss delta is 0. Plant: the refresh calls counted `Get` again.
* `TestCachePopulationsSeparate` (`internal/db`): internal hydration, fusion, pipeline, and schema probes leave the user-facing hit and miss counters unchanged, and a user-facing lookup still moves them. Plant: one internal caller uses counted `Get`.
* `TestInlineAlignSkipsMiss` (`internal/handler`): an align request with arguments increments no align-cache miss. Plant: increment `AlignCacheMisses` when the cache was not probed.
* `TestCacheLenAndCleaners` (`internal/db`): `Len` does not copy the cache, and a cleaner pass evicts an expired entry that nobody has `Get`. Plant: `GetMetrics` walks `Values()` for the length, or the cleaner body is empty so the expired entry survives.
* `TestL2HonoursExpiresAt` (`internal/db`): an L2 hit past `ExpiresAt` is a miss, and a live hit is promoted with the remaining TTL. Plant: promote with a fresh five minutes.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 2 — Make gauges and runtime samples single-owned

Rows B1, B2, B5, B7/B8.

#### Files

* `internal/telemetry/telemetry.go`, `internal/telemetry/os_metrics.go`, `internal/telemetry/runtime_metrics.go`
* `internal/client/snapshot_helpers.go`, `internal/client/health_monitor.go`
* `internal/handler/proxy_service.go`, `internal/handler/proxy_handlers.go`
* `cmd/mcp-server-magictools/main.go` (the memory limit and the flush cadence)

#### Tests and plants

* `TestThroughputIdenticalAcrossReads` (`internal/telemetry`): two reads in one tick return the same throughput. The tick owns the sample; surfaces read the stored value. Plant: `Swap` inside the read path.
* `TestBootLatencyColdBootOnly` (`internal/handler`): a warm `EnsureServerReady` records no `BootLatency`; a real cold boot does. Plant: `Record` whenever the returned duration is greater than 0.
* `TestCPUPercentInterval` (`internal/telemetry`): percent comes from one persistent process handle and the interval since the last sample. Plant: `process.NewProcess` on every call.
* `TestRuntimeFlushAndMemoryLimit` (`internal/telemetry`): `CaptureRuntime` runs on the flush tick, and the snapshot's limit is the limit `SetMemoryLimit` left in force. Plant: call `ReadMemStats` on the 10s tick, or read only the `GOMEMLIMIT` environment variable.

Run the phase recipe. The race run for `internal/telemetry` is heavy.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 3 — Serve cached health and own sync parity

Rows C1, C2, C7.

#### Files

* `internal/handler/diagnostic_handlers.go`, `internal/handler/diagnostic_selfcheck_helpers.go`, `internal/handler/inventory.go`
* `internal/db/badger.go` (`GetExtendedDiagnostics` moves behind the tick)
* `internal/client/health_monitor.go`, `internal/client/snapshot_helpers.go`
* `internal/telemetry/telemetry.go` (an `EMATracker` snapshot taken under its lock)

#### Tests and plants

* `TestSelfCheckServesCachedHealthTick` (`internal/handler`): the result is the last tick's diagnostics and carries that tick's as-of timestamp, the call performs no Badger scan and no Recall call, and `self_check` keeps `readOnlyHint: true` in `internal/handler/inventory.go`. Plant: a live `GetExtendedDiagnostics` scan, or a Recall call, inside `SelfCheck`, or a payload without the as-of timestamp.
* `TestSyncParityOwnedByHealthTick` (`internal/db`): the tick computes parity, and `SYNCED`, `OUT_OF_SYNC`, `INDEX_ERROR`, and `INDEX_UNAVAILABLE` each set an explicit state. Plant: leave the previous boolean in place on `INDEX_ERROR`.
* `TestEMATrackerMarshallingRace` (`internal/telemetry`): the marshalled latency is a snapshot taken under the tracker lock. Plant: marshal the live struct. Run this plant with `-race` through `run-on-host` or `run-heavy`.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 4 — Keep the live fleet ping on get_health_report

Row C4. This phase keeps `PingAll` inside `GetHealthReport`. The 10s health loop's own ping stays as well.

#### Files

* `internal/handler/diagnostic_handlers.go`
* `internal/handler/inventory.go` (the `get_health_report` description and annotations)
* `internal/client/health_monitor.go` is read to assert the restart-after-3 behaviour the description must state

#### Tests and plants

* `TestHealthReportKeepsFleetPing` (`internal/handler`): the report still pings the fleet, `readOnlyHint` stays false, and the tool description states the cost: up to 5s per server, and a server can restart after 3 consecutive ping failures. Plant: delete the `PingAll` call, or delete the cost sentence from the description.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 5 — Make diagnostic names and severity match

Rows A7, C3, C5/C6.

#### Files

* `internal/db/badger.go` (`DiagnosticStats`)
* `internal/handler/diagnostic_handlers.go`
* `internal/util/logutil/filter.go`
* `internal/client/snapshot_helpers.go` when it renders the renamed key

#### Tests and plants

* `TestSelfCheckAlignCacheOneSnapshot` (`internal/handler`): `self_check` reads the align-cache item count, hits and misses from one snapshot, and the payload labels `items` as the live entry count and hits and misses as lifetime totals. Plant: read `items` from a second, later `Len()` call, or drop the labels.
* `TestTotalKeysMatchesItsName` (`internal/db`): the field's name matches a `tool:`-only count (rename; the count stays tool-scoped), and the cache block is still the only place cache misses appear. Plant: a name that says "total" on a `tool:`-only count.
* `TestSeverityEnrichmentMatches` (`internal/handler`): enrichment follows the same case-normalised severity as the filter; `CRITICAL` maps to a level the slog pipeline emits, or the filter is removed; `total_matches` counts log matches and excludes appended enrichment lines; historical context is not a character count presented as data. Plant: gate enrichment on the exact string `ERROR`, or add the enrichment line to `total_matches`.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 6 — Delete the CSSA dispatcher

Row E3.

#### Files

* `internal/telemetry/telemetry.go` (`cssaWorker` and the shard dispatch)
* `internal/telemetry/optimization_metrics.go` (`CSSASyncOperations`)
* `internal/telemetry/ringbuffer_handler.go` (the dispatch into those channels)
* `internal/client/snapshot_helpers.go` (the `cssa_sync` field)

#### Tests and plants

* `TestCSSAWorkerAndCssaSyncDeleted` (`internal/telemetry`): no `cssaWorker` function, no `CSSASyncOperations` writer, and no snapshot or `self_check` field for `cssa_sync`. Plant: restore the worker or the counter.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 7 — Wire lifecycle, HFSC, proxy, and panic counters

Rows E1/~~E2~~, E4/E5, E6. Each wired counter gains its writer and a reader in this phase. *Amendment 2026-12-15 (re-approved):* E2, the HFSC half, is dropped; 0044's P6 discharges it by deleting the legacy registry (0044 rows U3, U8).

#### Files

* `internal/telemetry/lifecycle_events.go`, `internal/client/lifecycle.go`, `internal/client/health_monitor.go`
* ~~`internal/hfsc/registry.go` (`FinalizeStream` failure paths and `cleanStaleArtifacts`)~~ (amendment 2026-12-15: not touched)
* `internal/telemetry/optimization_metrics.go`, `internal/telemetry/search_metrics.go`
* `internal/client/snapshot_helpers.go`, `internal/handler/diagnostic_handlers.go`
* `internal/handler/proxy_handlers.go`, `internal/handler/list_tools_handler.go`, `cmd/mcp-server-magictools/main.go` (`panicAudit`)

#### Tests and plants

* `TestLifecycleAndHFSCCountersWired` (`internal/client`): a health restart, an OOM restart, a reconnection, ~~a config reload, an HFSC reassembly failure, and a stale sweep~~ and a config reload each move their counter, and the snapshot reads it (amendment 2026-12-15: the HFSC cases are dropped). Plant: `orchestrateRestart` bumps only `srv.RestartCount`~~, or `cleanStaleArtifacts` leaves `HFSCSweptStale` at zero~~.
* `TestDeclaredCounterHasWriterAndReader` (`internal/telemetry`): every declared counter in `internal/telemetry` has a production writer and a production reader. The E4 and E5 counters (`TemplatesServed`, `Tier1AutoExecutions`, `Tier2StructuredErrs`, `InlineExecutions`, `InlineSkipped`, `ExtraFieldsStripped`, `IndexDriftHits`, `ActionVerbBoostsApplied`, `DynamicGapPassesSafe`, `BM25SquashDeltas`, `LearningWeight`) are in the snapshot and in `self_check`. Counters Phase 6 deleted are absent, so they are not on the allow-list. Plant: leave `IndexDriftHits` or `TemplatesServed` with no reader. *Amendment 2026-12-15:* `HFSCReassemblyFails` and `HFSCSweptStale`, which have no writer, are on the explicit allow-list, each entry naming 0044 row U8; the S4 change that carries 0044's P6 deletes them and the entry.
* `TestPanicsRecoveredSurfaced` (`internal/handler`): the `list_tools` recovery, the align_tools recovery, `panicAudit`, and the other in-module recoveries this phase touches each call `RecordPanic`, and the snapshot reads `GetPanicCount`. Plant: one of those paths recovers and leaves the counter unchanged.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 8 — Wire boot spans, relay samples, and the reconciler

Rows E7/E8. Each of the three has a production writer and a production reader.

#### Files

* `internal/telemetry/boot_spans.go`
* `cmd/mcp-server-magictools/main.go` and `internal/client/lifecycle.go` (boot spans in the boot sequence; `StartReconciler` becomes a real loop)
* `cmd/mcp-server-magictools/proxy.go` (`stdioProxy.relay` records relay samples)
* `internal/client/snapshot_helpers.go` or `internal/handler/diagnostic_handlers.go` for the readers

#### Tests and plants

* `TestBootRelayAndReconcilerWired` (`internal/telemetry`): a production boot records a span, a stdio relay records a sample, and `StartReconciler` runs a loop until its context ends. Each series is read by the snapshot or by `self_check`. Plant, one at a time: a boot with no span, a relay with no sample, and a `StartReconciler` that logs and returns.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 9 — Retire write-only metric writers

Rows D1/D7. Production code writes no `proxy_metrics`, `proxy:call`, or `telemetry:trace` key. The in-memory LLM trace ring that `self_check` already reads stays. `DispatchProxyMetric` and `StartMetricsFlusher` stay in the tree so Phase 10 can drain them; they stop calling the store for those prefixes.

#### Files

* `internal/telemetry/proxy_metrics.go`
* ~~`internal/db/historical.go` (`FlushProxyCall`, `FlushHFSCTrace`)~~ Amended 2026-12-10 by [0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md) Phase 1: `internal/db/historical.go` (`FlushHFSCTrace` only).
* ~~`internal/client/manager.go`, `internal/client/lifecycle.go`~~ Amended 2026-12-10 by the same Phase 1: `internal/client/lifecycle.go` only. `internal/client/manager.go` is dropped.

#### Tests and plants

* `TestWriteOnlyMetricWritersRetired` (`internal/telemetry`): no production function writes a key with prefix `proxy_metrics`, `proxy:call`, or `telemetry:trace`. ~~Plant: call `FlushProxyCall`, write a `proxy_metrics:` key, or call `FlushHFSCTrace` from a production path.~~ Amended 2026-12-10: write a `proxy:call:` key from a production path, write a `proxy_metrics:` key, or call `FlushHFSCTrace` from a production path. The test still asserts all three prefixes.

#### Amendment (2026-12-10)

[0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md) Phase 1 retired the `proxy:call` writer. The struck lines above keep their original wording. Phase 9's file list keeps `internal/db/historical.go` for `FlushHFSCTrace` only and drops `internal/client/manager.go`. `TestWriteOnlyMetricWritersRetired` still asserts all three prefixes. Its plant "call `FlushProxyCall`" is now "write a `proxy:call:` key from a production path".

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 10 — Drain the flusher and make flush retry idempotent

Rows D5 and D6. D5's subject is the dispatch queue Phase 9 left behind. If Phase 9 had to delete that queue to pass its test, stop and amend the MADR: D5 requires a context-aware drain and a shed counter, and D1/D7 require those namespace writers to be gone. Both hold when the queue remains and the Badger writes do not.

#### Files

* `internal/telemetry/proxy_metrics.go`, `cmd/mcp-server-magictools/main.go` (a cancellable context for the flusher)
* `internal/db/metrics_flush_helpers.go`, `internal/db/badger.go` (retry)

#### Tests and plants

* `TestFlusherDrainAndShedCounter` (`internal/telemetry`): shutdown cancels the flusher and drains queued events, and a full queue increments a shed counter that a snapshot reads. Plant: the `default` branch logs and drops with the counter unchanged, or the goroutine uses `context.WithoutCancel` and an unclosed channel.
* `TestFlushRetryIdempotent` (`internal/db`): an injected conflict that re-runs the update closure leaves tool intel incremented once. Plant: `applyLoadedMetricToIntel` applied again on the retry.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 11 — Correct history, search latency, and last-value names

Rows ~~D2, D3, D4,~~ B3, B4. Ranking and fused scores stay on their current inputs. *Amendment 2026-12-30 (drafted):* D2, D3 and D4 are superseded; their tests below are struck, and a file named only for them leaves the phase at its re-ground.

#### Files

* `internal/db/trending_helpers.go`, `internal/db/historical.go`, `internal/db/badger.go`, `internal/db/scoreboard_helpers.go`
* `internal/telemetry/fusion_wins.go`, `internal/telemetry/search_metrics.go`
* `internal/handler/align_tools_fetch.go`, `internal/handler/pipeline_swarm_helpers.go`
* `internal/client/snapshot_search.go`, `cmd/mcp-server-magictools/main.go`
* `internal/vector/store.go`, `internal/db/search_gates.go`
* `cmd/mcp-server-magictools/dashboard_views_ext.go`

#### Tests and plants

* ~~`TestTrendingDeltasDisplayOnly` (`internal/db`): a windowed reliability delta changes the displayed trend, and a fused score for the same tools is unchanged. Plant: feed the windowed delta into the score blend.~~ Superseded (amendment 2026-12-30).
* ~~`TestTrendingWindowSparseBuckets` (`internal/db`): with buckets only after the target, the window labelled `5m` is the first bucket at or after the target, and a missing later bucket is absent rather than filled with older data. Plant: `opts.Reverse = true` and `Seek` of the target.~~ Superseded (amendment 2026-12-30).
* ~~`TestFlushTimestampAligned` (`internal/db`): the bucket key and the tool-history key for one flush use one timestamp. Plant: `time.Now().Unix()` on the tool row while the bucket stays truncated to the minute.~~ Superseded (amendment 2026-12-30).
* `TestSearchLatencySplitPerLeg` (`internal/telemetry`): `AvgSearchLatencyMs` divides a latency total by the count of the same leg. `Store.SearchTools` latency is not divided by align-plus-swarm `TotalSearches`. Plant: restore that division.
* `TestLastValueFieldsMatchName` (`internal/client`): the confidence field and the BM25 squash field are named as last values, and the dashboard renders those names. Plant: the label `Avg Confidence` on the last confidence, or a plural total name on the last BM25 delta.

Run the phase recipe. Also run the existing search tests in `internal/db`; they stay green (the out-of-scope ranking row).

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 12 — Unify the token ledger

**Superseded by [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md) (amendment 2026-12-15, re-approved by the owner).** This phase does not run under this plan. Row B6 points at 0046 row T5 (the breaker reads the LLM pool's total with its persisted quota; downstream `token_spend` is retired per 0046's Q6 L1, not added), and the velocity read at 0046 rows C1 and O4. The text below is kept as written.

Row B6.

#### Files

* `internal/telemetry/telemetry.go`, `internal/telemetry/ipc_metrics.go`
* `internal/llm/pool.go`
* `internal/handler/proxy_pipeline_helpers.go`, `internal/handler/proxy_postprocess_helpers.go`
* `cmd/mcp-server-magictools/main.go` (the quota restored at boot feeds the same ledger)

#### Tests and plants

* `TestBreakerIncludesBackplaneSpend` (`internal/handler`): one ledger. Downstream `token_spend` and backplane spend both move it, the breaker trips on their sum, and a restart restores the persisted total into that ledger. Velocity reads the tick's stored sample (the same rule as B1). Plant: the breaker reads only downstream spend.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 13 — Render dashboard logs and bound the transports

**Superseded by [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md) (amendment 2026-12-15, re-approved by the owner).** This phase does not run under this plan. Rows F1 and F2 point at 0046 rows J1 (log records rendered through the read API in its step 2) and Y10 (the ring slog handler deleted in its step 3); F3 at rows P5, R13 and Y10; F4 and F5 at row Y10 (the UDP server deleted in its step 3). The text below is kept as written.

Rows F1/F2, F3/F4/F5.

#### Files

* `internal/telemetry/error_taxonomy.go`, `internal/telemetry/ringbuffer_handler.go`, `internal/telemetry/ringbuffer.go`
* `cmd/mcp-server-magictools/dashboard_reader.go`, `cmd/mcp-server-magictools/dashboard_views.go`, `cmd/mcp-server-magictools/dashboard_views_ext.go`
* `internal/telemetry/udp_server.go`, `internal/telemetry/udp_server_helpers.go`
* `internal/client/snapshot_helpers.go` (the overflow counter's reader)

#### Tests and plants

* `TestDashboardLogFieldsAndRingPrefix` (`cmd/mcp-server-magictools`): `ErrorRingEntry` has JSON tags for the fields it actually stores, the Logging tab reads those names and shows the time, the reader strips the 2-byte ToolID prefix, and the Logging tab renders the ring lines. Plant: look up `timestamp` on a struct with no such JSON name, or leave the prefix on the rendered line.
* `TestGaugeOverflowAndUDPTrim` (`internal/telemetry`): a snapshot over the ring slot is trimmed by priority and increments a visible overflow counter; a UDP payload over the datagram budget is trimmed or dropped without deleting every client; `ReconnectCount` counts a second contact and a first contact separately; clients are reaped while the snapshot function returns nil. Plant: send the untrimmed datagram, or count the first contact as a reconnect.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 14 — Close the telemetry races

Rows G1/G2, G3.

#### Files

* `internal/client/health_monitor.go`, `internal/client/snapshot_helpers.go`
* `internal/telemetry/tool_metrics.go`, `internal/telemetry/telemetry.go`

#### Tests and plants

* `TestConfigLimitAndServersMapRace` (`internal/client`): `MonitorResources` reads the memory-limit fields under the same lock that `PollConfigChanges` writes, and `attachSearchSnapshots` reads `len(m.Servers)` under the registry lock. Run with `-race` through `run-on-host` or `run-heavy`. Plant: the unlocked read of `MemoryLimitMB`, or of `len(m.Servers)`.
* `TestTrackerFallbackStored` (`internal/telemetry`): a failed `internalToolMetricsFromMapVal` stores the replacement back, or panics on a value today's writers cannot produce. The substitute is the value later reads see. Plant: return a fresh struct that is not stored.

Run the phase recipe.

Exit criterion: no blocker, every row in this phase tested, plants caught.

### Phase 15 — Docs, full suite, and gates

No new test. The thirty-three names above are the whole test list. *Amendment 2026-12-15 (re-approved):* less the three tests of Phases 12 and 13, which 0046 supersedes.

* `docs/guides/dashboard-and-observability.md`: last-tick `self_check`, the fleet-ping cost on `get_health_report`, the retired namespaces, the wired boot, relay, and reconciler series, and the logging tab showing real log lines.
* Update this plan's execution record. Set this plan's `status` to `implemented` only when every criterion below is met, and set the docs index row to match, in that same commit.
* Full suite: `go test ./...` through `pick-host` and `scripts/run-on-host`, or `run-heavy` on the session host. One heavy run.
* `gofmt -l` prints nothing for the files this plan touched. `golangci-lint run` over those packages exits 0. `make check-records` and `make markdownlint` exit 0.
* `git commit --no-edit` for the docs and status edit.

Exit criterion: no blocker, every decided row tested, plants caught, both gates exit 0.

## Verification

* Each phase's scratch-clone run fails on the new tests, and each plant fails the test it targets. The execution record holds the command, the exit status, and the failure text.
* `go test ./...` exits 0 under the process-safety rule in [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md).
* `-race` on the packages Phases 2, 3, and 14 name, via `run-on-host` or `run-heavy`.
* Existing `internal/db` search tests stay green after Phase 11.
* `make check-records` and `make markdownlint` exit 0 before each commit.

## Rollback

Rollout is the phase commits in order. ~~Two visible cuts land with Phase 11: trending deltas become windowed, so a dashboard comparing pre-upgrade and post-upgrade trend values will show a discontinuity, and bucket windows move to the first sample at or after the target.~~ *Amendment 2026-12-30 (drafted):* neither cut lands; D2 and D3 are superseded. Phase 9 stops writing `proxy_metrics`, `proxy:call`, and `telemetry:trace`. Keys already stored expire by their TTL (30 days for `proxy_metrics`, 7 days for `proxy:call` at authoring HEAD). After Phase 3, `self_check` reports the last health tick. After Phase 4, `get_health_report` still pings the fleet and can still restart a server after three consecutive failures.

Rollback is reverting the phase commits in reverse order. A reverted binary writes the retired namespaces again and scans inside `self_check` again. Revert does not recreate keys that were never written, and it does not restore a trending series computed the old way. Record that in the execution record when a rollback happens.

## Completion Criteria

* All thirty-three decided rows have their named tests green, each seen red on a scratch clone, and each plant caught. *Amendment 2026-12-15 (re-approved):* the rows that move to 0046 (B6, F1–F5) and E2, discharged by 0044's P6, are not counted here.
* `self_check` serves the last health tick with `readOnlyHint` still true. `get_health_report` still pings the fleet and states the cost.
* `go test ./...` exits 0, `-race` is clean on the packages Phases 2, 3, and 14 name, and `make check-records` and `make markdownlint` exit 0.
* This plan's status is `implemented` only when the list above is met.

## Execution record

(Empty until the phases run.)
