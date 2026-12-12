---
status: implemented
date: 2026-12-10
implements: 0001-MADR-make-configure-updates-lossless.md
owners: MagicTools maintainers
scope: configure CLI, configuration persistence, provider capability wiring, activation contract, tests, and documentation
---

# Implementation plan for lossless, provider-capability-driven configure updates

## Purpose

This plan implements [MADR 0001](./0001-MADR-make-configure-updates-lossless.md). It converts the architectural outcome into ordered code changes, test gates, compatibility rules, and release criteria for `mcp-server-magictools configure` and the configuration paths it shares with the running orchestrator.

The plan is intentionally broader than fixing the Thinking Tier menu parser. The code currently couples initialization, runtime-effective configuration, whole-document persistence, provider selection, secret resolution, and hot reload. Fixing only the parser would leave silent non-persistence, stale values, destructive reset behavior, provider/runtime mismatches, and false success reporting intact.

## MADR Assessment

### Status and structural assessment

MADR 0001 is suitable to remain `proposed` until the maintainers accept the compatibility decisions in this plan. Amendment (2026-12-10, later): the owner accepted the MADR on 2026-12-10. The "remain `proposed`" sentence is the 2026-07-31 gate and stays. It follows MADR 4 conventions and contains the required context, considered options, decision outcome, consequences, and confirmation strategy.

The central decision is implementable without replacing YAML or Cobra/Pterm. Its findings remain accurate against the current tree:

* `configureThinkingTier` passes the complete Pterm label to `choiceToProvider`, while that parser accepts only `"1"` through `"4"` (`cmd/mcp-server-magictools/config.go:194-221`, `607-622`).
* `Config.SaveConfiguration` updates all intelligence keys only inside `if c.Intelligence.Provider != ""`, so a fresh Thinking or Embedding configuration can report success without persisting (`internal/config/config.go:742-815`).
* Thinking clear assigns empty strings, but save skips empty optional values rather than removing their YAML keys (`cmd/mcp-server-magictools/config.go:207-215`; `internal/config/config.go:767-775`).
* `ensureInitialized(..., force=true)` writes all three templates without confirmation (`cmd/mcp-server-magictools/config.go:771-807`), contradicting `README.md:179-182`.
* the generative runtime constructor in `mcplib` v0.2.0 supports Gemini, Claude, and OpenAI, while the Fast and Thinking menus also advertise Ollama; the pool additionally requires a Thinking API key (`internal/llm/pool.go:105-115`, `472-474`).
* the watcher copies the new `Intelligence` block into live configuration but `OrchestratorHandler.OnConfigReloaded` does not call `Pool.Reload`; vector and listener construction are boot-time operations (`internal/config/watcher.go:190-231`; `internal/handler/handlers.go:136-166`; `cmd/mcp-server-magictools/main.go:533-610`).
* existing tests do not drive the wizard: `TestConfigUIFunctions` is skipped, `TestEnsureInitialized` checks only forced file creation, and `TestSaveConfiguration` checks only the presence of two output values.

Amendment (2026-12-10). The sentence "Its findings remain accurate against the current tree" and the bullets above are the 2026-07-31 assessment. They are not a re-ground. Before any work package edits code, the first step under Work Packages re-reads every cited line. Already known at HEAD: `choiceToProvider` has no matches in Go source; `internal/provider/catalog.go` advertises more providers than the matrix later in this plan; `SaveConfiguration` still replaces a corrupt file (`internal/config/config.go:685-686`); `Pool.Reload` (`internal/llm/pool.go:368`) is called from `internal/llm/pool_test.go:307` and not from production code; the watcher still assigns `liveConfig.Intelligence` (`internal/config/watcher.go:225`).

### Clarifications adopted by this plan

The MADR intentionally leaves several choices open. This plan resolves them as follows so implementation does not stall:

Amendment (2026-12-10). Items 1-8 are MADR rows CL1-CL8, in this order. Owner rulings of that date are rows L1-L20, K1-K5, A1-A3, and S1-S3, and they win where an item below disagrees. The numbered sentences stay the 2026-07-31 text.

1. **YAML remains the public format.** Use `yaml.Node` patches against the latest file, preserve node styles/comments, remove the global `forceBlockStyle` rewrite from configuration saves, and skip the write entirely when no mutation is accepted.
2. **Writes are atomic and cross-process serialized.** Use a same-directory temporary file plus atomic replacement under an advisory lock. The running `update_config` tool and standalone CLI must use the same store.
3. **Unsupported generative providers are hidden, not partially implemented.** Fast and Thinking expose Gemini, Claude, and OpenAI. Ollama remains available for embeddings. Voyage remains embedding-only. Existing unsupported YAML values are preserved and diagnosed; the plan does not silently delete them. Amendment (2026-12-10, owner): "Generative Ollama stays offered for fast/thinking (catalog.go:131-134, already constructed); Voyage stays embedding-only." The Gemini/Claude/OpenAI-only sentence is the 2026-07-31 text and is not the catalog to test. CL3's test is `TestAdvertisedGenerativeProvidersConstruct` against the catalog at HEAD.
4. **Environment credentials are explicit references.** Add `api_key_env`, `thinking_api_key_env`, and `embedding_api_key_env`. Existing literal key fields remain backward-compatible. Amendment (2026-12-10, owner ruling K): this sentence stands only as the env-reference and literal part. The credential contract is MADR rows K1-K5. Amended again 2026-12-10, owner: "Credentials: drop the new `*_api_key_env` fields from WP5." Do not add those fields. K1 and refusing a typed secret are 0002 row E. CL4 for this plan is K2-K5. Dead `APIKeyEnv` cleanup is 0024. Known gap until 0002 lands: the embedding wizard still writes the resolved `os.Getenv` secret (`cmd/mcp-server-magictools/config.go:633-637`).
5. **Wizard-managed intelligence is restart-required for this implementation.** Fast, Thinking, Embedding, and Backplane changes are persisted but not claimed as live. Do not wire the current partial `Pool.Reload` until it can atomically reload providers, fallbacks, limits, listener state, and vector state with acknowledgement. Amendment (2026-12-10, owner ruling L): Fast, Thinking, Embedding, and Backplane stay restart-required (MADR L18-L20). Log and search fields the watcher already applies stay live (L1-L17). Do not read this item as "nothing is live".
6. **`init` and `configure` become separate commands.** Destructive reset remains on `init --force`, requires confirmation, and requires `--yes` when stdin is non-interactive.
7. **`--config` means the MagicTools primary config.** `serve` may temporarily accept a legacy IDE JSON path with a deprecation warning; `configure` and `init` reject JSON targets and point users to `config.yaml`.
8. **No new automation interface is invented.** The misleading configure `--non-interactive` flag is deprecated and changed to return an actionable error. A future flag/subcommand design requires a separate decision.

### Required MADR state transition

After maintainers approve the eight clarifications above, change MADR 0001 from `proposed` to `accepted` before merging production changes. If any clarification is rejected, update the MADR decision outcome or consequences first, then revise this plan so the two artifacts do not conflict.

Amendment (2026-12-10). The eight clarifications are MADR rows CL1-CL8. Owner rulings L, K, A, and S are rows in the same table and win where they differ. Status stays `proposed` until the owner accepts the MADR. Row X1 (corrupt existing file) is decided (refuse, write nothing). The malformed-file clause is now implemented per X1. Do not mark the MADR `accepted` from these clarifications alone.

Amendment (2026-12-10, later). The owner accepted the MADR on 2026-12-10. Front matter `status` is `accepted`. This plan's `status` is `in-progress`. The sentences above that say the MADR stays `proposed`, and that the malformed-file clause is implemented, are the earlier text of this same day. The re-ground withdrew the implemented claim: `SaveConfiguration` still replaces a corrupt file (`internal/config/config.go:684-686`). `TestSaveConfigurationCorruptFileRefused` is expected red first. Amendment (2026-12-10, WP10): X1 was implemented in WP2 pass 1 and is green; this plan's front matter is now `implemented` (see the WP10 execution record). The `in-progress` sentences here and below are that day's history.

## Outcomes and Non-Goals

### Required outcomes

* Selecting any Thinking provider works and never relies on parsing presentation text.
* Fast, Thinking, Embedding, and Backplane changes persist independently.
* Clear/disable operations remove stale provider, model, credential, URL, fallback, and enablement keys deliberately.
* An accepted wizard action changes only its owned YAML paths; an exit/cancel makes no file write.
* Existing unknown YAML keys and comments survive an accepted change.
* Reset cannot overwrite existing files without an explicit confirmation and recoverable backup.
* Every provider displayed for a tier has a matching runtime capability contract.
* Environment-selected credentials stay environment references on disk.
* Validation or persistence failures propagate to Cobra and the process exits non-zero.
* CLI output distinguishes `saved` from `active` and states when restart is required.
* Path resolution is identical for initialization, loading, saving, companion registries, and watchers.

Amendment (2026-12-10, owner ruling S). The outcome "an exit/cancel makes no file write" is the 2026-07-31 wording and stays as written. It is not the whole ruling. Exit-without-saving writes nothing (MADR S3). A cancelled prompt keeps the draft and also writes nothing (S2). The single write is Save and Exit (S1).

### Non-goals

* Adding generative Ollama or Voyage to `mcplib`.
* Replacing YAML, Viper, Cobra, or Pterm.
* Building a remote secret manager integration.
* Making Backplane listener ports or the vector engine hot-swappable.
* Designing a complete non-interactive configure API.
* Changing model IDs solely to track current provider marketing; provider-catalog maintenance is separate from fixing capability wiring.
* Migrating existing literal API keys automatically. Existing files must continue to load.

## Target Architecture

### Command boundary

```text
root
├── init       create missing files; confirmed reset when --force
└── configure  load desired YAML, collect one typed change, validate, persist, report activation
```

Amendment (2026-12-10, owner ruling S). The diagram's "collect one typed change, validate, persist" is the 2026-07-31 sketch and stays in the fence. The owner ruled one commit on Save and Exit. A cancelled prompt keeps the draft. Exit-without-saving writes nothing. See MADR rows S1-S3.

`configure` must not call template generation with `force=true`. It may create genuinely missing files through the same non-destructive initializer used by `init`, but it never resets an existing file.

Amendment (2026-12-10, owner ruling A). The sentence that configure may create genuinely missing files is the 2026-07-31 text and stays as written. It is not the contract. Configure never creates files. An absent path, a symlink, or EACCES returns the error and writes nothing. Init owns creation (MADR rows A1-A3). At HEAD, `runConfigure` still calls `ensureInitialized` (`cmd/mcp-server-magictools/config.go:58`), which creates missing files (`config.go:741-770`). Amendment (2026-12-10, owner): "A1 scope is `configure` only: remove the `ensureInitialized` call from `runConfigure` (cmd/mcp-server-magictools/config.go:58). serve/`config.New` (config.go:590) keeps creating a missing file." `internal/config/config.go:590` stays. "Init owns creation" does not forbid that serve path.

### Configuration write path

```text
Wizard / update_config
        │
        ▼
typed ConfigurationPatch (unchanged | set | remove)
        │
        ▼
ConfigStore.Apply
  acquire <config>.lock
  read latest bytes
  parse YAML AST
  apply owned paths only
  decode + validate candidate
  marshal without global style conversion
  write/fsync same-directory temp
  atomically replace target
  release lock
        │
        ▼
ApplyResult {changed paths, old hash, new hash, restart required}
```

The store works on the latest on-disk file after acquiring the lock. It must never serialize a `Config` object containing runtime defaults or resolved environment secrets back to disk.

### Provider capability path

```text
internal/provider catalog
├── provider identity and display label
├── supported tiers
├── credential environment variable
├── local/remote and base-URL capability
└── per-tier curated model metadata
        │
        ├── configure menus and validation
        ├── llm constructor contract tests
        ├── vector constructor contract tests
        └── README/template support tables
```

Amendment (2026-12-10). The matrix below is the 2026-07-31 text. At HEAD `internal/provider/catalog.go` advertises more providers. Constants at `catalog.go:46-55` are Gemini, Claude, OpenAI, Grok, OpencodeZen, OpencodeGo, HuggingFace, Kilo, Together, and Ollama. Voyage is `catalog.go:60`. Tier flags at `catalog.go:93-156` set fast and thinking on Gemini, Claude, OpenAI, Grok, OpencodeZen, OpencodeGo, HuggingFace, Kilo, Together, and Ollama (Ollama at `catalog.go:131-134` is fast, thinking, and embedding). Voyage at `catalog.go:146-156` is embedding-only. The matrix still says Ollama is embedding-only and omits Grok, OpencodeZen, OpencodeGo, HuggingFace, Kilo, and Together. `choiceToProvider` is gone from Go source. Amendment (2026-12-10, owner, row CL3): the table below is the 2026-07-31 matrix and is not deleted. The catalog to test is the following table, taken from `internal/provider/catalog.go:93-156`. `TestAdvertisedGenerativeProvidersConstruct` (`internal/provider/contract_test.go:11`) constructs every fast and thinking row, including Ollama.

Initial advertised support matrix (2026-07-31 text, not the catalog to test):

| Provider | Fast | Thinking | Embedding | Credential source |
|---|---:|---:|---:|---|
| Gemini | Yes | Yes | Yes | `GEMINI_API_KEY` or literal |
| Claude | Yes | Yes | No | `CLAUDE_API_KEY` or literal |
| OpenAI | Yes | Yes | Yes | `OPENAI_API_KEY` or literal |
| Voyage | No | No | Yes | `VOYAGE_API_KEY` or literal |
| Ollama | No | No | Yes | Local URL; API key optional |

Catalog at HEAD `33017e4` (`internal/provider/catalog.go:93-156`). This is the matrix CL3 tests:

| Provider | Fast | Thinking | Embedding |
| --- | ---: | ---: | ---: |
| Gemini | Yes | Yes | Yes |
| Claude | Yes | Yes | No |
| OpenAI | Yes | Yes | Yes |
| Grok | Yes | Yes | No |
| OpencodeZen | Yes | Yes | No |
| OpencodeGo | Yes | Yes | No |
| HuggingFace | Yes | Yes | No |
| Kilo | Yes | Yes | No |
| Together | Yes | Yes | No |
| Ollama | Yes | Yes | Yes |
| Voyage | No | No | Yes |

## Data Model and Public Configuration Changes

### Resolved paths

Add `internal/config/paths.go`:

```go
type Paths struct {
    Dir       string
    Config    string
    Servers   string
    Overrides string
}

func ResolvePaths(flagPath string) (Paths, error)
```

Resolution precedence is `--config` > `MCP_MAGIC_TOOLS_CONFIG` > `MCP_MAGIC_TOOLS_CONFIG_DIR`/OS default. For a YAML config override, `Servers` and `Overrides` are siblings of the resolved primary file. All returned paths are absolute and cleaned. A directory passed where a file is required is an error.

Add `Paths` to `config.Config` while retaining `ConfigPath` as a compatibility alias during the refactor. New code uses `cfg.Paths.Config`.

Legacy JSON rule:

* `configure` and `init` reject a `.json` primary target before any write.
* `serve` can load a legacy IDE JSON path for one compatibility release and logs a deprecation warning.
* companion files for a legacy JSON source remain under the resolved MagicTools config directory; do not place `servers.yaml` beside an IDE-owned JSON file.

### Explicit patch state

Add `internal/config/patch.go` with an explicit three-state field:

```go
type PatchState uint8

const (
    PatchUnchanged PatchState = iota
    PatchSet
    PatchRemove
)

type Field[T any] struct {
    State PatchState
    Value T
}
```

Provide constructors `Unchanged[T]()`, `Set(value)`, and `Remove[T]()`. Reject a `PatchSet` whose value cannot be represented by the target schema.

Define typed patches for the wizard-owned blocks rather than accepting arbitrary YAML paths:

```go
type ConfigurationPatch struct {
    Fast      FastTierPatch
    Thinking  ThinkingTierPatch
    Embedding EmbeddingPatch
    Backplane BackplanePatch
    Runtime   RuntimeConfigPatch
}
```

Each patch owns a documented path allowlist. Examples:

* Fast: `provider`, `model`, `api_key`, `api_key_env`, `api_url`, `fallback_models`, retry fields.
* Thinking: `thinking_provider`, `thinking_model`, `thinking_api_key`, `thinking_api_key_env`.
* Embedding: `embedding_provider`, `embedding_model`, `embedding_api_key`, `embedding_api_key_env`, `embedding_api_url`, `embedding_dimensionality`, `vector_enabled`.
* Backplane: `shared_llm_enabled`, port and limiter fields.
* Runtime: only keys already authorized by the `update_config` tool.

Patch builders enforce cross-field cleanup. For example, changing Thinking from Claude to OpenAI sets provider/model and a new credential source; clearing Thinking removes all three existing fields and its env-reference field in one patch.

### Credential references

Extend `IntelligenceEngine` in `internal/config/config.go`:

```yaml
intelligence:
  api_key_env: GEMINI_API_KEY
  thinking_api_key_env: CLAUDE_API_KEY
  embedding_api_key_env: VOYAGE_API_KEY
```

Rules:

* A tier may set either its literal `*_api_key` or `*_api_key_env`, never both.
* Env names must match `[A-Za-z_][A-Za-z0-9_]*`.
* Loading resolves the referenced variable into the runtime-effective key without changing the persisted representation.
* A missing referenced variable is a validation error for commands that need the provider. `show current` reports it as missing without printing its value.
* Selecting a literal removes the corresponding env field. Selecting env removes the literal field.
* Cross-tier reuse copies the source reference when possible, not the resolved secret bytes.
* Same-tier reuse is offered only when the old provider ID equals the newly selected provider ID.

Amendment (2026-12-10, owner ruling K). The bullets above are the 2026-07-31 env-or-literal rules and stay as written. Where they exclude oauth and vendor-cli, or stop at removing only the other of those two fields, MADR rows K1-K5 win: an env-reference persists the variable name only, a literal persists the key, oauth persists no secret, vendor-cli persists the path only, and clear/switch removes the other kind's keys. Amendment (2026-12-10, owner): do not add the `*_api_key_env` fields or a `CredentialSource` type in this plan. K1 and the typed-secret refusal are 0002 row E. K3 and K4 stay as already built. CL4 is K2-K5. Dead `APIKeyEnv` cleanup is 0024.

Introduce a runtime-only credential source descriptor so display and validation do not infer source from the resolved secret:

```go
type CredentialSource struct {
    Kind CredentialKind // none, literal, environment, local
    Env  string
}
```

Never pass runtime-resolved `APIKey` fields to the configuration writer.

## Work Packages


**Rules for every work package.** Red-first TDD: add the test in a scratch clone, see it fail, and record what the failure looked like, before changing product code. Do not plant that failure in this tree. Exit criterion on the rows the package owns: no blocker, every row tested, plants caught. At the end of the package, `git commit --no-edit` after the repository pre-add checks. A heavy run (`go test ./...`, any `-race`, `make test`, `make race`) uses `~/.agents/skills/available-dev-hosts/scripts/pick-host` and then `scripts/run-on-host`, or `~/.agents/skills/available-dev-hosts/scripts/run-heavy` when the run stays on the session host. Never run a built binary of this module.

### First step — re-ground cited lines at HEAD

Amendment (2026-12-10). Before WP0 changes code, re-read every line this plan and the MADR cite. Do not execute the 2026-07-31 assessment or the support matrix above as current.

