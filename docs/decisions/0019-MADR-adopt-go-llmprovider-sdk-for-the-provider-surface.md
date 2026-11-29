---
status: accepted
date: 2026-11-29
decision-makers: MagicTools owner
consulted: go-llmprovider-sdk maintainers; prepare-commit-msg (reference consumer, read at 65d2292)
informed: mcplib maintainers; fleet consumers
---
# Adopt go-llmprovider-sdk v1.35.0 for every provider, wizard and provider-secret surface, and keep mcplib only for its MCP runtime

## Context and Problem Statement

MagicTools requires `github.com/maccavelli/mcplib v1.4.1` (`go.mod:104`).
The owner directs: replace the mcplib provider dependency with
`github.com/maccavelli/go-llmprovider-sdk`, adopt as much of the SDK as
possible, and ground every claim in the code. This record scopes that
work to the provider surface only; the MCP-runtime question is left
where [0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md](0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md)
recorded it, and this record supersedes 0018.

### Facts — MagicTools side (read at HEAD `40ecd45`, 2026-11-29)

Exactly **13 Go files** import `mcplib/llmprovider`, `mcplib/wizard` or
`mcplib/logging` (whole-tree grep):

| File | What it uses |
| --- | --- |
| `internal/llm/provider.go` | aliases `Provider` (`Name() string; Generate(ctx, prompt string) (string, error)`), `ModelDiscoverer`; re-exports `GenerateWithRetry` |
| `internal/llm/pool.go` | `NewProvider(name, key, model, opts...)` (`:474`), `WithHTTPClient`/`WithBaseURL` (`:481-487`), `ProviderOption`, error sentinels `ErrRateLimited`/`ErrProviderUnavailable`/`ErrAuthFailure` (`:25-27`), `ThinkingProvider` type-assert + `GenerateThinking` (`:495-497`), `provider.Name()` for audit labels (`:225-256`), plain-string `Generate` for fallbacks (`:251`), `len(text)/4` token estimate (`:503-505`) |
| `internal/intelligence/hydrator.go` | `NewProvider` twice: availability probe (`:362`) and per-model cascade init (`:389`); `llm.GenerateWithRetry` (`:462`) |
| `internal/provider/catalog.go` | provider-ID constants (`:27-35`), `DescriptorFor(id)` for Label/EnvVar/IsLocal/SupportsBaseURL (`:153-158`) and `StaticModels` (`:210-214`) |
| `cmd/mcp-server-magictools/config.go` | `wizard.ConfigureLLM` with `Options{Providers, Existing, AllowEnv, Discover, DiscoverLimit, NeedFallbacks}` (`:497-504`); `wizard.Result` fields Provider/APIKey/Model/BaseURL/Fallbacks only — **`res.Kind` is ignored**, so an OAuth or vendor-CLI result would persist an empty key; `DescriptorFor` (`:493`, `:565`), `ValidateOllamaURL` (`:579`), `logging.MaskSecret` (6 sites), dead `choiceToProvider` (`:588-601`) |
| `cmd/mcp-server-magictools/pterm_prompter.go` | implements `wizard.Prompter` (Select/MultiSelect/Confirm/Input/Secret/Notify); `Secret` delegates to `wizard.NewTextPrompter().Secret` (`:121-123`) |
| `internal/logging/logging.go` | `mcplogging.RedactString` once (`:437`, MCP log-notification path) |
| tests | `internal/llm/{llm,provider,pool,tier_dispatch}_test.go`, `internal/provider/{catalog,contract}_test.go`, `cmd/mcp-server-magictools/{config_extra,pterm_prompter}_test.go` — mocks implement the old two-method `Provider`; `llm_test.go` uses `NewOpenAI`/`NewClaude`; `pterm_prompter_test.go` uses `Descriptors()`/`DescriptorFor`/`StaticModels(id)` |

