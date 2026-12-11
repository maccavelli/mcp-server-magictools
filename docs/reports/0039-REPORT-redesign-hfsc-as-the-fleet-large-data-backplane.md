---
status: complete
date: 2026-12-11
---

# Redesign HFSC as the fleet large-data backplane

## Purpose, scope, and authority

The owner requested a ground-up HFSC assessment: ingest, route, save, and send
large binary and nonbinary objects between sub-servers and MagicTools, including
sub-server-to-sub-server delivery. The first adopter is DuckDuckGo's proposed
`fetch_image`. Bytes should remain outside the initial agent session; the agent
receives a standard resource link and can explicitly request an image export.
The public library belongs in the proposed MagicTools `/fleet` extensions surface,
alongside CSSA. Legacy artifact conventions and Antigravity/Gemini-specific
behavior must not define the replacement.

This report expands the idempotency investigation recorded in
[0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md](../decisions/0034-MADR-make-hfsc-idempotent-and-return-a-resource-link.md)
and its proposed successor
[0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md](../decisions/0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md).
Those files are decision drafts, not an existing HFSC REPORT. Their historical
rationale and status are unchanged. This companion assessment is the requested
expanded report; its recommendations require a reviewed amendment to that same
HFSC decision topic and an approved PLAN before implementation.

This report changes no product behavior, dependency, service, sibling repository,
or existing decision. All APIs, schemas, limits, and performance targets below
are **proposals**, not implemented features or measured guarantees.

Related boundaries:

- [0036-REPORT-move-fleet-integration-into-magictools.md](0036-REPORT-move-fleet-integration-into-magictools.md)
  assesses the library relocation and runtime adapters.
- [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md)
  assigns logging, metrics, traces, and dashboard state to CSSA. HFSC emits small
  operational signals to CSSA; it never uses CSSA rings as object storage.
- [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](../decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md)
  governs declared business schemas. HFSC transport DTOs and reference DTOs must
  complement those schemas, not replace a tool's declared output with ad hoc text.

## Executive assessment

**Keep the purpose; replace the protocol and engine.** The useful existing ideas
are streaming readers, incremental SHA-256, private staging, and returning a small
reference. The present code is not a general high-throughput transport and cannot
be made one simply by increasing `ReadSize`.

Recommended shape:

1. A runtime-independent `/fleet/hfsc` engine with typed Go contracts, published
   JSON Schema 2020-12 artifacts, strict behavioral validation, source/sink
   adapters, and a cancellation-aware API.
2. Dedicated local byte-stream IPC: Unix-domain sockets on Unix and byte-mode
   named pipes on Windows. Use schema-conformant JSON-RPC 2.0 bodies and bounded
   length framing. Keep data off MCP stdio, MCP log notifications, and CSSA's
   telemetry connection. Sharing low-level code does not require sharing queues.
3. Larger **bounded** frames: initially negotiate 256 KiB or 1 MiB decoded parts,
   with a 2 MiB encoded-body ceiling for the 1 MiB profile. Use up to four
   outstanding parts per transfer, ordered append at the receiver, and explicit
   credit limits. Benchmark before fixing a default.
4. An immutable content store with atomic publication, separate transfer and
   publication identities, quota reservations, retained terminal outcomes, and
   explicit accepted-versus-persisted offsets. No link before verified commit.
5. MagicTools is the policy broker. Route object references to authorized sinks;
   move bytes only when a destination needs a copy. Avoid arbitrary peer routing
   and producer-selected filesystem paths.
6. DuckDuckGo streams the original HTTP entity into HFSC, then returns a typed
   MCP `ResourceLink`. A separate bounded `hfsc_export` tool can return an
   `ImageContent` block when the agent explicitly asks. Saving, reading, and
   loading into model context are three distinct actions.

JSON-RPC has no native binary type. Larger frames reduce per-message overhead;
they **do not remove base64 expansion**. A future binary data-lane extension would
be a separately negotiated transport profile, not something to call pure JSON-RPC.
No throughput improvement, zero-copy property, or exactly-once network delivery
has been demonstrated by this assessment.

## Evidence and limits

### Source provenance

Inspection was performed across these local checkouts. Working documents are
identified separately from committed source; this is not an audit of deployed
binaries.

| Repository | Observed HEAD | Evidence used |
| :--- | :--- | :--- |
| `mcp-server-magictools` | `c7492a928b6344c3ae18cc040cc1effdc67f9c4c` | Receiver, local sender copy, proxy, resource handler, audit fan-out, transport, dependencies, existing records |
| `mcp-server-duckduckgo` | `320409b4ca3bfc69105c369b6f935d79e1f25019` | HTTP client, URL checks, fetch/search handlers, fleet use; untracked image decision drafts read as working proposals |
| `go-mcp-lib` | `277321165932828170c87e7ffd57200efc0145d7` | Owned session API, resource/image protocol types, existing nested fleet module |
| `mcplib` | `b4eac5280d785e2be47e057f3ac3ddca04535335` | Sender and uncommitted HFSC/artifact modernization drafts, read as proposals rather than release behavior |
| Root dependency | `mcplib@v1.4.1` | Cached `hfsc/dispatch.go` separately read; matches the inspected sibling sender's relevant timeout, abort, and whole-output marshalling behavior |

The MagicTools worktree already contained edits to `docs/README.md` and report
0038. DuckDuckGo already contained an edited index and untracked decision drafts
0017/0018. This task preserves those changes. Sibling paths below are citations
by repository, path, and symbol, not links into another checkout.

Source reads and scoped searches support the findings. No Go tests, race tests,
fuzzers, benchmarks, image fetch implementation, filesystem crash experiment,
or harness compatibility test ran. No built MagicTools binary ran. The live MCP
service was used only through `align_tools(full_schema=true)` and `call_proxy`
for web research; no lifecycle or configuration tools were called.

### Web research and applicable prior art

Research used `ddg-search:search_web` with fetched content where available.
A fetched page labelled `ok` is not automatically complete evidence: some sources
returned only navigation or a feedback footer. The table distinguishes that.

