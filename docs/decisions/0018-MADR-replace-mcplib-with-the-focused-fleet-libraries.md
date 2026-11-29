---
status: superseded by 0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md
date: 2026-11-29
decision-makers: MagicTools owner
consulted: go-mcp-lib, go-llmprovider-sdk, go-selfupdate-lib maintainers
informed: mcplib maintainers; fleet consumers
---
# Replace the mcplib dependency with go-llmprovider-sdk, go-selfupdate-lib and go-mcp-lib

> Superseded 2026-11-29 by
> [0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md](0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md):
> the owner narrowed the work to the go-llmprovider-sdk adoption, with
> maximal SDK adoption and a proven migration map. This record's
> MCP-runtime findings (untagged go-mcp-lib, missing helpers, contested
> canonical surface) remain the record of that question; its phased
> provider approach is replaced by 0019's fuller one.

## Context and Problem Statement

MagicTools requires `github.com/maccavelli/mcplib v1.4.1` (`go.mod:104`). The
fleet is splitting mcplib into focused libraries, and the owner wants
MagicTools to consume the focused libraries instead of mcplib:

* `github.com/maccavelli/go-llmprovider-sdk` — LLM provider adapters and the
  configuration wizard;
* `github.com/maccavelli/go-selfupdate-lib` — self-update and service
  lifecycle;
* `github.com/maccavelli/go-mcp-lib` — the MCP runtime (server, client,
  codec, protocol types, transport).

Facts, read on 2026-11-29 at MagicTools HEAD `40ecd45`:

* **go-selfupdate-lib is already the source.** `go.mod:19` requires
  `go-selfupdate-lib v1.26.3`; every service-lifecycle file in
  `cmd/mcp-server-magictools` imports it directly. No file imports
  `mcplib/selfupdate`. This leg of the replacement is already done.
* **23 Go files import mcplib**, in three surfaces:
  * `mcplib/llmprovider` — `internal/llm/{pool,provider}.go`,
    `internal/intelligence/hydrator.go`, `internal/provider/catalog.go`,
    `cmd/mcp-server-magictools/config.go`, plus tests;
  * `mcplib/wizard` and `mcplib/logging` —
    `cmd/mcp-server-magictools/{config,pterm_prompter}.go`,
    `internal/logging/logging.go` (`MaskSecret`, `RedactString`);
  * root `mcplib` — `RecallClient`/`NewRecallClient`
    (`cmd/mcp-server-magictools/main.go`, `internal/handler/{handlers,io_helpers}.go`),
    `NewStdioPipeline` (`main.go:471`), `NewLogBuffer`
    (`internal/logging/buffer.go`), `RegisterDiagnosticTool`
    (`internal/handler/diagnostic_handlers.go`),
    `IsOptionalTelemetryField` (`internal/client/sync_save_helpers.go`),
    `StringValue` (`internal/handler/generate_audit_report.go`), and
    deprecated IO helpers covered only by `internal/util/io_test.go`.
* **mcplib itself decided the provider split.** mcplib
  `docs/decisions/0015-MADR-transfer-llmprovider-to-go-llmprovider-sdk.md`
  (`status: accepted`) transfers `llmprovider/` and `wizard/` to
  go-llmprovider-sdk and removes them from mcplib at v1.7.0. It names
  MagicTools as one of three importers that must migrate under its own
  record first. This MADR is that record.
* **go-llmprovider-sdk has released the packages** (latest local tag
  `v1.35.0`) but the API has materially evolved from the copy vendored in
  mcplib v1.4.1:
  * construction is `providers.New(id ProviderID, opts ...Option)`;
    package-level `NewProvider(name, apiKey, model string, ...)` is gone;
  * `ProviderOption` is now `Option`; `Descriptors()`/`DescriptorFor` are
    now `Registry.Descriptors()`/`Registry.Descriptor(id)` returning
    `Descriptor`, not `ProviderDescriptor`;
  * model discovery is `catalog.List(...)` or the `ModelLister` interface;
    package-level `ListAvailableModels` is gone;
  * `ThinkingProvider`, `ModelDiscoverer` and `GenerateWithRetry` have no
    exported equivalents; reasoning is a `Capabilities.Reasoning` support
    flag and retry is `WithRetry(p, RetryPolicy)`;
  * `MaskSecret`/`RedactString` live in `internal/redact` — **not
    importable** by consumers;
  * `wizard.ConfigureLLM`, `Result`, `Options`, `Prompter`, `Choice`,
    `NewTextPrompter` and the notify levels still exist, with evolved
    behavior (OAuth sign-in, base-URL flow).
* **go-mcp-lib does not carry the root-mcplib helpers MagicTools uses.**
  A whole-repository search finds no `RecallClient`, `LogBuffer`,
  `RegisterDiagnosticTool`, `StdioPipeline`, `IsOptionalTelemetryField`,
  `StringValue`, `MaskSecret` or `RedactString` in go-mcp-lib. Its surface
  is `mcp` (server/client/registration/middleware), `protocol` (wire
  types), `codec`, `transport`, `schema`, and the `mcpgen` tool.
