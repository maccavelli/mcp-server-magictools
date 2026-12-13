# Research the ledger signals and the sub-server log channel

## Purpose and scope

On 2026-12-12 the owner reopened two rulings of
[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](../decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md):

- **Q6**, which kept the gateway's parse of `token_spend` and
  `__orchestrator_signal` from tool-result text. The owner: "it can be better
  designed, and optimized, with improved standards and best practices
  adherence, and better protocol efficiency."
- **Q10**, which retired MagicTools' log sinks and limited
  `get_internal_logs` to the serving process. The owner: "keep the
  magictools functionality of having configured sub-servers signaled so they
  send their logs to magictools so it has observability of all subservers in
  the backplane. this needs to have a schema defined and transport
  improvements (CSSA) and a dedicated channel, optimized for json log traffic
  frames."

This report records what the code does today, what the standards say, and
the design options with a recommendation for each. It decides nothing. The
owner's rulings on the options go into 0046 as state-table rows.

Sources: MagicTools at `2508239`; the sibling repositories go-mcp-lib,
mcplib, mcp-server-recall, mcp-server-brainstorm and mcp-server-magicdev as
checked out beside it; web sources read on 2026-12-12, cited inline. Web
claims marked "unverified" were not read from a primary page.

## What the code does today

### Q6: token spend and the tool-outcome signal

| ID | Finding | Evidence |
| :--- | :--- | :--- |
| F1 | No sub-server reports a non-zero `token_spend`. Brainstorm hardcodes `0` as a "hook point"; Recall declares a `TokenSpend` field that nothing sets | `mcp-server-brainstorm/internal/engine/telemetry.go:55`; `mcp-server-recall/internal/server/handlers_structs.go:162` (a search for writers found only the declaration) |
| F2 | The circuit breaker reads `telemetry.GetTotalTokens()`, which only the `token_spend` parse feeds. With F1, downstream spend never moves it | `internal/handler/proxy_pipeline_helpers.go:194-206`; `internal/handler/proxy_postprocess_helpers.go:33-43` |
| F3 | Real LLM spend is metered synchronously by MagicTools' own LLM pool, per server and in total. The pool refuses a server above its per-server threshold | `internal/llm/pool.go:231-235,308-309` |
| F4 | Sub-servers reach the pool through `MCP_LLM_ADDR` and one shared `MCP_LLM_TOKEN`. The pool attributes spend to `req.ServerName`, a value the caller supplies | `internal/client/lifecycle.go:784-790`; `internal/llm/pool.go:49,232` |
| F5 | For every proxied result, the gateway JSON-decodes every text block into `map[string]any`, deletes `__orchestrator_signal`, and re-encodes the block. The cost grows with result size, and the content the client sees is rewritten | `internal/handler/proxy_postprocess_helpers.go:17-65` |
| F6 | Two producers exist. mcplib appends the signal as an extra text block. go-mcp-lib's `fleet/orchestrator` puts it in result `_meta` under `io.github.maccavelli/orchestratorSignal` (go-mcp-lib 0016 FA17). The gateway reads only the text form | `mcplib/signal.go:43-47`; go-mcp-lib `fleet/orchestrator/orchestrator.go:28` |
| F7 | The signal is `{success, confidence, intent_context, category}` in snake_case. "Soft failure" is inferred from three English phrases in the result text, with confidence 0.5 | go-mcp-lib `fleet/orchestrator/orchestrator.go:36-70` |

### Q10: sub-server logs

