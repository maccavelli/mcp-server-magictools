---
status: in-progress
date: 2026-12-11
associated-madr: "0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md"
---

# Implement: the nine configure smokes and a release-asset vulnerability scan in CI

Associated MADR: [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
(option A). Row ids (R1 to R9 with R4b, W1, V1 to V6, H1 to H5, I1 to I5, C1 to C8, K1, P1, P2, X1 to X4, S1, RB1) and
evidence ids (E1 to E11) are that record's. V6 and K1 were ruled by the owner on 2026-12-11 and are decided rows. Nothing
here runs until the MADR is `accepted` and the owner says `proceed` or `do phase N`.

## Goal

- A `smoke` job on Linux, macOS and Windows runs the nine smokes against the release assets on every push, pull request
  and tag (R1 to R9, R4b, C1, C2, W1); `smoke-native` is folded into it (C4); smoke 5 is built and seen red, and waits
  for record 0002's row E to join the case lists (R5, X4).
- The `release` job scans every asset with `govulncheck -mode=binary` v1.11.0 and refuses a symbol-level finding not on
  an unexpired, owner-ruled allowlist entry (V1 to V6).
- `release` and `installer-check` run on every push as a rehearsal with a read-only token; `publish` stays tag-only (C3,
  C6); a committed contract check holds the workflow to that (C8).
- Record 0041's tooling is deleted; records 0001, 0002, 0041 and 0042 get dated notes or amendments (X1 to X4).
- No tag, release, install or restart; no built binary of this module run on any of the owner's machines (MADR I3 as
  decided anew on 2026-12-11).

## Grounding Reference

Every line cited in the MADR was read at HEAD `2508239` on 2026-12-11 (E1 to E11); E9's and E10's govulncheck facts were
read in the module cache and observed on scratch builds that were never run. The tree then held the owner's uncommitted
work (an untracked 0044 MADR and 0043 report, an unstaged 0035 MADR edit and unstaged `docs/README.md` rows); this plan
never modifies, stages or reverts it. Phase 0 re-reads every cited line.

## Prerequisites

The MADR is `accepted` (V6 and K1 are ruled, done); the owner has said `proceed` or `do phase N`. For every phase:

- **No built binary of this module runs on any of the owner's machines** (`CLAUDE.md`, "A built binary beside the live
  service"; I3, amended 2026-12-11): not `ci_smokes.py`, not `plant.py` over `0045-smokes.json`, not a bare run. On this
  macOS machine a binary is built only into a scratch directory with `go build -o` and read with `go version -m`,
  `go tool nm` or `govulncheck -mode=binary`. Never `make build`, `make build-all`, `make run`, `make install` or
  `make version`.
- **Where a built binary runs:** the hosted CI runners only (amended 2026-12-11, D7; MADR I3 decided anew). As
  approved, this bullet also named a scratch testbed in WSL `Ubuntu-26.04` of the Windows laptop after Phase 2 passed;
  Phase 2 found the laptop's live service, so no agent runs a built binary on the laptop, any WSL distribution of it,
  this macOS machine or the Linux machine. The plants and the green run are CI runs on throwaway branches the owner
  pushes (Phase 3).
- **Heavy runs, one per host at a time.** `run-on-host` queues on its target; a heavy run on this macOS machine goes
  through `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- <cmd>`. This plan changes no Go code (one Go comment, `version.go`, Phase 5 step 3), so it has
  no `-race` run. Light runs (unit tests of the Python scripts, `actionlint`, the record checks, one `go build -o`,
  `go version -m`, `go tool nm`, govulncheck) need no slot.
- **govulncheck is v1.11.0 everywhere** (V2): locally `GOBIN=<scratch>/bin go install
  golang.org/x/vuln/cmd/govulncheck@v1.11.0` and that binary by path, never the locally installed v1.9.0.
- Scripts are Python 3 standard library, floor 3.12, `subprocess` with argument lists, no `shell=True`, no shell loops;
  a harness prints `FAIL <case>` and goes on.
