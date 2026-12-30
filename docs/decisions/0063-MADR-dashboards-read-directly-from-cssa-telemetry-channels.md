---
status: accepted
date: 2026-12-30
decision-makers: repository owner
consulted: "the owner's ruling and rationale of 2026-12-30 (both quoted in Context and Problem Statement); this repository at 0b8e7c0 (main), read through git grep, git show and git log -S; the Go sources of mcp-server-recall, mcp-server-magicdev and mcp-server-socratic-thinker searched for the telemetry ports; 0044-MADR rows U3 and I1; 0046-MADR sections 6, 7, 9, 11 and 14 and rows A1, A11, A13, A21, A22, A39, C1, I2, O2, O3, O4, S35, T4 and Y10; 0047-MADR section 4, Appendix A.1 and rows U2 and V1; 0053-MADR; 0062-MADR row RC16; record pass 2 (2026-12-30): the owner's ruling on O11 and the owner's orchestrator-mode direction (both quoted in Context and Problem Statement), 0046-MADR sections 6, 7, 9, 11 and 14 and rows L7, L13, Q10, Q23, Q24, Q28, Q29, S11 and W6, and `fleet/cssa` at 0b8e7c0 (collect, export, ingress and wire); record pass 3 (2026-12-30): the missing-case record review of 0062, 0053 and 0063 at 1237753 (cases C63-1 to C63-5 and open rows O1 to O10, O12 and O13) and the owner's rulings on it of 2026-12-30, with internal/client/snapshot_helpers.go:66-127 and health_monitor.go:573-601 and cmd/mcp-server-magictools/dashboard.go:53-79 at 1237753"
informed: "0044 (P6's dashboard steps), 0046 (CS4, CS5), 0047 (LV2, LV3), 0053 (S4), 0062 (RC16), 0025 (Phase 6), 0057 (D12, Q1)"
---

# Dashboards read directly from CSSA telemetry channels

## Context and Problem Statement

