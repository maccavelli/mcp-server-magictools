---
status: implemented
date: 2026-11-29
associated-madr: "0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md"
---
# Implement the adoption of go-llmprovider-sdk for the provider surface

Associated MADR: [0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md](0019-MADR-adopt-go-llmprovider-sdk-for-the-provider-surface.md)

## Grounding Reference

* The MADR's two fact tables are the migration map: 13 importing files
  on the MagicTools side (HEAD `40ecd45`), symbol-by-symbol SDK
  equivalents on the SDK side (v1.35.0 = `07298ac`, local HEAD `c2dfd89`
  is docs-only past the tag). Phase S0 re-reads every cited line.
* Sibling checkouts: `../go-llmprovider-sdk` (API source and port
  source for `internal/redact`), `../prepare-commit-msg` (reference
  consumer at v1.29.0 — its `catalog.OptionsFromEnv` call predates the
  v1.34.0 removal and is not copied), `../mcplib` (old-API comparison
  only).
* Superseded pair:
  [0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md](0018-MADR-replace-mcplib-with-the-focused-fleet-libraries.md),
  [0018-PLAN-replace-mcplib-with-the-focused-fleet-libraries.md](0018-PLAN-replace-mcplib-with-the-focused-fleet-libraries.md).

## Prerequisites

* Owner accepts MADR 0019 and approves this plan explicitly.
* `go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.0` resolves
  (verified 2026-11-29; re-verify at S0).
* No built binary of this module is run on this machine (repository
  rule); verification is tests and cross-compile only.
* The pre-existing uncommitted `CLAUDE.md` modification is left
  untouched and unstaged.

## Goal

Every provider, wizard and provider-secret surface comes from
`go-llmprovider-sdk v1.35.0`; no file imports `mcplib/llmprovider`,
`mcplib/wizard` or `mcplib/logging`; root `mcplib` (MCP runtime) is
untouched.

## Scope

In scope: `go.mod`/`go.sum` and the go floor; `internal/redact` (new);
`internal/llm` (contract, pool, retry, thinking, usage, errors);
`internal/intelligence` (probe + cascade construction);
`internal/provider` (registry-derived catalog, `together`);
`internal/config` (auth-kind/org/workspace/vendor-path schema fields and
patch wiring); `cmd/mcp-server-magictools` (wizard adapter, prompter,
masking call sites, dead `choiceToProvider` removal); the four test
files whose mocks implement the old contract; README/guide/Makefile go
pins; docs naming mcplib provider packages.

