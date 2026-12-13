---
status: proposed
date: 2026-12-13
decision-makers: repository owner
consulted: "a fresh full review of this record as split (2026-12-12, findings F1-F39 and owner questions OQ1-OQ5; F1-F24 folded 2026-12-13 with the owner's rulings Q23-Q27, F25-F39 kept as follow-ups); a delta check of that fold (2026-12-13, D-1 to D-6, folded with the owner's ruling Q28, its other follow-ups kept); 0038-REPORT (CSSA redesign, its web research W1-W11 and review amendments G1-G6, H1-H5, C1-C7); 0025-MADR and 0025-PLAN (observability truthfulness; dead-dispatcher deletion; the owner's B6 token-ledger ruling); 0033-MADR (declared schemas); 0043-REPORT (fleet relocation and owner direction 2026-12-11); 0044-MADR (HFSC, its handshake Appendix A.6 and its cryptographic review); an independent review of this record's first draft (2026-12-11, findings R1-R49, folded 2026-12-12); a focused cryptographic review of Appendix A.9 (2026-12-12, findings K1-K17, folded); a delta-only re-check (2026-12-12, folded with its 11 follow-ups); a second, confirming delta re-check (2026-12-12, failed; log-level control split into 0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md by owner ruling, the rest folded); 0046-REPORT (Q6 and Q10 research); MCP 2026-07-28 and SEP-2577 (Logging deprecated); MCP SEP-414; this repository at 2508239; go-mcp-lib at 9695072; the Go 1.27.5 standard library (log/slog, testing/slogtest, hash/crc32, encoding/json/v2, net, os) read through go doc and a build probe; golang.org/x/sys v0.50.0"
informed: "every fleet MCP server that will import github.com/maccavelli/mcp-server-magictools/fleet; mcp-server-duckduckgo as the first downstream adopter, under its own record (row Q29, owner ruling 2026-12-13, which removed mcp-server-recall, mcp-server-socratic-thinker and mcp-server-magicdev as following adopters of this work)"
---

# Build CSSA into fleet as the telemetry and logging engine

## Context and Problem Statement

CSSA is the fleet's observability path: logs, metrics, execution signals,
spans, health, and dashboard state, both inside each MCP server and between
each server and MagicTools.
[0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](../reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md)
assessed a ground-up redesign and listed the owner decisions a MADR must take.

**Owner direction.** The owner has selected these (0038 "Owner decisions
needed"):

* the goal;
* CSSA ownership of telemetry and logs;
* JSON-RPC 2.0 with JSON;
* a public `/fleet` surface;
* MagicTools first, then DuckDuckGo;
* HFSC as a separate effort.

On 2026-12-11 the owner also directed that `/fleet` house the CSSA redesign
and be adopted by the other servers
([0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
"Owner direction 2026-12-11"). The owner then asked to "move [CSSA] forward".
This record turns the report into a decision, in the same shape as the HFSC
record,
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md),
whose transport and authentication primitives it reuses.

**Review, 2026-12-12.** An independent review of the first draft found 3
blockers, 21 major and 25 minor findings (R1–R49). Each was checked against
the source before it was folded. "Review disposition" in More Information
records where each one went. Two rules governed the fold:

* A finding that fixes a defect or fills a gap, and stays within what 0038,
  0044 or the owner specified, is applied and gets a decided row.
* A finding, or an earlier draft choice, that departs from what 0038, 0044,
  0025 or the owner specified was **not** decided by the fold. It became an
  owner question, Q5–Q12. This includes four amendments to 0038 that the
  first draft had recorded as decided.

**Owner rulings, 2026-12-12.** The owner ruled Q1–Q12 and the clock-skew
refinement in one prompt. Each ruling is a state-table row, and the text
below is written to it. In short:

* Q1: the credential is delivered by an environment variable that the server
  unsets after reading.
* Q2: long-term history comes from a later history-adapter record.
* Q3: the log-level dial is deferred to a later record. **Superseded** by
  the Q10 re-ruling below: the full dial is in v1.
* Q4: after DuckDuckGo, adoption runs Recall, then Socratic Thinker, then
  MagicDev.
* Q5: the collector accepts the current and previous schema hashes.
* Q6: the text parse of `token_spend` and the orchestrator signal stays as a
  business-ledger input. **Withdrawn**; see the re-ruling below.
* Q7: the peer PID is diagnostic only.
* Q8: trace context uses unprefixed `traceparent` and `tracestate`, per MCP
  SEP-414.
* Q9: CSSA names stay; duration buckets go to 300 s; severity uses an offset
  mapping.
* Q10: the Badger log sink and the MCP log bridge are retired, and
  `get_internal_logs` shows the serving process's own logs only. **Withdrawn**
  in part; see the re-ruling below.
* Q11: all four wire amendments to 0038 are accepted.
* Q12: there is no loopback fallback.
* Skew: compared using the batch's `sentAt`.

**Reopened, 2026-12-12.** The owner then reopened Q6 and Q10 for research:
Q6 to be "better designed, and optimized, with improved standards and best
practices adherence, and better protocol efficiency"; Q10 to keep sub-server
log forwarding to MagicTools, over CSSA, "a dedicated channel, optimized for
json log traffic frames", with a schema. The research and options are in
[0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md](../reports/0046-REPORT-research-the-ledger-signals-and-the-sub-server-log-channel.md).

**Re-ruled, 2026-12-12**, on that report's options:

* Q6, ledger: the LLM pool is the one synchronous ledger behind
  `TokenSpendThresh`, and the `token_spend` carrier is retired (option L1).
* Q6, attribution: per-spawn LLM credentials; the pool attributes spend from
  its credential table (option A1). The owner first chose MCP input
  requests (A3). The option text had wrongly called them the successor to
  sampling, when they carry `sampling/createMessage`, which MCP 2026-07-28
  deprecates ("New implementations SHOULD NOT adopt it"). Re-asked with the
  correction, the owner chose A1.
* Q6, outcome: a typed `_meta` signal, version 2, is the only tool-outcome
  input; result content is never parsed or rewritten (option O1).
* Q10, channel: sub-server logs travel on a second CSSA connection per
  producer, `profiles: ["logs"]` (option C1).
* Q10, flow: pipelined `cssa.logs.append` requests, at most 4 in flight
  (option F1).
* Q10, signaling: the full log-level dial is in v1, with TTL, audit and a
  control role (option G3). That supersedes Q3's deferral.
* Q10, readers: the fleet log view is kept. The dashboard and
  `analyze_system_logs` see every source; `get_internal_logs` gains a
  `source` filter that defaults to the serving process (option V1).

**Cryptographic review, 2026-12-12.** A focused, independent review of
Appendix A.9 found the construction sound with fixes: one blocker (K1, the
profile selection revealed a credential's role before any proof), seven
should-fix findings and nine notes. Its own derivation reproduced the vectors
C1–C3 and 0044's V1 and V2. The owner ruled K5, who may hold the control
credential: the dashboard process only (option A). Every finding is folded;
the disposition is in More Information.

**Delta re-check, 2026-12-12.** A delta-only re-check confirmed that every
review and cryptographic fix landed, and found contradictions, three silent
departures, and eleven follow-ups outside its questions. The owner ruled:

* Q13: the dashboard alone holds the control credential (K5 option A, kept).
* Q14: pre-auth admission is 16 slots and a queue of 64, and when the queue
  is full the oldest queued connection is closed, keeping 0044's protection
  against a stuck client.
* Q15: the fleet log file is the audit event's durable copy; the ring copy
  is ordinary, and 0038 H3's error partition is unchanged.
* Q16: the dial may target MagicTools' own source, as 0038 C5 proposed.
* Q17: the per-spawn LLM credential travels in the existing `MCP_LLM_TOKEN`.
* Q18: the agent may set log levels for troubleshooting through
  `analyze_system_logs`, for MagicTools itself, listed sub-servers, or all of
  them. It may only raise to `DEBUG` (or `INFO`) or restore, with a TTL that
  reverts on its own. `TRACE` comes only from the dashboard dial or a person
  editing the config file, and every tool refuses it. This replaces the same
  day's narrower answer, a tool floor of `INFO`, which the owner withdrew
  ("when magictools is troubleshooting issues the agent should be able to
  change both the magictools log level, as well as specific sub servers or
  all sub servers log levels to debug. trace should be gated to the
  dashboard dial").
* Q19: all eleven follow-ups are folded now.
* Q20: `update_config`'s `logLevel` and `mcpLogLevel` keys follow the same
  rules as the agent's dial (raise or restore, with a TTL), and a persistent
  level comes only from a person editing the config file.

**Second delta re-check and split, 2026-12-12.** A confirming delta re-check
of that fold failed: each fold had fixed the last findings and added new
ones, mostly in log-level control. The owner ruled "Split out log-level
control". The dashboard dial, the agent's dial, `update_config`'s level keys,
the `cssa.control.audit` event, and the rulings that govern them (Q3 as
re-ruled by Q10 G3, Q13, Q15, Q16, Q18 and Q20, plus two new rulings on the
dashboard dial's direction and on restore) moved to
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md).
The ruling summaries above are history; 0047 is normative for them. This
record keeps the transport, the handshake, the control role and its
credential, the log channel, and the level a child starts at. The owner also
ruled that events are bounded by construction (section 5). The re-check's
other findings are folded here, and More Information, "Second delta re-check
disposition", says where each went.

**Owner rulings after the split, 2026-12-12.** Three, each a state-table row:

* Events carry no free attributes. Anything an event needs is a field of
  its schema-declared payload, so the construction bound is complete and
  nothing is cut or dropped (row S18). Logs, metrics, spans and state keep
  their attributes.
* "Fold gap fills now": each re-check follow-up that fills a gap without
  departing from 0038, 0044 or an owner ruling is a decided row; any other
  is an open row (row Q21; More Information, "Follow-ups").
* Trailing log loss is made visible by a gaps-only `cssa.logs.append`: when
  the log exporter has shed records and has nothing else to send, it sends
  one with no records and only a `gaps` list, on the 200 ms flush timer
  (rows W15 and Q22).

**Fresh full review, 2026-12-12, and owner rulings, 2026-12-13.** A fresh
full review of this record as split found one blocker (F1: cursors and gap
ranges used a per-instance `seq` inside rings that outlive instances), 23
should-fix findings (F2–F24), 15 notes (F25–F39) and five owner questions
(OQ1–OQ5). The blocker and every should-fix finding are folded; the notes are
follow-ups for the next review (More Information, "Full review disposition"
and "Full review follow-ups"). The owner ruled the five questions, each a
state-table row:

* Q23 (OQ1): log forwarding is implied by orchestration. Every server with
  `ORCHESTRATOR_ENABLED: "1"` forwards logs once it is cut over, and there is
  no per-server opt-out short of disabling orchestration.
* Q24 (OQ2): only the primary MagicTools runs the collector and writes
  `current.json`, as 0044 section 14 has only the primary broker. A secondary
  runs a local engine only, and its children get no CSSA variables.
* Q25 (OQ3): the auth file's shared LLM token is retired. The pool accepts
  only per-spawn credentials, and the auth file keeps the port for
  diagnostics only.
* Q26 (OQ4): pressure wins while it lasts. The admission floor in force is
  the quieter of the dial's floor and the pressure floor.
* Q27 (OQ5): the version 2 change to `fleet/orchestrator` is built in this
  repository after 0043's move, never in go-mcp-lib ("the /fleet extensions
  need to be migrated to mcp-server-magictools before having work done in
  it"). Until a server adopts version 2, the gateway keeps parsing its text
  form.

**Delta check, 2026-12-13.** A delta check of that fold found defects, folded
here, and asked how the gateway knows that a server is cut over. The owner
ruled, as row Q28: observed, with both sets of variables sent. Every
orchestrated server is spawned with the CSSA variables and the legacy log
variables until the last cutover, and a server that speaks CSSA uses CSSA
and ignores the legacy ones. "Cut over" means that the server's current
instance has opened a CSSA session (section 6, "Signaling"). More
Information, "Delta check disposition", says where each finding went.

### Grounding facts

These were re-read on 2026-12-11 at HEAD `2508239`. The report's findings
are cited by their IDs (F1–F6), with line numbers as recorded there.

| Subject | Fact | Evidence |
| :--- | :--- | :--- |
| Dead dispatcher | `CSSAPacket`, eight channels of 2,048, `cssaWorker` executes `_ = packet`; `CSSASyncOperations` has no writer but is read into `cssa_sync` and shown on two dashboard views | `internal/telemetry/telemetry.go:33,47,54-57`; `optimization_metrics.go:17`; `internal/client/snapshot_helpers.go:100`; `cmd/mcp-server-magictools/dashboard_views_mid.go:36`, `dashboard_views_ext.go:31` |
| Accepted deletion | 0025 E3 (accepted) deletes the dispatcher and `cssa_sync`; its PLAN Phase 6 ("Delete the CSSA dispatcher") is `proposed` and not executed | `0025-MADR-…:104`; `0025-PLAN-…:241` |
| Ring | 128 MiB mmap, 64 KiB gauge header, a process-local mutex; no per-record length, checksum, sequence, or cursor; the reader copies the whole region | `internal/telemetry/ringbuffer.go:18-20`; 0038 F2 |
| Ring log records | A 2-byte tool-ID prefix before JSON, newline-split by the reader. `WithAttrs` and `WithGroup` are lost to the ring. Attributes can overwrite `time`, `level`, `msg`. The ring bypasses sink redactors | 0038 F3; `internal/telemetry/ringbuffer_handler.go` |
| LLM trace | `HFSC_LLM_TRACE\|` log notifications decoded by `handleLLMTrace`; no producer found in sibling sources | `internal/client/lifecycle.go:297-298,821`; 0038 F4 |
| Signals in results | The proxy parses text JSON for `token_spend` and `__orchestrator_signal`; the `_meta` signal from `fleet/orchestrator` is not read | `internal/handler/proxy_postprocess_helpers.go:17-64`; 0038 F5 |
| Dashboard transport | UDP loopback ports 49166–49170, every 500 ms, `BudgetBytes` 8,192 that the trim does not enforce; direct Recall `get_metrics` pulls | `internal/telemetry/udp_server.go:18,22,143`; `internal/client/snapshot_helpers.go:48-63`; 0038 F6 |
| Sibling telemetry | Recall, Socratic Thinker and MagicDev each run their own UDP payload, units, and history. Socratic sums cumulative samples into a 30-day total (a source-proven arithmetic bug). DuckDuckGo has no dashboard transport | 0038 "Cross-repository telemetry inventory" |
| Runtime split | go-mcp-lib has no server logging sender and no client log handler (FA13, FA14, FA43, FA44); CSSA must not reopen them | go-mcp-lib 0016 |
| HFSC primitives | 0044 decides `fleet/internal/ipc` (Unix-domain sockets on Linux and macOS, `go-winio` named pipes on Windows, with a per-generation random name, a current-user SID descriptor, and remote clients and name squatting refused), a 4-byte length-prefixed JSON-RPC frame codec, the `os.UserCacheDir` root and instance layout, and the A.6 mutual-HMAC handshake, reviewed cryptographically | 0044 sections 4, 7, Appendix A.6 |
| Standard library | `testing/slogtest` tests `slog.Handler` implementations; `hash/crc32` provides Castagnoli | `go doc testing/slogtest`; `go doc hash/crc32.Castagnoli` |
| slogtest groups | The conformance cases use groups named `G`, `H` and `I` and expect each group as its own nested map | `$GOROOT/src/testing/slogtest/slogtest.go:134,148,163,178` |
| JSON v2 | `encoding/json/v2` builds with `GOEXPERIMENT` unset at go1.27.5 (a scratch probe built with and without `jsonv2`); 0044 records that a `nojsonv2` build is unsupported | build probe 2026-12-12; 0044 section 2 |
| Token breaker | `proxyCheckTokenBudget` refuses tool calls when `telemetry.GetTotalTokens()` reaches `TokenSpendThresh`. Its input is the `token_spend` member parsed from result text. The owner ruled on 2026-12-10 that one ledger feeds the breaker and that it includes backplane spend | `internal/handler/proxy_pipeline_helpers.go:194-206`; `proxy_postprocess_helpers.go:33-43`; 0025-MADR row B6 and its owner amendment |
| Tool-metric signal | `__orchestrator_signal.success` feeds `Store.UpdateToolMetrics`, and the member is stripped from the forwarded text | `internal/handler/proxy_postprocess_helpers.go:45-61` |
| MagicTools runtime | go-sdk v1.6.1 and mcplib v1.4.1; `get_internal_logs` is `mcplib.RegisterDiagnosticTool` over `logging.GlobalLogBuffer` | `go.mod:19-20`; `internal/handler/diagnostic_handlers.go:22` |
| MagicTools log sinks | File, stderr, a Badger sink with a 4 h TTL, `GlobalLogBuffer`, the MCP log bridge, all wrapped by the ring handler. The Badger log store's reader, `Store.GetLogs`, has no production caller, so that sink is written and never read | `internal/logging/logging.go:97-122`; `internal/db/badger.go:2360,2371` (search of non-test Go files, 2026-12-12) |
| Proxy processes | Each harness runs a `proxy` process that bridges its stdio to the service over IPC; the service does not spawn it. 0025 PLAN Phase 8 adds relay samples in it | `cmd/mcp-server-magictools/proxy.go:297-330`; 0025-PLAN Phase 8 |
| Bulk text detour | `interceptTier1Native` parks results over 8 KB in `GlobalRingBuffer` | `internal/handler/proxy_handlers.go:584-587` |
| Other "CSSA" names | `cssa_offload` counts raw-response cache bytes; `cssa_hash` is a DAG node field | `internal/handler/proxy_service.go:578`; `internal/telemetry/dag_metrics.go:233` |
| go-mcp-lib observation slot | `Server.Observation` installs one observation layer around every operation; a second install is an error | go-mcp-lib `mcp/middleware.go:142-159` |
| go-mcp-lib diagnostics | `diagnostics.RegisterTool(server, buffer *Buffer, domain, options)` is public; `Redact` matches the PEM header line only | go-mcp-lib `fleet/diagnostics/tool.go:84`; `redact.go:33` |
| Peer credentials and samplers | x/sys v0.50.0 has `LOCAL_PEERPID` on Darwin and `GetProcessTimes` on Windows. It has no `task_info`, `host_statistics`, `GetProcessMemoryInfo` or `GetSystemTimes` | module cache search, with `GetProcessTimes` as the control |
| Trace keys in `_meta` | MCP SEP-414 (status Final) documents unprefixed `traceparent`, `tracestate` and `baggage` in `_meta`, as an exception to the prefix convention. It says a namespaced `traceparent` "will break traces and log correlation" | <https://modelcontextprotocol.io/seps/414-request-meta>, read 2026-12-12 |
| Spawn environment | Every child gets `MCP_LOG_FILE` set to MagicTools' own log path, and `ORCHESTRATOR_LOG_LEVEL` from `GetMCPLogLevel`; `MCP_LLM_ADDR` and `MCP_LLM_TOKEN` only while the backplane is enabled | `internal/client/lifecycle.go:767-789` (read at `2f795ed`, 2026-12-13) |
| Shared LLM token | One process-wide `llmToken` is minted at start, enforced by `llmAuthMiddleware`, published in the auth file as `llm_token` beside `llm_port`, and given to every child | `cmd/mcp-server-magictools/main.go:548,585,619-625`; `internal/ipc/ipc.go:13-19` (read at `2f795ed`) |
| Registry level member | A config `mcpServers` entry has a `logLevel` member that no runtime code reads and that stays unread (0047 U14); the configuration has `logLevel` and `mcpLogLevel` | `internal/config/config.go:290-291,329` (read at `2f795ed`) |
| go-mcp-lib's version 1 signal | `orchestrator.Middleware` writes `{success, confidence, intent_context, category}` into result `_meta` under `io.github.maccavelli/orchestratorSignal`, with no `v` member, and never changes content | go-mcp-lib `fleet/orchestrator/orchestrator.go:28,40-45,77-120` (read at `8df5892`, 2026-12-13) |
| Several instances | MagicTools has a primary and secondaries; 0044 section 14 has only the primary broker, and a secondary's children get no endpoint | 0044 grounding "Several instances" and section 14 |

### Requirements

0038's thirteen requirements are carried, in 0038's order. 0038 numbers
them R1–R13; this record does not use those IDs, so an `R` ID here is a
state-table row or a review finding (State table preamble):

* the same schema and engine for local and upstream use;
* JSON-native JSON-RPC 2.0 with bounded frames;
* distinct signal kinds;
* stable descriptors;
* authenticated source and boot identity;
* one writer per ring;
* bounded pressure;
* side-effect-free reads;
* declarative dashboards;
* redaction before fan-out;
* an independent core;
* an explicit loss contract;
* no artifact bytes in telemetry.

## Decision Drivers

* **Owner direction.** CSSA owns telemetry and logs, using JSON-RPC 2.0 and
  JSON, in public `/fleet`, adopted by MagicTools, then DuckDuckGo, then the
  other servers, and kept separate from HFSC.
* **Telemetry never changes business behaviour.** Losing it must not alter
  tool results, quotas, or approvals.
* **Truthful numbers.** Units, types, temporality, and presence are declared.
  Missing is never zero, and cumulative samples are never summed.
* **Bounded.** Frames, queues, series, entities, rings, readers, and work per
  request are all bounded, and loss is visible.
* **Shared primitives.** It uses the same IPC, framing, root layout, and
  handshake as HFSC. The fleet does not grow two of each.
* **Idiomatic Go.** A conformant `slog.Handler`, `context`, `io`, `iter`,
  errors as values, no `init` side effects, and stdlib first.
* **Standards alignment.** OpenTelemetry data-model semantics (resource,
  scope, severity, temporality, exemplars), Prometheus naming discipline,
  W3C Trace Context, JSON-RPC 2.0, and JSON Schema 2020-12. It does **not**
  claim OTLP wire compatibility.

## Considered Options

* A — A small OpenTelemetry-aligned CSSA profile in `fleet/cssa`: one engine
  per server, a MagicTools collector built on the same engine, JSON-RPC over
  the shared fleet IPC, per-source rings, and declarative dashboards
* B — The full OpenTelemetry SDK with OTLP and a Collector in every server
* C — Standardize the existing per-server UDP snapshot maps
* D — Prometheus scraping, plus a separate log transport

## Decision Outcome

Chosen option: "A — OpenTelemetry-aligned CSSA profile in `fleet/cssa`",
because it is the only option that:

* meets the owner's JSON-RPC requirement with one engine for local and
  upstream use;
* keeps the dependency closure small enough for every server;
* covers dashboard state and manifests, which neither OTLP nor Prometheus
  defines.

It still borrows OpenTelemetry's semantics, so exporters to OTLP or
Prometheus remain possible later. B adds a large dependency and operations
footprint and still needs a dashboard contract. C keeps the semantic defects
that 0038 documents. D splits observability into two primary planes.

The specification follows. Its section numbers are cited by the state table
and the PLAN. Appendix A is normative.

### 1. Scope and threat model

**In scope.**

* The engine; the signal model and descriptors; the slog handler and
  redaction; runtime and domain collectors.
* The wire protocol and authentication; the producer exporter and the
  gateway collector.
* Rings, latest state, and metric windows; the read API.
* Declarative dashboards; trace propagation; the pressure and loss policy.
* MagicTools self-adoption and ingress; the DuckDuckGo pilot; the adoption
  contract for Recall, Socratic Thinker, and MagicDev; legacy retirement.

**Out of scope.**

* Remote or networked telemetry; browser dashboards.
* An OTLP or Prometheus exporter: a later record, which the descriptors allow.
* Durable exactly-once delivery.
* Artifact bytes, which belong to HFSC: CSSA only reports transfer
  statistics.
* A dashboard plugin or scripting language.

**Threat model.** It is the same as HFSC's (0044 section 1):

* Every producer, collector, and dashboard on a host runs as the same user,
  and same-user processes are trusted.
* Authentication binds a connection to a **spawn identity**, so one server
  cannot speak as another by accident or confusion.
* It does not defend against a hostile process of that user.
* Log and telemetry content is untrusted input to whatever renders it. It is
  sanitized before any sink and escaped at presentation (11).

### 2. Module, packages, and dependency rules

CSSA lives in the nested module
`github.com/maccavelli/mcp-server-magictools/fleet`:

```text
fleet/
  cssa/                 Engine, Record, Descriptor, Catalog, Source, Options, Sink, errors; imports only redact and its internal stores
    wire/               JSON-RPC DTOs, method catalog, error codes, embedded JSON Schemas
    logs/               slog.Handler (normalize → redact → bound → identity → engine)
    redact/             the fleet redaction policy (one implementation for every sink and for ingress)
    metric/             Meter and instruments, synchronous and observable; descriptor templates
    query/              read API: Reader, snapshots, cursor pages, derived series
    collect/            gateway collector: ingress auth, source binding, re-redaction, dedup, per-source stores
    dashboard/          manifest DTOs and validation (no rendering)
    runtimemetrics/     shared Go runtime and process sampler
    hfsccssa/           adapter from hfsc.Options.Observer events to CSSA (imports hfsc; nothing else does)
    cssamcp/            go-mcp-lib adapter: observation middleware, trace propagation, get_internal_logs
    cssatest/           test kit: fake collector, fault peers, record and replay harness, fake clock
    internal/ring/      bounded per-source record ring: cursors, gaps, error partition
    internal/window/    metric windows: reset-aware differences, histogram merges, retention
    internal/state/     latest-state store: entities, revisions, expiry, tombstones
    internal/export/    producer exporter: outbox, coalescing, acknowledgements, reconnect
  internal/ipc/         shared with HFSC (0044): Unix sockets (Linux, macOS), go-winio pipes (Windows), peer checks
  internal/frame/       shared 4-byte length-prefixed JSON frame codec, ceiling set per listener (Q11)
  internal/handshake/   shared A.6 mutual-HMAC handshake; labels, transcript, usable and session rules per protocol
```

**No import cycle** (review R1; row X5). `cssa` holds the types, the
`Engine`, and small interfaces. Sub-packages that need those types import
`cssa` and take an `*cssa.Engine` in their constructors (`metric.NewMeter`,
`logs.NewHandler`, `query.NewReader`, `collect.New`). This is the same
pattern as 0044's `hfsc.Validator` and `Deriver`. `cssa` itself imports only
packages that never import `cssa`:

* `redact`, which works on strings and bytes;
* the stores and the exporter in `cssa/internal/...`, which hold no `cssa`
  type: the ring holds encoded records with their header fields, windows hold
  numeric points by series key, state holds encoded payloads by entity, and
  the exporter sends encoded batches.

Manifests reach `dashboard` validation through a `cssa.ManifestValidator`
interface that `dashboard` implements. The X5 gate fails if any package that
`cssa` imports, directly or not, imports `cssa`.

**Public surface** (review R38). Stores and the exporter are internal until
an external consumer needs them, so they are not semver commitments.
`collect` stays public, because MagicTools' root module constructs the
collector and Go's `internal` rule would refuse that import.

**Go floor.** The module's `go` directive is `1.27`. Parsing uses
`encoding/json/v2` with its defaults, as in 0044, and a `GOEXPERIMENT=nojsonv2`
build is unsupported (grounding "JSON v2").

Rules (gate test X3):

* **Runtime isolation.** Only `cssamcp` imports go-mcp-lib, and only
  `hfsccssa` imports `fleet/hfsc` (review R37). No package in
  `fleet/cssa/...` imports go-sdk, mcplib, Badger, Bleve, Bubble Tea, a
  provider SDK, or `github.com/maccavelli/mcp-server-magictools/internal/...`.
* **Shared primitives.** `fleet/internal/ipc`, `fleet/internal/frame`, and
  `fleet/internal/handshake` are shared with HFSC, and each is reviewed once.
  HFSC's PLAN builds all three in phase PS, its first build phase after the
  fleet move (0044 section 15), with HFSC's parameters and the A.6 vectors; this record builds
  none of them. The frame ceiling and pre-auth admission are per-listener
  settings, and HFSC's and CSSA's values differ (CSSA's are in section 9,
  "Sizes"). The handshake package is parameterised by more than the protocol
  label: CSSA supplies its own labels, transcript members, `usable` predicate
  and session rules (Appendix A.9). Row S9 pins that CSSA's parameters leave
  HFSC's unchanged.
* **Direct dependencies:**
  * the standard library;
  * `golang.org/x/sys`, for peer credentials, via `internal/ipc`;
  * `github.com/Microsoft/go-winio`, for Windows named pipes, via
    `internal/ipc` only (0044);
  * `github.com/maccavelli/go-mcp-lib`, in `cssamcp` only;
  * the dependencies `fleet/hfsc` already declares in 0044, reached in
    `hfsccssa` only.

  Schema generation is test-only, as in 0044. Peer-declared event and state
  schemas are validated by fleet code against a restricted schema profile
  (section 3), so no runtime JSON Schema validator is a dependency (review
  R9). Anything else needs an amendment.
* **No side effects at import.** No `init` work, no global logger
  replacement, no listener or goroutine started without an explicit call.
  Environment reads are confined to the host helpers of section 7 and A.7,
  `cssa.CredentialFromEnv` and `cssa.ExporterOptionsFromEnv`, which a host's
  `main` calls explicitly (full review F19).

### 3. Signal model

The model is an OpenTelemetry-aligned profile. Every record has:

| Member | Meaning |
| :--- | :--- |
| `source` | `{serviceName, serviceVersion, instanceId}`. `instanceId` is 128 random bits per process boot. The collector binds the **managed server** separately (9) and never trusts the claim alone |
| `scope` | `{name, version}`: the instrumentation component. `version` is at most 64 bytes, like `serviceVersion` (full review F13) |
| `seq` | Per instance **and channel**, assigned before local fan-out: log records take the log channel's sequence, every other kind the default channel's (section 6). Strictly increasing within its channel, with gaps reported. A JSON integer `0…9007199254740991`. It identifies a record for dedup and producer gaps; it is **not** a ring position, because a ring outlives instances (section 9; full review F1) |
| `time` | RFC 3339 UTC with nanoseconds: the event time, or a sample's end time. Required, except on a log record whose slog `Record.Time` is zero, where it is absent (full review F15) |
| `kind` | `log`, `event`, `metric`, `span`, or `state`: a closed enum, with exactly one matching body |
| `traceId`, `spanId`, `parentSpanId` | Optional W3C Trace Context identities: 32 or 16 lowercase hex, not all zeros. `spanId` requires `traceId` |
| `sessionId`, `operationId` | Optional bounded opaque correlation. Never authentication, never metric dimensions |
| `attributes` | Bounded typed scalars: string, bool, integer, double (Appendix A.1). A log record's attributes may also hold slog groups as nested objects (section 5). An event record carries none (owner ruling, 2026-12-12; row S18) |

**Numeric policy.** Integers are plain JSON integers bounded by I-JSON
(RFC 7493), as in HFSC. This amends 0038's decimal strings and its
`{"int": …}` / `{"double": …}` union, by owner ruling **Q11** (2026-12-12).

* Integers are bounded to `0…9007199254740991`, or `±` that bound for signed
  descriptors. A cumulative counter that would exceed the bound **resets**
  with a new `startTime` (OpenTelemetry reset semantics).
  The increment between the last exported value and the bound is lost, and
  the reset is counted (review R32).
* A reset whose start is unknown is exported with `startTime` equal to
  `time`, as OpenTelemetry does, and the window treats it as a new baseline.
* Doubles are finite JSON numbers.
* The descriptor declares the value type, and a value of the wrong type is
  rejected. Nothing is guessed from a string.
* A monotonic sum whose value decreases with an unchanged `startTime` is
  rejected (0038: "a counter decrease without a declared reset is invalid";
  row S10).
* Zero and false are values. **Absence is distinct**: an unavailable sample
  carries `status: "unavailable"` and a bounded reason, never `-1`, `"-"`, or
  a zero. Durations are in seconds. The one exception is `retryAfterMs` in
  error data, inherited from HFSC's error shape (review R48).

**Field names** are lowerCamelCase in every CSSA protocol object, matching
OTLP/JSON, MCP and HFSC. This amends 0038's snake_case, by owner ruling
**Q11**.

**Kinds.**

* **Log.** `severityNumber` (OpenTelemetry 1–24), `severityText` (the source
  spelling), `body` (a string, bounded so the encoded record fits its cap),
  `attributes`, and an optional bounded `error` `{type, message}`. The slog
  mapping is `severityNumber = clamp(level + 9, 1, 24)`. That gives TRACE→1,
  DEBUG→5, INFO→9, WARN→13, ERROR→17, FATAL→21, as 0038 G6 lists, and keeps a
  custom level's offset: `slog.LevelInfo+2` maps to 11. This replaces G6's
  "nearest range floor" for custom levels, by owner ruling **Q9**.
  * slog has no TRACE or FATAL level, so `logs` defines
    `LevelTrace = slog.Level(-8)` and `LevelFatal = slog.Level(12)`.
* **Event.** A stable `name` from the catalog, matching the descriptor-ID
  pattern of Appendix A.1 (full review F13), plus a payload validated
  against that event's declared schema, and **no free attributes** (owner
  ruling, 2026-12-12; row S18). Anything an event needs is a field of its
  payload. The v1 fleet events are in Appendix A.8.
* **Metric.** `descriptorId`, `attributes` (a dimension allowlist from the
  descriptor), `startTime` for sums and histograms, and a value:
  * a gauge: `{value, status?}`;
  * a sum: `{value}`, cumulative;
  * a histogram: `{count, sum?, bounds, bucketCounts, min?, max?, exemplars?}`.

  `bucketCounts` holds counts per interval (not cumulative `le` counts), its
  length is the number of bounds plus one, and it sums to `count`.
* **Span.** A **completed** span: `name`, `spanKind` (`internal`, `server`,
  `client`), `start`, `end`, `durationSeconds` (monotonic), `status`
  (`unset`, `ok`, or `error`), an optional `statusMessage` valid only with
  `error`, the trace and parent identities, `traceFlags`, and attributes. The
  record's `time` equals `end`, and `end − start` agrees with
  `durationSeconds` to within 1 ms (review R33). An in-progress operation is a
  `state` record.
* **State.** `entity` (a bounded key), `schemaId`, a declared typed
  `payload`, `revision` (an integer, increasing per entity), and `expiresAt`.
  A tombstone is `payload: null` with `tombstone: true`. The v1 fleet state
  schemas are in Appendix A.8. The update rules (full review F14; row S21):
  * Updates of one entity faster than 1 per second are coalesced by the
    producer before sending, as the pressure policy replaces a queued older
    revision (section 8). The collector rejects a revision whose `time` is
    within 1 s of the stored revision's `time` with 3005; it compares record
    times, not receive times, so a replayed outbox is not refused.
  * A payload over 4 KiB encoded is refused by `Emit` with `ErrTooLarge` and
    by the collector with 3008.
  * A `revision` not greater than the stored one is 3005.
  * An `expiresAt` already past is stored as expired: readers see the
    entity's last state with its expiry, as for any expired entity.

**Restricted schema profile** (review R9; 0038 "State and domain
extensions"). Event and state schemas declared in a catalog are not general
JSON Schema. They are a closed DTO that fleet code validates:

* a closed object of at most 32 fields, with no nested objects: every field
  is a scalar or an array of scalars (full review F13; the first draft's
  "depth at most 2" named a depth no field type could reach);
* field types, the closed `FieldType` enumeration: `string` (with
  `maxLength` ≤ 1,024), `bool`, `int`, `double`, `enum` (at most 64
  values, each ≤ 64 bytes), `timestamp`, and `array` of one of those scalars,
  of at most 64 items;
* required and optional fields, and numeric bounds;
* no `$ref`, no remote fetch, no `pattern`, no `format` beyond `timestamp`,
  and no `additionalProperties`;
* a state entity's updates are limited to 1 per second, and its payload to
  4 KiB encoded, with the outcomes listed under **State** above (row S21).

**Descriptors** (catalog):

* Fields: `id`, `name`, `description`, `instrument` (`gauge`, `sum`, or
  `histogram`), `unit` (UCUM, e.g. `s`, `By`, `1`), `valueType` (`int` or
  `double`), `monotonic`, `temporality` (`cumulative`), `dimensions` (an
  allowlist of at most 8 names, with optional value enumerations), `owner`,
  and `buckets` (histograms).
* **Cumulative is the only temporality in v1.** Delta is reserved.
* **Bucket templates.** A histogram descriptor that omits `buckets` inherits
  its unit-class template:
  * duration (`s`): 0.001, 0.0025, 0.005, 0.01, 0.025, 0.05, 0.1, 0.25, 0.5,
    1, 2.5, 5, 10, 30, 60, 120, 300. 0038 G2 said "roughly 1 ms to 60 s";
    the owner extended it to 300 s, as OpenTelemetry's MCP conventions do, so
    multi-minute tool and LLM calls do not collapse into the overflow bucket
    (ruling **Q9**);
  * size (`By`): 1 KiB × 4ⁿ for n = 0 to 10, i.e. 1 KiB to 1 GiB;
  * count (unit `1` or an annotation such as `{token}`): 1, 2, 5, 10, 25, 50,
    100, 250, 500, 1,000, 2,500, 5,000, 10,000, 25,000, 50,000, 100,000
    (review R30).

  Upper bounds are inclusive, except the overflow bucket, as in
  OpenTelemetry (review R29). Custom bounds merge only with identical bounds
  (0038 G2).
* A type, unit, or temporality conflict against a registered descriptor is
  **rejected**, never overwritten.
* **Catalog scope** (review R19). A source's descriptors, schemas and
  manifests are scoped to that source. The `cssa/metric` templates
  (Appendix A.3) are a fleet-global namespace that no source can redefine. A
  cross-source merge, such as a fleet latency histogram, requires the same
  descriptor ID **and** the same descriptor hash. Otherwise the views stay
  separate and say so (row S11).

**Exemplars.** A histogram may carry up to 4 exemplars per point, each
`{value, time, traceId, spanId}`. They are redacted like any record and are
never dimensions (0038 C1). Sums carry no exemplars in v1 (review R31).

**Shared vocabulary.** The 0038 table becomes the v1 catalog of the
`cssa/metric` templates. Each entry fixes its counting moment, reset boundary,
allowed dimensions, and freshness interval, and the full list is
Appendix A.3. The physical LLM caller owns token usage, a cache hit is not a
server execution, and gateway retries count attempts separately (0038 "Initial
shared vocabulary").

0038 states that these are CSSA names, not OpenTelemetry semantic
conventions, and that an exporter maps them. The review found that published
OpenTelemetry conventions now exist for some of them (MCP operation
durations, GenAI token usage) and that the count units would read `{request}`
rather than `1` in OpenTelemetry practice. The owner ruled (**Q9**) that the
0038 names and units stand, and that a future OTLP or Prometheus exporter
carries the mapping table.

### 4. Go API

These names, shapes, and semantics are normative.

```go
package cssa // imports only redact and cssa/internal/..., none of which imports cssa (row X5)

// Engine is one server's telemetry engine. Safe for concurrent use. New starts nothing.
type Engine struct{ /* unexported */ }

func New(opts Options) (*Engine, error)
func (e *Engine) Run(ctx context.Context) error       // blocks until ctx ends or Shutdown completes, like http.Server.Serve; see "Lifecycle" below
func (e *Engine) Shutdown(ctx context.Context) error  // ordered drain (section 12); idempotent; later calls return the first result
func (e *Engine) Close() error                        // Shutdown with Options.CloseTimeout (default 5 s); io.Closer
func (e *Engine) OnShutdown(name string, f func(context.Context) error) // dependent flusher; run LIFO, each under its own deadline (section 12)

func (e *Engine) Register(ctx context.Context, c Catalog) error // descriptors, event and state schemas, manifests; atomic, validated with a dry-run record per kind (0038 H5)
func (e *Engine) Emit(ctx context.Context, r Record) error      // never blocks beyond the admission check; ErrShed when the pressure policy sheds
func (e *Engine) Health() Health                                // queue depths, drops, export state, last success
```

```go
package logs

// Handler is a complete slog.Handler: Enabled, WithAttrs, WithGroup, LogValuer
// resolution, immutable bound state, reserved-field protection. It passes testing/slogtest.
func NewHandler(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *Handler
func NewLogger(e *cssa.Engine, scope cssa.Scope, opts HandlerOptions) *slog.Logger // slog.New(NewHandler(...))

const (
    LevelTrace = slog.Level(-8)
    LevelFatal = slog.Level(12)
)
```

```go
package metric

func NewMeter(e *cssa.Engine, scope cssa.Scope) *Meter

// Synchronous instruments. Each method fails with cssa.ErrUnknownDescriptor or
// cssa.ErrConflict when the descriptor is missing or of another instrument or value type.
func (m *Meter) Int64Counter(d cssa.DescriptorID) (*Int64Counter, error)          // monotonic cumulative sum
func (m *Meter) Float64Counter(d cssa.DescriptorID) (*Float64Counter, error)      // e.g. process.cpu.time in s
func (m *Meter) Int64UpDownCounter(d cssa.DescriptorID) (*Int64UpDownCounter, error)
func (m *Meter) Gauge(d cssa.DescriptorID) (*Gauge, error)
func (m *Meter) Histogram(d cssa.DescriptorID) (*Histogram, error)

// Observable instruments: the callback runs on the engine's sampler, never on a reader.
func (m *Meter) ObservableCounter(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error)
func (m *Meter) ObservableUpDownCounter(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error)
func (m *Meter) ObservableGauge(d cssa.DescriptorID, f func(context.Context, Observer) error) (Registration, error)

// A negative n is ignored and counted in cssa.records{reason="negative_add"} (review R20).
func (c *Int64Counter) Add(ctx context.Context, n int64, attrs ...cssa.Attribute)
// ctx carries the trace context that a histogram exemplar records.
func (h *Histogram) Record(ctx context.Context, v float64, attrs ...cssa.Attribute)
```

```go
package query

func NewReader(e *cssa.Engine) Reader // the local read API (section 9)

type Reader interface {
    Snapshot(ctx context.Context, q SnapshotQuery) (*Snapshot, error)  // immutable; watermark, asOf, freshness, gaps
    Records(ctx context.Context, q RecordsQuery) (*Page, error)        // one ring per read; bounded page; ErrCursorExpired, ErrGenerationChanged
    Series(ctx context.Context, q SeriesQuery) (*SeriesResult, error)  // windowed metrics or a derived series, with reset-aware derivations
    Sources(ctx context.Context) ([]SourceStatus, error)               // live, stale, stopped, unavailable, not-adopted (review R43)
}
```

The Go read types carry the wire filters of Appendix A.4 (full review F19;
row R13). A records read names **one ring**, a source and a channel, so one
cursor always suffices; a dashboard that shows several sources or both
channels runs one read per ring. A series read names its source and either a
descriptor or a derived series (A.6), so a derived series is read from the
engine that computes it.

**Lifecycle** (review R7; row X4).

* `Emit` before `Run` is accepted into the bounded queues, so start-up logs
  are not lost. Nothing leaves the process until `Run` starts the workers.
* `Run` returns `nil` after a completed `Shutdown`, `ErrRunning` on a second
  concurrent call, and `ErrClosed` when called after `Shutdown`.
* Cancelling `Run`'s context starts `Shutdown` with `Options.CloseTimeout`.

Errors are sentinels with a `*Error{Op, Code, Err}` wrapper that implements
`Unwrap`. The sentinels are `ErrClosed`, `ErrRunning`, `ErrShed`,
`ErrInvalid`, `ErrConflict`, `ErrUnknownDescriptor`, `ErrTooLarge`,
`ErrUnavailable`, `ErrCursorExpired`, `ErrGenerationChanged`,
`ErrCorruptRecord`, and `ErrUnsupported`. `Options`, the other Go types and
every DTO are specified in Appendix A (A.7 for Go types).

### 5. Logging (package `logs` and `redact`)

The pipeline, for every log record:

```text
slog / runtime / domain events
  → logs.Handler: normalize → redact → bound → assign identity (source, channel, seq) → Emit
  → engine fan-out (independent bounded sinks):
      ├─ local ring              (local dashboards, get_internal_logs)
      ├─ file sink (optional)    (rotating, bounded)
      ├─ stderr sink (optional)  (sanitized)
      ├─ exporter: telemetry     (metrics, events, spans, state → collector, profile "default")
      ├─ exporter: logs          (log records → collector, profile "logs", section 6 "Log channel")
      └─ host sinks (optional)   (cssa.Sink)
```

**Sub-server logs reach MagicTools over CSSA** (owner ruling **Q10**).

* A server that MagicTools spawns, whose registry entry has
  `ORCHESTRATOR_ENABLED: "1"`, and whose current instance has opened a CSSA
  session, so that it is cut over (owner ruling **Q28**; section 6,
  "Signaling"), sends every log record to the collector on its
  dedicated log channel. Log forwarding is
  implied by orchestration, with no per-server opt-out short of disabling
  orchestration (owner ruling **Q23**, 2026-12-13; section 6, "Signaling").
* This replaces two spawn-time variables:
  * `MCP_LOG_FILE`, which made every child append to MagicTools' own log
    file;
  * the fixed `ORCHESTRATOR_LOG_LEVEL`.
* MCP itself now points here: MCP 2026-07-28 deprecates its Logging feature
  and tells implementations to migrate "to OpenTelemetry for structured
  observability" (SEP-2577; report S1).
* MagicTools' Badger log sink (written, never read) and its MCP log bridge
  (deprecated by SEP-2577, and forbidden by go-mcp-lib FA43 after the runtime
  move) are retired at MagicTools' self-adoption. No CSSA sink sends
  `notifications/message`.
* **The fleet log file has one writer.** The collector writes the merged
  fleet log as JSON Lines to MagicTools' configured log path, rotating and
  bounded. `analyze_system_logs` keeps tailing that path, so it keeps its
  fleet view (row L14). It holds three inputs (full review F7):
  * the records producers send on their log sessions;
  * MagicTools' own records, in the process that runs the collector (the
    primary, from section 14 step 3). That process installs a host
    `cssa.Sink` on its own engine that hands each record to the collector,
    which stores it as source `magictools` and writes it to the fleet log
    file. The file sink of that engine is off, so the collector's writer is
    the only one;
  * the child stderr lines the gateway captures ("Child stderr" below).
* **MagicTools with no collector** (delta check D-5; row L14). From step 3,
  a secondary (section 7, "Primary and secondary") keeps its own engine's
  file sink on. It writes its own **instance log file**, `<name>.<id>.log` beside the
  configured `<name>.log`, where `<id>` is its CSSA instance directory
  (section 9), and never the fleet log file. Before step 3 no instance runs
  a collector and there is no fleet log file: MagicTools' file sink writes
  the configured log path, as today.
* **The legacy file** (full review F8; owner ruling Q28; row L20). From
  section 14 step 3, when the collector starts writing the fleet log file,
  `MCP_LOG_FILE`, which every spawn gets until the last cutover (section 6,
  "Legacy"), points at a separate **legacy file** in the same directory as
  the configured log path: for a log path `<name>.log`, `<name>.legacy.log`.
  A child that does not speak CSSA appends to it as it appends to
  MagicTools' file today, and a child that speaks CSSA ignores it, so no
  child ever opens the file the collector rotates. `analyze_system_logs`
  tails the legacy file as well until the last cutover, which removes
  `MCP_LOG_FILE` from every spawn and stops that tail.
* A server run standalone keeps its own local file sink.

* **One redaction point per process, repeated at ingress.** `redact.Policy`
  runs before **every** sink, so a sink never sees unredacted bytes. The
  collector runs the same policy again over every received record (0038
  "Handler contract": "repeat defense at gateway ingestion"; review R18), so
  a producer built against an older policy, or a faulty one, cannot write a
  secret into gateway rings or readers.
  * It applies to every string-bearing member of every kind: log bodies,
    attribute values, error types and messages, event and state payload
    strings, span names and status messages, and exemplar fields.
  * It is seeded by copying the patterns of `fleet/diagnostics.Redact` and of
    MagicTools' `internal/redact`, never by importing them. It covers bearer,
    basic, and token authorization; key=value secrets; DSN credentials; JWTs;
    cloud, GitHub, Slack, and Stripe key formats; and Google API keys.
  * PEM private-key blocks are redacted header, body **and** footer. That is
    a new multi-line pattern: `fleet/diagnostics.Redact` matches only the
    header line (grounding; review R45).
  * Each pattern is a tested case with a planted secret.
  * Attributes on a default-deny list are dropped: paths, tokens, secrets,
    passwords, queries, request and response bodies, prompts, and cookies.
    A key matches when its last dot-separated segment, compared
    case-insensitively, equals a list entry or ends with `_` and the entry
    (`auth_token` matches `token`). Descriptor dimensions are exempt, because
    they are allowlisted by name, so `llm.tokens`' `direction` survives.
  * The counts of dropped, redacted, and truncated fields are kept, never
    the original value.
  * **Schema-bound strings** (full review F12; row S19). An event or state
    payload is validated against its schema first, then redacted, at the
    producer and again at collector ingress. In those payload strings a
    redaction never lengthens the string: a match of 10 bytes or more is
    replaced by `[REDACTED]`, and a shorter match by `*` repeated to the
    match's length. So a payload valid before redaction is still valid after
    it, the construction bound (S17) holds, and nothing is cut or dropped.
    Log, span and metric strings keep the `[REDACTED]` marker, because a log
    record is bounded after redaction.
* **Bounding** (review R14). The encoded log or event record is at most
  16 KiB (0038 budget). A log record is bounded in a fixed order: attributes (at most
  32, string values ≤ 256 bytes), then the error message (≤ 2 KiB), then the
  body, which is cut so that the whole encoded record fits. Truncation is
  structured, with `truncated: true` and the original length, and never cuts
  through a UTF-8 sequence or JSON.
  * **The last step** (full review F11; row L3). The caps above are in
    source bytes, and the 16 KiB cap is on the encoded record: 32
    attributes of 256 control characters each encode to about 49 KiB as
    `\u00XX` escapes. If the record still exceeds the cap with an empty body,
    attributes are dropped from the last one backwards, each counted in
    `droppedAttributes`, and then the error message is cut, structured as
    the body is.
  * **An event is bounded by construction** (owner ruling, 2026-12-12; row
    S17). Its payload is never cut, because a cut payload would fail its
    schema. `cssa.catalog.put` computes each event schema's maximum encoded
    size: every field present at its cap, each string at its `maxLength` in
    bytes with every byte at JSON's worst-case six-byte `\u00XX` escape, each
    array at 64 items, plus the largest record envelope the A.1 and A.2 caps
    allow (`scope.version` and the event `name` are capped there; full
    review F13). Payloads have no nested objects (section 3), and a
    redaction never lengthens a payload string (above), so the computation
    is complete. A schema whose maximum
    exceeds 16 KiB is refused with 3005 and the field path, as row S13
    refuses a schema outside the profile.
  * **An event carries no free attributes** (owner ruling, 2026-12-12; row
    S18). Anything it needs is a field of its payload, so the bound above
    covers the whole encoded record. `Emit` refuses an event record with
    attributes with `ErrInvalid`, and the collector rejects one as
    `invalid_record`, never retryable.
    So no valid event can be oversized, and nothing is cut or dropped.
* **Groups and reserved fields** (review R6). Attributes cannot overwrite
  envelope fields. slog groups are preserved as nested objects in a log
  record's `attributes`, at most 4 levels deep, never flattened, so the
  `testing/slogtest` cases pass. A group or key name is any UTF-8 string of
  at most 64 bytes, escaped at presentation; the strict key pattern of
  Appendix A.1 applies to metric dimensions and to non-log kinds.
* **slog value kinds.** `KindString`, `KindBool`, `KindFloat64` and
  `KindInt64` map to their JSON types. A `KindInt64` or `KindUint64` value
  outside the I-JSON bound becomes its decimal string, so its digits are
  kept and its type is not. `KindDuration` becomes seconds as a double.
  `KindTime` becomes an RFC 3339 string. `KindGroup` becomes a nested object.
  `KindLogValuer` is resolved first. `KindAny` becomes the value's `error`
  text for an error, and otherwise its `fmt` `%v` text, bounded and redacted.
* **No synchronous network or file I/O in `Handle`.** Each sink is a bounded
  worker with its own deadline, and a stalled sink never blocks another sink
  or the caller.
* **Emergency path.** Before `cssa.New` returns, and after the engine fails,
  a minimal sanitized stderr writer is used. It is not a second observability
  system. Between `New` and `Run`, records queue (section 4, "Lifecycle").
* **Child stderr** (0038 "Handler contract"; full review F6; row L8). The
  gateway captures each child's stderr and panic output through a bounded
  line adapter, stamps it with the trusted managed-server source, and stores
  each line as a log record:
  * in that managed server's `logs` ring, at a ring position the ring's
    writer assigns (section 9), with scope `stderr` and the spawn's **child
    generation**, the child process generation that the credential table
    binds (section 7), which the gateway holds for every spawn it starts;
  * with the child's `instanceId` only once a hello of that child has bound
    one (section 7; delta check D-5). A line written before that hello, or
    by a child with no CSSA engine, has no `instanceId`;
  * with no `seq`: captured lines sit outside the producer's sequence and
    dedup, so they never collide with the child's own log records. A line
    the adapter drops, or that an eviction removes, is counted, with no gap
    range;
  * redacted once, by the same policy, and written to the fleet log file.
  * A child that forwards logs (its engine opened the `logs` profile,
    section 6) keeps its optional stderr sink off, so no record reaches the gateway
    twice. Its stderr then carries only the emergency path's lines, panics,
    and output that bypasses its engine, and the adapter takes every line as
    a body, never parsing it.
* **Log volume as a metric.** `cssa.log.records{severity}` is incremented by
  the handler with no producer code, so silence is as visible as a storm
  (0038 C3).
* **Stdout** stays reserved for the business protocol and is never a log
  sink.
* **`get_internal_logs`** (review R46). `cssamcp.RegisterInternalLogsTool(server,
  reader, domain, opts)` registers the tool over the redacted ring. The tool
  name and its text output are unchanged for existing callers.
  `fleet/diagnostics.RegisterTool(server, buffer, …)`, whose signature takes a
  `*Buffer`, keeps working and is marked deprecated. Each adopter moves at its
  cutover, and the last cutover deletes it.
* **Who reads fleet logs** (owner ruling **Q10**, option V1).
  * The dashboard and `analyze_system_logs` see every source, as the shared
    file gave them before.
  * The gateway's `get_internal_logs` gains an optional `source` member: a
    managed-server name, `magictools` for MagicTools' own source (a name
    0047 reserves), or `*`. It defaults to the serving process's
    own source, so existing callers see what they saw. A child's copy of the
    tool has only its own ring. It declares the same input schema (A.11):
    no `source` and `*` both read that ring, and any name, `magictools`
    included, is a tool error naming it, because a child's reader holds no
    other source (row L19).
  * Every record from a producer process has been redacted twice, in the
    producer and at collector ingress. MagicTools' own records and the
    captured child stderr are redacted once, by the same policy, because they
    never cross ingress (full review F7).

### 6. Wire protocol (`cssa/1`)

**Transport.** It uses two shared fleet packages:

* `fleet/internal/ipc`, from 0044 section 7:
  * **Linux and macOS:** a Unix-domain socket, `0700` before `bind`, with the
    peer UID check.
  * **Windows:** a `go-winio` named pipe with a current-user SID descriptor
    and a random name drawn once per collector process (the endpoint nonce
    below). Remote clients and squatting are refused.
  * Local-only on every platform, and cgo-free.
  * There is no loopback fallback. 0038's recommended binding listed "an
    optional authenticated loopback fallback"; the owner dropped it (ruling
    **Q12**), because sockets and named pipes work on every supported OS.
* `fleet/internal/frame`: a 4-byte big-endian length prefix, JSON-RPC 2.0,
  and the ceiling checked before allocation, shared with HFSC. This amends
  0038's newline-delimited frames, by owner ruling **Q11**: both fleet
  protocols use one codec and one "bound before allocate" rule.

* The endpoint is `<cssa-root>/instances/<id>/run/cssa.sock` on Linux and
  macOS, and `\\.\pipe\<namespace>-cssa-<instance-id>-<endpoint-nonce>` on
  Windows. It is separate from HFSC's endpoint and has its own capacity (0038,
  0039: a CSSA outage must not affect HFSC, and a transfer must not delay
  telemetry).