Root `mcplib` imports (`RecallClient`, `NewStdioPipeline`, `NewLogBuffer`,
`RegisterDiagnosticTool`, `IsOptionalTelemetryField`, `StringValue`, IO
helpers) are a **disjoint set of files** and stay untouched here.
`go-selfupdate-lib v1.26.3` is already the sole service-lifecycle source
(`go.mod:19`); nothing imports `mcplib/selfupdate`.

### Facts — SDK side (read at `../go-llmprovider-sdk` HEAD `c2dfd89`, tag inventory ends `v1.35.0` = `07298ac`)

`go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.0` resolves.
HEAD is one docs-only commit past the tag (diff touches no `.go` file),
so the local checkout's API is v1.35.0's API.

| mcplib v1.4.1 symbol MagicTools uses | SDK v1.35.0 equivalent | Evidence |
| --- | --- | --- |
| `llmprovider.NewProvider(name, key, model, opts...)` | `providers.New(id ProviderID, opts...)` with `WithAPIKey(key)`, `WithModel(model)` | `providers/providers.go:88-91`, `settings.go:102-117` |
| `ProviderOption` | `Option` (struct, not func) | `options.go` |
| `WithHTTPClient`, `WithBaseURL` | same names, `Option` type | `options.go:48,84` |
| `Provider` (`Name`, `Generate(ctx, string)`) | `Provider` (`ID() ProviderID`, `Capabilities()`, `Generate(ctx, *Request) (*Response, error)`); text via `GenerateText`/`Response.OutputText()` | `contract.go:15-24`, `convenience.go:12`, `item.go:152` |
| `ThinkingProvider.GenerateThinking` | `Request.Reasoning = &Reasoning{Effort, Budget}`; `Capabilities().Reasoning` is `Unsupported`/`BestEffort`/`Supported` | `contract.go:115-121,229-256`, `capabilities.go:5-16`; Claude `Supported`, Gemini `BestEffort` (provider sources) |
| `GenerateWithRetry(ctx, p, prompt, retries, delay)` | `WithRetry(p, RetryPolicy{MaxAttempts, BaseDelay, MaxDelay})` / `WithRetryNotify`; MaxAttempts counts the first try (retries+1) | `retry.go:19-31,110-131` |
| `ModelDiscoverer.DiscoverModels` | `ModelLister.ListModels` type-assert, or `catalog.List(ctx, id, src, opts...)` returning `Catalog{Recommended, Usable, Live, Err, Menu, Source}` | `contract.go:32-34`, `catalog/discovery.go:123-165,230` |
| `Descriptors()`, `DescriptorFor(id)`, `ProviderDescriptor` | `providers.Default()` → `Registry.Descriptors()`/`Registry.Descriptor(id)` → `Descriptor{ID, Label, EnvVar, DefaultBaseURL, SupportsBaseURL, IsLocal, RequiresAPIKey, AuthMethods, StaticModels, Notes}` | `registry.go:16-40,89-108`, `providers/providers.go:54-62` |
| `StaticModels(id)` | `catalog.Static(id)`; descriptor's `StaticModels` | `catalog/models_catalog.go:261` |
| `ValidateOllamaURL` | `catalog.ValidateOllamaURL` / `ValidateOllamaURLWith` | `catalog/discovery.go:1045-1053` |
| `ErrRateLimited`/`ErrAuthFailure`/`ErrProviderUnavailable` | same names, `llmprovider:` message prefix; `APIError{Kind, RetryAfter, ResetAt, ...}` carries server hints | `provider.go:79-81`, `api_error.go:151-171` |
| `wizard.ConfigureLLM`/`Result`/`Options`/`Prompter`/`Choice`/`NewTextPrompter`/levels | all exist; `Prompter` interface **unchanged** (six methods); `Result.Provider` is now `ProviderID`; `Result` drops `AccessToken`/`RefreshToken` (OAuth session lives only in `Options.TokenStore`), adds `Organization`, `Workspace`; `Options` adds `Registry`, `ModelLimit`, `Profile catalog.Profile`, `ProviderOptions`, `TokenStore auth.TokenStore`, `AgentName`, `Identity`, `LookupEnv` (nil now reads **nothing**, not `os.Getenv`), sign-in controls | `wizard/configure.go:37-64,69-311`, `prompter.go:62-115` |
| `wizard` orchestration refusal (`ErrOrchestrated`) | **removed** — SDK has no orchestration concept; caller decides | SDK `docs/decisions/0002-MADR-migrate-llmprovider-from-mcplib.md` §4 sixth amendment; grep finds no `Orchestrated` in SDK wizard |
| `logging.MaskSecret` | `internal/redact.MaskSecret` — **not importable**; mask.go is byte-identical to mcplib's bar the package clause | `diff` of the two files: package line only |
| `logging.RedactString` | `internal/redact.String` — **not importable**; the SDK redactor has evolved (anchor-gated patterns, 256 KiB bound, DSN redaction) beyond mcplib's 83-line version | `internal/redact/redact.go:607` (609 lines vs mcplib's 83) |
| `OptionsFromEnv` (metadata download) | **removed at v1.34.0** (`be6828e`); metadata is caller-supplied via `catalog.WithMetadata(ParseMetadata(...))`; a nil document leaves metadata empty | commit message; `catalog/model_metadata.go:258` |