Out of scope: root `mcplib` imports; the official SDK version; the
MCP-runtime replacement (0018's gate); models.dev metadata adoption;
streaming/tools/caching/continuation features; any change to sibling
repositories — an SDK gap stops the phase and amends the pair.

## Implementation Steps

Each phase ends with its gate green and one commit. Phases are ordered
so the tree compiles at every commit boundary.

### Phase S0 — Re-ground, pin, baseline (writes: none)

1. Re-read every file:line in the MADR fact tables at HEAD; record drift
   in the execution record before proceeding.
2. Verify `go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.0`
   and that the tag's commit matches the reviewed API (`07298ac`).
3. Record `git rev-parse HEAD`, `git status --short`, Go version.
4. Baseline without writes:

   ```bash
   go test -count=1 ./internal/llm ./internal/provider ./internal/intelligence ./internal/logging ./internal/config ./cmd/mcp-server-magictools
   go vet ./...
   make lint
   ```

   A baseline failure stops the phase; it is recorded, not normalized.

Exit gate: pin resolvable, baselines green or understood, approval
recorded.

### Phase S1 — Own the provider-secret helpers; raise the floor

Files:

* add `internal/redact/mask.go` — port of the SDK's
  `internal/redact/mask.go` (byte-identical bar package clause;
  attribution comment naming the source repository, file and tag);
* add `internal/redact/redact.go` — port of the SDK's
  `internal/redact/redact.go` (609 lines: anchor-gated patterns,
  256 KiB bound, DSN redaction; owner ruling 2026-11-29 takes the SDK
  version). Expose `RedactString` as a wrapper of the ported `String`
  so the notification-path call site keeps its name;
* add `internal/redact/mask_test.go`, `internal/redact/redact_test.go` —
  ported SDK tests (mask_test.go and the redact test corpus that
  exercises the engine without internal fixtures) plus sentinel-secret
  cases and `TestNotificationRedaction_SDKPort`;
* modify `internal/logging/logging.go:20,437` — `mcplogging.RedactString`
  → `redact.RedactString`;
* modify `cmd/mcp-server-magictools/config.go` (6 `logging.MaskSecret`
  sites) and `config_extra_test.go` — → `redact.MaskSecret`;
* modify `go.mod`/`go.sum` — `go get
  github.com/maccavelli/go-llmprovider-sdk@v1.35.0` raises the `go` line
  to `1.27.4` and records the checksums. S1 deviation D2 (2026-11-29):
  `go mod tidy` removes the require line while no file imports the SDK
  (the ported `internal/redact` is stdlib-only), so the pin and its
  direct-require line land in S2 with the first SDK import, as tidy
  demands. S1 keeps the floor raise and the go.sum entry; no replace;
* modify `Makefile:22` (`MOD_VERSION := 1.27.4`), `README.md:146`,
  `docs/guides/platform-installation.md:131` — floor text follows.

Verification:

```bash
go test -count=1 ./internal/redact ./internal/logging ./cmd/mcp-server-magictools
go vet ./internal/redact ./internal/logging ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: no import of `mcplib/logging` anywhere; ported SDK
mask/redact tests pass; the `go` floor is 1.27.4; tidy clean. The SDK
require line itself lands in S2 (deviation D2).

### Phase S2 — Adopt the SDK contract in `internal/llm`

Files:

* modify `internal/llm/provider.go`: `Provider = llmprovider.Provider`
  (SDK), drop `ModelDiscoverer` alias (SDK `ModelLister` is asserted
  directly where needed), drop the `GenerateWithRetry` re-export; add a
  small `PromptRequest(prompt string) *llmprovider.Request` helper and
  a `GenerateText(ctx, p, prompt)` convenience wrapping the SDK's;
* modify `internal/llm/pool.go`:
  * `createProvider` → `providers.New(ProviderID(id), WithAPIKey(key),
    WithModel(model), WithMaxTokens(8192), tierOpts(...))`; `tierOpts`
    keeps `WithHTTPClient`/`WithBaseURL` (SDK `Option` type);
  * error sentinels re-export SDK `ErrRateLimited`,
    `ErrProviderUnavailable`, `ErrAuthFailure`;
  * `Generate` dispatch builds `PromptRequest`; thinking tier sets
    `Reasoning: &llmprovider.Reasoning{Effort: llmprovider.EffortHigh}`
    when `Capabilities().Reasoning != Unsupported` (replaces the
    `ThinkingProvider` assertion at `:493-500`);
  * fallback loop calls the same request path; audit labels use
    `string(p.ID())`;
  * token accounting: `Response.Usage.InputTokens+OutputTokens` when
    non-zero, `len(text)/4` otherwise (MADR state row);
  * `handleLLMRequest` 429 path: `APIError.RetryAfter` when present,
    else the existing 2s;
  * Thinking gate (`:113`): a keyless descriptor (`RequiresAPIKey`
    false) needs provider+model only;
  * hydrator clone `rateLimitedProvider` implements the SDK contract
    (`ID`, `Capabilities`, `Generate(*Request)`);
* modify `internal/llm/pool_test.go`, `llm_test.go`, `provider_test.go`,
  `tier_dispatch_test.go`: mocks implement `ID/Capabilities/Generate`;
  `NewOpenAI`/`NewClaude` → `providers.New`; `ModelDiscoverer` asserts →
  `ModelLister`; retry tests target `WithRetry` semantics
  (MaxAttempts = retries+1); thinking-dispatch test asserts the
  Reasoning field, not a method call;
* add the MADR's named tests: `TestPoolConstruction_SDKContract`,
  `TestThinkingDispatch_ReasoningRequest`,
  `TestMessagesRoute_NoLimitRefusal`, `TestErrorTaxonomy_SDKSentinels`,
  `TestTokenAccounting_UsageAndFallback`,
  `TestKeylessOllama_ThinkingWithoutKey`.

Verification:

```bash
go test -count=1 ./internal/llm
go test -race -count=1 ./internal/llm
go vet ./internal/llm
make lint
git diff --check
```

Exit gate: pool builds and dispatches through the SDK contract; every
named test green; no `mcplib/llmprovider` import in `internal/llm`.

### Phase S3 — Registry-derived catalog and hydrator construction

Files:

* modify `internal/provider/catalog.go`: package-level registry from
  `providers.Default()`; `DescriptorFor` sites →
  `registry.Descriptor(ProviderID(id))`; `GenerativeModels` →
  descriptor `StaticModels`; ID constants alias SDK constants
  (`ProviderID` typed); add `together` to the tier specs (Fast+Thinking);
* modify `internal/provider/catalog_test.go`, `contract_test.go`:
  `Descriptors()` → registry; `NewProvider` → `providers.New`; Voyage
  negative contract stays; `together` covered;
* modify `internal/intelligence/hydrator.go:362,389`: probe and cascade
  build via the same construction helper the pool uses (shared,
  exported from `internal/llm`), with `WithMaxTokens`; probe prompt via
  the request helper;
* modify `internal/intelligence/hydrator.go:462`:
  `llm.GenerateWithRetry(...)` → provider wrapped with
  `llmprovider.WithRetry(p, RetryPolicy{MaxAttempts: retryCount+1,
  BaseDelay: retryDelay})` at construction, plain generate at call;
* modify `internal/intelligence/hydrator_test.go`,
  `hydrator_sweep_helpers_test.go` mocks to the SDK contract.

Verification:

```bash
go test -count=1 ./internal/provider ./internal/intelligence
go test -race -count=1 ./internal/provider ./internal/intelligence
go vet ./internal/provider ./internal/intelligence
make lint
git diff --check
```

Exit gate: catalog derives from the SDK registry; contract tests pass
for every advertised provider incl. `together`; hydrator constructs and
retries through the SDK.

### Phase S4 — Credential kinds, token store, and the wizard adapter

Files:

* modify `internal/config/config.go` (`IntelligenceEngine`): add
  `auth_kind`, `thinking_auth_kind`, `vendor_auth_path`,
  `thinking_vendor_auth_path`, `organization`, `workspace` YAML/JSON/
  mapstructure fields (empty `auth_kind` means `api_key` — back-compat);
* modify `internal/config/patch.go`, `patch_yaml.go`: patch fields and
  owned-path wiring for the new keys (set/remove semantics as the
  existing fields);
* add `internal/llm/credential.go` (or extend the construction helper):
  resolve `auth_kind` → `WithAPIKey` / session from
  `auth.NewFileTokenStore(<config-dir>/tokens)` via `WithTokenSource` /
  vendor-CLI read-through; `organization` → `kilo.WithOrganization`,
  `workspace` → `claude.WithWorkspace`;
* modify `cmd/mcp-server-magictools/config.go`:
  * `configureTier` passes SDK `Options` with `Registry`,
    `LookupEnv: os.Getenv`, `ModelLimit: catalog.MaxListed`,
    `Profile` per tier, `AgentName: "magictools"`,
    `Identity: auth.Identity{Name: "magictools", Version: Version}`,
    `TokenStore` under the resolved paths, `HTTPClient`;
  * persist `res.Kind` and kind-specific fields; never write tokens;
    `CredOAuth` writes `auth_kind: oauth` + identity metadata only;
  * `promptEndpoint` → `catalog.ValidateOllamaURLWith`;
  * delete dead `choiceToProvider` and its test;
* modify `cmd/mcp-server-magictools/pterm_prompter.go`: import SDK
  wizard; six methods unchanged; `Secret` delegates to SDK
  `NewTextPrompter`;
* modify `cmd/mcp-server-magictools/pterm_prompter_test.go`,
  `config_extra_test.go`, `config_wizard_test.go`: SDK imports;
  scripted coverage for the new Options;
* add named tests: `TestWizardResult_KindPersisted`,
  `TestOAuthResult_PersistsKindNotTokens`,
  `TestRuntime_OAuthSessionFromStore`,
  `TestVendorCLIResult_PersistsPath`,
  `TestWizardEnvOffer_ExplicitLookup`, `TestOrgWorkspace_RoundTrip`.

Verification:

```bash
go test -count=1 ./internal/config ./internal/llm ./cmd/mcp-server-magictools
go test -race -count=1 ./internal/config ./cmd/mcp-server-magictools
go vet ./internal/config ./internal/llm ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: every `res.Kind` round-trips config → runtime construction;
no token bytes in YAML; no `mcplib/wizard` import anywhere; no skipped
wizard test.

### Phase S5 — Import gate, docs, close-out

Files:

* add `internal/provider/imports_test.go`: fails if any Go file under
  `cmd/` or `internal/` imports `mcplib/llmprovider`, `mcplib/wizard`,
  or `mcplib/logging`;
* modify `docs/guides/configuration.md:63` and any guide naming mcplib
  provider packages; `docs/architecture.md` provider section;
* update this plan's execution record; MADR state rows proven.

Verification (full suite; host selection per the available-dev-hosts
skill):

```bash
go test -count=1 ./...
go test -race -count=1 ./internal/llm ./internal/provider ./internal/config ./cmd/mcp-server-magictools
go vet ./...
make lint
make check-records
make markdownlint
git diff --check
```

Exit gate: scan test green; `go.mod` holds `mcplib v1.4.1` (root
runtime only) + `go-llmprovider-sdk v1.35.0`; docs consistent; every
decided MADR row has a passing named test; execution record complete.

## Verification

The MADR's Confirmation section is the acceptance list. Additionally:
`grep -rn "mcplib/llmprovider\|mcplib/wizard\|mcplib/logging" cmd
internal --include='*.go'` returns nothing, and the root-mcplib import
set is byte-identical to S0's recording (this record changes no MCP
runtime file).

