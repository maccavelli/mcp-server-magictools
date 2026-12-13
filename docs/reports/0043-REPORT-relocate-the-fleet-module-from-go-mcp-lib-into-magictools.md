---
status: complete
date: 2026-12-11
---

# Relocate the fleet module from go-mcp-lib into MagicTools

## Purpose, scope, and authority

The owner asked for research and discovery on moving the whole `/fleet` nested
package API surface out of the sibling repository `go-mcp-lib` and into this
repository, so that MagicTools owns it and `go-mcp-lib` no longer carries it.
The owner said existing adopters and consumers are not a concern. This report
asks two questions: can it be done, and what does it cost? It looks at both
codebases, measures the surface, and runs the relocation in scratch copies.

This report decides nothing and authorizes nothing. It changes no source,
dependency, tag, or record other than itself and its index rows. Doing the work
needs a MADR and PLAN pair in this repository, and a separate amendment in
`go-mcp-lib`, before either repository changes.

[0036-REPORT-move-fleet-integration-into-magictools.md](0036-REPORT-move-fleet-integration-into-magictools.md)
already covers ownership, product direction, signal semantics, the
`ORCHESTRATOR_ENABLED` opt-in, HFSC, and standardization. This report does not
repeat those findings. It narrows to the mechanical relocation and turns 0036's
"required proof" rows on this topic into executed evidence:

- The exact surface being moved.
- The dependency graph, before and after.
- Build and test results at the new path.
- Every file each repository must change.
- An effort figure by work package.

## Verdict

**The relocation is technically feasible, and the core move is mechanical.**
It was done in a scratch clone of this repository, and its result was verified:

1. Copying `go-mcp-lib/fleet` to `fleet/` here as a nested module
   `github.com/maccavelli/mcp-server-magictools/fleet` needs **8 one-line import
   path rewrites**: one per test file, plus `go.mod` and the legacy fixture's
   `go.mod.txt`. No production `.go` file needs editing. The other changes are
   removing the `replace github.com/maccavelli/go-mcp-lib => ../` directive and
   dropping `closure_test.go`, which asserts the old parent directory.
2. Against the **published** `go-mcp-lib v0.1.0` tag, offline, the relocated
   module tidies, builds, vets, and passes `go mod verify`. It also passes
   **all 37 of its carried-over tests**, including both legacy go-sdk v1.6.1
   recall tests. Its `go.mod` is byte-identical to the original apart from the
   module line and the removed replace.
3. A nested module does not change the MagicTools binary. The root module's
   package list is unchanged (24 packages, none under `fleet/`), and root
   `go mod tidy` is a no-op.

The cost is not in moving the code. It is in five places:

