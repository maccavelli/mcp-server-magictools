# Architecture

How this repository is put together, as it is now. This file carries no
history and no rationale — when you want to know *why* something is this
way, the decision records under [decisions/](decisions/) hold the argument,
and [README.md](README.md) points at the ones people ask for most.

## What it is

MagicTools is a local MCP orchestrator. The module is
`github.com/maccavelli/mcp-server-magictools`. The entrypoint is
`cmd/mcp-server-magictools`. Orchestrator packages are under `internal/`.
Install scripts are under `scripts/`. Operator guides are under
`docs/guides/`. One documentation tree, `docs/`, covers the product.

## Tree

```text
README.md                                        repository entry; links to docs/README.md
CLAUDE.md                                        the one project instruction file, read by every agent
AGENTS.md                                        symlink to CLAUDE.md, for harnesses that read AGENTS.md
.claude/rules/madr-and-plan-skill.md             Claude pointer: load madr-and-plan-writing, and the mutate gate
.claude/.gitignore                               keeps Claude's settings.local.json out of git
.grok/rules/madr-plan-before-mutating-work.md    Grok pointer
.codex/rules/madr-plan-before-mutating-work.md   Codex pointer
.kilo/agent/madr-and-plan-skill.md               Kilo pointer
.kilo/.gitignore                                 keeps Kilo's node_modules, lockfiles and agent-manager.json out of git
.opencode/rules.md                               OpenCode pointer
opencode.json                                    tells OpenCode to read .opencode/rules.md
.markdownlint-cli2.jsonc                         fleet Markdown lint: human style, plus the record profile
.gitattributes                                   LF line endings on every platform; common binary types marked binary
.gitignore                                       Python caches and scratch output, merged with this repository's own entries
scripts/check_records.py                         record and documentation checks; see Gates
scripts/magictools_smoke/                        configuration smokes CI runs against each release asset (0045)
fleet/                                           the nested fleet helper module; see The fleet module
docs/
  README.md                                      ToC and the "I want to…" matrix
  architecture.md                                this file
  decisions/                                     MADR/PLAN pairs
  reports/                                       numbered observations (created with the first report)
  guides/                                        unnumbered how-to documents (created with the first guide)
```

Where the repository has a `Makefile`, it also carries the `check-records` and `markdownlint` targets
that run the gates below.

## Gates

Run before every commit. A file that fails is not committed.

| Command | Checks |
| :--- | :--- |
| `python3 scripts/check_records.py --next` | Prints the next record number: one more than the highest anywhere in the repository, so a gap stays a gap. |
| `python3 scripts/check_records.py --check-all` | Record filenames and placement; MADR, PLAN and GATES pairing; MADR and PLAN frontmatter `status` and `date`, and each status against its kind's vocabulary; every relative link and `#anchor` in every record. Links in the root `README.md`, `docs/README.md`, `docs/architecture.md` and `docs/guides/`. No unfilled `{{…}}` slot in those files or in `CLAUDE.md`. |
| `npx --yes markdownlint-cli2@0.23.2` | Every Markdown file. Documents get the human style rules. MADRs and PLANs get the record profile: required sections in order, sequential steps, tagged fences, well-formed tables. |

`make check-records` and `make markdownlint` run the last two where the `Makefile` targets exist.

Git-ignored paths, and any directory whose name starts with `_` (a tree kept as a fallback after it was deprecated or moved), are outside every gate, including `--next`.

No gate checks links in `CLAUDE.md`, or in any `README.md` or `architecture.md` below the root tree.

## The fleet module

`fleet/` holds a second Go module, `github.com/maccavelli/mcp-server-magictools/fleet`, with its own `go.mod` and
`go.sum`. It is a library for the fleet's MCP servers, not part of the MagicTools binary: the root module does not
require it and imports none of its packages.

| Package | Holds |
| :--- | :--- |
| `fleet` | the module's package comment only |
| `fleet/cssa` | the telemetry and logging engine, with its sub-packages (`0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md`); unstable and unreleased until 0046's CS3 tag |
| `fleet/diagnostics` | a bounded, redacted copy of a server's own logs, served through the `get_internal_logs` tool |
| `fleet/hfsc` | the large-content engine: a content-addressed, TTL-bounded object store with publications, the `Validator` and `Deriver` hooks, and `(*Store).Derive` for cached image views (`fit-512`, `fit-1024`, `fit-1568`) |
| `fleet/hfsc/media` | the media `Validator` (class allowlist, sniff check, probes; a non-media body is `not_media`) and the image deriver; the only package that imports `golang.org/x/image` |
| `fleet/hfsc/httpsrc` | the safe HTTP source: the dial guard against special-purpose addresses (a committed IANA snapshot), redirect, timeout and size rules, always-verified TLS, and URL-free errors |
| `fleet/orchestrator` | detection of orchestrator-owned processes, and the orchestrator signal on tool results |
| `fleet/stdio` | the classification of how a stdio MCP server's run ended |

Versioning. The module is tagged on its own, as `fleet/vX.Y.Z`, starting at `fleet/v0.2.0`; it is pre-1.0, so a minor
version may break its API. [fleet/CHANGELOG.md](../fleet/CHANGELOG.md) has an entry per tag. A `fleet/v*` tag starts
no CI run and publishes nothing; only root `v*` tags do, and the `Makefile`'s version string reads root tags only
(`git describe --match 'v[0-9]*'`).