* Catalog drift. `internal/provider/catalog.go` advertises more providers than that matrix. Constants at `catalog.go:46-55` name Gemini, Claude, OpenAI, Grok, OpencodeZen, OpencodeGo, HuggingFace, Kilo, Together, and Ollama. Voyage is `catalog.go:60`. Tier flags at `catalog.go:93-156` set fast and thinking for those generative ids, and Ollama at `catalog.go:131-134` is fast, thinking, and embedding. Voyage at `catalog.go:146-156` is embedding-only. The matrix still marks generative Ollama unsupported and omits Grok, OpencodeZen, OpencodeGo, HuggingFace, Kilo, and Together.
* `choiceToProvider` is absent from Go source. The assessment bullet that cites `cmd/mcp-server-magictools/config.go:194-221` and `607-622` for that function describes code that is not at HEAD. The name remains in older decision records.

Re-ground a cited line before executing it. The MADR state table is the behaviour contract. Row X1 (corrupt file) is decided (refuse, write nothing). The malformed-file clause is now implemented per X1.

Amendment (2026-12-10, pass 1). That re-ground is recorded under Execution record as pass 1 at HEAD `33017e4`. The sentence that the malformed-file clause is implemented is withdrawn: X1 is not done.

### WP0: Baseline characterization and safety net

**Purpose:** Lock down current failures before structural edits.


**Re-scope (2026-12-10).** The numbered tasks below are the 2026-07-31 list and are not executed as written.

Done at HEAD `33017e4`: `choiceToProvider` is absent. Thinking selection is `configureTier` / `wizard.ConfigureLLM`. `TestCFG02_SaveConfigurationGatedOnFastProvider`, `TestCFG03_SaveConfigurationLeavesStaleKeysOnClear`, and `TestCFG07_UnrelatedSaveMutatesRRFBiases` already characterize `SaveConfiguration`. `ConfigStore.Apply` persists a thinking update with no fast provider (`cmd/mcp-server-magictools/config_wizard_test.go`). `configure --force` is already rejected.

Dropped: a label-parser test; an assertion that the store drops a thinking-only save; a second clear or tri-factor test against the store or the wizard; `testdata` whose expected providers are the 2026-07-31 matrix; a `configure --force` overwrite test.

Remaining tasks:

1. ~~Add `TestSaveConfigurationCorruptFileRefused` against `SaveConfiguration`. Expected red: the unmarshal error replaces the document (`internal/config/config.go:684-686`). Row X1. WP0 does not make it pass. WP2 does.~~ Deviation 2026-12-10 (owner): "Follow the repo's CFG pattern: WP0 adds a passing test that pins today's behaviour (a corrupt file is replaced); WP2 flips it to the refusal, sees it fail, then makes it pass. Every commit stays green." WP0 adds `TestCFG_X1_SaveConfigurationReplacesCorruptFile` in `internal/config/config_test.go`, beside `TestCFG02_`, `TestCFG03_`, and `TestCFG07_`. It asserts that `SaveConfiguration` over a corrupt file today writes a fresh document and returns no error. It passes at HEAD. WP2 replaces it with the row X1 pin `TestSaveConfigurationCorruptFileRefused`.
2. Add `TestInitForceRequiresConfirmation` (row CL6) aimed at `ensureInitialized` with force, or `init --yes`: sentinel bytes are replaced. A declined force writes nothing. Not `configure --force`.

Exit criterion: no blocker, row CL6 tested, X1's current behaviour pinned by the characterization test, plants caught, and the committed suite green. Follow the work-package rules.

**Files:**

* modify `cmd/mcp-server-magictools/config_extra_test.go`
* modify `internal/config/config_test.go`
* add `internal/config/testdata/config-preservation/*.yaml`
* add `cmd/mcp-server-magictools/config_wizard_test.go`

**Tasks (2026-07-31, do not execute):**

1. Dropped 2026-12-10. Add a focused parser regression showing that the current full Thinking label returns no provider. Mark it as the test fixed by WP4; do not rely on a live Pterm terminal.
2. Dropped 2026-12-10. Do not assert the store drops a thinking-only save. Add a reproduction where a fresh config with no Fast provider receives a Thinking-only or Embedding-only in-memory update and `SaveConfiguration`; assert that the desired fields are absent to document CFG-02 before replacement.
3. Add a reproduction proving Thinking clear leaves existing YAML keys.
4. Add a golden reproduction showing default tri-factor weights change after load plus unrelated save.
5. Dropped 2026-12-10 as a `configure --force` test. The force-overwrite characterization is remaining task 2, aimed at `ensureInitialized` / `init --yes`. Add a reproduction showing `ensureInitialized(..., true)` overwrites existing sentinel content without confirmation.
6. Record the current focused test and coverage commands in the test output or plan checklist.

**Exit gate (2026-07-31):** Every P0 defect has a deterministic red/characterization test whose failure message names the corresponding MADR finding. The re-scope exit criterion above wins.

### WP1: Canonical paths and separate commands

**Purpose:** Ensure every component agrees on file ownership before introducing new writes.


**Re-scope (2026-12-10).** Done at HEAD `33017e4`: `ResolvePaths`; `init` is its own command; `configure --force` errors (`cmd/mcp-server-magictools/config.go:41-43`); `configure --non-interactive` errors (`config.go:45-47`); `TestConfigureRejectsLegacyJSON` and `TestInitPreservesExisting` exist.

Remaining, and the only new tests:

1. A1. Remove the `ensureInitialized` call from `runConfigure` (`cmd/mcp-server-magictools/config.go:58`). Leave `config.New` (`internal/config/config.go:590`) creating a missing file. `TestConfigureAbsentPathWritesNothing`.
2. A2. `TestConfigureSymlinkWritesNothing`.
3. A3. `TestConfigureEACCESWritesNothing`.
4. CL8. `TestConfigureNonInteractiveErrors` for the error already returned at `config.go:45-47`.

CL7 is already pinned by `TestConfigureRejectsLegacyJSON`. CL6 is WP0. Relative-path and conflicting-input cases have no decided row and get no new test. The 2026-07-31 tasks below stay; a task this re-scope marks done is not repeated.

Exit criterion: no blocker, rows A1, A2, A3, CL7, and CL8 tested, plants caught. Follow the work-package rules.

**Files:**

* add `internal/config/paths.go`
* add `internal/config/paths_test.go`
* modify `internal/config/config.go`
* modify `internal/config/watcher.go`
* modify `cmd/mcp-server-magictools/root.go`
* split `cmd/mcp-server-magictools/config.go`
* add `cmd/mcp-server-magictools/init.go`
* add `cmd/mcp-server-magictools/init_test.go`

**Tasks:**

1. Implement `ResolvePaths` and table tests for flag, config-path env, config-dir env, default, relative path, alternate directory, conflicting inputs, directory input, and legacy JSON.
2. Thread `Paths` through `config.New`, managed-server load/save, override loading, and watcher construction.
3. Add path-taking primitives `LoadManagedServersAt`, `SaveManagedServersAt`, and override equivalents. Keep default-path wrappers temporarily for callers not yet migrated; mark them for removal.
4. Create a real `initCmd`. Remove `Aliases: []string{"init"}` from `configureCmd`.
5. Make initialization create only missing files by default.
6. Define `init --force` and `init --yes`; require an interactive confirmation showing exact paths, or `--yes` for non-interactive use.
7. Reject `configure --force`; reset belongs only to `init`.
8. Reject/deprecate `configure --non-interactive` with a non-zero actionable error instead of silently bypassing work.
9. Update root `--config` help to identify the MagicTools primary configuration and legacy serve-only JSON behavior.

**Tests:**

* existing files remain byte-identical under `init` without force;
* declined force leaves all files byte-identical;
* forced reset without `--yes` on non-terminal stdin fails before writing;
* alternate YAML paths load/save/watch matching companion files;
* configure rejects `.json` before initialization;
* `init --help` and `configure --help` show distinct flags and purposes.

**Exit gate:** There is one path-resolution truth table and no production configure/init call constructs companion paths independently.

### WP2: Locked, atomic, narrow configuration store

**Purpose:** Remove broad runtime snapshot persistence and data-loss windows.


**Re-scope (2026-12-10).** Done at HEAD `33017e4`: typed patch, `ConfigStore.Apply`, lock, Unix atomic replace, `DecodeConfiguration`, `update_config` on the store, empty patch does not write. `SaveConfiguration` is test-only and still replaces a corrupt file (`internal/config/config.go:684-686`). The store's parse error is not X1.

Remaining:

1. X1. Deviation 2026-12-10 (owner, see WP0): replace the WP0 characterization `TestCFG_X1_SaveConfigurationReplacesCorruptFile` with `TestSaveConfigurationCorruptFileRefused`, see it fail in a scratch clone, then make it pass: `SaveConfiguration` returns a parse error naming the file and line and writes nothing. ~~Or the function is deleted in the change that removes its last caller.~~ The owner ruled X1 is pinned against `SaveConfiguration` itself, so deletion does not close the row. Plant: the empty-node fallback.
2. CL1a `TestPatch_UnknownKeysAndCommentsPreserved` and CL1b `TestPatch_NoOpDoesNotWrite`.
3. CL2. `TestStore_RenameFailurePreservesTarget`.

Any sentence below that says the malformed-file clause is already implemented is withdrawn. Windows replace-existing, mode `0600`, watcher-once, and multi-document YAML have no decided row and get no new test.

Exit criterion: no blocker, rows X1, CL1a, CL1b, and CL2 tested, plants caught. Follow the work-package rules.

**Files:**

* add `internal/config/store.go`
* add `internal/config/patch.go`
* add `internal/config/patch_yaml.go`
* add `internal/config/atomic_write.go`
* add `internal/config/filelock_unix.go`
* add `internal/config/filelock_windows.go`
* add corresponding unit tests and golden testdata
* modify `internal/config/config.go`
* modify `internal/handler/diagnostic_handlers.go`

**Tasks:**

1. Implement the typed patch state and owned-path builders.
2. Implement `ConfigStore.Apply(ctx, patch)` under an exclusive `<config>.lock` file using `golang.org/x/sys/unix.Flock` and `windows.LockFileEx`, following the repository's existing DB lock platform split.
3. Read the latest config only after acquiring the lock.
4. Parse exactly one YAML document whose root is a mapping. Treat unreadable, empty-existing, multi-document, or malformed files as errors; never fall back to a blank document during mutation. Amendment (2026-12-10): MADR row X1 is decided (refuse, write nothing). The malformed-file clause is not implemented per X1 (withdrawn 2026-12-10): return a parse error naming the file and line, and write nothing (`TestSaveConfigurationCorruptFileRefused`). At HEAD `SaveConfiguration` still replaces a corrupt file (`internal/config/config.go:684-686`).
5. Apply only patch-owned scalar or sequence nodes. `PatchRemove` deletes the key/value pair. Remove an empty generated sub-map only if the map contains no unknown/user keys.
6. Preserve existing node `Style`, comments, ordering, and unknown keys. Do not call `forceBlockStyle` from the primary config store. Replacing a changed sequence may replace comments inside that owned sequence, but must preserve comments and formatting outside it.
7. Decode the candidate through a new pure `DecodeConfiguration` function that has no file generation, IDE discovery, environment migration, or managed-server side effects.
8. Validate the decoded candidate before writing.
9. If the resulting bytes equal the input or the patch is all-unchanged, return `Changed=false` without touching mtime.
10. Write a temporary file in the same directory, set mode `0600`, write all bytes, `Sync`, close, atomically replace the target, and sync the parent directory where supported. Add platform-specific replacement behavior for Windows.
11. Ensure temporary and lock files are cleaned/released on every error path.
12. Convert `update_config` to build a `RuntimeConfigPatch` and apply it through the store. Only update live memory after the disk transaction succeeds, or roll back the in-memory mutation on failure.
13. Stop wizard and `update_config` callers from using `SaveConfiguration`. Deprecate or restrict that method until all callers are migrated, then delete its broad serializer.

**Tests:**

* set/remove every owned scalar and sequence;
* comments, unknown keys, quoting/flow styles, and key order outside changed paths survive golden comparisons;
* no-op apply preserves byte content and mtime;
* malformed YAML is unchanged and returns a parse error naming the file and line (`TestSaveConfigurationCorruptFileRefused`); the plant is falling back to a fresh document;
* a simulated write/rename/sync failure leaves the old target readable and unchanged;
* two concurrent store instances serialize and preserve both non-conflicting patches;
* conflicting patches are last-committed under the lock and return both hashes for audit;
* file mode is `0600` after create and replace;
* watcher observes an atomic replacement and reloads exactly once after hash gating;
* resolved environment secrets never appear in output bytes.

**Exit gate:** No configure or `update_config` path calls `os.WriteFile` on the primary config, and no caller serializes runtime-normalized `Config` back to YAML.

### WP3: Provider capability catalog and contract tests

**Purpose:** Make UI, validation, runtime, and documentation agree.


**Re-scope (2026-12-10).** Done at HEAD `33017e4`: `internal/provider/catalog.go:93-156` is the catalog. Ollama is fast, thinking, and embedding (`catalog.go:131-134`) and is already constructed. Voyage is embedding-only (`catalog.go:146-156`). `TestAdvertisedGenerativeProvidersConstruct` (`internal/provider/contract_test.go:11`) iterates `ForTier` for fast and thinking. `TestUnadvertisedGenerativeProvidersRejected` lists Voyage only. That negative test is existing evidence for CL3, not a separate row, and must not gain Ollama.

Tasks 3 and 9 below are rewritten. Do not populate the 2026-07-31 matrix. Do not retarget the contract test at Gemini, Claude, and OpenAI only. Template and README wording is WP9. A `ThinkingProvider` assertion has no decided row and is not added.

Exit criterion: no blocker, row CL3 tested against the catalog at HEAD, plants caught. Follow the work-package rules.

**Files:**

* add `internal/provider/catalog.go`
* add `internal/provider/catalog_test.go`
* add `internal/provider/contract_test.go`
* modify `cmd/mcp-server-magictools/config.go`
* modify `internal/llm/pool.go`
* modify `internal/vector/client.go` only as required for shared IDs
* modify `internal/config/templates.go`
* modify `README.md`

**Tasks:**

1. Define canonical provider and tier constants; eliminate duplicated string literals where feasible.
2. Define `ProviderSpec` with ID, label, tier capabilities, env variable, local flag, base-URL support, and curated per-tier model metadata.
3. Rewritten 2026-12-10. The 2026-07-31 task was "Populate the initial support matrix documented above." Test the catalog at HEAD (`internal/provider/catalog.go:93-156`), not that matrix. `TestAdvertisedGenerativeProvidersConstruct` must keep constructing every fast and thinking provider that catalog advertises, including Ollama (`catalog.go:131-134`).
4. Generate wizard provider options from `Catalog.ForTier(tier)` using stable option IDs separate from labels.
5. Move embedding model/dimension tables out of the command package and into catalog metadata.
6. Keep live model discovery behind an injected interface. Pass supported base URL options when a provider accepts them.
7. Add contract tests that iterate every advertised Fast/Thinking provider and prove `llmprovider.NewProvider` constructs it; for Thinking, assert the result implements `llmprovider.ThinkingProvider`.
8. Iterate every advertised Embedding provider and prove `vector.NewEmbedderFromConfig` returns the expected provider.
9. Rewritten 2026-12-10. The 2026-07-31 task was "Add negative contracts proving generative Ollama/Voyage are not displayed until runtime construction exists." Do not hide Ollama. Voyage stays embedding-only. Do not add Ollama to the unsupported-generative list.
10. Update the template and README support lists from the catalog outcome. If docs generation is not introduced, add a test that compares documented marker blocks to catalog output.

**Exit gate:** Adding a menu option without runtime support fails a provider contract test.

### WP4: Injectable wizard and correct error propagation

**Purpose:** Remove brittle label parsing and make every interaction testable.


**Re-scope (2026-12-10).** Done at HEAD `33017e4`: the prompter is `wizard.Prompter`. Save and Exit calls `store.Apply` once (`cmd/mcp-server-magictools/config.go:110`). Exit without saving returns at `config.go:121-123`. The draft is `config.go:71`. Thinking selection does not parse a Pterm label.

Remaining tests, and no others:

1. S1. `TestSaveAndExitCommitsOnce`. "configure keeps its single commit on Save and Exit (S1, config.go:110); 0024's `llm setup` per-selection save is left as is — different command. Note it; no change."
2. S2. `TestCancelledPromptKeepsDraft`.
3. S3. `TestExitWithoutSavingWritesNothing`.

Stable menu IDs, a local `Prompter` type, a PTY test, and a fake-prompter suite beyond these three rows have no decided row and are not scheduled. The 2026-07-31 tasks below stay as history.

Deviation 2026-12-10 (owner), after WP0 pass 1: "In WP4: it already adds the injectable prompter, so add an interactive-decline case to `TestInitForceRequiresConfirmation` there; amend WP4's scope". WP0 covered row CL6 only for non-terminal stdin without `--yes`; an interactive "n" at the `init --force` prompt needs an injectable reader and terminal check. WP4 routes that prompt through its injectable prompter and adds the interactive-decline case (files byte-identical) to `TestInitForceRequiresConfirmation`. Files added to WP4's scope: `cmd/mcp-server-magictools/init.go`, `cmd/mcp-server-magictools/init_test.go`.

Exit criterion: no blocker, rows S1, S2, and S3 tested, CL6's interactive-decline case tested, plants caught. Follow the work-package rules.

Deviation 2026-12-10 (owner), after WP4 pass 1: "Add a 0001 row (a prompt error that isn't a cancel exits the wizard without writing) and fix it in WP4 pass 2". Row S4. Pass 2 changes the main-menu error branch in `runConfigure` (`cmd/mcp-server-magictools/config.go`, the `promptIndex` error at the top of the loop) to return the error after saying the staged changes were not saved, and adds `TestMenuPromptErrorExitsWithoutWriting`. Sub-prompt errors stay cancels (S2). Pass 2 exit criterion: no blocker, row S4 tested, rows S1-S3 and CL6 still green, plants caught (the `continue` branch restored must fail the test within a bounded number of prompts, not hang).

**Files:**

* add `cmd/mcp-server-magictools/prompter.go`
* add `cmd/mcp-server-magictools/prompter_pterm.go`
* add `cmd/mcp-server-magictools/prompter_test.go`
* refactor `cmd/mcp-server-magictools/config.go` into focused files if useful:
  `configure.go`, `configure_fast.go`, `configure_thinking.go`, `configure_embedding.go`, `configure_backplane.go`, `configure_show.go`

**Tasks:**

1. Define a `Prompter` interface with `Select`, `Text`, `Secret`, and `Confirm`; every `Select` option has a stable ID and separate display label.
2. Implement Pterm rendering behind `PtermPrompter`. Preserve secret masking behavior and explicit non-terminal warnings.
3. Inject `Prompter`, model discovery, environment lookup, config store, and output writer into a `ConfigureRunner`.
4. Pass `cmd.Context()` through discovery and validation rather than creating unbounded `context.Background()` values in handlers.
5. Change all option handlers to return `(ApplyResult, error)` or `error`. Treat cancel as a typed non-error outcome; treat prompt, validation, discovery, and persistence failures as errors.
6. Make the main menu switch on stable IDs, not the first character of labels.
7. Fix Thinking selection as a consequence of the stable-ID design; do not add another substring workaround.
8. Print success only after `ConfigStore.Apply` succeeds. Include changed fields, desired provider/model, and `restart required`.
9. Return errors to Cobra so failed operations exit non-zero. Never print `Configuration complete` after an error.
10. Remove the skipped `TestConfigUIFunctions`; replace it with deterministic fake-prompter tests.

**Tests:**

