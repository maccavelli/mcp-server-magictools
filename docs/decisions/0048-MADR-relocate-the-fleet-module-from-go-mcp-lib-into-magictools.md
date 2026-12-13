---
status: proposed
date: 2026-12-13
decision-makers: repository owner
consulted: "0043-REPORT (experiments E1-E6, packaging N1, removal and landing inventories, owner direction 2026-12-11); 0036-REPORT (feasibility); 0044-MADR rows P11, P12 and L8 and section 15; 0046-MADR section 14 and row Q27; 0047-MADR; 0045-MADR and PLAN (ci.yml and Makefile as rewritten at 2f795ed); 0042-MADR rows S2, S5, S18, S19, S29 and S35 and scripts/go_pin_check.py; 0010-MADR and internal/testsafety; 0033-MADR row U10; go-mcp-lib fleet/, scripts/gate_common.py, scripts/library_layout.py and docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md at 8df5892; this repository at 7196cf1; a read-only migration assessment of 2026-12-13 (session scratch, not committed); the owner rulings of 2026-12-13 quoted in Context"
informed: "mcp-server-duckduckgo, the one known importer of github.com/maccavelli/go-mcp-lib/fleet; the go-mcp-lib stream, which removes its copy under its own record after fleet/v0.2.0 exists; the HFSC (0044) and CSSA (0046) records, whose first prerequisite this is"
---

# Relocate the fleet module from go-mcp-lib into MagicTools as a nested module

## Context and Problem Statement

`go-mcp-lib` carries a nested Go module, `github.com/maccavelli/go-mcp-lib/fleet`, with four helper packages
(`diagnostics`, `orchestrator`, `recall`, `stdio`). go-mcp-lib's
`docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md` row FA16 put it there. The owner has since
directed that MagicTools own it:

* 2026-12-10, recorded in
  [0036-REPORT-move-fleet-integration-into-magictools.md](../reports/0036-REPORT-move-fleet-integration-into-magictools.md):
  move that `/fleet` into `mcp-server-magictools/fleet`, then expand it.