- Nothing committed names a host, an account or a real absolute path.
- Stage by path; never commit, push or tag; never `stash`, `checkout --`, `restore` or `reset`; `docs/README.md` is
  staged hunk-only (the owner's rows stay unstaged).

## Scope

| File | Change | Rows |
| :--- | :--- | :--- |
| `scripts/magictools_smoke/ci_smokes.py` | new: the CI entry point; cases `version`, `smoke1` to `smoke9` with their variants, `smoke4-no-endpoint`, `smoke5` (registered, in no OS list), `no-escape`, `discover-ports`; the environment allowlist; `--build` with `go build` directly | H1, R1 to R9, R4b, C4, I1, I2, I5, W1 |
| `scripts/magictools_smoke/pty_session.py` | new: the terminal driver with H2's eight pins | H2 |
| `scripts/magictools_smoke/provider_stub.py` | new: the loopback provider stub | H3 |
| `scripts/magictools_smoke/egress_sink.py` | new: the loopback proxy sink | I4 |
| ~~`scripts/magictools_smoke/host_probe.py`~~ | dropped 2026-12-11 (D7; MADR I3 decided anew): built in Phase 1, kept outside the tree, not staged | I3 |
| `scripts/magictools_smoke/fixtures/config.yaml`, `servers.yaml`, `tool_overrides.yaml` | new: the fixture, loopback endpoints only, `{stub}` placeholder | R1, I4 |
| `scripts/magictools_smoke/tests/test_ci_smokes.py`, `test_pty_session.py`, `test_provider_stub.py`, `test_egress_sink.py` | new: the harness's tests (`test_host_probe.py` dropped with the probe, D7) | P2 |
| `scripts/magictools_smoke/common.py` | `Testbed.environment` replaced by the allowlist builder (I2); `run_in_pty`, whose only caller (`run_smokes.py`) is deleted, removed with any test of it in `tests/test_common.py` (`pty_session.py` replaces it) | I2, H2 |
| `scripts/magictools_smoke/deploy.py`, `mt.py`, `MANUAL.md`, `run_smokes.py`, `record_result.py`, `tests/test_deploy.py` | deleted | X1 |
| `scripts/plants/0045-smokes.json` | new: one `plant.py`-format case per Go-source plant, and R5's case (a `smoke` step running `--only smoke5`); each is one throwaway branch (D7) | P1, R5 |
| `scripts/plant_branch.py`, `scripts/plant_branch_test.py` | new (D7): one throwaway branch per case of a plant file, and a green branch, in a scratch clone, for the owner to push; its tests over temporary git repositories | P1, I3, C7 |
| `scripts/asset_vulncheck.py`, `scripts/asset_vulncheck_test.py`, `scripts/asset_vulncheck_allow.json` (`[]`) | new; includes the `go tool nm` symbol-table guard (no `runtime.main`: FAIL) with cases `no-symbol-table` and `nm-error` | V1, V3 to V6 |
| `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` | new; includes `build-kind-release` (two plants: the argument dropped from the tag branch; dropped from the rehearsal branch) | C8, K1 |
| `.github/workflows/ci.yml` | build on every run (`:123-181`, `VERSION=v0.0.0` and `version=0.0.0` off a tag; `BUILD_KIND=release` on both build branches, the tag build and the rehearsal; K1); `smoke` job; `smoke-native` removed (`:249-283`); `release` and `installer-check` on every run, staged artifact by sha off a tag; `release` read-only (`contents: read`, `persist-credentials: false`, no `GH_TOKEN`); govulncheck v1.11.0 and `asset_vulncheck.py` after `:310-313`; `ci_contract_check.py` and its test in the `go` job; `publish` unchanged | C1 to C8, V1, V2, H4, K1 |
| `Makefile` | `:40`, `:46`, `:50`, `:54` drop `-s` from the ldflags (keep `-trimpath`, `-w`, `-tags netgo`, `-extldflags '-static'` where present, both `-X` stamps); the comment at `:27` ("release" only for a tag build) reworded to say CI's tag build and its per-push rehearsal set it, which this change makes false otherwise | V6, K1 |
| `cmd/mcp-server-magictools/version.go` | comment-only edit at `:14-17` (`RawBuildKind` "is "release" only for a tag build"): reworded to match K1, no code change (the fleet docs ruling: fix what the change makes false, in the same phase); `gofmt -l` is its pre-add check | K1 |
| `docs/guides/platform-installation.md` | `:190-198` rewritten: CI checks each asset's Go version and vulnerabilities before publishing | X3 |
| `docs/guides/testing-and-process-safety.md` | `:316-346` rewritten to the CI job | X1 |
| `docs/architecture.md` | `:34` rewritten to the CI harness | X1 |
| `README.md`, `docs/README.md` | added 2026-12-11 (D8): the "I want to…" rows naming the "owner-operated configuration smoke testbed" (`README.md:75`, `docs/README.md:123`) reworded to the CI smokes (the change makes them false); the 0045 index rows' status set to accepted and in-progress; `docs/README.md` hunk-only | X1 |
| `docs/decisions/0001-PLAN-make-configure-updates-lossless.md` | a dated amendment appended to WP10 | X2 |
| `docs/decisions/0001-MADR-make-configure-updates-lossless.md` | a dated note appended to its Amendments | X2 |
| `docs/decisions/0002-PLAN-make-configure-truthful-secret-safe-and-testable.md` | a dated pointer note appended | X4 |
| `docs/decisions/0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md` | a dated note appended | X1 |
| `docs/decisions/0042-PLAN-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md` | an execution-record note when this build lands (the Phase 4 amendment and the MADR's A1 are staged with this pass) | X3 |

`.gitignore:22` already ignores `__pycache__/`, so no ignore rule is added.

Out of scope: any Go source other than that one comment (row E is record 0002's build, under its own amended PLAN); `go.mod`; the reusable publish
workflow; a ConPTY driver (W1); a real credential; provider API drift (H5); the available-dev-hosts skill's
documentation (outside this repository).

## Phases

### Phase 0: re-ground (read-only)

1. `git log -1 --format=%h` is `2508239` or later; `python3 scripts/check_records.py --next` prints a number above 0045.
   The owner's uncommitted files are as listed in the Grounding Reference, or the owner's later state; none is touched.
2. Re-read every line the MADR cites (E1 to E11, the rows' citations). A moved line is re-cited in this PLAN's execution
   record; a changed meaning stops the phase.
3. The SDK at the `go.mod` version (module cache, read only): the Ollama endpoint check and listing request, and for
   Together and Hugging Face their `EnvVar`, default endpoint, listing path and response shape; pick R5's provider and
   record the paths H3's stub answers. Claude's descriptor: its `EnvVar` and the host its listing calls (R4b's expected
   `CONNECT`). The HTTP clients the wizard's checks use: each takes `http.ProxyFromEnvironment` (the default transport
   or a transport that sets `Proxy`). A client that does not stops the phase: I4's premise fails and the pair is amended.
4. pterm's interactive select and confirm under a terminal, from the pterm source in the module cache: the filter keys,
   how the highlighted item is rendered (H2 (e)), what a confirm takes. Record the key bytes H2 sends.
5. Re-read `Makefile:40-54` and `ci.yml:123-181` for the lines V6's and K1's rulings change.

Exit: no blocker; every cited line held or re-cited; steps 3 and 4 recorded.

### Phase 1: the host probe and the harness core, tests first (this macOS machine; no binary of this module runs)

1. Write the tests first, against fixtures and a fake child program written by each test into a temporary directory:
   `test_host_probe.py` (`probe-cmdline` over a fake `/proc` tree whose process has a 21-character name and a truncated
   `comm`, `probe-systemd`, `probe-paths`, `probe-ports` over fake `/proc/net/tcp` and `tcp6`, `probe-windows` over
   fixture `tasklist`, `schtasks`, `netstat` and `Test-Path` outputs); `test_pty_session.py` (H2's nine cases);
   `test_provider_stub.py` (H3's three); `test_egress_sink.py` (`sink-records`); `test_ci_smokes.py` (`env-allowlist`,
   `env-win32`, `no-escape-win32`, `fixture-loopback-only`, `discover-ports`, `case-list-per-os`, `smoke5-not-listed`,
   the output form, exit 1 on a failure and 2 when it cannot run, the floor check). Run them: each fails (the modules do
   not exist).
2. Write `host_probe.py`, `pty_session.py`, `provider_stub.py`, `egress_sink.py`, the fixtures and the core of
   `ci_smokes.py` (`Testbed` per case, the environment allowlist, output, case registry, `--binary`, `--build`, `--only`)
   until the tests pass.
3. Plant each P2 case on a scratch copy of its module (the probe reading `comm`; a driver with no window size, no
   escape stripping, no cursor, keys sent early, arrow selection, no drain, EIO only, SIGTERM only, no bound; a stub that
   drops the key record or serves the static model; a sink that records nothing; an environment built from `os.environ`;
   `APPDATA` left real; `no-escape` checking the wrong path; a fixture with a public host; a discovery check that skips
   11434; a case list that tolerates a missing case; `smoke5` added to the Linux list; and, for each remaining P2 case:
   a probe that ignores a systemd unit naming the binary (`probe-systemd`), that treats a present default path as absent
   (`probe-paths`), that skips port 48099 or 48098 (`probe-ports`), that accepts planted `tasklist`, `schtasks`,
   `netstat` or `Test-Path` lines (`probe-windows`), a stub that answers the wrong listing path (`stub-paths`), the floor
   check accepting Python 3.11, and the exit codes: a FAIL that still exits 0, a cannot-run that exits 1 instead of 2):
   each test FAILs. Record what each failure looked like.

Exit: no blocker; every P2 test passes and every P2 plant is caught.

### Phase 2: the hosts for agent-side runs (read-only on the hosts)

**Withdrawn 2026-12-11 after step 1 (D6, D7).** Step 1 found the Windows laptop's live service; the owner ruled that
no agent runs a built binary on any of the owner's machines (MADR I3, decided anew), so steps 2 and 3 have no purpose
and are not run, and the probe leaves the change. The steps as approved are kept below as history.

1. Windows side, three read-only queries and one path test, each output redirected to a scratch file on this macOS
   machine: `run-on-host --need windows -- tasklist /v /fo csv`, `-- schtasks /query /fo csv /v`,
   `-- netstat -ano -p tcp`, `-- powershell -NoProfile -Command Test-Path $env:APPDATA\mcp-server-magictools`. Then
   `python3 scripts/magictools_smoke/host_probe.py --windows-outputs <scratch dir>`: exit 0. Any hit (a magictools
   process or task, a listener on 48099 or 48098, the path present) stops the plan and goes to the owner. Before the
   fixtures are trusted, one live control per query, each seen through the same `run-on-host` path (a layer that expanded
   `$env` or ate a quote would make a probe print False whatever the path): `-- powershell -NoProfile -Command
   Test-Path $env:APPDATA` prints `True`; `-- tasklist /fo csv` lists a known process (`explorer.exe`); `-- schtasks
   /query /fo csv` lists at least one task; `-- netstat -ano -p tcp` lists at least one listener. A wrong answer stops
   the plan (the query path is broken, so a clean probe means nothing); the four outputs are saved and cited in the
   execution record.
2. The distribution, seen failing first: `run-on-host --need linux --distro Ubuntu-26.04 -- python3
   scripts/magictools_smoke/host_probe.py --self-test`: the planted `mcp-server-magictools` process and the 48099
   listener are each reported (the self-test's first scan exit 1, naming both), then after it stops them the second scan
   exit 0; the self-test prints `ok self-test` and exits 0. Then `-- python3 scripts/magictools_smoke/host_probe.py`:
   exit 0. Any other answer stops the plan before Phase 3 and goes to the owner (the fallback is plants in CI on a
   branch the owner pushes).
3. In the distribution, read only: `-- go version` prints go1.27.5; `-- python3 --version` prints 3.12 or later.

Exit: no blocker; the probe seen failing on its plants and passing on the hosts.

### Phase 3: the nine smokes, red first (CI on throwaway branches)

**Rewritten 2026-12-11 (D7).** As approved, steps 3 and 4 ran `plant.py` over `0045-smokes.json`, `--only smoke5` and
the unplanted `ci_smokes.py --build` in the WSL testbed. The owner's ruling (MADR I3, decided anew) moves every one of
those runs to GitHub CI on throwaway branches the owner pushes; every plant's red-first requirement stands, only the
place changes. Nothing in this phase runs a built binary of this module on an owner machine.

1. The cases in `ci_smokes.py` as the MADR's rows state them, with W1's Windows list and `smoke5` in no list (built in
   Phase 1).
2. `scripts/plants/0045-smokes.json`, in `plant.py`'s case format: one case per Go-source plant of P1 (R2, R3, R4b, R6
   two, R7, R8, R9; amended 2026-12-12, D11: R4 and R6's clear have none), each editing the Go source named in its row, its `test` the case it must turn red, its
   `command` `["{python}", "scripts/magictools_smoke/ci_smokes.py", "--build", "--only", "<case>"]` (what a runner would
   run; no agent runs it). A ninth case, R5's, edits `.github/workflows/ci.yml`: after the `smoke` job's `Smokes`
   step it adds `Smoke 5 (0045 R5; red until record 0002 row E)` (`if: runner.os != 'Windows'`), running
   `ci_smokes.py --binary <the asset> --expect-version "$VER" --only smoke5`, so `smoke5` stays in no case list and
   `smoke5-not-listed` stays green. Every anchor occurs exactly once in the build's tree.
3. Tests first: `scripts/plant_branch_test.py` (MADR P1's cases, over temporary git repositories with a fixture commit
   hook) run before the helper exists: it fails. Write `scripts/plant_branch.py` until it passes; plant each case on a
   scratch copy of the helper: each FAILs. The helper's contract: `python3 scripts/plant_branch.py <case file>
   (--case N ... | --all) [--green] --workdir <new empty dir> [--repo .] [--base HEAD] [--prefix throwaway/0045]`
   clones the repository's committed `--base` into the work directory, sets the clone's `origin` to the repository's
   own `origin` URL, makes `<prefix>-NN-<test>` per chosen case (NN its 1-based position in the file) holding one
   commit on the base with exactly that case's edit (`git commit --no-edit`; the global hook writes the message), and
   with `--green` makes `<prefix>-green` at the base itself. It prints `ok branch <name>: <case>` or `FAIL <case>:
   <why>` per case and goes on, then the one `git push` command and the one `git push --delete` command for the
   branches it made; exit 1 on any FAIL, 2 on unusable input. It never writes the source repository and never pushes.
   `--check` instead only reports, per case, whether its anchor occurs exactly once in the repository's working tree
   (no clone, no branch), so the plant file is checked before the build is committed.
4. The local `go`-job check per Go-source plant (this macOS machine; heavy, so through `run-heavy`): each plant applied
   to its own scratch copy of the build's tree (never the tree), then `gofmt -l <file>` prints nothing, `go vet ./...`,
   `CGO_ENABLED=0 go test ./...`, and golangci-lint over the module for linux, windows and darwin as the `Lint` step
   runs it, each exit 0. A plant that fails any of them would turn the `go` job red, so that its smoke never runs:
   stop and report it as a deviation; it is not pushed.
5. The owner's pushes (Phase 8 lists the commands): the owner commits the build, runs the helper with `--all --green`
   and the one push command it prints. The agent reads each run read-only (`gh run list --branch <name>`, `gh run view
   <id> --log-failed`) and records it. A plant is CAUGHT as MADR P1 defines it. A run that differs from its row below is
   a deviation, reported with its log, never re-pushed blind.

| Branch | Plant (row) | `smoke` must show | The other jobs |
| :--- | :--- | :--- | :--- |
| `throwaway/0045-01-smoke2` | the exit branch replaces the file with the same bytes and the same mtime, so a new inode (R2; redesigned, D11) | `FAIL smoke2` (`inode changed`) on linux and macOS; Windows green (not in its list) | `go`, `race`, `go-native` green; `release`, `installer-check`, `publish` skipped (every plant branch) |
| `throwaway/0045-02-smoke3-fast` | the Fast save also stages a Thinking key (R3) | `FAIL smoke3-fast` on linux and macOS; Windows green | as above |
| `throwaway/0045-03-smoke4-no-endpoint` | the switch keeps `api_url` (R4b) | `FAIL smoke4-no-endpoint` on linux and macOS; Windows green | as above |
| `throwaway/0045-04-smoke6-serve` | the vector engine boots although disabled (R6) | `FAIL smoke6-serve` on all three | as above |
| `throwaway/0045-05-smoke6-serve` | the pool builds a thinking tier it was not given (R6) | `FAIL smoke6-serve` on all three | as above |
| `throwaway/0045-06-smoke7` | the decline branch rewrites the same bytes (R7; lint-clean form, D11) | `FAIL smoke7` on linux and macOS; Windows green | as above |
| `throwaway/0045-07-smoke8` | the reset leaves no backup (R8; lint-clean form, D11; C7's run) | `FAIL smoke8` on all three: `smoke` red on every runner | as above |
| `throwaway/0045-08-smoke9` | the watcher hot-applies and logs no notice (R9; lint-clean form, D11) | `FAIL smoke9` on all three | as above |
| `throwaway/0045-09-smoke5` | the `--only smoke5` step (R5) | `Smokes` green on all three; the added step `FAIL smoke5` on linux and macOS with (a) the sentinel found in `config.yaml`, (b) no `api_key_env`, (c) with the variable unset no `pool init failed` | as above |
| `throwaway/0045-green` | none: the build itself | green on all three, every listed case `ok` | `release` green (`ok symbol-table` and `ok asset-vulncheck` for three assets), `installer-check` green, `publish` skipped |

On a plant branch, a `FAIL` of a case other than the planted one is reported with the run; it is not a pass condition.
macOS and Windows are first seen running the smokes on these runs.

Row-to-case map (the PLAN's tests map one-to-one to the decided rows):

| Row | Cases | Plant |
| :--- | :--- | :--- |
| R1 | `smoke1` | P2 harness plant |
| R2 | `smoke2`, `smoke2-no-terminal` | `0045-smokes.json` |
| R3 | `smoke3-fast`, `smoke3-thinking`, `smoke3-embedding`, `smoke3-backplane` | `0045-smokes.json`; P2 stub plant |
| R4 | `smoke4` | no smoke plant (D11, 2026-12-12): `TestLiteralCredentialPersistsKey` is the red-first evidence |
| R4b | `smoke4-no-endpoint` | `0045-smokes.json`; P2 sink plant |
| R5 | `smoke5` (`--only`), `smoke5-not-listed` | today's binary; P2 |
| R6 | `smoke6-wizard`, `smoke6-serve` | `0045-smokes.json` (two, for `smoke6-serve`); the clear: no smoke plant (D11, 2026-12-12), `TestSaveAndExitCommitsOnce` and `TestCancelledPromptKeepsDraft` are its red-first evidence |
| R7 | `smoke7`, `smoke7-no-terminal` | `0045-smokes.json` |
| R8 | `smoke8` | `0045-smokes.json` |
| R9 | `smoke9` | `0045-smokes.json` |
| W1 | `case-list-per-os` | P2 |
| C4 | `version` | P2 harness plant |
| I1 | `no-escape`, `no-escape-win32` | P2 |
| I2 | `env-allowlist`, `env-win32` | P2 |
| I3 | no built binary run on an owner machine; the plant and green branches (D7) | the command list; Phase 3 step 5 |
| P1 | `plant_branch_test.py`'s cases; the local `go`-job check per plant | its planted copies; Phase 3 step 4 |
| I4 | `sink-records`, `fixture-loopback-only` | P2 |
| I5 | `discover-ports` | P2 |
| H2, H3 | the `pty-*` and `stub-*` cases | P2 |

Exit: no blocker; `plant_branch_test.py` passes with its plants caught; every Go-source plant passes the local
`go`-job check; then, on the owner's pushes, every plant branch CAUGHT, `smoke5` red on its branch, and the green
branch green on all three runners.

### Phase 4: the asset scan (this macOS machine; binaries built and read, never run)

1. Install govulncheck v1.11.0 into a scratch `GOBIN` (Prerequisites).
2. Write `scripts/asset_vulncheck_test.py` first (V4's and V5's cases, and V6's `no-symbol-table` and `nm-error`); run it:
   each fails.
3. Write `scripts/asset_vulncheck.py` and `scripts/asset_vulncheck_allow.json` (`[]`) until the tests pass; plant each
   check on a scratch copy (a finding ignored, an informational finding failing, an expired entry honoured, an entry
   without a row honoured, `-json` passed, an exit-0 symbol advisory ignored, an error ignored, a missing asset
   tolerated, an asset executed, a stripped asset accepted, an `nm` error ignored): each test FAILs.
4. Real red: `git archive 95927a7` into a scratch directory, build linux/amd64 there with the module-cache go1.27.4
   (`GOTOOLCHAIN=local`, `PATH` led by its `bin`, as record 0042's PLAN) and the release flags of `Makefile:46` as V6's
   ruling leaves them (`-trimpath -w`, no `-s`), into a scratch output; with HEAD's darwin and windows assets built the
   same way under go1.27.5, `GOVULNCHECK_BIN=<scratch>/bin/govulncheck python3 scripts/asset_vulncheck.py <scratch>`:
   exit 1, naming the go1.27.4 asset and its six advisories (E10; the delta review already observed this at `-w` only:
   exit 3, six symbol results, `d45probe/mt1274.out`, and `-s -w` also exit 3 with six). Real red 2, a stripped asset
   refused: HEAD's linux asset built with `-s -w` under go1.27.5 gives `FAIL asset-vulncheck: <file> no symbol table`
   and exit 1 (the same file with `-w` only scans clean: exit 0, 36,747,070 bytes against 33,398,944 stripped, E10).
   Real green: all three from HEAD under go1.27.5 with `-trimpath -w`: exit 0.

Exit: no blocker; every case passes, every plant is caught, the two real runs as stated.

### Phase 5: the workflow (this macOS machine)

1. Write `scripts/ci_contract_check_test.py` first: each C8 case, and K1's case per its ruling, against a planted copy
   of `ci.yml` in a temporary directory (C6's three plants, `secrets.` in `smoke`, `publish` without its tag `if`,
   `release` without `smoke` in `needs`, `installer-check` and `publish` without `release`, `govulncheck@latest`,
   `setup-python@v7`, no `version` output off a tag, and `build-kind-release`'s two plants: `BUILD_KIND=release` dropped
   from the tag branch's `make build-all`, and dropped from the rehearsal branch's); run it against today's `ci.yml`: the cases fail.
2. Edit `ci.yml` as the Scope table says; write `ci_contract_check.py` until its tests pass and it exits 0 on the edited
   file.
3. Drop `-s` from the four ldflags strings at `Makefile:40`, `:46`, `:50`, `:54` (V6); reword the comment at
   `Makefile:27`; reword the comment at `cmd/mcp-server-magictools/version.go:14-17` (K1), comment text only, then
   `gofmt -l cmd/mcp-server-magictools/version.go` prints nothing. Nothing else in either file.
4. `actionlint .github/workflows/ci.yml` exit 0. `python3 scripts/go_pin_check.py` exit 0, `ci-go-source` `ok` (C5).
5. Read the edited `ci.yml` whole and check each C row's outcome against it, and read both `make build-all` lines back:
   each carries `BUILD_KIND=release`.

Exit: no blocker; every C8 case seen failing on its plant; `ci_contract_check.py`, `actionlint` and `go_pin_check.py`
exit 0.

### Phase 6: documents and retired tooling

1. Delete `deploy.py`, `mt.py`, `MANUAL.md`, `run_smokes.py`, `record_result.py` and `tests/test_deploy.py` (X1);
   `python3 -m unittest discover -s scripts/magictools_smoke/tests` exit 0. `git grep` of the deleted names outside
   `docs/decisions/` and `docs/reports/`: none.
2. Rewrite `testing-and-process-safety.md:316-346` and `docs/architecture.md:34` (X1) and `platform-installation.md:190-198`
   (X3).
3. Append the dated amendment to WP10 of the 0001 PLAN and the dated note to the 0001 MADR's Amendments (X2); the dated
   note to the 0041 MADR (X1); the pointer note to the 0002 PLAN (X4). `git diff` of each record shows appended lines
   only.
4. Read each edited document back whole.

Exit: no blocker; every edit read back; the record checks pass.

### Phase 7: gates

Rewritten 2026-12-11 (D7): the three WSL-testbed rows as approved (the host probe, `plant.py` over the smoke plants,
the unplanted `ci_smokes.py --build`) are withdrawn; their evidence is now the CI runs of Phase 3 step 5, read in
Phase 8. Every row below runs on this macOS machine and runs no built binary of this module.

| Gate | Where | Command | Expect |
| :--- | :--- | :--- | :--- |
| harness unit tests | this macOS machine, light | `python3 -m unittest discover -s scripts/magictools_smoke/tests` | exit 0 |
| asset scan tests | this macOS machine, light | `python3 scripts/asset_vulncheck_test.py` | exit 0 |
| workflow contract | this macOS machine, light | `python3 scripts/ci_contract_check_test.py`; `python3 scripts/ci_contract_check.py` | exit 0 each |
| pin script tests and default mode | this macOS machine, light | `python3 scripts/go_pin_check_test.py`; `python3 scripts/go_pin_check.py` | exit 0 each |
| branch helper tests | this macOS machine, light | `python3 scripts/plant_branch_test.py` | exit 0 |
| plant file | this macOS machine, light | every case's anchor occurs once at the build's tree (`plant_branch.py --check`) | exit 0 |
| the `go` job per plant | this macOS machine, heavy (`run-heavy`) | Phase 3 step 4, one scratch copy per Go-source plant | every plant exit 0 on every command |
| workflow | light | `actionlint .github/workflows/ci.yml` | exit 0 |
| records and markdown | a scratch copy of the tree | `python3 scripts/check_records.py --check-all`; `npx --yes markdownlint-cli2@0.23.2` | exit 0 each |
| no stray cache files | light | `git status --porcelain` lists no `__pycache__` | none |

Exit statuses are taken before any filter. A failing gate is a deviation: stop and report, do not loosen it.

### Phase 8: close-out and the owner's pushes

1. Record the gate results, the red and plant evidence and any deviation in this PLAN's execution record, numbered by
   pass; amend the MADR where a fact changed.
2. Stage the Scope table's files by path and the index rows hunk-only; `git diff --cached --name-only` equals that list.
   Identifier scan (the local account name, host names, machine paths): none. The owner commits.
3. ~~C7: the owner pushes one throwaway branch carrying R8's Go-source plant on top of the build~~ (amended 2026-12-11,
   D7): after committing the build, the owner runs `python3 scripts/plant_branch.py scripts/plants/0045-smokes.json
   --all --green --workdir <a new empty scratch directory>` and the one push command it prints, which pushes the
   ten branches of Phase 3 step 5 (nine plants and the green; C7's run is `throwaway/0045-07-smoke8`). The agent reads every run and records
   it against its row; when all are as stated, the owner runs the one delete command the helper printed.
4. The owner pushes the build. The final check is CI on that push: `smoke` green on the three runners (macOS and
   Windows seen for the first time), `release` green with both asset steps and its read-only token, `installer-check`
   green, `publish` skipped. A failure there is a deviation, reported with its log, not retried blind.
5. Then S1: the owner tags v1.7.0. After `publish`, the owner adds this line to the v1.7.0 release notes: "Known issue:
   an environment-variable credential chosen in the guided configure wizard is still written to `config.yaml` as its
   value, as in v1.6.0; record 0002 row E fixes it." Add a second sentence: "Updating from v1.6.0 or earlier to this release needs `update --force` (or the installer)
   once, because those builds are stamped `local`; later updates do not." The agent does not tag, push or edit releases.

Exit: no blocker; every decided row tested; every plant branch CAUGHT, C7's (the R8 branch) red on every runner, the
green branch green; the owner's push green.

## Rollback

Before a commit the owner reverts the named files (the agent does not). After a commit, a revert commit; reverting the
`ci.yml` change makes record 0042's owner steps needed again (MADR RB1, X3). Nothing is tagged, published, installed or
restarted by this plan.

## Completion Criteria

| Criterion | Evidence | State |
| :--- | :--- | :--- |
| ~~the host probe seen failing on its plants and passing in `Ubuntu-26.04` and on the Windows side (I3)~~ | withdrawn 2026-12-11 (D7) | withdrawn |
| the harness's own tests pass, their plants caught (P2) | Phase 1 | done (Phase 1, pass 1) |
| `plant_branch_test.py` passes, its plants caught; every Go-source plant passes the local `go`-job check (P1) | Phase 3 steps 3 and 4 | helper done; 9 of 9 plants keep the `go` job green (Phase 3 pass 2, D11 closed 2026-12-12) |
| each smoke case seen failing on its plant branch (P1), C7's on every runner; `smoke5` red on its branch (R5) | the branches' CI runs | the owner's push |
| every listed case `ok` on the three runners, first on the green branch; no built binary run on an owner machine (I3) | the green branch's run; the command list | the owner's push |
| `asset_vulncheck.py` red on a go1.27.4 `-w` asset, red on a `-s -w` asset (no symbol table), green on go1.27.5 `-w` assets, its plants caught (V1 to V6) | Phase 4 | done (pass 1) |
| `ci.yml` carries C1 to C8, V1, V2, H4 and `BUILD_KIND=release` on both build branches (K1); the `Makefile` and `version.go` comments match; the contract check's plants caught; `actionlint`, `ci_contract_check.py` and `go_pin_check.py` exit 0 | Phase 5 | done (pass 1) |
| 0041's tooling deleted and every reference amended; 0001, 0002, 0041 notes (X1, X2, X4) | Phase 6 | done (pass 1) |
| the guide's pre-install paragraph says CI checks the assets (X3) | Phase 6 | done (pass 1) |
| C7's throwaway run (the R8 branch): `smoke` red on every runner, the release path skipped | the run log | the owner's push |
| the owner's push: `smoke` on three runners, `release`, `installer-check` green, `publish` skipped (C3, S1) | the run log | the owner's push |
| v1.7.0 tagged after that run, its notes naming the defect (S1) | the tag and the release | the owner's |

## Pass history

- **Pass 1 (2026-12-11).** Drafted; reviewed for missing cases the same day: NOT READY, eight blockers (B1 to B8) and
  ten missing cases.
- **Pass 2 (2026-12-11).** The owner's rulings on the review's Q1 to Q5 recorded as rows R5, V1, V3, V5, I3 and X1.
  Blockers: B1 in I3 and Phase 2 (full command line, systemd, default paths, ports, the Windows side, `--self-test`);
  B2 in V1 and V4 (exit 3 only at symbol level, never `-json`, output and exit cross-checked); B3 in V2 (v1.11.0,
  verified newest; scratch `GOBIN` locally); B4 in R2 and R7 (`st_ino`, `st_mtime_ns`; same-bytes plants); B5 in R5
  (assertions (b) and (c); the true scope of row E in X4); B6 in X3 (the 0042 MADR's Amendment A1; the 0042 PLAN's
  pointer corrected; Phase 4 steps 2 and 3 withdrawn); B7 in C6 (`contents: read`, `persist-credentials: false`, no
  `GH_TOKEN`); B8 in H5 (out of scope), R3 (listing-only model), I4 (proxy sink) and I5 (discovery ports). Missing
  cases: 1 in E4 and I2; 2 in H2; 3 in R4b (E5 corrected: four fast-tier providers take no endpoint); 4 in R6, R9 and
  W1; 5 in C2; 6 in H4; 7 in C7; 8 in P1 and P2 (`no-escape-win32`, `env-win32`); 9 in X2; 10 in K1 (open). New from
  the review's facts: V6 (open; E10's probes) and C8 (the workflow contract check). Every `Ubuntu-24.04` reference is
  now `Ubuntu-26.04`.
- **Pass 3 (2026-12-11).** The delta review of pass 2 found it ready except V6 and K1; the owner ruled both the same day
  and they are recorded as decided rows: V6 ("Keep symbols, drop -s (Recommended)": the `Makefile` drops `-s`; the scan
  gets a `go tool nm` guard with `no-symbol-table` and `nm-error`; a real stripped red run; the delta review's probe
  evidence in E10) and K1 ("Fix it in 0045 (Recommended)": `BUILD_KIND=release` on both CI build branches, a static
  `build-kind-release` check with two plants, honestly stated as unobservable on an asset; the first update from v1.6.0
  still needs `--force`, said in S1's release-notes line). The two comments the change makes false (`Makefile:27`,
  `version.go:14-17`) are in the file table and Phase 5 step 3. Minors: M1 (R5's assertion (c) named as seen red in R5
  and Phase 3 step 3), M2 (a live control per Windows-side query, Phase 2 step 1, and I3), M3 (Phase 1 step 3's plant
  list completed), M4 (the stale "Not verified" bullet replaced by the fact). No row is open.
- **Pass 4 (2026-12-11, during the build).** After D6, the owner ruled "CI on throwaway branches (Recommended)". The
  MADR's E8 is corrected and I3 decided anew; P1, P2, C7, S1 and the Confirmation follow (the MADR's pass-4
  amendment). Here: Prerequisites, the Scope table (the probe dropped; `plant_branch.py` and its test added; the index
  and README rows of D8), Phase 2 withdrawn after step 1, Phase 3 and Phase 7 rewritten for the CI route, Phase 8 step
  3 amended, the Completion Criteria updated; D7 and D8 below. No row is open.

## Execution record

The owner, 2026-12-11, on the MADR and this PLAN (43 decided rows, 0 open): "Approve; build it (Recommended)". The
MADR is `accepted` and this PLAN `in-progress` from that date. Built by a delegated agent; every run's log is in the
session's scratch space under the `w7-mt-` prefix (not committed). The owner's uncommitted work (an unstaged 0035 MADR
edit, unstaged `docs/README.md` rows, untracked 0043, 0044 and 0046) was never modified, staged or reverted.

### Phase 0, pass 1 (2026-12-11): re-ground

1. `git log -1 --format=%h` printed `2508239`; `python3 scripts/check_records.py --next` printed `0047`, exit 0. The
   owner's files were as the Grounding Reference lists, plus the untracked
   `0046-MADR-build-cssa-into-fleet-as-the-telemetry-and-logging-engine.md`; none was touched.
2. HEAD is the commit every citation was read at, and `git diff --stat HEAD -- . ':!docs'` printed nothing (exit 0), so
   no cited line outside `docs/` has moved. Re-read for the build: `config.go:97-182`, `:186-289`, `:293-369`,
   `:373-514`, `:518-579`, `:642-672`, `:729-753`; `init.go:26-58`; `pterm_prompter.go` whole; `main.go` around the
   `pool init failed` line; `pool.go:120-140`; `restart_notice.go:1-25`; `init_helpers.go:17-20`; `serve.go:30-60`;
   `config/config.go:172-215`; `reset.go:28`, `:113` (backups are `{base}.{UTC second}.{seq}.bak`); `common.py`
   whole; `plant.py` whole; `ci.yml` whole; `Makefile:1-80`. Every cited line held. Two of the MADR's facts did not;
   see deviations D1 and D3 below. Neither changes a decided outcome.
3. go-llmprovider-sdk v1.35.0 (module cache, read only):
   - Ollama: `GET <base>/api/version` is the endpoint check (`catalog/discovery.go:1061-1086`); `GET <base>/api/tags`
     is the listing, `{"models": [{"name", "digest", "capabilities", "modified_at"}]}` (`:996-1035`); `POST
     <base>/api/show` reads one model (`catalog/listing_metadata.go:373-391`). A base URL may carry a path, so the stub
     serves each case under its own prefix.
   - Together: `EnvVar` `TOGETHER_API_KEY` (`llmprovider/provider.go:121`), default endpoint
     `https://api.together.ai/v1` (`providers/together/together.go:123`); `GET <base>/models` with `Authorization:
     Bearer <key>`, answered with a bare JSON array whose `"type": "chat"` entries are listed (`discovery.go:1313-1350`).
   - Hugging Face: `HF_TOKEN`, `https://router.huggingface.co/v1`, `GET <base>/models` with `{"data": [...]}`; its
     listing needs no key (`discovery.go:1195-1205`), so it would say nothing of the key. **R5's provider is
     Together**: its listing needs the key, so the stub sees whether the environment key arrived.
   - Claude: `ANTHROPIC_API_KEY`; no `SupportsBaseURL`, no `AuthMethods`; its listing host is
     `https://api.anthropic.com` (`discovery.go:46`), so R4b's expected sink record is `CONNECT api.anthropic.com:443`.
   - Proxy: every SDK request the wizard makes goes through `transport.DefaultClient`, whose transport sets `Proxy:
     http.ProxyFromEnvironment` (`llmprovider/internal/transport/transport.go:107-108`); I4's premise holds.
   - None of Together, Hugging Face, Claude or Ollama has `AuthMethods`, so no sign-in menu appears: the key path is
     `resolveAPIKey` (`wizard/configure.go:979-1021`), which asks `Use <VAR> from the environment (<masked>)?` first.
   - The model question is `Search models: ...` (text), then a select titled `Choose a <label> model (...)` whose first
     row is the strongest match (`wizard/model_select.go:49-130`); a Fast tier then asks `Search fallback models
     (blank for recommended)` only while another model remains (`:246-299`).
4. pterm v0.12.83 and atomicgo.dev/keyboard v0.2.9 (module cache, read only). A select filters by default: rune keys
   append to the filter, the options are fuzzy-ranked and the first is rendered `> <option>`, Enter selects
   (`interactive_select_printer.go:158-260`, `:272-315`); its header is `<title> [type to search]: <filter>`. A confirm
   takes `y` or `n` (`interactive_confirm_printer.go:132-145`). A text input renders `<prompt>: <input>`, pre-filled
   with its default; Delete (`ESC [ 3 ~`) before typing clears it, Enter submits (`interactive_textinput_printer.go:98-
   184`). A multiselect confirms with Tab (`interactive_multiselect_printer.go:28-29`). The keyboard reads `/dev/tty` in
   raw mode; one read is one key, several runes in one read are one rune key, and a control byte read together with
   runes is not parsed (`input.go:166-235`), so H2 writes each control key on its own, 0.15 s apart, and sends nothing
   before the prompt has rendered and the terminal is in raw mode. Key bytes: Enter `\r`, Delete `\x1b[3~`, Tab `\t`.
5. `Makefile:40`, `:46`, `:50`, `:54` each hold `-s -w`; `ci.yml:123-181` builds only on a tag, with `make build-all
   VERSION="$TAG"` at `:136` and no `BUILD_KIND`.

Exit: no blocker; every cited line held or is corrected in D1 and D3; steps 3 and 4 recorded.

### Phase 1, pass 1 (2026-12-11): the probe and the harness core, tests first

1. Tests written first: `test_host_probe.py` (probe-cmdline, probe-systemd, probe-paths, probe-ports, probe-windows,
   the exit codes), `test_pty_session.py` (H2's nine), `test_provider_stub.py` (H3's three), `test_egress_sink.py`
   (sink-records), `test_ci_smokes.py` (env-allowlist, env-win32, the extra-variable refusal, no-escape on the host and
   win32, fixture-loopback-only, discover-ports, case-list-per-os, smoke5-not-listed, listed-not-run, the output form,
   exit 2, python-floor, smoke1, version). Red: `python3 -m unittest discover -s scripts/magictools_smoke/tests`, exit 1,
   `Ran 17 tests`, `FAILED (errors=5)`, each new module an `ImportError` (`cannot import name 'ci_smokes'`, `No module
   named 'magictools_smoke.egress_sink'`, and so on).
2. Written: `host_probe.py`, `pty_session.py`, `provider_stub.py`, `egress_sink.py`, the three fixtures, and
   `ci_smokes.py` (its core, and the cases of Phase 3 with it, since the registry names them); in `common.py`,
   `Testbed.environment` now calls `child_environment`, the allowlist builder, and `run_in_pty` is removed. First green
   run: the nine `pty-*` tests failed with `the child's output ended` and an empty transcript: the child opened the
   terminal by name after this process had closed its copy, and macOS ends the master's output when no descriptor of
   the terminal is open. Fixed by handing the child the descriptor (`pass_fds`). Then exit 0, `Ran 55 tests`, `OK`
   (this macOS machine; no binary of this module ran: the children are Python scripts the tests write).
3. Plants, each on a scratch copy of `scripts/` with one anchor replaced and only its test run: **40/40 caught**.
   What each failure looked like, in order: the probe reading `comm` (`AssertionError: 0 != 1 : []`); ignoring a systemd
   unit, a present default path, 48099, 48098, a planted `tasklist`, `schtasks` or `netstat` line (each `0 != 1`); a
   `Test-Path` True accepted (`ProbeError` on the unexpected answer); a failed control trusted (`ProbeError not
   raised`); no window size (`transcript tail: 'size=0x0'`); no escape stripping (the CSI-laden prompt never matched);
   no cursor (`'step two' not found in 'step one\nQ:'`); keys sent early (`timed out after 10s waiting for
   "answer='y'"`); arrow selection (`selected: <none>` never became `3. Ollama (local)`); no drain (output ended at
   the first 64 KiB); EIO only (`the reader did not end on empty`); SIGTERM only (`60.01 not less than 5.0`); no bound
   (`expect() did not return within its bound`); the stub dropping the key record (`401 != 200`), serving a static
   model (`['llama3.2'] != ['smoke-stub-smoke4']`), answering the wrong listing path (`404 != 200`); the sink recording
   nothing (`[] != ['CONNECT api.anthropic.com:443', ...]`); the environment from `os.environ` (`'SMOKE_LEAK_API_KEY'
   unexpectedly found`); the real `HOME` (I1; `('HOME', '/home/real')`); the proxy variables unset (I4; `KeyError:
   'HTTPS_PROXY'`); a real value accepted as a case variable (`SmokeError not raised`); `APPDATA` left real; `no-escape`
   checking the wrong path, or seeing nothing (`[] != [...]`); a fixture with a public host (`['https://api.together.ai/v1']
   != []`); the discovery check skipping 11434 (`Tuples differ`); a case dropped from the Linux list; a listed case not
   run tolerated; `smoke5` added to the Linux list; the floor accepting 3.11 (`unexpectedly None`); a FAIL exiting 0
   (`0 != 1`); a cannot-run exiting 1 (`1 != 2`); smoke1's copy dropping comments (R1; `config.yaml differs from its
   rendered fixture`); the version comparison dropped (C4; `CaseFailure not raised`).

Exit: no blocker; every P2 test passes on this macOS machine; every P2 plant caught.

### Phase 2, pass 1 (2026-12-11): the hosts; stopped on a hit

1. The Windows side. The first live control, `run-on-host --need windows -- env MSYS_NO_PATHCONV=1 tasklist /fo csv`,
   failed as M2 foresaw: the Git Bash layer rewrote `/fo` into a path (`ERROR: Invalid argument/option - '<Git
   install dir>/fo'`), so the controls did their job. The queries then ran from a Python wrapper on the Windows side
   that spawns each from an argument list (deviation D5), and the seven outputs were saved on this macOS machine. The
   live controls answered: `Test-Path $env:APPDATA` printed `True`; `tasklist /fo csv` listed `explorer.exe`;
   `schtasks /query /fo csv` listed tasks (554 lines); `netstat -ano -p tcp` listed 56 listeners. Then `python3
   scripts/magictools_smoke/host_probe.py --windows-outputs <dir>` exited **1** with four hits:
   - a running process `mcp-server-magictools.exe` (`tasklist /v`);
   - the scheduled task `\mcp-server-magictools`, `Running`, whose action is the installed
     `mcp-server-magictools.exe serve --service-env MCP_SERVICE_MODE=true --service-env MCP_ENDPOINT_IDE_PORT=
     localhost:48080` (`schtasks /query /v`, two trigger rows);
   - `%APPDATA%\mcp-server-magictools` present (`Test-Path`: `True`).
   Nothing listens on 48099 or 48098 there.

   **The Windows laptop runs a live MagicTools service.** I3 chose its WSL distribution on the premise that neither
   it nor its host runs one (E8 names only this macOS machine and the Linux machine). Under I3 the hit stops the build
   before any binary runs in the distribution, and goes to the owner; I3's fallback is the plants in CI on a branch
   the owner pushes. Step 2 (`--self-test` and the probe in `Ubuntu-26.04`) and step 3 were not run, and Phase 3 did
   not start. No binary of this module was built or run anywhere in this pass.

Exit: blocker. Stopped and handed to the coordinator, 2026-12-11.

### Phase 1, pass 2 (2026-12-11): re-verified after D7

A second delegated builder re-ran the harness's tests at the previous builder's state: `python3 -m unittest discover
-s scripts/magictools_smoke/tests`, exit 0, `Ran 55 tests`, `OK`. After the probe left the change (D7): `Ran 41
tests`, `OK`; after Phase 6 step 1 deleted `tests/test_deploy.py`: `Ran 39 tests`, `OK`. `ci_smokes.py`'s docstring
now says it runs on GitHub's hosted runners only. No binary of this module ran.

### Phase 3, pass 1 (2026-12-11): the CI route prepared; stopped at step 4

1. The cases were built in Phase 1 (pass 2 above).
2. `scripts/plants/0045-smokes.json`: the previous builder's ten Go-source cases (anchors read against the tree) and
   R5's workflow case. `python3 scripts/plant_branch.py scripts/plants/0045-smokes.json --check`: exit 0, eleven `ok
   anchor` lines.
3. `plant_branch_test.py` before the helper existed: exit 1, 11 of 11 `FAIL` (`can't open file`). With the helper:
   first run exit 1, 7 of 11, because the test counted the clone's own `main` branch; the test now reads only
   `refs/heads/throwaway/`; then exit 0, 11 of 11. Plants on scratch copies through `plant.py`: **12/12 caught**:
   `--check` counting no anchor (`FAIL check-mode: exit 0, want 1`), a failed plant still making a branch, missing
   and repeated anchor (`FAIL anchor-missing-goes-on`, `FAIL anchor-repeated`), no commit on the branch (`FAIL
   one-branch-per-case: exit 1, want 0`), the origin left at the local path (`FAIL origin-is-source-origin`), the
   source repository written (`FAIL source-untouched`), the push line missing a branch, the run stopping at the
   first failure (`'ok branch throwaway/test-02-smoke-b' not in output`), a non-empty work directory accepted, `--case`
   ignored, `-m` instead of the hook's message (`the commit message is 'plant', want the hook's`), the green branch not
   made. (One plant anchor of mine first occurred twice; rewritten and run alone: caught.)
4. The local `go`-job check, through `run-heavy` (one queued run, `w7b-mt-p3-gojob.log`): the unplanted copy's
   `go test ./...` exit 0 (38 s); then **5 of 11 plants keep the `go` job green** (R3, R4b, R6 vector, R6 pool, R5).
   Six do not:
   - R2 (`smoke2`): `go test` exit 1, `--- FAIL: TestExitWithoutSavingWritesNothing` (`configure_session_test.go:270:
     mtime = ..., want 2020-01-01 ...`);
   - R4 (`smoke4`): `--- FAIL: TestLiteralCredentialPersistsKey` (`configure_credential_session_test.go:138:
     vendor_auth_path still on disk`);
   - R6 clear (`smoke6-wizard`): `--- FAIL: TestSaveAndExitCommitsOnce` and `TestCancelledPromptKeepsDraft`
     (`configure_session_test.go:196`, `:241`: `saved config still names claude`);
   - R7 (`smoke7`): golangci-lint exit 1 for all three targets, `init.go:52:6: Error return value of os.WriteFile is not
     checked (errcheck)` (`check-blank: true`);
   - R8 (`smoke8`): lint, `writeResetBackup`, `writeExclusiveOwnerFile`, `resetClock` unused, `backupResetTargets - dir
     is unused (unparam)`;
   - R9 (`smoke9`): lint, `noteRestartRequired` and its four helpers unused.
   Under step 4 each of the six would turn the `go` job red so that its smoke never runs: stopped, D11. For the three
   lint-only failures, lint-clean forms of the same faults were written in scratch (R7: the rewrite returns its write
   error; R8: the backup is written, then removed; R9: the notice call kept behind a condition that never holds, the
   hot-reload line logged) and passed the same check (`w7b-mt-p3-gojob-lintfix.log`: gofmt, vet, `go test ./...`,
   lint on three targets, each exit 0; 3/3). They are not in the tree's plant file until the owner rules D11.
5. Not started: the owner's pushes.

Exit: blocker (D11). The plant file is not staged.

### Phase 3, pass 2 (2026-12-12): D11 resolved, the plant file final

The owner, 2026-12-11, on D11: "Unit tests count, R2 redesigned (Recommended)". Done as ruled:

1. R2's plant redesigned onto a path no Go unit test pins: the exit branch (`config.go`, `case 6`) writes the same bytes
   to `<config>.plant`, renames it over the configuration (a new inode), and restores the original mtime with
   `os.Chtimes`. `TestExitWithoutSavingWritesNothing` checks bytes and mtime only, so it stays green; `smoke2`'s inode
   check (`ci_smokes.py:271`) is what fails.
2. R4 and R6's clear: no smoke plant. Dated decided notes (2026-12-12, the owner's ruling above) in their MADR rows: the
   red-first evidence is the Go unit tests that already catch the same fault, seen failing at the previous pass
   (`w7b-mt-p3-failnames.log`, `w7b-mt-p3-gojob.log`): R4, `TestLiteralCredentialPersistsKey` (`configure_credential_session_test.go:138: vendor_auth_path still on disk`); R6's clear, `TestSaveAndExitCommitsOnce` and `TestCancelledPromptKeepsDraft` (`configure_session_test.go:196`, `:241`: `saved config still names claude`). Their two throwaway branches
   (`-03-smoke4`, `-05-smoke6-wizard` of the old numbering) are dropped from the push list; `smoke4` and `smoke6-wizard`
   stay in the case lists and run on every branch, green.
3. R7, R8 and R9 replaced by the lint-clean forms of the same faults (R7: the rewrite returns its write error; R8: the
   backup is written, then removed; R9: the notice call kept behind a condition that never holds, the hot-reload line
   logged).
4. `scripts/plants/0045-smokes.json` is nine cases (R2, R3, R4b, R6 vector, R6 pool, R7, R8, R9, R5), numbered 01 to 09
   in that order. `python3 scripts/plant_branch.py scripts/plants/0045-smokes.json --check`: exit 0, nine `ok anchor`;
   `python3 scripts/plant_branch_test.py`: exit 0.
5. The local `go`-job check through `run-heavy` (`w7c-mt-gojob.log`, exit 0, 148 s) over the new R2 and the R7 form:
   `gofmt -l` empty, `go vet ./...`, `CGO_ENABLED=0 go test ./...`, golangci-lint for linux, windows and darwin, each exit
   0; `2/2 plants keep the go job green`. R8 and R9's lint-clean forms passed the same check at the previous pass
   (`w7b-mt-p3-gojob-lintfix.log`, 3/3). No built binary ran.

Exit: no blocker for Phase 3; the owner's pushes remain (Phase 8 step 3).

### Phase 4, pass 1 (2026-12-11): the asset scan

1. govulncheck v1.11.0 installed into a scratch `GOBIN` (`go install golang.org/x/vuln/cmd/govulncheck@v1.11.0`);
   `govulncheck -version` printed `Scanner: govulncheck@v1.11.0`, `Go: go1.27.5`.
2. Red first: `asset_vulncheck_test.py` alone in a scratch copy of `scripts/`, before the script existed: exit 1,
   18 of 18 cases `FAIL` (`can't open file '.../asset_vulncheck.py'`).
3. The previous builder's drafts of `asset_vulncheck.py` and its test were read whole and brought in, with
   `asset_vulncheck_allow.json` (`[]`). First run: exit 1, 16 ok and 2 FAIL, a fault in the draft test, not the script
   (D9): `no-json-or-format` (`6 scans, want 3`) and `no-symbol-table` (`an asset without a symbol table was
   scanned`), both reading the stub's argv log as if its first field were the program's first argument. Fixed in the
   test; then exit 0, 18 of 18 `ok`. A second fixture fix followed from Phase 5's `go_pin_check.py` (D10). Plants,
   each on a scratch copy through `python3 scripts/plant.py` with a command case per plant: **14/14 caught**: a
   symbol finding ignored (`FAIL unlisted`), an informational finding failing (`FAIL informational: exit 1, want
   0`), an expired entry honoured (`FAIL expired: exit 0, want 1`), an entry without a 0045-MADR row honoured
   (`FAIL allow-no-row`), `-json` passed (`FAIL no-json-or-format: argv holds a format flag`), an exit-0 symbol
   advisory ignored (`FAIL exit0-symbol`), exit 3 with no advisory accepted (`FAIL exit3-no-advisory`), an error exit
   ignored (`FAIL error-exit`), a missing asset tolerated (`FAIL missing-asset`), an asset executed (`FAIL
   never-executed: an asset was executed`), a stripped asset accepted (`FAIL no-symbol-table`), an `nm` error
   ignored (`FAIL nm-error`), a malformed ID accepted (`FAIL allow-bad-id`), an entry without `expires` accepted
   (`FAIL allow-no-expiry`).
4. Real runs on this macOS machine, assets built with `go build -o` into scratch directories and only read:
   - red 1: `95927a7` (`git archive`) built for linux/amd64 by the module-cache go1.27.4 with `-trimpath -tags netgo
     -ldflags "-extldflags '-static' -w ..."` (`go version`: `go1.27.4`), beside HEAD's darwin and windows assets:
     exit 1, `FAIL asset-vulncheck: mcp-server-magictools-linux-amd64 GO-2026-7037 GO-2026-7038 GO-2026-7039
     GO-2026-7049 GO-2026-7051 GO-2026-7052`, the other two `ok`;
   - red 2: HEAD's linux asset with `-s -w` under go1.27.5 (33,398,944 bytes): exit 1, `FAIL asset-vulncheck:
     mcp-server-magictools-linux-amd64 no symbol table`, not scanned;
   - green: HEAD's three assets with `-trimpath -w` under go1.27.5 (linux 36,747,070, darwin 34,897,938, windows
     37,694,464 bytes; `go version`: `go1.27.5` each): exit 0, `ok symbol-table` and `ok asset-vulncheck` for each,
     and no informational advisory.

Exit: no blocker; every case passes, every plant caught, the three real runs as stated.

### Phase 5, pass 1 (2026-12-11): the workflow

1. Red first: `python3 scripts/ci_contract_check.py` against HEAD's `ci.yml`: exit 1, seven of ten cases `FAIL`
   (`release-read-only`, `smoke-no-secrets`, `release-needs-smoke`, `vulncheck-pinned`, `setup-python-pinned`,
   `rehearsal-version-output`, `build-kind-release`); the other three hold at HEAD already and are seen failing on
   their plants below. `ci_contract_check_test.py` against HEAD's `ci.yml`: exit 1.
2. The previous builder's edited `ci.yml` was read whole against C1 to C8, V1, V2, H4 and K1 and brought in (`git diff
   --stat`: 71 insertions, 37 deletions). `ci_contract_check_test.py`: exit 0, `ok unplanted` and all 13 plants seen
   failing, among them `BUILD_KIND=release dropped from the tag branch` (`FAIL build-kind-release: make build-all
   without BUILD_KIND=release: ['make build-all VERSION="$TAG"']`) and `... from the rehearsal branch` (`...
   ['make build-all VERSION=v0.0.0']`). `ci_contract_check.py`: exit 0.
3. `Makefile:40`, `:46`, `:50`, `:54` lost `-s` and nothing else; the comment at `Makefile:27` and the comment at
   `version.go:14-17` reworded (comment text only); `gofmt -l cmd/mcp-server-magictools/version.go` printed nothing.
4. `actionlint .github/workflows/ci.yml`: exit 0. `python3 scripts/go_pin_check.py`: first exit 1, `FAIL
   stray-version: scripts/asset_vulncheck_test.py:43 names Go 1.27.4` (D10); after the fixture fix exit 0, every
   case `ok`, `ci-go-source` among them. `python3 scripts/go_pin_check_test.py`: exit 0.
5. Both `make build-all` lines carry `BUILD_KIND=release` (`ci.yml`, the build step's two branches).

Exit: no blocker; every C8 case seen failing on its plant; the contract check, `actionlint` and `go_pin_check.py` exit 0.

### Phase 6, pass 1 (2026-12-11): documents and retired tooling

1. Deleted `deploy.py`, `mt.py`, `MANUAL.md`, `run_smokes.py`, `record_result.py`, `tests/test_deploy.py`; the
   harness's tests exit 0 (`Ran 39 tests`). `git grep` of the deleted names outside `docs/decisions/` and
   `docs/reports/`: only the guide section, which step 2 rewrote; then none.
2. Rewrote the guide's section to "Configuration smokes in CI" (its old anchor kept), `docs/architecture.md:34`, and
   `platform-installation.md`'s pre-install paragraph (CI checks both before publishing). Reworded the two index rows
   of D8.
3. Appended the dated amendment to WP10 of the 0001 PLAN, the dated note to the 0001 MADR's Amendments, an
   Amendments section to the 0041 MADR, and the pointer note to the 0002 PLAN.
4. `python3 scripts/check_records.py --check-all` and `npx --yes markdownlint-cli2@0.23.2` on a scratch copy of the
   tree: exit 0 each (`Summary: 0 issues in 0 files`, 114 files).

### Build pass 2 (2026-12-12): the code review's findings

1. **I4:** the egress sink is now asserted in `run_cases`' `after` hook for every case (`make_after`,
   `ci_smokes.py`): empty, except `smoke4-no-endpoint` (`CONNECT api.anthropic.com:443` only, `EXPECTED_EGRESS`).
   The `tier_case` assertion is dropped (the hook holds it). Tests: `sink-after-every-case` (all 16 registered cases,
   clean and leaked) and a P2 plant, a case whose code sends a request through the sink (`outbound-request-from-a-case`):
   the run prints `FAIL no-escape: after leaky: ...example.invalid...`, exit 1. Red first against the staged
   `ci_smokes.py`: 3 of 19 tests errored (`no attribute 'make_after'`, which the staged `after()` had no form of). Plant
   on a scratch copy (the sink comparison turned off): both sink tests FAIL.
2. **X1/I2:** `secret_env_value` (read `~/.config/secrets/env`) and the stale "owner-run" docstring are deleted from
   `common.py`; `grep` over the tree finds no reference.
3. **H1/V1:** `run_cases` and `asset_vulncheck.py`'s asset loop catch any `Exception` per case or asset and print
   `FAIL <case>: <type>: <message>`, and go on, exit 1. Tests: `any-exception-is-a-fail` (a `TimeoutExpired` and a
   `ValueError` case, then an ok case) and `scan-timeout` in `asset_vulncheck_test.py`. Red first against the staged
   scripts: `any-exception-is-a-fail` errored; `scan-timeout` FAIL `the run ended on TimeoutExpired`.
4. **R5:** smoke5's "unset" half uses `wait_log` (bounded by `NOTICE_TIMEOUT`) in place of a fixed 2 s sleep.
5. **Open question (the vendor_cli fixture), answered by reading, no binary run:** go-llmprovider-sdk v1.35.0 (the
   version `go.mod:17` requires). `Existing`'s kind matters only to `existingMethod` (`wizard/auth.go:143-160`), reached
   only through the method menu (`auth.go:216-222`); Together, Ollama and Claude list no `AuthMethods`
   (`providers/together/descriptor.go:12-24`; `grep` finds `AuthMethods:` only in grok, kilo, openai), so `signIn` takes
   `resolveAPIKey` directly (`auth.go:184-195`) and no method question is asked. `keepExistingKey`
   (`configure.go:1013-1017`, 1027-1037) asks "Keep the existing key" only for the same provider and after the
   environment question: smoke5 answers the environment confirm first (`configure.go:993-1009`, returns on yes);
   smoke3-fast, smoke4 and smoke4-no-endpoint pick a different provider, so `Existing` is ignored. No extra question;
   fixture and dialogue unchanged.
6. Checks (this macOS machine): harness unit tests (32 tests, OK), `asset_vulncheck_test.py`, `ci_contract_check_test.py`
   and `ci_contract_check.py`, `plant_branch_test.py`, `plant_branch.py --check`, `go_pin_check.py`: exit 0 each;
   `actionlint`: exit 0.

### Deviations

- **D1 (2026-12-11, Phase 0): E5's and I5's "Discover: true asks 127.0.0.1 on ports ..." is not so.** The local-server
  probe, `chatcompat.Discover`, runs only under `Options.LocalServers` (`wizard/configure.go:423-428`,
  `wizard/local_servers.go:26`), which this module does not set (`config.go:657-671`); `Discover: true` turns on the
  live listing (`wizard/configure.go:1161`). I5's check is built as decided, with its port list pinned by its test; it
  now guards only against a stray server on those ports, such as an Ollama on 11434, the default endpoint the wizard
  pre-fills. No decided outcome changes; the MADR carries a dated note.
- **D2 (2026-12-11, Phase 1): I3's self-test plant is a link, not a copy of `sleep`.** In `Ubuntu-26.04`,
  `/usr/bin/sleep` is a link to uutils' multi-call binary (`/usr/lib/cargo/bin/coreutils/sleep`, 115 links), which
  dispatches on its name: a copy named `mcp-server-magictools` ran as another tool (`mcp-server-magictools: cannot
  access '1': No such file or directory`, exit 2; `w7-mt-wsl-sleep.log`). The self-test instead starts a symbolic link
  named `mcp-server-magictools` to the probe's own interpreter, sleeping: the same 21-character name, the same
  truncated `comm`, which the self-test reads and prints. What I3 pins is unchanged.
- **D3 (2026-12-11, Phase 0): two outcomes read precisely.** R3: the Embedding flow lists nothing (`config.go:373-514`
  offers a static menu and Other), so the listing-only model applies to the Fast and Thinking sessions; the Embedding
  session types `smoke-stub-<case>` through Other and asserts the stub's endpoint check (`/api/version`) instead. R4b:
  the writer stores an empty `api_url` (`config.go:218-220`), so "absent" is asserted as no non-empty `api_url`.
- **D4 (2026-12-11, Phase 1): `discover-ports` listens on a free port passed in.** Port 11434 is in use on this macOS
  machine, which would have skipped the test; the test now pins the seven ports' value (11434 first) and finds a
  listener on a free port given to the check.
- **D5 (2026-12-11, Phase 2): the Windows-side queries run from a Python wrapper.** Through `run-on-host --need
  windows` a command lands in Git Bash, which rewrites a leading `/` argument into a path even with
  `MSYS_NO_PATHCONV=1` (the tasklist control's failure above). The wrapper (session scratch, not committed) runs the
  same four queries and three controls from argument lists with the Windows Python and prints their outputs as JSON,
  which a second scratch script splits into the files `host_probe.py --windows-outputs` reads. `Test-Path` of
  `%APPDATA%\mcp-server-magictools` is written `Test-Path (Join-Path $env:APPDATA 'mcp-server-magictools')`. Every
  live control answered, so the outputs are trusted.
- **D6 (2026-12-11, Phase 2): the build is stopped on the Windows laptop's live service** (Phase 2 above). Open, for
  the owner: E8 and I3 must be amended for the fact, and the route for Phase 3's red and green runs chosen. (Closed by
  D7.)
- **D7 (2026-12-11, after Phase 2): the owner's ruling, "CI on throwaway branches (Recommended)".** Found: the Windows
  laptop runs a live service (D6), and a separate diagnosis found WSL `Ubuntu-26.04` unstable (intermittent compiler
  panics, killed processes, timeouts). Decided by the owner: Phase 3's plants and green run move to GitHub CI on
  throwaway branches the owner pushes; no agent runs a built binary of this module on any of the owner's machines.
  Recorded: the MADR's E8 amendment and I3 decided anew (pass 4); Phase 2 withdrawn after step 1; Phase 3 and Phase 7
  rewritten; Phase 8 step 3 amended. Files added to the scope: `scripts/plant_branch.py` and
  `scripts/plant_branch_test.py`, and R5's case in `scripts/plants/0045-smokes.json`. Files removed from it:
  `scripts/magictools_smoke/host_probe.py` and `tests/test_host_probe.py`, which gate nothing under the new I3; they
  were moved out of the tree into the session's scratch space (kept, not deleted), so the 55 Phase 1 tests become the
  harness's tests without the probe's.
- **D8 (2026-12-11, Phase 6): two index rows the change makes false.** `README.md:75` and `docs/README.md:123` point
  readers to "the owner-operated configuration smoke testbed", which X1 deletes; both are reworded to the CI smokes
  (the link target keeps its anchor). The 0045 index rows staged with pass 3 said `proposed`; they now say `accepted`
  and `in-progress`. `docs/README.md` is staged hunk-only, the owner's rows untouched.
- **D9 (2026-12-11, Phase 4): the drafted `asset_vulncheck_test.py` was wrong in two cases.** Its stub logs
  `[kind, *argv]`, and `no-json-or-format` and `no-symbol-table` filtered on `c[0] != "tool"`, so the first counted the
  `nm` calls as scans and the second could never see a scan. Both now select `c[0] == "govulncheck"`; each is seen
  failing on its plant (`-json` passed; a stripped asset accepted). The script was not changed.
- **D10 (2026-12-11, Phase 5): `go_pin_check.py`'s `stray-version` refused the new test's fixture,** which named
  `net/http@go1.27.4` and `go1.27.5` in a fake advisory. The fixture now names a module (`example.com/vulnerable`,
  v1.0.0 fixed in v1.0.1); the pin check was not loosened.
- **D11 (2026-12-11, Phase 3 step 4; resolved 2026-12-12, see the end of this entry): six of eleven plants would turn the `go` job red, so
  their smoke would never run in CI.** Evidence in Phase 3 pass 1, step 4. Pre-existing: the unit tests that catch R2,
  R4 and R6's clear exist at HEAD; the lint failures are the drafted plants' own. The CI route needs the `go` job
  green on a plant branch, because `smoke` downloads that job's assets. R7, R8 and R9 have lint-clean forms of the
  same faults, checked green. R2, R4 and R6's clear are already caught by the Go suite, which stops the smoke from
  being seen red on them. Resolutions put to the owner: (1) on those three branches only, the plant also sets
  `continue-on-error: true` on the `go` job's `Test` step, so the run shows the unit test red as an annotation and the
  smoke `FAIL`; the committed workflow is unchanged, but this disables a gate on a throwaway branch; (2) redesign the
  three plants to break the outcome on a path the unit tests do not pin (R2: rewrite, then restore the mtime, which
  the unit test misses and `smoke2`'s inode check catches; no such path found yet for R4 or R6's clear); (3) count the
  three unit tests as those outcomes' red-first evidence and drop the three smoke plants, leaving `smoke2`, `smoke4`
  and `smoke6-wizard` never seen failing on a planted fault, against the red-first rule.
  **Resolved 2026-12-12.** The owner, 2026-12-11: "Unit tests count, R2 redesigned (Recommended)" (resolution 2 for R2, resolution 3 for R4 and R6's clear). R2's plant: same bytes and mtime, new inode (`smoke2`'s inode check catches it; the unit test does not). R4 and R6's clear: no smoke plant; their red-first evidence is the unit tests that catch the same fault (R4: `TestLiteralCredentialPersistsKey`; R6's clear: `TestSaveAndExitCommitsOnce` and `TestCancelledPromptKeepsDraft`), recorded in their MADR rows. R7, R8 and R9 take the lint-clean forms. Phase 3 pass 2 holds the evidence. This is the deviation's resolution; nothing in the PLAN's other phases changed.
