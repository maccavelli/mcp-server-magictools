---
status: accepted
date: 2026-12-10
decision-makers: repository owner
consulted: "static trace of the repository at ee31549 (internal/client/manager.go, internal/db/historical.go, internal/handler proxy pipeline, internal/db store-close gate, .github/workflows/ci.yml, Makefile); two race-detector runs on a linux/amd64 fleet host through run-on-host (the seven failing tests at eecf800, and the whole module at ee31549); the Go race detector manual and memory model"
informed: "0001-PLAN-make-configure-updates-lossless.md (WP10 release gate), 0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md (Phase 9)"
---

# Retire the proxy-call history writer so a proxied result has one owner, and gate data races in CI

## Context and Problem Statement

The release gate of [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md) (WP10) requires `go test -race -count=1 ./internal/config ./cmd/mcp-server-magictools ./internal/handler` to pass. It does not: `./internal/handler` fails under the race detector. The failure predates the 0001 work. It reproduces at `eecf800`, before WP7, with the same stacks.

This record finds one root cause for every report, decides how to remove it, and decides how to keep the class from coming back unnoticed. Nothing here was run against the live service. Every finding is a static trace with file-and-line citations at `ee31549`, or the output of a race-detector run inside `go test` on a fleet host.

### The race, as measured

Two runs, both `go test -count=1 -race -tags magictoolstestseam` through `run-on-host --need linux --race` on a linux/amd64 host (WSL hosts are excluded from race runs because they report false races):

* **The whole module at `ee31549`.** Every package passed except `./internal/handler`. Seven tests failed with `race detected during execution of test`: `TestCallProxyBypassReachesPostProcess`, `TestAlignInlineBypassReachesPostProcess`, `TestInnerArgumentDoesNotBypass`, `TestNamespacedPathSameRules`, `TestAcceptanceDuckDuckGoShapedPayload`, `TestRawCacheReappliesPolicy`, and `TestPresentationWinsRingBuffer`. The log holds 16 `WARNING: DATA RACE` reports. Each of the 16 has `db.FlushProxyCall` (`internal/db/historical.go:117`), called from the goroutine `WarmRegistry.CallProxy.func1` (`internal/client/manager.go:317`), on one side. The tree that run copied also held uncommitted 0001 WP8 edits under `cmd/mcp-server-magictools` and `internal/config`. Both packages passed, and neither is on either side of any report.
* **The seven tests at `eecf800`.** Same failures, same two sides. The race is not a 0001 regression.

The other side of each report is the handler's response pipeline writing into the same result. The detector named these write sites: `PostProcessResponse` (`internal/handler/proxy_service.go:435`, `:470`), `MinifyResponse` (`proxy_service.go:642`), `stripOrchestratorSignals` (`internal/handler/proxy_postprocess_helpers.go:62`), `applyMinificationStage` (`proxy_postprocess_helpers.go:127`), and `enrichResponseDiagnostics` (`proxy_postprocess_helpers.go:205`). Reads came from `encoding/json` marshalling the same `*mcp.CallToolResult` inside `FlushProxyCall`.

### The mechanism

`WarmRegistry.CallProxy` (`internal/client/manager.go:269`) calls the sub-server (`:305-308`), then starts a bare goroutine (`:312-325`). That goroutine captures the result pointer `res` and the caller's `arguments` map, and passes both to `db.FlushProxyCall` inside a `db.ProxyCallRecord`. `CallProxy` then returns the same `res` to its caller.

Both production callers hand that result straight to `ProxyService.PostProcessResponse`:

* `call_proxy` and inline `align_tools`: `ExecuteProxy` (`internal/handler/proxy_service.go:399-407`), then `PostProcessResponse` at `internal/handler/proxy_handlers.go:436`;
* the namespaced middleware path: `Registry.CallProxy` at `internal/handler/list_tools_handler.go:238`, then `PostProcessResponse` at `:247`.

`PostProcessResponse` (`proxy_service.go:421`) changes its argument in place. It replaces `res.Content` (`:435`), adds to `res.Meta` (`:443-445`), clears `res.StructuredContent` and appends content (`:470-471`), and its helpers rewrite `TextContent.Text` through the shared pointers (`proxy_postprocess_helpers.go:59`, `:198`) and add `Meta` keys (`:127`, `:216`). Nothing orders those writes against the goroutine's marshal, so the two goroutines access the same memory with no happens-before edge. That is a data race in the Go memory model, not a test artifact: it runs on every proxied call in production. The tests only expose it because they execute this path under `-race`.

