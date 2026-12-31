---
status: accepted
date: 2026-12-30
decision-makers: MagicTools owner
---
# Add `llm setup` with a fast/reasoning/embedding menu, and rename the thinking config keys to reasoning

## Context and Problem Statement

The owner wants a dedicated CLI command, `mcp-server-magictools llm
setup`, that presents a four-option menu — 1) fast, 2) reasoning,
3) embedding (the existing flow), 4) exit — runs the SDK wizard for
the chosen tier, saves only the changed keys to config.yaml
preserving formatting/comments/defaults, and returns to the menu.
The owner also wants the config keys renamed from `thinking_*` to
`reasoning_*` (the fast keys are already unprefixed and stay).

### Facts — current surface (read at HEAD `2ee96e7`, 2026-11-29)

* `configure` (`cmd/mcp-server-magictools/config.go:34-127`) is a
  seven-option staged wizard: changes accumulate in a
  `ConfigurationPatch` and are written only on "Save and Exit".
  Tier flows already exist: `configureFastTier` (`:131`),
  `configureThinkingTier` (`:238`), `configureEmbeddingEngine`
  (`:318`), all backed by `configureTier` → `wizard.ConfigureLLM`
  (`:584-614`) for the generative tiers.
* The embedding tier deliberately keeps its own flow
  (`config.go:368-371`, MADR 0004 / PLAN 0004 D7): the SDK wizard is
  generative-only — its catalog denies embedding models
  (`geminiDenySubstrings` includes `"embed"`,
  `openaiDenyPrefixes` includes `"text-embedding"`, sibling
  `llmprovider/catalog/models_catalog.go:186,195`), it has no
  embedding API, and Voyage has no SDK provider. Option 3 of the
  new menu reuses this flow unchanged.
* **Comment/format-preserving saves already exist**:
  `ConfigStore.Apply` (`internal/config/store.go:34`) locks, parses
  the file into a `yaml.Node` AST, applies only the patch's set
  fields (`applyPatchToAST`, `internal/config/patch_yaml.go:11`),
  and writes atomically. Untouched keys, comments, and ordering
  survive; this is record 0001's machinery, tested.
* **The thinking keys**: `thinking_provider`, `thinking_model`,
  `thinking_api_key`, `thinking_api_url`, `thinking_auth_kind`,
  `thinking_vendor_auth_path` (`internal/config/config.go:259-264`),
  plus `thinking_api_key_env` in the patch surface
  (`patch.go:50`, `patch_yaml.go:65`) with **no struct field** —
  a dead patch field. Template block: `templates.go:232-241`.
  203 non-test `thinking`/`Thinking` references across 17 files;
  the Go identifiers (`ThinkingProvider`, `TierThinking`,
  `thinkingConfigured`, …) are internal and rename freely.
* **One external contract hardcodes the old word**: mcplib's
  backplane client posts to `/llm/generate-thinking`
  (`../mcplib/backplane.go:225,236`), and every deployed
  sub-server uses that client. The HTTP route
  (`cmd/mcp-server-magictools/main.go:581`, re-grounded 2026-12-10;
  was `:578`) therefore cannot be renamed without breaking the
  fleet.
* Config load is viper/mapstructure (`LoadFromViper`,
  `internal/config/config.go:1035`; unknown keys published at
  `:1261`). An unknown key is warned
  (`internal/config/unknown_keys.go`) and recorded in
  `LatestUnknownKeys`; it is not applied. Re-grounded 2026-12-10:
  unknown keys are warned, not silently ignored (was
  `config.go:553,1071`). A rename that left a `thinking_*` key
  unrecognized would still drop the configured tier.

## Decision Drivers

* A focused, save-per-selection setup loop for the two inference
  tiers plus embeddings (owner specification, 2026-11-29).
* Saves must touch only the selected keys; comments, formatting,
  and defaults survive (owner requirement; the AST store already
  guarantees this).
* `reasoning` is the owner's chosen vocabulary for the deep tier.
* Existing config files must keep working; deployed sub-servers
  must keep working.

## Considered Options

* New `llm setup` command reusing the tier flows and the AST store; rename keys to `reasoning_*` with read-time legacy fallback; keep the HTTP route, add a `/llm/generate-reasoning` alias
* New command; rename keys and the HTTP route outright
* Extend `configure` with the new menu instead of a new command; keep `thinking_*` keys

## Decision Outcome

Chosen option: "New `llm setup` command reusing the tier flows and
the AST store; rename keys to `reasoning_*` with read-time legacy
fallback; keep the HTTP route, add a `/llm/generate-reasoning`
alias", because the owner specified the command and menu, the
save machinery already exists and is tested, and the two
compatibility surfaces (old config files, mcplib's hardcoded
route) each have a cheap, safe answer.

The decision, in parts:

1. **`llm` parent command with a `setup` subcommand.** Menu:
   `1) Fast`, `2) Reasoning`, `3) Embedding`, `4) Exit`. Options 1
   and 2 call `configureTier` (SDK wizard) for their tier; option 3
   calls the existing embedding flow unchanged; option 4 returns.
   After each selection the patch is applied **immediately** via
   `ConfigStore.Apply` (save-per-selection, per the owner's spec —
   not `configure`'s staged model), the in-memory config is
   reloaded, and the menu re-presents. A failed save reports the
   error and returns to the menu without losing the session.
2. **Config keys rename to `reasoning_*`** (struct fields, YAML/
   mapstructure/JSON tags, patch fields, AST key names, template
   block, `TierThinking` → `TierReasoning`, handlers and helpers).
   The dead `thinking_api_key_env` patch field is removed, not
   renamed — it has no struct field and no reader.
3. **Read-time legacy fallback**: when a `reasoning_*` key is
   absent and its `thinking_*` counterpart is present, the loader
   maps the old value onto the new field (old files keep working).
   When both are present, `reasoning_*` wins. The first save
   through the AST store writes `reasoning_*` keys; legacy keys
   are removed from the file **only when their renamed counterpart
   is written**, so an unrelated save never deletes user data.
4. **HTTP wire stays compatible**: `POST /llm/generate-thinking`
   keeps its handler; `POST /llm/generate-reasoning` is added as an
   alias to the same handler. mcplib and every deployed sub-server
   are untouched.
5. **`configure` keeps working**: its option 2 label becomes
   "Reasoning Tier LLM" and it drives the same renamed fields; its
   staged-save model is unchanged. The two commands share the tier
   flows, not the menu.

Amendments 2026-12-10 (owner). The four rulings are the state-table
rows `clear`, `warn`, `absent`, and `restart`. Row `clear` amends
part 3: a `PatchRemove` of a renamed field deletes its legacy
`thinking_*` key in the same transaction, as well as removal when
the renamed counterpart is written. Amended 2026-12-10 (owner):
row `absent` superseded the same-day "create like configure"
ruling to match 0001 ruling A. Neither `configure` nor `llm setup`
creates a missing config file; both refuse with an error telling
the user to run `init` first. Row
`absent-file conflict with 0001 ruling A` is decided: init-only
creation, cross-linked to
[0001-MADR-make-configure-updates-lossless.md](0001-MADR-make-configure-updates-lossless.md)
row A1.

### State table

| Input / state | Treatment |
| --- | --- |
| `llm setup` menu choice 1 | decided — SDK wizard for fast tier, immediate AST save, menu returns; `TestLLMSetup_FastSavesAndReturns` |
| Menu choice 2 | decided — SDK wizard for reasoning tier, immediate save, menu returns; `TestLLMSetup_ReasoningSavesAndReturns` |
| Menu choice 3 | decided — existing embedding flow, immediate save, menu returns; `TestLLMSetup_EmbeddingSavesAndReturns` |
| Menu choice 4 | decided — exit, no write; `TestLLMSetup_ExitNoWrite` |
| Wizard cancelled / errored mid-selection | decided — warning, no save, menu returns; `TestLLMSetup_CancelNoWrite` |
| Save failure (lock/IO) | decided — error shown, session continues, nothing half-written (store is atomic); `TestLLMSetup_SaveFailureKeepsSession` |
| Non-TTY stdin | decided — refuse with the same message shape as `configure`; `TestLLMSetup_RequiresTTY` |
| JSON config path | decided — refuse, YAML only (same rule as `configure`); `TestLLMSetup_RejectsJSON` |
| Old file with `thinking_*` only | decided — legacy fallback loads it; first tier save writes `reasoning_*` and removes the migrated `thinking_*` keys; `TestReasoningRename_LegacyLoad`, `TestReasoningRename_LegacyMigratedOnSave` |
| File with both `thinking_*` and `reasoning_*` | decided — `reasoning_*` wins; legacy keys left untouched unless migrated; `TestReasoningRename_NewWins` |
| File with neither | decided — tier unconfigured, unchanged behavior; existing pool tests cover |
| Unrelated save on a legacy file | decided — `thinking_*` keys NOT removed (no rename written); `TestReasoningRename_UnrelatedSaveKeepsLegacy` |
| Comments/formatting/defaults on save | decided — AST store preserves them; `TestLLMSetup_PreservesCommentsAndFormatting` |
| `POST /llm/generate-thinking` | decided — unchanged handler; existing backplane tests stay green |
| `POST /llm/generate-reasoning` | decided — alias, same handler; `TestReasoningAliasRoute` |
| `configure` option 2 | decided — label "Reasoning", same renamed fields, staged model unchanged; existing configure tests updated |
| Dead `thinking_api_key_env` patch field | decided — removed; `TestPatchSurface_NoDeadEnvField` (compile-level: field gone) |
| ~~Dashboard "Thinking Model" label~~ | ~~decided — becomes "Reasoning Model", reads `reasoning_model` with legacy fallback; `TestDashboardReasoningLabel`~~ *Struck 2026-12-30 (see "Amendment 2026-12-30"):* the dashboard view is not edited, and the test is not written |
| clear | decided 2026-12-10 (owner) — a PatchRemove of a renamed field deletes its legacy `thinking_*` key in the same transaction (covers "No clears it" at `cmd/mcp-server-magictools/config.go:244-262` and OAuth/vendor key removal); `TestReasoningRename_ClearRemovesLegacy` |
| warn | decided 2026-12-10 (owner) — the six legacy `thinking_*` names are recognized: fallback applies, no unknown-key warning, omitted from `LatestUnknownKeys`; `TestReasoningRename_LegacyRecognizedNotUnknown` |
| absent | decided 2026-12-10 (owner) — neither `configure` nor `llm setup` creates a missing config file; both refuse with an error telling the user to run `init` first; `TestLLMSetup_AbsentRefusesRunInit`. Amended 2026-12-10 (owner): superseded the same-day 'create like configure' ruling to match 0001 ruling A. |
| restart | decided 2026-12-10 (owner) — after save, restart is required; the success line says the running gateway keeps the old tier until restart; `TestLLMSetup_RestartRequiredLine` |
| absent-file conflict with 0001 ruling A | decided — resolved by owner 2026-12-10, init-only creation; cross-link [0001-MADR-make-configure-updates-lossless.md](0001-MADR-make-configure-updates-lossless.md) row A1; `TestLLMSetup_AbsentRefusesRunInit` |
| Embedding wizard via SDK | out of scope — SDK is generative-only (catalog denies embeddings, no embedding API, no Voyage); option 3 keeps the local flow |
| Renaming mcplib's client route | out of scope — sibling repository, deployed fleet; alias covers it |

## Consequences

* Good, because the owner gets a focused setup loop with
  save-per-selection, built on machinery that already preserves
  comments and is already tested.
* Good, because `reasoning` vocabulary lands in config, CLI, and
  docs without breaking old files or the deployed fleet.
* Good, because the legacy fallback is read-time and an unrelated
  save does not delete legacy keys. Amended 2026-12-10 (row
  clear): a `PatchRemove` of a renamed field also deletes its
  legacy key in the same transaction.
* Bad, because two route names and two key spellings exist during
  the transition; the legacy fallback is a permanent read path
  until a future record retires it.
* Bad, because 203 references across 17 files move in one rename;
  the diff is large even though each change is mechanical.

## Confirmation

* The named tests pass; the full suite, race on touched packages,
  vet, lint, and record checks are green on all three CI platforms.
* A legacy fixture config loads, saves through `llm setup`, and
  keeps every comment byte-for-byte except the renamed block.
* `grep -rn "thinking_" internal cmd` shows only the legacy-fallback
  reader and its tests. *Amendment 2026-12-30:* and the dashboard view
  files (`cmd/mcp-server-magictools/dashboard*.go`), which this record
  no longer edits: at `7469e80` the LLM Backplane view reads
  `thinking_model` and labels it "Thinking Model"
  (`cmd/mcp-server-magictools/dashboard_views_new.go:21-31`). They are
  left to the dashboard redesign, which replaces them.

## Pros and Cons of the Options

### Rename keys and route outright

* Good, because one vocabulary, no fallback code.
* Bad, because every deployed sub-server's backplane client posts
  to the old route and every existing config silently loses its
  deep tier. Breaking the fleet to rename a word is not a trade.

### Extend `configure`, keep `thinking_*`

* Good, because no new command and no migration.
* Bad, because the owner asked for `llm setup` with
  save-per-selection and the `reasoning` vocabulary; `configure`'s
  staged model is a different interaction.

### New command, rename with fallback and route alias

* Good, because both compatibility surfaces are preserved at the
  cost of one fallback reader and one alias route.
* Neutral, because the rename diff is large but mechanical.

## More Information

* SDK wizard embedding exclusion: sibling
  `go-llmprovider-sdk/llmprovider/catalog/models_catalog.go:186,195`
  at v1.35.0; `wizard/model_select.go:207` accepts arbitrary ids
  but nothing downstream honors an embedding model.
* Implementation:
  [0024-PLAN-add-llm-setup-and-rename-thinking-keys-to-reasoning.md](0024-PLAN-add-llm-setup-and-rename-thinking-keys-to-reasoning.md).

### Amendment 2026-12-30: the dashboard label row struck

* **Ruling.** The owner ruled on 2026-12-30, on row O16 of
  [0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md),
  verbatim: "Drop them (Recommended)". The owner's dashboard direction
  of the same day (quoted in 0063's Context) replaces today's dashboard
  views in a separate redesign, and tests and edits planned on today's
  views are dropped.
* **What changes.** The state-table row "Dashboard 'Thinking Model'
  label" and its test `TestDashboardReasoningLabel` are struck. The
  rename makes no edit to the dashboard view files, and the
  Confirmation's `thinking_` search allows them.
* **Known gap.** The LLM Backplane view reads the snapshot key
  `thinking_model`, which `internal/llm/metrics_adapter.go:36` writes
  at `7469e80`. If the rename changes that key, the view shows "(not
  configured)" for the reasoning model until the redesign replaces it;
  no test catches it, and the direction accepts it.
* **Unchanged.** Every other row, the route alias, the config-key
  rename with its legacy fallback, and the status, `accepted`.
