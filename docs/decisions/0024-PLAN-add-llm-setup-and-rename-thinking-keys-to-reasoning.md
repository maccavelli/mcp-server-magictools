---
status: proposed
date: 2026-12-30
associated-madr: "0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md"
---
# Implement `llm setup` and the thinking→reasoning config rename

Associated MADR: [0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md](0024-MADR-add-llm-setup-and-rename-thinking-keys-to-reasoning.md)

## Grounding Reference

* MADR fact tables: configure/tier flows at `cmd/.../config.go`,
  AST store at `internal/config/store.go:34` /
  `patch_yaml.go:11`, thinking keys at `config.go:259-264`,
  template block `templates.go:232-241`, mcplib route at
  `../mcplib/backplane.go:225,236`, SDK embedding exclusion at
  sibling `models_catalog.go:186,195`. Read at HEAD `2ee96e7`,
  2026-11-29.
* Re-grounded 2026-12-10: `POST /llm/generate-thinking` is
  `cmd/mcp-server-magictools/main.go:581`. Unknown keys are warned
  in `internal/config/unknown_keys.go` and recorded in
  `LatestUnknownKeys`; they are not silently ignored.
* Phase L0 re-grounds every cited line before the first mutation.

## Amendment 2026-12-30

The owner ruled on 2026-12-30, on row O16 of
[0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md](0063-MADR-dashboards-read-directly-from-cssa-telemetry-channels.md),
verbatim: "Drop them (Recommended)". The MADR's "Amendment 2026-12-30"
records the effect. In this plan, struck below rather than deleted:

* The dashboard label leaves Phase L1: no dashboard view file is
  edited, and `TestDashboardReasoningLabel` is not written.
* The MADR's Confirmation search for `thinking_` allows the dashboard
  view files, which the dashboard redesign replaces.
* Every other step, row and test is unchanged.

## Prerequisites

* Owner approves the MADR and this plan.
* No built binary of this module is run on this machine; wizard
  flows are exercised through the prompter seam in tests, never a
  live `llm setup` run here.

## Goal

`mcp-server-magictools llm setup` presents 1) Fast 2) Reasoning
3) Embedding 4) Exit; each selection runs its flow, saves only the
changed keys through the AST store, and returns to the menu.
Config keys are `reasoning_*` with read-time legacy fallback;
`/llm/generate-thinking` keeps working and gains a
`/llm/generate-reasoning` alias.

## Scope

`cmd/mcp-server-magictools/` (new `llm.go`, `config.go`,
`main.go` route~~, dashboard label~~); `internal/config/` (struct,
tags, patch, AST keys, template, legacy fallback);
`internal/llm/`, `internal/provider/` (identifier rename);
docs/guides. No sibling-repository change, no SDK change, no
embedding-flow behavior change.

## Implementation Steps

### Phase L0 — Re-ground and baseline (read-only + tests)

1. Re-verify every MADR citation at HEAD; record drift here.
2. Baseline: `go test -count=1 ./internal/config ./internal/llm ./internal/provider ./cmd/mcp-server-magictools`.

Exit gate: citations hold (or drift recorded), baseline green.

### Phase L1 — Rename thinking→reasoning with legacy fallback

Files:

* `internal/config/config.go`: struct fields `Thinking*` →
  `Reasoning*`, tags `thinking_*` → `reasoning_*`; loader maps a
  present `thinking_*` onto an absent `reasoning_*` (new wins when
  both present); `setNodeValue` writers use the new keys. The six
  legacy names (`thinking_provider`, `thinking_model`,
  `thinking_api_key`, `thinking_api_url`, `thinking_auth_kind`,
  `thinking_vendor_auth_path`) stay recognized for the unknown-key
  scan (row warn): fallback applies, no unknown-key warning, and
  they are omitted from `LatestUnknownKeys`.
* `internal/config/patch.go` / `patch_yaml.go`: `ThinkingTierPatch`
  → `ReasoningTierPatch`, AST keys renamed; dead
  `ThinkingAPIKeyEnv` field removed. When a renamed key is written,
  or `PatchRemove`d (row clear, including "No clears it" at
  `cmd/mcp-server-magictools/config.go:244-262` and OAuth/vendor key
  removal), and its legacy counterpart exists in the AST, remove
  the legacy key in the same transaction. An unrelated save does
  not.
