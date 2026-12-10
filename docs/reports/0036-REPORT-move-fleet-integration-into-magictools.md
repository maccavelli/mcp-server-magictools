---
status: complete
date: 2026-12-10
---
# Feasibility of relocating fleet integration into MagicTools

## Purpose and requested direction

The owner requested an assessment of moving the orchestrator-enabled functionality
out of `mcplib` and into a public MagicTools extension, including logging and
telemetry, standardized JSON contracts and Go types, and explicit activation
through `ORCHESTRATOR_ENABLED: "1"` in a sub-server's `servers.yaml` entry.

The initial candidate name was `/orchext`. After the assessment identified an
existing extraction under `go-mcp-lib/fleet`, the owner clarified the direction:
move that `/fleet` into `mcp-server-magictools/fleet`, then expand, enhance,
optimize and refactor it. This report uses **`/fleet`**, not `/orchext`, for the
requested destination.

This report records source observations, feasibility conclusions, recommendations
and unresolved choices. It authorizes no implementation, dependency change,
source deletion, release or consumer migration. A subsequent MADR and PLAN must
resolve the behavioral and ownership choices before execution.

## Executive assessment

**The relocation is technically feasible.** The existing fleet module already
separates product-specific helpers from the MCP runtime and imports that runtime's
public packages. Moving ownership to MagicTools is consistent with an orchestrator
owning its integrations, provided the dependency direction remains one-way.

It is **not an import-path-only change**:

- MagicTools still uses `mcplib` and the official SDK directly; existing fleet
  helpers use the owned `go-mcp-lib` runtime and protocol types.
- The old and new result-signal carriers differ. MagicTools currently reads the
  old content-block signal, not the metadata signal the newer helper emits.
- The new Recall client does not reproduce the old client's entire convenience
  API or asynchronous save behavior.
- Fleet tests and repository tooling assume their current location beneath the
  `go-mcp-lib` root.
- HFSC uses a logging-notification transport that the owned runtime deliberately
  does not expose through its public logging API.
- No inspected implementation recognizes `ORCHESTRATOR_ENABLED`. Process ownership
  and the requested extension opt-in are different controls.

A public, independently versioned nested module at
`github.com/maccavelli/mcp-server-magictools/fleet` is a viable recommendation,
not an implemented or accepted packaging decision. Logging, diagnostics and
metadata telemetry have a smaller integration surface than HFSC and a complete
fleet-wide runtime migration. No performance or delivery-time estimate was
measured.

## Evidence scope and provenance

### Source snapshots

The source recheck was made on 2026-12-10. These are local checkout identities,
not claims about a deployed service or the contents of every published release.

| Repository | Observed HEAD | Scope used |
| :--- | :--- | :--- |
| `mcp-server-magictools` | `8f52463a3fd8e97434870fff2148820494d40ee3` | Configuration, process environment, registration, signal consumption, logging, telemetry, Recall usage, HFSC, dependencies, release workflow and records |
| `go-mcp-lib` | `277321165932828170c87e7ffd57200efc0145d7` | Core module boundary, fleet packages and tests, migration guide, layout tooling and logging-API exclusion tests |
| `mcplib` | `b4eac5280d785e2be47e057f3ac3ddca04535335` | Root helpers, backplane, diagnostics, logging, signals, HFSC and artifact routing |
| `mcp-server-duckduckgo` | `320409b4ca3bfc69105c369b6f935d79e1f25019` | Existing fleet consumer, logging setup, server middleware installation and dependency declarations |

MagicTools had unrelated source and documentation changes at inspection time.
The HFSC drafts discussed below were untracked working documents. The `mcplib`
canonical-runtime and transfer proposals were also untracked. The `go-mcp-lib`
checkout had no short-status entries at this snapshot. No source mutation was
performed for this investigation, and this report does not attribute concurrent
work to its author.

MagicTools declares **`mcplib v1.4.1`**, not a dependency on the sibling checkout.
The cached `mcplib@v1.4.1` copies of `signal.go`, `hardened.go:178-198` and
`logging.go:132-219` were separately read to confirm the legacy signal and logging
claims below. Other `mcplib` paths refer to the sibling checkout unless explicitly
qualified by version.

### Declared versions and local tags

- MagicTools [go.mod](../../go.mod), lines 1-31: Go `1.27.4`,
  `mcplib v1.4.1`, official MCP SDK `v1.6.1`,
  `go-llmprovider-sdk v1.35.0` and `go-selfupdate-lib v1.26.3`.
- `go-mcp-lib/go.mod`, lines 1-10: Go `1.27.0`, toolchain `go1.27.4`,
  official MCP SDK `v1.8.0`.
- `go-mcp-lib/fleet/go.mod`, lines 1-26: a separate module requiring core
  `v0.1.0`, with a local `replace` of core to `../`.
- `mcp-server-duckduckgo/go.mod`, lines 7-20: imports core `v0.1.0` and
  `go-mcp-lib/fleet v0.1.0`, without a direct `mcplib` requirement in that block.
