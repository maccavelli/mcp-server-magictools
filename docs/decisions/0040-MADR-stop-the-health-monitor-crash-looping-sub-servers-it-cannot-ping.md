---
status: proposed
date: 2026-12-18
decision-makers: repository owner
consulted: "this repository at HEAD on 2026-12-10 and 2026-12-11 (re-grounding); live service ring-buffer logs of both dates via read-only MCP tools; go-mcp-lib at commit 53010eb; mcp-server-duckduckgo v1.4.1-0.20261210002841-4d5e189b45c8; record pass 4 (2026-12-18): the owner's rulings of 2026-12-18 on the gateway's rejected-request log lines and on disabling ddg-search (quoted in More Information), the coordinator's count of those lines in the gateway's debug log on 2026-12-18, this repository at 753abd4 (internal/client/health_monitor.go:153-159), and go-mcp-lib at ee7a367 (53010eb is its ancestor; no tag contains ee7a367)"
informed: "operators of the live magictools service"
---

# Stop the health monitor crash-looping sub-servers it cannot ping

## Context and Problem Statement

On 2026-12-10 the live service was observed killing and respawning the
`ddg-search` sub-server roughly every 10 seconds, continuously, for hours
(the sub-server's stderr log, `mcp_ddg-search_stderr.log`, is over 800 KB of
`[BACKPLANE] SPAWN` lines). Kills land on the health monitor's 10-second tick
(`StartHealthMonitor(app.egCtx, 10*time.Second)`,
`cmd/mcp-server-magictools/main.go:1131`). Tool calls to the server succeed
between kills; `get_health_report` never records a `ping_latency` for it,
while `recall` answers pings in 1 ms through the same plumbing.

The mechanism, pinned at HEAD:

* Every tick, `PingAll` → `executePingWithSession`
  (`internal/client/health_monitor.go:129-160`) calls `sess.Ping` with a 5 s
  timeout. On error it increments `srv.ConsecutivePingFailures` and, at >= 3,
  calls `orchestrateRestart` — **without logging the error, the counter, or
  the decision**. Every other restart trigger on the tick (idle eviction,
  memory watchdog, config-change reload) logs; this one is invisible.
* `orchestrateRestart` (`internal/client/lifecycle.go:625-678`) disconnects
  with `deleteFromMap=false`, so the `SubServer` struct — and
  `ConsecutivePingFailures` — survives. The counter is reset only by a
  successful ping (`health_monitor.go:151`). A successful tool call does not
  reset it (`internal/client/manager.go:313-323`).
* Once the counter has reached 3, **every** tick restarts the server, forever:
  the reconnect never clears the counter, so the next ping failure re-triggers
  immediately. A `reload_servers` call does not break the loop either — it
  keeps the registry entry, and the server is killed at the next tick 7 s
  after the reload (observed 2026-12-10 22:19:21 → 22:19:28).
* Why the ping fails at all is **not established**. The kills land ~5 s after
  the tick, consistent with a ping timeout rather than a fast error, but the
  ping error is never logged, so this is inference. `ddg-search` is a stock
  `modelcontextprotocol/go-sdk v1.8.0` server and answers tool calls over the
  same transport.
  *Amendment 2026-12-10: the deployed S1 logging established it. The kills do
  not land after a timeout; every ping is rejected in 2-6 ms with `mcp:
  protocol error: canonical request rejected`, raised by `go-mcp-lib`
  (`mcp/dispatch.go`, `checkIngress`) inside the sub-server. The "consistent
  with a ping timeout" inference above was wrong. See state row S6 and the
  amendment below.*
* Side cost: some cycles stall 5 s in `closeSubServerSnapshot`
  (`internal/client/connector.go:113-153`) waiting on `sess.Close()` for a
  session whose child is already gone (`lifecycle: session close timed out`).
* Each respawn re-runs the handshake and tool indexing; the loop is a
  continuous CPU/IO churn against BadgerDB that achieves nothing.

## Decision Drivers

* A sub-server that cannot be pinged must not be restarted more than once per
  backoff window; a persistent condition must park, not churn.
* Every lifecycle action taken against a server names itself and its reason in
  the log. Silent killers are defects.