* **go-mcp-lib has no release tag.** Its module path is
  `github.com/maccavelli/go-mcp-lib`, HEAD `be8bbcf`, and it pins the
  official SDK `v1.8.0` where MagicTools pins `v1.6.1` (`go.mod:20`). Its
  `mcp.NewServer`/`AddTool` API differs from the official SDK API
  MagicTools constructs today, so consuming it is a host rewrite, not an
  import swap.
* **mcplib's own direction conflicts with a full exit.** mcplib
  `docs/decisions/0018-MADR-make-mcplib-the-canonical-mcp-sdk-surface.md`
  (`status: proposed`) proposes `mcplib/v2` as the fleet's canonical MCP
  surface, while go-mcp-lib
  `docs/decisions/0002-MADR-build-schema-driven-mcp-framework.md` builds a
  parallel owned runtime. Which library owns the fleet's MCP surface is
  not settled by either record.
* **Open configure plans depend on mcplib release gates.**
  [0002-PLAN-make-configure-truthful-secret-safe-and-testable.md](0002-PLAN-make-configure-truthful-secret-safe-and-testable.md)
  pins an mcplib v1.3.0 wizard-metadata release that has been overtaken
  (tree is on v1.4.1; go-llmprovider-sdk is on v1.35.0). This decision
  changes which repository that plan's shared-wizard work targets.

## Decision Drivers

* One home per concern: provider adapters, self-update, and MCP runtime
  each come from the library that owns them.
* MagicTools must not be the importer that blocks mcplib's accepted
  provider removal at v1.7.0.
* No dependency may be added without a MADR naming it (repository rule).
* Migrations must be independently verifiable; a host rewrite must not be
  smuggled into an import swap.
* The fleet's canonical MCP surface is contested; MagicTools should not
  bet its host on an untagged, unsettled library.

## Considered Options

* Full replacement now: migrate all three surfaces, port the missing
  root-mcplib helpers into MagicTools, and rewrite the host onto
  go-mcp-lib
* Phased replacement: migrate providers/wizard to go-llmprovider-sdk and
  confirm go-selfupdate-lib now; keep root mcplib for MCP runtime and
  helpers until go-mcp-lib is tagged and the missing-helper and host
  questions are decided
* Stay on mcplib and wait for mcplib/v2

## Decision Outcome

Chosen option: "Phased replacement", because the provider leg is already
decided by mcplib's accepted transfer MADR and is executable today, while
the MCP leg depends on an untagged library, eight helper APIs that exist
nowhere else, and a host rewrite whose target is disputed by mcplib's own
proposed canonical-surface MADR.

The decision, in three parts:

1. **go-selfupdate-lib** (already in force): remains the sole source of
   self-update and service lifecycle. No change; recorded here so the
   dependency has its naming MADR.
2. **go-llmprovider-sdk** (execute on approval): replace every
   `mcplib/llmprovider` and `mcplib/wizard` import with
   `go-llmprovider-sdk` at a pinned released tag, adapting MagicTools to
   the new construction, registry, discovery, retry, and capabilities
   API. `MaskSecret`/`RedactString` move into a MagicTools-owned
   `internal/redact` package copied from mcplib's `logging` sources with
   attribution, because the SDK keeps them internal.
3. **go-mcp-lib** (deferred, gated): the root-`mcplib` import stays until
   a follow-up amendment resolves all of:
   * go-mcp-lib publishes a release tag;
   * the home of `RecallClient`, `LogBuffer`, the diagnostic tool, the
     stdio pipeline, and the small helpers is decided (port into
     MagicTools vs. upstream into go-mcp-lib);
   * the canonical-MCP-surface conflict between mcplib 0018 (proposed)
     and go-mcp-lib 0002 is settled by the fleet, or the owner explicitly
     chooses go-mcp-lib for MagicTools regardless;
   * the official-SDK v1.6.1 → v1.8.0 bump and the host rewrite onto
     `mcp.NewServer` are scoped in their own plan phases.

This MADR supersedes none of the existing records but amends the context
of [0002-PLAN-make-configure-truthful-secret-safe-and-testable.md](0002-PLAN-make-configure-truthful-secret-safe-and-testable.md):
its mcplib release gate R1 and Phase 1 target go-llmprovider-sdk, not
mcplib. That plan is still `proposed`; the amendment is made when it is
next revised, before execution.

### State table