- Local refs `go-mcp-lib` `v0.1.0` and `fleet/v0.1.0` both resolved to
  `e63626aa61f1096bb3ef1bdbf0bcddc2bc858bcc`. The inspected HEAD is different.
  Current-source findings are not a claim that every API is identical at those
  tags. Remote tag resolution and a fresh external consumer download were not run.

### Investigation limits

Evidence consists of file reads, scoped source searches, Git status/revision/tag
queries, and documentation checks recorded at the end of this report. No Go
suite, race test, benchmark, conformance harness or compiled fixture ran for this
assessment. No built MagicTools binary ran, and no live service was queried,
reconfigured, restarted or signaled.

Sibling sources are cited by repository, relative source path and line range.
Those references are not cross-checkout Markdown links. Line numbers are a
snapshot aid; the symbol and revision identify the more durable reference.

## Findings

### F1 — Fleet is already a separate library module with four helper packages

The existing extraction is not hypothetical. `go-mcp-lib/fleet/go.mod` declares
`github.com/maccavelli/go-mcp-lib/fleet`; the directory contains these packages:

| Package | Existing responsibility and source | Important boundary |
| :--- | :--- | :--- |
| `diagnostics` | `buffer.go:24-97`, `tool.go:67-115`, `input.go:3-17`: bounded redacting buffer, `get_internal_logs`, optional base correlation input | Registers through owned `mcp` types; not a host storage backend |
| `orchestrator` | `orchestrator.go:24-43,75-126`: environment ownership detection, signal DTO, metadata injection and tool-call middleware | Fleet policy composed around the runtime, not a replacement runtime |
| `recall` | `recall.go:74-180,183-190,353-493`: connection options, reconnecting client, generic calls and save mapping | Peer-specific behavior, not generic MCP transport ownership |
| `stdio` | `stdio.go:22-55`: expected-shutdown classification using `errors.Is` | Does not contain the old `StdioPipeline`; framing belongs to core transport |

The core/fleet exclusion is intentional. `go-mcp-lib/fleet/closure_test.go:50-99`
checks that core's dependency closure excludes fleet and that fleet requires core.
`go-mcp-lib/scripts/library_layout.py:14-21,44-57,76-81` also encodes this split.

**Implication:** reuse this extraction as the starting inventory. Do not create a
parallel `/orchext` implementation or retain two independently evolving canonical
fleet helper libraries.

### F2 — There is already a consumer using the newer fleet surface

`mcp-server-duckduckgo/cmd/mcp-server-duckduckgo/serve.go:13-16` imports fleet
`diagnostics`, `orchestrator` and `stdio`, together with core `transport`.
Its server constructor, `internal/mcpserver/server.go:15-29`, builds an owned MCP
server and installs `orchestrator.Middleware()` when `orchestrator.Owned()` is true.
Its logging setup at `serve.go:66-70` creates the diagnostic buffer and a JSON
`slog` handler writing to stderr and the buffer.

**Implication:** the relocation affects an existing consumer, not only a future
MagicTools import. A final consumer inventory must include every importer of the
old module path, its release pin and its local tests. DuckDuckGo is the concrete
consumer verified here; this report does not claim an exhaustive fleet inventory.

### F3 — MagicTools is still on a different runtime and type boundary

MagicTools constructs an official SDK client in
[internal/client/lifecycle.go](../../internal/client/lifecycle.go), lines 269-309.
Its host registration accepts `*mcp.Server` and raw SDK handlers in
[internal/handler/handlers.go](../../internal/handler/handlers.go), lines 193-261.

By contrast, existing fleet registration imports `go-mcp-lib/mcp` and
`go-mcp-lib/protocol`. For example, `fleet/diagnostics/tool.go:84-114` takes an
owned `*mcp.Server`, while `fleet/orchestrator/orchestrator.go:104-125` returns
that runtime's middleware and handles its protocol result types.

**Implication:** a direct replacement of `mcplib.RegisterDiagnosticTool` with
fleet's current `RegisterTool` is not type-compatible with the host as written.
The design must select either scoped host adoption of the owned runtime or an
explicit adapter boundary. A path rename cannot provide that adapter.

The different SDK requirements also need module-selection qualification. Adding
fleet to the host can select a newer upstream SDK through Go's minimum-version
selection. Separating modules isolates their declared graphs and releases; it
does not prevent version unification in a consuming application's build.

### F4 — The requested activation flag is not the current ownership detector

Both `mcplib/orchestrator.go:11-20` and
`go-mcp-lib/fleet/orchestrator/orchestrator.go:24-34` detect the exact value
`MCP_ORCHESTRATOR_OWNED=true`. The newer helper reads it on every call.

MagicTools [internal/client/owner_stamp.go](../../internal/client/owner_stamp.go),
lines 118-143, removes inherited owner/name stamps and writes the managed flag,
server name and optional process-owner stamp for a child. This mechanism is
separate from permission to install an extension.

