---
status: accepted
date: 2026-12-15
decision-makers: repository owner
consulted: "0046-MADR (CSSA; its owner rulings Q3, Q10 G3, Q13, Q15, Q16, Q18 and Q20, its cryptographic review K1-K17, and its second delta re-check, 2026-12-12); 0038-REPORT C5 (remote log-level dial); the fresh full review of this record, 2026-12-12 (G1-G30); owner rulings of 2026-12-13 (G6, G7, G9, G18); the first delta check of this record (2026-12-13, E-1 to E-6) and the owner's rulings on it (U15 here, Q28 in 0046); this repository at 2f795ed; record pass 2 (2026-12-15): the owner's request and scope ruling of 2026-12-15 (quoted in Context), this repository re-read at f7aa23c (the label 2f795ed above is the first pass's), 0046-MADR after its own record pass 2 of the same day, 0044-MADR after its record pass 2, 0048-MADR (accepted) and its PLAN (implemented), and 0050-REPORT as context only; record pass 3 (2026-12-15): the owner's rulings of 2026-12-15 on 0046's row J1 and 0044's rows F5, F7, U3 and U6, and on a missing-case review of 0044 and 0046 (items M1, M2 and M4; quoted in Context), that review's items M5 and M6 decided under standing rules (this repository's CLAUDE.md, 0010, and 0048's PLAN row H1), 0044-MADR and 0046-MADR after their record passes 3 of the same day, 0049-MADR (accepted) and its PLAN (in progress), and internal/handler/inventory.go at 69f0985 for row Y2"
informed: "every fleet MCP server that forwards logs to MagicTools over the CSSA log channel; the MagicTools dashboard"
---

# Control fleet log levels from the dashboard and the agent

## Context and Problem Statement

[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
builds CSSA, the fleet's telemetry and logging engine. Sub-server logs reach
MagicTools on a dedicated CSSA log channel (0046 section 6, "Log channel").
0046 also decided how log levels are changed across the fleet: a dashboard
dial, an agent dial, `update_config`'s level keys, and an audit event.

**Why this record exists.** 0046 failed its second and last delta re-check on
2026-12-12. Each fold fixed the last findings and added new ones, mostly in
log-level control. The owner ruled on 2026-12-12: "Split out log-level
control". This record takes the dial, the agent's dial, `update_config`'s
level keys and the audit out of 0046, carries the owner's rulings on them as
state-table rows, and folds the re-check's findings that concern them. 0046
keeps the transport, the handshake, the control role and its credential, the
log channel, and the spawn-time initial level. Each record then gets one
fresh full review. This record's fresh full review (2026-12-12, findings
G1–G30) and the owner's rulings on its four questions (2026-12-13) are folded
here (More Information, "Fresh full review, folded"), and so are its first
delta check and the owner's two rulings on it (2026-12-13; More Information,
"Delta check, folded").

**What 0046 keeps, and this record builds on.**

* The `cssa/1` transport, the handshake (0046 Appendix A.9), and the
  method table (0046 section 6), whose rows for `cssa.control.setLevel` and
  `cssa.logs.setLevel` point here for their semantics.
* The control role and its credential: `<instance>/run/control.json`, at
  most 2 concurrent sessions, and `cssa.control.setLevel` as its only method
  (0046 section 7, Appendix A.9). Who may hold it, and the gate that keeps it
  from MCP tools, are 0046's (row A15 there); this record carries the ruling
  as row U2.
* The log session that carries `cssa.logs.setLevel` from the collector to a
  producer (0046 section 6).
* Which servers forward logs, and what "cut over" means (0046 rulings Q23
  and Q28): every orchestrated (`ORCHESTRATOR_ENABLED`) server is spawned
  with the CSSA variables, its credential having `logsAllowed`, and with the
  legacy log variables until the last cutover; a server that speaks CSSA
  forwards its logs and ignores the legacy variables. Section 1 carries the
  term.
* `MCP_CSSA_LOG_LEVEL`, the level a forwarding child starts at, and its
  format (0046 row L15). This record decides which level MagicTools puts in
  it (section 1).
* The pressure policy (0046 section 8): above the high-water mark it first
  lowers DEBUG admission and emits `cssa.policy.changed`. 0046 owns the
  policy; this record states its effect on dials (row V33).
* The `get_internal_logs` `source` member (0046 Appendix A.11).
* The error catalog (0046 Appendix A.5). This record uses 3001, 3004, 3005
  and 3010 from it. 3001 `busy` gains this case: "a fleet-log sink that did
  not write a log-level audit by its write deadline, or a log-level target
  still held by another request at the end of the lock wait". 3004 `conflict`
  reads: "a level dial or restore that a dashboard dial in force takes
  precedence over". Appendix A.5 holds the wording that 0046 A.5 mirrors.

**Owner rulings carried here.** Each is a state-table row (U1–U16). The first
six were recorded in 0046 and keep that attribution:

* Q3 and Q10 option G3 (0046): the full log-level dial is in v1, with TTL,
  audit and automatic revert, as 0038 C5 proposed. Q10 G3 superseded Q3's
  deferral.
* Q13 (0046): only the dashboard process, an operator surface a person
  drives, holds the control credential. No MCP tool reads `control.json` or
  calls `cssa.control.setLevel`.
* Q15 (0046): the fleet log file is the audit event's durable copy. The ring
  copy is ordinary, and 0038 H3's error partition is unchanged.
* Q16 (0046): a dial may target MagicTools' own source, applied in process.
* Q18 (0046). The owner's words: "i need to be able to toggle subserver log
  levels via the magictools tool, both per specific sub server, and also
  across all sub servers for troubleshooting purposes ... the agent should
  be able to change both the magictools log level, as well as specific sub
  servers or all sub servers log levels to debug. trace should be gated to
  the dashboard dial." Ruled: `analyze_system_logs` sets levels on all
  sub-servers (none named) or listed ones, MagicTools itself included, with a
  TTL that reverts on its own (900 s by default, 3600 s at most, renewable).
  It may only raise or restore: `DEBUG`; `INFO` only where the configured
  level is quieter; or restore. `TRACE` comes only from the dashboard dial or
  a person editing the config file, and every tool refuses it. Accepted risk:
  an agent can read up to an hour of twice-redacted `DEBUG` output.
* Q20 (0046): `update_config`'s `logLevel` and `mcpLogLevel` keys follow the
  agent's rules (raise or restore, the default TTL) and never write the
  config file. A persistent level comes only from a person editing the
  config file.
* New, 2026-12-12: the dashboard dial may raise, `TRACE` included, or
  restore. It is never quieter than the configured level, as 0038 C5 says
  "raise"; a person quiets every sub-server by editing `mcpLogLevel` (ruling
  U14), and MagicTools itself by editing `logLevel`. Per-server quieting is
  not available; a dial can still raise one server. This removes 0046's
  "raise or lower" wording.
* New, 2026-12-12: restore reaches the producer through an explicit member.
  `cssa.logs.setLevel` gains `restore: true`, which ends any dial in force
  and returns the producer to its configured level. The producer replies
  with the level now in force.
* New, 2026-12-12, "Fold gap fills now": each re-check follow-up listed
  here that fills a gap without departing from 0038,
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
  or an owner ruling is a decided row, and any other is an open row (More
  Information, "Follow-ups").
* New, 2026-12-12 (row U10): a stalled fleet-log sink makes the collector
  wait for the audit write up to the sink's own write deadline, then refuse
  with 3001 `busy` (row V23); a relay that fails after the audit is written
  is audited a second time as `relay_failed`, answered with 3010, and the
  dial is dropped from the collector's table (row V24).
* New, 2026-12-13 (row U11): a configured change refused with 3001 is
  retried by the collector itself after `retryAfterMs` until its audit is
  written; the audit is never skipped. The change is late, never lost.
* New, 2026-12-13 (row U12): an agent dial for "all" also reaches servers
  spawned during its TTL: at the new log session's open the collector relays
  the dial with its remaining TTL, audited. A server not yet cut over has no
  log channel: it is listed in the result as `unavailable`, reason
  `not_cut_over`, audited.
* New, 2026-12-13 (row U13): pressure wins over a dial while it lasts. The
  effective floor is the quieter of the dial floor and the pressure floor;
  the dial stays recorded; `LogsSetLevelResult` gains `admissionFloor`, the
  floor in force, beside `minSeverity`, the dial floor; recovery returns to
  the dial or configured floor then in force. The audit's `toSeverity` is the
  dial floor.
* New, 2026-12-13, re-ruled the same day (row U14): the sub-server level is
  fleet-wide ("Fleet-wide wording"). One configured sub-server level,
  `mcpLogLevel`, else `logLevel`, else `INFO`, passed at spawn in
  `MCP_CSSA_LOG_LEVEL`. The per-entry `logLevel` stays unread, as today.
  This supersedes the same-day answer "honour the per-server level", which
  the owner withdrew on 2026-12-13 after it emerged that managed servers come
  from `servers.yaml`, whose entries have no log-level member, while
  `IDEServerEntry` is the config file's `mcpServers` entry that the IDE
  overlay replaces. Per-server quieting is not available; a dial can still
  raise one server.
* New, 2026-12-13 (row U15): a fleet-wide dial reaching a server whose log
  session opens with under 60 s left is rounded up to 60 s. The collector
  relays it with max(remaining TTL, 60) s, audited like any relay at a log
  session's open, so that server may stay raised up to 60 s past the dial's
  end.
* New, 2026-12-13 (row U16): under an agent dial for "all", a server with
  no running instance is reported by its last known state: `deferred`,
  `not_running` if its last instance had opened a CSSA session, and
  `unavailable`, `not_cut_over` otherwise. The collector keeps that fact per
  managed server, across sleeps and respawns, until the process ends. Either
  way the server gets the dial if it starts within the TTL and opens a log
  session, rounded up as U15 says.

