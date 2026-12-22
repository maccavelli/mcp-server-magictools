---
status: in-progress
date: 2026-12-21
associated-madr: "0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md"
---

# Implement bounded, observable ping-failure restarts

Associated MADR: [0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md](0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md)

## Goal

The health monitor's ping path logs every failure and every restart decision
with its reason; ~~a successful (re)connect or operator reload clears the ping
failure bookkeeping~~ **amended 2026-12-10/11: a successful (re)connect clears
only `ConsecutivePingFailures`; a successful ping clears the counter and the
backoff; an operator's selective reload clears both through
`ResetPingBackoff`**; persistent ping failure backs off exponentially (30 s
start, 5 min cap) instead of restarting every 10 s tick; ~~a disconnect whose
child already exited does not stall 5 s~~ **amended 2026-12-11: the timeout
selector returns 500 ms for a registered, closed exit channel, but the
end-to-end teardown path is open as MADR row S10 and still stalled 5 s on the
live pass-1 deploy**. The deployed service showed, from its own logs, why a
reachable sub-server fails pings (MADR state row S6, decided 2026-12-10).

## Scope

In: `internal/client/health_monitor.go` (`executePingWithSession`, S1/S4/S5
logging and guards), `internal/client/lifecycle.go` (failure-counter reset on
connect, `ResetPingBackoff` on reload, `orchestrateRestart` reason logging),
`internal/client/server_entity.go` (new `SubServer` backoff fields),
`internal/client/connector.go` (`sessionCloseTimeoutFor` selector and S7/S10
teardown), tests in `internal/client/`, `docs/README.md` index rows, this
record pair.

Out: the root-cause fix for the ping failure itself (~~unknown until S1 logging
ships~~ **decided by Phase 5 as go-mcp-lib's missing optional `ping` params; its
fix belongs to the go-mcp-lib repository and its record 0019**). Sub-server
changes (`mcp-server-duckduckgo`) belong to that repository. No config-file or
`servers.yaml` schema changes.

Amendment 2026-12-11: this pass changes only the MADR/PLAN pair and the
`docs/README.md` index/discovery rows. It does not change product code, guides
or `CLAUDE.md`, and it does not run a built binary beside the live service.
Phase 6 below is drafted for those remaining items and is not executed.

Amendment 2026-12-18 (record pass 4): Phase 7 is added for MADR row S11
(owner ruling "Amend 0040 (Recommended)"). Its scope is the gateway's log
call sites that write a sub-server's rejected-request error, in
`internal/client` and `internal/handler`, and their tests. It is drafted,
not executed, and needs the owner's `do phase 7`.

Amendment 2026-12-21 (record pass 5): Phase 8 is added for MADR rows S10,
S12, S13 and S14 and amended S3, from the owner's rulings "Amend 0040 and
build the fix (Recommended)" and "Park after K capped restarts
(Recommended)" (K = 3). Both rulings say to build, so they are the approval
for Phase 8. Its scope is `internal/client/**` and this record pair. The
`docs/README.md` rows for 0040 change through a patch the coordinator
applies; this pass does not edit that file, which holds other uncommitted
work.

## Grounding Reference

Re-verify at HEAD before each phase (these line numbers were pinned at
drafting time). **Re-grounded 2026-12-11 (docs-only pass):** at HEAD
`executePingWithSession` is `internal/client/health_monitor.go:129-174`,
`maybePingRestart` is `:207-248`, `StartHealthMonitor` still starts at
`cmd/mcp-server-magictools/main.go:1131` with a 10 s tick
(`health_monitor.go:39-88`), `orchestrateRestart` is
`internal/client/lifecycle.go:632-689`, `updateSubServerFields` is `:474-499`,
`closeSubServerSnapshot` is `internal/client/connector.go:128-172`,
`sessionCloseTimeoutFor` is `:59-72`, a successful `CallTool` still resets
`ConsecutiveErrors` at `internal/client/manager.go:317-326`, the clock seam is
`internal/client/process_table.go:128-133` (not `process_reaper.go`), and the
selective reload calls `ResetPingBackoff` at
`internal/handler/sync_handlers.go:280-283`. `internal/client/server_entity.go:52-54`
still has a stale source comment saying the backoff is cleared on reconnect.
Drafting-time references follow, kept as history:

* `internal/client/health_monitor.go:129-160` — `executePingWithSession`
  (silent increment; restart at >= 3; reset on success at :151).
* `internal/client/health_monitor.go:39-88` — tick, 10 s at
  `cmd/mcp-server-magictools/main.go:1131`.
* `internal/client/lifecycle.go:625-678` — `orchestrateRestart`
  (`deleteFromMap=false`; 3 s delayed reconnect; logs only when suppressed).
* `internal/client/lifecycle.go:474+` — `updateSubServerFields` (connect-time
  reset point).
* `internal/client/connector.go:113-153` — `closeSubServerSnapshot`
  (5 s session-close wait; `session close timed out` at :136).
* `internal/client/manager.go:313-323` — successful `CallProxy` resets
  `ConsecutiveErrors`, not `ConsecutivePingFailures`.
* `internal/client/process_reaper.go` — `m.clk()` clock seam; reuse for
  backoff timestamps so tests use the fake clock.
* `internal/handler/sync_handlers.go:276-285` — reload path
  (`DisconnectServer(name, false)` + `SyncServer`), S8.

## Prerequisites

* The owner approved this PLAN on 2026-12-10 (`proceed`). ~~The MADR stays
  `proposed` while state row S6 is `open` (the repository rule: a record with
  an open row is proposed); it moves to `accepted` when Phase 5 closes S6.~~
  **Amended 2026-12-11:** Phase 5 decided S6 on 2026-12-10, but the status was
  never flipped. The 2026-12-11 grounding opened S10 for the live 5 s teardown
  behaviour, so the MADR remains `proposed` and this PLAN remains
  `in-progress`. Phase 6 changes code and guides; it is drafted here but needs
  a separate explicit owner approval before execution.
* Module tests may run beside the live service (record
  [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md));
  every new test uses in-memory transports or the fake clock, and no test
  signals a process it did not start.
* The built binary is never run on the live-service machine; deployment is the
  owner's act.

## Phase 1 — make the ping path observable (rows S1, S4)

