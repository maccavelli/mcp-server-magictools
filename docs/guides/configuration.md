# Configuration

MagicTools uses three YAML files. `init` creates them with extensive inline
comments; this guide explains precedence, active runtime behavior, and the
places where generated comments currently diverge from implementation.

## File locations and precedence

The primary configuration path resolves in this order:

1. `--config /path/to/config.yaml`
2. `MCP_MAGIC_TOOLS_CONFIG`
3. `MCP_MAGIC_TOOLS_CONFIG_DIR`
4. The operating system's user configuration directory

For YAML, `servers.yaml` and `tool_overrides.yaml` live beside the selected
`config.yaml`. Legacy JSON is accepted by `serve` only; its companion files
remain in the default config directory.

| OS | Default configuration directory |
| :--- | :--- |
| Linux | `~/.config/mcp-server-magictools/` |
| macOS | `~/Library/Application Support/mcp-server-magictools/` |
| Windows | `%APPDATA%\mcp-server-magictools\` |

## `config.yaml`

All application settings are nested under `configuration`. A practical lexical
search configuration is:

```yaml
configuration:
  maxResponseTokens: 5000
  tokenSpendThresh: 1500000
  lruLimit: 2048
  validateProxyCalls: true
  logLevel: INFO
  mcpLogLevel: INFO
  logFormat: json
  scoreThreshold: 0.3
  scoreFusionAlpha: 0.5
  strictGates: false
  vectorMinCosine: 0.72
  bm25MinNormalized: 0.15
  disableSearchFallback: true
  pinnedServers: []
  trustServers: []
  squeezeBypass: []
  ringBufferTargets: []
  intelligence:
    provider: ""
    model: ""
    api_key: ""
    vector_enabled: false
    shared_llm_enabled: false
```

The generated template is the authoritative field catalog, but read the
[known drift](#known-configuration-drift) before relying on its comments.

`maxResponseTokens` is the inline `json:data` budget for tools the gateway
renders. The default is 5000 tokens when the key is absent. `0` means
optimisation off. Integers from 1 to 6000 are that budget, at four characters
per token, and the cap is 6000 tokens (24,000 bytes). Any other value is
rejected. An unknown key in `config.yaml`, or inside the IDE overlay's
`configuration` object, is warned once per key and source and listed in
`self_check` as `config.unknown_keys` (`key` and `source`, where source is
`config.yaml` or `ide_overlay`). A stale `squeezeLevel` is an unknown key.
Tools that declare a format enum are exempt.

### LLM and embedding providers

Keys go only in the key fields: `intelligence.api_key`, `thinking_api_key` and
`embedding_api_key`. The URL fields (`api_url`, `thinking_api_url` and
`embedding_api_url`) must hold no credential. User information (`user@host`) and
query strings are refused when the configuration loads. So is an `@` in the path
of a URL that has a port; write it as `%40`. A secret placed in a URL's path or
`#fragment` is not detected, and a request error can quote it.

The wizard derives generative-provider choices from the
`go-llmprovider-sdk` registry and currently supports Gemini, Claude, OpenAI,
Grok, OpenCode Zen, OpenCode Go, Hugging Face, Kilo, Together, and Ollama for
fast/thinking tiers. Embeddings support Gemini, OpenAI, Ollama, and Voyage.

Run:

```bash
mcp-server-magictools configure
```

`configure` refuses a missing config, a symlink, or a path it cannot read, and
it writes nothing. `--force` and `--non-interactive` are rejected. Create the
files with `init` first. `init` creates missing files and does not replace
existing ones. `init --force` prompts first, or takes `--yes` when stdin is
not a terminal. A confirmed reset writes a timestamped owner-only backup in
the config directory, does not overwrite an earlier backup, restores files
already replaced when a later replacement fails, and refuses a symlink or a
directory. Both `init` and `configure` reject a `.json` primary path before
they write. `serve` still accepts a legacy JSON primary path.

`intelligence.max_rpm` caps shared-backplane requests per minute. An explicit
`0` is unlimited. The generated template writes `30`. When the key is absent
the process loads 60 requests per minute, and a negative value also runs at
60 per minute. The running limiter stays at the value from process start
until that process restarts.

The wizard can fetch live model lists, falling back to a built-in catalog when
discovery fails. It stages changes in memory and atomically writes only when
**Save and Exit** is selected. API keys written by the wizard are plaintext in
the owner-readable YAML file.

A tier's credential kind is persisted as `auth_kind` (and
`thinking_auth_kind`): empty or `api_key` keeps the literal key in YAML;
`oauth` keeps the session in the owner-only `tokens/` directory beside
`config.yaml` and writes no token to YAML; `vendor_cli` records
`vendor_auth_path` and reads the vendor CLI's auth file on every request.
A Kilo organization or Claude workspace chosen during sign-in is persisted
as `organization` / `workspace`. See
[0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md](../decisions/0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md).

## `servers.yaml`

Each entry describes one stdio MCP child:

```yaml
servers:
  - name: example
    command: /absolute/path/to/mcp-server-example
    args:
      - serve
    env:
      EXAMPLE_SETTING: value
    disabled_tools:
      - dangerous_tool
    memory_limit_mb: 2048
    gomemlimit_mb: 1536
    max_cpu_limit: 2
    deferred_boot: true
    disabled: false
```

- `name` becomes the tool namespace, such as `example:tool_name`.
- `command` should be absolute; `args` and `env` are passed to the child.
- A sub-server that needs another service's URL reads it from its own
  environment: set it in that server's `servers[].env`.
- `$VAR` and `${VAR}` are expanded in server environment values on every OS.
- `disabled_tools` removes selected downstream tools from discovery.
- `gomemlimit_mb` injects `GOMEMLIMIT` into Go servers.
- `max_cpu_limit` maps to `GOMAXPROCS` for Go servers.
- Linux can additionally enforce memory/CPU through cgroups when available;
  other platforms treat `memory_limit_mb` primarily as metadata.
- `deferred_boot` moves startup out of the readiness-critical group, but the
  current implementation still starts it after critical boot rather than
  waiting for first invocation.
- `disabled` is honored by `wake_servers` and config-transition handling. The
  current initial boot path does not filter it, which is a known defect.

The generated file contains twelve disabled examples with placeholder paths.
Delete entries you do not need and correct paths before enabling the rest.

## `tool_overrides.yaml`

Override a discovered tool description without changing its server:

```yaml
overrides:
  example:
    tool_name:
      description: "A locally curated description."
```

Overrides are applied during indexing and hot-reloaded.

## Runtime changes and reload behavior

`config.yaml`, `servers.yaml`, and `tool_overrides.yaml` use file-system watches
plus a 30-second polling fallback. Server additions, removals, and mutations
are reconciled at runtime.

Important exceptions and side effects:

- The in-memory `logFormat` value updates on reload. Rebuilding the slog
  handler still needs an orchestrator restart.
- Changing `mcpLogLevel` restarts the managed fleet.
- Fast and thinking provider settings stay as they were at process start
  until the process is restarted.
- The shared LLM backplane listener, port, and limiters stay as they were
  at process start until the process is restarted.
- The vector engine (embedding provider, model, URL, dimensions, and
  `vector_enabled`) stays as it was at process start until the process is
  restarted. `vectorMinCosine` is a search gate and does apply at runtime.
- `update_config` accepts `vector_enabled` but does not rebuild the running
  engine. That key's result says restart required.
- `update_config` exposes only the keys declared in its MCP schema, even though
  the internal updater accepts a few additional names.

The MCP-exposed keys are `logLevel`, `mcpLogLevel`, `maxResponseTokens`, `logFormat`,
`scoreThreshold`, `confidenceGap`, `validateProxyCalls`, `pinnedServers`,
`trustServers`, and `squeezeBypass`.

## Environment variables

### Direct runtime variables

| Variable | Purpose |
| :--- | :--- |
| `MCP_MAGIC_TOOLS_CONFIG_DIR` | Override the configuration directory |
| `MCP_MAGIC_TOOLS_CONFIG` | Override the exact primary config path |
| `MCP_MAGIC_TOOLS_DB_PATH` | Override the Badger directory |
| `MCP_SESSION_TIMEOUT_SECONDS` | Service IDE idle timeout; default 7200 seconds |
| `MCP_SERVICE_MODE` | Select service listeners; set by service definitions |
| `MCP_ENDPOINT_IDE_PORT` | IDE HTTP bind; default `localhost:48080` |
| `MCP_ENDPOINT_LLM_PORT` | LLM bind; default `127.0.0.1:48081` |
| `MCP_ENDPOINT_ALLOW_NONLOOPBACK` | Permit an otherwise rejected remote bind |
| `MCP_SOC_URL` | Socratic HTTP MCP endpoint |
| `GEMINI_API_KEY` | Gemini credential |
| `OPENAI_API_KEY` | OpenAI credential |
| `CLAUDE_API_KEY` | Anthropic credential |
| `VOYAGE_API_KEY` | Voyage embedding credential |
| `MAGICTOOLS_BADGER_GC_INTERVAL` | Badger value-log GC interval; default `30m` |

Viper also enables `MAGIC_TOOLS_*` overrides, replacing nested dots with
underscores. Because all YAML settings sit below `configuration`, validate any
deep override against actual startup behavior before relying on it. The example
printed by `showvars` omits that nesting and is currently misleading.

## Known configuration drift

- Several normalization comments and fallback defaults disagree with the
  generated template.
- Root help labels the default log under the config directory as
  `magictools.log`; runtime actually uses the cache directory and
  `magictools_debug.log`.
- `showvars` advertises an incorrectly flattened deep Viper example.

These are audit findings, not recommended configuration behavior. Until they
are fixed, prefer the wizard and verify effective behavior through logs and the
dashboard when changing advanced ranking weights.