Additional facts that shape the work:

* **Messages-route limit refusal.** Since `be6828e`, Claude and
  OpenCode-messages requests with no known model limit and no
  `WithMaxTokens` are refused with `ErrInvalidRequest`
  (`internal/wire/limit_refusal.go`). MagicTools today sets no
  `WithMaxTokens`; after migration it must, or supply metadata.
* **`WithModelProbes` defaults on**: `ListModels` on OpenAI/Claude/
  Gemini/Grok/Ollama sends one billed generation per probed model
  (`options.go:96` doc). The hydrator never lists; the wizard's
  `Discover: true` path does.
* **SDK `go.mod` says `go 1.27.4`** (SDK MADR 0077, accepted, for
  GO-2026-6859). MagicTools pins `go 1.26.11` / `toolchain go1.27.4`
  (record 0006). Adding the SDK raises MagicTools' effective `go` floor
  to 1.27.4 by module semantics; README (`:146`), the platform guide
  (`:131`) and `Makefile MOD_VERSION` (`:22`) state 1.26.11 and must
  change in the same commit.
* **New providers arrive free**: the SDK registry adds `together`
  (`providers/providers.go:49`); MagicTools' catalog omits it today.
* **A reference consumer exists**: `../prepare-commit-msg` (v1.29.0
  pin) drives `wizard.ConfigureLLM` with `TokenStore`, `AgentName`,
  `LookupEnv`, `ModelLimit: catalog.MaxListed`, persists
  `res.Kind`/`Organization`/`Workspace`, and builds providers with
  `WithTokenSource` (`internal/ui/setup.go:274-330`, `main.go:450`).
  Its `catalog.OptionsFromEnv` call predates the v1.34.0 removal and is
  not copied.
* mcplib's accepted transfer MADR (mcplib
  `docs/decisions/0015-MADR-transfer-llmprovider-to-go-llmprovider-sdk.md`)
  removes `llmprovider/` and `wizard/` at mcplib v1.7.0 and names
  MagicTools as an importer that must migrate first. This is that
  migration.

## Decision Drivers

* Maximal SDK adoption: construction, registry, catalog/discovery,
  retry, reasoning, error taxonomy, wizard flow, sign-in and token
  storage come from the SDK, not from local re-implementations.
* Every persisted credential kind must be constructible at runtime;
  today `res.Kind` is dropped on the floor.
* No behavior change may ride in unproven: each mapping above is pinned
  by a named test.
