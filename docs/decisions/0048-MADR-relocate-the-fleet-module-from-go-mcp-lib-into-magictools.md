---
status: accepted
date: 2026-12-23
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

**Owner rulings, 2026-12-13 (record pass 2).** Six more rulings, on the missing-case review of this record and of
go-mcp-lib 0016's amendment, are quoted verbatim in section 9 and recorded as rows: no deprecation tag (P5), the
entry gate accepted and pushed (E1), greenfield (C7, P4), the WSL test rotation (H1) and the licence (M6). The sixth,
on 0046's following adopters, is recorded in
[0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md](0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md)
row Q29.

**Owner ruling, 2026-12-13 (record pass 3, narrow).** On the CHANGELOG entry that `no-old-path` would fail: "Reword
the CHANGELOG entry". Recorded in section 10 and rows C9 and P7.

**Owner rulings, 2026-12-15 (record pass 5).** Four rulings on the second missing-case review, quoted verbatim in
section 12 and recorded as rows: the import sort of four test files (C11), the CI window (E7), the tag type (P8) and the
fleet `go` line (G21, which closes the row record pass 4 left open). Section 12 also writes in the review's
no-ruling items (the `@latest` read, the go-mcp-lib commit order) and a nit. No row is open.

**Owner ruling, 2026-12-15 (record pass 6, narrow).** On the PLAN's Deviation 1 (G12: the root lint config finds 6 issues
in the moved code): "Fix at the copy, in 0048 (Recommended)". Recorded in section 13 and row C12; sections 1 and 2 and
rows C1, C4, G1, G12 and the Neutral consequence are annotated. No row is open.

**Owner request, 2026-12-15 (record pass 8, accepted).** On the build's follow-ups: "scope and spec these". Recorded
in section 15 and rows AF1 to AF11, with C10 and C12 annotated; the owner ruled AF2 and AF6 on 2026-12-15 (quoted in their rows), so no row is open.

**Scope.** This record decides the move only: stage S1 of 0043 ("Owner direction 2026-12-11", D6), work packages WP0
to WP2 in this repository. MagicTools' runtime migration from mcplib to go-mcp-lib (0043 S4) is a separate, later
record; 0043 D7 item 4 keeps the two apart so that S1 changes nothing in the binary. go-mcp-lib's removal of its copy
(WP3) is go-mcp-lib's work, under its own record, after `fleet/v0.2.0` exists.

### Grounding facts

Read at MagicTools `7196cf1` (2 commits ahead of origin: `2f795ed`, the 0045 build, and `7196cf1`, the 0043 to 0047
records) and go-mcp-lib `8df5892` (in sync with origin). The tree held the owner's uncommitted 0040 pair and unstaged
`docs/README.md` rows. 0043's evidence was taken at MagicTools `95927a7` and go-mcp-lib `53010eb`; where it has drifted
the PLAN's Phase 0 re-grounds it.

*Record pass 4, 2026-12-15:* re-read at MagicTools `dcf4d44` (`main` level with `origin/main`; `2f795ed` and `7196cf1`
are both in it) and go-mcp-lib `ce43c67` (level with `origin/main`). Cells that no longer hold are struck and re-cited
in place; section 11 holds the full delta and the rows it adds.

| Fact | Now | 0043 said |
| :--- | :--- | :--- |
| go-mcp-lib `fleet/go.mod` | `go 1.27.5`, no `toolchain` line (`:3`); `require github.com/maccavelli/go-mcp-lib v0.1.0` (`:5`); `go-sdk v1.8.0 // indirect` (`:9`); `replace … => ../` (`:24`) | `go 1.27.0`, `toolchain go1.27.4` (`:110`, `:328`) |
| Fleet sources since `fleet/v0.1.0` | `git diff --stat fleet/v0.1.0 HEAD -- fleet`: `fleet/go.mod` only (the 0020 Go pin); every `.go` file is the tagged source | "the fleet sources at HEAD are the tagged sources" (`:91-92`), true then |
| go-mcp-lib core since `v0.1.0` | ~~16 commits~~ *record pass 4:* 26 commits at `ce43c67` (`git rev-list --count v0.1.0..HEAD`); none touches `fleet/` | 12 commits (D4, `:520`) |
| Fleet tree | 22 tracked files: `doc.go`, `closure_test.go`, `go.mod`, `go.sum`, 6 in `diagnostics/`, 2 in `orchestrator/`, 5 plus 3 fixtures in `recall/`, 2 in `stdio/` | same (`:113-121`) |
| Fleet tests | 40 `func Test…`: closure 2, diagnostics 12, orchestrator 6, recall 18 (with `TestMain`), stdio 2; 37 tests and `TestMain` move. *Record pass 2:* 35 move; `TestLegacyServerCalls`, `TestLegacyServerRestart` and `TestMain` (all in `recall/legacy_test.go`) are dropped by ruling (C7) | same (`:179`, 37 carried) |
| The process site | `fleet/recall/legacy_test.go:202`, `exec.Command(legacyBinary(t), args...)`. *Record pass 2:* not carried (C7); no carried file starts or signals a process (`git grep` for `os/exec`, `exec.Command`, `Kill`, `Signal(` over go-mcp-lib's `fleet/` finds only `closure_test.go`, `legacy_test.go` and the unrelated `orchestrator.Signal` type) | same (E6) |
| mcplib's reusable publish workflow | ~~`.github/workflows/ci.yml:452`~~ *record pass 4:* `.github/workflows/ci.yml:460` | `ci.yml:410` (D2) |
| Root-only CI steps | `go` job: gofmt `:63` (`cmd internal` only), tidy `:70-81`, vet `:84`, test `:87`, three-GOOS `make lint` `:93-96`; `race` job `make race` `:217`; `go-native` job (0045) build, vet, test `:245-252`; `smoke` job (0045) ~~`:267-305`~~ *record pass 4:* `:267-306`, and since `7a49155` it runs on root `v*` tag pushes only (`if:` at `:270`, 0045 T1) | the `go` job and `race` only (`:326`) |
| `Makefile` | ~~`test` `:61`, `race` `:64`, `fmt` `:67`, `vet` `:70`, `lint` `:78`~~ *record pass 4:* recipe lines `test` `:64`, `race` `:67`, `fmt` `:70`, `vet` `:73`, `lint` `:81` (targets at `:63`, `:66`, `:69`, `:72`, `:75`; `dcf4d44` added `smoke-gate` to `.PHONY` `:35`, `GATE_ARGS` `:38` and the target `:83-84`, a +3 shift) run `./...` at the root only; `GIT_VERSION` `:25` is `git describe --tags --always --dirty` with no `--match` | same lines (`:325`, `:329`) |
| setup-go steps in CI | 4 (`go`, `race`, `go-native`, `release`), the count 0042 row S2 decided and `go_pin_check.py` `ci-go-source` pins (`EXPECTED_SETUP_GO_STEPS = 4`) | not covered |
| `scripts/go_pin_check.py` default mode | `one-go-mod` fails on any `go.mod` but the root's (`:152-154`, 0042 S35); `stray-version` fails on `go 1.27.0` in the fixture `go.mod.txt` (`:201-213`) | not covered: the script came with 0042 |
| `internal/testsafety` walk | descends into every directory except `dist`, `vendor`, `node_modules`, `testdata` and `internal/forks` (~~`guard.go:231-242`~~ *record pass 4:* `internal/testsafety/guard.go:231-243`, which also skips any directory whose name starts with `.` or `_`, `:235`; `fleet` is neither), so it parses `fleet/` | same (E6) |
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
  `fleet/CHANGELOG.md` records each tag, starting with v0.2.0 (~~"moved from `github.com/maccavelli/go-mcp-lib/fleet`
  v0.1.0; no API change"~~ *record pass 3:* "moved from go-mcp-lib's fleet module at commit <SHA>, which is
  `fleet/v0.1.0` with no API change"; the entry never spells the old import path, because `no-old-path` fails on it).
  *Record pass 6 (C12), 2026-12-15:* "which is `fleet/v0.1.0` with no API change" no longer holds as written, because six
  sites differ from the source. The entry keeps the pass 3 sentence's first clause and SHA (`changelog-source` is
  unchanged), and reads "…at commit <SHA>, which is `fleet/v0.1.0` with no API change and the six lint fixes of the
  repository's lint configuration (diagnostics `Buffer.init`, the `type` schema key, and recall's session `Close` and
  `Wait` calls and one test helper)". No exported identifier or signature changes.
* `fleet/go.mod` requires `github.com/maccavelli/go-mcp-lib v0.1.0`, the published tag, with no `replace` (row M3).
  The bump to a newer core tag is 0043 S2, under its own record. This is the dependency the "Dependencies" rule of
  `CLAUDE.md` requires a record to name: go-mcp-lib core v0.1.0, and through it, as `// indirect` only, the set
  `fleet/go.mod:8-18` lists today (go-sdk v1.8.0, jsonschema-go v0.4.3, santhosh-tekuri/jsonschema/v6 v6.0.3,
  segmentio asm and encoding, uritemplate/v3, x/oauth2, x/sync, x/sys, x/text, x/time). `go mod tidy` in `fleet/`
  decides the final indirect lines and adds the two go-mcp-lib `v0.1.0` lines to `fleet/go.sum` (E2a); any other
  module or version change needs an amendment.
* `go 1.27.5`, no `toolchain` line: as go-mcp-lib's `fleet/go.mod:3` already declares, and equal to the root pin under
  [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
  (row M4). This settles 0043 D7 item 6. *Record pass 5 (G21):* CI holds the line equal to the root's by the
  boundary case `fleet-go-line` (section 3), so a later raise of the root's `go` line fails CI until `fleet/go.mod`
  follows it in the same change.
* The root module does not require the fleet module (row M5). The record that decides S4 adds that requirement and
  amends boundary case B3 (0044 row L8).
* Licence: ~~open (row M6)~~ the repository's root Apache-2.0 `LICENSE`, checked in the module zip (row M6, owner
  ruling of record pass 2). No `fleet/LICENSE`.

### 2. What moves and what does not

**Moves** (row C1): ~~the 21 tracked files other than `closure_test.go`~~ the 17 tracked files other than
`closure_test.go`, `recall/legacy_test.go` and the three `recall/testdata/legacyrecall/*.txt` fixture files (record
pass 2, C7), taken from the go-mcp-lib commit row C9 records, byte for byte, except (*record pass 6, 2026-12-15, row C12:* "byte for
byte" is further qualified: after the path rewrite and `gofmt`, six lint-driven fixes (the sixth bullet below) are
applied (the last bullet of this list), so the copy differs from the source by the C11 import moves and exactly those six sites, nothing else;
*record pass 5, 2026-12-15,
row C11:* "byte for byte" held only before the path rewrite; the rewrite puts `…/mcp-server-magictools/fleet/<pkg>`
after `…/go-mcp-lib/mcp` in the import block of 4 test files, which `gofmt -l` then lists, so those 4 files are also
passed through `gofmt -w` and differ from the source by exactly the moved import line, see the end of this list):

* ~~the 8 one-line module-path rewrites of E1 (6 test files, `go.mod`, `recall/testdata/legacyrecall/go.mod.txt`)~~ the
  6 one-line module-path rewrites that remain of E1's 8 (5 test files and `go.mod`; `legacy_test.go` and
  `go.mod.txt` are not carried), from
  `github.com/maccavelli/go-mcp-lib/fleet` to `github.com/maccavelli/mcp-server-magictools/fleet`;
* `fleet/go.mod`: the `replace` line and its three-line comment removed; `go mod tidy` run (row M3);
* `fleet/doc.go`: the comment "(0016 FA16 option A)" now cites this record (comment only; row C3).
* *Record pass 5 (C11):* `gofmt -w` over the 4 test files whose import block the rewrite unsorts, which the source
  holds at `fleet/diagnostics/tool_test.go:12-14`, `fleet/orchestrator/orchestrator_test.go:11-13`,
  `fleet/recall/recall_test.go:20-23` and `fleet/stdio/stdio_test.go:14-17` (go-mcp-lib at `ce43c67`): the rewritten
  `fleet/<pkg>` line sorts after the `…/go-mcp-lib/…` lines and moves to the end of its block. Nothing else in those
  files changes.
* *Record pass 6 (C12):* the six behaviour-preserving lint fixes, applied after the rewrite and `gofmt`, at
  `fleet/diagnostics/buffer.go` (`Buffer.init`), `fleet/diagnostics/tool.go` (the `type` schema key),
  `fleet/recall/recall.go` (three session calls) and `fleet/recall/recall_test.go` (`chainMentions`), exactly as row C12
  specifies.

~~No production logic changes (row C4). Production code stays 1,162 lines in 8 files.~~ *Record pass 6 (C12):* no
production behaviour changes (row C4). The fixes add a few lines in 3 production files and change one test helper; the
production line count after them is recorded in Phase 2's execution entry (it was 1,162 in 8 files at the source).

**Replaced** (row C2): `closure_test.go`'s two tests (`TestCoreClosureExcludesFleet`, `TestFleetModuleRequiresRoot`)
assert go-mcp-lib's parent directory. Boundary cases B1 to B3 (section 3) take their place.

**Stays in go-mcp-lib** (row C5), removed there by its own record: its gate wiring for the fleet module
(`scripts/gate_common.py:18,28-29,236,265-267,287`; `scripts/library_layout.py` `validate_fleet`; `scripts/prepare.py`
`REVIEWED_REPLACEMENTS`; `tools/test-inventory.json` `modules.fleet`; `tools/cicd-profile.json` `modules.fleet`; the
self-tests that assert them), its docs and changelog, and its tag `fleet/v0.1.0`, which stays published. Nothing of it
is ported: `validate_fleet`'s rule "fleet imports only public core packages" is enforced by the compiler at the new
path (E5a), and ~~the inventory's 37 fleet tests~~ the 35 carried fleet tests (record pass 2, X6) run here through the
`Makefile` and CI (section 4). go-mcp-lib's other
"fleet", the dev-host fleet, is not this module and is untouched.

**Not in this record:** any root import of a fleet package (S4); go-sdk, mcplib or go-mcp-lib changes in the root
module; HFSC, CSSA, the shared `fleet/internal` packages, or the version 2 orchestrator signal (0044, 0046); the 0033
vocabulary package's code (section 5); `get_internal_logs` existing twice in source, as `fleet/diagnostics.ToolName`
and the host's own registration, which conflict on no server and are S4's to reconcile (row C8).

**The legacy recall fixture** (row C7, ~~open~~ decided in record pass 2: dropped, not carried). `fleet/recall/testdata/legacyrecall/` is a go-sdk v1.6.1 MCP server held
as `.txt` files (`main.go.txt`, `go.mod.txt` requiring `go-sdk v1.6.1`, `go.sum.txt`). `legacy_test.go` builds it into
a temporary directory and runs it as a legacy sub-server, so that `recall`'s dual-era client is proven against a real
old-era server (`TestLegacyServerCalls`, `TestLegacyServerRestart`). It is not a package of either module, and no
MagicTools package imports it. It is still a file in this repository that names go-sdk, after the owner's statement
that MagicTools "will not import the go-sdk directly", so it goes to the owner. *Record pass 2:* the owner ruled the
work greenfield (section 9). `legacy_test.go` (`TestMain`, `TestLegacyServerCalls`, `TestLegacyServerRestart`) and
the three fixture files are not carried. `TestMain` only deletes the fixture's build directory (go-mcp-lib
`fleet/recall/legacy_test.go:31-37`), so nothing else depends on it. With them go the process site E6 found, the
testsafety allowlist entry (G13), the 0010 note (R1), `go_pin_check.py`'s fixture-line allowance (G14) and the go-sdk
v1.6.1 download from CI. `recall`'s modern-era tests (`TestModernServerCalls` and 13 others) move.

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
| `makefile-modules` | the `test`, `race`, `fmt`, `vet` and `lint` recipes each run in `fleet/` as well as the root; *record pass 2 (X14):* each fleet line runs with `GOWORK=off` | — |
| `describe-match` | `GIT_VERSION` in the `Makefile` passes `--match 'v[0-9]*'` to `git describe` | — |
| `no-direct-go-sdk` (B5; record pass 2, X2, X3) | under `GOOS` linux, darwin and windows, `go list -deps -test -tags magictoolstestseam,debuglive,launchdlive -json ./...` in `fleet/` succeeds, and no listed package of the fleet module names a path under `github.com/modelcontextprotocol/go-sdk` in `Imports`, `TestImports` or `XTestImports`; and no `//go:build` line under `fleet/` names a build tag outside that set and the standard GOOS, GOARCH and `unix` names | new: the fleet half of 0044's `TestNoDirectGoSDKImports`, enforced from S1 |
| `no-go-work` (G17; record pass 2, X14) | `git ls-files` names no `go.work` or `go.work.sum`, and neither exists in the tree | — |
| `changelog-source` (C9; record pass 2, X7) | `fleet/CHANGELOG.md`'s v0.2.0 entry names the copy source as exactly one 40-character lowercase hexadecimal go-mcp-lib commit. *Record pass 3:* the entry contains the exact text "moved from go-mcp-lib's fleet module at commit" and one space, followed by that SHA, once, and does not contain the old import path (`no-old-path` also checks that) | — |
| `fleet-go-line` (G21; record pass 5) | `fleet/go.mod`'s `go` line equals the root `go.mod`'s `go` line, both read from the files (never a literal), and `fleet/go.mod` has no `toolchain` line; a missing `fleet/go.mod` or a missing `go` line in either file is a FAIL naming the file | — (overlaps `go_pin_check.py`'s local `go-line` and `no-toolchain`, which stay as G14 decides) |

Fleet importing go-mcp-lib's `internal/` packages needs no case: the compiler refuses it at the new path (E5a; row
B4). `scripts/fleet_boundary_check_test.py` drives each case over temporary trees; each case's planted failure is in
`scripts/plants/0048-fleet-move.json`, in the format `scripts/plant.py` reads. *Record pass 5 (G21):* every case above,
`fleet-go-line` included, lives in `scripts/fleet_boundary_check.py` and runs in CI in the "Fleet boundary check" step
(section 11, "Fleet legs"); its tests are in `scripts/fleet_boundary_check_test.py`.

