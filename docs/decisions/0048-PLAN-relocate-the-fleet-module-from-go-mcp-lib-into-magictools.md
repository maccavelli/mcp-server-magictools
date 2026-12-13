---
status: proposed
date: 2026-12-13
associated-madr: "0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md"
---

# Implement: relocate the fleet module from go-mcp-lib into MagicTools

Associated MADR: [0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)
(option N1). Row ids (M1 to M6, C1 to C10, B1 to B5, G1 to G17, R1 to R4, E1 to E4, P1 to P7, H1) are that record's;
experiment ids (E1 to E6, written "0043 E1" here to keep them apart from the entry-gate rows) are
[0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md](../reports/0043-REPORT-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md)'s.
Nothing here runs until the MADR is `accepted`, ~~rows M6, C7 and P5 are ruled~~ (ruled in record pass 2), and the
owner says `proceed` or `do phase N`.

## Goal

- `fleet/` holds the module `github.com/maccavelli/mcp-server-magictools/fleet`: ~~go-mcp-lib's 21 files with 8
  module-path rewrites~~ 17 of go-mcp-lib's files, copied from the C9 commit, with 6 module-path rewrites and the 35
  carried tests (record pass 2: the legacy recall test file and fixture are dropped), no `replace`, `go 1.27.5`,
  requiring go-mcp-lib core `v0.1.0` (M1, M3, M4, C1 to C4, C7, C9, C10).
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
  `go list`, `go vet` on one module, `gofmt`, the record checks) need no slot.
- Go commands that read modules run with `GOWORK=off`; checks run with `GOFLAGS=-mod=readonly`; only the tidy step
  writes `fleet/go.mod` and `fleet/go.sum`.
- Scripts are Python 3 standard library, floor 3.12, `subprocess` with argument lists, no `shell=True`; a harness prints
  `FAIL <case>` and goes on. No shell loops in a recipe or a step.
- Every plant runs in a scratch copy or clone, never in the tree.
- Nothing committed names a host, an account or a real absolute path.
- Stage by path; never commit, push or tag (the owner does, on an explicit ask); never `stash`, `checkout --`,
  `restore` or `reset`; `docs/README.md` is staged hunk-only, with the owner's rows left unstaged.

## Scope

| File | Change | Rows |
| :--- | :--- | :--- |
| `fleet/` (~~21~~ 17 files) | new: copied from go-mcp-lib's `fleet/` at the ~~Phase 0 head~~ C9 commit (`git -C <go-mcp-lib> archive <SHA> fleet`), minus `closure_test.go`, `recall/legacy_test.go` and `recall/testdata/legacyrecall/` (record pass 2); ~~the 8 rewrites of 0043 E1~~ the 6 rewrites that remain of 0043 E1 | M1, C1, C2, C7, C9, C10 |
| `fleet/go.mod`, `fleet/go.sum` | module line rewritten; `replace` and its comment removed; `go mod tidy` in `fleet/` | M3, M4, C3 |
| `fleet/doc.go` | comment only: "(0016 FA16 option A)" becomes a citation of the 0048 MADR | C3 |
| `fleet/CHANGELOG.md` | new: pre-1.0 policy and the v0.2.0 entry, naming the C9 commit by full SHA | M2, C9 |
| `scripts/fleet_boundary_check.py`, `scripts/fleet_boundary_check_test.py` | new: cases `module-path`, `requires-core-tag`, `no-replace`, `no-host-import`, `root-not-requiring-fleet`, `no-old-path`, `makefile-modules` (with `GOWORK=off`), `describe-match`; record pass 2: `no-direct-go-sdk`, `no-go-work`, `changelog-source` | M1, M3, M5, C1, C3, C9, B1 to B3, B5, G4, G5, G10, G17 |
| `scripts/fleet_consumer_smoke.py`, `scripts/fleet_consumer_smoke_test.py` | new: cases `consumer-build` (temporary module, `replace` to the checkout) and `consumer-tagged` (`--version`, proxy, no `replace`; record pass 2: maps `fleet/vX.Y.Z` to `vX.Y.Z`, refuses other forms, asserts the exact `go list -m` line) | G7, P2 |
| `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` | new cases `fleet-gofmt`, `fleet-tidy`, `fleet-vet-test`, `fleet-native`, `fleet-consumer-smoke`, `fleet-boundary-step`, `tags-v-only`; record pass 2: `fleet-vulncheck`, `fleet-gowork-off` | G1 to G3, G6 to G8, G11, G16, G17 |
| `scripts/go_pin_check.py`, `scripts/go_pin_check_test.py` | `one-go-mod` allows exactly `fleet/go.mod`; `go-line`, `no-toolchain` read both `go.mod` files~~; `stray-version` allows the fixture's exact line~~ (struck, record pass 2) | M4, G14 |
| `scripts/plants/0048-fleet-move.json` | new: one `plant.py` case per decided row's plant | all decided rows with a plant |
| ~~`internal/testsafety/allowlist.go`~~ | ~~one entry: `fleet/recall/legacy_test.go`, `test-exec-nonliteral`, count 1, with the MADR's reason~~ struck, record pass 2: no entry (C7) | ~~G13~~ |
| `Makefile` | `:25` gains `--match 'v[0-9]*'`; `test`, `race`, `fmt`, `vet`, `lint` each gain one `fleet/` line, run with `GOWORK=off` | G4, G5, G10, G17 |
| `.github/workflows/ci.yml` | `go` job: gofmt names `fleet`; fleet tidy, vet, test and consumer-smoke steps; the boundary check step after "Workflow contract". `go-native`: fleet build, vet, test and consumer smoke. Record pass 2: `release` job, a source-mode `govulncheck ./...` step in `fleet/` (G16); every fleet step sets `GOWORK: off` (G17). No new job, no new setup-go step | G1 to G3, G6, G7, G9, G11, G16, G17 |
| ~~`docs/decisions/0010-MADR-make-tests-unable-to-signal-real-processes.md`~~ | ~~dated inventory note~~ struck, record pass 2: no note (R1) | ~~R1~~ |
| `docs/decisions/0033-MADR-standardize-the-sub-server-contract-on-declared-schemas-from-go-types.md` | dated U10 note | R2 |
| `docs/decisions/0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md` | dated note on S1, S5, ~~S18,~~ S29, S35 (record pass 2: no S18 change) | R3 |
| `docs/architecture.md` | a section for the fleet module: path, packages, versioning, boundary, gates | — |
| `docs/README.md` | the 0048 rows' status; an "I want to…" row for the fleet module (hunk-only) | — |