| ID | Finding | Evidence |
| :--- | :--- | :--- |
| F8 | The "signal" is two environment variables set at spawn. `MCP_LOG_FILE` is MagicTools' own log path, and `ORCHESTRATOR_LOG_LEVEL` is the configured sub-server level | `internal/client/lifecycle.go:767-779` |
| F9 | mcplib servers open that path and append to it through an asynchronous writer that drops lines when its queue is full. MagicDev reads the level variable itself | `mcplib/logging.go:152-176`; `mcp-server-magicdev/internal/logging/init.go:111-113` |
| F10 | Child stderr is written to the same file, and stdout noise from children goes to a log sink | `internal/client/lifecycle.go:43`; `internal/client/filter.go:138-224` |
| F11 | That file is the fleet log view. `analyze_system_logs` tails it, so the model can read child logs today | `internal/handler/diagnostic_handlers.go:188-195` |
| F12 | MCP `notifications/message` from children is only debug-logged, apart from the `HFSC_` prefixes | `internal/client/lifecycle.go:292-308` |

Defects in the F8–F12 path:

- Many processes append to one file. Line atomicity across processes is not
  guaranteed on every OS, so records can interleave.
- There is no schema: each server picks JSON or text (`ORCHESTRATOR_LOG_FORMAT`),
  with its own keys.
- The source of a line is whatever the line says. Nothing authenticates it.
- The gateway does not redact what children write.
- The level is fixed for the child's life.
- Drops are silent.

## What the standards say