* MagicTools must stop blocking mcplib's accepted v1.7.0 removal.
* The MCP-runtime replacement stays out of scope (0018's findings
  stand; that decision is not re-opened here).

## Considered Options

* Minimal port: keep the local two-method `Provider` facade and string prompts, wrap SDK providers behind it, adopt only construction and descriptors
* Maximal adoption: replace the facade with the SDK contract end-to-end, adopt registry/catalog/retry/reasoning/usage, and adopt the wizard's credential kinds with a token store
* Stay on mcplib v1.4.1 until mcplib/v2

## Decision Outcome

Chosen option: "Maximal adoption", because the owner asks for as much of
the SDK as possible, the facade exists only to mirror an API the SDK
replaced, and half-adoption (ignoring `res.Kind`) is a live correctness
bug, not a style choice.

The decision, in parts:

1. **Pin `go-llmprovider-sdk v1.35.0`.** No pseudo-version, no replace.
   The `go` floor rises to 1.27.4 in the same commit; record 0006's
   pins are amended by this record (its rationale is untouched).
2. **`internal/llm` adopts the SDK contract.** `llm.Provider` becomes an
   alias of the SDK `Provider`; prompts become
   `Request{Input: []Item{MessageItem{Role: RoleUser, Text: prompt}}}`;
   text comes from `GenerateText`. Thinking dispatch becomes
   `Request.Reasoning` with a `Capabilities().Reasoning` check instead
   of a `ThinkingProvider` assertion. Retry becomes
   `WithRetry(RetryPolicy{MaxAttempts: retryCount+1, BaseDelay: retryDelay})`.
   Token accounting uses `Response.Usage` when the provider reports it,
   falling back to the existing estimate when it does not. Every
   provider is built with `WithMaxTokens` (8192, the SDK's own default,
   made explicit) so the Messages-route refusal cannot fire.
3. **`internal/provider` derives from `providers.Default()`.** The
   registry is built once per process (a `DefaultWith` result held by
   the catalog package); descriptors, labels, env vars, locality,
   base-URL support and static models come from it. `together` joins
   the generative tiers. Voyage and the embedding catalog stay local
   (the SDK has no embedding abstraction).
4. **The wizard adopts the SDK flow including credential kinds.**
   `Options` gains `LookupEnv: os.Getenv` (nil now reads nothing),
   `Registry`, `ModelLimit: catalog.MaxListed`, `Profile`
   (`ProfileUtility` for Fast, `ProfileCapable` for Thinking),
   `AgentName: "magictools"`, `Identity`, and a
   `auth.NewFileTokenStore` under the resolved config directory.
   `res.Kind` is persisted: new YAML fields `auth_kind`,
   `thinking_auth_kind` (`api_key` implied when absent for
   back-compat; `oauth`; `vendor_cli` + `vendor_auth_path`), plus
   `organization`/`workspace` when set. Runtime construction resolves
   the kind: static key, session from the token store, or vendor-CLI
   read-through — never an OAuth result persisted as an empty key.
   `ptermPrompter` keeps its six methods (interface unchanged) and its
   `Secret` delegation to the SDK `TextPrompter`.