* State that a restart is meant to clear must actually be cleared by the
  restart; otherwise the restart cannot succeed by its own measure.
* The ping-restart path exists to recover wedged sessions; it must stay, but
  bounded.
* An operator's explicit `reload_servers` is intent: it resets the failure
  bookkeeping for that server.

## Considered Options

* Log the ping path, reset the failure counter on connect, and back off
  ping-triggered restarts exponentially, parking at a cap
* Only reset the failure counter on connect (minimal change)
* Never restart on ping failure; treat ping as a passive metric

## Decision Outcome

Chosen option: "Log the ping path, reset the failure counter on connect, and
back off ping-triggered restarts exponentially, parking at a cap", because it
keeps the recovery value of the ping-restart while making a persistent
condition cheap and visible, and because the new logging is the only way to
root-cause why a reachable sub-server fails pings. The counter reset alone
(option 2) would merely slow the loop from every-tick to every-30 s. Option 3
abandons wedged-session recovery, which the HARDEN comments in
`health_monitor.go` show was added deliberately. The owner approved execution
of the associated plan on 2026-12-10; this record ~~stays `proposed` while state
row S6 is open~~ **stays `proposed` while state row S10 is open**. Amendment
2026-12-11: Phase 5 decided S6 on 2026-12-10 (PLAN pass 2), but the status was
not flipped at that time. The 2026-12-11 re-grounding reopened the live
end-to-end session-close behaviour as state row S10 (`open`), so the status is
still `proposed`. The struck words stay as the drafting-time reason.
Record pass 4, 2026-12-18: row S11 (the gateway names the sub-server on
every rejected-request log line) is added, decided by owner ruling; S10 is
still open, so the status stays `proposed`.

### Confirmation

* Unit tests pin every decided state-table row (see the PLAN); `go test
  ./internal/client/...` and a `-race` pass.
* On the live service after deployment: the ring buffer shows
  `ping failed` / `ping-restart` log lines naming the error, and the
  `mcp_ddg-search_stderr.log` spawn cadence drops from ~6/minute to at most
  one per backoff cap.
* Amendment 2026-12-11: the first clause of the live-service bullet is
  evidenced. The deployed pass-1 build logged `ping failed ... error="calling
  \"ping\": mcp: protocol error: canonical request rejected"` on 2026-12-10
  22:52-22:53 and again on 2026-12-11 22:25-22:27; the 2026-12-11 sample has
  `latency` values of 2-8 ms and `ping-restart` with `reason=ping_failures`.
  The cadence clause is **not confirmed**: `self_check` at 2026-12-11 22:28
  -0600 reported orchestrator uptime `23h38m4s`, so the running process started
  around 2026-12-10 22:50 -0600, before commit `5280404` (2026-12-11 09:50:21
  -0600) fixed the reconnect backoff. No post-fix live redeploy is recorded.
  The 2026-12-11 log sample shows six restart decisions from 22:25:29.378976 to
  22:27:57.247479 (five intervals, ~29.6 s each), every one with
  `ping_restart_count: 1`, no `ping-restart suppressed` line, and three
  5.00 s `lifecycle: session close timed out` stalls. That is the pass-1
  behaviour, not the pass-2 fix. Phase 6 keeps the cadence as acceptance.
* The unit tests were re-run on 2026-12-11: eight named `internal/client`
  ping/backoff/timeout tests PASS in 0.732 s and
  `TestReloadClearsPingBackoff` PASS in `internal/handler` in 0.794 s. Exact
  commands and output are in the PLAN's 2026-12-11 grounding entry. A green
  unit selection test is not proof of the end-to-end S10 behaviour.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| S1 | ping fails | decided — error, counter, and latency logged; restart at >= 3 failures logs the decision and reason | `TestPingFailureLogsAndCounts` (failing session; captured slog) | increment without logging |