## Rollback

* Revert the phase commits in reverse order. `go.mod` returns to
  mcplib-only providers and the 1.26.11 floor. Config files written by
  S4 carry additive keys (`auth_kind` etc.) that the reverted binary
  ignores as unknown fields; an `oauth`-kind tier loses its credential
  source on rollback — the release notes say so, and the token store
  directory is left in place (owner-only, inert).
* `internal/redact` may stay after rollback; it is inert if unused.
* No user data is deleted by any phase or rollback.

## Completion Criteria

* Every MADR state-table row marked decided has its named test passing.
* The import-scan gate passes; the SDK pin is exact; the floor is
  1.27.4 everywhere it is stated.
* Full suite, race, vet, lint, record and markdown checks green on the
  required hosts.
* The execution record names every phase pass, every deviation, and
  what was not done (root mcplib, metadata, streaming) with the reason.

## Execution record

### S0 pass 1 — 2026-11-29, re-ground, pin, baseline

* HEAD `40ecd45c77bc4626c45a704bb570f182dc79b141`, branch `main`,
  go1.27.4 darwin/arm64. Worktree: pre-existing `CLAUDE.md` modification
  (left untouched) plus the 0018/0019 records and `docs/README.md` from
  this decision's authoring.
* Pin verified: `go list -m github.com/maccavelli/go-llmprovider-sdk@v1.35.0`
  resolves. Tag `v1.35.0` is an annotated tag: tag object `07298ac`,
  target commit `89b6242` ("chore(release): prepare v1.35.0"). The MADR's
  "v1.35.0 = 07298ac" cited the tag object; the commit is `89b6242`.
  `git diff v1.35.0 HEAD --name-only` in the SDK checkout touches no
  `.go` file, so the reviewed API is the released API.