* **The endpoint lives as long as the collector process** (full review F10;
  row D5). `<endpoint-nonce>` is 128 random bits drawn once per collector
  process, the rule 0044 section 7 gives HFSC's per-start pipe token, named
  differently here so it is not mistaken for the receiver generation. An
  in-process collector restart keeps the listener and the endpoint on every
  platform, so a child's `MCP_CSSA_ENDPOINT` stays valid and only the
  receiver generation changes.
* **Two things are called a generation here**, and this record keeps them
  apart: the **receiver generation** (A.1, A.4; "generation" alone means
  this), which changes at every collector restart, and A.9's
  `childGeneration`, the spawn a producer credential is bound to. The
  Windows pipe token, which 0044 calls a generation for HFSC, is the endpoint
  nonce above and neither of them.
* **Socket path length** (review R35). On macOS the default socket path is
  about 114 bytes for an 8-character account name, over Darwin's 103-byte
  limit, so 0044's short-path fallback is the normal path there. The gateway
  passes the endpoint it actually bound to each child in `MCP_CSSA_ENDPOINT`,
  so no child derives it. Named pipes have no such limit.

**Profile.** JSON-RPC 2.0, with these rules:

* No batches (`-32600`).
* **Notifications.** The collector processes exactly one client
  notification, `cssa.heartbeat` on a producer's default session, and closes
  the connection on any other that a client sends (crypto review K9). The
  collector itself sends `cssa.changed` to reader sessions and `cssa.closing`
  to a session it is about to close. This replaces A.6 step 6's
  "notifications → close" for CSSA (Appendix A.9).
* Request IDs are non-empty strings of at most 64 bytes (review R44).
* Parsing uses `encoding/json/v2` (duplicate names and invalid UTF-8
  rejected), `RejectUnknownMembers`, and a nesting pre-scan limit of 32.

**Methods.** Their DTOs are in Appendix A.4.