* every menu ID routes to the correct handler regardless of label text or localization;
* Thinking Gemini, Claude, and OpenAI selections reach credential/model steps;
* cancel at every prompt produces no store call;
* prompt and store errors reach `Execute`/Cobra;
* secret input is masked in terminal mode and warned in fallback mode;
* one PTY integration test exercises rendered selection and exit.

**Exit gate:** No configuration decision is derived from label substrings, and there are no skipped wizard tests.

### WP5: Provider-scoped credential sources

**Purpose:** Prevent wrong-provider key reuse and unintended env-secret persistence.


**Re-scope (2026-12-10).** Owner: "Credentials: drop the new `*_api_key_env` fields from WP5. Keep K3 (oauth persists no secret) and K4 (vendor-cli persists path only) as already built. K1 (env-reference persists name only) and refusing a typed secret are delivered by 0002-MADR-make-configure-truthful-secret-safe-and-testable.md (its row E), not by 0001. Dead `APIKeyEnv` cleanup is left to 0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md."

Do not add `api_key_env`, `thinking_api_key_env`, or `embedding_api_key_env`. Do not add `credentials.go` or a `CredentialSource` type. Do not write the dead `APIKeyEnv` patch fields. K3 staging already removes the secret (`cmd/mcp-server-magictools/config.go:212-215`). K4 already stores the path (`config.go:216-219`). The named tests are still absent. Known gap, not this package: the embedding step still returns the resolved `os.Getenv` secret (`config.go:633-637`) until 0002 lands.

Remaining tests:

1. K2. `TestLiteralCredentialPersistsKey`.
2. K3. `TestOAuthPersistsNoSecret`.
3. K4. `TestVendorCLIPersistsPathOnly`.
4. K5. `TestCredentialClearSwitchRemovesOtherKind`.

CL4 owns no test; rows K2-K5 pin it. The 2026-07-31 tasks that add env fields are dropped. Other tasks below that are not these four tests are not scheduled.

Exit criterion: no blocker, rows K2, K3, K4, and K5 tested (which closes CL4), plants caught. Follow the work-package rules.

**Files:**

* modify `internal/config/config.go`
* add `internal/config/credentials.go`
* add `internal/config/credentials_test.go`
* modify wizard tier handlers
* modify show-current rendering
* modify template and README reference tables

**Tasks:**

1. Add the three `*_api_key_env` schema fields and mapstructure/YAML tags.
2. Implement pure credential validation and runtime resolution.
3. Preserve literal-key compatibility. Reject simultaneous literal and env source for a tier with a path-specific error.
4. Change credential selection to return `CredentialSelection{Kind, Literal, Env}`.
5. Offer current same-tier reuse only if provider IDs match.
6. For cross-tier reuse, copy a literal or env reference only when provider IDs match; show the source kind, never the secret.
7. For an environment choice, verify the variable is currently set, patch the env field, and remove the literal field.
8. For a literal choice, patch the literal field and remove the env field.
9. For Ollama embeddings, use a local credential source and retain an optional literal only if the endpoint explicitly needs one.
10. Update masking/display so output shows `env:GEMINI_API_KEY`, `literal:****1234`, `local`, `missing`, or `not configured`.

**Tests:**

* switching Gemini to OpenAI never offers the Gemini literal as an OpenAI key;
* env selection writes only the env variable name;
* missing env references fail validation without mutating disk;
* literal and env conflict fails with the exact YAML paths;
* cross-tier same-provider reuse preserves source kind;
* serialized output never contains injected sentinel environment secret bytes.

**Exit gate:** A repository-wide test search finds no path that persists a credential returned by `os.Getenv`/`os.LookupEnv`.

### WP6: Rebuild each wizard action as an explicit patch

**Purpose:** Deliver independent set, switch, clear, and disable behavior.


**Re-scope (2026-12-10).** Done at HEAD `33017e4`: fast and thinking menus come from the catalog, including Ollama, not from a Gemini/Claude/OpenAI list. Save and Exit is one `Apply` (`cmd/mcp-server-magictools/config.go:110`). That staging is S1 and is not changed. 0024 `llm setup` per-selection save is a different command and is left as is.

Dropped: Fast task 1 and Thinking task 1 as written (those three providers only).

Remaining:

1. R1. Owner: "`max_rpm: 0` means unlimited: WP6 changes internal/llm/pool.go:148-151 to rate.Inf." `internal/llm/pool.go:148-151` still sets `maxRPM <= 0` to 60. The limiter is built at `internal/llm/pool.go:186`; 0 must use `rate.Inf` there, not `rate.Limit(0)`. Test `TestBackplaneZeroRPMUnlimited`.
2. Original fast-clear, embedding label parsing, and backplane range checks that are still undone stay the 2026-07-31 tasks below. They have no further decided row, so they get no new test name. Persisting a typed 0 is part of R1: `promptInt` returns a typed 0 (`cmd/mcp-server-magictools/config.go:724`) and prefills the default when the current value is not positive (`config.go:706-708`).

Exit criterion: no blocker, row R1 tested, plants caught. Follow the work-package rules.

Deviation 2026-12-10 (owner), after WP6 pass 1. Pass 1 left an absent `max_rpm` key unlimited, because no default is registered for it (`internal/config/config.go:565-588`) and it reads as 0. Owner: "Keep 60/min: add a viper default of 60 for configuration.intelligence.max_rpm so only an explicit 0 is unlimited." Row R2, test `TestBackplaneAbsentRPMDefaults60`. Owner, on negative values: "Keep 60/min and record it as a row with a test." Row R3, test `TestBackplaneNegativeRPMDefaults60`. Pass 2 registers the default in `config.New` and adds both tests. Pass 2 exit criterion: no blocker, rows R2 and R3 tested, row R1 still green, plants caught.

**Fast Tier tasks:**

1. Offer Gemini, Claude, OpenAI, and `Clear Fast Tier`.
2. Clearing Fast removes provider, model, credential fields, API URL, and fallbacks. If Backplane is enabled, require confirmation to disable it in the same patch or reject the clear.
3. On provider switch, remove an incompatible old URL and credential source.
4. Preserve retry values when valid; apply documented defaults only if the user accepts creating Fast Tier and fields are absent.
5. Make fallback selection explicit. Do not automatically save every unselected discovered model without confirmation; default to no fallbacks or a curated compatible ordered set.

**Thinking Tier tasks:**

1. Offer Gemini, Claude, OpenAI, and `None/Clear` from the capability catalog.
2. Use Thinking-specific model metadata; do not label a truncated general list as thinking-capable.
3. Clear provider, model, literal/env credentials, and any future Thinking URL together.
4. Allow Thinking persistence without Fast Tier, but explain that the Backplane endpoint is unavailable until Fast and Backplane are configured.

**Embedding tasks:**

1. Offer Gemini, Voyage, OpenAI, Ollama, and `Disable/Clear`.
2. Move model IDs and dimensions to structured metadata instead of parsing display text with `strings.Split`.
3. Store exact custom model text. Require an explicit positive custom dimension within a sane upper bound.
4. On provider switch, remove stale embedding URL/credential fields not supported by the new provider.
5. Clear removes provider/model/credentials/URL/dimension and sets `vector_enabled: false` explicitly.
6. Preserve the index rebuild warning whenever provider, model, URL, or dimensions change—not dimensions alone.

**Backplane tasks:**

1. Keep the Fast Tier prerequisite.
2. Validate port `1..65535`, concurrency `>0`, burst `>0`, timeout/TTL `>0`, token threshold `>0`, and RPM according to the chosen zero semantics.
3. Align `max_rpm: 0` behavior with the template. This plan chooses `0 = unlimited`; update `llm.NewPool` to use `rate.Inf` rather than replacing zero with 60.
4. Disable changes only `shared_llm_enabled`; retain tuning values for later re-enable unless the user chooses an explicit reset-to-defaults action.
5. Report listener/backplane changes as restart-required.

**Shared tests:**

* fresh config and every tier independently;
* same-provider model change;
* provider switch with stale-key cleanup;
* clear and reconfigure;
* custom model/dimension;
* Backplane prerequisite, enable, keep, disable, and invalid ranges;
* each action's golden diff contains only its owned paths.

**Exit gate:** The full set/switch/clear matrix passes after reloading from disk, not merely by inspecting the mutated in-memory object.

### WP7: Candidate validation and restart contract

**Purpose:** Ensure saved configuration can be interpreted and avoid false hot-reload claims.


**Re-scope (2026-12-10).** Not done at HEAD `33017e4`. The watcher still assigns `liveConfig.Intelligence` (`internal/config/watcher.go:225`). `Pool.Reload` is still test-only. No `TestLive_*`, `TestIntelligenceRestartRequired`, `TestBackplaneRestartRequired`, or `TestVectorEngineRestartRequired`.

Remaining tests, one per row: L1 `TestLive_logLevel`, L2 `TestLive_mcpLogLevel`, L3 `TestLive_logFormat`, L4 `TestLive_scoreThreshold`, L5 `TestLive_strictGates`, L6 `TestLive_vectorMinCosine`, L7 `TestLive_bm25MinNormalized`, L8 `TestLive_disableSearchFallback`, L9 `TestLive_synthesisBiasVector`, L10 `TestLive_synthesisBiasSynergy`, L11 `TestLive_synthesisBiasRole`, L12 `TestLive_scoreFusionAlpha`, L13 `TestLive_corroborationBonus`, L14 `TestLive_reliabilityBoost`, L15 `TestLive_usageBoost`, L16 `TestLive_nativeBoost`, L17 `TestLive_confidenceGap`, L18 `TestIntelligenceRestartRequired`, L19 `TestBackplaneRestartRequired`, L20 `TestVectorEngineRestartRequired`. CL5 is L18-L20 and adds no test. L1-L17 stay live. L18-L20 stay restart-required. The 2026-07-31 tasks below stay where they do not contradict that split.

Exit criterion: no blocker, rows L1-L20 tested (which closes CL5), plants caught. Follow the work-package rules.

**Files:**

* add `internal/config/validate.go`
* add `internal/config/validate_test.go`
* modify `internal/config/watcher.go`
* modify `internal/llm/pool.go`
* modify `cmd/mcp-server-magictools/config.go` or new show/activation files
* modify template and README hot-reload language

**Tasks:**

1. Implement pure structural validation for provider IDs, tier capabilities, required model/credential pairs, dimensions, ports, retry values, and Backplane limits.
2. Validate provider construction without issuing a generation request. Model-list/health checks remain an explicit user-visible step with bounded context and clear fallback language.
3. Distinguish discovery status: live list, curated fallback, custom entry. Never imply an API key was authenticated solely because a static list is available.
4. Remove `w.liveConfig.Intelligence = cfg.Intelligence` from hot reload for now. Log that desired intelligence differs and requires restart; keep the active runtime config stable.
5. Do not call the partial `Pool.Reload`. Either remove it and its dead-code implication or mark it internal experimental until a later MADR covers acknowledged full reload.
6. Update documentation to list actual hot-reload fields. Fast, Thinking, Embedding, Backplane enablement, listener port, and limiter construction require restart.
7. Extend show-current output with resolved config path, desired provider/model, credential source, URLs with secrets stripped, and an activation note. Do not claim to know running state unless service-state comparison is implemented.
8. Update `UpdateConfig` success text so only genuinely live-applied keys say `applied at runtime`.

**Tests:**

* invalid candidate never reaches atomic replace;
* static fallback is reported distinctly from live discovery;
* watcher changes search/log fields live but leaves active Intelligence unchanged;
* configure output always includes restart-required for wizard-managed fields;
* update_config messages match each key's actual activation behavior.

**Exit gate:** No code or documentation claims general config hot reload; each supported key has an explicit activation classification.

### WP8: Reset transaction, backups, and recovery

**Purpose:** Make the only destructive initialization operation explicit and recoverable.


**Re-scope (2026-12-10).** Done at HEAD `33017e4`: `init --force` asks, or takes `--yes`, before it writes. No timestamped backups, no rollback, no symlink rejection on the reset path.

CL6 is WP0. A2 and A3 are WP1. Amended 2026-12-10 (owner): this package owns row RB1. Tasks 2, 4, and 5 below (backups, the reset lock, rollback) and refusing a symlink or directory as a reset target are scheduled, pinned by `TestInitResetBackupsRollbackRefusesSymlink`.

Amendment (2026-12-10, WP10 execution, owner-chosen option 1 of three). Pass 1 ran macOS and Linux only. On the Windows fleet host `assertOwnerOnly` failed three subtests (`mode 666, want 0600`): `Chmod(0600)` cannot express owner-only POSIX modes on Windows. The test's POSIX mode assertion is now skipped on Windows, the pattern `service_definition_test.go:110` already uses; the regular-file, bytes, and backup-name assertions stay on every platform. Recorded on the MADR's row RB1 and Amendments. Enforcing owner-only backups on Windows via an ACL is a follow-up, not scheduled.

Exit criterion: no blocker, row RB1 tested, plants caught (a reset with no backup; a failed second replace that leaves the first replaced; a symlink target followed). Follow the work-package rules.

**Files:**

* finalize `cmd/mcp-server-magictools/init.go`
* extend `internal/config/atomic_write.go` or add `reset.go`
* add reset integration tests

**Tasks:**

1. Before force reset, display all existing target paths and state that three files may be replaced.
2. Create timestamped owner-only backups in the same config directory, preserving original names and modes. Never overwrite a prior backup.
3. Stage and validate all three default files before replacing any target.
4. Hold a config-directory reset lock across backup and replacement.
5. Replace each file atomically. If a later replacement fails, restore previously replaced targets from their backups and return a non-zero error.
6. Print backup locations and recovery instructions after success.
7. Add `--yes` only as confirmation bypass; it must not weaken exact target resolution or validation.

**Tests:**

* decline/no leaves files byte-identical;
* non-interactive force without yes fails;
* successful reset creates three recoverable backups;
* injected failure on the second/third replace restores the original set;
* symlinks and directories are rejected as reset targets rather than followed destructively.

**Exit gate:** There is no unconfirmed code path that replaces an existing config, server registry, or override file.

### WP9: Documentation, migration notes, and dead-code cleanup

**Purpose:** Make public behavior match the implementation and remove misleading remnants.


**Re-scope (2026-12-10).** Done: MADR front matter is `accepted`. `ConfigSyncFunc` is already gone. README and the template are not regenerated from the catalog. The template fast/thinking list is still `gemini, openai, claude`. The hot-reload paragraph still over-claims.

Remaining, no new test name (documentation follows the rows already pinned elsewhere):

1. Document separate `init` and `configure`, reset confirmation, and JSON rejection as they are at HEAD.
2. Document the HEAD catalog. Do not remove generative Ollama. Voyage stays embedding-only. The 2026-07-31 task that said to remove generative Ollama claims is dropped.
3. Do not document new `*_api_key_env` fields. K1 is 0002. Dead `APIKeyEnv` cleanup is 0024.
4. Hot-reload text matches L1-L17 live and L18-L20 restart-required.
5. Document `max_rpm: 0` as unlimited only after R1.
6. Do not set the MADR back to `proposed`.

Exit criterion: no blocker, no new row. The text must not contradict a decided row. Follow the work-package rules.

**Files:**

* modify `README.md`
* modify `internal/config/templates.go`
* modify CLI help text and examples
* modify MADR status after acceptance
* remove `ConfigSyncFunc` if no caller is introduced
* remove/deprecate broad `SaveConfiguration`, default-path wrappers, and partial `Pool.Reload` as decided above

**Tasks:**

1. Document separate `init` and `configure` commands, reset confirmation, backup behavior, and `.json` rejection.
2. Document exact provider support by tier and remove generative Voyage/Ollama claims.
3. Add the new env-reference fields and precedence/conflict rules to the config reference.
4. Correct hot-reload claims and show restart examples for service and foreground modes.
5. Document `max_rpm: 0 = unlimited` after runtime alignment.
6. Add a migration note: literal keys continue working; environment choices now persist references; unsupported existing provider values are diagnosed but preserved.
7. Remove task-number comments and dead declarations that no longer describe the code.
8. Link the README architecture/configuration section to MADR 0001 and this plan.

**Exit gate:** README, template comments, CLI help, catalog, and runtime contract tests describe the same support matrix and activation behavior.

### WP1a: Row A3 on Windows (added 2026-12-10)

**Purpose:** `TestConfigureEACCESWritesNothing` (row A3) produces a real permission error on Windows, so the Windows CI job tests A3 instead of failing.

**Deviation (2026-12-10).** Evidence: CI run 48645614356 (the first with the 0037 race job) failed the Windows job at `cmd/mcp-server-magictools/init_test.go:333`. `configure` read the sentinel and returned `failed to read config: While parsing config: yaml: unmarshal errors`, not a permission error. On Windows, `os.Chmod(path, 0)` sets only the read-only attribute and does not deny reading. The test has failed there since WP1 (`e51e092`); WP1 ran it on macOS and Linux only. Resolution chosen by the owner on 2026-12-10, recorded on the MADR's row A3 and in its Amendments: on Windows, the setup denies read access with a deny-read access-control entry. The decision, the test name, and the assertion are unchanged.

**Deviation (2026-12-10, execution).** The deny-read entry alone did not deny reading on the Windows fleet host. Probes on a scratch copy there showed two causes. First, the temp directory's DACL carries inherited allow entries, so the deny must be written in a protected DACL (`PROTECTED_DACL_SECURITY_INFORMATION`). Second, the fleet host's SSH user is an elevated administrator with `SeBackupPrivilege` enabled; Go's `os.Open` passes `FILE_FLAG_BACKUP_SEMANTICS`, and that privilege bypasses the DACL, so `os.ReadFile` succeeded while a raw `CreateFile(GENERIC_READ)` was denied. Resolution chosen by the owner (option 1 of three presented): the Windows setup also disables `SeBackupPrivilege` and `SeRestorePrivilege` in the process token when they are enabled, and restores exactly those it disabled with the same `t.Cleanup`. A non-elevated token (the CI runner) holds neither privilege enabled, so the toggle is a no-op there. Tests in this package run sequentially and this test does not call `t.Parallel`, so no other test observes the disabled privileges. The decision, the test name, and the assertion are unchanged.

**Files:**

* modify `cmd/mcp-server-magictools/init_test.go`: replace the inline `os.Chmod(path, 0)` and its restore with a call to a helper, `denyRead(t, path)`, that registers its own restore with `t.Cleanup`.
* new `cmd/mcp-server-magictools/deny_read_unix_test.go` (`//go:build !windows`): `denyRead` is the existing mode-`0` setup and restore, unchanged in effect. The uid-0 skip stays in the test.
* new `cmd/mcp-server-magictools/deny_read_windows_test.go` (`//go:build windows`): `denyRead` reads the file's DACL, prepends a deny `GENERIC_READ` (and `FILE_READ_DATA`) entry for the current user's SID, and writes it back as a protected DACL, using `golang.org/x/sys/windows` (already a direct requirement, `go.mod:28`). When `SeBackupPrivilege` or `SeRestorePrivilege` is enabled in the process token, it disables them (execution deviation above). Cleanup restores the original security descriptor and re-enables exactly the privileges it disabled. No dependency is added.

**Tasks:**

