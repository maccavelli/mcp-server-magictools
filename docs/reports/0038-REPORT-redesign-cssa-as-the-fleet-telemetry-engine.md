---
status: complete
date: 2026-12-10
---

# Redesign CSSA as the fleet telemetry and logging engine

## Purpose, scope, and authority

The owner requests a ground-up CSSA redesign: one schema and shared types for MCP
server telemetry, one small JSON-native JSON-RPC 2.0 communication layer, reusable
local dashboard storage, and a dedicated sub-server-to-MagicTools telemetry path.
The implementation surface is the proposed public MagicTools `/fleet` extension.
MagicTools adopts it first; DuckDuckGo is the first downstream adopter. Recall,
Socratic Thinker, and MagicDev supply requirements and follow as migrations.

The requested architectural separation is explicit:

- **CSSA:** logs, metrics, execution signals, spans, health, and bounded dashboard
  state, both inside a server and between that server and MagicTools.
- **HFSC:** a separate future large-data effort. Image bytes and other large
  artifacts remain outside session context and are represented by resource links.
  CSSA may report transfer statistics, never carry the artifact itself.

This report records facts, design alternatives, recommendations, and choices for
an owner-reviewed MADR and PLAN. Its proposed APIs, schemas, method names, bounds,
and migration stages are not implemented or approved execution instructions.
No dependency, source, runtime configuration, sibling repository, or service was
changed. The only intended edits are this report and its documentation index.

## Executive assessment

**The goal is feasible, but current CSSA is not a transport ready to generalize.**
It is a collection of host-local ring writes, a discard-only dispatcher, counters,
and unrelated dashboard protocols. Preserve useful instrumentation and the bounded
ring concept; replace the transport, event contract, storage publication protocol,
and dashboard interpretation boundary.

Recommended direction, subject to a subsequent decision:

1. Put an MCP-runtime-independent CSSA engine in a public, independently released
   nested `mcp-server-magictools/fleet` module. Keep typed MCP adapters separate.
2. Adopt a small **OpenTelemetry-aligned JSON profile**, not another untyped
   dashboard snapshot map and not a claim of OTLP wire compatibility.
3. Use dedicated local stream IPC carrying bounded compact JSON-RPC 2.0 frames:
   Unix sockets on Unix, named pipes on Windows, with authenticated loopback TCP
   only as an explicitly enabled fallback. Do not multiplex onto MCP tool stdio.
4. Give every server one engine, a local bounded ring, collectors, and optional
   upstream exporter. Give MagicTools an ingress collector using the same engine.
5. Separate append-only recent records, materialized latest state, and historical
   metric windows. A dashboard uses a common reader/query API, not the business DB.
6. Let servers declare validated metric descriptors and declarative dashboard
   manifests. MagicTools renders those with shared widgets, not custom server code.
7. Make loss, staleness, restart, replay, cardinality, redaction, and attribution
   explicit. An acknowledged volatile ring is not durable or exactly-once storage.
8. Cut over MagicTools, then DuckDuckGo. Do not restore core MCP logging APIs or
   maintain two canonical fleet helper implementations.

No throughput, latency, memory advantage, token saving, or delivery-time estimate
has been measured. Suggested budgets below are experiment inputs, not results.

## Evidence scope and provenance

### Source snapshots

The investigation used local source reads, scoped searches, and Git revision and
status queries on 2026-12-10 UTC. Revisions identify checkout evidence, not the
running service or every published release.

| Repository | Observed HEAD | Main evidence |
| :--- | :--- | :--- |
| `mcp-server-magictools` | `dc9e540055df2dcd04ccfc3aae7e3ed536488a32` | `internal/telemetry`, logging, IPC, client lifecycle, proxy, snapshot, dashboard, records |
| `mcp-server-recall` | `aeb12ae9fcb4a15d7a5ad862d22d15c063f2180d` | Hot UDP payload, cold file, store counters, server collectors, dashboard, logging setup |
| `mcp-server-socratic-thinker` | `b959d4f22e660cf61901cf73332118d45e087282` | UDP, runtime/session payload, history store, logging buffer, transcript store |
| `mcp-server-magicdev` | `23382436e61dea67441156a0c4284baeaa4c1414` | UDP, stage/LLM payload, collector, dashboard DB copy, logging |
| `mcp-server-duckduckgo` | `320409b4ca3bfc69105c369b6f935d79e1f25019` | Fleet consumers, log initialization, provider health, runner, image-delivery drafts |
| `go-mcp-lib` | `277321165932828170c87e7ffd57200efc0145d7` | Nested fleet module, diagnostics, orchestrator metadata, runtime exclusion tests |

MagicTools HEAD had advanced since the preceding conversational assessment at
`04a8f19`; the CSSA and lifecycle files were re-read for this report. MagicTools
already had a modified docs index, untracked HFSC decision drafts, the relocation
report, and a root working note. DuckDuckGo had a modified docs index and untracked
image decision drafts. The other listed sibling status queries were empty.
Those existing changes are not attributed to this investigation.

Sibling citations below name repository, relative path, and line range rather than
using links that assume a particular checkout layout. MagicTools citations use
repository-relative links. Line numbers are snapshot aids; revisions and symbols
are the durable identifiers.

### Limits

This is a static design assessment, not a complete audit of every business metric
or every log call in the fleet. No Go suite, race detector, benchmark, replay
fixture, compiled prototype, binary, or process-safety experiment ran. No live
telemetry was sampled. The running MagicTools service was used only through
`align_tools(full_schema=true)` and `call_proxy` to perform requested web research
with `ddg-search:search_web`; no lifecycle or configuration tools were called.

The cached `mcplib@v1.4.1/logging.go` was read directly. MagicDev declares
`mcplib v1.2.0`, so its explicit local logging code is evidence, but v1.4.1 helper
internals must not be asserted as identical to its pinned older helper.

## What exists today

### F1 — The named CSSA dispatcher consumes and discards

[internal/telemetry/telemetry.go](../../internal/telemetry/telemetry.go), lines
32-69, defines `CSSAPacket`, eight channels of capacity 2,048, lazy workers,
`ToolID % 8` routing, and a nonblocking send. `cssaWorker` only executes
`_ = packet`. Saturation also discards without a drop counter. There is no
sender/receiver protocol, validation, downstream hook, shutdown, or ingestion.

[internal/telemetry/ringbuffer_handler.go](../../internal/telemetry/ringbuffer_handler.go),
lines 97-105, writes the ring **before** dispatching. The dispatcher being dead
does not mean the separate mmap write is dead. `CSSASyncOperations` is declared
and read into `cssa_sync`, but the source search found no production increment.

This is already recognized in
[0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](../decisions/0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md),
row E3: delete the dead dispatcher and `cssa_sync`. Its proposed
[PLAN](../decisions/0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md),
Phase 6, has not made them disappear from source. Building a new CSSA engine is
not permission to quietly reverse that accepted deletion or call the old worker
functional. Retire it and introduce the new implementation under its own contract.

### F2 — The mmap ring is real, but not a complete record protocol

[internal/telemetry/ringbuffer.go](../../internal/telemetry/ringbuffer.go):

- Lines 17-30: 128 MiB total, 64 KiB header, a process-local mutex and atomic head.
- Lines 46-99: create/map a file, initialize `RING` and a version on resize, and
  load the head into instance-local state.
- Lines 101-120: encode one gauge document into `64 KiB - 20` bytes. An oversized
  document is refused; the caller logs the error at Debug.
- Lines 123-161: append arbitrary bytes plus newline, splitting across wrap. A
  single excessive record is replaced by a truncation message.
- Lines 168-223: independently map the file read-only, copy gauges, then allocate
  and copy the whole payload region in circular order.

Consequences established by the implementation:

1. The mutex coordinates writers sharing that Go object, **not writers in separate
   processes**. Independent instances cache independent heads. Sub-servers must
   not all open MagicTools' ring for writing.
2. Readers do not take the writer mutex, and there is no generation/commit check
   around a gauge or record copy. The code does not establish a coherent
   cross-process snapshot under concurrent updates.
3. There is no per-record length, checksum, sequence, cursor, committed boundary,
   or explicit overwrite gap. Wrapping can leave a partial oldest record.
4. `ReadState` does not verify magic/version before interpreting an existing
   correctly sized file. Its read-side head is used for slicing without the
   constructor's head-range check.
5. Reading a few recent lines still copies essentially 128 MiB before the
   dashboard trims to 500 lines. That is an algorithmic cost, not a measured
   latency claim.
6. A fixed single gauge slot is not a fleet-sized state store or time-series DB.
7. The Android stub sets a non-nil global buffer and accepts no-op writes;
   a future API must report unsupported persistence instead of apparent success.

The existing tests cover gauge encoding and legacy fallback, not all these
publication, corruption, and multi-reader cases. They were inspected, not run.

### F3 — Log records are not consistently structured or sanitized at the ring boundary

The ring slog handler adds a two-byte little-endian tool ID before JSON, then
uses the newline-delimited writer. The reader in
[cmd/mcp-server-magictools/dashboard_reader.go](../../cmd/mcp-server-magictools/dashboard_reader.go),
lines 63-75, splits on newline and removes NULs; it does not decode that header.
A tool ID byte can itself be a newline. This is not a consistent JSON record
format, and removing NULs is not a framing algorithm.

`RingBufferHandler.WithAttrs` and `WithGroup` attach state only to the delegated
handler, not to the ring serialization. The ring can therefore lose bound
`server`, component, or grouping attributes. `rec.Attrs` is flattened to a map;
attributes can overwrite `time`, `level`, or `msg`. The `tool_id` switch recognizes
`int` and `float64`, not the ordinary `int64` value behind a slog integer.

[internal/logging/logging.go](../../internal/logging/logging.go), lines 69-124,
wraps the sink chain with the ring handler. The ring's own serializer does not
invoke the sink-specific redactors. Its message-based, under-10-ms debounce can
suppress distinct attribute-bearing events sharing one message/tool ID.

**Security and correctness boundary:** a redacted downstream file or MCP rendering
is not proof that the outer ring copy is redacted. This assessment identifies a
missing common policy boundary, not an observed credential disclosure. Redaction
must precede every sink, and transport diagnostics must not re-log rejected raw
frames through the same failing pipeline.