1. Re-ground the cited lines at HEAD; record drift, if any, as a deviation.
2. Red first: `TestPingFailureLogsAndCounts` — a client session over an
   in-memory transport whose peer never answers (black hole), a captured
   `slog` handler, and a registry whose ping timeout is injectable (add
   `pingTimeout time.Duration` to `WarmRegistry`, default 5 s, tests set
   50 ms). Assert the failure log carries the error text, the server name,
   and the failure count; assert a restart decision at count 3 logs
   `ping-restart` with `reason=ping_failures`. `TestPingRestartDefersToActiveCalls`:
   `ActiveCalls > 0` defers the restart and logs the deferral.
3. Implement: log in `executePingWithSession`; pass a reason string into
   `orchestrateRestart` (callers: ping, memory watchdog, config change) and
   log it at Info when proceeding; honour `ActiveCalls` in the ping-restart
   decision (count the failure, skip the restart).
4. Exit criterion: both tests green; no blocker; plants (increment without
   logging; kill mid-call) caught on a scratch copy.

## Phase 2 — reset the bookkeeping on (re)connect and reload (rows S2, S8)

1. ~~Red first: `TestConnectResetsPingFailureState` — seed a `SubServer` with
   `ConsecutivePingFailures >= 3` and backoff state set, run a successful
   connect over an in-memory sub-server, assert both are cleared.
   `TestReloadClearsPingBackoff` exercises the same reset through the reload
   path's reconnect.~~
2. ~~Implement: clear `ConsecutivePingFailures` and the backoff fields in
   `updateSubServerFields` (the single point every successful connect passes
   through).~~
3. Exit criterion: rows green; plant (leave the counter) caught.

   **Amended 2026-12-10 (pass 2, deviation 3):** clearing the backoff on
   reconnect kept the live loop at `ping_restart_count: 1` and 30 s intervals.
   `updateSubServerFields` now clears only `ConsecutivePingFailures`;
   `PingRestartCount` and `LastPingRestartAt` survive reconnects. A successful
   ping (S5) clears both, and `ResetPingBackoff`, called by the selective
   reload, clears both for the named server (S8). Red-first tests:
   `TestPingBackoffSurvivesReconnect`, `TestResetPingBackoff` and
   `TestReloadClearsPingBackoff`; `TestConnectResetsPingFailureState` pins the
   amended S2. The struck steps describe the original pass-1 scope.

## Phase 3 — exponential backoff on ping-triggered restarts (rows S3, S5, S9)