5. **Provider-secret helpers move in-repo, SDK version.**
   `internal/redact` ports the SDK's `internal/redact` package —
   `mask.go` (byte-identical to mcplib's bar the package clause) and
   `redact.go` (the SDK's evolved anchor-gated engine, 609 lines, with
   its 256 KiB bound and DSN redaction), with attribution. The SDK's
   `String` is exposed as `RedactString` so the notification-path call
   site keeps its name. Owner ruling 2026-11-29: take the SDK version,
   not the mcplib one — the notification path gets the stronger
   redaction, and the port stays in sync with the library MagicTools
   now depends on. Both SDK copies are internal; no import can reach
   them. The SDK package's `control.go` is not ported: nothing in
   MagicTools calls it.
6. **Orchestration refusal stays MagicTools-owned.** The SDK removed
   `ErrOrchestrated`; the configure command already refuses
   non-interactive runs, and sub-servers never run the wizard. No
   replacement check is added; the removal is recorded, not silently
   absorbed.
7. **mcplib v1.4.1 stays for the MCP runtime only.** After this record's
   plan completes, no file imports `mcplib/llmprovider`, `mcplib/wizard`
   or `mcplib/logging`; root `mcplib` imports are untouched. Removing
   the requirement itself waits for the MCP-runtime decision 0018
   recorded (untagged go-mcp-lib, missing helpers, contested canonical
   surface).

### State table

| Input / state | Treatment |
| --- | --- |
| Fast-tier construction from config (provider/key/model/baseURL) | decided — `providers.New(id, WithAPIKey, WithModel, WithHTTPClient, WithBaseURL, WithMaxTokens(8192))`; `TestPoolConstruction_SDKContract` |
| Thinking tier with reasoning-capable provider | decided — `Request.Reasoning{Effort: EffortHigh}` when `Capabilities().Reasoning != Unsupported`; `TestThinkingDispatch_ReasoningRequest` (replaces `tier_dispatch_test.go`) |
| Thinking tier with non-reasoning provider | decided — plain request, no reasoning field; same test, negative case |
| Claude/OpenCode-messages request with no metadata | decided — explicit `WithMaxTokens(8192)` prevents `ErrInvalidRequest`; `TestMessagesRoute_NoLimitRefusal` |
| Rate-limited / auth-failed / unavailable error | decided — `errors.Is` against SDK sentinels keeps the HTTP taxonomy (`pool.go:424-438`); `TestErrorTaxonomy_SDKSentinels`; `APIError.RetryAfter` replaces the hardcoded `Retry-After: 2` when present |
| Retry with cancellation mid-wait | decided — `WithRetry` honors ctx; ported `TestGenerateWithRetry_Cancel` against the wrapper |
| Token usage reported / not reported | decided — `Usage.InputTokens+OutputTokens` when non-zero, `len(text)/4` otherwise; `TestTokenAccounting_UsageAndFallback` |
| Wizard result `CredAPIKey` | decided — persist key as today; `TestWizardResult_KindPersisted` |
| Wizard result `CredOAuth` | decided — session in FileTokenStore, YAML holds `auth_kind: oauth` + identity metadata, never tokens; runtime loads session via store; `TestOAuthResult_PersistsKindNotTokens`, `TestRuntime_OAuthSessionFromStore` |
| Wizard result `CredVendorCLI` | decided — persist `vendor_auth_path`, build read-through source; `TestVendorCLIResult_PersistsPath` |
| Wizard result `CredNone` (keyless Ollama) | decided — no key required; pool's Thinking gate stops demanding a key for keyless descriptors; `TestKeylessOllama_ThinkingWithoutKey` |
| Env credential offered (`AllowEnv`) | decided — `LookupEnv: os.Getenv` passed explicitly (SDK nil reads nothing); `TestWizardEnvOffer_ExplicitLookup` |
| Kilo organization / Claude workspace in result | decided — persisted and passed to `kilo.WithOrganization`/`claude.WithWorkspace`; `TestOrgWorkspace_RoundTrip` |
| Descriptor absent for a catalog ID | decided — contract test fails (`TestAdvertisedGenerativeProvidersConstruct` ported); Voyage stays local, excluded from generative tiers |
| `together` provider | decided — added to Fast/Thinking tier specs; contract test covers it |
| Masked display of secrets | decided — `internal/redact.MaskSecret` byte-identical behavior; ported `config_extra_test.go` cases |
| MCP log-notification redaction | decided — `internal/redact.RedactString` ports the SDK's evolved engine (`String`); ported SDK redact tests incl. sentinel cases; behavior is a superset of mcplib's redaction, never weaker; `TestNotificationRedaction_SDKPort` |
| Non-TTY configure invocation | decided — unchanged refusal before wizard; existing test stays |
| Orchestrated sub-server process | out of scope — sub-servers never invoke configure; SDK refusal removed, none added |
| go floor 1.26.11 consumers | decided — floor rises to 1.27.4 with the SDK pin; README/guide/Makefile updated in the same commit; `TestGoFloor`-equivalent is CI's `go-version-file` |
| Root mcplib MCP runtime | out of scope — 0018's gate stands; this record neither executes nor re-decides it |
| models.dev metadata | decided — not adopted now; nil document + explicit `WithMaxTokens`; a later record may adopt `catalog.WithMetadata` |
| Streaming, tools, caching, continuation SDK features | out of scope — MagicTools' pool sends single prompts; adopting these is new behavior needing its own record |

## Consequences

* Good, because the SDK's provider set, sign-in methods, catalog
  ranking, retry classification and usage accounting replace local
  approximations; `together` and OAuth sign-in arrive without local
  code.
* Good, because the `res.Kind` bug is closed: every wizard outcome is
  constructible at runtime.
* Good, because MagicTools stops blocking mcplib v1.7.0.
* Bad, because the `go` floor rises to 1.27.4; consumers building with
  1.26.x can no longer build this module.
* Bad, because `internal/llm`'s public shape changes (`Provider` alias,
  request/response types); every mock in four test files is rewritten.
