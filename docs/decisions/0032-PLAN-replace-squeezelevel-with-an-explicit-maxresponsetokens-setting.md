---
status: implemented
date: 2026-12-09
associated-madr: "0032-MADR-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md"
---

# Implement the explicit `maxResponseTokens` setting, remove `squeezeLevel`, and report unknown config keys

Associated MADR: [0032-MADR-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md](0032-MADR-replace-squeezelevel-with-an-explicit-maxresponsetokens-setting.md)

## Goal

`squeezeLevel` is gone from code, schema, template and docs. `maxResponseTokens`
is an optional integer and the only knob for the inline `json:data` budget:
absent means 5000, `0` means optimisation off, 1–6000 is the budget, and
anything else is rejected. One resolver serves boot and runtime; the value is
settable through `update_config`, saved by `SaveConfiguration`, and documented.
An unknown key in either config source is warned about once and listed in
`self_check`.

## Scope

In:

* `internal/config/config.go`, `internal/config/templates.go`,
  `internal/config/patch.go`, `internal/config/patch_yaml.go`,
  `internal/config/watcher.go`, `internal/config/store.go`;
* `internal/handler/inventory.go` (enum, bounds, description),
  `internal/handler/diagnostic_handlers.go` (runtime patch, `SelfCheck`
  payload), `internal/handler/proxy_handlers.go` (`transformToHybrid`'s zero
  fallback), the response-stage bypass decision for `0`
  (`internal/handler/proxy_postprocess_helpers.go`),
  `internal/client/sync_helpers.go` (`NoOptimize` source);
* config and handler tests, `docs/guides/configuration.md`,
  `docs/guides/mcp-tools.md` (`self_check` field), `docs/README.md`.

Out: the response stage's other rows (0030). No alias, migration or tolerance
code for `squeezeLevel` (owner ruling); a stale `squeezeLevel` is handled only
as an unknown key.

## Grounding Reference

* `internal/config/config.go:288-289`, `:386`, `:390`, `:572-596`, `:619-622`,
  `:693-730`, `:952-982`, `:1064`, `:1075`, `:1087-1102`, `:1143-1147`,
  `:1284-1306`.
* `internal/config/templates.go:62-66`; `patch.go:83`; `patch_yaml.go:29`;
  `watcher.go:199-203`; `store.go:128-129`; `constants.go:12`.
* `internal/handler/inventory.go:271`, `:287`; `diagnostic_handlers.go:284-288`,
  `:333-380` (`SelfCheck`).
* `internal/handler/proxy_handlers.go:434-455`;
  `internal/handler/proxy_postprocess_helpers.go:16-42`;
  `internal/client/sync_helpers.go:130`.
* viper v1.21.0 `viper.go:92`, `:986-990`, `:1041`; mapstructure v2.4.0
  `mapstructure.go:327-339`, `:1601`.

## Prerequisites

* The MADR is `accepted` (2026-12-05; MT-M7, MT-Q0, T7, the default, the cap and
  unknown keys all ruled).
* The owner approves this PLAN. It stays `proposed` until then.

## Phase 1 — remove `squeezeLevel`, add the optional setting (red first)

1. Re-ground every line above at HEAD.
2. On a scratch clone, write T2, T4, T5, T6, T7, T8, T9 and T10 and run them
   against HEAD. Record the red output, including the measured value when the
   key is absent (expected today: 800).
3. Delete every `squeezeLevel` site in T2's list.
4. Make `MaxResponseTokens` a `*int`. Add `ResolveMaxResponseTokens`: nil gives
   5000; 0 gives off; 1–6000 gives the budget; anything else is an error naming
   the key, with the 6000-token / 24,000-byte cap above it. Call it from
   `LoadFromViper` and `UpdateConfigValue`. In the overlay, copy the value when
   present, replacing the `!= 0` test.
5. Off (`0`): set `NoOptimize`; the response stage treats every call as bypass;
   remove the 0-to-1000 fallback in `transformToHybrid`. The same at boot and
   at runtime.
6. `update_config`: enum entry, `minimum: 0`, `maximum: 6000`, description,
   supported-keys message. `SaveConfiguration` writes the key; the runtime patch
   carries it.
7. Template, `update_config` description, `docs/guides/configuration.md` (T10).
8. Plants on a scratch copy; record each one caught.
9. Exit criterion: T2 and T4–T10 green, plants caught.

## Phase 2 — unknown-key warning and `self_check` listing (red first)

