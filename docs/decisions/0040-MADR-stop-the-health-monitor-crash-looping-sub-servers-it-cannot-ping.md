---
status: proposed
date: 2026-12-10
decision-makers: repository owner
consulted: "this repository at HEAD; live service ring-buffer logs of 2026-12-10; mcp-server-duckduckgo v1.4.1-0.20261210002841-4d5e189b45c8"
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
of the associated plan on 2026-12-10; this record stays `proposed` while state
row S6 is open.

### Confirmation

* Unit tests pin every decided state-table row (see the PLAN); `go test
  ./internal/client/...` and a `-race` pass.
* On the live service after deployment: the ring buffer shows
  `ping failed` / `ping-restart` log lines naming the error, and the
  `mcp_ddg-search_stderr.log` spawn cadence drops from ~6/minute to at most
  one per backoff cap.

### State table

| ID | Condition | Outcome | Test | Plant |
| :--- | :--- | :--- | :--- | :--- |
| S1 | ping fails | decided — error, counter, and latency logged; restart at >= 3 failures logs the decision and reason | `TestPingFailureLogsAndCounts` (failing session; captured slog) | increment without logging |
| S2 | sub-server (re)connects successfully | ~~decided — `ConsecutivePingFailures` and the ping-restart backoff state reset~~ **amended 2026-12-10:** decided — only `ConsecutivePingFailures` resets; `PingRestartCount` and `LastPingRestartAt` survive the reconnect, because a reconnect that clears the backoff defeats S3 (observed live: `ping_restart_count` was 1 on every cycle and restarts landed 30 s apart) | `TestConnectResetsPingFailureState`, `TestPingBackoffSurvivesReconnect` | clear the backoff on connect |
| S3 | ping failures persist across restarts | decided — ping-triggered restarts back off exponentially (30 s start, 5 min cap); while backing off, the tick logs `ping-restart suppressed` and does not restart | `TestPingRestartBackoffSuppresses` (fake clock) | restart every tick |
| S4 | ping failure with in-flight calls | decided — failure counted, restart deferred while `ActiveCalls > 0` | `TestPingRestartDefersToActiveCalls` | kill mid-call |
| S5 | ping succeeds after failures | decided — counter and backoff reset; `ping_latency` recorded | `TestPingSuccessResetsBackoff` | reset only the counter |
| S6 | why a reachable stdio sub-server fails pings | ~~open~~ **decided 2026-12-10:** the sub-server's `go-mcp-lib` (v0.1.0) rejects `ping` in `checkIngress` (`canonical request rejected`, 2-6 ms). The defect is in that library, not in this gateway; its fix is the separate record 0019-MADR-accept-a-legacy-ping-that-carries-no-params.md in the go-mcp-lib repository. This gateway's bounded backoff stays as the defence for any sub-server that cannot answer pings | live log of 2026-12-10 22:52-22:53 (`ping failed` lines naming the error) | — |
| S7 | disconnect when the child already exited | decided — the session-close wait is shortened (proposed 500 ms) instead of the full 5 s | `TestCloseSkipsLongWaitWhenChildExited` | always wait 5 s |
| S8 | operator `reload_servers` during backoff | decided — a selective reload clears the counter and backoff for each named server through `ResetPingBackoff` (operator intent). A full reload deletes the registry entries, so its state is fresh by construction. **Amended 2026-12-10:** before this, S8 was assumed to ride on S2's reset; with S2 amended it needs its own call | `TestReloadClearsPingBackoff` (handler) | keep backing off |
| S9 | pinned server fails pings | decided — ping restart still applies (pinning exempts eviction, not health recovery), with the same backoff | covered by S3 fixture with a pinned name | treat pinned as exempt |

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