* Bad, because `internal/redact` forks library code (609-line redact
  engine) that must be re-synced manually until a library exports it.
* Bad, because OAuth sessions add a token directory under the config
  dir whose permissions and lifecycle MagicTools now owns.

## Confirmation

* Import-scan test: no Go file under `cmd/` or `internal/` imports
  `mcplib/llmprovider`, `mcplib/wizard`, `mcplib/logging`.
* `go.mod` requires `go-llmprovider-sdk v1.35.0`, no replace; `go` line
  1.27.4; `go mod tidy` clean.
* Every decided state-table row has the named test, passing.
* `go test ./...`, `go test -race` on the touched packages, `go vet
  ./...`, `make lint`, `make check-records`, `make markdownlint` green.
* A sentinel secret set via env and via wizard entry appears in no
  YAML, log line, or wizard output unmasked (ported + new tests).

## Pros and Cons of the Options

### Minimal port

* Good, because the diff is small and mocks survive.
* Bad, because it keeps a facade whose only purpose was mirroring the
  old API, drops SDK usage/reasoning/retry semantics, and leaves the
  `res.Kind` bug alive.

### Maximal adoption

* Good, because one contract (the SDK's) spans pool, hydrator, catalog
  and wizard; new SDK providers and auth methods arrive by registry.
* Neutral, because the reference consumer (prepare-commit-msg) proves
  the pattern works at fleet scale.
* Bad, because the blast radius covers four test files' mocks, the
  config schema (auth-kind fields), and the go floor.

### Stay on mcplib v1.4.1

* Good, because nothing changes.
* Bad, because it contradicts the owner's direction and mcplib's
  accepted removal plan, and v1.4.1's provider copy is frozen.

## More Information

* Supersedes [0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md](0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md)
  and its plan: 0018's three-library scope is narrowed here to the SDK;
  its MCP-runtime findings remain the record of that question.
* Amends the pins of
  [0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md](0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md)
  (floor 1.26.11 → 1.27.4); its vulnerability rationale is unchanged
  and 1.27.4 satisfies it.
* The open configure plan
  [0002-PLAN-make-configure-truthful-secret-safe-and-testable.md](0002-PLAN-make-configure-truthful-secret-safe-and-testable.md)
  targets an mcplib wizard release gate that this adoption overtakes;
  its amendment is owed before that plan executes, not here.
* Implementation:
  [0019-PLAN-adopt-go-llmprovider-sdk-for-the-provider-surface.md](0019-PLAN-adopt-go-llmprovider-sdk-for-the-provider-surface.md).
