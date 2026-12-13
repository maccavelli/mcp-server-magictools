---
status: implemented
date: 2026-12-10
associated-madr: "0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md"
---

# Implement retiring the proxy-call history writer and gating data races in CI

Associated MADR: [0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md)

## Goal

`./internal/handler` passes under the race detector, so WP10 of [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md) can run its race command. The cause is removed at its source: the per-call `proxy:call` history goroutine in `WarmRegistry.CallProxy` is deleted, as 0025 row D1 already ruled. The result a caller gets from `CallProxy` is pinned as caller-owned. A `make race` target and a CI `race` job make the next race fail on the commit that introduces it, and a tag cannot publish past a failing race job.

## Scope

In:

* `internal/client/manager.go`: delete the history goroutine and document the ownership contract on `WarmRegistry.CallProxy`.
* `internal/db/historical.go`: delete `ProxyCallRecord` and `FlushProxyCall`.
* `internal/db/historical_extra_test.go`, `internal/db/store_close_gate_test.go`, `internal/db/store_close_recover_test.go`: drop the deleted write site from their call lists and comments.
* `internal/handler/proxy_service.go`: document the in-place contract on `PostProcessResponse`.
* New tests: `TestProxyCallHistoryWriterRetired` (`internal/db`), `TestCallProxyResultIsCallerOwned` (`internal/client`), `TestCacheHitDoesNotMutateCachedEntry` (`internal/handler`, added by the 2026-12-10 deviation), and `TestCIReleaseNeedsRace` (`cmd/mcp-server-magictools`).
* `Makefile` (`race` target), `.github/workflows/ci.yml` (`race` job, and `release.needs`).
* Docs: `README.md` (Project verification), `docs/guides/testing-and-process-safety.md` (its existing `make race` sentence becomes true), and `docs/README.md` index rows.
* Record edits: dated amendments to `0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md` (Phase 9) and `0001-PLAN-make-configure-updates-lossless.md` (WP10).

Out, matching the MADR state table:

* The `proxy_metrics` and `telemetry:trace` writers (row X1). 0025 Phase 9 keeps them.
* Running `magictoolstestseam` tests on the native macOS and Windows CI jobs (row X2). A follow-up record.
* `stripReservedWireKeys` mutating the caller's map (row X3).
* Any purge of existing `proxy:call:*` keys (row K1, decided: they expire by TTL).
* No new dependency. `gopkg.in/yaml.v3` is already a direct dependency (`go.mod:31`) and is the only library `TestCIReleaseNeedsRace` uses.

## Grounding Reference

Authoring read at `ee31549`. Phase 0 confirms or replaces these at the HEAD execution starts from:

* `WarmRegistry.CallProxy` is `internal/client/manager.go:269`. `stripReservedWireKeys(arguments)` is `:302`. `sess.CallTool` is `:305-308`. The comment naming "Time Travel Debugging (Phase 2)" is `:311`. The goroutine is `:312-325`, and its `db.FlushProxyCall` call is `:317`.
* `ProxyCallRecord` is `internal/db/historical.go:101-109`. `FlushProxyCall` is `:111-124`, with the key at `:116`, the marshal at `:117`, and the 7-day TTL at `:120`.
* `ExecuteProxy` is `internal/handler/proxy_service.go:399-407`. `PostProcessResponse` starts at `:421` and writes `res.Content` at `:435`.
* `call_proxy` post-processes at `internal/handler/proxy_handlers.go:436`. The cache hit clones at `:347`. The cache write clones at `:414-421`.
* The namespaced path calls `Registry.CallProxy` at `internal/handler/list_tools_handler.go:238` and post-processes at `:247`.
* `cloneProxyResult` is `internal/handler/proxy_pipeline_helpers.go:55-68`.
* Test references to the writer: `internal/db/store_close_gate_test.go:137` (the call) and `:167` (the key `proxy:call:srv:tool:1` in the expected list); `internal/db/historical_extra_test.go:17-18`; the comment at `internal/db/store_close_recover_test.go:171`.
* CI: the Linux job's test step is `.github/workflows/ci.yml:83-84` (`CGO_ENABLED=0 go test ./...`). The `release` job's `needs` is `:265`. No race step exists. The Makefile `test` target is `Makefile:59-60`. No `race` target exists.
* The race signature: 16 reports in the seven tests the MADR names, each with `db.FlushProxyCall` under `WarmRegistry.CallProxy.func1` on one side.

## Prerequisites

* The MADR's open rows (O1, O2, H1, G1, G2, G3, K1) are ruled, and the MADR is `accepted`.
* The owner approves this plan. Met 2026-12-10: the owner ruled every open row, the MADR is `accepted`, and the owner approved execution.
* 0001 WP8 is committed, so this work does not interleave with uncommitted edits in `cmd/mcp-server-magictools` and `internal/config`.
* No built binary of this module is run (`make run`, `serve`, `go run`, or a bare binary), per [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md). Every test uses temp stores and in-memory transports.

## Implementation Steps

### Row to test to phase

| Row | Test | Phase |
| --- | --- | --- |
| W1 | `TestProxyCallHistoryWriterRetired` | 1 |
| W2 | `TestWalkSkipsEntryThatVanishesMidWalk`, `TestWalkStillFailsOnOtherErrors` (added 2026-12-13) | 4 |
| W3 | `TestNoTestOpensStoreInSourceTree` (added 2026-12-13) | 4 |
| O1 | `TestCallProxyResultIsCallerOwned` | 1 |
| O2 | `TestCacheHitDoesNotMutateCachedEntry` (amended 2026-12-10; was `TestRawCacheReappliesPolicy`) | 1 |
| H1 | the WP10 race command | 1 |
| G1 | `make race` exit status | 2 |
| G2 | the CI `race` job | 2 |
| G3 | `TestCIReleaseNeedsRace` | 2 |
| K1 | none (no code); recorded in the execution record | 1 |