Dependencies. `fleet/go.mod` requires `github.com/maccavelli/go-mcp-lib` at a released tag with no `replace`, and has
the same `go` line as the root `go.mod` and no `toolchain` line. go-sdk reaches it only through go-mcp-lib.

Boundary. `scripts/fleet_boundary_check.py` holds the rules the compiler does not: the module path, the tagged core
requirement, no `replace`, no import of a MagicTools package outside `fleet/`, the root not requiring the module, no
direct go-sdk import under any build tag or GOOS, no `go.work`, the `go` line equal to the root's, and the `Makefile`
fleet lines. An import of a go-mcp-lib `internal/` package is refused by the compiler.

Gates. `./...` at the root does not descend into `fleet/`, so every root gate has a fleet line beside it: the
`Makefile` `test`, `race`, `fmt`, `vet` and `lint` targets each run their command a second time in `fleet/` with
`GOWORK=off`; CI's `go` job runs gofmt over `fleet`, a fleet tidy check, fleet vet and cgo-free tests, the consumer
smoke (`scripts/fleet_consumer_smoke.py`, a temporary module outside the tree that builds all four packages) and the
boundary check; the `go-native` job builds, vets and tests `fleet/` on macOS and Windows and runs the consumer smoke;
the `release` job runs `govulncheck ./...` over the fleet source. `scripts/ci_contract_check.py` fails if a later
edit drops one of these steps.

## Proxy response path

`call_proxy`, trusted inline `align_tools` execution, and namespaced calls share
`ProxyService.PostProcessResponse`. The response path removes orchestrator
signal blocks, records soft-failure diagnostics, applies the current bypass and
presentation policy, enforces text caps, and adds `_diagnostics` byte
measurements.

The resolved input schema determines presentation ownership. A string `format`
property with an `enum` passes downstream content through without gateway
rendering. Other structured results are rendered once, replacing a matching
JSON text block only when that does not increase its size. On non-bypass
pass-through calls, oversize structured content is stored through the
raw-resource store and removed from the inline result.

On a pass-through whose stored record has an `OutputSchema`, and whose result
carries `structuredContent`, that content is validated against the stored
schema. The compiled schema is cached under `output-schema:` plus the SHA-256
of the schema JSON. A violation does not reject the call. The payload is
forwarded, `_diagnostics.output_schema_violation` names the first failing
location, and a warning is logged. Conforming content adds no such field. A
record with no output schema is not checked.

Cacheable calls store a copy of the raw downstream result under the existing
response-cache key. Every hit is post-processed again, so changing the explicit
bypass flag, configuration bypass list, or presentation policy does not reuse a
stale rendering. Presentation ownership takes precedence over
presentation-changing ring-buffer interception.

The operator-facing contract is in
[MCP tools and orchestration](guides/mcp-tools.md#presentation-and-bypass).

## When tool schemas refresh

`align_tools`, `list_tools`, and argument validation read the stored tool records.
Each record is a `ToolRecord`. Sync copies the tool's declared input schema
into `InputSchema` and, when the tool declares one, its output schema into
`OutputSchema` (`json:"output_schema,omitempty"`). A tool that declares no
output schema leaves that field empty. `buildToolRecord` fills it from the
listed tool; the gateway does not import the sub-server's Go types.

`indexServer` writes those records at boot and when `sync_servers` or
`reload_servers` runs. A successful public connect also refreshes them: lazy
boot through `EnsureServerReady`, and a health-monitor restart, call
`RefreshServerTools` after the session is up. That re-lists the server's tools
and saves the batch through `parseAndSaveTools`. The connection `indexServer`
opens itself does not refresh again, so that path lists once.

`notifications/tools/list_changed` runs the same refresh. Refreshes for one
server share one in-flight call. An unchanged list writes nothing; the
composite hash covers name, description, input schema, and output schema. A
nil output schema is omitted from the hash, so a tool that declares none keeps
the hash it had before that field existed. A change to only the output schema
changes the hash and rewrites the record. A failed `tools/list` keeps the
existing records and logs a warning. A tool missing from the new list is
removed.

A proxied call that spends measurable time booting the server
(`bootLatency > 0`) resolves the URN again and validates the arguments, or
coerces and strips them when validation is off, before dispatch. A boot under
one millisecond reports zero and keeps the record resolved before the boot.

## What is not here

- CI. The gates run by hand before each commit.
- Secrets of any kind.
- The host layer, which each clone gets from the operator's machine, not from this repository:
  - the global `prepare-commit-msg` hook that writes commit messages;
  - the pre-push disclosure guard, where installed;
  - the user skills the pointers load (`madr-and-plan-writing`, `documentation-writing`);
  - each agent's permission settings.

- Operator configuration and the Badger datastore live in the operator's
  config and data directories, outside this repository.
- Downstream MCP servers are separate programs named from the operator's
  `servers.yaml`.
- Release binaries are produced by the tag workflow. `dist/` is gitignored
  local build output.
- `internal/forks/hnsw` is an internal package of this module derived from
  `github.com/coder/hnsw` v0.6.1 (CC0 1.0), with local fixes and their regression
  tests, linted and tested with the module. Its upstream README is excluded from
  markdownlint in this repository.
