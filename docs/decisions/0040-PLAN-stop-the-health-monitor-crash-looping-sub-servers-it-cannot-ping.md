---
status: in-progress
date: 2026-12-10
associated-madr: "0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md"
---

# Implement bounded, observable ping-failure restarts

Associated MADR: [0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md](0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md)

## Goal

The health monitor's ping path logs every failure and every restart decision
with its reason; a successful (re)connect or operator reload clears the ping
failure bookkeeping; persistent ping failure backs off exponentially (30 s
start, 5 min cap) instead of restarting every 10 s tick; a disconnect whose
child already exited does not stall 5 s. The deployed service then shows, from
its own logs, why a reachable sub-server fails pings (MADR state row S6).

## Scope

In: `internal/client/health_monitor.go` (`executePingWithSession`, S1/S4/S5
logging and guards), `internal/client/lifecycle.go` (reset on connect,
`orchestrateRestart` reason logging), `internal/client/server_entity.go` (new
`SubServer` backoff fields), `internal/client/connector.go`
(`closeSubServerSnapshot` short wait when the child exited, S7), tests in
`internal/client/`, `docs/README.md` index rows, this record pair.

Out: the root-cause fix for the ping failure itself (unknown until S1 logging
ships; Phase 5 produces the follow-up). Sub-server changes
(`mcp-server-duckduckgo`) belong to that repository. No config-file or
`servers.yaml` schema changes.

## Grounding Reference

Re-verify at HEAD before each phase (these line numbers were pinned at
drafting time):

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

* The owner approved this PLAN on 2026-12-10 (`proceed`). The MADR stays
  `proposed` while state row S6 is `open` (the repository rule: a record with
  an open row is proposed); it moves to `accepted` when Phase 5 closes S6.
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

1. Red first: `TestConnectResetsPingFailureState` — seed a `SubServer` with
   `ConsecutivePingFailures >= 3` and backoff state set, run a successful
   connect over an in-memory sub-server, assert both are cleared.
   `TestReloadClearsPingBackoff` exercises the same reset through the reload
   path's reconnect.
2. Implement: clear `ConsecutivePingFailures` and the backoff fields in
   `updateSubServerFields` (the single point every successful connect passes
   through).
3. Exit criterion: rows green; plant (leave the counter) caught.

## Phase 3 — exponential backoff on ping-triggered restarts (rows S3, S5, S9)

1. Red first: `TestPingRestartBackoffSuppresses` — fake clock (`m.clk()`),
   repeated ping failures: first restart immediate, subsequent restarts
   suppressed until 30 s, then 60 s, doubling to a 5 min cap; while
   suppressed, the tick logs `ping-restart suppressed` with the remaining
   window. `TestPingSuccessResetsBackoff`: one successful ping after failures
   clears counter and backoff (S5). S9 is the S3 fixture with the server in
   `pinnedServers`, proving pinning does not exempt health recovery.
2. Implement: `PingRestartCount int` and `LastPingRestartAt time.Time` on
   `SubServer`; in `executePingWithSession`, before `orchestrateRestart`,
   suppress when `now - LastPingRestartAt < min(30s << PingRestartCount, 5m)`,
   logging the suppression; stamp on restart. Timestamps via `m.clk()`.
3. Exit criterion: rows green under `-race`; plants (restart every tick;
   counter-only reset) caught.

## Phase 4 — no 5 s stall when the child is already gone (row S7)

1. Red first: `TestCloseSkipsLongWaitWhenChildExited` — session over a pipe
   whose writer never completes `Close`, child marked exited through the
   `childExits` channel; assert the close path returns within ~1 s, not 5 s.
2. Implement: in `closeSubServerSnapshot`, when the snapshotted process's
   `childExits` channel is already closed, use a 500 ms session-close timeout
   instead of 5 s. Log the shortened wait at Debug.
3. Exit criterion: row green; the normal (child alive) path still waits up to
   5 s, pinned by the existing teardown tests.

## Phase 5 — diagnose the ping failure from the live service (row S6, owner-deployed)

1. Owner deploys the build (restart of the live service is the owner's act,
   per the repository's process-safety rules).
2. Inspect the ring buffer after one backoff window: the S1 log lines carry
   the actual ping error for `ddg-search`.
3. Record the root cause: amend this MADR if it contradicts an assertion here,
   or open the next record if the fix is architectural. Row S6 flips from
   `open` to `decided` in that act.

## Verification

* `go test ./internal/client/... ./internal/handler/...` and the same under
  `-race` (suite-level runs go through the available-dev-hosts skill's host
  pick if a full `./...` is needed).
* `make check-records` and `make markdownlint` clean before any commit.
* Identifier scan per the repository rules before staging.
* Live confirmation after the owner's deploy: spawn cadence in
  `mcp_ddg-search_stderr.log` drops to at most one per 5 min; `ping-restart`
  log lines appear with real error text.

## Rollback

Revert the commits; the pre-existing crash-loop risk returns with them, so
rollback should be paired with disabling the affected server in
`servers.yaml` rather than running the old binary against a known-unpinkable
server. No state migration is involved — the new `SubServer` fields are
in-memory only; `servers.yaml` and `config.yaml` are untouched.

## Completion Criteria

* Every decided state-table row in the MADR is pinned by a green test, plants
  caught; row S6 stays `open` until Phase 5 records the root cause.
* `go test ./internal/client/... ./internal/handler/...` green, including a
  `-race` pass; `make check-records` and `make markdownlint` clean.
* After the owner's deploy: the live ring buffer shows `ping failed` /
  `ping-restart` lines with real error text, and the
  `mcp_ddg-search_stderr.log` spawn cadence drops to at most one per backoff
  cap.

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