* Import sets recorded: 13 provider/wizard/logging importers and 8
  root-mcplib importers, exactly the MADR's tables. No drift found in
  any cited file:line.
* Baseline focused tests: all six packages `ok`
  (`internal/llm 0.304s`, `internal/provider 0.349s`,
  `internal/intelligence 5.204s`, `internal/logging 0.751s`,
  `internal/config 1.646s`, `cmd/mcp-server-magictools 1.638s`).
  `go vet ./...` exit 0.
* **Baseline failure, understood:** `make lint` fails on one pre-existing
  gofmt drift in `internal/handler/required_fields_test.go` (misaligned
  struct field at :132, missing final newline), introduced by HEAD
  commit `40ecd45` itself. The file is outside this plan's scope.
  S0 deviation D1: the two-line mechanical gofmt fix is applied and
  committed separately before S1 so every phase gate can run
  `make lint` green; no logic changes.
* Approval: owner accepted MADR 0019 and approved execution
  ("approved accepted proceed", 2026-11-29).

### S1 pass 1 — 2026-11-29, SDK redact port + floor raise

* Ported `../go-llmprovider-sdk/internal/redact/{mask,redact}.go` and
  their tests into `internal/redact/` with attribution headers; added
  `RedactString` as the mcplib-spelled wrapper of `String`, and
  `notification_test.go` (`TestNotificationRedaction_SDKPort`,
  `TestNotificationRedaction_SlogRecord`,
  `TestRedactString_OversizedLine`).