Scoped searches found no `ORCHESTRATOR_ENABLED` implementation in MagicTools Go
sources, the inspected `mcplib` implementation or `go-mcp-lib/fleet`. Existing
ownership-driven consumers therefore do not implement the requested opt-in.

**Implication:** ownership must remain available to lifecycle code independently
of the new enablement policy. An environment flag is neither authentication nor
proof that a peer supports the extension.

### F5 — servers.yaml can carry the flag, and change detection already includes env

[internal/config/config.go](../../internal/config/config.go), lines 333-353,
places `Env map[string]string` in `ServerConfig` and hashes the complete struct.
Lines 1375-1385 and 1422-1439 decode the YAML `env` mapping and copy it into each
managed server record.

[internal/client/lifecycle.go](../../internal/client/lifecycle.go), lines 698-702,
starts with the parent environment and appends the configured entries.
[internal/config/watcher.go](../../internal/config/watcher.go), lines 278-317,
compares old and new server hashes and calls `OnServerUpdated` on mutation.

The requested configuration shape therefore fits the existing registry:

```yaml
servers:
  - name: example
    command: /path/to/example-server
    args: [serve]
    env:
      ORCHESTRATOR_ENABLED: "1"
```

This is a proposed activation example, not a working new feature. No dedicated
YAML field is necessary merely to transport the string. New interpretation,
validation, environment normalization and peer handling still require code.

The current `inheritedStamps` list does not name the proposed flag. The new policy
must avoid enabling an unconfigured child just because the host inherited
`ORCHESTRATOR_ENABLED=1`. The registry entry should be the host's authority for
that child's extension policy; child-side environment interpretation alone cannot
establish this host-side guarantee.

### F6 — The signal carrier differs between producers and the gateway consumer

Confirmed in `mcplib@v1.4.1/signal.go:14-19,43-53`:

```json
{
  "__orchestrator_signal": {
    "success": true,
    "confidence": 1,
    "intent_context": "example_tool",
    "category": "example_tool"
  }
}
```

This object is encoded into an appended text content block.
`hardened.go:185-197` supplies the ownership check before injection; `InjectSignal`
itself does not implement the ownership check despite its comment.

The newer `go-mcp-lib/fleet/orchestrator/orchestrator.go:27-43,75-93` stores the
same four signal fields in the result's `_meta` under
`io.github.maccavelli/orchestratorSignal`, preserving other metadata members and
leaving content unchanged.

MagicTools
[internal/handler/proxy_postprocess_helpers.go](../../internal/handler/proxy_postprocess_helpers.go),
lines 17-64, parses text content, looks for `__orchestrator_signal`, and updates
stored tool metrics using its `success`. It also aggregates `token_spend` from
those text objects. It has no metadata parameter.
[internal/handler/proxy_service.go](../../internal/handler/proxy_service.go),
lines 421-435, invokes this helper on `res.Content`. A scoped search of MagicTools
Go sources found no `orchestratorSignal` key reader.

**Implication:** the metadata signal emitted by the newer helper does not feed
this existing signal-specific metrics-update path. This is a source-established
contract mismatch, not a measured claim that all metrics from that server are
lost. Other host metrics have independent write sites.

A coordinated migration should select one carrier and verify receiver behavior,
not silently add another payload shape. The accepted schema record also rejects
backward-compatibility engineering and in-payload version fields; see the related
records section.

### F7 — Metadata placement alone does not make telemetry private or exactly-once

[internal/client/manager.go](../../internal/client/manager.go), lines 304-325,
passes the raw result into an asynchronous `FlushProxyCall` before the
higher-level post-processing helper strips the old signal. The goroutine receives
the result pointer; this is not evidence of an immutable snapshot or a fixed
serialization order relative to later mutation.