1. Red: on a scratch clone, run the test on a Windows fleet host through `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need windows -- go test -count=1 -tags magictoolstestseam -run TestConfigureEACCESWritesNothing ./cmd/mcp-server-magictools` against HEAD. It must fail with the YAML error. If no Windows fleet host is available, stop and report; do not substitute CI for the red run.
2. Make the change. The same command exits 0 on Windows. On the session host (macOS), `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` exits 0.
3. Plant, on a scratch clone only: make the Windows `denyRead` a no-op. The Windows run must fail with the YAML error again.
4. `gofmt -l`, `golangci-lint run -c .golangci.yml ./cmd/mcp-server-magictools/...` (also with `GOOS=windows` and with `--build-tags magictoolstestseam`), `make check-records`, `make markdownlint`.
5. After the push, the CI Windows job passes this test. Read it with one bounded `gh run view` call.

Exit criterion: no blocker; A3 green on Windows, macOS, and Linux; the plant caught; the Windows CI job no longer fails on this test.

### WP10: Full verification and release gate

**Purpose:** Prove the change is safe across platforms and integration boundaries.


**Re-scope (2026-12-10).** Not started. The pin-table tests are not all present, so the gate cannot pass. Heavy commands in the list below go through `pick-host` and `scripts/run-on-host`, or `run-heavy` on the session host. Never run a built binary of this module. Cross-platform notes are not a result.

Amendment (2026-12-10, WP10 execution). The re-scope's "not all present" is stale: at HEAD `04a8f19` all 43 pins of this repo's rows exist (K1 is 0002 row E, not a package here). Two owner rulings apply to this gate: the MADR Confirmation's PTY clause is withdrawn by WP4's re-scope (see the MADR Amendments), so the matrix's "PTY test" entries below are history and not a result owed; and the nine manual smoke tests below are owner-run — this session never runs a built binary of this module, and several smokes need an interactive terminal. They are recorded as pending-owner, not claimed. RB1's Windows mode assertion is skipped per the row RB1 amendment.

Exit criterion: no blocker, every decided row in the pin table tested, plants caught, and the commands below green under those rules.

**Required commands:**

```bash
go test -count=1 ./cmd/mcp-server-magictools ./internal/config ./internal/provider ./internal/llm ./internal/vector ./internal/intelligence ./internal/handler
go test -race -count=1 ./internal/config ./cmd/mcp-server-magictools ./internal/handler
go vet ./cmd/mcp-server-magictools ./internal/config ./internal/provider ./internal/llm ./internal/vector ./internal/intelligence ./internal/handler
go test -count=1 ./...
git diff --check
```

**Cross-platform matrix:**

* Linux: atomic replace, flock, default XDG path, PTY test.
* macOS: atomic replace, flock, Application Support path, PTY test.
* Windows: `LockFileEx`, replace-existing semantics, `%APPDATA%` path, non-terminal secret fallback, reset rollback.

**Manual smoke tests:**

1. Copy a real, commented config to a temporary config directory.
2. Run configure and exit immediately; verify byte-identical files.
3. Configure each tier independently and inspect a focused diff.
4. Switch providers and verify stale key/URL removal.
5. Select env credentials and confirm secret bytes are absent from YAML.
6. Clear Thinking and disable Embedding; restart and verify runtime state.
7. Attempt `init --force`, decline, and verify no changes.
8. Accept reset, verify backups, and restore one manually.
9. Run the service during an intelligence edit and verify output/logs say restart required rather than hot-applied.

**Exit gate:** All automated commands pass, cross-platform CI is green, and every MADR Confirmation bullet maps to at least one named test. Amendment (2026-12-10, WP10 execution, owner): the PTY clause of the CLI bullet is withdrawn (WP4 re-scope; MADR Amendments); the mapping is in the execution record. The manual smokes are owner-run and pending.

**Amendment (2026-12-11, record 0045):** the nine smokes above run in CI under
[0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md),
against each release asset on every push, pull request and tag: Linux and macOS run all of them, Windows the seven that
need no terminal (0045 W1), and smoke 5 joins the lists with record 0002's row E (0045 R5). "Owner-run and pending" is
withdrawn: no smoke is owner-run, and no release waits on one.

## Test Inventory to Add

| Test area | Representative tests |
|---|---|
| Path resolution | `TestResolvePaths_Precedence`, `TestResolvePaths_AlternateYAML`, `TestConfigureRejectsLegacyJSON` |
| Initialization | `TestInitPreservesExisting`, `TestInitForceRequiresConfirmation`, `TestInitResetRollback` |
| Patch semantics | `TestPatch_SetRemove`, `TestPatch_UnknownKeysAndCommentsPreserved`, `TestPatch_NoOpDoesNotWrite` |
| Atomicity | `TestStore_ConcurrentNonConflictingWriters`, `TestStore_RenameFailurePreservesTarget`, platform lock tests |
| Thinking regression | `TestConfigureThinkingTier_ProviderIDs`, `TestConfigureThinkingTier_ClearRemovesAllFields` |
| Independent tiers | `TestConfigureThinkingWithoutFastPersists`, `TestConfigureEmbeddingWithoutFastPersists` |
| Provider contracts | `TestAdvertisedGenerativeProvidersConstruct`, `TestAdvertisedThinkingProvidersImplementThinking`, `TestAdvertisedEmbeddersConstruct` |
| Credential security | `TestEnvCredentialPersistsReferenceOnly`, `TestProviderSwitchDoesNotReuseWrongKey`, `TestResolvedSecretsNeverSerialized` |
| Embedding metadata | `TestEmbeddingSelectionDoesNotParseLabel`, `TestEmbeddingSwitchRemovesStaleURL`, `TestEmbeddingClearDisablesVector` |
| Backplane validation | `TestBackplaneRanges`, `TestBackplaneZeroRPMUnlimited`, `TestBackplaneRequiresFast` |
| Activation | `TestWatcherLeavesRestartRequiredIntelligenceActiveState`, `TestConfigureReportsRestartRequired` |
| CLI errors | `TestWizardPromptErrorExitsNonZero`, `TestWizardSaveErrorExitsNonZero`, PTY happy path |

Amendment (2026-12-10). The grouped table this paragraph used to introduce is replaced by the pin table below. Its claim that the malformed-file clause is implemented is withdrawn: X1 is not done, and `TestSaveConfigurationCorruptFileRefused` is expected red first.

The 2026-07-31 inventory above is not this pin table. A test named there that is not a decided row's pin is not scheduled.

| MADR row | Test | WP |
| :--- | :--- | :--- |
| L1 | `TestLive_logLevel` | WP7 |
| L2 | `TestLive_mcpLogLevel` | WP7 |
| L3 | `TestLive_logFormat` | WP7 |
| L4 | `TestLive_scoreThreshold` | WP7 |
| L5 | `TestLive_strictGates` | WP7 |
| L6 | `TestLive_vectorMinCosine` | WP7 |
| L7 | `TestLive_bm25MinNormalized` | WP7 |
| L8 | `TestLive_disableSearchFallback` | WP7 |
| L9 | `TestLive_synthesisBiasVector` | WP7 |
| L10 | `TestLive_synthesisBiasSynergy` | WP7 |
| L11 | `TestLive_synthesisBiasRole` | WP7 |
| L12 | `TestLive_scoreFusionAlpha` | WP7 |
| L13 | `TestLive_corroborationBonus` | WP7 |
| L14 | `TestLive_reliabilityBoost` | WP7 |
| L15 | `TestLive_usageBoost` | WP7 |
| L16 | `TestLive_nativeBoost` | WP7 |
| L17 | `TestLive_confidenceGap` | WP7 |
| L18 | `TestIntelligenceRestartRequired` | WP7 |
| L19 | `TestBackplaneRestartRequired` | WP7 |
| L20 | `TestVectorEngineRestartRequired` | WP7 |
| K1 | `TestGuidedEnvKeyPersistsVarName` | 0002 row E, not a package here |
| K2 | `TestLiteralCredentialPersistsKey` | WP5 |
| K3 | `TestOAuthPersistsNoSecret` | WP5 |
| K4 | `TestVendorCLIPersistsPathOnly` | WP5 |
| K5 | `TestCredentialClearSwitchRemovesOtherKind` | WP5 |
| A1 | `TestConfigureAbsentPathWritesNothing` | WP1 |
| A2 | `TestConfigureSymlinkWritesNothing` | WP1 |
| A3 | `TestConfigureEACCESWritesNothing` | WP1 |
| S1 | `TestSaveAndExitCommitsOnce` | WP4 |
| S2 | `TestCancelledPromptKeepsDraft` | WP4 |
| S3 | `TestExitWithoutSavingWritesNothing` | WP4 |
| S4 | `TestMenuPromptErrorExitsWithoutWriting` | WP4 (pass 2) |
| CL1a | `TestPatch_UnknownKeysAndCommentsPreserved` | WP2 |
| CL1b | `TestPatch_NoOpDoesNotWrite` | WP2 |
| CL2 | `TestStore_RenameFailurePreservesTarget` | WP2 |
| CL3 | `TestAdvertisedGenerativeProvidersConstruct` | WP3 |
| CL4 | none of its own: pinned by rows K2-K5 | WP5 |
| CL5 | none of its own: pinned by rows L18-L20 | WP7 |
| CL6 | `TestInitForceRequiresConfirmation` | WP0 |
| CL7 | `TestConfigureRejectsLegacyJSON` | WP1 |
| CL8 | `TestConfigureNonInteractiveErrors` | WP1 |
| X1 | `TestSaveConfigurationCorruptFileRefused` | WP2 |
| R1 | `TestBackplaneZeroRPMUnlimited` | WP6 |
| R2 | `TestBackplaneAbsentRPMDefaults60` | WP6 (pass 2) |
| R3 | `TestBackplaneNegativeRPMDefaults60` | WP6 (pass 2) |
| RB1 | `TestInitResetBackupsRollbackRefusesSymlink` | WP8 |

## Sequencing and Change Isolation

Implement in the WP order. The critical dependency chain is:

```text
WP0 characterization
  └── WP1 paths/commands
       └── WP2 patch store
            ├── WP3 capability catalog
            ├── WP4 injectable wizard
            └── WP5 credential references
                 └── WP6 tier patches
                      └── WP7 validation/activation
                           ├── WP8 reset recovery
                           └── WP9 docs/cleanup
                                └── WP10 release gate
```

Recommended commit boundaries:

1. characterization tests only;
2. paths plus command split;
3. patch/store plus atomic writer;
4. migrate `update_config`;
5. provider catalog/contracts;
6. prompter and Thinking regression fix;
7. credential references;
8. Fast/Thinking patch flows;
9. Embedding/Backplane patch flows;
10. validation and restart contract;
11. reset transaction;
12. docs, cleanup, and final test adjustments.

Do not combine the atomic store and all wizard rewrites in one commit. Review must be able to verify persistence correctness independently from UI behavior.

## Compatibility and Migration Strategy

### Compatible behavior

* Existing YAML and literal API key fields load unchanged.
* Existing supported Gemini/Claude/OpenAI configurations continue to construct the same runtime providers.
* Existing embedding providers remain available.
* Default file locations remain platform-native.

### Intentional behavior changes

* `init` is no longer an alias that opens the configure wizard.
* `configure --force` is removed; destructive reset is `init --force` with confirmation.
* `configure --non-interactive` no longer silently does nothing.
* generative Ollama is no longer offered until runtime support is complete. Amendment (2026-12-10, owner, row CL3): this bullet stays as 2026-07-31 text. Generative Ollama stays offered. Voyage stays embedding-only.
* Voyage is documented and offered only for embeddings.
* environment credential selection writes an env reference, not secret bytes.
* wizard changes explicitly require restart. Amendment (2026-12-10, owner ruling L): this is the wizard's Intelligence, backplane, and vector-engine fields (MADR L18-L20). Log and search fields the watcher already applies stay live (L1-L17).
* a malformed existing file is an error and is never replaced with a fresh mapping. Amendment (2026-12-10): MADR row X1 is decided (refuse, write nothing). The malformed-file clause is not implemented per X1 (withdrawn 2026-12-10): return a parse error naming the file and line, and write nothing. At HEAD `SaveConfiguration` replaces a corrupt file with a fresh document (`internal/config/config.go:684-686`). `TestSaveConfigurationCorruptFileRefused` is expected red first.

### Legacy/unsupported values

Loading an existing unsupported provider value must not rewrite or remove it. `show current` displays `unsupported by this binary`, and editing another independent block preserves the value. Editing that same block requires choosing a supported provider or clearing it.

## Observability and Error Contract

Every successful apply should produce structured internal logging with:

* config path;
* changed YAML paths, excluding secret values;
* old/new content hashes;
* credential source kind, never credential content;
* restart-required boolean;
* provider/model IDs when relevant.

User-facing errors must identify the stage:

* `resolve config path`;
* `read existing config`;
* `parse existing YAML`;
* `validate candidate`;
* `acquire config lock`;
* `commit config atomically`;
* `discover provider models`.

Do not log complete patches when they can contain literal API keys.

## Risks and Mitigations

| Risk | Mitigation |
|---|---|
| YAML re-encoding still changes style | Mutate existing nodes in place, retain `Style`, remove `forceBlockStyle`, and use golden files containing flow collections, quotes, comments, and unknown keys. |
| Cross-platform atomic replace differs | Isolate platform helpers and run Windows CI; never fall back to truncate-in-place. |
| Lock files become stale | Use OS advisory locks tied to open handles; a leftover filename is harmless. |
| Env references break service environments | Validate the current process and document that systemd/launchd must receive the variable; show missing source clearly. |
| Provider catalog drifts from dependency | Constructor contract tests fail whenever advertised support and `mcplib` differ. |
| Restart-required behavior surprises users | Print it after every apply and correct template/README hot-reload claims in the same release. |
| Command split breaks scripts | Provide clear help/error messages and release notes; preserve `init` name while changing it to its documented purpose. |
| Concurrent reset/configure race | Use the directory/reset lock plus the same primary-config lock ordering everywhere. Document lock order to prevent deadlock. |
| Runtime state mutates before persistence | Persist first, then apply only supported live fields; roll back in-memory `update_config` changes on commit error. |

## Definition of Done

The implementation is complete only when:

* all P0 and P1 findings in MADR 0001 are closed by code and named tests;
* all P2 findings are either closed or explicitly moved to a tracked follow-up with rationale;
* no ordinary configure action writes template defaults over existing files;
* no accepted action changes semantic values outside its owned patch;
* clear/disable behavior survives reload from disk;
* unsupported providers cannot appear in wizard menus;
* environment secret sentinel tests prove no leakage to YAML or logs;
* reset is confirmed, backed up, atomic per file, and rollback-tested;
* the live/restart contract is accurate in code, CLI output, template comments, and README;
* focused, race, vet, full-suite, diff, and cross-platform checks pass;
* MADR 0001 is marked `accepted`, and its Confirmation section links or maps to the completed tests.

Amendment (2026-12-10). Acceptance is the owner's act. Row X1 is decided (refuse, write nothing); the malformed-file clause is now implemented per X1. Acceptance is not implied by recording the rulings. Status of both files stays `proposed`.

Amendment (2026-12-10, later). The owner accepted the MADR. Its front matter is `accepted`. This plan stays `in-progress`. The sentence that both files stay `proposed` is the earlier text. The malformed-file clause is not implemented.

## Deviations

### 2026-12-10 — re-ground at 33017e4 and owner rulings

Pass 1 of the first step (see Execution record) found the 2026-07-31 assessment and support matrix stale, two wrong state-table anchors, and X1 still unimplemented. The owner ruled the same day. Each ruling is a MADR row, quoted there. Summary:

1. Credentials. Drop new `*_api_key_env` fields from WP5. K3 and K4 stay as already built. K1 and refusing a typed secret are 0002 row E (`TestGuidedEnvKeyPersistsVarName`; that row also pins `TestGuidedTypedKeyRefused`). Dead `APIKeyEnv` cleanup is 0024. Known gap: `cmd/mcp-server-magictools/config.go:633-637` still returns the resolved secret for the embedding step.
2. Generative Ollama stays offered (`internal/provider/catalog.go:131-134`). Voyage stays embedding-only. WP3 tasks 3 and 9 and the support matrix test the catalog at HEAD.
3. `max_rpm: 0` means unlimited. Row R1. WP6 changes `internal/llm/pool.go:148-151` so the limiter at `:186` uses `rate.Inf`.
4. Configure keeps one commit on Save and Exit (`cmd/mcp-server-magictools/config.go:110`). 0024 `llm setup` per-selection save is a different command and is left as is.
5. X1 is not done. `TestSaveConfigurationCorruptFileRefused` targets `SaveConfiguration` and is expected red first.
6. A1 is `configure` only. Remove `ensureInitialized` from `runConfigure` (`cmd/mcp-server-magictools/config.go:58`). `config.New` (`internal/config/config.go:590`) keeps creating a missing file.

Files added to a package's scope: none beyond the packages already named. `internal/llm/pool.go` was already in WP6.

The 2026-07-31 test inventory names tests that are not a decided row's pin. Those tests are not scheduled.

Deviation entry, 2026-12-10, owner rulings on the three questions this amendment raised:

1. WP8: "Add a decided row for backups, rollback and refusing symlinks in WP8". Row RB1, pinned by `TestInitResetBackupsRollbackRefusesSymlink`. WP8 is scheduled.
2. One test per row: "CL4 and CL5 point to the rows they summarise and own no test; split CL1 into CL1a (unknown keys and comments kept) and CL1b (a no-op writes nothing)".
3. Typed-key refusal: "naming it in K1's outcome is enough; 0002 owns it". No 0001 row for `TestGuidedTypedKeyRefused`.

## Execution record

### First step, pass 1 (2026-12-10)

HEAD `33017e4` (`33017e40f4e4a5070ddb943b08fcf3795d401d17`), the commit whose subject records the 0025 observability amendment. Read-only. No built binary was run. No `go test` was run. The MADR file matched that HEAD. This plan's working tree differed by the front-matter line `status: in-progress` only.

Per work package at that HEAD: WP0 partial, WP1 partial, WP2 partial, WP3 partial, WP4 partial, WP5 absent as specified, WP6 partial, WP7 absent, WP8 partial, WP9 absent, WP10 absent.

Drift. State-table anchors S1 and S3 cited `cmd/mcp-server-magictools/config.go:83` and `:84`. Those lines are menu labels. The commit is `:110`. Exit without saving is `:121-123`. About 28 of the 2026-07-31 path:line cites are moved, replaced, or past EOF. Catalog cites, watcher L-rows, handler L-rows, X1, A1-A3, K3-K4, and the pool-reload cites in the 2026-12-10 amendments matched, apart from those two anchors.

Cites that would send an implementer to the wrong code, and that this plan does not execute:

* Any `choiceToProvider` cite. The function is gone.
* `internal/llm/pool.go:105-115` and `:472-474` are not the generative constructor and not an API-key requirement. Generative Ollama is supported.
* `cmd/mcp-server-magictools/main.go:533-610` is the LLM listener. Vector init is `main.go:251`.
* README cites at the old line numbers are not an init-confirmation promise. The file is 207 lines.
* The `SaveConfiguration` intelligence gate is `internal/config/config.go:732`, not `:742`.
* `ensureInitialized` is `cmd/mcp-server-magictools/config.go:740-782`.
* `OnConfigReloaded` starts at `internal/handler/handlers.go:147`.
* The template generative list at `internal/config/templates.go:218` and `:238` is `gemini, openai, claude`. Ollama-as-embedding is `templates.go:294`.

X1: `SaveConfiguration` still replaces a corrupt file (`internal/config/config.go:684-686`). The store refusing a bad parse does not satisfy the row.

This pass did not edit code. The row and work-package changes from the rulings are the same-day amendment, not a second pass.

### WP0, pass 1 (2026-12-10)

HEAD `9549733`. Tests only. No product code in this tree. No built binary of this module was run.

Tests added:

* `TestCFG_X1_SaveConfigurationReplacesCorruptFile` in `internal/config/config_test.go`, after `TestCFG07_UnrelatedSaveMutatesRRFBiases`. A file that fails to parse is replaced with a fresh document, and `SaveConfiguration` returns no error.
* `TestInitForceRequiresConfirmation` in `cmd/mcp-server-magictools/init_test.go`. `init --force --yes` replaces sentinel bytes with the default templates. `init --force` without `--yes`, with stdin replaced by a pipe, returns the non-terminal error (`pass --yes`) and leaves those bytes unchanged. The interactive `[y/N]` prompt is not reached, because `term.IsTerminal` is false for a pipe. No product seam was added.

Plants ran only in a scratch clone of this HEAD, one at a time. That clone was discarded. This tree was not planted.

* X1. `SaveConfiguration` returns an error when unmarshal of the existing file fails. `go test -count=1 -tags magictoolstestseam -run TestCFG_X1_SaveConfigurationReplacesCorruptFile ./internal/config` exit 1. Failure: `config_test.go:441: SaveConfiguration over a corrupt file returned plant: corrupt config: yaml: did not find expected node content; HEAD replaces the file and returns no error`.
* CL6 declined. The non-terminal branch writes the three files, then returns the confirmation error. `go test -count=1 -tags magictoolstestseam -run TestInitForceRequiresConfirmation/declined ./cmd/mcp-server-magictools` exit 1. Failure: `init_test.go:145: config.yaml changed under declined init --force`.
* CL6 confirmed. `ensureInitialized` ignores `force` and leaves existing files in place. `go test -count=1 -tags magictoolstestseam -run TestInitForceRequiresConfirmation/yes ./cmd/mcp-server-magictools` exit 1. Failure: `init_test.go:90: config.yaml still holds sentinel bytes after init --force --yes`.

Session-host suite, after the tests were added:

* `go test -count=1 -tags magictoolstestseam ./internal/config` exit 0.
* `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0.
* `gofmt -l` on the two test files printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./internal/config/... ./cmd/mcp-server-magictools/...` exit 0, 0 issues.
* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP1, pass 1 (2026-12-10)

HEAD `ddf958e`. Cited lines re-read before the edit: `runConfigure` called `ensureInitialized` at `cmd/mcp-server-magictools/config.go:58`; `config.New` still creates a missing file at `internal/config/config.go:590`; the non-interactive error was `config.go:45-47`; `fileExists` followed symlinks with `os.Stat` at `config.go:784-786`. `internal/config/config.go:590` is unchanged. No built binary of this module was run.

Product change is only in `runConfigure`. The `ensureInitialized` call is gone. `requireConfigureTarget` (`cmd/mcp-server-magictools/config.go:33`) uses `Lstat`, refuses a missing path with an error that names the path and tells the caller to run `init`, refuses a symlink by name, and returns a wrapped permission error for `EACCES` before `config.New`. The call is `config.go:89`. `init` still creates files. `serve` still reaches `config.New`.

Tests added in `cmd/mcp-server-magictools/init_test.go`: `TestConfigureAbsentPathWritesNothing` (`:205`), `TestConfigureSymlinkWritesNothing` (`:219`), `TestConfigureEACCESWritesNothing` (`:255`), `TestConfigureNonInteractiveErrors` (`:294`). CL7 stays `TestConfigureRejectsLegacyJSON` (`:152`). The EACCES test chmods the file to `0` and restores it in `t.Cleanup`. It skips only when the effective uid is 0, because that uid is not denied by mode `0`. This run was not uid 0, so it did not skip. `os.IsPermission` does not unwrap `fmt.Errorf`, so the pin is `errors.Is(err, os.ErrPermission)` plus the path in the message.

Red, scratch clone of this HEAD, product code unchanged. `go test -count=1 -tags magictoolstestseam -run 'TestConfigureAbsentPathWritesNothing|TestConfigureSymlinkWritesNothing|TestConfigureEACCESWritesNothing|TestConfigureNonInteractiveErrors' ./cmd/mcp-server-magictools` exit 1. Those assertion lines are from that scratch file, before `errors` was imported; the committed file is one line later.

* A1. `init_test.go:210: directory entries = ["config.yaml" "servers.yaml" "tool_overrides.yaml"], want []`. `ensureInitialized` created the three files, then configure reported that a terminal is required.
* A2. `init_test.go:232: directory entries = ["config.yaml" "real.yaml" "servers.yaml" "tool_overrides.yaml"], want ["config.yaml" "real.yaml"]`. `os.Stat` followed the symlink and the companions were created. The target bytes were not the assertion that failed.
* A3. `init_test.go:275: directory entries = ["config.yaml" "servers.yaml" "tool_overrides.yaml"], want ["config.yaml"]`. The mode-`0` file stayed unreadable and the companions were created.
* CL8. No FAIL line. The error at `config.go:45-47` already returns before any write. The plant below shows the test can fail.
* CL7. Already pinned. It passed with the package after the fix. The plant below shows that test can fail.

Plants ran only in that scratch clone, one at a time, and the clone was restored after each. This tree was not planted.

* A1. `requireConfigureTarget` was replaced with `ensureInitialized`. `go test -count=1 -tags magictoolstestseam -run TestConfigureAbsentPathWritesNothing ./cmd/mcp-server-magictools` exit 1. Failure: `init_test.go:211: directory entries = ["config.yaml" "servers.yaml" "tool_overrides.yaml"], want []`.
* A2. The symlink branch wrote through the link (`followed`) and returned nil. `go test -count=1 -tags magictoolstestseam -run TestConfigureSymlinkWritesNothing ./cmd/mcp-server-magictools` exit 1. Failure: `init_test.go:239: symlink target changed: "followed\n"`.
* A3. On a permission error the branch wrote `servers.yaml` and then returned the access error. `go test -count=1 -tags magictoolstestseam -run TestConfigureEACCESWritesNothing ./cmd/mcp-server-magictools` exit 1. Failure: `init_test.go:276: directory entries = ["config.yaml" "servers.yaml"], want ["config.yaml"]`.
* CL8. The non-interactive branch returned nil. `go test -count=1 -tags magictoolstestseam -run TestConfigureNonInteractiveErrors ./cmd/mcp-server-magictools` exit 1. Failure: `init_test.go:302: non-interactive configure: <nil>`.
* CL7. The JSON branch returned nil and wrote nothing. `go test -count=1 -tags magictoolstestseam -run TestConfigureRejectsLegacyJSON ./cmd/mcp-server-magictools` exit 1. Failure: `init_test.go:160: expected runConfigure to reject .json target, got nil`.

Session-host suite after the change was copied here:

* `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0.
* `go test -count=1 -tags magictoolstestseam ./internal/config` exit 0. That package was not edited.
* `gofmt -l` on `cmd/mcp-server-magictools/config.go` and `init_test.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./cmd/mcp-server-magictools/...` exit 0, 0 issues.

Docs. None of these files said that configure creates a missing config. Each configure section now says configure refuses and points a missing path at `init`.

* `README.md` quick start. False claim: none. Fixed: added the refusal after the `configure` example.
* `docs/guides/cli-reference.md` `configure` section. False claim: none. Fixed: added the refusal.
* `docs/guides/getting-started.md` section 4. False claim: none. Fixed: added the refusal.
* `docs/guides/configuration.md` wizard section. False claim: none (`init` creating the three files is still true). Fixed: added the refusal.
* `docs/guides/repository-assessment.md`. False claim: none. Not edited.
* `configure` command `Long` (`cmd/mcp-server-magictools/config.go:67`). False claim: none (there was no `Long`). Fixed: help text states the refusal and points at `init`.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP2, pass 1 (2026-12-10)

HEAD `e51e092`. Cited lines re-read before the edit: `SaveConfiguration` replaced a corrupt file at `internal/config/config.go:684-686` by assigning an empty `yaml.Node`. `ConfigStore.Apply`, typed patches, the lock, `atomicWriteFile`, and `DecodeConfiguration` were already in `internal/config`. No built binary of this module was run. Tests use `t.TempDir` only. No caller outside this package's tests calls `SaveConfiguration`, so no other package was tested.

Product change:

* `SaveConfiguration` (`internal/config/config.go:684-686`) returns `parse <path>: <yaml error>` when the existing file fails to unmarshal, and writes nothing. The yaml error carries the line (`line 3` for the fixture). A missing file still starts a fresh mapping.
* `renamePath` (`internal/config/atomic_write.go:11`) is `os.Rename`. `atomicWriteFile` calls it at `atomic_write.go:52`. A failed rename still removes the temp file and does not open the target for a truncating write.

`TestCFG_X1_SaveConfigurationReplacesCorruptFile` is deleted. Tests added:

* `TestSaveConfigurationCorruptFileRefused` in `internal/config/config_test.go:429`.
* `TestPatch_UnknownKeysAndCommentsPreserved` in `internal/config/store_test.go:147`. Golden comparison: comments, the double-quoted scalar, the flow sequence, and unknown keys outside `logLevel` survive. yaml re-encodes the indent to four spaces.
* `TestPatch_NoOpDoesNotWrite` in `internal/config/store_test.go:193`. An all-unchanged patch reports `Changed=false` and leaves bytes and mtime untouched.
* `TestStore_RenameFailurePreservesTarget` in `internal/config/store_test.go:239`.

Red, scratch clone of this HEAD. Product code was unchanged for X1, CL1a, and CL1b. CL2 could not compile until the seam existed. That clone was discarded. This tree was not planted.

* X1. `go test -count=1 -tags magictoolstestseam -run TestSaveConfigurationCorruptFileRefused ./internal/config` exit 1. Failure: `config_test.go:447: SaveConfiguration wrote over a corrupt file`.
* CL1a. Already passed on unchanged product code. `TestPatch_UnknownKeysAndCommentsPreserved` PASS in the same run (exit 1 only because X1 failed).
* CL1b. Already passed. `TestPatch_NoOpDoesNotWrite` PASS in that run. The empty patch left bytes and mtime unchanged and reported `Changed=false`.
* CL2. `go test -count=1 -tags magictoolstestseam -run TestStore_RenameFailurePreservesTarget ./internal/config` exit 1, build failed. `store_test.go:247:10: undefined: renamePath` (also `:248` and `:251`).

Plants ran only in that scratch clone, one at a time, and the clone was restored after each.

* X1. The empty-node fallback was restored. Same test, exit 1. Failure: `config_test.go:447: SaveConfiguration wrote over a corrupt file`.
* CL1a. `Apply` called `forceBlockStyle` before marshal. `go test -count=1 -tags magictoolstestseam -run TestPatch_UnknownKeysAndCommentsPreserved ./internal/config` exit 1. Failure: `store_test.go:187: patched config:` — `pinnedServers: [alpha, beta]` had become a block sequence.
* CL1b. The empty-patch branch wrote the same bytes. `go test -count=1 -tags magictoolstestseam -run TestPatch_NoOpDoesNotWrite ./internal/config` exit 1. Failure: `store_test.go:233: mtime changed`.
* CL2. A failed rename truncated the target in place. `go test -count=1 -tags magictoolstestseam -run TestStore_RenameFailurePreservesTarget ./internal/config` exit 1. Failure: `store_test.go:269: target changed:`.

Session-host suite after the change was copied here:

* `go test -count=1 -tags magictoolstestseam ./internal/config` exit 0.
* `gofmt -l` on `internal/config/config.go`, `config_test.go`, `atomic_write.go`, and `store_test.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./internal/config/...` exit 0, 0 issues.
* A session-host `run-heavy` race was cancelled while still queued. The waiter exited 130 and recorded that nothing ran. The race was not repeated there.
* `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/config` exit 0. `ok` for `./internal/config`. WSL was not selected.

Docs. Searched `README.md`, `docs/architecture.md`, and `docs/guides/` for a corrupt or malformed config being replaced or silently reset.

* `README.md`. False claim: none found. Not edited.
* `docs/architecture.md`. False claim: none found. Not edited.
* `docs/guides/`. False claim: none found. Not edited. The only "malformed" sentence is a release-manifest error in `docs/guides/platform-installation.md`, which does not describe a config reset.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP3, pass 1 (2026-12-10)

HEAD `40e1652`. Cited lines re-read before any conclusion. No product code in this tree. No test file changed. No built binary of this module was run. `TestAdvertisedGenerativeProvidersConstruct` already iterates `ForTier` for both generative tiers, so there was no red-first edit.

Re-ground at this HEAD:

* `internal/provider/catalog.go:46-55` names Gemini, Claude, OpenAI, Grok, OpencodeZen, OpencodeGo, HuggingFace, Kilo, Together, and Ollama. Voyage is `catalog.go:60`.
* Tier flags are `catalog.go:93-156`. Ollama at `catalog.go:134` is fast, thinking, and embedding. Voyage at `catalog.go:149` is embedding-only (`fast` and `thinking` unset). The re-scope ranges `catalog.go:131-134` and `:146-156` still hold those blocks.
* `TestAdvertisedGenerativeProvidersConstruct` is `internal/provider/contract_test.go:11`. It takes `ForTier(TierFast)` at `:12` and `ForTier(TierThinking)` at `:23`, and constructs each id with `llm.NewProvider` (`:14`, `:25`). Ollama is in both tiers.
* `llm.NewProvider` (`internal/llm/provider.go:39`) calls `providers.New` (`provider.go:45`). `NewTierProvider` uses that function for an API-key credential (`internal/llm/credential.go:69`). The contract test calls that same function.
* `TestUnadvertisedGenerativeProvidersRejected` (`contract_test.go:57`) lists `ProviderVoyage` only (`:67`). Ollama is not on that list.
* Fast menu: `configureFastTier` (`cmd/mcp-server-magictools/config.go:165`) calls `configureTier` with `TierFast`. Thinking menu: the thinking option (`config.go:299`) calls `configureTier` with `TierThinking`. `configureTier` (`config.go:615`) builds option ids from `provider.ForTier` (`config.go:617-620`) and keeps an id only when `DescriptorFor` accepts it. No other fast or thinking menu in that package lists providers. None of those menus names a provider the catalog does not drive.

Test change: none.

Plants ran only in a scratch clone of this HEAD, one at a time, and the clone was discarded. This tree was not planted. Command: `go test -count=1 -tags magictoolstestseam -run 'TestAdvertisedGenerativeProvidersConstruct|TestUnadvertisedGenerativeProvidersRejected' ./internal/provider`. Plant (a) also ran `TestCatalog_VoyageStaysLocal` in that same invocation.

* (a) Voyage's tier spec was set `fast: true, thinking: true` and left without a generative constructor. Exit 1. Failure: `contract_test.go:16: failed to construct advertised Fast provider voyage` and `contract_test.go:27` for the thinking tier. `TestCatalog_VoyageStaysLocal` also failed at `catalog_test.go:93`.
* (b) Id `plant-fake` was added to the fast tier with no constructor. Exit 1. Failure: `contract_test.go:16: failed to construct advertised Fast provider plant-fake`.
* (c) `NewProvider` returned an error for Ollama before `providers.New`. Exit 1. Failure: `contract_test.go:16` and `contract_test.go:27`, `failed to construct advertised Fast provider ollama` and the thinking twin, both reporting `plant: ollama generative construction broken`.

Session-host package test, on the unplanted tree:

* `go test -count=1 -tags magictoolstestseam ./internal/provider` exit 0. `ok` for `./internal/provider`.
* No Go file in this tree changed, so `gofmt` and `golangci-lint` were not run.
* No heavy run. The package test is single-package and stayed on the session host.

Docs. None edited.

* `README.md`. No provider support list. Not a contradiction. Not edited.
* `internal/config/templates.go:218` and `:238` still say `Supported providers: gemini, openai, claude`. That omits the other fast and thinking ids the catalog advertises, including Ollama. WP9 owns template wording. Not fixed here.
* `templates.go:294` lists `ollama, gemini, openai, voyage` for embeddings. Those are the embedding ids `ForTier` returns. Not a contradiction.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP4, pass 1 (2026-12-10)

Started at HEAD `6c1156f`. Cited lines re-read before the edit. At that HEAD, Save and Exit called `store.Apply` at `cmd/mcp-server-magictools/config.go:141` (the plan's `:110` had moved). Exit without saving returned at `config.go:152-154`. The draft was `var stagedPatch` at `config.go:102`. `init --force` read `[y/N]` from stdin at `init.go:43-59` after `term.IsTerminal` at `init.go:40`. No built binary of this module was run. 0024 `llm setup` was not changed.

Product change is the smallest seam that can drive the menu and the init confirmation:

* `wizardPrompter` (`config.go:33`) is a `wizard.Prompter`. Production value is `configureMenuPrompter` (`pterm_prompter.go:27`), whose `Select` (`pterm_prompter.go:31`) shows each choice label as written. The configure menu, the thinking-tier confirm (`config.go:294`), the backplane menu (`config.go:528`), and `init --force` confirmation (`init.go:45`) use it.
* `stdinIsTerminal` (`config.go:37`) is the terminal check for configure (`config.go:120`) and for `init --force` (`init.go:38`).
* `applyStagedPatch` (`config.go:41`) is the one `store.Apply`. Save and Exit calls it once (`config.go:161`). Exit without saving returns at `config.go:172-174` without calling it. A cancelled main-menu prompt continues (`config.go:141-143`). A cancelled backplane prompt returns without staging (`config.go:529-530`). The draft stays `config.go:124`.
* A declined `init --force` confirm returns nil and does not write (`init.go:50-52`). A prompter error returns a wrapped error and does not write (`init.go:46-48`). `--yes` still skips the prompt. A non-terminal stdin without `--yes` still returns the `pass --yes` error before the prompt.

Tests added:

* `TestSaveAndExitCommitsOnce` (`configure_session_test.go:158`). Two accepted changes (clear thinking, disable the backplane), then Save and Exit. One `store.Apply`, and the file contains both results. The file is unchanged at every prompt before that call.
* `TestCancelledPromptKeepsDraft` (`configure_session_test.go:203`). After thinking is cleared, the backplane prompt returns an error. The draft still holds the thinking change. Nothing is written until the later Save and Exit, which does not include the cancelled backplane change.
* `TestExitWithoutSavingWritesNothing` (`configure_session_test.go:248`). After a staged backplane change, Exit without saving leaves bytes and mtime unchanged and calls `store.Apply` zero times.
* `TestInitForceRequiresConfirmation` subtest `interactive decline writes nothing` (`init_test.go:151`, body `init_test.go:156`). The terminal check is true and the prompter answers no. All three files stay byte-identical and `runInit` returns nil. The existing `--yes` and non-terminal subtests still pass.

Red, scratch clone of this HEAD, product code unchanged. `go test -count=1 -tags magictoolstestseam -run 'TestSaveAndExitCommitsOnce|TestCancelledPromptKeepsDraft|TestExitWithoutSavingWritesNothing|TestInitForceRequiresConfirmation' ./cmd/mcp-server-magictools` exit 1, build failed. `configure_session_test.go:96:18: undefined: wizardPrompter`, `:97:14: undefined: stdinIsTerminal`, `:98:15: undefined: applyStagedPatch`.

Plants ran only in that scratch clone, one at a time, and the clone was discarded. This tree was not planted.

* S1. Save and Exit applied after each accepted menu change. Same test, exit 1. Failure: `configure_session_test.go:164: config.yaml changed before the session committed`. The partial file still had `shared_llm_enabled: true`.
* S2. A cancelled backplane prompt cleared the draft. Save then had nothing to commit. Exit 1. Failure: `configure_session_test.go:224: store.Apply calls = 0, want 1`.
* S3. Exit without saving called `applyStagedPatch`. Exit 1. Failure: `configure_session_test.go:266: store.Apply calls = 1, want 0`.
* CL6. Interactive "n" still fell through to `ensureInitialized`. Exit 1. Failure: `init_test.go:202: config.yaml changed under interactive decline of init --force`.

Session-host package test, after the change was copied here:

* `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0. `ok` for `./cmd/mcp-server-magictools`.
* `gofmt -l` on `config.go`, `init.go`, `init_test.go`, `pterm_prompter.go`, and `configure_session_test.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./cmd/mcp-server-magictools/...` exit 0, 0 issues.
* `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0. `ok` for `./cmd/mcp-server-magictools`. linux/amd64. WSL was not selected.

Docs. Searched `README.md` and `docs/guides/` for configure save, exit, or cancel, and for `init --force` confirmation.

* `README.md`. No sentence about save, exit, cancel, or the force prompt. Not edited.
* `docs/guides/getting-started.md`. "Changes are staged until Save and Exit. Exiting without saving discards the session." Matches S1 and S3. It does not say a cancelled prompt drops the draft. Not edited.
* `docs/guides/cli-reference.md`. The wizard writes only on Save and Exit. `init --force` requires terminal confirmation unless `--yes`. Both still true. Not edited.
* `docs/guides/configuration.md`. Stages in memory and writes when Save and Exit is selected. Still true. Not edited.
* `docs/guides/repository-assessment.md` and `docs/guides/operations-and-security.md`. They say forced reset has a confirmation gate. Still true. Not edited.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP4, pass 2 (2026-12-10)

HEAD `2a67104`. Cited lines re-read before the edit. The main-menu error branch was `cmd/mcp-server-magictools/config.go:140-144`: a `promptIndex` error continued the loop. A thinking-tier confirm error still returns without staging (`config.go:296-298`). A backplane prompt error still returns without staging (`config.go:529-531` after this pass; the branch itself was not edited). No built binary of this module was run.

Product change is the main-menu error branch only (`config.go:141-145`). It prints `Staged changes were not saved.` and returns the prompt error. `store.Apply` is not called. Sub-prompt errors stay cancels.

Test added: `TestMenuPromptErrorExitsWithoutWriting` (`configure_session_test.go:277`). It stages a thinking clear, then the main menu `Select` returns `io.EOF` wrapped with `fmt.Errorf`. `runConfigure` must match that error (`errors.Is`, `:294`), `store.Apply` calls must be 0, and the config bytes and mtime must be unchanged. `scriptedPrompter.take` fails the test when a prompt arrives after the script (`configure_session_test.go:46`, reported at the `Select` caller `:58`).

Red, scratch clone of this HEAD, product code unchanged. `go test -count=1 -tags magictoolstestseam -run TestMenuPromptErrorExitsWithoutWriting ./cmd/mcp-server-magictools` exit 1. Failure: `configure_session_test.go:58: unexpected select: script ended after 3 steps`. The loop asked the menu again. The test stopped in 0.00s.

The same focused command, after the fix and before the plants, also ran `TestSaveAndExitCommitsOnce`, `TestCancelledPromptKeepsDraft`, `TestExitWithoutSavingWritesNothing`, and `TestInitForceRequiresConfirmation`. Exit 0.

Plants ran only in that scratch clone, one at a time, and the clone was discarded. This tree was not planted. Each plant ran `go test -count=1 -timeout 30s -tags magictoolstestseam -run TestMenuPromptErrorExitsWithoutWriting ./cmd/mcp-server-magictools`.

* `continue` restored. Exit 1. Failure: `configure_session_test.go:58: unexpected select: script ended after 3 steps` (0.00s). It did not hang.
* The error was swallowed with `return nil`. Exit 1. Failure: `configure_session_test.go:294: runConfigure error = <nil>, want io.EOF`.

Session-host package test, after the change was copied here:

* `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0. `ok` for `./cmd/mcp-server-magictools`.
* `gofmt -l` on `config.go` and `configure_session_test.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./cmd/mcp-server-magictools/...` exit 0, 0 issues.
* `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0. `ok` for `./cmd/mcp-server-magictools`. linux/amd64.

Docs. Searched `README.md` and `docs/guides/` for a configure menu interrupt or stdin ending.

* `README.md`. No such sentence. Not edited.
* `docs/guides/getting-started.md`. Stages until Save and Exit; exiting without saving discards the session; the wizard must run in a terminal. None of that describes a main-menu prompt error. Still true. Not edited.
* `docs/guides/cli-reference.md`. The wizard writes only on Save and Exit. Still true. Not edited.
* `docs/guides/configuration.md`. Writes when Save and Exit is selected. Still true. Not edited.
* Other "interrupt" sentences in `docs/guides/` are about the live service or test cleanup, not the configure menu. Not edited.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP5, pass 1 (2026-12-10)

HEAD `8f52463`. Cited lines re-read before the edit. The plan's K3 cite `cmd/mcp-server-magictools/config.go:212-215` and K4 cite `:216-219` are the fast-tier assignments that run before the kind switch. The kind switch is `patchFastCredential` (`config.go:265-278`): oauth removes `api_key` and `vendor_auth_path` and sets `auth_kind` (`:267-270`); vendor-cli stores `vendor_auth_path` and removes `api_key` (`:271-274`); a literal removes `auth_kind` and `vendor_auth_path` and leaves the key set at `:217`. Thinking does the same in `configureThinkingTier` (`config.go:345-365`). Embedding (`configureEmbeddingEngine`, `config.go:373`) has no auth kind and no vendor path. It stores one `embedding_api_key` (`:493` and `:502`). `promptTierAPIKey` (`config.go:688-706`) still returns the resolved `os.Getenv` value when the user keeps it. That gap stays with 0002. No built binary of this module was run.

Tiers that offer each kind. Fast and thinking offer a literal key for every generative provider. They offer oauth for OpenAI, Grok, and Kilo's device sign-in, and vendor-cli for OpenAI and Grok. Embedding offers a literal key only, through `pterm.DefaultInteractiveSelect` and `promptTierAPIKey`, not through `wizard.Result`. The four tests drive fast and thinking. Embedding's menu is not the scripted prompter, and driving it would change that menu.

Product change is the `configureLLM` seam (`config.go:45-47`). `configureTier` calls it (`config.go:657`) with the same `ptermPrompter` and the same options, including `Discover: true`. Production still runs `wizard.ConfigureLLM`. The credential branches were not edited. The menu prompter does not reach the SDK wizard, and a fake key is refused by the live listing, so the tests replace `configureLLM` and let Save and Exit write the result through `store.Apply`.

Tests added in `configure_credential_session_test.go`. Each one scripts Fast, then Thinking (confirm yes), then Save and Exit, and reads `config.yaml`.

* `TestLiteralCredentialPersistsKey` (`:128`). K2. Fast Gemini and thinking Claude replace the stale keys with `literal-fast-k2` and `literal-think-k2` (`:135-136`) and remove `auth_kind` and both vendor paths (`:137-140`).
* `TestOAuthPersistsNoSecret` (`:146`). K3. Fast OpenAI and thinking Grok write `auth_kind: oauth` and `thinking_auth_kind: oauth` (`:153-154`) and remove both keys and both vendor paths (`:155-158`). A sentinel on `APIKey` and `VendorAuthPath` must not appear (`:152`).
* `TestVendorCLIPersistsPathOnly` (`:164`). K4. Fast OpenAI and thinking Grok write the two paths and `vendor_cli` (`:173-177`) and remove both keys (`:178-179`). A sentinel standing in for file contents must not appear (`:172`).
* `TestCredentialClearSwitchRemovesOtherKind` (`:185`). K5. Fast switches from a literal key plus a vendor path to oauth, which removes both (`:196-203`). Thinking switches from those fields to a literal key (`:204-206`). One save writes both. The oauth sentinel must not appear (`:196`).

Red, scratch clone of this HEAD, product code unchanged. `go test -count=1 -timeout 30s -tags magictoolstestseam -run 'TestLiteralCredentialPersistsKey|TestOAuthPersistsNoSecret|TestVendorCLIPersistsPathOnly|TestCredentialClearSwitchRemovesOtherKind' ./cmd/mcp-server-magictools` exit 1, build failed. `configure_credential_session_test.go:66:10: undefined: configureLLM`, and the same name at `:67` and `:68`. No assertion ran.

The same command, after the seam and with the credential branches unchanged, exit 0. `ok` in 0.817s. The four rows were already implemented.

Plants ran only in that scratch clone, one at a time, and the clone was discarded. This tree was not planted. Each plant ran `go test -count=1 -timeout 30s -tags magictoolstestseam -run <TestName> ./cmd/mcp-server-magictools`. None hit the timeout.

* K2, fast. `patch.APIKey` was `Remove` instead of `Set`. Exit 1. Failure: `configure_credential_session_test.go:135: api_key = "" (present false), want "literal-fast-k2"`.
* K2, thinking. `patch.ThinkingAPIKey` was `Remove` instead of `Set`. Exit 1. Failure: `configure_credential_session_test.go:136: thinking_api_key = "" (present false), want "literal-think-k2"`.
* K3. The oauth branch of `patchFastCredential` no longer removed `api_key`, so the sentinel set earlier was written. Exit 1. Failure: `configure_credential_session_test.go:152: config.yaml contains SENTINEL-OAUTH-TOKEN-k3:`.
* K4. The vendor-cli branch no longer removed `api_key`, so the sentinel standing in for file contents was written. Exit 1. Failure: `configure_credential_session_test.go:172: config.yaml contains SENTINEL-VENDOR-FILE-k4:`.
* K5, fast. The oauth branch no longer removed `vendor_auth_path`. Exit 1. Failure: `configure_credential_session_test.go:199: config.yaml contains /tmp/stale-fast-vendor.json:`.
* K5, thinking. The literal branch no longer removed `thinking_vendor_auth_path`. Exit 1. Failure: `configure_credential_session_test.go:200: config.yaml contains /tmp/stale-think-vendor.json:`.

Session-host package test, after the seam:

* `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0. `ok` for `./cmd/mcp-server-magictools`.
* `gofmt -l` on `config.go` and `configure_credential_session_test.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./cmd/mcp-server-magictools/...` exit 0, 0 issues.
* `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./cmd/mcp-server-magictools` exit 0. `ok` for `./cmd/mcp-server-magictools`. linux/amd64. WSL was not selected.