Files: `internal/config/config.go` (`LoadFromViper`, the overlay block, a
per-process warned-key set), a new `internal/config/unknown_keys.go` (the
overlay comparison against `ConfigurationBlock`'s JSON names and the
latest-load list), `internal/handler/diagnostic_handlers.go` (`SelfCheck`
payload), config and handler tests, `docs/guides/mcp-tools.md` and
`docs/guides/configuration.md`.

1. On a scratch clone, write T3, U1, U2, U3 and U4 and run them against HEAD;
   record the red output.
2. Viper path: pass a `viper.DecoderConfigOption` that sets
   `DecoderConfig.Metadata`, and read `Metadata.Unused` after `v.Unmarshal`.
3. Overlay: decode the `configuration` object as `map[string]any`, and compare
   its keys case-insensitively with `ConfigurationBlock`'s JSON names. Do not
   scan top-level keys or `mcpServers`.
4. Warn once per key and source per process (`slog.Warn` naming the key and the
   source); store the latest load's list for `self_check`.
5. `SelfCheck`: add `config.unknown_keys` as a list of `{key, source}`.
6. Plants on a scratch copy; record each one caught.
7. Exit criterion: T3 and U1–U4 green, plants caught.

## Phase 3 — suite and gates

1. Config and handler package tests on the session host; the full suite through
   `pick-host` and `run-on-host` (a heavy run).
2. `make check-records`, `make markdownlint`, `gofmt -l`, `golangci-lint` v2.15.0.
3. Exit criterion: no blocker, every decided row tested, plants caught.

## Phase 4 — record `mapstructure` as a direct requirement (added 2026-12-10)

Added by the 2026-12-10 deviation in the execution record. Files: `go.mod`
only. `go.sum` changes only if `go mod tidy` changes it; any other change
stops the phase.

1. Red: `go mod tidy -diff` exits 1, and its diff only moves
   `github.com/go-viper/mapstructure/v2 v2.4.0` from the indirect block to the
   direct block.
2. Run `go mod tidy`. The diff of `go.mod` is that one line moved, with no
   version change. `go.sum` is unchanged, or the phase stops.
3. Green: `go mod tidy -diff` exits 0. `go build ./...` and
   `go test -count=1 ./internal/config` exit 0 on the session host.
4. Plant, on a scratch copy only: put the line back in the indirect block.
   `go mod tidy -diff` exits 1.
5. After the push, CI's tidiness step in the Linux `go` job passes. Read it
   with one bounded `gh run view` call.
6. Exit criterion: the steps above hold; no other `go.mod` or `go.sum` line
   changed.

## Verification

Red and green output per phase; suite exit 0; gates exit 0.

## Rollback

One commit per phase; revert. A reverted build reads `squeezeLevel` again and
reads `maxResponseTokens` as a plain integer, so a saved `0` would fall back to
800 there.

## Completion Criteria

1. T2–T10 and U1–U4 green, each seen red; plants caught.
2. Docs updated; the docs index lists this pair.
3. This PLAN is `implemented` only when every criterion is met.

## Execution Record

### 2026-12-09 — Phase 1

Owner approved execution of this PLAN in the same turn. Phase 2 and Phase 3
were not started. No 0033 file was edited. `Config.MaxResponseTokens` stays
the resolved `int` so `internal/handler/proxy_service.go` did not need a
change. The optional setting is `ConfigurationBlock.MaxResponseTokens *int`.

Re-grounded at HEAD `8f9d476`. The zero-to-1000 fallback is
`transformToHybrid` in `internal/handler/proxy_handlers.go` (the citation
`proxy_handlers.go:435-438` has drifted). The absent-key measurement on that
HEAD was 800.

Scratch red, before any production edit, was:

```text
go test -count=1 -timeout=180s -run '^(TestUpdateConfigRejectsSqueezeLevel|TestMaxResponseTokensDefault|TestAbsentDiffersFromZero|TestMaxResponseTokensBootEqualsRuntime|TestMaxResponseTokensSaved|TestMaxResponseTokensInvalid|TestOptimisationOffSameAtBootAndRuntime|TestMaxResponseTokensAboveCapRejected|TestTemplateDescribesMaxResponseTokens|TestUpdateConfigSchemaHasNoSqueezeLevel|TestUpdateConfigMaxResponseTokens|TestOptimisationOffBypassesEveryResponse|TestMaxResponseTokensBootBudgetReachesHybrid)$' ./internal/config ./internal/handler
```

Exit 1. Absent viper and JSON overlay both resolved to 800.
`squeezeLevel` was still an accepted key and an enum entry. Runtime rejected
`maxResponseTokens` as unsupported. Boot accepted -1, 2.5 and 6001. A token
limit of 0 still inlined `json:data`.