MagicTools has one dashboard, the `dash` command's terminal UI. It does not read CSSA. It polls a memory-mapped
file every 10 seconds and renders a JSON snapshot map that the health monitor builds from in-process counters and
from the business database. [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
already plans "the read API and the TUI dashboard on the engine" in its step 2 (CS4) and the deletion of the
UDP server, the mmap ring and the ring slog handler in its step 3 (CS5, row Y10). Its cutover text also keeps legacy
telemetry paths per server "only for servers not yet cut over".

The owner ruled on 2026-12-30, verbatim:

> "Also, dashboards are going to be entirely refactored to read directly from the cssa telemetry channels, both on
> magictools, and also on any mcp subserver when they adopt the extensions. Coding backwards compatibility for
> dashboards is not necessary."

The owner added the rationale and the scope the same day, verbatim:

> "Dashboards reading the telemetry cssa channel directly removes the need for udp ports and that entire network
> stack, making the codebases more canonical, cleaner, standards adherent, and removes the host port availability
> dependency. It also allows us to optimize the cssa protocol and leverage multiple channel technologies to provide a
> native channel for dashboards that could be optimized for open telemetry metrics delivery."

This record writes both down as decided rows, lists every dashboard data source and every piece of the dashboard
network stack at `0b8e7c0` with what it becomes, and leaves as open rows what the owner's words do not settle. It does
not re-decide 0046's engine, read API or credentials, 0044's U3, or 0047's dial. Where the native dashboard channel
may change 0046's wire, that is an open row here and a dated note there, not a change to 0046.

### Dashboard data sources at `0b8e7c0`

| Source | Where | Readers at `0b8e7c0` | Becomes |
| :--- | :--- | :--- | :--- |
| The `dash` command and its 10 s poll | `cmd/mcp-server-magictools/dashboard.go:18-34`, `:114-144` (poll at `:134`); tabs `:54-79`, `:201-221` | the operator | refactored: reads CSSA channels directly (DB1); which reads and views, O1 and O2 |
| The snapshot reader | `cmd/mcp-server-magictools/dashboard_reader.go:27-78` (`ReadDashboardSnapshot`: `telemetry.ring`, `telemetry.ReadState`, the `scores` parse, the last 500 log lines) | `dashboard.go:126` only | deleted (DB2) |
| The mmap ring: gauges and log records | `internal/telemetry/ringbuffer.go:33-47`, `:102` (`WriteGauges`), `:124` (`WriteRecord`), `:168` (`ReadState`); `ringbuffer_stub.go`; opened at `cmd/mcp-server-magictools/main.go:243` | the dashboard; also written by `interceptTier1Native`'s parked bulk text (`internal/handler/proxy_handlers.go:593-655`; 0046 section 14, "Cutover") and the dispatch span records (`proxy_dispatch_helpers.go:129-141`) | no longer a dashboard source (DB2); its deletion is 0046 CS5's, after 0044 P6 replaces the parked-text path; ordering O7 |
| The ring slog handler | `internal/telemetry/ringbuffer_handler.go:43-51`; wired at `internal/logging/logging.go:79`, `:90`, `:120` | the dashboard's Logging tab, through the ring | the Logging tab reads the CSSA log channel (DB4); the handler's deletion is 0046 CS5's (Y10) |
| The UDP snapshot broadcast | see "The dashboard network stack" below | no client found (see that table) | deleted (DB11) |
| The snapshot map | `internal/client/health_monitor.go:61-89` (tick), `:574-601` (`WriteSnapshot`); `internal/client/snapshot_helpers.go:66-85` (`buildBaseSnapshot`), `:365-375` (`persistSnapshot`); `telemetry.LatestSnapshot` (`internal/telemetry/ipc_metrics.go:84-86`) | the dashboard (ring), the UDP broadcast | not a dashboard contract (DB3); no adapter from its keys to CSSA |
| Badger history and trends | `internal/db/historical.go:14-21`, `:65` (`FlushMetricBucket`, the `telemetry:bucket:` and `telemetry:tool:` keys), `internal/db/badger.go:2552-2598` (`ComputeScoreBoard`, `ComputeTrending`, `ComputeDatabaseTrending`); read into `scores`, `scoring_factors`, `volatility_index` and `databases_history` | the dashboard (Tool Intelligence, Tool Analytics, Optimization and LLM tabs) | not a dashboard source (DB5; 0046 section 10, "No business database reads from rendering"); what replaces the deltas, O2 |
| In-process counters and trackers | `internal/telemetry` (`OptMetrics`, `ErrorTaxonomy`, `LifecycleEvents`, `IPCSessionCounters`, `SearchMetrics`, `StdioMux`, `Collisions`, `GlobalRouteTracker`, `GlobalToolTracker`, `RecentErrors`, spans) | the snapshot, and outside the dashboard `self_check`, `get_health_report`, `get_session_stats` and the hydrator's calibration (0056 D48) | the dashboard's read of them is replaced by a CSSA channel read (DB1); the counters themselves are 0046 O4's measurement inventory, not this record's (DB9) |
| The HFSC cards | `cmd/mcp-server-magictools/dashboard_views_ext.go:14-35`, `:63-65`, `:127`, `:147`, `:340`, `:360`; `dashboard_views_mid.go:27-32`; keys at `internal/client/snapshot_helpers.go:94-97`, `:272-280` | Optimization and System Backplane tabs | deleted by 0044 P6 (U3), with no interim or re-pointed card (DB6) |
| The legacy "CSSA" cards | `cssa_offload`, `cssa_sync`: `dashboard_views_mid.go:35-36`, `dashboard_views_ext.go:30-31`; keys at `snapshot_helpers.go:98-99`; the dead dispatcher at `internal/telemetry/telemetry.go:33-70` | the same tabs | deleted (0025 Phase 6, 0046 O2 and I2, I3); no compatibility (DB6) |
| The Recall card | `dashboard_views_mid.go:93-177`; `internal/client/snapshot_helpers.go:18-74` | Storage and Databases tab | deleted by 0062 (RC16), before S4 (DB6) |
| The view files | `dashboard_views.go`, `dashboard_views_mid.go`, `dashboard_views_ext.go`, `dashboard_views_new.go`, `dashboard_search_helpers.go`, `cmd/mcp-server-magictools/snapshot_helpers.go` | the dashboard | rewritten on CSSA reads; no view, tab name or layout is kept for compatibility (DB8); which views exist after, O2 |
| The `dash --find` flag | `dashboard.go:31-39` (`runDashboardSearch` prints two lines and searches nothing) | the operator | no compatibility (DB8); kept or dropped, O2 |
| The user guide | `docs/guides/dashboard-and-observability.md` ("Dashboard pages", "Telemetry and log paths", "Historical search limitation") | readers | rewritten with the refactor; docs follow the code (fleet ruling 2026-11-14) |

### The dashboard network stack at `0b8e7c0`

Every UDP listener, sender, port setting, port probe and port fallback in the root module. Each becomes "deleted"
(DB11). Search: `ListenUDP`, `ReadFromUDP`, `WriteToUDP`, `DialUDP`, `MCP_TELEMETRY_UDP_PORTS`, the port numbers,
`udpSrv`, `GlobalUDPServer` and `udp_telemetry` over the tree, records and `fleet/` excluded.

| Piece | Where | Becomes |
| :--- | :--- | :--- |
| Default ports, emission interval, datagram budget, the global | `internal/telemetry/udp_server.go:16-24` (`DefaultTelemetryPorts` 49166 to 49170, "serve listens, dashboard connects"; `EmissionInterval` 500 ms; `BudgetBytes` 8,192; `GlobalUDPServer`) | deleted |
| The server and its client table | `udp_server.go:27-49` (`udpClient`, `UDPServer` with `PacketsSent`, `PacketsDropped`, `ReconnectCount`; `clientStalenessThreshold` 30 s) | deleted |
| Listener and port probe | `udp_server.go:51-81` (`NewUDPServer`): binds `127.0.0.1` (`:58`) by `net.ListenUDP` (`:59`) on the first free port of the list (`:57-68`), warns per busy port (`:67`), and starts without emission when all are taken (`:70-73`) | deleted |
| Port setting and its fallback | `udp_server.go:155-187` (`GetTelemetryPorts`): reads `MCP_TELEMETRY_UDP_PORTS` (`:157`), lists and ranges, and falls back to the defaults on an empty or malformed value (`:159`, `:184`) | deleted; MagicTools reads no telemetry port setting |
| Receiver (pings in, `ACK` out) | `internal/telemetry/udp_server_helpers.go:9-33` (`runPingReceiver`, `ReadFromUDP` at `:12`, `ACK` at `:30-31`) | deleted |
| Sender (snapshot out every 500 ms) | `udp_server_helpers.go:35-90` (`runSnapshotBroadcaster`, `broadcastSnapshot`, `deliverPayload`, `WriteToUDP` at `:83`); `udp_server.go:128-153` (`trimPayload`) | deleted |
| Lifecycle | `udp_server.go:101-124` (`Start`, `Stop`); `cmd/mcp-server-magictools/main.go:83` (the `udpSrv` field), `:365-366` and `:1090-1091` (`Stop`), `:1142-1157` (start, "Phase 1") | deleted |
| Socket helpers used only by the server | `internal/telemetry/io_helpers.go:29-45` (`closeConnOrWarn`, `writeUDPOrWarn`) | deleted (the `cmd` package's own `closeConnOrWarn`, `cmd/mcp-server-magictools/io_helpers.go:88`, serves the proxy and stays) |
| The server's own counters on the dashboard | `internal/client/snapshot_helpers.go:353-362` (`attachUDPTelemetry`, the `udp_telemetry` key); `cmd/mcp-server-magictools/dashboard_views.go:155-161` ("Server Connected (udp:PORT)" on the Summary tab) | deleted |
| Tests | `internal/telemetry/udp_server_test.go`, `udp_server_stop_test.go` | deleted with the code they test |
| Docs | `docs/guides/testing-and-process-safety.md:421` names `UDPServer.Stop` as history of another record | reworded or kept as history by the PLAN; no user guide documents the ports or the variable |

**Who reads the UDP path (evidence for O11).** No consumer was found:

* The listener binds `127.0.0.1` only (`udp_server.go:58`), so no other host can reach it.
* No Go file in this repository at `0b8e7c0` sends to it or dials it. The dashboard reads the mmap ring
  (`dashboard_reader.go:28-29`), not UDP; the Summary tab only prints the bound port from the snapshot.
* `git log -S 'net.DialUDP' -- '*.go'` finds no commit: no Go UDP client of it was ever committed here. The only
  `DialUDP` in history was inside a committed binary that `368ac6a` (2026-09-24) removed.
* The Go sources of mcp-server-recall, mcp-server-magicdev and mcp-server-socratic-thinker do not name the ports
  49166 to 49170. Each runs its own UDP server and reads the same variable name, `MCP_TELEMETRY_UDP_PORTS`
  (recall `internal/telemetry/udp.go:192`, magicdev `internal/telemetry/udp_server.go:185`, socratic-thinker
  `internal/telemetry/payload.go:54`). A child of MagicTools inherits MagicTools' environment
  (`internal/client/lifecycle.go:714-718`), so one value of that variable reaches every such child: the port contention
  the owner's words remove.
* What this search cannot see: a client outside these repositories, such as a script on an owner's host.

**The CSSA transports, for contrast.** The fleet module's IPC listens on a Unix domain socket
(`fleet/internal/ipc/listen_unix.go:92`) or a Windows named pipe (`fleet/internal/ipc/listen_windows.go:79`). Neither
takes a host port.

**Not a dashboard source.** ~~`get_internal_logs` and `analyze_system_logs` read `logging.GlobalLogBuffer`, an MCP
tool surface that 0053 R9 and 0046 CS4 own.~~ *(Corrected 2026-12-30: `get_internal_logs` read
`logging.GlobalLogBuffer`, and `analyze_system_logs` tails the log file,
`internal/handler/diagnostic_handlers.go:188-203`. Both are MCP tool surfaces that 0053 owns: R18 and R29 move them
onto MagicTools' in-process CSSA engine in S4, and delete `GlobalLogBuffer`.)* The 0047 dashboard dial already speaks CSSA (`cssa.control.setLevel`
over a control session, 0047 section 4).

**Sub-servers.** No sub-server in the fleet has adopted HFSC or CSSA at `0b8e7c0`. Recall, Socratic Thinker and
MagicDev each run a dashboard of their own on their own UDP payload (0046 grounding, "Sibling telemetry"); their
adoption is their own record on their own timeline (0046 Q29). DuckDuckGo is held (0046 Y8) and has no dashboard
transport.

### Record pass 2, 2026-12-30: O11 ruled, and the orchestrator-mode direction

**O11.** The owner ruled on 2026-12-30, verbatim: "Confirmed, nothing relies on it (Recommended)". The question read:
the dashboard's UDP stack binds loopback only, and no client for it exists in MagicTools, its Go history, or the three
sibling servers, so nothing remote or headless appears to rely on it. Row O11 is decided below.

**The direction.** The owner wrote on 2026-12-30, verbatim:

> "In orchestrator mode sub servers connect to the cssa backplane and deliver their logs and metrics to magictools cssa
> channels so it can support aggregated dashboards and sub server dashboards in a single pane of glass and provide log
> observability across subservers. multi-channel cssa could then have a logs channel optimized for json logging, in
> addition to the telemetry channel optimized for OLTP/OTEL, or even 2 channels, 1 for OLTP, AND 1 for OTEL, to provide
> native streaming optimizations both protocols."

What the direction settles is recorded as decided rows DB13 to DB16. What it leaves open is rows O12 and O13, with dated
notes on O1, O2, O6, O8, O9 and O10.

**Reading "OLTP" and "OTEL".** "OLTP" is read as OTLP, the OpenTelemetry Protocol. OTLP is OpenTelemetry's own wire
protocol: OTel names the project, its data model and its SDKs, and OTLP is how OTel data travels. So "1 for OLTP, AND 1
for OTEL" does not name two protocols, and this record does not guess what each of the two channels would carry. Row
O12 puts the choice to the owner with concrete candidate splits.

**What 0046 already provides, and what is new.** Read at `0b8e7c0`. The backplane is 0046's collector, exporter,
discovery and sessions. They are built in the fleet module (CS2 and CS3) and not yet wired into MagicTools: no root Go
file imports `fleet/cssa`, and no spawn passes an `MCP_CSSA_*` variable (`git grep` over the root's `*.go` finds
`MCP_CSSA_ENDPOINT` only under `fleet/`). The wiring is 0046's CS4 and CS5.

| Direction | 0046 rows and sections | Code at `0b8e7c0` | Provided or new |
| :--- | :--- | :--- | :--- |
| In orchestrator mode, sub-servers connect to the backplane | section 7, "Activation" (`ORCHESTRATOR_ENABLED: "1"` and a provisioned credential), the per-spawn producer credential (Q1), the primary-only collector (Q24, A23); rows L15, Q23 and Q28 (the spawn variables); section 14 step 3 (CS5) | collector `fleet/cssa/collect/collect.go:173` (`New`), `:217` (`Start`); exporter `fleet/cssa/export/export.go:78` (`New`); discovery `fleet/cssa/collect/discover.go:41` (`writePointer`), `:102` (`Discover`) | provided by 0046. Each sub-server's adoption is its own record on its own timeline (0046 Q29) |
| They deliver metrics to MagicTools' channels | section 6, `cssa.export` on the `default` profile; section 9, per-source stores at the gateway; rows W6 and S35 | `fleet/cssa/ingress.go:37-72` (`source`: one managed server's catalog, its two channel rings at `:44`, windows, state and latest records) | provided |
| They deliver logs to MagicTools' channels | section 6, "Log channel" (Q10): a second connection on the `logs` profile; rows W6, W12, W16 and L13 | `fleet/cssa/wire/dto.go:20-21` (`ProfileDefault`, `ProfileLogs`); `fleet/cssa/wire/protocol.go:243` (a producer may offer either profile, a reader only `default`) | provided |
| Per-sub-server dashboards | section 11, standard panels for every adopted source and manifests scoped to their own source; section 14 step 3, "per-source stores" and "source dashboards"; snapshot freshness per source | `fleet/cssa/wire/dto.go:152-174` (`SnapshotGetParams.Sources`; `Freshness` with `live`, `stale`, `stopped`, `unavailable` and `not_adopted`) | provided as stores and reads; the view is new here (DB14; O2, O6) |
| Aggregated dashboards | section 7, the reader credential sees every source in its collector; row S11 (record pass 30): `cssa.series.read` with source `*` merges one descriptor's series across sources of one descriptor hash, and returns other hashes side by side with `notMerged` | `fleet/cssa/wire/dto.go:236-253` (`SeriesReadResult`, `Series.Sources`) | partly provided: one descriptor's series across sources. Not provided: a panel or manifest across sources (section 11: a manifest "cannot read another source"); new (DB14; O2, O6) |
| One pane of glass for both | none: 0046 names MagicTools' TUI as the first renderer (section 11) and "source dashboards" (step 3), not one view that holds the aggregate and each source | none | new (DB14) |
| Log observability across sub-servers | row L7: `analyze_system_logs` sees every source, `get_internal_logs` reads a named source or `*`; Q10's fleet view (V1); the single-writer fleet log file (Q10, L20) | `cssa.records.read` reads one source and one channel per call (`fleet/cssa/wire/dto.go:198-206`); no wire read merges sources' logs | provided for the MCP tools. On the dashboard it is new (DB15) |
| A logs channel separate from the telemetry channel | section 6, "Log channel" (Q10, report option C1): its own connection, session, reader goroutine, budget and ring per source; the log record maps one-to-one onto the OTLP Logs Data Model; row W6 | as above | the separation is provided (DB16). New: "optimised for JSON logging" (O13), a split of the telemetry channel (O12), and channel technologies beyond the socket and the pipe (O8) |

## Decision Drivers

* The owner's ruling of 2026-12-30, quoted above: one data plane for dashboards, and no compatibility code.
* The owner's rationale of 2026-12-30, quoted above: no UDP ports and no dashboard network stack, so no dependency on
  free host ports (today `NewUDPServer` probes five fixed ports and runs without emission when all are taken, and three
  sibling servers read the same port variable); code that is more canonical, cleaner and standards-adherent.
* The owner's scope of 2026-12-30: a native dashboard channel in CSSA, which may use more than one channel technology,
  and a CSSA protocol that may be optimised for it, possibly for OpenTelemetry metrics delivery.
* 0046 already decided the plane: section 9 (readers: `query.NewReader` in process; `cssa.snapshot.get`,
  `cssa.records.read` and `cssa.series.read` out of process with the reader credential), section 11 (manifests,
  standard panels, explicit stale, partial, unavailable and "not adopted" badges; "absent data is never a green zero")
  and section 7 ("Never a fallback" to UDP).
* *Record pass 2, 2026-12-30:* the owner's orchestrator-mode direction, quoted above: sub-servers deliver logs and
  metrics to MagicTools' CSSA channels; aggregated and per-sub-server dashboards in one pane of glass; log observability
  across sub-servers; a multi-channel CSSA with a logs channel optimised for JSON logging beside telemetry.
* 0044 U3 already removes the HFSC cards at P6 and leaves the dashboard without an HFSC figure until CS4.
* Several records edit the same dashboard files in sequence (0025 Phase 6, 0062, P6 in S4, CS4, LV3). A refactor that
  replaces those files changes what each later phase rebases onto.
* Do not invent what the ruling leaves open.

## Considered Options

* Refactor every dashboard to read CSSA channels directly, with no compatibility for old sources, views or config
* Refactor, but keep the mmap or UDP reader as a fallback while the collector is unavailable
* Keep the snapshot map as the dashboard contract and feed it from CSSA through an adapter

## Decision Outcome

Chosen option: "Refactor every dashboard to read CSSA channels directly, with no compatibility for old sources, views
or config", because it is the owner's ruling, and because 0046 already forbids the fallback the second option needs
(section 7, "Never a fallback") and the business-database reads the third option keeps (section 10).

**Status: ~~`proposed`~~ `accepted` (record pass 3, 2026-12-30).** The ruling itself is decided, and its rows below are recorded as the owner's. The record stays
`proposed` because rows O1 to O11 are open, and the record-writing rule this repository follows says a record with an
open row is `proposed`. It moves to `accepted` when the owner rules the open rows. Note, 2026-12-30: the open rows go
to the owner in one prompt. No PLAN is written until they are ruled: a PLAN's tests map one-to-one to decided rows.
*Record pass 2, 2026-12-30:* O11 is decided (owner ruling, "Confirmed, nothing relies on it (Recommended)"). The
owner's orchestrator-mode direction adds decided rows DB13 to DB16 and open rows O12 and O13, and narrows O1, O2, O6,
O8, O9 and O10 (dated notes on each). The open rows are now O1 to O10, O12 and O13; the status stays `proposed`.
*Record pass 3, 2026-12-30:* the owner ruled O1 to O10, O12 and O13 and the record review's five cases C63-1 to C63-5
(rows DB17 to DB21). No row is open, so the record is `accepted`. Its PLAN is not written yet: one is needed before
any build, with one test per decided row (see "Record pass 3" in More Information). The OTLP/protobuf channels (O12)
also need a MADR of their own naming the protobuf dependency before any code imports it.

What this record decides:

* MagicTools' dashboard reads CSSA telemetry channels directly. It reads no mmap ring, no UDP datagram, no snapshot
  map, no business database and no in-process counter.
* A sub-server's dashboard, when that server adopts the fleet extensions (HFSC or CSSA), reads CSSA channels directly
  in the same way. Its legacy dashboard transport is not kept beside it.
* The UDP dashboard stack is deleted whole: listener, receiver, sender, port list, port probe, port fallback,
  `MCP_TELEMETRY_UDP_PORTS`, its counters and its tests. Nothing that takes a host port replaces it.
* The direction is a native dashboard channel in CSSA, which may use more than one channel technology, with the CSSA
  protocol free to be optimised for it. Its technologies, wire shape and protocol versioning are open (O8 to O10).
* No compatibility is built for an existing dashboard data source, view, tab name, layout, flag or configuration.
  Nothing translates the snapshot map's keys to CSSA, and nothing falls back to a legacy source.
* Where a step of another record keeps, re-points or migrates an old dashboard path, it reads "no backwards
  compatibility" (dated notes in 0044, 0046, 0047 and 0053).
* *Record pass 2, 2026-12-30 (owner direction, verbatim in Context):* in orchestrator mode, sub-servers connect to the
  CSSA backplane and deliver their logs and metrics to MagicTools' CSSA channels (DB13). MagicTools offers aggregated
  dashboards and per-sub-server dashboards in one pane of glass (DB14), and log observability across sub-servers (DB15).
  CSSA is multi-channel, with at least a logs channel optimised for JSON logging, separate from the telemetry channel
  (DB16). How the telemetry channel splits, and the logs channel's JSON shape, are open (O12, O13).
* *Record pass 2, 2026-12-30 (owner ruling on O11):* no replacement is built for a remote or headless use of the UDP
  path; the stack is deleted whole (DB11, O11).
* *Record pass 3, 2026-12-30 (owner rulings on O1 to O10, O12, O13 and C63-1 to C63-5, verbatim in the rows):* every
  MCP server keeps its own dashboard, standalone or in orchestrator mode, and MagicTools' pane also shows its
  sub-servers' data (O6). MagicTools' dashboard rebuilds today's ten tabs on CSSA reads (O2), in its own phase after
  CSSA CS4 (O7). The `dash` process reads over one out-of-process reader session, driven by subscriptions, merging logs
  across sources itself (O1, O3), in CSSA's DTOs (O9), with explicit availability badges and no fallback (O4, C63-1),
  holding the reader credential always and the control credential only while the 0047 dial is in use (O5). CSSA
  stays `cssa/1` and gains one OTLP/protobuf channel per signal as new profiles, over the existing socket and pipe;
  the logs channel keeps CSSA's log records (O8, O10, O12, O13). The old `telemetry.ring` file is deleted once at boot
  (C63-2), the Badger metric-history writer and its trend helpers go with DB5 (C63-3), the dashboard tests use
  injected seams (C63-4), and DB11's UDP removal covers MagicTools only (C63-5).
* *Record pass 3:* the owner's direction stands, verbatim as quoted above: dashboards read CSSA channels directly; no
  UDP; no backwards compatibility.

### State table

Tests for decided rows are named here and written by the PLAN, which follows the open rows' rulings.

| ID | Input or state | Outcome | Test |
| :--- | :--- | :--- | :--- |
| DB1 | MagicTools' `dash` dashboard, every tab | decided (owner ruling, 2026-12-30, verbatim above) — refactored to read CSSA telemetry channels directly; it imports no `internal/telemetry` and no `internal/db` package | `TestDashboardReadsOnlyCSSA`: a static scan of the dashboard's files allows no import of `internal/telemetry` or `internal/db`. Plant: a dashboard file calling `telemetry.ReadState` fails |
| DB2 | The mmap ring reader, the UDP broadcast and any other pre-CSSA dashboard transport | decided (the same ruling) — none is a dashboard source; none is kept as a fallback when the collector cannot be read (0046 section 7, "Never a fallback") | `TestDashboardReadsOnlyCSSA`; `TestDashboardNoLegacyFallback`: with the collector unreachable, the dashboard opens no file under the cache directory's `telemetry.ring` and no UDP socket. Plant: a fallback read of `telemetry.ring` on a failed CSSA read fails |
| DB3 | The snapshot map built by `WriteSnapshot` | decided (the same ruling) — not a dashboard contract; no adapter maps its keys to CSSA records | `TestDashboardReadsOnlyCSSA`. Plant: a dashboard file reading `telemetry.LatestSnapshot` fails |
| DB4 | The Logging tab | decided (the same ruling) — reads the CSSA log channel; it does not read the ring slog handler's records | `TestDashboardLogsFromCSSA`: a record written through `logs.Handler` in a test engine reaches the tab's model. Plant: the tab reading the ring fails `TestDashboardReadsOnlyCSSA` |
| DB5 | Badger history (`telemetry:bucket:`, `telemetry:tool:`) and the trend and score-board helpers | decided (the same ruling; 0046 section 10) — the dashboard reads none of them | `TestDashboardReadsOnlyCSSA` (no `internal/db` import) |
| DB6 | Cards that 0044 P6 (HFSC), 0025 Phase 6 (`cssa_sync`) and 0062 (Recall) remove | decided (the same ruling) — removed with no interim card, re-pointed counter or placeholder; HFSC figures reach a dashboard only as CSSA `artifact.transfer.*` reads (0046 T4) | 0044's `TestHFSCLegacyCountersRemoved` and `TestDashboardHFSCKeysProduced`, 0046's `TestDashboardCSSAKeysProduced`, 0062's `TestRenderDatabasesShowsOrchestratorOnly`, on the trees those records land on; after DB1 lands, `TestDashboardReadsOnlyCSSA` |
| DB7 | A sub-server that adopts HFSC or CSSA and has a dashboard | decided (the same ruling) — its dashboard reads CSSA channels directly; its legacy dashboard transport (for example a UDP payload) is not kept beside it | that server's own record, in its own repository (0046 Q29); not tested here |
| DB8 | Existing views, tab names, layout, the `dash --find` flag, the guide's page list | decided (the same ruling) — no compatibility: none is kept, aliased or migrated because it existed | none: an absence of compatibility code has no test of its own; which views exist is O2's |
| DB9 | Readers that are not dashboards (`self_check`, `get_health_report`, `get_session_stats`, the hydrator's calibration, 0057's snapshot `learning` key) | out of scope — the ruling covers dashboards; these readers' sources are mapped by 0046 O4's measurement inventory, and 0057 D12 and D17 add no dashboard panel | none |
| DB10 | The 0047 dashboard dial | out of scope — already CSSA (`cssa.control.setLevel` over the control session, 0047 section 4); it moves into the refactored dashboard unchanged | 0047's own tests |
| DB11 | The UDP dashboard stack (every piece in "The dashboard network stack"), and with it the dependency on free host ports | decided (owner rationale, 2026-12-30, verbatim above: "removes the need for udp ports and that entire network stack") — deleted; MagicTools binds no UDP socket, reads no `MCP_TELEMETRY_UDP_PORTS`, and no dashboard transport takes a host port | `TestNoDashboardNetworkStack`: a scan of the root module's Go files (`fleet/` and `internal/forks` excluded) finds no `net.ListenUDP`, `ReadFromUDP`, `WriteToUDP`, `DialUDP` or `MCP_TELEMETRY_UDP_PORTS`. Plants: a `net.ListenUDP` call restored in `internal/telemetry`; the variable read restored. Each fails |
| DB12 | The dashboard's transport into CSSA | decided as direction (owner scope, 2026-12-30, verbatim above) — a native dashboard channel in CSSA, which may use more than one channel technology; the CSSA protocol may be optimised for it, possibly for OpenTelemetry metrics delivery. *Record pass 3, 2026-12-30:* made concrete by O1, O3, O8, O9, O10 and O12: the dashboard reads over a `cssa/1` reader session on the existing socket or pipe, in CSSA's DTOs, driven by `cssa.subscribe`; producers' metrics and traces arrive on their own OTLP/protobuf profiles | ~~none until O8 to O10 are ruled~~ *(record pass 3:)* the tests of O1, O3, O8, O9, O10 and O12 |
| DB13 | In orchestrator mode, a sub-server that has adopted CSSA: how its logs and metrics reach MagicTools (record pass 2) | decided (owner direction, 2026-12-30, verbatim in Context) — it connects to the CSSA backplane of the primary MagicTools instance and delivers its metrics and its logs to MagicTools' CSSA channels. 0046 already provides this: section 7's activation and per-spawn credential, the `default` and `logs` profiles (section 6, Q10), the gateway's per-source stores (section 9), the primary-only collector (Q24, A23). No new mechanism is decided here; each sub-server's adoption stays its own record (0046 Q29), and a secondary instance's children stay outside the fleet view (A23) | 0046's `TestSpawnLogSignal` (L15) and `TestSubServerLogsOverLogChannel` (L13) at CS5; each adopter's own record for its side. No test of its own here |
| DB14 | The views MagicTools offers over the sources its collector holds (record pass 2) | decided (owner direction, 2026-12-30) — aggregated dashboards across sub-servers and per-sub-server dashboards, in one pane of glass: one MagicTools dashboard holds both. 0046 provides the per-source stores, the standard panels and per-source manifests (section 11), and one descriptor's series across sources (S11's `*` read); a panel or manifest across sources and the one-pane view are new. Which views, panels and aggregates exist is O2's; how a sub-server's own dashboard relates to it is O6's | `TestDashboardFleetAndSourceViews`, written by the PLAN after O2 and O6: with two test sources in a test collector, one dashboard process shows an aggregate view and a view of each source. Plant: a dashboard that reads only MagicTools' own source fails |
| DB15 | Logs from several sub-servers, on the dashboard (record pass 2) | decided (owner direction, 2026-12-30) — the dashboard gives log observability across sub-servers: it reads each source's `logs` ring, and every rendered record names its managed server (the collector's stamp, 0046 W12). 0046 provides this for the MCP tools (L7, Q10's fleet view); on the dashboard it is new. The wire reads one source and one channel per `cssa.records.read` (`fleet/cssa/wire/dto.go:198-206`); whether a merged cross-source log read is added is O1's and O10's | `TestDashboardLogsAcrossSources`, written by the PLAN: records appended by two test sources both reach the dashboard's log view, each naming its source. Plant: a log view that reads one source only fails |
| DB16 | CSSA's channels (record pass 2) | decided (owner direction, 2026-12-30) — CSSA is multi-channel, with at least a logs channel optimised for JSON logging, separate from the telemetry channel. The separation already exists: 0046 section 6's log channel is its own connection, session, reader goroutine, budget and ring per source (Q10, W6). New: what "optimised for JSON logging" means (O13), whether the telemetry channel splits (O12), and the technology of each channel (O8) | 0046's `TestLogProfileSeparateSession` (W6) for the separation; the optimisation's tests follow O13 |
| O1 | Which CSSA channels and reads the `dash` process uses: in process (`query.NewReader`) or out of process (`cssa.snapshot.get`, `cssa.records.read`, `cssa.series.read`, `cssa.subscribe`) with the reader credential found through `current.json` (0046 A22). *Record pass 2, 2026-12-30 (DB13 to DB15), narrowed:* sub-servers' records live in the primary's collector stores (0046 section 9), and `query.NewReader` reaches only the engine in its own process, so the `dash` process reads them out of process, over a reader session or the native channel (O8). Still open: which reads, and whether a merged cross-source log read is added (DB15) | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Reader session, merged in dash (Recommended)") — the `dash` process reads out of process over one reader session, with the reader credential found through `current.json` (0046 A22): `cssa.snapshot.get`, `cssa.series.read` (S11's `*` read) and `cssa.records.read` once per source, and it merges the sources' log records itself, ordered by collector time. No wire change: no server-side merged log read is added | `TestDashboardLogsAcrossSources` (DB15), amended: records appended by two test sources reach the log view in collector-time order, each naming its source. `TestDashboardReadsOverReaderSession`: against a test collector, every read the dashboard makes is one of the three methods above on one reader session, and no dashboard file imports `fleet/cssa/query`. Plants: a merge that lists one source's records before the other's; a dashboard file calling `query.NewReader`. Each fails its test |
| O2 | Which views exist after the refactor: 0046's standard panels and manifests (section 11) against today's ten tabs; how each of today's snapshot fields maps to a descriptor or is retired for the dashboard (0046 O4); whether the 30 m and 4 h deltas and `dash --find` survive. *Record pass 2, 2026-12-30 (DB14, DB15), narrowed:* the views include an aggregate across sub-servers, a view of each sub-server and a log view across them, in one pane. Still open: which panels; how an aggregate is defined beyond S11's one-descriptor `*` read (0046 section 11 has no manifest across sources); and what becomes of today's ten tabs | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Rebuild today's ten tabs on CSSA", not the recommended option) — the dashboard keeps today's ten tabs (Summary, Fleet & Transport, Optimization, Tool Intelligence, Tool Analytics, System Backplane, Storage & Databases, LLM Backplane, Distributed Tracing, Logging; `cmd/mcp-server-magictools/dashboard.go:53-79`), rebuilt on CSSA reads, each showing the aggregate and each source (DB14). Every snapshot field a tab renders today is mapped to a CSSA descriptor (0046 O4) before its tab is rebuilt, and the 30 m and 4 h deltas come from `cssa.series.read` windows, not from Badger (DB19). The fields are listed as work under "Snapshot fields to map" below, and 0046's instrument work (O4) is a dependency: a field whose instrument does not exist yet shows 0046's unavailable or "not adopted" badge, never a zero (0046 section 11). DB8 holds for what is not a tab: `dash --find` (a stub that searches nothing, `dashboard.go:31-39`) is not rebuilt, because the ruling names the tabs and a working search would be a new feature. Cards already removed (DB6) are not rebuilt | `TestDashboardTenTabs`: with a test collector holding two sources, each of the ten tabs renders from CSSA DTOs, with the aggregate and a per-source view. `TestDashboardFieldMapComplete`: every entry of the field map names a descriptor the test collector's catalog holds. `TestDashboardDeltasFromSeriesWindows`: the 30 m and 4 h deltas are computed from injected series windows. Plants: a tab left on a snapshot key; a field-map entry whose descriptor is absent from the catalog; a delta computed from the last two points only. Each fails its test |
| O3 | Refresh and backpressure: a poll interval or a subscription; the reader session cap (0046 A11, 8 per credential) and an idle reader's close (A39) against a dashboard left open | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Subscription-driven (Recommended)") — one reader session per `dash` process (0046 A11 caps a credential at 8); the dashboard subscribes with `cssa.subscribe` and, on each `cssa.changed` (`fleet/cssa/wire/dto.go:35-37`), runs only the reads that change names; after an idle close (0046 A39) or any session loss it reconnects and resubscribes, with backoff | `TestDashboardRefreshOnChanged`: an injected `cssa.changed` for one source triggers that source's read and no other. `TestDashboardReconnectsAfterIdleClose`: after the test collector closes the session `idle`, the dashboard opens one new session and resubscribes. Plants: a refresh that re-reads every source on any change; the reconnect removed. Each fails its test |
| O4 | What the dashboard shows when the collector is down, not yet started, on a secondary instance (0046 A23), or in stdio mode with no collector; 0046 A13 decides only that a dead pointer reads as "collector unavailable" | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Explicit badges, no fallback (Recommended)") — the dashboard shows an explicit badge and no figure for each state: "collector unavailable" for a dead pointer (0046 A13); not started; a secondary instance, which shows the primary's collector through `current.json`; stdio mode with no collector; and permission denied (DB17). It keeps rediscovering with backoff and reads no legacy source (DB2) | `TestDashboardAvailabilityBadges`: one leg per state, each through the injected dialer (DB20); each renders its badge and no figure, and a later successful dial renders figures. Plants: the unavailable state rendered as zeros; rediscovery stopped after the first failure. Each fails its test |
| O5 | Access and redaction: which credential the dashboard holds (reader only, or reader and control for 0047's dial), and what log and span text it may render (redaction, `intent_context`, 0046 section 11's escaping) | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, on O5 and C63-1 together, verbatim: "Reader always, control when needed; badge (Recommended)") — the dashboard holds the reader credential for its whole life, and the control credential only while the 0047 dial is in use (0047 U2). It renders log and span text through 0046 section 11's escaping, never renders `intent_context` or argument payloads, and relies on redaction at the producer. The refused connection is DB17 | `TestDashboardCredentials`: the control credential is acquired at the dial's first use and released after it, and is not held otherwise. `TestDashboardEscapesAndOmits`: a log body with terminal escape sequences renders escaped, and a record's `intent_context` and argument payload do not appear. Plants: the control credential acquired at start; `intent_context` rendered. Each fails its test |
| O6 | The sub-server adoption path: whether an adopted sub-server's dashboard is its own process on its own local engine, a per-source view in MagicTools' dashboard through the collector, or both; and its manifests. *Record pass 2, 2026-12-30 (DB14), answered in part:* in orchestrator mode, an adopted sub-server has a per-source view in MagicTools' dashboard through the collector. Still open: whether it also keeps a dashboard of its own, on its own local engine, when it runs standalone (0046 section 7: local CSSA is enabled by the server's own configuration) or beside MagicTools; and its manifests | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, the owner's words verbatim: "all mcp servers whether standalone or in orchestrator mode keep their own dashboards.") — every MCP server keeps its own dashboard, standalone and in orchestrator mode, and in orchestrator mode MagicTools' pane also shows that server's data as a source (DB14). A sub-server's own dashboard, what it reads in each mode, and its manifests are that server's own record on its own timeline (0046 Q29; DB7). Cost accepted: two views of a sub-server's data in orchestrator mode, and their reader sessions | MagicTools' side: DB14's `TestDashboardFleetAndSourceViews`. A sub-server's side: its own record. No test of its own here |
| O7 | Ordering against 0046 CS4 and CS5, 0047 LV2 and LV3, 0044 P6 inside S4, 0025 Phase 6 and 0062: in which phase the dashboard is rewritten, and so what each earlier phase's dashboard edits and tests are worth | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Own phase after CSSA CS4 (Recommended)") — the dashboard is rewritten in a phase of its own after 0046's CS4, together with DB11's UDP deletion. Earlier phases (0025 Phase 6, 0062 RC16, 0044 P6's U3 inside S4, 0047 LV3) make only their deletions to today's views, and their view tests are marked short-lived in their PLANs | none of its own: the PLAN's phase order, with CS4 on `main` as its prerequisite |
| O8 | Which channel technologies the native dashboard channel uses, per platform: the existing Unix domain socket and Windows named pipe of `fleet/internal/ipc`, shared memory, or another; one or several. *Record pass 2, 2026-12-30 (DB16, O12), widened:* the question is asked per channel: the logs channel, each telemetry channel O12 settles, and the dashboard's read channel may each use a different technology | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Existing socket/pipe for all (Recommended)") — every CSSA channel (`default`, `logs`, the per-signal channels of O12, and the dashboard's reader session) uses `fleet/internal/ipc`'s Unix domain socket or Windows named pipe (`listen_unix.go:92`, `listen_windows.go:79`). Shared memory waits for a measured need, under a record of its own | the O10 and O12 tests run over `fleet/internal/ipc`. `TestNoSharedMemoryChannel`: no Go file under `fleet/cssa` maps memory. Plant: a `syscall.Mmap` call added under `fleet/cssa` fails it |
| O9 | The native dashboard channel's wire shape: OpenTelemetry-native (the OTLP metrics data model) or CSSA's own DTOs (0046 Appendix A.4) mapped to OpenTelemetry. *Record pass 2, 2026-12-30 (O12), narrowed:* the owner's direction points the telemetry channel, on the producer side, at OTLP and OpenTelemetry. O9 is ruled with O12: if O12 chooses OTLP encodings for ingest, O9 still decides whether the dashboard reads that shape or CSSA's DTOs. CSSA's dashboard state, catalog and manifests have no OTLP counterpart (0046 Decision Outcome), so some CSSA-shaped read remains under either answer | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "CSSA DTOs (Recommended)") — every dashboard read uses 0046 Appendix A.4's DTOs, and metric points carry OpenTelemetry metric semantics (name, unit, temporality) in the DTO fields. O12's OTLP/protobuf ingest is decoded at the collector into its stores; the dashboard never decodes OTLP | `TestDashboardReadsOnlyCSSA`, extended: no dashboard file imports an OTLP or protobuf package. `TestDashboardMetricSemantics`: a series read from the test collector renders with its unit and temporality. Plants: a dashboard file importing an OTLP package; the unit dropped. Each fails its test |
| O10 | How far "optimise the CSSA protocol" goes: a new protocol version beside or after `cssa/1` (0046 section 6, row A1's labels), or additive within `cssa/1` (a new profile or methods). *Record pass 2, 2026-12-30 (DB16, O12), widened:* each new channel is either a new profile in `cssa/1` (today `default` and `logs`, one live session per credential and profile, 0046 A.9 and W6) or a protocol of its own. An OTLP channel speaking OTLP's own transports (OTLP/gRPC or OTLP/HTTP) is not JSON-RPC and not `cssa/1`, so it would need its own authentication and source binding against 0046 section 7 and row A1, or OTLP payloads carried inside a `cssa/1` profile | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Add within cssa/1 (Recommended)") — each new channel is a new profile negotiated in `cssa.hello`, with one live session per credential and profile (0046 A.9, W6), reusing 0046 section 7's authentication and source binding. No protocol version bump. 0046 gets a dated note | `TestHelloNegotiatesSignalProfiles`, in `fleet/cssa` under 0046's PLAN by its dated note: the metrics and traces profiles are accepted in `cssa.hello` under `cssa/1`, a second live session for one credential and profile is refused, and a session bound to one source cannot write another's. Plants: a profile accepted with no credential check; two live sessions allowed. Each fails it |
| O11 | What replaces a remote or headless dashboard use of the UDP path, if one exists. Evidence (see "Who reads the UDP path"): the listener is loopback-only, and no client was found in this repository, its Go history, or three sibling servers' sources; a client outside them cannot be ruled out by search | ~~**open** (the owner confirms whether any such client exists)~~ *Record pass 2:* decided (owner ruling, 2026-12-30, verbatim: "Confirmed, nothing relies on it (Recommended)") — nothing remote or headless relies on the UDP path, so no replacement is built for one; the stack is deleted whole (DB11) | DB11's `TestNoDashboardNetworkStack`; no test of its own |
| O12 | The telemetry channel split (record pass 2). The owner wrote "the telemetry channel optimized for OLTP/OTEL, or even 2 channels, 1 for OLTP, AND 1 for OTEL". OTLP is OpenTelemetry's own protocol, so "OTLP" and "OTel" do not name two protocols, and the owner is asked what a second channel would carry. Candidates: (a) one telemetry channel carrying OpenTelemetry data in one OTLP encoding; (b) two channels, OTLP/protobuf for throughput and OTLP/JSON for readable, schema-checked traffic; (c) two channels, OTLP for ordinary traffic and OTel Arrow (the OpenTelemetry project's columnar protocol for high-volume streams) for high-volume streaming; (d) metrics and traces on separate channels, each OTLP. Facts that bear on every candidate: today's `default` channel also carries events, state, the catalog and manifests (`fleet/cssa/wire/dto.go:203`; 0046 section 6), which OTLP does not define, so some CSSA channel stays beside any OTLP channel; OTLP/protobuf and OTel Arrow need protobuf (and, for Arrow, Apache Arrow) libraries that the fleet module does not require, and each needs a MADR naming it; 0046 section 1 put an OTLP exporter out of scope as "a later record", and its Option B (the full OpenTelemetry SDK, OTLP and Collector) lost on dependency and operations footprint | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "One channel per signal, OTLP/protobuf (Recommended)") — metrics and traces each get a channel of their own, each carrying OTLP/protobuf (OTLP's `ExportMetricsServiceRequest` and `ExportTraceServiceRequest`), mirroring the logs channel's separation (its own session, budget and ring; 0046 Q10, W6), so a trace burst cannot starve metrics. The `default` channel stays for state, catalog and manifests, which OTLP does not define (`fleet/cssa/wire/dto.go:203`); the logs channel is O13's. Each new channel is a `cssa/1` profile (O10). The protobuf library is a new dependency of the fleet module and needs a MADR of its own naming it before any code imports it (this repository's "Dependencies" rule): a follow-up record. 0046 gets a dated note | written after the dependency MADR. `TestMetricsChannelOTLPProtobuf` and `TestTracesChannelOTLPProtobuf`: a request in OTLP/protobuf on each profile reaches the collector's stores. `TestTraceBurstDoesNotStarveMetrics`: with the traces channel's budget exhausted, metrics still land. Plants: metrics accepted on the traces profile; one budget shared by both. Each fails its test |
| O13 | The logs channel's JSON shape, "optimized for json logging" (record pass 2). Candidates: (a) the OpenTelemetry Logs Data Model in the OTLP/JSON encoding (`resourceLogs`, `scopeLogs`, `logRecords`); (b) CSSA's existing log records, `cssa.logs.append` batches of 0046 Appendix A.2's `log` record, which already map one-to-one onto the OTLP Logs Data Model, with a per-batch `scopes` table and the resource stamped by the collector (0046 section 6, W12); (c) another, such as one JSON object per line in the shape of Go's `slog` JSON handler. Also open: what "optimised" changes beyond today's batching (256 records, 64 KiB or 200 ms, 0046 section 9) | ~~**open**~~ *Record pass 3:* decided (owner ruling, 2026-12-30, verbatim: "Keep CSSA's log records (Recommended)") — the logs channel keeps `cssa.logs.append` batches of 0046 Appendix A.2's `log` record, which map one-to-one onto the OpenTelemetry Logs Data Model, with the per-batch `scopes` table and the collector-stamped resource (W12). "Optimised for JSON logging" means a structured JSON `body` and attributes pass through without re-encoding. No new dependency; 0046 gets a dated note | `TestLogBodyPassedThrough`: a structured JSON body and attributes appended by a test producer are read back byte for byte. Plant: the body re-marshalled on ingest, which reorders its keys, fails it |
| DB17 | A `dash` run under another OS account (record pass 3; review C63-1). The CSSA socket directory must be 0700 (`fleet/internal/ipc/listen_unix.go:109-124`) and the pipe takes a current-user SDDL (`listen_windows.go:36`, `:68-80`), so the connection is refused; O4's states did not include it | decided (owner ruling, 2026-12-30, verbatim: "Reader always, control when needed; badge (Recommended)") — a refused connection shows a "permission denied" badge that names the account owning the collector. No ACL is widened: 0044 section 7's 0700 rule and the current-user SDDL hold | `TestDashboardAvailabilityBadges`, its permission-denied leg: the injected dialer returns a permission error, and the badge names the owning account. Plant: the error rendered as "collector unavailable" fails it |
| DB18 | The old `telemetry.ring` file, 128 MiB in the cache directory, holding past log records (record pass 3; review C63-2: `internal/telemetry/ringbuffer.go:18`, `:47-78`; opened at `cmd/mcp-server-magictools/main.go:243`; written by the ring slog handler, `ringbuffer_handler.go:43-51`). 0046 Y10 and DB2 stop writing it, and no row deleted it | decided (owner ruling, 2026-12-30, verbatim: "Delete it once at boot (Recommended)") — the release that stops writing the file deletes it once, at boot; an absent file is not an error | `TestBootDeletesStaleRing`: a `telemetry.ring` in a test cache directory is gone after boot, and a boot with no such file succeeds. Plant: the deletion skipped fails it |
| DB19 | The Badger metric-history writer, now that DB5 removes its reader (record pass 3; review C63-3): `persistSnapshot` calls `FlushMetricBucket` (`internal/client/snapshot_helpers.go:365-375`), which writes the snapshot every minute and per-tool history, each with a 30-day TTL (`internal/db/historical.go:14-83`); its only readers are the dashboard trend helpers (`internal/client/health_monitor.go:74-82`; `internal/db/badger.go:2552-2627`) | decided (owner ruling, 2026-12-30, verbatim: "Delete writer and trend helpers (Recommended)") — the writer and the trend helpers are deleted with DB5; keys already stored expire by their TTL. With O2's rebuilt tabs, every trend and delta comes from CSSA series windows, never from Badger. The PLAN's first step confirms each helper has no reader outside the dashboard; one that has stops for the owner | `TestNoMetricHistoryWriter`: no non-test root Go file calls `FlushMetricBucket` or writes a `telemetry:bucket:` or `telemetry:tool:` key, and the trend helpers are gone. Plant: the `FlushMetricBucket` call restored in `persistSnapshot` fails it |
| DB20 | The dashboard tests' dependence on the wall clock (record pass 3; review C63-4): the refresh is a fixed `time.After(10 * time.Second)` (`cmd/mcp-server-magictools/dashboard.go:124-136`, `:134`); DB2's unreachable-collector test, DB14 and DB15 need a refresh or subscription seam and a dial seam | decided (owner ruling, 2026-12-30, verbatim: "Injected seams (Recommended)") — the dashboard takes an injected subscription source and an injected dialer, and its tests drive a test collector through them with no wall-clock deadline | `TestDashboardNoWallClockRefresh`: no dashboard file calls `time.After`, `time.Tick` or `time.NewTicker`; the DB2, DB14, DB15, O1, O3 and O4 tests use the seams. Plant: the 10 s `time.After` refresh restored fails it |
| DB21 | Children that inherit `MCP_TELEMETRY_UDP_PORTS` (record pass 3; review C63-5): every child gets MagicTools' environment (`internal/client/lifecycle.go:714-718`; 0062 RC13 keeps that generic), and Recall, MagicDev and Socratic Thinker still bind UDP on that variable | decided (owner ruling, 2026-12-30, verbatim: "MagicTools-only, stated limit (Recommended)") — DB11 covers MagicTools only. Each child's UDP stack ends at its own adoption (DB7); until then the host-port dependency stays for it, and the rationale's "removes the host port availability dependency" holds for MagicTools alone (see Consequences). The variable is not stripped from children | DB11's `TestNoDashboardNetworkStack` for MagicTools; 0062's `TestChildEnvironmentInheritsThenOverlays` (RC13) unchanged. No test of its own |

## Consequences

* Good, because the dashboard has one data plane, and it is the one 0046 makes truthful (explicit stale, partial and
  "not adopted" badges; no green zero).
* Good, because no compatibility layer is written, tested and later deleted.
* Good, because the UDP stack goes: MagicTools binds no host port for telemetry, probes no port list, needs no
  `MCP_TELEMETRY_UDP_PORTS`, and no longer runs "without dashboard emission" when five fixed ports are taken. The code
  left is more canonical and standards-adherent (owner rationale, 2026-12-30). *(Record pass 3, 2026-12-30, DB21:
  this removes the host-port dependency for MagicTools only. Children inherit `MCP_TELEMETRY_UDP_PORTS` and Recall,
  MagicDev and Socratic Thinker keep binding UDP until each adopts, DB7.)*
* Good, because a native dashboard channel lets CSSA's protocol be optimised for dashboards, possibly toward
  OpenTelemetry metrics delivery (O9).
* Bad, because a native dashboard channel is protocol work in `fleet/cssa` that 0046's PLAN does not yet contain; O8
  to O10 decide its size, and a new protocol version would reopen 0046's handshake labels (row A1).
* Bad, because the dashboard shows nothing a source has not put on a CSSA channel. Until MagicTools' own counters are
  instruments (0046 CS4, O4), a refactored dashboard has fewer figures than today's.
* Bad, because earlier phases (0025 Phase 6, 0062 RC16, P6's U3 edits) change view files that the refactor rewrites;
  their tests pin files with a short life. O7 decides how much of that work is kept.
* Neutral, because 0046 already planned the TUI dashboard on the read API (CS4) and the legacy deletions (CS5, Y10);
  this ruling removes the transition period, not the plan.
* *Record pass 2, 2026-12-30:* Good, because the orchestrator-mode direction (DB13) rides on what 0046 already builds:
  per-spawn credentials, the two profiles, per-source stores and the `*` series read. Its new parts are views and
  channels, not a second backplane.
* *Record pass 2:* Bad, because an aggregate panel across sources and a cross-source log view (DB14, DB15) are not in
  0046's manifest model (section 11) or its wire reads, and an OTLP or OTel Arrow channel (O12) would bring
  dependencies 0046 Option B rejected for footprint, each needing its own MADR.
* *Record pass 2:* Neutral, because only sub-servers that adopt CSSA appear in the pane; the rest show 0046's "not
  adopted" badge until their own records land (Q29).
* *Record pass 3, 2026-12-30:* Bad, because rebuilding the ten tabs (O2) needs every snapshot field mapped to a CSSA
  descriptor first, and 0046's instrument work (O4) becomes a dependency of the rewrite; until a field's instrument
  exists, its panel shows a badge. Bad, because OTLP/protobuf channels (O12) bring a protobuf dependency that needs
  its own MADR, and two new `cssa/1` profiles in `fleet/cssa`. Bad, because every MCP server keeps a dashboard of its
  own (O6), so a sub-server's data has two views in orchestrator mode. Good, because the old ring file and the
  Badger history writer go (DB18, DB19), and the dashboard's tests need no clock (DB20).

### Confirmation

* The owner rules ~~O1 to O11~~ *(record pass 2, 2026-12-30: O11 is ruled)* O1 to O10, O12 and O13; this record then
  moves to `accepted`, and a PLAN maps one test to each decided row, DB13 to DB16 included. *(Record pass 3,
  2026-12-30: ruled; the record is `accepted`. The PLAN is still to be written, mapping one test to each decided row,
  DB13 to DB21 and the ruled O rows included.)*
* `TestDashboardReadsOnlyCSSA`, `TestDashboardNoLegacyFallback` and `TestNoDashboardNetworkStack` are seen failing on today's tree and passing on the
  refactored one, and each catches its plant in a scratch copy.
* `make check-records` and `make markdownlint` pass.

## Pros and Cons of the Options

### Refactor every dashboard to read CSSA channels directly, with no compatibility

* Good, because it is the owner's ruling.
* Good, because the dashboard and `analyze_system_logs` see the same records (0046 section 5).
* Bad, because the refactor is a rewrite of six view files, not an edit.

### Refactor, but keep the mmap or UDP reader as a fallback

* Good, because a dashboard opened with the collector down shows something.
* Bad, because 0046 section 7 forbids falling back to UDP, and the ruling rules out compatibility code.

### Keep the snapshot map and feed it from CSSA through an adapter

* Good, because the view files would change little.
* Bad, because the adapter is compatibility code, and the snapshot carries business-database reads (0046 section 10).

## More Information

**Relationships.**

* [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md):
  this record narrows step 2's "the TUI dashboard on the engine" to a direct CSSA reader with no compatibility, and
  removes the dashboard from the cutover's "legacy paths kept for servers not yet cut over". Rows and sections it
  touches: the grounding row "Dashboard transport" (UDP ports 49166 to 49170); section 6 and row A1 (`cssa/1`, the
  `default` and `logs` profiles), if O10 adds a profile or a version; section 7 ("Never a fallback" to UDP, kept;
  dashboard discovery, A13, A22); section 9's out-of-process readers and rows A11, A21, A39, C1 and S35, which assume
  the dashboard reads over today's reader and control sessions; section 11 (renderers); section 14's cutover, and rows
  O3, O4 and Y10 (O3 and Y10 already delete the UDP server at CS5; DB11 deletes it whole, ordering O7). Dated note added
  there. *Record pass 2, 2026-12-30:* DB13 to DB16 map onto 0046's section 6 (the two profiles, Q10, W6), section 7
  (activation, credentials, Q24, A23), section 9 (per-source stores, S35), section 11 (standard panels, per-source
  manifests), row S11 (the `*` series read), row L7 and section 14 step 3 ("source dashboards"); the table in Context,
  "What 0046 already provides, and what is new", gives each with its code. 0046 is not amended by this pass; if O12 or
  O13 change its wire, that is a dated note there when ruled. *Record pass 3, 2026-12-30:* the dated note is added
  there (O10, O12 and O13's wire; O1, O3, O4 and O5's use of the reader session; O2's dependency on 0046 O4's
  instruments).
* [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md):
  U3 and I1 stand; P6 removes the HFSC cards with no interim card. Dated note added there.
* [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md):
  the dial is unchanged; LV3 places it in the refactored dashboard. Rows that assume today's wire: section 4 and
  Appendix A.1 (`cssa.control.setLevel` over a control session), U2 (the dashboard process alone holds the control
  credential) and V1. None assumes UDP. If the native dashboard channel (O8 to O10) carries the dial, they are
  re-read then. Dated note added there.
* [0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md](0053-MADR-move-the-magictools-runtime-onto-go-mcp-lib.md):
  S4 does not rebuild the dashboard; its S3 runs P6's card removal. Dated note added there. *Note, 2026-12-30
  (0053 record pass 4, row R22; the owner's words verbatim: "logging will be routed to the cssa logs channel."):* S4
  deletes MagicTools' `notifications/message` log stream to MCP clients and routes its logs to its CSSA engine's log
  ring, which the logs channel carries (O13 keeps its record shape). The dashboard's log view (DB4, DB15) is then the
  live log view; IDEs no longer receive one over MCP. S4 also moves `get_internal_logs` onto `cssamcp` (0053 R18),
  which is an MCP tool, not a dashboard source.
* [0062-MADR-remove-recall-from-magictools.md](0062-MADR-remove-recall-from-magictools.md): RC16 deletes the Recall
  card; consistent with DB6. ~~No note is added to that `proposed`, uncommitted record.~~ *(Record pass 3,
  2026-12-30, review contradiction 6: 0062 is committed at `1237753` and `accepted` in its record pass 2; its row RC38
  carries a note on DB19.)*
* [0057-MADR-tool-call-learning-intelligence.md](0057-MADR-tool-call-learning-intelligence.md): D12 and D17 add no
  dashboard panel; its snapshot `learning` key (Q1) is a non-dashboard reader (DB9). No note is added.

**Grounding.** Read at `0b8e7c0` on 2026-12-30 through `git grep` and `git show`. No binary, service or live
configuration was read. *Record pass 2, 2026-12-30:* the `fleet/cssa` citations in Context (collect, export, ingress,
wire) were read in the working tree at `0b8e7c0`, and the 0046 rows from its working copy of the same day.

**Record pass 3, 2026-12-30 (the missing-case record review and the owner's rulings on it).** The review read this
record against the code at `1237753` and found five missing cases, C63-1 to C63-5, and contradictions 6, 7 and 8
(stale text on 0062 and on 0053's note; the host-port rationale against 0062 RC13; nothing left reading cross-restart
history). The owner ruled the open rows and the cases on 2026-12-30, verbatim:

* O12 (Q19): "One channel per signal, OTLP/protobuf (Recommended)".
* O10 (Q20): "Add within cssa/1 (Recommended)".
* O8 (Q21): "Existing socket/pipe for all (Recommended)".
* O13 (Q22): "Keep CSSA's log records (Recommended)".
* O9 (Q23): "CSSA DTOs (Recommended)".
* O1 (Q24): "Reader session, merged in dash (Recommended)".
* O3 (Q25): "Subscription-driven (Recommended)".
* O4 (Q26): "Explicit badges, no fallback (Recommended)".
* C63-1 and O5 (Q27, Q28): "Reader always, control when needed; badge (Recommended)". Rows O5 and DB17.
* O6 (Q29), the owner's own words: "all mcp servers whether standalone or in orchestrator mode keep their own
  dashboards."
* O2 (Q30): "Rebuild today's ten tabs on CSSA" (not the recommended option).
* O7 (Q31): "Own phase after CSSA CS4 (Recommended)".
* C63-5 (Q32): "MagicTools-only, stated limit (Recommended)". Row DB21.
* C63-2 (Q33): "Delete it once at boot (Recommended)". Row DB18.
* C63-3 (Q34): "Delete writer and trend helpers (Recommended)". Row DB19.
* C63-4 (Q35): "Injected seams (Recommended)". Row DB20.

The owner's direction, already quoted in Context, stands as written: dashboards read CSSA channels directly; no UDP;
no backwards compatibility.

*Snapshot fields to map (O2's work list).* Read at `1237753`. Each field below is rendered by one of today's ten tabs
and must map to a CSSA descriptor (0046 O4) before its tab is rebuilt; the PLAN's first step assigns each to its tab
and its descriptor, and a field it cannot map is put to the owner. The 30 m and 4 h deltas and every trend are
computed from `cssa.series.read` windows of those descriptors (DB19).

* `buildBaseSnapshot` (`internal/client/snapshot_helpers.go:66-86`): `servers`, `tools`, `scores`,
  `databases.magictools`, `databases.is_healing`, `databases.sync_out_of_sync`, `databases_history`, `recent_errors`,
  `collisions`, `cross_server_routes`.
* `opt_metrics` (`:88-103`): `squeeze_bypass`, `squeeze_trunc`, `total_raw_bytes`, `total_squeezed_bytes`,
  `total_proxy_calls`, `orchestrator_pid`.
* `errors` (`:105-115`): `timeout`, `connection_refused`, `panic`, `validation`, `hallucination`, `pipe_error`,
  `context_cancelled`.
* `lifecycle` (`:117-127`): `restarts_health`, `restarts_oom`, `evictions`, `reconnections`, `config_reloads`,
  `backpressure_pending`, `backpressure_reject`.
* The attached maps (`snapshot_helpers.go:133-362`; `internal/client/health_monitor.go:583-598`): `config`, `proxy`,
  `runtime`, `system`, `registry`, `scoring_factors`, `volatility_index`, `network_dynamics`, `search`,
  `semantic_recall`, `intent_routing`, `schema_health`, `orchestrator`, `distributed_tracing`, `llm_backplane`,
  `ipc_sessions`, `proxy_mux`, `firewall`; their members are listed by the PLAN from the code at its start head.
* The reader's own additions (`cmd/mcp-server-magictools/dashboard_reader.go:27-78`): the gauges from
  `telemetry.ReadState` and the Logging tab's last 500 lines (DB4 replaces the latter with the CSSA log channel).
* Not mapped, because their cards or keys are deleted with no replacement: `databases.recall` (0062 RC16); the `hfsc_*`
  members of `opt_metrics` (0044 P6, U3; HFSC figures return only as `artifact.transfer.*`, DB6); `cssa_offload` and
  `cssa_sync` (0025 Phase 6, DB6); `udp_telemetry` (DB11).
* `scores`, `scoring_factors`, `volatility_index` and `databases_history` come from Badger today (DB5, DB19); they are
  rebuilt only from CSSA series windows.

*Follow-ups.*

* **A PLAN for this record is needed** before any build: one test per decided row (DB1 to DB21 and the ruled O rows),
  phased after CSSA CS4 (O7). It is not written in this pass.
* **A MADR naming the protobuf dependency** (O12), in this repository, before any fleet code imports it; until it is
  accepted, O12's tests are not written.
* **0046's instrument work (O4)** is a dependency of O2's rebuild.
* **Dated note in 0046** (added the same day): O10, O12 and O13's wire, and the reader-session reads of O1, O3, O4
  and O5.
