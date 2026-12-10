# MCP tools and orchestration

MagicTools registers 18 native tools. It also exposes tools, prompts, and
resources discovered from managed servers through namespaced routing.

## Tool discovery and execution

The normal two-step flow is:

1. Call `align_tools` with intent to obtain ranked tool URNs.
2. Call `call_proxy` with a selected URN and schema-conforming arguments.

`align_tools` combines Bleve BM25 results with HNSW semantic results when the
vector engine is available. If it receives arguments, a single sufficiently
dominant result may execute inline only when its server appears in
`trustServers`. Leaving `trustServers` empty keeps discovery and execution
separate.

`call_proxy` validates arguments against the discovered input schema by default.
Set `validateProxyCalls: false` only for diagnosing incompatible schemas.

### Schemas `align_tools` returns

Each downstream tool's contract is the schemas it declares. The sub-server's
Go types define those schemas. This gateway stores, refreshes, and checks them
without importing the server's types. `call_proxy` is one generic tool, so its
own entry declares no output schema. The target tool's schemas are what
`align_tools` serves. The decision is
[0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](../decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md).

`align_tools` returns the input schema stored for each matched URN. Pass
`full_schema: true` before the first `call_proxy` for that URN, and build
arguments from the schema it returns. With that flag set, and when the stored
record has an output schema, the description prints `OutputSchema` after
`InputSchema`. A tool that declares none omits that block.

Those records refresh when the sub-server connects and when it sends
`notifications/tools/list_changed`, as well as at boot and on `sync_servers`
or `reload_servers`. The stored hash covers the tool name, description, input
schema, and output schema, so a change to only the output schema rewrites the
record on the next refresh. After a respawn, the schema `align_tools` serves
is the one written by that refresh. A separate `sync_servers` call is not
required for the refresh to run.

When `call_proxy` itself boots the server and that boot takes a millisecond or
more, it resolves the URN again and validates against the record written
during the boot. A boot under one millisecond keeps the pre-boot record for
that call.

## Fleet lifecycle tools

| Tool | Behavior |
| :--- | :--- |
| `sync_servers` | Connect and index all or selected managed servers |
| `wake_servers` | Start offline non-disabled servers and ping the fleet |
| `reload_servers` | Restart all or selected active managed processes |

Configuration watches also reconcile additions, removals, enable/disable
transitions, and changes in `servers.yaml`.

## Discovery and proxy tools

| Tool | Behavior |
| :--- | :--- |
| `align_tools` | Rank tools for natural-language intent; optionally inline-execute a trusted high-confidence match |
| `call_proxy` | Execute a namespaced downstream tool by URN |
| `list_tools` | List tools from one downstream server |
| `semantic_similarity` | Compare or index semantic content through the embedding/vector subsystem |
| `query_compliance` | Search indexed compliance artifacts; uses vector search or Recall fallback |

Downstream tools use the `server:tool` namespace in URNs. The exposed dynamic
tool list is generated from indexed schemas rather than a hard-coded catalog.

## Diagnostics and configuration tools

| Tool | Behavior |
| :--- | :--- |
| `get_internal_logs` | Query recent internal log material |
| `get_session_stats` | Report current session activity |
| `get_health_report` | Summarize fleet and subsystem health |
| `analyze_system_logs` | Analyze logs for operational patterns |
| `update_config` | Persist and apply an allow-listed runtime setting |
| `self_check` | Audit database, cache, and internal buffer state. `config.unknown_keys` lists `{key, source}` from the latest load (`config.yaml` or `ide_overlay`), and is empty when there are none |