* `internal/config/templates.go`: block renamed, comments updated
  to the reasoning vocabulary (route name in the comment stays
  accurate: both routes documented).
* `internal/llm/pool.go`, `internal/provider/catalog.go`
  (`TierThinking` → `TierReasoning`), `cmd/.../config.go`~~,
  dashboard label~~: identifier rename, behavior unchanged.
  *Amendment 2026-12-30:* no dashboard view file is edited.
* `cmd/.../main.go`: add `POST /llm/generate-reasoning` alias to
  the same handler; old route untouched.
* Tests: `TestReasoningRename_LegacyLoad`, `_NewWins`,
  `_LegacyMigratedOnSave`, `_UnrelatedSaveKeepsLegacy`,
  `_ClearRemovesLegacy` (row clear),
  `_LegacyRecognizedNotUnknown` (row warn),
  `TestReasoningAliasRoute`~~, `TestDashboardReasoningLabel`~~;
  existing tests updated to the new identifiers. *Amendment
  2026-12-30:* `TestDashboardReasoningLabel` is not written.

Verification:

```bash
go test -count=1 ./internal/config ./internal/llm ./internal/provider ./cmd/mcp-server-magictools
go test -race -count=1 ./internal/config
go vet ./...
make lint
git diff --check
```

Exit gate: rename tests green, including rows clear and warn;
legacy fixture keeps comments byte-for-byte outside the renamed
block; both routes serve.

### Phase L2 — `llm setup` command

Files:

* add `cmd/mcp-server-magictools/llm.go`: `llm` parent + `setup`
  subcommand; TTY and YAML-path guards mirroring `configure`;
  menu loop 1/2/3/4; options 1–2 call the renamed tier flows,
  option 3 the embedding flow; after each successful selection
  apply the patch immediately via `config.NewStore(paths).Apply`,
  reload the in-memory config, re-present the menu; wizard
  cancel/error → warning, no save; save failure → error, session
  continues; 4 → return.
* A missing config file is not created. `configure` and
  `llm setup` both refuse with an error telling the user to run
  `init` first (row absent, `TestLLMSetup_AbsentRefusesRunInit`).
  MADR row `absent-file conflict with 0001 ruling A` is decided:
  init-only creation.
* After a successful save, the success line says the running
  gateway keeps the old tier until restart (row restart,
  `TestLLMSetup_RestartRequiredLine`).
* refactor the tier flows minimally so both `configure` (staged)
  and `llm setup` (immediate) drive them: the flows already take a
  `*patch` argument — `llm setup` passes a fresh patch per
  selection and applies it; `configure` keeps accumulating.
* tests (prompter seam, no live wizard):
  `TestLLMSetup_FastSavesAndReturns`,
  `_ReasoningSavesAndReturns`, `_EmbeddingSavesAndReturns`,
  `_ExitNoWrite`, `_CancelNoWrite`, `_SaveFailureKeepsSession`,
  `_RequiresTTY`, `_RejectsJSON`,
  `_PreservesCommentsAndFormatting`,
  `_AbsentRefusesRunInit`, `_RestartRequiredLine`.

Verification:

```bash
go test -count=1 ./cmd/mcp-server-magictools
go test -race -count=1 ./cmd/mcp-server-magictools
go vet ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: every menu state row tested, plus rows absent and
restart; comment-preservation fixture green.

### Phase L3 — Docs, full verification, close-out

* `docs/guides/configuration.md`: reasoning keys, legacy fallback,
  `llm setup` usage; `services-and-transports.md`: alias route row.
* Full suite locally (run-heavy), Windows and Linux via
  run-on-host; `make check-records`, `make markdownlint`.
* Execution record complete; plan status → implemented.

Exit gate: three platforms green; every decided MADR row has its
named test passing.

## Rollback

Revert phase commits in reverse order. A config file already
migrated to `reasoning_*` by a new binary would be unreadable by
the reverted binary's tier (keys ignored) — the rollback note in
the execution record must say so; the fast tier and all other
config are unaffected. No data outside config.yaml is touched.

## Completion Criteria

* `llm setup` menu behaves per the state table; saves are
  per-selection and comment-preserving.
* `reasoning_*` is the written vocabulary; legacy files load and
  migrate only on a renamed write; both HTTP routes serve.
* Full suite and checks green on three platforms.

## Execution record

(Empty until the phases run.)