* `internal/logging/logging.go` and `cmd/mcp-server-magictools/
  {config,config_extra_test}.go` now use `internal/redact`; grep proves
  zero `mcplib/logging` imports remain.
* `go get go-llmprovider-sdk@v1.35.0` raised `go` to 1.27.4 and dropped
  the redundant toolchain line. **Deviation D2:** `go mod tidy` removes
  the SDK require while nothing imports it (the port is stdlib-only);
  the pin lands in S2 with the first import. Floor text updated:
  `Makefile MOD_VERSION`, `README.md:146`,
  `docs/guides/platform-installation.md:131`.
* Verification: `go test -count=1 ./internal/redact ./internal/logging
  ./cmd/mcp-server-magictools` all `ok`; `go vet` on the three packages
  exit 0; `make lint` 0 issues (after gofmt of the new test file);
  `git diff --check` clean.

### S2 pass 1 — 2026-11-29, SDK contract in internal/llm (+ hydrator construction)

* `internal/llm/provider.go`: `Provider` aliases the SDK interface;
  `PromptRequest`/`GenerateText` helpers; `NewProvider` is the single
  construction path (`providers.New` + `WithAPIKey`/`WithModel`/
  `WithMaxTokens(8192)`); `ModelDiscoverer` alias and
  `GenerateWithRetry` re-export removed.
* `internal/llm/pool.go`: SDK sentinels re-exported; thinking dispatch
  via `Request.Reasoning{Effort: EffortHigh}` gated on
  `Capabilities().Reasoning != Unsupported`; fallback loop and audit
  labels on `ID()`; token accounting prefers `Response.Usage`, estimate
  fallback; 429 handler honors `APIError.RetryAfter`; thinking gate
  allows keyless descriptors (`thinkingConfigured`); hydrator clone
  implements the SDK contract. **Deviation D3:** fallback providers now
  receive `tierOpts` (base URL included), not just the HTTP client —
  the old code dropped the endpoint on fallbacks, which contradicted
  the pool's own endpoint contract; the plan's "same request path"
  wording covers it.
