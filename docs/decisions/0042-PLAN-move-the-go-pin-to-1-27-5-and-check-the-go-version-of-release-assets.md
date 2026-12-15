---
status: in-progress
date: 2026-12-15
associated-madr: "0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md"
---

# Implement: `go 1.27.5`, `x/net` v0.64.0, the hnsw fold, a pin-agreement script and a Go-version check on release assets

Associated MADR: [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)
(option A). Row ids S1 to S42 and evidence ids E1 to E18 are that record's. Every row is decided (the owner's rulings
of 2026-12-11 on S5, S8, S14, QA, QC and QD). The plan is not executed until the MADR is `accepted` and the owner says
`proceed`.

## Goal

- `go.mod` says `go 1.27.5` and every current statement of the version agrees; `x/net` is v0.64.0 with what tidy resolves.
- The hnsw fork is an ordinary internal package of the one module: no nested `go.mod`, no `replace`, the new import
  path, its tests run with the module's, its 14 lint findings fixed, its licence and attribution kept (S5, S29 to S42).
- `govulncheck ./...` is clean under go1.27.5; a build with go1.27.4 is seen red.
- A release asset built with any other Go than `go.mod`'s cannot pass the `release` job, and the owner has a no-run
  check to apply before replacing a live binary.
- No tag, release, install, restart, or run of a built binary. The plan stops at the staged tree.

## Grounding Reference

Every line cited here and in the MADR was read at HEAD `945e410` on 2026-12-11 (MADR evidence index E1 to E18). The
state of the tree before the build is the MADR's: root `go.mod:3` `go 1.27.4` with no `toolchain` line; the fork at
`go 1.26.11`; four setup-go steps reading `go.mod`; a release path whose publish workflow has no Go step and whose asset
checks never compare Go versions. Phase 0 re-reads them.

## Prerequisites

The MADR is `accepted`, the owner has said `proceed` or `do phase N`, and these rules hold for every phase:

- **No built binary of this module is run** on this macOS machine or the Linux machine (root `CLAUDE.md`, "A built binary
  beside the live service"; MADR S21). Build with `go build -o <scratch dir>/...`, never `make build`, `make build-all`,
  `make run`, `make install` or `make version`. Read a binary with `go version -m` and `govulncheck -mode=binary`.
  Never start, stop or signal the service. Tests may run (record 0010).
- Heavy runs, one per host at a time: this macOS machine through `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <cmd>`;
  the Linux machine through `~/.agents/skills/available-dev-hosts/scripts/run-on-host --need linux --race -- <cmd>` for
  `make race` (the flag is explicit even though the word `race` is also detected); the Windows laptop through
  `run-on-host --need windows -- <cmd>`. The wrappers take an argument list, so an environment assignment goes through
  `env` (`run-heavy -- env CGO_ENABLED=0 go test ...`). `-race` never on WSL. Light runs (govulncheck, lint, `go build -o`, `go version -m`,
  the record checks, `actionlint`) need no slot.
- Red-first runs use the module-cache go1.27.4: `GOTOOLCHAIN=local` with `PATH` led by
  `$(go env GOMODCACHE)/golang.org/toolchain@v0.0.1-go1.27.4.darwin-arm64/bin` (`GOTOOLCHAIN=go1.27.4` fails here only
  because of the empty `~/go/bin/go1.27.4` wrapper). No download.
- Scripts are Python 3 standard library, floor 3.12, `subprocess` with argument lists, no `shell=True`, no bash. A test
  harness prints `FAIL <case>` and goes on.
- Nothing committed names a host, an account or a real absolute path.
- Stage by path; never commit, push or tag; never `stash`, `checkout --`, `restore` or `reset`.

## Scope and script cases

| File | Line at HEAD `945e410` | Change |
| :--- | :--- | :--- |
| `go.mod` | 3 | `go 1.27.4` becomes `go 1.27.5`; no `toolchain` line |
| `go.mod` | 126, and the five lines tidy moves | `x/net` v0.62.0 to v0.64.0; tidy's `x/sync`, `x/sys`, `x/term`, `x/text` (MADR E6) |
| `go.sum` | the same modules, and `x/tools` | the hashes of those versions |
| `go.mod` | 11, 131 | the fork's `require` and `replace` removed (S30) |
| `go.mod` | 97, 113, 124 | `natefinch/atomic`, `viterin/vek`, `x/exp` move from `// indirect` to direct, by tidy (S32, E15) |
| `go.mod` | 18, 19, 87 | no change (S8 "Leave v1.26.3 (Recommended)"; S28) |
| `internal/forks/hnsw/go.mod`, `internal/forks/hnsw/go.sum` | whole files | deleted (S5, S29) |
| `internal/vector/store.go` | 18, 594 | the new import path (S31); the comment names the in-tree package and HNW-4 (S37) |
| `internal/vector/init_helpers.go` | 12 | the new import path (S31) |
| `internal/forks/hnsw/graph.go` | 11; 253, 291, 296, 312, 324, 337 | the `.../internal/forks/hnsw/heap` import (S31); S36's G404, `max` and receiver fixes |
| `internal/forks/hnsw/encode.go` | 125, 137 and callers 159, 190, 221, 269; 322-324; 338, 342 | S36's unparam fixes; S37's comment; S36's G304 and `Close` fixes |
| `internal/forks/hnsw/distance.go` | 21 | `var sum float32` (S36) |
| `internal/forks/hnsw/heap/heap.go` | 30, 70, 96 | comma-ok type assertions (S36) |
| `internal/forks/hnsw/heap/heap_test.go` | 8 and the six `require.` calls | the standard `testing` package (S33) |
| `internal/forks/hnsw/graph_e_test.go` | 67 | the `multiBinaryWrite` call without the dropped result (S36) |
| `internal/forks/hnsw/encode_saved_test.go` | new | `LoadSavedGraph` and `Save` round trip (S36) |
| `internal/forks/hnsw/doc.go` | new | the package comment with the upstream attribution (S41) |
| `docs/architecture.md` | 140-141 | the fold's description (S38) |
| `docs/decisions/0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md` | end of file | the dated fold note (S39) |
| `internal/client/ping_restart_test.go` | `TestPingSuccessResetsBackoff`, from line 114 | seed `PingLatency` with a sentinel; assert the success path overwrote it and that it is `>= 0` (D5) |
| `docs/decisions/0040-MADR-stop-the-health-monitor-crash-looping-sub-servers-it-cannot-ping.md` | end of file | a dated pointer note to D5 (appended; nothing above is rewritten) |
| `Makefile` | 22 | `MOD_VERSION := 1.27.5` |
| `Makefile` | 74 | the install hint ends `@v2.15.0` |
| `README.md` | 160-161 | "Go 1.27.5 or later is required to build this repository (CI builds with Go 1.27.5)" |
| `docs/guides/platform-installation.md` | 178 | "currently `go 1.27.5`, built and tested with Go 1.27.5" |
| `docs/guides/platform-installation.md` | the "Upgrade or remove" section (from line 190) | the pre-install check of S12 |
| `.github/workflows/ci.yml` | after 80 (`go` job) | a step "Go version matches go.mod": `python3 scripts/go_pin_check.py --toolchain` |
| `.github/workflows/ci.yml` | 322-329 (`release` job loop) | a step or loop addition: `python3 scripts/go_pin_check.py --assets go-bin` before staging |
| `scripts/go_pin_check.py` | new | the agreement, toolchain and asset checks (below) |
| `scripts/go_pin_check_test.py` | new | the cases and plants (below) |
| `scripts/plants/0042-phase-1.json` | new | the `scripts/plant.py` case file for the same plants, the heap plants (S33) and the `LoadSavedGraph` plant (S36) |
| `docs/README.md` | the index | the pair's two rows (staged with the records) |

Out of scope: every record and report text other than S39's note (history); `jsonindent_test.go:32`,
`cloexec_unix.go:13`, `go_binary.go:12`; `go_binary_test.go`; `ci.yml:410` (S9); mcplib's, go-selfupdate-lib's and
go-llmprovider-sdk's requirements (S8, S10, S28); the fork's `LICENSE` and upstream `README.md` (kept unchanged, S41);
`.markdownlint-cli2.jsonc` (S40); `.golangci.yml` (no exclusion is added, S36); `internal/client/server_entity.go` (E17,
not this change's); the ignored built binary in the tree root and `dist/`; a changelog; a floor job; any tag, release,
install or restart.

### The script's cases (MADR S1, S2, S3, S11, S16 to S19, S24, S35)

`go_pin_check.py` modes: default (tree agreement, `--root` for a scratch tree; it reads prose, so it is run by path in
this PLAN only, never in CI, a make target or `check-records`: QA, S24), `--toolchain` (in the `go` job, S3: the running
`go`'s `go env GOVERSION` equals `go.mod`'s `go` line), `--assets DIR` (in the `release` job, S11: each of `mcp-server-magictools-linux-amd64`,
`-darwin-arm64`, `-windows-amd64.exe` is present, and `go version -m <file>` prints `<file>: go<pin>` on its first
line). The `go` executable comes from `GO_BIN` when set (tests use a stub), else `go`. It never executes an asset. Every
case prints `ok <case>` or `FAIL <case>: <why>` and the run continues; exit 1 on any failure, 2 when it cannot run, else 0.

| Case | Passes when | Plant (a scratch tree or fixture; the case must print FAIL) |
| :--- | :--- | :--- |
| `go-line` | root `go.mod` has one `go` line and it is the expected pin | `go 1.27.4` |
| `no-toolchain` | no `toolchain` line in `go.mod` (the only one, S35) | a `toolchain go1.27.5` line |
| `one-go-mod` | no `go.mod` in the tree but the root's (S29) | the fork's `go.mod` restored (a fixture tree in the test file: `plant.py` edits files, it does not create them) |
| `no-replace` | `go.mod` has no `replace` directive (S30) | the `replace github.com/coder/hnsw ...` line re-added |
| `no-old-import` | no Go file imports `"github.com/coder/hnsw..."` and `go.mod` does not name `github.com/coder/hnsw` (S31) | `store.go`'s import back to `"github.com/coder/hnsw"` |
| `makefile-version` | `MOD_VERSION` equals the pin | `MOD_VERSION := 1.27.4` |
| `readme-version`, `guide-version` | each names the pin and no other `1.27.x` | stale `1.27.4` in each |
| `stray-version` | over tracked files outside `docs/decisions/` and `docs/reports/`, no Go version other than the pin: pattern `(?i)(?<![A-Za-z0-9])go ?1\.2[67]\.[0-9]+` (`go1.X.Y`, `go 1.X.Y`, `Go 1.X.Y`; never a module version such as `go.mod:19`'s `v1.26.3`, S8), except in `go_binary_test.go` (whole file, S19) and on the exact line texts of `jsonindent_test.go:32`, `cloexec_unix.go:13` and `go_binary.go:12` (S18) | a stray `go1.27.4` in `docs/architecture.md`; a second `Go 1.26.5` line in `cloexec_unix.go`; the allowed `go_binary.go` line edited to `go1.26.6`; control: the unchanged `go.mod:19` and `go.sum:174-175` must pass (E16) |
| `ci-go-source` | the four setup-go steps read `go-version-file: go.mod`, and no `go-version:` or `GOTOOLCHAIN` appears | a `go-version: "1.27.4"` line; a fifth setup-go without the file |
| `lint-pin` | `ci.yml`'s `golangci-lint@vX` equals the Makefile hint | hint `@latest` |
| `toolchain-mismatch` | stub `go env GOVERSION` equals the pin | stub prints `go1.27.4` |
| `asset-go-version` | all three stubbed `go version -m` lines print the pin | one prints `go1.27.4` |
| `asset-unreadable` | `go version -m` exits 0 for each | stub exits 1 for one file |
| `asset-missing` | all three platform files exist | one file absent |
| `asset-never-run` | fixtures that would write a marker file if executed leave no marker after a passing run | (the plant is a script change that executes the asset; the test fails on the marker) |

## Phases

### Phase 0: re-ground and take the red baseline (read-only)

1. `git status --porcelain` is clean (or holds only this change's files); `git log -1 --format=%h` is `945e410` or
   later; `python3 scripts/check_records.py --next` prints the number after 0042.
2. Re-read every cited line of the Scope table and MADR E1, E2, E8, E10, E13 at HEAD (`git grep -n -E
   '1\.27\.4|1\.26\.11'` outside `docs/decisions` and `docs/reports`: exactly E10's lines). Any other hit stops the phase.
3. Re-read the pinned publish workflow at `8d4d89f` for `setup-go`, `go run`, `GOTOOLCHAIN`: none (S9). If `ci.yml:410`
   has moved, stop.
4. The setup-go README at the pinned commit still says line 25's sentence (S2).
5. Red: `govulncheck ./...` on a scratch copy of HEAD under the cached go1.27.4 exits 3 with GO-2026-7052, -7051, -7049,
   -7039, -7038, -7037; under go1.27.5 exits 0. A go1.27.4 scratch build (`go build -o <scratch>`) read with
   `govulncheck -mode=binary` exits 3.
6. The fold's lines (MADR E15): `git ls-files internal/forks` lists the 11 files; `go.mod:11`, `:97`, `:113`, `:124`,
   `:131`; `store.go:18`, `:594`; `init_helpers.go:12`; the fork's `graph.go:11-12`, `encode.go:13`, `:322-324`,
   `distance.go:7`; `heap/heap_test.go:8`; `docs/architecture.md:140-141`; `.markdownlint-cli2.jsonc:124`. `.github` and
   `Makefile` name neither `internal/forks` nor `coder/hnsw` (S42). E16's Go-version pattern over tracked files outside
   the records finds exactly E16's lines.
7. E17: `gofmt -l cmd internal`. If it still lists `internal/client/server_entity.go`, stop before Phase 1 and put it to
   the owner: it is not this change's, and Phase 2's `gofmt` and `make lint` gates cannot pass while it stands. This
   PLAN does not format that file.

Exit: no blocker; every cited line held, or the pair amended and re-approved.

### Phase 1: tests first, then the change

1. Write `scripts/go_pin_check_test.py` and `scripts/plants/0042-phase-1.json` first. Run the tests against the unchanged
   tree with the expected pin 1.27.5: `go-line`, `makefile-version`, `readme-version`, `guide-version`, `stray-version`,
   `one-go-mod`, `no-replace` and `no-old-import` fail on the real tree (red, as E16's prototype did), each as a named
   `FAIL` line, and the run continues.
2. Write `scripts/go_pin_check.py` until its own fixture tests pass. Run `python3 scripts/plant.py scripts/plants/0042-phase-1.json`
   on the repository's harness: every script plant CAUGHT (the heap and `LoadSavedGraph` plants run in steps 4 and 7).
   Say in the handback what the failures looked like.
3. The fold, by an editing tool (not a shell edit), before any `go mod tidy` (S29 to S33, S41): delete
   `internal/forks/hnsw/go.mod` and `go.sum`; remove `go.mod:11` and the `replace` at `:131`; rewrite the three imports
   (S31); rewrite `heap/heap_test.go` with the standard `testing` package (S33: `t.Fatalf`/`t.Errorf` comparisons for the
   six `require.` calls, the same cases and messages); add `doc.go` (S41). `go build ./...` exit 0.
4. The heap test (S33): `go test -count=1 ./internal/forks/hnsw/heap/` exit 0; `plant.py` cases `heap-max-last-leaf`
   (`Max` returns `h.inner.data[len(h.inner.data)-1]`) and `heap-poplast-last-leaf` (`PopLast` removes index
   `h.Len()-1`), each CAUGHT by `TestHeap_MaxAndPopLast` in package `./internal/forks/hnsw/heap`. No Go file imports
   `github.com/stretchr/testify`.
5. Apply the rest of the Scope table's pin and doc edits. `go get golang.org/x/net@v0.64.0` then one `go mod tidy`
   (offline was enough in E15's trial; if the proxy is needed, say so). The `go.mod` diff holds exactly MADR E15's lines:
   `go 1.27.5`; `coder/hnsw` and its `replace` removed; `natefinch/atomic`, `viterin/vek`, `x/exp` from `// indirect` to
   direct at the same versions; E6's five `x/` moves. `go.sum` holds only E6's hashes. `go.mod:18`, `:19`, `:87` and
   `go.sum:174-175` unchanged (S8, S28). If anything else moves (a new module, testify, a `toolchain` line, an `x/crypto`
   requirement), stop: that is a deviation.
6. Lint red (S36): `make lint` on the folded, unfixed tree; save the log. Expect exactly E15's 14 findings under
   `internal/forks/hnsw` (errcheck 4, gosec 2, revive 6, unparam 2) and nothing else (E17 cleared at Phase 0).
7. Fix the 14 as MADR S36 lists, and add `encode_saved_test.go` (a graph saved with `Save`, reloaded with
   `LoadSavedGraph`, has the same `Len` and `Dims` and finds the same nearest key). `plant.py` case `saved-graph-no-import`
   (`LoadSavedGraph` skips its `Import`) CAUGHT by the new test. `make lint`: no finding; again with `GOOS=windows` and
   `GOOS=darwin` (`CGO_ENABLED=0`) as `ci.yml:90-93`. `run-heavy -- go test -count=1 ./internal/forks/hnsw/...
   ./internal/vector/...` exit 0 (S34).
8. Comments and docs (S37 to S39): `store.go:594`, `encode.go:322-324`, `docs/architecture.md:140-141`, the dated note at
   the end of `0006-MADR-move-go-pins-to-1-26-11-and-1-27-4-and-bump-klauspost-compress.md`. Read each back. By path, not
   wired into any gate (QA): `coder/hnsw` outside `docs/decisions/` and `docs/reports/` appears only in the upstream
   `README.md`, `doc.go`, `docs/architecture.md` and the `store.go` comment. `git diff` of the 0006 file shows appended
   lines only.
9. Edit `ci.yml` for the two steps; `actionlint .github/workflows/ci.yml` exit 0.
10. Write the guide's pre-install paragraph (S12): the two commands, that neither runs the asset, that the owner replaces
    the live binary and restarts.
11. `python3 scripts/go_pin_check.py` exit 0 on the tree (every case `ok`, the fold's included);
    `python3 scripts/go_pin_check.py --toolchain` exit 0 under go1.27.5 and exit 1 under the cached go1.27.4 with `GOTOOLCHAIN=local` (red-first).
12. Assets, scratch only: build the three release platforms with `CGO_ENABLED=0 go build -trimpath -o <scratch>/mcp-server-magictools-<os>-<arch>[.exe] ./cmd/mcp-server-magictools`
    under go1.27.5; `go_pin_check.py --assets <scratch>` exit 0 and `govulncheck -mode=binary` exit 0 on each. Rebuild one
    under go1.27.4: `--assets` exit 1 naming it, `govulncheck -mode=binary` exit 3. Nothing is run.

Exit: no blocker; every Scope row done and read back; every script case passes and every plant is caught.

### Phase 2: the gates

| Gate | Where | Command | Expect |
| :--- | :--- | :--- | :--- |
| `gofmt -l cmd internal`, `go build ./...`, `go vet ./...`, `go mod tidy -diff`, `go mod verify` | this macOS machine, light | as written, under go1.27.5 | exit 0 each |
| the folded package (S34): `go test -count=1 ./internal/forks/hnsw/... ./internal/vector/...` | this macOS machine | `run-heavy -- go test -count=1 ./internal/forks/hnsw/... ./internal/vector/...` | `hnsw`, `hnsw/heap` and `vector` `ok` |
| `python3 scripts/go_pin_check.py` (default mode, by path; QA) | light | | exit 0, every case `ok` |
| `govulncheck ./...` | light | go1.27.5 | exit 0 (it now covers the folded package) |
| `make lint` with a v2.15.0 binary built by `go install ...@v2.15.0` under go1.27.5, then with `GOOS=windows` and `GOOS=darwin` and `CGO_ENABLED=0` as `ci.yml:90-93` | light | | 0 issues, the folded package included (S36) |
| `CGO_ENABLED=0 go test -count=1 -timeout 20m ./...` | this macOS machine | `run-heavy -- env CGO_ENABLED=0 go test -count=1 -timeout 20m ./...` | every package `ok`, `internal/forks/hnsw` and `internal/forks/hnsw/heap` among them |
| `make race` | the Linux machine | `run-on-host --need linux --race -- make race` | every package `ok` |
| `go test -count=1 -timeout 20m ./...` | the Windows laptop, if available | `run-on-host --need windows` | every package `ok`; otherwise CI's `go-native` Windows leg is the check and the handback says so |
| cross-builds (scratch `-o`) for linux/amd64, windows/amd64, darwin/arm64 | light | `go build` and `go vet` | exit 0 |
| `python3 scripts/go_pin_check_test.py`, `python3 scripts/release_install_check_test.py` | light | | exit 0 (the second needs git history) |
| `python3 scripts/check_records.py --check-all`, `npx --yes markdownlint-cli2@0.23.2` | scratch copy | | exit 0 each |

Exit statuses are taken before any filter. A failure of a gate is a deviation: stop and report, do not loosen it.

### Phase 3: close-out

1. Record the gate results, the red and plant evidence, and the deviations (if any) in this PLAN's execution record and,
   where an asserted fact changed, in the MADR. Set the MADR `accepted` and the PLAN `implemented` only on the owner's word.
2. Stage the change's files by path (the Scope table's, the two records, the index rows). `git diff --cached --name-only`
   equals that list. Run the identifier scan (the local account name, host names, machine paths: none). The owner commits.

### Phase 4: the release and the install (owner's; recorded here so the check is not skipped)

1. S14, "After the smokes (Recommended)": before the tag, the owner's record-0001 WP10 manual-smoke results are recorded
   in `0001-PLAN-make-configure-updates-lossless.md`, and this PLAN's execution record cites them by that full filename
   and line; this change's Phase 2 gates have passed. Then the owner tags v1.7.0 from main (S13). The agent does not tag
   or push.
2. After the `release` job's `--assets` step and the `publish` job finish, the owner downloads each asset it will install
   and, before replacing any live binary, runs `go version -m <file>` (go1.27.5) and `govulncheck -mode=binary <file>`
   (exit 0). Neither runs the asset. The owner then installs, runs `service reinstall` and restarts the service.
3. Afterwards the owner's installed binary reports go1.27.5 and clean under `govulncheck -mode=binary`.

**Amendment (2026-12-11, owner, record 0045).** The owner, 2026-12-11: "why am I having to run go version, govulncheck
manually after the damn release is built? are we not validating releases in CI for magictools project?", then "New
record: automate both (Recommended)". Under
[0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
(rows X3 and S1): step 1's "owner's record-0001 WP10 manual-smoke results" become the results of that record's CI
`smoke` job on the pushed build, and v1.7.0 is tagged only after that record's build is green in CI. Step 2's owner
pre-install check (`go version -m` and `govulncheck -mode=binary` on each downloaded asset, MADR row S12) and step 3's
post-install `govulncheck -mode=binary` of the installed binary are withdrawn: the `release` job runs both checks before
anything can publish (`go_pin_check.py --assets` since this record, `asset_vulncheck.py` from record 0045), and because
v1.7.0 waits for record 0045's build, no release reaches either step. The owner still installs, runs `service
reinstall` and restarts. The decision change is recorded in the MADR as Amendment A1 (end of
[0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md)),
through which the MADR's rows S12 and S14 are read; their text in the MADR's state table stays as written. The guide
paragraph (`docs/guides/platform-installation.md`, "Upgrade or remove") is rewritten in record 0045's build, not here.

### Phase 5 (Amendment A3, 2026-12-15; approved): the root `no-toolchain` case reads an indented line

Rows S43 to S51 of the MADR's Amendment A3 (evidence E19 to E25; S51 ruled by the owner, 2026-12-15: "Accept as
fail-closed (Recommended)"). No row is open. Prerequisites: A3 `accepted`, this phase approved and the owner's
`do phase 5`. Phase 4 is the owner's and does not gate this phase, nor this phase it. The Prerequisites above hold
(no built binary runs; stage by path; never commit, push or tag).

**Files.** `scripts/go_pin_check.py` (`:167` and the comment at `:169-170` only), `scripts/go_pin_check_test.py` (six
new cases), `scripts/plants/0042-phase-1.json` (one anchor re-pointed, five cases added), this PLAN's execution record.
Nothing else.

1. **Re-ground (read only).** At HEAD, re-read `go_pin_check.py:166-173` (E19), `go_pin_check_test.py:276-290` (E22),
   `0042-phase-1.json:5` (E21), `0048-fleet-move.json:68-71` (S48), and `ALLOWED_FILES` (`go_pin_check.py:53`) with
   `verdict_tree` (`go_pin_check_test.py:167`) (E25). Re-run E20's four probes and E24's fifth in a scratch directory
   (`GOTOOLCHAIN=local go mod edit -json` on the indented, tab, commented, block and `ignore`-block forms) and record
   each output and exit status. A line that differs from the MADR, or a probe that answers otherwise, stops the phase: deviation, owner
   first.
2. **Tests first.** Add to `go_pin_check_test.py`'s `CASES`, each a `tree_case` that edits the root `go.mod` of the
   fixture tree after its `go` line. Every fixture writes the pin's own version, `go{PIN}` (`go1.27.5`), as the existing
   cases at `:251` and `:279` do, never `go1.27.6`: a `go.mod` outside `ALLOWED_FILES` holding another Go version also
   trips `stray-version` and the verdict would be `{no-toolchain, stray-version}` (E25). The cases: `root-toolchain-indented`
   (`toolchain go{PIN}` after two spaces, want `{"no-toolchain"}`, S43), `root-toolchain-tab` (a tab, want
   `{"no-toolchain"}`, S43), `root-toolchain-comment` (`toolchain go{PIN} // local`, want `{"no-toolchain"}`, S44),
   `root-toolchain-commented-out` (`// toolchain go{PIN}`, want no failed case, S45), `root-toolchain-block`
   (`toolchain (`, a tab and `go{PIN}`, `)`, want `{"no-toolchain"}`, S46) and `root-toolchain-ignore-block`
   (`ignore (`, a tab, `toolchain`, `)`, want `{"no-toolchain"}`, S51). Run `python3 scripts/go_pin_check_test.py`
   against the unchanged script: `root-toolchain-indented`, `-tab` and `-ignore-block` print
   `FAIL … failed [], want ['no-toolchain']` (the intended red); `-comment`, `-commented-out` and `-block` print `ok`,
   because each puts its text in column 0, where the old pattern already decides it (S44 to S46 pin behaviour the
   change must keep; their red-first evidence is their plants, step 4). Record each line.
3. **The change.** `:167` becomes `bad = [line for line in tree.lines("go.mod") if re.match(r"^\s*toolchain\b", line)]`;
   the message at `:168` names `line.strip()`; the comment at `:169-170` cites `0042-MADR` Amendment A3 S43 for the
   root and 0048 for the fleet half, and no longer calls the root form a follow-up. `:171-172` unchanged (S48). Run the
   test file: every case `ok`, the six new ones included, `fleet-toolchain` and `fleet-toolchain-indented` included;
   then `python3 scripts/go_pin_check_test.py --real` and `python3 scripts/go_pin_check.py`: exit 0 each.
4. **Plants.** In `0042-phase-1.json`, re-point "toolchain line check disabled" to the new `:167` text (S47) and add
   five cases, each weakening one thing in `go_pin_check.py` and naming the test case that must FAIL:
   - "root toolchain pattern back to column 0": the root pattern `^toolchain\b`; test `root-toolchain-indented` (S43);
   - "root toolchain pattern misses a trailing comment": `^\s*toolchain\s+go\S+\s*$`; test `root-toolchain-comment`
     (S44);
   - "root toolchain test searches the whole line": `re.search(r"toolchain\b", line)`; test
     `root-toolchain-commented-out` (S45);
   - "root toolchain pattern needs a go version": `^\s*toolchain\s+go`; test `root-toolchain-block` (S46);
   - "root toolchain pattern needs an argument": `^\s*toolchain\s+\S`; test `root-toolchain-ignore-block` (S51), and
     `root-toolchain-block` must still print `ok` under it.

   A read (the file-reading tool, not a shell filter) shows each anchor of the file, and the two `:172` anchors of
   `0048-fleet-move.json`, occurring exactly once in `go_pin_check.py`. Then
   `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- python3 scripts/plant.py scripts/plants/0042-phase-1.json`
   (heavy: three of its cases run `go test` on packages): exit 0, 34 of 34 CAUGHT. Record what each new plant's failure
   printed.
5. **Other hosts.** The script is Python over `go.mod` text and runs in CI's Linux jobs only (MADR "Not verified"): run
   `run-on-host --need linux --no-wsl -- python3 scripts/go_pin_check_test.py`, exit 0. No Windows run is claimed, as
   before (its stubs are executable Python files). No suite-level `go test`, `make race` or fuzz run: no Go file
   changes.
6. **Gates.** `python3 scripts/check_records.py --check-all` and `npx --yes markdownlint-cli2@0.23.2 --no-globs <this
   PLAN>`: exit 0 each; `git status --porcelain` lists only the four files above and no `__pycache__`. Stage by path;
   the owner commits. The push follows `CLAUDE.md` as it reads at that push (a non-`.md` push: the smoke gate on three
   hosts once CL1 names a commit).

| Test (step 2) | Row | Plant (step 4) |
| :--- | :--- | :--- |
| `root-toolchain-indented`, `root-toolchain-tab` | S43 | root pattern back to column 0 |
| `no-toolchain` (existing), `root-toolchain-comment` | S44 | the re-pointed "toolchain line check disabled"; pattern misses a trailing comment |
| `root-toolchain-commented-out` | S45 | test searches the whole line |
| `root-toolchain-block` | S46 | pattern needs a go version |
| `root-toolchain-ignore-block` (fail-closed, the owner's ruling) | S51 | pattern needs an argument |
| the plant file run, 34 CAUGHT | S47 | the re-pointed case CAUGHT |
| `fleet-toolchain`, `fleet-toolchain-indented` `ok` | S48 | 0048's `:172` plants still apply (anchor read) |
| `ci.yml` absent from the diff | S50 | none (no check) |

S49 is out of scope and has no test.

**Ordering.** Independent of record 0045's paused Phase 12 and of record 0049's deferred build: neither edits these
files. Record 0048's Phase 5 (comment fix and carried-test script) and record 0045's Phase 15 (contract attributes)
edit other files; the three may land in any order, one commit each. No freeze: this phase changes no CI file, and its
commit is green on its own.

Exit: no blocker; every row S43 to S48, S50 and S51 checked as the table says; every new plant and the re-pointed one
CAUGHT; the six new cases seen red or `ok` first as step 2 states.

## Final check and contingency

CI on the owner's push is the final check: the `go` job's "Go version matches go.mod" step (S3), the four setup-go steps
(S2), the lint step with v2.15.0, the `race` job, the macOS and Windows legs, and on a tag the `release` job's asset step.
If any job picks another Go, stop, read that job's setup-go log and the pinned action's README, and amend the pair; do not
change the pin to match. If the script fails in CI only, treat it as a deviation and report the log, not a retry.

## Rollback

Before a commit the owner reverts the named files (the agent does not). After a commit, a revert commit. Nothing is
released, installed, restarted or tagged by this plan, so the live service and installed v1.6.0 are unaffected.

## Completion Criteria

| Criterion | Evidence | State |
| :--- | :--- | :--- |
| `go.mod` `go 1.27.5`, no `toolchain`; every current statement agrees (S1, S16) | `go_pin_check.py` exit 0; `go mod tidy -diff` exit 0 | done (execution record) |
| `x/net` v0.64.0, tidy's moves and the fold's moves only (S6, S32); go-selfupdate-lib and go-llmprovider-sdk unchanged (S8, S28) | the `go.mod` and `go.sum` diff against E15 | done (execution record) |
| the fork folded: one `go.mod`, no `replace`, no old import, the new path (S5, S29 to S31, S35) | `go_pin_check.py`'s fold cases `ok`, each seen FAIL first | done (execution record) |
| the heap test on the standard library, its plants caught (S33) | Phase 1 step 4 | done (execution record) |
| the 14 lint findings red before, fixed after; `LoadSavedGraph` tested (S36) | Phase 1 steps 6 and 7, `make lint` logs | done (execution record) |
| the fork's tests run as the module's (S34) | Phase 2's folded-package and whole-module rows | done (execution record) |
| comments, `docs/architecture.md`, the 0006 note, licence and attribution (S37 to S41) | Phase 1 step 8; `go doc`; markdownlint | done (execution record) |
| `govulncheck ./...` clean under go1.27.5, red under go1.27.4 (E4) | Phase 0 step 5 and Phase 2 | done (execution record) |
| a wrong-Go release asset fails `--assets`; a right one passes (S11) | Phase 1 step 12, scratch builds, never run | done (execution record) |
| every script case passes and every plant is caught (S24) | test run and `plant.py` | done (execution record) |
| the gates of Phase 2 pass on their hosts (S22) | the gate table with exit statuses | met on this macOS machine and the Linux machine; the Windows laptop run failed one test (D5), so CI's `go-native` Windows leg decides |
| no built binary was run; the live service untouched (S21) | the command list of the execution record | done (execution record) |
| the owner-side pre-install check is documented (S12) | the guide edit | done (execution record) |
| CI on the owner's push is green with go1.27.5 (S27) | the run logs | waits for the owner's push |
| Amendment A3: an indented root `toolchain` line FAILs `no-toolchain`; the column-0, trailing-comment, block and `ignore`-block forms FAIL (S51, fail-closed) and a commented-out line passes; the fixtures write `go{PIN}` so only `no-toolchain` fails; the `:167` plant re-pointed and five plants added, all CAUGHT; the fleet half unchanged (S43 to S48, S50, S51) | Phase 5 | approved; build waits for the owner's "do phase 5" |
| the release and the install (S13, S14, Phase 4) | the owner's tag and the owner's `go version -m` and `govulncheck -mode=binary` on the asset (amended 2026-12-11, Phase 4's amendment and MADR A1: the owner's tag after record 0045's build is green in CI; the two commands run in the `release` job) | the owner's |

## Deviations

- **2026-12-11, D1: a third `unparam` finding follows from the fix of the second.** Dropping the unused `int` result of
  `multiBinaryRead` (S36, `encode.go:137`) left `binaryRead`'s own `int` result unused, so `make lint` reported a 15th
  finding, `encode.go:33` (unparam, `binaryRead` result 0). Every route to the PLAN's own gate ("`make lint`: no
  finding") is this change in the same function and finding class, so `binaryRead` now returns `error` only and its
  seven callers drop the blank. No behaviour changes (the byte counts were never read). No exclusion was added.
- **2026-12-11, D2: the sweep's allowlist names the check's own files.** The `stray-version` allowlist (S18, S19) holds,
  besides `go_binary_test.go`, `scripts/go_pin_check.py`, `scripts/go_pin_check_test.py` and
  `scripts/plants/0042-phase-1.json` whole: they carry the old versions as examples and plant text and cannot pass
  their own sweep. The PLAN's list did not name them.
- **2026-12-11, D3: the expected pin is a constant, and the plants mutate the script.** The default mode compares
  against `EXPECTED_PIN` (a pin record edits it) or `--expect`, since `go.mod`'s own line cannot be the expectation of
  `go-line`. `plant.py` edits files and cannot create one, so `scripts/plants/0042-phase-1.json` weakens one check of
  `go_pin_check.py` per case and the named case of `go_pin_check_test.py` must then fail; the broken inputs themselves
  (the stale versions, the restored `go.mod`, the re-added `replace`, the old import, the wrong-Go stubs) are the test
  file's fixtures, each seen to fail its case.
- **2026-12-11, D4: the script was drafted before its test.** Step 1's order (tests first) was not followed
  literally: `go_pin_check.py` was drafted first, then the test file, then the red run on the unchanged tree (below).
  Every plant of the plants file was seen caught, so no check is unseen.

- **2026-12-11, D5: the optional Windows laptop run failed one test, in code this change does not touch.**
  `run-on-host --need windows -- go test -count=1 -timeout 20m ./...` exit 1: every package `ok` (23 packages) except
  `internal/client`, where `TestPingSuccessResetsBackoff` failed with `ping_restart_test.go:133: PingLatency not
  recorded on success` after 0.00s. The test (record 0040, commit `5280404`) asserts `srv.PingLatency > 0` after one
  in-memory ping; the likely cause is a zero duration from the Windows clock's granularity, not measured here. This
  change touches nothing under `internal/client`, so the failure is not this change's, and it was not re-run or
  worked around. The PLAN's fallback applies: CI's `go-native` Windows leg decides. Open for the owner: a fix in a
  record 0040 amendment (for example a floor on the measured latency), which this PLAN does not make.
  **Resolution, 2026-12-11.** The cause is confirmed: `health_monitor.go:143` measures `time.Since(start)` around an
  in-memory ping, which can be 0 under Windows' coarse monotonic clock, so the measurement is right and the assertion
  was wrong. Evidence: on the Windows laptop at HEAD `95927a7` (a clean clone, `-count=10`) the test failed 5 of 10;
  CI run 48818149346 at origin/main `5280404` failed it in `Go (windows/amd64)`, and `release` needs that job, so
  v1.7.0 cannot publish until it is fixed. The owner, 2026-12-11: "Fold it into 0042". The test alone changed
  (`internal/client/ping_restart_test.go`; `health_monitor.go` is untouched): `PingLatency` is seeded with `-time.Hour`,
  and the test asserts the success path overwrote it and that it is `>= 0`. Red first, on a scratch copy whose success
  path skipped the latency write: exit 1, `ping_restart_test.go:138: PingLatency not recorded on success` and `:141:
  PingLatency = -1h0m0s, want >= 0`. Green: `go test -count=20 -run TestPingSuccessResetsBackoff ./internal/client/`
  exit 0 on this macOS machine and exit 0 through `run-on-host --need windows`; `go test -count=1 ./internal/client/`
  exit 0 on both; `gofmt -l internal/client/` empty; `make lint` exit 0, 0 issues. A dated pointer note was appended
  to record 0040.

## Execution record

Built 2026-12-11 at HEAD `95927a7` (the owner's gofmt commit of `internal/client/server_entity.go`; E17 cleared). MADR
set `accepted` and this PLAN `in-progress`. No built binary of this module was run; every build went to a scratch
directory, read only with `go version -m` and `govulncheck -mode=binary`.

**Phase 0 (read-only).** `git log -1` `95927a7`; `check_records.py --next` printed `0044` (0043 is the owner's
untracked report). `git grep -E '1\.27\.4|1\.26\.11'` outside the records: exactly E10's lines. The pinned publish
workflow at `8d4d89f` (160 lines) holds no `setup-go`, `go run` or `GOTOOLCHAIN`; the setup-go README at the pinned
commit says line 25's sentence. Red: `govulncheck ./...` on a scratch copy of HEAD under the module-cache go1.27.4 exit 3,
GO-2026-7037, -7038, -7039, -7049, -7051, -7052; under go1.27.5 exit 0; a go1.27.4 scratch build read with
`govulncheck -mode=binary` exit 3. The fold's lines held; `.github` and `Makefile` name neither `internal/forks` nor
`coder/hnsw`. `gofmt -l cmd internal` empty.

**Phase 1.** Red on the unchanged tree: `go_pin_check.py` exit 1 with `FAIL go-line`, `one-go-mod`, `no-replace`,
`no-old-import` (five lines), `makefile-version`, `readme-version`, `guide-version`, `stray-version` and `lint-pin`
(the Makefile hint, `@latest`). Test file: 29 cases `ok`. `plant.py scripts/plants/0042-phase-1.json`: 29 of 29 caught
(26 script plants, the two heap plants, `saved-graph-no-import`); each script plant failed as `FAIL <case>: failed [...],
want [...]` or "an asset was executed: its marker file exists", the heap plants as `Max must be the true maximum: got
563, want 985` and `PopLast must remove and return the true maximum: got 787, want 930`, and the saved-graph plant as
`encode_saved_test.go:39: Len = 0, want 3`. The version-token plants (a regex that needs a space, that needs none, that
is case sensitive, that refuses a following period, that needs no `go`) each failed the matching form case: `go1.27.4`,
`go 1.27.4`, `Go 1.27.4`, `go1.27.4.`, `go1.27.4.linux-amd64`, and the module-version control (`v1.26.3`, `v1.27.4`)
fails only under the pattern with no `go`. The fold ran in the PLAN's order: the fork's `go.mod` and `go.sum` deleted,
`go.mod:11` and the `replace` removed, three imports rewritten, `heap_test.go` on the standard `testing` package, `doc.go`
added, `go build ./...` exit 0; the heap test then `ok`, no Go file imports testify. `go get golang.org/x/net@v0.64.0`
(proxy used) then one `GOPROXY=off go mod tidy`: the `go.mod` diff is E15's lines exactly (`go 1.27.5`; `coder/hnsw` and
its `replace` removed; `natefinch/atomic`, `viterin/vek`, `x/exp` direct at the same versions; `x/net` v0.64.0, `x/sync`
v0.25.0, `x/sys` v0.50.0, `x/term` v0.48.0, `x/text` v0.44.0), the `go.sum` diff only those hashes and `x/tools` v0.52.0;
`go.mod:18`, `:19`, `:87` unchanged, no `toolchain`, no testify. `make lint` on the folded, unfixed tree: exit 2, 14
findings (errcheck 4, gosec 2, revive 6, unparam 2) at E15's lines (`graph.go` shifted by one for the import line), and
nothing else. The 14 were fixed as S36 lists, plus D1; `encode_saved_test.go` added. `make lint`: `0 issues.`, also with
`GOOS=windows CGO_ENABLED=0` and `GOOS=darwin CGO_ENABLED=0`. `run-heavy -- go test -count=1 ./internal/forks/hnsw/...
./internal/vector/...` exit 0 (`hnsw`, `hnsw/heap`, `vector` ok). Comments and docs: `store.go`, `encode.go`,
`docs/architecture.md`, the dated note at the end of record 0006 (the diff removes no line); `coder/hnsw` outside the
records appears only in the upstream `README.md`, `doc.go`, `docs/architecture.md` and the `store.go` comment; `go doc
./internal/forks/hnsw` prints the attribution. `ci.yml`: the `go` job's "Go version matches go.mod" step and the
`release` job's assets step; `actionlint` exit 0. The guide's pre-install paragraph is in "Upgrade or remove". Script:
`go_pin_check.py` exit 0 (every case `ok`); `--toolchain` exit 0 under go1.27.5 and exit 1 under the module-cache
go1.27.4 (`FAIL toolchain-mismatch: the running go is go1.27.4, go.mod says go1.27.5`). Assets, scratch only, never run:
the three release platforms built under go1.27.5, `--assets` exit 0, `govulncheck -mode=binary` exit 0 on each; a
linux/amd64 asset built under go1.27.4 from a scratch copy of HEAD (go1.27.4 refuses the new `go.mod`: `go.mod requires
go >= 1.27.5`): `--assets` exit 1 (`FAIL asset-go-version: ... built with 'go1.27.4', want go1.27.5`),
`govulncheck -mode=binary` exit 3.

**Phase 2 gates** (logs under the build's scratch directory, prefix `w3-mt-`):

| Gate | Host | Exit |
| :--- | :--- | :--- |
| `gofmt -l cmd internal`, `go build ./...`, `go vet ./...`, `go mod tidy -diff`, `go mod verify` | this macOS machine | 0 each |
| `go test -count=1 ./internal/forks/hnsw/... ./internal/vector/...` through `run-heavy` | this macOS machine | 0 |
| `python3 scripts/go_pin_check.py` (by path) | this macOS machine | 0, 11 cases `ok` |
| `govulncheck ./...` under go1.27.5 | this macOS machine | 0, "No vulnerabilities found." |
| `make lint`, then `GOOS=windows` and `GOOS=darwin` with `CGO_ENABLED=0` | this macOS machine | 0 each, 0 issues |
| `CGO_ENABLED=0 go test -count=1 -timeout 20m ./...` through `run-heavy` | this macOS machine | 0, 24 packages `ok`, `internal/forks/hnsw` and `internal/forks/hnsw/heap` among them |
| cross-builds `go build -o` and `go vet ./...` for linux/amd64, windows/amd64, darwin/arm64 | this macOS machine | 0 each |
| `python3 scripts/go_pin_check_test.py`, `python3 scripts/release_install_check_test.py` | this macOS machine | 0, 0 (7 passed) |
| `plant.py scripts/plants/0042-phase-1.json` | this macOS machine | 0, 29 of 29 caught |
| `make race` through `run-on-host --need linux --race` (`CGO_ENABLED=1 go test -race -count=1 -tags magictoolstestseam ./...`) | the Linux machine | 0, 24 packages `ok`, `internal/forks/hnsw` and `internal/forks/hnsw/heap` among them |
| `python3 scripts/check_records.py --check-all`, `npx --yes markdownlint-cli2@0.23.2` | a scratch copy of the tree | 0 each (111 files, 0 issues) |
| `go test -count=1 -timeout 20m ./...` through `run-on-host --need windows` | the Windows laptop | 1: one failure, `internal/client` `TestPingSuccessResetsBackoff` (D5); the other 23 packages `ok` |

### CI on the owner's push (2026-12-11)

The owner committed the build, the hnsw fold and D5's test fix as `48c1484` and pushed it. CI run 48913366149 on
`48c1484` ended `success`: `Go (linux/amd64; build on tag)`, `Go (darwin/arm64)`, `Go (windows/amd64)` and
`Go race detector (linux/amd64)` passed, each setting up Go 1.27.5 ("Successfully set up Go version 1.27.5"); the new
`python3 scripts/go_pin_check.py --toolchain` step printed `ok toolchain-mismatch`; the Windows job's test step passed,
`TestPingSuccessResetsBackoff` included, the first green Windows leg since `5280404` (D5). The smoke, installer and
publish jobs were skipped (no tag). This closes the Go 1.27.5 CI check (S27); the `release` job's `--assets` step runs
on the v1.7.0 tag. Phase 4 (the owner's: the 0001 smokes, the v1.7.0 tag, the asset check before install) remains, so
this PLAN stays `in-progress`.