| Source | Evidence retrieved | Applicable lesson, not a dependency recommendation |
| :--- | :--- | :--- |
| [JSON-RPC 2.0 specification](https://www.jsonrpc.org/specification) | Full specification text | Transport agnostic; requests correlate by ID; notifications cannot confirm success; batches may execute out of order; no binary scalar or built-in stream/flow-control semantics |
| [tus resumable uploads](https://tus.io/protocols/resumable-upload) | Core offset/conflict/creation rules and start of expiration text; later content truncated | Receiver-authoritative offsets, explicit size limits, resumable allocation identity, rejection without mutation on offset conflict; checksum/termination details need full-spec qualification before copying semantics |
| [OCI Distribution specification](https://github.com/opencontainers/distribution-spec/blob/main/spec.md) | Definitions, resumable push/pull use cases, digest verification, concurrent deduplication, pull/range and initial upload sections; later text truncated | Separate upload identity from content digest; immutable bytes plus descriptors; simultaneous matching uploads can converge to one stored copy without pretending transfer bytes were never sent |
| [Bazel Remote APIs](https://github.com/bazelbuild/remote-apis) | Repository overview; large proto page was navigation rather than full source | Content-addressed inputs and URI-to-digest mapping avoid repeating large transfers; do not adopt a build-execution stack to obtain those ideas |
| [Google ByteStream API](https://developers.google.com/my-business/reference/rpc/google.bytestream) | Read/write overview, explicit finish, offsets, query-status explanation | Query receiver progress after interruption; bytes sent are not necessarily bytes committed. The generic [proto rendering](https://protodoc.io/googleapis/googleapis/google.bytestream) supplied fuller query/read definitions, but is secondary evidence |
| [MCP resources, 2025-06-18](https://modelcontextprotocol.io/specification/2025-06-18/server/resources) | Full resource/read and binary-content sections | URI-addressed resources, `blob` for binary, application-controlled context inclusion; no standard range parameter on a resource read |
| [MCP tools, 2025-06-18](https://modelcontextprotocol.io/specification/2025-06-18/server/tools) | Resource-link, image, structured-result, and error sections | Initial resource link and subsequent `ImageContent` export are different standard representations; a returned link need not appear in `resources/list` |
| [JSON Schema non-JSON data](https://json-schema.org/understanding-json-schema/reference/non_json_data) | Full relevant reference | `contentEncoding` describes base64; validators are not required to verify or decode it. Runtime byte checks are mandatory |
| [OWASP SSRF prevention](https://cheatsheetseries.owasp.org/cheatsheets/Server_Side_Request_Forgery_Prevention_Cheat_Sheet.html) | Connection-time destination validation and redirect/DNS guidance; later text truncated | Validate the actual dial target and every redirect; scheme validation is not SSRF protection |
| [OWASP file upload](https://cheatsheetseries.owasp.org/cheatsheets/File_Upload_Cheat_Sheet.html) | Full relevant guidance | Never trust MIME or filenames alone; generated storage names, access control, size bounds, retrieval limits, parser isolation, and decompression limits |
| [HTTP/2, RFC 9113](https://www.rfc-editor.org/rfc/rfc9113.html) | DATA, flow-control applicability, settings, and reset sections; not the full RFC | Bounded streams need flow control and cancellation. HFSC JSON frames are not HTTP/2 frames; do not claim HTTP/2 multiplexing properties |
| [S3 integrity documentation](https://docs.aws.amazon.com/AmazonS3/latest/userguide/checking-object-integrity-upload.html) | Search snippets only; fetched page was a footer | Multipart integrity and explicit finalization are useful comparisons, but this report does not rely on unretrieved AWS details as normative rules |
| [LSP base protocol](https://microsoft.github.io/language-server-protocol/specifications/lsp/3.18/specification/) | Navigation only, plus a secondary issue illustrating byte/character confusion | A comparison candidate for length framing, not verified normative evidence. The proposed four-byte HFSC prefix below is our own profile, not LSP compatibility |

The cited MCP snapshot is a stable illustration of resource/image semantics, not
an instruction to downgrade the owned runtime's `2026-07-28` types. Exact protocol
versions and selected SDK behavior must be tested together. Search also returned
a nonofficial MCP mirror; it is not used as normative evidence.

## Current-state findings

### F1 — A logging tunnel, not a large-data backplane

[internal/client/lifecycle.go](../../internal/client/lifecycle.go),
`LoggingMessageHandler` around lines 293-303, routes `HFSC_STREAM|` and
`HFSC_FINALIZE|` log strings to `handleHFSCChunk`, lines 785-807. The parser in
[internal/hfsc/registry.go](../../internal/hfsc/registry.go), lines 211-234, splits
five pipe-delimited fields. JSON-RPC is only the surrounding MCP notification;
there is no typed transfer request/response protocol, admission handshake,
receiver acknowledgment, route authorization, or negotiated limit.

The server name is available to `handleHFSCChunk`, but `AccumulateChunk` and
`FinalizeStream` receive only the session ID. The stored `ServerName` is not
checked on those mutations. A random session ID is not a producer authorization
boundary. This is an integrity/authorization gap by inspection, not a reproduced
cross-server exploit.

### F2 — Registration races the first byte

The sender starts an asynchronous stream before returning the manifest. The
receiver registers only when the proxy sees `Meta.hfsc_stream` in
[internal/handler/proxy_handlers.go](../../internal/handler/proxy_handlers.go),
`interceptTier2HFSC`, lines 666-719. A chunk can arrive before registration and
be rejected as unknown. A proper `begin` acknowledgment must precede data.

`Register` itself uses `Load`, creates a predictable session-derived file, then
`Store`; those operations are not one atomic allocation. Concurrent duplicate
registration can allocate twice and overwrite state. The replacement needs
serialized idempotent allocation and exclusive staging creation.

### F3 — Replays, terminal failures, and storage are incomplete

`AccumulateChunk`, lines 99-135, ignores the index for sequencing, allocates a
base64 decode, writes it, hashes it, and increments a count. Identical replay is
an append. There is no decoded-byte quota or per-frame bound in this function.

`FinalizeStream`, lines 142-197, deletes the session before validating it. It
closes the file, compares count/hash, renames, and closes the completion channel
only on success. A failure loses queryable state and leaves the proxy waiting
until its timeout. Duplicate commit cannot return the previous result.

Storage naming sanitizes the filename using `filepath.Base`, but not the session
ID used in the path. `os.Create` is not exclusive and follows an existing link.
Untrusted identifiers must never become paths. Directory mode is `0750`; file
mode comes from `os.Create` and umask rather than explicit `0600`.

There is no `Sync`/journal/durable receipt protocol. Rename is publication, not
proof of power-loss durability. The `.part` sweep, lines 254-277, does not consult
active transfer ownership and does not expire finalized files. Scoped Go-source
search found `StartCleanupSweep` called in its test, not production wiring. Thus
"the sweep remains" in the older draft is not evidence of a running reaper.

### F4 — Two sender copies disagree, and abort is not understood

MagicTools' [internal/util/hfsc/dispatch.go](../../internal/util/hfsc/dispatch.go)
contains a legacy local copy. Scoped Go-source search found its declarations and
tests but no production importer/call site in this repository. It uses 3,000-byte
reads, an unbounded standalone `ReadAll`, detached cancellation without a new
deadline, and a predictable fallback ID on entropy failure. Most seriously, a
non-EOF source read error breaks the loop and **finalizes the truncated prefix**.
This is a source finding in that copy, not proof that the active service invokes it.

The pinned `mcplib@v1.4.1/hfsc/dispatch.go` instead has a ten-minute detached timeout,
fail-closed ID generation, a 16 MiB standalone cap, and an `HFSC_ABORT` sender on
read failure. The MagicTools parser accepts neither that four-field abort nor its
operation. Therefore even the improved sender's abort does not wake the waiter.
A deadline around a bare `io.Reader` also cannot interrupt its blocked `Read`.

`WithAutoIntercept` first marshals the whole output, then checks its 64 MiB
ceiling. The ceiling is not a pre-allocation bound. Neither sender should be the
new image API. Use cancellable streams and an explicit terminal result.

### F5 — The initial result is a host-local path

`interceptTier2HFSC`, lines 721-740, reconstructs a path and returns a Markdown
`file://` link plus `artifact_path`. The result is not a typed resource link.
[internal/handler/resource_handlers.go](../../internal/handler/resource_handlers.go)
only serves `mcp://magictools/raw/{id}` as `Text: string(data)` from the raw-output
store. That is not binary-safe image delivery or an HFSC object reader.

An image must use a binary content representation. Converting arbitrary image
bytes to text is not lossless JSON transport; invalid UTF-8 can be replaced.
The replacement needs an object store and explicit binary resource/image adapters.

### F6 — The 24,000-byte cap is not a general frame cap

Earlier drafts describe the proxy as refusing a result above 24,000 bytes.
Current [internal/handler/proxy_postprocess_helpers.go](../../internal/handler/proxy_postprocess_helpers.go),
`applyResponseByteCap`, lines 185-200, truncates **individual TextContent blocks**;
`measureResponseSize` in `proxy_handlers.go:548-562` counts text and structured
content, not every binary/image block. Presentation-owned structured results have
an additional large-output path in `proxy_service.go`.

Consequences: 24,000 is a presentation threshold, not proof of a universal
encoded-frame bound; it cannot safely choose the image tier. The export path
must independently validate the entire encoded result, including image base64,
resource links, metadata, and structured content. Never truncate image base64 or
silently replace a schema-declared result with generic text.

### F7 — CSSA currently receives large tool bodies too

`interceptTier1Native`, `proxy_handlers.go:587-655`, writes large structured/text
results into `GlobalRingBuffer`, then replaces them with prose that has no
resolvable object URI. It can even replace a body when the ring is unavailable.
This is neither durable object storage nor a usable reference contract.

The HFSC redesign must remove this bulk-payload route into CSSA after a qualified
object-reference replacement exists. Do not preserve it under a new package name.
Logging and transfer statistics remain CSSA signals; large business content does not.

### F8 — Antigravity audit fan-out is separate but real

[internal/handler/audit_report_helpers.go](../../internal/handler/audit_report_helpers.go),
`auditFanoutArtifact`, lines 232-246, writes a walkthrough and proprietary metadata
under the user's `.gemini/antigravity/brain` tree. `generate_audit_report.go:75`
launches it asynchronously. HFSC does not call that helper.

The requested removal should inventory and retire that automatic harness-specific
fan-out as well as HFSC's artifact terminology and metadata. Preserve the ability
to generate an audit report through an ordinary caller-visible result/reference;
do not delete audit reporting itself. Gemini LLM provider support and client config
discovery are separate product features, not HFSC code merely because their names
match. Their removal is not implied by this transport redesign.

### F9 — DuckDuckGo image fetch is a proposed consumer, not an emitter

In `mcp-server-duckduckgo`:

- `internal/engine/image.go` searches images and retains an original `ImageURL`
  distinct from the thumbnail. It does not fetch the full binary.
- `internal/engine/fetch.go:81-187` is a text-fetch pipeline: a fifteen-second
  context, HTML-oriented Accept header, text extraction, binary metadata only,
  and a 10 MiB read limit. It must not be reused to fetch an original image.
- `internal/engine/client.go:60-78` also sets `http.Client.Timeout` to
  `config.DefaultTimeout`, fifteen seconds. Merely giving `fetch_image` a
  six-minute context will still leave the client timing out at fifteen seconds.
- `internal/util/schema.go:69-80` validates scheme and host only. The inspected
  client has no custom destination-checking dialer or redirect validator.
  Calling it "hardened" does not establish SSRF protection for arbitrary images.
- Scoped Go-source search found no `fetch_image` or `HFSC_STREAM` emitter.
  `internal/mcpserver/server.go` already imports fleet middleware through the
  owned runtime, making DuckDuckGo a suitable first consumer.

Its working `0018-MADR-add-fetch-image-and-emit-hfsc-only-when-orchestrated.md`
contains a dated withdrawal of logging emission, but older paragraphs still ask
for that emission and say the tool is blocked on a forbidden logging method.
That record needs a coherent amendment before implementation, not selective
reading of whichever paragraph fits the desired code.

## Assessment of the idempotency and modernization drafts

### What the MagicTools draft gets right

`0035-MADR-refactor-hfsc-for-idempotent-large-content-delivery.md` correctly identifies
append-on-replay, lost finalize results, base64 overhead, whole-output marshalling,
unequal timeouts, absent binary resource delivery, missing completed-object expiry,
and the lack of any portable harness scratch directory. It correctly distinguishes
IPC cost from initial transcript cost and warns against recompressing image formats.

### What must be amended, not silently inherited

| Existing proposal or claim | Assessment and proposed correction |
| :--- | :--- |
| Keep log notifications, only raise parts to 256 KiB | Insufficient for the new requirement. Replace the carrier and transfer state machine; no new owned-runtime logging sender |
| Same digest means no second transfer | It can prevent a second stored copy. Avoiding transfer also needs a trusted digest known before upload, or an authorized validated URL cache; a streaming HTTP body normally reveals its hash only at EOF |
| 24,000 bytes determines ordinary versus HFSC delivery | Wrong boundary for binary frames; see F6. Use explicit tool policy and full encoded-result budgets |
| At most 10 MiB is a safe single resource read | A 10 MiB object still produces about 14 million base64 characters. Session/client budgets, not a historical size tier, govern reads |
| SHA-256 is the idempotency key for everything | Separate allocation idempotency, per-part replay, terminal commit retry, content deduplication, and publication/access identity |
| Temp path and one-hour expiry | Valid candidate policy, not sufficient storage design. Add private ownership, quotas, reader leases, recovery, ledger retention, and explicit durability limitations |
| Same six-minute timeout | Necessary but incomplete. Include HTTP client timeout, source idle timeout, write deadline, proxy cancellation, cleanup, and reconciliation horizon |
| `auditFanoutArtifact` remains untouched | The latest request explicitly seeks removal of harness-specific functionality. Include a targeted retirement proposal without confusing it with the HFSC receiver |
| Same image always gets same link | Retain that within an authorized publication lifetime; expiry/revocation and independent access scopes must not be defeated by global digest knowledge |
| Bodies at or under 24,000 bytes bypass HFSC | Conflicts with predictable link-only orchestrated `fetch_image`. Recommend all orchestrated image fetches use a reference; leave other small tool results inline |

### Valuable material in the sibling mcplib proposal

`mcplib/docs/decisions/0019-MADR-modernize-hfsc-backplane-transfers.md` is a richer
working proposal than a simple chunk-size change. It specifies source/sink
adapters, receiver offsets, allocation keys, terminal reconciliation, three active
transfers, 50,000,000 decoded bytes, reservation accounting, a bounded reaper,
privacy canaries, and crash-publication tests. These are useful design inputs.

Do not adopt its packaging or carrier by citation: it places ownership in mcplib,
uses custom methods on shared managed MCP stdio, and excludes outward resource
publication and consumer migration. The current owner request instead locates
ownership in MagicTools fleet, includes DuckDuckGo, and requires agent references
and export. This report recommends dedicated IPC, compared below.

That sibling record also reports old SDK resource-cache retention experiments and
explicitly limits their evidence: in-process fixtures, post-GC rather than peak
memory, incomplete envelopes, and no real broker/sink qualification. Those figures
are **reported prior work, not reproduced results here**. Check the actually
selected stable SDK and long-lived client behavior before enabling resource reads;
neither a custom HFSC channel nor a bounded part magically fixes an MCP client's
retention cache.

## Requirements and non-goals

| ID | Required property |
| :--- | :--- |
| R1 | Exact bytes for binary, UTF-8 text, JSON, and other application media; no object-size-proportional heap requirement |
| R2 | Dedicated schema-conformant JSON-RPC 2.0 transfer API; no MCP logging or accidental ordinary tool-result carrier |
| R3 | Ingest, stored read, route/grant, replication, save/export, and explicit model-image export have separate contracts |
| R4 | Successful commit proves counted length and SHA-256; transport loss cannot be interpreted as successful completion |
| R5 | Retry-safe begin/write/commit/abort within a documented retention horizon; changed replay is rejected without mutation |
| R6 | Enrolled source and destination identity, operation grant, access scope, and connection generation checked independently of handles/digests |
| R7 | Bounded frames, in-flight bytes, CPU work, disk reservation, object count, read amplification, and cleanup backlog |
| R8 | Link-only initial orchestrated image result; no `file://`, absolute host path, or proprietary artifact metadata |
| R9 | Local standalone library use is possible without a gateway; network listener/export activation is explicit |
| R10 | No import side effects; explicit start/close, cancellable I/O, deterministic terminal signaling, native Windows qualification |
| R11 | Ordinary logs and telemetry use CSSA; HFSC body data never enters CSSA rings, logs, diagnostic caches, or proxy history |
| R12 | Common released fixtures qualify MagicTools and DuckDuckGo against one schema version before rollout |

Not first-release goals: WAN federation, arbitrary peer-to-peer mesh, general
filesystem access, archive extraction, global distributed quotas, durable message
queues, a renderer inside the transport, or a claim of exactly-once delivery.
A high-throughput path is not an excuse for unbounded frames or blind trust.

## Architecture and ownership

### Library surface

Proposed nested module: `github.com/maccavelli/mcp-server-magictools/fleet`, as
assessed in report 0036. This is a destination proposal, not an existing path.

```text
fleet/
  wire/                     shared JSON-RPC envelope checks and bounded codecs
  ipc/                      Unix sockets / Windows pipes; enrollment hooks
  cssa/                     separate telemetry engine, queues, and connection
  hfsc/
    protocol/               Go DTOs, generated schemas, versioned method catalog
    client/                 begin/write/status/commit and bounded read adapters
    engine/                 transfer lifecycle, quotas, hash and receipt handling
    store/                  private filesystem adapter and recovery journal
    routing/                interfaces for route grants; no global route authority
    testkit/                fake clock, faulting storage/I/O, wire/replay fixtures
  adapters/
    ownedmcp/               ResourceLink/ImageContent/tools for go-mcp-lib
    sdkmcp/                 narrow MagicTools host adapter while runtimes differ
```

The core engine must not import MagicTools `internal/*`, its Badger/Bleve store,
mcplib, or an MCP runtime. Adapters translate into owned or SDK protocol types.
The relocated fleet module may still require the owned runtime for adapter
packages; independence describes the engine dependency closure, not an assertion
that every package has no dependencies.

Proposed application API, shown as interface sketch rather than compilable source:

```go
Ingest(ctx context.Context, source io.ReadCloser, meta IngestSpec) (Receipt, error)
Open(ctx context.Context, ref ObjectRef, policy ReadPolicy) (io.ReadCloser, Descriptor, error)
Route(ctx context.Context, ref ObjectRef, route RouteAlias) (RouteReceipt, error)
Export(ctx context.Context, ref ObjectRef, policy ExportPolicy) (ExportResult, error)
Close(ctx context.Context) error
```

`Ingest` owns and closes its source on success, failure, and cancellation; source
adapters must guarantee that close/cancel unblocks a pending read. A bare reader
without that contract is not a supported cancellable adapter. Lower-level upload
objects may expose `Write`, `Commit`, and `Abort`, but `Close` alone never commits.
`Open` returns a read lease the caller must close; the engine also enforces its
maximum lifetime. `ExportResult` is runtime-independent prepared content or a
local export receipt, not an SDK type. Concurrent close is idempotent and joins
owned workers under the caller's deadline.

Schema generation should use the repository's chosen Go-type-driven approach,
with explicit field constraints and a frozen generated contract. Choose one
source of truth: typed Go DTOs plus declared constraints generate schema artifacts
and fixtures; do not hand-maintain a second contradictory schema. Generated
output, stable schema IDs, and semantic behavior are reviewed together.
`go-winio` is a root dependency today, not permission to add it to the nested
module without naming it in the implementation MADR.

### Separate control, data, and telemetry lanes

```text
agent / host -- ordinary MCP call --> DuckDuckGo fetch_image
                                        |
                            bounded HTTP entity reader
                                        |
                           fleet HFSC client (enrolled)
                                        |
                  local dedicated HFSC control + data lanes
                                        |
                   MagicTools HFSC engine -- private object store
                         |          |
                route/grant         +--> authorized MCP ResourceLink
                         |                         |
                  authorized sink          explicit read / hfsc_export
                         |
                  sink's own store

all components -- bounded summaries only --> CSSA logs / metrics / spans
```

Use a low-volume control connection and a separately authenticated data
connection per enrolled producer initially. Both use the same HFSC JSON-RPC
profile. Bind data to a one-use lane ticket issued by the control handshake;
no transfer secret is exposed as tool output. Control messages such as cancel,
status, and quota responses must not wait behind multi-megabyte data writes.

CSSA can reuse IPC/authentication/framing primitives where contracts match, but
it has a separate endpoint/connection and capacity. A CSSA outage must not make
HFSC integrity fail; an HFSC transfer must not delay telemetry heartbeats.

Unix endpoints belong in an owner-private runtime directory, not a shared fixed
`/tmp/magictools.sock`. Windows uses byte-mode named pipes with current-user SID
ACLs, local-only policy, and unique broker-generation names. Existing
[internal/ipc/ipc_unix.go](../../internal/ipc/ipc_unix.go) and
[internal/ipc/ipc_windows.go](../../internal/ipc/ipc_windows.go) are patterns to
review, not a ready-made HFSC endpoint. Do not reuse the running primary endpoint,
its stale-file cleanup, or its lifecycle commands for this feature.

### Binding an upload to the actual MCP invocation

An enrolled producer identity is not the identity of the agent allowed to read
its output. Before dispatching an eligible `fetch_image`, the broker creates a
short-lived invocation grant bound to the configured producer generation, outer
caller/access scope, operation key, permitted MIME/byte policy, and admission
lease. It conveys that grant through a reserved namespaced **params-level** MCP
`_meta` field, not a business argument or a caller-supplied `session_id`.
The fleet adapter extracts it into trusted per-call context and presents it to
`hfsc.begin`; it cannot change the publication audience.

This is a required cross-runtime integration seam. Current
`internal/client/manager.go:256-265,302-309` strips reserved `_meta` from business
arguments and sends name/arguments; it does not implement this HFSC grant path.
The replacement must preserve that argument stripping while adding controlled
params metadata via the selected runtime's supported public API. Grant bodies
must be suppressed before raw MCP-frame diagnostics too; a separate data lane
alone does not protect the small control secret carried by the tool request.

Public connections need a real access principal: an authenticated HTTP identity,
or an explicitly configured local stdio trust scope. Neither a user-provided
session string nor an advertised server name is authentication. If the current
public entry point cannot establish the required scope, reject restricted
publication rather than issuing a globally readable link. Invocation admission
reserves a slot and byte ceiling before HTTP fetch, then `begin` consumes the
same reservation once media metadata is known; expiry/fetch failure releases it.
This is one reservation, not two jobs. Never wait for a fresh upload slot while
holding all slots in pre-fetch leases.

### Carrier alternatives

| Carrier | Advantages | Costs and recommendation |
| :--- | :--- | :--- |
| Dedicated Unix socket / Windows pipe, JSON-RPC bodies | Runtime independent; independent limits and queues; native same-host authentication facilities; avoids shared MCP stdout and raw-frame taps | New endpoint enrollment/lifecycle. Recommended for the requested fleet redesign |
| Custom JSON-RPC/MCP methods over existing stdio | Existing subprocess link and generation; sibling proposal has substantial thought | Shared framing, logging, body capture, head-of-line blocking, runtime extension APIs, and general-frame limits. Viable comparison fixture, not default |
| HTTP JSON-RPC on authenticated loopback | Familiar tooling and response framing; useful when native IPC unavailable | Listener exposure, authentication, origin/proxy policy; not an automatic fallback. Require explicit enablement |
| JSON-RPC control plus raw binary HTTP/stream lane | Avoids base64 on data path; established range/stream behavior | No longer all payloads in JSON-RPC; additional protocol/security surface. Future opt-in only, requiring an explicit owner ruling |
| Keep `notifications/message` | Existing parser | Cannot provide reliable acknowledgment or isolation. Retire |

## Proposed HFSC schema and adoption standard

### Three different versions

- JSON-RPC envelope: always `"jsonrpc":"2.0"`.
- HFSC profile: independently negotiated `"protocol":"hfsc/1"`.
  The old pipe-string `v2` does not mean the replacement must be called JSON-RPC v3.
- Schema artifacts: stable IDs such as `urn:magictools:fleet:hfsc:1:WriteParams`,
  with a release digest. Peers negotiate an implemented profile, not arbitrary
  remote schemas downloaded during a connection.

Breaking field/behavior changes require a new negotiated profile. A compatible
extension must be advertised and validated by both parties. Unknown required
features fail before allocation; no downgrade to logging. Receiver and sender
validate outgoing as well as incoming records. Do not declare capabilities that
are not implemented.

### Data model

| Type | Required meaning |
| :--- | :--- |
| `OperationKey` | Caller-generated 128-bit random hex key scoped to authenticated principal, route, and immutable begin parameters; not an MCP session ID |
| `UploadID` | Receiver-issued opaque 128-bit ID for one allocation; never part of a filesystem name supplied by a peer |
| `Epoch` | Receiver-issued generation/fencing token, rotated on resume; rejects writes from obsolete connections |
| `ObjectDigest` | `sha256:` followed by 64 lowercase hex digits; SHA-256 over exact decoded object bytes, never over base64 or a JSON reserialization |
| `ObjectDescriptor` | Digest, exact `size_bytes`, validated `media_type`, safe display name, commit time, expiry, and supported read/export modes |
| `Publication` | Authorized principal/scope, object digest, display metadata, expiry, revocation state, and outward URI; distinct from upload state |
| `Receipt` | Immutable terminal result: committed state, descriptor, receipt ID, storage durability class; private grants/tickets are never attached |
| `RouteGrant` | Broker-owned binding of source, sink, object, caller/operation, permitted action, byte ceiling, generation, and expiry; not user-selected hosts |

Byte counts and offsets use exact decimal strings (`"0"`, `"1048576"`), represented
in Go by a checked unsigned type with explicit JSON marshaling. No signs,
whitespace, leading zeros, exponent notation, fractions, or values above uint64.
Policy limits are checked before converting to `int` or adding offsets; compare
`length <= limit - offset` after validating `offset <= limit`.
Bounded small settings such as protocol major, part counts, and window size are
ordinary JSON integers. This is compatible with CSSA's exact-integer principle
without pretending the two engines share one envelope schema.

Do not double-encode JSON objects into a `body` string to discover their size.
The transport treats all stored objects as bytes. `application/json` objects
retain original bytes and digest; optional application validation happens as a
separate bounded policy, never by silently reformatting the payload.

### Encoding and media policy

First-release data encoding: canonical padded RFC 4648 base64 for **all** part
payloads, including text. One byte-exact implementation is preferable to a text
fast path with split-codepoint and escaping bugs. A future negotiated UTF-8 text
profile can avoid base64 where benchmarks justify it; part boundaries must then
respect UTF-8, and budgets count encoded bytes, not rune count.

Media type describes decoded object bytes, not transfer encoding. Names are
metadata, not paths. The generic engine accepts policy-approved media types,
including `application/octet-stream`; DuckDuckGo's image adapter imposes a much
narrower allowlist. Optional application attributes have a small allowlist and
byte/count limit, not an unbounded `map[string]any`.

No transfer compression in the baseline. JPEG, PNG, WebP, and GIF are already
compressed. Later compression for large text requires separate wire/stored/logical
lengths, digest semantics, expansion limits, CPU budgets, and codec negotiation.
Never infer decompression from a filename or permit a compressed bomb to bypass
the decoded-byte cap.

### Method catalog

All operations are on private HFSC endpoints, absent from `tools/list` and denied
through generic `call_proxy`. The proposed method names are not existing tools.
Requests have nonempty string IDs; responses echo them and contain exactly one
of `result` or `error`. IDs correlate RPCs; operation keys provide idempotency.

| Method | Request | Result and invariant |
| :--- | :--- | :--- |
| `hfsc.challenge` | Client nonce, intended broker generation, requested protocol/role/limits | Fresh server nonce and broker proof; one outstanding challenge per connection, short expiry, no allocation |
| `hfsc.hello` | Protocol offers, role, enrollment proof, requested part/window limits | Selected profile, broker generation, actual ceilings, session binding and one-use data-lane ticket; complete before data |
| `hfsc.bind` | Data-lane ticket and proof tied to the control connection | Bound lane identity and credit limits; replayed ticket rejected |
| `hfsc.begin` | Operation key, route grant, safe name, media type, optional known size/digest, requested lifetime | Upload ID, epoch, next offset, reserved byte ceiling, part size, expiry; identical retry returns same allocation |
| `hfsc.write` | Upload ID, epoch, offset, decoded length, part SHA-256, base64 bytes | Appended next offset and persisted offset; no acknowledgment before validation and successful full write |
| `hfsc.status` | Authorized operation key | State, active epoch, accepted/persisted offsets, expiry, receipt if committed; no data body |
| `hfsc.resume` | Operation key and fresh route authorization | Fences old lane and returns new epoch and authoritative resume offset; not inference from bytes sent |
| `hfsc.commit` | Upload ID, epoch, exact final size and digest | Stable receipt only after all checks, storage publication, and terminal-ledger persistence |
| `hfsc.abort` | Upload ID, epoch, bounded reason enum | Aborted, already committed with receipt, or committing/status-required; never deletes an already committed object |
| `hfsc.stat` | Authorized object reference | Descriptor and eligible modes, no bytes; unavailable response does not distinguish foreign from absent objects |
| `hfsc.read` | Read grant, object reference, offset, bounded length | Exact part bytes, echoed offset/length, part digest and object identity; immutable object, bounded concurrent read leases |
| `hfsc.route` | Trusted workflow operation key, object reference, configured sink alias | Route receipt/grant or replication operation; validates both sides before sending bytes |
| `hfsc.release` | Scoped publication/read grant | Idempotent grant/lease release; only garbage collection decides when unreferenced bytes are removed |

Commit/abort/status use control capacity. No fire-and-forget data notifications.
Do not use a JSON-RPC batch for one transfer's ordered writes: batches may execute
in any order. Separate requests may be pipelined, but the receiver's per-transfer
FIFO applies them in wire order; multi-connection data writers for one epoch are
not allowed. Responses can arrive out of order and are matched by ID.
`hfsc.write` and body-bearing `hfsc.read` requests/responses use the data lane;
control responses never contain object parts. Before commit, the sender waits
for every write acknowledgment. The receiver applies a per-transfer barrier so
a fast control-lane commit cannot overtake queued data; premature commit returns
a retryable state conflict without sealing or publishing an incomplete upload.
Abort and resume fence queued obsolete-epoch work before it can mutate storage.

### Representative handshake and write fixtures

These are illustrative complete JSON messages, not a released contract or real
credentials. `authenticated-channel-proof` stands for an enrollment mechanism;
no static sample secret is a valid production credential.

```json
{
  "jsonrpc": "2.0",
  "id": "hello-1",
  "method": "hfsc.hello",
  "params": {
    "protocols": ["hfsc/1"],
    "role": "producer",
    "client_nonce": "3333333333333333333333333333333333333333333333333333333333333333",
    "server_nonce": "4444444444444444444444444444444444444444444444444444444444444444",
    "proof": "authenticated-channel-proof",
    "part_bytes": "1048576",
    "max_inflight_parts": 4
  }
}
```

For a five-byte text object (`hello`), after an authorized begin selected a
262,144-byte part profile, its sole final part is:

```json
{
  "jsonrpc": "2.0",
  "id": "write-1",
  "method": "hfsc.write",
  "params": {
    "upload_id": "11111111111111111111111111111111",
    "epoch": "22222222222222222222222222222222",
    "offset": "0",
    "decoded_bytes": "5",
    "part_sha256": "2cf24dba5fb0a30e26e83b2ac5b9e29e1b161e5c1fa7425e73043362938b9824",
    "data": "aGVsbG8="
  }
}
```

```json
{
  "jsonrpc": "2.0",
  "id": "write-1",
  "result": {
    "next_offset": "5",
    "persisted_offset": "0"
  }
}
```

This acknowledgment means appended and validated in the current process, not yet
crash-durable and not published. A successful commit must advance persisted state
and return a receipt. Known size five allows the final short part. For unknown
size, the first short part seals data input; commit must supply that exact total.
No subsequent data append is valid after a short final part. Ordinary `Read`
calls can return short buffers without EOF: the sender must assemble a full part
before sending, except at verified EOF. Zero-byte objects use no writes and the
SHA-256 of empty input; exact-multiple objects end with a full part and commit.
A non-EOF error accompanying `n > 0` fails ingestion, even if those bytes were
already staged. Do not interpret a short network read as the last part.

### Representative generated schema shape

This write-parameter example illustrates the proposed first-release field bounds.
The selected connection profile may impose a smaller maximum than this schema.

```json
{
  "$schema": "https://json-schema.org/draft/2020-12/schema",
  "$id": "urn:magictools:fleet:hfsc:1:WriteParams",
  "type": "object",
  "additionalProperties": false,
  "required": ["upload_id", "epoch", "offset", "decoded_bytes", "part_sha256", "data"],
  "properties": {
    "upload_id": {"type": "string", "pattern": "^[0-9a-f]{32}$"},
    "epoch": {"type": "string", "pattern": "^[0-9a-f]{32}$"},
    "offset": {"type": "string", "maxLength": 20, "pattern": "^(0|[1-9][0-9]{0,19})$"},
    "decoded_bytes": {"type": "string", "maxLength": 20, "pattern": "^[1-9][0-9]{0,19}$"},
    "part_sha256": {"type": "string", "pattern": "^[0-9a-f]{64}$"},
    "data": {"type": "string", "minLength": 4, "maxLength": 1398104, "contentEncoding": "base64"}
  }
}
```

A schema pass is necessary and insufficient. Before append, validate uint64
range, negotiated limits, canonical base64 including padding bits, actual decoded
length, expected offset/part shape, part hash, remaining reservation, ownership,
phase, and epoch. `contentEncoding` alone is not an assertion. Frame parsing must
also reject duplicate object keys, invalid UTF-8, excessive nesting, and unknown
HFSC-owned fields; never let a Go decoder's last-key-wins behavior override auth.
Proposed structural caps: JSON nesting 32, control error text 512 UTF-8 bytes,
name 255 UTF-8 bytes, media type 127 bytes, and at most 16 allowlisted application
attributes totaling 4 KiB. Absent optional fields mean unknown/not requested;
explicit null is rejected unless declared in that field's schema. Empty bytes
are represented by a zero-size object, not by missing/null data on a write.

### Errors and retry policy

Standard JSON-RPC errors cover parse/invalid request/method/params/internal faults.
Reserve positive application codes in the released catalog, initially:

| Code | Reason | Automatic action |
| :--- | :--- | :--- |
| 2001 | busy | Bounded jittered retry before allocation; honor capped `retry_after_ms` |
| 2002 | quota_exceeded | No blind retry; release capacity or operator intervention |
| 2003 | unavailable | Uniform for absent/unauthorized/expired outward references; no existence oracle |
| 2004 | offset_conflict | Stop data writes, query status, resume only after fencing |
| 2005 | integrity_failure | Abort; do not retry changed bytes under the same allocation |
| 2006 | operation_conflict | Same operation key with changed immutable parameters; caller error |
| 2007 | stale_epoch | Stop old writer; reauthorize and reconcile |
| 2008 | state_conflict | Query terminal state; commit/abort race is not proof of failure |
| 2009 | expired | End allocation; recovery under a new operation requires explicit source handling |

Error data is bounded structured reason/retry metadata, never body fragments,
filesystem paths, signed URLs, tokens, or entire validation inputs. Positive
codes are a proposed application allocation, not global MCP standard codes.
Transport timeout after a possibly sent commit is a local **uncertain** outcome,
not an invented success or permission to rerun a side-effecting producer tool.

## Framing, flow control, and throughput

### Bounded length profile

Proposed dedicated-stream frame:

```text
4-byte unsigned big-endian JSON-body length
exactly that many UTF-8 JSON bytes containing one JSON-RPC 2.0 object
```

This prefix is an HFSC transport profile; JSON-RPC does not prescribe it.
No raw binary is appended after the JSON body in this profile. Set the initial
handshake ceiling to 64 KiB and negotiated data-body ceiling to at most 2 MiB.
Check the prefix and aggregate memory reservation **before allocating** the body.
Read exact lengths across short reads; write all bytes across partial writes.
A malformed/truncated frame closes that lane, not a scan for a convenient next
brace. Reauthorize before reconnect. Limit handshake time, idle time, and frame
assembly time to prevent slow readers/writers consuming unbounded resources.

Do not use a default `bufio.Scanner` token limit for these frames. Do not assume
a 2 MiB socket write is atomic. One writer owns each connection's framing; other
producers submit bounded references/parts, not independently interleaved writes.
The proposed codec is separate from MCP stdio framing and cannot be switched on
by sniffing an ordinary MCP message.

### Frame-size arithmetic

For decoded part size `C`, padded base64 is `4 * ceil(C / 3)` characters, before
JSON metadata. Counts below assume full parts except the final remainder.

| Decoded part | Largest base64 field | Parts for 10 MiB | Parts for 50,000,000 bytes |
| :--- | :--- | :--- | :--- |
| 3,000 bytes, current | 4,000 | 3,496 | 16,667 |
| 256 KiB | 349,528 | 40 | 191 |
| 1 MiB | 1,398,104 | 10 | 48 |
| 4 MiB, experiment only | 5,592,408 | 3 | 12 |

Independent base64 padding at every part can make total encoded size slightly
larger than encoding the entire object once. These figures quantify frame count,
not measured throughput. One MiB is a candidate default: it reduces RPC count
without requiring whole-object allocation. Four MiB is an experimental comparison,
not permitted by the proposed initial 2 MiB body cap.

Larger parts also increase retry amplification, peak copies, cancellation delay,
and unfairness. If latency or memory worsens, choose 256 KiB. A 50 MB object must
not become one 67 MB JSON request merely because it fits a generous OS buffer.

### Pipelining with explicit credit

Start qualification at window one, then compare windows two and four. At most four
full decoded parts (4 MiB with the 1 MiB profile) may be unacknowledged per transfer,
and a broker-wide byte semaphore constrains the sum. Sender credit is consumed
before reading/encoding; receiver credit is reserved before body allocation and
released only after append or rejection. Counts alone are insufficient when part
sizes vary. The frame prefix does not identify an upload: reserve aggregate
encoded-frame capacity first, then validate the bounded envelope and per-transfer
credit before base64 decoding or queuing decoded bytes. A peer cannot escape the
budget by claiming zero decoded length in a large JSON body. If bulk capacity is
unavailable, backpressure that data lane under its deadline; the independent
control lane remains able to cancel and query status.

Each transfer has one ordered append worker. The data-lane reader dispatches to
bounded per-transfer queues in arrival order. It does not let concurrent JSON-RPC
handlers race the same offset or queue arbitrary out-of-order payloads. A sender
may send consecutive parts without waiting for each acknowledgment, but on any
ambiguous write it pauses, drains/fences the old lane, asks status, and restarts
from the authoritative offset. It does not mix retries into outstanding writes.

Approximate useful throughput is constrained by the minimum of source bandwidth,
base64/JSON CPU, disk bandwidth, and `window * part_bytes / acknowledgment_latency`.
This is a sizing model, not a benchmark. Local storage and CPU may dominate before
larger windows help. Reserve control capacity and schedule data round-robin across
sources; a producer cannot buy all capacity by opening additional connections.

### Memory accounting and copy avoidance

With three active transfers, 1 MiB parts, and window four, retained raw retry data
alone can reach 12 MiB **at one sender role**. Encoded JSON, receiver frame buffers,
decoded output, hashes, queues, HTTP buffers, and OS page cache add to that. The
same broker may also serve as sender to a sink. Do not label this zero RAM or
zero copy.

Proposed starting engine allocation budget: 96 MiB per broker for HFSC-owned
buffers/queues, enforced through admission and byte reservations, then qualified
against measured peak process memory. Kernel/cache memory and arbitrary adapter
allocations need separate observation. The 96 MiB value is a candidate budget,
not a demonstrated RSS ceiling.

Useful optimizations, in priority order:

1. Stream HTTP bytes directly into receiver staging; avoid a second full producer
   spool for the image pilot. Keep only the retry window while connected.
2. Hash while copying. Validate each part once and retain the result for replay;
   avoid hashing the same buffer at several layers on a single hop.
3. Reuse bounded buffers with strict ownership; do not return a buffer to a pool
   until the writer/validator has finished. A pool is not a capacity limit.
4. Encode once per hop; no pipe-delimited JSON-string-within-JSON wrapper and no
   generic `map[string]any` decode for multi-megabyte payloads.
5. Keep object bodies out of Badger, Bleve, raw-response caches, transport taps,
   and metric labels. Index bounded descriptors only if a use case requires it.
6. Batch durability checkpoints rather than `fsync` every part, while stating
   exactly what a write acknowledgment promises.
7. Grant shared-store read access instead of copying when policy permits; replicate
   once per destination store, not once per downstream tool call.

## Transfer lifecycle, idempotency, and recovery

### State machine

```text
NEW -- authorized/reserved begin --> RECEIVING -- complete data --> VERIFYING
 |                                    |                             |
 +-- rejected                         +-- abort/expiry --> ABORTED   |
                                                                    v
                                                              COMMITTING
                                                                    |
                                                        journal + publication
                                                                    v
                                                               COMMITTED

Any terminal state is queryable within its retained outcome horizon.
A timeout/disconnect at the caller can produce UNCERTAIN locally while the
receiver remains COMMITTING or COMMITTED. Reconcile; do not invent a second upload.
```

Every terminal path releases or transfers cleanup ownership and resolves waiters
with a typed result/error, not a success-only channel. Commit and abort serialize
under transfer ownership. Abort before COMMITTING prevents publication; abort
while COMMITTING reports status-required; abort after COMMITTED returns the
receipt without deleting bytes. Cancellation of one transfer does not close a
shared producer connection unless the underlying framing lane is itself broken.

### Five separate idempotency scopes

| Scope | Proposed rule |
| :--- | :--- |
| Begin/allocation | Same authenticated operation key and immutable parameters returns the same upload/receipt. Changed parameters conflict. Canonically encode only bounded control metadata for comparison; never hash a giant arbitrary object graph |
| Part replay | Offset already accepted with identical length and verified digest returns its prior next offset without I/O/hash/quota mutation. Compare retained receipt plus exact stored bytes when necessary; changed replay fails |
| Commit retry | Same upload/epoch/final size/digest returns retained receipt. Different final declaration conflicts. A lost response never justifies `LoadAndDelete` |
| Content deduplication | Same verified object digest and length can share immutable physical storage within an authorized dedup domain. Does not grant access or guarantee fewer network bytes |
| Publication/routing | Same scoped publish/route operation returns the same result for its lifetime. Different audiences, expiry, or destinations require their own authorization even when bytes match |

At the proposed 50,000,000-byte ceiling and minimum 256 KiB parts, at most 191
part receipts are needed per upload. Retain that bounded ledger for the allocation
lifetime rather than supporting only replay of the last part while advertising a
four-part pipeline. Limit duplicate requests/rate too: a replay ledger must not
become an unlimited disk-read/hash amplification service.

### Accepted, persisted, and committed are distinct

- `next_offset`: all contiguous bytes successfully appended and checked in the
  current process. A write acknowledgment is not power-loss durability.
- `persisted_offset`: recoverable prefix covered by the storage adapter's completed
  data sync and checkpoint journal protocol. Persist checkpoints at most every
  4 MiB or one second as a proposed policy; do not promise this wall-clock bound
  while storage is stalled.
- `committed`: exact final size/hash validated, object published, publication/grants
  and terminal receipt recovered atomically by the adapter's journal protocol.

After a normal connection interruption with receiver alive, a fenced resume can
use accepted bytes. After receiver restart, recover only the persisted prefix,
truncate/ignore uncheckpointed tail, recompute SHA-256 from that prefix under a
bounded recovery budget, and report the new epoch/offset. Do not persist a Go
hash implementation's internal memory image as a cross-version storage contract.

Restart recovery is not a claim that an arbitrary HTTP source is resumable.
DuckDuckGo can retry only from data still buffered or from a refetch with a strong
validator and checked Range/If-Range semantics. A weak ETag or matching URL alone
cannot prove unchanged bytes. If resumption is impossible, abort cleanly and
return a retryable fetch error; do not append new-version bytes to an old prefix.
For general nonrepeatable sources, offer an explicitly quota-charged producer
spool adapter. The low-latency pilot need not pretend it has one.

### Commit transaction and crash windows

A filesystem implementation needs a documented recovery protocol, not simply
`Rename` and hope:

1. Stop accepting new writes for this epoch. Check short-part/EOF rules, expected
   size, counted bytes, and rolling SHA-256. Source read errors never commit.
2. Reserve committed storage/publication capacity before releasing staging quota.
   Validate application media policy and successful source completion.
3. Sync and close the staging object; persist a COMMITTING journal entry with
   operation binding, digest, destination identity, and receipt candidate.
4. Publish on the same filesystem without overwriting an existing object. If a
   matching object already exists, verify its identity/length and reuse it.
5. Persist descriptor/publication/grant and COMMITTED receipt, using directory
   synchronization or the qualified Windows equivalent as appropriate.
6. Acknowledge only after the adapter's promised durability class holds. Recovery
   completes or rolls back an interrupted publication deterministically before
   serving status or a link.

Crashes between any two steps require injected-failure tests. Rename atomicity,
no-replace behavior, directory sync, open-file deletion, antivirus interference,
and reparse-point handling differ by OS. A constructor rejects an unsupported
requested durability class. The baseline may promise process-restart recovery
on qualified local storage; power-loss durability must not be claimed on generic
`os.TempDir`, network filesystems, or untested Windows behavior.

Hashes prove byte consistency, not origin authenticity or that the sender reached
the real end of a remote image. A receiver cannot independently detect a malicious
producer that intentionally declares a shorter object with its own matching hash.
The source adapter's successful EOF attestation, HTTP length checks, format
validation, authenticated producer, and independent sink validation establish the
supported trust boundary. No checksum substitutes for those controls.

### Outcome retention and uncertain commits

Proposed terminal outcome retention: 24 hours, with a bounded count and byte
budget. Refuse new allocations when an unexpired ledger cannot fit; do not evict
recent outcomes to make a retry unsafe. Object retention can be shorter than the
ledger. A retry after the object's expiry returns the historical committed
receipt plus a separate current-availability field marked expired, not a mutated
receipt or a fresh usable link.

Status after a potential commit must distinguish verified committed, verified
aborted, and genuinely unknown. Across restart, a missing ledger record after a
possibly delivered commit is **uncertain**, not proof that nothing was saved.
Do not automatically rerun originating tools or overwrite destinations to repair
that uncertainty. Exact-once effects depend on these retained records and the
store transaction, not JSON-RPC IDs or network delivery.

## Storage, retention, authorization, and routing

### Storage layout and ownership

Proposed layout inside an explicitly configured, owner-private HFSC root:

```text
hfsc/
  staging/                  random exclusive files, never peer-chosen names
  objects/sha256/ab/cd/...   immutable physical bytes, receiver-computed paths
  journal/                  bounded allocation/checkpoint/terminal records
  publications/             bounded caller/grant metadata, not object bodies
```

Use directory `0700` and files `0600` on Unix, restricted user ACLs on Windows,
exclusive creation, symlink/reparse-point defenses, and a broker-exclusive root
lock. No raw source URL or filename enters a path. Display names reject control
characters, separators, NTFS alternate-stream syntax, and reserved-name tricks.
Path rooting is enforced at open time, not only by a string prefix check.

To respect the older temp-root proposal, a private directory under
`os.TempDir()/mcp-server-magictools/hfsc` can be the ephemeral default after secure
ownership checks. OS cleanup may remove it. If references must survive reboot or
OS temp cleanup, select an explicit persistent data root in the HFSC MADR; that
would amend the old storage ruling. Do not silently revert to `cache/artifacts`.

### Candidate limits to take to decision review

These concrete starting values are proposals, not a transport standard that
requires every deployment to allocate them. Effective limits are the minimum of
broker, source, sink, grant, and available reservations.

| Setting | Candidate initial policy |
| :--- | :--- |
| Per-object decoded bytes | 50,000,000 inclusive; reject byte 50,000,001. Reuses the sibling proposal's explicit decimal unit, not DuckDuckGo's unrelated 10 MiB text cap |
| Aggregate active transfer jobs | Three per broker, counted from reservation through terminal cleanup handoff; one actor cannot bypass with extra lanes. Local engine use and sink-side limits are independently enforced |
| Part size / data body | Negotiate 256 KiB or 1 MiB decoded; no more than 2 MiB encoded JSON body; 16 KiB aggregate control metadata within that |
| Outstanding data | At most four parts and at most 4 MiB decoded per transfer; broker-wide byte reservations and 96 MiB candidate engine buffer budget |
| Staging reservation | 300,000,000 bytes per storage owner, including failed cleanup and co-located source/sink roles; count object allocations as well as bytes |
| Committed physical storage | 1,000,000,000 bytes per owner as a starting quota, plus a 10,000-object cap; duplicate bytes do not erase metadata/grant charges |
| Publication storage | At most 10,000 live publications per owner, bounded metadata; quota independent of physical deduplication |
| Initial reference lifetime | One hour from commit; descriptor states exact expiry. Reads do not renew. Explicit grants/pins need their own bounded lifetime and quota |
| Whole fetch/transfer | At most six minutes, additionally bounded by caller cancellation and applicable outer timeout; no detached ten-minute continuation |
| I/O liveness | Proposed 10 s handshake/write deadline and 30 s no-progress timeout, within the operation deadline; slow healthy progress does not extend the absolute maximum |
| Staging lease | At most ten minutes; cannot be extended indefinitely by heartbeat. Caller cancellation starts abort immediately |
| Cleanup | 30 s independent cleanup budget, then bounded reaper: at most 128 pending records, bytes still charged; failures reject new work when bounds are reached |
| Terminal ledger | 24 h, at most 10,000 outcomes per owner; bound serialized bytes and persist before acknowledgment |
| Reads and exports | Separate admission from uploads: initially four active readers and one image transformation worker, with byte/CPU limits and per-principal rate limits |

Staging and committed reservations overlap during commit; charge the real peak
until ownership transfers atomically. Check actual disk free-space reserve as
well as quotas. Unknown-size uploads reserve their granted ceiling up front or
use atomic increments before each append; never promise capacity based on an
untrusted `Content-Length`. The proposed pilot uses up-front ceiling reservation
for simpler admission. A fourth active job gets explicit busy, not an unbounded
waiting goroutine.

A byte quota alone misses zero-byte-object and grant spam. Ledger, object, grant,
connection, and outstanding-RPC count caps are all necessary. Release of a transfer
slot does not forgive orphan bytes; a reaper backlog can block further admission.

### Authentication and confinement

Enrollment binds a gateway-spawned process generation to roles and configured
routes. Inject endpoint and short-lived, scope-limited proof through a protected
spawn mechanism, not command-line arguments, model-visible metadata, or logs.
A producer-supplied `server` field is never authoritative. Provision control/data
scope separately; same-user ACL access alone does not authorize operations.
The proposed explicit upstream activation remains `ORCHESTRATOR_ENABLED="1"`
plus provisioned enrollment; the existing `MCP_ORCHESTRATOR_OWNED=true` stamp
alone does not activate HFSC or grant read/write permission.

Concrete enrollment candidate: generate a fresh 256-bit secret for each enrolled
process generation, provision it through an inherited private bootstrap pipe, and
close that pipe after setup. Do not persist it in `servers.yaml` or add it to
spawn arguments. If a target launcher cannot securely provision that channel,
that launcher is not qualified yet; no fallback to a public environment token.

`hfsc.challenge` and `hfsc.hello` perform mutual HMAC-SHA-256 proof over a bounded
transcript: domain separator, client nonce, server nonce, broker/producer
generations, selected protocol, role, and negotiated limits. Both nonces are 256
random bits. Encode fields with explicit length prefixes in a fixed published
order, not implementation-dependent JSON map serialization. Distinct proof labels
separate client and server roles; compare MACs in constant time. A client verifies
the broker proof before sending its proof or accepting a data-lane ticket.
Challenges are one-use, expire within ten seconds, and consume bounded pre-auth
connection capacity. Resume requires a fresh authenticated session and revokes
old lane bindings. Data tickets are fresh one-use 256-bit capabilities bound to
that session/generation and role; they cannot authorize a different upload scope.

This is a proposed authentication profile requiring cryptographic review, not a
claim of an implemented secure channel. Native IPC plus mutual proof addresses
local enrollment; a remote/TCP profile also needs channel confidentiality and
server identity (for example reviewed TLS). Do not reuse this local handshake
as an excuse to send plaintext object bytes across a network.

Where supported, verify peer user and process credentials against the spawn table,
but qualify the actual platform APIs. Linux `SO_PEERCRED` supplies PID/UID/GID;
macOS `getpeereid` supplies UID/GID, **not PID**. macOS peer PID requires a
separately supported mechanism such as `LOCAL_PEERPID`, and wrappers or delegated
workers need explicit enrollment. Windows requires accepted-client PID handling,
not the existing server-PID shutdown helper. PID identity also needs a live
process-generation binding to avoid PID reuse. If an OS lacks a credential
facility, document the authenticated-token floor rather than claiming equivalent
PID enforcement.

Only enrolled private endpoints expose transfer methods. Public dispatch rejects
private namespaces even if an agent guesses a method or handle. Reverse routing
from sink to source is not implied by a grant. A digest, resource URI, session ID,
or possession of a filename grants no access. Local user account compromise is
outside this mechanism's isolation guarantee; do not overstate protection from
same-user malicious processes that can inspect all inherited secrets.

### Sub-server-to-sub-server routing

The broker owns route definitions such as an approved image producer to an
approved image-processing sink. Caller-facing workflow code selects a configured
alias; it cannot provide an arbitrary socket, host, executable, or destination
path. Validate source read permission and destination receive permission first.

Recommended first path: commit once at MagicTools, then either:

- issue a scoped read grant to an enrolled consumer, which reads immutable parts;
- or replicate through the sink's HFSC receiver with the same begin/write/commit
  contract and obtain a distinct sink receipt.

For multiple consumers, one committed object can serve several independent read
grants; a slow consumer cannot pin unlimited staging or hold other readers' slots.
A sink on the same store can reference existing bytes after authorization rather
than copy them. Distinct stores still require bytes to move. Never pass a local
path as a portable reference across processes or machines.

Gateway storage commit and downstream sink commit are two transactions. A route
can be source-stored but sink-failed; retain both receipts/statuses and retry the
sink step without refetching the source. No atomic distributed commit claim.
The initial route is one broker hop; no forwarding loops or arbitrary mesh.
A future direct producer-to-sink grant can reduce broker copies, but adds endpoint
trust, revocation, failure reconciliation, and accounting; it is not required for
the image pilot.

### Garbage collection and readers

Transfer expiry and publication expiry are different clocks. Hold a bounded read
lease while an export/read is in progress. Publication expiry prevents new reads;
GC waits for existing leases or their bounded deadline, then reclaims unreferenced
objects. One caller's release cannot delete another caller's reference to
physically deduplicated bytes. Revocation prevents new access immediately; policy
must state whether existing readers are canceled.

Use explicit owner journals/locks to identify crash remnants. Do not sweep every
old `.part` in a shared directory or unlink another live broker's socket/file.
On Windows, delayed delete due to an open handle or scanner keeps bytes charged
until successful removal. Failed cleanup is observable via CSSA, not silently
forgiven. Sweeping must be bounded per cycle and must not block the data reader.

Use monotonic elapsed time for in-process operation deadlines and leases; publish
UTC timestamps for diagnostics. Persist expiry records with a defined restart
policy: a wall-clock rollback must not extend a grant or retry horizon indefinitely.
Conservatively expire an allocation whose remaining lease cannot be established
safely after restart. GC clock handling must not turn an expired outward URI back
into an authorized reference.

## DuckDuckGo adoption: original image to reference

### Proposed fetch contract

`fetch_image` input: required original image `url`, optional correlation/session
field, and an explicitly bounded fetch policy. No arbitrary output path, endpoint,
credential, MIME override, or "ignore validation" switch. Search results should
preserve original URL, thumbnail, source page, and provenance so callers do not
mistake a thumbnail for the full image.

Orchestrated sequence:

1. Validate the URL, obtain the authorized transfer policy, and reserve a broker
   slot/byte ceiling before starting a long HTTP body. Feature activation requires
   explicit fleet opt-in plus enrollment, not just an ownership environment flag.
2. Fetch through a purpose-built image HTTP client/transport with a six-minute
   maximum derived from the call, shorter header/dial/no-progress budgets, and no
   inherited fifteen-second client timeout. Keep pooling, TLS verification, and
   useful UA behavior, but do not blindly reuse the search provider's cookie jar
   or credentials for arbitrary third-party image hosts.
3. Check HTTP success, redirects, media header, bounded signature preview, and
   declared length. Preserve preview bytes using a bounded prefix reader. Set
   `Accept-Encoding: identity` for the pilot and reject unexpected content
   encodings rather than confusing compressed length with object length.
4. Begin and receive acknowledgment before any part. Stream `resp.Body` through
   the HFSC writer with backpressure. Count bytes even with missing or false
   Content-Length. A body error or cap+1 byte aborts; HTTP EOF alone is insufficient
   when a declared exact length was not reached.
5. Commit using counted size and incremental digest only after successful EOF and
   close/error handling. The receiver verifies size/hash and media policy. No link
    is created from a failed read or a best-effort partial image.
6. Return the already committed publication as a typed MCP ResourceLink plus
   concise metadata through the tool's declared output schema. Publication and
   receipt were committed together; a retry does not allocate a second grant.
   No bytes, filename path, private handles, lane ticket, or transfer proof enters
   the initial result.

A proposed result content block for a committed original image is:

```json
{
  "type": "resource_link",
  "uri": "mcp://magictools/hfsc/aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
  "name": "image.png",
  "mimeType": "image/png",
  "size": 138217,
  "description": "Original image saved. Read or explicitly export it before expiry."
}
```

The sample URI is an illustrative digest, not a real stored object. To preserve
the old proposed digest URI, the handler resolves it only within the current
caller's publication grants. Known hashes do not disclose object existence.
An opaque publication URI would better separate presentation from content identity,
but changes the old digest-link proposal and belongs in the owner rulings below.
Either form is an MCP ResourceLink using a custom URI convention, not a new
standard global MCP URI scheme.

Recommend **all** orchestrated `fetch_image` results use references, including
small images. That makes the tool predictable and avoids accidental inline-session
policy based on a text-only proxy cap. Other small business results remain normal
inline results. This recommendation explicitly amends old H18; it is not already
decided by this report.

### SSRF and source validation

The existing scheme/host check is not enough for an arbitrary fetch tool.
Enforce at actual connect time and on every retry/redirect:

- HTTP(S) only, no userinfo, no local-file/data/FTP schemes, bounded URL/header
  lengths, and approved ports (initially 80/443 unless explicit policy permits).
- Resolve and validate all candidate addresses; reject loopback, private,
  link-local, unspecified, multicast, metadata-service, and other disallowed
  special-purpose destinations, including IPv4-mapped IPv6 forms.
- Pin each connection to a validated address while preserving original Host,
  TLS SNI, and certificate verification; no unchecked second DNS lookup.
- At most five redirects; revalidate every destination, forbid HTTPS downgrade
  by default, and strip sensitive headers/cookies on cross-origin redirects.
- No ambient credential/proxy fallback that bypasses destination policy. A
  configured outbound proxy requires its own reviewed enforcement boundary.
- Bound headers, time to first byte, no-progress duration, total bytes, and total
  elapsed time; failed responses do not get reinterpreted as images.

A general arbitrary-URL image fetch cannot use a static host allowlist for all
legitimate images. Network egress controls and connection-time IP policy are the
necessary complement. Do not claim a list of private IP helpers is a complete
public-routability policy without IPv6 and special-use tests.

### Image safety and exact-original semantics

Proposed first image allowlist: JPEG, PNG, WebP, GIF. Reject SVG/XML/HTML for this
pilot; SVG can carry active or external content and is not universally supported
as an agent image. Header MIME, signature, and bounded format metadata must agree.
Format signature checks alone are not a malware guarantee.

Keep the original bytes unchanged. Do not recompress, strip EXIF, resize, or pick
a GIF frame silently during ingestion. An explicitly requested preview/export
variant is a new object with its own digest, media type, size, and derivation link.
Exact-original preservation and sanitized rendering are separate requirements.

A small compressed file can decode into a huge bitmap. Check dimensions and
animated frame/work bounds before a transformation; cap pixel count (candidate
40 megapixels), dimensions, total decoded work, memory, and processing duration.
The transport core must not invoke arbitrary image decoders in its data reader.
Use a bounded adapter/worker; additional codecs or a sandbox dependency need their
own MADR line. Preserve unsupported-but-stored originals as download-only where
policy allows; do not label them renderable. GIF/WebP support in each MCP host
must be qualified, not inferred from a MIME string.

### Standalone behavior

Without a gateway, there is no broker endpoint to call. Preserve the earlier
owner direction that standalone `fetch_image` can return `ImageContent`, but
make its memory/encoded-result ceiling explicit. The historical drafts leave
large standalone behavior inconsistent and effectively unbounded; a proposed
safe starting standalone inline ceiling is 5 MiB decoded with exact encoded-size
validation and an explicit over-limit error, not silent truncation.

That is a **new ruling required**, not permission to contradict the earlier
"return directly even above 10 MiB" direction. An alternative owner-approved
standalone local HFSC store plus references would avoid inline bytes but changes
the standalone contract and requires resource-handler setup. No fail-open fallback
from failed orchestrated authentication to standalone inline bytes is acceptable.

## Reading, saving, and loading into the session

### A reference does not load an image

MCP lets a host decide how resource content is incorporated. A ResourceLink alone
cannot guarantee an image appears in the model's context. `resources/read` can
return binary `blob` content, but some hosts display it as a download or raw data
rather than a vision input. Loading an image intentionally is an MCP-host/adapter
operation; HFSC transfers the bytes and the gateway returns the right content type.

Provide three explicit outward modes, with common authorization and independent
response budgets:

| Mode | Proposed surface | What reaches the session |
| :--- | :--- | :--- |
| Inspect descriptor | Small manifest resource / metadata tool | Size, media, expiry, digest if policy allows, eligible export modes; no file bytes |
| Read/download exact bytes | Authorized binary resource within its read budget, or host-side bounded assembly | Bytes only when requested; not automatically converted to a model image |
| Load image intentionally | Public `hfsc_export` tool with `mode: image`, optional explicit variant policy | Standard `ImageContent` plus small descriptor; this is deliberate context admission |

The public tool is an adapter, not exposure of private `hfsc.*` methods. Its schema
can require an authorized URI and an explicit mode. A proposed Go API such as
`ExportImage(ctx, ref, policy)` returns a prepared bounded content value; an owned
MCP adapter builds the actual protocol result. There is no harness-specific
`walkthrough.md`, directory scrape, or hidden automatic image injection.

### Bound the outward encoded result

Use a separate candidate single-image export ceiling of **5 MiB decoded** and
**8 MiB complete encoded JSON result**, plus any lower negotiated host ceiling.
For 5 MiB, base64 is 6,990,508 characters before envelope overhead. This is still
large and explicit; the host must qualify it. A host that cannot accept that
budget gets a clear smaller limit, not a corrupted/truncated image.

Do not adopt "10 MiB fits one read" as a universal rule. Exports above the admitted
budget offer explicit choices: keep the reference, download out of context,
request a supported resized/frame-selected derivative, or fail with a precise
limit. Do not secretly downsample the original. Vision-token and context costs
are host/model dependent and remain unmeasured.

`hfsc_export` must bypass generic text minification only through a typed,
schema-validated binary-result path that counts the entire encoded output.
It must not use a global `bypass_minification` switch as a substitute for its own
limit. If the public adapter declares structured output, return only bounded
metadata there; never duplicate the image base64 in structuredContent and content.

### Bounded original reads and the multipart convention

Core MCP `resources/read` has a URI, not standard offset/length streaming for one
resource. A giant original cannot be made safe by quietly returning the first
part as though it were the full PNG. Options:

- If the original fits the effective resource-read budget, its image URI returns
  a `BlobResourceContents` value with the correct media type and exact full bytes.
- If it does not fit, that URI returns a documented over-budget error with a
  bounded manifest/reference alternative. Do not change an `image/png` resource
  into JSON without declaring the different resource.
- An application-specific manifest resource, with a versioned media type such as
  `application/vnd.magictools.hfsc-manifest+json`, identifies the original,
  total size/digest, part size/count, expiry, and a bounded part URI template.
  Part URIs resolve to immutable blobs; the manifest does not list millions of
  items. Each part has offset/length/digest and an explicit non-image part type.
- A qualified host-side downloader can assemble those bounded resources to a
  local file and verify the original digest without sending each part to the
  language model. Multipart assembly is a **fleet convention**, not generic MCP
  host functionality. Part fragments are not independently viewable images.

The original image ResourceLink and manifest link are distinct typed resources.
Expiry and access are consistent across them. Resource-read caching and many
distinct part URIs must be qualified against the selected SDK; bounded frames do
not prove bounded retained memory.

A disk export is likewise explicit: a trusted caller supplies an allowed export
root/destination policy through a local adapter. Resolve safely below that root,
never overwrite by default, write a private temporary file, verify bytes, then
publish. The MCP reference result does not reveal a host absolute path. Saving
bytes somewhere the agent cannot access is not a portable export guarantee.

## Additional optimization and hardening opportunities

### Reference-first workflows

Let downstream tools accept an `ObjectRef` alongside ordinary small inputs. The
broker grants the tool read access without resolving the object into agent
arguments. Example: search image → fetch original → route reference to an image
inspector → return a small finding. None of the original bytes need enter the
session unless the agent requests a view. Each consumer declares supported media,
maximum bytes, and whether it stores, transforms, or only streams the reference.

This can save more context and IPC than making base64 faster. It needs common
schema support and per-call grants; a tool must not accept arbitrary filesystem
paths or resolve any digest it happens to know.

### Conditional source cache and honest deduplication

Maintain an optional, bounded authorized source cache keyed by normalized request
identity, relevant headers/credential scope, and strong origin validators. A
validated conditional request can map to an existing authorized digest and avoid
a full refetch/upload. Do not cache by URL alone, strip meaningful query parameters,
share private image results across principals, or treat signed URL expiry as
object retention permission. Respect applicable origin cache directives and policy.

Report separately: logical bytes requested, HTTP bytes fetched, backplane bytes,
physical bytes written, and dedup hits. A duplicate storage commit is not evidence
of zero transfer. Pre-known digest "already present" is returned only if the
caller already has authority to that object; no cross-scope existence probe.

### Cheap previews without touching originals

After commit, an optional separately bounded worker may generate a small preview
or first-frame derivative. It remains a linked object, not the original. The
initial fetch result stays link-only; previews are not automatically embedded.
A manifest can advertise available variants without triggering expensive work.
Never let untrusted requests create unlimited resize variants; enforce a small
set of presets, per-origin quotas, and a derivation cache.

### Separate data availability from telemetry availability

HFSC records bounded transfer counters and durations through CSSA, including
accepted/persisted/committed bytes, backpressure wait, retry counts, corruption,
abort, uncertain outcome, quota refusal, GC backlog, read/export bytes, and active
leases. No object ID/digest/URL as a metric label. Correlation IDs can be carried
in bounded events; payloads, tokens, signed URLs, and private grants are redacted
before every sink.

CSSA failure cannot block a commit or trigger recursive logging through HFSC.
An independent sanitized emergency stderr path is the operational exception, not
a second transfer carrier. HFSC workers join before the CSSA engine closes so
final transfer outcomes can be reported within the shutdown budget.

### Adaptive policies without changing integrity

Under pressure, reduce admitted concurrency or window size for **new** jobs,
record the policy change through CSSA, and restore it after recovery. Existing
negotiated limits do not grow silently; do not discard arbitrary chunks and call
that load shedding. Delay/reject new transfers or abort explicitly.

Per-source fairness and low-volume control reservations matter more than a
speculative compression codec. Later performance work can compare independent
lanes, encoder choices, disk checkpoint cadence, or a binary profile against the
same correctness fixtures. A faster profile does not get weaker authorization,
quotas, or uncertainty semantics.

### Privacy at the earliest capture boundary

[internal/client/transport.go](../../internal/client/transport.go) logs full raw
incoming and outgoing messages at trace level and decoder remnants on parse
errors. Dedicated HFSC lanes should never enter this generic body-capture path.
Their own diagnostics log bounded structural information only, including malformed
frames whose operation cannot be identified. No "first 500 bytes" failure preview.

Test unique byte/handle canaries across normal proxy calls, namespaced calls,
pipelines, raw-resource caches, audit generation, stdout/stderr diagnostics,
replay/history, and CSSA records. Generic proxy result caching must store only
authorized outward descriptors, respect reference expiry, and not re-serve a
revoked link to a different caller. Scan before formatting exceptions, not after
sensitive input has already become an error string.

### Minimal additional features, deliberate deferrals

Useful first-release additions are status reconciliation, read leases, stable
receipts, and exact-output budgets. Defer erasure coding, Merkle trees, arbitrary
parallel random writes, content-defined chunking, WAN replication, and a custom
compression zoo. For 50 MB same-host objects, these add more state than the audit
justifies. Whole-object SHA-256 plus bounded part hashes is enough to start;
measure bottlenecks before adding a distributed-storage system.

## Retirement and adoption sequence

This is a proposal for a subsequent PLAN, not approved execution phases.

1. **Reconcile records.** Amend the existing HFSC topic in MagicTools and
   DuckDuckGo's image draft: fleet ownership, dedicated carrier, no logging API,
   reference/export split, limits, standalone behavior, and removal scope. Retain
   historical rationale. Reconcile sibling mcplib proposals rather than leaving
   contradictory active owners.
2. **Freeze shared fixtures first.** Publish method DTOs, generated schemas,
   state/error catalog, byte-count rules, authorization bindings, sample frames,
   version negotiation, read/export budgets, and storage durability classes.
3. **Implement/qualify the fleet engine in isolation.** Filesystem, failure
   injection, lifecycle, quotas, terminal ledger, native IPC, and replay. Adopt in
   MagicTools as the first host with test-controlled producer/sink fixtures.
4. **Integrate outward adapters.** Register actual binary resources, reference
   schemas, descriptor/manifest access, and `hfsc_export`. Qualify the selected
   owned-runtime/SDK adapters and long-lived client cache behavior.
5. **DuckDuckGo pilot.** New bounded image fetch path, source security policy,
   explicit fleet opt-in/enrollment, image validation, link-only orchestrated
   output, standalone ruling, and cancellation. Do not ship logging emission as
   an interim step.
6. **Reference-routing pilot.** Route a committed image to a distinct authorized
   sink process; verify sink receipt, revocation, failure reconciliation, and no
   bytes in the agent transcript.
7. **Finite cutover.** Remove legacy HFSC sender copies, `HFSC_STREAM`/FINALIZE
   interception, `hfsc_stream` metadata trap, old registry, and compatibility
   tests only after replacement tests prove the required cases. Migrate telemetry
   labels and dashboards to CSSA descriptors, not hand-rolled transfer gauges.
8. **Remove unrelated harness side effects deliberately.** Retire
   `auditFanoutArtifact` and proprietary walkthrough metadata; replace required
   report delivery with a normal result/reference. Do not remove provider/config
   features by a broad search-and-delete for "gemini".
9. **Separate CSSA completely.** Replace the bulk `interceptTier1Native` ring path
   with a qualified HFSC object/reference path, and migrate `HFSC_LLM_TRACE`
   under the CSSA effort. No interval where dropped bulk content is replaced
   by an unresolvable success message.

Inventory all consumers of mcplib HFSC before retiring its exported surface;
local source search is not a fleet-wide adoption census. The MagicTools report
alone cannot authorize changes in sibling repositories. Release the nested module
and pin the pilot to a published version; a developer-local `replace` is not
consumer qualification.

Rollback must disable the new feature or return a precise unsupported error,
not resume private byte emission through logs or put an image inline because
an authorization check failed. Preserve committed objects/outcomes through the
rollback retention window; do not delete existing user files to tidy a migration.

## Owner rulings required before a MADR and PLAN

The owner has directed the purpose, fleet location, removal of legacy
harness-specific behavior, schema-driven JSON-RPC, and DuckDuckGo-first consumer.
These engineering choices remain proposals:

| Choice | Recommendation | Why it needs an explicit ruling |
| :--- | :--- | :--- |
| Carrier | Dedicated local sockets/pipes; JSON-RPC control/data lanes | Departs from the old logging carrier and sibling shared-MCP custom-method proposal |
| Frames and window | Qualify 256 KiB/1 MiB, window 1/2/4; at most 2 MiB JSON bodies initially | Larger is not inherently faster; CPU/memory/fairness trade-off needs measurements |
| Object/admission ceilings | Start at 50,000,000 decoded bytes and three active jobs, configurable tighter | Those numbers came from another working proposal; they are not automatically accepted here |
| Outward image budget | Initially 5 MiB decoded / 8 MiB encoded or lower host limit; explicit derivative/download alternatives | Replaces the old generic 10 MiB one-read assumption |
| Orchestrated small images | Always return a reference from `fetch_image` | Amends old H18's text-threshold inline rule |
| Standalone large images | Bounded inline ImageContent, explicit over-limit error; consider local-store mode separately | Earlier owner direction permits direct large return; changing it needs approval |
| Storage and durability | Private temp default for ephemeral links; explicit persistent root if restart/reboot promises require it | Temp cleanup and power-loss guarantees cannot be hand-waved; old temp-root direction must be preserved or amended explicitly |
| URI identity | Keep authorized digest URI for continuity, or approve opaque publication URI | Opaque references better separate grants from content identity but change the older link contract |
| Retention | One-hour publication, bounded read pins, 24-hour terminal ledger | Reference expiry and retry outcome retention serve different purposes |
| Image formats/safety | JPEG/PNG/WebP/GIF, reject SVG initially, bounded separate transformation workers | Settles an open DuckDuckGo case and adds resource limits |
| Routing | Brokered reference grants or store-and-forward replication first | Direct mesh and distributed atomicity add unrequested complexity |
| Removal scope | Legacy transfer/artifact semantics and automatic Antigravity audit fan-out; retain unrelated provider/client config support | Avoid deleting product behavior merely because it shares a name |
| Dependencies | Reuse existing primitives where sufficient; name nested-module IPC/schema/codec additions explicitly | A root dependency or research source does not authorize a new module dependency |
| Invocation-grant carrier | Reserved namespaced params-level `_meta`, verified against the current runtime (A1) | No existing seam carries it; business arguments and raw diagnostics must stay clean |
| View presets and export default | Bounded pixel presets; export defaults to original-or-error unless a view is requested (A6) | Vision cost is per-pixel; an implicit downsample would break exact-original expectations |
| Binary sidecar profile | Defer; benchmark JSON-only baseline first, keep sidecar as negotiated future profile (A8) | Removes base64 but widens the protocol surface beyond the requested JSON-RPC standard |

## Qualification matrix

These are required future tests, not tests run for this report. Each gate needs a
known-bad plant so a green result proves the assertion was actually exercised.
Use only test-owned child processes and isolated roots; never launch the module's
built service beside a live installation.

| Area | Cases and required result |
| :--- | :--- |
| Schema/wire | Valid envelopes/results, duplicate keys, bad UTF-8, unknown fields, decimal overflow, wrong base64 padding bits, invalid part digest; fail before mutation and never log body |
| Framing | Split prefix/body, coalesced frames, truncation, zero/over-limit length, slow frame, partial write, lane-close; bounded allocation and deterministic teardown |
| Boundary bytes | Empty, 1 byte, part-1/part/part+1, exact maximum and maximum+1, declared/actual mismatch, unknown length; no hidden truncation or sparse-hole allocation |
| Begin/replay | Lost begin response, concurrent identical begin, conflicting key, early write before begin; one allocation and one reservation |
| Ordered pipeline | Window sizes 1/2/4, out-of-order RPC completions, control commit overtaking data, stale queued writes after abort/resume, wrong offsets, duplicate recent parts, partially accepted window; exact bytes and no double hash/quota |
| Enrollment | Wrong broker proof, replayed/expired challenge or lane ticket, changed role/limits, entropy failure, blocked bootstrap, reconnect and process replacement; no allocation or body disclosure before verified enrollment |
| Invocation grants | Forged business `_meta`, wrong outer caller/producer generation/audience, expired pre-fetch lease, all slots reserved before begin; no cross-caller publication, leaked grant, or double-reservation deadlock |
| Source failure | Reader returns n>0 with non-EOF error, blocked read, source close error, timeout, origin disconnect; no receipt/link for truncated prefix |
| Commit/abort | Duplicate commit, changed final digest, lost reply after publish, abort races, disk full, sync/rename/ledger failures; status resolves or reports uncertainty |
| Recovery | Kill only test-owned fixture children at each checkpoint/publication step; recovered prefix/receipt correct, obsolete epoch fenced, no phantom success |
| Dedup/access | Concurrent same digest, different callers/media metadata, unauthorized known hash, expired publication and retained receipt; physical reuse without permission leak |
| Storage/GC | Symlink/reparse-point substitution, malicious names/IDs, live reader during expiry, failed deletion, two roots/brokers, zero-byte spam, reaper saturation; owned data only and accurate charges |
| Source security | DNS rebinding, every redirect class, IPv6/mapped addresses, ambient credentials/proxy, false MIME/length, HTML error page, SVG, pixel/animation bombs; reject before unsafe processing |
| Routing | Distinct source/sink processes, wrong sink/grant/generation, sink failure after broker commit, multiple consumers, revoke during read; no arbitrary host/path and no duplicate source fetch |
| MCP adapter | Typed link round-trip, correct binary resource, explicit ImageContent export, entire encoded result cap, no base64 duplication/minification, manifest/part semantics, missing resources; preserve tool schema |
| Host behavior | Actual target agent hosts: link display, resource read, image render, supported formats, size errors, context inclusion, long-lived cache retention; report unsupported paths plainly |
| Privacy | Canary bytes and handles absent from ordinary results/history/cache/logs/CSSA/audit/replay/error remnants; deliberate leaked fixture makes the test fail |
| Limits/fairness | Fourth job busy, byte and object/grant/ledger quotas, malicious extra lanes, slow sink/readers, control cancel during saturated data; bounded work and fairness |
| Lifecycle | Explicit start, failed bind, cancellation, repeated/concurrent close, flusher ordering, no goroutine/handle leak; HFSC joins before CSSA sink closure |
| Native platforms | Darwin/Linux/Windows endpoint auth, filesystem publication, reader expiry/delete, real fixture subprocesses; cross-compilation is not runtime proof |
| Lane topology (A2/A4) | Data-lane loss with healthy control resumes same epoch; control loss fences everything; read lane saturated while control cancels; no half-broken session accepted |
| Read leases (A3) | Read past publication expiry inside lease succeeds; new read after expiry refused; lease expiry closes stream mid-transfer; lease count cap rejects the next opener |
| Single-flight (A9) | Concurrent identical fetches share one transfer and distinct publications; failing leader propagates typed error without retry storm; different audiences never share grants |
| View presets (A6) | Oversized original refused for inline export without view; explicit view produces new digest and derivation link; preset bounds enforced before decode work |

## Adversarial review amendments (2026-12-11)

A second self-review read the report as an attacker and an implementer. The
findings below close real holes in the proposed design, not the legacy code.
They remain proposals; the owner table and qualification matrix incorporate them.

### A1 — The invocation grant had no carrier; now it has a named, unverified one

The invocation-binding section required a broker-issued grant to reach the
producer but never said how. It now names reserved namespaced params-level MCP
`_meta` plus a fleet-adapter extraction seam. Two facts keep this honest:
`internal/client/manager.go:256-265` currently *strips* `_meta` from business
arguments (that stripping must survive), and the current dispatch sends only
name/arguments — no params metadata path exists today. Qualifying the selected
runtime's supported metadata API is an implementation gate, not an assumption.
The grant travels on the MCP request, so grant suppression must extend to raw
MCP-frame diagnostics; a separate data lane does not protect it.

### A2 — One broken lane must not create a half-authenticated session

The original text said a broken framing lane closes "that lane" and reconnect
reauthorizes. With separate control and data lanes this is ambiguous and
exploitable: a session whose data lane died could keep issuing control commits.
Rule: the **session** is the unit of authentication. Data-lane failure with a
healthy control lane triggers `hfsc.resume` under the same authenticated session
and a new epoch; control-lane failure invalidates the session and every lane
binding, and reconnect requires a full challenge/hello. A lane that fails
mid-frame is closed, never salvaged by scanning for the next valid prefix.

### A3 — Read leases were named but never defined

`hfsc.read` referenced leases without acquisition, lifetime, or expiry
interaction. Definition: a read grant acquires a lease at first `hfsc.read`,
bounded (proposal: five minutes, non-renewable, counted against a per-principal
cap of four). An in-flight read may finish after publication expiry — expiry
blocks *new* leases, not bytes already flowing under a live one. Lease expiry
closes the stream with a typed error. `hfsc.release` releases the lease
idempotently; GC still waits for lease closure before reclaiming bytes. Without
this, "expiry prevents new reads" and "GC waits for leases" were two rules with
no mechanism connecting them.

### A4 — Reads need their own lane or they starve control

The lane table put body-bearing reads on "the data lane" without saying whose.
A consumer downloading a 50 MB original through the producer's upload lane
would block that producer's writes and could delay its commits. Rule: each
enrolled participant gets its own bound data lane per direction of bulk flow;
reads by a consumer use the consumer's lane, never the producer's upload lane.
Control lanes stay body-free in both directions.

### A5 — Commit ordering across lanes needed an explicit barrier

Added to the method-catalog rules: the sender waits for every write
acknowledgment before commit, and the receiver enforces a per-transfer barrier
so a control-lane commit cannot overtake queued data-lane writes. Premature
commit is a retryable state conflict, never a seal of a partial upload. Abort
and resume fence queued obsolete-epoch work before storage mutation. Without
the barrier, the two-lane design reintroduces the exact race the single-log
channel had, in a new place.

### A6 — Vision cost is per-pixel, not per-byte; add view presets

The export budget bounded bytes but not what the model actually pays for.
Vision tokenization scales with image dimensions, so a 2 MB 8000×6000 PNG can
cost more context than a 5 MB photograph. Proposal: `hfsc_export` accepts an
explicit `view` preset (for example `fit-1024`, `fit-1568`, `original`), each a
bounded transform producing a **new derived object** with its own digest,
dimensions, and derivation link to the original. Default is `original` with the
byte cap; over-cap originals are refused for inline export unless a view is
requested. Presets are a small fixed set, quota-charged, cached by
(digest, preset). The exact original is never silently replaced. Per-model tile
maths differ and are host-qualified, not assumed.

### A7 — Enrollment proof needed a transcript, not a vibe

The challenge/hello pair now specifies mutual HMAC-SHA-256 over a published
length-prefixed transcript (domain separator, both nonces, generations,
protocol, role, limits), one-use ten-second challenges, constant-time
comparison, and per-generation secrets provisioned through an inherited private
bootstrap pipe. The hello fixture carries both nonces so the transcript is
representable. This is a design requiring cryptographic review before
implementation; it is not a claim of a reviewed secure channel, and it does not
extend to plaintext network transport.

### A8 — Creative: a negotiated binary sidecar, deferred honestly

Base64 costs 33% wire bytes and two copies per hop. A future `hfsc/1+bin`
profile could keep JSON-RPC control frames and move part bodies to a
length-prefixed binary sidecar on the same authenticated lane, correlated by
upload/offset, with the JSON frame carrying only metadata and digest. That
removes base64 entirely and enables sendfile-style reads. It is deliberately
**not** the baseline: it widens the frame parser's attack surface, complicates
replay fixtures, and the owner asked for JSON-RPC frames. Benchmark the
JSON-only path first; adopt the sidecar only if measurements show base64/JSON
CPU is the binding constraint, under the same integrity and authorization
rules. A faster wire never gets weaker checks.

### A9 — Single-flight identical fetches

DuckDuckGo already uses `singleflight` for VQD tokens
(`internal/engine/client.go:120`). Apply the same pattern at the fetch layer:
concurrent identical (normalized URL, credential scope, policy) fetches share
one in-flight transfer; waiters receive the same receipt but their **own**
publications and grants. A failing leader propagates a typed error to waiters
rather than triggering a retry storm. This composes with the conditional source
cache: single-flight collapses concurrent demand, the cache collapses repeated
demand, dedup collapses storage — three different savings, measured separately.

### A10 — SIMD base64 is already in the dependency graph

`segmentio/asm v1.1.3` and `segmentio/encoding v0.5.4` are indirect root
dependencies today (`go.mod:102-103`), pulled by the owned runtime's JSON path.
The engine's hot loop can use assembly-accelerated base64 through that existing
graph rather than adding a new codec dependency — still requiring the nested
module's MADR to name what it imports directly. Benchmark stdlib versus
accelerated encode/decode on the qualification hosts; correctness fixtures
(including padding-bit plants) run against whichever wins.

### A11 — Zero-copy reads via sendfile where the OS allows

For `hfsc.read` of a committed file, a Unix `sendfile`-style path can move bytes
from page cache to socket without a userspace copy — but only for a raw binary
lane (A8), since JSON base64 requires transformation. Under the JSON baseline,
the achievable optimization is one decode-free read into a pooled buffer with
a single encode pass. Do not advertise zero-copy for the JSON profile; it is a
sidecar-profile property, listed here so the benchmark plan measures the right
thing.

### A12 — Wall-clock rollback must not resurrect expired grants

Added to GC rules: monotonic clocks for in-process deadlines; persisted expiry
with a conservative restart policy. A clock set backwards after restart must
not extend a lease, retry horizon, or publication lifetime; an allocation whose
remaining lease cannot be established safely expires. Otherwise NTP corrections
or manual clock changes become an authorization bypass.

### Research limitation recorded

This review pass attempted fresh web verification (vision tile sizing, SIMD
codec benchmarks, sendfile semantics) through the live gateway. Every proxy
call in this pass was dispatched with empty arguments and rejected by schema
validation — a caller-side serialization fault, not a gateway or downstream
failure; no new external content was retrieved. The amendments above are
grounded in the report's earlier fetched sources, local source reads, and
explicitly labelled proposals. Per-model vision tokenization rates, codec
throughput figures, and sendfile behavior on each target OS remain unverified
and are qualification items, not claims.

### Benchmark and performance evidence to collect

Keep the same correctness fixtures while varying part sizes (3,000 / 256 KiB /
1 MiB / experimental 4 MiB), windows (1 / 2 / 4), object sizes (138,217 bytes /
10 MiB / 50,000,000 bytes), and active transfers (1 / 3). Compare both directions
and a real source→broker→sink topology, not only in-process pipes. Include image
bytes, incompressible binary, and large JSON/text, without changing exact-byte
semantics. Separate warm-store dedup, cold disk, HTTP fetch time, and export time.

Record useful decoded MiB/s, wire MiB/s, CPU, allocations/byte, peak RSS/heap,
post-GC retained heap with live connections, page-cache/disk effects, p50/p95/p99
control and transfer latency, cancellation latency, retransmitted bytes, fairness,
and cleanup time. Measure steady state and saturation; do not infer peak memory
from a forced-GC delta. Set deployment SLOs only after a baseline exists.

Performance acceptance should require bounded memory independent of total object
size under the supported cap, no progressive retained-heap growth across repeated
distinct reads/transfers, timely control cancellation under load, and exact bytes
under every fault case. A reported throughput win with missing privacy or integrity
cases is not an acceptable result.

## Validation of this assessment and remaining uncertainty

The investigation read the receiver, both sender implementations, relevant pinned
sender source, proxy sizing/extraction, object-resource gap, raw transport logging,
Antigravity fan-out, DuckDuckGo HTTP/fetch/image source, owned protocol types, and
related local records. It researched the standards and comparison designs listed
above. Source findings are distinguished from unimplemented proposals and
reported sibling experiments throughout.

Documentation gates and structured-example checks are recorded in the task
handoff after execution. They establish document naming, links, formatting, and
example consistency, not product correctness. No implementation test or benchmark
has been run for this design.

Still unverified: production transfer consumers/rates, selected SDK retention
behavior, exact future module dependency graph, native endpoint and filesystem
semantics for the proposed engine, actual host image compatibility, achievable
throughput and memory ceilings, and origin-cache effectiveness. These are explicit
qualification work, not gaps to paper over with an optimistic guarantee.

**Bottom line:** redesign HFSC as a byte-exact, authorized object-transfer engine
with explicit publication and export adapters. Keep the initial session small by
returning references, not by hiding bytes in logs or unaddressable telemetry rings.
DuckDuckGo's original-image fetch is a concrete pilot that exercises the full
contract: source safety, streaming, commit, link, optional read/export, and expiry.