| Input / state | Treatment |
| --- | --- |
| `mcplib/llmprovider` import in production code | decided — replaced by `go-llmprovider-sdk` equivalents; pinned by `TestNoMcplibProviderImports` (source scan) and provider contract tests |
| `mcplib/wizard` import | decided — replaced by `go-llmprovider-sdk/wizard`; pinned by the same source scan and scripted wizard tests |
| `mcplib/logging` `MaskSecret`/`RedactString` | decided — MagicTools-owned `internal/redact` copy; pinned by ported mask/redact unit tests incl. sentinel-secret cases |
| `go-selfupdate-lib` usage | decided — unchanged, already sole source; pinned by existing service tests |
| Root `mcplib` helpers (`RecallClient`, `LogBuffer`, diagnostic, stdio pipeline, small helpers) | out of scope — no go-mcp-lib equivalent exists; deferred to a gated amendment |
| Host server/client construction on official SDK v1.6.1 | out of scope — host rewrite and SDK bump belong to the gated MCP phase |
| go-mcp-lib untagged HEAD | decided — no pseudo-version or `replace` is committed; the MCP phase cannot start before a tag; pinned by plan gate M0 |
| Provider absent from SDK registry (e.g. a menu-listed ID) | decided — catalog/contract tests fail at build-time test run, same gate as today's `internal/provider/contract_test.go` |
| Wizard behavioral drift (OAuth, base-URL flow) | decided — scripted prompter tests re-baselined against the SDK wizard; PTY smoke test required before phase exit |
| Old `mcplib` requirement left in `go.mod` after provider phase | decided — remains, because root imports remain; removal is the final MCP phase's exit criterion |
| Fleet canonical-surface conflict (mcplib 0018 vs go-mcp-lib 0002) | open — owner/fleet ruling required before the MCP phase; this record stays `proposed` until the provider phase's rows are approved and this row is ruled or explicitly deferred |

## Consequences

* Good, because MagicTools stops blocking mcplib's accepted v1.7.0
  provider removal.
* Good, because provider features (OAuth sign-in, catalog discovery,
  rate-limit observation) arrive from the library that develops them.
* Good, because the risky host rewrite is separated from the mechanical
  provider migration and can be reviewed alone.
* Bad, because MagicTools depends on both mcplib and go-llmprovider-sdk
  during the interim, and mcplib v1.4.1's vendored provider copy lingers
  in the module graph until the MCP phase completes.
* Bad, because the SDK API changes (registry construction, capabilities,
  retry) touch `internal/llm`, `internal/provider`,
  `internal/intelligence`, and the wizard adapter — this is not a
  rename-only diff.
* Bad, because `internal/redact` is a fork of library code that must be
  kept in sync manually until a library exports it.

## Confirmation

* A source scan test proves no production file imports
  `mcplib/llmprovider`, `mcplib/wizard`, or `mcplib/logging` after the
  provider phase.
* `go.mod` requires `go-llmprovider-sdk` at an exact released tag; no
  `replace` directive for it exists.
* `internal/provider/contract_test.go` passes against the SDK registry:
  every advertised tier/provider constructs through the real runtime
  consumers.
* Ported redaction tests prove sentinel secrets are masked identically to
  the mcplib implementation.
* `go test ./...`, `go vet ./...`, `make lint`, and the race suite pass
  at the provider phase's exit.
* The MCP phase does not begin without a recorded amendment resolving
  the state table's open row.

## Pros and Cons of the Options

### Full replacement now

* Good, because one effort removes mcplib entirely.
* Bad, because go-mcp-lib is untagged; the repository would commit a
  pseudo-version or local replace against fleet release discipline.
* Bad, because eight helper APIs must be ported or upstreamed first, and
  the host rewrite onto an API disputed by mcplib 0018 could be wasted
  work.

### Phased replacement

* Good, because each phase is independently verifiable and revertible.
* Good, because it matches the fleet's own accepted sequencing (mcplib
  0015: importers migrate before removal).
* Neutral, because the interim dual dependency is visible in `go.mod`
  and bounded by the final phase's exit gate.
* Bad, because the mcplib requirement survives longer.

### Stay on mcplib and wait for mcplib/v2

* Good, because no migration cost is paid twice.
* Bad, because it contradicts the owner's direction and mcplib's accepted
  provider-removal decision, and mcplib/v2 is itself only proposed.

## More Information

* mcplib `docs/decisions/0015-MADR-transfer-llmprovider-to-go-llmprovider-sdk.md`
  (accepted; sibling repository `../mcplib`, cited by repository and name
  because a relative link cannot reach it).
* mcplib `docs/decisions/0018-MADR-make-mcplib-the-canonical-mcp-sdk-surface.md`
  (proposed; sibling repository).
* go-mcp-lib `docs/decisions/0002-MADR-build-schema-driven-mcp-framework.md`
  and `docs/decisions/0014-MADR-organize-mcp-runtime-package.md` (sibling
  repository `../go-mcp-lib`).
* go-llmprovider-sdk `docs/decisions/0002-MADR-migrate-llmprovider-from-mcplib.md`
  (accepted; sibling repository `../go-llmprovider-sdk`).
* Implementation: [0018-PLAN-replace-mcplib-with-the-focused-fleet-libraries.md](0018-PLAN-replace-mcplib-with-the-focused-fleet-libraries.md).