Docs. Searched `README.md` and `docs/guides/` for credential kinds, oauth, vendor-cli, and API keys. No product behavior changed, so nothing was edited.

* `README.md`. No sentence about a credential kind. Not edited.
* `docs/guides/configuration.md`. A literal key stays in YAML, oauth writes no token, and vendor-cli records the path. Still true. Not edited.
* `docs/guides/operations-and-security.md` and `docs/guides/repository-assessment.md`. They say a wizard API key is plaintext in YAML. Still true for a literal key. Not edited.
* `docs/guides/cli-reference.md` and `docs/guides/mcp-tools.md`. Their credential sentences are about log redaction and proxied tools, not configure persistence. Not edited.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP6, pass 1 (2026-12-10)

HEAD `ec11017`. Cited lines re-read before the edit. `internal/llm/pool.go:148-151` set `maxRPM <= 0` to 60. The limiter was built at `pool.go:186` with `rate.Limit(float64(maxRPM)/60.0)`. `configureBackplane` reads Max RPM through `promptInt` (`cmd/mcp-server-magictools/config.go:554`) and stages `patch.MaxRPM` (`:568`). `promptInt` (`:762-783`) prefills the default when the current value is not positive (`:764-766`) and returns a typed integer, including 0 (`:782`). `internal/config/templates.go:269` already says set `max_rpm` to 0 for unlimited. `SaveConfiguration` still writes `max_rpm` only when it is positive (`internal/config/config.go:776-777`). The wizard does not use that writer. It uses `applyIntField`, which writes a set 0. No built binary of this module was run. The 2026-07-31 fast, thinking, embedding, and backplane task lists were not part of this pass.

One test, `TestBackplaneZeroRPMUnlimited` (`cmd/mcp-server-magictools/backplane_rpm_test.go:22`), build tag `magictoolstestseam`. The limiter field is unexported, so the test stays in `cmd` and reads it through `LimiterLimit` (`internal/llm/pool_limit_seam.go`), compiled only with that tag. Two subtests.

* `typed zero persisted` (`:23`). The backplane step is given the text `0` for Max RPM and Save and Exit runs. The file contains a `max_rpm: 0` line (`:58`) and decodes as `MaxRPM == 0` (`:64`).
* `pool unlimited` (`:69`). `NewPool` with `MaxRPM` 0 has `Limit() == rate.Inf` (`:82`).

`promptLine` (`config.go:762`) is the same pterm call `promptInt` already made. Tests replace it. A typed 0 was already stored as `max_rpm: 0`. That subtest passed before the limiter change.

A negative `max_rpm` is not decided by R1. It still becomes 60 per minute (`rate.Limit(1)`), which is what `<= 0` did at HEAD. A scratch-only probe, not committed, checked -1 and -5, and checked that 30 stays half a token per second. The committed test does not assert negatives.

Red, scratch clone of this HEAD.

* Product files unchanged. `go test -count=1 -timeout 30s -tags magictoolstestseam -run TestBackplaneZeroRPMUnlimited ./cmd/mcp-server-magictools` exit 1, build failed. `backplane_rpm_test.go:31:11: undefined: promptLine` (also `:32` and `:38`) and `:81:17: undefined: llm.LimiterLimit`. No assertion ran.
* Seams only. The limiter was still `<= 0` to 60. Same command, exit 1. Failure: `backplane_rpm_test.go:82: limiter limit = 1, want rate.Inf`. The typed-zero subtest passed.

Plants ran only in that scratch clone, one at a time, and the clone was discarded. This tree was not planted. Each plant ran the same command. None hit the timeout.

* Restored `maxRPM <= 0` to 60 and built the limiter from that. Exit 1. Failure: `backplane_rpm_test.go:82: limiter limit = 1, want rate.Inf`.
* Replaced `rate.Inf` with `rate.Limit(0)` for a zero rpm. Exit 1. Failure: `backplane_rpm_test.go:82: limiter limit = 0, want rate.Inf`.
* `promptInt` treated a typed 0 as empty and kept the prefilled default. Exit 1. Failure: `backplane_rpm_test.go:58: config.yaml = configuration:` and the written file still had `max_rpm: 30`, then `, want a max_rpm: 0 line`.

Session-host package test, after the change was copied here:

* `go test -count=1 -tags magictoolstestseam ./internal/llm ./cmd/mcp-server-magictools` exit 0. `ok` for `./internal/llm` and `./cmd/mcp-server-magictools`.
* `gofmt -l` on `config.go`, `backplane_rpm_test.go`, `pool.go`, and `pool_limit_seam.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./internal/llm/... ./cmd/mcp-server-magictools/...` exit 0, 0 issues.
* `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/llm ./cmd/mcp-server-magictools` exit 0. `ok` for both packages. linux/amd64. WSL was not selected.

Docs. Searched `README.md`, `docs/guides/`, `docs/architecture.md`, and `internal/config/templates.go` for `max_rpm`, RPM, and unlimited.

* `README.md`. No sentence. Not edited.
* `docs/guides/`. No sentence. Not edited.
* `docs/architecture.md`. No sentence. Not edited.
* `internal/config/templates.go:269`. Already says set to 0 for unlimited, with default 30 (`:271`). That is now what `NewPool` does for 0. Not edited.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP6, pass 2 (2026-12-10)

HEAD `86bac4a`. Cited lines re-read before the edit. The `SetDefault` block in `config.New` runs only when the file is missing (`internal/config/config.go`, the block pass 1 cited at 565-588). An existing file with no `max_rpm` unmarshals as 0, and after pass 1 that 0 is unlimited. The YAML path is `configuration` / `intelligence` / `max_rpm`. The viper key is `configuration.intelligence.max_rpm`. `Reload` reuses `c.v` when it is set and otherwise calls `Load`, which builds its own viper. The watcher does not build a viper. `NewWatcher` receives the viper from `config.New`, and `handleChange` calls `LoadFromViper` on that same instance. `DecodeConfiguration` builds a viper to validate a candidate and does not build the pool. No built binary of this module was run.

Product change. `registerMaxRPMDefault` (`internal/config/config.go:1270`) sets that key to 60. `config.New` calls it before `ReadInConfig` (`:554`), so an existing file, a later `Reload` on that viper, and the watcher share it. `Load` calls it too (`:1278`), which is the nil-viper reload fallback. An explicit 0 stays 0. The template still writes `max_rpm: 30`, and that explicit value overrides the default. `NewPool` is unchanged: 0 is `rate.Inf`, and a negative value is 60 per minute.

Side effects, probed in a scratch clone and not committed. `config.New` and `Reload` left the file bytes unchanged. An empty patch, and a patch that only set `logLevel`, did not add `max_rpm`. `SaveConfiguration` on a loaded config that has a provider did write `max_rpm: 60` (`config.go:781`), in the same block that already writes the other load-filled values (retry, timeout, embedding). `SaveConfiguration` has no production caller. The configure wizard and `update_config` use the patch store. Entering the backplane step prefills 60, because `promptInt` keeps a positive current value, and that step stages `patch.MaxRPM`. A session that does not enter the step does not stage it. This pass stopped on that `SaveConfiguration` write.

Coordinator ruling, 2026-12-10, after that stop: proceed. The stop condition targeted production writers. `SaveConfiguration` has no production caller, and it already writes other load-filled values (retry, timeout, embedding) from the same block, so writing the loaded `max_rpm` default there matches its existing behaviour. The patch store (configure wizard, `update_config`) adds no key for an empty or unrelated patch. The backplane-step prefill of 60 for an absent key is the value row R2 says the file runs at, and it is staged only when the user enters the backplane step to edit it. No row covers either. Nothing to change in product code for them.

Tests. `TestBackplaneAbsentRPMDefaults60` (`cmd/mcp-server-magictools/backplane_rpm_test.go:96`). An absent key loads as `MaxRPM == 60` (`:100`) and the pool limit is 1 token per second (`:102`). An explicit `max_rpm: 0` loads as 0 (`:110`) and the pool limit is `rate.Inf` (`:112`). `config.New` must not rewrite the file. `TestBackplaneNegativeRPMDefaults60` (`:120`). A pool with `MaxRPM` -1 and -5 has limit `rate.Limit(1)` (`:135`).

Red, scratch clone of this HEAD, product files unchanged. `go test -count=1 -timeout 30s -tags magictoolstestseam -run 'TestBackplaneAbsentRPMDefaults60|TestBackplaneNegativeRPMDefaults60' ./cmd/mcp-server-magictools` exit 1. Failure: `backplane_rpm_test.go:100: MaxRPM = 0, want 60`. The explicit-zero subtest passed. On that same clone, `go test -count=1 -timeout 30s -tags magictoolstestseam -run 'TestBackplaneNegativeRPMDefaults60|TestBackplaneZeroRPMUnlimited' ./cmd/mcp-server-magictools` exit 0. R3 was already green. R1 stayed green.

After the default, those three tests on this tree exited 0.

Plants ran only in a fresh scratch clone of the local repo, with these pass-2 files copied in, one at a time. The clone was discarded. This tree was not planted. None hit the timeout.