### Phase recipe

Every code phase follows this recipe. Phase 0 and Phase 3 say where they differ.

1. Re-read this phase's citations against the Phase 0 record.
2. On a scratch clone made from the local repository (outside this working tree), add only this phase's new tests and run them against unchanged production code. Record the command, the exit status, and the failing test names. A new test that passes before the change does not pin the defect: stop and report. Do not weaken it.
3. Add those tests to the working tree and make the product change until they pass.
4. On a fresh scratch clone of that green tree, apply each plant below one at a time. Run the targeted test, record the failure line, and discard the change before the next plant. Plants never touch the working tree.
5. `gofmt -l` on the phase's Go files prints nothing. `golangci-lint run -c .golangci.yml` over the packages that contain them exits 0.
6. `make check-records` and `make markdownlint` exit 0.
7. Stage only this phase's files by explicit path, and commit with `git commit --no-edit`. No `-m`, `-F`, `-c`, `-C`, or `--amend`.

A single-package `go test` without `-race` may run on the session host. Every `-race` run, `go test ./...`, and `make race` goes through `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --race`, or `~/.agents/skills/available-dev-hosts/scripts/run-heavy` when it must stay on the session host. One heavy run at a time per host. WSL hosts are excluded from race runs. Committed records name a host only by its OS and architecture.

Exit criterion for every code phase: no blocker, every row in the phase tested, plants caught.

### Phase 0 — Re-ground citations and record the red baseline

Read-only, plus one docs commit of the execution record. No production code and no test.

1. Re-read every file and line in the Grounding Reference at the HEAD this phase starts from. Record drift. A citation whose behaviour is gone, or now contradicts a row, stops the plan for a MADR amendment.
2. Search `cmd/` and `internal/` (non-test Go files) for every `go` statement and every `submitBackground`/`goBackground` call that captures a `*mcp.CallToolResult` or the `arguments` map of a proxied call. Record the list. Any capture besides `manager.go:312-325` stops the plan: the MADR's single-cause finding must be amended first.
3. Run the red baseline: `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/handler`. Record the exit status, the failing test names, the number of `WARNING: DATA RACE` reports, and that each has `db.FlushProxyCall` on one side. Expected: exit 1, the seven tests, 16 reports. A different count is recorded, not explained away.
4. `make check-records`, `make markdownlint`, then `git commit --no-edit` for the execution-record edit.

Exit criterion: the execution record lists drift, the capture search, and the red baseline. No stopping condition was hit.

### Phase 1 — Retire the writer and pin result ownership

Rows W1, O1, O2, H1, K1.

#### Files

* `internal/client/manager.go`
* `internal/db/historical.go`
* `internal/db/historical_extra_test.go`, `internal/db/store_close_gate_test.go`, `internal/db/store_close_recover_test.go`
* `internal/handler/proxy_service.go` (doc comment only)
* new `internal/db/proxy_call_retired_test.go`
* new `internal/client/call_proxy_ownership_test.go`
* new `internal/handler/cache_hit_ownership_test.go` (added by the 2026-12-10 deviation)
* `docs/decisions/0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md` (dated amendment to Phase 9)

#### Product change

1. In `WarmRegistry.CallProxy`, delete the comment at `:311` and the goroutine at `:312-325`. Keep everything else: active-call tracking, the timeout and cancellation wiring, `stripReservedWireKeys`, the latency measure, and the success and failure bookkeeping.
2. Extend the `CallProxy` doc comment with the contract from row O1: the returned result and the passed `arguments` belong to the caller, and the registry keeps no reference to either once it returns.
3. In `internal/db/historical.go`, delete `ProxyCallRecord` and `FlushProxyCall` (`:101-124`). Keep the imports the remaining functions use. `encoding/json` stays for `FlushMetricBucket` and the others.
4. In the store-close tests, remove the `FlushProxyCall` call (`store_close_gate_test.go:137`) and the `proxy:call:srv:tool:1` key from its expected list (`:167`). Remove the `FlushProxyCall` call from `historical_extra_test.go:17-18`, and the name from the comment at `store_close_recover_test.go:171`. Every other write site in those lists stays, and their assertions are unchanged. The execution record states that the site was removed because it no longer exists, citing 0009.
5. Extend the `PostProcessResponse` doc comment with the contract from row O2: it may mutate and return its argument, and a caller that must keep the original passes a clone (as the cache paths do).
6. Write no purge of existing `proxy:call:*` keys (row K1). Say so in the execution record.

#### Tests and plants