| S2 | sub-server (re)connects successfully | ~~decided — `ConsecutivePingFailures` and the ping-restart backoff state reset~~ **amended 2026-12-10:** decided — only `ConsecutivePingFailures` resets; `PingRestartCount` and `LastPingRestartAt` survive the reconnect, because a reconnect that clears the backoff defeats S3 (observed live: `ping_restart_count` was 1 on every cycle and restarts landed 30 s apart) | `TestConnectResetsPingFailureState`, `TestPingBackoffSurvivesReconnect` | clear the backoff on connect |
| S3 | ping failures persist across restarts | decided — ping-triggered restarts back off exponentially (30 s start, 5 min cap); while backing off, the tick logs `ping-restart suppressed` at Debug and does not restart (`internal/client/health_monitor.go:220-233`) | `TestPingRestartBackoffSuppresses` (fake clock) | restart every tick |
| S4 | ping failure with in-flight calls | decided — failure counted, restart deferred while `ActiveCalls > 0` | `TestPingRestartDefersToActiveCalls` | kill mid-call |
| S5 | ping succeeds after failures | decided — counter and backoff reset; `ping_latency` recorded | `TestPingSuccessResetsBackoff` | reset only the counter |
| S6 | why a reachable stdio sub-server fails pings | ~~open~~ **decided 2026-12-10:** the sub-server's `go-mcp-lib` (v0.1.0) rejects `ping` in `checkIngress` (`canonical request rejected`, 2-6 ms). The defect is in that library, not in this gateway; its fix is the separate record 0019-MADR-accept-a-legacy-ping-that-carries-no-params.md in the go-mcp-lib repository. This gateway's bounded backoff stays as the defence for any sub-server that cannot answer pings | live log of 2026-12-10 22:52-22:53 (`ping failed` lines naming the error) | — |
| S7 | disconnect when the child already exited | ~~decided — the session-close wait is shortened (proposed 500 ms) instead of the full 5 s~~ **amended 2026-12-11:** decided only for the timeout *selector*: `sessionCloseTimeoutFor` returns 500 ms when a closed `childExits` channel is registered (`internal/client/connector.go:59-72`); end-to-end teardown remains open as S10 | ~~`TestCloseSkipsLongWaitWhenChildExited`~~ **amended 2026-12-11:** `TestSessionCloseTimeoutFor` (`internal/client/ping_restart_test.go:287-311`; PLAN deviation 2). It pins the selector, not the live path | always wait 5 s |
| S8 | operator `reload_servers` during backoff | decided — a selective reload clears the counter and backoff for each named server through `ResetPingBackoff` (operator intent). A full reload deletes the registry entries, so its state is fresh by construction. **Amended 2026-12-10:** before this, S8 was assumed to ride on S2's reset; with S2 amended it needs its own call | `TestReloadClearsPingBackoff` (handler) | keep backing off |
| S9 | pinned server fails pings | decided — ping restart still applies (pinning exempts eviction, not health recovery), with the same backoff. **Amendment 2026-12-11:** the S3 fixture sets `PinnedServers` at `internal/client/ping_restart_test.go:247`, but pass 1's plant list records no S9-specific plant; Phase 6 step 3 adds one | `TestPingRestartBackoffSuppresses` (same fixture) | treat pinned as exempt |
| S10 | ping-triggered teardown where the child exits while `sess.Close()` is in flight, before the 5 s deadline | **open (2026-12-11)** — `closeSubServerSnapshot` selects `closeTimeout` once, before closing the session (`internal/client/connector.go:128-157`), while `spawnProcess`'s Wait goroutine closes and then deletes its `childExits` entry (`internal/client/lifecycle.go:577-580`); the live ring buffer still shows 5.00 s stalls at 22:26:04, 22:26:34 and 22:27:04 on 2026-12-11. Owner approval for Phase 6 is pending | red-first integration test in Phase 6, not yet written | keep a 5 s deadline without reacting to child exit |
| S11 | the gateway writes a log line carrying a sub-server's rejected request (`canonical request rejected`, raised by the sub-server's go-mcp-lib, S6), from any path: the ping path, a proxied tool call, a tool-list refresh, the handshake, or a line written through a library's logger the gateway configures | **decided (owner ruling, 2026-12-18, verbatim: "Amend 0040 (Recommended)")** — every such line carries a `server` attribute naming the sub-server as registered (for example `ddg-search`); level and message are unchanged. The `ping failed` line already does (`internal/client/health_monitor.go:153-159`). On 2026-12-18 the coordinator counted 6,888 of 20,666 `canonical request rejected` lines in the gateway's debug log with no server name; record pass 4 did not re-read the log. mcp-server-duckduckgo's 0019 Phase 2 restart-loop check counts these lines per server and depends on the name. A line whose source cannot carry the name stops Phase 7 for the owner | `TestRejectedRequestLogNamesServer` (Phase 7): one case per call site Phase 7 step 1 finds; each drives an in-memory or injected session whose call returns an error carrying `canonical request rejected`, and a captured slog handler sees `server` equal to the sub-server's name on every record holding that text | the `server` attribute removed from one call site; that site's case fails, naming it |