**Owner request, 2026-12-15 (record pass 2).** Quoted: "hold the duckduckgo
work, we need to focus on the CSSA and HFSC refactoring now that /fleet is
migrated to magictools." Scope ruling: "0044, 0046 and 0047 (Recommended)".
This pass follows 0046's record pass 2 of the same day. It re-grounds this
record at `f7aa23c` after the fleet move
([0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
implemented 2026-12-15), closes the four places where the move touches it,
and adds rows Y1 to Y3: every 0046 dependency checked after 0046's pass 2,
the owner's
[0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md](../reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md)
(context only), and where this record's code ships. No owner ruling changes,
and no row is open. The pass is summarised in More Information, "Amendment
2026-12-15: record pass 2".

**Owner rulings, 2026-12-15 (record pass 3).** The owner ruled 0044's and
0046's open rows and three items of a missing-case review of those two
records. None changes a ruling of this record. Those that touch it, verbatim
and dated:

* Review item M1, 2026-12-15: "S4+P6, then CS4, CS5 (Recommended)". The
  ruling's text: "One S4 change carries the runtime move, the root require,
  HFSC P6 and the shared handler deletion; then CSSA CS4, then CS5. 0046
  reworded to 'with or after P6'." This record's MagicTools side lands in
  0046's CS5, so after that S4 change and after CS4.
* Review item M4, 2026-12-15: "Split the cutover (Recommended)" (0046 row
  Y10). MagicTools' internal legacy goes at 0046's CS5; the legacy that
  faces sub-servers, `ORCHESTRATOR_LOG_LEVEL` and `MCP_LOG_FILE` among it,
  waits for the sub-server adoptions. Row Y1 checks this record's
  dependencies against it.

Review items M5 (live-service isolation) and M6 (hosts) are decided here
under standing rules, rows K3 and K4. Row Y2's citation is corrected. No
row is open. The pass is summarised in More Information, "Amendment
2026-12-15: record pass 3".

### Grounding facts

Read on 2026-12-12 at HEAD `2f795ed`; the rows marked (G) were read on
2026-12-13, at the same HEAD, to fold the fresh full review.

*Record pass 2, 2026-12-15:* every row below was re-read at `f7aa23c` and
held, each line range unchanged; of this record's 21 citations, 20 held and
one changed, the `consulted` label, which now names `f7aa23c`. No file this
table cites moved with the fleet module. 0050-REPORT's removal, if it lands,
moves lines in `main.go` and `handlers.go` and edits `inventory.go` only
after line 400, so the ranges cited here for the two tools this record
changes are untouched by it (row Y2).

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| Configured levels | `LogLevel` is MagicTools' own level and `MCPLogLevel` the sub-server level; the defaults are `DEBUG` and `INFO` | `internal/config/config.go:382-383,569-570` |
| Sub-server level fallback | `GetMCPLogLevel` returns `LogLevel` when `MCPLogLevel` is empty. The two defaults are set only when the config file is missing, so an existing file without `mcpLogLevel` reads it empty and takes the fallback | `internal/config/config.go:442-448,556-570` |
| Per-server level field | `IDEServerEntry` has a `logLevel` member that no runtime code reads. It is the entry type of the `mcpServers` map, decoded from the config file and replaced by the IDE `mcp_config.json` overlay when that file is found | `internal/config/config.go:323-330,1048,1063-1071`; 0046 second re-check, follow-up 10 |
| (G) Managed-server registry | Managed servers come from `servers.yaml`, whose entry type (`serverEntry`) has no log-level member; `ServerConfig` carries none either | `internal/config/config.go:1386-1397,1438-1452,1103`; `internal/config/config.go:333-344` |
| (G) Registry watcher | A `servers.yaml` change whose `ServerConfig.Hash` differs for a server calls `OnServerUpdated`, which restarts that server | `internal/config/watcher.go:259-329`; `internal/config/config.go:347-353`; `internal/handler/sync_handlers.go:326-331` |
| (G) Config reload triggers | A file event, a 30 s poll and SIGHUP each run `handleChange`. It reads the file only to hash it, and returns when the hash is the last one seen. The values come from viper's cached copy (`LoadFromViper(w.v)`, which decodes with `v.Unmarshal`), and `handleChange` never re-reads the file into viper. Two paths refresh that copy: viper's own file watch (`WatchConfig`), before it runs `handleChange` for a file event, and `Config.Reload` (`c.v.ReadInConfig()`), which `WarmRegistry.SyncEcosystem` calls on the same viper, because the registry's `Config` is `app.cfg` and the watcher holds `app.cfg.Viper()`. So an edit first seen by the poll or SIGHUP uses up its hash and is parsed stale, unless a sync re-read the file in between. `update_config` for any key writes the file through `ConfigStore`, which triggers a reload | `internal/config/watcher.go:67-71,88-102,109-114,174-190`; `internal/config/config.go:1046-1048,1349-1351,1368-1369`; `internal/config/unknown_keys.go:44-50`; `internal/client/sync_manager.go:52`; `cmd/mcp-server-magictools/main.go:285,402`; `internal/handler/diagnostic_handlers.go:306-312` |
| (G) `OnConfigReloaded` | Sets MagicTools' `LevelVar` to the file's `logLevel` on every reload whose parsed `logLevel` is non-empty and differs from the running level | `internal/handler/handlers.go:161-169` |
| (G) `OnMCPLogLevelChanged` | Restarts every sub-server: it calls `ReloadServers` with an empty request | `internal/handler/handlers.go:179-184`; `internal/handler/io_helpers.go:180-186` |
| (G) Transient-empty filter | `OnMCPLogLevelChanged` fires only when old and new `mcpLogLevel` are both non-empty and differ; a set-to-empty change is filtered as a transient read, and empty-to-set fires nothing | `internal/config/watcher.go:244-255` |
| `update_config` today | Writes persistent changes; its description lists `ERROR`, `WARN`, `INFO`, `DEBUG`, `TRACE` for `logLevel` and `mcpLogLevel`, but (G) it stores any string, upper-cased, for both keys, and sets MagicTools' `LevelVar` in process for `logLevel`. Its result is one sentence; `idempotentHint: true` | `internal/handler/inventory.go:251-289`; `internal/config/config.go:932-937`; `internal/handler/diagnostic_handlers.go:314-321` |
| (G) Level parsing | `ParseLogLevel` is case-insensitive, reads `WARNING` as `WARN`, and maps any other unknown value to `DEBUG` | `internal/logging/logging.go:143-157` |
| (G) MagicTools' start-up level | `--debug` (`TRACE`), then `--log-level`, then `logLevel`, then `DEBUG` when `logLevel` is empty | `cmd/mcp-server-magictools/main.go:227-237` |
| (G) Legacy spawn level | A child gets `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` from `GetMCPLogLevel` | `internal/client/lifecycle.go:767-779` |
| `analyze_system_logs` today | Annotated read-only. (G) Input `server_id` narrows the analysis. The result is one text block holding a JSON `metadata` envelope and the log lines; a missing log file or a failed tail returns a tool error | `internal/handler/inventory.go:135-170`; `internal/handler/diagnostic_handlers.go:194-200,229-250` |
| The name `magictools` | MagicTools registers itself as a synthetic server named `magictools` for routing, beside the managed servers | `internal/config/config.go:27` (`SelfName`); `internal/client/sync_manager.go:31-32,68` |
| Severity numbers | `severityNumber = clamp(level + 9, 1, 24)`: `TRACE` 1, `DEBUG` 5, `INFO` 9, `WARN` 13, `ERROR` 17 | 0046 section 3, row L11 there |

## Decision Drivers

* **Troubleshooting from the agent.** An agent working on MagicTools must
  be able to raise MagicTools', one sub-server's, or every sub-server's level
  to `DEBUG` (Q18).
* **A person keeps the dangerous settings.** `TRACE`, quieting a level, and
  any persistent level stay with a person (Q18, Q20, the dashboard ruling).
* **Nothing sticks by accident.** Every dial ends on its own, even when the
  collector is gone or a wall clock steps (0038 C5; 0046 crypto review K7).
* **Every change is accounted for.** Every dial, restore, refusal, configured
  change and expiry is audited, with a durable copy (0038 C5; Q15).
* **One function, two surfaces.** The dashboard and the agent reach the same
  collector function, so one rule set holds for both.

## Considered Options

* A — One collector dial function with two surfaces: the dashboard's
  raise-or-restore dial over the control role, and a capped in-process agent
  dial through `analyze_system_logs` and `update_config`'s level keys; TTL,
  audit and automatic revert on both
* B — The dashboard dial only; the agent has no level control
* C — Agent tools write persistent levels, as `update_config` does today
* D — No dial in v1

## Decision Outcome

Chosen option: "A — one collector dial function with two surfaces", because
the owner ruled each part of it (U1–U8): the full dial in v1 (Q3, Q10 G3),
the dashboard as the only credential holder (Q13), the agent's capped dial
(Q18), `update_config` as an agent dial (Q20), and the dashboard's raise or
restore. B was K5's option A before Q18 widened it; the owner withdrew the
narrower answer. C lets a model persist `DEBUG` with no TTL or quiet a server
to `ERROR`, which Q20 rules out. D was Q3's first ruling, superseded by Q10
G3.

The specification follows. Its section numbers are cited by the state table.
Appendix A is normative.

### 1. Terms

* **Target.** What a dial changes: one managed server's log admission
  floor, or MagicTools' own. MagicTools' own target is named `magictools`
  (section 3).
* **Cut over.** As 0046 defines it (owner ruling Q28 there): a managed
  server is cut over when its current instance has opened a CSSA session.
  The gateway observes it, and no configuration states it. A running server
  that is not cut over has no log channel; it takes its level from the
  legacy `ORCHESTRATOR_LOG_LEVEL` (0046 row L15), which every spawn gets
  until the last cutover deletes it. A server with no running instance has
  no current instance to observe, so it is not cut over. The collector keeps,
  per managed server, whether its last instance opened a CSSA session,
  across sleeps and respawns, until the MagicTools process ends; under a
  dial for "all", section 3 reports a server with no running instance by
  that last known state (owner ruling U16).
* **Configured level.** A target's level from MagicTools' configuration,
  resolved by one rule that the collector, spawn (`MCP_CSSA_LOG_LEVEL`) and
  MagicTools' own handler all use (rows V21, V22):
  * For a managed server (owner ruling U14, a fleet-wide level): the one
    sub-server level, `mcpLogLevel`; else `logLevel`; else `INFO`. Every
    managed server has the same configured level. MagicTools passes it at
    spawn in `MCP_CSSA_LOG_LEVEL`, whose format 0046 row L15 owns. The
    per-entry `logLevel` of `IDEServerEntry` stays unread, as today (row
    V22).
  * For `magictools`: `--debug` (`TRACE`), else `--log-level`, else
    `logLevel`, else `DEBUG`, as start-up reads it today (grounding). A
    start-up flag outranks the file for the life of the process.
  * Each value is read case-insensitively; `WARNING` is `WARN`; an empty
    value falls through to the next source; any other value is `INFO`, and
    MagicTools logs one warning naming the key at each reload that reads it,
    matching 0046 row L15. MagicTools passes a child only the five level
    names. For MagicTools' own level this changes the reading of an unknown
    value from `DEBUG` (`ParseLogLevel` today) to `INFO`.
* **Dial.** A temporary floor for one target, with a TTL. A dial is
  **louder** than the configured level when its severity number is lower,
  and **quieter** when it is higher.
* **Dial floor.** The louder of a target's dial in force and its configured
  level; with no dial, the configured level. A dial never makes a target
  quieter than its configured level (U7, Q18; row V16).
* **Admission floor.** The floor actually applied: the quieter of the dial
  floor and the floor 0046's pressure policy sets while it is active (owner
  ruling U13; row V33). With no pressure it equals the dial floor.
* **Fleet-wide dial.** The sub-server part of an agent request for "all"
  sub-servers: `analyze_system_logs` naming no target, or `update_config`'s
  `mcpLogLevel`. The collector records it once, beside the per-target dials,
  so that it also reaches servers spawned during its TTL (owner ruling U12;
  section 7; row V32).