1. Red first: `TestPingRestartBackoffSuppresses` — fake clock (`m.clk()`),
   repeated ping failures: first restart immediate, subsequent restarts
   suppressed until 30 s, then 60 s, doubling to a 5 min cap; while
   suppressed, the tick logs `ping-restart suppressed` at Debug with the
   remaining window. `TestPingSuccessResetsBackoff`: one successful ping after
   failures clears counter and backoff (S5). S9 is the S3 fixture with the
   server in `pinnedServers`, proving pinning does not exempt health recovery.
   **Amendment 2026-12-11:** the S9 plant was not named in pass 1's plant list;
   Phase 6 step 3 adds it. [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
   D5 made `TestPingSuccessResetsBackoff` assert a sentinel is overwritten and
   the latency is non-negative, because a coarse Windows clock can measure 0.
2. Implement: `PingRestartCount int` and `LastPingRestartAt time.Time` on
   `SubServer`; in `executePingWithSession`, before `orchestrateRestart`,
   suppress when `now - LastPingRestartAt < min(30s << PingRestartCount, 5m)`,
   logging the suppression; stamp on restart. Timestamps via `m.clk()`.
3. Exit criterion: rows green under `-race`; plants (restart every tick;
   counter-only reset) caught.

## Phase 4 — no 5 s stall when the child is already gone (row S7)

1. ~~Red first: `TestCloseSkipsLongWaitWhenChildExited` — session over a pipe
   whose writer never completes `Close`, child marked exited through the
   `childExits` channel; assert the close path returns within ~1 s, not 5 s.~~
2. Implement: in `closeSubServerSnapshot`, when the snapshotted process's
   `childExits` channel is already closed, use a 500 ms session-close timeout
   instead of 5 s. Log the shortened wait at Debug.
3. Exit criterion: row green; the normal (child alive) path still waits up to
   5 s, pinned by the existing teardown tests.

   **Amended 2026-12-11:** step 2 was executed as `sessionCloseTimeoutFor`
   (`internal/client/connector.go:59-72`) with the 500 ms branch and a Debug
   log in `closeSubServerSnapshot:132-135`; step 1 was executed as the
   deterministic unit pin `TestSessionCloseTimeoutFor`, not an end-to-end
   timing test (deviation 2). The live ring buffer on 2026-12-11 still has
   5.00 s stalls: `closeTimeout` is selected at `connector.go:132` before the
   child exits; `spawnProcess`'s Wait goroutine closes *and deletes* the
   `childExits` entry at `lifecycle.go:577-580`, and sets `s.Process = nil` at
   `:601-602`. That end-to-end behaviour is now MADR row S10 (`open`) and is
   the subject of Phase 6 step 1. `connector_test.go:173-178` only checks that
   `closeSubServerSnapshot` returns with nil fields; it is not the planned
   end-to-end pin.

## Phase 5 — diagnose the ping failure from the live service (row S6, owner-deployed)

1. Owner deploys the build (restart of the live service is the owner's act,
   per the repository's process-safety rules).
2. Inspect the ring buffer after one backoff window: the S1 log lines carry
   the actual ping error for `ddg-search`.
3. Record the root cause: amend this MADR if it contradicts an assertion here,
   or open the next record if the fix is architectural. Row S6 flips from
   `open` to `decided` in that act.

**Executed 2026-12-10, pass 2:** S6 is `decided`; the "consistent with a ping
timeout" context claim was wrong and carries a dated amendment. The error came
from go-mcp-lib v0.1.0's `checkIngress` path, 2-6 ms after each ping. The
external fix is recorded in the go-mcp-lib repository's
`docs/decisions/0019-MADR-accept-a-legacy-ping-that-carries-no-params.md`
and its PLAN; its commit `53010eb` adds a `ping` case at
`mcp/middleware_bridge.go:110-113`. No post-fix live redeploy of that library
into the running `ddg-search` binary, or of commit `5280404` into the live
magictools service, is recorded.

## Phase 6 — close S10, prove the post-fix cadence, plant S9 and document the operator view (proposed, not executed)

**Status 2026-12-11: drafted by the docs-only pass, not approved for execution.**
This phase changes product code, tests and guides; it is not covered by the
owner's approval to update the records. Stop before step 1 until the owner
approves this phase by name.

*Record pass 5, 2026-12-21:* steps 1 and 2 are superseded by Phase 8. S10's
cause is the transport read-loop race (MADR S10, S12), not the timeout
selector, so no child-exit seam is built. Phase 8 also takes step 2's
correction of the stale `internal/client/server_entity.go:52-54` comment,
because it adds fields beside it. Steps 3 to 6 stand.

1. Red first for S10: add a deterministic integration seam around
   `closeSubServerSnapshot` that lets a test hold a hanging `sess.Close()`
   while a child the test started itself exits through `cmd.Wait`. Assert the
   teardown returns in at most ~1 s instead of 5 s. Use only in-memory or
   injected transports; no test may signal a process it did not start
   ([0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md)).
2. Implement the S10 fix: react to the child's exit while the close is in
   flight (or keep an exited marker available to teardown), rather than only
   sampling `childExits` before the close begins. Update the stale comment at
   `internal/client/server_entity.go:52-54`. Files in scope:
   `internal/client/connector.go`, `internal/client/lifecycle.go`,
   `internal/client/server_entity.go`, focused tests in `internal/client`.
   Plant: hold the original 5 s deadline with no reaction to child exit; the
   new integration test must fail. Exit criterion: new test green under `-race`,
   normal-child teardown unchanged, plant caught and restored.
3. Plant S9 explicitly: on a scratch copy, make `maybePingRestart` exempt a
   pinned server; `TestPingRestartBackoffSuppresses` must fail. If it does not,
   strengthen the fixture. Restore and diff-verify the scratch copy. Record
   the output in the execution record.
4. Live confirmation after the owner redeploys a build containing commit
   `5280404` (and, separately, a `ddg-search` binary with the go-mcp-lib fix
   if the owner wants the ping error to disappear): read the ring buffer via
   `get_internal_logs` after one backoff window. Acceptance: `ping_restart_count`
   exceeds 1 across successive restarts or `ping-restart suppressed` appears
   at Debug, restarts are no more than one per 5 min cap, and
   `mcp_ddg-search_stderr.log` spawn cadence has dropped from ~6/minute. If
   the 5 s stall persists after the S10 fix, that failure belongs in the same
   live evidence. The redeploy and any binary install are the owner's acts.
5. Operator documentation, once accepted: add a short subsection to
   `docs/guides/dashboard-and-observability.md` naming `ping failed`,
   `ping-restart`, `ping-restart deferred`, `ping-restart suppressed` (Debug
   level), the 30 s → 5 min backoff, and the fact that a selective
   `reload_servers` resets it. Name `docs/architecture.md`'s health-monitor
   section as the place for the mechanism if the guide needs one. This step is
   not a new decision; if a different policy is chosen, amend the MADR first.
6. Exit criterion: S10 is `decided` and pinned by a green integration test,
   the S9 plant has failed its target test, the live cadence evidence is in the
   execution record, the guide subsection is present, and the MADR can move to
   `accepted` under the repository's open-row rule. Do not claim `accepted` or
   PLAN `implemented` until all of those are recorded.

*Record pass 4, 2026-12-18:* the owner disabled `ddg-search` in the
gateway's configuration on 2026-12-18 until mcp-server-duckduckgo is rebuilt
on go-mcp-lib `v0.2.0` (MADR More Information, record pass 4). Step 4's
live check against `ddg-search` cannot run while it is disabled. Whether
step 4 waits for the re-enable or is redefined is the owner's question;
this pass does not change it.

## Phase 7 — name the server on every rejected-request log line (row S11; proposed, not executed)

**Status 2026-12-18: drafted by record pass 4 from the owner's ruling
"Amend 0040 (Recommended)"; not approved for execution.** It changes product
code and tests. Stop before step 1 until the owner says `do phase 7`. It
does not depend on Phase 6.

1. Re-ground at the HEAD the phase starts from: list every gateway log call
   that can write an error returned by a sub-server session (`Ping`,
   `CallTool`, the tool-list refresh, `Connect` and the handshake, and any
   logger the gateway hands to a client library), with file:line and
   whether it carries `server`. `internal/client/health_monitor.go:153-159`
   (`ping failed`) already does at `753abd4`. The live log may be sampled
   only through the read-only MCP `get_internal_logs` tool, after
   `align_tools(full_schema=true)`, as pass 3 did. A source that cannot
   carry the name (a library logger the gateway cannot wrap) stops the
   phase for the owner.
2. Red first: write `TestRejectedRequestLogNamesServer` in the package of
   each call site, one case per site, each driving an in-memory or injected
   session whose call fails with an error carrying `canonical request
   rejected`, and asserting through a captured slog handler that every
   record holding that text has `server` equal to the sub-server's name. See
   each case fail where step 1 found the name missing.
3. Add the `server` attribute at each site, or log through a logger with
   `server` bound once per sub-server. The level and message do not change.
4. Plant, in a scratch copy: the `server` attribute removed from one site;
   that site's case fails, naming it. Restore and diff-verify the copy.
5. `go test ./internal/client/ ./internal/handler/ -count=1` and the same
   with `-race` (single packages; the race run on the Linux machine through
   `run-on-host --need linux --no-wsl --race`), each exit 0. No test signals
   a process it did not start (0010).
6. Live outcome, the owner's act: after the owner installs a build with
   Phase 7 and re-enables `ddg-search`, a sample of the debug log shows no
   `canonical request rejected` line without `server`. mcp-server-duckduckgo's
   0019 Phase 2 check relies on this.

Files: the `internal/client` and `internal/handler` files step 1 lists, and
their tests. Exit criterion: no blocker from review, S11's test green with
every case, the plant caught, and the runs in step 5 exit 0. The live
outcome in step 6 is recorded when the owner has deployed; it is not part
of the code exit.

## Phase 8 — close the transport leak and park a server that cannot answer pings (rows S10, S12, S13, S14, amended S3)

**Approved 2026-12-21** by the owner's rulings "Amend 0040 and build the fix
(Recommended)" and "Park after K capped restarts (Recommended)" (K = 3). It
does not depend on Phase 6 or Phase 7.

Files: `internal/client/transport.go`, `internal/client/health_monitor.go`,
`internal/client/server_entity.go`, `internal/client/lifecycle.go`, new
tests in `internal/client/`, and this record pair. Any other file is a stop.

1. Re-ground at HEAD (`3435ed2`): `transport.go:94-150` (`readLoop`; the
   select at `:115-118`; sends at `:116`, `:136`, `:141`), `:154-164`
   (`Read`; closed channel → `io.EOF` at `:158-160`),
   `internal_processor.go:100-104` (the send inside `readLoop`),
   `connector.go:128-172` (`closeSubServerSnapshot`; `sess.Close()` at
   `:147`; the timeout line at `:155`), `health_monitor.go:189-248`
   (`pingRestartBackoff`, `maybePingRestart`) and `:366-400`
   (`GetStatusReport`), `lifecycle.go:474-500` (`updateSubServerFields`) and
   `:632-689` (`orchestrateRestart`; HARDEN-3 at `:637-641`),
   `manager.go:411-423` (`GetFailedServers`). Record any drift as a
   deviation.
2. Red first for S12: `TestTeardownDoesNotLeakTransportGoroutines`, as the
   MADR row states it: 200 sessions over `io.Pipe` pairs through
   `newJsonFilterReader` → `newJsonRPCFirewall` → `DecoderTransport` →
   `mcp.Client`, an in-process go-sdk server on the other end, all torn down
   at once through `closeSubServerSnapshot` and then their server ends
   closed. It asserts no `session close timed out` record in a captured slog
   handler, no goroutine stack holding `readIncoming`, `readLoop` or
   `closeSubServerSnapshot`, and a goroutine count at or below its baseline
   after a wait bounded by the existing 5 s cap. Run it at HEAD and see it
   fail; quote the line.
3. Fix S12: `defer close(c.resChan)` as `readLoop`'s first statement, with a
   comment naming the race. The test goes green.
4. Add the park state with no behaviour (so the next tests fail on
   behaviour, not on compilation): on `SubServer`, `PingCappedRestarts int`,
   `Parked bool` and `ParkReason string`; on `ServerStatus`,
   `parked` and `park_reason` (both omitted when empty); the constants
   K = 3 and the reason `ping_failures`. Correct the stale comment at
   `server_entity.go:52-54` (Phase 6 step 2).
5. Red first for S13 and S14, on a fake clock with no real sleeps:
   `TestPingRestartParksAfterCappedRestarts` drives an unbroken failure run
   through restarts 1 to 8, checks that restarts 6 to 8 are counted as
   capped, that the decision after restart 8's window parks the server
   (`Parked`, `ParkReason`, desired state disconnected, session gone,
   `ping_restart_count` still 8, a `ping-restart parked` log line with
   `reason=ping_failures`), that `GetStatusReport` shows `parked: true` and
   `park_reason: "ping_failures"`, and that `GetFailedServers` lists it.
   `TestParkedServerWakes`: a successful connect clears the park but keeps
   the counts, so the next restart decision parks again; `ResetPingBackoff`
   clears the counts and the park; a successful ping clears the capped
   count. See each fail; quote the lines.
6. Implement S13 and S14 in `maybePingRestart`, `updateSubServerFields`,
   `ResetPingBackoff`, the ping success path and `GetStatusReport`.
7. Plants, each on a scratch copy of the module, never in the tree: S12
   remove the `defer`; S13 no park; S13 park after K = 2; S13 park after
   K = 4; S14 connect clears the capped count; S14 `ResetPingBackoff` keeps
   the park. Each must fail its target test; record the failure line.
8. Gates, once each: `gofmt -l` over the changed Go files (the repository
   defines no pre-add command, so the global rule applies), `go vet
   ./internal/client/...`, `golangci-lint run ./internal/client/...`, `go
   test ./internal/client/... -count=1`, and the race repeat `GOMAXPROCS=2
   go test -race -count=50` over the new tests on one host through
   `run-on-host --need linux --no-wsl --race`. Then `make check-records` and
   `make markdownlint`. No test signals a process it did not start (0010).

Exit criterion: no blocker; S12, S13 and S14 each pinned by a green test;
every plant caught; every gate exit 0, or a failure that is not this phase's
recorded with its evidence. The live outcome (the gateway's goroutine count
stays flat across restarts, and a server that cannot answer pings is parked)
waits for the owner's redeploy and is not part of the code exit.

## Verification

* `go test ./internal/client/... ./internal/handler/...` and the same under
   `-race` (suite-level runs go through the available-dev-hosts skill's host
   pick if a full `./...` is needed). Pass 1 and pass 2 recorded those package
   runs; the 2026-12-11 docs-only pass re-ran the nine named tests, not the
   whole package suite, because it changed no product code.
* `make check-records` and `make markdownlint` clean before any commit. The
  docs-only pass used the same versions without staging or committing:
  `python3 scripts/check_records.py --check-all` and `markdownlint-cli2
  v0.23.2` over the changed records and `docs/README.md`; exact output is in
  pass 3 below. The skill
  `available-dev-hosts` treats a single-package `go test` and a lint of a few
  files as non-heavy, so no host was picked.
* Identifier scan per the repository rules before staging.
* Live confirmation after the owner's deploy: spawn cadence in
  `mcp_ddg-search_stderr.log` drops to at most one per 5 min; `ping-restart`
  log lines appear with real error text. Amendment 2026-12-11: the logging
  clause is confirmed on the pass-1 deploy; the cadence clause is Phase 6
  acceptance for the still-unrecorded pass-2 redeploy.

## Rollback

Revert the commits; the pre-existing crash-loop risk returns with them, so
rollback should be paired with disabling the affected server in
`servers.yaml` rather than running the old binary against a known-unpinkable
server. No state migration is involved — the new `SubServer` fields are
in-memory only; `servers.yaml` and `config.yaml` are untouched.

## Completion Criteria

* ~~Every decided state-table row in the MADR is pinned by a green test, plants
   caught; row S6 stays `open` until Phase 5 records the root cause.~~
   **Amended 2026-12-11:** S6 is `decided`; S10 is `open`; the S9 plant is
   recorded in Phase 6 rather than in pass 1. All `decided` rows retain their
   named tests, but the S10 integration test and the S9 plant are not done.
* `go test ./internal/client/... ./internal/handler/...` green, including a
   `-race` pass; `make check-records` and `make markdownlint` clean. Pass 1 and
   pass 2 recorded the wider runs; pass 3 re-ran only the nine named tests and
   the two gates because it changed no product code.
* After the owner's deploy: the live ring buffer shows `ping failed` /
   `ping-restart` lines with real error text, and the
   `mcp_ddg-search_stderr.log` spawn cadence drops to at most one per backoff
   cap. Amendment 2026-12-11: the first half is evidenced on the pass-1 deploy;
   the cadence half remains unproven and is Phase 6 acceptance.
* Phase 6, when separately approved: S10 is `decided` with a green
   integration test and plant, S9's plant is recorded, a post-`5280404` live
   redeploy shows the bounded cadence, and the operator guide subsection exists.
   Only then can the MADR become `accepted` and this PLAN `implemented`.
* *Record pass 4, 2026-12-18:* Phase 7, when separately approved: S11's test
   green with every case and its plant caught; the live check of step 6
   recorded after the owner's deploy. This PLAN is `implemented` only when
   Phase 6 and Phase 7 both hold.
* *Record pass 5, 2026-12-21:* Phase 8: S12, S13 and S14 green, every plant
   caught, the race repeat green. The PLAN is `implemented` only when Phases
   6, 7 and 8 all hold.

## Execution Record

**2026-12-10, phases 1-4, pass 1** (agent: gobble; approved `proceed` this turn).

* Phase 1 (S1, S4): `executePingWithSession` logs every failure (Warn, with
  error, count, latency) via an injectable `WarmRegistry.pingTimeout` (zero =
  5 s); restart decisions go through `maybePingRestart`, which logs
  `ping-restart` with `reason=ping_failures` and defers while
  `ActiveCalls > 0`. `orchestrateRestart` takes a reason (`ping_failures`,
  `memory_limit`, `config_change`) and logs it when proceeding.
* Phase 2 (S2, S8): `updateSubServerFields` clears `ConsecutivePingFailures`,
  `PingRestartCount`, `LastPingRestartAt` on every successful connect; the
  reload path reconnects through it.
* Phase 3 (S3, S5, S9): `PingRestartCount`/`LastPingRestartAt` on `SubServer`,
  `pingRestartBackoff` (30 s doubling, 5 min cap, shift bounded), suppression
  logged at Debug; success clears both; S9 pinned by running the backoff test
  with the server in `pinnedServers`.
* Phase 4 (S7): `sessionCloseTimeoutFor` returns 500 ms when the child's
  `childExits` channel is closed, 5 s otherwise; shortened wait logged at
  Debug.
* Verification: `go test ./internal/client/ -count=1` ok 25.3 s;
  `-race` ok 26.5 s; `go test ./internal/handler/ -count=1` ok 13.6 s;
  targeted new tests ok; `go build ./...` clean.
* Plants (scratch-edited, restored, restore diff-verified): S1 mute the
  failure log, S3 disable the window check, S4 drop the ActiveCalls guard,
  S2 leave the counter, S7 always wait 5 s — each failed its target test
  (FAIL confirmed) and passed again after restore.

Deviations, 2026-12-10:

1. Phase 2 step 1 planned a full Connect over an in-memory sub-server and a
   separate `TestReloadClearsPingBackoff`. Executed as a direct pin of
   `updateSubServerFields` (`TestConnectResetsPingFailureState`): Connect
   requires a spawned process and handshake plumbing, the reset is the unit
   under test, and reload reconnects through the same function, so the S8 row
   is covered by the same pin. No production-scope change.
2. Phase 4 step 1 planned an end-to-end "close returns within ~1 s" timing
   test. Fabricating a hanging `sess.Close()` requires production-only pipe
   plumbing and was nondeterministic in a unit test; executed as a
   deterministic pin of the timeout selection (`TestSessionCloseTimeoutFor`,
   own trivial `true` child per 0010-MADR). The integration behaviour remains
   observable on the live service via the Debug log.

**2026-12-10, pass 2 (after the owner's deploy; agent: gobble; approved "both").**

Phase 5 ran. The deployed build (`1.6.0-54-ged4d34b-dirty`) logged, for
`ddg-search`, `ping failed ... error="calling \"ping\": mcp: protocol error:
canonical request rejected"`, latency 2-6 ms, then `ping-restart` with
`ping_restart_count: 1` on every cycle, restarts 30 s apart
(22:52:39, 22:53:09). Two findings:

1. **Deviation 3 (the backoff never grew).** `updateSubServerFields` cleared
   `PingRestartCount` and `LastPingRestartAt` on every reconnect, so the
   backoff reset each cycle and the loop ran at the 3-tick re-arm interval,
   unbounded. Pass 1's tests exercised S2 and S3 separately, so they missed
   the combination. MADR rows S2 and S8 were amended (original text struck
   through). Fix: connect clears only `ConsecutivePingFailures`; a successful
   ping (S5) or `ResetPingBackoff`, called by the selective reload (S8),
   clears the backoff. New tests: `TestPingBackoffSurvivesReconnect` (the
   live failure, red then green), `TestResetPingBackoff`,
   `TestReloadClearsPingBackoff` (handler). `TestConnectResetsPingFailureState`
   now pins the amended S2.
2. **S6 decided.** The ping error comes from `go-mcp-lib` v0.1.0
   (`mcp/dispatch.go`, `checkIngress`, via `middlewareRequest`'s default
   branch), inside the sub-server. The "consistent with a ping timeout" claim
   in the MADR context was wrong and carries a dated amendment. The library
   defect is outside this repository; its fix belongs to that repository's own
   record.

Verification, pass 2: red first (3 failures on behaviour, one more on the
missing method), then green; `go test ./internal/client/ ./internal/handler/
-count=1 -race` ok (26.7 s, 13.1 s); plants S2 (clear the backoff on connect)
and S8 (reload skips the reset) each caught and restored, restores
diff-verified.

Not done in pass 1: Phase 5 (done in pass 2 above).

**2026-12-11, pass 3 — grounding and documentation only** (agent: gobble; owner
approved "ground, prove assertions. be specific. be thorough. update the madr
and plan", then `proceed`).

Scope of this pass: the two 0040 records and the `docs/README.md` index rows.
No product code, guide prose or `CLAUDE.md` changed; no built binary of this
module was started; the live service was read only through its MCP tools.
`align_tools(full_schema=true)` was called before the `get_internal_logs`,
`get_health_report` and `self_check` calls. No `reload_servers`,
`wake_servers`, `sync_servers`, `update_config`, `execute_pipeline`,
process signal or service restart was used.

Records changed:

* The MADR's `date` moved to 2026-12-11; `status` stays `proposed`. The
  Decision Outcome now states that S6 was decided by pass 2 while state row S10
  is open. Confirmation separates the evidenced live log lines from the
  unproven post-fix cadence. S3 now names the suppression log level (Debug);
  S7's original test name is struck and replaced by the actual
  `TestSessionCloseTimeoutFor` pin; S9 names the missing plant; new S10 records
  the live 5 s teardown path as `open`. `Consequences` and `More Information`
  carry the same amendment, including line-number drift at HEAD, the external
  go-mcp-lib evidence, the adjacent service-fix docs and the operator-doc gap.
* This PLAN's `date` moved to 2026-12-11; `status` stays `in-progress`. Goal,
  Scope, Grounding Reference, Prerequisites, Verification and Completion
  Criteria were annotated rather than silently rewritten. Phase 2 carries the
  amended S2/S8 behaviour; Phase 3 records 0042 D5's clock-independent latency
  assertion and the missing S9 plant; Phase 4 records why the unit pin is not
  the planned end-to-end pin; Phase 5 records that S6 was decided. New Phase 6
  is drafted, explicitly **not approved for execution**, with acceptance for
  S10, the S9 plant, the post-fix live cadence and operator guide prose.
* `docs/README.md` now indexes the 0040 PLAN as `in-progress` (the file's
  frontmatter has said so since pass 2) and has one "I want to…" row pointing
  at the MADR. The MADR row stays `proposed`, matching its frontmatter.

Grounding performed (read-only):

* Code: `internal/client/health_monitor.go:129-174` and `:207-248`,
  `internal/client/lifecycle.go:474-499`, `:577-602` and `:632-689`,
  `internal/client/connector.go:59-72` and `:128-172`,
  `internal/client/manager.go:317-326`,
  `internal/client/server_entity.go:47-56`,
  `internal/handler/sync_handlers.go:280-283`,
  `internal/client/ping_restart_test.go`,
  `internal/handler/sync_handlers_test.go:114-145`,
  `internal/client/connector_test.go:173-178`, and
  `cmd/mcp-server-magictools/main.go:1131`. The stale
  `server_entity.go:52-54` comment says the backoff is cleared on reconnect,
  which amended S2 forbids.
* Live MCP `get_internal_logs(max_lines=120)` at about 2026-12-11 22:28 -0600:
  six `ping-restart` decisions at 22:25:29.380385, 22:25:59.380868,
  22:26:29.378078, 22:26:59.376238, 22:27:29.381787 and 22:27:57.247479;
  every one has `ping_restart_count: 1` and `reason=ping_failures`. The same
  sample has `ping failed` errors of `mcp: protocol error: canonical request
  rejected` with 2-8 ms latency, no `ping-restart suppressed` line, three
  `lifecycle: session close timed out` warnings at 22:26:04.384288,
  22:26:34.380711 and 22:27:04.378304, each about 5.00 s after its restart, and
  SPAWN milestones at 22:25:32.483511, 22:26:02.496014, 22:26:37.449554,
  22:27:07.487145 and 22:27:32.49712. The span from the first
  `ping-restart` to the last is 147.867094 s over five intervals, ~29.6 s
  each. This is a 120-line ring-buffer sample, not the whole log.
* Live MCP `self_check` at 2026-12-11 22:28 -0600: uptime `23h38m4s`. Live MCP
  `get_health_report` at the same time: `recall`, `seq-thinking` and
  `socratic-thinker` running with `ping_latency: 2ms`; `ddg-search` not running;
  `recall` uptime `23h37m47s`. `git log --format='%h %ad %s' --date=iso` gave
  `5280404 2026-12-11 09:50:21 -0600` for the reconnect-backoff fix and
  `ed4d34b 2026-12-10 22:47:24 -0600` for the pass-1 build. Boot inferred from
  uptime is about 2026-12-10 22:50 -0600, before `5280404`; this and pass 2's
  recorded version `1.6.0-54-ged4d34b-dirty` support "the live service is
  still on the pass-1 deploy". It is an inference from uptime and commit
  chronology, not a binary-hash measurement.
* External library: the go-mcp-lib repository's
  `docs/decisions/0019-MADR-accept-a-legacy-ping-that-carries-no-params.md`
  (`status: proposed`) and
  `docs/decisions/0019-PLAN-accept-a-legacy-ping-that-carries-no-params.md`
  (`status: in-progress`) name `canonical request rejected` and the absent
  `ping` case. `git show 53010eb` there adds `ownedOptionalMiddlewareRequest`
  and the `ping` case at `mcp/middleware_bridge.go:110-113`;
  `mcp/dispatch.go:209-220` still maps a middleware error to that rejection
  text. No evidence was gathered that the live `ddg-search` binary contains
  the fix, and its live pings still failed on 2026-12-11.
* Adjacent service docs: `CLAUDE.md:26-28` still says "until that cleanup's
  own record adds the check"; 0016 is accepted/implemented per its MADR and
  `docs/README.md`, while `docs/guides/testing-and-process-safety.md:42-46`
  and `:77-81` make protection depend on a rebuilt service. Those documents
  were read, not edited. 0028's MADR/PLAN rows are accepted/implemented; no
  drift was found in their documents.
* Operator docs: before this pass `docs/architecture.md` had no `ping`,
  `health monitor` or `backoff` match, and `docs/guides/` had no `watchdog`,
  `health monitor`, `crash-loop`, `ping-restart` or `ping failed` match. The
  only four ordinary `ping` matches in guides were unrelated uses in
  `client-integration.md:75`, `mcp-tools.md:55`,
  `services-and-transports.md:169` and `testing-and-process-safety.md:176`.
  The index discovery row was added; guide prose remains Phase 6.

Verification performed in pass 3 (all non-heavy; the available-dev-hosts skill
was loaded, and a single-package `go test` plus a few-file lint may stay on the
session host):

```text
go test ./internal/client/ -count=1 -run 'Test(PingFailureLogsAndCounts|PingRestartDefersToActiveCalls|PingSuccessResetsBackoff|ConnectResetsPingFailureState|PingBackoffSurvivesReconnect|ResetPingBackoff|PingRestartBackoffSuppresses|SessionCloseTimeoutFor)$' -v
=> 8 PASS; ok github.com/maccavelli/mcp-server-magictools/internal/client 0.732s

go test ./internal/handler/ -count=1 -run '^TestReloadClearsPingBackoff$' -v
=> 1 PASS; ok github.com/maccavelli/mcp-server-magictools/internal/handler 0.794s

python3 scripts/check_records.py --check-all
=> exit 0; no findings

markdownlint-cli2
=> v0.23.2 (markdownlint v0.41.1); Linting: 114 files; Summary: 0 issues in 0 files; exit 0

git diff --check -- docs/decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md docs/decisions/0040-PLAN-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md docs/README.md
=> exit 0
```

`Makefile:20` pins `markdownlint-cli2@0.23.2`, the version the installed
binary reported. The first full lint run flagged two `MD029` ordered-list
prefixes in the new deviations list (it began at 4 and 5); the visible prefixes
were reset to 1 and 2 while the prose still names them deviations 4 and 5, and
the clean exit above is from the rerun. `make markdownlint` was not run in this
pass because no commit was staged; before a future commit the repository's
`make check-records` and `make markdownlint` gates still apply. `git diff --stat`
for the three paths showed 427 insertions and 48 deletions, but that includes
the owner's pre-existing `docs/README.md` edits outside this pass; it is not a
pass-3 change count. A read-only pattern sanity scan of the two amended
records looked for absolute home paths, Windows drive paths, hostname domains,
the local account name and email-shaped text and found no matches. No
staged-diff identifier scan was run because nothing was staged or committed.

Deviations, 2026-12-11 (numbered 4 and 5, continuing pass 2's deviation 3;
Markdown's ordered-list style restarts the visible prefix here at 1):

1. **Deviation 4: the S7 end-to-end outcome was not delivered.** Pass 1's
   deviation 2 replaced a timing test with `TestSessionCloseTimeoutFor`. The
   2026-12-11 live sample and the HEAD code show why that is insufficient: the
   timeout is selected at `connector.go:132` before the child exits, the exit
   map entry is deleted at `lifecycle.go:577-580`, and 5.00 s stalls remain.
   Decision: narrow S7 to the selector, open S10, and draft Phase 6. Files
   proposed for Phase 6's scope, none edited here:
   `internal/client/connector.go`, `internal/client/lifecycle.go`,
   `internal/client/server_entity.go`, focused `internal/client` tests and the
   operator guide. The MADR carries the S10 amendment.
2. **Deviation 5: the S6-closed status transition was never made.** The
   pair's Prerequisites said the MADR moves to `accepted` when Phase 5 closes
   S6, but neither pass 2 nor this pass flips it: pass 3 found S10 open.
   Decision: annotate the old status rule, leave both frontmatter statuses as
   they are, and make `accepted` / `implemented` Phase 6 exit criteria. No
   product code was needed for this deviation.

Not done in pass 3, and why:

* No S10 integration test, S10 product fix, stale-comment correction or S9
  plant: Phase 6 changes product code and is not approved.
* No post-`5280404` redeploy, no `mcp_ddg-search_stderr.log` cadence
  measurement and no live proof of the 5 min cap: redeploying or installing the
  service is the owner's act, and the running process still predates the fix.
* No guide subsection, `docs/architecture.md` health-monitor section, or
  `CLAUDE.md` reword: the owner asked for the MADR and PLAN. The first two are
  written into Phase 6; `CLAUDE.md` needs its own record or explicit approval.
* No staging, commit, push, tag or identifier scan: none was requested.

**2026-12-18, pass 4 — records only** (two owner rulings of 2026-12-18,
relayed by the coordinator).

No product code, configuration, live service or log was changed, read or
run by this pass; it edits only the two 0040 records and `docs/README.md`.

1. **"Disable ddg-search until v0.2.0".** An owner action taken on
   2026-12-18: the owner turns `ddg-search` off in the gateway's
   configuration until mcp-server-duckduckgo is rebuilt on go-mcp-lib
   `v0.2.0`, which carries the ping fix `53010eb` (an ancestor of
   go-mcp-lib's `main` `ee7a367`; `git tag --contains ee7a367` is empty).
   No agent made or checked the change. Consequence: Phase 6 step 4's live
   cadence check against `ddg-search` cannot run until it is re-enabled
   (noted under Phase 6).
2. **"Amend 0040 (Recommended)".** MADR row S11 is added, decided, and Phase
   7 is drafted. Trigger: the coordinator's count on 2026-12-18, 6,888 of
   20,666 `canonical request rejected` lines in the gateway's debug log with
   no server name; mcp-server-duckduckgo's 0019 Phase 2 restart-loop check
   depends on the name. Re-grounded at `753abd4`: `ping failed` carries
   `server` (`internal/client/health_monitor.go:153-159`), so the unnamed
   lines come from other call sites, which Phase 7 step 1 lists. Placement:
   Phase 7 rather than Phase 6, because Phase 6 is unapproved and its live
   step now waits on `ddg-search` being re-enabled; the PLAN keeps one phase
   per row group.

Not done in pass 4, and why: no code (Phase 7 is not approved); no
re-count of the debug log (the count is the coordinator's, and this pass
reads no live state); no staging or commit (the owner commits records on
their word).

**2026-12-21, pass 5 — Phase 8, build pass 1** (two owner rulings of
2026-12-21, relayed by the coordinator: "Amend 0040 and build the fix
(Recommended)" and "Park after K capped restarts (Recommended)", K = 3).

The records came first. The MADR rows S3 (amended), S10 (corrected and
decided), S12, S13 and S14 and Phase 8 above were written before any code.
No built binary of this module was run, the live service was not touched,
and no test starts a process other than its own trivial `true` child (0010).

Step 1, re-grounding at `3435ed2`: every line Phase 8 step 1 cites matched.
`transport.go` is unchanged from `ed4d34b`, where the coordinator's probe
ran. No drift.

Step 2, red first for S12. This is the defect at HEAD, before the fix:

```text
transport_leak_test.go:133: 108 of 200 session closes timed out at the 5 s cap; want 0
transport_leak_test.go:141: 108 goroutines still hold jsonrpc2.(*Connection).readIncoming after teardown; want 0
transport_leak_test.go:141: 108 goroutines still hold closeSubServerSnapshot after teardown; want 0
transport_leak_test.go:145: goroutines after teardown = 222, baseline 6: 216 leaked
--- FAIL: TestTeardownDoesNotLeakTransportGoroutines (10.05s)
```

Step 3, fixed by `defer close(c.resChan)` at the top of `readLoop`:
`--- PASS: TestTeardownDoesNotLeakTransportGoroutines (0.04s)`.

Step 4 added the park fields and constants with no behaviour, and corrected
the stale `server_entity.go` comment (from Phase 6 step 2). Step 5, red
first for S13 and S14, failing on behaviour, not on compilation:

```text
ping_park_test.go:50: after restart #6: capped restarts = 0, want 1
--- FAIL: TestPingRestartParksAfterCappedRestarts (0.00s)
ping_park_test.go:129: connect did not clear the park: parked=true reason="ping_failures"
ping_park_test.go:144: woken server that still fails pings: parked=true count=9, want parked again with 8
ping_park_test.go:152: reload did not clear the park: parked=true reason="ping_failures" restarts=0 capped=3 at=0001-01-01 00:00:00 +0000 UTC
ping_park_test.go:161: ping success kept the capped count: restarts=0 capped=2
--- FAIL: TestParkedServerWakes (0.01s)
```

Step 6 implemented the park in `maybePingRestart`. Desired and current state
turn disconnected under one lock before `DisconnectServer(name, false)`, so
the control loop cannot see a half-parked server and delete its entry. The
wake is in `updateSubServerFields` and `ResetPingBackoff`, the capped-count
reset in the ping success path, and the report fields in `GetStatusReport`.
All three new tests pass.

Step 7, plants. A scratch copy of the module, never the tree; each file was
restored and compared byte for byte with the tree. 6 of 6 caught:

```text
CAUGHT S12 remove the defer: transport_leak_test.go:133: 96 of 200 session closes timed out at the 5 s cap; want 0
CAUGHT S13 no park: ping_park_test.go:66: not parked after three capped restarts: parked=false reason="" count=9
CAUGHT S13 park after K=2: ping_park_test.go:46: restart #8 did not land: ping_restart_count=7 (parked=true)
CAUGHT S13 park after K=4: ping_park_test.go:66: not parked after three capped restarts: parked=false reason="" count=9
CAUGHT S14 connect clears the capped count: ping_park_test.go:132: connect cleared the counts: restarts=8 capped=0, want 8 and 3 (S2, S14)
CAUGHT S14 reload keeps the park: ping_park_test.go:152: reload did not clear the park: parked=true reason="ping_failures" restarts=0 capped=0 at=0001-01-01 00:00:00 +0000 UTC
```

Step 8, gates, once each:

* `gofmt -l` over the six changed Go files: no output, exit 0. The
  repository defines no pre-add command.
* `go vet ./internal/client/...`: exit 0.
* `golangci-lint run -c .golangci.yml ./internal/client/...` (v2.15.0):
  `0 issues.`, exit 0.
* `go test ./internal/client/... -count=1` through `run-on-host --need any
  --no-wsl`. Pick-host chose the Windows laptop (native):
  `ok .../internal/client 21.878s`, remote status 0.
* Race repeat, `GOMAXPROCS=2 go test -race -count=50` over the three new
  tests, through `run-on-host --need linux --no-wsl --race`, on the Linux
  machine: `ok .../internal/client 24.587s`, remote status 0.
* `make check-records`: exit 0.
* `make markdownlint`: exit 2, with 2 issues in 138 files, both in
  `docs/decisions/0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md`
  (MD040 at line 30, MD043 at line 139). That file is another stream's
  uncommitted work and is not this phase's. The two 0040 records have no
  findings.

Deviations: none. Phase 6 steps 1 and 2 are superseded, as recorded under
Phase 6, not deviated from.

Not done in pass 5, and why:

* No staging or commit: the coordinator commits.
* No `docs/README.md` edit. That file holds other uncommitted work, so the
  two 0040 index rows are handed to the coordinator as a patch.
* No live check of the goroutine count or of a park: both wait on the
  owner's redeploy.
* No S9 plant, Phase 6 step 4 live cadence or guide subsection: Phase 6 is
  not approved.
* No full-module or three-host run. The owner's ruling of 2026-12-20 puts
  those before a push, not on each phase.

**2026-12-21 — Phase 8, build pass 2** (the review of pass 1: READY, two
minors inside rows S12 and S13; no new owner ruling). The MADR notes for S12
and S13 came first. Scope: `internal/client/**` and this record pair. No built
binary was run and no live service touched.

* S13 (`health_monitor.go`): the park is guarded under the lock, returning
  early when `srv.DesiredState == StatusDisconnected` or
  `m.Servers[srv.Name] != srv`. New test `TestParkSkipsStaleOrStoppedEntry`,
  seen red first on the unguarded code.
* S12 (`transport_leak_test.go`): the test decides on the close-timeout count
  and on frame counts against baselines, no longer on the total goroutine
  count.

Red first.

* S13, `TestParkSkipsStaleOrStoppedEntry` on the unguarded code:
  `stale park stopped the fresh entry: desired=HEALTHY status=DISCONNECTED
  session kept=false parked=false` and `a stopped entry was parked:
  parked=true reason="ping_failures"`. Green with the guard. The test calls
  `maybePingRestart` directly after `DisconnectServer(name, true)` and a fresh
  registration, which is the window the failing ping lands in, so it needs no
  hook.
* S12. The old oracle did not fail in three full-package runs of
  `./internal/client/` on this machine (each exit 0), so the failure was made
  on a scratch copy: a foreign goroutine started 15 ms into the test, as
  another test's timer would. Old: `goroutines after teardown = 8, baseline 7:
  1 leaked`, exit 1 after 5.05 s. New: pass in 0.04 s, exit 0.

Gates (each once):

* `gofmt -l internal/client`: empty. `go vet ./internal/client/...`: exit 0.
  `golangci-lint run -c .golangci.yml ./internal/client/...` (v2.15.0):
  `0 issues.`, exit 0.
* `go test ./internal/client/... -count=3` through `run-on-host --need any
  --no-wsl`; pick-host chose the Linux machine: `ok` in 68 s, remote status 0.
* Race repeat, `GOMAXPROCS=2 -race -count=50` over the four leak and park
  tests: on this macOS machine through `run-heavy`, `ok` in 14 s, exit 0; and
  through `run-on-host --need linux --no-wsl --race`, on the Linux machine,
  `ok` in 27 s, remote status 0.
* Plants, on a scratch copy: 7 of 7 caught. Pass 1's six, with the S12 plant
  now reading `99 of 200 session closes timed out` and `99 goroutines hold
  jsonrpc2.(*Connection).readIncoming after teardown, 0 before it`; and the
  new `S13 no stale-entry guard`, caught by both sub-tests of
  `TestParkSkipsStaleOrStoppedEntry`.
* `make check-records`: exit 0. `make markdownlint`: exit 2, 2 issues, both
  in the 0056 PLAN (another stream's file); none in the two 0040 records.

Deviations: none. Nothing staged or committed.