* `internal/intelligence/hydrator.go` migrated in this phase (plan
  listed it under S3; the tree must compile at each commit, and the
  hydrator consumes `llm.Provider` directly): probe and cascade use
  `llm.NewProvider`; retry is `llmprovider.WithRetry` at construction
  (`MaxAttempts: retryCount+1`); the cascade call is a plain
  `llm.GenerateText`. S3 keeps the catalog work.
* Tests rewritten to the SDK contract: `llm_test.go` (WithRetry
  semantics incl. non-retryable auth failure, ModelLister asserts),
  `provider_test.go` (cancel mid-wait), `tier_dispatch_test.go`
  (Reasoning field assertions), `pool_test.go` mocks,
  `hydrator_sweep_helpers_test.go` mock. New `sdk_contract_test.go`:
  `TestPoolConstruction_SDKContract`, `TestMessagesRoute_NoLimitRefusal`
  (fake Messages endpoint, asserts max_tokens on the wire),
  `TestErrorTaxonomy_SDKSentinels`, `TestRateLimitedRetryAfter`,
  `TestTokenAccounting_UsageAndFallback`,
  `TestKeylessOllama_ThinkingWithoutKey`.
* `go.mod`: SDK v1.35.0 now a direct require (tidy keeps it — first
  imports landed, closing deviation D2).
* Verification: focused tests `ok` (llm 0.684s, intelligence 8.162s);
  race on llm `ok` 1.865s; `go vet` clean; `make lint` 0 issues (after
  gofmt and one errorlint fix in the identity assertion);
  `git diff --check` clean; `go build ./...` clean.

### S3 pass 1 — 2026-11-29, registry-derived catalog

* `internal/provider/catalog.go`: package-level `registry =
  providers.Default()`; exported `Registry()` and `DescriptorFor`;
  ID constants alias SDK constants as untyped strings (config/YAML
  carry plain strings); `together` added to Fast+Thinking tier specs;
  `GenerativeModels` reads the descriptor's `StaticModels`.
* `catalog_test.go` and `contract_test.go` migrated: drift guard reads
  `Registry().Descriptors()`; construction contracts go through
  `llm.NewProvider`; Voyage negative contract stays.
* Hydrator construction migrated in S2 (deviation D3 note there).
* Verification: `go test -count=1 ./internal/provider` ok 0.474s;
  race on provider+intelligence ok; `go vet` clean; `make lint`
  0 issues; `git diff --check` clean; `go build ./...` clean.
  Remaining mcplib provider/wizard imports: 5 files, all in
  `cmd/mcp-server-magictools` (S4 scope).

### S4 pass 1 — 2026-11-29, credential kinds, token store, wizard adapter

* `internal/config`: `IntelligenceEngine` gains `auth_kind`,
  `vendor_auth_path`, `organization`, `workspace`,
  `thinking_auth_kind`, `thinking_vendor_auth_path` (empty auth_kind
  means api_key — back-compat). Patch structs, emptiness checks and
  YAML wiring extended for all six.
* `internal/llm/credential.go` (new): `Credential`, `TierOptions`,
  `NewTierProvider` resolves the persisted kind — static key, OAuth
  session from `auth.NewFileTokenStore(<config-dir>/tokens)` via
  `WithTokenSource` (session bound back to the store with `UseStore`),
  or `auth.VendorCLISession` read-through; Kilo organization and Claude
  workspace options applied. `FastTierConfigured` replaces the
  provider+key availability predicates in `hydrator.go`,
  `sync_save_helpers.go`, `main.go` boot summary.
* `internal/llm/pool.go`: NewPool/Reload construct through
  `NewTierProvider`; `thinkingConfigured` takes the auth kind (oauth/
  vendor_cli need no literal key).
* `internal/intelligence/hydrator.go`: probe and cascade construct
  through `NewTierProvider` with the full tier options.