* 2026-12-11, recorded in
  [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
  "Owner direction 2026-12-11": the other MCP servers adopt the relocated `/fleet`; MagicTools replaces mcplib with
  go-mcp-lib; `/fleet` houses CSSA and HFSC.
* 2026-12-13, recorded as row P11 of
  [0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md)
  and row Q27 of
  [0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md):
  "the /fleet extensions need to be migrated to mcp-server-magictools before having work done in it". 0043 records only
  the 2026-12-11 direction (0044 follow-up 4); this record carries the 2026-12-13 one.

**Owner rulings, 2026-12-13**, quoted:

* On go-mcp-lib's paused state: "Resume it for this move only (Recommended)". go-mcp-lib's pause is lifted for this
  move only: its FA16 amendment, and its removal phase after the move. Nothing else there.
* On order: "Amend go-mcp-lib's record first (Recommended)". go-mcp-lib 0016's FA16 is superseded in its own commit, in
  go-mcp-lib, before any MagicTools code lands. That amendment is drafted separately; this record cites it as an entry
  gate (row E1).
* On the first version: "Start at v0.2.0". The moved module starts at `fleet/v0.2.0` under its MagicTools import path.
* On go-sdk: "hell no, we will not be removing mcp go-sdk from go-mcp-lib, it will continue to exist to provide the sdk
  with enhanced and expanded functionality and optimizations. removing the go-sdk from go-mcp-lib should never, ever
  have been in scope. infact, mcp-server-magictools will migrate from mcplib to go-mcp-lib to support its mcp protocol
  functionality as part of its own refactoring, and mcp-server-magictools will not import the go-sdk directly, rather,
  leverage go-mcp-lib."

The go-sdk statement corrects a premise in 0044 (rows P12 and L8, section 2) and 0046 (section 14). Both are amended,
dated, in the same change as this record. It does not change the move: the fleet module already requires go-sdk
v1.8.0 only as `// indirect`, through go-mcp-lib, and imports no go-sdk package itself.

**Scope.** This record decides the move only: stage S1 of 0043 ("Owner direction 2026-12-11", D6), work packages WP0
to WP2 in this repository. MagicTools' runtime migration from mcplib to go-mcp-lib (0043 S4) is a separate, later
record; 0043 D7 item 4 keeps the two apart so that S1 changes nothing in the binary. go-mcp-lib's removal of its copy
(WP3) is go-mcp-lib's work, under its own record, after `fleet/v0.2.0` exists.

### Grounding facts

Read at MagicTools `7196cf1` (2 commits ahead of origin: `2f795ed`, the 0045 build, and `7196cf1`, the 0043 to 0047
records) and go-mcp-lib `8df5892` (in sync with origin). The tree held the owner's uncommitted 0040 pair and unstaged
`docs/README.md` rows. 0043's evidence was taken at MagicTools `95927a7` and go-mcp-lib `53010eb`; where it has drifted
the PLAN's Phase 0 re-grounds it.

| Fact | Now | 0043 said |
| :--- | :--- | :--- |
| go-mcp-lib `fleet/go.mod` | `go 1.27.5`, no `toolchain` line (`:3`); `require github.com/maccavelli/go-mcp-lib v0.1.0` (`:5`); `go-sdk v1.8.0 // indirect` (`:9`); `replace … => ../` (`:24`) | `go 1.27.0`, `toolchain go1.27.4` (`:110`, `:328`) |
| Fleet sources since `fleet/v0.1.0` | `git diff --stat fleet/v0.1.0 HEAD -- fleet`: `fleet/go.mod` only (the 0020 Go pin); every `.go` file is the tagged source | "the fleet sources at HEAD are the tagged sources" (`:91-92`), true then |
| go-mcp-lib core since `v0.1.0` | 16 commits (`git rev-list --count v0.1.0..HEAD`) | 12 commits (D4, `:520`) |
| Fleet tree | 22 tracked files: `doc.go`, `closure_test.go`, `go.mod`, `go.sum`, 6 in `diagnostics/`, 2 in `orchestrator/`, 5 plus 3 fixtures in `recall/`, 2 in `stdio/` | same (`:113-121`) |
| Fleet tests | 40 `func Test…`: closure 2, diagnostics 12, orchestrator 6, recall 18 (with `TestMain`), stdio 2; 37 tests and `TestMain` move | same (`:179`, 37 carried) |
| The process site | `fleet/recall/legacy_test.go:202`, `exec.Command(legacyBinary(t), args...)` | same (E6) |
| mcplib's reusable publish workflow | `.github/workflows/ci.yml:452` | `ci.yml:410` (D2) |
| Root-only CI steps | `go` job: gofmt `:63` (`cmd internal` only), tidy `:70-81`, vet `:84`, test `:87`, three-GOOS `make lint` `:93-96`; `race` job `make race` `:217`; `go-native` job (0045) build, vet, test `:245-252`; `smoke` job (0045) `:267-305` | the `go` job and `race` only (`:326`) |
| `Makefile` | `test` `:61`, `race` `:64`, `fmt` `:67`, `vet` `:70`, `lint` `:78` run `./...` at the root only; `GIT_VERSION` `:25` is `git describe --tags --always --dirty` with no `--match` | same lines (`:325`, `:329`) |
| setup-go steps in CI | 4 (`go`, `race`, `go-native`, `release`), the count 0042 row S2 decided and `go_pin_check.py` `ci-go-source` pins (`EXPECTED_SETUP_GO_STEPS = 4`) | not covered |
| `scripts/go_pin_check.py` default mode | `one-go-mod` fails on any `go.mod` but the root's (`:152-154`, 0042 S35); `stray-version` fails on `go 1.27.0` in the fixture `go.mod.txt` (`:201-213`) | not covered: the script came with 0042 |
| `internal/testsafety` walk | descends into every directory except `dist`, `vendor`, `node_modules`, `testdata` and `internal/forks` (`guard.go:231-242`), so it parses `fleet/` | same (E6) |
| hnsw `replace` in the root `go.mod` | gone (0042 folded the fork) | present (D1) |
| Licence | MagicTools: Apache-2.0 `LICENSE` at the root; go-mcp-lib: none | same (D5) |
| Importers of the old path | mcp-server-duckduckgo only: `go.mod:11-12` and 7 Go files | same (`:314-315`) |

## Decision Drivers

* **The owner's order.** The move precedes any work in `/fleet` (P11, Q27), and go-mcp-lib's record is amended first.
* **No change to the binary.** S1 must leave the root module's `go.mod`, `go.sum` and package list unchanged (0043
  E2d), so that the move ships nothing and qualifies nothing.
* **Independent versioning.** Sub-servers will import the module, so it cannot impose MagicTools' module graph on them
  (0043 D1).
* **Every gate that runs on the root runs on the module.** A nested module is invisible to `./...`; 0045 added two more
  root-only jobs.
* **A boundary the compiler does not enforce.** Fleet can import MagicTools internals once it requires the root module
  (0043 E5b), and HFSC and CSSA code will be copied out of `internal/` (0043 D3).
* **No silent changes to other records.** 0010, 0033 and 0042 assert facts the move makes false.
* **Least work in a paused repository.** go-mcp-lib does only the FA16 amendment and its removal phase.

## Considered Options

* **N1** — a nested, separately versioned module `github.com/maccavelli/mcp-server-magictools/fleet` in `fleet/`,
  requiring go-mcp-lib core at a released tag (0043 "Packaging options").
* **R** — `fleet/` as ordinary packages of the MagicTools application module.
* **N2** — N1's path, with the packages rebased from go-mcp-lib onto go-sdk.

## Decision Outcome

Chosen option: "**N1**", because it is the only option the owner's 2026-12-11 direction leaves (0043 D1: R imposes
MagicTools' 166-module graph and minimum versions on every sub-server and raises the root's go-sdk at once (E3); N2
replaces go-mcp-lib with go-sdk, against the direction and against the owner's go-sdk statement), and because E1 to
E2d prove it mechanical and a no-op for the binary.

### 1. Module, path and versions

