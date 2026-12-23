---
status: implemented
date: 2026-12-15
associated-madr: "0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md"
---

# Implement: relocate the fleet module from go-mcp-lib into MagicTools

Associated MADR: [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
(option N1). Row ids (M1 to M6, C1 to C12, B1 to B5, G1 to G21 (*record pass 7:* G22), R1 to R4, E1 to E7, P1 to P8, H1) are that record's;
experiment ids (E1 to E6, written "0043 E1" here to keep them apart from the entry-gate rows) are
[0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)'s.
Nothing here runs until the MADR is `accepted`, ~~rows M6, C7 and P5 are ruled~~ (ruled in record pass 2), and the
owner says `proceed` or `do phase N`. *Record pass 4, 2026-12-15:* the MADR's section 11 adds rows G18 to G21, E5 and
E6; ~~G21 is open, and Phase 1 does not start until the owner rules it and accepts record pass 4.~~ *Record pass 5,
2026-12-15:* the owner ruled G21 and added C11, E7 and P8 (MADR section 12); no row is open, the whole MADR is
`accepted`, and this PLAN stays `proposed` until the owner approves it and says `proceed`. *Record pass 6, 2026-12-15:*
the owner approved this PLAN (status `in-progress`, see Approval), Phase 0 pass 1 stopped at G12, and the owner ruled
Deviation 1: "Fix at the copy, in 0048 (Recommended)" (MADR section 13, row C12). No row is open. *Record pass 7,
2026-12-15:* the owner ruled Deviation 2: "Amend (a), automate (b)" (MADR section 14, row G22). No row is open.
*Record pass 8, 2026-12-15 (accepted):* MADR section 15 adds rows AF1 to AF11 and this PLAN's Phase 5; the owner
ruled AF2 and AF6 on 2026-12-15 and no row is open, the owner accepted the pass on 2026-12-15 ("Accept all; I commit (Recommended)"),
and Phase 5 is approved and waits for the owner's `do phase 5`.

## Goal

- `fleet/` holds the module `github.com/maccavelli/mcp-server-magictools/fleet`: ~~go-mcp-lib's 21 files with 8
  module-path rewrites~~ 17 of go-mcp-lib's files, copied from the C9 commit, with 6 module-path rewrites and the 35
  carried tests (record pass 2: the legacy recall test file and fixture are dropped), no `replace`, `go 1.27.5`,
  requiring go-mcp-lib core `v0.1.0` (M1, M3, M4, C1 to C4, C7, C9, C10). *Record pass 6 (C12):* the copy differs from the
  source only by the rewrites, C3, C11's four moved import lines and six behaviour-preserving lint fixes, so the root
  lint config exits 0 on `fleet/` (G12).
- The root module's `go.mod`, `go.sum`, packages and release assets are unchanged (M5).
- Every root-only gate has a fleet twin (G1 to G11, G16, G17), the boundary check holds (B1 to B3, B5), and the guards
  that walk the tree accept the module (G13, G14).
- ~~0010,~~ 0033 and 0042 carry dated notes (~~R1 to R3~~ R2, R3; record pass 2: R1 needs no note).
- `fleet/v0.2.0` is published on the owner's ask and resolves for an external consumer (M2, P1 to P3); the
  duckduckgo notice and the go-mcp-lib removal hand-off are made (P4, P6).

## Grounding Reference

Every line the MADR cites was read at MagicTools `7196cf1` and go-mcp-lib `8df5892` on 2026-12-13 ("Grounding facts").
0043's experiments ran at MagicTools `95927a7` and go-mcp-lib `53010eb`. The tree then held the owner's uncommitted
0040 pair and unstaged `docs/README.md` rows; this plan never modifies, stages or reverts them. Phase 0 re-reads every
cited line and re-runs the experiments at the heads it finds.

*Record pass 4, 2026-12-15:* re-grounded at MagicTools `dcf4d44` (level with `origin/main`, tree clean: the owner's
0040 files and unstaged rows are no longer present) and go-mcp-lib `ce43c67` (level with origin). The MADR's grounding
table and section 11 carry the re-cited lines: `ci.yml` publish workflow `:460`, asset scan `:345-355`, `smoke`
tag-only (`:270`), `release` `if:` `:314-317`; `Makefile` recipe lines `:64`, `:67`, `:70`, `:73`, `:81`;
`guard.go:231-243`; `go_pin_check_test.py:254`; go-mcp-lib 26 commits since `v0.1.0`.

*Record pass 5, 2026-12-15:* read again, `ci.yml:11-15` (concurrency; `cancel-in-progress` at `:15`) and `:125-129`
(E7), and the four import blocks C11 names, in go-mcp-lib's `fleet/diagnostics/tool_test.go:12-14`,
`fleet/orchestrator/orchestrator_test.go:11-13`, `fleet/recall/recall_test.go:20-23`, `fleet/stdio/stdio_test.go:14-17`.
This repository is still at `dcf4d44`; go-mcp-lib's local `main` is `c070de7` (no `fleet/` change since `ce43c67`).

## Prerequisites

Entry gates (MADR section 6), checked in Phase 0 and holding before Phase 1:

- **E1:** go-mcp-lib `docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md` carries a dated amendment
  superseding FA16, committed in go-mcp-lib in its own commit, *and (record pass 2) that amendment is `accepted` on
  go-mcp-lib's `origin/main`*.
- **E2:** MagicTools `2f795ed` (0045) is pushed, and the `main` CI run of the pushed head is green.
- **E3:** the MADR is `accepted`, ~~M6, C7 and P5 are ruled~~ (ruled in record pass 2), this PLAN is approved, and the
  owner has said `proceed` or `do phase N`.
- **E4:** this plan edits nothing in go-mcp-lib; reading it, and copying its `fleet/` into a scratch directory, are
  allowed.
- *Record pass 4:* **E1** appears to hold at 2026-12-15 (`cd69f75` on go-mcp-lib's `origin/main`); Phase 0 fetches
  and re-reads. **E2** is not yet shown: the CI run for `dcf4d44` was `queued` when read; "green" is MADR row G19.
  **E5:** `main` level with `origin/main` after `git fetch origin`. **E6:** each push follows `CLAUDE.md` CL1 as it
  reads at that push. ~~**G21** is ruled by the owner before Phase 1.~~ **G21** is ruled (record pass 5: option (a),
  `fleet-go-line`).
- *Record pass 5:* **E7, the freeze.** From Phase 1's commit until `fleet/v0.2.0` is pushed, the coordinator holds every
  other stream's commits and pushes on this repository's `main` (0045 Phases 12 to 14 and 0049 wait). The coordinator
  also pushes nothing between Phase 0 and Phase 1's commit, so that Phase 0's reading stands (E5). The freeze ends
  when Phase 3 step 7 records the tag pushed; Phase 3 step 1 reads the window back.
- go-mcp-lib `docs/decisions/0022-MADR-make-wsl-linux-preflight-role-non-required.md` is not a prerequisite of this
  plan: it touches no `fleet/` file. It is a prerequisite of go-mcp-lib's Phase 9 (0016 FR62).

For every phase:

- **No built binary of this module runs on any of the owner's machines** (`CLAUDE.md`, "A built binary beside the live
  service"). Never `make build`, `make build-all`, `make run`, `make install` or `make version`. ~~The fleet tests build
  and start only their own legacy fixture, in a temporary directory.~~ The carried fleet tests start no process (record
  pass 2, C7).
- **Hosts (H1, record pass 2).** WSL is out of test rotation. Runs go to this Mac, the Linux machine and the Windows
  laptop in native Windows only: every `run-on-host` call names `--need darwin`, `--need windows` or `--need linux
  --race` (`--race` keeps placement off WSL), never `--distro` and never a bare `--need any`.
- **Heavy runs, one per host at a time.** Root `go test ./...` runs on the host
  `~/.agents/skills/available-dev-hosts/scripts/pick-host` prints, through `scripts/run-on-host`, with H1's `--need`. A
  race run goes through `run-on-host --race`. The fleet module's own `go test ./...` on this host goes through
  `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <command>`. Light runs (the Python checks and their tests,
  `go list`, `go vet` on one module, `gofmt`, the record checks) need no slot. *Record pass 4:* `make lint` under three
  GOOS and the fleet `go test` are heavy and go through `run-heavy`. No heavy run of this plan is placed on a host
  while 0045's smoke gate (`make smoke-gate`) or a leg of go-mcp-lib 0022's `make preflight` runs there; the
  coordinator serialises them (`run-heavy --status` before each). Never `-race` on WSL; WSL is not a target at all (H1).
- *Record pass 4:* **the only built binary of this module this plan may run** is the one 0045's smoke gate builds and
  runs inside the gate, and only when row E6 requires the gate before a push.
- Go commands that read modules run with `GOWORK=off`; checks run with `GOFLAGS=-mod=readonly`; only the tidy step
  writes `fleet/go.mod` and `fleet/go.sum`.
- Scripts are Python 3 standard library, floor 3.12, `subprocess` with argument lists, no `shell=True`; a harness prints
  `FAIL <case>` and goes on. No shell loops in a recipe or a step.
- Every plant runs in a scratch copy or clone, never in the tree.
- Nothing committed names a host, an account or a real absolute path.
- Stage by path; never commit, push or tag (the owner does, on an explicit ask); never `stash`, `checkout --`,
  `restore` or `reset`; `docs/README.md` is staged hunk-only, with the owner's rows left unstaged.
- *Record pass 4:* **commit and push boundaries.** The owner commits at the end of Phase 1 and of Phase 2, and does
  not push between them: Phase 1's new `ci_contract_check.py` cases fail on HEAD's `ci.yml`, and CI's "Workflow
  contract" step (`ci.yml:125-129`) runs that checker, so a push of Phase 1 alone turns `main` red. Both commits are
  pushed together in Phase 3 (E6), then the tag. The owner's actions are listed per phase under "Owner actions".
  *Record pass 5 (E7):* Phase 1's commit starts the freeze of every other stream on `main`, and the pushed tag ends it.

## Scope

| File | Change | Rows |
| :--- | :--- | :--- |
| `fleet/` (~~21~~ 17 files) | new: copied from go-mcp-lib's `fleet/` at the ~~Phase 0 head~~ C9 commit (`git -C <go-mcp-lib> archive <SHA> fleet`), minus `closure_test.go`, `recall/legacy_test.go` and `recall/testdata/legacyrecall/` (record pass 2); ~~the 8 rewrites of 0043 E1~~ the 6 rewrites that remain of 0043 E1; *record pass 5:* then `gofmt -w` over the 4 test files whose import block the rewrite unsorts (`diagnostics/tool_test.go`, `orchestrator/orchestrator_test.go`, `recall/recall_test.go`, `stdio/stdio_test.go`); *record pass 6:* then C12's six fixes (MADR section 13): `diagnostics/buffer.go` (`Buffer.init`), `diagnostics/tool.go` (`schemaTypeKey`), `recall/recall.go` (`ignoreErr`, three calls), `recall/recall_test.go` (`chainMentions` with `errors.As`) | M1, C1, C2, C7, C9, C10, C11, C12 |
| `scripts/fleet_copy_diff_check.py`, `scripts/fleet_copy_diff_check_test.py` | new (record pass 6): `--source <dir> --target <dir>` compares the copy with a `git archive` of the C9 commit's `fleet/` (less C7's files) and prints `ok copy-diff` or `FAIL copy-diff: <file>:<line> <why>` per unexpected changed line; the allowed changes are a table in the script: C1's six rewrites, C3's two edits, `go.mod` and `go.sum`, `CHANGELOG.md`, C11's four moved import lines, and C12's six fixes as the exact lines of the MADR's row C12; it runs by hand in Phase 0 step 5, Phase 1 and Phase 2 (it needs the go-mcp-lib source), not in CI | C4, C11, C12 |
| `fleet/go.mod`, `fleet/go.sum` | module line rewritten; `replace` and its comment removed; `go mod tidy` in `fleet/` | M3, M4, C3 |
| `fleet/doc.go` | comment only: "(0016 FA16 option A)" becomes a citation of the 0048 MADR | C3 |
| `fleet/CHANGELOG.md` | new: pre-1.0 policy and the v0.2.0 entry, naming the C9 commit by full SHA; *record pass 6:* the entry also names the six lint fixes (MADR section 1, C12) | M2, C9, C12 |
| `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py` | new: cases `module-path`, `requires-core-tag`, `no-replace`, `no-host-import`, `root-not-requiring-fleet`, `no-old-path`, `makefile-modules` (with `GOWORK=off`), `describe-match`; record pass 2: `no-direct-go-sdk`, `no-go-work`, `changelog-source`; record pass 4: `makefile-modules` asserts G20's five lines exactly, and ~~`fleet-go-line` is added only if the owner rules G21 (a)~~ *record pass 5:* `fleet-go-line` is added (G21 ruled (a): the `go` line equals the root's as read, and no `toolchain` line); all boundary cases, `fleet-go-line` included, live in this one file and its test | M1, M3, M5, C1, C3, C9, B1 to B3, B5, G4, G5, G10, G17, G20, G21 |
| `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` | new: cases `consumer-build` (temporary module, `replace` to the checkout) and `consumer-tagged` (`--version`, proxy, no `replace`; record pass 2: maps `fleet/vX.Y.Z` to `vX.Y.Z`, refuses other forms, asserts the exact `go list -m` line; *record pass 5:* `@latest` is read once and, if stale, once more after one injected wait of 300 seconds, and stale twice is `FAIL`) | G7, P2 |
| `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` | new cases `fleet-gofmt`, `fleet-tidy`, `fleet-vet-test`, `fleet-native`, `fleet-consumer-smoke`, `fleet-boundary-step`, `tags-v-only`; record pass 2: `fleet-vulncheck`, `fleet-gowork-off` | G1 to G3, G6 to G8, G11, G16, G17 |
| `scripts/go_pin_check.py`, `scripts/go_pin_check_test.py` | `one-go-mod` allows exactly `fleet/go.mod`; `go-line`, `no-toolchain` read both `go.mod` files~~; `stray-version` allows the fixture's exact line~~ (struck, record pass 2). *Record pass 4:* `go-line` and `no-toolchain` read `fleet/go.mod` only when it exists; the test case at `go_pin_check_test.py:254` keeps its expected set; new cases as MADR row G14; ~~`--toolchain` reads `fleet/go.mod` too only if the owner rules G21 (b)~~ *record pass 5:* `--toolchain` stays root-only (G21 ruled (a), not (b)) | M4, G14, G21 |
| `scripts/plants/0048-fleet-move.json` | new: one `plant.py` case per decided row's plant. *Record pass 7 (G22):* no `by_hand` list; its five plants (C12 (b), C11, P2, G10, G17's `go.work`) are `plant.py` cases | all decided rows with a plant |
| `scripts/plant.py`, `scripts/plant_test.py` | *record pass 7 (G22), new to the Scope; `plant.py` is shared with 0045:* `plant.py` gains the optional `expect` judge, the no-edit case (`"edits": []` with a `command`), the new-file edit (`"create": true`, `"content"`), `cwd` and `env` (MADR section 14); a case without them is loaded, planted and judged as before. `plant_test.py` (new) tests each over temporary trees, red first against the unextended `plant.py`, and pins the existing command and anchor behaviour; 0045's plant file is not edited | G22 |
| ~~`internal/testsafety/allowlist.go`~~ | ~~one entry: `fleet/recall/legacy_test.go`, `test-exec-nonliteral`, count 1, with the MADR's reason~~ struck, record pass 2: no entry (C7) | ~~G13~~ |
| `Makefile` | `:25` gains `--match 'v[0-9]*'`; `test`, `race`, `fmt`, `vet`, `lint` each gain one `fleet/` line, run with `GOWORK=off`. *Record pass 4:* the lines of MADR section 11 "Fleet legs", each after the root recipe line (`:64`, `:67`, `:70`, `:73`, `:81` at `dcf4d44`) | G4, G5, G10, G17, G20 |
| `.github/workflows/ci.yml` | `go` job: gofmt names `fleet`; fleet tidy, vet, test and consumer-smoke steps; the boundary check step after "Workflow contract". `go-native`: fleet build, vet, test and consumer smoke. Record pass 2: `release` job, a source-mode `govulncheck ./...` step in `fleet/` (G16); every fleet step sets `GOWORK: off` (G17). No new job, no new setup-go step. *Record pass 4:* the steps, names and commands of MADR section 11 "Fleet legs": `go` job Gofmt `:63`, a fleet tidy step after `:70-81`, "Vet (fleet)" and "Test (fleet, cgo-free)" and "Fleet consumer smoke" after `:86-87`, "Fleet boundary check" after `:125-129`; `go-native` build, vet, test and the two consumer-smoke steps after `:251-252`; `release` "Fleet source has no called vulnerable code" after `:350-355` | G1 to G3, G6, G7, G9, G11, G16 to G18, G20 |
| ~~`docs/decisions/0010-MADR-make-tests-unable-to-signal-real-processes.md`~~ | ~~dated inventory note~~ struck, record pass 2: no note (R1) | ~~R1~~ |
| `docs/decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md` | dated U10 note | R2 |
| `docs/decisions/0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md` | dated note on S1, S5, ~~S18,~~ S29, S35 (record pass 2: no S18 change) | R3 |
| `docs/architecture.md` | a section for the fleet module: path, packages, versioning, boundary, gates | — |
| `docs/README.md` | the 0048 rows' status; an "I want to…" row for the fleet module (hunk-only). *Record pass 4:* an "I want to" row for 0048 already exists (`docs/README.md:138`); Phase 2 updates it to point at the module rather than adding a second | — |