* `cmd/mcp-server-magictools/config.go`: `configureTier` takes ctx and
  config dir, passes SDK Options (Registry, LookupEnv: os.Getenv,
  ModelLimit: catalog.MaxListed, Profile per tier, TokenStore,
  AgentName/Identity "magictools"); `applyFastCredential`/
  `patchFastCredential` persist `res.Kind` (oauth removes the literal
  key; vendor_cli writes the path); thinking clear removes the new
  fields; `promptEndpoint` uses `catalog.ValidateOllamaURLWith`; dead
  `choiceToProvider` deleted. `pterm_prompter.go` imports the SDK
  wizard; six methods unchanged.
* Tests: `configure_credential_test.go` (new) —
  `TestWizardResult_KindPersisted`,
  `TestOAuthResult_PersistsKindNotTokens` (sentinel tokens in store,
  absent from written YAML), `TestRuntime_OAuthSessionFromStore`,
  `TestVendorCLIResult_PersistsPath`, `TestOrgWorkspace_RoundTrip`,
  `TestWizardEnvOffer_ExplicitLookup`. Skipped `TestConfigUIFunctions`
  replaced by non-TTY `TestShowCurrentConfig`.
  `pterm_prompter_test.go` drift guards read the SDK registry.
* **Deviation D4:** the plan's `TestConfigure_PTYHappyPath`-style PTY
  test is not added in this phase; the wizard's own SDK test suite
  covers the flow, and the adapter's behavior is pinned by the
  scripted tests above. A PTY test remains owed to the open configure
  plan (0002), which owns the wizard rebuild.
* **Environment note:** the shared Go build cache on this host threw
  transient `cannot open file ... build-cache` link errors during the
  phase; `go clean -cache` and reruns resolved them. Not a code issue;
  recorded so a future reader does not chase it.
* Verification: `go test -count=1` on config/llm/intelligence/cmd all
  `ok`; race on config+cmd `ok`; `go vet` clean; `make lint` 0 issues;
  `git diff --check` clean; grep proves zero
  `mcplib/llmprovider|wizard|logging` imports remain.

### S5 pass 1 — 2026-11-29, import gate, docs, close-out

* `internal/provider/imports_test.go` (new):
  `TestNoMcplibProviderImports` parses every Go file under `cmd/` and
  `internal/` (forks excluded) and fails on any import of
  `mcplib/llmprovider`, `mcplib/wizard`, `mcplib/logging`. Passing.
* `docs/guides/configuration.md`: provider list now names the SDK
  registry and Together; new paragraph documents `auth_kind`,
  `tokens/`, `vendor_auth_path`, `organization`/`workspace`, linking
  MADR 0019. No other guide or the README names mcplib provider
  packages (grep verified).
* Root-mcplib import set byte-identical to S0's recording (8 files,
  diff empty) — this record changed no MCP-runtime file.
* Full verification:
  * darwin/arm64 (session host, run-heavy): `go test -count=1 ./...`
    all 24 packages ok, 35s.
  * linux/amd64 (WSL Ubuntu-24.04 via run-on-host): full suite ok,
    39s.
  * windows/amd64 (the fleet's Windows dev host, native, via
    run-on-host): full suite ok, 97s. (A first windows attempt died
    mid-run on an SSH broken pipe after 12 packages ok; the rerun
    completed green.)
  * race (run-heavy, darwin): llm/provider/config/cmd all ok.
  * `go vet ./...` exit 0; `make lint` 0 issues; `make check-records`
    and `make markdownlint` clean; `git diff --check` clean.
* `go.mod`: `go-llmprovider-sdk v1.35.0` direct, `mcplib v1.4.1`
  (root runtime only), one replace (the pre-existing hnsw fork).
* Not done, by scope: root mcplib replacement (0018's gate stands);
  models.dev metadata adoption; streaming/tools/caching features;
  PTY wizard test (deviation D4, owed to plan 0002).
* Plan status → implemented. Every decided MADR state row has a
  passing named test; the two out-of-scope rows and the open
  MCP-runtime question are recorded above, not silently deferred.