### F4 — The LLM trace receiver is still HFSC-labelled MCP logging

[internal/client/lifecycle.go](../../internal/client/lifecycle.go), lines 292-307,
branches on `HFSC_LLM_TRACE|` in `LoggingMessageHandler`, before the artifact
`HFSC_STREAM|` and `HFSC_FINALIZE|` branches. `handleLLMTrace`, lines 813-852:

- Decodes `LLMTraceEntry`, backfills an empty server name, and stamps receive time.
- Writes a 50-entry in-memory ring, separate from the mmap ring.
- Logs a summary and launches an asynchronous Badger/Bleve persistence operation.
- Does not bind a nonempty claimed server name to the authenticated subprocess.

The trace is **not chunk-reassembled by HFSC**. It shares the notification carrier
and namespace with HFSC artifact delivery. A source search across visible sibling
Go files found the literal only in MagicTools receiver/types/comments, not a
producer in the requested sibling servers. An implemented receiver is not proof
of current end-to-end delivery.

Ordinary logging is not universally transported over HFSC today. Recall and
Socratic initialize `mcplib.SetupStandardLogging`; its pinned v1.4.1 implementation
writes local and optional `MCP_LOG_FILE` files plus a supplied buffer. MagicDev has
its own standalone logging chain. DuckDuckGo uses stderr and its fleet diagnostic
buffer. CSSA migration must unify these paths too, not merely rename one prefix.

### F5 — Signals and accounting are attached to business results

[internal/handler/proxy_postprocess_helpers.go](../../internal/handler/proxy_postprocess_helpers.go),
lines 17-64, parses text JSON for `token_spend` and `__orchestrator_signal`; it
increments token totals and asynchronously updates tool metrics from `success`.
It does not consume the newer `io.github.maccavelli/orchestratorSignal` metadata
key emitted by `go-mcp-lib/fleet/orchestrator/orchestrator.go:27-28,75-123`.

There are additional independent host ledgers: the LLM pool's request/audit/token
accounting, proxy latency/bytes, and per-tool counters. There is no universal rule
identifying a physical LLM call, cached result, transport attempt, and proxy
observation as distinct measurements. A common wire schema alone will not prevent
double-counting them.

CSSA should carry observability out of business content. It must not become the
authoritative asynchronous control path for approvals, quotas, or successful tool
completion: dropped telemetry must not change application correctness. Existing
synchronous accounting needs an explicit authoritative owner before replacing it.

### F6 — Dashboard delivery is separate UDP, not CSSA JSON-RPC

MagicTools' UDP server binds loopback ports 49166-49170, emits every 500 ms,
registers dashboard addresses on incoming datagrams, and ACKs with
`{"pipeline_stage":"ACK"}`. It supports multiple clients and reaps them after
30 seconds. These are not JSON-RPC frames.

`BudgetBytes` is 8,192, but `trimPayload` removes only four named fields and can
still return a larger document. Gauges contain per-tool/per-server/configuration
maps, so unbounded growth is not solved by this trim. See
[internal/telemetry/udp_server.go](../../internal/telemetry/udp_server.go), lines
16-49,126-152, and
[udp_server_helpers.go](../../internal/telemetry/udp_server_helpers.go).

MagicTools also directly calls Recall `get_metrics` in
[internal/client/snapshot_helpers.go](../../internal/client/snapshot_helpers.go),
lines 48-63. That is another product-specific collection coupling, not a general
sub-server telemetry subscription.

## Cross-repository telemetry inventory

### Common shape comparison

| Concern | MagicTools | Recall | Socratic Thinker | MagicDev | DuckDuckGo |
| :--- | :--- | :--- | :--- | :--- | :--- |
| Hot dashboard path | UDP snapshot maps | UDP `MetricPayload` | UDP `MetricPayload` | UDP `MetricPayload` | No dedicated dashboard telemetry transport found in scoped source |
| Local recent storage | mmap ring; several separate in-memory rings | Rewritten `telemetry.ring` JSON + logs | `mcplib.LogBuffer`; separate transcript map | Log buffer/file; session/LLM state in DB | Fleet bounded diagnostics buffer |
| History | Badger buckets, trace indexing, other host ledgers | Business store + cold snapshot collectors | BuntDB samples with 30-day TTL | Session/job database used by dashboard | BuntDB provider health with one-hour TTL |
| Runtime memory | Several host metrics | `runtime.MemStats.Alloc` converted to MiB, named MB | `memory_alloc_bytes` | `mem_alloc` | No shared runtime collector installed |
| Uptime | Host snapshot fields | `uptime_sec` | `uptime_seconds` | Human-formatted `uptime` string | Not a common dashboard field |
| CPU semantics | Host-specific samplers | Host-wide `cpu.Percent`, not process CPU | Not in this UDP payload | `process_cpu_pct`, -1 when unavailable | Not in this telemetry surface |
| Logs | Host slog fan-out; ring; MCP bridge | mcplib setup + diagnostic buffer | mcplib setup + diagnostic buffer | Distinct owned/standalone initialization | JSON slog → stderr + fleet diagnostics |
| Runtime | Official SDK + mcplib | Official SDK + mcplib | Official SDK + mcplib | Official SDK + older mcplib | Owned go-mcp-lib + fleet |

Module pins are also divergent. MagicTools/Recall/Socratic declare `mcplib
v1.4.1` and SDK `v1.6.1`; MagicDev declares `mcplib v1.2.0` and SDK `v1.6.1`;
DuckDuckGo declares owned core/fleet `v0.1.0` with SDK `v1.8.0` indirect.
Consequently, CSSA core cannot accept one runtime's concrete server/session type.

### Recall: two collection schedules and two incompatible representations

Source: `mcp-server-recall/internal/telemetry/udp.go:15-55,65-187`,
`internal/telemetry/snapshot.go:22-120,133-307`, and
`internal/server/server.go:76-162`.

- UDP publishes a flat hot payload every 500 ms: runtime, cache/DB hits, search
  counters, latency, network topology, namespaces, writes, sweeps, boundaries.
- A ten-second collector emits a richer typed nested snapshot, including storage,
  Bleve, primitive operations, TTL horizons, categories, configuration, and queries.
- `telemetry.ring` is an atomic file replacement containing one JSON line followed
  by log lines. It is **not** MagicTools' binary-header mmap layout.
- Category collection is cadence-gated to every third cold cycle. Directory-size,
  document-count, TTL-horizon, and category work occurs in collection, so fast
  readers must not cause it to repeat.
- The UDP server remembers one dashboard address, queues 100 payload pointers,
  and silently sheds on overflow. The client reads into 4,096 bytes. There is no
  shared schema negotiation, sequence, completeness, or instance identity.
- Both cold and hot `avg_rpc_latency_ms` derive from search latency/search count,
  not all RPCs (`internal/memory/badger.go:123-143`). Cold uses integer division;
  hot uses floating-point division. The name overstates the population.

**Needed profile:** storage size in bytes, document/index counts, cache outcomes,
search duration histogram, write outcomes, primitive operation metrics, GC/TTL
work, and connection health. Keep top queries as redacted bounded records or
restricted tables, never metric label values. Distinguish heap allocation, RSS,
host CPU, and process CPU instead of normalizing unlike measurements by name.

### Socratic Thinker: lifetime samples are summed into history

Source: `mcp-server-socratic-thinker/internal/telemetry/payload.go:10-49`,
`internal/telemetry/server.go:41-142`,
`cmd/mcp-server-socratic-thinker/serve.go:52-195`, and
`internal/metrics/store.go:21-40,89-149`.

The 500-ms payload mixes runtime gauges, cumulative network counters, session
stage/context estimates, LLM gate values, connection flags, and 30-day totals.
Memory statistics refresh every fourth tick. In orchestrator-owned mode emission
is suppressed for up to five seconds unless selected state fields change.

The UDP server queues 100 values with drop-oldest behavior and ACKs using the
same domain-shaped `pipeline_stage` field. Its single dashboard address is not a
subscriber registry. Queue loss is not quantified by the payload.

A 60-second history callback records current `bytesRead`/`bytesWritten` totals;
`Query30DayAggregates` sums every stored sample. For a cumulative count that stays
100 across three samples, that calculation yields 300 despite no new activity.
The source establishes this mismatch; no runtime experiment was performed.
Session gauges such as context size also need explicit historical semantics,
not automatic summation.

There is an additional **different meaning of HFSC** here:
`internal/socratic/machine.go:907-967` stores full dialectic transcripts in a
process-local expiring map and returns a `diagnostic_log_hfsc_key` for a retrieval
tool. This is neither the MagicTools mmap ring nor its chunk stream. Large
transcript retrieval belongs on the future artifact/resource boundary; small
structured progress and decision events belong on CSSA. Do not broadcast full
reasoning transcripts as ordinary telemetry.

**Needed profile:** completed stage counts and durations, bounded workflow state,
LLM request outcomes/usage with estimated-versus-reported provenance, peer health,
context-size gauges, and correctly windowed cumulative-counter differences.

### MagicDev: presentation formatting is embedded in transport data

Source: `mcp-server-magicdev/internal/telemetry/udp_server.go:22-90,99-180`,
`cmd/mcp-server-magicdev/serve.go:118-130,211-328`, and
`cmd/mcp-server-magicdev/serve_telemetry_helpers.go:53-195`.

The hot payload contains runtime, pipeline stages, LLM health/recent operations,
dependency resolution outcomes, and a telemetry-drop counter. Stage latency,
token delta, data bytes, and hydration are exported as strings such as `"12s"`,
`"+42"`, and `"80%"`. Missing values use `"-"`. CSSA must carry typed values and
presence/status instead; formatting belongs in the renderer.

The broadcaster serializes and writes UDP in the caller, despite its nonblocking
comment; that path sets no write deadline. This is a static implementation fact,
not evidence of an observed stall. Change detection compares selected fields,
not the complete document, and forces an emission after five seconds.

The cold dashboard copies the live business DB into a temporary file and opens
that copy (`cmd/mcp-server-magicdev/dashboard.go:137-188`). It then reads sessions,
baselines, jobs, and other business objects. An observability view should instead
consume a bounded engine projection. A DB copy bypasses process locking but does
not itself define a coherent application snapshot under live writes.