Out of scope: any root import of a fleet package; `go.mod` and `go.sum` at the root; any production Go logic in
`fleet/`; HFSC, CSSA, `fleet/internal/*`, `fleet/presentation`; anything in go-mcp-lib or duckduckgo; the 0040 files.

## Phases

### Phase 0: re-ground and entry gates (read-only, scratch only)

1. `git log -1 --format=%h` at or after `7196cf1`; `git status --short --branch` shows `main` level with origin (E2);
   `python3 scripts/check_records.py --next` prints a number above 0048. The owner's uncommitted files are as listed
   in the Grounding Reference, or the owner's later state; none is touched.
2. E2: `gh run list --branch main --workflow CI --limit 3` (read only): the run for the pushed head succeeded.
3. E1: in go-mcp-lib, `git log -5 --format='%h %s' -- docs/decisions/0016-MADR-adopt-go-mcp-lib-in-first-fleet-consumers.md`
   shows the amendment commit; read its FA16 row and amendment. Absent: stop. *Record pass 2:* after `git fetch
   origin` there, the amendment's status line at `origin/main` says `accepted` and the commit that set it is an
   ancestor of `origin/main` (MADR row E1); otherwise stop. Then record `git rev-parse origin/main` in full as the C9
   copy source commit, and read duckduckgo's `go.mod:3,5,11-12` for P4.
4. Re-read every line the MADR's "Grounding facts" cites, in both repositories. A moved line is re-cited in the
   execution record; a changed meaning (for example a fleet `.go` file changed since `fleet/v0.1.0`, or a new importer)
   stops the phase.
5. Copy go-mcp-lib's `fleet/` at the C9 commit (`git archive`) into a scratch clone of this repository at HEAD, less
   the files C7 drops. Apply the move as Phase 2 will, and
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

Exit: no blocker; every cited line held or re-cited; steps 5 and 6 recorded with commands, exit codes and outputs.

### Phase 1: the checks first, red (this host; no binary of this module runs)

1. Write `scripts/fleet_boundary_check.py` and its test. Run it on HEAD (no `fleet/`): `module-path` FAIL, the others
   FAIL or report the missing file; record the output.
2. Write `scripts/fleet_consumer_smoke.py` and its test (the test runs over a temporary stand-in module, not the tree).
3. Add the `ci_contract_check.py` cases and their tests; run the check on HEAD's `ci.yml`: every `fleet-*` case FAIL,
   `tags-v-only` ok.
4. Amend `go_pin_check.py` and its tests (G14).
5. Write `scripts/plants/0048-fleet-move.json`: the plants named in the MADR's state table. G10's experiment: a scratch
   repository with tag `v1.0.0`, one commit, then `fleet/v0.2.0`; `git describe --tags --always --dirty` prints the
   fleet tag and the `--match 'v[0-9]*'` form prints `v1.0.0-1-g…`. *Record pass 3:* `changelog-source`'s test and plants
   match the reworded entry (MADR row C9): a 7-character SHA, a missing "at commit ", and the old import path (which
   also fails `no-old-path`) each print `FAIL`.
6. Every script's test file passes. No tree file outside `scripts/` changes in this phase.

Exit: no blocker; the new cases red on HEAD as stated; each script's tests pass.

### Phase 2: the move (this host and a picked dev host)