| Method | Form | Role and invariant |
| :--- | :--- | :--- |
| `cssa.hello` | request | Handshake step 1 (7). Offers `protocols` (`cssa/1`), exactly one profile (`default` or `logs`), the `credentialId`, the schema hash, the producer's `instanceId` and `expectedIntervalSeconds`, all inside the transcript (Appendix A.9). The role comes from the credential, never from hello |
| `cssa.auth` | request | Handshake step 2. Returns `sessionId`, the receiver generation, and the negotiated limits (frame, batch, dedup window, maximum outbox) |
| `cssa.catalog.put` | request | Atomically registers descriptors, event and state schemas, and manifests. Idempotent by content hash. A conflict is rejected with the conflicting ID. Precedes any export of records that use it |
| `cssa.export` | request | One bounded batch from the session's source. Returns compressed dispositions: accepted `seq` ranges, duplicates, and rejections with reason and retryability, plus a cursor and `durability: "volatile"` |
| `cssa.heartbeat` | notification | Liveness when the producer is idle. Never an acknowledgement |
| `cssa.snapshot.get` | request | Reader role. An immutable view with watermark, `asOf`, freshness, and gaps |
| `cssa.records.read` | request | Reader role. A bounded cursor page; an expired cursor or a generation change is an explicit error (3011, 3012) |
| `cssa.series.read` | request | Reader role. Windowed metrics with reset-aware derivations |
| `cssa.subscribe` / `cssa.unsubscribe` | request | Reader role. Bounded change subscription |
| `cssa.changed` | notification | Collector to reader: a wakeup hint carrying a watermark, never data |
| `cssa.closing` | notification | Collector to any session, just before the collector closes it: `reason` `superseded`, `revoked` or `shutdown`, optional `retryAfterMs`. The client backs off and never answers (crypto review K4) |
| `cssa.logs.append` | request | Producer, log session only. One log batch (section 6, "Log channel"). Returns the same compressed dispositions as `cssa.export` |
| `cssa.logs.setLevel` | request | **Collector to producer**, log session only. Changes the producer's admission floor: a dial with a relative TTL, a new configured floor, or a restore. The producer replies with the dial's floor (`minSeverity`) and the floor in force (`admissionFloor`), which pressure may make quieter (section 8; owner ruling Q26). Semantics and DTOs: 0047 section 9 and Appendix A.2 |
| `cssa.control.setLevel` | request | Control role only (section 7). The dashboard asks the collector to dial or restore one target's level. Semantics, audit and DTOs: 0047 sections 4, 7 and 10 and Appendix A.1 |

**Errors.** Standard JSON-RPC codes cover malformed traffic. CSSA uses
positive application codes 3001–3014 (Appendix A.5), disjoint from HFSC's
2001–2012 and from MCP's negative range.

**Log channel** (owner ruling **Q10**; report options C1 and F1).

* **A dedicated connection.** A producer that forwards logs opens a second
  connection to the same endpoint, offering `profiles: ["logs"]` in hello.
  Its first connection offers `profiles: ["default"]`. Both authenticate with
  the same credential, and A.9 allows one live session per credential **and
  profile**.
  * Only a server that forwards logs may open a log session: the credential
    table's `logsAllowed` is part of A.9's `usable`, so any other credential
    offering `logs` gets the dummy key (crypto review K12). `logsAllowed` is
    set for every orchestrated server (owner rulings Q23 and Q28): whether a
    server is cut over is observed after its spawn, never known at minting.
    In v1 the gateway mints a producer credential only for an orchestrated
    server, so every producer credential has it, and the table keeps it as
    the gate.
  * The collector serves each log session with its own reader goroutine,
    ingress budget and ring.
  * A log burst therefore never queues ahead of a heartbeat, a metric batch,
    or a catalog call on the default connection. One byte stream cannot give
    that guarantee, whatever its application-level priorities.
  * A log session accepts only `cssa.logs.append` from the producer, and
    `cssa.logs.setLevel` and `cssa.closing` from the collector. A default
    session accepts no log records.
* **The record schema** maps one-to-one onto the OTLP Logs Data Model
  (Appendix A.2, `log`):
  * OTLP's Timestamp, SeverityNumber and SeverityText, Body, Attributes,
    TraceId, SpanId and TraceFlags, and EventName map to CSSA members of
    the same meaning. Timestamp is optional in both: a log record whose slog
    time is zero has no `time` (full review F15).
  * The correlation members every record may carry, `parentSpanId`,
    `sessionId` and `operationId` (section 3), are `LogEntry` members too,
    so a forwarded record keeps them (full review F16; row W16).
  * ObservedTimestamp is `observedTime`, which the collector stamps.
  * Resource is never sent on the log channel. The collector stamps the
    managed-server name from its credential table and the `instanceId`
    bound at the log session's hello (crypto review K11; row W12).
  * InstrumentationScope is a per-batch `scopes` table that records
    reference by index, as OTLP groups ScopeLogs.
* **The frame.**
  * `cssa.logs.append {sentAt, firstSeq, scopes[], records[], gaps?}`.
    Record *i* has `seq = firstSeq + i`, so no record carries its own
    sequence number (Appendix A.4).
  * The log channel's sequence is separate from the default channel's, and
    dedup, gaps and dispositions work per instance and channel (section 8). A
    batch carries a contiguous run of the log sequence: a record shed before
    sending ends the batch, and the next batch reports its `seq` in `gaps`
    with reason `shed` (section 8; row W13).
  * **Trailing loss** (row W15). When the log exporter has shed records and
    has nothing else to send, it sends a `cssa.logs.append` with no records
    and only a `gaps` list, on the 200 ms flush timer. `records` may be
    empty only when `gaps` is present; both empty is 3005 `invalid_record`
    (Appendix A.4). In a gaps-only append, `firstSeq` is the `seq` the next
    log batch will start at, the producer's next unsent `seq`, and it bounds
    the append's ranges (section 8, "Gap report edges").
  * A batch is flushed at 256 records, 64 KiB encoded, or 200 ms, whichever
    comes first. 200 ms is the OpenTelemetry Collector's default batch
    timeout. An ERROR or FATAL record flushes the batch at once.
  * There is no compression in v1: local IPC bandwidth is not the
    bottleneck, and `compress/flate` would cost CPU on every batch. Hello's
    `encodings` keeps `deflate` reserved.
* **Flow.** Requests are pipelined: at most 4 `cssa.logs.append` requests are
  in flight per log session, each answered with dispositions.
  * A rejected record is named with its reason and, as in OTLP's partial
    success, never retried.
  * A retryable error (`busy`, a dropped connection) replays the unacknowledged
    batches unchanged (section 8).
  * When the window is full, the log exporter's queue absorbs the excess,
    under the section 8 pressure policy, and never blocks the caller.
* **Signaling** (owner ruling **Q10**, option G3; supersedes Q3's deferral).
  * **Who gets what at spawn** (owner rulings **Q23** and **Q28**,
    2026-12-13; full review F18; row L15). The registry signal is the
    existing `ORCHESTRATOR_ENABLED: "1"` in the server's registry entry, a
    key that 0038 and 0044 introduce and no Go source reads yet. A spawn by
    the primary MagicTools (section 7, "Primary and secondary") of an
    orchestrated server gets the CSSA variables `MCP_CSSA_ENDPOINT`,
    `MCP_CSSA_CREDENTIAL` and `MCP_CSSA_LOG_LEVEL`, and its credential has
    `logsAllowed`. Until the last cutover it also gets the legacy log
    variables ("Legacy" below). A server that speaks CSSA uses CSSA and
    ignores the legacy variables. A server that does not has no CSSA engine
    and no log channel, and uses the legacy variables. Any other spawn gets
    no CSSA variable: a server that is not orchestrated exports nothing
    upstream (section 7, "Activation"), and a secondary's children get none
    (row A23).
  * **Cut over** (owner ruling **Q28**, 2026-12-13). A managed server is cut
    over when its current instance has opened a CSSA session. The gateway
    observes it; no configuration states it, and nothing at spawn decides
    it. A new instance is not cut over until it opens one. 0047 reports a
    running server that is not cut over as `not_cut_over`.
  * **The child-side signal.** A child opens the `logs` profile whenever
    `MCP_CSSA_LOG_LEVEL` is present. `cssa.ExporterOptionsFromEnv` (A.7)
    reads the three variables and sets `ExporterOptions.Logs` from the
    third, so no child carries a separate switch.
  * `MCP_CSSA_LOG_LEVEL` is the child's initial admission floor: the
    fleet-wide **configured level**, resolved as 0047 decides (`mcpLogLevel`,
    else `logLevel`, else `INFO`; the per-entry `logLevel` stays unread).
    The gateway always passes the resolved value,
    so the variable always names a level. It holds `TRACE`, `DEBUG`, `INFO`,
    `WARN` or `ERROR`, as MagicTools' configuration does, mapped by section
    5's severity rule. A present value that is not one of those names means
    `INFO`, and the producer logs one warning (re-check follow-up 8). A
    missing value with `MCP_CSSA_ENDPOINT` present opens no log session, and
    the producer logs one warning. With no CSSA variable at all (a server run
    standalone, or a spawn that gets none) there is no warning and no log
    channel (delta check D-5).
  * Every later change of a producer's level, by the configured level, the
    dashboard dial or the agent's dial, is decided in
    [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md):
    targets, TTL, precedence, restore, lifecycle, relay and audit. It
    reaches a producer as `cssa.logs.setLevel` on the log session.
* **Legacy** (owner ruling Q28). `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL`
  go to every spawn until the last cutover, which deletes them; a server
  that speaks CSSA ignores them. From section 14 step 3, `MCP_LOG_FILE`
  names the legacy file, never the fleet log file (section 5; row L20).

**Schema identity.** Go DTOs in `cssa/wire` and `cssa` are the single source
of truth.

* Generated JSON Schema 2020-12 documents, with `$id`
  `https://github.com/maccavelli/mcp-server-magictools/fleet/cssa/schema/1/<Type>.json`,
  are committed and embedded.
* The **schema bundle** is one JSON object whose members are the schema
  documents keyed by their `$id`. The **schema hash** is SHA-256 over the
  canonical form of that bundle, published with the artifacts and negotiated
  in `hello`. `catalogHash` and the dedup content hash (section 8) use the
  same canonical form (review R39).
* The canonical form is RFC 8785 (JCS), implemented by
  `encoding/json/jsontext.Value.Canonicalize`, and pinned by a committed test
  vector. This amends 0038 G6's sorted-keys form with decimal-string
  integers, by owner ruling **Q11**.
* **Compatibility across releases** (owner ruling **Q5**; review R15). The
  collector accepts a declared set of exact schema hashes: the current
  release's and the previous release's. That is 0038's "exact accepted schema
  identities". So one additive change does not force a lockstep release of
  every adopted server. A hash outside the set fails `hello` with 3002
  `schema_mismatch`, with no aliasing or coercion. The check uses the hello
  alone, before the credential lookup, and is the same for every credential
  state and role, readers and control sessions included, so 3002 never says
  whether a credential exists (crypto review K3). Records from an N−1 source
  are validated against the N−1 DTOs and stored under their own descriptors.
* A golden test pins the DTOs to Appendix A.

### 7. Authentication and source binding

**The handshake is 0044 Appendix A.6's construction** (HMAC-SHA-256 over a
length-prefixed transcript, mutual proofs, a dummy key for unknown
credentials), run by `fleet/internal/handshake` with protocol labels
`"cssa/1 transcript"`, `"cssa/1 server proof"`, and `"cssa/1 client proof"`.
The first draft said "unchanged". The review showed that A.6's grant model
does not fit CSSA (review R2):

* A.6 caps a grant at 4 sessions over its life, and the newest session closes
  the older one. That locks a producer out after 4 reconnects, and makes a
  second dashboard close the first.
* A.6 needs `grantId` and `expiresAt`, which the CSSA credential did not
  define.
* `role`, `schemaHash` and `expectedIntervalSeconds` sat outside A.6's
  transcript, so they were unauthenticated.
* A.6 step 6 closes a connection on any notification, which would close
  every heartbeating producer.

**Appendix A.9** therefore specifies the CSSA delta to A.6. HFSC's A.6 is not
changed. The delta is:

* a credential ID;
* the role, bound in the credential table and never taken from hello;
* the extra hello members added to the transcript under new labels;
* a lifetime predicate with a reconnect rate limit instead of a session cap;
* profile selection from the offer alone, with each role's allowed profiles
  inside the `usable` predicate;
* concurrent reader sessions, and a control role;
* the CSSA notification allowlist.

The 0044 cryptographic review covered short-lived, per-call grants. The A.9
delta (long-lived credentials, many sessions, a shared reader credential,
profiles, a control role, and extra transcript members) had its own focused
cryptographic review on 2026-12-12. It found the construction sound with
fixes, and every finding is folded (More Information, "Cryptographic review
disposition").

* **Producer credential.** It is **per spawn**: a `credentialId` (32 hex) and
  a 32-byte secret, minted by the gateway when it spawns a child, and bound in
  the collector's table to (managed server name, child process generation,
  PID, role `producer`, and `logsAllowed`: set for an orchestrated server,
  Q23, Q28).
  It is valid for the child's life and revoked when the child exits. It has
  no `expiresAt` (A.9; crypto review K8).
  * It reaches the child as one environment value,
    `MCP_CSSA_CREDENTIAL=<credentialId>.<secret>`, beside `MCP_CSSA_ENDPOINT`
    (owner ruling **Q1**). The host's `main` reads it once through
    `cssa.CredentialFromEnv()`, which parses it, calls `os.Unsetenv`, and
    returns a self-redacting `Credential`. A malformed value is an error and
    is never logged.
  * Under the same-user threat model, the environment exposes no more than
    the stdio pipe does. It works on Windows, where `exec.Cmd.ExtraFiles` does
    not.
  * Unsetting covers the Go process's own children only. A launch wrapper
    such as `npx` or `uv` that starts the Go server has already passed the
    value to any other child it starts (review R47). Under the same-user
    threat model that exposes nothing new, and source binding still ties the
    session to one spawn.
* **Source binding.** On a verified producer session, the collector:
  * stamps every record with the **managed server** name from its own table;
  * keeps the producer's `source.serviceName` as a claim only;
  * binds the session's `instanceId` at `hello`, inside the transcript, and
    rejects any record or heartbeat with another (review R41);
  * records the peer PID: `SO_PEERCRED` on Linux, `LOCAL_PEERPID` on Darwin,
    and `GetNamedPipeClientProcessId` on Windows.
* **The peer PID is diagnostic only** (owner ruling **Q7**; review R4). It
  is recorded and shown in source status and diagnostics, and the per-spawn
  credential is the gate, as in 0044 section 7. This replaces 0038 H1's
  refusal of a peer whose PID is not a live spawned child: wrappers such as
  npx and uv make the connecting process a grandchild, and containers hide it.
  The first draft's "or one of its descendants" is withdrawn.
* **Reader and control credentials.** Each is a `credentialId` and a 32-byte
  secret, stored together as JSON in `<instance>/run/reader.json` or
  `<instance>/run/control.json`.
  * Each file is created with mode `0600` at open (`O_CREAT|O_EXCL`, never a
    `chmod` after the write) inside the `0700` run directory, with a
    user-private DACL on Windows. It is written atomically before the
    endpoint accepts connections (crypto review K13; row A20).
  * Both are minted per collector process and revoked when that process
    ends. An in-process collector restart keeps them, as it keeps the
    producer credentials (row D5; crypto review K8).
  * A reader credential admits up to 8 concurrent sessions. There is no
    newest-wins rule, so several dashboards read at once (row A11).
  * Reader sessions may only read, and producer sessions may only export.
    A method outside the session's role is refused with 3009 `forbidden`
    (review R27).
  * Per 0038, the read scope is "assigned scope": the local reader sees
    every source in its collector.
  * A control credential admits up to 2 concurrent sessions, one per open
    dashboard process, and may call only `cssa.control.setLevel`. A third
    dashboard process gets 3001 `busy` for a control session and still
    reads (row A21). Only the dashboard process holds it (owner ruling Q13, carried in
    0047 as row U2): no MCP tool reads `control.json`, and gate A15 fails on
    any path from a tool handler to it. The agent's dial (0047) runs in
    process and needs no session (K15).
* **Primary and secondary** (owner ruling **Q24**, 2026-12-13; full review
  F9; row A23). "Primary" and "secondary" are defined in 0044 section 14:
  an instance whose primary-endpoint bind succeeds, decided before its first
  child spawn, is the primary; every other instance, a stdio-mode one
  included, is a secondary, and no secondary is ever promoted. Only the
  primary runs the collector, mints CSSA credentials, opens the CSSA
  endpoint and writes `current.json`. A secondary keeps its own local engine
  but runs no collector, and its children get no CSSA variables, as 0044's
  secondaries keep their own store but run no broker and pass no HFSC
  endpoint (degraded mode). So two instances never write `current.json`, and a
  secondary's children are absent from the fleet view.
* **Dashboard discovery** (review R17). The primary collector writes
  `<cssa-root>/current.json`, atomically (temporary file, sync, rename),
  holding `{instanceId, endpoint, readerCredentialPath,
  controlCredentialPath}`. A dashboard of the same user reads that pointer
  and then the credentials (re-check follow-up 7; row A22). A pointer whose
  instance is dead is ignored, and the dashboard reports the collector as
  unavailable.
* **Never a fallback.** An authentication or schema failure never falls back
  to UDP, MCP notifications, HFSC, tool-result telemetry, or an
  unauthenticated socket. The producer keeps local collection and reports
  `upstream: unavailable` (8).
* **Activation.**
  * Upstream export needs `ORCHESTRATOR_ENABLED: "1"` in the server's
    registry entry **and** a provisioned credential. Log forwarding follows
    from the same two for a server that speaks CSSA (owner rulings Q23 and
    Q28); it is never configured apart from them.
  * Local CSSA (the engine, ring, and local dashboard) is enabled by the
    server's own configuration, independently.
  * `MCP_ORCHESTRATOR_OWNED` authorizes nothing.

### 8. Delivery, ordering, and pressure

**The guarantee** is bounded best-effort delivery: acknowledged, with
duplicate suppression within one receiver generation. It is **not** durable
and not exactly-once.

* An acknowledgement means the batch was validated, appended, and applied to
  the materialized views. It does not mean `fsync`.
* A collector restart changes its generation and makes the boundary visible.

**Exporter** (`cssa/export`):

* It keeps a bounded outbox of unacknowledged batches, with deadlines,
  jittered exponential backoff (100 ms doubling to 30 s), and explicit
  retryable errors.
* It never re-sends accepted items because a different item was rejected.
* **A sent batch is immutable** until it is acknowledged or dropped (review
  R11). Immutability covers `records`, `firstSeq`, `gaps` and `catalogHash`:
  a replay carries the same records, with the same `seq` and content.
  `sentAt` is not covered. It is re-stamped on every send, as A.1 defines
  it, so a replay after a backoff is not read as skew (full review F3; rows
  D7, D10).
* A batch holds at most 256 records **and** at most the negotiated frame
  size minus a 4 KiB envelope reserve, whichever limit is reached first. The
  exporter closes a batch at either limit (review R49).
* **Invariant:** the outbox record count is at most the negotiated dedup
  window, checked at `auth`. A producer that cannot satisfy it shrinks its
  outbox (0038 G4). The outbox also has its own byte cap (Sizes).
* Order is per producer. Descriptors are published before samples.
* A catalog replay on reconnect is idempotent.

**Collector dedup.**

* The collector keeps, per **(managed server, `instanceId`, channel)**
  within a receiver generation, `seq → SHA-256(canonical record)` for the
  last 8,192 sequence numbers (full review F5; row D15). A respawned child
  has a new `instanceId`, so its `seq`, which restarts, lands in a new window
  and is never `too_old` or a conflict against the old instance's. An
  instance's windows are freed when its credential is revoked. The window is
  bounded by count only, about 0.5 MiB per instance and channel, and never
  stores record content (review R14).
* The hash is over each record, never over the frame: the RFC 8785 form of
  the wire record as received, after ingress redaction and before the
  collector stamps the stored members (A.2). A replay with a re-stamped
  `sentAt` therefore hashes the same.
* A replayed `seq` with an identical hash is a duplicate; the same `seq` with
  a different hash is rejected as invalid.
* Records below the window's low watermark are rejected as `too_old`, never
  re-accepted blindly.
* Gaps are reported, never read as delivery. Each gap carries a reason:
  `superseded` (coalesced before sending, below), `shed`, `rejected`,
  `evicted` (section 9), or `unknown`. Only `unknown` is presented as
  possible loss.
* **Who reports a gap's reason** (row W13). Only the producer knows why it
  never sent a `seq`, so it reports `superseded` and `shed` ranges in the
  `gaps` member of its next `cssa.export` or `cssa.logs.append` on that
  channel (Appendix A.4), once per range. The collector stores each range
  with that reason. It adds `rejected` and `evicted` itself. A missing `seq`
  that nobody reported is `unknown`. On the log channel, a shed with no later
  batch to carry it is reported by a gaps-only `cssa.logs.append` (section 6;
  row W15).
* **Gap report edges** (full review F23; delta check D-1; row W17).
  * A reported range must lie wholly below the batch's bound and must not
    include any `seq` carried in the same batch. The bound is the highest
    `seq` the batch carries; in a gaps-only `cssa.logs.append`, which carries
    none, it is the batch's `firstSeq`, the producer's next unsent `seq`. A
    range that reaches the bound or lies above it, or that includes a `seq`
    of the same batch, is 3005. So a default-channel batch may report a
    coalesced `seq` that lies between its own records (row D10), and on the
    log channel, whose batches are contiguous, every range ends below
    `firstSeq`.
  * Numbers in a range that the collector already accepted in an earlier
    batch keep their records; the report is ignored for those numbers and
    counted, never refused.
  * A range reported again is ignored.
  * A batch dropped from the outbox after it was sent may have been
    accepted. The producer reports as `shed` only the numbers never
    acknowledged; for any of those the collector accepted after all, the
    rule above keeps the records.
  * A range the collector first marked `unknown` (for example from a
    heartbeat's `seqHighWater`) is re-labelled with the reason of a later
    report that names it.

**Liveness** (0038 G3; review R21).

* `hello` declares `expectedIntervalSeconds`, from 2 to 30.
* When idle, the exporter heartbeats at the declared interval on its
  default session, so an idle source never goes stale. A log session never
  heartbeats: its `heartbeatSeconds` is 0, and a heartbeat on it closes the
  connection (A.9 step 6; full review F4; row W14). Its export cadence (1 s) may be shorter than the
  interval, never longer.
* A source is **stale** after three missed intervals. Its last-known state is
  kept with a badge, never turned into a zero.

**Clock skew** (0038 G6; review R10). Every `cssa.export` and
`cssa.heartbeat` carries the producer's `sentAt`. The collector compares
`sentAt` with its receive time. Beyond 5 seconds, every record of that batch
is flagged as skewed (the stored member `skewed`, Appendix A.2) and placed by receive time, and the original timestamps
are kept untouched, as 0038 G6 specifies. Other records are placed by their
own `time`. The one refinement of G6 is the comparison point: G6 compares each
record's `time`, and this compares the batch's `sentAt`. That stops a
replayed outbox, whose records are old by design, from being misread as skew.
The owner accepted the refinement on 2026-12-12.

The per-record `skewed` member is fixed when the record is stored. A
source's status also carries `Skewed` (A.7, `query.SourceStatus`): `true`
while the latest `cssa.export`, `cssa.logs.append` or `cssa.heartbeat`
received from that source, on either channel, had a `sentAt` more than 5 s
from its receive time, and `false` once a later one is within 5 s. It
reports the source's clock now, and never changes a stored record (row
D14).

**Late samples** (0038 G4). A metric sample whose `time` falls in a window
bucket closed more than one bucket width ago is not placed. It is counted in
`cssa.late_samples` and the bucket stays closed. For cumulative sums and
histograms the next accepted sample still carries the total, so a late
sample costs resolution, never the total. Logs, events and spans go to the
ring, not to windows, and are never late.

**Pressure policy**, in order (0038 C4):

| Condition | Treatment |
| :--- | :--- |
| Cumulative metric pending per series | Coalesce, before sending only: the latest total replaces queued ones, and the replaced `seq` numbers are reported as `superseded`. A sent batch is never rewritten |
| Latest entity state | Replace the queued older revision, before sending only, with the same `superseded` report |
| Logs, events, spans | A bounded queue with reservations. ERROR and FATAL have a reserved share. Drops are counted per kind and severity |
| Control and catalog traffic | A separate small budget, so a log storm cannot starve recovery |
| Above the high-water mark | First lower DEBUG admission, then lower the export frequency, then shed. Each step emits a `cssa.policy.changed` event, and the policy is restored after recovery. How the DEBUG step composes with a log-level dial is below (Q26) |
| One noisy source (collector) | Per-source byte, record, series, and entity budgets, with fair round-robin ingress |
| Slow reader | Bounded pages. A lagging subscription is told to re-snapshot, and producers never block |
| Collector unavailable | Local collection continues; bounded retry; `upstream: unavailable` and the last-success time are exposed |

**Pressure and the log-level dial** (owner ruling **Q26**, 2026-12-13; full
review F22; row P2). Both set a producer's log admission floor. Pressure
wins while it lasts:

* The floor in force is the quieter of the level floor and the pressure
  floor. The level floor is the dial's floor while a dial is in force, and
  the configured floor otherwise (0047). The pressure floor exists only
  while the "lower DEBUG admission" step holds, and is `INFO`.
* The dial stays recorded under pressure: its level and its TTL are
  unchanged, and its TTL keeps running.
* Each `cssa.policy.changed` event reports the floor in force in its
  `admissionFloor` (A.8).
* On recovery the pressure floor is removed, and the floor in force returns
  to whatever dial or configured floor is in force then. A dial that ended
  during the pressure is not brought back.
* The producer's reply to `cssa.logs.setLevel` carries `admissionFloor`, the
  floor in force, beside `minSeverity`, the dial's floor. That DTO is
  0047's (Appendix A.2).

**Accounting ownership** (0038 F5).

* CSSA is never the authoritative path for quotas, approvals, or tool
  success. Existing synchronous ledgers stay authoritative, and CSSA exports
  their measurements (0038).
* Dropped telemetry never changes application behaviour (row D9).
* **The token breaker reads the LLM pool's ledger** (owner ruling **Q6**,
  option L1; review R3).
  * The pool is the physical caller for shared LLM spend, and it meters each
    call synchronously, per server and in total (report F3). The breaker
    reads the pool's total, including the persisted quota. That is the owner's
    2026-12-10 ruling, 0025 B6: one ledger, including backplane spend.
  * The `token_spend` text carrier is retired. No producer has ever sent a
    non-zero value (report F1), so the breaker counted nothing downstream.
  * A sub-server's calls to its own provider keys, outside the pool, are not
    the shared budget. They are CSSA telemetry, `llm.tokens` with
    `provenance`, never a breaker input.
  * Because the breaker no longer depends on anything a child reports,
    telemetry loss cannot change it (row D9).

### 9. Storage and the read API

**Root.** It is `hfsc.DefaultRoot`'s sibling: `<UserCacheDir>/<namespace>/cssa/instances/<id>/`,
with the same instance, lock, `VERSION`, and dead-instance rules as 0044
section 4. Each process owns its instance, and only that process writes its
stores.

**Three stores per engine** (0038):

1. **Record rings,** one per source **and channel** (`default` and `logs`,
   section 6). Locally that is the server's own pair; at the gateway, every
   source has its own pair (0038 C6; row W6). The two channels' `seq` ranges
   overlap, so they never share a ring.
   * **Ring position** (full review F1; row R12). Each ring has its own
     logical position, assigned by the ring's single writer at append,
     strictly increasing, and never reset within a receiver generation. A
     respawn, a new `instanceId`, or a captured stderr line takes the next
     position like any other record. `seq` stays a record member, with
     `instanceId`, for dedup and producer gaps only, and is never a
     position.
   * Records are kept in memory. Each ring record carries a format version,
     a length, its ring position, its `instanceId` (on a captured stderr
     line, only once known, section 5), its `seq` (never on a captured
     stderr line), a captured stderr line's child generation, the kind, the
     generation, and a
     **CRC32C** (`hash/crc32.Castagnoli`, corruption detection only), as
     0038 G6 specifies. The review questioned a checksum on a heap ring
     (R34). It is kept: it is 0038's choice, it catches encoder and
     slice-reuse defects, and it carries over unchanged if a mapped ring
     ever returns. Its test plants corruption through a test-only hook.
   * Wraps are explicit.
   * Readers use **logical cursors**, never byte offsets. A cursor is opaque
     to callers: `<generation>.<ring>.<position>`, base64url-encoded, where
     `<ring>` names the source and the channel and `<position>` is the ring
     position above. A cursor taken before an instance boundary resumes
     after it, with no record repeated and the boundary reported (row R12).
     An overwritten cursor is `cursor_expired`, a restart is
     `generation_changed`, a bad checksum is `corrupt_record`, a record of a
     newer format is `unsupported`, and a ring that does not exist is
     `unavailable`. Each is one error code (Appendix A.5), never also a
     result flag (review R28).
   * **Reader gaps are in `(instanceId, seq)` terms** (full review F1).
     Every gap reason (`superseded`, `shed`, `rejected`, `evicted`,
     `unknown`) names producer sequence numbers of one instance, so a reader
     gap is `{instanceId, from, to, reason}`. An eviction across an instance
     boundary is reported as one gap per instance. Captured stderr lines
     have no `seq`, so their loss is counted, never a gap (section 5).
   * Each ring has an **error partition**, 10 % of its bytes, that only ERROR
     and FATAL records and panic captures may occupy (0038 H3).
2. **Latest state and catalog:** descriptors, manifests, current
   gauge and cumulative values, entity revisions, and last-seen times.
   * Entities expire, or are tombstoned.
   * At most 500 entities and 2,000 live series per source. Excess is
     rejected, and the overflow is counted.