Standalone logging deliberately sanitizes before its stderr/buffer/file fan-out
(`internal/logging/init.go:35-53,119-127`). Preserve that ordering principle, not
the repository-specific setup code.

**Needed profile:** workflow stages and terminal outcomes; numeric stage duration,
usage, hydration ratio, dependency resolution outcomes; bounded recent LLM
operations; and telemetry self-health. Session/job detail is state or an
explicitly authorized query, not a metric dimension or complete DB mirror.

### DuckDuckGo: a useful pilot without another dashboard protocol to preserve

Source: `mcp-server-duckduckgo/cmd/mcp-server-duckduckgo/serve.go:13-16,66-78`,
`internal/mcpserver/server.go:14-29`, `internal/store/health.go:11-108`, and
`internal/engine/runner.go:32-55,97-105`.

DuckDuckGo already imports the extracted fleet diagnostics/orchestrator/stdio
packages. Its JSON logger writes independently to stderr and the diagnostic
buffer; buffer redaction does not prove stderr redaction. Owned middleware emits
metadata-only execution signals, which the old MagicTools reader does not consume.

Its useful instrumentation seeds are provider outcome hooks, consecutive failure
state, last success/failure times, and CAPTCHA counts. The health record expires
after one hour; `ConsecFails` resets on success. Neither is an all-time monotonic
request counter. Empty search results currently count as provider failure for
health selection. That policy is not automatically the correct telemetry meaning
of an application error.

The untracked DuckDuckGo draft
`docs/decisions/0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md`
is proposed, not implemented. It states that the owned runtime must not gain a
logging sender and directs orchestrator delivery toward a resource link.
There is no CSSA reason to reopen that runtime boundary.

**Pilot profile:** search/tool counts and duration, provider attempts with bounded
outcomes, results count, CAPTCHA/fallback events, fetch bytes/duration/errors,
CSSA queue/transport health, and provider availability state. Do not export raw
queries, full URLs, user agents, page bodies, or image data as labels or log bodies.
Image/artifact metrics can be added when those operations actually exist.

## Requirements derived from the audit

| ID | Requirement | Why it matters |
| :--- | :--- | :--- |
| R1 | Same schema and engine for local and upstream observability | Prevent another per-dashboard protocol |
| R2 | JSON-native, JSON-RPC 2.0, bounded frames, independent business transport | No prefix parsing, Base64 wrappers, or tool-output pollution |
| R3 | Metrics, logs/events, complete spans, and bounded state are distinct signal types | They aggregate and expire differently |
| R4 | Stable descriptors: type, unit, temporality, attributes, owner, scope | Renaming fields cannot repair semantic disagreement |
| R5 | Authenticated source and boot identity, event identity, correlation | Prevent spoofing, replay duplication, and restart ambiguity |
| R6 | One local writer per ring, many readers through a stable API | Process-local mutexes do not coordinate a fleet |
| R7 | Observable bounded pressure, fair scheduling, flush/cancel/close | Telemetry must not stall MCP work or allocate without bound |
| R8 | Cached collection, side-effect-free reads, explicit freshness | Opening more dashboards must not change measurements |
| R9 | Declarative server-driven dashboards with constrained queries | Remove server-specific field parsing from MagicTools |
| R10 | Redaction before fan-out; limits before allocation; isolated readers | Logs and telemetry contain sensitive, untrusted data |
| R11 | Independent core package and small dependency closure | Work across SDK versions and avoid host/database dependencies |
| R12 | Explicit loss/durability contract and gap reporting | Missing data must not be shown as zero or success |
| R13 | No artifact bytes in telemetry or automatic model-session forwarding | Preserve context/token separation from HFSC |

## Web research and applicable prior art

### Primary sources consulted

Sources were accessed through web search during this investigation. Some fetched
pages were truncated; only the portions returned support the observations below.
Loki pages returned a shell rather than their body: its recommendation here is
supported by the indexed official-documentation snippet, not a full-page review.