| ID | Fact | Source |
| :--- | :--- | :--- |
| S1 | MCP 2026-07-28 deprecates the Logging feature (SEP-2577, Final): "existing implementations SHOULD migrate to logging to `stderr` for stdio transports, or to OpenTelemetry for structured observability." `logging/setLevel` is gone; the level is per request in `_meta` `io.modelcontextprotocol/logLevel` (SEP-2575). Sampling is deprecated too, in favour of multi-round-trip requests (SEP-2322) | <https://modelcontextprotocol.io/specification/2026-07-28/server/utilities/logging>; <https://modelcontextprotocol.io/seps/2577-deprecate-roots-sampling-and-logging> (both read 2026-12-12) |
| S2 | `_meta` keys use a reverse-DNS prefix. Prefixes whose second label is `modelcontextprotocol` or `mcp` are reserved, and vendors use their own. Servers SHOULD put `io.modelcontextprotocol/serverInfo` in every result's `_meta` | MCP 2026-07-28 `basic` page |
| S3 | MCP has no standard field for token usage or cost, and no SEP proposes one (GitHub issue #3229, "Native Token Metering", is closed). A tool's only outcome bit is `isError`; input-validation failures are tool errors, not protocol errors (SEP-1303). `structuredContent` with an `outputSchema` MUST conform | MCP 2026-07-28 `tools` page; SEP index |
| S4 | OpenTelemetry's GenAI conventions (status Development) count tokens with counters in `{token}`, one per kind: `gen_ai.client.inference.usage.input_tokens`, `.output_tokens`, `.cache_read.input_tokens`, `.cache_write.input_tokens`, `.reasoning.output_tokens`, with `gen_ai.operation.name`, `gen_ai.provider.name` and `gen_ai.token.modality` required. The MCP conventions map `isError: true` to `error.type=_OTHER` and have no soft-failure attribute | github.com/open-telemetry/semantic-conventions-genai |
| S5 | The OTLP Logs Data Model (Stable) LogRecord has Timestamp, ObservedTimestamp, TraceId, SpanId, TraceFlags, SeverityText, SeverityNumber, Body, Attributes, EventName, plus Resource and InstrumentationScope. OTLP batches as ResourceLogs → ScopeLogs → LogRecords, so resource and scope are sent once per group. A partial success names the rejected count and MUST NOT be retried. OTLP/JSON encodes 64-bit integers as decimal strings | <https://opentelemetry.io/docs/specs/otel/logs/data-model/>; <https://opentelemetry.io/docs/specs/otlp/> |
| S6 | JSON-RPC 2.0 notifications get no response. HTTP/2 uses credit-based flow control (RFC 9113 §5.2). The OpenTelemetry Collector batches 8,192 records or 200 ms by default; its batch processor is deprecated (2026-11-24) in favour of the exporter's sending queue | RFC 9113; JSON-RPC 2.0; collector README |
| S7 | Go 1.27.5's standard library has `compress/flate` and `compress/gzip` and no zstd | `go doc compress` |

S1 matters most. The protocol MagicTools used for child logs is now
deprecated, and the standard's own recommendation is the route CSSA already
takes: an OpenTelemetry-aligned structured channel.

## Q6: assessment and options

The current design mixes two concerns in one text parse: a **business
ledger** (tokens for the breaker) and a **routing signal** (tool outcome for
`UpdateToolMetrics`). They have different owners and different right answers.

### Q6a: the token ledger

The physical LLM caller owns usage (0038, "Initial shared vocabulary"). For
the shared budget, the physical caller is MagicTools' pool (F3). The text
carrier delivers nothing (F1). So the breaker counts nothing downstream
today (F2), which is the defect the owner's 0025 B6 ruling set out to fix.

| Option | Design | Cost |
| :--- | :--- | :--- |
| **L1 (recommended)** | One synchronous ledger: the pool. The breaker reads the pool's total, including the persisted quota, which is 0025 B6's "one ledger including backplane spend". The `token_spend` carrier is retired, since no producer sends a value. A sub-server's own provider calls outside the pool (local fallback with its own keys) are not the shared budget; they are CSSA telemetry, `llm.tokens{provenance}` | Spend outside the pool never trips the breaker. Today none is counted anyway |
| L2 | L1, plus a typed usage member in result `_meta` that the gateway adds to the ledger synchronously for calls made outside the pool | A new contract every LLM-using server must fill, for spend the gateway does not pay |
| L3 | Keep the text parse (the earlier ruling) | Keeps F2's defect: the breaker counts nothing downstream |

**Attribution.** F4's shared token and self-declared server name mean one
server can spend under another's name.

| Option | Design | Cost |
| :--- | :--- | :--- |
| **A1 (recommended)** | Per-spawn LLM credentials, minted with the CSSA producer credential. The pool attributes spend to the managed server from its credential table, never from `req.ServerName` | A pool authentication change and a new environment value per spawn |
| A2 | Keep the shared token and the self-declared name | Attribution stays a claim |
| A3 | Move sub-server LLM calls to MCP multi-round-trip input requests (SEP-2322), so the gateway runs the call inside the `tools/call` it is already serving | Attribution by construction, but every LLM-using server is rewritten, and the backplane's HTTP API is replaced. **Correction (2026-12-12):** this row first called input requests "the successor to the now deprecated sampling". That is wrong. SEP-2322 defines `InputRequest = CreateMessageRequest \| ElicitRequest \| ListRootsRequest`, so an LLM call is still `sampling/createMessage`. MCP 2026-07-28 deprecates Sampling: "New implementations SHOULD NOT adopt it; existing implementations SHOULD migrate to integrating directly with LLM provider APIs" (<https://modelcontextprotocol.io/specification/2026-07-28/client/sampling>, read 2026-12-12) |

### Q6b: the tool-outcome signal

| Option | Design | Cost |
| :--- | :--- | :--- |
| **O1 (recommended)** | Read FA17's `_meta` key only, with a version 2 value. The gateway looks up one `_meta` member, decodes it into a closed struct with `encoding/json/v2`, and never parses or rewrites content. The value becomes `{v: 2, outcome, reason?, category?}`, where `outcome` is `ok`, `empty`, `partial`, or `degraded`, and `reason` is a bounded enum. `isError` stays the only failure bit (S3). The producer declares the outcome with `orchestrator.SetOutcome`. The phrase heuristic remains only as the producer's default when a tool declares nothing, and is then marked `inferred: true`. The value is at most 1 KiB, and an unknown `v` is ignored and counted | One go-mcp-lib change (`fleet/orchestrator`) and a coordinated FA17 note; each tool that can return "no results" declares it |
| O2 | Read FA17's `_meta` key with today's version 1 shape | Content parsing goes, but the soft-failure guess and the snake_case shape stay |
| O3 | Keep the text parse | Keeps F5's per-call decode of every text block, and the content rewrite |

**Transition** for O1 or O2: mcplib servers emit the text form until their
runtime moves to go-mcp-lib. The gateway parses text only for servers listed
as not yet moved, and stops for each server at its cutover. The parse is
deleted with the last one.

**Efficiency.** O1 replaces, per proxied call, a JSON decode and re-encode of
every text block (F5, sized by the result) with one map lookup and a decode
of at most 1 KiB. The PLAN's benchmark phase should measure
`stripOrchestratorSignals` on 1 KB, 100 KB and 1 MB results before and after.

The gateway's `rpc.client.*` metrics take their `outcome` dimension from the
same decoded value. So routing intelligence and telemetry read one typed
source, and CSSA stays non-authoritative.

## Q10: assessment and options

The owner's direction fixes the goal: configured sub-servers are signaled to
send their logs to MagicTools, over CSSA, on a dedicated channel built for
JSON log frames, with a schema. S1 shows that this is also where MCP itself
now points.

### What stays fixed under any option

- **Schema.** Each log record maps one-to-one onto the OTLP Logs Data Model
  (S5):

  | OTLP field | CSSA member |
  | :--- | :--- |
  | Timestamp | `time` |
  | ObservedTimestamp | `observedTime`, stamped by the collector |
  | SeverityNumber, SeverityText | `severityNumber`, `severityText` |
  | Body | `body` (string) |
  | Attributes | `attributes` (nested groups) |
  | TraceId, SpanId, TraceFlags | `traceId`, `spanId`, `traceFlags` |
  | EventName | `eventName` (new) |
  | Resource | the session's bound `source`, sent once at hello |
  | InstrumentationScope | a per-batch `scopes` table that records reference by index |
  | (dropped counts) | `droppedAttributes`, `truncated`, `originalLength` |

- **The fleet log file is written by one process.** The collector writes the
  merged, redacted fleet log as JSON Lines to MagicTools' log path. That
  replaces many children appending to one file (F8–F10). `analyze_system_logs`
  keeps working unchanged, because it tails the same path.
- **Child stderr** goes through the bounded line adapter into the child's
  own log ring, with scope `stderr` (0046 L8).
- **Redaction** runs in the child and again at collector ingress (0046 L2).
- **A standalone server**, run without the orchestrator, keeps its local file
  sink.
- **Legacy.** `MCP_LOG_FILE` and `ORCHESTRATOR_LOG_LEVEL` are set only for
  servers not yet cut over, and are deleted with the last cutover.

### Q10a: the dedicated channel

A single byte stream has head-of-line blocking: a log burst queued ahead of
a heartbeat or a metric batch delays it, whatever the application-level
priority.

| Option | Design | Cost |
| :--- | :--- | :--- |
| **C1 (recommended)** | A second connection per producer to the same CSSA endpoint, with `profiles: ["logs"]` in hello. It authenticates with the same credential, and A.9's rule becomes "one live session per credential **and profile**". The collector gives it its own reader, budget and ring | One more connection per child |
| C2 | A separate endpoint, `cssa-logs.sock` or `\\.\pipe\…-cssa-logs-…` | A second listener, security descriptor and endpoint variable, for no isolation that C1 lacks |
| C3 | One connection, with priority lanes inside it | Head-of-line blocking at the byte level remains |

### Q10b: frames and flow

The method is `cssa.logs.append`:

```text
{ sentAt, firstSeq, scopes: [{name, version}], records: [{scope, time, severityNumber, severityText?,
  body, attributes?, traceId?, spanId?, traceFlags?, eventName?}] }
```

- Record *i* has `seq = firstSeq + i`, so sequence numbers cost nothing per
  record.
- Source is bound at hello, and scopes appear once per batch, as OTLP groups
  them.
- A batch is flushed at 256 records, 64 KiB, or 200 ms (the collector's
  default timeout, S6), whichever comes first. An ERROR or FATAL record
  flushes at once.
- There is no compression in v1. Local IPC bandwidth is not the bottleneck,
  and stdlib `flate` costs CPU on every batch. The hello `encodings` list
  already reserves a later `deflate` (S7).

| Option | Flow control | Cost |
| :--- | :--- | :--- |
| **F1 (recommended)** | Pipelined requests: up to 4 `cssa.logs.append` requests outstanding, each answered with 0046's compressed dispositions. Partial rejection follows OTLP: named, never retried (S5) | One small response per batch, a few hundred bytes at most |
| F2 | Notifications with credit: the producer sends `cssa.logs.append` as notifications within a byte credit, and the collector grants more with `cssa.logs.credit` and acknowledges cumulative `seq` ranges | Fewer frames, but a second flow-control mechanism in the fleet, and no per-batch error carrier |
| F3 | One request per batch, waiting for each response | Throughput is bounded by round-trip latency |

### Q10c: signaling the sub-server

| Option | Design | Cost |
| :--- | :--- | :--- |
| **G1 (recommended)** | At spawn, for servers configured to forward logs, the gateway sets `MCP_CSSA_ENDPOINT`, `MCP_CSSA_CREDENTIAL` and `MCP_CSSA_LOG_LEVEL` (the initial floor). On the log session, the collector may send `cssa.logs.setLevel {minSeverity}` when MagicTools' configured sub-server level changes. That is a narrow form of the deferred dial (0046 Q3): gateway configuration only, no TTL, an audit event per change | Pulls part of Q3 into v1 |
| G2 | Spawn-time level only, as today | A level change needs a child restart |
| G3 | The full Q3 dial, with TTL and an audited control role | The largest scope; Q3 was deferred |

### Q10d: who can read the fleet logs

| Option | Design | Cost |
| :--- | :--- | :--- |
| **V1 (recommended)** | The dashboard and `analyze_system_logs` see every source, as the file does today (F11). `get_internal_logs` takes an optional `source` filter and defaults to MagicTools' own. Everything is redacted twice | The model can read every sub-server's redacted logs, as it can today |
| V2 | Dashboard only. `analyze_system_logs` and `get_internal_logs` show MagicTools' own logs | Removes the model's fleet log view that exists today |
| V3 | Everything, with no default filter | Larger tool output by default |

## Interactions with existing rulings

- **Q11 (I-JSON integers).** OTLP/JSON encodes 64-bit integers as strings
  (S5). CSSA does not claim OTLP wire compatibility, and an exporter
  converts, so nothing changes.
- **Q9 (CSSA names kept).** OpenTelemetry's token metrics are now per-kind
  counters (S4). A future exporter maps `llm.tokens{direction}` onto them.
  That is recorded for the mapping table and changes nothing now.
- **Q3 (dial deferred).** G1 pulls a narrow part of Q3 into v1, so choosing
  G1 amends Q3.
- **Q10 (earlier ruling).** The owner's new direction replaces it: the
  Badger log sink stays retired (it is never read), and the MCP log bridge
  stays retired (S1 deprecates it). Sub-server logs reach MagicTools over
  CSSA, not over MCP.

## Outcome

The owner chose L1, A1, O1, C1, F1, G3 and V1 on 2026-12-12. A3 was chosen
first, on the uncorrected text of its row, and A1 after the correction. The
rulings are state-table rows in
[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](../decisions/0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md).
G3 brings the full dial of 0046 Q3 into v1.

## Uncertainty

- The OpenTelemetry GenAI and MCP conventions are at status Development and
  may change names.
- The efficiency gain of O1 is argued from the code (F5), not measured. The
  benchmark is a PLAN item.
- Whether any sibling not checked out here emits `token_spend` was not
  checked. The search covered the repositories listed under Sources.