The handler already treats a result it shares as something to copy. The cache write clones the raw result before post-processing (`proxy_handlers.go:414-421`, `cloneProxyResult` at `internal/handler/proxy_pipeline_helpers.go:55-68`), and a cache hit is cloned before it is post-processed (`proxy_handlers.go:345-358`). The history goroutine is the one reader that holds the original with no copy.

A search of the other goroutine starts in `internal/handler` (`proxy_postprocess_helpers.go:48`, `proxy_handlers.go:76`, `:241`, `:412`, `proxy_pipeline_helpers.go:152`, `:188`, `execute_pipeline_run_helpers.go:178`, `:288`, `sync_handlers.go`, `audit_report_helpers.go:177`, `proxy_service.go:571`) found none that captures a `*mcp.CallToolResult`. `interceptTier1Native` and `interceptTier2HFSC` (`proxy_handlers.go:587`, `:666`) run on the calling goroutine.

### What the writer is for, and what was already decided

The goroutine persists a `proxy:call:<urn>:<unix-seconds>` key with a 7-day TTL (`internal/db/historical.go:111-124`), labelled "Time Travel Debugging (Phase 2)" (`internal/client/manager.go:311`). No production code reads that prefix. The only references outside the writer are tests (`internal/db/store_close_gate_test.go:137`, `:167`; `internal/db/historical_extra_test.go:17-18`).

[0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md) row D1 records the same fact. The owner ruled on 2026-12-10: "retire the writers of proxy_metrics, proxy:call, and telemetry:trace", and that "time-travel copy is deleted". Its PLAN schedules the retirement as Phase 9, pinned by `TestWriteOnlyMetricWritersRetired`. That PLAN is `proposed`, and Phase 9 sits behind eight earlier phases. It also bundles `proxy_metrics`, whose dispatch queue Phase 10 must keep and drain.

The same goroutine is a known loose end elsewhere. [0009-MADR-stop-store-close-racing-background-writes.md](0009-MADR-stop-store-close-racing-background-writes.md) lists it among the bare goroutines that write to the store with nothing waiting for them (row E13; the table at its "Who starts the background writers" section). [0036-REPORT-move-fleet-integration-into-magictools.md](../reports/0036-REPORT-move-fleet-integration-into-magictools.md) finding F7 notes that the goroutine "receives the result pointer; this is not evidence of an immutable snapshot or a fixed serialization order relative to later mutation".

The key also loses data by construction: two calls to one URN in the same second write the same key, and the later one wins.

### Why the gate did not catch it

* CI runs no race job. The Linux job tests with `CGO_ENABLED=0 go test ./...` (`.github/workflows/ci.yml:83-84`), and the native jobs run `go test ./...` (`:212-213`). The race detector needs cgo, and on non-Darwin systems a C compiler, so a cgo-free test step cannot run it.
* The Makefile has no race target (`Makefile:59-60` is `test`, with `-tags magictoolstestseam`).
* No CI step passes `-tags magictoolstestseam`, so tests behind that tag never run in CI at all, race or not.

### External guidance this decision relies on