* Module path `github.com/maccavelli/mcp-server-magictools/fleet`, directory `fleet/` (row M1).
* First tag `fleet/v0.2.0`, by owner ruling; no `fleet/v0.1.x` exists at the new path (row M2). The version continues
  go-mcp-lib's `fleet/v0.1.0` line and marks the path break. Pre-1.0 semver: a minor version may break; a
  `fleet/CHANGELOG.md` records each tag, starting with v0.2.0 ("moved from `github.com/maccavelli/go-mcp-lib/fleet`
  v0.1.0; no API change").
* `fleet/go.mod` requires `github.com/maccavelli/go-mcp-lib v0.1.0`, the published tag, with no `replace` (row M3).
  The bump to a newer core tag is 0043 S2, under its own record. This is the dependency the "Dependencies" rule of
  `CLAUDE.md` requires a record to name: go-mcp-lib core v0.1.0, and through it, as `// indirect` only, the set
  `fleet/go.mod:8-18` lists today (go-sdk v1.8.0, jsonschema-go v0.4.3, santhosh-tekuri/jsonschema/v6 v6.0.3,
  segmentio asm and encoding, uritemplate/v3, x/oauth2, x/sync, x/sys, x/text, x/time). `go mod tidy` in `fleet/`
  decides the final indirect lines and adds the two go-mcp-lib `v0.1.0` lines to `fleet/go.sum` (E2a); any other
  module or version change needs an amendment.
* `go 1.27.5`, no `toolchain` line: as go-mcp-lib's `fleet/go.mod:3` already declares, and equal to the root pin under
  [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
  (row M4). This settles 0043 D7 item 6.
* The root module does not require the fleet module (row M5). The record that decides S4 adds that requirement and
  amends boundary case B3 (0044 row L8).
* Licence: open (row M6).

### 2. What moves and what does not

**Moves** (row C1): the 21 tracked files other than `closure_test.go`, byte for byte, except:

* the 8 one-line module-path rewrites of E1 (6 test files, `go.mod`, `recall/testdata/legacyrecall/go.mod.txt`), from
  `github.com/maccavelli/go-mcp-lib/fleet` to `github.com/maccavelli/mcp-server-magictools/fleet`;
* `fleet/go.mod`: the `replace` line and its three-line comment removed; `go mod tidy` run (row M3);
* `fleet/doc.go`: the comment "(0016 FA16 option A)" now cites this record (comment only; row C3).

No production logic changes (row C4). Production code stays 1,162 lines in 8 files.

**Replaced** (row C2): `closure_test.go`'s two tests (`TestCoreClosureExcludesFleet`, `TestFleetModuleRequiresRoot`)
assert go-mcp-lib's parent directory. Boundary cases B1 to B3 (section 3) take their place.

**Stays in go-mcp-lib** (row C5), removed there by its own record: its gate wiring for the fleet module
(`scripts/gate_common.py:18,28-29,236,265-267,287`; `scripts/library_layout.py` `validate_fleet`; `scripts/prepare.py`
`REVIEWED_REPLACEMENTS`; `tools/test-inventory.json` `modules.fleet`; `tools/cicd-profile.json` `modules.fleet`; the
self-tests that assert them), its docs and changelog, and its tag `fleet/v0.1.0`, which stays published. Nothing of it
is ported: `validate_fleet`'s rule "fleet imports only public core packages" is enforced by the compiler at the new
path (E5a), and the inventory's 37 fleet tests run here through the `Makefile` and CI (section 4). go-mcp-lib's other
"fleet", the dev-host fleet, is not this module and is untouched.

**Not in this record:** any root import of a fleet package (S4); go-sdk, mcplib or go-mcp-lib changes in the root
module; HFSC, CSSA, the shared `fleet/internal` packages, or the version 2 orchestrator signal (0044, 0046); the 0033
vocabulary package's code (section 5); `get_internal_logs` existing twice in source, as `fleet/diagnostics.ToolName`
and the host's own registration, which conflict on no server and are S4's to reconcile (row C8).

**The legacy recall fixture** (row C7, open). `fleet/recall/testdata/legacyrecall/` is a go-sdk v1.6.1 MCP server held
as `.txt` files (`main.go.txt`, `go.mod.txt` requiring `go-sdk v1.6.1`, `go.sum.txt`). `legacy_test.go` builds it into
a temporary directory and runs it as a legacy sub-server, so that `recall`'s dual-era client is proven against a real
old-era server (`TestLegacyServerCalls`, `TestLegacyServerRestart`). It is not a package of either module, and no
MagicTools package imports it. It is still a file in this repository that names go-sdk, after the owner's statement
that MagicTools "will not import the go-sdk directly", so it goes to the owner.

### 3. The boundary check

`scripts/fleet_boundary_check.py` (Python 3 standard library; `subprocess` with argument lists; `GOWORK=off`,
`GOFLAGS=-mod=readonly`) prints `ok <case>` or `FAIL <case>: <why>` per case and goes on. It runs in the `go` job and by
path. Its cases:

| Case | Asserts | Replaces |
| :--- | :--- | :--- |
| `module-path` | `fleet/go.mod`'s `module` line is `github.com/maccavelli/mcp-server-magictools/fleet` (0044 row P11 cites this check) | — |
| `requires-core-tag` (B1) | `fleet/go.mod` requires `github.com/maccavelli/go-mcp-lib` at a released `vMAJOR.MINOR.PATCH`, never a pseudo-version or pre-release | `TestFleetModuleRequiresRoot` |
| `no-replace` (B1) | `fleet/go.mod` has no `replace` directive | `TestFleetModuleRequiresRoot` |
| `no-host-import` (B2) | `go list -deps -test ./...` in `fleet/` succeeds and lists no package under `github.com/maccavelli/mcp-server-magictools/` outside `github.com/maccavelli/mcp-server-magictools/fleet` | new (E5b) |
| `root-not-requiring-fleet` (B3) | the root `go.mod` does not name the fleet module, and the root's `go list -deps ./...` lists no fleet package; amended by the S4 record (0044 L8) | `TestCoreClosureExcludesFleet` |
| `no-old-path` | no file under `fleet/` contains `github.com/maccavelli/go-mcp-lib/fleet` or `FA16 option A` | — |
| `makefile-modules` | the `test`, `race`, `fmt`, `vet` and `lint` recipes each run in `fleet/` as well as the root | — |
| `describe-match` | `GIT_VERSION` in the `Makefile` passes `--match 'v[0-9]*'` to `git describe` | — |

Fleet importing go-mcp-lib's `internal/` packages needs no case: the compiler refuses it at the new path (E5a; row
B4). `scripts/fleet_boundary_check_test.py` drives each case over temporary trees; each case's planted failure is in
`scripts/plants/0048-fleet-move.json`, in the format `scripts/plant.py` reads.

### 4. Gate wiring in MagicTools

Fleet steps go into the existing jobs, so the setup-go count stays 4 and 0042 row S2 holds (row G9). No loop is added
to a recipe or a step: each target gains one explicit `fleet/` line, and each step a `working-directory: fleet` twin.

| Root-only gate (0043 landing inventory; 0045) | Fleet coverage | Row |
| :--- | :--- | :--- |
| `go` job, gofmt (`gofmt -l cmd internal`) | `gofmt -l cmd internal fleet` | G1 |
| `go` job, tidy check (root `go.mod`, `go.sum`) | a second step in `fleet/` over `fleet/go.mod` and `fleet/go.sum` | G2 |
| `go` job, vet and cgo-free test | `go vet ./...` and `CGO_ENABLED=0 go test ./...` in `fleet/` | G3 |
| `go` job, three-GOOS `make lint` | the `Makefile` `lint` target's second line: `golangci-lint run -c ../.golangci.yml ./...` in `fleet/`, under each GOOS | G4 |
| `race` job, `make race` | the `race` target's second line, `go test -race -count=1 ./...` in `fleet/` | G5 |
| `go-native` job (0045), build, vet, test on darwin/arm64 and windows/amd64 | the same three in `fleet/` on both runners (0043 D5: the module becomes platform-specific with HFSC and CSSA) | G6 |
| `smoke` job (0045), the nine configure smokes on the release asset of each OS | the `smoke` job stays as it is: it smokes the binary, and S1 puts no fleet code in the binary (B3). The library's own smoke is `scripts/fleet_consumer_smoke.py`: a temporary module outside the tree imports all four fleet packages, with `replace` to the checkout's `fleet/` and `GOWORK=off`, and runs `go build` and `go vet`. It runs in the `go` job (Linux) and the `go-native` job (macOS, Windows). Its `--version` mode drops the `replace` and resolves a published tag through the proxy (Phase 3) | G7 |
| `release`, `installer-check`, `publish` | none: they read the binary's assets. A `fleet/v*` tag matches neither `on.push.tags` (`v*`) nor `publish`'s `startsWith(github.ref, 'refs/tags/v')`, so it starts no CI run and publishes nothing; the tag is placed only on a commit whose `main` run is green (row P1) | G8 |
| `Makefile` `fmt`, `vet`, `test` | a second line each in `fleet/` | G4, G5 (`makefile-modules`) |
| `Makefile:25` `git describe --tags --always --dirty` | `--match 'v[0-9]*'`, so a nearer `fleet/v*` tag never becomes the local version string | G10 |
| `scripts/ci_contract_check.py` (0045 C8) | new cases `fleet-gofmt`, `fleet-tidy`, `fleet-vet-test`, `fleet-native`, `fleet-consumer-smoke`, `fleet-boundary-step` and `tags-v-only`, so a later edit cannot drop fleet coverage | G11 |
| `.golangci.yml` | used as-is from `fleet/` (0043); Phase 0 counts its findings on the moved code under each GOOS, and any finding is a deviation put to the owner, never a code or config change inside this record | G12 |
| `internal/testsafety` (0010) | one allowlist entry: `fleet/recall/legacy_test.go`, primitive `test-exec-nonliteral`, count 1, with the reason "starts the test's own fixture, built into a temporary directory, and stops it by closing its stdin; never signals" | G13 |
| `scripts/go_pin_check.py` (0042) | `one-go-mod` allows exactly `fleet/go.mod` besides the root's; `go-line` and `no-toolchain` read `fleet/go.mod` as well as the root's; `stray-version` allows the fixture line `go 1.27.0` in `fleet/recall/testdata/legacyrecall/go.mod.txt` by exact text (as 0042 S18 allows history lines). The script stays out of CI (0042 S24) | G14 |

The boundary check and its test run as one step in the `go` job, after "Workflow contract". No MagicTools binary runs
anywhere outside the hosted CI runners (`CLAUDE.md`); the only binary the fleet tests start is the legacy fixture,
which they build themselves (row G15).

### 5. Amendments to other records

Each is a dated note appended to the record, landing in the same change as the code it describes; no historical text
is rewritten.

* [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md),
  "The inventory, verified" (row R1): one new site, `fleet/recall/legacy_test.go:202` (at the move), classified as an
  own-child start that never signals; the guard keeps walking `fleet/` (excluding it would hide future fleet process
  sites, 0043 E6).
* [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md),
  "Owner rulings, 2026-12-05" (row R2): U10 (STD-HOME) chose "a package under go-mcp-lib", in "the module FA16 already
  made the home of fleet helpers". With FA16 superseded and the module here, the proposed `fleet/presentation` package's
  home becomes `github.com/maccavelli/mcp-server-magictools/fleet/presentation`. "Propose … to its owning session" lapses:
  this repository owns the module, and the package is built under its own later record. The proposal's contents, and
  U9 and U11, are unchanged. This follows the 2026-12-11 direction (0043 D7 item 5).
* [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
  (row R3): S5, S29 and S35's "no `go.mod` but the root's" becomes "no `go.mod` but the root's and `fleet/go.mod`"; S1's
  `go-line` and `no-toolchain` cover `fleet/go.mod`; S18 gains the fixture's exact line. S2's four setup-go steps are
  unchanged.
* 0044 and 0046 (row R4): the go-sdk premise, amended in this change (More Information).

### 6. Entry gates

No file outside `docs/` changes until all four hold (rows E1 to E4):

1. **go-mcp-lib 0016's amendment is committed** in go-mcp-lib: FA16 (option A, "nested module
   `github.com/maccavelli/go-mcp-lib/fleet`") superseded by a dated amendment naming this record, in its own commit,
   before any MagicTools code (owner ruling "Amend go-mcp-lib's record first (Recommended)").
2. **MagicTools 0045 is pushed and CI is green on `main`.** `2f795ed` rewrote `ci.yml` and the `Makefile`, the files
   section 4 edits; building on the pushed, green 0045 keeps the two changes from colliding.
3. **This MADR is `accepted` and its PLAN approved**, and the owner says `proceed`, `execute the plan` or `do phase N`.
4. **go-mcp-lib is touched only by its own records.** The pause is lifted for this move only ("Resume it for this move
   only (Recommended)"); this record's PLAN edits nothing in go-mcp-lib.

### 7. Publishing and the consumer notice

* `fleet/v0.2.0` is tagged on the commit that carries the move, only after that commit's `main` CI run is green; the
  tag and its push need the owner's explicit ask (row P1).
* After the push, `scripts/fleet_consumer_smoke.py --version fleet/v0.2.0` builds the external consumer with no
  `replace` and no workspace, through the public proxy (row P2), and the module zip's contents are read for the licence
  (row P3, by M6's ruling).
* **Consumer notice** (row P4). mcp-server-duckduckgo imports `github.com/maccavelli/go-mcp-lib/fleet v0.1.0` in
  `go.mod:11-12` and 7 Go files (`cmd/mcp-server-duckduckgo/serve.go`, `serve_test.go`,
  `internal/handler/search/format_contract_test.go`, `internal/handler/system/tools.go`, `tools_test.go`,
  `internal/mcpserver/server.go`, `internal/util/mcp_helpers.go`). Once `fleet/v0.2.0` resolves, the notice goes to the
  coordinator's follow-ups for that repository: the module moved to `github.com/maccavelli/mcp-server-magictools/fleet`,
  first version v0.2.0 with no API change; the import path changes in those files under duckduckgo's own record; until
  then `fleet/v0.1.0` at the old path stays resolvable from the proxy and nothing breaks. This repository edits nothing
  in duckduckgo.
* Whether go-mcp-lib also publishes a deprecation tag at the old path is open (row P5).

### 8. Follow-on order

1. go-mcp-lib: 0016's FA16 amendment (entry gate E1).
2. This record: the move, then `fleet/v0.2.0`.
3. go-mcp-lib: its removal phase (0043 WP3; a PLAN phase of its 0016 pair, same topic), only after `fleet/v0.2.0`
   resolves through the proxy, so that a current module exists at one path at every moment (0043 "Order"). It deletes
   go-mcp-lib's `fleet/`, its gate wiring and its inventory in one commit, and keeps the `fleet/v0.1.0` tag.
4. duckduckgo's import-path change, under its own record, whenever that repository is next worked (row P4).
5. Then 0044 phase PS and 0046 step 1 (they need S1 only), 0043 S2 (a new core tag, go-mcp-lib's own record), and the
   S4 record.

### State table

Every decided row names its test or check. The PLAN sees each fail on a planted defect, in a scratch copy, before it
counts. An open row keeps this record `proposed`.

| ID | Condition | Outcome | Test or check |
| :--- | :--- | :--- | :--- |
| M1 | Packaging | decided (0043 D1; owner direction 2026-12-11) — N1, nested module `github.com/maccavelli/mcp-server-magictools/fleet` in `fleet/` | `module-path`; plant: go-mcp-lib's module path restored |
| M2 | First version at the new path | decided (owner ruling, 2026-12-13: "Start at v0.2.0") — `fleet/v0.2.0`; no `fleet/v0.1.x` at the new path; `fleet/CHANGELOG.md` opens with v0.2.0 | Phase 3: `git tag --list 'fleet/*'` lists only `fleet/v0.2.0`; `fleet_consumer_smoke.py --version fleet/v0.2.0` ok |
| M3 | The fleet module's core requirement | decided — go-mcp-lib `v0.1.0`, a released tag, no `replace`; indirect set as listed in section 1, final lines from `go mod tidy` | `requires-core-tag`, `no-replace`; plants: a pseudo-version, the `replace` restored; the fleet tidy step (G2) |
| M4 | The fleet module's `go` line | decided — `go 1.27.5`, no `toolchain` line | `go_pin_check.py` `go-line`, `no-toolchain` over `fleet/go.mod` (G14); plants: `go 1.27.0`, a `toolchain` line |
| M5 | The root module during S1 | decided — root `go.mod`, `go.sum` and package list unchanged; no root import of fleet | `root-not-requiring-fleet`; plant: a `require` of the fleet module in a scratch root `go.mod`; Phase 2 `git diff --exit-code -- go.mod go.sum` exit 0 |
| M6 | Licence of the moved sources (0043 D5, D7 item 9) | **open** — (a) *Recommended:* Apache-2.0 from the repository's root `LICENSE`, which Go's module zip for a subdirectory module carries when the subdirectory has none; Phase 3 reads the zip to confirm. Cost: one zip read; if the zip lacks it, a deviation adds `fleet/LICENSE`. (b) A copy of the root `LICENSE` in `fleet/` as well. Cost: two copies kept equal by hand; certain in the zip. (c) Another licence for the library. Cost: a second licence in one repository, and a decision outside this record's evidence | after the ruling: Phase 3 zip read (P3) |
| C1 | The moved tree | decided — 21 files; 8 module-path rewrites (E1); old prefix absent | `no-old-path`; plant: one old import restored in a test file; Phase 2: `git ls-files fleet` lists the 21 moved files and `fleet/CHANGELOG.md`, nothing else |
| C2 | `closure_test.go` | decided — not carried; B1 to B3 replace its two tests | the B1 to B3 plants below |
| C3 | Comments that cite FA16 | decided — `fleet/doc.go`'s comment and `fleet/go.mod`'s `replace` comment rewritten or removed; comment only | `no-old-path` (`FA16 option A`); plant: the old comment restored; `gofmt -l fleet` empty |
| C4 | Production logic | decided — unchanged | Phase 2: `git diff --no-index --stat` between a scratch copy of go-mcp-lib's `fleet/` at the Phase 0 head and `fleet/` lists only the files of C1 and C3 and `go.sum`; reviewed line by line |
| C5 | go-mcp-lib's gate wiring, inventory, docs and tag | decided — none moves; removed by go-mcp-lib's own record; the tag stays | Phase 0 E5a plant (an `internal/` import refused by the compiler) recorded; `git ls-files` shows no go-mcp-lib script copied |
| C7 | The legacy recall fixture, a go-sdk v1.6.1 server in `testdata` | **open** — (a) *Recommended:* keep it as moved: test data built into a temporary directory, not a package of either module, outside 0044's direct-import gate, which counts packages only. Cost: a file in this repository names go-sdk v1.6.1, and the CI module cache downloads it. (b) Replace it with a go-mcp-lib server emulating the legacy era. Cost: about two tests rewritten, and the proof against a real old-era server is lost. (c) Drop the two legacy tests and the fixture. Cost: `recall`'s dual-era claim goes unproven, and E6's allowlist entry is not needed | after the ruling: (a) `TestLegacyServerCalls`, `TestLegacyServerRestart` pass in `fleet/`; (b) or (c) need an amendment naming the change |
| C8 | `get_internal_logs` in two places in source | out of scope — different servers, no conflict at S1; S4 reconciles it (0043) | — |
| B1 | Fleet requires the core by `replace` or an untagged version | decided — the check fails | `requires-core-tag`, `no-replace` (plants under M3) |
| B2 | A fleet package imports a MagicTools package outside `/fleet` | decided — the check fails, whether `go list` errors (no requirement) or lists the package (E5b's require and replace) | `no-host-import`; plant: E5b, a scratch `require`, `replace` and import of `internal/redact` |
| B3 | The root requires the fleet module | decided — the check fails until the S4 record amends the case (0044 L8) | `root-not-requiring-fleet` (plant under M5) |
| B4 | Fleet imports a go-mcp-lib `internal/` package | decided — refused by the compiler at the new path; no case | Phase 0 rerun of E5a: compile error "use of internal package … not allowed" |
| G1 | gofmt in CI | decided — `gofmt -l cmd internal fleet` | `ci_contract_check.py` `fleet-gofmt`; plant: `fleet` dropped from the step |
| G2 | Tidy check in CI | decided — a second step in `fleet/` | `fleet-tidy`; plant: the step removed |
| G3 | Vet and test in the `go` job | decided — both run in `fleet/`, cgo-free | `fleet-vet-test`; plant: the test step's `working-directory` removed |
| G4 | Lint under three GOOS | decided — the `lint` target's second line, reached by the existing three `make lint` calls | `makefile-modules`; plant: the `lint` target's fleet line removed; Phase 2 `make lint` exit 0 under linux, windows and darwin |
| G5 | Race | decided — the `race` target's second line | `makefile-modules`; plant: the `race` target's fleet line removed; Phase 2 race run through `run-on-host --race` exit 0 |
| G6 | `go-native` on macOS and Windows | decided — build, vet and test in `fleet/` on both runners | `fleet-native`; plant: the fleet test step removed from `go-native`; Phase 3 CI green on both legs |
| G7 | The `smoke` job | decided — unchanged for the binary (B3); the library's smoke is the consumer build in the `go` and `go-native` jobs | `fleet-consumer-smoke`; `fleet_consumer_smoke.py` case `consumer-build`; plants: a fleet package dropped from the consumer's imports (the case asserts all four), a broken `replace` target |
| G8 | `release`, `installer-check`, `publish`, and a `fleet/v*` tag | decided — unchanged; a fleet tag starts no run and publishes nothing | `tags-v-only` (`on.push.tags` is exactly `v*`); existing `publish-tag-only`; plant: `fleet/v*` added to the tags list |
| G9 | setup-go steps | decided — still 4; 0042 S2 unchanged | `go_pin_check.py` `ci-go-source` ok; plant: a fifth setup-go step for fleet |
| G10 | The local version string with a nearer `fleet/v*` tag | decided — `git describe --tags --match 'v[0-9]*' --always --dirty` | `describe-match`; plant: `--match` removed; Phase 1 scratch repository with `v1.0.0` then a later `fleet/v0.2.0` prints `v1.0.0-1-g…` |
| G11 | A later workflow edit dropping fleet coverage | decided — the contract check fails | each `fleet-*` case's plant above |
| G12 | Root lint config over the moved code | decided — used as-is; a finding stops the phase as a deviation | Phase 0: `golangci-lint run -c ../.golangci.yml ./...` in the scratch move, under each GOOS, 0 findings |
| G13 | The process-safety guard over `fleet/` | decided — one allowlist entry with 0010's amendment; the walk keeps `fleet/` | `TestModuleSafety`; plant: the entry removed gives exactly one finding at `fleet/recall/legacy_test.go:202` (E6) |
| G14 | `go_pin_check.py` default mode with a second `go.mod` and the fixture line | decided — `one-go-mod` allows exactly `fleet/go.mod`; `go-line`, `no-toolchain` read both; `stray-version` allows the fixture line by exact text | the script's tests; plants: a third `go.mod` (`one-go-mod` FAIL), the fixture line changed to `go 1.27.4` (`stray-version` FAIL); Phase 0 sees both FAIL on the scratch move before the amendment |
| G15 | A built binary | decided — no MagicTools binary runs outside hosted CI; fleet tests start only the fixture they built | `TestModuleSafety`; the PLAN's prerequisites |
| R1 | 0010's inventory | decided — dated note, section 5 | `make check-records`; the note names the site and E6 |
| R2 | 0033 U10's home | decided (owner direction 2026-12-11; 0043 D7 item 5) — dated note, section 5 | `make check-records`; the note quotes U10 and names the new path |
| R3 | 0042's one-`go.mod` rows | decided — dated note, section 5 | `make check-records`; G14's tests |
| R4 | 0044 P12, L8, section 2 and 0046 section 14 state that S4 removes go-sdk from the binary | decided (owner statement, 2026-12-13, quoted in Context) — amended in this change: no direct go-sdk imports in MagicTools; go-sdk arrives through go-mcp-lib, which keeps it permanently | the amendments' text; `make check-records`, `make markdownlint` |
| E1 | go-mcp-lib 0016 FA16 | decided (owner ruling, 2026-12-13: "Amend go-mcp-lib's record first (Recommended)") — superseded in go-mcp-lib's own commit before Phase 1 | Phase 0: `git -C <go-mcp-lib> log` shows the amendment commit; its FA16 row is marked superseded |
| E2 | 0045 and this change both edit `ci.yml` and the `Makefile` | decided — 0045 pushed and its CI green on `main` before Phase 1 | Phase 0: `git status` shows `main` level with origin at or after `2f795ed`; the latest `main` CI run for that commit is green (`gh run list`, read only) |
| E3 | Approval | decided — MADR `accepted`, PLAN approved, owner's `proceed` | — |
| E4 | go-mcp-lib's pause | decided (owner ruling, 2026-12-13: "Resume it for this move only (Recommended)") — lifted for the FA16 amendment and the removal phase only; this PLAN edits nothing there | Phase 2: `git -C <go-mcp-lib> status --short` unchanged by this PLAN |
| P1 | Tag `fleet/v0.2.0` | decided — on the move's commit after its `main` run is green; tag and push on the owner's explicit ask | Phase 3 checklist |
| P2 | External consumer at the tag | decided — builds with no `replace` and no workspace, through the proxy | `fleet_consumer_smoke.py` case `consumer-tagged`; plant: `--version fleet/v0.1.0` (no such version at the new path) fails |
| P3 | Licence in the module zip | decided once M6 is ruled — the zip carries the chosen licence | Phase 3 zip read with `zipfile` |
| P4 | duckduckgo's import path | decided — the notice in section 7, to the coordinator's follow-ups after P2; nothing edited in duckduckgo | Phase 4: the notice text in the execution record and handed back |
| P5 | Deprecation notice at the old path | **open**, go-mcp-lib's to execute in its removal phase — (a) *Recommended:* before deleting, go-mcp-lib tags `fleet/v0.1.1` whose `go.mod` carries `// Deprecated: moved to github.com/maccavelli/mcp-server-magictools/fleet`, so `go list -m -u` and `go get` tell importers. Cost: one more tag and gate run in a paused repository. (b) No tag; the ledger notice (P4) only. Cost: an importer outside the fleet learns of the move only by reading. (c) The `// Deprecated:` comment committed in go-mcp-lib without a tag. Cost: no effect through the proxy, so it informs nobody who pins a version | after the ruling: go-mcp-lib's removal phase carries it |
| P6 | go-mcp-lib's removal | decided — after P2 succeeds, under go-mcp-lib's 0016 pair (section 8) | Phase 4 hands P2's evidence to the coordinator as that phase's entry gate |

## Consequences

* Good, because MagicTools owns the module the owner directed it to own, and 0044 and 0046 can start their first
  phases.
* Good, because the binary does not change: same root `go.mod`, `go.sum`, packages and assets.
* Good, because every gate that runs on the root now runs on the module, on all three operating systems, and a later
  workflow edit cannot drop that silently.
* Good, because the boundary that the compiler does not enforce is checked before any HFSC or CSSA code is copied out
  of `internal/`.
* Bad, because the CI wall time grows by the fleet steps (the fleet suite took 4 s in E2c; the legacy fixture build
  adds a go-sdk v1.6.1 download on a cold cache).
* Bad, because for a window two copies of the source exist, one per repository, until go-mcp-lib's removal phase. Only
  this one is canonical once go-mcp-lib's FA16 is superseded.
* Bad, because duckduckgo stays on the old path until its own record, and receives fixes only after it moves.
* Neutral, because the version number jumps from v0.1.0 at the old path to v0.2.0 at the new one with no code change,
  by owner ruling.

### Confirmation

* Every decided row's check is first seen to fail on its plant in a scratch copy; the PLAN's execution record holds
  the failure text.
* Phase 0 re-runs E1, E2a to E2d, E5a, E5b and E6 at the current heads before any write.
* The status moves to `accepted` when the owner rules M6, C7 and P5 and accepts the record.

## Pros and Cons of the Options

### N1 — nested, separately versioned module

* Good, because sub-servers import a small module graph, not MagicTools' (0043 D1).
* Good, because it is proven: 8 rewrites, tidy, build, vet, `mod verify` and 37 tests at the new path, root unchanged
  (E1 to E2d).
* Bad, because a nested module is invisible to `./...`, so every gate needs a fleet twin (section 4).
* Bad, because the compiler does not stop fleet importing MagicTools internals; a check must (E5b).

### R — root packages

* Good, because one module, one `go.mod`, and `./...` covers it.
* Bad, because importing it imposes MagicTools' 166-module graph and minimum versions on every sub-server (0043 D1).
* Bad, because adding go-mcp-lib to the root raises the root's go-sdk to v1.8.0 at once, before S4 (E3), and fails
  `TestCacheHitDoesNotMutateCachedEntry` (E4).

### N2 — nested module rebased on go-sdk

* Good, because it drops go-mcp-lib from the module's graph.
* Bad, because it is a rewrite of three of four packages (about 400 to 600 lines plus tests), not a move.
* Bad, because the owner's direction is go-mcp-lib, and the owner's go-sdk statement says MagicTools "will not import
  the go-sdk directly, rather, leverage go-mcp-lib".

## More Information

**Relationships.**

* Decides stage S1 of
  [0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md),
  which decides nothing; 0043's decision list D7 items 1 (N1), 2 (FA16 first), 3 (version and release policy), 5 (0033
  home), 6 (toolchain) and 9 (licence, open as M6) are settled or put to the owner here. Items 4, 7, 8 and 10 belong to
  S3, S4 and S2.
* Is the "move's own record pair" that 0044 section 15 and row P11, and 0046 section 14 and row Q27, wait for.
* Amends, in this change, 0044 and 0046 for the go-sdk premise (row R4), and, in its build, 0010, 0033 and 0042
  (section 5).
* Depends on go-mcp-lib `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`, whose FA16 amendment
  is entry gate E1, and on
  [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md),
  pushed and green (E2).
* Feasibility: [0036-REPORT-move-fleet-integration-into-magictools.md](../reports/0036-REPORT-move-fleet-integration-into-magictools.md)
  F1 and F16.

**Evidence not re-run for this record.** No build, test or experiment ran while drafting it; every count above is a
file read or a `git` query at the heads named in "Grounding facts". E1 to E6 are 0043's, taken at older heads, and
Phase 0 re-runs them.

**PLAN.**
[0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md).