* `TestProxyCallHistoryWriterRetired` (`internal/db/proxy_call_retired_test.go`). It walks every non-test `.go` file under the module's `cmd/` and `internal/` directories, located from the test's package directory, and parses each with `go/parser`. It fails, naming file and line, on any string literal containing `proxy:call:`, or any identifier `FlushProxyCall` or `ProxyCallRecord`. It must find at least one file, so a wrong root fails instead of passing empty. Red at the pre-change HEAD: it names `internal/db/historical.go` and `internal/client/manager.go`. Plants: (a) restore `FlushProxyCall` and its call in `CallProxy`; (b) add `fmt.Sprintf("proxy:call:%s", urn)` used as a store key in any production file.
* `TestCallProxyResultIsCallerOwned` (`internal/client/call_proxy_ownership_test.go`). Build a `WarmRegistry` with a temp `db.Store`, and a `SubServer` whose `Session` is the client side of `mcp.NewInMemoryTransports()` (the pattern in `internal/handler/phase2_contract_test.go:70-103`). The downstream tool returns a fresh result with two `TextContent` blocks, a non-nil `StructuredContent` map, and a `Meta` map. Call `CallProxy` 25 times. After each return, overwrite `Content`, every `TextContent.Text`, `Meta`, and `StructuredContent`, and add and delete keys in the `arguments` map passed in. After the loop, close the client and server sessions, then the store, so any store-gated background work drains before the test returns. The test has no correctness assertion beyond `CallProxy` returning no error. Its check is the race detector: under `-race`, any goroutine that still reads the result or the arguments reports a race inside this test. Red at the pre-change HEAD under `-race`: run it via `run-on-host --need linux --race` on the scratch clone and record the report naming `db.FlushProxyCall`. Plant, under `-race`: restore the goroutine at `manager.go:312-325`. The test must fail with `race detected during execution of test`. The test's doc comment says it is meaningful only under `-race`.
* ~~`TestRawCacheReappliesPolicy` (existing, `internal/handler/phase2_contract_test.go:434`). No edit. Plant for row O2: drop the clone of the cached result at `proxy_handlers.go:347` so the cached pointer itself is post-processed. The test must fail. If it does not, stop: O2's pin is wrong, and the MADR needs an amendment naming a test that does catch it.~~ Superseded by the 2026-12-10 deviation below: the plant did not fail this test.
* `TestCacheHitDoesNotMutateCachedEntry` (`internal/handler/cache_hit_ownership_test.go`, added by the 2026-12-10 deviation). Reuse the phase-2 fixture (`newPhase2Fixture`, `phase2Schema(false)`, `phase2ResultFactory`, `phase2Call`, `phase2RawResult`, `phase2AssertRaw` in `internal/handler/phase2_contract_test.go`). Call once with minification on (a miss that fills the cache), call again with the same arguments and minification on (a hit that is rendered), then call a third time with bypass (a hit). Assert the third response with `phase2AssertRaw`, that the downstream tool was called once, and that the entry read back from `h.Responses` for that cache key has the raw `Content` and `StructuredContent` and no `bypass_minification` or other `Meta` key that post-processing adds. It is green at the pre-change HEAD, because the clone already exists; that is expected for a pin of existing behaviour, so step 2 of the phase recipe does not apply to it. Its evidence is the plant. Plant for row O2: drop the clone of the cached result at `proxy_handlers.go:347` so the cached pointer itself is post-processed. The test must fail. If it does not, stop.
* Row H1: after the change, run `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race ./internal/config ./cmd/mcp-server-magictools ./internal/handler`, which is WP10's command, without the seam tag, as WP10 writes it. Then run it again with `-tags magictoolstestseam`. Both must exit 0. Record the package lines. H1's plant: on a scratch clone, revert step 1 of the product change and run the same command. It must exit non-zero, with reports naming `db.FlushProxyCall`.

#### Record edit

Append a dated amendment to Phase 9 of `0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md`. The `proxy:call` writer was retired by this plan's Phase 1, citing this MADR by full filename. Phase 9's file list keeps `internal/db/historical.go` for `FlushHFSCTrace` only, and drops `internal/client/manager.go`. Its test still asserts all three prefixes. Its plant "call `FlushProxyCall`" becomes "write a `proxy:call:` key from a production path". Strike or annotate the original lines; do not rewrite them.

Run the phase recipe. Session-host checks: `go test -count=1 -tags magictoolstestseam ./internal/client ./internal/db ./internal/handler`. Race check: `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/client ./internal/db ./internal/handler`, which must exit 0.

Exit criterion: no blocker; rows W1, O1, O2, and H1 tested; plants caught; K1 recorded.

### Phase 2 — Gate races in make and CI

Rows G1, G2, G3.

#### Files

* `Makefile`
* `.github/workflows/ci.yml`
* new `cmd/mcp-server-magictools/ci_release_gate_test.go`
* `README.md` (Project verification)
* `docs/guides/testing-and-process-safety.md`

#### Product change

1. `Makefile`: add `race` to the `.PHONY` list beside `test`, and a target `race: ## Runs every test under the race detector (needs cgo and a C compiler; heavy: run through run-on-host or run-heavy)` whose recipe is `CGO_ENABLED=1 go test -race -count=1 -tags magictoolstestseam ./...`. Match the `test` target's style.
2. `.github/workflows/ci.yml`: add a job `race` named `Go race detector (linux/amd64)`, `runs-on: ubuntu-24.04`, `timeout-minutes: 25`. Steps: checkout and setup-go, pinned to the same action SHAs the `go` job uses, with `go-version-file: go.mod` and `cache: true`; then `make race`. The job sets `CGO_ENABLED: "1"` in its `env`. It has no `if:`, so it runs on every push, pull request, tag, and manual dispatch. It does not upload artifacts.
3. `.github/workflows/ci.yml`: change `release.needs` from `[go, go-native, smoke-native]` to `[go, go-native, smoke-native, race]`.
4. `docs/guides/testing-and-process-safety.md`: its sentence listing `make race` among the safe commands becomes true. Add one sentence saying what `make race` runs, that it needs cgo and a C compiler, and that CI runs it on Linux.
5. `README.md`, Project verification: add the race job to the description of what CI runs, and add `make race` to the local verification block, noting it is heavy.