* The Go race detector manual (<https://go.dev/doc/articles/race_detector>): it "only finds races that happen at runtime, so it can't find races in code paths that are not executed"; it "requires cgo to be enabled, and on non-Darwin systems requires an installed C compiler"; and "memory usage may increase by 5-10x and execution time by 2-20x".
* The Go memory model (<https://go.dev/ref/mem>): "Programs that modify data being simultaneously accessed by multiple goroutines must serialize such access." Its advice, "Don't be clever," argues against fixing this with ordering tricks.
* Effective Go (<https://go.dev/doc/effective_go#sharing>): "Do not communicate by sharing memory; instead, share memory by communicating." A value handed to another goroutine is either transferred (the sender stops touching it) or copied.

## Decision Drivers

* WP10 of the 0001 PLAN cannot pass until `./internal/handler` is clean under `-race`.
* The race is in production code on the hottest path, not in a test helper. A fix that only quiets the tests is not acceptable.
* An owner ruling already exists for this writer (0025 D1: retire it). A fix should carry out that ruling, not contradict it or build on the code it deletes.
* No new dependency. No extra serialization or copy on every proxied call when it is avoidable.
* The class must fail loudly next time. Today a race lands on `main` and is found only by a manual run.

## Considered Options

* A. Retire the `proxy:call` writer at its source, state the ownership contract, and add a race gate to `make` and CI.
* B. Keep the writer, but marshal the record synchronously before handing off bytes to a store-gated goroutine.
* C. Keep the writer, and have the handler clone every upstream result before post-processing it.
* D. Keep the writer, and synchronize: wait for the flush, or lock the result, before post-processing.
* E. Carry out 0025 Phase 9 in full now, out of order.
* F. Quarantine: exclude the seven tests under `-race`, or drop `./internal/handler` from WP10's race command.

## Decision Outcome

Chosen option: "A. Retire the `proxy:call` writer at its source, state the ownership contract, and add a race gate to `make` and CI", because it removes the only concurrent reader instead of managing it, carries out a ruling the owner already made, costs nothing per call, and adds the one guard that would have caught this before it reached `main`.

The decision has three parts.

1. **Retire the writer.** Delete the goroutine in `WarmRegistry.CallProxy` (`internal/client/manager.go:310-325`), and delete `db.ProxyCallRecord` and `db.FlushProxyCall` (`internal/db/historical.go:101-124`). Tests that call `FlushProxyCall` drop that call, because the write site no longer exists. This is the `proxy:call` part of 0025 D1, done early. `proxy_metrics` and `telemetry:trace` stay with 0025 Phase 9.
2. **State and pin the ownership contract.** `WarmRegistry.CallProxy` returns a result its caller owns outright: the registry keeps no reference to the result or to the arguments once it returns, and starts no goroutine that touches them. `PostProcessResponse` keeps its in-place contract. It may mutate and return its argument, and a caller that must keep the original passes a clone, as both cache paths already do. Both contracts go into the doc comments, and the first is pinned by a test that is meaningful under `-race`.
3. **Gate races.** Add `make race`, which runs `go test -race -count=1 -tags magictoolstestseam ./...` with cgo enabled. Add a CI `race` job on `ubuntu-24.04` that runs it on every push and pull request. For a tag, the release job waits for that job, so a racy build cannot publish.

### State table

Each row is decided, out of scope, or open. A row is decided only when the owner has ruled. The owner ruled on every row on 2026-12-10, accepting each recommendation, so no row is open.

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| W1 | the `proxy:call` history writer (`internal/client/manager.go:312-325`, `internal/db/historical.go:111-124`) | decided 2026-12-10, decision-maker: owner, in [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md) row D1 — "retire the writers of proxy_metrics, proxy:call, and telemetry:trace". No production code writes a `proxy:call:` key. `FlushProxyCall` and `ProxyCallRecord` are deleted. This record delivers the `proxy:call` part of D1 ahead of 0025 Phase 9. | `TestProxyCallHistoryWriterRetired` | add a production write of a `proxy:call:` key, or restore `FlushProxyCall` and a call to it |
| W2 | `TestProxyCallHistoryWriterRetired`'s walk meets an entry that vanished after its parent was listed (added 2026-12-13, see Amendments) | decided 2026-12-13, decision-maker: owner ("Fix both tests, then rerun (Recommended)"): the walk skips an entry whose error satisfies `errors.Is(err, fs.ErrNotExist)` and fails on every other error. The "walked no Go files" guard stays. | `TestWalkSkipsEntryThatVanishesMidWalk`, `TestWalkStillFailsOnOtherErrors` | restore `return err` for the not-exist case (`walk_fails_on_vanished`) |
| W3 | a test in `internal/intelligence` opens a `db.Store` (2026-12-13, see Amendments) | decided 2026-12-13, decision-maker: owner, same ruling: the test uses `t.TempDir()`, so nothing is written under the source tree. | `TestNoTestOpensStoreInSourceTree` (`internal/intelligence`) | restore the relative path `test_badger_prune` (`badger_prune_in_tree`) |
| O1 | a caller mutates the result `WarmRegistry.CallProxy` returned, including `Content`, each `TextContent.Text`, `Meta`, `StructuredContent`, and the arguments map it passed in | decided 2026-12-10, decision-maker: owner, who accepted the recommendation: the caller owns the result outright. `CallProxy` retains no reference to the result or the arguments after it returns, and starts no goroutine that reads them. The test drives `CallProxy` against an in-memory downstream session, mutates every field after each return, and fails under `-race` if anything still reads them. | `TestCallProxyResultIsCallerOwned` | restore a goroutine in `CallProxy` that reads the result or the arguments after return |
| O2 | `PostProcessResponse` receives a result (`internal/handler/proxy_service.go:421`) | decided 2026-12-10, decision-maker: owner, who accepted the recommendation: keep the in-place contract and document it. It may mutate and return its argument. A caller that must keep the original passes a clone. Both cache paths already do (`proxy_handlers.go:345-358`, `:414-421`). No per-call clone on the miss path. Pinned by a cache test that makes a minified hit before a bypassed hit, so post-processing a hit without its clone would rewrite the stored entry (amended 2026-12-10, see Amendments). | `TestCacheHitDoesNotMutateCachedEntry` | post-process the cached pointer itself instead of its clone (drop the clone at `proxy_handlers.go:347`) |
| H1 | WP10's race command over `./internal/config ./cmd/mcp-server-magictools ./internal/handler` | decided 2026-12-10, decision-maker: owner, who accepted the recommendation: exits 0 once W1 and O1 land, with the seven named tests green under `-race`. No test is excluded, skipped, or build-tagged out of race runs. | the WP10 race command (`go test -race -count=1 ./internal/config ./cmd/mcp-server-magictools ./internal/handler`) | revert the W1 product change on a scratch clone: the command exits non-zero with the same 16-report signature |
| G1 | a developer or agent runs the race gate | decided 2026-12-10, decision-maker: owner, who accepted the recommendation: `make race` runs `CGO_ENABLED=1 go test -race -count=1 -tags magictoolstestseam ./...`. Heavy-run rules apply: it runs through `run-on-host --race` or `run-heavy`. | `make race` exit status | on a scratch clone with W1 reverted, `make race` exits non-zero |
| G2 | a push or pull request reaches CI | decided 2026-12-10, decision-maker: owner, who accepted the recommendation: a `race` job on `ubuntu-24.04` runs `make race` (the image ships a C compiler; the job sets `CGO_ENABLED=1`). It runs alongside the `go` job, with its own timeout. | the CI `race` job on the first push after the change | none on CI: the same command's plant is G1's. The job's own first green run on `main` is the confirmation. |
| G3 | a `v*` tag is pushed | decided 2026-12-10, decision-maker: owner, who accepted the recommendation: `release` adds `race` to its `needs`, so a tag with a failing race job publishes nothing | the `needs` list of the `release` job, asserted by `TestCIReleaseNeedsRace` | drop `race` from `release.needs` |
| K1 | `proxy:call:*` keys already in a user's Badger store when the upgraded binary starts | decided 2026-12-10, decision-maker: owner, who accepted the recommendation: leave them to expire by their existing 7-day TTL (`internal/db/historical.go:120`). No purge code. This matches the rollback text of 0025's PLAN ("Keys already stored expire by their TTL"). | none: no code path is added. The execution record states that no purge was written. | n/a |
| X1 | the `proxy_metrics` and `telemetry:trace` writers (0025 D1, D7) | out of scope: 0025 Phase 9 owns them. `proxy_metrics` interacts with the dispatch queue 0025 Phase 10 must keep. Neither is on either side of any race report. | n/a | n/a |
| X2 | CI's plain test steps run without `-tags magictoolstestseam`, so tagged tests never run in CI except in the new race job | out of scope: the race job runs them on Linux. Running them on the native macOS and Windows jobs needs its own record, since they were never run there. Recorded as a follow-up. | n/a | n/a |
| X3 | `stripReservedWireKeys` deletes keys from the caller's `arguments` map before dispatch (`internal/client/manager.go:302`) | out of scope: a write on the calling goroutine, before return. No report names it. Its effect on callers that share a map is a separate question. | n/a | n/a |

### Confirmation

1. `TestProxyCallHistoryWriterRetired` and `TestCallProxyResultIsCallerOwned` are seen red on a scratch clone of the pre-change HEAD (the second under `-race`), and green after the change. Each plant in the state table is seen to fail its test.
2. The WP10 race command exits 0 on a linux/amd64 fleet host. The execution record carries the command, the exit status, and the package lines.
3. `make race` exits 0 on a linux/amd64 fleet host. On a scratch clone with the W1 product change reverted, it exits non-zero.
4. The CI `race` job is green on the first push to `main` after the change. `TestCIReleaseNeedsRace` is green and its plant is caught.
5. `go test ./...`, `gofmt`, `golangci-lint`, `make check-records`, and `make markdownlint` pass under the repository's process-safety rules ([0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)).

## Consequences

* Good, because the only concurrent reader of a proxied result is gone, so the race is removed rather than synchronized. No lock, no copy, and no marshal is added to the call path. The path loses a goroutine start and a JSON marshal per call.
* Good, because it carries out a ruling the owner already made (0025 D1) instead of investing in code that ruling deletes.
* Good, because the bare goroutine 0009 flagged as an ungated store writer (row E13) disappears with it. One fewer write races the store's close.
* Good, because races fail CI on the commit that introduces them, and a racy tag cannot publish.
* Good, because the race job is also the first CI step that runs the `magictoolstestseam` tests, so the 0001 configure tests and the live-activation tests start running in CI on Linux.
* Neutral, because 0025's PLAN must be amended: Phase 9 still owns `proxy_metrics` and `telemetry:trace`, and its `proxy:call` plant changes from "call `FlushProxyCall`" to "write a `proxy:call:` key from a production path", since the function is gone.
* Bad, because the "time travel" capture is lost seven days sooner than 0025 Phase 9 would have removed it. The owner already ruled that copy deleted, and nothing reads it.
* Bad, because CI gets slower. The whole-module race run took about two minutes of test time on a 4-CPU fleet host (`internal/db` 39 s, `internal/client` 24 s, `internal/handler` 21 s). It runs in parallel with the existing jobs, so the wall time added to a push is the difference between the two jobs, not the sum.
* Bad, because the race detector only sees executed paths. The gate catches races the tests reach, not all races. The ownership test exists so the path this record fixes stays reached.

## Pros and Cons of the Options

### A. Retire the writer, state the contract, gate races (chosen)

* Good, because it removes the cause. After it there is exactly one goroutine that can touch a fresh result.
* Good, because it carries out 0025 D1 and does not build on code that ruling deletes.
* Good, because it makes the call path cheaper, not dearer.
* Good, because the gate turns the next race into a red CI run instead of a release-day surprise.
* Neutral, because the `proxy:call` retirement leaves 0025's sequence. The amendment to that PLAN is a few lines.
* Bad, because it adds a CI job with a cgo build. The shipped binaries stay cgo-free; only the test build uses cgo.

### B. Synchronous snapshot, store-gated hand-off

`CallProxy` would `json.Marshal` the record before returning and hand the bytes to `store.goBackground` (`internal/db/badger.go:698`), which also puts the write under 0009's close gate.

* Good, because it is the textbook fix for a value that must cross goroutines: the sender copies, and the receiver gets immutable bytes.
* Good, because it keeps the capture if someone later wants it.
* Bad, because it contradicts the owner's ruling to retire this writer, and keeps a write-only namespace nobody reads.
* Bad, because it adds a full JSON marshal of every response to the synchronous path. The handler's own comments describe multi-megabyte responses (`list_tools_handler.go:243-245`).
* Bad, because the per-second key still overwrites concurrent calls to one URN.

### C. Clone at the consumer

`ExecuteProxy` or `PostProcessResponse` would run `cloneProxyResult` on every upstream result before mutating it.

* Good, because it protects post-processing from any retainer, present or future.
* Bad, because it adds a JSON marshal and unmarshal per call, on the miss path that today has none.
* Bad, because the round-trip changes the result's Go types on every miss (`StructuredContent` becomes `map[string]any`, numbers become `float64`). Today only cache hits see that, and changing it for every call is a behaviour change with its own risk.
* Bad, because the history goroutine still reads the original. It is no longer a race, but it is still a write-only writer the owner ruled retired.

### D. Synchronize

* Bad, because waiting for the Badger write before post-processing adds store latency to every proxied call.
* Bad, because a lock on a result is shared-memory coordination across two packages for data that has no reason to be shared. It is the "clever" fix the memory model warns against.

### E. Carry out 0025 Phase 9 in full now

* Good, because it would close D1 and D7 in one change.
* Bad, because 0025's PLAN is not approved, and Phase 9 depends on decisions in Phase 10 (keep and drain the `proxy_metrics` queue). Pulling it forward widens the change beyond what unblocks WP10.
* Bad, because `telemetry:trace` and `proxy_metrics` are not in any race report. They are not needed to clear the gate.

### F. Quarantine the tests

* Bad, because it hides a production data race and leaves it running on every proxied call.
* Bad, because it is the workaround the repository's rules forbid: skipping or loosening a test to make a gate pass.

## More Information

### Relation to other records

* [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md): WP10's race command is blocked by this race. When this record's PLAN completes, WP10 gets a dated entry saying its race command is unblocked, citing this record.
* [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md) and its PLAN: this record delivers the `proxy:call` part of row D1. Phase 9's file list, scope, and plant are amended. Its test, `TestWriteOnlyMetricWritersRetired`, still asserts all three prefixes when Phase 9 runs.
* [0009-MADR-stop-store-close-racing-background-writes.md](0009-MADR-stop-store-close-racing-background-writes.md): the store-close gate test enumerates every write site (`internal/db/store_close_gate_test.go:137`, `:167`). The `FlushProxyCall` site is removed from that list because the site no longer exists. No other site changes, and the gate's own behaviour is untouched.
* [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md): every new test runs inside `go test` against temp stores and in-memory transports. No built binary runs.
* [0036-REPORT-move-fleet-integration-into-magictools.md](../reports/0036-REPORT-move-fleet-integration-into-magictools.md) finding F7 observed the unsnapshotted hand-off. This record removes it.

### Owner rulings

Asked and answered on 2026-12-10. The owner accepted each recommendation:

1. Rows O1, O2, and H1: the ownership contract as written. The caller owns a `CallProxy` result, and `PostProcessResponse` keeps its in-place contract.
2. Rows G1, G2, and G3: add `make race`, a CI `race` job on every push and pull request, and make the tag release wait for it.
3. Row K1: existing `proxy:call:*` keys expire by their 7-day TTL, with no purge code.

### Amendments

* **2026-12-10, row O2's test.** Phase 1 pass 1 planted the O2 fault on a scratch clone (the clone of a cache hit at `internal/handler/proxy_handlers.go:347` removed) and `TestRawCacheReappliesPolicy` still passed. The clone does protect state: the in-memory response cache returns its stored pointer (`internal/db/cache.go:174`), so post-processing a hit without the clone rewrites the stored entry. The named test cannot see that. Its only hit is a bypassed one, which changes only `Meta` (`internal/handler/proxy_postprocess_helpers.go:125-129`), and its assertion `phase2AssertRaw` checks only `Content` and `StructuredContent`. The owner ruled on 2026-12-10 to pin O2 with a new test, `TestCacheHitDoesNotMutateCachedEntry`: fill the cache with one call, make a minified hit, then a bypassed hit. The bypassed hit must return the raw downstream result, and the stored entry must carry no `Meta` key that post-processing adds. The plant is unchanged. The decision in O2 is unchanged.

* **2026-12-13, row W1's test flaked in CI.** CI run 49143556686 on main, job "Go (linux/amd64; release build)", failed `TestProxyCallHistoryWriterRetired` with `open .../internal/intelligence/test_badger_prune: no such file or directory`. `go test ./...` runs `internal/db` and `internal/intelligence` in parallel. `TestPruneFailureAnchors` (`internal/intelligence/self_correct_test.go`) created and deleted a relative-path database directory in the source tree, and the walk listed it before it vanished. The decision in W1 is unchanged: no production code writes a `proxy:call:` key. The owner ruled on 2026-12-13 to fix both tests: rows W2 (the walk skips a vanished entry) and W3 (the store tests use `t.TempDir()`). `TestSelfCorrectIntentOutcome` in the same file had the same defect (`test_badger_self_correct`) and is under W3.

### Not verified

* The race job's wall time on a GitHub-hosted `ubuntu-24.04` runner. The two-minute figure is from a 4-CPU fleet host.
* Whether any race exists in code the tests do not execute. The detector cannot see those paths.