3. **Metric windows:** bounded time buckets (10 s buckets for 1 hour, then
   1 min buckets for 24 hours) holding reset-aware differences and merged
   histograms.
   * Rate needs two compatible samples and a positive interval; otherwise
     the result is "insufficient data", not zero.
   * Percentiles are never averaged, and cumulative samples are never summed.
   * **Memory is budgeted** (review R13). At the series cap, 1,800 buckets
     per series would need about 58 MB of sums, or about 547 MB of
     histograms, per source. So windows have their own byte budget: 16 MiB
     per source and 256 MiB in total at the gateway. A series gets a window
     only while the budget allows. Beyond it, the series keeps its latest
     value and its window reports `status: "unavailable"` with reason
     `window_budget`, counted. Histograms are charged at their real bucket
     size, so a source with many histogram series exhausts its budget sooner.
   * Quantiles are interpolated linearly within the bucket that holds the
     rank, as Prometheus' `histogram_quantile` does. A rank in the overflow
     bucket returns the last finite bound with `status: "lower_bound"`.

**Source lifecycle at the gateway** (review R12).

* Rings (with the channel) and source status are keyed by **managed
  server**, so a respawn
  continues the same ring and the same dashboard. Each new `instanceId` is
  marked in the ring as an instance boundary. Ring positions continue
  across the boundary, so cursors stay monotonic (full review F1).
* Series keys include the instance (0038 "Metrics and descriptors"). The
  series of an exited instance stay readable for one hour, then are evicted.
  Under budget pressure, exited instances' series are evicted first.
* A child stopped on purpose (idle sleep, `reload_servers`) is `stopped`, not
  `stale`. A child that exits without being stopped is `unavailable`.
* When the gateway's total ring cap is reached, the largest ring above its
  per-source share is trimmed first, oldest records first, and the trim is
  reported as a gap with reason `evicted`. The error partition is never
  trimmed for another source.
* **Collector restart.** MagicTools' `serve` process is the stdio parent of
  its children, so a collector **process** restart ends the children too.
  Then the children are respawned with new credentials, and there is nothing
  to replay. The replay case is an **in-process** restart of the collector
  (for example after a collector fault), which keeps the credential table,
  the listener and the endpoint (section 6), and starts a new receiver
  generation. Producers re-authenticate at the same endpoint, on Windows as
  on Linux and macOS, and replay their outbox, and readers see the generation
  boundary (row D5).

**Persistence** (review R22).

* Rings, state and windows are **volatile** in v1. The first draft also wrote
  a cold snapshot at `Shutdown` and loaded it at `Run`. That is withdrawn:
  each process has a new instance directory (0044 section 4), so the next
  process could not find the snapshot, and 0044's janitor deletes dead
  instance directories. 0038 named a cold snapshot only as an optional
  mechanism.