* Removed the `SetDefault`. `go test -count=1 -timeout 30s -tags magictoolstestseam -run TestBackplaneAbsentRPMDefaults60 ./cmd/mcp-server-magictools` exit 1. Failure: `backplane_rpm_test.go:100: MaxRPM = 0, want 60`.
* Default set to 0. Same command. Exit 1. Failure: `backplane_rpm_test.go:100: MaxRPM = 0, want 60`.
* Negatives mapped to `rate.Inf`. `go test -count=1 -timeout 30s -tags magictoolstestseam -run TestBackplaneNegativeRPMDefaults60 ./cmd/mcp-server-magictools` exit 1. Failure: `backplane_rpm_test.go:135: limiter limit = 1.7976931348623157e+308, want 1 token/sec`.
* Negatives mapped to `rate.Limit` of the negative value. Same command. Exit 1. Failure: `backplane_rpm_test.go:135: limiter limit = -1, want 1 token/sec`.
* Explicit 0 swallowed, by `v.Set` in place of `SetDefault`. `go test -count=1 -timeout 30s -tags magictoolstestseam -run TestBackplaneAbsentRPMDefaults60 ./cmd/mcp-server-magictools` exit 1. Failure: `backplane_rpm_test.go:110: MaxRPM = 60, want 0`.

Session-host package test, after the change was copied here:

* `go test -count=1 -tags magictoolstestseam ./internal/config ./internal/llm ./cmd/mcp-server-magictools` exit 0. `ok` for all three packages.
* `gofmt -l` on `internal/config/config.go` and `cmd/mcp-server-magictools/backplane_rpm_test.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./internal/config/... ./cmd/mcp-server-magictools/...` exit 0, 0 issues.
* `run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/config ./internal/llm ./cmd/mcp-server-magictools` exit 0. `ok` for all three packages. linux/amd64. WSL was not selected.

Docs. Searched `README.md`, `docs/guides/`, `docs/architecture.md`, and `internal/config/templates.go` for `max_rpm`, RPM, and unlimited.

* `README.md`. No sentence. Not edited.
* `docs/guides/`. No sentence about what an absent `max_rpm` means. Not edited.
* `docs/architecture.md`. No sentence. Not edited.
* `internal/config/templates.go:269`. Says set to 0 for unlimited, and the template writes `max_rpm: 30` (`:271`). That is the value the template writes, not what an absent key means. Not edited.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP7, pass 1 (2026-12-10)

HEAD `eecf800`. Cited lines re-read before the edit. `handleChange` (`internal/config/watcher.go:190`) copies the live fields onto `liveConfig` and then calls `OnConfigReloaded` (`internal/handler/handlers.go:147`) and, when both MCP log levels are set and differ, `OnMCPLogLevelChanged` (`handlers.go:180`). `syncSearchGates` (`handlers.go:111`) writes `Store.SearchGates` and `Store.Fusion` from `h.Config`. `NewPool` (`internal/llm/pool.go:95`) builds the pool and its limiter at boot. `Pool.Reload` (`pool.go:373`) is still called only from `internal/llm/pool_test.go:307`. `InitGlobalEngine` (`internal/vector/store.go:91`) is `sync.Once` into `vectorBootEngine` (`internal/vector/init_helpers.go:142`). `NewEmbedderFromConfig` (`internal/vector/client.go:29`) builds an embedder. `startHTTPMode` (`cmd/mcp-server-magictools/main.go:520`) binds the backplane listener from `Intelligence.LLMPort` (`main.go:573`) at boot. No built binary of this module was run. Tasks 1, 2, 3, and 7 from the 2026-07-31 list stay unscheduled: no decided row covers structural validation, provider-construction validation, discovery status, or show-current output.

Product change. `handleChange` no longer assigns `liveConfig.Intelligence`. It keeps the booted value and calls `noteRestartRequired` (`internal/config/restart_notice.go:8`) with the booted engine and the engine just loaded. That logs a separate warning when the generative fields differ, when the backplane fields differ (enabled, port, limiters), and when the vector-engine fields differ (embedding provider, model, URL, dimensions, `vector_enabled`). The three warnings say restart required. L1-L17 stay the assignments at `watcher.go:201-224`. `Pool.Reload` is unchanged and still has no production caller; its comment says the running service does not call it. `update_config` for `vector_enabled` (`internal/handler/diagnostic_handlers.go:322`) now says restart required before the vector engine uses the value. The in-memory `VectorEnabled` write stays. The embedding patch is still not written for that key; that persistence gap was already there and is outside this pass. No existing test asserted that Intelligence hot-reloads, and no assertion was weakened.

Runtime readers of `Config.Intelligence` keep the booted value, which is the L18-L20 outcome. The hydrator reads provider, model, key, retry, and timeout on a call. Client snapshots and the sync-save helper read provider, model, and whether a fast tier is configured. `startHTTPMode` reads the port when it binds, and does not rebind on reload. The vector engine reads embedding fields only inside `vectorBootEngine`. `NewPool` reads them at boot. `UpdateConfigValue` still sets `VectorEnabled` in memory for that one key and does not rebuild the embedder. L1-L17 are sibling fields of `Config`, not fields of `IntelligenceEngine`, and the watcher still copies them.

Tests, all in `internal/handler/live_activation_test.go`, build tag `magictoolstestseam`. Each drives `ReadInConfig` and `Watcher.Reload` on a temp YAML config. The L2 recorder stores `OnMCPLogLevelChanged` and does not call the fleet recycle. L18-L20 do not bind a listener.

* L1 `TestLive_logLevel` (`:145`). After reload, `h.LogLevel` is DEBUG (`:149`).
* L2 `TestLive_mcpLogLevel` (`:154`). One `OnMCPLogLevelChanged` INFO to WARN (`:158`) and `GetMCPLogLevel` is WARN.
* L3 `TestLive_logFormat` (`:166`). `GetLogFormat` is json (`:170`).
* L4 `TestLive_scoreThreshold` (`:175`). `ScoreThreshold` is 0.5 (`:179`).
* L5 `TestLive_strictGates` (`:184`). `Store.SearchGates.StrictGates` (`:188`).
* L6 `TestLive_vectorMinCosine` (`:193`). `Store.SearchGates.VectorMinCosine` is 0.875 (`:197`).
* L7 `TestLive_bm25MinNormalized` (`:202`). `Store.SearchGates.BM25MinNormalized` is 0.5 (`:206`).
* L8 `TestLive_disableSearchFallback` (`:211`). `Store.SearchGates.DisableSearchFallback` (`:215`).
* L9 `TestLive_synthesisBiasVector` (`:220`). `SynthesisBiasVector` is 0.25 (`:228`). The three biases in the file sum to 1.
* L10 `TestLive_synthesisBiasSynergy` (`:233`). `SynthesisBiasSynergy` is 0.5 (`:241`).
* L11 `TestLive_synthesisBiasRole` (`:246`). `SynthesisBiasRole` is 0.5 (`:254`).
* L12 `TestLive_scoreFusionAlpha` (`:259`). `ScoreFusionAlpha` is 0.25 (`:263`).
* L13 `TestLive_corroborationBonus` (`:268`). `Store.Fusion.CorroborationBonus` is 0.5 (`:272`).
* L14 `TestLive_reliabilityBoost` (`:277`). `Store.Fusion.ReliabilityBoostWeight` is 0.5 (`:281`).
* L15 `TestLive_usageBoost` (`:286`). `Store.Fusion.UsageBoostWeight` is 0.5 (`:290`).
* L16 `TestLive_nativeBoost` (`:295`). `Store.Fusion.NativeBoost` is 0.5 (`:299`).
* L17 `TestLive_confidenceGap` (`:304`). `ConfidenceGap` is 0.5 (`:308`).
* L18 `TestIntelligenceRestartRequired` (`:313`). Fast and thinking models on `cfg.Intelligence` and on `pool.Metrics` stay `llama3.2` (`:321`, `:324`, `:328`). The reload log contains the intelligence restart warning (`:330`).
* L19 `TestBackplaneRestartRequired` (`:333`). Enabled, port 48081, and max rpm 30 stay (`:343`). The pool limiter stays `rate.Limit(0.5)` (`:346`). The log does not say the backplane applied live (`:349`) and contains the backplane restart warning (`:351`). No socket is bound.
* L20 `TestVectorEngineRestartRequired` (`:354`). Embedding provider, model, URL, dimensions, and `vector_enabled` stay at the booted ollama engine (`:375`). `vector.GetEngine` stays the sentinel (`:379`). The reload log does not contain embedder-construction lines (`:382`) and contains the vector-engine restart warning (`:384`).

Red, scratch clone of this HEAD, product files unchanged, test file only. `go test -count=1 -timeout 60s -tags magictoolstestseam -run '^(TestLive_|TestIntelligenceRestartRequired|TestBackplaneRestartRequired|TestVectorEngineRestartRequired)$' ./internal/handler` exit 1. L1-L17 were not in the failure list. A separate run of the seventeen `TestLive_*` names on that clone exited 0 (`ok` for `./internal/handler`, 0.500s).

* L18. `live_activation_test.go:321` running fast model `llama3.2-next`, want `llama3.2`. `:324` the same for the thinking model. `:330` reload log missing the intelligence restart warning. The pool-model line (`:328`) did not fail: `Pool.Reload` was already uncalled.
* L19. `:343` running backplane enabled false, port 9091, max rpm 120. `:351` reload log missing the backplane restart warning. The limiter line did not fail.
* L20. `:375` running vector engine was the reloaded openai values. `:384` reload log missing the vector-engine restart warning. The engine-pointer line did not fail.

After the product change, the same twenty-test command on this tree exited 0 (`ok` for `./internal/handler`, 0.774s).

Plants ran only in a scratch clone that had these pass-1 files, one row at a time, then the clone was restored and discarded. This tree was not planted. Each plant ran `go test -count=1 -timeout 60s -tags magictoolstestseam -run ^Name$ ./internal/handler`. Every plant exited 1. None hit the timeout.

* L1 dropped the `LogLevel` assignment. `:149` running log level INFO, want DEBUG.
* L2 dropped the `OnMCPLogLevelChanged` call. `:158` calls=0.
* L3 dropped the `LogFormat` assignment. `:170` format `text`, want json.
* L4 dropped the `ScoreThreshold` assignment. `:179` 0.25, want 0.5.
* L5 dropped the `StrictGates` assignment. `:188` false, want true.
* L6 dropped the `VectorMinCosine` assignment. `:197` 0.75, want 0.875.
* L7 dropped the `BM25MinNormalized` assignment. `:206` 0.25, want 0.5.
* L8 dropped the `DisableSearchFallback` assignment. `:215` false, want true.
* L9 dropped the `SynthesisBiasVector` assignment. `:228` 0.5, want 0.25.
* L10 dropped the `SynthesisBiasSynergy` assignment. `:241` 0.25, want 0.5.
* L11 dropped the `SynthesisBiasRole` assignment. `:254` 0.25, want 0.5.
* L12 dropped the `ScoreFusionAlpha` assignment. `:263` 0.5, want 0.25.
* L13 dropped the `CorroborationBonus` assignment. `:272` 0.25, want 0.5.
* L14 dropped the `ReliabilityBoost` assignment. `:281` 0.25, want 0.5.
* L15 dropped the `UsageBoost` assignment. `:290` 0.25, want 0.5.
* L16 dropped the `NativeBoost` assignment. `:299` 0.25, want 0.5.
* L17 dropped the `ConfidenceGap` assignment. `:308` 0.25, want 0.5.
* L18 restored `liveConfig.Intelligence = cfg.Intelligence` and called `Pool.Reload` from `OnConfigReloaded`. `:321` and `:324` models `llama3.2-next`. `:328` pool models `llama3.2-next` / `llama3.2-next`. `:330` missing the intelligence restart warning.
* L19 changed the backplane warning to say applied live. `:349` backplane reported as applied live. `:351` missing the backplane restart warning.
* L20 rebuilt the global engine from `NewEmbedderFromConfig` inside `OnConfigReloaded`. `:379` vector engine pointer changed. `:382` vector engine was rebuilt on reload.

Session-host package tests, after the change, each `go test -count=1 -timeout 180s -tags magictoolstestseam`, no race:

* `./internal/config` exit 0. `ok`, 1.691s.
* `./internal/handler` exit 0. `ok`, 10.905s.
* `./internal/llm` exit 0. `ok`, 0.607s.
* `./cmd/mcp-server-magictools` exit 0. `ok`, 1.285s. This pass did not change that package.

`gofmt -l` on `live_activation_test.go`, `watcher.go`, `restart_notice.go`, `templates.go`, `pool.go`, and `diagnostic_handlers.go` printed nothing, exit 0. `golangci-lint run -c .golangci.yml ./internal/config/... ./internal/handler/... ./internal/llm/...` exit 0, 0 issues.

`run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./internal/config ./internal/handler ./internal/llm` exit 1. linux/amd64. WSL was not selected. `./internal/config` and `./internal/llm` printed `ok`. `./internal/handler` failed. The failures are data races in `PostProcessResponse` (`internal/handler/proxy_service.go:435`) and `applyMinificationStage` (`internal/handler/proxy_postprocess_helpers.go:127`) against `FlushProxyCall` (`internal/db/historical.go:117`), reported by `TestCallProxyBypassReachesPostProcess`, `TestAlignInlineBypassReachesPostProcess`, `TestInnerArgumentDoesNotBypass`, `TestNamespacedPathSameRules`, `TestAcceptanceDuckDuckGoShapedPayload`, `TestRawCacheReappliesPolicy`, and `TestPresentationWinsRingBuffer`. None of those tests, and none of those files, are in this pass. The twenty WP7 tests are not in the failure list, so they passed under `-race`. The races are pre-existing. Fixing them is outside L1-L20 and was not done.

Docs. Searched `README.md`, `docs/guides/`, `docs/architecture.md`, `internal/config/templates.go`, and the `update_config` success text for hot-reload and applied-at-runtime claims about fast/thinking, the backplane, and the vector engine.

* `README.md`. No such sentence. Not edited.
* `docs/architecture.md`. No such sentence. Not edited.
* `docs/guides/repository-assessment.md`. Says the config package hot-reloads three YAML documents. It does not name L18-L20. Not edited.
* `docs/guides/configuration.md`. The reload exceptions now say fast/thinking, the backplane listener, port, and limiters, and the vector engine including `vector_enabled` stay as booted until process restart, and that `update_config` for `vector_enabled` says restart required. `vectorMinCosine` stays a runtime search gate. `logFormat` stays an in-memory update whose slog handler still needs a process restart.
* `internal/config/templates.go`. The header comment lists the same split.
* `update_config`. The generic success sentence still says applied at runtime. The `vector_enabled` key replaces that sentence with restart required.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP8, pass 1 (2026-12-10)

HEAD `ee31549`. Cited lines re-read before the edit. `runInit` (`cmd/mcp-server-magictools/init.go:36`) still confirms `init --force`, or takes `--yes`, and then calls `ensureInitialized` (`init.go:57`). The force write was `os.WriteFile` in order config, servers, overrides (`config.go` before this pass). `fileExists` uses `os.Stat`, so a symlink was followed. `atomicWriteFile` (`internal/config/atomic_write.go:15`) renames through `renamePath` (`atomic_write.go:11`). `ConfigStore.Apply` locks only `Paths.Config + ".lock"` (`internal/config/store.go:39`) with `lockFile`. No built binary of this module was run. Tasks 1, 3, 6, and 7 stay unscheduled. Task 7 `--yes` already exists and was not changed. The terminal warning in `runInit` was not extended into task 1. The success text still says the files were created and does not print backup paths (task 6). No staged validation of the three templates was added (task 3).

Product change. A force reset calls `ForceReset` (`internal/config/reset.go:35`) from `resetInitialized` (`cmd/mcp-server-magictools/config.go:854`). `ensureInitialized` (`config.go:811`) takes that branch only when `force` is set. The non-force path still creates missing files with `os.WriteFile` and does not replace existing ones. Backup names are `{base}.{UTC second}.{seq}.bak`, stamp layout `20060102T150405Z`, `seq` starting at 0. The backup is created with `O_EXCL` and then `Chmod` `0600`, so a name that already exists gets the next `seq` and an earlier backup is never overwritten. Two resets in the same second therefore differ by `seq`. The original base name is the prefix of the backup name. Backups are owner-only `0600`, not a copy of a looser source mode. The reset holds `lockFile` on `reset.lock` in the config directory (`reset.go:15`, `reset.go:43`) from the re-check through backup and replacement. That is the config package's existing flock, not a new lock primitive. `ConfigStore`'s lock covers only the primary file, and a reset replaces three files, so the directory lock is a different lock file. Symlinks and directories are refused with `os.Lstat` (`reset.go:74`) before any backup or replacement, and again under the lock. Replacement order is config, servers, overrides (`config.go:855`). A failed later replace restores the targets already replaced, in reverse order (`reset.go:176`), and returns the error. `runInit` returns that error, which is the command's non-zero path. An absent target has nothing to back up and is created. A backup that cannot be written returns before any replace. A non-regular target that is neither a symlink nor a directory fails the backup read and returns before any replace.

Tests, build tag `magictoolstestseam`. One test, `TestInitResetBackupsRollbackRefusesSymlink` (`cmd/mcp-server-magictools/init_reset_test.go:22`). The clock seam freezes backup names at `20261210T193405Z`. The rename seam fails one `renamePath` call. Replacement order is config, then servers, then overrides, so call 2 is the servers replace and call 3 is the overrides replace.

* `one backup per file` (`rb1OneBackup`, `:35`). A confirmed reset replaces each sentinel with that file's default template (`:42`). One backup per file (`:45`), the original name is recoverable from the backup name, the bytes match the sentinel, and the mode is `0600` (`assertRB1Backup`, `:300`). `reset.lock` is present (`:50`).
* `second reset keeps earlier backups` (`rb1SecondResetKeepsBackups`, `:54`). Two backups per file (`:72`). Both names contain the frozen same-second stamp (`:80`). One backup is the original sentinel and the other is the template written by the first reset (`:94`).
* `second replace failure restores` (`rb1SecondReplaceRestores`, `:98`). The command returns a non-nil error (`:104`). All three files match their original sentinels (`:108`). Each has one backup of that sentinel.
* `third replace failure restores` (`rb1ThirdReplaceRestores`, `:118`). The command returns a non-nil error (`:124`). All three files match their original sentinels (`:128`).
* `symlink refused` (`rb1SymlinkRefused`, `:133`). `tool_overrides.yaml` is a symlink. The destination bytes are unchanged (`:150`). The path is still a symlink (`:157`). `config.yaml` and `servers.yaml` are unchanged (`:160`, `:163`). The error contains `symlink` (`:166`). No `.bak` file is written in the config directory or beside the destination.
* `directory refused` (`rb1DirectoryRefused`, `:172`). `tool_overrides.yaml` is a directory. `config.yaml` and `servers.yaml` are unchanged (`:183`, `:186`). The path is still a directory (`:193`). The error contains `directory` (`:196`). No `.bak` file is written.

Red, scratch clone of this HEAD, product files unchanged. The test file was added, plus a test-only seam so the test could compile: it assigns `renamePath`, and the clock setter is a no-op because this HEAD has no reset clock. `go test -count=1 -timeout 60s -tags magictoolstestseam -run TestInitResetBackupsRollbackRefusesSymlink ./cmd/mcp-server-magictools` exit 1. The committed test was later split into the functions above, and the second-reset count message now says `2 distinct backups`. These failure lines are from that scratch file.

* `init_reset_test.go:37` `config.yaml backups = 0, want 1`.
* `init_reset_test.go:58` `config.yaml same-second backups = 0, want 2`.
* `init_reset_test.go:88` `second replace failure returned nil`.
* `init_reset_test.go:108` `third replace failure returned nil`.
* `init_reset_test.go:134` `symlink destination changed (1710 bytes)`.
* `init_reset_test.go:167` `config.yaml changed under a directory reset target`.

