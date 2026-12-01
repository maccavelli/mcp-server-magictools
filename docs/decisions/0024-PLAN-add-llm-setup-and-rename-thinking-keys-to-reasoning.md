---
status: proposed
date: 2026-11-29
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
* Phase L0 re-grounds every cited line before the first mutation.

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
`main.go` route, dashboard label); `internal/config/` (struct,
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
  both present); `setNodeValue` writers use the new keys.
* `internal/config/patch.go` / `patch_yaml.go`: `ThinkingTierPatch`
  → `ReasoningTierPatch`, AST keys renamed; dead
  `ThinkingAPIKeyEnv` field removed. When a renamed key is written
  and its legacy counterpart exists in the AST, remove the legacy
  key in the same transaction; never otherwise.
* `internal/config/templates.go`: block renamed, comments updated
  to the reasoning vocabulary (route name in the comment stays
  accurate: both routes documented).
* `internal/llm/pool.go`, `internal/provider/catalog.go`
  (`TierThinking` → `TierReasoning`), `cmd/.../config.go`,
  dashboard label: identifier rename, behavior unchanged.
* `cmd/.../main.go`: add `POST /llm/generate-reasoning` alias to
  the same handler; old route untouched.
* Tests: `TestReasoningRename_LegacyLoad`, `_NewWins`,
  `_LegacyMigratedOnSave`, `_UnrelatedSaveKeepsLegacy`,
  `TestReasoningAliasRoute`, `TestDashboardReasoningLabel`;
  existing tests updated to the new identifiers.

Verification:

```bash
go test -count=1 ./internal/config ./internal/llm ./internal/provider ./cmd/mcp-server-magictools
go test -race -count=1 ./internal/config
go vet ./...
make lint
git diff --check
```

Exit gate: rename tests green; legacy fixture keeps comments
byte-for-byte outside the renamed block; both routes serve.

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
* refactor the tier flows minimally so both `configure` (staged)
  and `llm setup` (immediate) drive them: the flows already take a
  `*patch` argument — `llm setup` passes a fresh patch per
  selection and applies it; `configure` keeps accumulating.
* tests (prompter seam, no live wizard):
  `TestLLMSetup_FastSavesAndReturns`,
  `_ReasoningSavesAndReturns`, `_EmbeddingSavesAndReturns`,
  `_ExitNoWrite`, `_CancelNoWrite`, `_SaveFailureKeepsSession`,
  `_RequiresTTY`, `_RejectsJSON`,
  `_PreservesCommentsAndFormatting`.

Verification:

```bash
go test -count=1 ./cmd/mcp-server-magictools
go test -race -count=1 ./cmd/mcp-server-magictools
go vet ./cmd/mcp-server-magictools
make lint
git diff --check
```

Exit gate: every menu state row tested; comment-preservation
fixture green.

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