### 4. Gate wiring in MagicTools

Fleet steps go into the existing jobs, so the setup-go count stays 4 and 0042 row S2 holds (row G9). No loop is added
to a recipe or a step: each target gains one explicit `fleet/` line, and each step a `working-directory: fleet` twin.

| Root-only gate (0043 landing inventory; 0045) | Fleet coverage | Row |
| :--- | :--- | :--- |
| `go` job, gofmt (`gofmt -l cmd internal`) | `gofmt -l cmd internal fleet` (*record pass 5, C11:* clean only because the 4 unsorted test import blocks were passed through `gofmt -w` in the move; *record pass 6, C12:* and the six fixes are gofmt-clean) | G1 |
| `go` job, tidy check (root `go.mod`, `go.sum`) | a second step in `fleet/` over `fleet/go.mod` and `fleet/go.sum` | G2 |
| `go` job, vet and cgo-free test | `go vet ./...` and `CGO_ENABLED=0 go test ./...` in `fleet/` | G3 |
| `go` job, three-GOOS `make lint` | the `Makefile` `lint` target's second line: `golangci-lint run -c ../.golangci.yml ./...` in `fleet/`, under each GOOS | G4 |
| `race` job, `make race` | the `race` target's second line, `go test -race -count=1 ./...` in `fleet/` | G5 |
| `go-native` job (0045), build, vet, test on darwin/arm64 and windows/amd64 | the same three in `fleet/` on both runners (0043 D5: the module becomes platform-specific with HFSC and CSSA) | G6 |
| `smoke` job (0045), the nine configure smokes on the release asset of each OS | the `smoke` job stays as it is: it smokes the binary, and S1 puts no fleet code in the binary (B3). The library's own smoke is `scripts/fleet_consumer_smoke.py`: a temporary module outside the tree imports all four fleet packages, with `replace` to the checkout's `fleet/` and `GOWORK=off`, and runs `go build` and `go vet`. It runs in the `go` job (Linux) and the `go-native` job (macOS, Windows). Its `--version` mode drops the `replace` and resolves a published tag through the proxy (Phase 3). *Record pass 4:* since `7a49155` the `smoke` job runs on root `v*` tag pushes only (0045 T1), so the move's branch push shows it `skipped`; what "green" means then is row G19 | G7 |
| `release`, `installer-check`, `publish` | none: they read the binary's assets. A `fleet/v*` tag matches neither `on.push.tags` (`v*`) nor `publish`'s `startsWith(github.ref, 'refs/tags/v')`, so it starts no CI run and publishes nothing; the tag is placed only on a commit whose `main` run is green (row P1) | G8 |
| `Makefile` `fmt`, `vet`, `test` | a second line each in `fleet/` | G4, G5 (`makefile-modules`) |
| `Makefile:25` `git describe --tags --always --dirty` | `--match 'v[0-9]*'`, so a nearer `fleet/v*` tag never becomes the local version string | G10 |
| `scripts/ci_contract_check.py` (0045 C8) | new cases `fleet-gofmt`, `fleet-tidy`, `fleet-vet-test`, `fleet-native`, `fleet-consumer-smoke`, `fleet-boundary-step` and `tags-v-only`, so a later edit cannot drop fleet coverage; *record pass 2:* `fleet-vulncheck` (X11) and `fleet-gowork-off` (every step with `working-directory: fleet` sets `GOWORK: off`; X14) | G11 |
| `release` job, govulncheck over the assets only (~~`ci.yml:340-350`~~ *record pass 4:* `ci.yml:345-355`) | *record pass 2 (X11):* one step after "Release assets carry no linked vulnerable code", `working-directory: fleet`, runs the same pinned `govulncheck` in source mode, `govulncheck ./...`, which exits non-zero on a called vulnerability; S1 puts no fleet code in an asset, so the asset scan never sees the library. No new job and no new setup-go step | G16 |
| `.golangci.yml` | used as-is from `fleet/` (0043); Phase 0 counts its findings on the moved code under each GOOS, and any finding is a deviation put to the owner, never a code or config change inside this record. *Record pass 5 (C11):* the count is taken on the scratch move after its `gofmt -w` of the 4 test files, as Phase 2 will apply it; an import-order finding on an unsorted block would be C11's, not a deviation. *Record pass 6, 2026-12-15 (Deviation 1, row C12):* the count on the unfixed scratch move was 6 (errcheck 4, errorlint 1, goconst 1), identical under linux, windows and darwin; the owner ruled the fixes into the copy, so the config is still used as-is and the code changes at exactly the six sites of C12; the count after them must be 0 under all three | G12 |
| `internal/testsafety` (0010) | ~~one allowlist entry: `fleet/recall/legacy_test.go`, primitive `test-exec-nonliteral`, count 1, with the reason "starts the test's own fixture, built into a temporary directory, and stops it by closing its stdin; never signals"~~ *record pass 2:* no allowlist entry; no carried file has a process site (C7). The walk keeps `fleet/` | G13 |
| `scripts/go_pin_check.py` (0042) | `one-go-mod` allows exactly `fleet/go.mod` besides the root's; `go-line` and `no-toolchain` read `fleet/go.mod` as well as the root's~~; `stray-version` allows the fixture line `go 1.27.0` in `fleet/recall/testdata/legacyrecall/go.mod.txt` by exact text (as 0042 S18 allows history lines)~~ (struck, record pass 2: the fixture is not carried, so `stray-version` gets no allowance). The script stays out of CI (0042 S24) | G14 |

The boundary check and its test run as one step in the `go` job, after "Workflow contract". *Record pass 4:* the exact commands of every fleet leg are fixed in section 11, table "Fleet legs" (row G20).

No MagicTools binary runs
anywhere outside the hosted CI runners (`CLAUDE.md`; *record pass 4:* except inside 0045's local smoke gate, which
`CLAUDE.md` permits and row E6 may require before a push); ~~the only binary the fleet tests start is the legacy fixture,
which they build themselves~~ the carried fleet tests start no process (record pass 2, C7) (row G15).

### 5. Amendments to other records

Each is a dated note appended to the record, landing in the same change as the code it describes; no historical text
is rewritten.

* [0010-MADR-make-tests-unable-to-signal-real-processes.md](0010-MADR-make-tests-unable-to-signal-real-processes.md),
  "The inventory, verified" (row R1): ~~one new site, `fleet/recall/legacy_test.go:202` (at the move), classified as an
  own-child start that never signals; the guard keeps walking `fleet/` (excluding it would hide future fleet process
  sites, 0043 E6).~~ *Record pass 2:* no note. `legacy_test.go` is not carried (C7), so the move adds no site to 0010's
  inventory; the guard keeps walking `fleet/`, and G13's plant proves it does.
* [0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md](0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md),
  "Owner rulings, 2026-12-05" (row R2): U10 (STD-HOME) chose "a package under go-mcp-lib", in "the module FA16 already
  made the home of fleet helpers". With FA16 superseded and the module here, the proposed `fleet/presentation` package's
  home becomes `github.com/maccavelli/mcp-server-magictools/fleet/presentation`. "Propose … to its owning session" lapses:
  this repository owns the module, and the package is built under its own later record. The proposal's contents, and
  U9 and U11, are unchanged. This follows the 2026-12-11 direction (0043 D7 item 5).
* [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
  (row R3): S5, S29 and S35's "no `go.mod` but the root's" becomes "no `go.mod` but the root's and `fleet/go.mod`"; S1's
  `go-line` and `no-toolchain` cover `fleet/go.mod`~~; S18 gains the fixture's exact line~~ (struck, record pass 2:
  the fixture is not carried). S2's four setup-go steps are unchanged.
* 0044 and 0046 (row R4): the go-sdk premise, amended in this change (More Information).

### 6. Entry gates

No file outside `docs/` changes until all four hold (rows E1 to E4):

1. **go-mcp-lib 0016's amendment is ~~committed~~ accepted and pushed** in go-mcp-lib: FA16 (option A, "nested module
   `github.com/maccavelli/go-mcp-lib/fleet`") superseded by a dated amendment naming this record, in its own commit,
   before any MagicTools code (owner ruling "Amend go-mcp-lib's record first (Recommended)"). *Record pass 2:* the
   owner ruled "Accepted and pushed (Recommended)": the amendment's status is `accepted` on go-mcp-lib's
   `origin/main` before Phase 1; a local commit does not open the gate (row E1; go-mcp-lib 0016 FR05).
2. **MagicTools 0045 is pushed and CI is green on `main`.** `2f795ed` rewrote `ci.yml` and the `Makefile`, the files
   section 4 edits; building on the pushed, green 0045 keeps the two changes from colliding. *Record pass 4:* "green"
   has row G19's meaning, and `main` must be level with `origin/main` (row E5).