## Consequences

* Good, because a permanently unpinkable server costs one restart per backoff
  cap (proposed: 5 minutes) instead of six per minute, and every step is
  logged with its reason.
* Good, because the next occurrence of the ping failure will carry its error
  text in the log, converting the open question (state row S6) into a
  diagnosis.
* Bad, because a genuinely wedged session now waits out the backoff before
  recovery; bounded by the 5-minute cap, and tool calls themselves still
  reconnect JIT on demand (`internal/handler/proxy_service.go`,
  `EnsureServerReady`), so user-facing impact is minimal.
* Bad, because at HEAD the 500 ms selector is evaluated before the child
  normally exits, and the live pass-1 build still incurs 5.00 s teardown stalls
  (S10). The intended S7 benefit is not yet an observed end-to-end benefit.

## Pros and Cons of the Options

### Log the ping path, reset the failure counter on connect, and back off ping-triggered restarts exponentially, parking at a cap

* Good, because it removes the infinite loop under every persistence scenario,
  not only the ones seen so far.
* Good, because the logging converts a silent failure class into an observable
  one; this entire defect was found by inference because the path was mute.
* Good, because backoff preserves wedged-session recovery with bounded cost.
* Bad, because it touches the health-monitor hot path and needs fake-clock
  tests to pin the backoff.

### Only reset the failure counter on connect (minimal change)

* Good, because it is a two-line change.
* Bad, because a persistently unpinkable server still restarts every ~30 s
  forever (3 ticks to re-arm), still silently, and still churns BadgerDB.

### Never restart on ping failure; treat ping as a passive metric

* Good, because it is simple and deletes the loop by construction.
* Bad, because it abandons recovery of genuinely wedged sessions — the failure
  mode the restart was built for — and a wedged server would then serve
  errors until the 1-hour idle eviction or an operator reload.

## More Information

Live evidence of 2026-12-10 (ring buffer, `get_internal_logs`): kills at
22:13:08/28/38/48/58 and 22:14:08, each `stdin pipe closed cleanly` →
`server offline` → `actor stopping` → `process exited (error: null)`, respawn
3 s later; intermittent `session close timed out` 5 s stalls. Reload probe:
`reload_servers` on `ddg-search` at 22:19:21, killed again at 22:19:28.
Sub-server: `mcp-server-duckduckgo` v1.4.1-0.20261210002841-4d5e189b45c8,
go-sdk v1.8.0, configured in `servers.yaml` with `memory_limit_mb: 1024`.

### 2026-12-11, note: the latency assertion was made clock-independent