| ID | Source | Relevant lesson |
| :--- | :--- | :--- |
| W1 | [JSON-RPC 2.0 specification](https://www.jsonrpc.org/specification) | Transport-agnostic framing objects; notifications have no response; IDs correlate responses; `rpc.` is reserved; batches need explicit handling |
| W2 | [OpenTelemetry logs data model](https://opentelemetry.io/docs/specs/otel/logs/data-model/) | Event time versus observation time, severity, body, resource, scope, attributes, trace/span correlation |
| W3 | [OpenTelemetry metrics data model](https://opentelemetry.io/docs/specs/otel/metrics/data-model/) | Gauge/sum/histogram identity, temporality, start/end times, reaggregation, and matching populations |
| W4 | [OTLP specification](https://opentelemetry.io/docs/specs/otlp/) | Bounded export requests, acknowledgements, retryability, partial rejection, throttling; a hop acknowledgement is not an end-to-end guarantee |
| W5 | [Collector resiliency](https://opentelemetry.io/docs/collector/resiliency/) | Agent/gateway pattern, bounded queues, backoff, explicit WAL trade-off, telemetry about telemetry loss |
| W6 | [Prometheus instrumentation](https://prometheus.io/docs/practices/instrumentation/) and [naming](https://prometheus.io/docs/practices/naming/) | Counts/errors/latency; base units; bounded labels; counter/gauge distinction; do not confuse zero and absent |
| W7 | [Vector buffering model](https://vector.dev/docs/architecture/buffering-model/) | Backpressure, per-sink isolation, event-count versus byte bounds, explicit memory/disk and overflow policies |
| W8 | [Loki cardinality](https://grafana.com/docs/loki/latest/get-started/labels/cardinality/) | High-cardinality context belongs in structured metadata, not indexed stream/metric labels; snippet evidence only |
| W9 | [W3C Trace Context](https://www.w3.org/TR/trace-context/) | Trace identity and parent identity differ from sessions or request IDs; validate propagated values |
| W10 | [MCP tools and resource links, 2025-06-18](https://modelcontextprotocol.io/specification/2025-06-18/server/tools) | A resource link can refer to content without embedding bytes; referenced content is fetched separately |
| W11 | [Linux BPF ring-buffer design](https://www.kernel.org/doc/html/v6.6/bpf/ringbuf.html) | Record reservation/commit, logical positions, explicit record metadata, and publication ordering are necessary design work |

W10 is an identified published revision, not an assertion that every installed
runtime implements the same MCP revision or that it is the latest specification.
W11 informs storage concepts; CSSA should not depend on BPF or copy its
kernel-specific memory-ordering implementation into portable Go.

### What to adopt, and what not to adopt

- **OpenTelemetry:** borrow resource/scope identity and signal semantics. Its
  Collector's agent/gateway shape directly fits local engines forwarding to
  MagicTools. Do not require the full Collector process, protobuf stack, or OTel
  SDK in every server merely to standardize JSON.
- **Prometheus:** borrow measurement discipline and exportable time series. A
  scraper alone does not transport logs, workflow state, or dashboard manifests.
  Do not make raw trace/session/query values metric labels.
- **Vector:** borrow bounded sink queues and explicit loss/backpressure contracts.
  Do not propagate unlimited downstream blockage into application `slog.Handle`.
- **Loki:** separate low-cardinality identity from searchable record context.
  Do not adopt a log backend as the mandatory engine or derive all metrics by
  reparsing message text.
- **Kernel rings:** borrow committed records and logical cursors. Do not claim
  portable cross-process lock-free mmap safety without platform proof.
- **MCP:** keep artifact references and tool semantics on their own protocol.
  JSON-RPC does not make CSSA a standard MCP extension or imply that arbitrary
  MCP clients understand CSSA methods.

## Architecture alternatives

### Schema and ecosystem choices

| Alternative | Strength | Cost / mismatch | Assessment |
| :--- | :--- | :--- | :--- |
| A: Full OTel SDK + OTLP + Collector everywhere | Mature ecosystem, exporters, broad interoperability | Larger dependency/operational footprint; OTLP is not the requested CSSA JSON-RPC protocol; dashboard state still needs a contract | Viable if ecosystem integration outweighs a small native channel |
| B: Small OTel-aligned CSSA JSON profile with optional exporters | Meets native JSON-RPC, typed local API, standalone and gateway symmetry | Fleet owns validation, semantic conformance, pressure/replay, and adapters | Recommended for the stated requirements |
| C: Standardize the existing per-server snapshot maps | Small first diff | Preserves unit/type/temporality ambiguity, UI coupling, and duplicated collectors | Reject as the long-term contract |
| D: Prometheus scrape plus independent log transport | Mature metrics querying | Two primary planes and no common local state/dashboard transport | Optional external integration, not the shared engine |

Option B is **not OTLP**. OTel-aligned names/types and future adapters do not grant
OTLP wire compatibility. Prefer explicit mappings and documented unsupported
features to claiming universal lossless translation. A future exporter can target
OTLP/HTTP JSON or Prometheus without changing the local CSSA model.

### Transport choices

| Transport | Strength | Limitation | Proposed role |
| :--- | :--- | :--- | :--- |
| Dedicated Unix stream / Windows byte-mode pipe | Native local stream; no tool-stdio interference; OS access controls; persistent session | Platform adapters, endpoint ownership and cleanup required | Primary same-machine backplane channel |
| JSON-RPC HTTP POST over local socket or loopback | Standard library HTTP; familiar limits/auth; easy inspection | Extra request headers and subscription design; not a raw persistent frame stream | Credible alternative, benchmark before choosing |
| Authenticated loopback TCP stream | Portable fallback, same framing | Loopback is not authentication; extra endpoint discovery and token protection | Explicit fallback, not public binding |
| UDP | Existing code is small | Loss/reorder/truncation, weak identity, fragmentation, no reliable descriptors/log delivery | Retire as the primary channel after cutover |
| Direct shared writable mmap | Avoids a network hop | Multi-process writers, corruption and ACL/lifecycle complexity; no framing/auth contract | Reject for sub-server ingestion |
| Custom notifications on MCP stdio | Reuses an existing pipe | Head-of-line interference, runtime API exclusions, notification confusion | Reject for the dedicated CSSA data channel |
| WebSocket / external broker | Remote/browser reach or durable distribution | Dependency/operational complexity not justified by local requirements | Defer unless a measured need appears |

MagicTools already has Unix/pipe/TCP helpers in
[internal/ipc](../../internal/ipc). Reuse **reviewed patterns**, not its hard-coded
endpoint names or shared credentials. Its current endpoints serve MCP/HTTP, not
CSSA. A dedicated CSSA endpoint and role-scoped credentials remain necessary.
Extracting helpers into a public module requires dependency and platform review;
the root module already requiring `go-winio` does not automatically approve it
as a new nested module dependency.

## Recommended engine and package boundary

### One engine, two deployment roles

```text
Server instrumentation / slog / runtime sampler / domain state
                         |
                 typed normalization
                 validation + redaction
                         |
                 local CSSA engine
                  /             \
       recent ring + views    bounded upstream exporter
              |                        |
     local dashboard reader     dedicated JSON-RPC IPC
                                       |
                         MagicTools CSSA ingress
                         authenticate + bind source
                         validate + deduplicate
                                       |
                         host CSSA engine (same core)
                         /          |             \
                  recent ring   metric windows   latest state/catalog
                         \          |             /
                           shared dashboard/query API
```

MagicTools' own instrumentation enters its local engine directly through the same
validation pipeline. It need not serialize to a socket and send to itself.
Each sub-server owns its local ring; only MagicTools writes the aggregate ring.
Local persistence and upstream forwarding have independent bounded queues so a
disconnected gateway does not disable local dashboards.

Store original producer identity on both paths. Receiver timestamps, accepted
sequence, and trusted server assignment are collector metadata, not producer
fields that can overwrite identity. Imported records are not emitted as new local
records and must not be re-exported to their origin. A first release can support
only a one-way leaf-to-gateway topology, rather than implement arbitrary relays.

### Proposed public layout

```text
fleet/                         independently versioned nested module
  cssa/                        engine, lifecycle, source and sink interfaces
    schema/                    DTOs, enums, validation, generated JSON Schemas
    protocol/                  JSON-RPC methods, framing, negotiation
    ipc/                       Unix, Windows, explicit loopback adapters
    ring/                      bounded storage, cursor and snapshot APIs
    metric/                    descriptors, instruments, aggregation/windows
    slog/                      complete structured slog.Handler
    dashboard/                 manifest DTOs, validated queries, reader model
    testkit/                   conformance fixtures and fault peers
  diagnostics/                 typed/query adapter over CSSA records
  orchestrator/                ownership/activation + runtime-specific adapters
  recall/                      peer client, separate from CSSA persistence
  stdio/                       expected shutdown helpers, not CSSA framing
```

This is a proposed organizational sketch, not a requirement to create every
subpackage. Start with the fewest packages that preserve dependency direction.
Schema, framing, ring, and instruments should not import Badger, Bleve, Cobra,
Bubble Tea, a provider SDK, mcplib, or an MCP runtime. Optional UI rendering lives
outside the core. MCP adapters may depend on owned `go-mcp-lib`; core must not.

The module remains a child of the MagicTools repository, not a child dependency
on the MagicTools executable module. Host → fleet → optional core runtime is
one-way. Do not add a fleet → host import, root-module requirement, or local
`replace` that hides a published dependency cycle. The Go floor and use of
`encoding/json/v2` versus the fleet consumers' current floors require an explicit
choice; do not make a JSON encoder upgrade a hidden migration prerequisite.

The relocation findings in
[0036-REPORT-move-fleet-integration-into-magictools.md](0036-REPORT-move-fleet-integration-into-magictools.md)
still apply to existing helper APIs. CSSA extends that assessment; it does not
move the directory, accept its packaging recommendation, or migrate callers.

## Proposed telemetry schema standard

### Contract layers and one source of truth

Separate four contracts:

1. **Wire protocol:** JSON-RPC messages and bounded stream framing.
2. **Signal schema:** logs, metrics, spans, events, and state.
3. **Descriptor/catalog schema:** metric meanings, allowed dimensions, domain
   payloads, and dashboard definitions.
4. **Storage/read schema:** received records, cursor metadata, windows, freshness,
   and loss. Storage offsets never become public metric identities.

Use Go DTOs and explicit enum/union mappings as the authoring source, generate
JSON Schema 2020-12 artifacts, and pin representative positive/negative fixtures.
Generation must include constraints that inference alone cannot express: exact
integer strings, mutually exclusive variants, histogram invariants, bounds,
required fields, and closed objects. No independent handwritten schema should
silently diverge from Go types. A canonical schema-artifact hash identifies the
contract during session negotiation; business tool results gain no CSSA version
field. Publish the hash procedure rather than hashing arbitrary map encodings.

[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](../decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
uses declared tool schemas, rejects payload version aliases, and limits shared
business vocabulary. CSSA is a separate observability contract. Its schema
negotiation and shared DTO scope must be explicitly distinguished in the new
record, not silently treated as an amendment to every tool output contract.

### Common producer record

| Field | Proposed type / semantics |
| :--- | :--- |
| `source.instance_id` | Random boot identity generated once per producer process; not just PID or server version |
| `source.service_name` | Stable logical service name; gateway binds trusted managed-server identity separately |
| `source.service_version` | Build/release version for interpretation, not a schema switch |
| `scope.name`, `scope.version` | Instrumentation component/library identity |
| `seq` | Unsigned 64-bit decimal string, increasing per instance, assigned before local fan-out |
| `time` | UTC RFC3339Nano event/sample end time; never used as the only identity |
| `kind` | Closed enum: `log`, `event`, `metric`, `span`, `state` |
| `trace_id`, `span_id`, `parent_span_id` | Optional validated trace identities; span ID requires trace ID |
| `session_id`, `operation_id` | Optional bounded opaque correlation fields; not authentication or metric labels |
| `attributes` | Bounded typed scalar attributes; descriptor allowlists govern metric dimensions |
| Exactly one signal body | Tagged union matching `kind`; unrelated variants rejected |

Receiver storage adds `observed_at`, trusted `managed_server`, receiver generation,
and receiver cursor without mutating the original producer identity. A sender may
assert its service name, but cannot choose a different authenticated managed
server, overwrite receive time, or inject someone else's catalog.

Sequence gaps are possible after local rejection or shedding and are reported,
not interpreted as successful delivery. Concurrent emitter calls must assign and
publish sequence consistently. Application operation IDs, trace IDs, and
JSON-RPC request IDs are different namespaces.

### Numeric and presence policy

- Wire `seq`, integer metric values, histogram counts, and other 64-bit quantities
  use canonical decimal strings with signedness/range validation. JSON numbers
  are used for finite floating-point samples, ratios, and bounds. This avoids
  accidental `float64` rounding above 2^53 in JS or Go map consumers.
- Use an explicit numeric union such as `{"int":"42"}` or
  `{"double":0.125}`; exactly one member is allowed. Do not guess from a string.
- Zero and false are real values. Absence is distinct from zero; unavailable
  samples have a status/reason and no fabricated number. Do not encode missing
  CPU as -1, nil as a zero struct, or missing stage latency as `"-"`.
- Time durations use seconds for metric units; monotonic elapsed measurement is
  computed by the producer. Wall-clock event/receive timestamps are retained
  separately for correlation and clock-skew detection.
- Attributes allow bounded string/bool/integer/double values, with exact integer
  wrappers where needed. Arbitrary nested JSON belongs only in bounded log/event
  bodies or declared state payloads. No Go `any` escape hatch on metric points.

### Metrics and descriptors

A metric descriptor has a stable name, description, kind, unit, value type,
monotonic flag where applicable, temporality, dimension allowlist, resource/scope
ownership, and aggregation policy. A local catalog ID maps to that descriptor;
IDs are opaque strings, not two-byte tool ordinals assumed stable across restarts.
Type/unit/temporality conflicts are rejected, not overwritten by the latest peer.

| Kind | Required semantics | Default aggregation |
| :--- | :--- | :--- |
| Gauge | Sample time, exact value and unit, availability; optional declared additivity | Latest per series; never sum unless descriptor declares it meaningful |
| Sum | `start_time`, sample end, monotonic flag and temporality | Cumulative first-release profile; derive reset-aware window differences |
| Histogram | Count, sum where meaningful, sorted finite explicit bounds, `len(bounds)+1` bucket counts, start/end, temporality | Merge compatible bucket populations, then derive quantiles; never average p95s |
| State | Entity key, typed payload, revision, observed time/expiry | Latest revision per entity; never arithmetic aggregation |

Prefer cumulative sums and cumulative histograms in the initial required profile:
a missed export does not destroy the total, and duplicate samples are not added.
Delta temporality is a later negotiated capability unless its replay/order/reset
rules are fully designed and tested. Exponential histograms and summaries can be
explicitly unsupported initially; claiming to support all signals does not require
supporting every possible encoding of every metric.

Explicit histogram bucket counts here represent counts **within each interval**,
not Prometheus-style cumulative `le` buckets. Counts sum to `count`; conversion
for a Prometheus exporter accumulates buckets. Bounds and descriptor identity
must agree before two histograms are merged.

A series key includes authenticated source/instance, scope, descriptor identity,
and canonical dimension set. Reset detection uses boot identity and `start_time`,
not a negative-delta guess alone. A counter decrease without a declared reset is
invalid. Rate calculations require two compatible samples and a positive elapsed
interval; otherwise display insufficient data, not zero. Start a new baseline
when a collector loses its previous state. A 30-day total cannot be reconstructed
from a short ring after history has expired.

### Logs, events, and spans

- Logs have normalized severity number/text, message/body, structured attributes,
  event time, trace context, and bounded error details. Map slog TRACE/DEBUG/INFO/
  WARN/ERROR to an explicit severity policy; retain the original text if useful.
- Events have stable names and typed or schema-declared payloads: server start,
  tool completion, provider fallback, pipeline transition, or transfer outcome.
  Do not classify success by searching human log messages.
- Complete spans carry name, start/end, monotonic duration, status, trace/span/
  parent identity and attributes. Export a completed span atomically; current
  in-progress status is a gauge/state record. Avoid relying on a separately
  delivered `SPAN_END` to make a dropped `SPAN_START` meaningful.
- Error details are bounded and redacted; raw arguments, prompts, responses,
  transcripts, paths and secret-bearing URLs are not captured by default.
- Large diagnostics become artifact references through the future HFSC/resource
  system, not an exception to CSSA frame limits.

### State and domain extensions

A standardized metric vocabulary is not enough for a pipeline or provider table.
Allow catalog-declared typed state payloads, addressed by a namespaced schema ID
and content hash. Examples are `workflow.stage`, `provider.availability`, and
`storage.index_status`. Domain enums and numeric fields are validated before
storage. A missing optional extension renders as unsupported, not as zero.

Catalog registration accepts bounded embedded schemas or preapproved hashes; it
never fetches arbitrary remote `$ref` URLs supplied by a peer. Limit recursion,
regex complexity, payload depth, entity cardinality, update frequency, and state
lifetime. Stale entities expire or receive tombstones. A stream of new entity
keys cannot allocate indefinitely.

### Initial shared vocabulary and measurement ownership

These names are proposed CSSA names with units in descriptors; any OTel or
Prometheus exporter must explicitly map to that system's naming convention.
They are not assertions that each name is an existing OTel semantic convention.

| Proposed metric / state family | Type / unit | Owner / bounded dimensions |
| :--- | :--- | :--- |
| `process.memory.heap_alloc` / `process.memory.resident` | Gauge / `By`, separate descriptors | Local runtime/process sampler; unsupported RSS stays unavailable |
| `runtime.go.goroutines`, `runtime.go.gc.collections` | Gauge / `1`; cumulative sum / `1` | Shared Go runtime sampler |
| `process.cpu.time`, `host.cpu.utilization` | Cumulative sum / `s`; gauge / `1` | Distinct process/host samplers; utilization defines denominator and scope |
| `rpc.server.requests`, `rpc.server.duration` | Cumulative sum / `1`; histogram / `s` | Actual server invocation; method/tool and bounded outcome |
| `rpc.client.requests`, `rpc.client.duration` | Separate sum/histogram | Caller observation; never add client and server counts as business completions |
| `cache.requests` | Cumulative sum / `1` | Cache owner; cache name and hit/miss outcome |
| `storage.operations`, `storage.operation.duration`, `storage.size` | Sum / `1`; histogram / `s`; gauge / `By` | Store owner; bounded operation/backend/area |
| `llm.requests`, `llm.request.duration`, `llm.tokens` | Sum / `1`; histogram / `s`; sum / token annotation | Physical caller; provider/model/tier/outcome and token direction/provenance |
| `workflow.stage.duration`, `workflow.stage.completions` | Histogram / `s`; sum / `1` | State-machine owner; stage and terminal outcome |
| `workflow.stage`, `peer.connection`, `provider.availability` | Declared state | Bounded entities and enum status, not formatted strings |
| `search.provider.attempts`, `search.results` | Sum / `1`; histogram / `1` | Search engine; provider/search type/outcome, never query text |
| `artifact.transfer.bytes`, `artifact.transfer.duration` | Sum / `By`; histogram / `s` | Future HFSC component; operation/outcome, no artifact bytes |
| `cssa.records`, `cssa.bytes`, `cssa.queue.depth`, `cssa.reader.gaps` | Sums / `1` or `By`; gauge / `1` | CSSA internals; bounded stage/signal/reason labels |

A vocabulary entry must include its exact counting moment, reset boundary,
allowed attributes, freshness interval, and aggregation rule. A name without
those rules is another hand-written convention.

The physical LLM caller owns provider usage. A sub-server calling the shared pool
records a dependency/client span, not an additional provider token charge. Local
fallback calls are separate physical calls. Reported versus estimated usage is a
declared provenance dimension or field; do not silently add both for one call.
Cached tool responses do not represent new server execution. Gateway retries
count attempts separately from one logical operation. Existing quota enforcement
keeps a synchronous authoritative ledger; CSSA exports its measurements.

## Proposed JSON-RPC transport contract

### Session and methods

Method names below are illustrative and avoid reserved `rpc.` names.

| Method | Form | Proposed role |
| :--- | :--- | :--- |
| `cssa.hello` | Request/response | Authenticate role, bind source, negotiate protocol/schema hash, limits and receiver generation |
| `cssa.catalog.put` | Request/response | Register validated descriptors, state schemas, and dashboard manifests; return catalog identity |
| `cssa.export` | Request/response | Export one bounded homogeneous-source record batch; receive per-record disposition/commit cursor |
| `cssa.heartbeat` | Notification | Optional cheap liveness; never used as an acknowledgement |
| `cssa.snapshot.get` | Request/response | Read an immutable view and its watermark/as-of/freshness metadata |
| `cssa.records.read` | Request/response | Read a bounded cursor page with explicit gap/reset metadata |
| `cssa.subscribe` / `cssa.unsubscribe` | Request/response | Optional bounded subscription over the same read contract |
| `cssa.changed` | Notification | Optional wakeup hint containing a watermark, not an unbounded replay stream |

Producer credentials can export only their own records/catalog. Dashboard
credentials can read only their assigned scope. Data ingestion is not exposed as
an MCP tool or exported to model sessions. Remote network access, browser CORS,
and multi-user tenancy need additional decisions; local does not mean trusted.

Negotiate a single supported protocol/schema initially. Fail clearly on mismatch;
do not invent legacy aliases or coerce unknown units. Minor/additive evolution
still needs a stated rule because closed-object validators reject unknown fields.
Prefer exact accepted schema identities and explicit namespaced extension points
over an informal promise that every future payload is backward compatible.

### Frame encoding and validation

Recommended stream profile:

- One complete compact UTF-8 JSON-RPC object per line; LF is the frame delimiter.
  JSON string newlines are escaped. No binary tool-ID prefix, prefix-tagged
  string, double-encoded JSON body, compression, or Base64 wrapper.
- Incremental bounded read until LF, without allocating an unbounded line or
  relying on a scanner's incidental default maximum. Validate depth, UTF-8,
  duplicate keys, numeric range, method, ID and params before dispatch.
- Serialize all writes for one connection so goroutines cannot interleave frames.
  Handle partial writes, EOF mid-frame, cancellation and stalled peers explicitly.
- Use string request IDs generated by the sender. Responses match IDs and contain
  exactly one of `result` or `error`. Notifications omit `id`; no response is
  sent for a recognized notification, including invalid notification params.
- Follow JSON-RPC parse/invalid-request/method/params errors, distinguishing an
  invalid request from a valid notification. Close oversized/abusive sessions
  without reflecting unbounded data.
- Emit batching as one `cssa.export` request with `records`, not JSON-RPC arrays.
  To advertise general JSON-RPC batch support, implement bounded array handling,
  empty-batch errors, mixed requests/notifications and correct response arrays.
  Otherwise explicitly document a single-message profile; never claim unqualified
  batch conformance while silently dropping arrays.

There is no newline framing mandate in JSON-RPC itself: this is the CSSA stream
binding. Four-byte length-prefix framing is an alternative worth measuring if
scan cost matters, but must remain separate from signal JSON. Ring storage may
use binary record headers without changing the JSON-native wire contract.

### Illustrative export and response

This is a proposed fixture, not the complete JSON Schema. Descriptor `tool.calls`
is assumed registered as a monotonic cumulative integer sum, unit `1`, with the
allowed `tool` and `outcome` dimensions. Source was bound by `cssa.hello`.

```json
{
  "jsonrpc": "2.0",
  "id": "export-7",
  "method": "cssa.export",
  "params": {
    "catalog_id": "catalog-a",
    "source": {
      "service_name": "duckduckgo",
      "service_version": "example-build",
      "instance_id": "example-boot-a"
    },
    "records": [
      {
        "seq": "41",
        "time": "2026-12-10T12:00:01Z",
        "scope": {"name": "mcpserver", "version": "1"},
        "kind": "metric",
        "metric": {
          "descriptor_id": "tool.calls",
          "start_time": "2026-12-10T12:00:00Z",
          "attributes": {"tool": "search_web", "outcome": "ok"},
          "value": {"int": "1"}
        }
      },
      {
        "seq": "42",
        "time": "2026-12-10T12:00:01Z",
        "scope": {"name": "search", "version": "1"},
        "kind": "log",
        "log": {
          "severity_number": 9,
          "severity_text": "INFO",
          "body": "search completed",
          "attributes": {"provider": "duckduckgo"}
        }
      }
    ]
  }
}
```

```json
{
  "jsonrpc": "2.0",
  "id": "export-7",
  "result": {
    "receiver_generation": "example-gateway-boot-b",
    "accepted": ["41", "42"],
    "duplicates": [],
    "rejected": [],
    "cursor": "example-opaque-cursor",
    "durability": "volatile"
  }
}
```

Production responses should use bounded dispositions or compressed ranges rather
than unbounded per-record arrays. A rejected record identifies its sequence,
reason and retryability; a malformed batch envelope is a JSON-RPC error. The
sender must not resend accepted items because a different item was rejected.
Future whole-batch retry must retain the original producer sequences and rely on
deduplication, not create new identities.

### Delivery, replay, ordering and pressure

Proposed initial guarantee: **bounded best-effort delivery with acknowledgements
and duplicate suppression within a receiver generation**, not durable exactly
once. A request response confirms validation, append, and materialized-view
application, not fsync. A crash may lose acknowledged records. Collector restart
changes generation and makes that boundary visible.

Maintain a bounded producer outbox for unacknowledged export batches, deadlines,
exponential reconnect backoff with jitter, and explicit retryable errors. A known
sequence replay with identical contents is a duplicate; the same identity with
different contents is invalid. A bounded dedup window has a low watermark:
records older than it are rejected as too old, not blindly reaccepted. State the
window in negotiated limits. Do not infer a lossless contiguous delivery stream
from the highest observed sequence.

Initially serialize per-producer export order; global order is collector receive
order, not synchronized physical time. Out-of-order old cumulative samples cannot
replace newer state. Partitioning, if needed, must preserve ordering for a series
or entity. Descriptor publication precedes samples. Catalog/reconnect replay is
idempotent. A catalog replacement is validated and published atomically.

| Signal / condition | Proposed overload treatment |
| :--- | :--- |
| Cumulative metric snapshots | Coalesce pending sample per series; later total repairs missed intermediate exports, not missing latency resolution |
| Latest entity state | Replace queued older revision; explicitly expire/tombstone stale entities |
| Logs/events/completed spans | Bounded queue with priority/reservations; visible record and byte drops; no unbounded caller wait |
| Control/catalog traffic | Separate small priority budget so log storms cannot starve negotiation or recovery |
| One noisy producer | Per-source byte/record/cardinality budgets and fair ingress scheduling |
| Slow dashboard | Bounded pages/subscription hints; disconnect or force resnapshot on lag, without blocking producers |
| Receiver unavailable | Continue local collection/ring; bounded upstream retry; expose unavailable and last-success time |
| Critical audit requiring durability | Explicit durable sink/WAL profile or a different authoritative system, not a promise from the recent ring |

If durable at-least-once replay is required later, specify disk quotas, WAL sync
policy, ack boundary, crash recovery and durable dedup together. It is not a flag
that can be added to an in-memory channel without changing semantics.

## Ring storage, aggregation, and readers

### Recommended first implementation

Retain bounded circular storage, but introduce a new storage format and API.
Use **one owner/writer** per engine and reader requests served by that engine.
This avoids pretending that a Go mutex or atomic slice write defines a portable
cross-process mmap protocol. Local dashboards still consume ring-backed data;
they do not need writable mappings or knowledge of offsets.

Proposed ring record metadata: format version, record byte length, logical
sequence, record kind, generation, checksum, and committed boundary. Padding/wrap
records are explicit. Allocate cursors by logical position, not a byte offset
alone. Reads start only at complete records and detect overwritten positions.
Validate all persisted lengths, versions and checksums before slicing or decoding.
Expose `cursor_expired`, `generation_changed`, `corrupt_record`, `unsupported`,
and `unavailable` as distinct conditions.

A mutex/actor around in-process readers and the writer is a valid baseline;
there is no requirement to be lock-free. Publication and rollback/recovery rules
must still define when a record becomes readable. Checksums detect corruption,
not authentication or concurrent-write coherence.

Mmap can remain an implementation option if it measurably helps. A separately
mapped reader requires an OS/architecture-qualified publication protocol, writer
ownership lock, bounded retry, file-generation lifecycle and recovery tests.
Do not ship it just because the old implementation used mmap. An immutable
atomically replaced snapshot is a simpler optional cold/offline read mechanism,
but is not a general event ring or replay protocol.

### Three separate stores inside the engine

1. **Recent record ring:** bounded logs/events/spans and optionally recent metric
   records, with loss/overwrite markers and paged reads.
2. **Latest state/catalog:** descriptors, manifests, current gauge/cumulative
   values, entity revisions and last-seen status. This survives a recent log
   storm without depending on whether the original catalog record is retained.
3. **Window store:** bounded time buckets for rate/latency/history charts.
   Aggregate compatible series using descriptor semantics and reset-aware
   differences. A later persistent retention adapter is explicit.

Reserve capacity per source and signal class so verbose logs cannot erase every
useful diagnostic or metric window. No reader copies the entire ring to show
20 lines. Snapshots are immutable and carry watermark, generation, as-of time,
missing-source list, and per-source freshness/gaps. Pagination returns a stable
snapshot identity or clearly reports expiry; pages must not silently mix epochs.

Historical retention is a separate sizing and privacy decision. A volatile ring
cannot promise the current Socratic 30-day feature. Preserve it through a
schema-aware bounded persistent history adapter or explicitly decide its
replacement before removing the old path. Never sum cumulative snapshots as
independent activity or average precomputed percentiles.

## Server-driven dashboards

### Descriptor-driven baseline

Every adopted server gets standard process/runtime, requests/errors/latency,
connections, logs, and CSSA health panels from descriptors. Domain collectors add
state/metrics; UI code does not branch on server-specific JSON keys.

A server supplies a declarative manifest with a title, stable panel IDs, optional
descriptions, descriptor/state references, allowlisted filters, aggregation,
window, unit formatting, table columns, and bounded layout hints. Bind its scope
to the authenticated source. A manifest cannot request another server's private
logs, override host policy, execute scripts/templates/SQL/PromQL, load plugins,
run commands, fetch arbitrary URLs, or render active HTML.

Example proposed manifest fragment:

```json
{
  "dashboard_id": "search",
  "title": "Search health",
  "panels": [
    {
      "id": "provider-request-rate",
      "title": "Provider attempts per second",
      "view": "timeseries",
      "query": {
        "metric": "search.provider.attempts",
        "transform": "rate",
        "window_seconds": 60,
        "group_by": ["provider", "outcome"]
      }
    },
    {
      "id": "recent-errors",
      "title": "Recent errors",
      "view": "logs",
      "query": {"severity_min": 17, "limit": 50}
    }
  ]
}
```

This is a conceptual fragment, not a complete dashboard schema. A discriminated
panel/query union must prevent applying `rate` to state or gauges. Validate all
references, dimension combinations, allowed windows and result cardinality at
catalog registration. Unsupported panel types show a bounded explanatory card.
Do not silently reinterpret their fields.

Shared renderers can target terminal and later web UIs from the same reader model.
A local server uses its local engine's manifests; MagicTools shows the same
manifest bound to the imported source plus a fleet overview. User overrides are
host-owned overlays, not a reason to fork the source schema. The engine exposes
explicit stale/partial/unavailable badges; absent data never becomes a green zero.

The first useful UI scope is counters/gauges, rate charts, histogram-derived
latency, state tables, and filtered logs. Arbitrary graph DSLs and full dashboard
builders are not prerequisites for the first end-to-end pilot.

## Logging integration and operational safety

### The log fan-out

Logging is a CSSA signal, not a side channel. Every configured sink receives the
same sanitized, structured event from one handler:

```text
slog / runtime / domain events
  → CSSA slog.Handler (normalize → redact → bound → assign identity)
  → local engine fan-out:
      ├─ recent ring          (local dashboard log view)
      ├─ bounded file sink    (rotating local log, optional)
      ├─ stderr sink          (optional, sanitized)
      ├─ upstream exporter    → JSON-RPC cssa.export → MagicTools ring
      └─ MCP presentation sink (optional, filtered; client compatibility only)
```

The sinks are independent bounded consumers; a stalled or disabled sink never
blocks the others or the caller. Log records travel the same dedicated IPC
channel as metrics under the `log` signal kind.

### Handler contract

A CSSA slog handler needs to implement the complete handler contract: concurrency
safety, `Enabled`, `WithAttrs`, `WithGroup`, `LogValuer` resolution, immutable bound
state, source/context handling, and proper serialization. Reserved envelope fields
cannot be overwritten by application attrs. Preserve grouping rather than flatten
and collide. Test with Go's handler conformance tooling and explicit fixtures.

Recommended flow is normalize → recursively redact/sanitize → bound → assign
identity → fan out. All configured file, stderr, diagnostic, ring, upstream and
optional MCP presentation sinks see the same sanitized structured event. Redact
before persistence/export and repeat defense at gateway ingestion. Keep counters
for rejected/truncated/redacted fields without retaining the original secret.

Do not make `slog` synchronous on a network socket or an arbitrary blocked file.
Each external sink needs a bounded worker/deadline policy. Emit stable diagnostic
IDs and metrics for loss; never log each lost log through the same queue. CSSA
self-health uses bounded internal counters and a minimal independent emergency
stderr path. Bootstrap and crash-time stderr remains necessary before the engine
starts or after it fails; document it as an emergency exception, not a second
normal observability system. Capture child panic/stderr output with a bounded
line adapter and trusted source, without reparsing engine-formatted logs twice.

An all-logging-through-CSSA policy does not mean forcibly intercepting every
third-party write in the runtime or making raw stdout a log sink. Adopt explicit
logger/writer adapters and keep stdout reserved for business protocol. Any legacy
MCP logging presentation retained for client compatibility is a filtered optional
sink of CSSA, never the fleet's ingestion carrier. The owned runtime's exclusion
of logging APIs remains intact.

### Identity, endpoint, and data-access controls

- Provision producer credentials per managed spawn or narrowly scoped identity,
  not one shared token that can impersonate all server names. Bind service/boot
  claims to the launch assignment; scrub inherited transport credentials.
- `MCP_ORCHESTRATOR_OWNED=true` is ownership information, not authorization.
  The previously requested `ORCHESTRATOR_ENABLED="1"` should gate upstream fleet
  integration. Local CSSA can be explicitly enabled independently for standalone
  dashboards. No import-time listener, goroutine, global logger replacement or
  environment-dependent surprise side effect.
- Specify a protected runtime directory/endpoint namespace per user, application
  instance and purpose; validate ownership, symlinks and stale endpoint cleanup.
  Use OS peer checks/pipe ACLs where available and scoped tokens where needed.
  Never clean up an endpoint merely because a failed dial made it look stale.
- Read-only dashboard scope is not producer export scope. Session correlation
  filters are not permission checks. Multi-client isolation must be enforced
  before returning logs or state.
- Local paths, tokens, personal queries, request bodies and LLM prompts are
  default-denied attributes. URLs must be sanitized or reduced to safe categories.
  Escape terminal control sequences and HTML at presentation boundaries.
- Bound connections, frames, batch count/bytes, attributes, series, entities,
  descriptors, manifests, regex/depth, queues, readers and work per request.
- On auth/schema failure, do not fall back to HFSC, raw notifications, unauthenticated
  TCP, or tool-result telemetry. Report degraded state and continue safe local work.

## Candidate budgets and performance qualification

These are proposed starting points for experiments, not established fleet needs
or defaults approved for implementation.

| Budget | Candidate for evaluation | Required behavior |
| :--- | :--- | :--- |
| One wire frame | 256 KiB encoded; 256 records maximum | Reject/split before sending; bound before allocation on receive |
| One log/event record | 16 KiB encoded | Structured truncation marker; never cut raw JSON bytes into invalid data |
| Producer export queue | 2 MiB plus a record-count cap | Coalesce metrics/state; counted logs/events shed by explicit policy |
| Per-source live series | 2,000 initially | Reject new excess dimensions with a bounded overflow signal |
| Per-source domain state | 500 entities initially | Expire/tombstone; cap key and payload bytes |
| Runtime collection | 1-2 s | One shared sampler, independent of dashboard count |
| Fast metric export | 500 ms to 1 s | Batched, byte-bounded; sparse low-cost heartbeat when idle |
| Expensive storage collection | 10-30 s | Cached result and last-success/error status |
| Recent ring | Configurable 8-32 MiB local; 64-128 MiB gateway | Fair source/signal reservations; measured retention horizon |
| Dashboard read | Bounded page/result size, refresh 500 ms to 1 s | Cursor-based reads and immutable snapshot, no whole-ring copies |
| Shutdown | Caller-supplied bounded drain deadline | Stop acceptance, cancel I/O, report unsent counts, join workers, close once |

**Shutdown ordering invariant.** Components that emit telemetry during their own
tear-down (Recall client flushes, exporter drains, final audit writes) must finish
before the logging engine's sinks close. The pinned `mcplib@v1.4.1/logging.go:194-198`
encodes this as a LIFO-defer ordering rule: `SetupStandardLogging`'s cleanup is
deferred before dependent clients are constructed, so their closes run first.
The fleet engine must make the ordering explicit rather than incidental — an
engine-owned shutdown sequence that drains dependent flushers, then exporters,
then sinks, each under its own deadline — and a test that fails when a dependent
component logs after sink closure. Relying on the caller's defer order alone
reproduces the current fragility in every consumer.

Bound both bytes and count: a queue of 100 records can still exhaust memory if
records are unbounded. Token buckets and a small bounded scheduling quantum per
source prevent one peer from monopolizing decode or aggregation work.

Benchmark serialization and validation, emit/Handle p50/p95/p99 and allocations,
CPU/RSS under steady and burst load, export bandwidth, reader lag, collection
cost, slow/down gateway behavior, ring wrap/recovery, and concurrent dashboards.
Compare raw local stream IPC against HTTP JSON-RPC with the same payloads and
validation. Compare mutex/actor storage to any proposed mmap optimization. Use
representative Recall/MagicDev catalogs, not only tiny synthetic log messages.

The go/no-go criterion must include unchanged business-call behavior when
telemetry is unavailable, bounded memory at saturation, and observable loss.
Performance work cannot waive source attribution, redaction, JSON validity, or
complete-record publication. Set numeric acceptance thresholds after baseline
measurements, not after seeing a favorable implementation result.

## Adoption sequence and record interactions

These are proposed milestones for later PLAN authoring, not execution approval.

1. **Contract decisions and fixtures.** Finalize signal model, descriptors,
   numeric policy, protocol binding, delivery guarantees, dashboards and budgets.
   Publish positive and deliberately invalid examples before implementations.
2. **Fleet module foundation.** Relocate the existing helpers under the approved
   ownership decision; release a minimal CSSA core without host imports. Keep
   runtime adapters separate and prove the dependency closure with external
   consumer fixtures, not local replacement directives.
3. **MagicTools self-adoption.** Route host logs, instruments, spans and snapshots
   through CSSA. Introduce ring/read API and a small generic dashboard. Retire the
   dead dispatcher and misleading fields consistently with the accepted record.
4. **MagicTools ingress.** Provision per-source sessions, authenticate and ingest
   the schema, materialize state/windows and expose validated source dashboards.
   Demonstrate with an isolated test producer, not the live service.
5. **DuckDuckGo pilot.** Replace its log setup and metadata-only observability
   middleware with CSSA adapters; install runtime/search/provider collectors and
   one manifest. Verify standalone and orchestrated operation using the released
   fleet module. Do not wait for image fetching or add artifact transport here.
6. **Requested remaining servers.** Recall first validates store/cold metrics;
   Socratic validates session/state/history semantics; MagicDev validates richer
   workflow/LLM/dependency panels. Exact order after the pilot remains an owner
   choice. Remove each server's redundant collector/exporter only after its
   required observable features have equivalence evidence.
7. **Final channel separation.** Remove telemetry use of `HFSC_LLM_TRACE`, legacy
   content/metadata signal aggregation, and normal shared-file/UDP bypasses for
   adopted servers. Leave future HFSC artifact delivery design separate. Set a
   concrete cutover rather than a permanent dual-format telemetry layer.

A comparison mode in isolated tests may feed old/new readers from the same
captured observations. It must not double-count production events or become a
second canonical long-lived schema. Old behavior is evidence, not automatically
the correct expected result where its arithmetic is demonstrably wrong.

### Existing records to reconcile before code

| Record | Interaction |
| :--- | :--- |
| [0036-REPORT-move-fleet-integration-into-magictools.md](0036-REPORT-move-fleet-integration-into-magictools.md) | Helper relocation and missing-runtime/type boundaries remain prerequisites; this report adds CSSA design, not approval |
| [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](../decisions/0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md) and its [PLAN](../decisions/0025-PLAN-make-observability-truthful-and-wire-or-retire-dead-metrics.md) | Preserve decided measurement corrections and dead-dispatcher retirement; assign overlapping files/phases explicitly |
| [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](../decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md) | Keep business tool schemas independent; explain CSSA schema generation/negotiation and shared observability types |
| [0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md](../decisions/0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md) | Proposed artifact effort; define separation and resource references without implementing its protocol in CSSA |
| `go-mcp-lib` `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md` | Owns runtime adoption and metadata-only signal history; any removal/replacement needs coordinated amendment, not reopened logging APIs |
| `mcp-server-duckduckgo` `docs/decisions/0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md` | Proposed image boundary; pilot telemetry is independent and cannot imply an image tool has shipped |

## Review amendments: gaps, specificity, and hardening

A self-review pass on 2026-12-10 read the report adversarially against the source.
The additions below close gaps, make deferred specifics concrete, and harden the
proposed design. They remain proposals for the owner-reviewed MADR, not decisions.

### G1 — Trace context must cross the MCP boundary

The schema carries `trace_id`/`span_id`, but nothing yet propagates the gateway's
trace into a proxied call. Without a propagation mechanism, cross-server spans are
unjoinable islands. Proposal: the gateway attaches W3C-style trace context to the
outbound tool request's `_meta` under a prefixed CSSA key; the sub-server's fleet
adapter extracts it into the call context, and the CSSA handler stamps emitted
records from that context. This touches the owned runtime's request path and must
be coordinated with `go-mcp-lib` (its middleware already owns result `_meta`);
it is a named cross-repository dependency, not a CSSA-only change. Session and
operation IDs remain separate correlation fields, not substitutes for trace IDs.

### G2 — Default histogram buckets, or nothing merges

"Bounds must agree before merge" is necessary but not sufficient: without a shared
default, every server invents buckets and no fleet histogram aggregates. Proposal:
descriptor templates ship standard bucket sets — durations spanning roughly
1 ms to 60 s on an exponential ladder, sizes spanning 1 KiB to 1 GiB — and a
descriptor that omits explicit bounds inherits the template for its unit class.
Custom bounds remain allowed but are then merge-compatible only with identical
sets, and the dashboard says so rather than silently mixing populations.

### G3 — Liveness is a negotiated contract, not a hope

`cssa.hello` carries an `expected_interval` (the producer's maximum export or
heartbeat spacing). The gateway marks a source `stale` after three missed
intervals and surfaces last-seen time; a stale source keeps its last-known state
with the badge, never a fabricated zero. Heartbeat stops being optional decoration
and becomes the idle-path guarantee: a quiet server still proves liveness cheaply.

### G4 — Outbox must fit inside the dedup window

A producer outbox larger than the receiver's dedup window guarantees that some
legitimate replays are rejected as too old. The invariant is explicit:
`outbox capacity (records and bytes) ≤ negotiated dedup window`, checked at
handshake, and a producer that cannot satisfy it reduces its outbox rather than
streaming un-replayable history. Window-store late samples follow a stated policy:
accept within a bounded lateness (proposal: one bucket width), otherwise count a
`cssa.late_samples` drop and keep the bucket closed.

### G5 — The transition is dual-path, per server, and finite

During rollout the gateway necessarily ingests both worlds. The rule: legacy
paths (UDP snapshots, direct `get_metrics` pulls, notification parsing) remain
only for servers not yet cut over; each server's legacy path is removed in its
own cutover step, and an un-migrated server renders an explicit "not adopted"
badge instead of empty panels. No server runs both ingestion paths at once, and
the gateway's legacy code has a deletion milestone, not an indefinite stay.

### G6 — Concrete encodings and mappings

- **Severity mapping (slog → OTel numbers):** TRACE→1, DEBUG→5, INFO→9, WARN→13,
  ERROR→17, FATAL→21; `severity_text` preserves the source spelling. Custom
  levels map to the nearest range floor and are tested, not guessed.
- **Canonical hash:** SHA-256 over canonical JSON — sorted object keys, no
  insignificant whitespace, UTF-8, integers as decimal strings per the numeric
  policy. The procedure is published with the schema artifacts; map iteration
  order never enters a hash.
- **Record checksum:** CRC32C (Castagnoli) per ring record — corruption detection,
  explicitly not authentication.
- **Clock skew:** the receiver compares producer `time` against receive time;
  beyond a negotiated bound (proposal: 5 s) it flags the record, uses receive
  time for window placement, and preserves the original timestamp untouched.

### H1 — Bind the connection to the spawned child, not just the user

Same-user is not authorization: any process of the user can dial a local endpoint
and present a stolen token. The gateway already knows every child PID it spawned.
Proposal: verify the connecting process against the spawn table at accept time —
`SO_PEERCRED` on Linux, `LOCAL_PEERCRED`/`getpeereid` on macOS/BSD where available,
and `GetNamedPipeClientProcessId` on Windows. This repository already uses the
server-side counterpart of that family,
`windows.GetNamedPipeServerProcessId`, in
`cmd/mcp-server-magictools/service_shutdown_windows.go:21`; the client-side call
is the same `golang.org/x/sys/windows` pattern applied to the accepted pipe.
A connection whose
peer PID is not a live spawned child is refused before hello. Where a platform
offers no peer credential, the scoped token remains the floor and the limitation
is documented, not hidden. This is defense in depth alongside the token, not a
replacement for it.

### H2 — Admission control on reconnect

A gateway restart triggers a simultaneous reconnect storm. The receiver bounds
concurrent handshakes and validates per source with a small queue; producers use
jittered backoff (already proposed) and treat a refused handshake as retryable.
Catalog re-registration is idempotent, so a storm costs latency, not correctness.

### H3 — The error partition is a black box

Per-class reservations sharpen into an always-retained error/panic partition: a
small ring region that only ERROR/FATAL records and panic captures may occupy.
A verbose INFO storm can evict ordinary history but never the evidence of the
crash. The partition's own overflow is counted and visible.

### H4 — A stalled receiver must not pin the writer

One writer goroutine per connection, every write under a deadline; a deadline
expiry closes the connection and reconnects through the normal backoff path.
The engine never blocks on a peer that stopped reading. Half-open connections
are detected by the G3 liveness contract, not by TCP keepalive hope.

### H5 — Validate a sample at hello, not at first export

Catalog registration includes one dry-run record per declared signal kind,
validated through the full ingestion path without storing it. A schema-broken
producer fails at registration with a precise error instead of streaming
rejected garbage for its first hour of life.

### C1 — Exemplars link spikes to evidence

Histogram buckets may carry a bounded number of exemplars: a trace/span ID and
timestamp sampled from the observations in that bucket. The dashboard's latency
spike links to the actual slow call's trace and logs. Exemplars are capped per
bucket, redacted like any record, and never become metric dimensions.

### C2 — Derived metrics are computed once

Manifests may declare derived series — error rate, availability, success ratio —
computed by the engine from standard descriptors with reset-aware arithmetic.
Every panel reads the same derived value; no renderer re-derives rates from raw
counters, and the derivation rules are part of the validated manifest, not UI code.

### C3 — Every log line is already a counter

The engine auto-increments severity-labeled log-volume counters
(`cssa.log.records{severity}`) as records pass through the handler. Logging volume
is itself a metric without any producer instrumentation, operationalizing the
Prometheus discipline this report cites. Sudden silence is as visible as a storm.

### C4 — Adaptive shedding is a recorded policy, not a silent drop

When queue pressure crosses a threshold, the engine reduces debug-level admission
and export frequency before it sheds anything, and emits a policy-change event
with the trigger and the new policy. Recovery restores the prior policy, also
recorded. Operators see "degraded to WARN admission at 14:02:11" instead of
inferring loss from gaps.

### C5 — Remote log-level dial (new capability, owner decision)

The control channel can temporarily raise one source's log level — DEBUG on a
misbehaving server — under a control-scoped credential, with a mandatory TTL,
an audit event, and automatic reversion. This is a new capability beyond the
original request and is listed in the owner-decision table; it is not assumed
approved. It never widens what is redacted, only what is admitted.

### C6 — Per-source rings at the gateway

Instead of one shared aggregate ring with reservation accounting, the gateway
keeps a bounded ring per source. Fairness, isolation, retention, and corruption
blast radius become per-file properties; the fleet view is a merge over rings,
and one noisy or corrupt source cannot evict or poison another's history. This
simplifies the storage design and is the recommended first implementation; a
shared ring remains an option only if measurement shows the merge cost matters.

### C7 — Deterministic replay and a CI drift gate

The testkit gains a record/replay harness: capture real frames from a pilot
server, replay them at controlled speed and fault injection against the engine,
and assert property invariants (monotonic sequence per instance, bucket counts
summing to count, no accepted record without a descriptor, cursor monotonicity).
A cross-repository CI job validates each adopted server's emitted catalog against
the released fleet schema, so contract drift fails in the repository that caused
it. A fake clock seam, consistent with this repository's existing test practice,
makes liveness, lateness, and TTL tests deterministic.

## Owner decisions needed for a subsequent MADR

The owner has already selected the goal, CSSA ownership of telemetry/logs,
JSON-RPC 2.0/JSON, public `/fleet` surface, MagicTools-first/DuckDuckGo-next order,
and a separate HFSC effort. The following design choices remain recommendations,
not a request to reconsider those requirements.

| Choice | Recommended | Alternatives and costs |
| :--- | :--- | :--- |
| Semantic foundation | Small OTel-aligned typed profile, with explicit mapping boundaries | Full OTel/OTLP stack adds dependencies/operations; snapshot-only preserves semantic debt |
| Local stream binding | Unix socket / Windows pipe; optional authenticated loopback fallback | HTTP JSON-RPC is simpler to integrate with existing HTTP infrastructure but needs subscription framing; measure both |
| Initial delivery guarantee | Acknowledged volatile ingestion, bounded retries, visible loss | Durable WAL/dedup increases disk, recovery and test scope; notifications-only is smaller but cannot confirm acceptance |
| First ring read boundary | Engine-served cursor/snapshot API, one writer | Direct mmap readers require cross-platform publication/recovery proof; immutable file supports only cold/offline snapshots |
| Metric temporality | Cumulative sum/histogram baseline | Delta needs stronger replay/order/reset machinery immediately |
| Dashboard scope | Safe declarative manifests and a limited shared query/widget set | Metric-only auto-panels lose workflow richness; arbitrary plugins create code-execution/security scope |
| Retention | Bounded recent ring + explicit history adapter preserving required features | Memory-only cannot replace 30-day views; mandatory durable history everywhere increases footprint |
| Activation | Explicit local CSSA config; `ORCHESTRATOR_ENABLED="1"` plus provisioned credentials for upstream | Ownership flag alone is not permission; implicit listener startup is not acceptable |
| Packaging and Go floor | Independent nested fleet module, runtime-independent core, declared minimum Go version | Keeping it in the executable module drags host closure; raising all consumer floors is coordinated work |
| Cutover policy | Finite per-server cutover, no permanent legacy aliases | Long-lived dual protocols multiply attribution and duplicate-accounting cases |
| Remote log-level dial (C5) | Offer as a scoped, TTL-bounded, audited control capability | Omitting it loses a strong fleet-ops tool; including it adds control-scope auth and audit surface |
| Gateway ring layout (C6) | Per-source rings, merged fleet view | Shared ring saves file handles but needs reservation accounting and wider corruption blast radius |

## Qualification matrix for implementation proposals

Every new assertion/gate must first fail on a planted defect in a scratch fixture.
The following are proposed tests and experiments; none was executed here.

| Area | Required positive and adverse cases |
| :--- | :--- |
| Schema | Valid variants; extra/duplicate keys; mismatched union; absent versus zero/false; exact values above 2^53; nonfinite doubles; range/depth/UTF-8 bounds |
| JSON-RPC | Request/response IDs, notifications with no response, unknown method, invalid params, parse/invalid request distinction, partial frames/writes, configured batch profile |
| Authentication | Wrong/expired role token, source spoof, inherited credential, stale endpoint, symlink/ownership failure, cross-server read denial, handshake timeout |
| Metrics | No-event interval, process restart, collector restart, reset, duplicate replay, out-of-order sample, counter decrease, mixed-unit/type conflict, compatible/incompatible histograms |
| Accounting | Shared-pool versus local LLM, estimates versus reported usage, retries, caches, client versus server observations, no double increment from log and event |
| Ring | Wrap, overwrite gap, corrupted header/length/checksum, crash mid-append, generation change, concurrent writer calls/readers, slow reader, disk full, close/reopen, unsupported platform |
| Logs | slog bound attrs/groups, integer attrs, LogValuer/errors, concurrent Handle/Close, redaction on every sink, multiline messages, terminal escapes, blocked sink, recursive error guard |
| Pressure | Byte and count caps, fair peers, log storm, catalog starvation, disconnected gateway, bounded replay, identical/conflicting duplicate, dedup low-watermark expiry |
| Collection | Same snapshot for multiple dashboards, no counted business DB access from rendering, expensive collectors cached, per-metric as-of/error state |
| Dashboard | Manifest reference/type/aggregation errors, denied cross-source query, unsupported widget, bounded window/results, safe text, stale/partial/gap badges |
| Lifecycle | No import side effects, explicit start, cancellation, failed bind, disconnect/reconnect, drain timeout, repeated/concurrent close, no worker leak, dependent flushers complete before sink closure |
| End-to-end | MagicTools self-adoption; DuckDuckGo standalone + gateway + multiple dashboards; remaining domain catalogs; no tool-content telemetry, no HFSC telemetry carrier |
| Artifact separation | Image/transcript bytes rejected as telemetry, resource reference safe and bounded, transfer metrics without bytes; resource fetching remains separate and authorized |
| Platform / performance | Native Darwin/Linux/Windows IPC and storage tests; race/stress/fuzz in isolation; baseline comparisons and saturation memory bound |
| Peer binding (H1) | Connection from a non-child PID refused before hello; same-user foreign process with a valid token still refused where peer credentials exist; documented fallback where they do not |
| Liveness and skew (G3/G6) | Three missed intervals mark stale; skewed producer time flagged and window-placed by receive time; heartbeat-only idle source stays live |
| Replay and shedding (C4/C7) | Outbox exceeding dedup window refused at handshake; pressure policy change recorded and reverted; replay harness invariants hold under fault injection |

Source-proven bugs such as Socratic's cumulative-history summation need explicit
correctness fixtures rather than copying the old displayed totals. Test that a
steady counter produces zero interval activity, and that repeated dashboard reads
do not consume a sample or increment a miss. Golden fixtures verify one shared
schema through producer, gateway, ring, read API and renderer.

## Investigation validation and remaining uncertainty

Completed for the assessment:

- Read current CSSA, ring, slog, UDP, lifecycle receiver and relevant gateway paths.
- Read each requested sibling's telemetry DTOs, producer wiring, dashboard readers,
  domain hooks and logging initialization; inspected the DuckDuckGo pilot boundary.
- Distinguished module pins and read the actual pinned v1.4.1 logging helper.
- Searched visible sibling Go source for `HFSC_LLM_TRACE`; located a receiver but
  no matching producer in that scope.
- Queried primary standards and comparable implementations through the approved
  MCP search route; recorded limited/truncated retrieval where applicable.
- Allocated report number with `python3 scripts/check_records.py --next`.
- Ran an adversarial self-review on 2026-12-10 and folded the results into the
  dated amendment section (G1–G6, H1–H5, C1–C7), the qualification matrix, and
  the owner-decision table; added the log fan-out diagram and the shutdown
  ordering invariant to the logging section.

Not established: real event rates, maximum fleet/catalog size, current deployed
producer activity, overhead of each alternative, portable mmap guarantees,
required durable-audit retention, user acceptance of dashboard equivalence, or
which declared-but-unwired legacy counters should survive. Those require explicit
rulings and isolated tests/measurements, not more confident prose.

This report is the evidence and proposal input for a dedicated CSSA MADR/PLAN.
It does not change the current architecture description to pretend that CSSA is
already implemented, and it does not authorize the HFSC redesign.