3. **This MADR is `accepted` and its PLAN approved**, and the owner says `proceed`, `execute the plan` or `do phase N`.
4. **go-mcp-lib is touched only by its own records.** The pause is lifted for this move only ("Resume it for this move
   only (Recommended)"); this record's PLAN edits nothing in go-mcp-lib.

### 7. Publishing and the consumer notice

* `fleet/v0.2.0` is tagged on the commit that carries the move, only after that commit's `main` CI run is green; the
  tag and its push need the owner's explicit ask (row P1). *Record pass 4:* green as row G19 defines it, with `smoke`
  and `publish` `skipped`; no root `v*` tag is part of the move (G19). *Record pass 5 (P8):* the tag is annotated
  (`git tag -a`), as the root tags are (owner, 2026-12-15, section 12), so the SHA `ls-remote` prints for it is the tag
  object's, not the commit's; every comparison with a commit peels it (`git rev-parse fleet/v0.2.0^{commit}`).
* After the push, `scripts/fleet_consumer_smoke.py --version fleet/v0.2.0` builds the external consumer with no
  `replace` and no workspace, through the public proxy (row P2), and the module zip's contents are read for the licence
  (row P3, by M6's ruling).
* *Record pass 2 (X8, X10, K3).* **The P2 evidence** is the one test of "a good version" in both records (go-mcp-lib
  0016 FR50 cites it): (1) ~~`git ls-remote --tags origin refs/tags/fleet/v0.2.0` prints exactly one line, whose SHA
  Phase 3 records (P7)~~ *record pass 5 (P8, annotated tag):* `git ls-remote --tags origin refs/tags/fleet/v0.2.0
  'refs/tags/fleet/v0.2.0^{}'` prints exactly two lines, the tag object's SHA on `refs/tags/fleet/v0.2.0` and the peeled
  commit's SHA on `refs/tags/fleet/v0.2.0^{}`; Phase 3 records both (P7), and the peeled SHA equals
  `git rev-parse fleet/v0.2.0^{commit}`, the `headSha` of the G19 run, and is an ancestor of `origin/main`; a line count
  other than two, or a missing `^{}` line (a lightweight tag), fails (1); (2) in an empty scratch module, with `GOPROXY=https://proxy.golang.org`,
  `GOSUMDB=sum.golang.org`, `GOPRIVATE`, `GONOPROXY` and `GONOSUMDB` empty, `GOFLAGS=-mod=mod` and `GOWORK=off`:
  `go list -m github.com/maccavelli/mcp-server-magictools/fleet@v0.2.0` prints exactly
  `github.com/maccavelli/mcp-server-magictools/fleet v0.2.0`; `go list -m -retracted -json …@v0.2.0` has no
  `Retracted` field; `go list -m -json …@latest` names `v0.2.0` or a later version that itself passes (1) and (2)
  (*record pass 5, review finding P2(2):* `proxy.golang.org` may list a new version only after a short delay, so
  `@latest` is read once, and when it does not name `v0.2.0` or later, after one bounded wait of 300 seconds (one
  command, no loop, the bound an assumption not a measurement) it is read once more; a stale answer once is not a
  deviation, a stale answer twice is, and goes to the owner; `@v0.2.0` itself is not given a wait);
  (3) `fleet_consumer_smoke.py --version fleet/v0.2.0`, case `consumer-tagged`, ok. The smoke maps the tag
  `fleet/vX.Y.Z` to the module version `vX.Y.Z` before it calls `go`, refuses any other form, and asserts that exact
  `go list -m` output. Its plant is `--version fleet/v0.9.9`: no tag `v0.9.9` or `fleet/v0.9.9` exists (the root tags
  run `v0.1.0` to `v1.6.0`), so it fails in resolution, with a message naming `v0.9.9`, not in argument parsing. The
  former plant `fleet/v0.1.0` could fail for the wrong reason.
* *Record pass 2 (X12).* `fleet/v0.2.0` is never moved, re-pointed or deleted once pushed (row P7): the checksum
  database pins the first content fetched, and a moved tag ~~fails verification for every fresh fetch~~ *record pass 3:*
  fails verification on a direct fetch (`GOPROXY=direct`); `proxy.golang.org` keeps serving the cached original, so a
  consumer going through it does not see the move, and the two sources disagree. Either way the tag is never moved.
* **Consumer notice** (row P4). mcp-server-duckduckgo imports `github.com/maccavelli/go-mcp-lib/fleet v0.1.0` in
  `go.mod:11-12` and 7 Go files (`cmd/mcp-server-duckduckgo/serve.go`, `serve_test.go`,
  `internal/handler/search/format_contract_test.go`, `internal/handler/system/tools.go`, `tools_test.go`,
  `internal/mcpserver/server.go`, `internal/util/mcp_helpers.go`). Once `fleet/v0.2.0` resolves, the notice goes to the
  coordinator's follow-ups for that repository: the module moved to `github.com/maccavelli/mcp-server-magictools/fleet`,
  first version v0.2.0 with no API change; the import path changes in those files under duckduckgo's own record; until
  then `fleet/v0.1.0` at the old path stays resolvable from the proxy and nothing breaks. This repository edits nothing
  in duckduckgo. *Record pass 2 (X13; greenfield ruling):* the notice also says that duckduckgo declares `go 1.27.0`
  and `toolchain go1.27.4` (its `go.mod:3,5`) while `fleet/v0.2.0` declares `go 1.27.5`, so taking the new path raises
  its `go` line; that move is duckduckgo's own record, on its own timeline, and its pin on go-mcp-lib `fleet/v0.1.0`
  keeps building meanwhile (go-mcp-lib 0016 FR31, FR33). No backward-compatibility work is done here.
* ~~Whether go-mcp-lib also publishes a deprecation tag at the old path is open (row P5).~~ go-mcp-lib publishes no
  deprecation tag at the old path (row P5, owner ruling of record pass 2: "No tag; remove directly").

### 8. Follow-on order

1. go-mcp-lib: 0016's FA16 amendment, accepted and pushed (entry gate E1).
2. This record: the move, then `fleet/v0.2.0`.
3. go-mcp-lib: its removal phase (0043 WP3; a PLAN phase of its 0016 pair, same topic), only after `fleet/v0.2.0`
   ~~resolves through the proxy~~ passes the P2 evidence (section 7; record pass 2, K3), so that a current module
   exists at one path at every moment (0043 "Order"). It deletes
   go-mcp-lib's `fleet/`, its gate wiring and its inventory in one commit, and keeps the `fleet/v0.1.0` tag. *Record
   pass 4:* it also waits until go-mcp-lib `docs/decisions/0022-MADR-make-wsl-linux-preflight-role-non-required.md` is
   built and committed (go-mcp-lib 0016 row FR62, owner ruling of 2026-12-15, quoted in section 11). That record does
   not touch `fleet/`, so it does not gate this record's phases.
4. duckduckgo's import-path change, under its own record, whenever that repository is next worked (row P4).
5. Then 0044 phase PS and 0046 step 1 (they need S1 only), 0043 S2 (a new core tag, go-mcp-lib's own record), and the
   S4 record.

### 9. Record pass 2, 2026-12-13: owner rulings and the missing-case review

A missing-case review of this record and of go-mcp-lib 0016's amendment (coordinator session scratch, not committed)
found X1 to X14 and contradictions K1 to K5. The owner ruled six questions the same day. Each is quoted verbatim; the
WSL ruling's two host names are replaced by `[host]`, because this repository commits none.

* Deprecation tag (P5; go-mcp-lib FR60): "No tag; remove directly".
* Entry gate E1: "Accepted and pushed (Recommended)" — the 0016 amendment accepted and pushed before this record's
  Phase 1.
* The legacy fixture (C7), and 0046's following adopters (0046 Q29): "consider this greenfield, the other mcp servers
  (recall, duckduckgo, socratic-thinker, magicdev, etc) are all going to be refactored anyway to adopt go-mcp-lib and
  the magictools/fleet extensions, with all of the orchestrator mode changes that involves. backwards compatibility
  effort and development are not required. we will address the mcp sub servers, starting with duckduckgo, in their own
  records on their own timelines."
* 0020's WSL leg (go-mcp-lib FR61; here H1): "we need to figure out what we can test on the wsl, since race obviously
  is not going to work. i am not going to keep fixing that laptop's hardware in scope of anything, it is what it is, so
  we will need to figure out what we can use the wsl to test vs what to avoid running on it. this is a different scope
  of work, requires its own analysis and research, and until that happens just run tests on the windows laptop [host]
  in native windows, the linux [host] host, and this macos laptop."
* Licence (M6): "Root LICENSE, checked in the zip (Recommended)".

Where each finding went: X1 and C7 by the greenfield ruling (the fixture and its two tests are dropped); X2 in B5 and
in 0044's amendment (build tags and three GOOS); X3 in B5 (`no-direct-go-sdk`, from S1); X4, X5 and X9 moot (no tag);
X6 in C1 and go-mcp-lib FR57 (35 carried tests); X7 and K4 in C9; X8, X10 and K3 in P2, P6 and Rollback (the P2
evidence); X11 in G16; X12 in P7; X13 in P4; X14 in G17; K1 in E1; K2 and K5 by striking P5's options and every
v0.1.1 text.

Consistency with go-mcp-lib `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`, "Fleet
relocation amendment 2026-12-13", re-checked after both record passes:

| Subject | This record | go-mcp-lib 0016 |
| :--- | :--- | :--- |
| Tag names | M2: only `fleet/v0.2.0` at the new path; P5: none at the old path; P7: never moved | FR03, FR22, FR60: `fleet/v0.1.0` kept at the old path, no `fleet/v0.1.1` |
| Order | section 8: amendment accepted and pushed (E1); the move; push, green CI, tag (P1); P2 evidence; go-mcp-lib's removal (P6); duckduckgo's own record (P4). *Record pass 4:* go-mcp-lib's removal also waits for its 0022 built and committed (owner, 2026-12-15) | FR02, FR05, FR50, FR30, FR33: the same order; *record pass 4:* FR62 (0022 before Phase 9) |
| Copy source commit | C9: full SHA in `fleet/CHANGELOG.md` and the PLAN's execution record | FR56 reads it from both |
| Proxy evidence | P2 defines it; P6, section 8 step 3 and Rollback cite it | FR50 cites it |
| Rollback | before the tag, revert; after it, never delete or move the tag, fix forward in `fleet/v0.2.1` with `retract` | FR58: revert the removal; tags untouched |
| 0033 U10 | R2: this record annotates it, in Phase 2 | FR42: magictools' to annotate |
| Test hosts | H1: this Mac, the Linux machine, the Windows laptop in native Windows; never WSL | FR07: the same |
| Copy source definition (record pass 4) | C9: go-mcp-lib `origin/main` at Phase 0, recorded once; a later go-mcp-lib commit (0022's build, for one) does not change it | FR56: the diff from that SHA to Phase 9's `HEAD` over `fleet/` is empty |
| Licence (record pass 4) | M6, P3: root `LICENSE` read from the module zip | FR08: the same; go-mcp-lib adds no `LICENSE` |
| go-sdk (record pass 4) | R4, B5: no direct go-sdk import in `fleet/`; go-sdk only through go-mcp-lib | FR04, FR20: go-sdk v1.8.0 stays in go-mcp-lib's root module |
| "Green" before the tag (record pass 4) | G19: the run for the tagged SHA `success`, `smoke` and `publish` `skipped`; a `fleet/v*` tag starts no run | FR50 needs the tag and the P2 evidence only; it does not read this repository's CI |
| Tag type and its SHAs (record pass 5) | P8, P2 (1), P7: `fleet/v0.2.0` is annotated; `ls-remote` prints two lines (tag object, peeled commit); Phase 3 records both; every comparison with a commit uses the peeled SHA, which equals the G19 run's `headSha` | FR50 (1), FR59, Phase 9 step 0: the same two-line read; the peeled SHA and the tag-object SHA each equal the recorded one |
| `@latest` read (record pass 5) | P2 (2): one read, one bounded wait of 300 seconds, one more read; stale twice is a deviation | FR50 (2): the same rule |
| Commit order in go-mcp-lib (record pass 5) | the Before-Phase-0 list no longer waits on go-mcp-lib's record push (E1 holds: the accepted amendment is on its `origin/main`) | cross-repository order: 0022's build first, then 0016's record passes staged by path, only `docs/README.md`'s 0016 hunk |
| Moved bytes (record pass 5) | C11: 4 test files carry the gofmt-sorted import line; C4 accepts exactly those moves | FR56 compares go-mcp-lib's `fleet/` with itself, and FR57 compares test names, so neither reads the moved bytes: no change |
| CI window (record pass 5) | E7: the coordinator holds every other stream's commits and pushes on `main` from Phase 1's commit until `fleet/v0.2.0` is pushed | no FR row: go-mcp-lib's Phase 9 does not read this repository's CI (FR50) |
| `fleet/go.mod` `go` line (record pass 5) | G21: `fleet-go-line` compares it with the root's line in CI; M4's `go-line` check | FR41 cites M4's `go-line` check; unchanged |
| Moved bytes, lint fixes (record pass 6) | C12: six behaviour-preserving lint fixes at the copy (section 13); C4 accepts exactly them beside C11's moves, checked by `fleet_copy_diff_check.py`; `fleet/CHANGELOG.md` names them | FR56 compares go-mcp-lib's `fleet/` with itself at the copy source commit and FR57 compares test names (none added, removed or renamed), so neither reads the fixed bytes. This record's expectation: go-mcp-lib 0016's "Moved bytes" row gains a line citing C12 for completeness; no FR row changes. It is a go-mcp-lib edit under that repository's own record, not made here |

Re-checked in record pass 5 (2026-12-15) against go-mcp-lib 0016's record pass 4, the same day: each row added above
matches that record's consistency table in substance, and FR50 and FR59 agree with P2 (1) and P7 as amended.

Re-checked in record pass 4 (2026-12-15) against go-mcp-lib 0016's record pass 3, the same day: each row above matches
that record's consistency table in substance, and every row here that names an FR row (E1 FR05, P2 FR50, P4 FR31 and
FR33, P5 FR60, P7 FR59, C9 FR56, C10 FR57, M6 FR08) agrees with that FR row as amended.

### 10. Record pass 3 (narrow), 2026-12-13

The final delta check of record pass 2 found that `no-old-path` (section 3) fails on any file under `fleet/` that
contains `github.com/maccavelli/go-mcp-lib/fleet`, while section 1 and row C9 required `fleet/CHANGELOG.md` to quote
that path, so the PLAN's "every case ok" could not pass. The owner ruled: "Reword the CHANGELOG entry".

* The CHANGELOG records the origin as "moved from go-mcp-lib's fleet module at commit <SHA>"; the SHA, the copy-source
  commit that rows X7, C9 and go-mcp-lib 0016 FR56 need, stays. Section 1, the `changelog-source` case and row C9 are
  annotated, not rewritten; `changelog-source`'s test and plants follow the new wording (row C9).
* `no-old-path` stays as decided.
* Correction, found in the same pass: section 7 and row P7 said a re-pointed tag "fails verification for every fresh
  fetch". `proxy.golang.org` keeps serving the cached original, so only a direct fetch fails. Both are annotated.
  go-mcp-lib 0016 FR59 carries the same sentence; the coordinator aligns it.

### 11. Record pass 4, 2026-12-15: re-grounded at `dcf4d44`, nested-module coverage made exact

The owner directed, 2026-12-15: "ground the madr/plans in facts and the current repo states. ensure the plans are
actionable, detailed, and comprehensive, grounded in the facts and the madr. ensure the madr is accurate and updated.
get positioned so we can execute this move." Records only: nothing was built, run, staged or tagged. Reads were file
reads, `git` queries, and one read-only `gh run list`.

Status of this pass: the decision of 2026-12-13 stays `accepted`. Rows G18, G19, G20, E5 and E6 are decided by facts and
standing rules quoted below. ~~Row G21 is **open**: this pass is `proposed` until the owner rules it, and Phase 1 does
not start before that.~~ *Record pass 5, 2026-12-15:* the owner ruled G21 (section 12); no row is open, and the whole
record, pass 4 included, is `accepted`.

**What changed since `7196cf1`** (13 commits to `dcf4d44`; `git diff --stat 7196cf1 HEAD`: 33 files):

| Subject | At `dcf4d44` | Effect on this record |
| :--- | :--- | :--- |
| Push state | `git status --short --branch`: `## main...origin/main`, clean. `origin/main` is `dcf4d44` | E2 and E5's "level with origin" holds at the time of reading; this pass's own commit, once made, must be pushed before Phase 0 (E5) |
| CI on `main` | `gh run list --branch main` (read only, 2026-12-15): the run for `dcf4d44` (run 49569239014) was `queued`; the latest completed run, for `7a49155` (run 49207562485), concluded `success` | E2 is not yet shown at the current head; Phase 0 reads the run for the head it finds (G19) |
| `smoke` job | `if: startsWith(github.ref, 'refs/tags/v')` (`ci.yml:270`, `7a49155`, 0045 T1): runs on root `v*` tag pushes only | a push of the move shows `smoke` `skipped`; G7 and P1 are annotated; G19 |
| `release`, `installer-check`, `publish` | `release` needs `[go, go-native, smoke, race]` (`:313`) with the `if:` at `:314-317`, which accepts a `skipped` smoke off a tag; `installer-check` `if:` `:413`; `publish` `if:` `:452-454`, reusable workflow `:460` | G8 holds; G18 |
| Contract checker | `scripts/ci_contract_check.py` pins `release`'s `if:` as the exact string `RELEASE_IF` (`:45-49`) and `needs` as a superset (`needs_check`, `:204-219`; case `release-tag-needs-smoke`, `:297`); 13 cases (`CASES`, `:290-304`); no case pins the job list or the `go` job's steps; `vulncheck-pinned` (`:230-242`) refuses any `govulncheck@` other than `v1.11.0` in `release` | fleet steps in existing jobs trip no existing case; a new job would change `release`'s `needs` and `if:` and is refused by G18; none of G11's cases exists yet |
| `Makefile` | +3 lines (`smoke-gate`, `.PHONY` `:35`, `GATE_ARGS` `:38`, target `:83-84`); recipe lines `test` `:64`, `race` `:67`, `fmt` `:70`, `vet` `:73`, `lint` `:81`; `GIT_VERSION` `:25` unchanged | citations re-made; G20 fixes the fleet lines |
| `go_pin_check.py` | unchanged since `7196cf1`. `one-go-mod` (`:152-154`) fails on any `go.mod` but the root's; its test case `one-go-mod` (`go_pin_check_test.py:254`) plants `internal/forks/hnsw/go.mod` (`:235`) and expects `{"one-go-mod", "stray-version"}`; `go-line` and `no-toolchain` read the root `go.mod` only (`:133-149`); `EXPECTED_SETUP_GO_STEPS = 4` (`:36`). CI runs only `--toolchain` (`ci.yml:58`) and `--assets` (`:343`), and `--toolchain` reads the root `go.mod` only | G14 annotated; the CI-visible check of `fleet/go.mod`'s `go` line is row G21 (~~open~~ ruled, record pass 5: the boundary case `fleet-go-line`) |
| `internal/testsafety` | `guard.go:231-243`; walks `fleet/` | G13 holds; the walk over `fleet/` is wanted (0043 E6) |
| `CLAUDE.md` | 0045's CL1: "Before a push to main that changes any file whose name does not end in `.md` … the gate passes at the commit being pushed, with a clean tree" on the three hosts; "This requirement starts at the first commit whose gate passed on all three hosts with no case blocked: not yet started" (0045 rows L21, L22; 0045 PLAN Phase 14 starts it) | row E6 |
| 0045 and 0049 still in progress | 0045 PLAN Phases 12 to 14 edit `scripts/magictools_smoke/`, `scripts/plants/0045-smokes.json` and `CLAUDE.md`, not `ci.yml` or the `Makefile`; 0049 PLAN is `in-progress` | no file overlap with this record's Scope; heavy runs on a host are serialised (E6) |
| Root tags | `v0.1.0` to `v1.6.0`; no `v1.7*`, no `v0.9.9`, no `fleet/*`. 0042 rows S13, S14 leave `v1.7.0` to the owner after 0045 | G19 |
| go-mcp-lib | `ce43c67`, level with origin; the 0016 amendment `accepted` on `origin/main` by `cd69f75`; `fleet/` last touched by `9695072`; 26 commits since `v0.1.0`; `git diff --stat fleet/v0.1.0 HEAD -- fleet`: `fleet/go.mod` only | E1 appears to hold (Phase 0 fetches first); C9's SHA would be `ce43c67…` today, not `9695072…`, with identical `fleet/` content |
| New path at the proxy | `go list -m -versions github.com/maccavelli/mcp-server-magictools/fleet` (default proxy and `GOPROXY=direct`): no version | M2 and P2 start from nothing |
| go-mcp-lib 0022 | `docs/decisions/0022-MADR-make-wsl-linux-preflight-role-non-required.md`, being built; the owner ruled, 2026-12-15: "do this: One clean option is 0022 first: it's small and a single preflight closes 0020. Phase 9 then edits the profile once, already at three roles." | go-mcp-lib 0016 FR62; section 8 step 3 annotated; this record's phases do not wait for it |

**Fleet legs** (row G20). Every Go step in CI and every Go recipe in the `Makefile` runs `./...` from the root, and
`./...` does not descend into a directory with its own `go.mod`; `gofmt -l cmd internal` names directories. So nothing
covers `fleet/` unless a line below names it. Each `Makefile` fleet line is the root line, run in `fleet/` with
`GOWORK=off`, and follows it in the same target; each CI fleet step sets `working-directory: fleet` and
`env: GOWORK: off`, except the two Python steps, which run from the root and set `GOWORK=off` in their own children.

| Gate | Root line now | Fleet leg, exact | Row |
| :--- | :--- | :--- | :--- |
| `Makefile` `test` | `:64` `go test -v -tags magictoolstestseam ./...` | `cd fleet && GOWORK=off go test -v -tags magictoolstestseam ./...` | G4, G17 |
| `Makefile` `race` | ~~`:67` `CGO_ENABLED=1 go test -race -count=1 -tags magictoolstestseam ./...`~~ *amended 2026-12-23 (section 16):* `:68` `CGO_ENABLED=1 go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...` | ~~`cd fleet && CGO_ENABLED=1 GOWORK=off go test -race -count=1 -tags magictoolstestseam ./...`~~ *amended 2026-12-23 (section 16):* `cd fleet && CGO_ENABLED=1 GOWORK=off go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...` | G5, G17 |
| `Makefile` `fmt` | `:70` `go fmt ./...` | `cd fleet && GOWORK=off go fmt ./...` | G17 |
| `Makefile` `vet` | `:73` `go vet ./...` | `cd fleet && GOWORK=off go vet ./...` | G17 |
| `Makefile` `lint` | `:81` `$(GOLANGCI_LINT) run -c $(FLEET_LINT_CFG) ./...` | `cd fleet && GOWORK=off $(GOLANGCI_LINT) run -c ../$(FLEET_LINT_CFG) ./...` | G4, G12, G17 |
| `Makefile:25` | `git describe --tags --always --dirty` | `git describe --tags --match 'v[0-9]*' --always --dirty` | G10 |
| `go` job, Gofmt | `:63` `gofmt -l cmd internal` | the same line, `gofmt -l cmd internal fleet` | G1 |
| `go` job, tidy | `:70-81` | a step "Go mod tidy is clean (fleet)" after it: the same script over `go.mod` and `go.sum` in `fleet/`, backups named `/tmp/fleet-go.mod.bak` and `/tmp/fleet-go.sum.bak` | G2 |
| `go` job, vet and test | `:83-87` | steps "Vet (fleet)" `go vet ./...` and "Test (fleet, cgo-free)" `CGO_ENABLED=0 go test ./...` after "Test (cgo-free, all packages)" | G3 |
| `go` job, consumer smoke | — | step "Fleet consumer smoke" `python3 scripts/fleet_consumer_smoke.py` after "Test (fleet, cgo-free)" | G7 |
| `go` job, lint | `:89-96`, three `make lint` calls | unchanged: reaches the `Makefile` `lint` fleet line under each GOOS | G4 |
| `go` job, boundary check | — | step "Fleet boundary check" after "Workflow contract" (`:125-129`): `python3 scripts/fleet_boundary_check_test.py` then `python3 scripts/fleet_boundary_check.py` | B1 to B5, G17, G21 |
| `race` job | `:217` `make race` | unchanged: reaches the `race` fleet line | G5 |
| `go-native` job | `:245-252` build, vet, test | steps "Build (fleet)" `go build ./...`, "Vet (fleet)" `go vet ./...`, "Test (fleet)" `go test ./...` after "Test"; then "Fleet consumer smoke" twice, `if: runner.os != 'Windows'` with `python3 scripts/fleet_consumer_smoke.py` and `if: runner.os == 'Windows'` with `python scripts/fleet_consumer_smoke.py` (the Windows interpreter name of `:258`) | G6, G7 |
| `release` job | `:345-355` asset scan | step "Fleet source has no called vulnerable code" after it: `"$(go env GOPATH)/bin/govulncheck" ./...` (the binary `:348` installs; no second `govulncheck@`) | G16 |
| `smoke`, `installer-check`, `publish` | — | none | G7, G8 |

**Decided in this pass, from facts and standing rules**:

* G18: no new CI job for the module. `release-tag-needs-smoke` pins `release`'s `if:` exactly, so a job added to
  `release.needs` needs a 0045 contract change, and a job with its own setup-go breaks `ci-go-source`'s 4 (0042 S2).
* G19: "green" for E2 and P1 means the CI workflow run whose `headSha` is the pushed commit concluded `success`, with
  `smoke` and `publish` `skipped` (0045 T1, T2). A `fleet/v*` tag starts no run (`on.push.tags` is `v*`, `ci.yml:6-7`;
  with both `branches` and `tags` filters a tag push is matched against `tags` only). The move cuts no root `v*` tag;
  `v1.7.0` stays 0042's. A root tag placed later on or after the move's commit runs `smoke` against a binary with no
  fleet code (B3), and `git describe --match 'v[0-9]*'` keeps the local version string on the root tag (G10).
* G20: the fleet legs above, exactly.
* E5: Phase 0 needs `main` level with `origin/main` after `git fetch origin`. Unpushed commits are the owner's to push
  first; a `.md`-only push is exempt from CL1, any other follows E6.
* E6: each push of this record follows `CLAUDE.md` as it reads at that push. Phase 1's and Phase 2's commits are pushed
  together at Phase 3, a push that changes non-`.md` files. If CL1 still says "not yet started", the push follows the
  current rules. If it names a commit, the push waits until `make smoke-gate` passes at the commit being pushed, with a
  clean tree, on this macOS machine (`run-heavy -- make smoke-gate`), the Linux machine (`run-on-host --need linux
  --no-wsl -- make smoke-gate`) and the Windows laptop (`run-on-host --need windows -- python scripts/smoke_gate.py`).
  A gate that fails is a deviation for the owner; an exit 3, or exit 2 with `stale-marker`, stops all work against
  the service as `CLAUDE.md` says. That gate is the only way a built binary of this module runs on the owner's
  machines in this plan. No heavy run of this plan shares a host with a running smoke gate (0045 L17).

**~~Open, for the owner~~ Ruled, 2026-12-15, option (a)** (G21; record pass 5, section 12; the text below is pass 4's,
kept as written). A CI step checks the root `go.mod`'s `go` line (`ci.yml:57-58`,
`go_pin_check.py --toolchain`); nothing in CI checks `fleet/go.mod`'s. M4's check, `go_pin_check.py` default mode, does
not run in CI (0042 S24). `ci.yml` and the `Makefile` set no `GOTOOLCHAIN`, so under Go's default (`auto`) a later edit
raising `fleet/go.mod` to `go 1.27.6` is expected to make the fleet steps fetch and use that toolchain rather than
fail; no check names the drift. (Not run in this pass: Phase 0 confirms the behaviour in a scratch module.) Options:

* (a) *Recommended:* a boundary-check case `fleet-go-line`: `fleet/go.mod`'s `go` line equals the root `go.mod`'s, and
  `fleet/go.mod` has no `toolchain` line; it runs in CI with the boundary step. Cost: one more case, test and plant,
  overlapping `go_pin_check.py`'s local `go-line` and `no-toolchain`.
* (b) `go_pin_check.py --toolchain` also reads `fleet/go.mod` when present, and fails when the running Go differs from
  either. Cost: changes the one mode of a 0042 script that runs in CI, so R3's note on 0042 grows to cover S1's
  `--toolchain` behaviour.
* (c) Leave M4 to the local default mode, run in Phase 2 and by hand. Cost: a drift of `fleet/go.mod`'s `go` line
  can reach `main` unflagged, with the fleet steps on another toolchain than the root steps.

### 12. Record pass 5, 2026-12-15: four owner rulings on the second missing-case review

A second missing-case review of this record, its PLAN and go-mcp-lib 0016's amendment (coordinator session scratch, not
committed) found one import-order defect in the moved bytes (C11), one CI hazard (E7), one tag-type ambiguity (P8), the
open row G21, two items needing no ruling and one nit. Records only: nothing was built, run, staged or tagged. Facts
re-read for this pass: the 4 import blocks in go-mcp-lib's `fleet/` (cited in section 2); `.github/workflows/ci.yml`
`:11-15` (the concurrency group at `:14`, `cancel-in-progress: ${{ github.ref_type != 'tag' }}` at `:15`; the owner's
review cited `:12-14`, off by one line at `dcf4d44`) and `:125-129` ("Workflow contract"); this repository still at
`dcf4d44`; go-mcp-lib's local `main` at `c070de7` (`git diff --stat ce43c67 c070de7 -- fleet` empty).

**The rulings**, each quoted verbatim, owner, 2026-12-15:

| ID | Subject | Ruling | Recorded as |
| :--- | :--- | :--- | :--- |
| C11 | Import sort after the path rewrite | "Let gofmt re-sort (Recommended)" | row C11; section 2 and rows C1, C3, C4, G1, G12 annotated |
| E7 | The CI window of the move's push | "Freeze other streams (Recommended)" | row E7 |
| P8 | Type of the tag `fleet/v0.2.0` | "Annotated (Recommended)" | row P8; section 7 and rows P1, P2, P7, G19 annotated |
| G21 | A CI check of `fleet/go.mod`'s `go` line | "fleet-go-line case (Recommended)" | row G21 (was open); section 3 gains the case |

* **C11.** The rewrite of the 5 test files' imports puts `github.com/maccavelli/mcp-server-magictools/fleet/<pkg>` after
  the `github.com/maccavelli/go-mcp-lib/…` lines in 4 of them, so `gofmt -l` lists them and the `go` job's gofmt step
  (G1) would fail. The move runs `gofmt -w` over exactly those 4 files (section 2). C4's review accepts exactly those 4
  moved import lines and nothing else.
* **E7.** `ci.yml` cancels an in-progress run when a newer push lands on the same ref (`:14-15`), and Phase 1's commit
  alone is red at the "Workflow contract" step (`:125-129`), so Phase 1 and Phase 2 are pushed together (E6). A push by
  any other stream to `main` while the move's run is in flight cancels it, or is cancelled by it, and leaves no run for
  the pushed commit. From Phase 1's commit until `fleet/v0.2.0` is pushed, the coordinator holds every other stream's
  commits and pushes on this repository's `main`; 0045 Phases 12 to 14 and 0049 wait. Phase 0's reading holds only
  while nothing else lands first (E5), so the coordinator also pushes nothing between Phase 0 and Phase 1's commit; a
  push that did land shows in E7's check and is a deviation for the owner, not a silent rebase of Phase 0's evidence.
* **P8.** The root tags are annotated, so `fleet/v0.2.0` is too. For an annotated tag `git ls-remote` prints the tag
  object's SHA, not the commit's, so a comparison of that SHA with the G19 run's `headSha` could never match. Every
  comparison uses `git rev-parse fleet/v0.2.0^{commit}`, and the record keeps both SHAs.
* **G21.** Option (a) of section 11. The case is `fleet-go-line` in `scripts/fleet_boundary_check.py` (section 3); the
  comparison is with the root `go.mod`'s line as read, not a literal, so a later raise of the root's pin fails CI until
  `fleet/go.mod` follows. Options (b) and (c) are not taken; `go_pin_check.py --toolchain` stays root-only.
* **Not ruled, written in as the review proposed.** *P2(2):* `@latest` waits once, 300 seconds (section 7). *Commit
  order in go-mcp-lib:* the index there already holds 0022's staged build; 0022's build is committed first, then 0016's
  record passes, staged by path with only `docs/README.md`'s 0016 hunk. The PLAN's "Before Phase 0" list drops
  "go-mcp-lib's record push": E1 already holds, since the accepted amendment is on go-mcp-lib's `origin/main`
  (`cd69f75`), and go-mcp-lib's later record passes gate nothing here.
* **Nit** (go-mcp-lib 0016): Phase 9's row-to-check map lacked FR06 to FR08, FR30, FR32 and FR40 to FR43, and FR21 had
  no plant; both are fixed there in its record pass 4.

**Status.** Record pass 5 has no open row. The whole record, passes 1 to 5, is `accepted`; the decision of
2026-12-13 was never changed. The PLAN stays `proposed` until the owner approves it and says `proceed`.

### 13. Record pass 6, 2026-12-15: six lint fixes at the copy (Deviation 1)

Phase 0 pass 1 of the PLAN stopped at G12: in the scratch move (source `ce43c6728f33e2293aef3927bf221a194060f0b0`, six
rewrites, `gofmt -w` of 4 files), `golangci-lint` v2.15.0 with the root `.golangci.yml` finds 6 issues in `fleet/`, the
same 6 under linux, windows and darwin; the root module lints clean with the same binary and config. The three
resolutions were put to the owner; the owner ruled, 2026-12-15: "Fix at the copy, in 0048 (Recommended)". Option 2 (fix
in go-mcp-lib first) and option 3 (a path exclusion in `.golangci.yml`, a workaround) are not taken. Records only: no
build, run, staging or tag; the source was read at `ce43c67` with `git show`. The config matters to three of the fixes:
`errcheck` runs with `check-blank: true`, so `_ = f()` on an error is itself a finding, and `_test.go` files are excluded
from `errcheck`, `goconst`, `revive` and `gocritic` only (not `errorlint`).

The fixes are decided in row C12. Per site, with the source text read at `ce43c67`:

* **Site 1, `fleet/diagnostics/buffer.go:102`** (`Buffer.init`): `b.options, _ = BufferOptions{}.resolved()`, commented
  "The zero options always resolve." Ignoring the error does not hide a real failure: `resolved` returns an error only for a
  negative bound (none in the zero value) or for `MaxLineBytes < 64` or `>= MaxBytes`; with the zero value `MaxBytes` becomes
  `DefaultMaxBytes` (2 MiB, `2<<20`) and `MaxLineBytes` becomes `min(DefaultMaxLineBytes, MaxBytes-1)`, that is
  `min(65536, 2097151) = 65536`, which is at least `minLineBytes` (64) and below `MaxBytes`. So the branch is unreachable
  and no row is open; the check is made explicit. The fix keeps every reachable behaviour.
* **Sites 2 to 4, `fleet/recall/recall.go:264`, `:273`, `:284`** (`Client.serve`): `_ = session.Close()` (the lost race with
  `Close`), `_ = session.Wait(ctx)` (in the goroutine that signals `ended`) and `_ = session.Close()` (after `withdraw`).
  All three are best-effort cleanup on a session already finished or failed; `serve` returns a bool, and the caller has no
  recovery, so there is no error-return path to join. Logging would add a line to the logger's output (an observable change),
  and `_ =` is the finding under `check-blank`, so the fix is a one-line package helper `ignoreErr(error)` whose body is empty,
  called as `ignoreErr(session.Close())` and `ignoreErr(session.Wait(ctx))`, with a comment saying why the error is dropped.
* **Site 5, `fleet/diagnostics/tool.go:97`** (`RegisterTool`): the `"type"` key appears 3 times in the input schema literal
  (`:97`, `:100`, `:104`). The fix is a package-level `const schemaTypeKey = "type"` used at all three, so `goconst` stops
  counting a repeated literal; the map keys, and so the JSON schema, are the same.
* **Site 6, `fleet/recall/recall_test.go:633`** (`chainMentions`): `switch wrapped := err.(type) { case interface{ Unwrap()
  []error }: … default: return chainMentions(errors.Unwrap(err), text) }`. The fix is `errors.As` against a `multi
  interface{ Unwrap() []error }` target; on a match, loop over its children and return false when none mentions the text,
  otherwise fall through to `chainMentions(errors.Unwrap(err), text)`. For a chain whose top error is the joined error
  (the case `TestServerErrorBodyClassified` and the other callers build) the result is the same. For a chain whose first
  error wraps a joined error deeper in, `errors.As` finds that inner joined error where the type switch recursed one
  `Unwrap` at a time, and so skips the `Error()` text of the single-wrapping errors between them; that differs from the
  source only if such an intermediate error's text omits its cause's, which the library's wrappers and the test's chains do
  not do (assumption: Phase 2 runs all 35 tests, which pin the helper's callers, and does not otherwise prove it). The
  helper is a boolean predicate used only in tests.

**Consequences for other claims.** go-mcp-lib's `fleet/` is untouched, so its FR56 (tree compared with itself at the copy
source) and FR57 (test names) read nothing that C12 changes; C10's 35 test names are unchanged (no `func Test*` is added,
removed or renamed). Exported API: none changes. The module's behaviour: none changes. `fleet/CHANGELOG.md` records the
six fixes (section 1).