Final package tests on the fixed tree: `go test -count=1 -timeout=180s
./internal/config ./internal/handler` exited 0 (config 2.085s, handler
12.295s). `golangci-lint run -c .golangci.yml ./internal/config
./internal/handler ./internal/client` reported 0 issues.

Plants ran only on a scratch copy, restoring each file after the case:

| Row | Deliberate defect and observed catch |
| :--- | :--- |
| T2 | Put `squeezeLevel` back in the enum; `TestUpdateConfigSchemaHasNoSqueezeLevel` failed |
| T4 | Absent key resolved to 1400; both default subtests failed |
| T5 | Runtime update did not store the budget; boot 1234, runtime 0 |
| T6 | Negative clamped to 0 and non-integers accepted; invalid cases failed |
| T7 | Explicit 0 read as absent; `TestAbsentDiffersFromZero` failed. Restoring the 1000 fallback inlined `json:data`. Removing the response-stage bypass left the call minified |
| T8 | 6001 accepted at boot and runtime |
| T9 | `update_config` case omitted; `TestUpdateConfigMaxResponseTokens` failed |
| T10 | Concurrency sentence restored; `TestTemplateDescribesMaxResponseTokens` failed |

Phase 2 (unknown keys, `self_check`) and Phase 3 (full suite and repo gates)
are not claimed here. This PLAN stays `in-progress`.

### 2026-12-09 — Phase 2

Owner approved Phase 2 in the same turn, including commit and push to `main`.
Phase 3 was not started. No `proxy_service.go` or output-schema file was
edited. `main` already contained the output-schema commit when this phase
started; that commit was left as it stood.

Scratch red, before any production edit, was:

```text
go test -count=1 -timeout=180s -run '^(TestUnknownYAMLKeyWarnedOnce|TestUnknownOverlayKeyWarnedOnce|TestUnknownKeyWarnsOncePerProcess|TestSelfCheckListsUnknownKeys)$' ./internal/config ./internal/handler
```

Exit 1. A `squeezeLevel: 3` load kept the 5000 default and emitted no warning.
An unknown key inside the IDE `configuration` object emitted no warning.
Two loads of the same unknown key emitted no warning. `self_check` had no
`config` object.

Green on the fixed tree: the same command exited 0. `go test -count=1
-timeout=240s ./internal/config ./internal/handler` exited 0 (config 1.629s,
handler 11.426s). `gofmt -l` on the touched Go files was empty.
`golangci-lint` v2.15.0 over `./internal/config` and `./internal/handler`
reported 0 issues. `go.mod` was not changed; mapstructure stays an indirect
requirement.

Viper `Metadata.Unused` is stored as reported (`configuration.squeezelevel`
for a stale `squeezeLevel`). That path is skipped when the file itself is the
JSON overlay, so the same key is not also listed as `config.yaml`. The overlay
comparison keeps the key spelling from the `configuration` object and ignores
top-level keys and `mcpServers`.

Plants ran only on a scratch copy, restoring each file after the case:

| Row | Deliberate defect and observed catch |
| :--- | :--- |
| T3 | `squeezeLevel` read as an alias of 1400; `TestUnknownYAMLKeyWarnedOnce` failed |
| U1 | `Unmarshal` without `Metadata`; the same test saw no warning |
| U2 | Overlay scan skipped; `TestUnknownOverlayKeyWarnedOnce` saw no warning |
| U3 | Warned on every load; two loads produced two warnings |
| U4 | `config.unknown_keys` omitted; `self_check` had no `config` object |

Phase 3 (full suite and repo gates) is not claimed here. This PLAN stays
`in-progress`.

### 2026-12-09 — Phase 3

Owner approved Phase 3 in the same turn, including commit and push to `main`.
No production code was edited. `docs/guides/configuration.md` already stated
the setting, the unknown-key warning, and `config.unknown_keys`; nothing
there was left unfinished. `docs/guides/mcp-tools.md` was not edited.

Session-host package tests:

```text
go test -count=1 -timeout=240s ./internal/config ./internal/handler
```

Exit 0 (config 1.525s, handler 11.595s).

Full suite, pinned to Windows so it did not share a Linux heavy run:

```text
run-on-host --need windows -- sh -c 'CGO_ENABLED=0 go test ./...'
```

Remote status 0, elapsed 52s, queue wait 0s. Every package printed `ok` or
`[no test files]` (`internal/prompt_registry`, `internal/serviceidentity`).
No `FAIL` line.