[0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
D5 (in its PLAN) changed `TestPingSuccessResetsBackoff`: a coarse Windows clock can measure a zero ping latency, so the
test now asserts the success path overwrote a sentinel and that the latency is not negative. The earlier text stays as
history.

### 2026-12-11, re-grounding at HEAD (docs-only pass)

The following was re-read on 2026-12-11. No product code was changed in this
pass, and no built binary of this module was run beside the live service.

* Line-number drift from the 2026-12-10 context: `executePingWithSession` is at
  `internal/client/health_monitor.go:129-174` and `maybePingRestart` at
  `:207-248`; `StartHealthMonitor(app.egCtx, 10*time.Second)` is still at
  `cmd/mcp-server-magictools/main.go:1131`; `orchestrateRestart` is at
  `internal/client/lifecycle.go:632-689`; `closeSubServerSnapshot` is at
  `internal/client/connector.go:128-172`; a successful `CallTool` still resets
  `ConsecutiveErrors` but not `ConsecutivePingFailures` at
  `internal/client/manager.go:317-326`. `updateSubServerFields` at
  `internal/client/lifecycle.go:474-499` clears only
  `ConsecutivePingFailures`, as amended S2 requires.
* Stale source comment: `internal/client/server_entity.go:52-54` still says
  `PingRestartCount` and `LastPingRestartAt` are cleared by a successful
  (re)connect. That is the amended-away S2 behaviour; the comment is a code
  fix for Phase 6, not a fact at HEAD.
* The external diagnosis in S6 is grounded in the go-mcp-lib repository's
  `docs/decisions/0019-MADR-accept-a-legacy-ping-that-carries-no-params.md`
  and `docs/decisions/0019-PLAN-accept-a-legacy-ping-that-carries-no-params.md`,
  whose frontmatter was `proposed` and `in-progress`. Its `53010eb` adds the
  `ping` case at `mcp/middleware_bridge.go:110-113`; `checkIngress` still maps
  a middleware error to `canonical request rejected` at `mcp/dispatch.go:209-220`.
  No evidence was gathered that the deployed `ddg-search` binary includes that
  commit, and the live service continued to log the old error on 2026-12-11.
* Live-service contrast: MCP `get_health_report` at 2026-12-11 22:28 -0600
  reported `ping_latency: 2ms` for `recall`, `seq-thinking` and
  `socratic-thinker`, while `ddg-search` was not running. That is consistent
  with the sub-server-specific protocol defect in S6 and does not establish that
  every sub-server answers pings.
* Adjacent service-fix docs were read, not changed:
  [0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md](0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md)
  is accepted with no open row (`docs/README.md` rows 50-51), and
  `docs/guides/testing-and-process-safety.md:42-46` and `:77-81` say the
  identity check lands only when the installed service is rebuilt. `CLAUDE.md:26-28`
  still explains the built-binary ban as "until that cleanup's own record adds
  the check". The wording is stale relative to 0016, but the ban itself is not
  relaxed here: a pre-0016 installed binary remains a real hazard.
  [0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md](0028-MADR-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md)
  and its PLAN are indexed as accepted/implemented (`docs/README.md` rows
  74-75); no drift was found in this pass.
* Operator-facing documentation for this decision is still missing: before
  this pass, `docs/architecture.md` had no `ping`, `health monitor` or `backoff`
  section, `docs/guides/` had no `watchdog`, `health monitor`, `crash-loop`,
  `ping-restart` or `ping failed` mention, and the `docs/README.md` "I want
  to…" matrix had no 0040 row. The index row is added in this pass; guide
  prose remains Phase 6 scope, pending approval.

### 2026-12-18, record pass 4: owner rulings (log naming; ddg-search disabled)

Records only. No product code, configuration or live service was changed
or read by this pass, and no built binary of this module was run.

* **Log naming, verbatim: "Amend 0040 (Recommended)".** Row S11 is added,
  decided, and the PLAN gains Phase 7 to build it. The trigger is the
  coordinator's count on 2026-12-18: 6,888 of the 20,666 `canonical request
  rejected` lines in the gateway's debug log carry no server name, and
  mcp-server-duckduckgo's 0019 Phase 2 restart-loop check depends on that
  name. The count is the coordinator's; this pass did not re-read the log.
  The `ping failed` line names the server at HEAD
  (`internal/client/health_monitor.go:153-159`), so the unnamed lines come
  from other call sites, which Phase 7 step 1 finds.
* **Live restart loop, verbatim: "Disable ddg-search until v0.2.0".** An
  owner action taken on 2026-12-18: the owner turns `ddg-search` off in the
  gateway's configuration until mcp-server-duckduckgo is rebuilt on
  go-mcp-lib `v0.2.0`, which carries the ping fix `53010eb` (S6; an
  ancestor of go-mcp-lib's `main` `ee7a367`, which no tag contains). No
  agent changes the configuration, and this pass did not check it. This is the PLAN's Rollback advice
  ("disabling the affected server") applied while the sub-server's defect
  stands; no row changes.
* **Placement of S11.** Phase 6 is drafted and not approved, and its live
  step waits on a redeploy and on `ddg-search` running, which it will not
  be until it is re-enabled. The PLAN's structure is one phase per row
  group, so S11 has its own Phase 7, which the owner can approve alone.