- **Gate and inventory surgery in `go-mcp-lib`.** About 13 files carry
  `fleet`-module wiring, and they are mixed in with an unrelated "fleet" that
  means the dev-host fleet (see go-mcp-lib's side, below).
- **New nested-module coverage here.** `make test`, `make lint`, CI's tidy
  check, and the race job all use the root `./...`, and none of them reaches a
  nested module.
- **A replacement boundary gate.** The compiler does not stop the relocated
  module from importing MagicTools internals (E5).
- **One process-safety classification.** This repository's 0010 guard scans
  the whole tree, nested modules included. It fails on the moved legacy-recall
  test's `exec.Command` until that site is added to its inventory and
  allowlist (E6).
- **Governance.** `go-mcp-lib`'s accepted 0016 FA16 row decided that the fleet
  module lives in `go-mcp-lib`, so the move reverses an owner ruling. This
  repository's dependency rule requires a MADR that names `go-mcp-lib`.

Relocation and **adoption** are separate steps. When MagicTools *imports* any
fleet package, minimum version selection moves the whole binary from go-sdk
v1.6.1 to v1.8.0 (E3). The binary still compiles, but one gateway test then
fails deterministically (E4). Relocation alone does not move the SDK.

The owner's direction of 2026-12-11 settles the packaging and widens the scope.
Read [Owner direction 2026-12-11](#owner-direction-2026-12-11) before the
packaging options, the effort figures, and the decision list.

## Evidence scope and provenance

| Repository | HEAD at inspection | Working tree |
| :--- | :--- | :--- |
| `mcp-server-magictools` | `95927a7` | Staged, unrelated: the 0042 pair and its `docs/README.md` rows |
| `go-mcp-lib` | `53010eb` | Staged, unrelated: its 0020 Go-pin pair and `docs/README.md` |

- Toolchain: go1.27.5 on the macOS session host. The default `GOPROXY`,
  with no `GOPRIVATE`.
- Tags: `go-mcp-lib` has `v0.1.0` and `fleet/v0.1.0`. Both are on origin and
  both resolve to `e63626a`. `git log fleet/v0.1.0..HEAD -- fleet` is empty, so
  the fleet sources at HEAD are the tagged sources.
- Visibility: both repositories are public on GitHub. A public module under
  `github.com/maccavelli/mcp-server-magictools/fleet` resolves through the
  public proxy like the current one.
- Every experiment ran on scratch copies: `git clone` copies of this
  repository and copies of `go-mcp-lib/fleet` in the session scratchpad. E4
  ran in the dev host's own scratch work root, which `run-on-host` created.
  Neither working tree was modified. No MagicTools binary was run, and the live service was not called.
- Go commands ran with `GOWORK=off` and `GOPROXY=off`. Builds and vets used
  `GOFLAGS=-mod=readonly`; tidies used `-mod=mod`. Every dependency came from
  the local module cache. Heavy runs went through `run-heavy` and
  `run-on-host`.

## The surface being moved

### Files and size

`go-mcp-lib/fleet` is a separate Go module: `fleet/go.mod` declares
`github.com/maccavelli/go-mcp-lib/fleet`, `go 1.27.0`, `toolchain go1.27.4`,
`require github.com/maccavelli/go-mcp-lib v0.1.0`, and `replace … => ../`.

| Path | Files | Lines | Role |
| :--- | ---: | ---: | :--- |
| `doc.go`, `closure_test.go` | 2 | 115 | Package root; core-closure and replace assertions |
| `diagnostics/` | 6 | 951 | Bounded redacting log buffer, `get_internal_logs`, base input |
| `orchestrator/` | 2 | 359 | Owned detection, signal DTO, `_meta` injection, middleware |
| `recall/` | 5 + 3 fixtures | 1,615 | Dual-era recall client; legacy go-sdk v1.6.1 fixture as `.txt` |
| `stdio/` | 2 | 205 | Expected-shutdown classification |
| `go.mod`, `go.sum` | 2 | 56 | Module manifest |
| **Total** | **22** | **3,301** | |

Production code is 1,162 lines in 8 files. The four packages do not import
each other.

### Exported API (deterministic inventory)

| Package | Constants | Variables | Functions | Types | Methods |
| :--- | :--- | :--- | :--- | :--- | :--- |
| `diagnostics` | `DefaultMaxBytes`, `DefaultMaxLines`, `DefaultMaxLineBytes`, `TruncatedMarker`, `ToolName`, `DefaultToolLines`, `DefaultToolMaxLines`, `DefaultMaxOutputBytes`, `NoLogs`, `NoLogsForSession` | — | `Redact`, `NewBuffer`, `RegisterTool` | `BaseInput`, `Buffer`, `BufferOptions`, `ToolInput`, `ToolOptions` | `BaseInput.Session`, `Buffer.Write`, `Buffer.String` |
| `orchestrator` | `EnvOwned`, `MetaKey` | — | `Owned`, `Classify`, `Inject`, `Middleware` | `Signal` | — |
| `recall` | `DefaultMinBackoff`, `DefaultMaxBackoff` | `ErrUnavailable`, `ErrClosed`, `ErrRunning`, `ErrNoContent` | `New` | `Args` (alias), `Client`, `Options`, `Record`, `ToolError` | `Client.Run`, `Ready`, `WaitReady`, `Close`, `Call`, `Get`, `List`, `Search`, `Metrics`, `Save`; `ToolError.Error` |
| `stdio` | — | — | `ExpectedShutdown` | — | — |
| **Total** | **14** | **4** | **9** | **11** | **14** |

### Coupling to the go-mcp-lib core

Fleet production code uses **23 distinct core identifiers**, all from the three
public packages `mcp`, `protocol`, and `transport`. It imports no core
`internal/` package.

| Core package | Identifiers used by fleet production code | Used by |
| :--- | :--- | :--- |
| `mcp` | `Server`, `AddTool`, `ToolRegistration`, `ToolRequest`, `Middleware`, `MethodHandler`, `Request`, `ErrCancelled`, `ErrTransport`, `NewClient`, `ClientOptions`, `Client`, `ClientSession` | diagnostics (tool), orchestrator (middleware), recall, stdio |
| `protocol` | `CallToolResult`, `CallToolRequestParams`, `Implementation`, `ContentBlock`, `ContentBlockFromTextContent`, `TextContent`, `Present` | diagnostics, orchestrator, recall |
| `transport` | `HTTPClient`, `HTTPClientOptions`, `ErrInterrupted` | recall |

The tests also use `mcp.NewServer`, `ServerOptions`, `InMemoryTransport`,
`TypedError`, `ErrProtocol`, `protocol.ResultMetaObject`, and `transport.IO`,
all of them public.

Some symbols use no core type in their signature or body:

- `diagnostics`: `Buffer`, `BufferOptions`, `NewBuffer`, `Redact`, and
  `BaseInput`, from `buffer.go`, `redact.go`, and `input.go`;
- `orchestrator`: `Owned`, `EnvOwned`, `MetaKey`, and `Signal`;
- `stdio.ExpectedShutdown`, apart from the `mcp.ErrCancelled` cause.

`recall.Client`'s exported signatures are stdlib too (`[]byte`, `error`,
`*http.Client`, `*slog.Logger`), although its body is a go-mcp-lib client.
Even so, **every package imports `mcp`** (`diagnostics/tool.go`,
`orchestrator.go`, `recall.go`, `stdio.go`), so importing any fleet package
links the go-mcp-lib core. That fact drives E3.

## Experiments and results

All six experiments are reproducible from the steps given here. The scratch
helper copied `go-mcp-lib/fleet`, deleted `closure_test.go`, replaced the
prefix `github.com/maccavelli/go-mcp-lib/fleet` with
`github.com/maccavelli/mcp-server-magictools/fleet` in every `.go`, `.mod`, and
`.txt` file, and removed the unique `replace` anchor and its comment block.
Afterwards it checked that the old prefix survives nowhere.

| # | Experiment | Command (offline) | Result |
| :--- | :--- | :--- | :--- |
| E1 | Rewrite count | helper script | 8 rewrites, one per file: 6 test files, `go.mod`, `testdata/legacyrecall/go.mod.txt`; 0 in production `.go` |
| E2a | Nested module resolves against published core | `go mod tidy` in the nested `fleet/` | Exit 0. `go.mod` unchanged; `go.sum` gains exactly the two `go-mcp-lib v0.1.0` hash lines (previously masked by the local replace) |
| E2b | Builds and verifies | `go build ./...`, `go vet ./...`, `go mod verify` | All exit 0; "all modules verified" |
| E2c | Test suite at the new path | `run-heavy -- go test -count=1 ./...` | Exit 0: diagnostics, orchestrator, recall, and stdio ok. A verbose `./recall` run: 17 PASS, 0 FAIL, 0 SKIP, including `TestLegacyServerCalls` and `TestLegacyServerRestart` |
| E2d | Root module untouched | root `go list ./...`; root `go mod tidy` | 24 packages, 0 under `/fleet/`; tidy leaves `go.mod` and `go.sum` unchanged |
| E3 | Packages in the root module instead (no nested `go.mod`) | `go get github.com/maccavelli/go-mcp-lib@v0.1.0`; `go mod tidy` | **go-sdk upgraded v1.6.1 → v1.8.0**; adds `go-mcp-lib v0.1.0` and indirect `santhosh-tekuri/jsonschema/v6 v6.0.3`. `go vet -tags magictoolstestseam ./...` exits 0 with go-sdk v1.8.0 and mcplib v1.4.1. Plant: an undefined `mcp.` symbol in `internal/handler` made vet fail (exit 1), so vet compiles against the selected SDK |
| E4 | MagicTools suite with go-sdk v1.8.0 selected | `run-on-host --need any -- go test -count=1 -tags magictoolstestseam ./...` | Exit 1: 23 ok, 3 failed; 1 already fails at HEAD, 1 caused by the SDK bump, 1 caused by the fleet tree. See [E4 result](#e4-result) |
| E5 | Import boundaries at the new path | plants in a copy of the relocated module | (a) Importing `go-mcp-lib/internal/validation` fails to compile: "use of internal package … not allowed". (b) After adding `require` and `replace` for the MagicTools root module, importing `mcp-server-magictools/internal/redact` **compiles**, exit 0 |
| E6 | This repository's process-safety guard (record 0010) over the nested module | `go test -tags magictoolstestseam ./internal/testsafety` on the N1 clone | **FAIL, exactly one finding**: rule B, `fleet/recall/legacy_test.go:202`, primitive `test-exec-nonliteral` ("not on the allowlist"). The guard walks the file system (`internal/testsafety/guard.go` `parseTree`, `skipDir`) and does not stop at a nested `go.mod`, so N1 trips it as R does |

What E5 means:

- **(a)** `go-mcp-lib` enforces "fleet imports only public core packages"
  (its 0016 N4) with a script gate, `scripts/library_layout.py`
  `validate_fleet`, because Go's `internal` rule admits fleet → core
  `internal/` while both live under one module prefix. At the new path the Go
  compiler enforces it, so that gate has no successor to port.
- **(b)** The opposite boundary, "the library does not reach into the host",
  is **not** compiler-enforced. That is the same mechanism that lets `gopls`
  import `golang.org/x/tools/internal`. It needs an explicit gate here. This
  confirms 0036's packaging caveat with an experiment.

What E6 means: the move needs a classified entry. The flagged site starts the
test's own go-sdk v1.6.1 fixture, which it built into a temporary directory,
and stops it by closing its stdin. It never signals a process, and
`closure_test.go`, the other process user, is not carried over. Per
[0010-MADR-make-tests-unable-to-signal-real-processes.md](../decisions/0010-MADR-make-tests-unable-to-signal-real-processes.md),
the correct resolution is a dated inventory amendment to 0010 plus one
`internal/testsafety/allowlist.go` entry. Excluding `fleet/` from the walk
would be a workaround that hides future fleet process sites.

### E4 result

E4 ran the whole MagicTools suite on the root-mode clone (E3: fleet packages in
the root module, go-sdk v1.8.0 selected). `run-on-host` picked the Windows dev
host, and the run took 67 s. Result: **exit 1; 23 packages ok, 3 failed**. Each
failure was checked against a baseline: an unmodified clone of HEAD `95927a7`
on go-sdk v1.6.1 with no `fleet/`, on the same Windows host.

| Failing test | v1.8.0 plus fleet | Baseline HEAD (v1.6.1) | Cause |
| :--- | :--- | :--- | :--- |
| `internal/client` `TestPingSuccessResetsBackoff` ("PingLatency not recorded on success") | FAIL | **FAIL** | Already fails on Windows at HEAD. Not caused by the move or the SDK |
| `internal/handler` `TestCacheHitDoesNotMutateCachedEntry` ("cached entry carries Meta key `io.modelcontextprotocol/serverInfo` that post-processing adds") | FAIL | pass | **The go-sdk v1.8.0 bump.** Deterministic: on the macOS session host it failed 3 of 3 runs with v1.8.0 selected and passed 3 of 3 on the baseline (a `-v` run confirmed `--- PASS`) |
| `internal/testsafety` `TestModuleSafety/B_primitives_are_allowlisted` | FAIL | pass | **The `fleet/` tree's presence** (E6); independent of the SDK |

The fleet packages themselves passed on Windows in E4 (diagnostics,
orchestrator, recall, and stdio all ok). E2c passed them on darwin.

The handler failure is the first concrete behaviour difference from the SDK
move. v1.8.0 attaches a `serverInfo` `_meta` member to downstream results, and
the gateway's post-processing then treats that member as one it added itself.
That cost belongs to adoption (WP4), not relocation. Under N1 the root module
stays on v1.6.1 and the handler test is unaffected.

## Packaging options

| Option | What it is | Effect on the MagicTools binary | Dependency on go-mcp-lib | Assessment |
| :--- | :--- | :--- | :--- | :--- |
| **N1 — nested module, as-is** | `fleet/go.mod` = `github.com/maccavelli/mcp-server-magictools/fleet`, requiring core `v0.1.0` | None until the root imports it (E2d) | Kept: public core API only | **Recommended.** Proven by E1–E2. Smallest change and keeps independent library versioning |
| R — root packages | `fleet/` with no `go.mod`, inside the application module | Immediate go-sdk v1.6.1 → v1.8.0 and a new direct `go-mcp-lib` requirement (E3) | Kept, and pulled into the application module now | Not recommended. It couples library releases to application releases and forces the SDK move before any adoption decision |
| N2 — nested module, rebased on go-sdk | Same path as N1; core types replaced by go-sdk types | None until imported | **Removed** | Feasible, but it is a rewrite of three of four packages, not a move. See below |

N2 is the only option that takes the fleet out of `go-mcp-lib`'s *dependency*
graph as well as its repository. Its cost is concrete:

- `stdio`: replace `mcp.ErrCancelled` in the cause list. About 5 lines; the
  remaining causes are stdlib.
- `orchestrator`: retype `Classify`, `Inject`, and `Middleware` to go-sdk's
  `CallToolResult` (whose `Meta` is a map, not `protocol.ResultMetaObject`) and
  go-sdk's middleware shape. About 60 lines plus test rework.
- `diagnostics`: retype `RegisterTool` to go-sdk `*mcp.Server`. About 40 lines.
- `recall`: rebuild on the go-sdk client. That loses go-mcp-lib behaviour the
  tests assert:
  - exact `structuredContent` bytes (0016 FA25; `TestExtractKeepsDataBytes`);
  - `ClientSession.Probe` era-agnostic liveness (`lostSession`);
  - the `transport.ErrInterrupted` classification;
  - the dual-era connect, which on go-sdk needs v1.8.0 (`Connect` probes
    `server/discover` then falls back).

  About 300 to 500 lines plus test rework, with behaviour changes that need
  their own rows.

N2 is a design change, not a relocation. If the owner wants it, it should be its
own decision after N1 lands, not folded into the move.

## go-mcp-lib's side: removal inventory

### The term "fleet" is overloaded there

`go-mcp-lib`'s CI/CD tooling also uses "fleet" for the **dev-host fleet** that
runs its queued gates. Those references must **not** change:

- `tools/cicd-profile.json`: `roles.*.route = "fleet"`, the top-level `fleet`
  adapter object, and obligation `fleet.lifecycle`.
- `tools/acceptance-inventory.json`: the two `owner` entries
  `TestCI07FleetLifecycle` and `TestLC11FleetRunners`.
- `scripts/cicd_runtime.py`, `preflight.py`, `make_tasks.py` (host routing
  text), `cicd_cell.py`, and the `qualify_*` and `probe_*` scripts.
- `.github/workflows/verify.yml:5`, `.markdownlint-cli2.jsonc`, and the
  `"fleet"` search query in `internal/contracttest/consumers/recall_test.go:380`.

### Fleet-module references that must change

| File | Sites | Change |
| :--- | :--- | :--- |
| `fleet/` (whole tree) | 22 files, 3,301 lines | Delete after the MagicTools copy lands |
| `scripts/library_layout.py` | `MODULE_FILES` (16), `FLEET` (17), `PUBLIC` comment (18–21), the inventory message (51), the core-imports-fleet check (78–79), `validate_fleet` (95–111) | Two-module inventory. Keep the core-imports-fleet rule only if a guard against a reintroduced path is wanted. Delete `validate_fleet` |
| `scripts/gate_common.py` | `MODULES` (16–18), `TEST_TIMEOUTS` and `RACE_TIMEOUTS` (28–29), the `check_fleet` parameter (236, 265–267) and its call (287) | Drop the `fleet` key and the fleet check |
| `scripts/prepare.py` | `REVIEWED_REPLACEMENTS` (126–128) | Empty mapping. Every replace becomes a failure again |
| `scripts/test_library_layout.py` | fixture (23–25), cases (42, 66–71), `test_core_fleet_import_edge`, `test_fleet_public_imports_only`, `test_fleet_internal_import_live` (121–174) | Remove fleet cases; keep a two-module plant |
| `scripts/test_make_tasks.py` | module lists (43–45, 102, 111, 126), coverage floor plant (143–145), `TestFleetModuleSelection` (266–340) | Two-module expectations; delete the fleet selection and replacement tests |
| `scripts/test_cicd_contract.py` | 178, 451, 553–556, 717, 779, 847 | Two-module fixtures; keep `TestLC11FleetRunners` (dev hosts) |
| `scripts/test_gate.py` | 400 (`fleet/recall/testdata/legacyrecall` in the known nested-fixture list) | Remove the path |
| `tools/cicd-profile.json` | `modules.fleet`; `extensions.test-timeout` and `race-timeout` `fleet` keys; obligations `modules.independent` and `modules.dependencies` (`inputs`, `acceptance`, `control`) | Two modules; re-point acceptance and control to surviving tests |
| `tools/test-inventory.json` | `modules.fleet`: 39 required tests | Delete the block. 37 tests move to MagicTools; the 2 closure tests are replaced |
| `docs/architecture.md` | 5, 25, 39, 58–61, 162 | Two-module layout; point to the new path |
| `docs/guides/migrate-from-mcplib.md` | 4–5, 16–23 | Fleet names become `github.com/maccavelli/mcp-server-magictools/fleet/...` |
| `docs/guides/runtime-import-migration.md` | 10, 21–22 | Same |
| `CHANGELOG.md` | 11; new Unreleased entry | Record the removal and the new module path |
| `docs/decisions/0016-MADR-…` and its PLAN | FA16, Phase 4 | Dated amendment: FA16 option A superseded. FA17 ("wherever FA16 lands") stands |

That is 13 tracked files edited, the `fleet/` tree deleted, and one record pair
amended. The edits are subtractive. The risk is in the self-tests:
`go-mcp-lib`'s gates assert their own inventories (`TestLC14CoverageEquivalence`
"missing nested module plant", the `modules.independent` obligation), so the
profile, the inventory, and the tests must change in one commit, or the gate
fails on its own drift.

### What stays published

- **Tag `fleet/v0.1.0` stays.** Published module versions are immutable in the
  proxy and checksum database. Deleting the directory does not break a consumer
  pinned to it. Deleting the tag would be destructive and is not needed.
- Optional: before deleting, publish a final `fleet/v0.1.1` whose `go.mod`
  carries `// Deprecated: moved to github.com/maccavelli/mcp-server-magictools/fleet`.
  `go get` and `go list -m -u` then tell remaining importers where the module
  went. This costs one tag in `go-mcp-lib`. The owner excluded consumers, so
  this is courtesy, not a requirement.
- One known importer exists locally: `mcp-server-duckduckgo` (7 Go files and
  `go.mod`). It keeps building on `fleet/v0.1.0`. Listed for completeness only.

## MagicTools' side: landing inventory (option N1)

| Item | Detail |
| :--- | :--- |
| New tree | `fleet/`: 21 files carried over (22 minus `closure_test.go`), with the 8 rewrites from E1 |
| New boundary test | Replaces `TestCoreClosureExcludesFleet` and `TestFleetModuleRequiresRoot`. It should assert: (1) `fleet/go.mod` requires `github.com/maccavelli/go-mcp-lib` at a tagged version with **no** `replace`; (2) the fleet module's `go list -deps -test` closure has no `github.com/maccavelli/mcp-server-magictools` package outside `/fleet` (E5b proves this needs a test); (3) the root module does not require the fleet module until an adoption record says so. Each assertion needs a planted failure seen first |
| `go.sum` | `fleet/go.sum` gains the two `go-mcp-lib v0.1.0` lines (E2a); root unchanged |
| Process-safety guard | One allowlist entry for `fleet/recall/legacy_test.go` (`test-exec-nonliteral`, count 1) and a dated inventory amendment to the 0010 MADR (E6). Without both, the root `go test ./...` fails `TestModuleSafety` as soon as `fleet/` exists |
| `Makefile` | `test`, `race`, `fmt`, `vet`, and `lint` run `./...` in the root module only, so add fleet targets or loop over modules |
| `.github/workflows/ci.yml` | The `go` job's tidy check, `go test ./...`, the three-GOOS `make lint`, and the `race` job all run at the root. Each needs the nested module too. The release trigger `tags: "v*"` and `if: startsWith(github.ref, 'refs/tags/v')` do not match `fleet/v*`, so fleet tags do not publish binaries |
| `.golangci.yml` | Usable as-is from `fleet/` (`golangci-lint run -c ../.golangci.yml ./...`) |
| Go pin | Fleet declares `go 1.27.0`, `toolchain go1.27.4`. The repository pin is `go 1.27.4`, moving to 1.27.5 under the proposed 0042. Keep `go 1.27.0` as the library floor (0016 FA18) and decide whether its toolchain line follows 0042 |
| Version string | `Makefile:25` uses `git describe --tags --always --dirty`. Once a `fleet/v*` tag is the nearest tag, local builds would report `fleet/v0.1.0-N-g…`. Release builds are safe: CI passes `VERSION=$TAG` after checking `^v[0-9]+\.[0-9]+\.[0-9]+$`. Fix: `--match 'v[0-9]*'` |
| First tag | A new path starts its own version line. `fleet/v0.1.0` in this repository is free. Tagging and pushing need an explicit owner ask |
| Records | A MADR and PLAN pair here naming the new dependency on `github.com/maccavelli/go-mcp-lib` (CLAUDE.md "Dependencies"); `docs/architecture.md` (new module); `docs/README.md` rows |
| Record reconciliation | [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](../decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md) U10 (STD-HOME) decided to propose the shared vocabulary package "under go-mcp-lib". If fleet lives here, the natural home becomes this module, and U10 needs an amendment, not a silent change |

`get_internal_logs` will exist twice in this repository's source:
`fleet/diagnostics.ToolName` and the host's own registration in
`internal/handler/diagnostic_handlers.go`. They are on different servers, so
nothing conflicts at relocation time. 0036 already flags the name collision for
the command-surface design.

## Adoption by MagicTools (separate step, not part of relocation)

Moving the module does not make MagicTools use it. Adoption is where most of the
behaviour risk sits, and it should be its own pair.

### Fit of each fleet symbol to the current host

| Fleet symbol | Usable by MagicTools today, as written | Reason |
| :--- | :--- | :--- |
| `diagnostics.Buffer`, `NewBuffer`, `Redact`, `BaseInput` | Yes, but importing links the core (E3) | Stdlib signatures; the package imports `mcp` for `RegisterTool` |
| `diagnostics.RegisterTool` | **No** | Takes go-mcp-lib `*mcp.Server`; the host registers on go-sdk `*mcp.Server` (`internal/handler/handlers.go`) |
| `orchestrator.Owned`, `EnvOwned`, `MetaKey`, `Signal` | Yes | Stdlib |
| `orchestrator.Classify`, `Inject` | **No** | Typed on `protocol.CallToolResult`; the host holds go-sdk results |
| `orchestrator.Middleware` | **No** | go-mcp-lib server middleware; the host is a go-sdk server |
| `stdio.ExpectedShutdown` | Yes | `errors.Is` only; replaces `mcplib.NewStdioPipeline`'s shutdown use at `cmd/mcp-server-magictools/main.go:474` only partly, since the pipeline itself has no fleet counterpart |
| `recall.Client` | Yes, alongside the go-sdk server | Its public API is stdlib (`[]byte`, `error`, `*http.Client`, `*slog.Logger`); it runs its own go-mcp-lib client |

### Recall API gap

MagicTools calls 14 distinct `mcplib.RecallClient` methods in production code:

| Group | Methods |
| :--- | :--- |
| Lifecycle | `Start`, `Close`, `RecallEnabled` |
| Generic calls | `CallDatabaseTool`, `CallDatabaseToolE` |
| Saves | `SaveToRecall` (`io_helpers.go`), `SaveToRecallWithNamespace` |
| Domain queries | `GetSession`, `SearchStandards`, `ListSessionsByFilter`, `ListStandardsCategories`, `CheckApprovalExists`, `AggregateSessionFromRecall`, `GetOperationalProfile` |

`fleet/recall.Client` maps the first three groups directly (`Run`, `Close`,
`Ready`, `Call`, `Save`). The seven domain queries have no counterpart. They
belong in a host adapter over `Client.Call`, not in the public client (0036
F12). A seam already exists: `internal/intelligence.RecallMiner` is an
interface, so the hydrator needs no change beyond its adapter. The concrete
type `*mcplib.RecallClient` appears in `main.go:75,389,1683`,
`internal/handler/handlers.go:45`, and `internal/handler/io_helpers.go:171`.

### SDK consequence

Whatever the packaging, the first root import of any fleet package selects
go-sdk v1.8.0 for the whole binary. E3 shows that compiles. E4 shows one
deterministic regression: `TestCacheHitDoesNotMutateCachedEntry`, where v1.8.0
adds a `serverInfo` `_meta` member that the cache-ownership check rejects.
Behavioural differences E4 cannot see:

- go-sdk v1.8.0's `Client.Connect` probes `server/discover` before falling
  back to `initialize`. That is a startup-latency question for each legacy
  downstream.
- `mcplib` v1.4.1's runtime behaviour under v1.8.0.

Both belong to the adoption record's qualification, not to relocation.

## Effort

The counts are deterministic, taken from the inventories above. The durations
are estimates, not measurements, and assume this repository's record gates and
one reviewer pass per phase.

| Work package | Repository | Deterministic size | Indicative effort |
| :--- | :--- | :--- | :--- |
| WP0 Records | both | MADR and PLAN here (relocation and the `go-mcp-lib` dependency); 0016 FA16 amendment and PLAN phase in `go-mcp-lib`; 0033 U10 and 0010 inventory amendments here | 0.5 day |
| WP1 Land N1 | MagicTools | 21 files copied, 8 one-line rewrites, 1 new boundary test with 3 planted failures, 1 testsafety allowlist entry, `Makefile` targets, 4 CI steps plus the race job, a `git describe` match fix, architecture and index docs | 1 day |
| WP2 Publish | MagicTools | 1 tag, `fleet/v0.1.0`, after WP1 CI is green; an external consumer build with no replace and no workspace | 0.25 day |
| WP3 Remove | go-mcp-lib | Delete `fleet/` (22 files); 13 files edited per the inventory; optional `fleet/v0.1.1` deprecation tag first; full `make gate` and preflight rerun | 1 to 1.5 days |
| **Relocation total (WP0–WP3)** | | **MagicTools: about 31 files (21 of them the carried-over tree, plus boundary test, allowlist, `Makefile`, `ci.yml`, architecture, index, and 4 records). go-mcp-lib: 37 to 38 files (22 of them deletions, 13 edits, the 0016 pair, and possibly the index). No production Go logic changed** | **About 3 to 3.5 days** |
| WP4 Adopt (optional, separate pair) | MagicTools | go-sdk v1.6.1 → v1.8.0, with 1 known failing test (`TestCacheHitDoesNotMutateCachedEntry`, E4); recall adapter for 14 methods; signal reader for `_meta`; diagnostics registration decision; mcplib residue (`StringValue`, `IsOptionalTelemetryField`, `NewStdioPipeline`, `io_test.go`) | Larger and behaviour-bearing; size it once 0036's open decisions are taken |
| WP5 N2 rebase (optional) | MagicTools | `stdio` about 5 lines, `diagnostics` about 40, `orchestrator` about 60, `recall` about 300 to 500, plus test rework and new behaviour rows | Several days; a separate decision |

**Order.** WP1 and WP2 come before WP3. Otherwise there is a window in which no
current module exists at either path. The old tag keeps that window harmless
for pinned consumers, but the new path should exist first.

## Decisions the MADR must take

1. Packaging: N1, R, or N2. The recommendation is N1; this report has evidence
   only for N1 and R.
2. Whether the `go-mcp-lib` FA16 reversal is recorded there before the copy
   lands here, or in lockstep. Recommended: amend FA16 first, so neither
   repository's records contradict the tree.
3. The first version at the new path (`fleet/v0.1.0` recommended) and whether
   `go-mcp-lib` publishes a deprecation `fleet/v0.1.1`.
4. Whether relocation includes adoption (WP4). Recommended: no. Relocation
   should be a no-op for the binary, which E2d proves is achievable.
5. Where the 0033 U10 shared-vocabulary package goes now.
6. The fleet module's `toolchain` line versus the 0042 pin.

## Owner direction 2026-12-11

After reading the first draft, the owner stated the direction (paraphrased; the
second message corrected "MFSC" to HFSC):

- the relocated `/fleet` will be adopted by the owner's other MCP servers to
  support orchestrator-mode features;
- MagicTools will replace `mcplib` with `go-mcp-lib` and adopt the fleet
  extension surface in place of `mcplib`;
- `/fleet` will also house the CSSA and HFSC transport redesign and refactor
  scoped in
  [0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md](0038-REPORT-redesign-cssa-as-the-fleet-telemetry-engine.md)
  and
  [0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md](0039-REPORT-redesign-hfsc-as-the-fleet-large-data-backplane.md).

This section records what that direction changes in the findings above. It
decides nothing. Where it differs from an earlier section, this section
governs.

### D1 — Packaging: N1 is required

Sub-servers will import the fleet module, so the choice is no longer a
preference:

- **R is excluded.** Under R, each sub-server would require the MagicTools
  *application* module. Its module graph has 166 modules (27 direct, 139
  indirect, from `go list -m all`), and minimum version selection would impose
  MagicTools' minimum versions, go-sdk among them, on every sub-server. Its
  `replace github.com/coder/hnsw … => ./internal/forks/hnsw` (`go.mod:131`)
  applies only in the main module, so importers would not get it. That `replace`
  exists at HEAD `95927a7`, but
  [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](../decisions/0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
  (proposed) folds the fork into the main module and removes it (S5, S29–S31).
  Once that runs, this reason lapses. The module graph and minimum-version
  reasons still exclude R.
- **N2 is excluded.** The direction is go-mcp-lib, not go-sdk. Fleet keeps its
  dependency on the go-mcp-lib core's public API.
- **N1, an independently versioned nested module, is the only remaining
  option.** E1, E2a–E2d and E5a already cover it.

### D2 — Adoption is now in the program, as a runtime migration

WP4 is no longer optional, and it is bigger than an SDK bump. Replacing `mcplib`
with go-mcp-lib means moving MagicTools' MCP runtime from go-sdk to
go-mcp-lib's owned API:

| Measure | Count | Source |
| :--- | ---: | :--- |
| Files importing go-sdk | 92 | `rg -l` over Go sources, excluding `internal/forks` |
| of which production | 38 | 37 import `go-sdk/mcp`, 3 import `go-sdk/jsonrpc` (overlapping) |
| of which tests | 54 | |
| Distinct `mcplib.RecallClient` methods called | 14 | Recall API gap, above |
| Other `mcplib` symbols in production | 5 | `NewLogBuffer`, `RegisterDiagnosticTool`, `NewStdioPipeline`, `IsOptionalTelemetryField`, `StringValue` |
| `mcplib` test-only imports | 1 file | `internal/util/io_test.go` (deprecated I/O helpers) |
| Non-Go `mcplib` dependency | 1 | `.github/workflows/ci.yml:410`, the reusable `publish-selfupdate-release.yml` pinned to the mcplib v1.4.1 commit |

Once MagicTools runs on go-mcp-lib, the "No" rows of the symbol-fit table above
become usable as written. These are `diagnostics.RegisterTool`,
`orchestrator.Classify`, `Inject` and `Middleware`. The host would register its
own `get_internal_logs` through `fleet/diagnostics` rather than duplicating it.

go-mcp-lib's accepted records already cover the host-side gaps listed in its
0015 report. Each needs MagicTools-side work:

| Gap | go-mcp-lib position | MagicTools consequence |
| :--- | :--- | :--- |
| Raw proxy tools (FA02) | Settled: `AddTool[jsontext.Value, …]` suffices; `TestConsumerRawToolLossless` | Port the proxy and loopback registrations |
| Child-process transport (FA09, FA22) | `transport.Command(*exec.Cmd, *Limits)` exists | The custom `DecoderTransport` goes (FA10). Restart policy stays in the host |
| Liveness (FA15) | `ClientSession.Probe` exists; public `Ping` removed | Rewrite the health monitor and keepalive. This interacts with the proposed [0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md](../decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md) |
| Log notifications (FA13, FA14) | No log-notification handler, by owner ruling | **The HFSC receive path cannot survive the migration.** See D3 |
| `_meta` on forwarded results | The core owns `_meta` (FA17 signal key) | E4's `serverInfo` failure shows the gateway's cache-ownership rule must be re-specified for owned-runtime results |

### D3 — CSSA and HFSC in fleet, and the order of work

0038 and 0039 already proposed `fleet/` as their home, with
runtime-independent engines and MCP adapters at the edge. The direction
confirms that. Three ordering constraints follow:

- **HFSC must land before, or together with, the runtime migration.**
  Today's receive path depends on go-sdk logging notifications. go-mcp-lib
  drops those on purpose (FA14), and `mcp/binary_delivery_test.go` asserts the
  logging API is absent. If the migration ran first, HFSC would stop working.
- **0039's `adapters/sdkmcp/` becomes temporary at most.** It exists only for
  "while runtimes differ". Under this direction, either drop it or time-box it
  to the period before MagicTools' migration. Only `adapters/ownedmcp/`
  remains in the end state.
- **Extraction from the host is copying, never importing.** CSSA and HFSC
  code now sits in MagicTools `internal/` packages: `internal/hfsc`,
  `internal/util/hfsc`, `internal/telemetry`, `internal/ipc`, and
  `internal/redact` among the candidates. E5b showed the compiler would let
  fleet import them, so the fleet boundary test in WP1 becomes load-bearing
  before any CSSA or HFSC code moves.

### D4 — A new go-mcp-lib core tag is a prerequisite

Fleet requires core `v0.1.0`. Since that tag, `go-mcp-lib` has 12 commits
(`git log v0.1.0..HEAD`); 22 files under `mcp/`, `protocol/`, `transport/` and
`codec/` changed, 8,419 insertions. They include:

- `ImageResult` and `ResourceLinkResult` (`2773211`), the helpers that 0016's
  binary-delivery amendment and 0039's `ownedmcp` adapter depend on;
- legacy-interop fixes: the GET stream reopen, HTTP stream failures scoped to
  their call, the legacy cancel notice, and legacy `ping` with absent params
  (`53010eb`).

The HFSC owned adapter and MagicTools' migration need a new core tag (v0.1.1
or v0.2.0) and a fleet bump to it. Requiring an untagged pseudo-version would
contradict 0016's "consumers pin exact versions".

### D5 — A public, multi-consumer library has extra obligations

- **Cross-GOOS.** CSSA and HFSC plan Unix-domain sockets and Windows named
  pipes. That makes the fleet module platform-specific, so its tests need
  native Windows, darwin and Linux runs. Today's CI runs fleet-free root tests
  and a three-GOOS lint only.
- **API churn.** CSSA and HFSC will grow the module well past today's 3,301
  lines while sub-servers pin it. Pre-1.0 semver with a changelog, per
  go-mcp-lib's own practice, keeps minor-version breaks honest.
- **Licence.** go-mcp-lib has no LICENSE file; this repository is Apache-2.0.
  Moving the fleet sources here puts them under Apache-2.0. It is the owner's
  own code, but the MADR should record the decision. Before WP2, verify that
  the published `fleet/` module zip carries the licence, either from the
  repository root or from a copy in `fleet/`.
- **Consumer order.** Sub-servers move from `mcplib` to go-mcp-lib core plus
  `mcp-server-magictools/fleet`, each under its own record in its own
  repository. `mcp-server-duckduckgo` only changes its import path. The others
  still need their `mcplib` migration.

### D6 — Revised sequence and effort

| Stage | Content | Depends on | Size |
| :--- | :--- | :--- | :--- |
| S1 Relocate | WP0–WP3 as above; no change to the binary | — | Unchanged: about 3 to 3.5 days |
| S2 Core tag | New go-mcp-lib tag; fleet requires it | go-mcp-lib release gate | Owned by go-mcp-lib; one fleet `go.mod` bump |
| S3 CSSA and HFSC engines in fleet | Per 0038 and 0039, runtime-independent cores plus `ownedmcp` adapters | S1; S2 for the adapters | Set by the 0038 and 0039 decisions; not estimable here |
| S4 MagicTools runtime migration | go-sdk → go-mcp-lib (38 + 54 files); fleet adoption; `mcplib` removal including `ci.yml:410`; HFSC receive path cut over | S2, S3 (HFSC) | The largest stage; size it in its own PLAN from the D2 counts |
| S5 Sub-server adoption | One record pair per repository | S1 (tag), S3 for CSSA and HFSC features | Per repository |

### D7 — Revised decision list

The list in "Decisions the MADR must take" changes as follows:

1. Packaging: **settled by D1.** N1 is the only viable option.
2. The FA16 amendment in `go-mcp-lib` before the copy lands: **unchanged.**
3. The first fleet version: **unchanged.** Also decide the release policy for a
   public multi-consumer module (D5).
4. Adoption: **reversed.** It is in the program. Keep relocation (S1) and the
   runtime migration (S4) as separate record pairs, so that S1 stays a no-op
   for the binary.
5. The 0033 U10 vocabulary home: **settled toward fleet** by the direction.
   0033 still needs its amendment.
6. The toolchain line: **unchanged.**
7. **New:** whether S3 (HFSC at least) must finish before S4 starts, or the
   two land in lockstep. D3 rules out migrating first.
8. **New:** the fate of 0039's `adapters/sdkmcp` (D3).
9. **New:** the Apache-2.0 relicensing of the moved sources (D5).
10. **New:** request the go-mcp-lib core tag (S2) from its owning session. This
    repository does not edit `go-mcp-lib`.

## Validation record and handoff

Commands and outcomes (scratch copies only):

| Check | Outcome |
| :--- | :--- |
| Helper relocation, nested and root modes | 8 rewrites each; old prefix absent afterwards |
| E2a–E2d (`tidy`, `build`, `vet`, `mod verify`, `test`, root `list` and `tidy`) | All exit 0; root unchanged |
| E2c, `run-heavy` | Exit 0; 4 packages ok; elapsed 4 s after queueing |
| E3 `go get` and `tidy`, root mode | go-sdk v1.6.1 → v1.8.0 recorded |
| E3 vet under `run-heavy` | Exit 0 in 7 s; plant caught (exit 1, `undefined: mcp.PlantedSymbolThatDoesNotExist`) |
| E4 suite on a picked dev host (Windows) | Exit 1 in 67 s; 23 ok, 3 failed: 1 pre-existing, 1 caused by the SDK, 1 caused by the fleet tree |
| E4 baseline: HEAD, same host, the 3 packages | Exit 1: only `TestPingSuccessResetsBackoff` fails |
| E4 cache-hit test, repeated on the session host | v1.8.0: 3 of 3 FAIL; v1.6.1: 3 of 3 pass |
| E5 plants | (a) exit 1, internal import refused; (b) exit 0, host-internal import compiles |
| E6 `./internal/testsafety` on the N1 clone | Exit 1; one rule-B finding at `fleet/recall/legacy_test.go:202` |
| `python3 scripts/check_records.py --next` | `0043`, before authoring |
| D1 module graph, `go list -m all` at HEAD | 166 modules: 27 direct, 139 indirect |
| D2 go-sdk importers | 92 files: 38 production, 54 tests |
| D4 `git log v0.1.0..HEAD` in `go-mcp-lib`; `git diff --stat` over `mcp`, `protocol`, `transport`, `codec` | 12 commits; 22 files, 8,419 insertions |
| D2 FA02 | `TestConsumerRawToolLossless` in `go-mcp-lib/mcp/consumer_server_test.go`; its 0016 PLAN records "no new function is needed" |
| D5 licence files | This repository: Apache-2.0 `LICENSE`; `go-mcp-lib`: none at the root |

Not done: no remote module download from the proxy (only cached `v0.1.0`), no
external-consumer build of a tag at the new path (none exists), no `go-mcp-lib`
gate run with the fleet module removed, no MagicTools binary run, no live
service call.

The report and its two `docs/README.md` rows are this request's only edits.
Nothing was staged or committed. The staged 0042 changes in this repository
were left as found.