1. Copy the ~~21~~ 17 files from go-mcp-lib's `fleet/` at the ~~Phase 0 head~~ C9 commit; apply the ~~8~~ 6 rewrites; edit
   `fleet/go.mod` and `fleet/doc.go` (C3); run `go mod tidy` in `fleet/`; write `fleet/CHANGELOG.md` with the C9 SHA. *Record pass 3:* its v0.2.0 entry reads "moved from go-mcp-lib's fleet module at
   commit <SHA>" and never spells the old import path (`no-old-path`).
2. ~~Add the allowlist entry (G13);~~ edit the `Makefile` (G4, G5, G10, G17) and `ci.yml` (G1 to G3, G6, G7, G11, G16,
   G17). (Record pass 2: no allowlist entry, G13.)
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
     only C1's files, C3's comments, `go.sum` and the new `CHANGELOG.md`; each line reviewed (C4);
   - in `fleet/`: `go vet ./...`, `CGO_ENABLED=0 go test -count=1 ./...` through `run-heavy`, and
     `python3 scripts/fleet_consumer_smoke.py` (`consumer-build`);
   - root `go test -tags magictoolstestseam ./...` on the picked host through `run-on-host` with H1's `--need`
     (`TestModuleSafety` passes with no allowlist change);
   - `make race` through `run-on-host --race` (both modules);
   - `make lint` under linux, windows and darwin (G4);
   - `gofmt -l cmd internal fleet` empty;
   - `make check-records` and `make markdownlint`.
5. Plants: `python3 scripts/plant.py` over `scripts/plants/0048-fleet-move.json` in a scratch clone of the staged
   tree; every case CAUGHT, with its failure text in the execution record.
6. Stage by path: the files of the Scope table, `docs/README.md` hunk-only. The owner commits. Record the C9 SHA in
   this phase's execution entry as well.

Exit: no blocker; every decided row's check ok and its plant caught; root unchanged.

### Phase 3: CI and the tag (the owner pushes and tags)

1. The owner pushes `main`. Record the CI run: every job green, the fleet steps present in the `go` and both
   `go-native` logs, `smoke` unchanged.
2. On the owner's explicit ask only: the owner tags `fleet/v0.2.0` on that commit and pushes the tag. No CI run starts
   for it (G8); record that.
3. ~~`python3 scripts/fleet_consumer_smoke.py --version fleet/v0.2.0` in a scratch directory with the default `GOPROXY`
   and `GOWORK=off` (P2); its plant, `--version fleet/v0.1.0`, fails with "unknown revision" or "invalid version".~~
   *Record pass 2:* the P2 evidence (MADR section 7), (1) to (3), in an empty scratch module with
   `GOPROXY=https://proxy.golang.org`, `GOSUMDB=sum.golang.org`, `GOPRIVATE`, `GONOPROXY` and `GONOSUMDB` empty,
   `GOFLAGS=-mod=mod` and `GOWORK=off`; its plant, `--version fleet/v0.9.9`, fails in resolution with a message naming
   `v0.9.9`.
4. `go mod download -json github.com/maccavelli/mcp-server-magictools/fleet@v0.2.0`; read the `Zip` it names with
   Python's `zipfile`: it lists `LICENSE` at the module's top per M6's ruling, byte for byte equal to the root `LICENSE`
   at the tagged commit (P3), the ~~21~~ 17 moved files and `CHANGELOG.md`, and no file from outside `fleet/`. A zip
   without `LICENSE` stops the phase as a deviation for the owner. P3's plant: the same read over a scratch copy of the
   zip with `LICENSE` removed prints `FAIL`.
5. `git tag --list 'fleet/*'` lists only `fleet/v0.2.0` (M2).
6. Record pass 2 (P7, C10): record the tag's SHA from `git ls-remote --tags origin refs/tags/fleet/v0.2.0`, and the
   `Sum` and `GoModSum` from step 4's JSON, in the execution record; never move, re-point or delete the tag. Re-run
   C10's comparison against the tag.

Exit: CI green on `main`; P2 and P3 ok; tag published; P7's SHA recorded.

### Phase 4: close-out and hand-offs

1. Write P4's notice for mcp-server-duckduckgo into the execution record and hand it to the coordinator for its
   follow-ups: the new path, v0.2.0 with no API change, the 7 files and `go.mod:11-12`, the old tag still resolvable;
   record pass 2: its `go 1.27.0` and `toolchain go1.27.4` against v0.2.0's `go 1.27.5`, its own record's move, no
   backward-compatibility work.
2. Hand the coordinator P2's evidence as the entry gate of go-mcp-lib's removal phase (P6), with ~~P5's ruling~~ the C9
   SHA (go-mcp-lib 0016 FR56), P7's tag SHA (FR59), C10's 35 names (FR57), and P5's ruling: no deprecation tag.
3. Set this PLAN to `complete` and update its `docs/README.md` row (hunk-only), when every completion criterion holds.

Exit: both hand-offs made; the PLAN's status updated.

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

## Execution record

None yet. Each pass of a phase gets a numbered entry here, with commands, exit codes and the failure text of each
plant; every deviation gets a dated entry.