* **Surface.** The path a request took: `dashboard` (a control session),
  `tool` (an in-process call from `analyze_system_logs` or `update_config`),
  or `config` (a person's edit of a configuration file). The collector
  assigns it from the path. No request carries it.
* **Restore.** The end of a dial in force: the target returns to its
  configured level.

### 2. The configured level

* Only a person editing configuration sets a persistent level, and may set
  any level, `TRACE` included (Q18, Q20): every managed server's through
  `mcpLogLevel` (U14; one fleet-wide level, no per-server level), and
  MagicTools' own through `logLevel` (section 1).
* **Detection.** MagicTools makes these changes to today's code paths at
  the landing step (More Information, "Relationships"; rows V25–V27):
  * **One read per reload.** Every reload, whatever its trigger (a file
    event, the 30 s poll, SIGHUP, or `update_config` writing another key),
    reads the config file once, hashes those bytes, and loads the same
    bytes into viper before `LoadFromViper` decodes them. Today the poll and
    SIGHUP hash a fresh read but decode viper's cached copy (grounding), so
    this is a change. A zero-byte read is skipped as transient, on that same
    read, and the next trigger reads the file again (row V26).
  * On every reload of a file that carries a configured level, MagicTools
    resolves the fleet-wide sub-server level and `magictools`' level
    (section 1) before and after the reload.
    A change in either resolved level is a **configured change**, for every
    managed server or for `magictools`. Nothing else is one: a reload that
    changes no resolved level changes no floor and writes no audit (row
    V25).
  * The transient-empty filter (`watcher.go:244-255`) is replaced by this
    comparison. Adding `mcpLogLevel`, deleting it, or changing `logLevel`
    while it is empty is a configured change for exactly the targets whose
    resolved level moved (every managed server, `magictools`, or both; row
    V26).
  * `OnConfigReloaded` stops setting MagicTools' `LevelVar`
    (`handlers.go:161-169`). A change of `magictools`' resolved level goes
    through the collector's dial function as a configured change, like any
    target, so an in-process `magictools` dial survives a reload (row V16).
    `update_config` stops setting it too (section 6).
  * The restart in `OnMCPLogLevelChanged` (`handlers.go:179-184`) remains
    only for servers that are not cut over, with a new trigger and scope.
    Today it fires only when `mcpLogLevel` changes from one non-empty value
    to another, and restarts every sub-server (grounding). It now fires when
    the value of the legacy `ORCHESTRATOR_LOG_LEVEL` (`GetMCPLogLevel`)
    changes, which also covers a change of `logLevel` while `mcpLogLevel` is
    empty and adding or deleting `mcpLogLevel`, and it restarts only the
    running servers that are not cut over. Only the restart mechanism is
    today's. It is deleted with the last cutover. A cut-over server is never
    restarted for a configured change (row V27).
  * A change to one entry's `logLevel` is no change: the per-entry field is
    unread, so the resolved level does not move and nothing is relayed,
    audited or restarted (U14, row V22).
* **Apply.** For each target with a configured change, the collector audits
  `cause: config` and `surface: config` (section 10), then:
  * relays `{minSeverity}`, with no TTL, on a cut-over server's live log
    session (section 9);
  * applies it in process for `magictools`;
  * for a cut-over server with no live log session, delivers it at that
    server's next log-session open (section 9; row V30); a new spawn also
    takes it from `MCP_CSSA_LOG_LEVEL`;
  * for a running server that is not cut over, the legacy restart above.
    That includes a child that speaks CSSA but has not opened a session when
    the change is detected: it is not cut over (0046 row Q28), so it is
    restarted, and its new spawn takes the change from `MCP_CSSA_LOG_LEVEL`.
    Each running server takes exactly one of these paths for one configured
    change, so no child is both restarted and relayed for it.
* **A dial in force.** A configured change does not cancel a dial in force;
  the target's dial floor is the louder of the two (section 1; row V16):
  * a new configured level louder than the dial takes effect at once; the
    dial stays in the table until its TTL and has no effect while it is
    quieter;
  * a new configured level quieter than the dial leaves the dial's floor in
    force until its TTL ends, and the target then takes the new configured
    level.
* **Refused with 3001.** A configured change whose audit the fleet-log sink
  does not write by its deadline is retried by the collector itself after
  `retryAfterMs`, until its audit is written (owner ruling U11; row V31).
  Each attempt resolves the configured level current at that attempt, so the
  latest edit is the one audited and relayed.

### 3. Targets

* A dashboard dial names exactly one target per call.
* The agent's paths may name several: `analyze_system_logs` with a list of
  targets or with none (section 5), and `update_config`'s `mcpLogLevel`, which
  targets every managed sub-server (section 6). Each target is evaluated,
  applied or refused, and audited on its own, so one target's refusal never
  stops the others.
* `*` is refused with 3005. The agent says "all" by naming no target.
* A named target that is unknown, a managed server with no running
  instance, a running server that is not cut over (section 1), or a
  cut-over server with no live log session is refused with 3010, audited,
  and nothing is relayed. The audit and the result name the reason in
  `targetState` (`unknown`, `not_running`, `not_cut_over`,
  `no_log_session`; Appendix A.3, A.4).
* "All" lists every managed sub-server in the result (owner ruling U12; row
  V32):
  * a cut-over server with a live log session is evaluated as a named
    target;
  * a running server that is not cut over is `unavailable`, code 3010,
    `targetState` `not_cut_over`, audited;
  * a server with no running instance (sleeping or not yet started) is
    reported by its last known state (owner ruling U16; section 1, "Cut
    over"): `deferred`, `targetState` `not_running`, if its last instance had
    opened a CSSA session; otherwise, a server never started in this process
    included, `unavailable`, code 3010, `targetState` `not_cut_over`; each
    audited;
  * a cut-over server whose log session is not live is `deferred`,
    `targetState` `no_log_session`, audited (gap fill).
  * A listed server that was not evaluated still gets the fleet-wide dial
    if its log session opens while the dial is in force, an `unavailable`
    one included, rounded up as U15 says (section 9).
* Names are at most 128 bytes, in every request and result.
* `magictools` names MagicTools' own source (Q16). A dial of it is applied in
  process to MagicTools' own `logs.Handler`, with the same TTL, precedence,
  audit and revert as any other target.
* **`magictools` is reserved.** No managed server may be called
  `magictools`, because that name already denotes MagicTools itself in its
  routing (grounding). MagicTools does not manage a configured server of that
  name: it logs one error naming the entry, and the other servers load.

### 4. The dashboard dial

* The dashboard process alone holds the control credential (U2; 0046
  section 7). It calls `cssa.control.setLevel` over its control session
  (Appendix A.1).
* It may **raise**: any level at or louder than the target's configured
  level, `TRACE` included, with `ttlSeconds` 60–3600, required. A level
  quieter than the configured one is refused with 3005 (U7).
* It may **restore** any dial in force, a dashboard dial or an agent dial
  (`restore: true`).
* `reason` is required.

### 5. The agent's dial: `analyze_system_logs`

* The agent calls the collector's dial function in process, with no socket
  session and no control credential (Q13, Q18). Its `setLevel` input is in
  Appendix A.3.
* **Targets.** `magictools`, listed managed servers, or, when it lists none,
  `magictools` and every managed sub-server as a fleet-wide dial (section 3).
* The existing `server_id` input filters the analysis only and never selects
  dial targets; the tool's declared description says so (row V6).
* **Levels.** Per target:
  * `DEBUG`, where the configured level is `DEBUG` or quieter;
  * `INFO`, only where the configured level is quieter than `INFO`;
  * `RESTORE` (section 7).

  Any other request is refused with 3005: `TRACE` always; `WARN` and `ERROR`
  always, because they are not among the agent's levels; `DEBUG` where the
  configured level is `TRACE`; and `INFO` where the configured level is
  `INFO` or louder. So the agent can neither reach `TRACE` nor hide errors.
* **TTL.** `ttlSeconds` defaults to 900 and is 60–3600. Outside that range it
  is refused with 3005. A dial is renewable: a new agent dial for the same
  target replaces the old one with a fresh TTL (section 7).
* The tool's annotations no longer say read-only.

### 6. `update_config`'s level keys

* `logLevel` and `mcpLogLevel` stop writing the config file. Each becomes an
  agent dial with the rules of section 5 and the default TTL of 900 s (Q20):
  * `logLevel` targets `magictools`;
  * `mcpLogLevel` targets every managed sub-server, as a fleet-wide dial
    (section 3).
* `update_config` no longer sets MagicTools' `LevelVar` itself
  (`diagnostic_handlers.go:314-319`); the dial function does.
* Each accepts `DEBUG`, `INFO` and `RESTORE` under section 5's per-target
  rules. `TRACE`, `WARN` and `ERROR` are refused with 3005 for every target.
* The result reports one entry per target, in the shape of Appendix A.3.
  The list is empty only when there is no managed server (row V12).
* The other `update_config` keys are unchanged.
* Until the dial function lands (0046 section 14, step 3), `update_config`
  keeps today's behaviour for both keys (More Information,
  "Relationships").

### 7. Precedence and restore

The collector keeps one dial table: at most one dial in force per target,
with its surface and its estimated end, and at most one fleet-wide dial.
Every request is checked against it:

| In force for the target | Request | Outcome |
| :--- | :--- | :--- |
| Nothing | A dial from either surface | Applied |
| An agent dial | A dashboard dial | Applied; it replaces the agent dial |
| An agent dial | An agent dial | Applied; it replaces the old dial with a fresh TTL (renewal) |
| A dashboard dial | A dashboard dial | Applied; the latest dial wins |
| A dashboard dial | An agent dial | Refused with 3004; the dashboard dial is kept |
| Any dial | A dashboard restore | Applied; the dial ends |
| An agent dial | An agent restore | Applied; the dial ends |
| A dashboard dial | An agent restore | Refused with 3004; the dashboard dial is kept |
| Nothing | A restore from either surface | Applied; relayed, and the floor stays at the configured level |

Every row is audited, refusals included. A renewal is audited as a new event.
An agent can therefore never undo or override what a person set at the
dashboard.

* **Order of checks** (row V37). A request's checks run in this order, and
  the first that fails gives the code: a malformed request or a target of
  `*` (3005); the target's existence and availability (3010); the level and
  TTL rules (3005); precedence (3004).
* **One request per target at a time** (row V28). The dial function holds
  a per-target lock from the table check through the audit, the relay and
  the table update. A second request for the same target waits for it, in
  arrival order, and is checked and audited against the table the first one
  left. A request still waiting when the lock wait ends (the fleet-log sink
  write deadline plus the relay reply deadline, 7 s; section 10) gets 3001
  `busy` with `retryAfterMs`, is not audited, and relays nothing. A
  configured change waits for the lock with no bound, because it has no
  caller and is never dropped (U11).
* **The fleet-wide dial** (owner ruling U12; row V32). An agent request for
  "all" applies to each listed target as above and records the fleet-wide
  dial with its level, tool and estimated end. A later agent request for
  "all" replaces it with a fresh TTL; an agent `RESTORE` for "all" ends it.
  A request naming one target, from either surface, does not change it. At
  a log session's open, the collector relays it only to a target with no
  dial in force in the table (section 9).

### 8. TTL and lifecycle

* A dial's TTL is relative: a number of seconds, never an absolute time
  (0046 crypto review K7).
* The producer starts the TTL on its own monotonic clock when the request
  arrives, and reverts to its configured level at expiry without being told.
  A lost collector or a wall-clock step cannot leave a server stuck at
  `DEBUG`.
* The producer holds a dial in its own state, so a log-session reconnect
  keeps it.
* A respawned child starts from `MCP_CSSA_LOG_LEVEL` (0046 row L15): the dial
  ended with the old instance. A fleet-wide dial still in force reaches the
  new instance at its log session's open (section 9).
* The producer's dial floor is the louder of its dial and its configured
  floor (section 1). A new configured floor never cancels its dial (section
  2).
* **Pressure** (owner ruling U13; row V33). While 0046's pressure policy
  holds a floor quieter than the dial floor, the admission floor is the
  pressure floor; the dial stays recorded, with its TTL running. When the
  policy recovers, the admission floor returns to the dial floor then in
  force: the dial's, if it has not ended, else the configured level. 0046
  owns when pressure starts and stops.
* The collector audits `cause: expired` when its estimate of a dial's end
  passes or the dialed instance exits, whichever comes first, and removes the
  dial from its table.
* An in-process restart of the collector keeps the dial table, as it keeps
  the credential table (0046 row D5): each dial, and the fleet-wide dial,
  keeps its surface and its estimated end, so section 7's precedence and the
  `expired` audit carry on. A process restart ends the children, and with
  them every dial (row V20).
* A dial changes what is admitted, never what is redacted (0038 C5).

### 9. Relay to the producer

The collector relays each applied dial or restore of a managed server as
`cssa.logs.setLevel` on that server's log session (Appendix A.2), after the
audit is written (section 10):

* a dial: `{minSeverity, ttlSeconds}`;
* a restore: `{restore: true}`. The producer ends any dial in force and
  returns to its configured level (U8). It does not check which surface set
  the dial; the collector already did (section 7);
* a configured change: `{minSeverity}`, with no TTL (section 2).

The producer replies with its dial floor, its admission floor and its
configured floor (Appendix A.2). A request it cannot accept is refused with
3005, and its floor is kept. The collector waits for the reply up to the
**relay reply deadline, 5 s**; at expiry it closes that log session, as 0038
H4 does for every write, and treats the relay as failed (row V34).

**At every log-session open** (rows V30, V32), before any other request, the
collector sends:

1. `{minSeverity: <the target's configured level>}`, which is harmless to a
   dial the producer kept across a reconnect (row V13);
2. then, if a fleet-wide dial is in force and the target has no dial in
   force in the table, `{minSeverity, ttlSeconds}` with `ttlSeconds` =
   max(remaining TTL, 60), audited `cause: dial` with the fleet-wide dial's
   surface and tool, like any relay at a log session's open (owner ruling
   U15). A.2 accepts only 60–3600, so a session that opens with under 60 s
   left is relayed 60 s, and that server may stay raised up to 60 s past
   the fleet-wide dial's end.

The configured-level send is audited only when it delivers a configured
change whose last relay to that target failed (`cause: config`); otherwise
the reload's audit already covers it.

**When the producer refuses, or reports another floor** (row V29). The
producer answers a relayed dial or restore with an error, or with a dial
floor other than the expected one (the louder of the requested level and
its configured floor; its configured floor after a restore):

* The collector writes a second `cssa.control.audit` event with
  `cause: producer_refused`, the producer's code (3010 for a mismatched
  floor) and the floor it reports (Appendix A.4).
* It returns the producer's code to the caller, or 3010 for a mismatched
  floor.
* It does not enter the dial in its table, or removes it.

**When the relay fails after the audit is written** (the log session drops,
or no reply comes by the relay reply deadline; row V24):

* The collector writes a second `cssa.control.audit` event with
  `cause: relay_failed` (Appendix A.4).
* For a dial or restore, it returns 3010 `unavailable` to the caller and
  removes the dial from its table.
* For a configured change, which has no caller and no dial, the event
  carries `surface: config`, and the change is sent again at that target's
  next log-session open (row V30).
* The producer may still hold the level, if it received the request, until
  its TTL ends (section 8). The collector no longer tracks it, so no
  `expired` audit follows.

### 10. Audit

* Every dial, restore, refusal, configured change and expiry writes a
  `cssa.control.audit` event (Appendix A.4; 0046 crypto review K6).
* It names the actor: the collector-assigned `surface`; for `tool`, which
  tool; for `dashboard`, the `sessionId` and the diagnostic `peerPid`. For
  `expired`, the surface is that of the dial that ended.
* **Durability** (Q15). The fleet log file is the durable copy: the event is
  written there before the relay. The ring copy is an ordinary event, trimmed
  like any other. 0038 H3's error partition is unchanged. 0046's sinks are
  bounded workers that never block, but a dial, restore or configured change
  does wait for its audit (row V23): the collector waits for the write up to
  the **fleet-log sink write deadline, 2 s** (row V34; 0046's Sizes table
  points here for it). If the event is not written by then, the change
  is refused with 3001 `busy` and `retryAfterMs` (always 2000 ms, the sink
  deadline), nothing is relayed, and the dial table is unchanged. The audit
  is never skipped to keep the relay moving, so Q15's durable copy is kept.
  A configured change refused this way is retried by the collector (U11;
  row V31).
* **A late audit** (row V35). At the deadline the collector withdraws an
  event that the sink has not started to write. An event already started
  that lands after the deadline is followed, when the sink recovers, by a
  second event, `cause: abandoned`, naming the first in `priorAuditId`:
  the durable log then shows that the change was refused and never relayed.
* **Relay failure** (row V24). A second event, `cause: relay_failed`, records
  a relay that failed after the first audit was written (section 9).
* **Producer refusal** (row V29). A second event, `cause: producer_refused`,
  records a producer that refused a relayed request or reported another
  floor (section 9).
* A 3001 `busy` is not a refusal of the request, and it writes no audit of
  its own. At the end of the lock wait no target rule was evaluated. At the
  fleet-log sink write deadline the rules were evaluated, but their outcome
  was neither written by the deadline nor relayed; a late write is followed
  by `cause: abandoned` (row V35).

### 11. Accepted risk

An agent, or a prompt-injected model, can raise a target to `DEBUG` for up
to an hour per dial, renewable without limit, each renewal audited, and read
the twice-redacted output through `get_internal_logs` or
`analyze_system_logs` (Q18). This states what Q18's "renewable" already
allows; a cap on renewals would be a new ruling. `TRACE`, quieting a level,
and persistent levels stay with a person.

### State table