The schema-exposed `update_config` keys are documented in
[Configuration](configuration.md#runtime-changes-and-reload-behavior).

## Pipeline tools

| Tool | Behavior |
| :--- | :--- |
| `execute_pipeline` | Compose a dry-run DAG or continue/reject an existing pipeline session |
| `validate_pipeline_step` | Validate a proposed pipeline stage |
| `cross_server_quality_gate` | Aggregate cross-server review evidence |
| `generate_audit_report` | Produce a report from pipeline execution evidence |

All four tools are registered unconditionally, but calls are gated until
`recall`, `brainstorm`, and `go-modernizer` are all healthy. Without that trio,
they return a `pipeline_disabled` result.

The `execute_pipeline` safety flow is intentionally two-stage:

1. Submit `intent`, `target`, and `dry_run: true` to compose and store a plan.
   The result returns a server-issued `session_id`, its 24-hour expiry, and the
   approval disclosure: approval covers the analysis stages, not file writes.
   Mutating stages are added at run time, after the reporting stage, when the
   Socratic verdict and the analysis call for them. A plan holding a mutating
   stage is shown but not stored.
2. Review the plan and either continue using its `session_id` alone, or reject
   it by sending the `session_id` with `reject: true`. A continuation runs the
   exact stored plan; a repeated continuation never re-runs. A stored plan whose
   tool no longer resolves is refused before anything runs (`plan_stale`).

The `pipeline-start` MCP prompt instructs the client to preserve structured
artifact paths and obtain explicit user confirmation of intent, target, and
blast radius before continuing. Pipeline implementation is Go-oriented and can
invoke the Go toolchain for build validation. Set `MCP_GO_BIN_PATH` where the
managed process cannot discover `go` on `PATH`. Without that variable, the
newest `go*` directory under the home directory's `sdk` folder is used before
the other fixed locations and `PATH`.

## Presentation and bypass

A downstream tool owns its presentation when its resolved input schema declares
a string property named `format` with a non-empty `enum`. For those tools the
gateway forwards `content` and `structuredContent` as received, apart from
orchestrator-signal removal and the response safety caps. This applies whether
the call supplies `format` or lets the downstream tool use its default. A
property without a string type or enum does not claim presentation ownership.

On that pass-through, `structuredContent` is checked against the stored output
schema when the record has one. The compiled schema is cached by a hash of the
schema. A violation is still forwarded: the sub-server owns the data, and
rejecting the call would hide the result. The gateway logs a warning and sets
`_diagnostics.output_schema_violation` to the first failing location. Content
that conforms, a tool that declares no output schema, and a result with no
`structuredContent` leave that field unset.

For other successful tools with structured content, the gateway renders the
content once. A rendering
replaces one text block whose JSON is semantically equal to the structured
content; distinct text, image, and resource blocks remain. If the rendering
would be larger than the matching JSON block, the original block remains.
Structured-only results gain one rendering. A text block containing only an
orchestrator signal is removed rather than returned as `{}`.

The response cache stores the raw downstream result. Cache hits apply the
current presentation and bypass policy instead of returning a previously
processed result. A declaring tool also skips presentation-changing ring-buffer
interception; size caps and raw-resource offload still apply.

`call_proxy` and inline `align_tools` accept a top-level
`bypass_minification: true`. The `squeezeBypass` configuration list can also
select a server or URN; namespaced calls use that configuration source. Bypass
keeps the downstream content and structured content without adding a Markdown
or JSON fence. Its text cap is **192,000 bytes**, eight times the normal
24,000-byte cap. Placing `bypass_minification` inside `arguments` does not
control the gateway; that key is forwarded to the downstream tool unchanged.

The result's `_diagnostics` metadata reports:

| Field | Meaning |
| :--- | :--- |
| `raw_bytes` | Text bytes plus marshalled structured content before presentation, after signal removal |
| `post_bytes` | The same measurement over the final response |
| `squeeze_ratio` | `post_bytes / raw_bytes`, or 1 when the raw size is zero |
| `minified` | Whether gateway minification ran; false for bypass and sub-server-owned presentation |
| `presentation` | `"sub-server"` for a declaring tool, otherwise `"gateway"` |
| `output_schema_violation` | On a pass-through that violates the stored output schema, the first failing location. Absent when the content conforms, no output schema is stored, or there is no `structuredContent` |

On non-bypass calls, oversize structured content on the presentation
pass-through path is saved raw, removed from the response, and identified by a
raw-resource footer. See
[Raw output resources](#raw-output-resources). The implementation decision and
state matrix are in
[0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md](../decisions/0030-MADR-stop-the-proxy-duplicating-payloads-and-honour-the-sub-servers-presentation.md).

## Raw output resources

Large proxied results can be transformed or summarized to protect the client
context. MagicTools stores the original result in Badger and returns a URI with
this template:

```text
mcp://magictools/raw/{id}
```

Reading that resource returns the full stored output. The resource is local to
the datastore and disappears if the relevant data is wiped.

## Prompts and downstream namespaces

MagicTools owns one native prompt, `pipeline-start`. Prompt and resource
middleware also routes namespaced capabilities from downstream servers. Exact
downstream availability is runtime-dependent: it reflects enabled servers,
successful handshakes, disabled tool lists, and health state.

## Security considerations

- Treat `trustServers` as an execution authorization boundary.
- Keep schema validation enabled.
- Review a pipeline dry run before continuation.
- A proxied tool inherits the filesystem, network, and credential capabilities
  granted to its managed server process; MagicTools is not a sandbox.
- Keep the service endpoint loopback-only. See
  [Operations and security](operations-and-security.md).