### 14. Record pass 7, 2026-12-15: plants `plant.py` could not judge (Deviation 2)

Phase 1 pass 1 of the PLAN found two gaps between the PLAN's text and what the checks can show (PLAN Deviation 2):
two boundary cases assert absences that already hold on HEAD, and five plants could not be judged by
`scripts/plant.py`, which counted a plant caught only on a `FAIL <case>` line or a `--- FAIL` test line and planted only
by replacing an anchor in an existing file. They were held in the plants file under `by_hand`. The owner ruled,
2026-12-15: "Amend (a), automate (b)".

* **(a)** The PLAN's Phase 1 step 1 is amended: `root-not-requiring-fleet` and `no-go-work` are `ok` on HEAD by design,
  and their red-first evidence is their plants. No check changes.
* **(b)** This widens the record's scope by one shared harness: `scripts/plant.py` (shared with 0045, whose plant file
  `scripts/plants/0045-smokes.json` must keep working unchanged, 0045 row P1d) gains five additions, each optional and
  each leaving every existing case's meaning as it was:
  * an `expect` judge, `{"exit": "nonzero" | "any", "line": "<regular expression>"}`, for a command that prints no
    `FAIL <case>` line: caught when an output line matches and, unless `exit` is `any`, the command exited non-zero
    (gofmt's file list, golangci-lint's findings);
  * `"edits": []` with a `command`: a plant with no edit, where the plant is the command's own arguments (P2's
    `--version fleet/v0.9.9`);
  * a new-file edit, `{"file": "<path>", "create": true, "content": "<text>"}`: the file must not exist in the scratch
    copy, is written for the case and removed after it (G17's `go.work`);
  * `cwd`, a directory of the scratch copy to run the command in, and `env`, extra environment variables (the fleet
    lint, which runs in `fleet/` with `GOWORK=off` and a `GOOS`).

  The five `by_hand` plants become `plant.py` cases and `by_hand` is removed: C12 (b) and C11 through `expect`, P2 with no
  edit, G17's `go.work` as a new file, and G10's nearer-tag experiment as a test case of
  `scripts/fleet_boundary_check_test.py` (a temporary repository with `v1.0.0`, one commit and a nearer `fleet/v0.2.0`,
  where the check's own `git describe` command must print `v1.0.0-1-g…`), planted by weakening that command. Row G22
  decides it.

### 15. Record pass 8, 2026-12-15 (accepted): C10 as a committed script, and the stale "0016" comments

The owner, 2026-12-15, on the follow-ups the build recorded (PLAN, Phase 2 coordinator additions and Phase 4): "scope
and spec these". Two are this record's: C10's comparison, which ran as a scratch helper, and three comments under
`fleet/` that cite "0016", go-mcp-lib's record number, which in this repository names
[0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md](0016-MADR-stop-the-pid-file-cleanup-signalling-a-live-store-holder.md).
Records only: nothing was built, run, staged or tagged for this pass.

**Status of this pass.** The decision of 2026-12-13 and record passes 1 to 7 stay `accepted`, and the PLAN's Phases 0
to 4 stay `implemented`. Rows AF1 to AF11 are this pass's (the end of the state table). The owner ruled AF2 and AF6 on
2026-12-15 and the missing-case review of the same day added two corrections to AF1 (its four untested behaviours and
a moved test, written into AF1), so no row is open. This pass was accepted by the owner on 2026-12-15 ("Accept all; I commit (Recommended)"), and the
PLAN's Phase 5 waits for the owner's `do phase 5`.

**Facts, read at HEAD `c3bb6b2` on 2026-12-15.**

* **The helper.** The scratch `c10_compare.py` (session scratch, not committed; its runs are the PLAN's Phase 2 step 4
  and Phase 3 step 6) takes `--source` (an extracted `git archive ce43c67… fleet`) and `--target` (a `fleet/`), collects
  `^func (Test\w*)\(` names from every `*_test.go`, and FAILs on a name missing from the target, a target name outside
  the source minus five (`TestCoreClosureExcludesFleet`, `TestFleetModuleRequiresRoot`, `TestLegacyServerCalls`,
  `TestLegacyServerRestart`, `TestMain`), a duplicate, or a source-minus-five count other than 35. It does not check
  the source's own count (40), it reads files with no error handling (an unreadable file ends the run), and it reads
  no environment variable.
* **The source after go-mcp-lib's removal.** go-mcp-lib's 0016 Phase 9 (running, under go-mcp-lib's own record)
  deletes `fleet/` from its `main`. The C9 commit `ce43c6728f33e2293aef3927bf221a194060f0b0` stays in that history, so
  `git -C <go-mcp-lib> archive ce43c67… fleet` keeps working wherever a clone holds the commit; CI here checks out
  only this repository.
* **The copy-diff check.** `scripts/fleet_copy_diff_check.py` (C12) compares a target `fleet/` with the C9 source
  through an exact table; its docstring (`:22`) says it runs by hand, not in CI. Its plants in
  `scripts/plants/0048-fleet-move.json:96-99` run it with `--target fleet`, the scratch tree's working copy.
* **The comments.** `fleet/orchestrator/orchestrator.go:5` (package comment): "Under 0016 FA17 the signal travels only
  in the result's _meta"; `fleet/recall/recall_test.go:572`: "N3 (0016 cross-phase review)"; `:645`: "Item 7 (0016
  cross-phase review)". All three were carried byte for byte from go-mcp-lib at C9 (C1, C4). Three more lines cite
  go-mcp-lib's row FA17 with no record at all: `fleet/doc.go:11` ("(FA17)"), `fleet/orchestrator/orchestrator.go:27`
  and `fleet/orchestrator/orchestrator_test.go:71`. No other `0016` appears under `fleet/`, and no other go-mcp-lib row
  id appears in its Go files.
* **The tag.** `fleet/v0.2.0` (tag object `3f478f9…`, commit `f26781a…`) is published and immutable (P7); its zip
  carries the three comments. `fleet/CHANGELOG.md` has one entry, v0.2.0, and says "Each tag `fleet/vX.Y.Z` has an entry
  here"; `changelog-source` requires the phrase "moved from go-mcp-lib's fleet module at commit" and the C9 SHA to
  appear once each in the file.

**AF2, decided: what the committed C10 script compares from now on.** The owner, 2026-12-15: "C9 source vs the tag
(Recommended)", option 1 below. The script compares go-mcp-lib's source at `ce43c67`, read from its history, with the
`fleet/v0.2.0` tag's `fleet/`, by package directory and test name, and runs by hand. The working-tree run is dropped.
Options considered, recommended first:

1. *Recommended, ruled:* **the copy at the tag.** `--source` is C9's `fleet/`, `--target` the tag's `fleet/`, exact
   equality of (package directory, test name) pairs; the PLAN runs it against `git archive fleet/v0.2.0 fleet` only. It
   reproduces C10's proof at any time and is untouched by later `fleet/` work. Cost: it guards nothing after the next
   test is added to `fleet/` (0044, 0046), and it is not run against the working tree (the working-tree run of the
   first draft is dropped by the ruling).
2. **A living guard of the 35 names.** The script carries the 35 names as a constant, proven once against C9's
   source, and checks that each is still declared under the working tree's `fleet/` (new tests allowed); it needs no
   go-mcp-lib source, so it runs in CI's "Fleet boundary check" step. Cost: a 0045 contract change (the step's pinned
   commands, `fleet-boundary-step`) and a `ci.yml` edit; every later rename or removal of a carried test needs this
   record amended; the constant must itself be pinned against C9.
3. **Both modes.** Option 1's source mode by hand, and option 2's embedded mode in CI. Cost: both costs, and two
   modes to test and plant.

**AF6, decided: the three bare `FA17` citations.** The owner, 2026-12-15: "Fix with AF5 (Recommended)", option 1
below: all six citations are fixed in Phase 5, the three "0016" lines (AF5) and the three `FA17` lines, and each names
go-mcp-lib's record by repository and full filename, go-mcp-lib `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`.
The `FA17` lines name a go-mcp-lib row with no record, which the rule "cite another repository's record by repository
and filename" (`CLAUDE.md`, Records) does not meet, though they collide with no record of this repository. Options
considered, recommended first:

1. *Recommended, ruled:* **fix them in the same change as AF5.** Each becomes "row FA17 of go-mcp-lib's
   `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`", written out on every one of the three
   lines (`orchestrator.go:27` does not point at the package comment instead: the ruling is one name per citation).
   Cost: three more comment lines, two more files in the diff, and three more expected copy-diff lines (AF8).
2. **Fix only the three "0016" lines.** Cost: three citations stay without a record.
3. **Fix the three "0016" lines now and the `FA17` lines in the next record that edits those files** (0044 or 0046).
   Cost: the defect waits for unrelated work and must be carried in that record's scope.

### 16. Amendment, 2026-12-23: one measured `-timeout` on both `race` lines (0044 P5)

An amendment made under another record's phase:
[0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-PLAN-build-hfsc-into-fleet-as-the-large-content-engine.md),
Phase P5, passes 4 and 5. Rows G5 and G20 and section 11's "Fleet legs" table are annotated. No other row changes.

**Why.** P5 adds `fleet/hfsc/hfscmcp`, whose G4 and G7 tests (rows of
[0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md](0044-MADR-build-hfsc-into-fleet-as-the-large-content-engine.md))
move objects up to 12.5 MB. The owner ruled on 2026-12-23 that those transfers are bounded only by `go test
-timeout` ("Bound large transfers by go test -timeout (Recommended)"). `make race` set no `-timeout`, so the bound was
`go test`'s default of 10 minutes per test binary. Under `-race` on the Linux machine, G4 alone took 417.63 s and the
`hfscmcp` binary hit that default.

**Owner rulings, 2026-12-23, verbatim.**

* "Explicit -timeout on the fleet race line": an explicit `-timeout` on `make race`'s fleet line, sized from a measured
  `-timeout 0` run on the Linux machine. 0044's PLAN lists "a widened timeout" among the workarounds that are never
  offered, and the owner chose this knowing it. It is the owner's decision.
* "Same -timeout on both race lines (Recommended)". The option read: "The root and fleet race lines (Makefile:68 and
  :69) both get the measured -timeout, so the fleet line stays 'the root line run in fleet/'. Dated amendment to
  0048's G5/G20 and section 11; update the check's table, its fixture and two 0048 plant anchors. The root race run's
  bound changes too." The second ruling followed from G20. A `-timeout` on the fleet line alone fails
  `makefile-modules`, because G20 wants each fleet line to be the root line run in `fleet/`, exactly.