Every decided row names its test, except the ruling rows U1–U16, which name
the rows that carry them; U2 names 0046's row A15, because the credential and
its gate are 0046's. Each test must first fail on a planted defect in a
scratch copy. Row IDs here are this record's own: V for behaviour, U for
owner rulings. "Q" numbers are 0046's ruling numbers. The rows moved from
0046 are mapped in More Information, "Split from 0046". Rows V23 and V24 are
decided by owner ruling U10, V31 by U11, V32 by U12, U15 and U16, V12 by U12
and U16, V33 by U13, and V21 and V22 by U14 (the fleet-wide level). Rows
V38–V40, which the same-day per-server answer added, were withdrawn with it
and are not reused. No row is open. The fresh full review and the first delta check are folded (More
Information); ~~the record stays `proposed` until the owner accepts it~~ the owner accepted it on 2026-12-15.
*Record pass 2 (2026-12-15):* rows Y1–Y3 are added, a letter new to this
table; each names its plant in the test cell. No earlier row changes. No row
is open.
*Record pass 3 (2026-12-15):* rows Y1 and Y2 are annotated; rows K3 and K4
are added, carrying a missing-case review's items M5 and M6 (review IDs).
They keep the IDs 0044 and 0046 give the same rulings; K1 and K2 are those
records' only. No V or U row changes. No row is open.

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| V1 | `cssa.control.setLevel` from a control session with `minSeverity` at or louder than the target's configured level, `TRACE` included, and `ttlSeconds` 60–3600 | decided (owner rulings, 2026-12-12, U1 and U7) — audited in the fleet log file, then relayed as `{minSeverity, ttlSeconds}`; the result carries the `auditId`, the dial floor, the admission floor and the estimated end | `TestDashboardDialRaises` |
| V2 | A dashboard dial quieter than the target's configured level; `ttlSeconds` absent, or outside 60–3600, at the collector | decided (owner ruling, 2026-12-12, U7; crypto review K7) — refused with 3005, audited, nothing relayed, the floor kept | `TestDashboardDialNeverQuieter`, `TestDialTTLRange` |
| V3 | A dashboard restore with an agent dial, a dashboard dial, or no dial in force | decided (owner rulings, 2026-12-12, U7 and U8) — audited `cause: restore`, relayed `{restore: true}`; the dial in force ends; the producer reports its configured floor | `TestDashboardRestore` |
| V4 | Target `*`; an unknown name; a named managed server with no running instance, running and not cut over (0046 row Q28), or cut over with no live log session; `magictools` | decided (owner ruling, 2026-12-12, U4; crypto review K14; G12 fold) — 3005, audited with no `fromSeverity`, `toSeverity` or `targetState`; 3010, audited with `targetState: unknown`, nothing relayed; 3010, audited with `targetState` `not_running`, `not_cut_over` or `no_log_session`, nothing relayed; applied in process to MagicTools' own `logs.Handler`, with the same TTL, precedence, audit and revert | `TestDialTargets` |
| V5 | A configured managed server named `magictools` | decided — not managed; one error log names the entry; the other servers load | `TestMagictoolsNameReserved` |
| V6 | `analyze_system_logs` with `setLevel` and no targets; with listed targets, `magictools` among them; with an unknown name among them; with `server_id` and `setLevel` both given | decided (owner rulings, 2026-12-12, U5, and 2026-12-13, U12; G15 fold) — `magictools` and every managed sub-server, each listed as row V32 says; those targets; 3010 for that target, the others evaluated on their own; `server_id` filters the analysis only and the targets are those of `setLevel.servers`, as the declared description says; one `levelChanges` entry per target, placed before the analysis | `TestAnalyzeSystemLogsSetLevelTargets` |
| V7 | An agent dial of `DEBUG` where the configured level is `DEBUG` or quieter, and where it is `TRACE`; `INFO` where the configured level is quieter, and where it is `INFO` or louder; `TRACE`; `WARN`; `ERROR` | decided (owner ruling, 2026-12-12, U5) — applied, and 3005; applied, and 3005; 3005; 3005; 3005; every refusal audited | `TestAgentDialRaiseOrRestoreOnly` |
| V8 | An agent dial with `ttlSeconds` absent, 60–3600, or outside | decided (owner ruling, 2026-12-12, U5) — 900 s; as given; 3005 | `TestAgentDialTTL` |
| V9 | An agent `RESTORE` with an agent dial in force; with a dashboard dial in force; with no dial | decided (owner rulings, 2026-12-12, U5 and U8) — applied, relayed `{restore: true}`, the dial ends; 3004, the dashboard dial kept, nothing relayed; applied and relayed, the floor stays configured | `TestAgentRestore` |
| V10 | An agent dial while a dashboard dial is in force; an agent dial while an agent dial is in force; a dashboard dial while any dial is in force | decided — 3004, the dashboard dial kept; the newer agent dial replaces the older with a fresh TTL; the dashboard dial replaces it; each audited as a new event | `TestDialPrecedence` |
| V11 | `update_config` sets `logLevel` or `mcpLogLevel` to `DEBUG`; to `INFO` where the configured level is quieter, and where it is not; to `RESTORE`; to `TRACE`, `WARN` or `ERROR` | decided (owner rulings, 2026-12-12, U6, and 2026-12-13, U12) — an agent dial of `magictools` (`logLevel`) or a fleet-wide dial of every managed sub-server (`mcpLogLevel`, row V32), with the 900 s TTL, audited `surface: tool`, never written to the config file, and MagicTools' `LevelVar` set only through the dial function; applied, and 3005; as V9 per target; 3005 | `TestUpdateConfigLevelIsAgentDial` |
| V12 | `update_config` `mcpLogLevel` when there is no managed server; when no managed server is cut over, some running and some not, among those not running one whose last instance had opened a CSSA session and one whose last instance had not | decided (owner rulings, 2026-12-13, U12 and U16) — an empty `levelChanges` list, nothing relayed or audited; one entry per server, each audited, nothing relayed: `unavailable`, code 3010, `targetState: not_cut_over` for each running server; for each one not running, by its last known state, `deferred`, `targetState: not_running` if its last instance had opened a CSSA session, else `unavailable`, code 3010, `targetState: not_cut_over` (row V32) | `TestUpdateConfigLevelNoTargets` |
| V13 | The producer receives `cssa.logs.setLevel` with `minSeverity` and `ttlSeconds` 60–3600; with `ttlSeconds` outside 60–3600; with `minSeverity` alone; with `restore: true` alone, a dial in force or not; with `restore: true` and any other member | decided (owner ruling, 2026-12-12, U8; G2 fold) — the dial is set, and the dial floor is the louder of it and the configured floor; 3005, the floor kept; the configured floor is set, and a dial in force stays, the dial floor being the louder of the two; any dial ends and the reply reports the configured floor; 3005, the floor kept; every reply carries `minSeverity`, `admissionFloor` and `configuredSeverity` | `TestProducerSetLevel` |
| V14 | A wall-clock step on the producer during a dial; expiry with the collector gone; the collector's estimate of the end passes; the dialed instance exits | decided (crypto review K7) — the monotonic TTL is unaffected; the producer reverts on its own; the collector audits `expired` with the ended dial's surface; the same | `TestDialLifecycle` |
| V15 | A log-session reconnect during a dial; a respawn during a dial | decided — the dial is kept; the dial ends and the child starts from `MCP_CSSA_LOG_LEVEL`, a fleet-wide dial in force reaching it as row V32 says | `TestDialLifecycle` |
| V16 | A person changes a target's configured level: with no dial in force; with a dial in force quieter than the new configured level; with a dial louder than it; for `magictools` with an in-process dial in force | decided (G1 and G2 folds) — relayed with no TTL (applied in process through the dial function for `magictools`), audited `cause: config`, `surface: config`; the configured level is in force at once, and the dial stays in the table until its TTL with no effect while it is quieter; the dial's floor stays until its TTL, then the new configured floor applies; the dial survives, because `OnConfigReloaded` no longer sets the `LevelVar` | `TestConfiguredLevelChange` |
| V17 | Any dial, restore, refusal, configured change or expiry | decided (owner ruling, 2026-12-12, U3; crypto review K6) — one `cssa.control.audit` event per target, written to the fleet log file before any relay; the ring copy is ordinary; 0038 H3's error partition unchanged | `TestControlAuditDurable` |
| V18 | Audit members for a refusal of `*`; a refusal with 3010; a refusal with 3004 or 3005; a `deferred` target; a configured change; an expiry; a tool dial; a dashboard dial; a `relay_failed`, `producer_refused` or `abandoned` event | decided (G12 fold) — `target` `*`, no `fromSeverity`, `toSeverity`, `configuredSeverity` or `targetState`; `targetState` set, no `fromSeverity` or `toSeverity`, `configuredSeverity` absent only for `unknown`; `toSeverity` equals `fromSeverity`; `targetState` set and no `refusedCode`, with `ttlSeconds` and `expiresAt`; no `reason` or `requestedSeverity`; the ended dial's surface; `tool` named; `sessionId` and `reason` present, `peerPid` when known; `priorAuditId` and the first event's `surface`, `tool`, `target`, `sessionId`, `peerPid` and `reason`, with the per-cause rules of Appendix A.4; `surface` always assigned by the collector | `TestControlAuditMembers` |
| V19 | A dial in force while records are redacted | decided — redaction unchanged; only admission changes (0038 C5) | `TestDialNeverChangesRedaction` |
| V20 | An in-process collector restart with a dashboard dial, an agent dial and a fleet-wide dial in force; a collector process restart (0046 row D5; second re-check follow-up 5) | decided (gap fill, owner ruling U9) — the dial table is kept with each dial's surface and estimated end, so an agent dial is still refused with 3004 against the kept dashboard dial and each dial is audited `expired` at its end; every dial ends with the children and the process, and each child starts from `MCP_CSSA_LOG_LEVEL` | `TestDialTableSurvivesCollectorRestart` |
| V21 | The fleet-wide configured sub-server level with `mcpLogLevel` set; with only `logLevel` set; with none set; a value in lower case, `WARNING`, or any other string; `magictools`' configured level with `--debug`, with `--log-level`, with `logLevel` only, with none (second re-check follow-up 8; G13 fold) | decided (gap fill, owner ruling U9; restored by the re-ruling of owner ruling U14, 2026-12-13) — `mcpLogLevel`; `logLevel`, as `GetMCPLogLevel` reads it today; `INFO`, matching 0046 row L15; read case-insensitively, `WARN`, `INFO` with one warning naming the key, the same rule for the collector, for `MCP_CSSA_LOG_LEVEL` and for MagicTools' own handler; `TRACE`, the flag's value, `logLevel`, `DEBUG` | `TestConfiguredLevelResolution` |
| V22 | A config entry carries its own `logLevel`; a person changes, adds or removes one (second re-check follow-up 10; 0047 G18 re-ruling) | decided (gap fill, owner ruling U9; restored by the re-ruling of owner ruling U14, 2026-12-13, which withdrew the same-day "honour the per-server level") — unread: no per-server level exists, so the configured level, `MCP_CSSA_LOG_LEVEL` at spawn and every rule here stay row V21's; a change to such a field is no configured change, so nothing is relayed, audited or restarted; a dial can still raise one server | `TestPerEntryLogLevelUnread` |
| V23 | The fleet-log sink is stalled or failing when a dial, restore or configured change must write its audit before the relay (second re-check follow-up 7) | decided (owner ruling, 2026-12-12, U10) — wait, then refuse busy: the collector waits for the audit write up to the fleet-log sink's own write deadline; if it is not written by then, the change is refused with 3001 `busy` and `retryAfterMs`, nothing is relayed, and the dial table is unchanged; the values are row V34's, a configured change is retried as row V31 says, and a late audit is handled as row V35 says | `TestDialWaitsForDurableAudit` |
| V24 | The relay fails after the audit is written: the log session drops, or the producer sends no reply (found in the split) | decided (owner ruling, 2026-12-12, U10) — second audit, drop the dial: the collector writes a second `cssa.control.audit` with `cause: relay_failed`, returns 3010 `unavailable` to the caller, and removes the dial from its table; the producer may still hold the level, if it received it, until its TTL ends; a configured change's failed relay is row V30's | `TestRelayFailureAudited` |
| V25 | A config reload that changes no target's resolved configured level (for example `update_config trustServers`), with a `magictools` dial or a sub-server dial in force (G1 fold) | decided — the dial is kept; nothing is relayed or audited; MagicTools' `LevelVar` is untouched | `TestReloadWithoutLevelChangeKeepsDial` |
| V26 | `mcpLogLevel` changed from one level to another, added, or deleted; `logLevel` changed while `mcpLogLevel` is empty, and while it is set; `logLevel` changed while `--debug` or `--log-level` is in force; a zero-byte read of the config file; an edit first seen by the 30 s poll or SIGHUP (G1 and G13 folds; delta check E-5) | decided — a configured change for every managed server (three cases); for `magictools` and every managed server, and for `magictools` alone; none for `magictools`, whose flag outranks the file, and the sub-servers as resolved; skipped as transient on that same read, nothing audited, the next trigger reading the file again; detected, because every reload decodes the bytes it hashed | `TestConfiguredChangeDetection` |
| V27 | A configured change for a cut-over server; a change of the legacy level (`GetMCPLogLevel`), `logLevel` changed while `mcpLogLevel` is empty included, while some running servers are not cut over (G1 fold; delta check E-5) | decided — relayed `{minSeverity}`, never a restart; only the running servers that are not cut over are restarted, through `OnMCPLogLevelChanged`'s restart mechanism with the new trigger and scope of section 2, the cut-over servers untouched; each target audited `cause: config` | `TestConfiguredChangeRestartsOnlyLegacy` |
| V28 | Two requests for one target in flight at once, from any surfaces, a configured change included; a second request still waiting when the lock wait ends (G3 fold) | decided — handled one after the other in arrival order, each checked and audited against the table the previous one left; 3001 `busy` with `retryAfterMs`, not audited, nothing relayed; a configured change waits with no bound | `TestDialSerialisedPerTarget` |
| V29 | The producer answers a relayed dial or restore with an error; with a dial floor other than the expected one (G4 fold) | decided — a second audit `cause: producer_refused`, `refusedCode` the producer's code, `toSeverity` its kept floor; the producer's code returned to the caller; the dial not entered in the table; for a mismatched floor the same with `refusedCode` 3010, `toSeverity` the reported floor, and 3010 to the caller, the dial removed from the table | `TestProducerRefusalAudited` |
| V30 | A cut-over child (its current instance has opened a CSSA session) spawned before a configured change, whose log session opens after it; a child that speaks CSSA but has opened no session when the change is detected (second delta check); a child whose log session is reconnecting when the change happens, an in-process collector restart included; a configured-change relay that fails (G5 fold) | decided — at every log-session open the collector first sends `{minSeverity}` with the configured level, so the change reaches it when that cut-over server's log session opens; not cut over (0046 row Q28), so restarted by the legacy path of row V27 and never also relayed for that change, its new spawn taking the change from `MCP_CSSA_LOG_LEVEL`; the same as the first case; audited `relay_failed` with `surface: config`, no caller, and sent again at the next log-session open, where its delivery is audited `cause: config` | `TestConfiguredLevelReachesLateSessions` |
| V31 | A configured change refused with 3001 by a stalled fleet-log sink; the configured level changes again before a retry succeeds (G6) | decided (owner ruling, 2026-12-13, U11; the second case a gap fill) — the collector retries it itself after `retryAfterMs` until its audit is written, then relays it; the audit is never skipped, and the change is late, never lost; each attempt resolves the configured level current at that attempt, so the latest edit is audited and relayed | `TestConfiguredChangeRetriedUntilAudited` |
| V32 | An agent dial for "all": a cut-over server with a live log session; a running server that is not cut over (0046 row Q28); a server with no running instance (sleeping or not yet started) whose last instance had opened a CSSA session, and one whose last instance had not or that never started in this process; a cut-over server whose log session is not live; a server whose log session opens during the dial's TTL with at least 60 s left, and with less, any of the above included; an agent `RESTORE` for "all"; a later agent dial for "all" (G7) | decided (owner rulings, 2026-12-13, U12, U15 and U16; the `no_log_session` outcome is a gap fill) — evaluated and applied as a named target; `unavailable`, code 3010, `targetState: not_cut_over`, audited; `deferred`, `targetState: not_running`, and `unavailable`, code 3010, `targetState: not_cut_over`, respectively, by last known state, audited; `deferred`, `targetState: no_log_session`, audited; after the configured level, relayed with `ttlSeconds` max(remaining TTL, 60) if the target has no dial in force, audited `cause: dial`, so with less than 60 s left it is relayed 60 s and may stay raised up to 60 s past the dial's end; the fleet-wide dial ends and each listed target is restored under section 7; it replaces the fleet-wide dial with a fresh TTL | `TestFleetWideDialReachesLateServers` |
| V33 | A dial applied while the pressure policy holds a quieter floor; pressure starting while a dial is in force; pressure recovering with the dial in force, and after it ended (G9) | decided (owner ruling, 2026-12-13, U13) — the admission floor is the quieter of the dial floor and the pressure floor, the dial stays recorded with its TTL running, the result carries `minSeverity` the dial floor and `admissionFloor` the floor in force, and the audit's `toSeverity` is the dial floor; the same; the admission floor returns to the dial floor; it returns to the configured level | `TestPressureOutranksDial` |
| V34 | The fleet-log sink write deadline; the relay reply deadline; `retryAfterMs` (G10 fold) | decided — 2 s; 5 s, after which the collector closes that log session (0038 H4) and treats the relay as failed (row V24); always 2000 ms; the per-target lock wait is the sum of the two deadlines, 7 s | `TestDialDeadlines` |
| V35 | An audit queued to a stalled sink that has not started when the deadline passes; one already started that lands after the deadline; the `levelChanges` entry for a 3001 (G11 fold) | decided — withdrawn, never written; followed, when the sink recovers, by a second event `cause: abandoned` naming it in `priorAuditId`, nothing relayed; outcome `busy`, `code` 3001, `retryAfterMs`, no `auditId` | `TestLateAuditAbandoned` |
| V36 | Where `levelChanges` appears; an `analyze_system_logs` call whose analysis fails after its targets were evaluated (log file missing, tail failed); `isError` (G14 fold) | decided — a top-level member of the JSON envelope in the result text, beside `metadata` and before the analysis in `analyze_system_logs`, and in a JSON code block after the sentence in `update_config`; a result, not a tool error, with `levelChanges` first and `analysisError` in the envelope; `isError` is true exactly when `levelChanges` is non-empty and no entry is `applied` or `deferred` | `TestLevelChangesResultShape` |
| V37 | A request that breaks several rules: an agent `TRACE` for an unknown name; an agent `RESTORE` against a dashboard dial on a target with no live log session; a dashboard dial with a bad TTL against an agent dial (G16 fold) | decided — checks in section 7's order, the first failure's code returned: 3010; 3010; 3005 | `TestDialCheckOrder` |
| U1 | The remote log-level dial in v1 (`cssa.control.setLevel`) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q3, re-ruled by Q10 option G3) — the full dial is in v1, with TTL, audit and automatic revert (0038 C5) | V1, V3, V14, V17 |
| U2 | Who holds the control credential (0046 crypto review K5) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q13) — the dashboard process only, an operator surface a person drives; no MCP tool reads `control.json` or calls `cssa.control.setLevel` | A15 (0046) |
| U3 | Where the audit event is durable (0046 crypto review K6) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q15) — the fleet log file; the ring copy is ordinary; 0038 H3 unchanged | V17 |
| U4 | A dial targeting MagicTools' own source (0046 crypto review K14) | decided (owner ruling, 2026-12-12, recorded in 0046 as Q16) — allowed, applied in process, as 0038 C5 | V4 |
| U5 | Agent control of log levels | decided (owner ruling, 2026-12-12, recorded in 0046 as Q18) — `analyze_system_logs` sets `magictools`', listed or all sub-servers' levels; `DEBUG`, `INFO` only where the configured level is quieter, or restore; TTL 900 s by default, 3600 s at most, renewable, reverting on its own; `TRACE` only from the dashboard dial or the config file; every tool refuses `TRACE`; the risk is accepted | V6–V9 |
| U6 | `update_config`'s `logLevel` and `mcpLogLevel` keys | decided (owner ruling, 2026-12-12, recorded in 0046 as Q20) — the agent dial's rules: raise or restore, the default TTL, no write to the config file; persistent levels only from a person editing the config file | V11 |
| U7 | The dashboard dial's direction | decided (owner ruling, 2026-12-12) — raise, `TRACE` included, or restore; never quieter than the configured level; a person quiets every sub-server by editing `mcpLogLevel` (U14); per-server quieting is not available, and a dial can still raise one server | V1, V2, V3, V16 |
| U8 | How restore reaches a producer | decided (owner ruling, 2026-12-12) — `cssa.logs.setLevel` gains `restore: true`, which ends any dial in force and returns to the configured level; the producer replies with the level now in force | V3, V9, V13 |
| U9 | The second re-check's follow-ups listed here (More Information, "Follow-ups") | decided (owner ruling, 2026-12-12, "Fold gap fills now") — each gap fill is a decided row; a follow-up that would depart, or that has two reasonable answers the record cannot pick between, is an open row | V20, V21, V22 (V21 and V22 restored by U14's re-ruling of 2026-12-13); V23 and V24 were open and are ruled by U10 |
| U10 | A stalled fleet-log sink, and a relay that fails after the audit (rows V23, V24; second re-check follow-up 7 and the follow-up found in the split) | decided (owner ruling, 2026-12-12) — the collector waits for the audit write up to the sink's own write deadline, then refuses with 3001 `busy` and `retryAfterMs`, relaying nothing and leaving the dial table unchanged; a relay failure after the audit writes a second audit `cause: relay_failed`, returns 3010 and drops the dial, the producer holding the level at most until its TTL | V23, V24 |
| U11 | A configured change refused with 3001 (full review G6) | decided (owner ruling, 2026-12-13) — the collector retries it itself after `retryAfterMs` until its audit is written; the audit is never skipped; the change is late, never lost | V31 |
| U12 | An agent dial for "all" and servers with no live log session (full review G7) | decided (owner ruling, 2026-12-13) — the dial also reaches servers spawned during its TTL: at the new log session's open the collector relays it with its remaining TTL, audited; a server not yet cut over is listed as `unavailable`, reason `not_cut_over`, audited | V6, V11, V12, V32 |
| U13 | The pressure policy and the dial (full review G9) | decided (owner ruling, 2026-12-13) — pressure wins while it lasts: the effective floor is the quieter of the dial floor and the pressure floor; the dial stays recorded; `LogsSetLevelResult` gains `admissionFloor` beside `minSeverity`; recovery returns to the dial or configured floor then in force; 0046 owns the pressure policy; the audit's `toSeverity` is the dial floor | V13, V33 |
| U14 | The sub-server configured level (full review G18) | decided (owner re-ruling, 2026-12-13, "Fleet-wide wording"; supersedes the same-day answer "honour the per-server level", which the owner withdrew after it emerged that managed servers come from `servers.yaml`, whose entries have no log-level member, while `IDEServerEntry` is the config file's `mcpServers` entry that the IDE overlay replaces) — one fleet-wide sub-server level, `mcpLogLevel`, else `logLevel`, else `INFO`, passed at spawn in `MCP_CSSA_LOG_LEVEL` (0046 row L15 owns the variable); the per-entry `logLevel` stays unread, as today; per-server quieting is not available, and a dial can still raise one server | V21, V22 |
| U15 | A fleet-wide dial reaching a server whose log session opens with under 60 s left (delta check E-6) | decided (owner ruling, 2026-12-13) — round up to 60 s: the collector relays the dial with max(remaining TTL, 60) s; the server may stay raised up to 60 s past the dial's end; audited like any relay at a log session's open | V32 |
| U16 | A sleeping or not yet started server under an agent dial for "all", which Q28 makes not cut over (second delta check, fill 5b) | decided (owner ruling, 2026-12-13) — reported by last known state: `deferred`, `targetState: not_running` if its last instance had opened a CSSA session, `unavailable`, `targetState: not_cut_over` otherwise; the collector keeps, per managed server, whether its last instance opened a CSSA session, across sleeps and respawns, until the process ends; either way the server gets the dial if it starts within the TTL and opens a log session, rounded up as U15 says | V12, V32 |
| Y1 | Every 0046 section and row this record builds on, after 0046's record pass 2 of 2026-12-15 (record pass 2) | decided — each still exists with the content cited, and only one changed: 0046 section 3 and row L11 (severity); section 5 and rows L2, L7, L9, L14, L19, L20, with A.11 (redaction, the fleet log file, `get_internal_logs`' `source`); section 6, its method rows for `cssa.logs.setLevel` and `cssa.control.setLevel`, "Log channel" with rows W6, W10, W14, A14, A17, and "Signaling" with rows L15, Q23, Q28 (transport, log session, cut over, `MCP_CSSA_LOG_LEVEL`); section 7 and rows A6, A15, A20–A23, Q24, with A.9 steps 5 and 6 (the control role and credential, the primary); section 8 and rows P2, Q26, with A.8's `cssa.policy.changed` (pressure, `admissionFloor`); section 9, row D5 and the Sizes rows pointing to V34 here (in-process restart); A.4's level DTO rows, A.5's 3001, 3004, 3005 and 3010, A.8's `cssa.control.audit` pointer, and rows S8, S13, S17, S18 (golden test, restricted profile, events); section 14 step 3 (landing). The change: step 3's prerequisites, now after step 2 with S4 and 0044's F5 (0046 rows Y5, J1), which this record's "Landing" follows; 0046's new rows Y1–Y9, I1–I4 and J1–J2 change no row cited here. *Record pass 3, 2026-12-15:* checked again after 0046's pass 3. Changed: L20 and Q28 (and O3, O5, not cited here) are amended by 0046's new row Y10, so the last cutover, which deletes `ORCHESTRATOR_LOG_LEVEL`, `MCP_LOG_FILE` and the legacy file's tail, waits for the sub-server adoptions and falls outside 0046's PLAN; and section 14's step 3 (CS5) now follows step 2 (CS4), which lands with or after 0044's P6, after the one S4 change (0046 K1). Each dependency here still holds: every rule this record states "until the last cutover" (the legacy `ORCHESTRATOR_LOG_LEVEL` in section 1, the legacy restart of section 2 and row V27, which "is deleted with the last cutover") stays true and simply stays in force through 0046's PLAN; this record's landing follows step 3 wherever it falls ("Landing"). 0046's J1, Y10 and K1–K4 change no section, row or appendix entry this row lists otherwise | Phase LV0 of this record's PLAN: a Python read of 0046's headings and state table that every section, appendix entry and row ID listed here exists, failing with the missing name; `python3 scripts/check_records.py --check-all` (every relative link resolves); plant: a scratch copy of 0046 with row A15 renamed makes the read fail naming A15 |
| Y2 | 0050-REPORT's removal against this record's two tools and grounding (record pass 2) | decided — no dependence: the removal keeps `analyze_system_logs` and `update_config` (it deletes four other tools, ~~`inventory.go:401,450,483,513`~~ `inventory.go:401,450,483,512`, *record pass 3:* `generate_audit_report`'s name is at `:512`, its title at `:513`), edits `inventory.go` only after line 400, below this record's entries at `:135-170,251-289`, and moves lines in `main.go` and `handlers.go` above the ranges cited; phase LV0 re-grounds them at its HEAD | `TestAnalyzeSystemLogsSetLevelTargets` (V6) and `TestUpdateConfigLevelIsAgentDial` (V11) on a tree with the removal and on one without; plant: a scratch inventory without `analyze_system_logs` fails V6's test |
| Y3 | Where this record's code lands and ships, after the move (record pass 2) | decided — its fleet side, the A.1, A.2 and A.4 DTOs in `fleet/cssa/wire` and the producer's `cssa.logs.setLevel` handling with its monotonic TTL and its floors, lands in 0046's phase CS3 and ships in 0046's tag (0046 row Y6), held to 0046's golden test (S8) *(2026-12-16 amendment, owner ruling on the PLAN's LR4, "In LV1, inside CS3 (Recommended)": the fleet side also carries the collector-side plumbing in `fleet/cssa/collect`, namely the `cssa.control.setLevel` dispatch to a host-supplied function, the per-session `cssa.logs.setLevel` request with the 5 s deadline that closes the session at expiry, the hook at log-session open before any other request, per-server cut-over state where 0046's source status lacks it, and a public control-session client; it lands in CS3 and ships in the same tag; the row stays decided and the record stays accepted)*; its MagicTools side, the dial function and table, the per-target lock, the audit, the relay, configured-change detection, the two tools, the reserved name and the dashboard dial, lands in 0046's phase CS5 (section 14 step 3), after S4; this record cuts no tag and adds no root requirement (0046 row Y5) | 0046's `TestSchemasMatchAppendixA` (S8) over these DTOs and `TestProducerSetLevel` (V13), both in `fleet/` at 0046's tag; `fleet_consumer_smoke.py` case `consumer-tagged` at that tag; plant: an A.2 member renamed in a scratch copy fails S8 |
| K3 | Tests in phase LV2 that could reach the live service: a test that binds the primary endpoint or resolves the default cache or store root, as the collector's dial function, audit and relay tests do through 0046's collector (missing-case review item M5; record pass 3) | decided (standing rules: this repository's CLAUDE.md, "A built binary beside the live service", and [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md); as 0044 and 0046 row K3) — every LV2 test that reaches `ipc.ListenPrimary` (`internal/ipc/ipc_unix.go:13-31`), `ipc.AuthFilePath` (`internal/ipc/ipc.go:29` reads `XDG_RUNTIME_DIR`; added in record pass 3), `config.DefaultCacheDir` or `hfsc.DefaultRoot` (or 0046's CSSA root, its sibling) (*record pass 4, 2026-12-15:* or `config.DefaultConfigDir`, `config.DefaultDataPath`, `config.DiscoverIDEConfig`, or a helper on 0044 K3's list) sets ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME` and `XDG_RUNTIME_DIR`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`,~~ *record pass 4:* ~~`TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, eight in all~~ *record pass 4, standing rule (follow-up P4-1 closed):* ~~`TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `TMP` and `TEMP`, and 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`, nine in all,~~ *record pass 4, 2026-12-15, standing rule:* `TMPDIR`, `HOME`, `USERPROFILE`, `XDG_CACHE_HOME`, `XDG_CONFIG_HOME`, `XDG_RUNTIME_DIR`, `LOCALAPPDATA`, `APPDATA`, `TMP` and `TEMP`; 0049's `MCP_MAGIC_TOOLS_PIPE_NAME`; and `MCP_MAGIC_TOOLS_CONFIG_DIR`, `MCP_MAGIC_TOOLS_DB_PATH` and `MCP_MAGIC_TOOLS_CONFIG` (a file path under a `t.TempDir()` directory), fourteen in all, on every OS, to `t.TempDir()` values with `t.Setenv` before the call. LV3 runs inside 0046's CS5, so its tests fall under CS5's rule. Windows primary-bind tests wait for 0049's build (its PLAN is in progress) and skip, naming it, until then. No test runs a built binary; the fleet log file and the config file a test writes are its own, under `t.TempDir()`. *Record pass 4, 2026-12-15 (standing rules: this repository's `CLAUDE.md`, "A built binary beside the live service", and [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md); 0044 row G3):* on Windows `os.UserCacheDir` reads `LOCALAPPDATA`, and `os.TempDir` (`GetTempPath`) reads `TMP` and then `TEMP`, so with ~~the first five alone~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` alone `config.DefaultCacheDir` (`internal/config/config.go:193-202`) still resolved to the live `%LocalAppData%\mcp-server-magictools` and the gate still passed; ~~the three are added~~ *record pass 4, 2026-12-15:* the four (`LOCALAPPDATA`, `TMP`, `TEMP` and `USERPROFILE`) are added, set on every OS. *Record pass 4, 2026-12-15, second set (same standing rules; 0044 rows K3 and G3):* `config.DefaultConfigDir` (`internal/config/config.go:175-188`) and `config.DefaultDataPath` (BadgerDB, `:214-216`) resolve through `os.UserConfigDir`, which reads `APPDATA` on Windows and `XDG_CONFIG_HOME` on Linux, and the three `MCP_MAGIC_TOOLS_*` path overrides are inherited too, so `APPDATA`, `XDG_CONFIG_HOME` and the three overrides are added; 0044 K3 lists the gate's seven functions and nine helpers. This record's status stays `accepted`; this row is the pass's only change (*record pass 4, 2026-12-15:* with the phase outline's LV2 annotation) | 0044's `TestTestsIsolateFromLiveService`, extended in LV2 to this record's tests (*record pass 4:* checking all ~~eight~~ ~~nine~~ fourteen variables, *record pass 4, 2026-12-15*); plant: a scratch LV2 test calling `ListenPrimary` without the pipe override fails the gate, naming the test; *record pass 4:* a scratch LV2 test that sets ~~the first five~~ *record pass 4, 2026-12-15:* `TMPDIR`, `HOME`, `XDG_CACHE_HOME`, `XDG_RUNTIME_DIR` and `MCP_MAGIC_TOOLS_PIPE_NAME` but not `LOCALAPPDATA` fails the gate, naming the test and the variable; *record pass 4, standing rule:* a scratch LV2 test that sets every variable except `USERPROFILE` fails the gate, naming the test and the variable; *record pass 4, 2026-12-15:* a scratch LV2 test that sets every variable except `APPDATA` fails the gate, naming the test and the variable |
| K4 | Hosts for this record's native and race runs (missing-case review item M6; record pass 3) | decided (standing rules: 0048's PLAN row H1, and local first, CI last; as 0044 and 0046 row K4) — each LV phase that adds `_windows.go` code passes natively on the Windows laptop (`run-on-host --need windows`) before its push; Linux runs go to the Linux host (`--need linux`, with `--race` for a race run), never WSL and never `--distro`; native runs happen per phase, so nothing of this record waits for 0046's CS6 or 0044's P8 | The PLAN's execution record: for each LV phase that adds a `_windows.go` file, a `--need windows` run of its packages, exit 0, before the push; 0048 PLAN H1's read that every `run-on-host` line names `--need` and none `--distro`; plants: a scratch execution-record line with `--distro` fails the read; a scratch LV phase that adds a `_windows.go` file with no `--need windows` run fails it |

## Consequences

* Good, because an agent troubleshooting MagicTools can raise MagicTools'
  level, one sub-server's, or every sub-server's to `DEBUG` through
  `analyze_system_logs` or `update_config`'s level keys, and the change
  reverts on its own (Q18, Q20). A dial for "all" also reaches servers that
  spawn during its TTL, and the result names every server it could not
  reach (U12).
* Good, because no tool can reach `TRACE`, quiet a level, persist a level,
  or override a person's dashboard dial.
* Good, because a person can quiet or raise every sub-server persistently
  through `mcpLogLevel` (U14), and no configured change restarts a cut-over
  server.
* Bad, because per-server quieting is not available (U14): the configured
  sub-server level is fleet-wide, and a dial can raise one server only.
* Good, because every change, refusal and expiry is audited, with the fleet
  log file as the durable copy (Q15), and a configured change is late, never
  lost, when that copy stalls (U11).
* Good, because restore is an explicit wire member, so a sub-server's dial
  can end before its TTL.
* Bad, because an agent, or a prompt-injected model, can read up to an hour
  per dial of twice-redacted `DEBUG` output, renewable without limit, an
  accepted risk (Q18).
* Bad, because `update_config`'s level keys change meaning: a caller that
  expected a persistent write now gets a dial that ends.
* Bad, because one target's requests are serialised, so a tool call for
  many targets can wait up to 7 s per target under a stalled sink or a slow
  producer.
* Neutral, because pressure outranks a dial while it lasts (U13), so a
  dialed `DEBUG` can be cut by 0046's pressure policy; both floors are
  reported.
* Neutral, because the dial table lives in the collector, and the dial state
  lives in each producer; the two agree through the relay and the TTL rule.

### Confirmation

* Every decided V row is a test, first seen to fail on a planted defect.
* `TestControlAuditDurable` plants a fleet-log sink that fails and checks
  that no relay happens before the audit is written.
* The fresh full review of this record and its first delta check are
  folded; `accepted` is the owner's decision. Rows V23 and V24 are ruled by
  the owner (U10), V31 by U11, V32 by U12, U15 and U16, V12 by U12 and U16,
  V33 by U13, V21 and V22 by U14, and the gap-fill follow-ups are rows by
  ruling U9.
* The second delta check failed on four narrow defects. On 2026-12-13 the
  owner authorised one confirmation limited to this fold, beyond the
  two-pass budget.
* *Record pass 2 (2026-12-15):* rows Y1–Y3 are decided; no row is open. 0046
  carries one open row, J1, which concerns 0025's PLAN and no row here.
* *Record pass 3 (2026-12-15):* rows K3 and K4 are decided; no row is open
  here, and ~~0046 carries one open row~~ 0046's J1 is ruled, so neither
  0044 nor 0046 carries an open row.

## Pros and Cons of the Options

### A — One collector dial function with two surfaces

* Good, because the agent can troubleshoot, and a person keeps `TRACE`,
  quieting, and persistence.
* Good, because one rule set, one audit and one TTL path serve both
  surfaces.
* Bad, because it adds an in-process dial path beside the control role, and
  an accepted risk of agent-readable `DEBUG`.

### B — The dashboard dial only

* Good, because no model-callable tool changes a level.
* Bad, because an agent working on a fault cannot raise a level, which the
  owner requires (Q18).

### C — Persistent levels through `update_config`

* Good, because it is what exists today.
* Bad, because a model can persist `DEBUG` with no TTL, reach `TRACE`, or
  quiet a server to `ERROR` (Q20).

### D — No dial in v1

* Good, because it is the least work.
* Bad, because it loses the fleet operations tool that 0038 C5 describes,
  and the owner re-ruled it into v1 (Q10 G3).

## Appendix A — Normative contracts

These DTOs are held to 0046's golden test (0046 row S8) like 0046's own
Appendix A. Members are lowerCamelCase. Severity numbers follow 0046
section 3.

### A.1 `cssa.control.setLevel` (control session to collector)

| Type | Members |
| :--- | :--- |
| `SetLevelParams` | `source` req: one managed-server name, or `magictools`, ≤ 128 bytes; `reason` req, ≤ 256 bytes; and exactly one of: `minSeverity` 1–24 with `ttlSeconds` 60–3600 (a dial), or `restore: true` (a restore). Any other combination is 3005 |
| `SetLevelResult` | `auditId` (32 hex); `minSeverity` 1–24, the dial floor, as the producer reported it, or as applied in process for `magictools`; `admissionFloor` 1–24, the floor in force under 0046's pressure policy (U13); `expiresAt?`, the collector's estimate of the dial's end, for display only, absent after a restore |

A refusal is a JSON-RPC error with 3004, 3005 or 3010, and the refusal is
audited; checks run in section 7's order. Three further errors are not
refusals of the request: 3001 `busy` with `retryAfterMs` when the fleet-log
sink did not write the audit by its deadline or the target's lock wait ended
(nothing relayed, dial table unchanged; sections 7 and 10); 3010 when the
relay failed after the audit (a second audit, `cause: relay_failed`); and the
producer's code, or 3010, when the producer refused or reported another floor
(a second audit, `cause: producer_refused`; section 9). The request carries
no surface: the collector assigns `dashboard`.

### A.2 `cssa.logs.setLevel` (collector to producer, log session only)

| Type | Members |
| :--- | :--- |
| `LogsSetLevelParams` | Exactly one form: `{minSeverity 1–24, ttlSeconds 60–3600}`, a dial; `{minSeverity 1–24}`, a new configured floor; or `{restore: true}`, the end of any dial in force. Any other combination, or a `ttlSeconds` outside 60–3600, is 3005 and the floor is kept |
| `LogsSetLevelResult` | `{minSeverity, admissionFloor, configuredSeverity}`, each 1–24: the dial floor (the louder of the dial in force and the configured floor), the floor in force (the quieter of the dial floor and the pressure floor, U13), and the configured floor |

The producer runs a dial's TTL on its monotonic clock from receipt
(section 8). `admissionFloor` is a severity number; 0046's
`cssa.policy.changed` names the same floor as a level enum.

### A.3 Gateway tool members

Members of MagicTools' own MCP tools, declared from Go types as
[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
requires. Level names are upper case in both tools, as MagicTools'
configuration and `update_config` already spell them. *(Record pass 2: 0048
names the home of 0033's proposed `presentation` package as this repository's
`fleet/presentation`; it is not built, MagicTools' tool schemas are still its
static embedded inventory (`internal/handler/inventory.go`, follow-up G22),
and these members depend on neither.)*

| Tool | Members |
| :--- | :--- |
| `analyze_system_logs` | Input `setLevel?`, an object: `level` (`DEBUG`, `INFO` or `RESTORE`) req; `servers?`, a list of managed-server names, each ≤ 128 bytes, where `magictools` names MagicTools itself, and an absent or empty list means `magictools` and every managed sub-server (a fleet-wide dial); `ttlSeconds?` 60–3600, default 900; `reason?` ≤ 256 bytes. The existing `server_id` filters the analysis only, never the targets, and its declared description says so. The result's JSON envelope gains `levelChanges`, beside `metadata` and before the analysis, and `analysisError?` when the analysis fails after targets were evaluated; the tool then returns a result, not an error |
| `update_config` | For `key` `logLevel` or `mcpLogLevel`, `value` is `DEBUG`, `INFO` or `RESTORE`; the TTL is 900 s; the result text is one sentence followed by a JSON code block holding `levelChanges`. Nothing is written to the config file. Other keys are unchanged |
| `levelChanges` entry | `target` (a name as requested, ≤ 128 bytes); `outcome` (`applied`, `deferred`, `refused`, `busy`, `unavailable`); `code?` (3004 or 3005 with `refused`; 3001 with `busy`; 3010 with `unavailable`, which includes a failed relay and a producer that reported another floor; the producer's code with `refused` when it refused); `targetState?` (`unknown`, `not_cut_over`, `not_running`, `no_log_session`), with `unavailable` for those reasons and with `deferred`; under a dial for "all", a server with no running instance is `deferred` with `not_running` or `unavailable` with `not_cut_over` by its last known state (U16; section 3); `retryAfterMs?`, exactly with `busy`; `auditId?`, absent exactly with `busy`; `minSeverity?`, the dial floor; `admissionFloor?`, the floor in force; `expiresAt?` |
| `isError` | True exactly when `levelChanges` is non-empty and no entry is `applied` or `deferred` |

### A.4 `cssa.control.audit` event

A fleet event in 0046's restricted schema profile (0046 section 3). "enum"
lists every value.

| Member | Type | Rule |
| :--- | :--- | :--- |
| `auditId` | string, 32 hex | req |
| `cause` | enum (`dial`, `restore`, `config`, `expired`, `relay_failed`, `producer_refused`, `abandoned`) | req. `relay_failed`, `producer_refused` and `abandoned` follow a first event of the same request (sections 9 and 10); each carries that event's `surface`, `tool`, `target`, `sessionId`, `peerPid` and `reason` again, with its own `auditId` and the first in `priorAuditId` |
| `surface` | enum (`dashboard`, `tool`, `config`) | req; assigned by the collector from the path (section 1). For `expired`, the surface of the dial that ended; for `config`, `config` |
| `tool` | enum (`analyze_system_logs`, `update_config`) | exactly when `surface` is `tool` |
| `target` | string ≤ 128 | req; the name as requested, after 0046's redaction, so `*` and an unknown name are recorded as given |
| `targetState` | enum (`unknown`, `not_cut_over`, `not_running`, `no_log_session`) | exactly when the target was refused with 3010 for that reason (with `refusedCode`) or deferred (without `refusedCode`; section 3); for a server with no running instance under a dial for "all", `not_running` (deferred) or `not_cut_over` (3010) by its last known state (U16) |
| `requestedSeverity` | int 1–24 | exactly when `cause` is `dial` |
| `fromSeverity`, `toSeverity` | int 1–24 | the dial floor before the event and the dial floor it sets, never the pressure floor (U13); for a refusal, `toSeverity` equals `fromSeverity`; for `producer_refused`, `toSeverity` is the floor the producer reports, or its kept floor after an error. Both absent for a refusal of `*`, with `targetState`, and with `relay_failed` and `abandoned` |
| `configuredSeverity` | int 1–24 | the target's configured level after the event; absent for a refusal of `*` and with `targetState: unknown` |
| `ttlSeconds` | int 60–3600 | exactly when `cause` is `dial` and the dial was applied or deferred; for a relay at a log session's open, max(remaining TTL, 60) (U15) |
| `expiresAt` | timestamp | the collector's estimate; exactly when `ttlSeconds` is present |
| `refusedCode` | int | exactly when the request was refused (3004, 3005, 3010); with `relay_failed`, where it is 3010; with `producer_refused`, the producer's code, or 3010 for a mismatched floor |
| `priorAuditId` | string, 32 hex | exactly with `relay_failed`, `producer_refused` and `abandoned` |
| `reason` | string ≤ 256 | when the caller gave one: always for a dashboard request, optional for the agent; absent for `config` and `expired` |
| `sessionId` | string, 32 hex | exactly when `surface` is `dashboard` and `cause` is `dial`, `restore`, `relay_failed`, `producer_refused` or `abandoned` |
| `peerPid` | int | optional, diagnostic, with `sessionId` |

### A.5 Refusal codes

From 0046 Appendix A.5, which carries the same wording for 3001 and 3004.
This record uses four:

| Code | When |
| :--- | :--- |
| 3001 `busy` | A fleet-log sink that did not write a log-level audit by its write deadline, or a log-level target still held by another request at the end of the lock wait (sections 7 and 10); carries `retryAfterMs`; nothing is relayed and the dial table is unchanged |
| 3004 `conflict` | A level dial or restore that a dashboard dial in force takes precedence over (section 7) |
| 3005 `invalid_record` | A level or TTL the rules refuse (sections 4–6), a target of `*`, or a malformed request; a producer's refusal of a relayed request is passed to the caller (section 9) |
| 3010 `unavailable` | An unknown target; a managed server not yet cut over, not running, or with no live log session; a relay that failed after the audit; or a producer that reported a floor other than the one relayed (section 9) |

## More Information

**Relationships.**

* Split from
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
  on 2026-12-12, by owner ruling. It depends on 0046's transport, handshake,
  control role and credential, log channel, pressure policy and error
  catalog.
* Carries out
  [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](../reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md)
  C5.
* Changes two of MagicTools' own tools, declared as
  [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
  requires.
* **Landing** (full review G8). Everything here, the tool changes included,
  lands with 0046's MagicTools collector step (0046 section 14, step 3),
  which brings the dial function, its audit and the fleet log file. Until
  then `update_config` keeps today's behaviour for `logLevel` and
  `mcpLogLevel`, and `analyze_system_logs` gains no `setLevel`. 0046's
  section 14 carries the same order. *Record pass 2, 2026-12-15 (rows Y1,
  Y3):* 0046's step 3 now sits after its step 2, which lands with S4,
  MagicTools' runtime migration, for which no record exists yet, by the root
  consumption mechanism 0044's row F5 leaves to the owner (0046 row Y5); it
  is phase CS5 of 0046's outline. This record's fleet side ships earlier, in
  0046's phase CS3 and its tag (0046 row Y6). The move changed none of this
  order; it only made S4 and F5 the remaining gates. *Record pass 3,
  2026-12-15:* F5 is ruled. 0046's step 2 (CS4) now lands with or after
  0044's P6, after the one S4 change that carries MagicTools' runtime
  migration, the root `require` and `replace`, P6 and the go-sdk log
  handler's deletion (0046 row K1); step 3 (CS5), and with it this record's
  MagicTools side, follows CS4. Through 0044's P5 that chain also waits for
  go-mcp-lib's core `v0.2.0` record (0044 F7), not yet written. The fleet
  side still ships in 0046's CS3 and its tag.

**Departures from 0038 C5**, so that nothing changes silently. C5: "The
control channel can temporarily raise one source's log level ... under a
control-scoped credential, with a mandatory TTL, an audit event, and
automatic reversion."

| Topic | 0038 C5 | Here | Status |
| :--- | :--- | :--- | :--- |
| Dashboard dial | Temporarily raise one source's level, control-scoped credential, TTL, audit, revert | Raise, `TRACE` included, or restore; never quieter; one target per call | owner rulings Q10 G3 and 2026-12-12 (U1, U7): kept as 0038 proposed, restore added |
| Credential holder | A control-scoped credential | The dashboard process only | owner ruling Q13 (U2) |
| Agent path | None | In process, no credential, through `analyze_system_logs` and `update_config`'s level keys; `DEBUG`, `INFO` where quieter, or restore; several targets | owner rulings Q18 and Q20 (U5, U6): amended |
| "All" sub-servers | One source | Every managed sub-server listed; a fleet-wide dial reaches servers spawned during its TTL; servers not yet cut over listed as `unavailable`; a server with no running instance by its last known state | owner rulings 2026-12-13 (U12, U16): amended |
| MagicTools' own source | One source's level | `magictools` included, applied in process | owner ruling Q16 (U4): kept, as 0038 proposed |
| Audit durability | An audit event | The fleet log file is the durable copy | owner ruling Q15 (U3) |
| Restore | Automatic reversion | Automatic reversion, plus an explicit `restore: true` | owner ruling 2026-12-12 (U8): amended |
| Pressure (0038 C4) and the dial | Not addressed | Pressure outranks a dial while it lasts; both floors reported | owner ruling 2026-12-13 (U13): amended |

**Split from 0046** (2026-12-12). The rows and text that moved:

| 0046 | Here |
| :--- | :--- |
| Row L16 | V1, V2, V4, V13–V17, V19; its "from another role" case stays in 0046 row A6 |
| Row L17 | V6–V10 |
| Row L18 | V11 |
| Row A15, its agent-dial case | V7; A15 keeps the credential gate |
| Rows Q3 and Q10 (option G3 part) | U1 |
| Row Q13 | U2 |
| Row Q15 | U3 |
| Row Q16 | U4 |
| Row Q18 | U5 |
| Row Q20 | U6 |
| Section 6 "Signaling", after the spawn-time bullet | Sections 1–11 |
| Sizes rows "Agent dial" and "Dial TTL" | Sections 4 and 5 |
| A.4 `LogsSetLevelParams` and `SetLevelParams` | A.1, A.2 |
| A.8 `cssa.control.audit` | A.4 |
| A.11 `analyze_system_logs` | A.3 |

**Second delta re-check of 0046, the findings folded here** (2026-12-12).

| Finding | Disposition |
| :--- | :--- |
| P-3.1 `restore` cannot reach a producer | Owner ruling U8: `restore: true` on `cssa.logs.setLevel`; sections 7 and 9, A.2; V3, V9, V13 |
| P-3.2 "only the agent's tool may name several" excludes `mcpLogLevel` | Section 3 names both agent paths |
| P-4(b).1 `surface` a free claim and an enum | The collector assigns `surface`; the wire member is dropped; sections 1 and 10, A.1, A.4 |
| P-4(b).2 refusals with no code | 3004 for precedence refusals; 3005 for `WARN` and `ERROR` from any agent path; sections 5–7, A.5; V7, V9, V10, V11 |
| P-4(b).3 required audit members with no value | Presence rules per cause and outcome, `cause: restore`, `tool`; A.4; V18 |
| P-5.6 `magictools` unspelled; a server of that name; `update_config` contract; `RESTORE` and `restore` | `magictools` in sections 1, 3, A.1, A.3, and reserved (V5); `update_config` in section 6 and A.3; `RESTORE` in both tools |
| P-6 the dashboard may lower a level | Owner ruling U7: raise or restore, never quieter; section 4; V2 |
| Follow-ups 3, 5, 7, 8, 10 | Listed below, each with its disposition (owner ruling U9) |

**Fresh full review, folded** (review of 2026-12-12; rulings of 2026-12-13).
G1 and every should-fix finding is folded with the review's recommended fix,
except where an owner ruling decided otherwise. The notes G20–G30 are not
folded; they are listed under "Follow-ups for the next review".

| Finding | Disposition |
| :--- | :--- |
| G1 blocker: how a configured change is detected is undefined, and today's code contradicts section 2 | Section 2 "Detection": resolved-level comparison before and after each reload; `OnConfigReloaded` and `update_config` stop setting the `LevelVar`; the restart kept only for servers not yet cut over; the transient-empty filter replaced, a zero-byte read skipped (gap fill); grounding rows; V16, V25–V27 |
| G2 a dial can be quieter than the configured level | Dial floor is the louder of the two; sections 1, 2, 8, A.2; V13, V16 |
| G3 concurrent requests not serialised | Per-target lock, 3001 at the end of the lock wait; section 7; V28 |
| G4 producer error or other floor after the audit | `cause: producer_refused`, `priorAuditId`; section 9, A.1, A.3, A.4, A.5; V29 |
| G5 a configured change misses a session not live at that moment | Configured level sent first at every log-session open; failed configured relay re-sent; section 9; V24, V30 |
| G6 owner question: a refused configured change | Owner ruling U11: retried by the collector until audited; section 2, 10; V31 (re-resolving at each attempt is a gap fill) |
| G7 owner question: "all" means "those with a live log session" | Owner ruling U12: fleet-wide dial reaches later spawns; `unavailable` `not_cut_over`; gap fills: `deferred` for sleeping, unstarted or pre-session cut-over servers (recast to 0046's definition of cut over, row Q28 there, on 2026-12-13; section 3; for sleeping and unstarted servers replaced by owner ruling U16, 2026-12-13: last known state), and no relay with less than 60 s left (replaced by owner ruling U15, 2026-12-13: rounded up to 60 s); sections 1, 3, 7, 9; V6, V11, V12, V32; departures row |
| G8 landing order | Lands at 0046 section 14 step 3, today's `update_config` behaviour until then; section 6; "Relationships" |
| G9 owner question: pressure and the dial | Owner ruling U13: pressure wins while it lasts, `admissionFloor` reported (also in A.1 and A.3 results, a gap fill), `toSeverity` the dial floor; sections 1, 8, A.1–A.4; V13, V33; departures row |
| G10 three values never given | Sink write deadline 2 s, relay reply deadline 5 s closing the session, `retryAfterMs` 2000 ms; sections 9, 10; V34 |
| G11 the 3001 path | Withdrawn audit, `cause: abandoned`, outcome `busy`, `auditId?`; section 10, A.3, A.4; V35 |
| G12 A.4 member rules | `target` as requested and redacted, `targetState`, presence keyed on the cause of refusal, per-cause rules, 128-byte names; sections 3, A.1, A.3, A.4; V4, V18 |
| G13 resolving real config values; a wrong grounding fact | One resolution rule, `magictools` flags and default; grounding corrected and extended; section 1; V21, V26 |
| G14 where `levelChanges` goes; analysis failure | JSON envelope member; result, not error; `isError` rule; A.3; V36 |
| G15 two server selectors | `server_id` filters the analysis only, stated in the description; section 5, A.3; V6 |
| G16 order of checks | Section 7 "Order of checks"; V37 |
| G17 "up to an hour" understates renewal | Section 11 and Consequences: per dial, renewable without limit, each renewal audited |
| G18 owner question: per-server level | Owner ruling U14, re-ruled 2026-12-13 ("Fleet-wide wording"): one fleet-wide sub-server level, `mcpLogLevel`, else `logLevel`, else `INFO`; the per-entry `logLevel` stays unread; the same-day "honour the per-server level" answer is withdrawn; sections 1, 2; V21, V22; U7's carried text; rows V38–V40, which the withdrawn answer added (V39 open, V40 out of scope), are moot, removed and not reused |
| G19 0046's catalog lacks 0047's codes | A.5 and Context carry the 3001 and 3004 wording that 0046 A.5 mirrors |

**Delta check, folded** (2026-12-13). The first delta check of this record,
and the owner's two rulings on it:

| Finding | Disposition |
| :--- | :--- |
| E-4 (1) 0046's 3010 lacked two of this record's cases | 0046 A.5's 3010 now carries A.5's wording here for log-level control |
| E-4 (2), E-5 (4) false claim about 0046's Sizes table | 0046's Sizes table points to row V34 here; section 10 says so |
| E-5 (1), (2) the poll and SIGHUP decode viper's stale copy; the zero-byte check ran on another read | Section 2 "One read per reload", a change at the landing step; grounding corrected; V26 |
| E-5 (3) "as today" for the legacy restart | Section 2 states today's trigger and scope and the new ones; grounding; V27 |
| E-5 (5) "no target rule was evaluated" false for the sink-deadline 3001 | Section 10 separates the two 3001 cases |
| E-6 no relay with under 60 s left narrowed U12 | Owner ruling U15: rounded up to 60 s; section 9, A.4; V32 |
| 0046's question on how a server is known to be cut over | Owner ruling Q28 in 0046: observed, both sets sent; Context, sections 1, 2, 3; V4, V12, V27, V30, V32 |
| Follow-up 2 stale "until its fresh full review" | State-table preamble and Confirmation corrected |
| Follow-up 7 V38 missing from the G18 disposition | G18 disposition names V38–V40 |

**Open rows.**

None. The former row V39 (which entry carries a managed server's own
`logLevel`) is moot: the owner's re-ruling of 2026-12-13 (U14) keeps one
fleet-wide sub-server level and leaves the per-entry `logLevel` unread, so no
per-server level exists to place (row V22, `TestPerEntryLogLevelUnread`). The
same re-ruling removed row V40.

**Follow-ups** from 0046's second delta re-check, and one found in the
split. The owner ruled on 2026-12-12, "Fold gap fills now" (row U9): a
follow-up that fills a gap without departing from 0038,
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md) or an owner
ruling is a decided row, and any other is an open row.

1. Re-check follow-up 3: 0046's departures row for the dial and its K5
   disposition named only `analyze_system_logs` as the agent path.
   **Folded** as text, 2026-12-12: 0046's departures row points here, its
   K5 disposition names both paths, and this record's departures table
   names both, as Q20 ruled. Every passage of both records that names
   `analyze_system_logs` was read again: each that describes the agent's
   dial path names both paths or points to sections 5 and 6, except Q18's
   own ruling text (the rulings list, row U5, and 0046's ruling summary),
   which Q20 (row U6) extends. No row: it changes no behaviour.
2. Re-check follow-up 5: whether the collector's dial table survives an
   in-process collector restart (0046 row D5). **Folded:** row V20;
   section 8.
3. Re-check follow-up 7: whether a stalled fleet-log sink delays the relay,
   refuses the dial, or neither, given that the audit is written before the
   relay and 0046's sinks never block. **Ruled**, row V23 and owner ruling
   U10: the collector waits for the audit up to the sink's write deadline,
   then refuses with 3001 `busy`; the audit is never skipped, so Q15's
   durable copy holds.
4. Re-check follow-up 8: `GetMCPLogLevel` falls back to `logLevel` when
   `mcpLogLevel` is empty. **Folded:** row V21; sections 1 and 2. The
   fallback stays, as MagicTools reads it today.
5. Re-check follow-up 10: `IDEServerEntry`'s per-server `logLevel`, which
   no runtime code reads. **Folded:** row V22; section 1. Per-server
   configured levels did not exist; honouring that member needed an
   amendment. Answered "honour" on 2026-12-13, then **re-ruled** the same
   day by owner ruling U14 ("Fleet-wide wording"): the member stays unread
   and the level is fleet-wide (rows V21, V22).
6. Found in the split: when the relay of an audited dial fails, whether a
   second audit records the failure. **Ruled**, row V24 and owner ruling
   U10: a second audit `cause: relay_failed`, 3010 to the caller, and the
   dial dropped from the table.

**Follow-ups for the next review** (the full review's notes, and the delta
check's follow-ups not settled above, not folded).

* G20 — the `config` surface cannot tell a person from an agent with file-write access; state it in section 11 or as an assumption.
* G21 — state the annotation values for `analyze_system_logs` and name `update_config`'s description and `idempotentHint` changes.
* G22 — "declared from Go types as 0033 requires" against MagicTools' static JSON inventory.
* G23 — the restricted schema profile cannot express the hex pattern or the conditional presence rules of A.4.
* G24 — no surface can list the dials in force.
* G25 — dial ends at a collector process restart or graceful shutdown are not audited.
* G26 — the collector's end estimate should start when the producer's reply arrives.
* G27 — A.3 input edge cases: duplicate, empty or `*` names, list length, `RESTORE` with `ttlSeconds`, agent `reason` length, `ttlSeconds` type, lower-case level names.
* G28 — V5's treatment of a managed server named `magictools` added later through the registry watcher.
* G29 — latency and parallelism for many targets.
* G30 — the fate of an earlier agent dial when the relay of a dashboard dial that replaced it fails.
* Delta follow-up 1 — a half-written, non-empty config read with `mcpLogLevel` missing raises a spurious configured change and its reversal.
* Delta follow-up 3 — a per-target restore under a fleet-wide dial is undone by that target's next log-session open.
* Delta follow-up 4 — the outcome of an agent `RESTORE` for "all" on a `deferred` target.
* Delta follow-up 5 — whether a 3004 or 3005 refusal waits for its audit under a stalled sink, and which code the caller gets.
* Delta follow-up 6 — the 7 s lock wait against a holder's worst case (2 s + 5 s + 2 s), and a configured change holding the lock across U11 retries.
* Delta E-6 residue — a U11 retry after an A to B to A edit resolves to no change, and stops with nothing audited or relayed; unstated.
* Confirmation follow-up 4 (2026-12-13) — U12 does not point to its refinement by U16.

**Amendment 2026-12-15: record pass 2 (owner request; post-move
re-grounding).**

* **Trigger.** The owner's request and scope ruling of 2026-12-15, quoted in
  Context, after 0044's and 0046's record passes 2 of the same day.
* **Grounding.** Re-read at `f7aa23c`: of 21 citations, 20 held and one
  changed (the `consulted` label); none moved, because this record names no
  fleet path, module, tag or `go.mod`.
* **Changed, by section.** Frontmatter (`date`, `consulted`); Context (the
  2026-12-15 request); grounding (header); State table (preamble, rows
  Y1–Y3); Confirmation; Appendix A.3 (the 0033 note); More Information,
  "Landing" and this amendment.
* **Unchanged.** Every owner ruling U1–U16, every V row, Appendix A.1, A.2,
  A.4 and A.5.

**Move impact, closed.** The four places where the move touches this record:

| # | Assumption | Closed by |
| :--- | :--- | :--- |
| N1 | `consulted`: "this repository at 2f795ed" | Frontmatter and grounding header name `f7aa23c`; the old label kept as the first pass's |
| N2 | Everything lands with 0046's section 14 step 3 | "Landing" annotated: step 3 now waits for S4 and 0044's F5 through 0046's step 2; the fleet side ships earlier, in 0046's tag (Y3) |
| N3 | Tool inputs "declared from Go types as 0033 requires" | A.3 annotated: 0033's `presentation` package has its home named in this repository's `fleet/` by 0048 and is not built; follow-up G22 stands |
| N4 | The transport, control role, log channel, error catalog and pressure policy inherited from 0046 | Row Y1: each checked after 0046's pass 2, by section and row; one change, step 3's prerequisites |

**Amendment 2026-12-15: record pass 3 (owner rulings on 0044 and 0046;
missing-case review).**

Accepted by the owner on 2026-12-15 ("Accept all; draft PLANs
(Recommended)"). Its PLAN is to be written next; no code before the PLAN is
approved and the owner says `do phase N`.

* **Trigger.** The owner's rulings of 2026-12-15 on 0044's and 0046's open
  rows and on a missing-case review's items M1, M2 and M4, quoted in
  Context where they touch this record; the review's items M5 and M6
  decided under standing rules.
* **Changed.** Frontmatter `consulted`; Context (the rulings); State table
  (preamble; Y1 re-checked against 0046's pass 3; Y2's citation corrected
  to `inventory.go:512`; K3 and K4 added); Confirmation; "Landing"; this
  amendment and the outline.
* **Unchanged.** Every owner ruling U1–U16, every V row, Appendix A.
* **Dependencies.** 0046's Y10 amends L20 and Q28 so the last cutover falls
  outside 0046's PLAN; this record's "until the last cutover" rules stay in
  force through it (row Y1). Nothing else here depends on a row 0046's
  pass 3 changed.

**Phase outline the PLAN will take** (noted, not written: the PLAN follows
this record's and 0046's acceptance). Phase names are this record's own,
`LV0` to `LV3`, placed against 0046's `CS` phases and 0044's `P` phases.
*Record pass 3:* every phase follows K4 for hosts, and LV2 and LV3 follow K3:

1. **LV0**, with 0046's CS0 and beside 0044's P0: re-ground every cited line
   at the PLAN's HEAD; row Y1's read of 0046; whether 0050-REPORT's removal
   has landed (Y2).
2. **LV1**, inside 0046's CS3, so after 0044's PS and before 0046's tag
   (`fleet/v0.4.0` after 0044's P5 and its `fleet/v0.3.0`, or `fleet/v0.3.0`
   before it; 0046 row Y6): the A.1, A.2 and A.4 DTOs under 0046's golden
   test, and the producer's `cssa.logs.setLevel` handling. Rows V13, V14
   (producer half), V19, V33 (producer half), Y3.
3. **LV2**, inside 0046's CS5, after S4 (~~beside or after 0044's P6~~
   *record pass 3:* after the one S4 change that carries 0044's P6, and
   after 0046's CS4, 0046 K1; beside
   its P7; *record pass 4, 2026-12-15:* 0044's P7 was dropped on
   2026-12-15, 0044 row G2, so nothing of 0044 sits beside LV2; the owner's
   order in 0044's More Information governs): the collector's dial function and table, the per-target lock,
   the audit and its durability, the relay, configured-change detection and
   the legacy restart. Rows V1–V5, V10, V14–V35, V37; *record pass 3:* K3.
4. **LV3**, inside 0046's CS5: `analyze_system_logs`' `setLevel`,
   `update_config`'s level keys, and the dashboard dial over the control
   session. Rows V6–V9, V11, V12, V36, Y2.

~~Native runs of these tests ride 0046's CS6 and 0044's P8.~~ *Record pass
3 (K4):* native runs happen in each phase that adds `_windows.go` code,
before its push. Each phase's exit:
no blocker, every decided row it owns tested, every plant caught in a scratch
copy.

**PLAN.** A PLAN is not part of this record. It follows once this record and
0046 are accepted, starting with LV0.