`make check-records` exited 0. `make markdownlint` exited 0 (94 files, 0
issues). `gofmt -l internal cmd` exited 0 with no files listed.
`golangci-lint` v2.15.0 (`run -c .golangci.yml ./...`) reported 0 issues.
The same binary over `./internal/config`, `./internal/handler`, and
`./internal/client` had already reported 0 issues.

T2–T10 and U1–U4 stayed green under those package tests. Their red runs and
plants stay the Phase 1 and Phase 2 entries; this phase added no plant.
Completion criteria are met. This PLAN is `implemented`.

### 2026-12-10 — Deviation: `go.mod` was left untidy

Evidence: Phase 2 (`1bbd2bf`) made `internal/config/unknown_keys.go:11`
import `github.com/go-viper/mapstructure/v2` directly, and the Phase 2 entry
above says `go.mod` was not changed, so the requirement stayed marked
`// indirect` (`go.mod:77`). CI's tidiness step in the Linux `go` job runs
`go mod tidy` and fails on any diff. It has failed on every push to `main`
since `1bbd2bf`; the last green CI run is `ce12823`. The failing run checked
was the first run with the 0037 race job (`0e80014`). The tidy diff moves
only that one line from the indirect block to the direct block. The
dependency is not new and its version does not change.

Resolution chosen by the owner on 2026-12-10: amend this PLAN with Phase 4,
which records the requirement as direct with `go mod tidy`, and run it as one
pass. The MADR is unchanged: its decision did not depend on how `go.mod` marks
the requirement. This PLAN stays `implemented`; Phase 4's result is appended
below when it runs.

### 2026-12-10 — Phase 4

Owner approved Phase 4 on 2026-12-10. Started at HEAD `791acff`. This PLAN
stays `implemented`. CI: confirmed on run 48649544613 (`324ab59`); see the
CI confirmation below.

Red, before `go mod tidy` wrote the tree:

```text
go mod tidy -diff
```

Exit 1. The diff only moves `github.com/go-viper/mapstructure/v2 v2.4.0`
from the indirect block to the direct block. No version change, and `go.sum`
is absent from the diff:

```text
diff --git a/go.mod b/go.mod
index 59ec7fc..99362b0 100644
--- a/go.mod
+++ b/go.mod
@@ -11,6 +11,7 @@ require (
  github.com/coder/hnsw v0.6.1
  github.com/dgraph-io/badger/v4 v4.9.1
  github.com/fsnotify/fsnotify v1.10.1
+ github.com/go-viper/mapstructure/v2 v2.4.0
  github.com/google/uuid v1.6.0
  github.com/hashicorp/golang-lru/v2 v2.0.7
  github.com/klauspost/compress v1.20.2
@@ -74,7 +75,6 @@ require (
  github.com/go-logr/logr v1.4.4 // indirect
  github.com/go-logr/stdr v1.2.2 // indirect
  github.com/go-ole/go-ole v1.2.6 // indirect
- github.com/go-viper/mapstructure/v2 v2.4.0 // indirect
  github.com/golang/snappy v1.0.0 // indirect
  github.com/google/flatbuffers v25.2.10+incompatible // indirect
  github.com/google/jsonschema-go v0.4.3 // indirect
```

Each requirement line in that diff is indented by one tab in `go.mod`. The
fence uses one space in that column, because record lint rejects a hard tab.

`go mod tidy` exited 0. `git diff -- go.mod go.sum` then showed that same
`go.mod` diff. `go.sum` was unchanged.

Green:

```text
go mod tidy -diff
```

Exit 0. Empty output.

```text
go build ./...
```

Exit 0.

```text
go test -count=1 ./internal/config
```

Exit 0 (`ok github.com/maccavelli/mcp-server-magictools/internal/config 1.792s`).

Plant, on a scratch clone only: the tidied `go.mod` was applied, then
`github.com/go-viper/mapstructure/v2 v2.4.0` was put back in the indirect
block. `go mod tidy -diff` exited 1 and printed the same one-line move. The
clone was deleted afterwards.

CI confirmation (2026-12-10, step 5). Run 48649544613 on `324ab59`, read with
bounded `gh run view` calls. The Linux `go` job passed, including its
"Go mod tidy is clean" step. The `Go race detector (linux/amd64)` job passed.
The Windows job failed only on `TestConfigureEACCESWritesNothing`
(`cmd/mcp-server-magictools/init_test.go:333`, the YAML unmarshal error),
the known row A3 gap owned by WP1a of
[0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md);
no other test failed there. The darwin job was still queued at read time;
Phase 4's exit criterion does not depend on it. Phase 4 is complete.