After the product change, the same test on this tree exited 0. All six subtests passed.

Plants ran only in a scratch clone that had these pass-1 files, one at a time, then the clone was restored and discarded. This tree was not planted. Each plant ran `go test -count=1 -timeout 60s -tags magictoolstestseam -run ^TestInitResetBackupsRollbackRefusesSymlink$ ./cmd/mcp-server-magictools`. Every plant exited 1. None hit the timeout.

* Skip the backup. `writeResetBackup` returned without writing. `init_reset_test.go:45` `config.yaml backups = 0, want 1`.
* Skip the rollback after a failed second replace. The replace error returned without `restoreResetTargets`. `init_reset_test.go:108` `config.yaml does not match the original sentinel after a failed second replace`.
* Follow a symlink. `os.Lstat` became `os.Stat`. `init_reset_test.go:157` `tool_overrides.yaml is no longer a symlink`.
* Overwrite a prior backup. The backup name was fixed to `{base}.bak` and `WriteFile` truncated it. `init_reset_test.go:64` `config.yaml backups = 1, want 2 distinct backups`. That line is the call; the count assertion is written at `:72`.

Session-host package tests, after the change, `go test -count=1 -timeout 180s -tags magictoolstestseam`, no race:

* `./cmd/mcp-server-magictools` exit 0. `ok`, 1.276s. Includes `TestInitForceRequiresConfirmation`, `TestConfigureAbsentPathWritesNothing`, `TestConfigureSymlinkWritesNothing`, `TestConfigureEACCESWritesNothing`, and `TestConfigureNonInteractiveErrors`.
* `./internal/config` exit 0. `ok`, 1.509s.

`gofmt -l` on `init_reset_test.go`, `config.go`, `reset.go`, and `reset_seam.go` printed nothing, exit 0. `golangci-lint run -c .golangci.yml ./cmd/mcp-server-magictools/... ./internal/config/...` exit 0. The same command with `--build-tags magictoolstestseam` exit 0.

`run-on-host --need linux --race --max-wait 1800 -- go test -count=1 -race -tags magictoolstestseam ./cmd/mcp-server-magictools ./internal/config` exit 0. linux/amd64. WSL was not selected. `ok` for both packages.

Docs. Searched `README.md` and `docs/guides/` for `init --force`.

* `README.md`. No such sentence. Not edited.
* `docs/guides/configuration.md`. No such sentence. Not edited.
* `docs/guides/getting-started.md`. The reset sentence now says a confirmed reset writes a timestamped owner-only backup in the config directory, does not overwrite an earlier backup, restores files already replaced when a later replacement fails, and refuses a symlink or directory.
* `docs/guides/cli-reference.md`. The `init` section says the same, and still rejects JSON targets.
* `docs/guides/operations-and-security.md`. The destructive-maintenance sentence for `init --force` now includes the backup, the restore, and the symlink and directory refusal.

* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP9, pass 1 (2026-12-10)

HEAD `cd0a7c3`. Cited lines re-read before the edit. No built binary of this module was run. The re-scope Remaining list is the scope. MADR front matter was not edited and stays `accepted`. No new test. No `*_api_key_env` sentence was added. No task-number-only comment was removed: the numbered comments in the edited Go files still describe the code beside them.

L3 is the watcher assignment, not a restart. `handleChange` copies `LogFormat` onto the live config (`internal/config/watcher.go:203`). `GetLogFormat` returns that value (`internal/config/config.go:424-431`). `TestLive_logFormat` already pins it. `OnConfigReloaded` applies `logLevel` through the level variable (`internal/handler/handlers.go:161-168`) and does not rebuild the handler. `SetupGlobalLogger` runs once (`cmd/mcp-server-magictools/main.go:247-248`, `internal/logging/logging.go:30`). The code does not contradict row L3. The stale text was the blanket restart claim.

Product text. The fast and thinking template comments now name the catalog ids in menu order: gemini, claude, openai, grok, opencode-zen, opencode-go, huggingface, kilo, together, ollama (`internal/config/templates.go:228-229`, `:249-250`). Those flags are `internal/provider/catalog.go:93-134`, including Ollama at `:131-134`. Embedding is gemini, openai, ollama, voyage, and the comment says voyage is embedding-only (`templates.go:308-309`; Voyage at `catalog.go:146-156`). `logFormat`'s field comment says the running configuration updates on reload and the slog handler does not (`templates.go:113-115`), matching the header at `:46-55`. `max_rpm`'s comment says an explicit 0 is unlimited, a negative value and an absent key are 60 per minute, and this template writes 30 (`templates.go:280-285`). That is `NewPool` (`internal/llm/pool.go:148-156`) and `registerMaxRPMDefault` (`internal/config/config.go:1267-1271`). `update_config` for `logFormat` now says the running configuration is updated and that emitted lines keep the handler built at process start (`internal/handler/diagnostic_handlers.go:328-329`). The generic success sentence above it (`:321`) stays. `init` and `configure` help state the separate commands, the reset backup and symlink refusal, JSON rejection, and that `--force` and `--non-interactive` are rejected (`cmd/mcp-server-magictools/init.go:23`, `:61`; `config.go:93`, `:802-803`).

Docs. Searched `README.md`, `docs/guides/`, `docs/architecture.md`, `internal/config/templates.go`, and the CLI command text for init, configure, JSON, hot reload, `logFormat`, provider names, and `max_rpm`.

* `README.md`. The quick start now states separate `init` and `configure`, reset confirmation, the backup, the restore, the symlink and directory refusal, and `.json` rejection (`README.md:97-106`).
* `docs/guides/configuration.md`. The provider paragraph already named the HEAD tiers, including generative Ollama and embedding-only Voyage (`:73-76`). Not rewritten. The configure section now states init versus configure, the reset backup behavior, JSON rejection, and `max_rpm` (`:84-98`). The reload list already matched L1-L17 and L18-L20, including the `logFormat` split (`:173-174`). Not rewritten.
* `docs/guides/getting-started.md`. The reset paragraph already described the backup, the restore, and the refusal. This pass adds JSON rejection (`:47-48`).
* `docs/guides/cli-reference.md`. The `init` section already described the backup and the refusal. This pass says `serve` still accepts JSON (`:50-51`) and that `configure` rejects a `.json` path (`:64-65`).
* `docs/guides/operations-and-security.md`. The `init --force` sentence already includes the backup, the restore, and the refusal (`:120-124`). Not edited.
* `docs/guides/repository-assessment.md`. The sentence that the config package hot-reloads three YAML documents now states the live log and search fields, the one-time slog handler, and restart for fast/thinking, the backplane, and the vector engine (`:50-55`).
* `docs/architecture.md`. No sentence about configure, the catalog, `logFormat`, or `max_rpm`. Not edited.
* `docs/README.md`. Not edited. This package does not change the index.

Follow-up. `SaveConfiguration` (`internal/config/config.go:681`) has no production caller. Callers are tests. Removing or deprecating it is not in the re-scope Remaining list, so it stays.

Checks, after this entry:

* `gofmt -l` on `templates.go`, `diagnostic_handlers.go`, `init.go`, and `config.go` printed nothing, exit 0.
* `golangci-lint run -c .golangci.yml ./internal/config/... ./internal/handler/... ./cmd/mcp-server-magictools/...` exit 0, 0 issues.
* `go test -count=1 -tags magictoolstestseam ./internal/config ./internal/handler ./cmd/mcp-server-magictools` exit 0. `ok` for all three. No race run. This pass did not need one.
* `make check-records` exit 0.
* `make markdownlint` exit 0.

### WP10 race command unblocked (2026-12-10)

WP10's race command `go test -race -count=1 ./internal/config ./cmd/mcp-server-magictools ./internal/handler` passed in Phase 1 pass 2 of [0037-PLAN-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](0037-PLAN-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md). Exit status 0, on linux/amd64, with and without `-tags magictoolstestseam`. The decision is [0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md). WP10's own gate is still WP10's to run. A green CI for that gate also depends on WP1a in this plan and on Phase 4 of [0032-PLAN-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md](0032-PLAN-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md).

### 2026-12-10 — WP1a

Owner approved WP1a execution and chose option 1 for the execution deviation (protected DACL plus the privilege toggle) in the same session. Started at HEAD `b95d8dc`. Files changed: `cmd/mcp-server-magictools/init_test.go`, new `deny_read_unix_test.go` and `deny_read_windows_test.go`, this PLAN, and the MADR's row A3 and Amendments. No production code was edited. No dependency was added.

Task 1, red. On a scratch copy on the Windows fleet host through `run-on-host --need windows`, at HEAD:

```text
go test -count=1 -tags magictoolstestseam -run TestConfigureEACCESWritesNothing ./cmd/mcp-server-magictools
```

Exit 1: `init_test.go:333: eacces configure: failed to load config: failed to read config: While parsing config: yaml: unmarshal errors: line 1: cannot unmarshal !!str `SENTINE...` into map[string]interface {}`. The `run-on-host` copy is the scratch clone; it prepares a fresh work root on the target (owner-approved reading of the task's wording).

Execution deviation. The first implementation (deny entry merged into the existing DACL, no privilege handling) stayed red on the fleet host with the same YAML error. Probes on a scratch copy there established: the deny entry was present and first in the DACL, but inherited allow entries from the temp directory still granted access until the DACL was protected; and with a protected DACL, `os.ReadFile` still succeeded while raw `CreateFile(GENERIC_READ)` was denied, because the host's elevated SSH user holds `SeBackupPrivilege` enabled and Go's `os.Open` passes `FILE_FLAG_BACKUP_SEMANTICS`. Disabling only `SeBackupPrivilege` in the process token made the read fail with `Access is denied` and `os.IsPermission` true. The owner chose option 1: protected DACL plus disabling `SeBackupPrivilege`/`SeRestorePrivilege` when enabled, restored by cleanup. Recorded on this WP and on the MADR.

Task 2, green. The same command exited 0 on the Windows fleet host (`ok ... 0.074s`). On the session host (macOS), `go test -count=1 -tags magictoolstestseam ./cmd/mcp-server-magictools` exited 0. On a Linux fleet host, the single test with the same tags exited 0. The full untagged package on the Windows fleet host exited 0 (`ok ... 1.275s`), which is what the CI Windows job runs.

Known pre-existing failure, not this WP's: with `-tags magictoolstestseam`, the full package on the Windows fleet host fails `TestInitResetBackupsRollbackRefusesSymlink` (backup mode 666, want 0600). Reproduced on a scratch clone at HEAD without this WP's changes. CI does not run that tag (0037 row X2); the seam-tagged suite gap stays a follow-up.

Task 3, plant. On a scratch clone only, the Windows `denyRead` was made a no-op (it records the original DACL and returns). The Windows run failed again with the same YAML error at `init_test.go:326` (the line moved with the helper call). The clone was deleted afterwards.

Task 4, gates. `gofmt -l cmd/mcp-server-magictools` printed nothing. `golangci-lint` v2.15.0 over `./cmd/mcp-server-magictools/...` reported 0 issues in all four combinations: native and `GOOS=windows`, with and without `--build-tags magictoolstestseam`. One errorlint finding (`err != windows.ERROR_INSUFFICIENT_BUFFER`) was fixed with `errors.Is` before the final runs. `make check-records` and `make markdownlint` exited 0.

Task 5, CI. Run 48656726926 on `6d1e247`, read with bounded `gh run view` calls: the Windows job passed this test, and the whole run completed `success` — Linux, Windows, darwin, and the race job all green. First fully green run on `main` since `ce12823`. Exit criterion met: A3 green on Windows, macOS, and Linux; the plant caught; the Windows CI job no longer fails on this test. WP1a is done.

### 2026-12-10 — WP8 pass 2 (RB1 on Windows)

Owner-chosen during WP10, option 1 of three presented. HEAD `04a8f19`. One test file changed: `cmd/mcp-server-magictools/init_reset_test.go`. `assertOwnerOnly` skips the POSIX mode assertion on Windows (`runtime.GOOS != "windows"` guard, the pattern `service_definition_test.go:110` already uses) and keeps the regular-file check; bytes and backup-name assertions are unchanged on every platform. No product code changed. Recorded on the MADR's row RB1, its Amendments, and WP8's amendment note.

Red, scratch clone at HEAD, Windows fleet host through `run-on-host --need windows`: `go test -count=1 -tags magictoolstestseam -run TestInitResetBackupsRollbackRefusesSymlink ./cmd/mcp-server-magictools` exit 1. Three subtests failed (`one_backup_per_file`, `second_reset_keeps_earlier_backups`, `second_replace_failure_restores`), each `mode 666, want 0600`. The other three subtests passed.

Green, same command on the fixed tree: exit 0 on the Windows fleet host, on macOS (session host), and on a Linux fleet host. The full seam-tagged `./cmd/mcp-server-magictools` package exited 0 on the Windows fleet host and on macOS.

Plant, scratch clone only: the product's backup write was loosened (`writeExclusiveOwnerFile` created `0666` and the `Chmod(0600)` was removed) with the amended test in place. On macOS the same test failed with `mode 644, want 0600` in the same three subtests — the surviving POSIX assertion catches a loosened backup. The clone was deleted afterwards.

Gates: `gofmt -l` empty; `golangci-lint` v2.15.0 over `./cmd/mcp-server-magictools/...` 0 issues (native, `GOOS=windows`, and seam-tagged); `make check-records` and `make markdownlint` exit 0.

### 2026-12-10 — WP10

Owner approved proceeding after WP1a, then chose option 1 on both blockers presented (RB1 Windows mode skip; PTY clause withdrawn and manual smokes owner-run). Started at HEAD `04a8f19`; the RB1 fix (WP8 pass 2 above) landed in the tree before the final runs. No built binary of this module was run. Heavy runs went through `run-on-host`/`run-heavy`; race runs on a linux/amd64 fleet host, never the session host.

Pin-table audit. 44 rows; 43 pins exist in the tree. K1 (`TestGuidedEnvKeyPersistsVarName`) is 0002 row E, not a package here. The re-scope's "not all present" was stale. X1 is implemented and green (WP2 pass 1); older sentences saying otherwise are that day's history.

Required commands, all at the fixed tree:

| Command | Host | Result |
| :--- | :--- | :--- |
| focused 7-package suite (`cmd`, config, provider, llm, vector, intelligence, handler) | linux fleet host | exit 0, all `ok` |
| `go test -race -count=1 ./internal/config ./cmd/mcp-server-magictools ./internal/handler` | linux fleet host | exit 0, untagged and seam-tagged |
| `go vet` (7 packages) | session (macOS) | exit 0 |
| `go test -count=1 ./...` (CGO_ENABLED=0 on linux/macOS) | linux (WSL distro), Windows fleet host, macOS (`run-heavy`) | exit 0 each; 24 packages `ok`/no-test-files; no FAIL |
| `git diff --check` | session | exit 0 |

All 43 pins, one named `-run` list, seam-tagged, over `./cmd/mcp-server-magictools ./internal/config ./internal/provider ./internal/handler`: 43/43 PASS on macOS and Linux; 42/43 on Windows before the RB1 fix, 43/43 after (WP8 pass 2). The seam-tagged config and handler packages also exited 0 on Windows.

Cross-platform matrix, as results not notes: atomic replace and the store lock ran on all three platforms in the full suites (`TestStore_*`, `TestPatch_*`); the reset rollback and refusal ran on all three (RB1, seam-tagged); A1-A3 and CL6-CL8 ran on all three in the named-pin runs. Default-path resolution is exercised by `TestResolvePaths_Precedence` and the config suite on each platform. The matrix's "PTY test" entries are withdrawn (WP4 re-scope; MADR Amendments). The Windows non-terminal secret fallback is exercised by the credential-session tests in the full Windows suite.

Confirmation-bullet mapping (the exit gate's "every bullet maps to a named test"):

| Confirmation bullet | Pins |
| :--- | :--- |
| golden-file matrix, intended keys only, comments/unknown keys preserved | CL1a `TestPatch_UnknownKeysAndCommentsPreserved`, CL1b `TestPatch_NoOpDoesNotWrite` |
| set/switch/clear/disable per tier, incl. no Fast Tier | K2-K5 (`TestLiteralCredentialPersistsKey`, `TestOAuthPersistsNoSecret`, `TestVendorCLIPersistsPathOnly`, `TestCredentialClearSwitchRemovesOtherKind`), R1-R3 (`TestBackplaneZeroRPMUnlimited`, `TestBackplaneAbsentRPMDefaults60`, `TestBackplaneNegativeRPMDefaults60`) |
| path-resolution cases | `TestResolvePaths_Precedence`, `TestResolvePaths_DirectoryInputError`, CL7 `TestConfigureRejectsLegacyJSON` |
| provider contracts for displayed options | CL3 `TestAdvertisedGenerativeProvidersConstruct` (+ `TestAdvertisedEmbeddersConstruct`) |
| injectable prompter, exit codes; PTY clause withdrawn | S1-S4 (`TestSaveAndExitCommitsOnce`, `TestCancelledPromptKeepsDraft`, `TestExitWithoutSavingWritesNothing`, `TestMenuPromptErrorExitsWithoutWriting`), CL8 `TestConfigureNonInteractiveErrors` |
| reset confirmation, declined reset byte-identical | CL6 `TestInitForceRequiresConfirmation`, RB1 `TestInitResetBackupsRollbackRefusesSymlink` |
| atomicity/conflict, interrupted writes, concurrent writers | CL2 `TestStore_RenameFailurePreservesTarget` (+ `TestStore_ConcurrentWriters`) |
| live vs restart-required activation (owner ruling L) | L1-L17 `TestLive_*`, L18-L20 `TestIntelligenceRestartRequired`, `TestBackplaneRestartRequired`, `TestVectorEngineRestartRequired` |

Manual smoke tests 1-9: owner-run, pending. This session never runs a built binary of this module (a live service runs on the session host), and several smokes need an interactive terminal. Not claimed as results.

CI: run 48658240284 on `04a8f19` completed `success` (all jobs). Run 48667343735 on this WP's commit `ea2d5cc` also completed `success` (all jobs), read with bounded `gh run view` calls.

Gates: `make check-records` exit 0; `make markdownlint` exit 0 (101 files, 0 issues); `gofmt -l` empty; `golangci-lint` 0 issues on the touched package in all four combinations.

Exit criterion: no blocker; every decided row of this repo pinned and tested on macOS, Linux, and Windows (RB1's Windows mode assertion skipped per its amendment); plants caught (WP8 pass 2); the required commands green under the placement rules; cross-platform CI green. The manual smokes stay pending-owner. WP10's automated gate is met; this PLAN is `implemented`.

### 2026-12-11 — owner-run smoke tooling

The nine owner-run smoke checks remain pending-owner. Their tooling is now tracked in this repository as the Python package `scripts/magictools_smoke/`; the earlier untracked shell scripts are not part of the source tree. The deployment and operator contract is recorded in [0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md) and [0041-PLAN-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](0041-PLAN-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md).

`python3 scripts/magictools_smoke/deploy.py` builds the current repository HEAD into the isolated `~/magictools-smoke/bin/` directory, copies the live configuration into the testbed, installs the Python tools, and prepares the baselines and result ledger. `python3 ~/magictools-smoke/tools/run_smokes.py` runs the automatable checks; `~/magictools-smoke/MANUAL.md` owns the interactive wizard checks. The testbed uses explicit sandbox configuration, database, and log paths plus loopback ports 48099 and 48098. No smoke result is claimed by that tooling change.