* Long-term history (for example Socratic's 30-day view) is a separate,
  bounded, schema-aware **history adapter**, specified in its own later
  record (owner ruling **Q2**). That record lands before Socratic Thinker's
  legacy history is removed, so the 30-day feature is never lost at cutover.

**Readers.**

* Local readers call `query.NewReader(engine)` in process.
* Out-of-process dashboards use `cssa.snapshot.get`, `cssa.records.read`,
  and `cssa.series.read` with the reader credential.
* No reader copies a whole ring.
* Snapshots are immutable and carry a watermark, the generation, `asOf`, a
  missing-source list, and per-source freshness.

**Sizes** (defaults, configurable):

| Item | Default |
| :--- | :--- |
| Local rings | 16 MiB per process, split evenly between its two channel rings |
| Gateway rings per source | 8 MiB per source, split evenly between its two channel rings, with a 128 MiB total cap |
| Error partition | 10 % of each ring |
| Wire frame | 256 KiB |
| Envelope reserve in a frame | 4 KiB |
| Export batch | 256 records or the frame minus the reserve, whichever comes first |
| Log or event record (encoded) | 16 KiB |
| Catalog put | 64 KiB per item; the frame minus the reserve in total |
| Producer outbox | 2 MiB and 4,096 records |
| Dedup window | 8,192 sequence numbers per instance and channel, stored as hashes; freed when the instance's credential is revoked |
| Live series per source | 2,000 |
| Window budget | 16 MiB per source; 256 MiB in total at the gateway |
| Entities per source | 500 |
| Exited instance's series | Kept 1 hour |
| Reader sessions per reader credential | 8 |
| Subscriptions per reader session | 16 |
| Concurrent handshakes at the collector | 16 pre-auth slots, then a queue of 64 in accept order; when the queue is full, the oldest queued connection is closed to admit the new one, so a stuck client cannot lock the endpoint; a queued connection is closed after 10 s without a slot (0038 H2 with 0044's evict-oldest; owner ruling Q14; crypto review K10) |
| Producer reconnects | 10 admitted sessions per credential in a sliding 60 s window across both profiles, then `busy` with `retryAfterMs`; a refused attempt is not counted and evicts nothing (crypto review K4) |
| Runtime sampler | 2 s |
| Export cadence | 1 s |
| Idle heartbeat | Every `expectedIntervalSeconds` (default 10 s) |
| Log batch | 256 records, 64 KiB encoded, or 200 ms, whichever comes first; ERROR and FATAL flush at once |
| Log appends in flight | 4 per log session |
| Control sessions | 2 per control credential, held by dashboard processes only (owner ruling Q13; K15) |
| Dial levels and TTLs | Decided in 0047 sections 4–6 |
| Fleet-log sink write deadline, relay reply deadline | Decided in 0047 sections 9 and 10 (row V34 there) |
| Outcome signal | 1 KiB encoded |
| Expensive collectors | 15 s, cached, with last success and error |

These are the 0038 candidates, fixed as defaults. P8 benchmarks may amend
them, but only by amendment.

### 10. Collection rules

* **One sampler per engine.** `runtimemetrics` samples heap, resident
  memory, goroutines, GC, and process CPU time on its own schedule, through
  observable instruments. The number of dashboards never changes collection.
  Heap, RSS, host CPU, and process CPU are separate descriptors (0038
  inventory).
* **What each OS can supply** (review R36; 0038: "unsupported RSS stays
  unavailable"). With the standard library and x/sys only:
  * Linux reads resident memory and host CPU from `/proc`;
  * macOS has no `task_info` or `host_statistics` in x/sys, so
    `process.memory.resident` and `host.cpu.utilization` report
    `status: "unavailable"`, reason `unsupported_os`;
  * Windows has `GetProcessTimes` but no `GetProcessMemoryInfo` or
    `GetSystemTimes` in x/sys, so the same two report unavailable there;
  * process CPU time comes from `syscall.Getrusage` on Linux and macOS and
    `GetProcessTimes` on Windows.

  Supplying the missing two needs a later amendment that names a dependency
  or a small `syscall` binding.
* **Expensive collectors are cached** (storage size, document counts, TTL
  horizons). They report their last success time and error, and reads are
  side-effect-free.
* **No business database reads from rendering.** A dashboard reads the
  engine's projections, never a copy of the business database (0038
  MagicDev finding).

### 11. Dashboards

**Standard panels.** Every adopted source gets them from its descriptors:
process and runtime; requests, errors, and latency; connections; logs; and
CSSA health.

**Manifests.** A server's catalog may include **manifests** (Appendix A.6):

* a dashboard ID, a title, and panels with stable IDs;
* each panel is a discriminated union of view and query: `timeseries`
  (`rate`, `increase`, or `value` over descriptor windows), `stat`,
  `histogram` (with merged quantiles), `stateTable`, and `logs` (a severity
  floor and a limit);
* allowlisted filters and `groupBy` dimensions from the descriptor;
* bounded windows (10 s to 24 h);
* **derived series** (an error rate, availability, a success ratio), defined
  once from standard descriptors and computed by the engine (0038 C2). Their
  exact expressions are in Appendix A.8.

**Validation and safety.**

* Each manifest is validated at `catalog.put`: references, compatible
  transforms (`rate` on a gauge or on state is rejected), dimension
  combinations, and result cardinality.
* A manifest's scope is its authenticated source. It cannot read another
  source, run scripts, templates, SQL, or PromQL, load plugins, fetch URLs,
  or render HTML.
* All text is escaped at the presentation layer, including terminal control
  sequences.
* Stale, partial, unavailable, and "not adopted" are explicit badges. Absent
  data is never a green zero.

**Renderers** live outside `fleet/cssa`. MagicTools' TUI dashboard is the
first, reading through the read API. It replaces the mmap and UDP readers
(13).

### 12. Lifecycle and shutdown ordering

`Run` starts the samplers, the sweepers, and the exporter. `Shutdown(ctx)` is
**engine-owned and ordered**, with a deadline at each step (0038 "Shutdown
ordering invariant"):

1. Run the registered **dependent flushers**, such as the HFSC observer
   adapter and the Recall client, registered with `Engine.OnShutdown`.
   Admission stays **open** during this step, so their teardown telemetry is
   captured (0038 "Shutdown ordering invariant"; review R7). They run in
   LIFO order, each under its own deadline: the smaller of 2 s and the time
   left in `ctx`. A flusher that times out is reported and skipped.
2. Stop admission for callers. Late `Emit` calls return `ErrClosed` and are
   counted. CSSA's own diagnostics (the exporters', the sinks' and the
   engine's records about themselves) bypass this gate until step 3
   completes, each counted, as 0038's invariant requires of "exporter
   drains" (full review F2; row X2).
3. Drain and close both exporters, the log channel last so that the
   telemetry exporter's own shutdown logs are sent, reporting the unsent
   counts. The log exporter's own drain records reach the local sinks only,
   because nothing remains to send them upstream.
4. Close the sinks: file, stderr, and host sinks.
5. Join every worker.

A test fails if a dependent component logs after its sink has closed, or if
a flusher's log is rejected. `Close` is idempotent, and `Close` uses
`Options.CloseTimeout`, so flushers get time.

### 13. Trace propagation, tool-call signals, and HFSC

* **Trace context across MCP** (0038 G1; review R5).
  * The gateway writes W3C Trace Context into the outbound tools/call
    **params `_meta`**, using go-mcp-lib's `CallToolWithParams` and
    `RequestMetaObject.Additional`, the same seam as HFSC grants (0044 A1),
    built from 0044's outbound allowlist.
  * **The keys are unprefixed `traceparent` and `tracestate`**, as MCP
    SEP-414 (Final) documents (owner ruling **Q8**). This replaces 0038 G1's
    "prefixed CSSA key" and the first draft's
    `io.github.maccavelli/traceparent`: SEP-414 warns that a namespaced
    `traceparent` "will break traces and log correlation" with other MCP
    tooling. 0044's outbound `_meta` allowlist gains these two keys.
    `baggage` is not sent in v1.
  * `tracestate` travels with `traceparent`, and the trace flags are kept
    (`traceFlags`, 2 hex, in Appendix A.2).
  * **Inbound continuation.** When the upstream client's own tools/call
    carries a valid `traceparent`, the gateway continues that trace, and its
    server span's parent is the upstream span. Otherwise it starts a new
    trace.
  * `cssamcp` extracts and validates the context. An invalid value starts a
    new trace and never fails the call.
  * Spans carry `spanKind`: the gateway's inbound span is `server`, its
    proxied call is `client`, and the sub-server's tool span is `server`.
  * Records emitted under that context carry the trace. Session and operation
    IDs stay separate fields.
* **Tool-call signals** (review R24).
  * `cssamcp` installs its middleware with go-mcp-lib's `Server.Observation`,
    which "surrounds every user-visible operation" (its doc comment). The
    review reports that this includes rejections by the gate,
    authentication and admission, which `UseMiddleware` never sees; P0
    confirms it, because `protocol_error` outcomes depend on it. A host that already uses that slot composes with
    `cssamcp.Wrap(e, next)`, which records into the engine `e`. `cssamcp.Install` never replaces an
    installed observer: it returns go-mcp-lib's error.
  * It records `rpc.server.requests`, the `rpc.server.duration` histogram,
    and a completed `server` span per tool call, with a bounded outcome
    (`ok`, `tool_error`, `protocol_error`, or `cancelled`).
  * The gateway records the `rpc.client.*` equivalents itself from the
    result it received.
  * **The tool-outcome signal is typed `_meta`, version 2** (owner ruling
    **Q6**, option O1; Appendix A.10).
    * The gateway reads one result `_meta` member, the FA17 key
      `io.github.maccavelli/orchestratorSignal`, and decodes it into a closed
      struct with `encoding/json/v2`.
    * It **never parses or rewrites result content**. Today it JSON-decodes
      and re-encodes every text block of every proxied result (report F5).
    * The value is `{v: 2, outcome, reason?, category?, inferred?}`:
      * `outcome` is `ok`, `empty`, `partial` or `degraded`;
      * `isError` stays the only failure bit, as MCP defines it (report S3);
      * a tool declares its outcome with `orchestrator.SetOutcome`;
      * the phrase heuristic of `orchestrator.Classify` remains only as the
        producer's default when a tool declares nothing, and its value then
        carries `inferred: true`.
    * The decoded value feeds `Store.UpdateToolMetrics` and the `outcome`
      dimension of the gateway's `rpc.client.*` metrics, so routing
      intelligence and telemetry read one typed source.
    * CSSA stays non-authoritative: routing reads the decoded value, not a
      CSSA record.
    * An absent signal means `ok` when `isError` is false. An unknown `v`,
      a value over 1 KiB, or a malformed one is ignored and counted, never
      fatal.
    * **Servers that have not adopted version 2** (owner ruling **Q27**,
      2026-12-13; full review F21; rows T7, T9). Two kinds exist today. A
      server still on mcplib emits the text form and no `_meta`. A server
      already on go-mcp-lib emits version 1 in `_meta`, the
      `{success, confidence, intent_context, category}` value that
      go-mcp-lib's `orchestrator.Middleware` writes with no `v` member, and
      no text form (grounding). The gateway keeps the text parse for every
      server that has not adopted version 2, exactly as for servers not yet
      moved, and stops it at that server's adoption; the parse code is
      deleted with the last one. That is 0038 step 7's removal of
      content-signal aggregation, done per server. A version 1 `_meta` value
      is ignored and counted. A server that sends only version 1 `_meta`
      and no text therefore loses its soft-failure signal until it adopts
      version 2, the cost the owner's chosen option states (row Q27).
    * `orchestrator.Owned` stays.
* **LLM usage.** `HFSC_LLM_TRACE` is retired. The physical caller records
  `llm.requests`, `llm.request.duration`, and `llm.tokens` with
  `{provider, model, outcome, direction, provenance: reported|estimated}`.
  A sub-server calling MagicTools' shared pool records a client span, not a
  second token charge.
  * **Attribution** (owner ruling **Q6**, option A1). When the gateway spawns
    a child, it mints a per-spawn LLM credential beside the CSSA producer
    credential. It travels in the existing `MCP_LLM_TOKEN`, beside
    `MCP_LLM_ADDR` (owner ruling **Q17**): the variable keeps its name and
    is now minted per spawn and revoked when the child exits, so a
    sub-server reads it as it does today. As today, a child gets it only
    while the backplane is enabled. The process-wide token is retired (owner
    ruling **Q25**, 2026-12-13; full review F20; row T10): the pool accepts
    only per-spawn credentials, and the auth file keeps `llm_port` for
    diagnostics and no longer carries `llm_token`. No non-test Go code in
    this repository reads the auth file's `llm_token` (search of non-test Go
    files at `2f795ed`, 2026-12-13).
    The pool attributes spend, and
    enforces its
    per-server threshold, by the managed server bound to the credential,
    never by the request's `server_name`, which becomes a claim. The pool
    API is MagicTools' own (`internal/llm`), so the change lands in
    MagicTools alone.
  * MCP sampling, including sampling carried by multi-round-trip input
    requests, is not used. MCP 2026-07-28 deprecates it and tells
    implementations to integrate with provider APIs directly, which is what
    the pool does.
  * Dimension values are bounded (review R42). `model` keeps the first 32
    distinct values per source and maps the rest to `other`, counted.
    `attempt` is `1` to `5`, or `6+`.
* **HFSC.** HFSC's `hfsc.Options.Observer` events (0044 section 13) map to
  CSSA through `fleet/cssa/hfsccssa` (`artifact.transfer.*` metrics and
  events). No digest, URI, name, or byte becomes a CSSA value. CSSA never
  carries artifact bytes, and a log body over its cap is truncated, never
  turned into an artifact automatically.

### 14. Adoption and cutover

**Prerequisites** (review R16).

* `cssamcp` imports go-mcp-lib only. MagicTools runs go-sdk v1.6.1 and
  mcplib v1.4.1 today, and Recall, Socratic Thinker and MagicDev run go-sdk
  with mcplib. So each step that uses `cssamcp` waits for that server's move
  to go-mcp-lib: 0043 S2 and S4 for MagicTools, and each sibling's own
  runtime record for the others. *(Amended 2026-12-13, Q29: Recall,
  Socratic Thinker and MagicDev are not adopters of this work; their runtime
  records are their own.)*
* Step 1 builds inside the fleet module and can land before S4. Every
  MagicTools step that imports fleet (the engine part of step 2, step 3's
  collector, and the rest) lands together with or after S4: the root
  module's requirement on fleet lands in the same change as S4, which
  removes go-sdk from the binary, so requiring fleet never raises go-sdk on
  its own (owner ruling, 2026-12-13; 0044 row P12).
  **Amended 2026-12-13 (go-sdk premise; More Information):** S4 does not
  remove go-sdk from the binary. It removes MagicTools' direct go-sdk
  imports; go-sdk arrives through go-mcp-lib, which keeps it permanently.
  The order above stands: requiring fleet still lands with S4, so no go-sdk
  raise ships on its own. The gate is 0044 P12's, as amended there
  (`TestNoDirectGoSDKImports`).
* After S4, MagicTools' client has no `notifications/message` handler (go-mcp-lib
  0016 FA14, FA44). The `HFSC_LLM_TRACE` receiver therefore ends at
  MagicTools' S4, not at each sibling's cutover, and any sibling still
  emitting it must cut over first or lose that signal. FA43 likewise forbids
  a server `notifications/message` sender, so sub-server logs travel only on
  the CSSA log channel (Q10).
* The typed outcome signal (Q6, O1) needs a change to `fleet/orchestrator`:
  `SetOutcome`, the version 2 value, and a coordinated note on go-mcp-lib
  0016 FA17. It is built in this repository after 0043 moves `fleet` here,
  and never in go-mcp-lib (owner ruling **Q27**, 2026-12-13: "the /fleet
  extensions need to be migrated to mcp-server-magictools before having
  work done in it").
* Per-spawn LLM credentials (Q6, A1) change MagicTools' `internal/llm` pool
  and its spawn code only. Sub-servers keep reading `MCP_LLM_TOKEN` (Q17),
  so every child spawned while the backplane is enabled gets a per-spawn
  token at once, with no per-server step; the process-wide token is retired
  at the same step (Q25).
* MagicTools' tool changes for log-level control (`analyze_system_logs`'
  `setLevel`, and `update_config`'s level keys as agent dials) are 0047's,
  and land with the collector's dial function at step 3, which they call
  (full review F24). Until then `update_config` keeps today's behaviour.
* Every adopter needs Go 1.27 (section 2).

**Order.**

1. **Fleet foundation:** 0043 S1, then phase PS of HFSC's PLAN, its first
   build phase after the fleet move, which builds the shared `internal/ipc`, `frame`, and
   `handshake` packages (0044 section 15; section 2, "Shared primitives").
   This record's steps wait for that phase and build none of the three.
2. **MagicTools self-adoption:**
   * all host logging through `logs.Handler`;
   * instruments and spans;
   * the read API and the TUI dashboard on the engine;
   * 0025 PLAN Phase 6 executes (the dispatcher and `cssa_sync` are deleted,
     not revived);
   * a **measurement inventory** (review R17; row O4). Every field of the
     snapshot and of `self_check`, including the counters and series that
     0025 PLAN Phases 7 and 8 wire (E1–E8), maps to a CSSA descriptor or
     to a deliberate, recorded retirement. `cssa_offload` and `cssa_hash`
     are renamed or retired there, so "CSSA" names only this engine (review
     R26);
   * the `proxy` processes: each runs a local engine with no exporter in
     v1, because the service does not spawn them and so mints them no
     credential. Their relay samples (0025 Phase 8) stay on their current
     path until a later amendment gives proxy processes a credential, and
     the inventory records that.
3. **MagicTools collector:**
   * CSSA and LLM credentials minted at spawn, and the pool attributing by
     credential (Q6);
   * the breaker reading the pool's ledger (Q6);
   * ingress on both profiles, the log channel and the single-writer fleet
     log file (Q10), with legacy children moved to the legacy file (row
     L20); the dial and its audit, and 0047's tool changes that call the dial
     (0047; full review F24);
   * the collector on the primary instance only (Q24);
   * the gateway reading the typed outcome signal from `_meta`, with the text
     parse kept for every server that has not adopted version 2 (Q6, Q27);
   * per-source stores;
   * source dashboards;
   * an isolated test producer, never the live service.
4. **DuckDuckGo pilot:**
   * its logging goes through `logs.Handler`;
   * `cssamcp` middleware is added in the observation slot, and its tools
     declare their outcome through the version 2 `_meta` signal (Q6);
   * its logs move to the log channel (Q10);
   * runtime, search, and provider collectors, plus one manifest (0038
     "Pilot profile");
   * qualified standalone and orchestrated, against the released module.
5. ~~**Recall, then Socratic Thinker, then MagicDev** (owner ruling **Q4**),
   each under its own record pair in its own repository, with equivalence
   evidence before its legacy collector is removed.~~
   *(Struck 2026-12-13, owner ruling Q29: these three leave this record's
   adopter list; each adopts go-mcp-lib and fleet in its own record on its
   own timeline. The order of this record ends at step 4.)*
   * ~~Recall proves store and cold metrics.~~
   * ~~Socratic Thinker proves session state, and its turn waits for the
     history-adapter record (Q2). Its cumulative-summation bug is fixed by
     construction (cumulative sums are never summed) and pinned by a fixture.~~
   * ~~MagicDev proves the richest workflow and LLM panels.~~

**Cutover** (0038 G5).

* Per server, finite: a server is on exactly one ingestion path at any time.
* The gateway keeps the legacy telemetry paths (UDP snapshots, `get_metrics`
  pulls, and `HFSC_LLM_TRACE` parsing until MagicTools' S4) only for servers
  not yet cut over. Each path is deleted in that server's cutover step.
  `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` (Q10) are the exception: they
  go to every spawn until the last cutover, which deletes them (owner ruling
  Q28; section 6, "Legacy"). The content-signal parse (Q6) is kept per
  server until that server adopts version 2 of the `_meta` signal (Q27).
* An unmigrated server shows a "not adopted" badge.
* The last cutover deletes the UDP server, the mmap ring, and the ring slog
  handler. The mmap ring also holds the bulk text that `interceptTier1Native`
  parks (grounding), so its deletion waits for 0044's P6 replacement of that
  path (review R17).

### State table

Every decided row names its test, except Q4, an ordering ruling that the
PLAN's phase order carries. The PLAN must first see each test fail on a
planted defect, in a scratch copy. Rows marked "review" were added or changed
by the 2026-12-12 fold. State-table IDs are separate from review finding IDs
(R1–R49, K1–K17) and vector names (C1–C3), and 0038's requirement numbers
are not used here: the record says "row" when it means a state-table row.

**Rows moved to 0047** (2026-12-12, owner ruling "Split out log-level
control"). Rows L16, L17, L18, Q3, Q13, Q15, Q16, Q18 and Q20, and row A15's
agent-dial case, are now in
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md):
L16 → V1, V2, V4, V13–V17, V19; L17 → V6–V10; L18 → V11; A15's agent-dial
case → V7; Q3 with Q10's option G3 → U1; Q13 → U2; Q15 → U3; Q16 → U4; Q18 →
U5; Q20 → U6. L16's "from another role" case is now in row A6. No other row
was renumbered, and the moved IDs are not reused: the next log row is L19.

**After the split** (2026-12-12). Row S18 is decided by owner ruling. The
gap fills among the re-check's follow-ups are rows A21, A22, W14, D14 and
L19 (owner ruling Q21). Row W15 is decided by owner ruling Q22.

**After the full review** (2026-12-12, folded 2026-12-13). New rows S19–S21,
W16, W17, A23, D15, R12, R13, L20 and T10, and amended rows S13, W12, W14,
A17, A22, D5, D10, P2, L1, L3, L7, L8, L14, L15, X2, T7 and T9, fold the
blocker F1 and the should-fix findings F2–F24. Rows Q23–Q27 record the
owner's rulings on OQ1–OQ5. Review finding IDs F1–F39 are separate from
state-table IDs.

**After the delta check** (2026-12-13). Amended rows W17, A17, L8, L14, L15,
L20, Q23 and Q27 fold its findings D-1, D-5 and D-6. Row Q28 records the
owner's ruling on how the gateway knows that a server is cut over. The delta
check's IDs D-1 to D-6 are separate from state-table IDs.

| ID | Condition | Outcome | Test |
| :--- | :--- | :--- | :--- |
| S1 | Record with two bodies, or a body that does not match `kind` | decided — rejected | `TestRecordUnion` |
| S2 | Absent versus zero versus false; unavailable sample | decided — distinct on the wire and in storage; unavailable carries a status, never a number | `TestPresenceSemantics` |
| S3 | Integer outside the I-JSON bound; non-finite double; wrong value type for the descriptor | decided — rejected; a cumulative counter resets with a new `startTime` before exceeding the bound (I-JSON by Q11) | `TestNumericPolicy` |
| S4 | Descriptor conflict (type, unit, temporality) | decided — rejected with the conflicting ID; never overwritten | `TestDescriptorConflict` |
| S5 | Histogram bounds unsorted, non-finite, or bucket counts not summing to `count` | decided — rejected | `TestHistogramInvariants` |
| S6 | Histogram without bounds, including unit `1` and `{token}`; a duration over 60 s | decided — inherits the unit-class template (duration to 300 s by Q9, size, or count); merges only with identical bounds | `TestBucketTemplates` |
| S7 | Trace or span ID malformed, all zeros, or a span without a trace | decided — rejected at emit; a propagated invalid `traceparent` starts a new trace | `TestTraceIdentity` |
| S8 | Generated schemas or DTOs differ from Appendix A; schema-hash drift | decided — golden test fails | `TestSchemasMatchAppendixA` |
| S9 | CSSA's per-listener parameters (frame ceiling, pre-auth admission, handshake labels, transcript, `usable` and session rules) change HFSC behaviour in the shared `internal/frame`, `internal/ipc` or `internal/handshake` | decided — CSSA's parameters do not change HFSC's vectors or frame tests: HFSC's A.6 vectors, frame tests and pre-auth admission tests pass unchanged with CSSA's listener configured beside HFSC's | `TestSharedPrimitivesKeepHFSCVectors` |
| S10 | Monotonic sum decreases with an unchanged `startTime` (review R20) | decided — rejected as `invalid_record` | `TestMonotonicDecreaseRejected` |
| S11 | Cross-source merge where descriptor hashes differ (review R19) | decided — views stay separate and say so | `TestCrossSourceMergeNeedsSameHash` |
| S12 | A source's catalog redefines a fleet template (review R19) | decided — rejected with 3004 `conflict` | `TestFleetTemplatesNotRedefinable` |
| S13 | Event or state schema outside the restricted profile: `$ref`, `pattern`, a nested object field, a field type outside `FieldType`, too many fields (review R9; full review F13) | decided — rejected at `catalog.put` with the path | `TestRestrictedSchemaProfile` |
| S14 | Histogram value equal to a bound (review R29) | decided — counted in the bucket that bound closes | `TestBucketUpperBoundInclusive` |
| S15 | Counter reaches the bound; reset with an unknown start (review R32) | decided — reset counted; `startTime` = `time` starts a new baseline | `TestResetAtBoundAndUnknownStart` |
| S16 | Span whose `end − start` disagrees with `durationSeconds` by over 1 ms, or `statusMessage` without `error` (review R33) | decided — rejected | `TestSpanTimeInvariants` |
| S17 | Event schema whose maximum encoded size, computed per section 5, exceeds 16 KiB; one exactly at the bound | decided (owner ruling, 2026-12-12) — refused at `catalog.put` with 3005 and the field path; accepted, and an event at every cap fits the record bound without being cut | `TestEventSchemaBoundedByConstruction` |
| S18 | An event record with an `attributes` member, at `Emit` and at collector ingress; an event whose payload is at every cap of its schema | decided (owner ruling, 2026-12-12) — events carry no free attributes: `Emit` returns `ErrInvalid`, and the collector rejects the record as `invalid_record`, not retryable; the record fits 16 KiB, so nothing is cut or dropped. Logs, metrics, spans and state keep their attributes | `TestEventCarriesNoAttributes` |
| S19 | An event or state payload string at its `maxLength` that holds a secret, at the producer and at ingress; a match shorter than 10 bytes; a match of 10 bytes or more (full review F12) | decided — validated first, then redacted; the redacted string is never longer than the original, so the payload stays valid and nothing is cut or dropped; `*` repeated to the match's length; `[REDACTED]` | `TestSchemaStringRedactionNeverLengthens` |
| S20 | `scope.version` over 64 bytes; an event `name` outside the descriptor-ID pattern (full review F13) | decided — rejected: `Emit` returns `ErrInvalid`, the collector rejects the record as `invalid_record`, not retryable | `TestEnvelopeCaps` |
| S21 | A second state revision for one entity within 1 s of the stored one's `time`; at the producer, two updates within 1 s; a payload over 4 KiB encoded; a `revision` not greater than the stored one; an `expiresAt` already past (full review F14) | decided — 3005; coalesced before sending, only the latest sent; `ErrTooLarge` at `Emit`, 3008 at the collector; 3005; stored as expired | `TestStateUpdateRules` |
| W1 | Malformed frame: duplicate keys, invalid UTF-8, unknown member, depth > 32, over the ceiling | decided — closed before dispatch; ceiling checked before allocation | `FuzzCSSAFrame`, `TestCSSAFrameRejects` |
| W2 | After auth: a client notification; a batch (crypto review K9) | decided — only `cssa.heartbeat` on a producer default session is processed; any other client notification, `cssa.changed` and `cssa.closing` included, closes the connection; batch `-32600` | `TestNotificationProfile` |
| W3 | Schema hash at hello is the current release's, the previous release's, or neither | decided (owner ruling, 2026-12-12) Q5 — the first two are accepted and validated against their own DTOs; any other fails with 3002 `schema_mismatch`, no aliasing; checked from the hello alone, before the credential lookup, identically for unknown, revoked, producer, reader and control credentials (crypto review K3) | `TestSchemaHashWindow`, `TestSchemaHashMismatch` |
| W4 | Empty request ID (review R44) | decided — `-32600` | `TestRequestIDNonEmpty` |
| W5 | Batch reaches 256 records or the frame minus the reserve (review R49) | decided — the exporter closes the batch at whichever comes first; the collector rejects a batch over either limit inside a well-formed frame with 3008; a frame over the ceiling is closed (W1) | `TestBatchSplitsAtEitherLimit` |
| W6 | Producer opens the log connection; a second log session for the same credential | decided (Q10 C1) — `profiles: ["logs"]` gets its own session, reader, budget and ring; one live session per credential and profile, the older sent `cssa.closing` `superseded` and closed | `TestLogProfileSeparateSession` |
| W7 | Log batch reaches 256 records, 64 KiB encoded, or 200 ms; an ERROR record is queued | decided (Q10) — flushed at whichever comes first; ERROR and FATAL flush at once; record *i* has `seq = firstSeq + i` | `TestLogBatchFlush` |
| W8 | Four `cssa.logs.append` requests in flight; the log queue fills | decided (Q10 F1) — no fifth is sent; the queue absorbs under the pressure policy; `Emit` never blocks | `TestLogPipelineWindow` |
| W9 | Collector rejects some records of an append | decided (Q10 F1) — named with reasons, never retried; the rest accepted; a retryable error replays the unacknowledged batches unchanged | `TestLogPartialRejectionNotRetried` |
| W10 | Log records sent on a default session; `cssa.export` or `cssa.catalog.put` on a log session | decided — 3009 `forbidden` | `TestProfileMethodScoping` |
| W11 | A burst of 10,000 log records while metrics and heartbeats flow | decided (Q10 C1) — the default session's heartbeats and exports keep their cadence; the source never goes stale because of logs | `TestLogBurstDoesNotDelayTelemetry` |
| W12 | A log batch or record carrying a resource, `source`, `instanceId`, `managedServer`, `observedTime`, `channel` or `skewed` member (crypto review K11; re-check Q-E); a `cssa.export` record carrying `managedServer`, `observedTime`, `channel`, `skewed` or `position` (full review F17) | decided — rejected by the schema of the wire record, which holds no stored member; the collector stamps the stored members (A.2) from its table and the hello-bound `instanceId` | `TestLogResourceStampedByCollector`, `TestExportRefusesStoredMembers` |
| W13 | A producer coalesces or sheds records before sending, on either channel; a `seq` goes missing that no batch reports (second re-check P-4(c)) | decided — the next batch on that channel reports the ranges in `gaps` with `superseded` or `shed`, once each; readers see those reasons; an unreported missing `seq` is `unknown` | `TestProducerReportsGapReasons` |
| W14 | `AuthResult.limits.heartbeatSeconds` for a producer default session; for a producer log session; for a reader or control session (second re-check follow-up 1; full review F4) | decided (gap fill, owner ruling Q21) — equals the `expectedIntervalSeconds` accepted at hello, and the idle producer heartbeats at it on that session; 0, and the log session never heartbeats (a heartbeat there closes it, A.9 step 6); 0 | `TestAuthLimitsHeartbeatSeconds` |
| W15 | The log channel's last records are shed and no later log batch follows, so no `gaps` report reaches the collector; `HeartbeatParams.seqHighWater` covers the default channel only (second re-check follow-up 4) | decided (owner ruling, 2026-12-12, Q22) — a gaps-only `cssa.logs.append`: with records shed and nothing else to send, the log exporter sends one with no records and only a `gaps` list, on the 200 ms flush timer; `records` is 0–256 and may be empty only when `gaps` is present; both empty is 3005 `invalid_record`; `HeartbeatParams.seqHighWater` stays default-channel only | `TestLogGapsOnlyAppend` |
| W16 | A forwarded log record carrying `parentSpanId`, `sessionId` or `operationId` (full review F16) | decided — carried as `LogEntry` members (≤ 128 bytes for the two IDs) and stored; never dropped or rejected | `TestLogEntryCorrelationMembers` |
| W17 | A producer gap range that includes a `seq` carried in the same batch; one that reaches or lies above the batch's bound (its highest `seq`; in a gaps-only `cssa.logs.append`, its `firstSeq`, the producer's next unsent `seq`), and a gaps-only append's range ending at `firstSeq` − 1 (second delta check); a default-channel range naming a coalesced `seq` that lies between the batch's own records (delta check D-1); that overlaps numbers accepted in an earlier batch; reported twice; for a batch dropped from the outbox after it was sent; naming a range the collector marked `unknown` (full review F23) | decided — 3005; 3005, and the range ending at `firstSeq` − 1 accepted; the batch accepted and the range stored as `superseded`; ignored for the accepted numbers, which keep their records, and counted, never refused; ignored; `shed` reported only for numbers never acknowledged, accepted ones kept; re-labelled with the reported reason | `TestProducerGapEdges` |
| A1 | Handshake | decided — 0044 A.6 construction with the A.9 CSSA delta and `cssa/1` labels; re-derived vectors committed; cryptographically reviewed 2026-12-12 | `TestCSSAHandshakeVectors` |
| A2 | Producer credential delivery; a malformed value | decided (owner ruling, 2026-12-12) Q1 — `MCP_CSSA_CREDENTIAL=<id>.<secret>`, read once and unset by `CredentialFromEnv`; a malformed value is an error and never logged | `TestCredentialFromEnvUnsets` |
| A3 | Producer claims another server's `serviceName` | decided — kept as a claim only; records are stamped with the collector's managed name | `TestSourceBindingStamp` |
| A4 | Record or heartbeat with an `instanceId` other than the one bound at hello (review R41) | decided — rejected | `TestInstanceIdBoundAtHello` |
| A5 | Peer PID is not the spawned child (a wrapper, a container) | decided (owner ruling, 2026-12-12) Q7 — accepted; the PID is recorded for diagnostics only and the credential is the gate | `TestPeerPIDDiagnosticOnly` |
| A6 | Hello asks for another role; reader credential used to export; producer credential used to read; control session calling a read, export, catalog or log method; a producer or reader session calling `cssa.control.setLevel` (review R2, R27; crypto review K14; from 0046's former row L16) | decided — role comes from the credential table only; a method outside the role gets 3009 `forbidden` | `TestRoleFromCredential`, `TestRoleScoping` |
| A7 | Child exits | decided — its credential is revoked; sessions are closed | `TestCredentialRevokedOnExit` |
| A8 | Authentication or schema failure | decided — no fallback to any other carrier, loopback included (Q12); local collection continues; `upstream: unavailable` | `TestNoFallbackCarrier` |
| A9 | Credential or reader secret in a log, frame tap, or record | decided — never; trace-level canary as in 0044 A5 | `TestCSSACredentialCanaryAbsent` |
| A10 | Producer reconnects more than 4 times; an attempt over the limit; two processes sharing one credential (review R2; crypto review K4) | decided — admitted; the rate is checked before any eviction and counts admitted sessions only, sliding 60 s across both profiles; over 10, `busy` with `retryAfterMs` and the live session is kept; a newest-wins close sends `cssa.closing` `superseded`, and emits `cssa.session.superseded`, with `sameInstance` false when the `instanceId` differs | `TestProducerReconnectsBeyondFour`, `TestReconnectLimitBeforeEviction` |
| A11 | Two or more dashboards read at once (review R2) | decided — up to 8 concurrent sessions per reader credential, no newest-wins; a ninth gets `busy` | `TestConcurrentReaderSessions` |
| A12 | A hello member (`schemaHash`, `instanceId`, `expectedIntervalSeconds`, `credentialId`) altered in transit (review R2) | decided — the proof fails; the connection closes | `TestHelloMembersInTranscript` |
| A13 | Dashboard reads `current.json` naming a dead instance (review R17) | decided — ignored; collector reported unavailable | `TestDashboardDiscoveryPointer` |
| A14 | Hello offering `["logs"]` with an unknown, revoked, producer, reader or control credential; an offer that is not exactly one of `default` or `logs` (crypto review K1) | decided — the selection equals the offer and depends on nothing else; the hello result has the same shape, selection and lengths in every case, and only `serverNonce` and `serverProof` differ; a reader or control credential offering `logs` gets the dummy key; any other offer fails the schema and closes, the same for every credential; the client requires `result.profiles` to equal its offer | `TestCSSAProfileSelectionCredentialIndependent` |
| A15 | A gateway MCP tool, or code reachable from a tool handler, opening `control.json` or calling `cssa.control.setLevel` (crypto review K5) | decided (owner ruling, 2026-12-12, Q13, carried in 0047 as row U2) — the control credential is never reachable from a tool, and a gate fails on any such path. The agent-dial case moved to 0047 row V7 | `TestControlCredentialNotReachableFromTools` |
| A16 | Producer hello with only one of `instanceId` and `expectedIntervalSeconds`; reader or control hello with either; an interval not in its shortest decimal form (crypto review K2) | decided — not usable, dummy key; the interval is encoded as its shortest decimal ASCII; a planted `10.0` changes the vectors | `TestHelloRoleFit`, `TestCSSAHandshakeVectors` |
| A17 | Log hello with a producer credential whose `logsAllowed` is false; no v1 spawn mints one, because only an orchestrated server gets a credential, always with `logsAllowed` (crypto review K12; owner rulings Q23 and Q28) | decided — not usable, dummy key; its default session is unaffected | `TestLogsAllowedInUsable` |
| A18 | Unknown credential, revoked credential, role mismatch, profile not allowed, logs not allowed (crypto review K17) | decided — one code path: `usable` is evaluated in full, with no early return, before the proof is computed; identical bytes and close behaviour on failure | `TestUnknownGrantSameCodePath` (CSSA cases) |
| A19 | Pre-auth flood: 16 slots busy and 64 queued; a client holding a slot without sending; a connection queued 10 s (crypto review K10) | decided (owner ruling, 2026-12-12) Q14 — the oldest queued connection is closed to admit the new one; A.6's 2 s first-frame and 10 s handshake timers start at the slot and close the stuck client; a connection queued 10 s is closed | `TestPreAuthQueueEvictOldest` |
| A20 | `reader.json` or `control.json` pre-exists, or is created by another process first; the run directory is not `0700` (crypto review K13) | decided — creation fails closed with `O_CREAT` and `O_EXCL` at `0600` and the endpoint does not accept; never a `chmod` after the write | `TestRunFilesCreatedPrivate` |
| A21 | A third dashboard process opens a control session while two are live (section 7; A.9 step 5; second re-check follow-up 1) | decided (gap fill, owner ruling Q21) — after the proof is verified, 3001 `busy` with `retryAfterMs`, and that connection closes; the two live control sessions and the third process's reader session are unaffected | `TestControlSessionCap` |
| A22 | The primary collector (section 7, "Primary and secondary") writes `current.json`; a dashboard of the same user discovers a live collector (section 7; second re-check follow-up 1) | decided (gap fill, owner ruling Q21) — written by the primary only (A23); atomically (temporary file, sync, rename) with `instanceId`, `endpoint`, `readerCredentialPath` and `controlCredentialPath`; the dashboard reads the pointer, then both credential files from the named paths | `TestDiscoveryPointerContents` |
| A23 | A second MagicTools instance starts while a primary is listening, and spawns children; the primary then exits (full review F9) | decided (owner ruling, 2026-12-13, Q24) — the secondary runs a local engine only: no collector, no CSSA endpoint or credentials, no write to `current.json`, and its children get no CSSA variables (0044 section 14's degraded mode); it is never promoted, so the pointer keeps naming the primary's instance, and once that instance is dead a dashboard ignores it (A13) | `TestSecondaryInstanceHasNoCollector` |
| D1 | Replayed `seq`, same content hash | decided — duplicate; not stored twice | `TestDedupIdentical` |
| D2 | Replayed `seq`, different content hash | decided — rejected as invalid | `TestDedupConflict` |
| D3 | Record below the dedup low watermark | decided — `too_old`; not re-accepted | `TestDedupLowWatermark` |
| D4 | Outbox record count larger than the dedup window | decided — reduced at `auth` to fit | `TestOutboxFitsWindow` |
| D5 | Collector restart (review R12); on Windows, where the pipe name carries a token (full review F10) | decided — in-process: new receiver generation, credential table, listener and endpoint kept, producers re-authenticate at the same `MCP_CSSA_ENDPOINT` and replay their outbox, readers see the boundary, and the reader and control credentials stay valid (crypto review K8); process restart: children respawn with new credentials and nothing is replayed; on Windows the pipe name, with its per-process endpoint nonce, is unchanged by an in-process restart | `TestCollectorRestartGeneration` |
| D6 | Three missed intervals | decided — stale badge; last state kept; never zero | `TestStaleAfterThreeIntervals` |
| D7 | Batch `sentAt` differs from receive time by over 5 s; replayed outbox from a producer with a correct clock (review R10) | decided (owner accepted the G6 refinement, 2026-12-12) — the skewed batch's records are stored with `skewed: true` (A.2) and placed by receive time, originals kept; replayed records are not flagged | `TestClockSkew`, `TestReplayedOutboxNotSkewed` |
| D8 | Late sample beyond one bucket | decided — counted in `cssa.late_samples`; bucket closed; the next cumulative sample still carries the total | `TestLateSamples` |
| D9 | Telemetry unavailable or saturated during business calls | decided — tool results, quotas and approvals unchanged; emit never blocks beyond admission | `TestBusinessUnaffectedByTelemetry` |
| D10 | Pressure coalesces a queued cumulative or state record (review R11) | decided — only unsent records coalesce; replaced `seq` numbers are reported as `superseded`, not loss; a sent batch is replayed with identical records, `seq` numbers, `gaps` and `catalogHash`, and `sentAt` re-stamped (full review F3) | `TestCoalesceOnlyUnsent` |
| D11 | Idle producer; `expectedIntervalSeconds` below 2 or above 30 (review R21) | decided — heartbeats at its declared interval and stays live; an out-of-range value is rejected at hello | `TestIdleProducerStaysLive` |
| D12 | Child respawn; intentional stop (review R12) | decided — same ring with an instance boundary; old instance's series kept one hour, then evicted; intentional stop is `stopped`, an unexpected exit `unavailable` | `TestRespawnContinuity`, `TestSourceStoppedVsUnavailable` |
| D13 | Gateway ring total cap reached (review R12) | decided — largest ring above its share trimmed oldest first; gap reason `evicted`; error partitions untouched | `TestGatewayRingCapEviction` |
| D14 | `query.SourceStatus.Skewed` when the latest export, log append or heartbeat from the source, on either channel, had `sentAt` more than 5 s from its receive time; when a later one is within 5 s (second re-check follow-up 9) | decided (gap fill, owner ruling Q21) — `true`; `false`; stored records keep their own `skewed` (D7) unchanged | `TestSourceStatusSkewed` |
| D15 | Respawn: the new instance's `seq` restarts below the old instance's dedup window; a replay whose `sentAt` was re-stamped (full review F5) | decided — accepted, never `too_old` or a conflict, because the window is keyed by (managed server, `instanceId`, channel); a duplicate, because the hash is over each record after ingress redaction and before stamping, never over the frame | `TestDedupPerInstance` |
| P1 | Log storm | decided — ERROR reservation intact; drops counted per kind and severity; control traffic unaffected | `TestLogStormReservations` |
| P2 | Pressure above high water; with a log-level dial of `DEBUG` or `TRACE` in force; recovery after the dial ended; recovery with the dial still in force (full review F22) | decided (owner ruling, 2026-12-13, Q26, for the dial cases) — DEBUG admission lowered, then export frequency, then shed; each step emits `cssa.policy.changed` and reverts; the floor in force is the quieter of the dial's floor and the pressure floor, the dial stays recorded with its TTL running, and `cssa.policy.changed` and the `cssa.logs.setLevel` reply's `admissionFloor` report the floor in force; the configured floor; the dial's floor | `TestAdaptivePressurePolicy`, `TestPressureComposesWithDial` |
| P3 | One noisy source at the collector | decided — its budgets enforced; other sources unaffected | `TestPerSourceFairness` |
| P4 | Series or entity cardinality over the cap | decided — new keys rejected; overflow counted | `TestCardinalityCaps` |
| P5 | Slow reader or lagging subscription (review R40) | decided — `cssa.changed` carries `resnapshot: true`; producers never block | `TestSlowReader` |
| P6 | Window budget exhausted (review R13) | decided — the series keeps its latest value; its window reports unavailable, reason `window_budget`, counted | `TestWindowBudget` |
| P7 | Over 16 subscriptions on a reader session (review R40) | decided — refused with 3001 `busy` | `TestReaderCaps` |
| R1 | Ring wrap, overwritten cursor | decided — 3011 `cursor_expired`; reads start only at complete records | `TestRingCursorExpired` |
| R2 | Corrupt record (CRC32C mismatch), planted through a test-only hook | decided — `corrupt_record`; skipped and counted | `TestRingCorruption` |
| R3 | Error partition under an INFO storm | decided — ERROR records survive | `TestErrorPartitionSurvives` |
| R4 | Rate with one sample, or a zero interval | decided — "insufficient data", not zero | `TestRateNeedsTwoSamples` |
| R5 | Counter reset (new `startTime`) | decided — reset-aware difference; no negative rate | `TestResetAwareDifference` |
| R6 | Cumulative samples aggregated over a window | decided — differences, never sums; Socratic's 100+100+100 is 0 new activity | `TestNoCumulativeSummation` |
| R7 | Percentiles across sources | decided — merged histograms, never averaged percentiles | `TestMergeNotAverage` |
| R8 | Process restart (review R22) | decided — rings, state and windows start empty in a new generation; nothing is restored or claimed as restored | `TestRestartStartsEmpty` |
| R9 | Long-term history (30-day views) | out of scope (owner ruling, 2026-12-12, Q2) — a later history-adapter record, landed before Socratic Thinker's legacy history is removed | — |
| R10 | Quantile whose rank falls in the overflow bucket (review R8) | decided — linear interpolation within buckets; overflow returns the last finite bound with `lower_bound` | `TestQuantileInterpolation` |
| R11 | Cursor of a newer record format; unknown ring (review R8, R28) | decided — `unsupported`; `unavailable`; each is one error code, never also a result flag | `TestCursorErrorCodes` |
| R12 | Respawn mid-read: a cursor taken before the instance boundary; an eviction that spans the boundary (full review F1) | decided — the read resumes after the cursor's ring position, no record repeated, the boundary reported; cursors stay monotonic in the ring; one `evicted` gap per instance, in `(instanceId, seq)` terms | `TestCursorAcrossInstanceBoundary` |
| R13 | A records read with no cursor; with a cursor whose ring differs from the named source or channel; with `severityMin` on the default channel or `kinds` on the logs channel; a series read of a derived series; of another source (full review F19) | decided — starts at the oldest retained record of the named ring; 3005; 3005; computed by the engine per A.8 and returned like a descriptor series; read with the named `source` | `TestReadQueryShape` |
| L1 | `logs.Handler` conformance; slogtest's "zero-time" case, a record with a zero `Record.Time` (full review F15) | decided — passes `testing/slogtest`, groups `G`, `H`, `I` kept as nested objects; `WithAttrs`, `WithGroup`, `LogValuer`, reserved fields; the record has no `time`, is accepted locally and at the collector, and keeps its ring position | `TestHandlerSlogtest`, `TestReservedFields` |
| L2 | Secret in any string member of any kind, for every redaction pattern, at the producer and at collector ingress (review R18) | decided — redacted before every sink and again at ingress; planted secret per pattern | `TestRedactionEverySink`, `TestIngressReRedaction` |
| L3 | Oversize record (review R14); the worst case, 32 attributes of 256 control characters each, which still exceeds 16 KiB with an empty body (full review F11) | decided — attributes, then error, then body are bounded so the encoded record is ≤ 16 KiB; structured truncation at UTF-8 boundaries; then attributes are dropped from the last, each counted in `droppedAttributes`, and then the error message is cut, so the record always fits | `TestStructuredTruncation` |
| L4 | Stalled sink | decided — other sinks and callers unaffected; drops counted | `TestStalledSinkIsolation` |
| L5 | Terminal escapes and HTML in log text | decided — escaped at presentation | `TestPresentationEscaping` |
| L6 | Log volume counter | decided — `cssa.log.records{severity}` increments per record | `TestLogVolumeCounter` |
| L7 | `get_internal_logs` with no `source`, a managed-server `source`, or `*`; `analyze_system_logs` (review R46) | decided (owner ruling, 2026-12-12, re-ruled) Q10 V1 — default is the serving process's own source; a named source or `*` reads those rings; `analyze_system_logs` sees every source; records from producer processes redacted twice, MagicTools' own and captured stderr once, by the same policy (full review F7) | `TestGetInternalLogsSources`, `TestAnalyzeSystemLogsFleetView` |
| L8 | Child stderr and panic output, before and after the child's hello, and from a child with no CSSA engine; a line the adapter drops or an eviction removes; a forwarding child (full review F6; delta check D-5) | decided — bounded line adapter; trusted managed-server source; stored in the managed server's `logs` ring at a gateway-assigned ring position, with the spawn's child generation, scope `stderr`, and no `seq`, outside the producer's sequence and dedup; the child's `instanceId` only once its hello has bound one, so none before the hello and none from a child with no CSSA engine; each line a body, never parsed; counted, no gap range; its stderr sink is off, so no record arrives twice | `TestChildStderrCapture` |
| L9 | Attribute named on the deny list, by last segment or `_` suffix; descriptor dimension of the same name (review R18) | decided — dropped and counted; dimensions are exempt | `TestDenyListMatching` |
| L10 | Every `slog.Kind`, an out-of-bound `int64` or `uint64` (review R6) | decided — converted per section 5; an out-of-bound integer becomes its decimal string | `TestSlogKindConversion` |
| L11 | Levels TRACE, FATAL and custom (review R6) | decided (owner ruling, 2026-12-12) Q9 — `clamp(level+9, 1, 24)`; `LevelTrace` −8 → 1, `LevelFatal` 12 → 21, `Info+2` → 11 | `TestSeverityMapping` |
| L12 | PEM private-key block across lines (review R45) | decided — header, body and footer redacted | `TestRedactPEMBody` |
| L13 | A configured sub-server's logs; MagicTools' Badger log sink and MCP log bridge | decided (owner ruling, 2026-12-12, re-ruled) Q10 — the logs reach the collector on the log channel; the Badger sink and MCP bridge are deleted; no CSSA sink sends `notifications/message` | `TestSubServerLogsOverLogChannel`, `TestMagicToolsLegacyLogSinksRetired` |
| L14 | Fleet log file, from section 14 step 3; MagicTools' own records in the process that runs the collector; a secondary's own records; captured child stderr (full review F7, F8; delta check D-5) | decided (Q10) — written only by the collector, JSON Lines, rotating and bounded; no child opens it, legacy children included (L20); handed to the collector by that process's host `cssa.Sink`, with the file sink of its own engine off; written by the secondary's own file sink to its instance log file `<name>.<id>.log`, never to the fleet log file; written by the collector | `TestFleetLogSingleWriter` |
| L15 | Spawn by the primary, before the last cutover, of a server that is orchestrated (`ORCHESTRATOR_ENABLED: "1"`), whose child speaks CSSA, and whose child does not; of one not orchestrated; by a secondary; any spawn after the last cutover; any spawn's LLM token, with the backplane enabled and disabled; the resolved configured level; in the child, `MCP_CSSA_LOG_LEVEL` present and not a level name, missing with `MCP_CSSA_ENDPOINT` present, and no CSSA variable at all (Q10, Q17; owner rulings Q23, Q24, Q25, Q28; full review F18, F20; delta check D-5) | decided — `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL` and `MCP_CSSA_LOG_LEVEL`, `logsAllowed` set, and `MCP_LOG_FILE` (the legacy file from step 3, L20) and `ORCHESTRATOR_LOG_LEVEL`; that child opens the `logs` profile, ignores the legacy variables, and is cut over once its current instance opens a CSSA session; that child uses the legacy variables, has no log channel and is not cut over; the legacy variables, no CSSA variable and no upstream export; the same (A23); no legacy variable; `MCP_LLM_TOKEN` minted per spawn and revoked at exit, and none, as today; `MCP_CSSA_LOG_LEVEL` carries the fleet-wide resolved configured level (`mcpLogLevel`, else `logLevel`, else `INFO`; rule in 0047), always a level name; `INFO` and one warning; no log session and one warning; no warning and no log channel | `TestSpawnLogSignal`, `TestSpawnLLMTokenPerSpawn` |
| L19 | A child's `get_internal_logs`, registered by the same `cssamcp.RegisterInternalLogsTool`, with no `source`; with `*`; with any name, `magictools` included (second re-check follow-up 6) | decided (gap fill, owner ruling Q21) — the same declared input schema as the gateway's (A.11); the child's own ring; the same; a tool error naming it | `TestChildInternalLogsSource` |
| L20 | From section 14 step 3, any spawn before the last cutover, its child speaking CSSA or not; `analyze_system_logs` before the last cutover; the last cutover (full review F8; owner ruling Q28) | decided — `MCP_LOG_FILE` names `<name>.legacy.log` beside the configured `<name>.log`, never the fleet log file; a child that does not speak CSSA appends to it, and one that does ignores it; it tails the fleet log file and the legacy file; `MCP_LOG_FILE` leaves every spawn and the legacy tail stops | `TestLegacyChildLogFileSeparate` |
| C1 | Several dashboards reading | decided — collection unchanged; no extra samples | `TestReadsAreSideEffectFree` |
| C2 | Expensive collector failure | decided — last success and error reported; no zeros | `TestCollectorFailureReported` |
| C3 | Resident memory or host CPU on macOS or Windows (review R36) | decided — `unavailable`, reason `unsupported_os` | `TestRuntimeSamplerUnsupportedOS` |
| C4 | Observable callbacks; negative `Add` (review R20) | decided — callbacks run on the sampler, never on a read; a negative `Add` is ignored and counted | `TestObservableInstrumentsOnSampler`, `TestNegativeAddIgnored` |
| B1 | Manifest with an invalid reference, incompatible transform, or cardinality over bound | decided — rejected at `catalog.put` with the field | `TestManifestValidation` |
| B2 | Manifest querying another source | decided — rejected | `TestManifestScope` |
| B3 | Unsupported panel type | decided — bounded explanatory card; fields not reinterpreted | `TestUnsupportedPanel` |
| B4 | Derived series | decided — computed once by the engine per the expressions in A.8; identical for every panel | `TestDerivedSeriesOnce` |
| X1 | Import of any `fleet/cssa/...` package | decided — no goroutines, globals, listeners, or environment reads | `TestCSSANoImportSideEffects` |
| X2 | Shutdown ordering (review R7); an exporter's own diagnostic while it drains (full review F2) | decided — flushers run with admission open, then admission stops for callers, then the exporters drain, then sinks close; a flusher's log is kept; a log after sink close fails the test; the diagnostic bypasses the closed gate, is counted, and reaches the sinks (and, for the telemetry exporter's, the log channel) before they close | `TestShutdownOrdering` |
| X3 | Package boundaries and dependencies | decided — gate fails on a runtime import outside `cssamcp`, an `hfsc` import outside `hfsccssa`, a host `internal` import, or an unnamed dependency | `TestCSSAImportBoundaries` |
| X4 | Second `Run`; `Run` after `Shutdown`; `Emit` before `Run`; concurrent `Close` (review R7) | decided — `ErrRunning`; `ErrClosed`; queued; `Close` idempotent | `TestEngineLifecycle` (race) |
| X5 | A package that `cssa` imports, directly or not, imports `cssa` (review R1) | decided — gate fails; `cssa` imports only `redact` and its internal stores, which hold no `cssa` type | `TestCSSANoImportCycle` |
| T1 | Trace context round trip through the gateway (review R5) | decided (owner ruling, 2026-12-12) Q8 — unprefixed `traceparent` and `tracestate` in params `_meta`; sub-server records carry the gateway's trace and flags; a valid inbound upstream `traceparent` is continued; P0 confirms the go-mcp-lib seam (shared with 0044 A1) | `TestTraceparentPropagation`, `TestInboundTraceContinued` |
| T2 | Tool-call outcome; a host with an observer already installed (review R24) | decided — server span and metrics from `cssamcp` in the observation slot, `protocol_error` included; an installed observer is never replaced | `TestToolCallSignals`, `TestObservationSlotNotReplaced` |
| T3 | LLM call through the shared pool from a sub-server | decided — one token charge, by the physical caller; the sub-server records a client span | `TestLLMNoDoubleCharge` |
| T4 | HFSC observer events | decided — mapped by `hfsccssa` to `artifact.transfer.*`; no digest, URI, name or bytes | `TestHFSCObserverMapping` |
| T5 | Breaker input before and after a server's cutover; a child sends `token_spend` | decided (owner ruling, 2026-12-12, re-ruled) Q6 L1 — the breaker reads the LLM pool's total, persisted quota included; `token_spend` is ignored after cutover and never feeds the breaker | `TestBreakerReadsPoolLedger` |
| T6 | More than 32 `model` values; `attempt` above 5 (review R42) | decided — `other` and `6+`, counted | `TestLLMDimensionCaps` |
| T7 | Result carrying a version 2 outcome; no signal; unknown `v`; over 1 KiB; malformed; a `_meta` value with no `v`, go-mcp-lib's version 1 (Q6 O1; full review F21) | decided (owner ruling, 2026-12-12, re-ruled; owner ruling, 2026-12-13, Q27, for version 1) — decoded from `_meta` only; absent means `ok` unless `isError`; the others are ignored and counted; result content is never parsed or rewritten for a server on version 2; version 1 is ignored and counted, and the outcome is `ok` unless `isError` | `TestOutcomeSignalFromMetaOnly`, `TestResultContentNeverRewritten` |
| T8 | LLM pool call naming another server; using a revoked or unknown credential (Q6 A1) | decided (owner ruling, 2026-12-12, re-ruled) — spend and threshold attributed to the credential's managed server; the name is a claim; a revoked or unknown credential is refused | `TestPoolAttributesByCredential` |
| T9 | A server that has not adopted version 2 sends the text signal; a server on version 2 returns signal-shaped text (Q6; owner ruling Q27) | decided — the text is parsed for every server that has not adopted version 2, exactly as for servers not yet moved; a version 2 server's content is passed through untouched | `TestTextSignalOnlyBeforeVersion2` |
| T10 | A pool request with the auth file's former process-wide token; the auth file's members (full review F20) | decided (owner ruling, 2026-12-13, Q25) — refused, as an unknown credential: the pool accepts only per-spawn credentials; `llm_port` for diagnostics, and no `llm_token` | `TestAuthFileCarriesNoLLMToken` |
| O1 | A server mid-cutover | decided — exactly one ingestion path; others show "not adopted" | `TestSingleIngestionPath` |
| O2 | Dead dispatcher and `cssa_sync` (review R25) | decided — deleted by 0025 PLAN Phase 6; never revived; dashboards no longer show "CSSA Sync Operations" | 0025's `TestCSSAWorkerAndCssaSyncDeleted` |
| O3 | Last cutover (review R17) | decided — UDP server, mmap ring (after 0044 P6 moves the bulk-text detour), ring handler and `HFSC_LLM_TRACE` receiver deleted; a search gate finds none | `TestNoLegacyTelemetryPaths` |
| O4 | MagicTools self-adoption (review R17, R26) | decided — every snapshot and `self_check` field maps to a descriptor or a recorded retirement; no field outside CSSA is named "cssa" | `TestMagicToolsMeasurementInventory` |
| O5 | `fleet/diagnostics.RegisterTool` during cutover (review R46) | decided — deprecated, still works on its `*Buffer`; deleted at the last cutover | `TestDiagnosticsRegisterToolDeprecated` |
| O6 | A MagicTools `proxy` process (review R17) | decided — local engine, no exporter, no credential in v1 | `TestProxyProcessLocalOnly` |
| O7 | A sibling still emits `HFSC_LLM_TRACE` when MagicTools reaches S4 (review R16) | decided — the PLAN orders that sibling's cutover before S4; a gate fails if a receiver is still needed after S4 | `TestNoLLMTraceDependencyAfterS4` |
| Q1 | Producer credential delivery (A2), with the credential format | decided (owner ruling, 2026-12-12) — environment variable, unset after read | A2 |
| Q2 | Long-term history (row R9) | decided (owner ruling, 2026-12-12) — a later history-adapter record | R9 |
| Q4 | Adoption order after DuckDuckGo | decided (owner ruling, 2026-12-12) — Recall, then Socratic Thinker, then MagicDev. **Amended 2026-12-13 (Q29):** the three are no longer adopters of this work; each adopts in its own record on its own timeline, so this order orders nothing in this record | none: an ordering ruling, carried by the PLAN's phase order (see the preamble); after Q29, no phase |
| Q5 | Schema compatibility across releases (W3; review R15) | decided (owner ruling, 2026-12-12) — current and previous release hashes accepted | W3 |
| Q6 | Breaker ledger, LLM attribution, and the tool-outcome signal (T5, T7–T9; review R3, R24) | decided (owner ruling, 2026-12-12, re-ruled) — pool ledger (L1); per-spawn LLM credential (A1; A3 was chosen first on an incorrect option text and re-asked); typed `_meta` version 2 (O1) | T5, T7, T8, T9 |
| Q7 | Peer PID as an authorization input (A5; review R4) | decided (owner ruling, 2026-12-12) — diagnostic only, as 0044 section 7 | A5 |
| Q8 | Trace-context key in `_meta` (T1; review R5) | decided (owner ruling, 2026-12-12) — unprefixed, per MCP SEP-414 | T1 |
| Q9 | OpenTelemetry alignment: names, count units, 120 and 300 s duration buckets, severity offset mapping (review R6, R23) | decided (owner ruling, 2026-12-12) — 0038 names and units kept; duration buckets to 300 s; offset severity mapping | S6, L11 |
| Q10 | Sub-server log forwarding: channel, flow, signaling, readers (L7, L13–L15, L19, L20, W6–W13, W16) | decided (owner ruling, 2026-12-12, re-ruled) — second connection with profile `logs` (C1); pipelined appends (F1); full dial (G3, carried in 0047 as row U1); fleet view kept (V1) | W6–W13, W16, L7, L13–L15, L19, L20 |
| Q11 | The first draft's amendments to 0038: length-prefixed frames, I-JSON integers, lowerCamelCase, and RFC 8785 canonical form | decided (owner ruling, 2026-12-12) — all four accepted | W1, S3, S8 |
| Q12 | 0038's optional authenticated loopback binding (A8) | decided (owner ruling, 2026-12-12) — dropped | A8 |
| Q14 | Pre-auth admission (crypto review K10; re-check Q-F) | decided (owner ruling, 2026-12-12) — 16 slots and a queue of 64, the oldest queued connection evicted when full | A19 |
| Q17 | The per-spawn LLM credential's variable (re-check Q-C) | decided (owner ruling, 2026-12-12) — the existing `MCP_LLM_TOKEN`, minted per spawn | L15, T8 |
| Q19 | The re-check's eleven follow-ups (re-check) | decided (owner ruling, 2026-12-12) — all folded now | A19, A20, W12, L15; the former L16 and L17 are 0047's V rows |
| Q21 | The second re-check's follow-ups kept in this record (More Information, "Follow-ups") | decided (owner ruling, 2026-12-12, "Fold gap fills now") — each gap fill is a decided row; a follow-up that would depart, or that has two reasonable answers the record cannot pick between, is an open row | A21, A22, W14, D14, L19; W15 was open and is ruled by Q22 |
| Q22 | Trailing log loss (row W15; second re-check follow-up 4) | decided (owner ruling, 2026-12-12) — a gaps-only `cssa.logs.append`, with no records and only `gaps`, sent on the 200 ms flush timer when the log exporter has shed records and has nothing else to send; `LogsAppendParams.records` is 0–256, empty only when `gaps` is present | W15 |
| Q23 | How a server is configured to forward logs (full review F18, OQ1) | decided (owner ruling, 2026-12-13) — implied by orchestration: every server with `ORCHESTRATOR_ENABLED: "1"` forwards logs once it is cut over; the gateway passes `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL` and `MCP_CSSA_LOG_LEVEL`, and the child opens the `logs` profile whenever `MCP_CSSA_LOG_LEVEL` is present; `logsAllowed` is set for every orchestrated server, because cut over is observed, never known at spawn (owner ruling Q28); no per-server opt-out short of disabling orchestration | L15, A17 |
| Q24 | Primary and secondary MagicTools instances (full review F9, OQ2) | decided (owner ruling, 2026-12-13) — as 0044 section 14: only the primary, as 0044 section 14 defines it, runs the collector and writes `current.json`; a secondary, a stdio-mode instance included, runs a local engine only, is never promoted, and its children get no CSSA variables | A23, A22, L15 |
| Q25 | The auth file's shared LLM token (full review F20, OQ3) | decided (owner ruling, 2026-12-13) — retired: the pool accepts only per-spawn credentials; the auth file keeps the port for diagnostics only; children spawned with the backplane off get no token, as today | T10, L15 |
| Q26 | Pressure versus the log-level dial (full review F22, OQ4) | decided (owner ruling, 2026-12-13) — pressure wins while it lasts: the floor in force is the quieter of the dial's floor and the pressure floor; the dial stays recorded; `cssa.policy.changed` reports the floor in force; recovery returns to whatever dial or configured floor is then in force; the producer's `cssa.logs.setLevel` result gains `admissionFloor` beside `minSeverity`, a DTO 0047 defines | P2 |
| Q27 | The tool-outcome signal from servers that have not adopted version 2 (full review F21, OQ5) | decided (owner ruling, 2026-12-13: "the /fleet extensions need to be migrated to mcp-server-magictools before having work done in it") — the version 2 change to `fleet/orchestrator` is built in this repository after 0043's move, never in go-mcp-lib; until a server adopts version 2 the gateway parses its text form, exactly as for servers not yet moved; a server that sends only version 1 `_meta` and no text loses its soft-failure signal until it adopts version 2, the cost of the option the owner chose for OQ5, "Keep the text parse", which read: "Treat them like unmoved servers and keep parsing the text form for them. Reuses existing code, if they still emit text; otherwise their signal is lost." | T7, T9 |
| Q28 | How the gateway knows that a server is cut over (delta check of 2026-12-13, follow-up 1) | decided (owner ruling, 2026-12-13) — observed, both sets sent: every orchestrated server is spawned with both the CSSA variables (`MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL`, `MCP_CSSA_LOG_LEVEL`) and the legacy log variables until the last cutover; a server that speaks CSSA uses CSSA and ignores the legacy ones; "cut over" means that the server's current instance has opened a CSSA session, observed and never configured; the legacy variables are deleted at the last cutover | L15, L20, A17 |
| Q29 | The following adopters, Recall, Socratic Thinker and MagicDev (row Q4, step 5 of section 14, frontmatter `informed`), against the standing scope: the coordinator's fleet rulings name mcp-server-magictools and mcp-server-duckduckgo as go-mcp-lib's only first adopters, and treat a record naming another adopter as a question for the owner; every `cssamcp` adopter is a go-mcp-lib adopter (section 14) | **decided** (owner ruling, 2026-12-13, record pass 2 of 0048), verbatim: "consider this greenfield, the other mcp servers (recall, duckduckgo, socratic-thinker, magicdev, etc) are all going to be refactored anyway to adopt go-mcp-lib and the magictools/fleet extensions, with all of the orchestrator mode changes that involves. backwards compatibility effort and development are not required. we will address the mcp sub servers, starting with duckduckgo, in their own records on their own timelines." Recall, Socratic Thinker and MagicDev leave this record's adopter list as adopters of this work: step 5 of section 14 is struck, Q4's order no longer orders anything here, and the frontmatter no longer names them. Each server adopts go-mcp-lib and fleet in its own record on its own timeline, DuckDuckGo first. No backward-compatibility work is planned for them. The PLAN's phase list ends at step 4. *(Pass 1, open:)* ~~(a) *Recommended:* keep Q4's order as the ruling for when those servers are in scope, and mark step 5 as outside this record's build until the owner names each server in scope. Cost: their legacy collectors and UDP snapshots stay until then, so the gateway keeps the legacy paths longer (Cutover). (b) Confirm all three in scope now. Cost: three repositories join the focus list and go-mcp-lib's adoption, beyond the pause's lifting for the fleet move only; the standing ruling needs amending first. (c) Remove the three from this record. Cost: Q4's ruling and step 5's equivalence plan are lost and must be re-decided later~~ | ~~none until ruled; under (a) or (c) the PLAN's phase list ends at step 4~~ the PLAN's phase list ends at step 4 and names no Recall, Socratic Thinker or MagicDev phase; `make check-records` |

## Consequences

* Good, because every fleet server gets one engine, one schema, and one
  logging pipeline. Its dashboards and MagicTools' views read the same data.
* Good, because numbers become truthful: units, types, temporality,
  presence, reset-aware rates, merged histograms, and no summed cumulative
  totals.
* Good, because one redaction policy runs before every sink, including the
  ring and the model-callable `get_internal_logs`, and again at the
  collector's ingress.
* Good, because CSSA and HFSC share one IPC package, one framing codec, and
  one handshake construction.
* Good, because loss, staleness, skew, and pressure are visible signals, not
  silent gaps.
* Bad, because it is a large build, and every server's telemetry and logging
  is rewritten at its cutover.
* Bad, because v1 storage is volatile. Long-term history depends on Q2.
* Good, because the breaker reads a ledger that meters real spend, routing
  reads a typed `_meta` value, and no proxied result is parsed or rewritten
  to find either (Q6).
* Good, because sub-server logs reach MagicTools on their own channel, with
  a schema, two redactions and one file writer, where MCP itself now points
  (Q10; MCP SEP-2577).
* Bad, because Q6 and Q10 add work outside CSSA: the pool's per-spawn LLM
  credentials, a `fleet/orchestrator` change built in this repository after
  0043's move (Q27), and a control role, whose dial and audit trail 0047
  decides.
* Bad, because a server that sends only go-mcp-lib's version 1 `_meta`
  signal, and no text, reports no soft failure until it adopts version 2
  (Q27), and a secondary MagicTools instance's children are absent from the
  fleet view (Q24).
* Bad, because resident memory and host CPU are unavailable on macOS and
  Windows with the standard library and x/sys alone.
* Neutral, because the handshake reuse needed its own cryptographic review of
  the CSSA delta (A.9). It was done on 2026-12-12, and its findings are
  folded.
* Neutral, because log-level control, with its consequences for the agent
  and its accepted risk, is decided in 0047, and is reviewed apart from
  this record.
* Good, because a producer now says why it never sent a `seq`, so
  `superseded` and `shed` reach readers instead of reading as possible loss.
* Neutral, because Windows uses a second transport implementation (named
  pipes) behind the shared IPC interface. That costs a native Windows test
  matrix, and in exchange Windows records a peer PID the same way Linux and
  macOS do, for diagnostics (Q7).
* Neutral, because OTLP and Prometheus export are deferred, though the model
  allows them.

### Confirmation

* Every decided row is a test, first seen to fail on a planted defect.
* Fuzzing: `FuzzCSSAFrame`, `FuzzRecord`, `FuzzManifest`, `FuzzCatalog`.
* `testing/slogtest` runs over `logs.Handler`. The race detector runs on
  `cssa`, `collect`, `query`, and the internal `export` and `ring` packages.
* A record and replay harness in `cssatest` checks these invariants under
  fault injection (0038 C7):
  * sequences increase monotonically per instance and channel;
  * histogram bucket counts sum to `count`;
  * no record is accepted without its descriptor;
  * cursors are monotonic within their ring, one ring per source and
    channel, across instance boundaries, because a cursor names a ring
    position and never a `seq` (full review F1).
* A cross-repository CI job validates each adopted server's catalog against
  the released schema.
* Native qualification runs on darwin/arm64, linux/amd64, and windows/amd64.
* `accepted` requires:
  * Q1–Q12 ruled, each as a state-table row (done 2026-12-12);
  * a focused cryptographic review of the Appendix A.9 delta, including the
    profile selection and the control role, with its findings folded (done
    2026-12-12: K1–K17, More Information);
  * a delta-only re-check of this record against a fixed question list
    (done 2026-12-12; its findings, rulings Q13–Q20 and eleven follow-ups
    are folded, More Information). Rulings Q3, Q13, Q15, Q16, Q18 and Q20
    are now carried by 0047 (rows U1–U6 there);
  * a confirming delta re-check of that fold, the second and last delta
    pass (done 2026-12-12: failed. The owner split log-level control into
    0047 and the rest is folded here, More Information);
  * a fresh full review of this record as split, with its findings folded
    (done: reviewed 2026-12-12, the blocker F1 and the should-fix findings
    F2–F24 folded 2026-12-13 with the owner's rulings Q23–Q27; the notes
    F25–F39 are follow-ups for the next review, More Information);
  * one confirmation limited to the fold of the second delta check: that
    check failed on four narrow defects, and on 2026-12-13 the owner
    authorised this one confirmation, beyond the two-pass budget;
  * Appendix A.9 changed after its cryptographic review in one line only, a
    citation: "as A.6 and 0044 section 7" became "as 0044 section 9 and A.6
    step 2" (owner ruling, 2026-12-13). The construction, transcript, flow and
    vectors are byte-identical, checked by script;
  * every open row ruled by the owner: none remains (W15 is ruled by Q22,
    S18 was ruled on 2026-12-12, the gap-fill follow-ups are rows by ruling
    Q21, and OQ1–OQ5 are rows Q23–Q27). **Amended 2026-12-13:** row Q29
    is open. **Amended again 2026-12-13 (record pass 2 of 0048):** Q29 is
    ruled; no row is open.

## Pros and Cons of the Options

### A — OpenTelemetry-aligned CSSA profile in `fleet/cssa`

* Good, because it meets the JSON-RPC requirement with one engine and a small
  dependency closure.
* Good, because its semantics map to OTLP and Prometheus later, without a
  rewrite.
* Neutral, because the fleet owns validation, pressure, and adapters itself.
* Bad, because it is the most code to write and qualify.

### B — Full OpenTelemetry SDK, OTLP and Collector everywhere

* Good, because it is mature and interoperable.
* Bad, because it brings large dependencies and an operational footprint
  into every server. OTLP is not the requested JSON-RPC protocol, and
  dashboard state still needs a contract.

### C — Standardize the existing snapshot maps

* Good, because it is the smallest first change.
* Bad, because it keeps the unit, type, and temporality ambiguity, the UI
  coupling, and the duplicated collectors that 0038 documents.

### D — Prometheus scraping plus a separate log transport

* Good, because it gives mature metric querying.
* Bad, because it creates two primary planes and no common state or
  dashboard transport.

## Appendix A — Normative contracts

These tables are the definition that the generator and the golden test (S8)
are held to. Members are lowerCamelCase. "req" means required. The
log-level DTOs, the `cssa.control.audit` event and the log-level tool members
are in 0047's Appendix A, held to the same golden test.

### A.1 Identifiers and values

| Name | Rule |
| :--- | :--- |
| `instanceId`, `sessionId`, generation (the receiver generation), `credentialId`, Windows endpoint nonce | `^[0-9a-f]{32}$` (128 bits, `crypto/rand`) |
| `traceFlags` | `^[0-9a-f]{2}$` (W3C Trace Context) |
| Request ID | Non-empty string, ≤ 64 bytes |
| Ring position | JSON integer `0…9007199254740991`, assigned by the ring's writer at append, strictly increasing, never reset within a receiver generation (section 9) |
| Cursor | Opaque to callers: base64url of `<generation>.<ring>.<position>`, ≤ 128 bytes (full review F1) |
| `sentAt` | RFC 3339 UTC, the producer's clock when the frame was written; re-stamped on every send, replays included (full review F3) |
| `traceId` / `spanId` | `^[0-9a-f]{32}$` / `^[0-9a-f]{16}$`, not all zeros (W3C Trace Context) |
| `seq`, `revision`, integer values | JSON integer `0…9007199254740991` (signed descriptors: `±`) |
| Doubles | Finite JSON numbers |
| `time`, `startTime`, `expiresAt` | RFC 3339 UTC, up to nanoseconds, `Z` suffix |
| `serviceName`, `scope.name` | `^[a-z0-9][a-z0-9._-]{0,63}$` |
| `serviceVersion`, `scope.version` | ≤ 64 bytes (full review F13) |
| Descriptor `id`, metric `name`, event `name` | `^[a-z][a-z0-9_.]{0,127}$` (event `name`: full review F13) |
| Attribute key | Metric, span and state records: `^[a-z][a-z0-9_.]{0,63}$`. Log records: any UTF-8 string of 1–64 bytes, and groups nest as objects to depth 4. Event records carry no attributes (row S18). At most 32 leaf attributes per record; string values ≤ 256 bytes |
| Dimension | A name from the descriptor's allowlist; at most 8 per descriptor |
| `entity` | ≤ 128 bytes, printable UTF-8 |
| Log `body` | Cut so the encoded record is ≤ 16 KiB; `truncated` and `originalLength` when cut |
| Credential secret (producer, reader and control) | 32 bytes, transported as `base64.RawURLEncoding.Strict()` (43 characters), held in a self-redacting type (0044). Always paired with its `credentialId` |
| Gauge or point `status` | `unavailable` or `lower_bound`; with `reason` ∈ `unsupported_os`, `collector_error`, `not_ready`, `window_budget`, `overflow_bucket` |

### A.2 Record

Two DTOs share these members (full review F17; row W12). The **wire
record** (Go `cssa.Record`) is what a producer sends and
what `Emit` takes: the table below, and nothing else, so
`RejectUnknownMembers` refuses a stored member on `cssa.export` and
`cssa.logs.append` alike. The **stored record** (`query.StoredRecord`) is
what every read returns: the wire record plus the stored members listed
after the table.

| Member | Type | Rule |
| :--- | :--- | :--- |
| `seq` | int | req on the wire record; absent only on a stored captured stderr line (section 5) |
| `time` | timestamp | req, except on a log record whose slog `Record.Time` is zero, where it is absent (full review F15) |
| `scope` | `{name, version}` | req |
| `kind` | enum `log`, `event`, `metric`, `span`, `state` | req |
| `traceId`, `spanId`, `parentSpanId`, `traceFlags` | hex | optional; `spanId` requires `traceId`; `traceFlags` requires `traceId` |
| `sessionId`, `operationId` | string ≤ 128 bytes | optional |
| `attributes` | map | optional, bounded per A.1; never with `kind = event` (row S18) |
| `log` | `{severityNumber 1–24, severityText ≤ 16, body, eventName? ≤ 128, error? {type ≤ 128, message ≤ 2 KiB}, truncated?, originalLength?, droppedAttributes?}` | exactly when `kind = log`; `droppedAttributes` is an integer ≥ 1, the number of attributes the deny list, the 32-attribute cap, or the last bounding step dropped (section 5; full review F11), present only when one was dropped |
| `event` | `{name, payload}` (payload validated against the catalog's event schema) | exactly when `kind = event` |
| `metric` | `{descriptorId, attributes?, startTime? (sum, histogram), gauge? {value?, status?, reason?} \| sum {value} \| histogram {count, sum?, bounds[], bucketCounts[], min?, max?, exemplars[≤4]}}` | exactly when `kind = metric` |
| `span` | `{name, spanKind (internal, server, client), start, end, durationSeconds, status (unset, ok, error), statusMessage? ≤ 256}` | exactly when `kind = span`; `traceId` and `spanId` required; `time` = `end`; `statusMessage` only with `error` |
| `state` | `{entity, schemaId, revision, payload \| null, tombstone?, expiresAt}` | exactly when `kind = state` |

The batch envelope is `source` (`{serviceName, serviceVersion ≤ 64, instanceId}`)
plus `sentAt` and `records` (1–256, and at most the frame minus the 4 KiB
envelope reserve, whichever limit is reached first).

**Stored members** (re-check Q-E). The collector adds these to every record
it stores, and every read returns them; a producer never sends them (row
W12): `managedServer` (from its credential table), `instanceId` (the one
bound at the delivering session's hello, section 7; on a captured stderr
line, present only once the child's hello has bound one, section 5),
`childGeneration` (on a captured stderr line only: the spawn's child
generation, section 5), `observedTime` (the receive time), `channel`
(`default` or `logs`), `position` (the ring position, section 9; full
review F1), and `skewed: true` when the batch's `sentAt` was off by more
than 5 s (section 8). A local engine's reads return `channel` and `position`
for its own rings. An event cannot be
over the 16 KiB bound: its schema is bounded by construction (section 5;
row S17), and it carries no attributes (owner ruling, 2026-12-12; row S18).

### A.3 Descriptor and shared vocabulary

A descriptor is `{id, name, description ≤ 512, instrument (gauge, sum,
histogram), unit (UCUM), valueType (int, double), monotonic?, temporality
(cumulative), dimensions [{name, values?}] ≤ 8, owner, buckets?}`.

The v1 template catalog (`cssa/metric`), each with its counting moment and
reset boundary documented in code and pinned by tests:

| Family | Instrument / unit | Dimensions |
| :--- | :--- | :--- |
| `process.memory.heap_alloc`, `process.memory.resident` | gauge / `By` | — |
| `runtime.go.goroutines`; `runtime.go.gc.collections` | gauge / `1`; sum / `1` | — |
| `process.cpu.time`; `host.cpu.utilization` | sum / `s`; gauge / `1` | — |
| `rpc.server.requests`; `rpc.server.duration` | sum / `1`; histogram / `s` | `tool`, `outcome` |
| `rpc.client.requests`; `rpc.client.duration` | sum / `1`; histogram / `s` | `server`, `tool`, `outcome`, `attempt` |
| `cache.requests` | sum / `1` | `cache`, `result` |
| `storage.operations`; `storage.operation.duration`; `storage.size` | sum / `1`; histogram / `s`; gauge / `By` | `operation`, `backend`, `area` |
| `llm.requests`; `llm.request.duration`; `llm.tokens` | sum / `1`; histogram / `s`; sum / `{token}` | `provider`, `model`, `tier`, `outcome`; tokens add `direction`, `provenance` |
| `workflow.stage.duration`; `workflow.stage.completions` | histogram / `s`; sum / `1` | `stage`, `outcome` |
| `search.provider.attempts`; `search.results` | sum / `1`; histogram / `1` | `provider`, `type`, `outcome` |
| `artifact.transfer.bytes`; `artifact.transfer.duration` | sum / `By`; histogram / `s` | `operation`, `outcome`, `class` |
| `cssa.records`, `cssa.bytes`, `cssa.queue.depth`, `cssa.reader.gaps`, `cssa.log.records`, `cssa.late_samples` | sums / `1` or `By`; gauge / `1` | `stage`, `kind`, `reason`, `severity` |

Declared state schemas in v1: `workflow.stage`, `peer.connection`,
`provider.availability`, `storage.index_status`. Each is a closed object with
enum statuses, never formatted strings.

### A.4 Wire DTOs

| Type | Members |
| :--- | :--- |
| `HelloParams` | `protocols` = [`cssa/1`], `profiles`: exactly one element, `default` or `logs`, enforced by the schema (any other offer closes the connection, the same for every credential; a reader or control credential offering `logs` is not usable, A.9), `encodings` = [`identity`], `credentialId`, `clientNonce` (64 hex), `schemaHash` (64 hex); producers send both `instanceId` and `expectedIntervalSeconds` (2–30), readers and control sessions neither (A.9). No `role`: the credential carries it |
| `HelloResult` / `AuthParams` | As in 0044 A.6, with CSSA labels (A.9); `profiles` always equals the offer |
| `AuthResult` | `sessionId`; `generation`; `limits {maxFrameBytes, maxBatchRecords, maxRecordBytes, dedupWindowRecords, maxOutboxRecords, maxOutboxBytes, heartbeatSeconds}`. `heartbeatSeconds` echoes the accepted `expectedIntervalSeconds` on a producer **default** session, and is 0 on a producer log session and on reader and control sessions (full review F4). Every limit binds the session: the producer closes batches at `maxBatchRecords` and the frame (section 8), keeps records within `maxRecordBytes`, keeps its outbox within `dedupWindowRecords`, `maxOutboxRecords` and `maxOutboxBytes`, and heartbeats at `heartbeatSeconds` when it is not 0, never on a session where it is 0; the collector refuses a batch or record over its limit with 3008 (W5) |
| `CatalogPutParams` / `Result` | `{descriptors[], eventSchemas[], stateSchemas[], manifests[]}` (each ≤ 64 KiB; total ≤ the frame minus the reserve) → `{catalogHash}`; conflict error data names the ID |
| `ExportParams` / `Result` | `{catalogHash, source, sentAt, records[], gaps?}`, `records` being wire records (A.2) → `{generation, accepted [[from, to]…], duplicates [[from, to]…], rejected [{seq, reason, retryable}] ≤ 256, cursor, durability: "volatile"}`. `cursor` is the collector's ring cursor after this batch, for diagnostics only; the producer never reads with it |
| `gaps` (export and log append) | `[{from, to, reason (superseded, shed)}]`, at most 64 entries: ranges of this channel's `seq` that the producer assigned and will never send, each reported once, in the next batch after the loss (section 8; W13). The bound every range lies below, the ranges that are 3005, overlaps with numbers already accepted, repeated reports and re-labelled `unknown` ranges follow section 8, "Gap report edges" (W17) |
| `HeartbeatParams` | `{instanceId, seqHighWater, sentAt}` (notification) |
| `SnapshotGetParams` / `Result` | `{sources?[], kinds?[]}` → `{snapshotId, generation, watermark, asOf, freshness [{source, lastSeen, status (live, stale, stopped, unavailable, not_adopted)}], missingSources[], state[], latest[]}` |
| `RecordsReadParams` / `Result` | `{cursor?, source, channel (default, logs), kinds?, severityMin?, limit 1–500}` → `{records[], nextCursor, gaps [{instanceId, from, to, reason (superseded, shed, rejected, evicted, unknown)}]}`. One read names one ring (full review F1, F19; R12, R13): with no cursor it starts at the oldest retained record of that ring; a cursor whose ring is not the named `source` and `channel` is 3005. `kinds` (`event`, `metric`, `span`, `state`) applies to the default channel and `severityMin` to the logs channel; either on the other channel is 3005. `records` are stored records (A.2); `gaps` are in `(instanceId, seq)` terms, one entry per instance. An expired cursor, a generation change, a corrupt record, a newer format and a missing ring are errors 3011–3014 and 3010, never result flags |
| `SeriesReadParams` / `Result` | `{source, descriptorId \| derived, transform (value, rate, increase, quantile), quantile?, windowSeconds 10–86400, groupBy?[], filters?{}}`, with exactly one of `descriptorId` and `derived` (a derived-series ID from a manifest, A.6; full review F19) → `{series [{dimensions, points [{time, value \| status, reason?}]}], insufficientData?}` |
| `SubscribeParams` / `Result` | `{sources?[], kinds?[]}` → `{subscriptionId}`; `UnsubscribeParams {subscriptionId}` → `{}`; an unknown ID is 3010 |
| `ChangedParams` | `{subscriptionId, watermark, resnapshot?}` (notification); `resnapshot: true` tells a lagging reader to take a new snapshot |
| `ClosingParams` | `{reason (superseded, revoked, shutdown), retryAfterMs?}` (notification, collector to any session, sent just before the collector closes it) |
| `LogsAppendParams` / `Result` | `{sentAt, firstSeq, scopes [{name, version}] ≤ 32, records [LogEntry] 0–256, gaps?}` → as `ExportResult`. `records` may be empty only when `gaps` is present (a gaps-only append, row W15); both empty is 3005 `invalid_record`. The batch is ≤ 64 KiB encoded |
| `LogEntry` | `scope` (index into `scopes`) req; `time?` (absent when the slog time is zero, full review F15); `severityNumber` req; `severityText?`; `body` req; `attributes?` (nested groups, A.1); `traceId?`, `spanId?`, `parentSpanId?`, `traceFlags?`; `sessionId?`, `operationId?` ≤ 128 bytes (full review F16; W16); `eventName?` ≤ 128; `error?`; `truncated?`, `originalLength?`, `droppedAttributes?`. The collector adds the stored members (A.2) when it stores the record; on the wire none is sent |
| `LogsSetLevelParams` / `Result` (collector → producer) | Defined in 0047 Appendix A.2, held to this record's golden test (S8) |
| `SetLevelParams` / `Result` (control → collector) | Defined in 0047 Appendix A.1, held to this record's golden test (S8) |

### A.5 Error catalog

| Code | Name | Meaning |
| :--- | :--- | :--- |
| 3001 | `busy` | Admission or reconnect storm; or the audit of a dial, restore or configured change could not be written to the fleet log file by the fleet-log sink's own write deadline, or a log-level target was still held by another request at the end of the lock wait; in both cases nothing is relayed and the dial table is unchanged (0047 sections 7 and 10); `retryAfterMs` |
| 3002 | `schema_mismatch` | `schemaHash` not supported |
| 3003 | `unknown_descriptor` | A record references an unregistered descriptor |
| 3004 | `conflict` | Descriptor or catalog conflict; or an agent dial or agent restore against a dashboard dial in force, which takes precedence (0047 section 7) |
| 3005 | `invalid_record` | Validation failure (field path in `data`); or a level or TTL that 0047's rules refuse, a dial target of `*`, or a malformed level request (0047 sections 3–6) |
| 3006 | `too_old` | Below the dedup low watermark |
| 3007 | `cardinality` | Series or entity cap exceeded |
| 3008 | `too_large` | Batch or record over its limit inside a well-formed frame; a frame over the ceiling is closed instead (W1) |
| 3009 | `forbidden` | Method, or record kind, outside the session's role or profile |
| 3010 | `unavailable` | Source, cursor or subscription unavailable (uniform): an unknown or unreachable source, a missing ring, or an unknown subscription ID; and, for log-level control (0047 Appendix A.5), an unknown target; a managed server not yet cut over, not running, or with no live log session; a relay that failed after the audit; or a producer that reported a floor other than the one relayed (0047 section 9) |
| 3011 | `cursor_expired` | Overwritten cursor |
| 3012 | `generation_changed` | Collector restarted since the cursor |
| 3013 | `corrupt_record` | A ring record failed its checksum; the read resumes after it |
| 3014 | `unsupported` | A record or cursor of a newer format |

`data` is `{reason, path?, retryAfterMs?, retryable?}`. It never contains
record bodies, credentials, or raw input.

### A.6 Manifest

| Member | Rule |
| :--- | :--- |
| `dashboardId`, `title` | `^[a-z][a-z0-9-]{0,63}$`; ≤ 128 bytes |
| `panels` | 1–24, each `{id, title ≤ 128, description? ≤ 512, view, query}` |
| `view` | `timeseries`, `stat`, `histogram`, `stateTable`, `logs` |
| `query` (union by view) | `timeseries`/`stat`: `{metric \| derived, transform (value, rate, increase), windowSeconds, groupBy?, filters?}`; `histogram`: `{metric, quantiles? ≤ 5, windowSeconds}`; `stateTable`: `{schemaId, columns ≤ 12, limit ≤ 200}`; `logs`: `{severityMin, limit ≤ 200}` |
| `derived` | `{id, expression: ratio \| errorRate \| availability, numerator, denominator}` over declared descriptors only; semantics in A.8 |
| Forbidden | Scripts, templates, SQL, PromQL, URLs, HTML, other sources' identifiers |

### A.7 Go types

Added by the fold (review R8). Every type is in package `cssa` unless named.
Field names are Go-exported forms of the wire members.

| Type | Definition |
| :--- | :--- |
| `Options` | `Namespace string` (req); `Service Source` (req); `Root string` (default `<UserCacheDir>/<Namespace>/cssa`); `Exporter *ExporterOptions` (nil = local only); `Sizes Sizes` (zero value = the section 9 defaults); `Redact *redact.Policy` (nil = the fleet default); `Sinks []Sink`; `Manifests ManifestValidator`; `Clock Clock` (nil = the real clock; the fake clock seam of 0038 C7); `CloseTimeout time.Duration` (default 5 s); `Logger *slog.Logger` for CSSA's own emergency diagnostics (nil = sanitized stderr) |
| `ExporterOptions` | `Endpoint string`; `Credential Credential`; `ExpectedInterval time.Duration` (2–30 s, default 10 s); `Logs *LogExportOptions` (nil = no log session; full review F19) |
| `LogExportOptions` | `InitialFloor slog.Level`, the admission floor the producer starts at, from `MCP_CSSA_LOG_LEVEL` (section 6) |
| `Credential` | `ID string`; `Secret` (self-redacting; `String` and `LogValue` print `[REDACTED]`). `ParseCredential(s string) (Credential, error)` reads `<id>.<secret>`; `CredentialFromEnv() (Credential, bool, error)` reads `MCP_CSSA_CREDENTIAL`, unsets it, and reports whether it was present |
| `ExporterOptionsFromEnv` | `func ExporterOptionsFromEnv() (*ExporterOptions, bool, error)`: reads `MCP_CSSA_ENDPOINT`, reads the credential through `CredentialFromEnv` (so it is unset), and sets `Logs` when `MCP_CSSA_LOG_LEVEL` is present, its floor mapped per section 6 (a present value that is not a level name means `INFO`, with one warning; a missing one with `MCP_CSSA_ENDPOINT` present leaves `Logs` nil, with one warning); reports false, with no warning, when neither the endpoint nor the credential is present; a host's `main` calls it explicitly (section 2; full review F19) |
| `Source` | `ServiceName`, `ServiceVersion`, `InstanceID string` (`InstanceID` is set by `New`; a caller value is rejected) |
| `Scope` | `Name`, `Version string` |
| `DescriptorID`, `SchemaID`, `ManifestID` | `string` types validated per A.1 |
| `Attribute` | `struct{ Key string; Value Value }`; constructors `String`, `Bool`, `Int64`, `Float64`, and `Group(key string, attrs ...Attribute)` (logs only). Never on an event record (row S18) |
| `Value` | A tagged scalar with `Kind() ValueKind` (`KindString`, `KindBool`, `KindInt64`, `KindFloat64`, `KindGroup`) |
| `Record` | The A.2 wire record, with no stored member: common members plus exactly one of `Log *LogBody`, `Event *EventBody`, `Metric *MetricBody`, `Span *SpanBody`, `State *StateBody`. With `Event` set, `Attributes` must be empty: `Emit` returns `ErrInvalid` otherwise (row S18) |
| `Catalog` | `Descriptors []Descriptor`; `EventSchemas`, `StateSchemas []Schema`; `Manifests []json.RawMessage`, validated by `dashboard` through the `ManifestValidator` interface, set in `Options.Manifests` (nil rejects any manifest) |
| `ManifestValidator` | `interface{ Validate(raw json.RawMessage, c *Catalog) error }`; `dashboard.Validator()` returns the fleet implementation |
| `Schema` | The restricted profile of section 3: `ID SchemaID`; `Fields []Field`; `Field{Name string; Type FieldType; Required bool; MaxLength int; Enum []string; Min, Max *float64; Items FieldType}`. `FieldType` is the closed enumeration `FieldString`, `FieldBool`, `FieldInt`, `FieldDouble`, `FieldEnum`, `FieldTimestamp`, `FieldArray`; `Items` is set exactly when `Type` is `FieldArray` and names a scalar type, never `FieldArray`. There is no object type, so a payload has no nested objects (full review F13) |
| `Sink` | `interface{ Name() string; Write(context.Context, []Record) error; Close(context.Context) error }`; each sink runs on its own bounded worker |
| `Clock` | `interface{ Now() time.Time; NewTimer(time.Duration) Timer }` |
| `Health` | `Queues map[string]QueueHealth`; `Dropped map[string]int64` (by kind and severity); `Upstream UpstreamState` (`disabled`, `connecting`, `live`, `unavailable`); `LastExportSuccess time.Time`; `Generation string` |
| `Code` | `type Code int` with constants for 3001–3014; `*Error{Op string; Code Code; Err error}` implements `Error` and `Unwrap` |
| `query.SnapshotQuery` / `query.Snapshot` | The `SnapshotGetParams` and `SnapshotGetResult` members of A.4 |
| `query.Cursor` | `string`, opaque (A.1) |
| `query.RecordsQuery` | The `RecordsReadParams` members of A.4: `Cursor Cursor` (empty = the oldest retained record); `Source string` (empty = the engine's own source, locally only); `Channel string` (`default` or `logs`); `Kinds []string`; `SeverityMin int`; `Limit int` (full review F19) |
| `query.StoredRecord` | The A.2 stored record: `cssa.Record` plus `ManagedServer`, `InstanceID`, `ChildGeneration`, `ObservedTime`, `Channel`, `Position`, `Skewed` (full review F17; delta check D-5) |
| `query.Page` | `Records []StoredRecord`; `Next query.Cursor`; `Gaps []Gap{InstanceID string; From, To uint64; Reason string}`, in `(instanceId, seq)` terms (full review F1) |
| `query.SeriesQuery` / `query.SeriesResult` | The `SeriesReadParams` and `SeriesReadResult` members of A.4, `Source` and exactly one of `DescriptorID` and `Derived` included |
| `query.SourceStatus` | `ManagedServer string`; `Source cssa.Source`; `Status` (`live`, `stale`, `stopped`, `unavailable`, `not_adopted`); `LastSeen time.Time`; `Skewed bool`, true while the source's latest batch or heartbeat was skewed (section 8; row D14) |
| `logs.HandlerOptions` | `Level slog.Leveler` (default INFO); `AddSource bool`; `ReplaceAttr` is **not** offered, because redaction and reserved-field protection must not be bypassed |
| `metric.Observer` | `ObserveInt64(v int64, attrs ...cssa.Attribute)`; `ObserveFloat64(v float64, attrs ...cssa.Attribute)` |
| `metric.Registration` | `interface{ Unregister() error }` |
| `cssamcp.Install` | `func Install(s *mcp.Server, e *cssa.Engine) error`: installs the observation middleware in `Server.Observation`; returns go-mcp-lib's error when an observer is already installed (section 13) |
| `cssamcp.Wrap` | `func Wrap(e *cssa.Engine, next mcp.Middleware) mcp.Middleware`: the same middleware, recording into `e`, composed in front of a host's own observer |
| `cssamcp.RegisterInternalLogsTool` | `func RegisterInternalLogsTool(s *mcp.Server, r query.Reader, domain string, opts InternalLogsOptions) error`; `InternalLogsOptions{DefaultSource string}` (empty means the serving process's own source); input members in A.11 |

### A.8 v1 events, state schemas, and derived series

Added by the fold (review R8). Each payload follows the restricted schema
profile of section 3. "enum" lists every value.

**Events.**

| Name | Payload |
| :--- | :--- |
| `cssa.policy.changed` | `trigger` enum (`high_water`, `recovered`, `reader_lag`); `admissionFloor` enum (`trace`, `debug`, `info`, `warn`, `error`); `exportIntervalSeconds` int 1–30; `shedding` bool |
| `tool.completed` | `tool` string ≤ 128; `outcome` enum (`ok`, `tool_error`, `protocol_error`, `cancelled`); `durationSeconds` double ≥ 0 |
| `provider.fallback` | `provider` string ≤ 64; `fallbackTo` string ≤ 64; `reason` enum (`error`, `timeout`, `rate_limited`, `captcha`, `empty`) |
| `provider.captcha` | `provider` string ≤ 64; `action` enum (`backoff`, `fallback`, `abandoned`) |
| `source.lifecycle` | `managedServer` string ≤ 128; `state` enum (`started`, `stopped`, `respawned`, `exited`); `exitCode` int, optional |
| `cssa.control.audit` | A v1 fleet event, defined with its durability in 0047 section 10 and Appendix A.4 |
| `cssa.session.superseded` | `managedServer` string ≤ 128; `profile` enum (`default`, `logs`); `sameInstance` bool. Emitted on every newest-wins close; `sameInstance: false` means two processes share one credential |

**State schemas.**

| Schema | Payload |
| :--- | :--- |
| `workflow.stage` | `workflow` string ≤ 128; `stage` string ≤ 64; `status` enum (`pending`, `running`, `succeeded`, `failed`, `cancelled`); `startedAt` timestamp; `updatedAt` timestamp |
| `peer.connection` | `peer` string ≤ 128; `status` enum (`connecting`, `connected`, `degraded`, `disconnected`); `since` timestamp; `lastError` string ≤ 256, optional |
| `provider.availability` | `provider` string ≤ 64; `status` enum (`available`, `degraded`, `unavailable`, `rate_limited`); `since` timestamp; `retryAt` timestamp, optional |
| `storage.index_status` | `index` string ≤ 128; `status` enum (`ready`, `building`, `stale`, `failed`); `documents` int ≥ 0, optional; `updatedAt` timestamp |

**Derived series.** All are computed over the window's reset-aware
differences, never over raw cumulative values:

* `ratio(n, d)` = Δn / Δd over the window. If Δd is 0, the result is
  "insufficient data".
* `errorRate(requests)` = Δ(requests where `outcome` ∈ {`tool_error`,
  `protocol_error`}) / Δ(requests). `cancelled` counts in neither the
  numerator nor the denominator.
* `availability(requests)` = 1 − `errorRate(requests)`. It is a success
  ratio over calls, not a fraction of time live. A time-live figure comes
  from source status, not from a derived series.
* A derived series names descriptors of the same source, or fleet templates
  whose descriptor hashes match (section 3, "Catalog scope").

### A.9 CSSA delta to the 0044 A.6 handshake

Added by the fold (review R2). Notation, LP, LIST, str, K and HMAC are as in
0044 A.6. Only what differs is stated. HFSC's A.6 is unchanged.

```text
Labels
  "cssa/1 transcript"  "cssa/1 server proof"  "cssa/1 client proof"

Credential (all minted in the gateway process: a producer credential by the gateway at spawn,
  the reader and control credentials by the collector at start. Keys are held in the collector's
  in-memory table; a producer's secret also sits in its child's environment until read, and the
  reader and control secrets in their 0600 files.)
  credentialId = hex(16 bytes crypto/rand); secret = RawURLEncoding(32 bytes)
  table entry  = {credentialId, key K, role (producer | reader | control), managedServer,
                  childGeneration and logsAllowed (producers), revoked, liveSessions per profile}
  no expiresAt. A producer credential is revoked when its child exits. A reader or control
  credential is minted per collector process, kept across in-process generations (D5), and
  revoked when that process ends (K8).
  control credential (Q10 G3; owner ruling Q13, from K5 option A): stored under the reader
  credential's file rules in <instance>/run/control.json, and held only by the dashboard
  process, an operator surface a person drives. No MCP tool, the gateway's own included,
  reads it. It may call cssa.control.setLevel only. The agent's dial (Q18) is an in-process
  call that opens no session and uses no credential.
  The per-spawn LLM credential of Q6 A1 is the pool's, not CSSA's, and never reaches this table.

Transcript
  T = LP("cssa/1 transcript")
    ‖ LIST(hello.protocols) ‖ LIST(hello.profiles) ‖ LIST(hello.encodings)
    ‖ LP(str(hello.credentialId)) ‖ LP(str(hello.clientNonce))
    ‖ LP(str(hello.schemaHash))
    ‖ LP(str(hello.instanceId))                 (LP("") when absent: readers, control)
    ‖ LP(dec(hello.expectedIntervalSeconds))    (LP("") when absent: readers, control)
    ‖ LP(str(result.protocol)) ‖ LIST(result.profiles) ‖ LIST(result.encodings)
    ‖ LP(str(result.serverNonce))
  TH     = SHA-256(T), as A.6, reserved.
  proofs = HMAC(key, LP(label) ‖ T), as A.6, with the CSSA labels.
  dec(n) = the shortest decimal ASCII of the integer n: no sign, no leading zeros ("10") (K2).
  LP("") always means absent. T is injective only because the schema forbids an empty
  instanceId (the A.1 pattern) and expectedIntervalSeconds is an integer 2-30 (K2).

Flow: as A.6 steps 0-6, with these changes
  0. Pre-auth admission is section 9's (owner ruling Q14; K10): 16 slots, then a queue of 64
     in accept order. When the queue is full, the oldest queued connection is closed to admit
     the new one, as A.6 evicts its oldest. A queued connection is closed after 10 s without a
     slot. A.6's 2 s first-frame and 10 s handshake timers start when the connection gets a
     slot. A.6's peer check and 4 KiB pre-auth frame are unchanged.
  2. In this order, from the hello alone and the same for every credential:
     a. Schema validation, including hello.profiles = exactly one of "default" or "logs".
        Failure closes, as A.6.
     b. schemaHash ∉ {current, previous} → 3002 schema_mismatch, before any credential
        lookup, for every role (K3).
     c. Selection from the offer alone (K1): result.protocol := "cssa/1",
        result.profiles := hello.profiles, result.encodings := hello.encodings (the schema
        allows only ["identity"]). Never credential-dependent, as 0044 section 9 and A.6 step 2.
     d. usable := exists ∧ ¬revoked ∧ fits(role, hello) ∧ allowed(role, profile)
                  ∧ (profile ≠ "logs" ∨ logsAllowed)                          (K1, K12)
        fits(producer)         = instanceId and expectedIntervalSeconds both present
        fits(reader | control) = both absent                                  (K2)
        allowed(producer)      = {default, logs}
        allowed(reader)        = allowed(control) = {default}
        usable is evaluated in full, with no early return, before the proof is computed (K17).
        key := usable ? K : dummyKey. No session cap, no expiresAt.
     A credential that is not usable, for any reason, gives the same bytes and close
     behaviour as an unknown credential.
  3. The client checks result.protocol ∈ offered, result.profiles = hello.profiles (equality,
     K1), and result.encodings ⊆ offered, then verifies the server proof as A.6.
  5. After ok, atomically, in this order:
     producer: if this credential has 10 admitted sessions in the sliding last 60 s across
               both profiles, respond 3001 busy {retryAfterMs} and close. The live session is
               kept, and the refused attempt is not counted (K4).
               Else, if this credential has a live session of this profile, send it
               cssa.closing {reason: "superseded"} and close it, and emit
               cssa.session.superseded, with sameInstance false when its bound instanceId
               differs. Then count the admission. One live session per credential and profile, so the default and
               log sessions coexist.
     reader:   if liveSessions = 8, respond 3001 busy {retryAfterMs} and close; else
               liveSessions++. No newest-wins.
     control:  if liveSessions = 2, respond 3001 busy {retryAfterMs} and close; else
               liveSessions++.
     The role and profile in every later check come from the table entry and the selection,
     never from a later wire member. Busy replies come only after the proof is verified.
  6. Post-auth: hello/auth again and JSON-RPC batches → close. The only client notification
     processed is cssa.heartbeat from a producer default session; any other client
     notification → close (K9). The collector sends cssa.changed to reader sessions only,
     cssa.logs.setLevel (a request) to producer log sessions only, and cssa.closing to a
     session it is about to close. A control session may call cssa.control.setLevel only;
     any other method → 3009 forbidden (K14).

Post-auth frames carry no MAC of their own. Their integrity and confidentiality rest on the
IPC access control (section 6). A non-local transport would need a session key derived from
TH, which stays reserved (K16).
```

Vectors (`TestCSSAHandshakeVectors`), computed with K = `00 01 02 … 1f`,
`protocols` [`cssa/1`], `profiles` [`default`], `encodings` [`identity`],
`credentialId` `00112233445566778899aabbccddeeff`, `clientNonce` `aa`×32,
`schemaHash` `cc`×32, and a result of `cssa/1`, [`default`], [`identity`],
`serverNonce` `bb`×32. The same code first reproduced 0044's V1 byte for
byte, as a control:

```text
C1 producer  instanceId "0123456789abcdef0123456789abcdef", expectedIntervalSeconds 10
  len(T)       = 389
  TH           = f3786f252fa28752c390fb9e4d9a4054826a763bf90c2b4029cd84b2eacca66d
  serverProof  = bf6081675d1707eeea3e9ed29ecb6cb9171709600307a669c03b1d2a899bfdec
  clientProof  = 0ab39ab451f35e8f7fc93ec45f05f90453a5c6aad0b0c0aafd36b4e2f7b8bb82
C2 reader    no instanceId, no expectedIntervalSeconds
  len(T)       = 355
  TH           = 11eff6b68530c7ee3c3daf32a3451907cb98eb83a572f5ec543de0647290d2fc
  serverProof  = fcc673d1d5517d5e8c7f564b7a80acf15b3c7d41001b536cdd6eafa53685dead
  clientProof  = 602e76eee48e8183100c1b1abaf2cab208f486e76ceab66d7851e87f5ce9c379
C3 producer log session   as C1, with hello and result profiles ["logs"]
  len(T)       = 383
  TH           = 8b06094c46c99cd6e677806944451a92ba0d5c305cf4f7d97b8aaafe7de38d7d
  serverProof  = e123cfadfe2d5b6fdf12c298aad96706365788d69f10c7f2334fb0b2606b2e54
  clientProof  = e8f7fa4cbdc65ac08142cc18c2d2fb5b9134aa2a6a068534e2db6a6599edeb52
```

A plant that changes `schemaHash` after the proofs were computed must fail
verification (row A12). It did in the derivation script. The fold of the
cryptographic review changes no transcript member for these three cases, so
the vectors stand.

This delta, including the profile selection and the control role, had its
focused cryptographic review on 2026-12-12. An independent derivation in that
review reproduced C1–C3 and 0044's V1 and V2 byte for byte, and five planted
member changes (`schemaHash`, `instanceId`, the interval, `credentialId`, the
profile) each changed the proof. Its findings K1–K17 are folded above and
listed in More Information, "Cryptographic review disposition".

### A.10 Tool-outcome signal, version 2

Added by owner ruling Q6 (option O1). It is carried in a `tools/call`
result's `_meta` under the go-mcp-lib 0016 FA17 key
`io.github.maccavelli/orchestratorSignal`. It is a business signal for
MagicTools' routing intelligence, not a CSSA record, and it is specified
here because CSSA's `rpc.client.*` outcome dimension reads the same value.

| Member | Type | Rule |
| :--- | :--- | :--- |
| `v` | int | req; `2`. A value without `v` is version 1, the value go-mcp-lib's current `orchestrator.Middleware` writes; servers still on mcplib send no `_meta` signal at all. A version 1 value is ignored and counted. A server that has not adopted version 2 keeps the text parse (section 13; owner ruling Q27; full review F21) |
| `outcome` | enum | req; `ok` (the tool did what was asked), `empty` (it ran and found nothing), `partial` (some of what was asked), `degraded` (a fallback path was used) |
| `reason` | enum | optional; `no_match`, `filtered`, `truncated`, `rate_limited`, `fallback_provider`, `cache_only`, `timeout_partial`, `other` |
| `category` | string | optional; ≤ 64 bytes, `^[a-z][a-z0-9_.-]{0,63}$`; the tool's own bounded label |
| `inferred` | bool | optional; `true` when the producer's phrase heuristic, not the tool, set `outcome` |

Rules:

* The whole encoded value is at most 1 KiB, and it is a closed object:
  unknown members are rejected, and the signal is then ignored and counted.
* `isError: true` is a failure whatever the signal says. An `outcome` other
  than `ok` with `isError: true` is ignored and counted.
* Version 1's `success`, `confidence` and `intent_context` are not carried.
  Free text never enters routing data.
* `fleet/orchestrator` gains `SetOutcome(result, Outcome)`, which writes this
  value and keeps every other `_meta` member, as `Inject` does. Its
  `Middleware` writes `{v: 2, outcome, inferred: true}` from `Classify`
  only when the handler set none. The change is built in this repository's
  `fleet` module after 0043's move, never in go-mcp-lib (owner ruling Q27).

### A.11 Gateway tool inputs

Added by the re-check fold (owner ruling Q10 V1). These are members of
MagicTools' own MCP tools, declared from Go types as
[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
requires.

| Tool | New input and result members |
| :--- | :--- |
| `get_internal_logs` | Input `source?`: a managed-server name, `magictools`, or `*`. Absent means the serving process's own source. An unknown name is a tool error naming it. A child's copy declares the same input; there, absent and `*` read its own ring and every name is unknown (row L19) |
| `analyze_system_logs`, `update_config` | Their log-level members are defined in 0047 Appendix A.3 |

## More Information

**Relationships.**

* Consolidates
  [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](../reports/0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md).
* Coordinates with
  [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md):
  its measurement corrections stand, and its Phase 6 deletion executes.
* Shares primitives with
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md).
* Depends on
  [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
  S1.
* Keeps business tool schemas independent of
  [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md).
* Moves go-mcp-lib 0016 FA17's `_meta` signal to version 2 (Appendix A.10;
  owner ruling Q6), which needs a coordinated note in that record. The code
  change is made in this repository after 0043's move, never in go-mcp-lib
  (owner ruling Q27).
* Keeps the owner's 0025 B6 ruling (one token ledger, including backplane
  spend) intact whatever Q6 decides.
* Log-level control was split out, by owner ruling on 2026-12-12, into
  [0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md),
  which builds on this record's control role, credential and log channel.

**Departures from 0038's proposals**, so that nothing changes silently. The
first draft recorded several of these as decided. The fold turned each into
an owner question, and the owner ruled on 2026-12-12:

| Topic | 0038 | Here | Status |
| :--- | :--- | :--- | :--- |
| Frame binding | Newline-delimited JSON; length prefix as an alternative to measure | 4-byte length prefix, shared with HFSC | owner ruling **Q11**: amended |
| Numbers | Decimal strings and an `{"int": …}` / `{"double": …}` union | I-JSON integers with a reset at the bound; type from the descriptor | owner ruling **Q11**: amended |
| Field case | snake_case | lowerCamelCase (OTLP/JSON, MCP, HFSC) | owner ruling **Q11**: amended |
| Canonical hash | Sorted keys, no whitespace, decimal-string integers | RFC 8785 (JCS) | owner ruling **Q11**: amended |
| Local binding | Unix socket or Windows pipe, optional authenticated loopback fallback | No loopback fallback | owner ruling **Q12**: amended |
| MCP presentation sink | Optional, filtered sink for client compatibility | None; MagicTools' MCP log bridge and Badger log sink retired; sub-server logs arrive on the CSSA log channel | owner ruling **Q10**: amended (MCP SEP-2577 deprecates MCP logging) |
| Remote log-level dial | Offer as a scoped, TTL-bounded, audited control capability (C5) | In v1, decided in 0047, which carries its own departures table against C5 | owner ruling **Q10** G3; moved to 0047 on 2026-12-12 |
| Pre-auth admission | 16 concurrent handshakes and a small queue (H2) | 16 slots and a queue of 64; the oldest queued connection is evicted when full, as 0044 evicts its oldest | owner ruling **Q14**: amended (eviction added) |
| Trace key | A prefixed CSSA key in `_meta` (G1) | Unprefixed `traceparent` and `tracestate` (MCP SEP-414) | owner ruling **Q8**: amended |
| Peer binding | Refuse a peer PID that is not a live spawned child (H1) | PID recorded for diagnostics only; the credential is the gate (as 0044) | owner ruling **Q7**: amended |
| Custom severity levels | Nearest range floor (G6) | `clamp(level+9, 1, 24)` | owner ruling **Q9**: amended |
| Duration buckets | Roughly 1 ms to 60 s (G2) | 1 ms to 300 s | owner ruling **Q9**: amended |
| Metric names and units | CSSA names; exporters map them | Same | owner ruling **Q9**: kept |
| Schema evolution | A stated rule is needed; prefer exact accepted identities | Current and previous release hashes accepted | owner ruling **Q5** |
| Orchestrator signal | Undecided between carriers (0036 F6); step 7 removes signal aggregation for adopted servers | Typed `_meta` version 2 only; content-signal parse removed per server when it adopts version 2; `token_spend` retired; the breaker reads the pool | owner ruling **Q6**: step 7 kept, per server; **Q27**: the parse ends at version 2 adoption |
| Clock skew | Compare each record's `time` with receive time (G6) | Compare the batch's `sentAt` | owner accepted the refinement |
| Windows transport | Named pipes | Named pipes, kept (owner ruling 2026-12-11). An earlier draft said `AF_UNIX`, copied from 0044's unratified change; withdrawn | kept |
| Authentication | Scoped tokens, not yet specified | 0044's A.6 construction with the A.9 CSSA delta | decided; A.9 cryptographically reviewed 2026-12-12, findings folded |
| Cold snapshot | An optional cold or offline read mechanism | None in v1 | withdrawn: not findable across instances (section 9) |
| Oversized event | 16 KiB per record, with a structured truncation marker | Bounded by construction at `catalog.put`; events carry no attributes; nothing is cut or dropped | owner rulings 2026-12-12 (S17, S18): amended |

**Review disposition** (2026-12-12). Every finding of the independent review
of the first draft, and where it went. "Fixed" means applied within what
0038, 0044, 0025 or the owner specified, with the rows named.

| Finding | Disposition |
| :--- | :--- |
| R1 import cycle | Fixed: section 2 "No import cycle", section 4; X5 |
| R2 A.6 reuse | Fixed: section 7, Appendix A.9 with vectors; A1, A6, A10–A12. Delivery ruled by Q1; A.9's cryptographic review is done and folded (below) |
| R3 token breaker | Re-ruled: Q6, the breaker reads the LLM pool's ledger (0025 B6); `token_spend` retired; T5, T8 |
| R4 peer PID | Ruled: Q7, diagnostic only; A5 |
| R5 trace key and semantics | Key ruled: Q8, unprefixed. Fixed: `tracestate`, `traceFlags`, `spanKind`, inbound continuation; T1 |
| R6 slog contract | Fixed: nested groups, key rules, kind conversion, `LevelTrace` and `LevelFatal`; L1, L10, L11. Offset mapping ruled by Q9; out-of-bound integers become decimal strings |
| R7 shutdown | Fixed: section 12 order, `OnShutdown`, `Run` semantics, `CloseTimeout`; X2, X4 |
| R8 Appendix A gaps | Fixed: A.7 Go types, A.8 events, states and derived series, quantile method, error codes 3013 and 3014; R10, R11 |
| R9 schema validator | Fixed: restricted schema profile, no new dependency; S13 |
| R10 skew and lateness | Fixed within 0038 G6, by comparing `sentAt`; D7, D8 |
| R11 coalescing | Fixed: unsent only, `superseded` gaps, immutable sent batches; D10 |
| R12 restart and respawn | Fixed: section 9 "Source lifecycle"; D5, D12, D13 |
| R13 window memory | Fixed: window budget; P6 |
| R14 size limits | Fixed: bounding order within 0038's 16 KiB record, envelope reserve, hash-only dedup; L3, W5 |
| R15 schema lockstep | Ruled: Q5, current and previous hashes; W3 |
| R16 prerequisites | Fixed: section 14 "Prerequisites", Go floor, the `HFSC_LLM_TRACE` end at S4; O7 |
| R17 self-adoption | Fixed: measurement inventory, proxy processes, dashboard discovery, mmap deletion after 0044 P6; O3, O4, O6, A13. The Badger sink and MCP bridge are retired, and sub-server logs use the log channel (Q10); L13–L15 (L16 moved to 0047) |
| R18 redaction coverage | Fixed: every kind, ingress re-redaction, the matching rule; L2, L9. Fleet log view kept, with a `source` filter on `get_internal_logs` (Q10); L7 |
| R19 catalog scope | Fixed: per source, fleet templates fixed, merge by hash; S11, S12 |
| R20 instruments | Fixed: observable, float and up-down instruments, negative `Add`, decrease rule; C4, S10 |
| R21 liveness interval | Fixed: heartbeat at the declared interval, 2–30 s; D11 |
| R22 cold snapshot | Fixed: withdrawn; R8 |
| R23 OpenTelemetry naming | Ruled: Q9, names kept, buckets to 300 s |
| R24 `cssamcp` slot | Fixed: `Server.Observation`, `Wrap`, never replace; T2. Soft failure is a declared `outcome` in the version 2 `_meta` signal (Q6); T7 |
| R25 O2 test name | Fixed: `TestCSSAWorkerAndCssaSyncDeleted` |
| R26 other "CSSA" names | Fixed: renamed or retired in the inventory; O4 |
| R27 forbidden code | Fixed: 3009; A6 |
| R28 one carrier | Fixed: error codes only; R11 |
| R29 bucket inclusivity | Fixed: S14 |
| R30 count template | Fixed: S6 |
| R31 sum exemplars | Fixed: histogram-only, as 0038 C1 |
| R32 reset edges | Fixed: S15 |
| R33 span time | Fixed: S16 |
| R34 CRC on a heap ring | Kept, as 0038 G6 specifies; reason in section 9; R2 uses a test hook |
| R35 socket path length | Fixed: section 6 note; `MCP_CSSA_ENDPOINT` carries the bound endpoint |
| R36 OS samplers | Fixed: unavailable per OS; C3 |
| R37 adapter package | Fixed: `hfsccssa`; X3 |
| R38 package count | Fixed: stores and exporter internal; `collect` public |
| R39 hash construction | Fixed: bundle keyed by `$id`, one canonical form for all hashes, a committed vector; JCS by Q11 |
| R40 lag and caps | Fixed: `resnapshot`, reader caps; P5, P7, A11 |
| R41 `instanceId` binding | Fixed: bound at hello in the transcript; A4 |
| R42 dimension caps | Fixed: T6 |
| R43 `Sources` shape | Fixed: a slice and an error |
| R44 request IDs | Fixed: W4 |
| R45 PEM body | Fixed: new pattern, stated as new; L12 |
| R46 `RegisterTool` | Fixed: `cssamcp.RegisterInternalLogsTool`, deprecation; L7, O5 |
| R47 wrapper inheritance | Fixed: noted in section 7 |
| R48 `retryAfterMs` | Fixed: noted as the HFSC exception in section 3 |
| R49 batch limits | Fixed: whichever comes first; W5 |

**Cryptographic review disposition** (2026-12-12). The focused, independent
review of Appendix A.9 found it sound with fixes. Every finding, and where it
went:

| Finding | Severity | Disposition |
| :--- | :--- | :--- |
| K1 profile selection depended on the role, in clear before any proof | blocker | Fixed as 0044 section 9 and A.6 step 2 require: selection from the offer alone, role and profile inside `usable`, the client checks equality; A.9 steps 2 and 3, A.4; A14 |
| K2 role fit named `instanceId` only; absent and empty encode alike | should-fix | Fixed: both producer members or neither, `dec(n)` defined, injectivity dependency stated; A.9; A16 |
| K3 place of the 3002 check unstated | should-fix | Fixed: from the hello alone, before the lookup, for every role; section 6, A.9 step 2b; W3 |
| K4 reconnect limit evicted before it checked; no signal to the superseded session | should-fix | Fixed: rate first, admitted sessions only, sliding window, `cssa.closing`, `cssa.session.superseded`; A.9 step 5, A.4, A.8, section 9; A10 |
| K5 control credential reachable from model-callable gateway tools | should-fix | Owner ruling Q13 (option A): the dashboard process only holds it; no tool does; section 7, A.9; A15. Q18 and Q20 then gave the agent a separate, capped in-process dial through `analyze_system_logs` and `update_config`'s level keys, now in 0047 (rows U2, U5, U6, V7) |
| K6 audit event named no actor and could be trimmed | should-fix | Fixed, then moved to 0047 with the audit event: collector-assigned `surface`, `sessionId`, `peerPid`; the fleet log file is the durable copy (Q15); 0047 section 10, A.4; V17, V18 |
| K7 dial expiry was an absolute time on the producer's wall clock | should-fix | Fixed, then moved to 0047: relative TTL on the producer's monotonic clock, refused outside 60–3600 s; 0047 sections 8 and 9, A.2; V2, V13, V14 |
| K8 credential lifetime contradicted itself | should-fix | Fixed: reader and control per collector process, kept across in-process generations; producer has no `expiresAt`; section 7, A.9; D5 |
| K9 notification allowlist stated two ways | note | Fixed: one client notification processed; section 6, A.9 step 6; W2 |
| K10 pre-auth limits inherited and restated differently | note | Fixed by owner ruling Q14: 16 slots, a queue of 64, the oldest queued evicted when full; A.9 step 0; A19 |
| K11 "Resource sent at hello" with no such member | note | Fixed: Resource stamped by the collector, never sent on the log channel; section 6, A.2; W12 |
| K12 any producer could open a log session | note | Fixed: `logsAllowed` in `usable`; section 6, section 7, A.9; A17 |
| K13 control missing from A.1; loose file creation | note | Fixed: A.1; created with `O_CREAT` and `O_EXCL` at `0600`, atomic, before accept; section 7; A20 |
| K14 control scoping and `source` under-specified | note | Fixed: 3009 for other methods (section 6; A6). The `source` rules (one target, `magictools` by Q16, `*` 3005, unknown or no log session 3010) moved to 0047 section 3; V4 |
| K15 control cap tight for its stated holders | note | Fixed by K5: the gateway holds no control session, so 2 dashboards fit; section 7, section 9 |
| K16 post-auth integrity rests on the IPC ACL, unstated | note | Fixed: stated in A.9; no transport change |
| K17 side channels on the dummy-key path | note | Fixed: `usable` evaluated in full with no early return; A.9 step 2d; A18 |

**Delta re-check disposition** (2026-12-12). The re-check answered a fixed
question list; every review and cryptographic fix had landed. What it found,
and where it went:

| Item | Disposition |
| :--- | :--- |
| Q-B Q4 names no test | The preamble names Q4 as the one ordering ruling the PLAN carries |
| Q-C.2 K5 wording | "The dashboard process" everywhere (Q13) |
| Q-C.3 `cssa.closing` on log sessions | Section 6 lists it |
| Q-C.4 audit in the error partition; `config` and `expired` causes with no emitter | Fleet log file durable (Q15); both causes emitted by the collector; moved to 0047 sections 2, 8 and 10, A.4 |
| Q-C.7 one sequence against two channels; dedup per source | `seq` per instance and channel; dedup per source and channel; contiguous log batches; sections 3, 5, 6, 8, 9 |
| Q-C.8 3008, 3009, 3005 against A.5 | 3008 for batches and records in a well-formed frame; 3009 covers profile and record kind; an unknown source is 3010; A.5, W5, section 6 |
| Q-C.9 no variable for the LLM credential | `MCP_LLM_TOKEN`, minted per spawn (Q17); sections 13 and 14; L15 |
| Q-C.10 `consulted` and the K5 consequence | Metadata and Consequences updated |
| Q-D configured level writable by `update_config` | Owner rulings Q18 and Q20, now carried by 0047 (U5, U6; V6–V11) |
| Q-E superseded event meaning; A.2 log members; skew flag; `get_internal_logs` schema | Emitted on every close; A.2 log and stored members; A.11 |
| Q-F pre-auth eviction; audit partition; MagicTools' own source | Q14 here; Q15 and Q16 now carried by 0047 (U3, U4) |
| Follow-up 1 unrowed K10, K11, K13 | Rows A19, W12, A20 |
| Follow-up 2 "row C1" and ID namespaces | Cited as A11; the preamble separates the namespaces |
| Follow-up 3 Q10 omits W11 | The Q10 row lists W6–W12 |
| Follow-up 4 dial lifecycle | Moved to 0047 sections 8 and 10; V14, V15 |
| Follow-up 5 `heartbeatSeconds` | Echoes the accepted interval, and binds like every limit (second re-check P-5.3); A.4 |
| Follow-up 6 pre-auth timers | Start at the slot; a 10 s queue limit; A.9 step 0, section 9; A19 |
| Follow-up 7 control credential discovery; third dashboard | `controlCredentialPath` in `current.json`; a third dashboard gets `busy` for control and still reads; section 7 |
| Follow-up 8 `MCP_CSSA_LOG_LEVEL` format | A level name; any other present value means `INFO` with one warning (a missing value narrowed by delta check D-5); section 6; L15 |
| Follow-up 9 who mints credentials | All in the gateway process, by kind; A.9 |
| Follow-up 10 `UnsubscribeResult`, `cssamcp` types | A.4, A.7 |
| Follow-up 11 events cannot be cut | First folded as "an event over the bound is rejected with 3008", which departed from 0038's truncation marker. Superseded by the owner's 2026-12-12 rulings: events are bounded by construction and carry no attributes; section 5, A.2; S17, S18 |

**Second delta re-check disposition** (2026-12-12). The confirming re-check
failed, and the owner split log-level control into
[0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md](0047-MADR-control-fleet-log-levels-from-the-dashboard-and-the-agent.md).
Its findings, and where each went:

| Item | Disposition |
| :--- | :--- |
| P-1 Landed | Passed; nothing to fold |
| P-2 the Q10 row's condition cell | Fixed: condition and test cells agree (L7, L13–L15, W6–W13) |
| P-3 restore; "only the agent's tool" | Moved to 0047, with the owner's restore ruling (U8) |
| P-4(a) notification allowlist | Passed; nothing to fold |
| P-4(b) the dial | Moved to 0047 |
| P-4(c).1 "monotonically per instance" | Fixed: per instance and channel; Confirmation |
| P-4(c).2 no carrier for `shed` and `superseded` | Fixed: a `gaps` member on `cssa.export` and `cssa.logs.append`; sections 6 and 8, A.4; W13 |
| P-4(c).3 one ring or two per source | Fixed: one ring per source and channel, sizes split evenly, `<ring>` in the cursor names both; section 9; Confirmation |
| P-4(d) an unknown subscription ID is 3010 | Fixed: 3010's meaning covers it; A.5 |
| P-4(e) spawn variables | Passed; nothing to fold |
| P-4(f) Confirmation omits Q20 | Fixed: Q13–Q20, with the rulings 0047 now carries |
| P-5.1 a pointer to an interface | Fixed: `r query.Reader`; A.7 |
| P-5.2 `Wrap` has no engine | Fixed: `Wrap(e *cssa.Engine, next mcp.Middleware)`; section 13, A.7 |
| P-5.3 "informational" limits | Fixed: every limit binds, and A.4 says how; A.4 |
| P-5.4 stored members omit the instance | Fixed: `instanceId` is a stored member; A.2; W12 |
| P-5.5 `droppedAttributes` untyped | Fixed: an integer ≥ 1, present only when one was dropped; A.2 |
| P-5.6 `magictools` and the `update_config` contract | `get_internal_logs` `source` spells `magictools` (section 5); the reservation and `update_config` moved to 0047 |
| P-6 an event over 16 KiB rejected, not cut | Owner rulings, 2026-12-12: bounded by construction at `catalog.put`, and no free attributes on events; section 5, A.2, A.7; S17, S18 |
| P-6 the dashboard may lower a level | Moved to 0047, with the owner's ruling: raise or restore, never quieter (U7) |
| Follow-ups 1, 2, 4, 6, 9 | Listed below, each with its disposition (owner ruling Q21) |
| Follow-ups 3, 5, 7, 8, 10 | Listed in 0047, each with its disposition |

**Follow-ups** from the second delta re-check. The owner ruled on
2026-12-12, "Fold gap fills now" (row Q21): a follow-up that fills a gap
without departing from 0038, 0044 or an owner ruling is a decided row, and
any other is an open row.

1. Re-check follow-up 1, decided prose with no state-table row or test.
   **Folded:** a third control session gets 3001 (section 7, A.9 step 5),
   row A21; the `heartbeatSeconds` echo (A.4), row W14;
   `controlCredentialPath` in `current.json` (section 7), row A22. The event
   bound named there is row S17, and the attributes case row S18, both by
   owner ruling.
2. Re-check follow-up 2, a third `R` namespace and Q2's "(R9)". **Folded**
   as text: "Requirements" carries 0038's thirteen requirements without
   their R IDs, the State table preamble says so, and Q2 cites "row R9".
   No row: it changes no behaviour.
3. Re-check follow-up 4, no high-water signal on the log channel, so a
   trailing log gap stays invisible until the next batch. **Ruled**, row
   W15 and owner ruling Q22: a gaps-only `cssa.logs.append`, which changes
   one wire DTO in A.4 (`LogsAppendParams.records` is 0–256); A.9 is
   unchanged.
4. Re-check follow-up 6, whether a child's `get_internal_logs` exposes
   `source`. **Folded:** row L19; section 5, A.11.
5. Re-check follow-up 9, the per-source meaning of
   `query.SourceStatus.Skewed`. **Folded:** row D14; section 8, A.7.

**Full review disposition** (reviewed 2026-12-12, folded 2026-12-13). The
blocker and every should-fix finding, and where each went. "Fixed" means
applied with the review's recommended fix, within what 0038, 0044 or an
owner ruling specified.

| Finding | Disposition |
| :--- | :--- |
| F1 cursor and gaps used a per-instance `seq` (blocker) | Fixed: a ring position per ring, assigned at append, never reset within a generation; cursor `<generation>.<ring>.<position>`; `seq` kept for dedup and producer gaps; reader gaps in `(instanceId, seq)` terms; sections 3, 9, A.1, A.2, A.4, A.7, Confirmation; R12 |
| F2 shutdown closed admission before exporter drain logs | Fixed with the review's first option, as 0038's shutdown invariant names exporter drains: CSSA's own diagnostics bypass the gate until step 3 completes, counted; section 12; X2 |
| F3 byte-identical replay kept an old `sentAt` | Fixed: immutability covers `records`, `firstSeq`, `gaps`, `catalogHash`; `sentAt` re-stamped; dedup hash per record; section 8, A.1; D10, D15 |
| F4 a log session told to heartbeat | Fixed: `heartbeatSeconds` is 0 on a log session; section 8, A.4; W14 |
| F5 dedup key did not name the instance | Fixed: keyed by (managed server, `instanceId`, channel); hash after ingress redaction and before stamping; section 8, Sizes; D15 |
| F6 captured stderr had no channel, `seq` or ring | Fixed: the `logs` ring at a gateway-assigned position, scope `stderr`, no `seq`; a forwarding child's stderr sink off; section 5, section 9; L8 |
| F7 MagicTools' own records and "redacted twice" | Fixed: a host `cssa.Sink` hands MagicTools' records to the collector; the gateway engine's file sink off; wording "twice" for producer records, once for the gateway's; section 5; L7, L14 |
| F8 single writer against legacy `MCP_LOG_FILE` | Fixed with the review's first option: a separate legacy file from step 3, also tailed; sections 5, 6, 14; L14, L20 |
| F9 primary collector undefined | Ruled Q24; section 7 "Primary and secondary", section 14; A22, A23 |
| F10 in-process restart and the Windows pipe token | Fixed: listener and endpoint kept per collector process; pipe token renamed `<endpoint-nonce>`; the generations named apart; sections 6, 9, A.1; D5 |
| F11 a log record that cannot fit by cutting the body | Fixed: a last step drops attributes from the last, counted, then cuts the error message; `droppedAttributes` widened; section 5, A.2; L3 |
| F12 redaction lengthening a schema-bound string | Fixed with the review's second option: validate, then redact, and a payload-string redaction is never longer than its match; section 5; S19 |
| F13 depth 2 unreachable; envelope caps missing | Fixed: no nested objects (depth 1), `FieldType` enumerated, `scope.version` ≤ 64, event `name` pattern; sections 3, 5, A.1, A.7; S13, S20 |
| F14 state rules without outcomes | Fixed with the review's outcomes, the 1 s rule compared on record times; section 3; S21 |
| F15 slogtest's zero-time case against a required `time` | Fixed with the review's first option: log `time` optional, absent for a zero slog time; rings order by position; sections 3, 6, A.2, A.4; L1 |
| F16 log channel dropped correlation fields | Fixed: `parentSpanId`, `sessionId`, `operationId` in `LogEntry`; section 6, A.4; W16 |
| F17 stored members not refused on the default channel | Fixed: a wire record and a stored record; A.2, A.4, A.7; W12 |
| F18 no registry member for log forwarding | Ruled Q23; sections 5, 6, 7; L15, A17 |
| F19 Go read API and exporter options against the wire | Fixed: `query.RecordsQuery`, one ring per read, `source` and `derived` on series reads, `query.StoredRecord`, `ExporterOptions.Logs`, `ExporterOptionsFromEnv`, section 2's reference; sections 2, 4, A.4, A.7; R13 |
| F20 the auth file's shared LLM token | Ruled Q25; section 13, section 14; L15, T10 |
| F21 version 1 `_meta` comes from moved servers | Ruled Q27; facts corrected: mcplib servers send text and no `_meta`, go-mcp-lib servers send version 1 `_meta` and no text; sections 13, 14, A.10; T7, T9 |
| F22 pressure and the dial both set the floor | Ruled Q26; section 6, section 8 "Pressure and the log-level dial"; P2 |
| F23 producer gap report edges | Fixed with the review's outcomes; a range that includes a `seq` carried in the same batch is 3005 (as amended by delta check D-1); sections 6, 8, A.4; W17 |
| F24 when 0047's tool changes land | Fixed: with the collector's dial function at step 3; until then `update_config` keeps today's behaviour; section 14 |

**Delta check disposition** (2026-12-13). The delta check of the full-review
fold, and where each finding went:

| Finding | Disposition |
| :--- | :--- |
| D-1 the "below the batch's lowest `seq`" rule refused default-channel batches after coalescing | Fixed: a reported range must not include a `seq` carried in the same batch (3005) nor one already accepted; the review's other outcomes kept; sections 6, 8, A.4; W17. Amended after the second delta check (2026-12-13): a range must also lie wholly below the batch's bound (3005), and "nor one already accepted" is withdrawn: numbers already accepted are ignored and counted, not refused |
| D-4 3010 lacked 0047's cases | Fixed: A.5's 3010 carries 0047 A.5's wording for log-level control |
| D-5 (1) a missing `MCP_CSSA_LOG_LEVEL` warned in every child | Fixed: it warns only with `MCP_CSSA_ENDPOINT` present, and opens no log session; no CSSA variable, no warning; section 6, A.7; L15 |
| D-5 (2) "the `instanceId` of the spawn" undefined | Fixed: a captured stderr line carries the spawn's child generation, and the `instanceId` only once the child's hello bound one; sections 5, 9, A.2, A.7; L8 |
| D-5 (3) the host `cssa.Sink` assumed a collector | Fixed: only in the process that runs the collector; a secondary writes its own instance log file; before step 3, as today; section 5; L14 |
| D-6 the version 1 `_meta` cost read as the writer's | The owner's chosen OQ5 option is quoted in Q27; section 13 cites it |
| Fleet-log sink deadline (0047 delta check, E-4) | 0047 owns the value; the Sizes table points to 0047 row V34 |
| Follow-up 1 "cut over" had no spawn-time source | Ruled Q28: observed, both sets sent; sections 5, 6, 7, 14; L15, L20, A17, Q23 |
| Follow-up 6 the stderr line's `instanceId` and `seq` read as both absent | Settled by the D-5 (2) fix; section 9 |
| Follow-up 8 `not_cut_over` limited to "all" | Settled by Q28's wording in section 6, "Cut over" |

**Full review follow-ups.** The notes of the fresh full review, and the
delta check's follow-ups that are not settled above, are not folded. Each is
a follow-up for the next review, one line each:

* F25 — outbox size per exporter or per producer, and whether the outbox
  invariant applies per channel.
* F26 — the two sessions of one credential may bind different `instanceId`s;
  no row.
* F27 — the DTO version in which the collector answers N−1 readers and
  control sessions.
* F28 — per-record `retryable` against "never retried" on the log channel,
  and an export whose `catalogHash` the collector does not hold.
* F29 — factual: today's proxy re-encodes only text blocks that carry
  `__orchestrator_signal`, not every text block (section 13).
* F30 — spelling: `not-adopted` in the `Sources` comment against
  `not_adopted` in A.4 and A.7.
* F31 — an empty `MCP_CSSA_LOG_LEVEL` and the warning it causes (the gateway
  now always passes a resolved level name; confirm against 0047).
* F32 — the behaviour change for a configured `text` log format, now that
  the collector writes JSON Lines.
* F33 — whether the 10 % error partition applies to log rings only.
* F34 — one `Upstream` state for two exporters when only one session is
  live.
* F35 — Go types A.7 names but does not define (`Sizes`, the body types,
  `Descriptor`, `QueueHealth`, `UpstreamState`, `Timer`, `ValueKind`).
* F36 — the skew paragraph's first sentence omits `cssa.logs.append`.
* F37 — `maxLength` units: bytes or characters.
* F38 — which engine emits `source.lifecycle`, `cssa.session.superseded` and
  `tool.completed`, and into which source's ring.
* F39 — a non-integer `ExpectedInterval`: rounding or refusal.
* Delta follow-up 2 — "the boundary reported" (R12) has no member in `RecordsReadResult` or `query.Page`.
* Delta follow-up 3 — S21: the producer's 1 s coalescing against the collector's 1 s revision-time refusal.
* Delta follow-up 4 — `ExporterOptionsFromEnv` with an endpoint and no credential, or the reverse.
* Delta follow-up 5 — `<name>.legacy.log`, and now `<name>.<id>.log`, for a log path not ending in `.log`.
* Delta follow-up 7 — the A.2 preamble's refusal on `cssa.logs.append` comes from `LogEntry`'s schema.
* Delta follow-up 9 — shutdown does not order the collector's stop against the host `cssa.Sink`.
* Confirmation follow-up 1 (2026-12-13) — a default-channel export with no records has no defined gap-range bound.
* Confirmation follow-up 2 — a gap reported "in the next batch after the loss" can meet the new bound and be refused with 3005 when that batch is cut by size.
* Confirmation follow-up 3 — the F23 disposition still cites only the same-batch 3005.

**Amendment 2026-12-13: the go-sdk premise, and the adopter list.**

* Section 14 said that S4, MagicTools' runtime migration, "removes go-sdk
  from the binary". That premise is false: go-mcp-lib requires go-sdk v1.8.0
  and composes it, so go-sdk stays in the binary, `// indirect`, once
  MagicTools runs on go-mcp-lib. The owner, 2026-12-13, quoted: "hell no, we
  will not be removing mcp go-sdk from go-mcp-lib, it will continue to exist
  to provide the sdk with enhanced and expanded functionality and
  optimizations. removing the go-sdk from go-mcp-lib should never, ever have
  been in scope. infact, mcp-server-magictools will migrate from mcplib to
  go-mcp-lib to support its mcp protocol functionality as part of its own
  refactoring, and mcp-server-magictools will not import the go-sdk
  directly, rather, leverage go-mcp-lib."
* The premise becomes: **no direct go-sdk imports in MagicTools; go-sdk
  arrives through go-mcp-lib, which keeps it permanently.** The order in
  section 14 is unchanged. The gate is
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
  row P12's, reworded there to `TestNoDirectGoSDKImports`, which checks
  direct imports with `go list -deps -test`.
* Annotated, not rewritten: section 14's second "Prerequisites" bullet.
* Row Q29 is added, **open**: Recall, Socratic Thinker and MagicDev are named
  as following adopters (Q4, step 5, `informed`), while the standing scope
  names only MagicTools and DuckDuckGo as go-mcp-lib's first adopters and
  makes any other adopter a question for the owner. The record stays
  `proposed` until Q29 is ruled.
* The fleet move this record depends on (0043-REPORT S1) now has its own
  record pair, `proposed`:
  [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
  and its PLAN.

**Amendment 2026-12-13 (record pass 2 of 0048): Q29 ruled.**

* The owner ruled the following adopters greenfield, verbatim in row Q29.
  Recall, Socratic Thinker and MagicDev leave this record's adopter list as
  adopters of this work. Each server adopts go-mcp-lib and fleet in its own
  record on its own timeline, DuckDuckGo first; no backward-compatibility work
  is planned for them.
* Annotated, not rewritten: row Q4 (its order orders nothing here), step 5 of
  section 14 (struck), the first "Prerequisites" bullet of section 14, the
  frontmatter `informed` line (the three names removed, the ruling cited), and
  the Confirmation's note on open rows. Step 4, the DuckDuckGo pilot, stays in
  this record's order.
* No row of this record is open. Its status stays `proposed` until the owner
  accepts it.

**PLAN.** A PLAN is not part of this record. It follows once this record is
accepted, starting with a P0 that re-grounds every cited line at HEAD and
confirms the go-mcp-lib `_meta` seams shared with 0044.