The host also has response-cache and internal-dispatch paths. The architecture's
[proxy response path](../architecture.md#proxy-response-path) states that cached
raw responses are post-processed again on hits.

**Implication:** any private-data and counting policy needs a defined ingestion
boundary before generic recording, forwarding, rendering and replay. Reprocessing
a cached result should not accidentally count a producer execution again.
Moving the signal to `_meta` does not, by itself, prevent a client receiving it or
a cache/persistence path retaining it. No privacy canary or duplicate-count test
was run in this assessment.

### F8 — Execution-outcome semantics already changed between helper versions

`mcplib@v1.4.1/signal.go:24-40` starts with success and scans for three failure
phrases. It does not inspect `CallToolResult.IsError`.
`go-mcp-lib/fleet/orchestrator/orchestrator.go:49-72` additionally handles nil
results and explicit `isError` before scanning the same phrases.

MagicTools' old signal consumer uses the Boolean `success`; it does not read the
signal's `confidence`, `intent_context` or `category` in that helper.

**Implication:** standardized field names are insufficient. A future contract
must define execution failure, empty business results, confidence meaning,
transport errors, cancellation and panic outcomes. A successful search with no
matches need not be an execution failure. The preferred semantics require a
behavioral decision, not an unchanged copy of either heuristic.

### F9 — Diagnostics are bounded, but are not yet standardized structured results

`go-mcp-lib/fleet/diagnostics/buffer.go:24-50` declares default limits of 2 MiB
retained complete-line bytes, 20,000 retained lines and 64 KiB per line. The buffer
also retains a bounded pending fragment; the complete-line byte limit alone is
not the total live-allocation bound. `snapshot` copies the retained line list and
includes a redacted partial tail (`buffer.go:177-192`).

`fleet/diagnostics/tool.go:18-23,67-114,131-184` provides:

- A default of 25 returned lines and an upper line cap of 1,000.
- A default result-text cap of 256 KiB.
- Optional `session_id` and `max_lines` Go fields, but a manually constructed
  open-object input schema.
- A typed input handler with `Out = any`, text-only output, no declared output
  schema and sentinel strings for empty results.
- Correlation filtering with `strings.Contains`, not equality on a structured
  session field.

**Implication:** relocation does not automatically achieve the requested typed
JSON contract. Diagnostics need an explicit output model and a decision about
preserving a human text view alongside it. Exact filtering needs structured
records or an indexed parsed-field representation. Query correlation must not be
confused with authorization to read another caller's logs.

### F10 — Logging destinations and redaction implementations are not uniform

`mcplib@v1.4.1/logging.go:132-192` creates a local temporary-directory log file,
optionally opens `MCP_LOG_FILE`, includes the supplied buffer, wraps those sinks
in a sanitizing writer and calls `slog.SetDefault`. It honors
`ORCHESTRATOR_LOG_LEVEL` and `ORCHESTRATOR_LOG_FORMAT`. Stderr is a file-open
fallback and a shutdown drop-report destination, not an unconditional member of
the normal writer list.

MagicTools [internal/client/lifecycle.go](../../internal/client/lifecycle.go),
lines 511-516, separately assigns child stderr to a per-server file. Lines
756-778 inject the shared log-file path, configured child log level and, when
the shared pool is enabled, LLM connection details. This code does not gate those
injections on the proposed extension flag.

The newer DuckDuckGo path uses `io.MultiWriter(os.Stderr, logBuffer)` with a JSON
handler (`serve.go:66-70`). Its buffer redactor does not thereby sanitize the
separate stderr writer. The inspected setup does not pass an explicit level
option to that handler.

There are also separate redaction owners:

- MagicTools [internal/redact/redact.go](../../internal/redact/redact.go), lines
  20-23,38-137,139-177, contains a bounded multi-pattern implementation and
  vendor-token, cookie and prefixed-secret handling.
- `go-mcp-lib/fleet/diagnostics/redact.go:11-53` contains a smaller set of regular
  expressions. Its PEM rule matches a header, not a complete private-key body.
- `fleet/diagnostics.BufferOptions.Redact` supports an injected redactor.

**Implication:** keeping a buffer redacted is not proof that every output sink is
redacted. A logging refactor should specify one policy applied before fan-out,
then qualify stderr, local files, diagnostic results, notifications, host storage
and error paths. This report establishes implementation differences; it does not
claim a live credential disclosure or universal regex coverage.

### F11 — Async logging requires lifecycle review, not a wholesale copy

MagicTools [internal/logging/logging.go](../../internal/logging/logging.go), lines
164-233, has its own `AsyncWriter`: a 100 ms send wait, an ordinary `int64` drop
field, and `Close` that closes the channel. The inspected `mcplib/logging.go:18-110`
uses an atomic drop counter, a context-selected send and an idempotent close that
does not close the producer channel.

The implementations differ materially around concurrent writes and shutdown.
Neither a 100 ms queue wait nor an asynchronous worker establishes a hard bound
on shutdown when the underlying writer blocks. No blocked-sink or race experiment
was performed here.

**Implication:** explicit ownership, bounded queue pressure, observable drops,
close idempotence and cancellation/flush guarantees belong in the future API and
tests. A public helper should not change the global logger or start workers merely
because it was imported.

### F12 — Recall is a functional migration, not a renamed client type

MagicTools imports `*mcplib.RecallClient` in its application and handler types.
It uses convenience methods including `SearchStandards`, `GetSession`,
`ListSessionsByFilter`, `ListStandardsCategories` and `CheckApprovalExists` in
addition to generic database calls. Examples are in
[internal/handler/pipeline_tools.go](../../internal/handler/pipeline_tools.go),
lines 408-409 and 478-497, and
[internal/handler/execute_pipeline_compose_helpers.go](../../internal/handler/execute_pipeline_compose_helpers.go),
lines 12-20.

The newer `go-mcp-lib/fleet/recall/recall.go:353-493` exposes generic `Call`,
`Get`, `List`, `Search`, `Metrics` and `Save`. It returns exact result bytes with
classified errors. `Save` waits within the supplied context; it explicitly
replaces the old fire-and-forget telemetry queue. The old sibling client creates
eight buffered worker channels in `mcplib/recall_client.go:24-62`.

**Implication:** audit callers for payload extraction, empty/error behavior,
reconnect lifecycle and latency. Product-specific convenience queries may belong
in host adapters rather than enlarging the public peer client. If asynchronous
saves remain necessary, a bounded host-owned worker needs its own shutdown and
drop/error contract.

### F13 — Shared LLM wire types are duplicated and telemetry vocabulary differs

`mcplib/backplane.go:69-89` defines private request, response and error wire
structs. The request has `prompt`, `max_tokens` and `server_name`; the response
has `text`, `tokens_used`, `model` and `latency_ms`.

MagicTools [internal/llm/pool.go](../../internal/llm/pool.go), lines 45-58,
defines matching request/response members separately. Its audit event uses
`ts` and `tokens_used` (lines 34-42), while
[internal/client/manager.go](../../internal/client/manager.go), lines 44-51,
defines LLM trace entries using `received_at` and `tokens`.

The receiver in [internal/client/lifecycle.go](../../internal/client/lifecycle.go),
lines 292-308 and 813-852, handles a string prefix `HFSC_LLM_TRACE|`, decodes
`LLMTraceEntry`, fills `Server` only when it is empty, stamps receive time and
stores/persists the event.

**Implication:** the shared-backplane client and its wire DTOs are reasonable
fleet expansion candidates; the provider pool, credentials and aggregation stay
with the host. Standardization should define units, event time versus receive
time, token ownership and trusted server attribution. The observed backfill is
not proof that a claimed nonempty server name is bound to the subprocess identity.

### F14 — HFSC cannot be transplanted unchanged onto the owned runtime

The legacy sender in `mcplib/hfsc/dispatch.go:44-47,87-147,178-220` depends on a
session `Log` operation and sends Base64 strings with `HFSC_STREAM` and
`HFSC_FINALIZE` prefixes. MagicTools receives them through the SDK logging callback
at [internal/client/lifecycle.go](../../internal/client/lifecycle.go), lines
292-305. Its interception path is
[internal/handler/proxy_handlers.go](../../internal/handler/proxy_handlers.go),
lines 666-741.

`go-mcp-lib/mcp/binary_delivery_test.go:218-275` explicitly tests for the absence
of public `Log` methods, logging-handler options and legacy reassembly hooks.
This is an intentional API boundary, not just a missing import.

Other transport facts matter independently of relocation:

- The legacy sender uses 3,000-byte decoded chunks and a ten-minute detached
  stream timeout (`mcplib/hfsc/dispatch.go:28-39,141-144`).
- `WithAutoIntercept` marshals the whole output before testing its size, and has
  a 64 MiB ceiling (`dispatch.go:32-35,227-247`); it is not a true streaming
  memory bypass.
- `mcplib/fastpath/fastpath.go:68-81,134-158` has a separate filesystem artifact
  route with a temporary-directory/application-directory allowlist. It is not a
  generic private transfer protocol.

**Implication:** HFSC needs a separately agreed transport boundary and behavioral
qualification. The `/fleet` move does not authorize reopening the core logging
API, copying raw SDK sessions into the owned runtime, or adopting either existing
HFSC proposal by implication.

### F15 — Removing mcplib from MagicTools has a concrete remaining inventory

A scoped import search identified these production import sites:

| MagicTools source | Remaining dependency |
| :--- | :--- |
| [cmd/mcp-server-magictools/main.go](../../cmd/mcp-server-magictools/main.go), lines 75,389,474,1683 | Recall client type/construction, startup and lifecycle uses; `NewStdioPipeline` |
| [internal/handler/handlers.go](../../internal/handler/handlers.go), line 45 | Concrete Recall client field |
| [internal/handler/io_helpers.go](../../internal/handler/io_helpers.go), lines 171-177 | Recall-save helper parameter and call |
| [internal/logging/buffer.go](../../internal/logging/buffer.go), lines 3-6 | `NewLogBuffer` |
| [internal/handler/diagnostic_handlers.go](../../internal/handler/diagnostic_handlers.go), line 22 | `RegisterDiagnosticTool` |
| [internal/client/sync_save_helpers.go](../../internal/client/sync_save_helpers.go), lines 111-129 | `IsOptionalTelemetryField` during required-field promotion |
| [internal/handler/generate_audit_report.go](../../internal/handler/generate_audit_report.go), line 33 | `StringValue` |

[internal/util/io_test.go](../../internal/util/io_test.go) also imports `mcplib`
to test old I/O helpers. The strings naming forbidden provider imports in
[internal/provider/imports_test.go](../../internal/provider/imports_test.go)
are negative-test policy data, not imports of those packages.

The core migration guide, `go-mcp-lib/docs/guides/migrate-from-mcplib.md:8-28`,
confirms that `StringValue`, `SetupStandardLogging`, `IsOptionalTelemetryField`
and `schema.Derive` have no direct replacement in core or fleet. This does not
imply each deserves a new public fleet API; some can remain local helpers.

A separate repository dependency remains in
[.github/workflows/ci.yml](../../.github/workflows/ci.yml), lines 377-395: release
publication calls an `mcplib` reusable workflow pinned to a commit.

**Implication:** define whether the exit criterion means no Go dependency, no
source import, or no repository/service dependency of any kind. A Go-only exit
does not satisfy the last interpretation. Moving fleet does not remove these
references automatically, and this investigation did not resolve the full
transitive module graph.

### F16 — Tests, build tooling and releases also encode the old location

`go-mcp-lib/fleet/closure_test.go:37-46` expects core's `go.mod` in the parent
directory. Lines 88-99 assert the local `replace` is exactly `../`. At the new
location, that parent would be MagicTools, so these assertions would be wrong.

`go-mcp-lib/scripts/library_layout.py:14-21,44-57` admits exactly root,
`cmd/mcpgen` and `fleet` module files. `scripts/gate_common.py:16-29` has a module
inventory including fleet. These checks need ownership-aware changes in the
source repository, not bypasses after deleting a directory.

MagicTools currently has a root-module `make test` invoking `go test ... ./...`
([Makefile](../../Makefile), lines 59-60). A newly nested module would not be
covered by that root package pattern. It needs explicit test, lint, dependency,
release and documentation coverage of its own.

**Implication:** moving the directory is only one part of a two-repository module
and release change. Local replacements must not stand in for a published-module
consumer test. Preserve applicable licensing/attribution when transferring code;
a complete license inventory was not performed for this report.

## Standardized JSON and Go types: assessment criteria

The requested standardization is achievable, but the future decision needs to
state which contracts it owns. The following are recommendations, not frozen API
signatures or a new schema specification.

| Surface | Source-grounded gap | Recommended treatment for decision review |
| :--- | :--- | :--- |
| Diagnostic input/output | Typed input plus handwritten schema; text-only sentinel output in F9 | Concrete query/result types, explicit empty/truncated states and one declared output schema; optional human rendering kept separate |
| Execution signal | Two carriers and different classification behavior in F6/F8 | One metadata key and typed signal semantics; no extra text block and no second legacy reader added without a separate ruling |
| Correlation | Base input, diagnostic substring filter and independent host timestamps | Define request, session, workflow and event identifiers separately; exact field filtering; correlation is not authorization |
| LLM events | `tokens` versus `tokens_used`, `ts` versus `received_at` in F13 | Typed units and timestamp meanings; producer usage distinguished from host accounting |
| Backplane RPC | Separate private client DTOs and host DTOs in F13 | Share fleet-owned wire types and classified errors; keep provider credentials and pool policy internal |
| Error/result encoding | Old Recall string helpers versus newer bytes and errors in F12 | Distinguish transport/protocol failures, tool execution errors, empty results and partial diagnostics; no fabricated success-shaped zero output |
| Schema constraints | Go types alone do not state every enum, bound or object policy | Type-derived schemas with explicit mappings/constraints, registration validation and captured-wire tests |
| Numeric/JSON fidelity | Host SDK `any` values and owned raw protocol values differ | Preserve absent/null/zero distinctions and large numbers where promised; qualify both JSON codec families and actual forwarded wire bytes |
| Contract identity | Existing accepted schema policy avoids payload versions | Use declared schemas and their existing identity/refresh mechanism; decide extension capability negotiation separately |
| Storage representation | Existing mmap and database layouts are host details | Map wire DTOs into host records; do not expose dashboard/mmap/Badger layouts as the public contract |

The existing accepted standard is
[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](../decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md).
It makes each server's Go types authoritative for its tool schemas and the
gateway a consumer of the declared schemas. It does not require importing every
business server's types into MagicTools.

That distinction should survive this work. Sharing fleet-owned telemetry and
backplane types is not the rejected alternative of one global module containing
all business-tool DTOs. MagicTools already stores declared output schemas in
[internal/client/sync_save_helpers.go](../../internal/client/sync_save_helpers.go),
lines 212-214, and includes them in the tool hash in
[internal/client/sync_helpers.go](../../internal/client/sync_helpers.go), lines
21-36. A new fleet module should build on these boundaries rather than replace
dynamic third-party discovery with compile-time imports.

## Candidate ownership and packaging

### Dependency direction

The assessed target direction is:

```text
MagicTools host ----> MagicTools fleet module ----> go-mcp-lib core
Sub-server ---------> MagicTools fleet module
```

The relocated fleet may use core's public MCP/protocol/transport APIs. Core must
not import it. Fleet must not import the MagicTools command, datastore,
supervisor or handler implementations. Host injection through small interfaces
can retain private operational implementations without leaking their concrete
types into the public API.

Generic runtime construction, parsing, framing, schema enforcement and protocol
panic boundaries remain runtime concerns. Peer integrations, diagnostic command
registration, orchestration metadata and backplane clients are fleet concerns.
Host routing, process authority, credentials, quotas, aggregation, persistence,
dashboard sampling and policy enforcement remain host concerns.

### Nested module versus ordinary root package

| Option | Benefit | Cost or risk |
| :--- | :--- | :--- |
| Independent `fleet/go.mod` | Retains today's independent module model; public consumers can select a fleet release separately from the application | Explicit nested-module checks and release tags required; cannot retain the old `replace => ../` assumption |
| Packages beneath the MagicTools root module | Simpler initial module inventory and same repository source release | Public consumers share the application's module release, Go requirement and dependency selection; library and binary API cadence become coupled |

The nested module is the recommended candidate. Go's `internal` visibility rules
are not sufficient isolation: the new fleet import path sits beneath the
MagicTools module prefix, so an architectural import gate is still useful to
prevent accidental coupling to host internals. Separate module identity is not a
substitute for checking the actual import closure.

A conceptual package inventory is existing `diagnostics`, `orchestrator`,
`recall` and `stdio`, with possible `backplane` and telemetry/logging support.
Whether shared DTOs need a distinct `contracts` package, remain beside their
operations or are generated is deliberately not decided here. Small public
packages with exercised consumers are preferable to a speculative umbrella API.

## Opt-in and command-surface choices still requiring a decision

The owner specified the enablement spelling and affirmative value. The following
behavioral questions remain beyond what the code already provides:

| Case | Decision needed | Source reason |
| :--- | :--- | :--- |
| Flag absent or `"0"` | Recommended: no newly installed extension commands or telemetry; ordinary MCP and application-owned standalone logging continue | Current ownership flag enables middleware independently of the proposed flag |
| Flag exactly `"1"` | Which extension features are enabled, and how compatible peer support is established | Existing env transport supplies a string, not a capability protocol |
| Invalid flag value | Reject registry configuration, disable with a diagnostic, or another explicit policy | No current parser or validator exists for this flag |
| Parent flag conflicts with child configuration | Normalize from the explicit registry entry; do not inherit accidental enablement | Environment assembly starts with `os.Environ`; current stamp filter does not include the new flag |
| Managed but opted-out process | Keep process-owner stamp and supervision independent of extension enablement | Owner stamping and detection have existing lifecycle uses |
| Opted-in unsupported/old binary | Define diagnostic and fallback behavior without claiming instrumentation exists | Environment cannot add handlers to an arbitrary executable |
| Shared LLM service unavailable | Extension enablement must not imply available LLM capability or credentials | Current injection follows global pool availability |
| Discovery and direct invocation | Gate both the advertised surface and actual dispatch; preserve `disabled_tools` policy | Hiding a name does not prevent an informed direct call |
| Command location | Decide local leaf diagnostics versus target-scoped host commands, with collision-free names | Host and leaf already both use `get_internal_logs` |
| Administration | Do not infer permission for fleet-wide reload, configuration writes or process control from a leaf opt-in | Those are host-owned capabilities, not passive instrumentation |
| Registry change/reconnect | Specify restart, schema withdrawal/refresh and in-flight behavior | Existing hash watcher supplies a hook, not the new policy |
| Privacy and retention | Define internal fields, authorized readers, caches, history, redaction and expiry | Metadata and diagnostic query IDs alone are not privacy boundaries |

This report does not prescribe an authorization protocol, new listener or global
feature flag. Those choices require explicit review of the existing managed
stdio and HTTP boundaries.

## Existing decisions and overlapping work

| Record | Relationship to this assessment |
| :--- | :--- |
| [0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md](../decisions/0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md) | Superseded historical assessment. Its old statement that fleet replacements/tags were unavailable must not be treated as current evidence; F1 and the local tag observations supersede those factual assumptions for this report |
| [0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md](../decisions/0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md) | Accepted provider ownership boundary; the root MCP/fleet exit is separate and must not undo provider or self-update ownership |
| [0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md](../decisions/0025-MADR-make-observability-truthful-and-wire-or-retire-dead-metrics.md) | Accepted semantics/observability remediation. Library extraction must not silently reintroduce observer pollution, competing token ledgers or retired persistence writers |
| [0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](../decisions/0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md) | Accepted presentation ownership; structured diagnostics must not cause a second rendering or duplicate payload |
| [0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md](../decisions/0031-MADR-refresh-tool-schemas-whenever-a-sub-server-reconnects.md) | Accepted discovery refresh behavior; opt-in surface changes should use the existing refresh boundary |
| [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](../decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md) | Accepted schema/type policy, no in-payload versions or old-shape readers, and a proposal placing presentation vocabulary in the former fleet module; ownership references need reconciliation if fleet moves |
| [0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md](../decisions/0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md) | Proposed working draft, not implemented evidence. It explicitly does not adopt the mcplib private-backplane proposal for its resource-link delivery path |

Sibling records relevant to future review, cited by repository and full filename:

- `go-mcp-lib`: `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`
  owns the existing fleet/adoption vocabulary and runtime relationship.
- `mcplib`: `docs/decisions/0018-MADR-make-mcplib-the-canonical-mcp-sdk-surface.md`
  is a proposed, untracked canonical-runtime design, not the implemented owned
  runtime used by the newer consumer.
- `mcplib`: `docs/decisions/0019-MADR-modernize-hfsc-backplane-transfers.md`
  is a proposed, untracked private transfer design; it is not adopted by this
  report or by naming `/fleet`.
- `mcp-server-duckduckgo`:
  `docs/decisions/0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md`
  is an untracked consumer-side HFSC draft relevant to any transfer expansion.

These records describe different stages and sometimes different proposals.
Current code, accepted decisions and unimplemented drafts must remain distinguishable.

## Feasibility and remaining proof obligations

| Scope | Assessment | Required proof before claiming completion |
| :--- | :--- | :--- |
| Move current fleet ownership/import path | Feasible, with release/tooling work | Both repositories' module/layout checks updated; new published module builds in an external consumer without sibling replacements |
| Standardized logging and diagnostic JSON | Feasible, requires behavioral design | Concrete schemas match wire discovery and output; no sink bypasses chosen redaction; limits and partial-line behavior are tested |
| Unified result metadata telemetry | Feasible, receiver integration required | One signal contract reaches metrics once through proxy, inline, namespaced and internal paths; no content pollution or private-field forwarding |
| Explicit per-server opt-in | Feasible, not implemented today | Configuration matrix, inherited-env isolation, unsupported peer, direct dispatch and discovery refresh tests |
| Shared-backplane client/contracts | Feasible, expansion beyond current four packages | Client/server wire compatibility, credential/capability gating, deadlines, cancellation and token accounting |
| Replace MagicTools' remaining mcplib Go imports | Feasible, not completed by relocation | Recall behavior mapping, stdio/runtime decision, helper/test replacement and full dependency-closure check |
| Remove every repository dependency on mcplib | Additional scope | Reusable release workflow replacement plus source/build/dependency audit |
| Move legacy HFSC unchanged onto owned runtime | Not supported by current public logging API | An accepted transport/API decision and real sender/receiver integration, independent of this move |
| Remove mcplib across every sub-server | Feasible as coordinated follow-up work | Exhaustive importer inventory, per-consumer changes and released versions; YAML alone is insufficient |
| Performance improvement | Unmeasured | Comparable workloads, CPU/allocations/peak and retained memory, queue loss, latency and shutdown measurements |

Useful acceptance experiments for a future PLAN include deliberately broken
fixtures, not just successful smoke tests:

- Enable an unconfigured child through inherited env and require the isolation
  test to catch it.
- Return a valid business result with a metadata signal, then remove host signal
  consumption and require the metrics assertion to fail.
- Replay a cached response and verify it does not manufacture another execution.
- Plant unique secret and correlation canaries in stderr, partial writes,
  diagnostic output, persistence, caches and error paths; verify both correct
  redaction/isolation and that a deliberate bypass is caught.
- Corrupt a declared schema/result pair and verify rejection or the already
  accepted gateway violation behavior at the correct boundary.
- Exercise a blocked log sink, saturated queue, repeated close and cancellation;
  verify bounded behavior and visible loss without deadlock or send/close panic.
- Build against the new public module from outside both repositories with local
  replacements disabled; inspect the selected SDK and absence of `mcplib` where
  that is the agreed exit criterion.
- If HFSC joins a later scope, prove byte integrity, size/concurrency limits,
  idempotence, cleanup, resource-link behavior and privacy through actual owned
  entry points on supported operating systems.

No tests in this list were executed for the assessment. They identify the evidence
needed to turn source-level feasibility into verified implementation claims.

## Validation record and handoff

The report and its index entry are the only intended edits for this request.
Existing source changes and the HFSC draft records are outside this report's
change scope. No files were staged or committed.

Source checks performed:

- Read the implementation symbols and module declarations cited above.
- Queried the four repository HEADs and short status, and the two local
  `go-mcp-lib` release refs.
- Confirmed legacy signal injection and logging destinations against the cached
  `mcplib v1.4.1` source, separately from the sibling checkout.
- Searched MagicTools Go sources for actual `mcplib` references and for the new
  opt-in/metadata spellings; distinguished imports from negative-test strings.
- Rechecked the report number using `python3 scripts/check_records.py --next`;
  it returned `0036` before authoring.

Documentation checks on 2026-12-10:

| Check | Result | Scope |
| :--- | :--- | :--- |
| `make check-records` | Exit 0 | Repository record naming, placement, statuses and documentation links |
| `make markdownlint` | Exit 0; 100 Markdown files linted, zero issues | Repository Markdown, including this report and the index |
| `git diff --check` | Exit 0 | Tracked working-tree diff; the new report is also covered by the documentation checks above |

The two Make checks ran through the local heavy-run queue. These are documentation
checks, not product qualification. No Go build, runtime test, benchmark, remote
release verification or live-service action is claimed.