**Decided.** Both `race` lines carry `-timeout 30m`, after `-count=1`:

* `Makefile:68`: `CGO_ENABLED=1 go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...`
* `Makefile:69`: `cd fleet && CGO_ENABLED=1 GOWORK=off go test -race -count=1 -timeout 30m -tags magictoolstestseam ./...`

The value is one for both lines, sized with clear headroom from a measured `-timeout 0` run of both lines under
`-race` on the Linux machine. ~~*Not yet set, 2026-12-23:* the measuring run in 0044 PLAN P5 pass 5 found `hfscmcp`'s
`TestLinkShape` hung, so nothing was measured and the `Makefile` is unchanged. The value goes here and into rows G5
and G20 when a measurement completes.~~ *Set 2026-12-23 (0044 PLAN P5 pass 6):* measured with `-timeout 0` under
`-race` on the Linux machine, the root line took 122.5 s and the fleet line 616.5 s; the slowest test binary was
`fleet/hfsc/hfscmcp` at 558.2 s, after G4 and G7 were trimmed by the owner's ruling "Trim G7 and G4 (Recommended)".
`go test -timeout` bounds each test binary, so 30 minutes is about 3.2 times that binary, and both lines together
stay far inside `run-heavy`'s 7,200 s job limit.

The fleet line is still the root line, run in `fleet/` with `GOWORK=off`. G20's rule and `makefile-modules`' exact
comparison stay as they were. Only the two strings in `MAKEFILE_LEGS` (`scripts/fleet_boundary_check.py`), the
`MAKEFILE` fixture of `scripts/fleet_boundary_check_test.py` and the G5 plant's anchor in
`scripts/plants/0048-fleet-move.json` change with the lines. ~~The G17 plant's anchor, `cd fleet && CGO_ENABLED=1
GOWORK=off go test -race`, is a prefix of the new line and still matches once, so it is unchanged.~~ *2026-12-23 (0044
PLAN P5 pass 6):* the G17 plant's anchor also carries `-count=1 -timeout 30m`, as the ruling's "two 0048 plant
anchors" says; its plant is unchanged in meaning (`GOWORK=off` dropped from the fleet line). CI is unchanged.
The `race` job still runs exactly `make race` (`ci_contract_check.py` CC7), so it picks up the bound.

**Consequences.**

* Good, because no wall-clock bound shorter than the measured run decides `make race`, and the fleet line stays the
  root line run in `fleet/`.
* Bad, because a hang anywhere under `make race`, in the root module or in `fleet/`, is now reported at the new bound
  instead of at 10 minutes. The root race run's bound changes with the fleet's, as the ruling says.
* Neutral, because two records outside this one quote the root race command without a `-timeout`:
  [0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md](0037-MADR-retire-the-proxy-call-history-writer-and-gate-data-races-in-ci.md)
  row G1, and `docs/guides/testing-and-process-safety.md:65`. Neither is in 0044 P5's files, so both are left as
  follow-ups for the owner.

### State table

Every decided row names its test or check. The PLAN sees each fail on a planted defect, in a scratch copy, before it
counts. An open row keeps this record `proposed`.

| ID | Condition | Outcome | Test or check |
| :--- | :--- | :--- | :--- |
| M1 | Packaging | decided (0043 D1; owner direction 2026-12-11) — N1, nested module `github.com/maccavelli/mcp-server-magictools/fleet` in `fleet/` | `module-path`; plant: go-mcp-lib's module path restored |
| M2 | First version at the new path | decided (owner ruling, 2026-12-13: "Start at v0.2.0") — `fleet/v0.2.0`; no `fleet/v0.1.x` at the new path; `fleet/CHANGELOG.md` opens with v0.2.0 | Phase 3: `git tag --list 'fleet/*'` lists only `fleet/v0.2.0`; `fleet_consumer_smoke.py --version fleet/v0.2.0` ok |
| M3 | The fleet module's core requirement | decided — go-mcp-lib `v0.1.0`, a released tag, no `replace`; indirect set as listed in section 1, final lines from `go mod tidy` | `requires-core-tag`, `no-replace`; plants: a pseudo-version, the `replace` restored; the fleet tidy step (G2) |
| M4 | The fleet module's `go` line | decided — `go 1.27.5`, no `toolchain` line. *Record pass 5 (G21):* equal to the root's `go` line at every commit | `go_pin_check.py` `go-line`, `no-toolchain` over `fleet/go.mod` (G14); plants: `go 1.27.0`, a `toolchain` line. *Record pass 5:* and, in CI, `fleet-go-line` (G21) with its three plants |
| M5 | The root module during S1 | decided — root `go.mod`, `go.sum` and package list unchanged; no root import of fleet | `root-not-requiring-fleet`; plant: a `require` of the fleet module in a scratch root `go.mod`; Phase 2 `git diff --exit-code -- go.mod go.sum` exit 0 |
| M6 | Licence of the moved sources (0043 D5, D7 item 9) | ~~**open**~~ decided (owner ruling, record pass 2: "Root LICENSE, checked in the zip (Recommended)") — Apache-2.0 from the repository's root `LICENSE`, which Go's module zip for a subdirectory module is expected to carry when the subdirectory has none; no `fleet/LICENSE`. If the zip lacks it, Phase 3 stops as a deviation for the owner. (Pass 1 options: (a), this ruling; (b) a copy in `fleet/`; (c) another licence.) | Phase 3 zip read (P3); plant: the same read over a scratch zip with `LICENSE` removed prints `FAIL` |
| C1 | The moved tree | decided — ~~21 files; 8 module-path rewrites (E1)~~ 17 files; 6 module-path rewrites (record pass 2: E1's 8 less `legacy_test.go` and `go.mod.txt`); old prefix absent. *Record pass 5 (C11):* "byte for byte" is the source's bytes plus the rewrites plus the `gofmt -w` of 4 test files (section 2). *Record pass 6 (C12):* plus the six lint fixes of C12 | `no-old-path`; plant: one old import restored in a test file; Phase 2: `git ls-files fleet` lists the ~~21~~ 17 moved files and `fleet/CHANGELOG.md`, nothing else |
| C2 | `closure_test.go` | decided — not carried; B1 to B3 replace its two tests | the B1 to B3 plants below |
| C3 | Comments that cite FA16 | decided — `fleet/doc.go`'s comment and `fleet/go.mod`'s `replace` comment rewritten or removed; comment only | `no-old-path` (`FA16 option A`); plant: the old comment restored; `gofmt -l fleet` empty (*record pass 5, C11:* it is empty only after the `gofmt -w` of the 4 test files; C11's plant is this check's plant too) |
| C4 | Production logic | decided — unchanged. *Record pass 6 (C12):* no production behaviour changes; production text differs from the source at exactly C12's sites 1 to 5 (3 files), and the one test helper at site 6 | Phase 2: `git diff --no-index --stat` between a scratch copy of go-mcp-lib's `fleet/` at the ~~Phase 0 head~~ C9 commit (record pass 4: the same commit, named by C9) and `fleet/` lists only the files of C1 and C3 and `go.sum`; reviewed line by line. *Record pass 5 (C11):* the review accepts, in the 4 test files of section 2, exactly the moved import line and the one-line path rewrite, and in no other file anything beyond C1 and C3; any other changed line is a FAIL. *Record pass 6 (C12):* the review is mechanical: `scripts/fleet_copy_diff_check.py` (C12) accepts, beside the above, only C12's six fixes, and any other changed line is a FAIL |
| C5 | go-mcp-lib's gate wiring, inventory, docs and tag | decided — none moves; removed by go-mcp-lib's own record; the tag stays | Phase 0 E5a plant (an `internal/` import refused by the compiler) recorded; `git ls-files` shows no go-mcp-lib script copied |
| C7 | The legacy recall fixture, a go-sdk v1.6.1 server in `testdata` | ~~**open**~~ decided (owner ruling, record pass 2: "consider this greenfield, …", quoted in section 9) — not carried: `recall/legacy_test.go` (`TestMain`, `TestLegacyServerCalls`, `TestLegacyServerRestart`) and `recall/testdata/legacyrecall/{go.mod.txt,go.sum.txt,main.go.txt}` stay out of `fleet/`. `recall`'s dual-era claim is not proven against a real old-era server here; no backward-compatibility work replaces it. No allowlist entry (G13), no 0010 note (R1), no fixture-line allowance (G14). (Pass 1 options: (a) keep; (b) emulate; (c) drop, this ruling.) | Phase 2: `git ls-files fleet` names no `legacy_test.go` and no `testdata/legacyrecall`; the PLAN's carried-test comparison (C10) passes; plant: `legacy_test.go` restored in a scratch copy makes that comparison print `FAIL` naming `TestLegacyServerCalls`, `TestLegacyServerRestart` and `TestMain` |
| C10 | The carried test set (record pass 2, X6) | decided — exactly 35 `func Test*` move: diagnostics 12, orchestrator 6, recall 15 (`TestExtractKeepsDataBytes` and the 14 of `recall_test.go`), stdio 2. Of go-mcp-lib's 40, the 2 closure tests are replaced by B1 to B3 (C2) and the 3 of `legacy_test.go` are dropped (C7); no `TestMain` remains. *Record pass 8 (accepted):* the comparison is committed as `scripts/fleet_carried_tests_check.py` (AF1); what it compares from now on is AF2 (decided: C9's source against the tag's `fleet/`, by package directory and test name) | Phase 2 and Phase 3: a Python comparison of the `func Test*` names under `fleet/` (at the tag, in Phase 3) with go-mcp-lib's list at the C9 commit minus those five names prints no difference; plant: one carried test deleted in a scratch copy, and the comparison prints `FAIL` naming it |
| C8 | `get_internal_logs` in two places in source | out of scope — different servers, no conflict at S1; S4 reconciles it (0043) | — |
| C9 | The copy source commit (record pass 2, X7, K4) | decided — the files are copied from one go-mcp-lib commit: `origin/main` at Phase 0, after E1 holds. Its full 40-character SHA is recorded in the PLAN's Phase 0 and Phase 2 entries and in `fleet/CHANGELOG.md`'s v0.2.0 entry (~~"moved from `github.com/maccavelli/go-mcp-lib/fleet` at commit <SHA>"~~ *record pass 3, owner ruling "Reword the CHANGELOG entry":* "moved from go-mcp-lib's fleet module at commit <SHA>", with no old import path, so that `no-old-path` holds); go-mcp-lib 0016 FR56 reads the SHA from there | `changelog-source` (matches the pass 3 wording); Phase 2: the CHANGELOG SHA equals the execution record's, `git -C <go-mcp-lib> merge-base --is-ancestor <SHA> origin/main` exit 0, and C4's diff is taken against `git -C <go-mcp-lib> archive <SHA> fleet`; plants: the SHA shortened to 7 characters (`changelog-source` FAIL), the entry reworded without "at commit " before the SHA (`changelog-source` FAIL), the entry carrying the full old import path (`changelog-source` and `no-old-path` both FAIL), a SHA of a scratch commit not on `origin/main` (`merge-base` exit 1) |
| B1 | Fleet requires the core by `replace` or an untagged version | decided — the check fails | `requires-core-tag`, `no-replace` (plants under M3) |
| B2 | A fleet package imports a MagicTools package outside `/fleet` | decided — the check fails, whether `go list` errors (no requirement) or lists the package (E5b's require and replace) | `no-host-import`; plant: E5b, a scratch `require`, `replace` and import of `internal/redact` |
| B3 | The root requires the fleet module | decided — the check fails until the S4 record amends the case (0044 L8) | `root-not-requiring-fleet` (plant under M5) |
| B4 | Fleet imports a go-mcp-lib `internal/` package | decided — refused by the compiler at the new path; no case | Phase 0 rerun of E5a: compile error "use of internal package … not allowed" |
| B5 | A fleet package or test imports go-sdk directly (record pass 2, X2, X3) | decided — the check fails from S1, not only from S4: 0044 phase PS and 0046 step 1 build in `fleet/` before S4, and the HFSC source to be copied imports go-sdk (`internal/util/hfsc/dispatch.go`). Build-tagged files are included (`magictoolstestseam`, `debuglive`, `launchdlive`), under linux, darwin and windows. go-sdk reached through go-mcp-lib passes | `no-direct-go-sdk`; plants: a scratch fleet test importing `github.com/modelcontextprotocol/go-sdk/jsonrpc`; the same import in a `//go:build magictoolstestseam` scratch test; a `//go:build somenewtag` line under `fleet/` |
| G1 | gofmt in CI | decided — `gofmt -l cmd internal fleet` (*record pass 5, C11:* clean after the move's `gofmt -w`) | `ci_contract_check.py` `fleet-gofmt`; plant: `fleet` dropped from the step |
| G2 | Tidy check in CI | decided — a second step in `fleet/` | `fleet-tidy`; plant: the step removed |
| G3 | Vet and test in the `go` job | decided — both run in `fleet/`, cgo-free | `fleet-vet-test`; plant: the test step's `working-directory` removed |
| G4 | Lint under three GOOS | decided — the `lint` target's second line, reached by the existing three `make lint` calls | `makefile-modules`; plant: the `lint` target's fleet line removed; Phase 2 `make lint` exit 0 under linux, windows and darwin |
| G5 | Race | decided — the `race` target's second line. *Amended 2026-12-23 (section 16; owner ruling "Same -timeout on both race lines (Recommended)"):* both `race` lines carry the same measured `-timeout 30m`, and the second is still the first run in `fleet/` with `GOWORK=off` | `makefile-modules`; plant: the `race` target's fleet line removed; Phase 2 race run through `run-on-host --race` exit 0. *2026-12-23:* the plant's anchor carries the `-timeout`; a fleet line whose `-timeout` differs from the root line's fails `makefile-modules` (0044 PLAN, P5 pass 5); `make race` on the Linux machine exits 0 under the new bound |
| G6 | `go-native` on macOS and Windows | decided — build, vet and test in `fleet/` on both runners | `fleet-native`; plant: the fleet test step removed from `go-native`; Phase 3 CI green on both legs |
| G7 | The `smoke` job | decided — unchanged for the binary (B3); the library's smoke is the consumer build in the `go` and `go-native` jobs | `fleet-consumer-smoke`; `fleet_consumer_smoke.py` case `consumer-build`; plants: a fleet package dropped from the consumer's imports (the case asserts all four), a broken `replace` target |
| G8 | `release`, `installer-check`, `publish`, and a `fleet/v*` tag | decided — unchanged; a fleet tag starts no run and publishes nothing | `tags-v-only` (`on.push.tags` is exactly `v*`); existing `publish-tag-only`; plant: `fleet/v*` added to the tags list |
| G9 | setup-go steps | decided — still 4; 0042 S2 unchanged | `go_pin_check.py` `ci-go-source` ok; plant: a fifth setup-go step for fleet |
| G10 | The local version string with a nearer `fleet/v*` tag | decided — `git describe --tags --match 'v[0-9]*' --always --dirty` | `describe-match`; plant: `--match` removed; Phase 1 scratch repository with `v1.0.0` then a later `fleet/v0.2.0` prints `v1.0.0-1-g…` |
| G11 | A later workflow edit dropping fleet coverage | decided — the contract check fails | each `fleet-*` case's plant above |
| G12 | Root lint config over the moved code | decided — used as-is; a finding stops the phase as a deviation (*record pass 5, C11:* counted after the `gofmt -w`, as in section 4). *Record pass 6, 2026-12-15 (C12):* Phase 0 found 6 findings (PLAN Deviation 1); the owner ruled the fixes into the copy, so G12 now means 0 findings after C12's six fixes | Phase 0: `golangci-lint run -c ../.golangci.yml ./...` in the scratch move, under each GOOS, 0 findings. *Record pass 6:* Phase 0's count was 6, so the 0 is read after C12's fixes: Phase 1's first step re-runs it as a scratch lint over the fixed copy, linux, windows and darwin, each exit 0; Phase 2 repeats it in the tree through `make lint` (G4) |
| G13 | The process-safety guard over `fleet/` | decided — ~~one allowlist entry with 0010's amendment~~ no allowlist entry and no 0010 note (record pass 2, C7: no carried process site); the walk keeps `fleet/` | `TestModuleSafety` passes with `fleet/` present and the allowlist unchanged; plant: ~~the entry removed gives exactly one finding at `fleet/recall/legacy_test.go:202` (E6)~~ a scratch fleet test calling `exec.Command(name)` with a non-literal name gives exactly one finding, at that file. *Record pass 4:* the walk is `internal/testsafety/guard.go:231-243` at `dcf4d44`, and walking `fleet/` is wanted |
| G14 | `go_pin_check.py` default mode with a second `go.mod` ~~and the fixture line~~ | decided — `one-go-mod` allows exactly `fleet/go.mod`; `go-line`, `no-toolchain` read both; ~~`stray-version` allows the fixture line by exact text~~ `stray-version` unchanged (record pass 2: no fixture) | the script's tests; plants: a third `go.mod` (`one-go-mod` FAIL), ~~the fixture line changed to `go 1.27.4`~~ a scratch file under `fleet/` naming `go 1.27.4` (`stray-version` FAIL); Phase 0 sees ~~both FAIL~~ `one-go-mod` FAIL, and only it, on the scratch move before the amendment. *Record pass 4:* the existing test case `one-go-mod` (`go_pin_check_test.py:254`) plants `internal/forks/hnsw/go.mod` (`:235`), which stays a FAIL, so its expected set `{"one-go-mod", "stray-version"}` is kept; new cases: a tree with `fleet/go.mod` at `go 1.27.5` passes every case; `fleet/go.mod` at `go 1.27.0` gives `go-line` and `stray-version`; with a `toolchain` line, `no-toolchain`. `go-line` and `no-toolchain` read `fleet/go.mod` when it exists and report nothing for it when it does not: its absence is `module-path`'s FAIL, so Phase 1's amended script passes on HEAD before the move |
| G15 | A built binary | decided — no MagicTools binary runs outside hosted CI; ~~fleet tests start only the fixture they built~~ the carried fleet tests start no process (record pass 2) | `TestModuleSafety`; the PLAN's prerequisites |
| G16 | Vulnerabilities in the library's own code (record pass 2, X11) | decided — the `release` job runs the pinned `govulncheck ./...` in source mode in `fleet/`, after the asset scan; a called vulnerability fails the job. No new job or setup-go step (G9) | `ci_contract_check.py` `fleet-vulncheck`; plant: the step removed, or its `working-directory` dropped; Phase 0: `govulncheck ./...` in the scratch move exit 0, its findings recorded |
| G17 | A `go.work` in the tree, or a fleet command run in workspace mode (record pass 2, X14) | decided — none is added; every `Makefile` fleet line and every CI step in `fleet/` runs with `GOWORK=off` | `no-go-work`; `makefile-modules`; `ci_contract_check.py` `fleet-gowork-off`; plants: a scratch `go.work` (`no-go-work` FAIL), `GOWORK=off` removed from the `race` target's fleet line (`makefile-modules` FAIL), `GOWORK: off` removed from the fleet test step (`fleet-gowork-off` FAIL) |
| R1 | 0010's inventory | decided — ~~dated note, section 5~~ no note (record pass 2: no new site, C7) | ~~`make check-records`; the note names the site and E6~~ G13's check and plant |
| R2 | 0033 U10's home | decided (owner direction 2026-12-11; 0043 D7 item 5) — dated note, section 5 | `make check-records`; the note quotes U10 and names the new path |
| R3 | 0042's one-`go.mod` rows | decided — dated note, section 5 | `make check-records`; G14's tests |
| R4 | 0044 P12, L8, section 2 and 0046 section 14 state that S4 removes go-sdk from the binary | decided (owner statement, 2026-12-13, quoted in Context) — amended in this change: no direct go-sdk imports in MagicTools; go-sdk arrives through go-mcp-lib, which keeps it permanently | the amendments' text; `make check-records`, `make markdownlint` |
| E1 | go-mcp-lib 0016 FA16 | decided (owner ruling, 2026-12-13: "Amend go-mcp-lib's record first (Recommended)"; record pass 2: "Accepted and pushed (Recommended)") — superseded in go-mcp-lib's own commit, and that amendment `accepted` on go-mcp-lib's `origin/main`, before Phase 1 (go-mcp-lib 0016 FR05) | Phase 0, after `git -C <go-mcp-lib> fetch origin`: the amendment's status line at `origin/main` says `accepted` (read with Python from `git show origin/main:docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`), its FA16 row is marked superseded, and the commit that set it passes `git merge-base --is-ancestor <commit> origin/main`; plant: the same read at go-mcp-lib `3bb7dcd`, where the line says `proposed`, fails |
| E2 | 0045 and this change both edit `ci.yml` and the `Makefile` | decided — 0045 pushed and its CI green on `main` before Phase 1 | Phase 0: `git status` shows `main` level with origin at or after `2f795ed`; the latest `main` CI run for that commit is green (`gh run list`, read only). *Record pass 4:* after `git fetch origin`, `gh run list --branch main --workflow CI --limit 10 --json headSha,status,conclusion,databaseId` (read only) holds a run whose `headSha` equals `git rev-parse origin/main`, `completed` and `success` (G19); a `queued` or `in_progress` run is waited for with one bounded command, never polled; plant: the same read against the `26f2a04` run (49149837542, `failure`) fails |
| E3 | Approval | decided — MADR `accepted`, PLAN approved, owner's `proceed` | — |
| E4 | go-mcp-lib's pause | decided (owner ruling, 2026-12-13: "Resume it for this move only (Recommended)") — lifted for the FA16 amendment and the removal phase only; this PLAN edits nothing there | Phase 2: `git -C <go-mcp-lib> status --short` unchanged by this PLAN |
| P1 | Tag `fleet/v0.2.0` | decided — on the move's commit after its `main` run is green; tag and push on the owner's explicit ask. *Record pass 4:* green as G19. *Record pass 5 (P8):* the tag is annotated, and "the tagged SHA" is the peeled commit, `git rev-parse fleet/v0.2.0^{commit}` | Phase 3 checklist; *record pass 4:* G19's read of the run for the tagged SHA, *record pass 5:* the run's `headSha` equals the peeled commit |
| P2 | External consumer at the tag | decided — builds with no `replace` and no workspace, through the proxy. *Record pass 2 (X8, X10, K3):* "the P2 evidence" of section 7, (1) to (3), in its pinned environment, with the exact `go list -m` output and the `fleet/vX.Y.Z` to `vX.Y.Z` mapping. *Record pass 5:* (1) is the two-line annotated-tag read (P8); (2)'s `@latest` read has one bounded wait of 300 seconds, and a stale answer twice is a deviation | `fleet_consumer_smoke.py` case `consumer-tagged`; the section 7 commands; plant: ~~`--version fleet/v0.1.0` (no such version at the new path) fails~~ `--version fleet/v0.9.9` fails in resolution with a message naming `v0.9.9`; the smoke's tests: `fleet/v0.2.0` maps to `v0.2.0`, `v0.2.0` and `fleet/0.2.0` are refused, and a stubbed `go list -m` printing `… v0.2.1` makes the case `FAIL`; *record pass 5:* a stubbed `@latest` that is stale once and then names `v0.2.0` passes after exactly one wait (the wait function is injected, so the test sleeps 0 seconds), and one stale twice makes the case `FAIL` naming the second read |
| P3 | Licence in the module zip | decided ~~once M6 is ruled~~ (M6, record pass 2) — the zip carries the root `LICENSE` at its top, byte for byte equal to the root `LICENSE` at the tagged commit | Phase 3 zip read with `zipfile`; plant under M6 |
| P4 | duckduckgo's import path | decided — the notice in section 7, to the coordinator's follow-ups after P2; nothing edited in duckduckgo. *Record pass 2 (X13; greenfield):* the notice adds duckduckgo's `go 1.27.0` and `toolchain go1.27.4` against `fleet/v0.2.0`'s `go 1.27.5`, its own record's move on its own timeline, and that its pin on go-mcp-lib `fleet/v0.1.0` keeps building; no backward-compatibility work | Phase 4: the notice text in the execution record and handed back; Phase 0 reads duckduckgo's `go.mod:3,5,11-12` |
| P5 | Deprecation notice at the old path | ~~**open**~~ decided (owner ruling, record pass 2: "No tag; remove directly") — go-mcp-lib cuts no `fleet/v0.1.1` and commits no `// Deprecated:` line; it removes its copy in its removal phase. The notice is P4's and go-mcp-lib's changelog and migration guide (go-mcp-lib 0016 FR60). ~~(a) *Recommended:* before deleting, go-mcp-lib tags `fleet/v0.1.1` whose `go.mod` carries `// Deprecated: moved to github.com/maccavelli/mcp-server-magictools/fleet`, so `go list -m -u` and `go get` tell importers. Cost: one more tag and gate run in a paused repository. (b) No tag; the ledger notice (P4) only. Cost: an importer outside the fleet learns of the move only by reading. (c) The `// Deprecated:` comment committed in go-mcp-lib without a tag. Cost: no effect through the proxy, so it informs nobody who pins a version~~ | go-mcp-lib 0016 FR60's check (`git ls-remote --tags <go-mcp-lib origin> 'refs/tags/fleet/*'` lists only `fleet/v0.1.0`) |
| P6 | go-mcp-lib's removal | decided — after ~~P2 succeeds~~ the P2 evidence holds (record pass 2, K3), under go-mcp-lib's 0016 pair (section 8) | Phase 4 hands P2's evidence, the C9 SHA and P7's two tag SHAs (record pass 5, P8: tag object and peeled commit) to the coordinator as that phase's entry gate |
| P7 | `fleet/v0.2.0` moved, re-pointed or deleted after it is pushed (record pass 2, X12) | decided — never: the checksum database pins its first fetched content, and a moved tag ~~fails verification for every fresh fetch~~ *record pass 3:* fails verification on a direct fetch, while `proxy.golang.org` keeps serving the cached original. A defect is fixed forward (Rollback) | Phase 3 records the tag's SHA from `git ls-remote` and the `Sum` and `GoModSum` from `go mod download -json`; go-mcp-lib's Phase 9 step 0 compares the SHA (0016 FR59); plant: the comparison run against an altered recorded SHA prints `FAIL`. *Record pass 5 (P8):* "the tag's SHA" is two SHAs, the tag object's (`refs/tags/fleet/v0.2.0`) and the peeled commit's (`refs/tags/fleet/v0.2.0^{}`), both recorded; the comparison names which it compares; plants: a recorded tag-object SHA replaced by the commit's SHA, and the peeled SHA altered, each print `FAIL` |
| H1 | Test hosts (record pass 2, owner WSL ruling, section 9) | decided — WSL is out of test rotation pending a separate analysis. This plan's runs go to this Mac, the Linux machine and the Windows laptop in native Windows only: `run-on-host` with `--need darwin`, `--need windows` or `--need linux --race` (`--race` keeps placement off WSL), never `--distro` or a bare `--need any` | each execution entry lists the `run-on-host` command lines; none names `--distro` or lacks `--need` |
| G18 | A new CI job for the module (record pass 4) | decided — none. `release`'s `if:` is pinned exactly (`ci_contract_check.py:45-49`, case `release-tag-needs-smoke` `:297`), so a job added to `release.needs` needs a 0045 contract change; a job with its own setup-go breaks `ci-go-source`'s 4 (`go_pin_check.py:36`, 0042 S2). Fleet steps go into `go`, `go-native` and `release` (G20) | `ci_contract_check.py` exit 0 with every existing case unchanged; `go_pin_check.py` `ci-go-source` ok; plants: a scratch `ci.yml` with a `fleet` job added to `release.needs` and its result added to the `if:` (`release-tag-needs-smoke` FAIL); a fifth setup-go step (G9's plant) |
| G19 | What "green" means for E2 and P1, and a `fleet/v*` tag beside the root `v*` tag-only smoke (0045 T1) (record pass 4) | decided — the CI run whose `headSha` is the commit concluded `success`, with `smoke` and `publish` `skipped`, as every branch push since `7a49155`; a `fleet/v*` tag push starts no run (`ci.yml:4-7`); the move cuts no root `v*` tag and `v1.7.0` stays 0042's; a later root tag smokes a binary with no fleet code (B3) and `--match 'v[0-9]*'` keeps the local version on the root tag (G10). *Record pass 5 (P8, E7):* the tagged SHA is the peeled commit, and it equals the `headSha` of the run, which is Phase 2's commit | Phase 0 and Phase 3: the `gh run list` read of E2 for the SHA; Phase 3 step 2: `gh run list --limit 5` shows no run created by the tag push; *record pass 5:* `git rev-parse fleet/v0.2.0^{commit}` equals the run's `headSha` and passes `git merge-base --is-ancestor <it> origin/main`; plants: E2's, and P8's tag on the parent commit |
| G20 | The exact fleet legs in CI and the `Makefile` (record pass 4) | decided — section 11, table "Fleet legs": five `Makefile` lines (`test`, `race`, `fmt`, `vet`, `lint`, each the root line run in `fleet/` with `GOWORK=off`), `Makefile:25`'s `--match`, and the CI steps it names; no loop, no new job, no new setup-go step. *Amended 2026-12-23 (section 16; owner ruling "Same -timeout on both race lines (Recommended)"):* the `race` root and fleet lines both carry `-timeout 30m`, so the fleet line is still the root line run in `fleet/`; the other four pairs are unchanged | `makefile-modules` (the five lines, exactly); G11's contract cases (each fleet step, its `working-directory` and `GOWORK`); plants: each named in G1 to G7, G16, G17 |
| G21 | A CI check of `fleet/go.mod`'s `go` line (record pass 4) | ~~**open**~~ decided (owner ruling, record pass 5: "fleet-go-line case (Recommended)") — option (a): the boundary case `fleet-go-line` compares `fleet/go.mod`'s `go` line with the root `go.mod`'s line as read (not a literal) and refuses a `toolchain` line in `fleet/go.mod`; it lives in `scripts/fleet_boundary_check.py` with the other boundary cases and runs in CI's "Fleet boundary check" step. Options (b) and (c) are not taken. ~~(a) a boundary case `fleet-go-line`; (b) `go_pin_check.py --toolchain` reads `fleet/go.mod` too; (c) local only~~ | `fleet-go-line`, tested in `scripts/fleet_boundary_check_test.py`; plants, each in a scratch copy: fleet at a newer patch than the root (`go 1.27.6` against `go 1.27.5`); a `toolchain go1.27.6` line in `fleet/go.mod`; the root raised to `go 1.27.6` while `fleet/go.mod` stays at `go 1.27.5`; each prints `FAIL fleet-go-line` naming the two lines |
| C11 | Import order of 4 moved test files after the path rewrite (record pass 5) | decided (owner ruling, record pass 5: "Let gofmt re-sort (Recommended)") — after the rewrite, `gofmt -w` runs over `fleet/diagnostics/tool_test.go`, `fleet/orchestrator/orchestrator_test.go`, `fleet/recall/recall_test.go` and `fleet/stdio/stdio_test.go`, so each rewritten `fleet/<pkg>` import line moves to the end of its block; C4's copy review accepts exactly those moved lines | `gofmt -l fleet` prints nothing (exit 0 and empty output, status captured before any filter); C4's `git diff --no-index` names, in those 4 files, only the moved import line and the rewrite; plant: in a scratch copy, one of the 4 blocks restored to the unsorted order, so that `gofmt -l fleet` lists that file |
| E7 | Another stream pushes to `main` while the move's run is in flight (record pass 5) | decided (owner ruling, record pass 5: "Freeze other streams (Recommended)") — from Phase 1's commit until `fleet/v0.2.0` is pushed, the coordinator holds every other stream's commits and pushes on this repository's `main`; 0045 Phases 12 to 14 and 0049 wait. Reason: `ci.yml` `cancel-in-progress` per ref (`:14-15`), and Phase 1's commit alone is red at "Workflow contract" (`:125-129`) | Phase 3: `git log <Phase 0 head>..origin/main` names only the move's commits (Phase 1's and Phase 2's), and the G19 run's `headSha` equals Phase 2's commit; plant: a scratch clone where one other commit sits between Phase 0 head and the move's commits makes the comparison print `FAIL` naming it |
| C12 | Six lint findings in the moved code (record pass 6; PLAN Deviation 1) | decided (owner ruling, record pass 6: "Fix at the copy, in 0048 (Recommended)") — the six sites of section 13 are fixed in the copy, behaviour-preserving, after the path rewrite and `gofmt`: (1) `fleet/diagnostics/buffer.go` `Buffer.init`: `options, err := BufferOptions{}.resolved()`, `panic(err)` on a non-nil error, then `b.options = options` (the branch is unreachable: the zero options resolve, section 13), the comment kept and extended with the reason; (2) `fleet/diagnostics/tool.go`: `const schemaTypeKey = "type"`, used at the 3 schema-literal keys (`:97`, `:100`, `:104`); (3), (4) and (5) `fleet/recall/recall.go` `Client.serve` (`:264`, `:273`, `:284`): `ignoreErr(session.Close())`, `ignoreErr(session.Wait(ctx))`, `ignoreErr(session.Close())`, with `func ignoreErr(error) {}` and a comment that these are best-effort cleanup calls on a finished or failed session whose error nobody can act on (`_ =` is itself a finding under `check-blank`); (6) `fleet/recall/recall_test.go` `chainMentions`: the type switch becomes `var multi interface{ Unwrap() []error }` and `if errors.As(err, &multi) { for _, inner := range multi.Unwrap() { if chainMentions(inner, text) { return true } }; return false }`, then `return chainMentions(errors.Unwrap(err), text)`. No other line of any carried file changes beyond C1, C3 and C11. Names `ignoreErr` and `schemaTypeKey` collide with no identifier in `diagnostics` or `recall` at `ce43c67` (read with `git grep`); Phase 1 or 2's compile confirms. `fleet/CHANGELOG.md` names the six fixes (section 1). Site 1 hides no real failure (proved in section 13), so no row is open. *Record pass 8 (accepted, AF8):* the check proves the copy at `fleet/v0.2.0`; from now on its target is the tag's `fleet/`, and its table is not extended for later edits | (a) the copy's diff against the source: `scripts/fleet_copy_diff_check.py --source <git archive of C9's fleet> --target fleet` prints `ok copy-diff` and exits 0 only when the changed lines are exactly C1's rewrites, C3's comment and `go.mod` edit, C11's four moved import lines, `go.sum`, `CHANGELOG.md`, and C12's six fixes, each as the exact lines above (a table in the script, tested in `scripts/fleet_copy_diff_check_test.py` over temporary trees); (b) `golangci-lint run -c ../.golangci.yml ./...` in `fleet/` (`make lint`, G4) exit 0 under linux, windows and darwin, status captured before any filter; (c) the 35 carried tests pass (`CGO_ENABLED=0 go test -count=1 ./...` in `fleet/`, and C10's comparison). Plants, each in a scratch copy: one site restored to the source text (for example `_ = session.Close()` back at `recall.go:264`) makes (b) FAIL naming that file and line; one unrelated extra edit in a carried file (one comment line changed in the non-test file of `fleet/stdio/`) makes (a) print `FAIL copy-diff` naming the file and line; a site fixed some other way than the table (`logger.Debug` added in place of `ignoreErr`) makes (a) FAIL |
| P8 | The type of `fleet/v0.2.0` (record pass 5) | decided (owner ruling, record pass 5: "Annotated (Recommended)") — an annotated tag, as the root tags are. Every comparison peels it: `git rev-parse fleet/v0.2.0^{commit}` equals the G19 run's `headSha` and is an ancestor of `origin/main`; Phase 3 records both the tag object's SHA and the commit's SHA | Phase 3: the two-line `ls-remote` read of section 7 (1); `git cat-file -t fleet/v0.2.0` prints `tag`; plant: in a scratch clone, a tag (annotated or lightweight) on the parent commit makes the peeled-SHA comparison print `FAIL`; a lightweight tag makes `git cat-file -t` print `commit` and the two-line read fail |
| E5 | `main` ahead of or behind `origin/main` at Phase 0 (record pass 4) | decided — Phase 0 stops until `main` is level with `origin/main` after `git fetch origin`; the owner pushes unpushed commits first (a `.md`-only push is exempt from CL1; any other follows E6). At `dcf4d44` it is level | Phase 0 step 1: `git status --short --branch` prints `## main...origin/main` and nothing else |
| G22 | Plants `scripts/plant.py` cannot judge: no `FAIL <case>` line, no edit, a new file (record pass 7, 2026-12-15; PLAN Deviation 2 (b)) | decided (owner ruling, record pass 7: "Amend (a), automate (b)") — `scripts/plant.py` gains the `expect` judge, the no-edit case, the new-file edit, `cwd` and `env` of section 14; a case without them runs and is judged exactly as before, so 0045's and the older plant files are unchanged; the plants file's `by_hand` list is removed and its five plants are `plant.py` cases | `scripts/plant_test.py` (new) over temporary trees, run against the unextended `plant.py` first: each new judging mode and key FAILs there (red first) and passes on the extended one, and the existing command and anchor behaviour is pinned; 0045's plants: `scripts/plants/0045-smokes.json` loads and every edit applies through the extended `plant.py`, judged against a stub command (no binary of this module runs, 0045 I3), and `smoke_gate_test.py` passes; plants: each new mode's check weakened in a scratch copy of `plant.py` makes its `plant_test.py` case FAIL, and every case of `scripts/plants/0048-fleet-move.json` is CAUGHT |
| E6 | 0045's smoke-gate push requirement (CL1) starting before or during the move (record pass 4) | decided (`CLAUDE.md` CL1; 0045 L21, L22) — each push follows `CLAUDE.md` as it reads then; Phase 1 and Phase 2 are pushed together at Phase 3; if CL1 names a commit, the three-host `make smoke-gate` passes at the commit being pushed, clean tree, before the push; a failure is a deviation for the owner; exit 3 or `stale-marker` stops all work against the service. No heavy run of this plan shares a host with a running gate | Phase 3 step 0: CL1's sentence read back and quoted in the execution record; if started, the three gate result files (`result-<run id>.json`) named, each exit 0 |
| AF1 | C10's comparison as a committed script (record pass 8, section 15) | decided — `scripts/fleet_carried_tests_check.py`, Python 3 standard library, with `scripts/fleet_carried_tests_check_test.py`. `--source` is an extracted `git archive <C9 SHA> fleet` (the directory or its `fleet/` subdirectory, as `fleet_copy_diff_check.py` takes it), else the `FLEET_COPY_SOURCE` variable; `--target` is the extracted tag's `fleet/` directory (AF2). It collects `^func (Test\w*)\(` from every `*_test.go` as (package directory relative to `fleet/`, test name) pairs, so the counts per package are C10's own (diagnostics 12, orchestrator 6, recall 15, stdio 2), and prints `ok carried-tests: 35 tests (diagnostics 12, orchestrator 6, recall 15, stdio 2)` or one `FAIL carried-tests: <package> <name> <why>` line per difference and goes on: a carried pair missing from the target; a target pair not carried (C7's three among them); a pair declared twice; and `FAIL source: …` when the source does not hold exactly 40 pairs with the five dropped ones among them (the source is not C9). A test moved from one package to another is a missing pair and a not-carried pair, two FAIL lines (review N2: a name-only comparison would pass it). Exit 1 on any FAIL, 2 when a directory or file cannot be read (reported as a FAIL line, never a traceback) | the test file over temporary trees: `good-copy` ok; `missing-test`, `legacy-restored` (three FAIL lines naming `TestMain`, `TestLegacyServerCalls`, `TestLegacyServerRestart`), `duplicate`, `moved-between-packages` (one test declared in another package of the target: two FAIL lines naming it in both packages), `source-not-c9` (39 pairs), `source-fleet-subdir` ok, `source-from-env` ok, `unreadable-target` (exit 2, a FAIL line, never a traceback), `non-test-file-ignored` ok; plants (`scripts/plants/0048-phase-5.json`, each a weakened check of the script making its case FAIL, and the file holds all nine): the missing-pair loop skipped; the not-carried loop skipped; the duplicate check skipped; the source-count check skipped; the pair reduced to the name alone (case `moved-between-packages`, N2); the `fleet/` subdirectory fallback removed (case `source-fleet-subdir`); the `FLEET_COPY_SOURCE` read removed (case `source-from-env`); the read-error handler removed (case `unreadable-target`); the `*_test.go` filter dropped, so a `func TestX(` in a non-test file counts (case `non-test-file-ignored`; review N1); and C10's own plant: one carried test deleted from a scratch copy of the tag's `fleet/`, the script FAILs naming it |
| AF2 | What the script compares from now on (record pass 8) | decided (owner ruling, 2026-12-15: "C9 source vs the tag (Recommended)") — the script compares go-mcp-lib's source at `ce43c67`, read from its history (AF4), with the `fleet/v0.2.0` tag's `fleet/`, by package directory and test name (AF1's pairs). It runs by hand. The working-tree run is dropped: nothing runs the script against `fleet/` as it stands, and a test added to `fleet/` later (0044, 0046) does not touch it. Options (2) the 35 names embedded and checked in CI and (3) both were not chosen | the PLAN's Phase 5 step 3: `--source <C9 extraction> --target <tag extraction>`, exit 0, `ok carried-tests: 35 tests (diagnostics 12, orchestrator 6, recall 15, stdio 2)`; no step runs `--target fleet`; plant: C10's own (one carried test deleted from a scratch copy of the tag's `fleet/`) |
| AF3 | CI | decided — the script never runs in CI: it needs go-mcp-lib's history, which CI does not check out. AF2's ruling (the tag's copy, by hand) adds no embedded mode and so no 0045 contract change | `ci.yml` absent from the Phase 5 diff; plant: none beyond AF1's (no check is added) |
| AF4 | The source once go-mcp-lib's `fleet/` is removed (go-mcp-lib 0016 Phase 9) | decided — read from history: `git -C <go-mcp-lib> archive ce43c6728f33e2293aef3927bf221a194060f0b0 fleet`, which works while the commit is reachable; the removal does not change that. An archive taken from a later commit without `fleet/`, or from the wrong commit, is refused by AF1's source check. **Residual risk, recorded:** the script's source mode depends on go-mcp-lib's history holding `ce43c67`. If go-mcp-lib rewrites its history (a force-push, or a garbage collection of an unreachable commit), the archive cannot be taken and the script cannot run; no mirror of the commit is made here. C10's proof as run in Phases 2 and 3, and the published `fleet/v0.2.0` copy, are unaffected; only a re-run is lost. The check of the ancestry in Phase 5 step 1 is the detection | Phase 5 step 1: `git -C <go-mcp-lib> merge-base --is-ancestor ce43c67… origin/main` exit 0 and the archive extracted; plant: the script run with a source extracted from `fleet/v0.2.0` (35 names, not 40) prints `FAIL source` |
| AF5 | The three "0016" comments (record pass 8) | decided — comment-only edits under `fleet/` (the three `FA17` lines go with them, AF6); each "0016" becomes go-mcp-lib's record by repository and full filename, `go-mcp-lib's docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`, and the rest of each sentence keeps its words: `orchestrator.go:5` "Under row FA17 of go-mcp-lib's docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md the signal travels only in the result's _meta, …"; `recall_test.go:572` "N3 (the cross-phase review of go-mcp-lib's docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md): …"; `:645` "Item 7 (the same cross-phase review): …". Each comment paragraph is re-wrapped and nothing else in it or the file changes. The text names no old import path, so `no-old-path` holds | a read with the file-search tool after the edit: every `0016` under `fleet/` is followed by `-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md` on the same line, or (`:645`) none is left; AF8's working-tree run names only the lines of these paragraphs and AF6's; plant: a scratch copy with `:572`'s old text restored, and the same read lists the bare `0016` |
| AF6 | The three bare `FA17` citations (`doc.go:11`, `orchestrator.go:27`, `orchestrator_test.go:71`) (record pass 8) | decided (owner ruling, 2026-12-15: "Fix with AF5 (Recommended)") — all six citations are fixed in Phase 5, in the same change as AF5: the three "0016" lines (`orchestrator.go:5`, `recall_test.go:572` and `:645`) and the three `FA17` lines (`doc.go:11`, `orchestrator.go:27`, `orchestrator_test.go:71`). Each of the six names go-mcp-lib's record by repository and full filename, go-mcp-lib `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`; each `FA17` line reads "row FA17 of go-mcp-lib's `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`", written out in full (`orchestrator.go:27` does not point at the package comment). Comment-only; each paragraph re-wrapped; nothing else changes | a read with the file-search tool after the edit: every `0016` and every `FA17` under `fleet/` is on a line or comment sentence that holds `0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md` (six citations, six names); AF8's expected copy-diff lines are the six; plant: one of the six restored in a scratch copy (each in turn: six runs), the read lists it |
| AF7 | A `fleet/v0.2.1` tag, and `fleet/CHANGELOG.md` | decided — no tag and no CHANGELOG entry: the change alters no API, behaviour or build, a tag is a release that the owner cuts, and the CHANGELOG has an entry per tag. The fix ships in the next `fleet/v*` tag, cut by the record that next changes the module (0044 or 0046), whose entry may mention it. Consequence: `fleet/v0.2.0`'s zip and its documentation page keep the stale comments; that tag is never moved (P7) | Phase 5: `git tag --list 'fleet/*'` prints only `fleet/v0.2.0`; `fleet/CHANGELOG.md` absent from the diff; `changelog-source` ok; plant: in a scratch clone a lightweight `fleet/v0.2.1` tag, and the tag list prints two lines |
| AF8 | C12's copy-diff after AF5 (record pass 8) | decided — `fleet_copy_diff_check.py` is the proof of the copy at `fleet/v0.2.0`: from now on its target is the tag's `fleet/` (`git archive fleet/v0.2.0 fleet`, extracted), not the working tree, and its table is not extended. Its docstring gains that sentence and cites this row. The plants of `scripts/plants/0048-fleet-move.json` that run it (`:96-99`) are judged in a scratch tree whose `fleet/` is the tag's. Over the working tree after AF5 it is expected to FAIL on exactly the six lines of AF5 and AF6 (`orchestrator.go:5` and `:27`, `recall_test.go:572` and `:645`, `doc.go:11`, `orchestrator_test.go:71`, each as re-wrapped), which is the scope check of both rows | Phase 5: the script over the tag's `fleet/`, exit 0 and `ok copy-diff`; over the working tree, exit 1 and `FAIL copy-diff` lines naming only those six paragraphs; `plant.py scripts/plants/0048-fleet-move.json` in the tag-`fleet/` scratch tree, every case CAUGHT; plant: one extra edit outside those paragraphs in a scratch copy, and the working-tree run names it |
| AF9 | A permanent gate on record citations in `fleet/` comments | out of scope — a pattern over comments would match file modes and port numbers as record numbers; citations elsewhere in this repository are kept by review, and no other directory has such a gate | none |
| AF10 | The Go side of a comment change | decided — the edited files still format, lint, build and test: `gofmt -l fleet` empty; `make lint` under linux, windows and darwin (root and fleet `0 issues.`); the fleet tests on this macOS machine, the Linux machine and the Windows laptop (native) | Phase 5's gate table; plant: a misspelling (`recieve`) in the new `orchestrator.go` comment in a scratch copy, and `make lint` names it (`misspell`) |
| AF11 | Order against go-mcp-lib 0016 Phase 9, 0045, 0049 and 0042 (record pass 8) | decided — Phase 5 edits only `fleet/` comments (AF5, AF6), the new script, its test and plant file, and `fleet_copy_diff_check.py`'s docstring. It does not wait for go-mcp-lib's Phase 9 (AF4) and changes nothing that phase reads (the C9 SHA, P7's SHAs, C10's 35 names). 0045's paused Phases 12 to 14 and Phase 15 and 0042's Phase 5 touch other files; 0049's deferred build touches no `fleet/` file. No freeze: the commit changes no CI file and is green alone. Its push follows `CLAUDE.md` as it reads then (CL1) | the Phase 5 diff names only its files |

## Consequences

* Good, because MagicTools owns the module the owner directed it to own, and 0044 and 0046 can start their first
  phases.
* Good, because the binary does not change: same root `go.mod`, `go.sum`, packages and assets.
* Good, because every gate that runs on the root now runs on the module, on all three operating systems, and a later
  workflow edit cannot drop that silently.
* Good, because the boundary that the compiler does not enforce is checked before any HFSC or CSSA code is copied out
  of `internal/`.
* Bad, because the CI wall time grows by the fleet steps (the fleet suite took 4 s in E2c~~; the legacy fixture build
  adds a go-sdk v1.6.1 download on a cold cache~~; record pass 2: no fixture, so no such download) and the fleet
  `govulncheck` step (G16).
* Bad, because `recall`'s dual-era client is no longer proven against a real go-sdk v1.6.1 server (C7; owner ruling,
  greenfield).
* Bad, because for a window two copies of the source exist, one per repository, until go-mcp-lib's removal phase. Only
  this one is canonical once go-mcp-lib's FA16 is superseded.
* Bad, because duckduckgo stays on the old path until its own record, and receives fixes only after it moves.
* Neutral, because the version number jumps from v0.1.0 at the old path to v0.2.0 at the new one with ~~no code change~~
  *record pass 6 (C12):* no API or behaviour change and six lint fixes at the copy, by owner ruling.

### Confirmation

* *Record pass 7 (G22):* every plant of `scripts/plants/0048-fleet-move.json` is judged by `scripts/plant.py`, none by
  hand; each new judging mode of `plant.py` is seen failing first against the unextended harness, and 0045's plant file
  still loads and plants through it.
* *Record pass 6 (C12):* the copy's diff against the source names only C1's rewrites, C3, C11's moves and C12's six fixes
  (`fleet_copy_diff_check.py`); the root lint config exits 0 on `fleet/` under linux, windows and darwin; the 35 carried tests
  pass; the check is seen to fail on both of C12's plants before it counts.
* Every decided row's check is first seen to fail on its plant in a scratch copy; the PLAN's execution record holds
  the failure text.
* Phase 0 re-runs E1, E2a to E2d, E5a, E5b and E6 at the current heads before any write.
* The status moves to `accepted` when the owner ~~rules M6, C7 and P5 and~~ accepts the record. Record pass 2: M6, C7
  and P5 are ruled, and no row is open.
* *Record pass 4, 2026-12-15:* ~~row G21 is open. Record pass 4 is `proposed` until the owner rules G21 and accepts the
  pass; the decision of 2026-12-13 stays `accepted`.~~ *Record pass 5, 2026-12-15:* G21 is ruled (section 12); no row
  is open and the whole record is `accepted`.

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
  home), 6 (toolchain) and 9 (licence, ~~open as M6~~ ruled as M6 in record pass 2) are settled here. Items 4, 7, 8 and 10 belong to
  S3, S4 and S2.
* Is the "move's own record pair" that 0044 section 15 and row P11, and 0046 section 14 and row Q27, wait for.
* Amends, in this change, 0044 and 0046 for the go-sdk premise (row R4), and, in its build, ~~0010,~~ 0033 and 0042
  (section 5; record pass 2: 0010 needs no note). Record pass 2 also amends 0044 (the gate's build tags and GOOS, and
  the dropped fixture) and 0046 (row Q29 ruled).
* Depends on go-mcp-lib `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`, whose FA16 amendment
  is entry gate E1, and on
  [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md),
  pushed and green (E2).
* Feasibility: [0036-REPORT-move-fleet-integration-into-magictools.md](../reports/0036-REPORT-move-fleet-integration-into-magictools.md)
  F1 and F16.

**Evidence not re-run for this record.** No build, test or experiment ran while drafting it; every count above is a
file read or a `git` query at the heads named in "Grounding facts". E1 to E6 are 0043's, taken at older heads, and
Phase 0 re-runs them. Record pass 2 (2026-12-13, this repository at `d35ef7d`, go-mcp-lib at `3bb7dcd`) read, without
running anything: go-mcp-lib `fleet/recall/legacy_test.go:31-37` and the `func` lists of the recall tests; the old
path in 8 files of go-mcp-lib's `fleet/` (`git grep -c`); this repository's `//go:build` lines (custom tags
`magictoolstestseam`, `debuglive`, `launchdlive`), the go-sdk imports of
`internal/handler/{pipeline_session_store,execute_pipeline_contract,annotations_wire}_test.go` and
`internal/util/hfsc/dispatch.go`, `.github/workflows/ci.yml:340-350` (govulncheck reads assets only) and `git tag -l`
(root tags `v0.1.0` to `v1.6.0`, no `v0.9.9`); duckduckgo `go.mod:3,5,11-12`. Record pass 4 (2026-12-15, this
repository at `dcf4d44`, go-mcp-lib at `ce43c67`) read, without running anything but `git` and one `gh run list`:
`.github/workflows/ci.yml` (`:1-12`, `:27-131`, `:196-360`, `:410-460`), the `Makefile` whole,
`scripts/ci_contract_check.py:30-59` and `:200-309`, `scripts/go_pin_check.py` (function list), `go_pin_check_test.py:235-264`,
`CLAUDE.md` whole, 0045 rows T1 to T3, L21, L22 and its PLAN Phases 12 to 14; go-mcp-lib's `git log`, tags and
`rev-list --count v0.1.0..HEAD`. Record pass 5 (2026-12-15) read, without running anything but `git`: the four import
blocks and `ci.yml:1-16` and `:122-131` cited in section 12, and `git diff --stat ce43c67 c070de7 -- fleet` in
go-mcp-lib. gofmt's re-sort of the 4 blocks is derived from the import paths, not run: Phase 0 step 5 runs it (it ran, PLAN Phase 0
pass 1). Record pass 6 (2026-12-15, this repository at `476af4c`, go-mcp-lib at `ce43c67`) read, without running anything
but `git`: the source text of the six sites with `git show ce43c67:fleet/...` (`diagnostics/buffer.go` whole,
`diagnostics/tool.go:60-125`, `recall/recall.go:225-300`, `recall/recall_test.go:600-670`), `git grep` for the names
`ignoreErr`, `schemaTypeKey` and `"type"` over the two packages, the root `.golangci.yml`, and the PLAN's Phase 0 pass 1
entry and Deviation 1. The six fixes were not compiled or linted: Phase 1's first step does that on a scratch copy.

**PLAN.**
[0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md).

## Acceptance (2026-12-13)

The owner accepted this record on 2026-12-13: "accept these", after record pass 3 and the delta check with the verdict READY. No row is open. Entry gate E1 still holds: Phase 1 waits until go-mcp-lib 0016's fleet relocation amendment is `accepted` and that commit is on go-mcp-lib's `origin/main` (go-mcp-lib FR05). The PLAN stays `proposed` until the owner approves it and says `proceed`.

*Record pass 4, 2026-12-15:* E1 now appears to hold (`cd69f75` on go-mcp-lib's `origin/main`; Phase 0 fetches and
re-reads). Section 11 adds rows G18 to G21, E5 and E6; ~~G21 is open, so that pass is `proposed`.~~

*Record pass 5, 2026-12-15:* the owner ruled G21 and three more rows (section 12: C11, E7, P8). No row is open; the
whole record is `accepted`, as the owner's acceptance of 2026-12-13 stands and each ruling is quoted. The PLAN stays
`proposed` until the owner approves it and says `proceed`.

*Record pass 6, 2026-12-15:* the owner ruled the PLAN's Deviation 1: "Fix at the copy, in 0048 (Recommended)" (section 13,
row C12). No row is open, so the record stays `accepted`; the PLAN was approved and is `in-progress` (Phase 0 pass 1
stopped at G12).

*Record pass 8, 2026-12-15 (accepted):* after the build (the PLAN `implemented`), the owner asked to scope and spec its
follow-ups. Section 15 adds rows AF1 to AF11. The owner ruled AF2 ("C9 source vs the tag (Recommended)") and AF6 ("Fix with AF5
(Recommended)") on 2026-12-15, and the missing-case review of that day added AF1's four untested behaviours and its
moved-test case (N1, N2) and AF4's residual risk, so no row is open. Passes 1 to 7 stay `accepted`; pass 8 was accepted by the owner on 2026-12-15 ("Accept all; I commit (Recommended)"),
and the PLAN's Phase 5 waits for `do phase 5`.

*Later note, 2026-12-22 (0056-MADR-remove-the-execute-pipeline-and-dag-orchestration.md, "Slice acceptance: D18"):* the package `fleet/recall` was deleted from the module after `fleet/v0.2.0`. The rows that cite it are historical and stay true of that tag, and no row is rewritten: C1 and C11 (its `recall_test.go` import line), C7 (its legacy test and fixture, never carried), C12 sites 2 to 4 and 6 (its `ignoreErr` and `chainMentions` fixes), G13 and G14 (no allowlist entry, no `stray-version` allowance). What changes at HEAD: `PACKAGES` in the consumer smoke and the boundary test lost `recall`; the copy-diff check keeps its table, since it proves the copy at the tag; two of its test fixtures and two plants (`C12 a site fixed another way`, `C12 (b) G12 one lint site restored`) moved from `recall.go` to C12 site 1, `diagnostics/buffer.go`, with their line numbers in `scripts/plants/0048-fleet-move.json` kept.

*Amendment, 2026-12-23 (section 16; 0044 PLAN P5, owner rulings "Explicit -timeout on the fleet race line" and "Same
-timeout on both race lines (Recommended)"):* both `race` lines carry one measured `-timeout`. ~~Its value is not yet
set, because the measuring run stopped (section 16).~~ *Set 2026-12-23 (0044 PLAN P5 pass 6):* `-timeout 30m`, from a
measured run (section 16). Rows G5 and G20 and
section 11's "Fleet legs" table are annotated, and no row is open. The record stays `accepted`.