Out of scope: any root import of a fleet package; `go.mod` and `go.sum` at the root; any production Go logic in
`fleet/` (*record pass 6:* beyond C12's six behaviour-preserving fixes); HFSC, CSSA, `fleet/internal/*`, `fleet/presentation`; anything in go-mcp-lib or duckduckgo; the 0040 files.
*Record pass 4:* also `CLAUDE.md` (0045 Phase 14 owns CL1), `scripts/magictools_smoke/`, `scripts/smoke_gate.py` and
`scripts/plants/0045-smokes.json` (0045's), and any root `v*` tag. *Record pass 7 (G22):* `scripts/plant.py`, which
0045's gate runs, is in scope for G22's additive keys only; 0045's plant file and `scripts/smoke_gate.py` stay out of
scope and unchanged.

## Row-to-check map (record pass 4)

One line per decided row of the MADR's state table; each check is first seen failing on its plant in a scratch copy
(MADR "Confirmation"). C8 is out of scope; R1 has no note (its check is G13's). *Record pass 5:* G21 is ruled and mapped below; C11, E7 and P8 are added.

| Row | Check | Plant | Phase |
| :--- | :--- | :--- | :--- |
| M1 | `module-path` | go-mcp-lib's module path restored | 1 (red on HEAD), 2 |
| M2 | `git tag --list 'fleet/*'` lists only `fleet/v0.2.0`; `consumer-tagged` | — (P2's plant) | 3 |
| M3 | `requires-core-tag`, `no-replace`; fleet tidy step | a pseudo-version; the `replace` restored; tidy step removed (G2) | 1, 2 |
| M4 | `go_pin_check.py` `go-line`, `no-toolchain` over `fleet/go.mod`; *record pass 5:* `fleet-go-line` (G21) | `go 1.27.0`; a `toolchain` line; G21's three | 1, 2 |
| M5 | `root-not-requiring-fleet`; `git diff --exit-code -- go.mod go.sum` | a `require` of the fleet module in a scratch root `go.mod` | 1, 2 |
| M6 | P3's zip read | `LICENSE` removed from a scratch zip | 3 |
| C1 | `no-old-path`; `git ls-files fleet` lists the 17 files and `CHANGELOG.md`; *record pass 5:* `gofmt -l fleet` empty (C11); *record pass 6:* `copy-diff` (C12) | one old import restored | 2 |
| C2 | B1 to B3's checks | B1 to B3's plants | 2 |
| C3 | `no-old-path` (`FA16 option A`); `gofmt -l fleet` empty | the old comment restored | 2 |
| C4 | `git diff --no-index --stat` against `git archive <C9> fleet` less C7's files, reviewed line by line; *record pass 5:* the review accepts exactly the 4 moved import lines of C11 beside C1's and C3's changes; *record pass 6:* mechanical, `fleet_copy_diff_check.py` (C12), which also accepts C12's six fixes and nothing else | C12's two diff plants (review otherwise) | 2 |
| C12 | *record pass 6:* (a) `python3 scripts/fleet_copy_diff_check.py --source <git archive of C9's fleet> --target fleet` prints `ok copy-diff`, exit 0; (b) `make lint` (G4) exit 0 under linux, windows and darwin, status captured; (c) the 35 carried tests pass and C10's comparison prints no difference | (b) one site restored to the source text (`_ = session.Close()` at `recall.go:264`) so that lint FAILs naming it (*record pass 7:* a `plant.py` case with `expect`, `cwd` and `env`); (a) one unrelated extra edit in a carried file so that `FAIL copy-diff` names it; a site fixed another way (`logger.Debug` for `ignoreErr`) so that (a) FAILs | 1 (scratch, red/green), 2 |
| C5 | the 0043 E5a rerun; no go-mcp-lib script copied | an `internal/` import refused by the compiler | 0 |
| C7 | `git ls-files fleet` names no `legacy_test.go`, no `testdata/legacyrecall` | `legacy_test.go` restored makes C10 FAIL | 2 |
| C9 | `changelog-source`; CHANGELOG SHA equals the record; `merge-base --is-ancestor` | 7-character SHA; no "at commit "; old path; a SHA not on `origin/main` | 1, 2 |
| C10 | the Python carried-test comparison | one carried test deleted | 2, 3 |
| C11 | `gofmt -l fleet` empty (status captured, then read); C4's diff names only the 4 moved import lines (plus C1's rewrite) in those files | an unsorted import block restored in a scratch copy, so that `gofmt -l` lists it (*record pass 7:* a `plant.py` case with `expect`) | 0, 2 |
| B1 | `requires-core-tag`, `no-replace` | M3's | 1, 2 |
| B2 | `no-host-import` | 0043 E5b's `require`, `replace` and import of `internal/redact` | 1, 2 |
| B3 | `root-not-requiring-fleet` | M5's | 1, 2 |
| B4 | compile error "use of internal package … not allowed" | the E5a import | 0 |
| B5 | `no-direct-go-sdk` | a go-sdk import in a scratch test; the same under `//go:build magictoolstestseam`; a `//go:build somenewtag` line | 1, 2 |
| G1 | `fleet-gofmt` | `fleet` dropped from the step | 1, 2 |
| G2 | `fleet-tidy` | the step removed | 1, 2 |
| G3 | `fleet-vet-test` | the test step's `working-directory` removed | 1, 2 |
| G4 | `makefile-modules`; `make lint` under three GOOS | the `lint` fleet line removed | 1, 2 |
| G5 | `makefile-modules`; `make race` through `run-on-host --need linux --race` | the `race` fleet line removed | 1, 2 |
| G6 | `fleet-native`; Phase 3 CI on both legs | the fleet test step removed from `go-native` | 1, 2, 3 |
| G7 | `fleet-consumer-smoke`; `consumer-build` | a fleet package dropped from the consumer; a broken `replace` target | 1, 2 |
| G8 | `tags-v-only`; `publish-tag-only` | `fleet/v*` added to the tags list | 1, 2 |
| G9 | `ci-go-source` counts 4 | a fifth setup-go step | 2 |
| G10 | `describe-match`; the scratch-repository experiment (*record pass 7:* the test case `describe-nearer-fleet-tag` of `scripts/fleet_boundary_check_test.py`) | `--match` removed; *record pass 7:* the check's `git describe` command weakened, a `plant.py` case | 1 |
| G11 | each `fleet-*` case | each case's plant above | 1, 2 |
| G12 | `golangci-lint` in the scratch move, three GOOS, 0 findings. *Record pass 6:* Phase 0 counted 6 (Deviation 1); 0 is read after C12's fixes, in Phase 1 step 1 (scratch) and Phase 2 (`make lint`) | — (a finding is a deviation); C12's lint plant | 0 (6 found), 1, 2 |
| G13 | `TestModuleSafety` with `fleet/` present, allowlist unchanged | a scratch fleet test calling `exec.Command(name)` | 0, 2 |
| G14 | `go_pin_check_test.py` cases (pass 4) | a third `go.mod`; a fleet file naming `go 1.27.4` | 1 |
| G15 | `TestModuleSafety`; the Prerequisites | — | 2 |
| G16 | `fleet-vulncheck`; Phase 0 `govulncheck ./...` | the step removed; its `working-directory` dropped | 0, 1, 2 |
| G17 | `no-go-work`; `makefile-modules`; `fleet-gowork-off` | a scratch `go.work` (*record pass 7:* a `plant.py` new-file case); `GOWORK=off` dropped from the `race` fleet line; `GOWORK: off` dropped from the fleet test step | 1, 2 |
| G18 | every existing contract case unchanged; `ci-go-source` | a `fleet` job in `release.needs` and its `if:` | 1, 2 |
| G19 | the E2 read of the run for the SHA; no run from the tag push; *record pass 5:* the peeled tag commit equals the run's `headSha` and is an ancestor of `origin/main` | the read against run 49149837542; P8's tag on the parent commit | 0, 3 |
| G20 | `makefile-modules`; G11's cases; the whole-file read against the table | G1 to G7, G16, G17's plants | 1, 2 |
| G21 | `fleet-go-line` (record pass 5) in `scripts/fleet_boundary_check.py`, its test in `scripts/fleet_boundary_check_test.py` | fleet at `go 1.27.6` against the root's `go 1.27.5`; a `toolchain go1.27.6` line in `fleet/go.mod`; the root raised to `go 1.27.6` with fleet unchanged | 1 (red on HEAD: no `fleet/go.mod`), 2 |
| G22 | *record pass 7:* `scripts/plant_test.py`, red first against the unextended `plant.py`; 0045's plant file through the extended `plant.py` against a stub command; `smoke_gate_test.py` | each new mode's check weakened in a scratch copy of `plant.py`; the former `by_hand` plants, now `plant.py` cases, each CAUGHT | 1, 2 |
| R2 | `make check-records`; the note quotes U10 and names the new path | — | 2 |
| R3 | `make check-records`; G14's tests | — | 2 |
| R4 | the amendments' text (already in the tree) | — | 0 (read back) |
| E1 | the Python read of the status line at `origin/main` | the same read at go-mcp-lib `3bb7dcd` | 0 |
| E2 | as G19 | as G19 | 0 |
| E3 | the owner's approval and `proceed` | — | before 1 |
| E4 | `git -C <go-mcp-lib> status --short` unchanged | — | 2 |
| E5 | `git status --short --branch` prints exactly `## main...origin/main` | — (a state, read) | 0, 3 |
| E6 | CL1 read back; the three gate result files when started | — (CLAUDE.md's own gate) | 3 |
| E7 | `git log <Phase 0 head>..origin/main` names only the move's commits; the G19 run's `headSha` equals Phase 2's commit | a scratch clone with another commit between Phase 0's head and the move's | 3 |
| P1 | the Phase 3 checklist; G19; *record pass 5:* the tag is annotated (`git cat-file -t fleet/v0.2.0` prints `tag`) | — | 3 |
| P2 | the section 7 commands; `consumer-tagged`; *record pass 5:* (1) is the two-line read, (2)'s `@latest` has one 300-second wait | `--version fleet/v0.9.9` (*record pass 7:* a `plant.py` case with no edit); the smoke's mapping tests; a stub stale once (passes) and stale twice (`FAIL`) | 1, 3 |
| P3 | the zip read | M6's | 3 |
| P4 | the notice text in the execution record | — | 0, 4 |
| P5 | `git ls-remote --tags <go-mcp-lib origin> 'refs/tags/fleet/*'` lists only `fleet/v0.1.0` | — | 4 |
| P6 | the hand-off holds P2's evidence, the C9 SHA and P7's two SHAs | — | 4 |
| P7 | the two `ls-remote` SHAs (tag object, peeled commit) and `go mod download -json` sums recorded | the comparison against an altered peeled SHA; a tag-object SHA recorded as the commit's | 3 |
| P8 | `git rev-parse fleet/v0.2.0^{commit}` equals the G19 run's `headSha` and passes `merge-base --is-ancestor` against `origin/main`; both SHAs recorded | a tag on the parent commit in a scratch clone; a lightweight tag | 3 |
| H1 | every `run-on-host` line names `--need`, none `--distro` | — | every |

## Owner actions (record pass 4)

| When | The owner |
| :--- | :--- |
| Before Phase 0 | commits and pushes this repository's record pass 5 (`.md` only, exempt from CL1); ~~rules G21; accepts record pass 4~~ (ruled and accepted, record pass 5); approves this PLAN and says `proceed` or `do phase 0`. ~~Commits and pushes record pass 4 in both repositories.~~ *Record pass 5:* go-mcp-lib's record push is not on this list: E1 already holds, since the accepted amendment is on go-mcp-lib's `origin/main`. go-mcp-lib's order is its own: 0022's build is committed first, then 0016's record passes, staged by path with only `docs/README.md`'s 0016 hunk; neither gates this plan's Phase 0 |
| End of Phase 0 | reads the execution entry; says `do phase 1`. The coordinator pushes nothing to `main` from here (E7) |
| End of Phase 1 | commits Phase 1 (`scripts/` only); does not push; says `do phase 2`. *Record pass 5 (E7):* **the freeze starts at this commit:** the coordinator holds every other stream's commits and pushes on `main` (0045 Phases 12 to 14, 0049) |
| End of Phase 2 | commits Phase 2; does not push; says `do phase 3` |
| Phase 3 | pushes `main` (after E6's gate if CL1 has started); on an explicit ask, tags `fleet/v0.2.0` on the green commit, as an annotated tag (`git tag -a`, P8), and pushes the tag. *Record pass 5 (E7):* **the freeze ends** when the tag is pushed and Phase 3 step 7 has recorded it; the coordinator then releases the held commits and pushes |
| End of Phase 4 | commits the close-out records and pushes them (`.md` only); hands the coordinator the go-mcp-lib entry gate |

## Cross-repository execution order (record pass 4)

1. ~~Both repositories: record pass 4 committed and pushed by the owner.~~ *Record pass 5:* this repository: record
   pass 5 committed and pushed by the owner (`.md` only). go-mcp-lib's record passes are not a step here (E1 holds).
2. In parallel, independent: go-mcp-lib builds `docs/decisions/0022-MADR-make-wsl-linux-preflight-role-non-required.md`
   (another stream; its own pair) and, *record pass 5,* commits it first; then commits 0016's record passes, staged by
   path with only `docs/README.md`'s 0016 hunk. This plan runs Phases 0 to 3, with the E7 freeze from Phase 1's commit
   to the pushed tag.
3. This plan, Phase 3: the move pushed, CI green (G19), `fleet/v0.2.0` tagged (annotated, P8) and pushed, the P2
   evidence and P3 read recorded, the E7 freeze lifted.
4. This plan, Phase 4: the hand-off to the coordinator.
5. go-mcp-lib `0016-PLAN-adopt-go-mcp-lib-in-first-fleet-consumers.md` Phase 9 removes go-mcp-lib's `fleet/`, only when
   all hold: FR05, the P2 evidence (FR50, FR59), 0022 built and committed (FR62), and the owner's `do phase 9`.
6. mcp-server-duckduckgo moves to the new path under its own record (P4), on its own timeline; until then it builds on
   go-mcp-lib `fleet/v0.1.0` from the proxy.

## Phases

### Phase 0: re-ground and entry gates (read-only, scratch only)

0. *Record pass 4, the first step.* Re-ground every line the MADR cites at the HEAD found, in both repositories: the
   grounding table, sections 3, 4 and 11 (the "Fleet legs" root lines: `ci.yml:63`, `:70-81`, `:83-87`, `:89-96`,
   `:125-129`, `:217`, `:245-252`, `:270`, `:313-317`, `:345-355`, `:460`; `Makefile:25`, `:64`, `:67`, `:70`, `:73`,
   `:81`), `ci_contract_check.py:45-49`, `:204-219`, `:290-304`, `go_pin_check.py:36`, `:133-159`, `:216-242`,
   `go_pin_check_test.py:235`, `:254`, `guard.go:231-243`, and `CLAUDE.md`'s CL1 sentence. A moved line is re-cited in
   the execution record; a changed meaning stops the phase.
1. `git log -1 --format=%h` at or after `7196cf1`; `git status --short --branch` shows `main` level with origin (E2);
   `python3 scripts/check_records.py --next` prints a number above 0048. The owner's uncommitted files are as listed
   in the Grounding Reference, or the owner's later state; none is touched. *Record pass 4 (E5):* after `git fetch
   origin`, `git status --short --branch` prints exactly `## main...origin/main`; ahead or behind stops the phase until
   the owner pushes or pulls. At `dcf4d44` it was level; this record pass's own commit must be pushed first.
2. E2: `gh run list --branch main --workflow CI --limit 3` (read only): the run for the pushed head succeeded. *Record
   pass 4 (G19):* `gh run list --branch main --workflow CI --limit 10 --json headSha,status,conclusion,databaseId`
   (read only) holds a run whose `headSha` equals `git rev-parse origin/main`, `completed`, `success`; its jobs
   (`gh run view <id> --json jobs`) show `smoke` and `publish` `skipped` and every other job `success`. A run not yet
   completed is waited for with one bounded `gh run watch <id> --exit-status` under a timeout, not a loop. The same read
   against run 49149837542 (`26f2a04`, `failure`) is its plant.
3. E1: in go-mcp-lib, `git log -5 --format='%h %s' -- docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`
   shows the amendment commit; read its FA16 row and amendment. Absent: stop. *Record pass 2:* after `git fetch
   origin` there, the amendment's status line at `origin/main` says `accepted` and the commit that set it is an
   ancestor of `origin/main` (MADR row E1); otherwise stop. Then record `git rev-parse origin/main` in full as the C9
   copy source commit, and read duckduckgo's `go.mod:3,5,11-12` for P4. *Record pass 4:* the C9 SHA is go-mcp-lib's
   `origin/main` head at this step (it was `ce43c67…` on 2026-12-15), not the last commit to touch `fleet/` (`9695072…`);
   `git diff --stat <C9> 9695072 -- fleet` is empty. It is recorded once; a later go-mcp-lib commit (for one, 0022's
   build) does not change it.
4. Re-read every line the MADR's "Grounding facts" cites, in both repositories. A moved line is re-cited in the
   execution record; a changed meaning (for example a fleet `.go` file changed since `fleet/v0.1.0`, or a new importer)
   stops the phase.
5. Copy go-mcp-lib's `fleet/` at the C9 commit (`git archive`) into a scratch clone of this repository at HEAD, less
   the files C7 drops. Apply the move as Phase 2 will, *record pass 5 (C11):* including `gofmt -w` over the 4 test
   files whose imports the rewrite unsorts (record `gofmt -l fleet` before it, listing exactly those 4, and after it,
   empty; the diff against the source names only their moved import lines), and
   re-run 0043 E1 (~~8~~ 6 rewrites, old prefix absent), E2a (fleet tidy: only the two go-mcp-lib `v0.1.0` lines added to
   `go.sum`), E2b (build, vet, `go mod verify`), E2c (fleet `go test -count=1 ./...` through `run-heavy`, ~~37 tests and
   `TestMain`~~ the 35 tests of C10 and no `TestMain`), E2d (root `go list ./...` without `fleet/`; root tidy a no-op),
   E5a, E5b and E6 (`go test -tags
   magictoolstestseam ./internal/testsafety` in the scratch clone: ~~exactly one finding, `fleet/recall/legacy_test.go:202`~~
   no finding under `fleet/`, and G13's plant gives exactly one).
6. In the same scratch clone: `golangci-lint run -c ../.golangci.yml ./...` in `fleet/` under linux, windows and darwin
   (G12: 0 findings, else stop); `gofmt -l fleet` empty; `python3 scripts/go_pin_check.py` at HEAD (the baseline) and
   with `--root <scratch>`: the scratch run adds exactly `one-go-mod` ~~and `stray-version`~~ FAIL to the baseline (G14's
   premise; record pass 2: no fixture line); `ci-go-source` counts 4. Record pass 2: the B5 query (`go list -deps -test
   -tags magictoolstestseam,debuglive,launchdlive -json ./...` in `fleet/`, under linux, darwin and windows) lists no
   direct go-sdk import; `govulncheck ./...` in `fleet/` exits 0, with its findings recorded (G16; a called finding
   stops the phase as a deviation).
7. *Record pass 4.* In the same scratch clone: apply G20's `Makefile` lines and run `make -n test race fmt vet lint`
   (prints, runs nothing) to read each fleet line back; on this host, `GOWORK=off go env GOTOOLCHAIN` in `fleet/`, and
   in a throwaway copy of the scratch `fleet/` with its `go` line raised above `go 1.27.5` (to the newest released Go 1.27
   patch if one exists, else to the next unreleased one), `GOWORK=off GOFLAGS=-mod=mod go list -m` with `GOTOOLCHAIN`
   unset: record whether Go fetches that toolchain or fails (the premise of G21's
   options; recorded, not acted on; *record pass 5:* G21 is ruled (a), so this is evidence for the execution record
   only). Read CL1's sentence in `CLAUDE.md` and record it (E6). *Record pass 5 (E7):* record `git rev-parse origin/main`
   as the Phase 0 head, the base of Phase 3's `git log <Phase 0 head>..origin/main` read.

Exit: no blocker; every cited line held or re-cited; steps 5 to 7 recorded with commands, exit codes and outputs;
E1, E2 and E5 hold; ~~G21 ruled~~ the Phase 0 head recorded (G21 was ruled in record pass 5).
*Record pass 6, 2026-12-15:* pass 1 stopped at step 6 on G12 (6 findings, Deviation 1). The owner ruled the fixes into
the copy (C12), so the one open item of this exit, "0 findings", moves to Phase 1 step 1: a scratch lint over the fixed
copy, linux, windows and darwin. Phase 0 is otherwise complete: steps 0 to 5 and 7 are recorded, E1, E2 and E5 hold, the
C9 SHA and the Phase 0 head are recorded. No Phase 0 pass 2 is needed unless `main` or `origin/main` moves before Phase 1
(E5, E7), in which case the owner is asked.

### Phase 1: the checks first, red (this host; no binary of this module runs)

0. *Record pass 6 (C12), the first step: Phase 0's open exit, run in a scratch clone.* Rebuild the scratch move as
   Phase 0 step 5 did (a clone at HEAD, `git archive ce43c6728f33e2293aef3927bf221a194060f0b0 fleet` less C7's files, six
   rewrites, `go.mod` and `doc.go` edits, `gofmt -w` of the 4 files), then apply C12's six fixes exactly as the MADR's row
   C12 words them. In `fleet/` with `GOWORK=off`: `gofmt -l .` empty; `go build ./...`, `go vet ./...` and `go mod tidy`
   (no change) exit 0; `CGO_ENABLED=0 go test -count=1 ./...` through `run-heavy` exit 0 with 35 `--- PASS`; `golangci-lint
   run -c ../.golangci.yml ./...` (v2.15.0, the Phase 0 binary) under linux, windows and darwin, each exit 0 with `0
   issues`, status captured before any filter. A new finding, or one of the six surviving, is a deviation for the owner
   (not a fourth edit): in particular, if lint flags `ignoreErr`'s empty body or the `panic`, stop and put it to the
   owner. Record the commands and exit codes in the execution entry. This is also the first run of C12's plants:
   restore `_ = session.Close()` at `recall.go:264` in a throwaway copy and the lint exits 1 naming it (record the text).
1. Write `scripts/fleet_boundary_check.py` and its test. Run it on HEAD (no `fleet/`): `module-path` FAIL, the others
   FAIL or report the missing file; record the output. *Record pass 5 (G21):* `fleet-go-line` is among them and FAILs
   on HEAD naming the missing `fleet/go.mod`. *Record pass 7 (Deviation 2 (a), owner ruling "Amend (a), automate
   (b)"):* "the others FAIL or report the missing file" holds for every case but two: `root-not-requiring-fleet` (B3,
   M5) and `no-go-work` (G17) print `ok` on HEAD by design, since each asserts an absence that already holds and
   neither reads `fleet/`. Their failing evidence comes from their plants (M5's `require`; G17's `go.work`), not
   from HEAD.
2. Write `scripts/fleet_consumer_smoke.py` and its test (the test runs over a temporary stand-in module, not the tree).
   *Record pass 6 (C12):* write `scripts/fleet_copy_diff_check.py` and its test. The script takes `--source` (a directory
   holding `git archive <C9 SHA> fleet`, less C7's files) and `--target`, compares each file, and holds the allowed
   changes as a table (C1's rewrites, C3, `go.mod`, `go.sum`, `CHANGELOG.md`, C11's four moved import lines, C12's six
   fixes as the row C12's exact lines); it prints `ok copy-diff` or `FAIL copy-diff: <file>:<line> <why>` per unexpected
   line and goes on, exit 1 on any FAIL. Its test builds temporary source and target trees and has cases: the scratch
   move of step 0 passes; each of the six fixes missing makes one FAIL naming it; one unrelated comment edit in a carried
   file makes one FAIL naming that line; a site fixed another way makes one FAIL; a missing carried file and an extra
   uncarried file each FAIL. The script reads the scratch copy of step 0 as its real-world input and is run on it. It is
   not wired into CI (it needs go-mcp-lib's source).
3. Add the `ci_contract_check.py` cases and their tests; run the check on HEAD's `ci.yml`: every `fleet-*` case FAIL,
   `tags-v-only` ok.
4. Amend `go_pin_check.py` and its tests (G14).
5. Write `scripts/plants/0048-fleet-move.json`: the plants named in the MADR's state table. G10's experiment: a scratch
   repository with tag `v1.0.0`, one commit, then `fleet/v0.2.0`; `git describe --tags --always --dirty` prints the
   fleet tag and the `--match 'v[0-9]*'` form prints `v1.0.0-1-g…`. *Record pass 3:* `changelog-source`'s test and plants
   match the reworded entry (MADR row C9): a 7-character SHA, a missing "at commit ", and the old import path (which
   also fails `no-old-path`) each print `FAIL`.
6. Every script's test file passes. No tree file outside `scripts/` changes in this phase.
7. *Record pass 4.* `go_pin_check.py` cases as MADR row G14 (pass 4): the case at `go_pin_check_test.py:254` keeps
   `{"one-go-mod", "stray-version"}`; new cases with a fleet `go.mod` at `go 1.27.5` (no FAIL), at `go 1.27.0`
   (`go-line`, `stray-version`), with a `toolchain` line (`no-toolchain`), and a third `go.mod` (`one-go-mod`). The
   amended script, default mode, on HEAD (no `fleet/`): the same result as Phase 0's baseline. `makefile-modules`
   asserts G20's five lines exactly. G21, ruled (a) in record pass 5: `fleet-go-line` in `scripts/fleet_boundary_check.py`
   and its test in `scripts/fleet_boundary_check_test.py`, comparing `fleet/go.mod`'s `go` line with the root's as read
   and refusing a `toolchain` line; three plants in `scripts/plants/0048-fleet-move.json`, each in a scratch copy and
   each printing `FAIL fleet-go-line`: fleet at `go 1.27.6` against the root's `go 1.27.5`; a `toolchain go1.27.6` line;
   the root raised to `go 1.27.6` with fleet unchanged. ~~(b) the `--toolchain` test; (c) nothing.~~ *Record pass 5
   (C11):* the plants file also holds C11's, a scratch copy of the moved tree with one of the 4 import blocks restored
   unsorted, where `gofmt -l` lists that file; *record pass 6:* and C12's two plants (a restored lint site, an unrelated
   extra edit; the third, a site fixed another way, is a `fleet_copy_diff_check_test.py` case). G18's plant
   (a `fleet` job in `release.needs` with its result in the `if:`) fails `release-tag-needs-smoke` on a scratch
   `ci.yml`. `python3 scripts/ci_contract_check.py` on HEAD: every existing case ok, every `fleet-*` case FAIL.
8. *Record pass 4.* Light checks: `make check-records`, `make markdownlint`. Stage by path (`scripts/` only); the owner
   commits. **No push** (Prerequisites, commit and push boundaries).

Exit: no blocker; the new cases red on HEAD as stated; each script's tests pass; each new case seen failing on its
plant; the owner's commit made and not pushed. *Record pass 6:* and step 0's scratch lint over the fixed copy exited 0
under all three GOOS with the 35 tests passing, and `fleet_copy_diff_check.py` passed on that scratch copy and failed on
both of C12's plants.

### Phase 2: the move (this host and a picked dev host)

1. Copy the ~~21~~ 17 files from go-mcp-lib's `fleet/` at the ~~Phase 0 head~~ C9 commit; apply the ~~8~~ 6 rewrites; edit
   `fleet/go.mod` and `fleet/doc.go` (C3); run `go mod tidy` in `fleet/`; write `fleet/CHANGELOG.md` with the C9 SHA. *Record pass 5 (C11):* then `gofmt -w` over the 4 test files
   (`fleet/diagnostics/tool_test.go`, `fleet/orchestrator/orchestrator_test.go`, `fleet/recall/recall_test.go`,
   `fleet/stdio/stdio_test.go`), after the rewrite and before the checks of step 4. *Record pass 6 (C12):* then the
   six fixes of MADR row C12, after the rewrite and `gofmt` and before the checks, each as that row words it:
   `buffer.go` `Buffer.init`; `tool.go` `schemaTypeKey` at its 3 keys; `recall.go` `ignoreErr` and its 3 calls;
   `recall_test.go` `chainMentions`. Run `gofmt -l fleet` again after them (empty). `fleet/CHANGELOG.md`'s entry names
   the six fixes as MADR section 1 words it. *Record pass 3:* its v0.2.0 entry reads "moved from go-mcp-lib's fleet module at
   commit <SHA>" and never spells the old import path (`no-old-path`).
2. ~~Add the allowlist entry (G13);~~ edit the `Makefile` (G4, G5, G10, G17) and `ci.yml` (G1 to G3, G6, G7, G11, G16,
   G17). (Record pass 2: no allowlist entry, G13.) *Record pass 4:* exactly the lines and steps of MADR section 11
   "Fleet legs" (G20), no new job (G18); then read the edited `ci.yml` and `Makefile` whole against that table.
3. Append the dated notes to ~~0010,~~ 0033 and 0042 (~~R1 to R3~~ R2, R3); write the `docs/architecture.md` section;
   update the 0048 rows in `docs/README.md` (hunk-only).
4. Checks, each with its exit status captured before any filter:
   - record pass 2: the CHANGELOG SHA equals the Phase 0 record, `git -C <go-mcp-lib> merge-base --is-ancestor <SHA>
     origin/main` exits 0, and the carried-test comparison of C10 prints no difference;
   - `python3 scripts/fleet_boundary_check.py`: every case ok;
   - `python3 scripts/ci_contract_check.py`: every case ok;
   - `python3 scripts/go_pin_check.py`: every case ok, except a case Phase 0 recorded as already failing at HEAD, which
     must fail identically (pre-existing, reported); `ci-go-source` counts 4;
   - `git diff --exit-code -- go.mod go.sum` exit 0 (M5);
   - `git diff --no-index --stat <scratch copy of go-mcp-lib fleet at the C9 commit, less C7's files> fleet` lists
     only C1's files, C3's comments, `go.sum` and the new `CHANGELOG.md`; each line reviewed (C4); *record pass 5
     (C11):* in the 4 test files the only changed lines are the rewritten import line and its move, and any other
     changed line is a FAIL; *record pass 6 (C12):* the diff is taken by `python3 scripts/fleet_copy_diff_check.py
     --source <git archive of the C9 commit's fleet, less C7's files> --target fleet`, which must print `ok copy-diff`
     (exit 0): only C1's rewrites, C3, C11's moves, `go.sum`, `CHANGELOG.md` and C12's six fixes differ; the
     production line count after the fixes (it was 1,162 in 8 files) is recorded;
   - in `fleet/`: `go vet ./...`, `CGO_ENABLED=0 go test -count=1 ./...` through `run-heavy`, and
     `python3 scripts/fleet_consumer_smoke.py` (`consumer-build`);
   - root `go test -tags magictoolstestseam ./...` on the picked host through `run-on-host` with H1's `--need`
     (`TestModuleSafety` passes with no allowlist change);
   - `make race` through `run-on-host --race` (both modules);
   - `make lint` under linux, windows and darwin (G4);
   - `gofmt -l cmd internal fleet` empty (*record pass 5, C11:* status captured, output read, then the filter);
   - `make check-records` and `make markdownlint`;
   - *record pass 4:* `make lint` under the three GOOS and the fleet `go test` through `run-heavy`; `make race` through
     `run-on-host --need linux --race` (H1; never WSL); `actionlint .github/workflows/ci.yml` exit 0;
     `python3 scripts/go_pin_check.py` `ci-go-source` counts 4 (G9, G18); `git diff --exit-code -- CLAUDE.md` exit 0.
5. Plants: `python3 scripts/plant.py` over `scripts/plants/0048-fleet-move.json` in a scratch clone of the staged
   tree (*record pass 6:* including C12's two: a lint site restored, and an unrelated extra edit); every case CAUGHT, with its failure text in the execution record.
   *Record pass 7 (G22):* before `plant.py`, the baseline: `python3 scripts/fleet_copy_diff_check.py --source <git archive
   of the C9 commit's fleet, less C7's files> --target fleet` in that scratch clone prints `ok copy-diff` once, naming
   the resolved source directory it compared, so that the copy-diff plants are judged against the C9 source and not
   another. Then `plant.py` runs with `FLEET_COPY_SOURCE` set to that same directory, through
   `~/.agents/skills/available-dev-hosts/scripts/run-heavy --` (the C12 (b) case runs golangci-lint). There is no
   `by_hand` list: C12 (b), C11, P2 (which reads the public proxy), G10 and G17's `go.work` are `plant.py` cases, and
   none is run by hand.
6. Stage by path: the files of the Scope table, `docs/README.md` hunk-only. The owner commits. Record the C9 SHA in
   this phase's execution entry as well. *Record pass 4:* **no push**; Phase 3 pushes Phase 1's and Phase 2's commits
   together.

Exit: no blocker; every decided row's check ok and its plant caught; root unchanged; the owner's commit made and not
pushed.

### Phase 3: CI and the tag (the owner pushes and tags)

0. *Record pass 4 (E6).* Read CL1's sentence in `CLAUDE.md` at HEAD and quote it in the execution record. If it still
   says "not yet started", go to step 1. If it names a commit, this push changes non-`.md` files, so before it:
   `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- make smoke-gate` on this macOS machine,
   `run-on-host --need linux --no-wsl -- make smoke-gate` and `run-on-host --need windows -- python
   scripts/smoke_gate.py`, one at a time, at the commit being pushed with a clean tree; each exit 0, its
   `result-<run id>.json` named. A non-zero exit is a deviation for the owner; exit 3, or exit 2 with `stale-marker`,
   stops all work against the service and goes to the owner with the result file quoted (`CLAUDE.md`).
1. The owner pushes `main`. Record the CI run: every job green, the fleet steps present in the `go` and both
   `go-native` logs, `smoke` unchanged. *Record pass 4:* "green" as G19: the run whose `headSha` is the pushed commit
   `completed`/`success`, `smoke` and `publish` `skipped`, every other job `success`; the fleet steps of G20 present in
   the `go`, both `go-native` and the `release` logs; `main` level with `origin/main` (E5). *Record pass 5 (E7):*
   `git log --format=%h <Phase 0 head>..origin/main` names only the move's commits, Phase 1's and Phase 2's, and the
   run's `headSha` equals Phase 2's commit; any other commit in that range, or a run for another SHA, is a deviation
   for the owner (the freeze did not hold). Its plant, in a scratch clone with one other commit placed between the
   Phase 0 head and the move's commits: the comparison prints `FAIL` naming that commit.
2. On the owner's explicit ask only: the owner tags `fleet/v0.2.0` on that commit and pushes the tag. *Record pass 5
   (P8):* the tag is annotated (`git tag -a`), as the root tags are. Before it, P8's plant in a scratch clone: an
   annotated tag, and a lightweight tag, on the parent commit; the peeled-SHA comparison of step 6 prints `FAIL` for
   each. No CI run starts
   for it (G8); record that. *Record pass 4 (G19):* `gh run list --limit 5 --json headSha,event,headBranch,createdAt`
   shows no run created after the tag push for `fleet/v0.2.0`. No root `v*` tag is placed by this plan.
3. ~~`python3 scripts/fleet_consumer_smoke.py --version fleet/v0.2.0` in a scratch directory with the default `GOPROXY`
   and `GOWORK=off` (P2); its plant, `--version fleet/v0.1.0`, fails with "unknown revision" or "invalid version".~~
   *Record pass 2:* the P2 evidence (MADR section 7), (1) to (3), in an empty scratch module with
   `GOPROXY=https://proxy.golang.org`, `GOSUMDB=sum.golang.org`, `GOPRIVATE`, `GONOPROXY` and `GONOSUMDB` empty,
   `GOFLAGS=-mod=mod` and `GOWORK=off`; its plant, `--version fleet/v0.9.9`, fails in resolution with a message naming
   `v0.9.9`. *Record pass 5 (P2(2)):* `@latest` is read once; if it does not name `v0.2.0` or later, one bounded wait
   of 300 seconds (a single command, no loop), then it is read once more. A stale answer once is not a deviation;
   a stale answer twice is, and stops the phase for the owner. `@v0.2.0` gets no wait. The wait and both reads, with
   timestamps, go in the execution record.
4. `go mod download -json github.com/maccavelli/mcp-server-magictools/fleet@v0.2.0`; read the `Zip` it names with
   Python's `zipfile`: it lists `LICENSE` at the module's top per M6's ruling, byte for byte equal to the root `LICENSE`
   at the tagged commit (P3), the ~~21~~ 17 moved files and `CHANGELOG.md`, and no file from outside `fleet/`. A zip
   without `LICENSE` stops the phase as a deviation for the owner. P3's plant: the same read over a scratch copy of the
   zip with `LICENSE` removed prints `FAIL`.
5. `git tag --list 'fleet/*'` lists only `fleet/v0.2.0` (M2).
6. Record pass 2 (P7, C10): record the tag's SHA from `git ls-remote --tags origin refs/tags/fleet/v0.2.0`, and the
   `Sum` and `GoModSum` from step 4's JSON, in the execution record; never move, re-point or delete the tag. Re-run
   C10's comparison against the tag. *Record pass 5 (P8):* the `ls-remote` read is the two-line one of MADR section 7
   (1), `git ls-remote --tags origin refs/tags/fleet/v0.2.0 'refs/tags/fleet/v0.2.0^{}'`: record the tag object's SHA
   and the peeled commit's SHA, both. `git cat-file -t fleet/v0.2.0` prints `tag`. `git rev-parse fleet/v0.2.0^{commit}`
   equals the peeled `ls-remote` SHA, equals the G19 run's `headSha` (Phase 2's commit), and
   `git merge-base --is-ancestor <it> origin/main` exits 0; any mismatch is a deviation. Never compare the tag
   object's SHA with a commit.
7. *Record pass 5 (E7):* record that the tag is pushed, and the time. The freeze on other streams ends here; the
   coordinator releases the held commits and pushes, which are then pushed against a `main` that carries the move.

Exit: CI green on `main`; P2 and P3 ok; tag published, annotated; P7's two SHAs recorded and P8's comparison ok; the
freeze lifted.

### Phase 4: close-out and hand-offs

1. Write P4's notice for mcp-server-duckduckgo into the execution record and hand it to the coordinator for its
   follow-ups: the new path, v0.2.0 with no API change, the 7 files and `go.mod:11-12`, the old tag still resolvable;
   record pass 2: its `go 1.27.0` and `toolchain go1.27.4` against v0.2.0's `go 1.27.5`, its own record's move, no
   backward-compatibility work.
2. Hand the coordinator P2's evidence as the entry gate of go-mcp-lib's removal phase (P6), with ~~P5's ruling~~ the C9
   SHA (go-mcp-lib 0016 FR56), P7's two tag SHAs, tag object and peeled commit (FR59; record pass 5, P8), C10's 35 names (FR57), and P5's ruling: no deprecation tag.
   *Record pass 4:* the hand-off also states that go-mcp-lib's Phase 9 waits for its 0022 built and committed (0016
   FR62, owner ruling of 2026-12-15), which this plan does not check or wait for.
3. Set this PLAN to `complete` and update its `docs/README.md` row (hunk-only), when every completion criterion holds.

Exit: both hand-offs made; the PLAN's status updated.

### Phase 5 (record pass 8, 2026-12-15; approved): C10 as a committed script, and the stale "0016" comments

Rows AF1 to AF11 of the MADR's section 15, all decided; no row is open. The owner's rulings, 2026-12-15: AF2, "C9 source
vs the tag (Recommended)"; AF6, "Fix with AF5 (Recommended)". Prerequisites: the owner has accepted record pass 8,
approved this phase and said `do phase 5`. Phases 0 to 4 stay as executed; this PLAN's status moves from `implemented`
to `in-progress` when this phase's build starts (the `docs/README.md` row then changes with it) and back to
`implemented` at this phase's exit. No built binary of this module runs; no tag is cut (AF7); stage by path; never
commit, push or tag. The steps are the ruled ones (AF2: the tag's copy against C9's source, by hand, never the working
tree; AF6: all six citations).

**Files.** `fleet/orchestrator/orchestrator.go`, `fleet/recall/recall_test.go` (AF5); `fleet/doc.go` and
`fleet/orchestrator/orchestrator_test.go` (AF6); `scripts/fleet_carried_tests_check.py` and
`scripts/fleet_carried_tests_check_test.py` (new, AF1); `scripts/plants/0048-phase-5.json` (new); the docstring of
`scripts/fleet_copy_diff_check.py` (AF8); this PLAN's execution record. Not `fleet/CHANGELOG.md`, not `ci.yml`.

1. **Re-ground (read only).** At HEAD, re-read `fleet/orchestrator/orchestrator.go:1-9` and `:27`,
   `fleet/recall/recall_test.go:572-575` and `:645-647`, `fleet/doc.go:11`, `fleet/orchestrator/orchestrator_test.go:71`,
   `scripts/fleet_copy_diff_check.py:1-26`, `scripts/plants/0048-fleet-move.json:96-99`, and the scratch helper if it
   is still present (its logic is restated in section 15 either way; the committed script compares pairs, AF1). In go-mcp-lib: `git fetch origin`, then
   `git merge-base --is-ancestor ce43c6728f33e2293aef3927bf221a194060f0b0 origin/main` exit 0, and extract
   `git archive ce43c67… fleet` into the session scratch (AF4). Extract `git archive fleet/v0.2.0 fleet` into the
   scratch too. `git tag --list 'fleet/*'` prints only `fleet/v0.2.0`. Make the **scratch clone T**: a clone of the staged tree whose
   `fleet/` is replaced by the tag extraction (steps 4 and 6 use it). A difference from section 15 stops the phase:
   deviation, owner first.
2. **Tests first (AF1).** Write `scripts/fleet_carried_tests_check_test.py` with the cases AF1 names (`good-copy`,
   `missing-test`, `legacy-restored`, `duplicate`, `moved-between-packages`, `source-not-c9`, `source-fleet-subdir`,
   `source-from-env`, `unreadable-target`, `non-test-file-ignored`), over temporary trees, each printing `ok <case>` or
   `FAIL <case>: <why>` and going on. Run it with no script present: every case FAILs ("the script under test is
   absent"), exit 2.
3. **The script (AF1, AF2).** Write `scripts/fleet_carried_tests_check.py` until the tests pass. Then the one real
   run, status captured before any filter: `--source <C9 extraction> --target <tag extraction>`, exit 0, `ok
   carried-tests: 35 tests (diagnostics 12, orchestrator 6, recall 15, stdio 2)`. There is no run against the working
   tree (AF2).
4. **Plants (AF1, AF4).** Write `scripts/plants/0048-phase-5.json`, one case per weakened check AF1 names (nine), each
   an anchor in `scripts/fleet_carried_tests_check.py` that occurs once, its replacement, the command
   `["{python}", "scripts/fleet_carried_tests_check_test.py", "--case", "<case>"]` and the case that must FAIL as
   `test`: the missing-pair loop skipped (`missing-test`); the not-carried loop skipped (`legacy-restored`); the
   duplicate check skipped (`duplicate`); the source-count check skipped (`source-not-c9`); the pair reduced to the
   name alone (`moved-between-packages`, N2); the `fleet/` subdirectory fallback removed (`source-fleet-subdir`); the
   `FLEET_COPY_SOURCE` read removed (`source-from-env`); the read-error handler removed (`unreadable-target`, which
   then ends in a traceback or exit 1, not exit 2 with a FAIL line); the `*_test.go` filter dropped
   (`non-test-file-ignored`, N1). Plus C10's own plant, a tenth case: a carried test renamed out of the test set in
   T's `fleet/` (the one occurrence of `func TestRunShutdownClassified(` becomes `func xTestRunShutdownClassified(`),
   with the command `["{python}", "scripts/fleet_carried_tests_check.py", "--target", "fleet"]` and `test`
   `carried-tests`. Run in T: `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- env
   FLEET_COPY_SOURCE=<C9 extraction> python3 scripts/plant.py scripts/plants/0048-phase-5.json --repo <T>`: exit 0, all
   ten CAUGHT. AF4's plant: the script with `--source <tag extraction>` (35 pairs, not 40), exit 1, `FAIL source`.
   Record each failure's text.
5. **The comments (AF5, AF6).** Edit only the six comment paragraphs AF5 and AF6 name, to the texts in the MADR,
   re-wrapped (`orchestrator.go:5` and `:27`, `recall_test.go:572` and `:645`, `doc.go:11`, `orchestrator_test.go:71`).
   A read with the file-search tool: every `0016` and every `FA17` under `fleet/` sits in a comment that holds
   `0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md` (six citations, six names). Plant: the same read on a
   scratch copy with each of the six old texts restored in turn lists that bare citation (six runs).
6. **C12's copy-diff (AF8).** Add to `fleet_copy_diff_check.py`'s docstring the sentence that its target is the tag's
   `fleet/` from record pass 8 on (AF8), with the row cited. Runs: `--source <C9 extraction> --target <tag
   extraction>`, exit 0, `ok copy-diff`; `--target fleet` on the edited working tree, exit 1, `FAIL copy-diff` lines
   naming only the lines of step 5's six paragraphs. Plant: in a scratch copy of the edited `fleet/`, one extra edit
   outside those paragraphs (`fleet/stdio/stdio.go:1`), and the working-tree run names it too. Then, in T, `run-heavy -- env FLEET_COPY_SOURCE=<C9 extraction> python3
   scripts/plant.py scripts/plants/0048-fleet-move.json --repo <clone>`: exit 0, every case CAUGHT (64 at the move).
7. **Gates (AF10).** Status captured before any filter:

   | Gate | Host and command | Expect |
   | :--- | :--- | :--- |
   | `gofmt -l cmd internal fleet` | this macOS machine | exit 0, empty |
   | `make lint` under linux, windows, darwin | this macOS machine, `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, one at a time | each exit 0, root and fleet `0 issues.`; plant: `recieve` in the new `orchestrator.go` comment in a scratch copy, `misspell` names it |
   | fleet tests | this macOS machine `run-heavy -- env GOWORK=off CGO_ENABLED=0 go -C fleet test -count=1 ./...`; the Linux machine `run-on-host --need linux --no-wsl -- env GOWORK=off CGO_ENABLED=0 go -C fleet test -count=1 ./...`; the Windows laptop `run-on-host --need windows -- go -C fleet test -count=1 ./...` with `GOWORK=off` | exit 0 each, 4 packages `ok` |
   | boundary, contract, go pin | `python3 scripts/fleet_boundary_check.py`, `python3 scripts/ci_contract_check.py`, `python3 scripts/go_pin_check.py` | exit 0 each (`no-old-path`, `changelog-source` ok) |
   | tag and CHANGELOG (AF7) | `git tag --list 'fleet/*'`; the diff | only `fleet/v0.2.0`; `fleet/CHANGELOG.md` absent; plant: a lightweight `fleet/v0.2.1` in a scratch clone, two lines |
   | records | `python3 scripts/check_records.py --check-all`, `npx --yes markdownlint-cli2@0.23.2 --no-globs <this PLAN>` | exit 0 each |

   `git status --porcelain` lists only the phase's files and no `__pycache__`. Stage by path; the owner commits. The
   push follows `CLAUDE.md` as it reads then (CL1).

| Row | Test or check | Plant |
| :--- | :--- | :--- |
| AF1 | the script's ten test cases (step 2); the real run of step 3 | the nine weakened checks, among them one for each of `source-fleet-subdir`, `source-from-env`, `unreadable-target`, `non-test-file-ignored` and the moved-test pair check (N1, N2); C10's deleted test |
| AF2 | the one real run against the tag's copy (step 3); no working-tree run | as AF1 |
| AF3 | `ci.yml` absent from the diff | none (no check added) |
| AF4 | the go-mcp-lib ancestry read and archive (step 1) | the tag extraction as source, `FAIL source`; the residual risk (history rewrite) is recorded in AF4 and has no check beyond the ancestry read |
| AF5 | the citation read (step 5); the copy-diff scope (step 6) | `:572`'s old text restored |
| AF6 | the same read over all six citations (step 5); the copy-diff scope (step 6), whose expected lines name all six | each of the six restored in turn |
| AF7 | the tag list; CHANGELOG absent from the diff | a lightweight `fleet/v0.2.1` |
| AF8 | copy-diff over the tag (ok) and the working tree (only step 5's six paragraphs); 0048's plant file in T | an extra edit outside the paragraphs |
| AF10 | step 7's gates | `recieve` caught by `misspell` |
| AF11 | the diff names only the phase's files | none (no check) |

AF9 is out of scope and has no test.

**Ordering.** Independent of go-mcp-lib's 0016 Phase 9 (AF4: the source is read from history), of 0045's paused Phase 12
and its Phase 15, of 0042's Phase 5 and of 0049's deferred build: none edits these files. 0045's Phase 15 step 5 and
this phase's step 6 both run `0048-fleet-move.json` in a scratch tree whose `fleet/` is the tag's. No freeze: the commit
changes no CI file and is green alone.

Exit: no blocker; every decided row AF1, AF3 to AF8, AF10 and AF11 checked as the table says; every plant caught; the
copy-diff over the working tree names only step 5's six paragraphs.

## Rollback

- **Before the tag:** the change is one staged or committed set; reverting it restores HEAD. go-mcp-lib's copy and its
  `fleet/v0.1.0` are untouched, so no consumer is affected.
- **After the tag:** a published version is immutable in the proxy and the checksum database. Never delete the tag, and
  (record pass 2, P7) never move or re-point it. A
  defect is fixed in `fleet/v0.2.1`; a version that must not be used is listed in a `retract` directive in
  `fleet/go.mod` in that release. go-mcp-lib's removal phase waits until the new path has a good version (P6), where
  "good" means it passes the P2 evidence (MADR section 7; record pass 2, K3).
- The root module is never changed by this plan, so the MagicTools binary needs no rollback.

## Completion Criteria

- Every decided row of the MADR's state table has its check ok and its plant caught, recorded in the execution record.
- The root `go.mod` and `go.sum` are unchanged, and `root-not-requiring-fleet` is ok.
- CI is green on `main` with the fleet steps in the `go` and `go-native` jobs.
- `fleet/v0.2.0` passes the P2 evidence, and its zip carries the root `LICENSE`.
- ~~0010,~~ 0033 and 0042 carry their dated notes; `make check-records` and `make markdownlint` exit 0.
- P4's notice and P6's hand-off are made, with the C9 SHA and P7's tag SHA.
- *Record pass 4:* ~~G21 ruled and its check, if any, ok with its plant caught~~ *record pass 5:* G21's `fleet-go-line` ok
  with its three plants caught; E6's CL1 reading recorded for the Phase 3 push; G19's run read recorded for the pushed
  and the tagged commit.
- *Record pass 6:* C12's `copy-diff` ok and `make lint` exit 0 under linux, windows and darwin, with both plants caught;
  the 35 carried tests pass; `fleet/CHANGELOG.md` names the six fixes; Deviation 1 resolved.
- *Record pass 5:* C11's `gofmt -l fleet` empty with its plant caught; E7's `git log` read names only the move's
  commits and the freeze lifted; the tag annotated (P8), both SHAs recorded, the peeled commit equal to the run's
  `headSha` and an ancestor of `origin/main`, its plants caught.
- *Record pass 8 (accepted), Phase 5:* AF2 and AF6 ruled; `scripts/fleet_carried_tests_check.py` committed with its
  tests (ten cases, among them the four untested behaviours and the moved test), every plant caught (nine weakened
  checks and C10's deleted test), `ok carried-tests` against the tag; the six citations (the three "0016" and the three
  `FA17`) name go-mcp-lib's record by repository and full filename; the copy-diff green over the tag and naming only
  those six paragraphs over the working tree; no `fleet/v0.2.1` tag and no CHANGELOG entry; gofmt, lint under three GOOS and the fleet
  tests on three hosts green (AF1 to AF11).

## Pass history

No build pass yet.

- Record pass 2, 2026-12-13 (records only, no run): the owner's six rulings recorded (MADR section 9; rows P5, E1,
  C7, H1, M6; 0046 Q29); the missing-case review's findings resolved as rows C9, C10, B5, G16, G17, P2, P4, P6, P7;
  steps above amended by strike-through and dated notes. Both amendments stay `proposed`; no row is open.
- Record pass 3 (narrow), 2026-12-13 (records only, no run). Owner ruling: "Reword the CHANGELOG entry". The pass 2
  entry quoted the old import path, which `no-old-path` fails on, so "every case ok" (Phase 2 step 4) could not pass.
  `fleet/CHANGELOG.md`'s v0.2.0 entry now reads "moved from go-mcp-lib's fleet module at commit <SHA>" (full 40-character
  SHA kept: C9, go-mcp-lib 0016 FR56); `no-old-path` is unchanged. Phase 1 step 5 and Phase 2 step 1 apply
  it: `changelog-source`'s test and plants in `scripts/plants/0048-fleet-move.json` follow the new wording (plants: SHA
  shortened to 7 characters; "at commit " removed; the old import path present, which fails `changelog-source` and
  `no-old-path`). MADR row P7 and section 7 are corrected: a re-pointed tag fails on a direct fetch only, while
  `proxy.golang.org` serves the cached original. Both records stay `proposed`.
- Record pass 4, 2026-12-15 (records only, no run; reads at this repository `dcf4d44` and go-mcp-lib `ce43c67`, one
  read-only `gh run list`). The owner directed the pair be grounded in the current repository states and made
  actionable. Citations re-made: `ci.yml` `:452` to `:460` and `:340-350` to `:345-355`; the `smoke` job tag-only since
  `7a49155`; the `Makefile`'s +3 shift; `guard.go:231-243`; go-mcp-lib 26 commits since `v0.1.0`; the C9 SHA is
  go-mcp-lib's `origin/main` at Phase 0 (`ce43c67…` today, not `9695072…`). MADR section 11 adds G18 (no new job), G19
  (what green means; a `fleet/v*` tag beside the tag-only smoke), G20 (the exact fleet legs), E5 (level with origin), E6
  (0045's CL1 at each push), and G21 (open: a CI check of `fleet/go.mod`'s `go` line). This plan gains Phase 0 step 0
  and step 7, Phase 1 steps 7 and 8, the commit and push boundaries (no push between Phase 1 and Phase 3), Phase 3
  step 0, the row-to-check map, the owner actions and the cross-repository order, including go-mcp-lib 0016 FR62
  (owner, 2026-12-15: 0022 before Phase 9). The plan stays `proposed`.
- Record pass 5, 2026-12-15 (records only, no run; reads at this repository `dcf4d44` and go-mcp-lib `c070de7`). The
  owner's four rulings on the second missing-case review, quoted in MADR section 12: "Let gofmt re-sort
  (Recommended)" (C11: `gofmt -w` over 4 test files in Phase 0 step 5 and Phase 2 step 1; C4 accepts their moved
  import lines), "Freeze other streams (Recommended)" (E7: the freeze from Phase 1's commit to the pushed tag; Owner
  actions, Prerequisites, Phase 3 steps 1 and 7), "Annotated (Recommended)" (P8: annotated tag, two-SHA `ls-remote`
  read, every comparison peeled; Phase 3 steps 2 and 6, Phase 4) and "fleet-go-line case (Recommended)" (G21, closed:
  `fleet-go-line` in `scripts/fleet_boundary_check.py`, Phase 1 step 7). Written in as proposed by the review: the
  `@latest` read's single 300-second wait (P2(2); Phase 3 step 3), the go-mcp-lib commit order and the dropped
  "go-mcp-lib's record push" (Owner actions, Cross-repository order). `ci.yml` concurrency re-cited to `:11-15`. No row is
  open; the MADR is `accepted`; this PLAN stays `proposed`.
- Record pass 6, 2026-12-15 (records only, no run; reads at this repository `476af4c` and go-mcp-lib `ce43c67` with `git
  show`). The owner ruled Deviation 1: "Fix at the copy, in 0048 (Recommended)". MADR section 13 and row C12 decide the six
  fixes site by site (the `Buffer.init` error check with an unreachable `panic`, `schemaTypeKey`, `ignoreErr` for three
  session calls, `errors.As` in `chainMentions`); no row is open, because the `BufferOptions.resolved` error is provably
  unreachable for the zero options. This PLAN gains `fleet_copy_diff_check.py` (Scope; Phase 1 step 2), Phase 1 step 0
  (the scratch lint over the fixed copy, Phase 0's open exit), the fixes in Phase 2 step 1, the diff check and plants in
  Phase 2 steps 4 and 5, row C12 and annotations on C1, C4 and G12 in the row-to-check map, and Deviation 1's resolution.
  Annotated "byte for byte" claims: MADR section 2, rows C1, C4, G1, G12 and the Neutral consequence. The status stays
  `in-progress`.
- Record pass 7, 2026-12-15 (records, written with Phase 1 pass 2). The owner ruled Deviation 2: "Amend (a), automate
  (b)". MADR section 14 and row G22 add `scripts/plant.py`'s five optional keys and remove the `by_hand` list; 0045's
  row P1d is annotated. This PLAN gains the `plant.py` Scope row and the out-of-scope note, Phase 1 step 1's
  annotation, Phase 2 step 5's baseline and `run-heavy`, row G22 and five annotations in the row-to-check map, and
  Deviation 2's resolution. No row is open; the status stays `in-progress`.
- Record pass 8, 2026-12-15 (records only, no run; reads at this repository `c3bb6b2`). After the build, the owner
  asked to scope and spec its follow-ups: "scope and spec these". MADR section 15 adds rows AF1 to AF11 (C10's
  comparison committed; the "0016" comments; the tag, CHANGELOG and copy-diff consequences). Later the same day the owner
  ruled AF2, "C9 source vs the tag (Recommended)" (the tag's copy against C9's source, by package directory and test
  name, by hand, no working-tree run; the residual risk of a go-mcp-lib history rewrite recorded in AF4), and AF6, "Fix
  with AF5 (Recommended)" (all six citations); the missing-case review's corrections N1 and N2 are in AF1 and the
  step 4 plants. No row is open. This PLAN gains Phase 5 and its completion bullet. The status stays `implemented`
  until Phase 5's build starts (the owner approved Phase 5 on 2026-12-15; the build waits for `do phase 5`).

## Execution record

Each pass of a phase gets a numbered entry here, with commands, exit codes and the failure text of each
plant; every deviation gets a dated entry.

### Approval (2026-12-15)

The owner approved this PLAN and said to start Phase 0 once magictools was pushed. Verbatim: "do this: approved and
accepted: Do you approve the 0048 PLAN and 0016 Phase 9, and should I start 0048 Phase 0 once magictools is pushed?".
magictools is pushed (HEAD `476af4c`, level with origin). Status set to `in-progress`; the `docs/README.md` row follows.

### Phase 0, pass 1 (2026-12-15): STOPPED at step 6 (G12), deviation recorded below

Heads: this repository `476af4c1b619a6af329ad5530c7e52deece7dc14` (`git diff --stat dcf4d44 HEAD`: 3 `.md` files only, so
every non-record line cited at `dcf4d44` is unchanged); go-mcp-lib `origin/main` `ce43c6728f33e2293aef3927bf221a194060f0b0`
(after `git fetch origin`). Scratch: a clone of this repository at HEAD, a `git archive` of go-mcp-lib `ce43c67` `fleet/`,
helper scripts and outputs under the session scratchpad; nothing in either repository's tree was written except this PLAN
and the `docs/README.md` row. Nothing staged, committed, pushed or tagged.

**Gates**

| Gate | Command and result | Verdict |
| :--- | :--- | :--- |
| E5 | `git fetch origin`; `git status --short --branch` first line `## main...origin/main`; `git rev-parse HEAD` and `origin/main` both `476af4c1…` (the only other status lines were this pass's two record edits) | holds |
| E2 | `gh run list --branch main --workflow CI --limit 10 --json headSha,status,conclusion,databaseId`: run 49578039826, `headSha` `476af4c1…`, was `in_progress` (darwin, race, windows `success`; linux in progress). One bounded wait, `gh run watch 49578039826 --interval 60 --exit-status` in the background: exit 0. `gh run view … --json jobs`: `go`, `go-native` (darwin, windows), `race`, `release`, three `installer-check` legs `success`; `smoke` and `publish` `skipped`; run `completed`/`success`. Plant: the same read against run 49149837542 (`26f2a04…`, `failure`) is not a success, and its `headSha` is not `origin/main`'s | holds |
| E1 | `git -C <go-mcp-lib> log -5 -- docs/decisions/0016-MADR-…md` lists `cd69f75 docs(0016): record acceptance of fleet relocation amendment`; `git merge-base --is-ancestor cd69f75 origin/main` exit 0; `git show cd69f75` changes the amendment's `Status:` line (`:488` at `origin/main`) from `**proposed**` to `**accepted** (2026-12-13)`; FA16 row `:150` carries "Superseded 2026-12-13 (owner)" and `FA16 (superseded)` appears at `:569`. Plant: the same read at `3bb7dcd` gives `Status: **proposed**` (`:488`). Note: the file's frontmatter `status: accepted` is the same at both refs, so the E1 read must use the amendment's own `Status:` line, not the frontmatter | holds |
| E4 | nothing was written in go-mcp-lib (reads, `fetch`, `archive` only). Its working state moved during this pass without this plan: local `main` is now `d60a8ec` (ahead 2: `c070de7` 0022's build, `d60a8ec` 0016 records), index clean; `origin/main` is still `ce43c67`; `git diff --stat ce43c67 HEAD -- fleet` empty | holds |
| E3 | the owner's approval, quoted above | holds |
| G12 | see Deviation 1 | **FAILS** |

**C9 copy-source SHA (once, for this plan):** `ce43c6728f33e2293aef3927bf221a194060f0b0` (go-mcp-lib `origin/main`).
`git diff --stat ce43c67 9695072 -- fleet` is empty; `git log -1 -- fleet` is `9695072`; `git rev-list --count
fleet/v0.1.0..origin/main` is 26; `git diff --stat fleet/v0.1.0 origin/main -- fleet` is `fleet/go.mod` only (1 insertion,
3 deletions). **Phase 0 head (E7): `476af4c1b619a6af329ad5530c7e52deece7dc14`.**

**Steps**

- Step 0, re-ground. Every line below was read at the head and holds with its meaning: `ci.yml` `:11-15`, `:63`, `:70-81`,
  `:83-87`, `:89-96`, `:125-129`, `:217`, `:245-252`, `:270`, `:313-317`, `:345-355`, `:410-413`, `:452-454`, `:460`;
  `Makefile` `:25`, `:35`, `:38`, `:64`, `:67`, `:70`, `:73`, `:81`, `:83-84`; `ci_contract_check.py` `:45-49`, `:204-219`,
  `:230-242`, `:290-304` (13 cases); `go_pin_check.py` `:36`, `:133-159`, `:216-242`; `go_pin_check_test.py` `:235`,
  `:254`; `internal/testsafety/guard.go` `:231-243`; `CLAUDE.md:45-50` (CL1). **No moved line.** go-mcp-lib `fleet/go.mod`
  `:3`, `:5`, `:9`, `:24`; the four import blocks `diagnostics/tool_test.go:12-14`, `orchestrator/orchestrator_test.go:11-13`,
  `recall/recall_test.go:20-23`, `stdio/stdio_test.go:14-17`; `recall/legacy_test.go:31-37` and `:202`. duckduckgo
  `go.mod:3` (`go 1.27.0`), `:5` (`toolchain go1.27.4`), `:11-12` (go-mcp-lib `v0.1.0`, fleet `v0.1.0`), 7 Go files naming the
  old path (P4 read).
  - **One divergence from the record text (not a changed meaning):** the CI run for `dcf4d44` (49569239014) was `queued` when
    the MADR read it and has since **failed**, in job "Go (windows/amd64)", step "Test". `476af4c` (records only) is green.
    So a Windows `go test` step has failed once on unchanged code; not investigated here (outside Phase 0).
- Step 1: `git log -1` is `476af4c`, at or after `7196cf1` (`merge-base --is-ancestor` exit 0); `python3
  scripts/check_records.py --next` prints `0050`, above 0048; E5 as above.
- Step 2: E2 as above.
- Step 3: E1 and the C9 SHA as above; duckduckgo read as above.
- Step 4: grounding table re-read: go-mcp-lib `fleet/` 22 files at `ce43c67`; 40 `func Test` (closure 2, diagnostics 4+8,
  orchestrator 6, recall 1+3+14, stdio 2); production code 1,162 lines in 8 files; the old path in 8 files (6 carried);
  `os/exec`, `exec.Command`, `Kill`, `Signal(` found only in `closure_test.go` and `legacy_test.go`; no `LICENSE` in go-mcp-lib's
  root tree at `origin/main`; this repository's root tags `v0.1.0` to `v1.6.0`, no `fleet/*`, `v1.7*` or `v0.9.9` tag; root
  `go.mod` has no `replace`; `go list -m -versions github.com/maccavelli/mcp-server-magictools/fleet` (default proxy)
  exit 0 and prints the module path with no version; R4 read back: 0044 `:313` and `:2092`, 0046 `:1772` and `:2914`.
  Nothing changed in meaning.
- Step 5, scratch move (clone at `476af4c`; `GOWORK=off` throughout):
  - Copy `git archive ce43c67 fleet`, drop `closure_test.go`, `recall/legacy_test.go`, `recall/testdata/`; 6 rewrites
    (`go.mod`, `diagnostics/buffer_test.go`, `diagnostics/tool_test.go`, `orchestrator/orchestrator_test.go`,
    `recall/recall_test.go`, `stdio/stdio_test.go`); `go.mod`'s `replace` and its comment removed; `doc.go`'s comment
    changed. 17 files. Old prefix absent from `.go` and `.mod` files.
  - **C11:** `gofmt -l fleet` before `gofmt -w`: exit 0, lists exactly `fleet/diagnostics/tool_test.go`,
    `fleet/orchestrator/orchestrator_test.go`, `fleet/recall/recall_test.go`, `fleet/stdio/stdio_test.go` (this is also C11's
    plant: the unsorted state). After `gofmt -w` of those 4: `gofmt -l fleet` exit 0, empty. `diff -r` of the source against
    the clone names, in those 4 files, only the one moved import line each (rewritten), in `buffer_test.go` the one rewritten
    line (its block has no go-mcp-lib sibling), plus `go.mod` and `doc.go`, and the three dropped paths. Nothing else.
  - **E2a:** `go mod tidy` exit 0; `go.mod` unchanged by it; `go.sum` gains exactly the two `go-mcp-lib v0.1.0` lines
    (`h1:` and `/go.mod h1:`).
  - **E2b:** `go build ./...` exit 0, `go vet ./...` exit 0, `go mod verify` exit 0 ("all modules verified").
  - **E2c:** through `run-heavy` (it queued behind another stream's `mcp-preflight darwin-session` run, 591 s and 331 s, then
    ran): `CGO_ENABLED=0 go test -count=1 -v ./...` exit 0; 35 `--- PASS`, 0 `--- FAIL`; no `TestMain`; `ok` for
    `diagnostics` (0.984 s), `orchestrator` (0.862 s), `recall` (1.308 s), `stdio` (0.700 s); the root `fleet` package has no
    test files.
  - **E2d:** root `go list ./...` exit 0, 26 packages, none under `fleet`; root `go mod tidy` exit 0 with `go.mod` and
    `go.sum` unchanged (`git diff --stat` empty).
  - **E5a (B4, C5):** a scratch copy with `diagnostics/zz_plant.go` importing `go-mcp-lib/internal/validation`: `go build`
    exit 1, "use of internal package github.com/maccavelli/go-mcp-lib/internal/validation not allowed". **E5b (B2):** the same
    copy with a `require` and a `replace` of this repository's root and an import of `internal/redact`: `go build` exit 0.
  - **E6 and G13:** `go test -count=1 -tags magictoolstestseam ./internal/testsafety` in the clone with `fleet/` present:
    exit 0 (`ok`, 0.771 s), no finding under `fleet/`. G13's plant (a scratch `fleet/stdio/zz_exec_test.go` calling
    `exec.Command(name)` with a non-literal name): exit 1, exactly one finding, `rule B: fleet/stdio/zz_exec_test.go:10:
    primitive "test-exec-nonliteral" is not on the allowlist`.
- Step 6:
  - **G12 FAILS** (Deviation 1). `golangci-lint` v2.15.0, `-c ../.golangci.yml ./...` in `fleet/`, `CGO_ENABLED=0`: linux exit
    1, windows exit 1, darwin exit 1; the same 6 findings each (below). The root, same config and binary: `0 issues`, exit 0.
  - `gofmt -l fleet` empty (above). `go_pin_check.py` at HEAD (baseline): exit 0, every case ok including `ci-go-source`.
    With `--root <scratch clone>`: exit 1, adds exactly `FAIL one-go-mod: fleet/go.mod is a second go.mod`, every other case
    ok (`go-line`, `no-toolchain`, `stray-version`, `ci-go-source` among them): G14's premise holds.
  - **B5:** `go list -deps -test -tags magictoolstestseam,debuglive,launchdlive -json ./...` in `fleet/`: linux exit 0 (290
    packages), darwin exit 0 (290), windows exit 0 (292); direct go-sdk imports from any `fleet` package (`Imports`,
    `TestImports`, `XTestImports`): none under any of the three.
  - **G16:** `govulncheck ./...` in `fleet/`: exit 0, "Your code is affected by 0 vulnerabilities"; 0 in imported packages,
    3 in required modules, not called (GO-2026-6629, GO-2026-5970, GO-2026-5024). The local binary is `govulncheck@v1.9.0`
    against DB of 2026-12-11; CI pins `v1.11.0` (not installed here), so the CI step's result is not shown by this run.
- Step 7:
  - G20's `Makefile` lines applied in the scratch clone (`Makefile:25` with `--match 'v[0-9]*'`, and one `cd fleet &&
    GOWORK=off …` line after each of `:64`, `:67`, `:70`, `:73`, `:81`): `make -n test race fmt vet lint` exit 0; it printed
    each root line followed by its fleet line, exactly the lines of MADR section 11 "Fleet legs" (the `race` line keeps
    `CGO_ENABLED=1`; `lint` prints `cd fleet && GOWORK=off …/golangci-lint run -c ../.golangci.yml ./...`).
  - **Toolchain probe (G21's premise; evidence only).** Newest released Go 1.27 patch from `go.dev/dl`: `go1.27.5`, so the
    raised line is `go 1.27.6` (unreleased), in a throwaway copy of the scratch `fleet/`, `GOWORK=off GOFLAGS=-mod=mod go list
    -m`. **This host's `go env GOENV` file sets `GOTOOLCHAIN=go1.27.5`** (the environment variable is unset), so "unset" has two
    readings; all were run. As-is (file pin): exit 1, "go.mod requires go >= 1.27.6 (running go 1.27.5; GOTOOLCHAIN=go1.27.5)".
    Default `auto` (`GOENV=off`, and an explicit `GOTOOLCHAIN=auto`): exit 1, "go: downloading go1.27.6 (darwin/arm64)" then
    "download go1.27.6 for darwin/arm64: toolchain not available". `GOTOOLCHAIN=local`: exit 1, the "requires go >= 1.27.6"
    message. So under `auto` Go tries to fetch the named toolchain (and would use it if it existed), which is G21's premise;
    here it fails only because 1.27.6 is not released. CI sets no `GOTOOLCHAIN` and `go_pin_check.py` `ci-go-source` forbids
    naming it.
  - CL1, `CLAUDE.md:48-49`, quoted: "This requirement starts at the first commit whose gate passed on all three hosts with no
    case blocked: not yet started." (E6: Phase 3's push is then governed by the rules above it; no smoke gate is required.)
  - Phase 0 head recorded above.

**Phase 0 exit: not met.** Steps 0 to 5 and 7 are done, E1, E2, E5 hold, and the C9 SHA and the Phase 0 head are recorded;
step 6's G12 count is 6, not 0.

### Deviation 1 (2026-12-15): G12, `golangci-lint` finds 6 issues on the moved code under linux, windows and darwin

Evidence. In the scratch move (go-mcp-lib `ce43c67`'s `fleet/`, 6 rewrites, `gofmt -w` of 4 files, no other change), `cd
fleet && golangci-lint run -c ../.golangci.yml ./...` (v2.15.0), exit 1 under each GOOS, 6 issues (errcheck 4, errorlint 1,
goconst 1):

- `fleet/diagnostics/buffer.go:102:14` errcheck: `b.options, _ = BufferOptions{}.resolved()`
- `fleet/recall/recall.go:264:3` errcheck: `_ = session.Close()`
- `fleet/recall/recall.go:273:3` errcheck: `_ = session.Wait(ctx)`
- `fleet/recall/recall.go:284:2` errcheck: `_ = session.Close()`
- `fleet/recall/recall_test.go:633:20` errorlint: `switch wrapped := err.(type)`
- `fleet/diagnostics/tool.go:97:3` goconst: string `type` has 3 occurrences

Five are in production files (so a fix touches the 1,162 lines C4 says stay unchanged), one in a test file. The root
module lints clean with the same config and binary. The findings are the moved code's, present at the C9 commit; none is
caused by the rewrite or by `gofmt -w`. The MADR (G12, section 4) says any finding stops the phase and goes to the owner,
and forbids a code or config change inside this record.

Resolutions (the recommended one first):

1. *Recommended:* amend the MADR with a new row (record pass 6), decided by the owner, that lets the move fix these 6 sites
   with behaviour-preserving edits (handle or explicitly ignore-with-reason per the config's own rules, `errors.As`, a
   constant), amends C4 and C1 ("byte for byte" plus the rewrites, the `gofmt -w` and these 6 edits), adds a check that the
   C4 review accepts exactly those lines and a plant for it, and re-runs G12 to 0 under the three GOOS. Cost: the moved
   bytes differ from go-mcp-lib's at 6 more places, the carried tests must still pass (35), and go-mcp-lib's `fleet/` and the
   hand-off's C9 comparison (go-mcp-lib 0016 FR56, FR57) are unaffected because they compare go-mcp-lib's tree with itself.
2. Fix the 6 sites in go-mcp-lib first, under its own record (its pause is lifted for this move only, so this needs an
   owner ruling there), then take a new C9 SHA. Cost: work in a paused repository, a new go-mcp-lib commit, a re-read of
   Phase 0; the moved bytes then equal the source.
3. Scope the root `.golangci.yml` so these rules do not apply to `fleet/` (a path exclusion). Cost: this loosens a
   repository-wide gate for the new module and is a configuration change the MADR excludes; it is a workaround, listed
   only because it is possible, not recommended.

Consequence of doing nothing: the `Makefile` `lint` fleet line (G4, G20) would fail, so CI's `go` job fails its three
`make lint` calls and `main` stays red after Phase 3's push; Phase 1 and 2 cannot meet their exit criteria.

~~The PLAN stays `in-progress`; no Phase 1 work starts. Waiting for the owner's choice.~~

**Resolution (record pass 6, 2026-12-15).** The owner chose resolution 1. Verbatim: "Fix at the copy, in 0048
(Recommended)". Recorded as MADR section 13 and row C12 (state: decided, no row open); the PLAN is amended as follows,
and the original steps are annotated, not rewritten.

| Site | Fix, exactly |
| :--- | :--- |
| `fleet/diagnostics/buffer.go:102` | `Buffer.init`: `options, err := BufferOptions{}.resolved()`; `if err != nil { panic(err) }`; `b.options = options`. The zero options always resolve (`MaxLineBytes` is `min(65536, 2097151)`, within 64 and `MaxBytes`), so the `panic` is unreachable and behaviour is unchanged |
| `fleet/diagnostics/tool.go:97` | `const schemaTypeKey = "type"`, used for the 3 `"type"` keys at `:97`, `:100`, `:104` |
| `fleet/recall/recall.go:264` | `ignoreErr(session.Close())`, with `func ignoreErr(error) {}` and a comment: best-effort cleanup, `_ =` is itself a finding under `check-blank` |
| `fleet/recall/recall.go:273` | `ignoreErr(session.Wait(ctx))` |
| `fleet/recall/recall.go:284` | `ignoreErr(session.Close())` |
| `fleet/recall/recall_test.go:633` | `chainMentions`: `errors.As` into `interface{ Unwrap() []error }`, loop its children, then `chainMentions(errors.Unwrap(err), text)` |

Files added to the phases' scope: `scripts/fleet_copy_diff_check.py` and its test (Phase 1 step 2). Steps changed: Phase 1
step 0 (new: the scratch lint over the fixed copy, which re-runs Phase 0's step 6), Phase 1 steps 2 and 5, Phase 2 steps 1,
4 and 5, the row-to-check map (C12 new; C1, C4, G12 annotated), the Completion Criteria. Phase 0 is complete apart from the
G12 count, which Phase 1 step 0 closes. Deviation count for Phase 0: one. No go-mcp-lib change (its `fleet/` is the
source, read only; the go-mcp-lib 0016 "Moved bytes" row may gain a line citing C12, under that repository's own record).

### Phase 1, pass 1 (2026-12-15): checks written, red on HEAD, plants caught; Deviation 2 open for the owner

Heads: this repository `4a9dcf0` (one `.md`-only commit ahead of `origin/main`, the record pass 6 commit; nothing pushed
since the Phase 0 head `476af4c`, E7); go-mcp-lib read only at the C9 commit
`ce43c6728f33e2293aef3927bf221a194060f0b0` with `git archive`. Tools: `go1.27.5`, `golangci-lint` 2.15.0, `actionlint`.
Scratch: a clone of this repository at HEAD and an extracted archive of the C9 `fleet/`, under the session scratchpad.
Nothing in the tree was written outside `scripts/` and this entry; no `fleet/` in the tree; no binary of this module ran.

**Step 0 (C12, G12; Phase 0's open exit), in the scratch clone.**

- The move as Phase 0 step 5: archive less C7's files, 17 files, 6 rewrites (`go.mod`, `diagnostics/buffer_test.go`,
  `diagnostics/tool_test.go`, `orchestrator/orchestrator_test.go`, `recall/recall_test.go`, `stdio/stdio_test.go`),
  `go.mod`'s blank line, three-line comment and `replace` removed, `doc.go`'s "(0016 FA16 option A)" now "(0048-MADR)".
  `gofmt -l fleet` before `gofmt -w`: exactly the 4 files of C11; after it, empty.
- C12's six fixes applied exactly as the MADR's row C12 and section 13 word them (the `Buffer.init` comment extended with
  the reason; `schemaTypeKey` declared before `RegisterTool`'s comment). `gofmt -l fleet` exit 0, empty: the fixes are
  gofmt-clean as written.
- `GOWORK=off`: `go mod tidy` exit 0 (`go.mod` unchanged; `go.sum` gains exactly the two go-mcp-lib `v0.1.0` lines), a
  second `go mod tidy` changes nothing; `go build ./...` and `go vet ./...` (`GOFLAGS=-mod=readonly`) exit 0; `go mod
  verify` "all modules verified".
- `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C <scratch>/fleet test -count=1 -v ./...`: exit 0,
  35 `--- PASS`, 0 `--- FAIL`, no `TestMain`; `ok` for `diagnostics`, `orchestrator`, `recall`, `stdio`.
- `run-heavy -- env GOWORK=off GOOS=<os> CGO_ENABLED=0 golangci-lint run -c ../.golangci.yml ./...` in `fleet/`: linux
  exit 0 "0 issues.", windows exit 0 "0 issues.", darwin exit 0 "0 issues.". Status captured before any filter. **G12
  holds: no finding, `ignoreErr`'s empty body and the `panic` included.**
- C12 lint plant, in a throwaway copy with `_ = session.Close()` restored at `recall.go:264`: exit 1, "fleet/recall/recall.go:264:3:
  Error return value of `session.Close` is not checked (errcheck)", 1 issue. **CAUGHT.**
- `python3 scripts/fleet_copy_diff_check.py --source <archive> --target <scratch>/fleet`: `ok copy-diff`, exit 0. On the
  unsorted, unfixed move it exits 1 naming each of the four import moves and the six sites.

**Checks written and their first failure on HEAD** (red first; the tree as it is, no `fleet/`, no legs):

| Check | Run on HEAD | First failure line |
| :--- | :--- | :--- |
| `scripts/fleet_boundary_check.py` (12 cases) | exit 1; 10 FAIL, 2 ok (see Deviation 2 (a)) | `FAIL module-path: fleet/go.mod is absent`; also `FAIL fleet-go-line: fleet/go.mod is absent` (G21) |
| `scripts/ci_contract_check.py` (9 new cases) | exit 1; the 13 existing cases ok, the 8 `fleet-*` cases FAIL, `tags-v-only` ok | `FAIL fleet-gofmt: the Gofmt step does not run gofmt -l cmd internal fleet` |
| `scripts/fleet_consumer_smoke.py` | exit 1 | `FAIL consumer-build: the replace target <repo>/fleet holds no go.mod` |
| `scripts/fleet_copy_diff_check.py --target fleet` | exit 2 | `FAIL target: <repo>/fleet holds no go.mod` |
| `scripts/go_pin_check.py` default mode, amended | exit 0, every case ok: the same result as Phase 0's baseline | — (G14: `go-line` and `no-toolchain` read `fleet/go.mod` only when it exists) |
| G14's new test cases against HEAD's unamended `go_pin_check.py` | `fleet-go-mod-ok`, `fleet-go-line-old`, `fleet-toolchain`, `fleet-file-stray-version` FAIL; `one-go-mod-third` and `one-go-mod` ok (both FAIL `one-go-mod` either way) | `FAIL fleet-go-mod-ok: failed ['one-go-mod'], want []` |

Each script's tests pass: `fleet_boundary_check_test.py` 28 ok, `ci_contract_check_test.py` 46 ok,
`go_pin_check_test.py --real` 35 ok (34 cases and `real-tree`), `fleet_consumer_smoke_test.py` 16 ok,
`fleet_copy_diff_check_test.py` 21 ok (with `--source`/`--target` on the step 0 move, so `real-move` ran); 0 FAIL in each.
0042's plants still hold against the amended `go_pin_check.py` (its anchors were kept): `plant.py
scripts/plants/0042-phase-1.json`, 29/29 caught.

**What the tests do that the PLAN text does not spell out.**

- `ci_contract_check_test.py` tests on a base workflow: the repository's `ci.yml` once it carries every fleet leg (Phase
  2), and until then a copy with `FLEET_LEGS` inserted, the exact steps of MADR section 11 "Fleet legs". So the test file
  passes (step 6) while `ci_contract_check.py` stays red on HEAD (steps 3 and 7). A workflow with some legs and not
  others fails it (seen on a scratch copy with only the gofmt leg: `FAIL fleet-legs: the workflow has some fleet legs
  and not others`). The inserted legs are Phase 2's template; `actionlint` on the preview `ci.yml` exits 0.
- The new test and plant files write a Go version other than the pin apart from the word "go" (`NEWER` in the boundary
  test; a JSON `.` escape in the plants file), so `stray-version`, which reads them and allows them nothing, stays ok
  without a new allowance (G14: `stray-version` unchanged).
- `fleet_copy_diff_check.py` takes its source from `FLEET_COPY_SOURCE` when `--source` is absent, so a `plant.py` case
  can run it; with neither it prints `FAIL source` (never `FAIL copy-diff`) and exits 2 (tested). Its `go.sum` rule is
  the E2a fact: only go-mcp-lib `v0.1.0`'s two lines may be added and none removed. `doc.go`'s new comment text is fixed
  by its table: "(0048-MADR)".

**Plants.** A Phase 2 preview in the scratch clone (the move, `fleet/CHANGELOG.md` with the pass 3 and pass 6 wording,
G20's five `Makefile` lines and `--match`, the `ci.yml` legs, these scripts) first passed every check: boundary 12/12 ok
(also on a copy without `.git`, as `plant.py` copies it), contract 22/22 ok, `go_pin_check.py` 11/11 ok (also without
`.git`), `copy-diff` ok, `consumer-build` ok, `make -n test race fmt vet lint` printing each root line and then its fleet
line. Then `FLEET_COPY_SOURCE=<archive> python3 scripts/plant.py scripts/plants/0048-fleet-move.json --repo <preview>`:
exit 0, **44/44 caught**. One line each, as printed (abridged):

- M1 `FAIL module-path: fleet/go.mod declares module ['github.com/maccavelli/go-mcp-lib/fleet']`; M3 pseudo-version `FAIL
  requires-core-tag: … want a released vMAJOR.MINOR.PATCH tag`; M3 `FAIL no-replace: … replace directive`; M5 `FAIL
  root-not-requiring-fleet: go.mod:5 names the fleet module`; B2 `FAIL no-host-import: go list -deps -test ./... in fleet
  exited 1` (the require-and-list path is the test's `no-host-import-required`); C1 `FAIL no-old-path:
  fleet/diagnostics/buffer_test.go:9`; C3 `FAIL no-old-path: fleet/doc.go:2 contains 'FA16 option A'`.
- G4, G5, G17 (`Makefile`) `FAIL makefile-modules: lint: no fleet line …` / `race: no fleet line …`; G10 `FAIL
  describe-match`; B5 ×3 `FAIL no-direct-go-sdk: GOOS=linux …/fleet/stdio imports …/go-sdk/jsonrpc (XTestImports)` (plain
  and under `magictoolstestseam`) and `… names build tag ['somenewtag']`; B5 check weakened (no `-tags`) `FAIL
  go-sdk-import-tagged`; G17 check weakened `FAIL go-work-present`.
- C9 ×3 `FAIL changelog-source` (7-character SHA; no "at commit "; old path) and `FAIL no-old-path:
  fleet/CHANGELOG.md:9`; G21 ×3 `FAIL fleet-go-line: fleet/go.mod says go 1.27.6, go.mod says go 1.27.5` / `has a
  toolchain line: toolchain go1.27.6` / `says go 1.27.5, go.mod says go 1.27.6`.
- M4, G14 `FAIL go-line: fleet/go.mod says go 1.27.0`, `FAIL no-toolchain: fleet/go.mod has a toolchain line`, `FAIL
  stray-version: fleet/doc.go:15 names Go 1.27.4`; G9 `FAIL ci-go-source`; G14 checks weakened ×3 `FAIL one-go-mod-third`,
  `FAIL fleet-go-line-old`, `FAIL fleet-toolchain`.
- G1, G2, G3, G6, G7, B1 to B5 step, G8, G16, G17, G18 on `ci.yml`: `FAIL fleet-gofmt`, `FAIL fleet-tidy`, `FAIL
  fleet-vet-test`, `FAIL fleet-native`, `FAIL fleet-consumer-smoke`, `FAIL fleet-boundary-step`, `FAIL tags-v-only: on.push.tags
  is ['v*', 'fleet/v*']`, `FAIL fleet-vulncheck`, `FAIL fleet-gowork-off`, `FAIL release-tag-needs-smoke` (the `fleet` job).
- G7 ×2 `FAIL consumer-build: the consumer's build does not list fleet packages ['stdio']` / `go mod tidy exited 1: …
  replacement directory … does not exist`; C12 (a) ×2 `FAIL copy-diff: fleet/stdio/stdio.go:1 changed beyond the table`
  / `fleet/recall/recall.go:284 changed beyond the table: 'if err := session.Close(); err != nil {'`.

By hand (the plants file's `by_hand` list; see Deviation 2 (b)): C12 (b) the lint plant above, **CAUGHT**; C11, one of the
4 import blocks restored unsorted in a copy of the preview's `fleet/`: `gofmt -l` lists `stdio/stdio_test.go`, the
unplanted copy lists nothing, **CAUGHT**; P2, `fleet_consumer_smoke.py --version fleet/v0.9.9` against the public proxy:
exit 1, `FAIL consumer-tagged: go list -m …/fleet@v0.9.9 exited 1: … 404 Not Found | … invalid version: unknown revision
fleet/v0.9.9`, **CAUGHT** (in resolution, naming `v0.9.9`); G10, a scratch repository with annotated `v1.0.0`, one
commit, annotated `fleet/v0.2.0`: `git describe --tags --always --dirty` prints `fleet/v0.2.0`, the `--match 'v[0-9]*'`
form prints `v1.0.0-1-g959d3d2`, as the record says. Total: 44 by `plant.py` and 4 by hand, 48 of 48 caught.

**Red at the Phase 1 commit, as the PLAN says** (Prerequisites, commit and push boundaries): CI's "Workflow contract" step
(`ci.yml:125-129`) runs `ci_contract_check_test.py` (passes) and then `ci_contract_check.py`, which exits 1 on the 8
`fleet-*` cases until Phase 2 adds the legs. So Phase 1 is not pushed alone. Nothing else in CI changes: the boundary
check, the consumer smoke and the copy-diff check are not wired until Phase 2 (the copy-diff check never is), and
`go_pin_check.py --toolchain` is unchanged.

**Staged** (step 8, by path, `scripts/` only): `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py`,
`scripts/go_pin_check.py`, `scripts/go_pin_check_test.py`, `scripts/fleet_boundary_check.py`,
`scripts/fleet_boundary_check_test.py`, `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py`,
`scripts/fleet_copy_diff_check.py`, `scripts/fleet_copy_diff_check_test.py`, `scripts/plants/0048-fleet-move.json`.
This entry is left unstaged. Not committed, not pushed.

**Phase 1 exit:** met for every step, with Deviation 2 open for the owner before the commit.

### Deviation 2 (2026-12-15): two Phase 1 expectations the PLAN's text states and the checks cannot meet as written

(a) **Two boundary cases are ok on HEAD.** Step 1 says the boundary check on HEAD prints "`module-path` FAIL, the others
FAIL or report the missing file". `root-not-requiring-fleet` (B3, M5) and `no-go-work` (G17) print `ok`: each asserts an
absence (the root names no fleet module and lists no fleet package; no `go.work`) that already holds before the move, and
neither reads `fleet/`. Their red-first evidence is their plants: `root-not-requiring-fleet` on M5's plant, and `no-go-work`
through the test case `go-work-present` and the weakened-check plant. Not pre-existing; a wording gap in step 1.

Resolutions: (1) *recommended:* amend step 1 to name these two as green on HEAD by design, red on their plants; cost: one
record line, no code. (2) Make both cases FAIL when `fleet/go.mod` is absent; cost: a case that reports a file it does not
check, a workaround. Doing nothing: the record says something the run does not show.

(b) **Plants `plant.py` cannot judge.** `plant.py` counts a plant caught on a `FAIL <case>` line or a `--- FAIL` test line,
and plants only by replacing text in an existing file. Four planned plants have neither: C12 (b) (golangci-lint prints
findings, not `FAIL`), C11 (`gofmt -l` prints file names), P2 (`--version fleet/v0.9.9`, no edit) and G10 (a scratch
repository). They are held in the plants file under `by_hand`, which `plant.py` ignores, with the command and the failure
text above, and were run by hand here. Phase 2 step 5 says `plant.py` catches "C12's two"; one (the unrelated edit) is a
`plant.py` case, the lint one is `by_hand`. G17's go.work plant needs a new file, so it runs as a test case and as a
weakened-check plant.

Resolutions: (1) *recommended:* amend Phase 2 step 5 to run the `by_hand` list by hand beside `plant.py` (the lint one
is `make lint` with one site restored, in the scratch clone); cost: one record line, four manual runs in Phase 2. (2) Extend
`plant.py` with an output-match judge and a create-file edit; cost: a change to a shared harness outside this PLAN's
Scope, needing its own amendment. Doing nothing: Phase 2 step 5's "every case CAUGHT" through `plant.py` would silently
omit the lint and gofmt plants.

Neither item changes a decision of the MADR or a check's behaviour; both are wording in this PLAN. ~~Waiting for the
owner's choice before the Phase 1 commit.~~

**Resolution (record pass 7, 2026-12-15).** The owner ruled, verbatim: "Amend (a), automate (b)". So (a) takes
resolution (1): Phase 1 step 1 is annotated to name `root-not-requiring-fleet` and `no-go-work` as `ok` on HEAD by
design, with their plants as the red-first evidence. (b) takes resolution (2), not the recommended (1):
`scripts/plant.py` is extended (MADR section 14, row G22) with an `expect` judge for output with no `FAIL <case>` line,
a no-edit case, a new-file edit, `cwd` and `env`; each new mode is tested red first in a new `scripts/plant_test.py`,
and the plants are caught. The `by_hand` list is removed and its five plants are `plant.py` cases. G10's experiment
becomes a test case of `scripts/fleet_boundary_check_test.py`, planted through the existing command mode. Files added
to the scope: `scripts/plant.py`, `scripts/plant_test.py` (Scope, record pass 7). Steps changed: Phase 1 step 1
(annotated), Phase 2 step 5 (the copy-diff baseline, `FLEET_COPY_SOURCE`, `run-heavy`, no hand runs), the row-to-check map
(G22 new; C11, C12, G10, G17, P2 annotated). The MADR gains section 14, row G22 and a Confirmation line; 0045's row P1d
gains a dated annotation, since its words "`scripts/plant.py` is unchanged" are true of 0045's change but no longer of
the file. Deviation count for Phase 1: one.

### Phase 1, pass 2 (2026-12-15): Deviation 2 ruled and automated, the review's blockers and fail-closed findings fixed

Heads: this repository `4a9dcf0`, pass 1's scripts staged; go-mcp-lib read only, through pass 1's extracted archive of
the C9 commit `ce43c6728f33e2293aef3927bf221a194060f0b0`. Scratch: pass 1's Phase 2 preview copied, with this pass's
`scripts/` copied over it (`diff -rq` against the tree: no difference), the pre-pass scripts kept as the "old code",
and red-first trees pairing each new test file with the old script beside it. No `fleet/` in the tree; no binary of this
module ran (0045's plants ran against a stub command, below). Nothing committed or pushed.

**Ruling.** The owner, 2026-12-15, verbatim: "Amend (a), automate (b)". Recorded as record pass 7: MADR section 14 and
row G22, a Confirmation line, 0045 row P1d annotated; this PLAN's Scope, Phase 1 step 1, Phase 2 step 5, the
row-to-check map and Deviation 2's resolution. The brief named "the Scope rows that say `scripts/plant.py` is
unchanged"; no 0048 row said so. The sentence is 0045's row P1d, so that row carries the annotation, and 0045's PLAN
execution record (`:1811`, history) is left as written.

**`plant.py`, extended (G22), tests first.** New `scripts/plant_test.py`, 30 cases over temporary trees and a probe
script (no Go, git or network). Against the unextended `plant.py` (`--plant <old>`): exit 1, the 8 cases pinning the
existing behaviour `ok` (a command case CAUGHT on `FAIL <test>`, not caught when it passes or prints another case's
line, a bad anchor fails its case and the run goes on, plants restored between cases, several edits, a missing key),
and the 22 new-mode cases FAIL, for one `FAIL expect-any-exit-caught: exit 1, want 0; … 'FAIL c1: listing passed with
the plant in place'`, `FAIL no-edit-caught: exit 2, want 0; … 'FAIL case file: case 1 has no edits'`, `FAIL
create-caught: … 'case 1 has an edit that lacks anchor, replacement'`. After the change: 30 ok, exit 0. The new keys:
`expect` (`exit` `nonzero` or `any`, `line` a regular expression), `"edits": []` with a command, a new-file edit
(`create`, `content`; must not exist; removed after the case), `cwd` (relative, inside the copy) and `env`.

**0045's plants through the extended `plant.py`** (no binary built or run, 0045 I3): `scripts/plants/0045-smokes.json`
rendered with each `command` replaced by a stub, every edit unchanged, and run with `--repo` on the tree: failing stub,
exit 0, `9/9 plants caught`, and the output is byte-identical to the unextended `plant.py`'s (`diff` exit 0); passing
stub, exit 1, `0/9`, each `… passed with the plant in place`. So every 0045 edit still applies and is judged as before.
`smoke_gate_test.py` (0045's gate over fakes, including `plants-rendered`, `plants-placeholder-missing`,
`plants-unknown-placeholder`): exit 0, 79 ok, 0 FAIL. 0042's plants: `29/29 plants caught`.

**Fixes, each with its red-first line against the old script and its CAUGHT line through `plant.py`.**

| Fix | Where | Red first (new test, old script) | CAUGHT (check weakened, a `plant.py` case) |
| :--- | :--- | :--- | :--- |
| 1 `fleet-gofmt`: `gofmt -l` must name exactly `cmd internal fleet`, `fleet` last and whole | `ci_contract_check.py:400`, `:413` | `FAIL gofmt names a fleet subdirectory: exit 0, no FAIL fleet-gofmt line`; also `… another directory after fleet` | `FAIL gofmt names a fleet subdirectory` (substring match restored) |
| 2 `fleet-tidy`: the backups, `go mod tidy`, both `diff -q` comparisons and `exit 1`, in order (G20's "same script") | `ci_contract_check.py:404`, `:430` | `FAIL fleet tidy comparison disabled: exit 0, no FAIL fleet-tidy line` (`if false && ! diff -q …`); also `… no longer compares go.sum`, `… reports drift without failing` | `FAIL fleet tidy comparison disabled` (the `if` line dropped from the table) |
| 3 an indented `toolchain` line | `fleet_boundary_check.py:53`; `go_pin_check.py:172` (fleet half) | `FAIL fleet-go-line-toolchain-indented: exit 0, want 1 … 'ok fleet-go-line'`; `FAIL fleet-toolchain-indented: failed [], want ['no-toolchain']` | `FAIL fleet-go-line-toolchain-indented`; `FAIL fleet-toolchain-indented` |
| 4 CRLF: lines split on LF only, in carried files and `go.sum` | `fleet_copy_diff_check.py:171` | `FAIL crlf-carried-file: exit 0 … 'ok copy-diff'`; also `crlf-one-line`, `crlf-go-sum` | `FAIL crlf-carried-file` (`splitlines()` restored) |
| 5 the `ok` line names the resolved source | `fleet_copy_diff_check.py:253` | `FAIL good-move: … 'ok copy-diff'` (and `good-move-fleet-dir`, `source-from-env`) | `FAIL good-move` (bare `ok copy-diff` restored) |
| 6 `go list -json` output that is not JSON | `fleet_boundary_check.py:321` | `FAIL go-list-not-json: the check ended on JSONDecodeError: Expecting property name enclosed in double quotes: line 2 column 2 (char 21); printed ''` | `FAIL go-list-not-json` (the `except` narrowed to `KeyError`) |

Test cases added beside the fixes that pass on the old script as well, pinning behaviour: a `toolchain` line with a
trailing comment (FAIL), `go 1.27` against `go 1.27.5` (FAIL naming both), a missing `go` line in either file (FAIL, "has
0 go lines"), a trailing comment on the `go` line (FAIL, "has 0 go lines": it fails closed, though Go accepts it), and
equal lines with trailing spaces (`ok`). Fix 1 and 2's checker on the review's scratch workflows: `p48-gofmtsub.yml` exit
1, `p48-tidynodiff.yml` exit 1, `base48.yml` exit 0; `p48-iffalse.yml` (a step-level `if: false`) exit 0, the first
follow-up below.

**G10 and the former `by_hand` plants.** G10's experiment is now `describe-nearer-fleet-tag` in
`fleet_boundary_check_test.py`: a temporary repository built with plumbing only (`commit-tree`, annotated tags, no hook,
global config off), `v1.0.0`, one commit, a nearer `fleet/v0.2.0`; the check's own `DESCRIBE` prints `v1.0.0-1-g…`, and
the premise (no `--match`: `fleet/v0.2.0`) is asserted too. The plants file has no `by_hand` list.

**Baseline before the plants (Phase 2 step 5's rule, applied to the preview).** `fleet_copy_diff_check.py --source
<archive> --target <preview>/fleet`: exit 0, one line, `ok copy-diff: <preview>/fleet against source <archive>/fleet`.
Also green on the preview: boundary 12/12 ok, contract 22/22 ok, `go_pin_check.py --root <preview>` every case ok,
`gofmt -l fleet` empty.

**Plants.** `run-heavy -- env FLEET_COPY_SOURCE=<archive> python3 scripts/plant.py scripts/plants/0048-fleet-move.json
--repo <preview>`: exit 0, **63/63 caught** (25 s). Pass 1's 44, all still caught, plus 19:

- the former `by_hand` five: C12 (b) ``fleet/recall/recall.go:264:3: Error return value of `session.Close` is not
  checked (errcheck)`` (golangci-lint in `fleet/`, `GOOS=linux`, `expect`); C11 `fleet/stdio/stdio_test.go` (`gofmt -l`, `expect`);
  P2 `FAIL consumer-tagged: … @v0.9.9 … 404 Not Found | … invalid version: unknown revision fleet/v0.9.9` (no edit); G10
  `FAIL describe-nearer-fleet-tag: git describe --tags --always --dirty printed 'fleet/v0.2.0'`; G17 `FAIL no-go-work:
  go.work exists` (new file);
- the seven weakened checks of the table above, each CAUGHT as listed (fix 3 has two);
- seven weakened `plant.py` modes (G22), each making its `plant_test.py` case FAIL: `expect` ignoring the exit
  (`expect-nonzero-but-exit-0`), `expect` taking any line (`expect-no-matching-line`), no-edit refused
  (`no-edit-caught`), a new file left behind (`create-removed-after`), an existing file overwritten
  (`create-existing-refused`), `cwd` ignored (`cwd-runs-there`), `env` ignored (`env-passed`).

**Tests, all on the tree's scripts, 0 FAIL each:** `plant_test.py` 30 ok; `fleet_boundary_check_test.py` 37 ok (28 + 9);
`ci_contract_check_test.py` 51 ok (46 + 5); `go_pin_check_test.py --real` 36 ok (35 + 1); `fleet_consumer_smoke_test.py`
16 ok; `fleet_copy_diff_check_test.py` 23 ok, and 24 with `--source`/`--target` on the preview move (`real-move`).

**Red on HEAD, re-run** (unchanged from pass 1): `fleet_boundary_check.py` exit 1, 10 cases FAIL, `root-not-requiring-fleet`
and `no-go-work` `ok` (by design, Phase 1 step 1 as annotated); `ci_contract_check.py` exit 1, the 13 existing cases ok,
the 8 `fleet-*` FAIL (`FAIL fleet-gofmt: the Gofmt step runs ['gofmt -l cmd internal'], want exactly gofmt -l cmd internal
fleet`), `tags-v-only` ok; `go_pin_check.py` exit 0; `fleet_consumer_smoke.py` exit 1 (`FAIL consumer-build: the replace
target <repo>/fleet holds no go.mod`); `fleet_copy_diff_check.py --target fleet` exit 2 (`FAIL target`).

**Staged** (by path): `scripts/` (the five checks and their tests, `plant.py`, the new `plant_test.py`) and
`scripts/plants/0048-fleet-move.json`. These records (this PLAN, the 0048 MADR, the 0045 MADR's P1d annotation) are left
unstaged for the coordinator.

**Follow-ups (not changed in this pass).**

- The contract cases read a step's name, `working-directory`, `env` and `run`, and ignore `continue-on-error:`, `if:` and
  `shell:`, so a fleet step can be disabled by one of them (`p48-iffalse.yml`). Root steps have the same gap: a 0045
  follow-up.
- No contract case pins `make race` or the three `GOOS=… make lint` calls in CI (`ci.yml:89-96`, `:217`), for root or
  fleet; the fleet lines are reached only through the `Makefile` (`makefile-modules`).
- `fleet_copy_diff_check.py` compares `go.sum` as a set of lines (order and duplicates not read); `go mod tidy` (G2) and
  `go mod verify` catch what that misses.
- `go_pin_check.py`'s root `no-toolchain` line (`:167`) still reads `^toolchain\b`, so an indented root `toolchain` line is
  missed. It is 0042's line and 0042's plant (`scripts/plants/0042-phase-1.json`, "toolchain line check disabled")
  anchors on its text, so it is left for a 0042 amendment.
- A trailing comment on a `go` line fails `fleet-go-line` with "has 0 go lines" (fails closed; pinned by a test).

*Delta (2026-12-15, the review's one blocker):* `fleet-tidy` now requires the step's `run: |` body to equal `FLEET_TIDY` exactly (`ci_contract_check.py` `FLEET_TIDY_BODY`, `run_block`; only the block's ten-space indent, trailing whitespace including a CR, and trailing blank lines are normalised), so the review's plants (`exit 0` before the compare, the backups restored before it, `exit 1` moved under `if false`) each FAIL (red first on the in-order check: `FAIL fleet tidy exits 0 before the comparison: exit 0, no FAIL fleet-tidy line`, and the same for the other two); contract test 55 ok, plants 64/64. Kept failing closed, not loosened: a trailing comment such as `exit 1  # drift` in the tidy body, and a quoted `"fleet"` in `$(gofmt -l cmd internal "fleet")`.

### Phase 2, pass 1 (2026-12-15): the move landed and staged; every check green, every plant caught

Heads: this repository `f64863c` (the Phase 1 commit, 2 ahead of `origin/main`, tree clean at the start; the E7 freeze
in force); go-mcp-lib read only, at the **C9 commit `ce43c6728f33e2293aef3927bf221a194060f0b0`** (`git archive ce43c67
fleet | tar -x` into the session scratchpad; 22 files). go-mcp-lib's `origin/main` is still that SHA, and `git -C
<go-mcp-lib> merge-base --is-ancestor ce43c67… origin/main` exits 0. `git -C <go-mcp-lib> status --short` was empty
before and after (E4). No binary of this module was built or run; `make smoke-gate` was not run. Nothing committed,
pushed or tagged.

**Step 1, the move, in the tree.**

- The archive's `fleet/` copied in, then C7's `closure_test.go`, `recall/legacy_test.go` and `recall/testdata/` removed
  from the copy: 17 files. Six rewrites (C1), each one line: `go.mod`'s `module`, `diagnostics/buffer_test.go`,
  `diagnostics/tool_test.go`, `orchestrator/orchestrator_test.go`, `recall/recall_test.go`, `stdio/stdio_test.go`.
  C3: `go.mod`'s blank line, three-line FA16 comment and `replace` removed; `doc.go`'s "(0016 FA16 option A)" now
  "(0048-MADR)".
- C11: `gofmt -l fleet` exit 0, listing exactly `fleet/diagnostics/tool_test.go`, `fleet/orchestrator/orchestrator_test.go`,
  `fleet/recall/recall_test.go`, `fleet/stdio/stdio_test.go`; `gofmt -w` over those four.
- C12's six fixes, each as row C12 and `fleet_copy_diff_check.py`'s table word them: `buffer.go` `Buffer.init`
  (`options, err :=`, unreachable `panic`, comment extended); `tool.go` `const schemaTypeKey = "type"` at its 3 keys;
  `recall.go` `ignoreErr` at `:264`, `:273`, `:284` with `func ignoreErr(error) {}` and its comment; `recall_test.go`
  `chainMentions` with `errors.As`. Then `gofmt -l fleet`: exit 0, empty.
- `GOWORK=off go mod tidy` in `fleet/`: exit 0; `go.mod` unchanged by it; `go.sum` gains exactly
  `github.com/maccavelli/go-mcp-lib v0.1.0 h1:…` and `…/go.mod h1:…`. A second tidy: exit 0, `go.mod` and `go.sum`
  unchanged (`diff` empty).
- `fleet/go.mod`: `module github.com/maccavelli/mcp-server-magictools/fleet`, `go 1.27.5` (the root's), no `toolchain`, no
  `replace`, `require github.com/maccavelli/go-mcp-lib v0.1.0` and the 11 `// indirect` lines of MADR section 1
  unchanged.
- `fleet/CHANGELOG.md`: the pre-1.0 policy and the v0.2.0 entry, "moved from go-mcp-lib's fleet module at commit
  ce43c6728f33e2293aef3927bf221a194060f0b0, which is `fleet/v0.1.0` with no API change and the six lint fixes …" (MADR
  section 1, record passes 3 and 6). The SHA equals this record's C9 SHA.
- Production code after the fixes: **1,175 lines in 8 files** (source 1,162: `buffer.go` 208 to 213, `tool.go` 185 to 188,
  `recall.go` 501 to 506).
- Cross-check, not a gate: `diff -r` of this `fleet/` against Phase 1 pass 2's independently built preview: no difference.

**Copy-diff baseline (first, before any other check).** `python3 scripts/fleet_copy_diff_check.py --source <archive>
--target fleet`: exit 0, `ok copy-diff: <repo>/fleet against source <scratch>/mt0048-p2/src/fleet`. The source is the
whole archive; the script drops C7's paths itself (its `DROPPED`).

**Step 2, the legs (G20).** `Makefile:25` gains `--match 'v[0-9]*'`; one `cd fleet && … GOWORK=off …` line after each of
the `test`, `race`, `fmt`, `vet` and `lint` recipe lines. `ci.yml`: Gofmt names `fleet`; "Go mod tidy is clean (fleet)"
after the root tidy step; "Vet (fleet)", "Test (fleet, cgo-free)", "Fleet consumer smoke" after "Test (cgo-free, all
packages)"; "Fleet boundary check" after "Workflow contract"; in `go-native`, "Build (fleet)", "Vet (fleet)", "Test
(fleet)" and the two "Fleet consumer smoke" steps after "Test"; in `release`, "Fleet source has no called vulnerable
code" after the asset scan. No new job, no new setup-go step. Read whole against MADR section 11's table: each line and
step as given. `make -n test race fmt vet lint`: exit 0, each root line followed by its fleet line.

**Step 3, the records.** 0033: a dated note under "Owner rulings, 2026-12-05" quoting U10 and naming
`github.com/maccavelli/mcp-server-magictools/fleet/presentation` (R2). 0042: "Amendment A2 (2026-12-15)" on S1, S5, S29,
S35, with S2 and S18 unchanged (R3). `docs/architecture.md`: `fleet/` in the tree and a section "The fleet module" (path,
packages, versioning, dependencies, boundary, gates). `docs/README.md`: the two 0048 rows' status, and the 0048 "I want
to" row now points at that section first, then the MADR (no second row).

**Step 4, checks** (status captured before any filter; logs in the session scratchpad, `mt0048-p2/`):

| Check | Command | Result |
| :--- | :--- | :--- |
| C9 | CHANGELOG SHA against this record; `merge-base --is-ancestor` | equal; exit 0 |
| C10, C7 | carried-test comparison (a scratch helper, as Phase 0's were) | exit 0, `ok c10: 35 tests, equal to the source's 40 minus` the five names |
| Boundary | `python3 scripts/fleet_boundary_check.py` | exit 0, 12/12 ok (`fleet-go-line` included) |
| Contract | `python3 scripts/ci_contract_check.py` | exit 0, 22/22 ok |
| Go pin | `python3 scripts/go_pin_check.py` | exit 0, 11/11 ok (`one-go-mod`, `ci-go-source` among them); no case failed at Phase 0's baseline |
| M5 | `git diff --exit-code -- go.mod go.sum CLAUDE.md` | exit 0 |
| Consumer | `python3 scripts/fleet_consumer_smoke.py` | exit 0, `ok consumer-build` |
| actionlint | `actionlint .github/workflows/ci.yml` | exit 0, no output |
| gofmt | `gofmt -l cmd internal fleet` | exit 0, empty |
| vet | `make vet` | exit 0 (root and fleet lines) |
| Fleet tests | `run-heavy -- env GOWORK=off GOFLAGS=-mod=readonly CGO_ENABLED=0 go -C fleet test -count=1 -v ./...` | exit 0, 35 `--- PASS`, 0 FAIL, no `TestMain`; 4 packages `ok` |
| Test, both modules | `run-heavy -- make test` (this macOS machine) | exit 0; every package `ok`, fleet's 4 included; 994 top-level `--- PASS` (959 root, 35 fleet), 2 `--- SKIP` (`TestOrchestratorAppBasic`, `TestOSTableHelperChild`), 0 FAIL; `TestModuleSafety` passes with `fleet/` present and `internal/testsafety` unchanged (G13, G15) |
| Race, both modules | `run-on-host --need linux --race -- make race` (H1: placed on the Linux machine, WSL excluded) | exit 0; every root and fleet package `ok` (176 s) |
| Lint, three GOOS | `run-heavy -- env GOOS=<os> CGO_ENABLED=0 make lint`, linux, windows, darwin, one at a time | each exit 0; root `0 issues.` and fleet `0 issues.` under all three (G4, G12, C12 (b)) |
| govulncheck | `GOWORK=off go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...` in `fleet/` (CI's pinned version; module cache only) | exit 0, "Your code is affected by 0 vulnerabilities"; 0 in imported packages, 3 in required modules not called |
| Records | `make check-records`, `make markdownlint` | exit 0 each; 123 files, 0 issues |
| Script tests | each `scripts/*_test.py` of the move | contract 55 ok, boundary 37 ok, go pin `--real` 36 ok, copy-diff 24 ok (with `--source`/`--target`, `real-move`), consumer 16 ok, `plant_test.py` 30 ok; 0 FAIL |

C7 and C10 plants, each in a scratch copy of `fleet/`: `legacy_test.go` restored, exit 1, `FAIL c10: TestMain
(recall/legacy_test.go) is not a carried test` and the same for `TestLegacyServerCalls` and `TestLegacyServerRestart`;
`TestRunShutdownClassified` renamed out of the test set, exit 1, `FAIL c10: TestRunShutdownClassified is missing from the
copy`. **CAUGHT.**

**Step 5, plants**, in a scratch clone of the staged tree (`git clone` at `f64863c`, then `git apply --index` of the
staged diff; its `fleet/` equal to the tree's). Baseline there: `fleet_copy_diff_check.py --source <archive> --target
fleet`, exit 0, one line, `ok copy-diff: <scratch>/mt0048-p2/clone/fleet against source <scratch>/mt0048-p2/src/fleet`.
Then `run-heavy -- env FLEET_COPY_SOURCE=<archive> python3 scripts/plant.py scripts/plants/0048-fleet-move.json --repo
<clone>`: exit 0, **64/64 caught** (30 s), among them, as printed: C12 (b) ``fleet/recall/recall.go:264:3: Error return
value of `session.Close` is not checked (errcheck)``; C11 `fleet/stdio/stdio_test.go`; C12 (a) `FAIL copy-diff:
fleet/stdio/stdio.go:1 changed beyond the table` and `fleet/recall/recall.go:284 changed beyond the table: 'if err :=
session.Close(); err != nil {'`; P2 `FAIL consumer-tagged: … @v0.9.9 … 404 Not Found | … invalid version: unknown
revision fleet/v0.9.9`; G17 `FAIL no-go-work: go.work exists`; M1 `FAIL module-path: fleet/go.mod declares module
['github.com/maccavelli/go-mcp-lib/fleet']`; G21 `FAIL fleet-go-line: fleet/go.mod says go 1.27.6, go.mod says go
1.27.5`. No case ran by hand.

0045's plant set, unchanged, through the same `plant.py` (rendered with stub commands as in Phase 1 pass 2, so no
binary of this module runs, 0045 I3): failing stub exit 0, **9/9 caught**, output identical to Phase 1 pass 2's apart
from the `run-heavy` lines; passing stub exit 1, 0/9. `smoke_gate_test.py` exit 0. 0042's plants: `plant.py
scripts/plants/0042-phase-1.json --repo <clone>`, exit 0, **29/29 caught**.

**Step 6, staged by path:** `fleet/` (18 files: the 17 carried and `CHANGELOG.md`; `git ls-files fleet` names no
`legacy_test.go`, no `testdata/legacyrecall`, no `closure_test.go`), `Makefile`, `.github/workflows/ci.yml`,
`docs/architecture.md`, `docs/README.md` (whole file: the tree held no other rows, so hunk-only selects all), the 0033 and
0042 MADRs. 24 files, 3,033 insertions, 5 deletions. The staged diff names no host, account or real path (scanned for the
account name, the home prefix and the host names). This entry is left unstaged for the coordinator, as in Phase 1.

**Where this pass differs from the PLAN's text, none a deviation:** the C10 comparison is a scratch helper, since the
Scope names no committed script for it (Phase 3 step 6 re-runs it; a committed script would need a Scope amendment, a
follow-up); root `make test` ran on this macOS machine through `run-heavy`, as the coordinator's brief directed, rather
than through `run-on-host` on a picked host (step 4's sixth bullet), while `make race` went through `run-on-host --need
linux --race` as step 4 says; `make fmt` was not run because it rewrites files, and `gofmt -l cmd internal fleet` (step 4)
plus `make -n fmt` stand for it; G13's plant was not re-run (Phase 0 caught it; `internal/testsafety` is unchanged).

**Phase 2 exit:** met. Every decided row's Phase 2 check is ok and its plant caught; the root `go.mod` and `go.sum` are
unchanged; deviation count for Phase 2: zero. Waiting for the owner's commit, not pushed (Phase 3 pushes Phases 1 and 2
together).

**Coordinator additions, 2026-12-15.**

- **Native Windows tests.** The owner's local-first rule asks for the three local hosts before a push, so the staged
  tree also ran natively on the Windows laptop through `run-on-host --need windows` (no WSL), one run after the other:
  - root `CGO_ENABLED=0 go test ./...`: exit 0, 26 packages `ok`, 0 FAIL;
  - `cd fleet && CGO_ENABLED=0 go test ./...`: exit 0, 4 packages `ok`, 0 FAIL.

  With this macOS machine (`make test`) and the Linux machine (`make race`), all three hosts are green before Phase 3.
- **Code review.** The fresh code review of the staged Phase 2 returned READY with no blockers. It ran an independent
  `git diff --no-index` against the C9 archive; it checked `go list -mod=readonly`, `go mod tidy -diff` and
  `go mod verify` in `fleet/`; it compared G20 character for character; and it found no CRLF and no tag ambiguity.
- **Follow-ups** (outside this record's cases):
  - `fleet/orchestrator/orchestrator.go:5` and `fleet/recall/recall_test.go:572,645` cite "0016", which is
    go-mcp-lib's record. In this repository 0016 is another record.
  - Phase 3 updates the 0048 PLAN row in `docs/README.md`, which reads "Phase 2 staged".

### Phase 3, pass 1 (2026-12-15): CI green, tag `fleet/v0.2.0` published and read; P2, P3, P7, P8 and C10 ok

The owner pushed `main` at `f26781a36b6cee19a2210a8d9d19d90294e6e753` (Phase 2's commit) and then the annotated tag
(`git tag -a fleet/v0.2.0 f26781a… -m "fleet v0.2.0: moved from go-mcp-lib's fleet module"`, `git push origin
fleet/v0.2.0`). Nothing in this pass committed, pushed, moved or deleted anything; the tag was only read. Scratch files
are in the session scratchpad, `mt0048-p3/` (`zipread.py`, `mkplant.py`) and `mt0048-p2/` (`p8_plant.py`,
`tools/c10_compare.py`).

**Step 0, CL1.** `CLAUDE.md:48-50` at HEAD: "This requirement starts at the first commit whose gate passed on all three
hosts with no case blocked: not yet started. Until it starts, pushes follow the rules above (record 0045, rows L21
and L22)." It reads "not yet started", so the push needed no `smoke-gate` run, and none was made.

**Step 1, CI (G19).** Run 49608319021, `headSha` `f26781a36b6cee19a2210a8d9d19d90294e6e753` (Phase 2's commit, equal to
`git rev-parse HEAD` and `origin/main`), `event` `push`, `main`, created 2026-12-15T17:54:52Z: `completed`/`success`;
every job `success` except `smoke` and `publish`, `skipped`; the fleet steps of G20 ran and passed in the `go`, both
`go-native` and the `release` jobs. **E7 held:** `git log --format=%h 476af4c..origin/main` lists `f26781a`,
`f64863c`, `4a9dcf0` and nothing else (the Phase 0 head was `476af4c`).

**Step 2, P8's plant (before the tag) and G8/G19.** `p8_plant.py`, four scratch clones, the P8 comparison of step 6
(tag object type `tag`, peeled commit equal to `headSha`, ancestor of `origin/main`):

| Case | Result |
| :--- | :--- |
| control: annotated tag on the green commit | pass |
| annotated tag on the parent `f64863c` | FAIL (`peeled … != headSha`) |
| lightweight tag on the parent | FAIL (not annotated; peeled differs) |
| lightweight tag on the green commit | FAIL (not annotated) |

All three plants failed and the control passed: **CAUGHT**. G8/G19: `gh run list --limit 5 --json
headSha,event,headBranch,createdAt`, read 2026-12-15T18:33:59Z, after the tag object was created (18:32:53Z), lists
five runs, newest first, all `event` `push` on `main`: `f26781a…` (17:54:52Z), `476af4c…` (15:36:08Z), `dcf4d44…`
(14:56:31Z), `7a49155…` (2026-12-14T03:45:46Z), `26f2a04…` (2026-12-13T18:55:13Z). No run was created for the tag push
and none has the tag as `headBranch`. **G8 and G19 ok.** No root `v*` tag was placed.

**Step 3, the P2 evidence** (empty scratch module, `GOPROXY=https://proxy.golang.org`, `GOSUMDB=sum.golang.org`,
`GOFLAGS=-mod=mod`, `GOWORK=off`, `GOPRIVATE`, `GONOPROXY`, `GONOSUMDB` empty, and a fresh scratch `GOMODCACHE` so no
cached answer served any read):

- (1) The two-line `ls-remote`, step 6 below: two lines, ok.
- (2) 2026-12-15T18:34:09Z, `go list -m …/fleet@v0.2.0` printed exactly `github.com/maccavelli/mcp-server-magictools/fleet
  v0.2.0`, exit 0 (no wait). `go list -m -retracted -json …@v0.2.0`: exit 0, no `Retracted` field; `Time`
  2026-12-15T17:54:44Z, `GoVersion` 1.27.5, `Origin` `Ref` `refs/tags/fleet/v0.2.0`, `Hash` `f26781a…`.
  `@latest`, **one read** at 2026-12-15T18:34:38Z: `Version` `v0.2.0`, exit 0. It named `v0.2.0` at the first read, so
  **no 300-second wait was made**; the second read does not exist.
- (3) `python3 scripts/fleet_consumer_smoke.py --version fleet/v0.2.0`: exit 0, `ok consumer-tagged`.
- Plant `--version fleet/v0.9.9`: exit 1, printing ``FAIL consumer-tagged: `go list -m …/fleet@v0.9.9` exited 1: …
  reading https://proxy.golang.org/…/fleet/@v/v0.9.9.info: 404 Not Found | … invalid version: unknown revision
  fleet/v0.9.9``. It fails in resolution and names `v0.9.9`. **CAUGHT.**

**Step 4, the zip (P3, M6).** `go mod download -json …/fleet@v0.2.0`: exit 0; `Sum`
`h1:ykUNQHFnr6DWUyqsW33x0C+47iysjp+yONtFKcinfus=`, `GoModSum` `h1:OXlrSsuziOIHPRiuEMYms2Z/mkjA1YF0G0WlYD+X8lU=`; `Origin`
`Hash` `f26781a…`, `Subdir` `fleet`. `python3 -I zipread.py <Zip> <repo> f26781a…`: exit 0, `ok p3: 19 files = LICENSE + 18
of fleet/ (17 moved + CHANGELOG.md); LICENSE 11357 bytes equal to root LICENSE at f26781a; none outside fleet/`. The 19
entries: `LICENSE`, `CHANGELOG.md`, `doc.go`, `go.mod`, `go.sum`, and `diagnostics/` (6), `orchestrator/` (2), `recall/`
(4), `stdio/` (2) Go files; the set equals `git ls-tree -r fleet` at `f26781a` plus `LICENSE`, and every entry sits under
the module prefix. P3's plant, the same read over a scratch copy of the zip with `LICENSE` removed (`mkplant.py`):
exit 1, `FAIL p3: LICENSE is missing at the module's top`. **CAUGHT.**

**Step 5, M2.** `git tag --list 'fleet/*'`: exactly `fleet/v0.2.0`.

**Step 6, P7, C10, P8.**

| Read | Value |
| :--- | :--- |
| `git ls-remote --tags origin refs/tags/fleet/v0.2.0 'refs/tags/fleet/v0.2.0^{}'` | exit 0, two lines |
| tag object, on `refs/tags/fleet/v0.2.0` | `3f478f972ecb699cdc8f80541bd80c811f9df7ce` |
| peeled commit, on `refs/tags/fleet/v0.2.0^{}` | `f26781a36b6cee19a2210a8d9d19d90294e6e753` |
| `git cat-file -t fleet/v0.2.0` | `tag` |
| `git rev-parse 'fleet/v0.2.0^{commit}'` | `f26781a36b6cee19a2210a8d9d19d90294e6e753`, equal to the peeled SHA and to the G19 run's `headSha` |
| `git merge-base --is-ancestor f26781a… origin/main` | exit 0 |
| `Sum` / `GoModSum` | as in step 4 |

The tag object's `creatordate` is 2026-12-15T12:32:53-06:00 (18:32:53Z). The tag was not moved, re-pointed or
deleted. **P7's two SHAs are recorded (tag object `3f478f9…`, commit `f26781a…`); P8's comparison ok.** C10,
re-run against the tag (`git archive fleet/v0.2.0 fleet` into scratch, source the C9 archive): `c10_compare.py`
exit 0, `ok c10: 35 tests, equal to the source's 40 minus ['TestCoreClosureExcludesFleet',
'TestFleetModuleRequiresRoot', 'TestLegacyServerCalls', 'TestLegacyServerRestart', 'TestMain']`.

**Step 7, E7.** The tag is pushed: created 18:32:53Z, and read on the remote at 2026-12-15T18:34Z. **The E7 freeze on
other streams ended at the tag push.** The coordinator releases the held commits and pushes, against a `main` that
carries the move.

**Phase 3 exit:** met. CI green on `main` (G19); P2 and P3 ok; the tag published and annotated; P7's two SHAs recorded
and P8's comparison ok; the freeze lifted. Deviation count for Phase 3: zero. Phase 4 (close-out and hand-offs) remains.

### Phase 4, pass 1 (2026-12-15): close-out and hand-offs, by the coordinator

**Step 1, P4's notice for mcp-server-duckduckgo**, handed to the coordinator's follow-ups (`ledger/follow-ups.md` in the
coordinator repository):

* The fleet module now lives at `github.com/maccavelli/mcp-server-magictools/fleet`, version `v0.2.0` (tag object
  `3f478f972ecb699cdc8f80541bd80c811f9df7ce`, commit `f26781a36b6cee19a2210a8d9d19d90294e6e753`).
* The API is unchanged. The six C12 fixes change no exported identifier or behaviour (the `panic` is unreachable).
* duckduckgo imports the old path from 7 files and requires it at `go.mod:11-12`
  (`github.com/maccavelli/go-mcp-lib/fleet v0.1.0`). The old tag stays resolvable through the proxy after go-mcp-lib
  removes its copy (FR59).
* duckduckgo declares `go 1.27.0` and `toolchain go1.27.4`, against v0.2.0's `go 1.27.5`. Its move is its own record,
  with no backward-compatibility work (the owner's greenfield ruling).

**Step 2, P6's hand-off**: the entry gate of go-mcp-lib's removal phase (0016 Phase 9), handed to the coordinator:

* P2 evidence: `@v0.2.0` resolved at 18:34:09Z and `@latest` named `v0.2.0` on its first read at 18:34:38Z, so no
  wait was needed. `fleet_consumer_smoke.py --version fleet/v0.2.0` printed `ok consumer-tagged`, and the `fleet/v0.9.9`
  plant failed in resolution. The P3 zip holds `LICENSE` (11,357 bytes, equal to the root `LICENSE` at `f26781a`)
  and the 18 files of `fleet/`, and nothing else. `Sum` is `h1:ykUNQHFnr6DWUyqsW33x0C+47iysjp+yONtFKcinfus=`;
  `GoModSum` is `h1:OXlrSsuziOIHPRiuEMYms2Z/mkjA1YF0G0WlYD+X8lU=`.
* The C9 SHA (FR56) is `ce43c6728f33e2293aef3927bf221a194060f0b0`.
* P7 and P8's two tag SHAs (FR59): the tag object `3f478f972ecb699cdc8f80541bd80c811f9df7ce` and the peeled commit
  `f26781a36b6cee19a2210a8d9d19d90294e6e753`.
* C10 (FR57): 35 carried tests, `ok c10: 35 tests`. That is the source's 40 minus the two closure tests and the three
  legacy recall tests; `TestMain` is not carried.
* P5's ruling: no deprecation tag in go-mcp-lib ("No tag; remove directly", FR60).
* Phase 9 also waits for go-mcp-lib 0022 built and committed (FR62). This plan neither checks nor waits for it. For
  the coordinator's record, 0022 was committed as `c070de7`, and its close-out as `b647f88`, before this hand-off.
* Phase 9 starts only on the owner's `do phase 9`.

**Step 3.** Every completion criterion above holds, by the execution records of Phases 0 to 3, so this PLAN is
`implemented`, the status this repository's record check accepts for a finished plan. The `docs/README.md` row is
updated.

Follow-ups from this plan's run, all outside its rows:

* The contract does not read `continue-on-error:`, `if:` or `shell:`, and does not pin CI's `make race` or the three
  GOOS lint calls. These belong to 0045.
* The root half of the indented-`toolchain` fix belongs to 0042.
* C10's comparison is a scratch helper, not a committed script.
* `fleet/orchestrator/orchestrator.go:5` and `fleet/recall/recall_test.go:572,645` cite go-mcp-lib's "0016".

**Phase 4 exit:** met. Both hand-offs are made and the PLAN's status is updated.

*Later note, 2026-12-22:* `fleet/recall`, which every phase above moved and fixed, was deleted after the tag by the "D18 slice" of `0056-PLAN-remove-the-execute-pipeline-and-dag-orchestration.md`. The execution record above describes the tag and is not rewritten; see the matching note at the end of `0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md` for what changed in the checks and plants.