#### Tests and plants

* `TestCIReleaseNeedsRace` (`cmd/mcp-server-magictools/ci_release_gate_test.go`). It reads `.github/workflows/ci.yml` from the module root, located from the test's package directory, and decodes it with `gopkg.in/yaml.v3` into a minimal struct. It asserts: a job `race` exists; it runs on `ubuntu-24.04`; its `env` sets `CGO_ENABLED` to `1`; one of its steps runs `make race`; it has no `if:`; and `jobs.release.needs` contains `race`. Each failure names the field. Red at the pre-change HEAD: no `race` job. Plants, one at a time on a scratch clone: drop `race` from `release.needs`; set the job's `CGO_ENABLED` to `0`; add `if: github.ref_type == 'tag'` to the job; replace `make race` with `go test ./...`.
* Row G1: `run-on-host --need linux --race --max-wait 1800 -- make race` exits 0. Record the package lines. Plant: on a scratch clone with Phase 1's step 1 reverted, the same command exits non-zero with reports naming `db.FlushProxyCall`.
* Row G2: after this phase is pushed (the owner's standing approval to push to `main` covers it), the CI `race` job on that push is green. Read its conclusion with one bounded `gh run view` or `gh run watch --exit-status` call that exits on its own. Do not leave a polling loop running. Record the run URL, the job conclusion, and its duration. If the job fails, stop and treat it as a deviation: evidence, then options, recommended first.

Run the phase recipe.

Exit criterion: no blocker; rows G1, G2, and G3 tested; plants caught; the first CI `race` job on `main` is green.

### Phase 3 — Close out

Docs and records only. No production code and no test.

1. Append a dated entry to WP10 of `0001-PLAN-make-configure-updates-lossless.md`: its race command passed in this plan's Phase 1, citing this MADR and PLAN by full filename, with the command and the exit status. WP10's own gate is still WP10's to run.
2. Set this plan's `status` to `implemented` (amended 2026-12-10: was `complete`, which `scripts/check_records.py` does not accept). Set the MADR's status to match the owner's acceptance if it has not already been set. Update both index rows in `docs/README.md` in the same commit. Stage `docs/README.md` so that only this plan's rows land; the owner's uncommitted rows in that file stay out of the commit.
3. Execution record: one entry per phase pass, with the commands, exit statuses, and failure text, plus the follow-up for row X2.
4. `make check-records`, `make markdownlint`, then `git commit --no-edit`.

Exit criterion: no blocker; every decided row tested; both gates exit 0; the index matches the statuses.

### Deviation, 2026-12-10: row O2's pin

Evidence: Phase 1 pass 1 planted the O2 fault on a scratch clone (drop the clone at `internal/handler/proxy_handlers.go:347`). `TestRawCacheReappliesPolicy` passed, exit 0. The test's only hit is bypassed, which changes only `Meta` (`internal/handler/proxy_postprocess_helpers.go:125-129`), and `phase2AssertRaw` checks only `Content` and `StructuredContent`. The in-memory response cache returns its stored pointer (`internal/db/cache.go:174`), so the clone does protect the stored entry. Pre-existing gap in the record, not in the code.

Resolution chosen by the owner on 2026-12-10: pin O2 with the new `TestCacheHitDoesNotMutateCachedEntry` described in Phase 1, with the same plant. The MADR's O2 row and Amendments section record it. Phase 1 resumes as pass 2 on a fresh agent from pass 1's uncommitted edits. Pass 1's red evidence and the W1 and O1 plants stand, and pass 2 does not repeat them.

### Deviation, 2026-12-10: the finished status word

Evidence: Phase 3 pass 1 stopped before any edit. Step 2 set this plan's status to `complete`, but `scripts/check_records.py:72` accepts only `proposed`, `accepted`, `in-progress`, `deferred`, `implemented`, `rejected`, `withdrawn`, or `superseded by …`, so `make check-records` would fail. Every finished PLAN in this tree uses `implemented`. The error was in this record, not in the checker.

Resolution: the finished status is `implemented`, the repository's word for it. Step 2 and the completion criteria now say so. The checker is unchanged.

### Deviation, 2026-12-13: flaky walk in `TestProxyCallHistoryWriterRetired`

Evidence: CI run 49143556686 on main, job "Go (linux/amd64; release build)", log line about 919: `--- FAIL: TestProxyCallHistoryWriterRetired (0.04s)`, `proxy_call_retired_test.go:32: open .../internal/intelligence/test_badger_prune: no such file or directory`. The walk fails on any walk error. `internal/intelligence/self_correct_test.go` used relative database paths, so a parallel package's test created and deleted a directory under the source tree mid-walk. Introduced with this plan's Phase 1 test; not seen locally.

Resolution chosen by the owner on 2026-12-13 ("Fix both tests, then rerun (Recommended)"), recorded as MADR rows W2 and W3 and an amendment:

* ~~`TestProxyCallHistoryWriterRetired` fails on any walk error.~~ The walk moves into `walkProductionGoFiles`, which skips an entry that fails `errors.Is(err, fs.ErrNotExist)` and returns every other error. The "walked no Go files" guard stays. New file `internal/db/proxy_call_retired_walk_test.go` holds `TestWalkSkipsEntryThatVanishesMidWalk` and `TestWalkStillFailsOnOtherErrors`.
* Both store tests in `internal/intelligence/self_correct_test.go` use `t.TempDir()`. New `internal/intelligence/no_tree_writes_test.go` holds `TestNoTestOpensStoreInSourceTree`, which parses the package's tests and fails on `NewStore` given a string literal or an identifier assigned from one.

Files added to the scope: the two test files above, `internal/db/proxy_call_retired_test.go` (edited), `internal/intelligence/self_correct_test.go` (edited).

## Verification

* Phase 0's red baseline shows the 16-report signature at the starting HEAD.
* Each new test is seen red on a scratch clone before its change. The ownership test is seen red under `-race`. Each plant fails its test. The execution record holds the command, the exit status, and the failure text for each.
* WP10's race command exits 0 with and without `-tags magictoolstestseam`.
* `make race` exits 0 on a linux/amd64 fleet host, and exits non-zero on a scratch clone with the writer restored.
* `go test ./...` exits 0 through `run-on-host` under the process-safety rule in [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md).
* The first CI `race` job on `main` after Phase 2 is green.
* `gofmt -l` prints nothing for the touched Go files, `golangci-lint run` exits 0 over their packages, and `make check-records` and `make markdownlint` exit 0 before each commit.

## Rollout

Rollout is the phase commits in order, pushed to `main`. From Phase 1 on, an upgraded service writes no `proxy:call:*` keys. Keys already stored expire within 7 days by their TTL (row K1). Nothing reads them, so no user-visible surface changes. From Phase 2 on, every push runs the race job, and a tag cannot publish unless that job passes.

## Rollback

Rollback is reverting the phase commits in reverse order. Reverting Phase 2 removes the race job and the release dependency. Reverting Phase 1 restores the writer and the race with it: the seven handler tests fail under `-race` again, and WP10's race command is blocked again. A revert does not recreate `proxy:call` keys that were never written. Record any rollback in the execution record.

## Completion Criteria

* Rows W1, O1, O2, H1, G1, G2, and G3 have their named tests or commands green. Each was seen red before its change, and each plant was caught.
* WP10's race command exits 0, and the 0001 PLAN's WP10 carries the dated entry.
* `make race` exists and passes. The CI `race` job is green on `main`, and `release` needs it.
* 0025's PLAN Phase 9 carries the dated amendment.
* This plan's status is `implemented` only when everything above holds.

## Execution record

### Phase 0, pass 1 (2026-12-10)

HEAD `cd0a7c3`. No production file and no test file was edited. No stopping condition was hit.

#### Drift

Every Grounding Reference citation was re-read at this HEAD. Behaviour matches the citation, and none of it contradicts a decided row.

* `WarmRegistry.CallProxy` is `internal/client/manager.go:269`. `stripReservedWireKeys(arguments)` is `:302`. `sess.CallTool` is `:305-308`. The "Time Travel Debugging (Phase 2)" comment is `:311`. The goroutine is `:312-325`. `db.FlushProxyCall` is `:317`.
* `ProxyCallRecord` is `internal/db/historical.go:101-109`. `FlushProxyCall` is `:111-124`. The key is `:116`, the marshal is `:117`, and the 7-day TTL is `:120`.
* `ExecuteProxy` is `internal/handler/proxy_service.go:399-407`. `PostProcessResponse` starts at `:421` and writes `res.Content` at `:435`.
* `call_proxy` post-processes at `internal/handler/proxy_handlers.go:436`. The cache-hit clone is `:347`. The cache-write clone is `:414-421`.
* The namespaced path calls `Registry.CallProxy` at `internal/handler/list_tools_handler.go:238` and post-processes at `:247`.
* `cloneProxyResult` is `internal/handler/proxy_pipeline_helpers.go:55-68`.
* `internal/db/store_close_gate_test.go:137` calls `FlushProxyCall`. `:167` expects `proxy:call:srv:tool:1`. `internal/db/historical_extra_test.go:17-18` calls `FlushProxyCall`. `internal/db/store_close_recover_test.go:171` names it in the comment.
* `.github/workflows/ci.yml:83-84` is `CGO_ENABLED=0 go test ./...`. `release.needs` at `:265` is `[go, go-native, smoke-native]`. The workflow has no race step and no `-race` flag.
* `Makefile:59-60` is the `test` target. The `.PHONY` list at `:34` has no `race` target, and no `race` target exists.

#### Goroutine capture search

`go/parser` walked every non-test `.go` file under `cmd/` and `internal/` (274 files) and listed every `go` statement and every `submitBackground` / `goBackground` call (69 sites). A site is a capture when its closure or its call arguments take a `*mcp.CallToolResult` or the arguments map of a proxied call. The sites whose enclosing function mentions `CallToolResult` or an arguments map, and the handler-pipeline goroutines named in the grounding text, are:

* `internal/client/manager.go:312-325`. The goroutine is called with `res`, `err`, and `arguments`, and `res` is `*mcp.CallToolResult`. The body passes both the result and the arguments map to `db.FlushProxyCall`. Verdict: this is the one capture.
* `internal/db/cache.go:235`. `ResponseCache.Set` holds a `*mcp.CallToolResult`. `goBackground` receives the bytes already marshaled on the caller, plus the cache key and TTL. Verdict: the pointer is not captured.
* `internal/handler/proxy_handlers.go:241`. `submitBackground` in `CallProxy` runs `UpdateToolUsage(urn)` before dispatch. Verdict: no result exists yet, and the arguments map is not captured.
* `internal/handler/proxy_handlers.go:412`. `submitBackground` in `executeProxyPipeline` runs `IncrementToolCalls`. `res` and `arguments` are in scope and are not used by the closure. Verdict: not a capture.
* `internal/handler/proxy_handlers.go:76`. `triggerAutoHeal` reindexes tools. Verdict: not a capture.
* `internal/handler/proxy_pipeline_helpers.go:152`. `proxyHandleMutationMandate` has `res` in scope. The goroutine receives a session id and a DAG snapshot, and builds a new map inside the goroutine for `ExecuteProxy`. Verdict: it does not capture `res` or the caller's arguments map.
* `internal/handler/proxy_pipeline_helpers.go:188`. `proxyRecordDispatchFailure` records the urn and the error string. `req.Params.Arguments` is read for its length on the caller goroutine only. Verdict: not a capture.
* `internal/handler/proxy_postprocess_helpers.go:48`. `stripOrchestratorSignals` passes the urn and a bool into the goroutine. Verdict: the content value and the result are not captured.
* `internal/handler/proxy_service.go:571`. `cacheRawResponse` passes `rawBytes` to `submitBackground`. Verdict: not the result pointer.
* `internal/handler/execute_pipeline_run_helpers.go:178`. The goroutine receives context, strings, and the previous output text. Verdict: not a `*mcp.CallToolResult` and not a proxied arguments map.
* `internal/handler/execute_pipeline_run_helpers.go:288`. The goroutine receives an intent string and a `[]stepResult`. Verdict: not a capture.
* `internal/util/hfsc/dispatch.go:91`. `StreamHeavyPayload` builds a `*mcp.CallToolResult` and returns it on the caller goroutine. `executeContinuousStream` receives the session, the session id, and the reader. Verdict: the result is not captured.
* `internal/handler/generate_audit_report.go:75`. The goroutine receives the report string and the session id. The `*mcp.CallToolResult` is built on the caller after that start. Verdict: not a capture.
* `cmd/mcp-server-magictools/main.go:1587`. The goroutine waits for boot tasks. The only `CallToolResult` in the function is the type of an `AddTool` callback that returns nil. Verdict: not a capture.
* `internal/handler/sync_handlers.go:112`, `:190`, and `:278`. Sync, wake, and reload goroutines receive a server name or a server config. Each handler returns a `*mcp.CallToolResult` built on the caller. Verdict: not a capture.
* `internal/client/connector.go:117`. The goroutine receives a `*mcp.ClientSession`, not a `*mcp.CallToolResult`. Verdict: not a capture.

The other sites in the 69 do not take a `*mcp.CallToolResult` or a proxied arguments map. No capture besides `internal/client/manager.go:312-325` exists, so the single-cause finding stands.

#### Red baseline

Command, on a linux/amd64 host: `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/handler`.

Exit status 1. The package `./internal/handler` failed. Seven tests failed: `TestCallProxyBypassReachesPostProcess`, `TestAlignInlineBypassReachesPostProcess`, `TestInnerArgumentDoesNotBypass`, `TestNamespacedPathSameRules`, `TestAcceptanceDuckDuckGoShapedPayload`, `TestRawCacheReappliesPolicy`, `TestPresentationWinsRingBuffer`. The log holds 15 `WARNING: DATA RACE` reports. Each of the 15 has `db.FlushProxyCall` (`internal/db/historical.go:117`), called from `WarmRegistry.CallProxy.func1` (`internal/client/manager.go:317`), on one side. The grounding text expected 16 reports. The measured count is 15.

### Phase 1, pass 1 (2026-12-10)

Stopped on row O2. The product edits stayed uncommitted for pass 2. No commit.

Red, on a scratch clone of `5206012`, tests only. `go test -count=1 -run TestProxyCallHistoryWriterRetired ./internal/db` exited 1, naming `internal/db/historical.go` and `internal/client/manager.go`. `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -run TestCallProxyResultIsCallerOwned ./internal/client` exited 1 on linux/amd64, with `testing.go:1867: race detected during execution of test` and reports naming `db.FlushProxyCall`.

Plants. W1a exited 1 (`manager.go:319` names `FlushProxyCall` and `ProxyCallRecord`; `historical.go:102`, `:112`, and `:116` are named). W1b exited 1 (`historical.go:151`, string literal contains `proxy:call:`). O1 exited 1 under `-race`, with reports naming `db.FlushProxyCall`. Restoring the goroutine required restoring `FlushProxyCall` and `ProxyCallRecord`. O2, dropping the clone at `internal/handler/proxy_handlers.go:347` and running `TestRawCacheReappliesPolicy`, exited 0. That is the deviation recorded above. These runs were logged locally. The logs are not committed.

### Phase 1, pass 2 (2026-12-10)

HEAD `f734e51`. Pass 1's uncommitted diff was reviewed against product steps 1-6 and the Phase 9 record edit. It matches. No pass 1 edit was redone.

`TestCacheHitDoesNotMutateCachedEntry` is in `internal/handler/cache_hit_ownership_test.go`. It reuses `newPhase2Fixture`, `phase2Schema(false)`, `phase2ResultFactory`, `phase2Call`, `phase2RawResult`, and `phase2AssertRaw`. `internal/handler/phase2_contract_test.go` has no build tag, and neither does the new file. The test was green on the working tree before the plant: `go test -count=1 -run TestCacheHitDoesNotMutateCachedEntry ./internal/handler` exited 0.

O2 plant, on a fresh scratch clone of this working tree, outside the repository. The clone of the cached result at `internal/handler/proxy_handlers.go:347` was removed, so post-processing received the cached pointer. `go test -count=1 -run TestCacheHitDoesNotMutateCachedEntry ./internal/handler` exited 1. Failure line: `cache_hit_ownership_test.go:24: structured content changed: <nil>`. The working tree was not changed. The scratch clone was deleted. The log is local and is not committed.

H1, on a linux/amd64 host, from this working tree. `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race ./internal/config ./cmd/mcp-server-magictools ./internal/handler` exited 0. Packages: `./internal/config` ok, `./cmd/mcp-server-magictools` ok, `./internal/handler` ok. The same command with `-tags magictoolstestseam` exited 0, and the same three packages were ok.

H1 plant, on a fresh scratch clone with product step 1 reverted: the goroutine in `WarmRegistry.CallProxy`, `FlushProxyCall`, and `ProxyCallRecord` restored. The WP10 command, without the seam tag, exited 1. `./internal/config` and `./cmd/mcp-server-magictools` passed. `./internal/handler` failed. The log holds 19 `WARNING: DATA RACE` reports, and each names `db.FlushProxyCall`. Failing tests, each with `testing.go:1867: race detected during execution of test`: `TestCacheHitDoesNotMutateCachedEntry`, `TestCallProxyBypassReachesPostProcess`, `TestAlignInlineBypassReachesPostProcess`, `TestInnerArgumentDoesNotBypass`, `TestNamespacedPathSameRules`, `TestAcceptanceDuckDuckGoShapedPayload`, `TestRawCacheReappliesPolicy`, `TestPresentationWinsRingBuffer`. The scratch clone was deleted. The log is local and is not committed.

Phase race check, on a linux/amd64 host: `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/client ./internal/db ./internal/handler` exited 0. Packages: `./internal/client` ok, `./internal/db` ok, `./internal/handler` ok.

Session host, no `-race`: `go test -count=1 -tags magictoolstestseam ./internal/client ./internal/db ./internal/handler` exited 0. The same three packages were ok.

`gofmt -l` on the phase's Go files printed nothing. `golangci-lint run -c .golangci.yml` over `./internal/client/...`, `./internal/db/...`, and `./internal/handler/...` exited 0, and the same command with `--build-tags magictoolstestseam` exited 0.

K1: no purge of existing `proxy:call:*` keys was written. They expire by their existing TTL.

0009: the `FlushProxyCall` site was removed from the store-close gate list and its comment because the site no longer exists. No other write site in that list changed. See [0009-MADR-stop-store-close-racing-background-writes.md](0009-MADR-stop-store-close-racing-background-writes.md).

`make check-records` exited 0. `make markdownlint` exited 0. Logs of these runs stay outside the repository and are not committed.

### Phase 2, pass 1 (2026-12-10)

Started from HEAD `b38e39b`. Files: `Makefile`, `.github/workflows/ci.yml`, `cmd/mcp-server-magictools/ci_release_gate_test.go`, `README.md`, `docs/guides/testing-and-process-safety.md`, and this plan.

`cmd/mcp-server-magictools` is package `main`. Its tests are untagged except the OS-specific files and the `magictoolstestseam` files. `TestCIReleaseNeedsRace` is neither, so it has no build tag and both plain `go test` and the seam-tagged race job compile it. `gopkg.in/yaml.v3` was already a direct requirement. No dependency was added.

Red, on a scratch clone of `b38e39b` outside this working tree, with only `cmd/mcp-server-magictools/ci_release_gate_test.go` added. `go test -count=1 -run TestCIReleaseNeedsRace ./cmd/mcp-server-magictools` exited 1. Failure lines: `ci_release_gate_test.go:32: jobs.release.needs: [go go-native smoke-native] does not contain race` and `ci_release_gate_test.go:37: jobs.race: absent`. The scratch clone was deleted.

The same test on this working tree, after product steps 1-5, exited 0.

Plants, each on a fresh scratch clone of the green tree, outside this working tree, one at a time, discarded after the run. Each `go test -count=1 -run TestCIReleaseNeedsRace ./cmd/mcp-server-magictools` exited 1.

* Drop `race` from `release.needs`: `ci_release_gate_test.go:32: jobs.release.needs: [go go-native smoke-native] does not contain race`.
* Set the race job's `CGO_ENABLED` to `0`: `ci_release_gate_test.go:47: jobs.race.env.CGO_ENABLED: got 0, want 1`.
* Add `if: github.ref_type == 'tag'` to the race job: `ci_release_gate_test.go:43: jobs.race.if: got "github.ref_type == 'tag'", want the key absent`.
* Replace `make race` with `go test ./...`: `ci_release_gate_test.go:50: jobs.race.steps: none runs "make race"`.

G1, on a linux/amd64 host, from this working tree. `run-on-host --need linux --race --max-wait 1800 -- make race` exited 0. Packages, all ok: `./cmd/mcp-server-magictools`, `./internal/backplane`, `./internal/client`, `./internal/config`, `./internal/dag`, `./internal/db`, `./internal/handler`, `./internal/hfsc`, `./internal/intelligence`, `./internal/ipc`, `./internal/llm`, `./internal/logging`, `./internal/proctable`, `./internal/provider`, `./internal/redact`, `./internal/telemetry`, `./internal/testsafety`, `./internal/ui`, `./internal/util`, `./internal/util/hfsc`, `./internal/util/logutil`, `./internal/vector`. No test files: `./internal/prompt_registry`, `./internal/serviceidentity`.

G1 plant, on a fresh scratch clone of the green tree with Phase 1 product step 1 reverted: `internal/client/manager.go` and `internal/db/historical.go` restored whole from `5206012`. The same `make race` command exited 2. `make` reported `Makefile:63: race` Error 1. The log holds 40 `WARNING: DATA RACE` reports, and each names `db.FlushProxyCall`. Failing packages: `./internal/client`, `./internal/db`, `./internal/handler`. `./internal/db` also failed `TestProxyCallHistoryWriterRetired`, which follows from restoring the writer whole. The scratch clone was deleted. The log is local and is not committed.

`actionlint .github/workflows/ci.yml` exited 0 with no findings.

`gofmt -l` on `cmd/mcp-server-magictools/ci_release_gate_test.go` printed nothing. `golangci-lint run -c .golangci.yml ./cmd/mcp-server-magictools/...` exited 0, and the same command with `--build-tags magictoolstestseam` exited 0. `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` on the session host, without `-race`, exited 0. `make check-records` exited 0. `make markdownlint` exited 0.

G2: pending the coordinator's push.

### Phase 2, G2 (2026-12-10)

The result Phase 2 pass 1 left pending. The first push with the race job is `0e80014`. CI run: <https://github.com/maccavelli/mcp-server-magictools/actions/runs/48645614356>. Job "Go race detector (linux/amd64)" succeeded, from 20:56:17Z to 20:58:22Z (about 2 minutes). Row G2 holds: that job on the first push is green.

The run's overall conclusion was failure. Both causes predate this plan and stay outside its scope. They are follow-ups, owned by the records named below. This pass does not fix either.

* The Linux `go` job's go.mod tidiness step. `go mod tidy` moves `github.com/go-viper/mapstructure/v2 v2.4.0` from the indirect block to the direct block, because `internal/config/unknown_keys.go` imports it directly since `1bbd2bf` (0032 work). CI on `main` has been red since that commit. The last green run is `ce12823`. Owned by Phase 4 of [0032-PLAN-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md](0032-PLAN-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md), added 2026-12-10.
* The Windows job failed `TestConfigureEACCESWritesNothing` (`cmd/mcp-server-magictools/init_test.go:333`). `chmod 0` does not deny reads on Windows, so the test does not get a permission error. The failure comes from 0001 WP1 (`e51e092`, row A3). Owned by WP1a of [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md), added 2026-12-10.

### Phase 3, pass 1 (2026-12-10)

Stopped on the finished status word, before any edit. Step 2 named this plan's status `complete`. `scripts/check_records.py` does not accept that word. Its PLAN statuses are `proposed`, `accepted`, `in-progress`, `deferred`, `implemented`, `rejected`, `withdrawn`, and `superseded by …`, so `make check-records` would have failed. The deviation "the finished status word" records the resolution: the finished status is `implemented`. No file was written and no commit was made.

### Phase 3, pass 2 (2026-12-10)

Docs and records only. Started from HEAD `791acff`. No production code and no test. No built binary of this module was run.

This plan's front matter is `implemented`. The MADR front matter stays `accepted`. The `docs/README.md` index cell for this PLAN changed from `in-progress` to `implemented`. The MADR index cell was already `accepted` and was left as it stood. The staged blob is the committed `docs/README.md` with that one cell changed, so the owner's uncommitted index rows stay out of the commit. The working tree has the same one-cell edit.

WP10 of [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md) now carries the dated entry that its race command passed in Phase 1 pass 2 of this plan.

Follow-up, row X2. CI's plain test steps run without `-tags magictoolstestseam`. The race job runs those tagged tests on Linux. Running them on the native macOS and Windows CI jobs needs its own record.

The two pre-existing CI failures on the first race-job push, and the records that own them, are the Phase 2, G2 entry above.

Gates for this pass:

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### Phase 4, pass 1 (2026-12-13): the flaky walk

Executes the 2026-12-13 deviation, rows W2 and W3. Test files only; no production code. No built binary of this module was run.

Red-first and plants, on a scratch copy of the tree outside this working tree (`internal`, `cmd`, `go.mod`, `go.sum`), discarded after. The old behaviour is the plant: the old walk returned every error, and the old store test used a relative path.

* `walk_fails_on_vanished`: the not-exist branch disabled so `return err` runs. `go test -count=1 -run 'TestWalk|TestNoTest' ./internal/db` exit 1: `TestWalkSkipsEntryThatVanishesMidWalk`, `walk failed on a vanished directory: open .../internal/b: no such file or directory`. CAUGHT.
* `badger_prune_in_tree`: `dbPath := "test_badger_prune"` restored with its `RemoveAll`. The same command over `./internal/intelligence` exit 1: `TestNoTestOpensStoreInSourceTree`, `self_correct_test.go:148: NewStore with dbPath, assigned from a string literal`. CAUGHT.

Green on this tree: `go test -count=1 ./internal/db ./internal/intelligence` exit 0. `go vet` on both packages exit 0. `gofmt -l` prints nothing after one `gofmt -w` of `proxy_call_retired_test.go` (an import order the first lint run flagged). `golangci-lint run -c .golangci.yml` over both packages exit 0. The Makefile has no `pre-add-check` target.

Other tests that write relative paths into the source tree (not fixed, not walk flakes):

* `internal/db`: `search_test.go` (`test_search_index`), `historical_test.go` (`test_badger_historical`), `index_synthetic_test.go` (`test_index_synthetic`). They share the walk's package and the walk test is not parallel, so they cannot race it. A follow-up can move them to `t.TempDir()`.
* `internal/handler/minify_golden_test.go:89` creates `testdata` only when updating goldens.

Rerun of CI on main after the push is the owner's.
