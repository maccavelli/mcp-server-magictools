---
status: in-progress
date: 2026-12-21
associated-madr: "0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md"
---

# Implement: the nine configure smokes and a release-asset vulnerability scan in CI

Associated MADR: [0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)
(option A). Row ids (R1 to R9 with R4b, W1, V1 to V6, H1 to H5, I1 to I5, C1 to C8, K1, P1, P2, X1 to X4, S1, RB1) and
evidence ids (E1 to E11) are that record's. V6 and K1 were ruled by the owner on 2026-12-11 and are decided rows. Nothing
here runs until the MADR is `accepted` and the owner says `proceed` or `do phase N`.

Pass 5 (2026-12-13, proposed) adds the MADR's rows O1, O2, T1 to T3, G1 to G4, P1b, L1 to L23, CL1, F1 and F2 and
evidence E12 to E15, and Phases 9 to 14 below. Its record pass 2 (2026-12-13) adds the owner's rulings on L21, L22 and
L23, rows L20a to L20l and evidence E16 and E17; L20 is open again (the MADR's "Owner rulings (pass 5 review)"). The MADR
is `proposed`; Phases 9 to 14 wait for its acceptance, a missing-case review of the pass-5 rows, and the owner's
`proceed` or `do phase N`, and Phase 13 also for its three dependencies (MADR L20a). L20 and L20k were ruled later
the same day. Phases 0 to 8 are history as executed. Its record pass 3 (2026-12-13), the third record pass of one
amendment and so a record failure, adds the MADR's third pass-5 table (O3 to O5, W2, L25, L11a, L10a, L12a, L10b, P1c,
P1d, L9a, L13a, L3a, L24, L15a, L20m, L20n, L2a, CL2, RT1) and evidence E18 to E20: Phases 9 to 14 wait first for
dotfiles 0047's `run-on-host --no-wsl` (O3), and the Windows gate run for a magictools pipe-name record (O4).

Pass 6 (2026-12-15, accepted) adds the MADR's rows CC1 to CC20 and evidence E21 to E25, and Phase 15: the workflow
contract reads every step's and job's `continue-on-error:`, `if:` and `shell:`, and pins `make race` and the three-GOOS
Lint step. It is independent of Phases 12 to 14 (CC16).

## Goal

- A `smoke` job on Linux, macOS and Windows runs the nine smokes against the release assets on every push, pull request
  and tag (R1 to R9, R4b, C1, C2, W1); `smoke-native` is folded into it (C4); smoke 5 is built and seen red, and waits
  for record 0002's row E to join the case lists (R5, X4). (Amended 2026-12-13, pass 5, proposed: on a tag push only,
  T1, T2; before a push the smokes pass in the local gate on the three owner machines, G1 to G4. Record pass 2: in the
  gate, a live-provider family tests a real Ollama wherever one runs, L20c to L20l, and the deterministic family reaches
  only the stub, L20b, by the mechanism L20's ruling chooses.)
- The `release` job scans every asset with `govulncheck -mode=binary` v1.11.0 and refuses a symbol-level finding not on
  an unexpired, owner-ruled allowlist entry (V1 to V6).
- `release` and `installer-check` run on every push as a rehearsal with a read-only token; `publish` stays tag-only (C3,
  C6); a committed contract check holds the workflow to that (C8).
- Record 0041's tooling is deleted; records 0001, 0002, 0041 and 0042 get dated notes or amendments (X1 to X4).
- No tag, release, install or restart; no built binary of this module run on any of the owner's machines (MADR I3 as
  decided anew on 2026-12-11). (Amended 2026-12-13, pass 5, proposed: from Phase 12 on, a built binary runs on those
  machines only inside the local gate, which stops and restarts the live service through its own service manager,
  O2, L1 to L19, after `CLAUDE.md` carries CL1, Phase 11, L23.)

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
  pushes (Phase 3). (Amended 2026-12-13, pass 5, proposed: in Phases 12 to 14 also the local gate, on this macOS
  machine, the Linux machine (never WSL) and the Windows laptop natively, by G2's routes and nothing else, and only
  after Phase 11 has landed CL1 in `CLAUDE.md`, L23.)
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
- **Entry gate of Phases 9 to 14 (MADR O3, 2026-12-13, record pass 3).** No pass-5 phase starts until dotfiles
  `0047-MADR-local-container-sandboxes-for-dev-host-test-runs.md`'s row R1 is built and committed in the dotfiles
  repository and the installed `run-on-host --help` names `--no-wsl` (both read only). Not met: nothing of pass 5
  runs, Phase 10 included, and the coordinator reports the gate's state; this is not a deviation. (**2026-12-13, record pass 4: met.** Dotfiles 0047 Phase 1, row R1 included, was committed as `5d915df`, and the installed `run-on-host --help` names `--no-wsl`.)
- **The Windows gate run (MADR O4, W2).** Phase 12 step 3 and Phase 14's Windows run wait for the magictools record
  that makes the IPC pipe name overridable by environment to be built and committed (Phase 12 step 3a).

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
| `.github/workflows/ci.yml` (pass 5) | `smoke` gets T1's `if:`; `release`, `installer-check` and `publish` get T2's `if:` lines, exactly as the MADR's block; nothing else | T1, T2 |
| `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` (pass 5) | cases `smoke-tag-only` and `release-tag-needs-smoke`; `installer-needs-release` and `publish-needs-release` extended to the result checks; their plants | T1 to T3 |
| `scripts/smoke_gate.py`, `scripts/smoke_gate_test.py` (pass 5) | new: the local gate (`--keep`, `--plants`, `--recover`, `--service-binary`, `--live-endpoint`) and its tests over fakes | G1, G4, L1 to L16, L20i, P1b |
| `scripts/magictools_smoke/ci_smokes.py`, `scripts/magictools_smoke/tests/test_ci_smokes.py` (pass 5) | `--live-snapshot`; `test_exit_cannot_run` captures its line; the live-provider family (`--live-endpoint`, `--live-timeout`, detection, `skip`, the four `live-*` cases); `blocked` for deterministic wizard cases in local mode; `redirect-holds` (active from Phase 13); `auth-file-in-case`; the harness or fixture fixes F1 classes as such | L4, L7, L18, L20b to L20l, F1, F2 |
| `scripts/magictools_smoke/tests/` (pass 5) | a fake Ollama (`/api/version`, `/api/tags`, `/api/show`, `/v1/models`, the generate path; it records every request) and a fake `serve` for the live family's P2 cases | L20c to L20l |
| `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` (pass 5, record pass 2) | case `smoke-no-live` and its plant | L20c |
| `scripts/plants/0045-smokes.json` (pass 5, record pass 2) | L20d's Go-source plant (`live-config`); the redirect's plant in Phase 13 | L20b, L20d, P1b |
| Phase 13's files (pass 5, record pass 2; amended after L20's and L20k's rulings) | `ci_smokes.py`, `provider_stub.py`, `tests/test_ci_smokes.py`, `scripts/plants/0045-smokes.json`; `go.mod`, `go.sum` and `cmd/mcp-server-magictools/config.go` change in the separate magictools record, not here | L20, L20a, L20b, L20i, L20k |
| `scripts/magictools_smoke/fixtures/config.yaml` (pass 5) | only if F1 classes a failure as a fixture defect | F1 |
| `Makefile` (pass 5) | a `smoke-gate` target running `python3 scripts/smoke_gate.py`, listed in `help` | G1 |
| `scripts/plant_branch.py`, `scripts/plant_branch_test.py` (pass 5) | deleted, with their references outside the records | P1b |
| `scripts/plants/0045-smokes.json` (pass 5) | R5's workflow case removed (R5 runs as `--only smoke5`); the Go-source cases unchanged | P1b |
| `CLAUDE.md` (pass 5) | "A built binary beside the live service" as CL1, L21's rule in it, landed in Phase 11 (L23); L22's commit written in by Phase 14 | CL1, L21, L22, L23 |
| `docs/guides/testing-and-process-safety.md` (pass 5) | the CI smokes section says tag pushes only and gains the local gate (how to run it on each host, exit 3's recovery) | T1, G1 to G3, L10 |
| `scripts/smoke_gate.py`, `scripts/smoke_gate_test.py` (pass 5, record pass 3) | the detached restorer (`--restore <run id>`, armed before any stop; POSIX new session, Windows intermediate with breakaway), the restore lock, the result file and state directory, `--clear-marker`, `stale-marker`; L9a's classification with L2a's ports, L13a, L3a's auth-file candidates, L24's environment, L15a's evidence blocks; `--plants` with the baseline and the rendered plant file | L25, L11a, L10a, L12a, L10b, L9a, L13a, L3a, L24, L15a, L2a, P1c, P1d |
| `scripts/magictools_smoke/ci_smokes.py`, `tests/test_ci_smokes.py` (pass 5, record pass 3) | the Windows per-run pipe variable, the binary byte check and the bound-pipe assertion (Phase 12 step 3a, after the pipe-name record); `socket-in-case`; `live-call`'s `model` form, the thinking-model choice and skip, `timeout_seconds` under the call bound; `live-config`'s own claims | W2, L20m, L20n |
| `scripts/plants/0045-smokes.json` (pass 5, record pass 3) | every command gains `--live-snapshot`, `{live_snapshot}` | P1d |
| `Makefile` (pass 5, record pass 3) | `smoke-gate` passes `$(GATE_ARGS)` | L15a |

`.gitignore:22` already ignores `__pycache__/`, so no ignore rule is added.

Pass 5 changes no Go source: a failure F1 classes as a product defect goes to a record of its own, numbered by
`python3 scripts/check_records.py --next`, and is not fixed here. Turning on discovery, the SDK pickup and the
test-mode endpoint are the separate magictools record's (MADR L20, L20a); Phase 13 changes only the harness.

Out of scope: any Go source other than that one comment (row E is record 0002's build, under its own amended PLAN; discovery and the test-mode endpoint are the separate magictools record's); `go.mod`; the reusable publish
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

(Amended 2026-12-13, pass 5: step 3's plant branches were cancelled before a result (MADR E12) and, under T1, a branch
push runs no `smoke`; their evidence moves to Phase 12 (P1b). Step 4's push ran as CI run 49147661029 and failed six
smoke cases on Linux and macOS (D12). Step 5 waits for Phase 14.)

### Phase 9 (pass 5, Phase 0): re-ground (read-only)

Nothing in this phase runs a binary of this module, stops a service or writes the tree. Entry gate (MADR O3): dotfiles
0047's `run-on-host --no-wsl` has landed (Prerequisites).

1. `git log -1 --format=%h` is `26f2a04` or later; `python3 scripts/check_records.py --next` prints the next number. The
   owner's uncommitted files, if any, are listed and never touched.
2. Re-read every line the pass-5 rows cite (E12 to E17; T1 to T3, G1 to G4, P1b, L1 to L23 with L20a to L20l, CL1,
   F1, F2). A moved line
   is re-cited in the execution record; a changed meaning stops the phase.
3. T2's premise, from GitHub's documentation on `needs` and job conditions: a skipped job skips every job that needs
   it, directly or not, unless that job's `if:` uses a status function. A different rule stops the phase and amends
   T2.
4. G2's pin: `run-on-host --help`, read only, names `--no-wsl`. Absent: stop and prompt (WSL is out by the owner's
   ruling; `--extra`'s side effect is not a pin). (**Amended 2026-12-13, record pass 3, MADR O3: the flag's landing is
   this phase's entry gate, so the step re-grounds against the landed flag instead: in the installed `run-on-host`, the
   parser line of `--no-wsl`, its passthrough to `pick-host`, and its refusal with `--distro`, each with file:line, and
   dotfiles 0047's commit that built it; G2's and CL1's Linux command re-cited against them. (Record pass 4: also re-read E15's and E18's citations against the landed file, as E15's record-pass-4 annotation gives them.) A flag that behaves
   otherwise than dotfiles 0047's row R1 states stops the phase.**)
5. L1 and L14: where each OS's service definition names the installed binary (the unit `installSystemd` writes,
   `cmd/mcp-server-magictools/service.go:288-373`; the plist of `installLaunchdLocked`, `:504-610`; the Windows task's
   registration, record 0026), and whether `service stop` keeps the manager from restarting the service (record 0012;
   `service_stop_darwin_test.go`; the task's triggers and settings). Record per OS.
6. L16: Badger's directory lock in the module cache, per OS, and whether it can be probed without writing; whether an
   MCP client configuration the installer writes starts an instance of this module on its own (read the installer's
   template, not a live client).
7. L18: every pid and lock path a built binary uses, with file:line, each derived from `--config` or `--db`; one derived
   from the real home stops the phase.
8. Each host, read only, with the platform's own tools and never the installed binary: whether the service is
   installed and running (`systemctl --user is-active`; `launchctl print`; a `schtasks /query` through D5's wrapper),
   which ports listen among 48080, 48081, 48098, 48099 and I5's seven (L7, L20), and Python 3.12 or later and go1.27.5
   on the path. Where one of the seven answers, `GET /api/version` and `GET /api/tags` on it, read-only, with Python's
   `urllib` (L20c, L20j): whether it is an Ollama, which models it lists, and whether `/api/tags` carries `capabilities`
   and `size` or `POST /api/show` is needed (L20g, L20l). No other request to a live server. Outputs saved to the
   session's scratch space.
9. L20a: in go-llmprovider-sdk, `0102-MADR-configurable-local-server-discovery.md`'s status, whether it is released and
   at which version (`v1.36.0` expected), and its option names read in the module cache at that version (read only);
   and whether the separate magictools record of MADR L20a is written and built. Recorded; nothing here waits on them
   except Phase 13.
10. E17 and L18: `internal/ipc/ipc.go:28-39` and `cmd/mcp-server-magictools/main.go:548-620` still place the auth file
    from the environment and publish the LLM token there; I2's allowlist still drops `XDG_RUNTIME_DIR`.
11. Record pass 3 (E18 to E20): `run-heavy`'s group stop and grace (`run-heavy:133`, `:475-513`, `:1236-1240`) as the
    installed copy has them; `service status`'s output format and the fields L9a reads (`service_status.go:76-98`,
    `service_task_update.go:237-247`); the Windows task's triggers and `enableBeforeStart` (`service_task_definition.go:101-103`,
    `service_task.go:273-287`); the 90 s action bound (`service_lifecycle.go:164-168`); the LLM port's resolution
    (`internal/config/config.go:109-144`); the IPC endpoints and the auth-file candidates (`ipc_windows.go:13-20`,
    `ipc_unix.go:13-15`, `ipc.go:28-39`); the pool's single attempt, `model` form and bounds (`pool.go:104`, `:163-165`,
    `:215`, `:252`, `:315`, `:561-566`); `plant.py:129-149`. A changed meaning stops the phase.
12. The pipe-name record of MADR O4: written or not, its number and status, and its variable's name; when written, a
    dated amendment of this pair fills in `PIPE_NAME_VAR` (W2). *(2026-12-14: filled in. 0049 was accepted, so `PIPE_NAME_VAR = "MCP_MAGIC_TOOLS_PIPE_NAME"` and the case auth file `<per-run name>_auth.json` (MADR W2 as amended). Phase 12 step 3a still waits for 0049's build.)* Recorded; only Phase 12 step 3a waits on it.

Exit: no blocker; every cited line held or re-cited; steps 3 to 12 recorded in the execution record.

### Phase 10 (pass 5): smoke on tag pushes only (this macOS machine; no binary run)

1. Tests first: `scripts/ci_contract_check_test.py` gains T1's and T2's cases and plants (`smoke`'s `if:` removed;
   widened to every push event; `release`'s `if:` admitting a skipped `smoke` on a tag; `smoke` dropped from `needs`;
   `installer-check` or `publish` with `!cancelled()` and no result check). Run against today's `ci.yml`: the new cases
   FAIL.
2. Edit `ci.yml`: the four `if:` lines exactly as the MADR's block; nothing else.
3. `ci_contract_check.py` until its tests pass; it exits 0 on the edited file; each plant FAILs on a planted copy in a
   temporary directory. Record what each failure looked like.
4. `actionlint .github/workflows/ci.yml` exit 0; `python3 scripts/go_pin_check.py` exit 0.
5. Read the edited `ci.yml` whole against T1, T2 and C1 to C8.
6. Stage by path; the owner commits and pushes (by L22's ruling this push precedes the gate). Read the push's run read
   only: `smoke` skipped, `release` and `installer-check` green, `publish` skipped.

Exit: no blocker; every T1 and T2 plant caught; the contract check and `actionlint` exit 0; the push's run as stated.

### Phase 11 (pass 5): the local gate, tests first (this macOS machine; fakes only)

No real service is stopped and no binary of this module runs in this phase: every test drives a fake service
controller, a fake `ci_smokes.py`, a fake Ollama, a fake `serve` and a temporary "live" tree. Nothing here depends on
L20's open mechanism. (**Amended 2026-12-13, record pass 3, MADR RT1: L20 is decided; nothing here depends on its
mechanism, which Phase 13 builds.**)

1. Tests first: `scripts/smoke_gate_test.py` (G4's three cases; L1 to L16's cases as the MADR names them; L20i's
   `live-endpoint-loopback-only`), and in `tests/test_ci_smokes.py` `no-escape-local`, `no-escape-ci-unchanged`, F2's
   captured line, `auth-file-in-case` (L18), `redirect-holds` (L20b, written now and wired to run from Phase 13),
   `blocked-not-ok` and `blocked-local-only` (L20f), and the live family's `live-detect`, `live-skip-not-ok`,
   `live-not-in-ci`, `live-windows-skip` (L20c), its four cases' assertions (L20d), `live-uses-case-paths` (L20e),
   `live-no-models` (L20g), `live-slow` (L20h), `live-nondefault` (L20i), `live-other-server` (L20j),
   `live-requests-allowlist` and `live-smallest-model` (L20l); in `ci_contract_check_test.py` `smoke-no-live` (L20c).
   Record pass 3 adds, in `scripts/smoke_gate_test.py`: `restorer-armed-first`, `restorer-not-armed`,
   `restorer-breakaway-refused`, `restorer-acts-on-eof`, `state-dir-outside` (L25); `term-then-kill-10s`,
   `restore-after-gate-killed` (L11a, POSIX); `restore-fails`, `restore-verify-fails` (L10a); `restore-race`,
   `gate-waits-for-restorer` (L12a); `restore-owner-first`, `stale-marker`, `recover-starts`, `clear-marker-leaves`
   (L10b); `plant-needs-green-baseline`, `plant-baseline-green`, `plant-baseline-blocked` (P1c); `plants-rendered`,
   `plants-placeholder-missing`, `plants-unknown-placeholder` (P1d); `stopped-but-listening` (L9a); `enabled-not-running`,
   `disabled-not-running` (L13a); `auth-file-hashed`, `auth-file-absent` (L3a); `service-env-inherited`,
   `restorer-env-inherited`, `linux-no-xdg-runtime` (L24); `keep-prints-evidence`, `keep-excludes-auth` (L15a);
   `llm-port-from-config`, `llm-port-default`, `llm-port-malformed` (L2a); and in `tests/test_ci_smokes.py`:
   `socket-in-case` (W2), `live-model-field`, `live-thinking-model`, `live-bound-order` (L20m), `live-config-own-claims`
   (L20n). (D13, 2026-12-13: also `live-no-fallback` (L20m) in `tests/test_ci_smokes.py` and `state-file-in-case` (L18) in `scripts/smoke_gate_test.py`, each seen failing on its plant.) (Owner ruling 2026-12-13, "pull the checker fix into phase 11", MADR T3 as amended: in `scripts/ci_contract_check_test.py`, the plants `smoke-if-plain-continuation` and `publish-if-plain-continuation` and the harness case `checker-timeout`, each FAIL against Phase 10's checker; then `ci_contract_check.py` folds plain-scalar continuation lines and the harness catches a timeout, until they pass.) W2's Windows pipe cases are Phase 12 step 3a's. Run: each FAILs (the gate, the flags and the family do not
   exist).
2. Write `scripts/smoke_gate.py` (`--keep`, `--plants`, `--recover`, `--service-binary`, `--live-endpoint`),
   `--live-snapshot`, `--live-endpoint`, `--live-timeout`, `blocked` and the live family in `ci_smokes.py`, the
   `smoke-no-live` case in `ci_contract_check.py`, and the `smoke-gate` Make target, until the tests pass. (Record pass
   3: also `--restore <run id>`, `--clear-marker`, the restore lock, the result file and the state directory (L25 to
   L10b), L9a's classification, L2a's ports, L3a, L24, L15a's evidence blocks and `GATE_ARGS`, the baseline and the
   rendered plant file (P1c, P1d), and in `ci_smokes.py` L20m and L20n.)
3. Plant each case on a scratch copy of its module, one plant per row as the MADR's check column names it: each test
   FAILs. Record what each failure looked like.
4. Delete `scripts/plant_branch.py` and its test; remove R5's workflow case from `scripts/plants/0045-smokes.json` and add
   L20d's Go-source plant (`live-config`: the Fast save writes the previous model); `git grep plant_branch` outside
   `docs/decisions/` and `docs/reports/`: none (P1b). The new plant's anchor occurs once at the tree, and the plant
   applied to a scratch copy passes what the `go` job runs (`gofmt -l`, `go vet ./...`, `CGO_ENABLED=0 go test ./...`,
   golangci-lint for the three targets; heavy, through `run-heavy`), as Phase 3 step 4. (Record pass 3, P1d: every
   command of the plant file gains `--live-snapshot`, `{live_snapshot}`; `scripts/plant.py` is not changed.)
5. Land CL1 in `CLAUDE.md` (L23), with "not yet started" for L22's commit, as amended by CL2 (no instruction for an
   agent to run `service start`); read `CLAUDE.md` back whole; `AGENTS.md` still resolves to it. Rewrite the guide's CI smokes section (tag pushes only, the gate per host, the live family and
   its skips, `blocked` until L20's redirect, exit 3's recovery).
6. Gates: `python3 -m unittest discover -s scripts/magictools_smoke/tests`, `python3 scripts/smoke_gate_test.py`,
   `python3 scripts/ci_contract_check_test.py`, `python3 scripts/ci_contract_check.py`, `actionlint
   .github/workflows/ci.yml`, `make check-records`, `make markdownlint`: exit 0 each; `git status --porcelain` lists no
   `__pycache__`. Stage by path; the owner commits. No local run starts before this commit (L23).

Exit: no blocker; every G, L and L20 case passes; every plant caught; `CLAUDE.md` carries CL1.

### Phase 12 (pass 5): first local runs, and the six classified (the three hosts; the gate only)

Prerequisites: Phase 11's exit met and its commit made, so `CLAUDE.md` carries CL1 (L23). L20's ruling is not needed
here. Each run is heavy and one at a time per host; the session runs no two gates at once on any host and depends on
no magictools MCP tool during a run (L17).

1. This macOS machine: `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- python3 scripts/smoke_gate.py
   --keep`. With its Ollama on 11434 (Phase 9 step 8), expect exit 1: every deterministic wizard case `blocked` (L20f);
   the non-wizard cases as in E12 (`ok`); the live family `ok live-discover`, `ok live-models`, `ok live-config`, `ok
   live-call`, or a `skip` with L20g's reason; `ok live-state`, `ok service-restored`. Any `FAIL live-state`, `FAIL
   service-came-back` or exit 3 stops the plan: deviation, owner first. A live-family `FAIL` is a finding, reported
   with its step and reply, not retried blind.
2. The Linux machine: `run-on-host --need linux --no-wsl -- make smoke-gate`. With no server on a discovery port,
   expect the six `FAIL` lines of E12 with their reasons and the live family skipped; with one, as step 1. The service
   restored either way. (**Amended 2026-12-13, record pass 3, MADR L15a: the command is `run-on-host --need linux
   --no-wsl -- make smoke-gate GATE_ARGS=--keep`, and its output, with each failed case's evidence block, is saved to
   the session's scratch; step 4 classifies from those blocks.**)
3. The Windows laptop: `run-on-host --need windows -- python scripts/smoke_gate.py`. Expect exit 0 on W1's list (as
   Smoke (windows) in E12), the live family `skip` (no `pty`), and the service restored. (**Amended 2026-12-13, record
   pass 3: only after step 3a.**)

   **Step 3a** (record pass 3, MADR O4, W2, L11a), before step 3's run. Prerequisite: the magictools pipe-name record is built and committed, and this
   pair names its variable (Phase 9 step 12). This macOS machine, fakes only: tests first in `tests/test_ci_smokes.py`,
   `pipe-name-per-run`, `pipe-name-distinct`, `pipe-override-absent`, `pipe-bound-per-run`, each FAIL; then W2 in
   `ci_smokes.py` until they pass; each seen failing on its plant on a scratch copy; Phase 11 step 6's gates; stage by
   path; the owner commits. Then on the laptop, fakes only and no binary of this module: `run-on-host --need windows --
   python scripts/smoke_gate_test.py` and `python -m unittest discover -s scripts/magictools_smoke/tests`, exit 0 each,
   which run the Windows-only cases (`break-then-taskkill`, `restorer-breakaway-refused`, the pipe cases) natively;
   `break-then-taskkill` is seen failing on its plant there. A refused breakaway on the laptop's session is a
   deviation, owner first. Only then step 3.
4. Classify each of the six from the kept case directories of whichever of steps 1 and 2 ran the wizard cases (the
   rendered fixture, the file after, the transcript) into a table in the execution record: case, class (product,
   harness or fixture), the evidence, and whether the MADR's candidate cause held. A case that did not reproduce is
   reported, not fixed. If both hosts reported them `blocked`, F1 waits for Phase 13 and this step says so.
5. A product defect: stop that case's work and draft its own MADR and PLAN pair (next number), status `proposed`;
   nothing of it is built here. A harness or fixture defect: its P2 test first, seen failing, then the fix; a dated
   deviation entry names the files.
6. P1b, the plants that need no redirect: `smoke_gate.py --plants scripts/plants/0045-smokes.json` on each host whose
   case list holds a plant's case and does not block it; L20d's `live-config` plant where a live Ollama answers; every
   plant run CAUGHT; `--only smoke5` red as R5 states where it is not blocked. Plants on blocked cases wait for Phase 14.
   (**Amended 2026-12-13, record pass 3, MADR P1c, P1d: the gate renders the plant file with its manifest and runs the
   unplanted baseline first; a plant counts CAUGHT only where its case printed `ok` in that host's baseline, and is
   `not-judged` otherwise. So the plants of cases still red after step 5 (a product defect's cases, and any case not yet
   fixed) and of blocked cases wait for Phase 14; this step records which were judged and which were not, per host.**)

Exit: no blocker; the six reproduced and classed with evidence where the wizard cases ran; every harness fix tested red
first; every product defect has a `proposed` record; the live family's result recorded per host; every P1b plant run
caught. The gate is not yet green on a host with blocked cases; that is Phase 14's exit. (Record pass 3: "every P1b
plant run caught" means every plant judged under P1c caught; the not-judged ones are listed for Phase 14. Every gate run
left a `result-<run id>.json` with `restored` or no marker, L25.)

### Phase 13 (pass 5): the harness on L20's redirect (waits for its three dependencies)

Prerequisites (MADR L20a): go-llmprovider-sdk `0102-MADR-configurable-local-server-discovery.md` is accepted and
released as `v1.36.0`; the separate magictools record (not yet written) is built and committed, with this module on
`v1.36.0`, wizard discovery on, the endpoints passed through, the supported providers declared (L20k) and the
test-mode provider endpoint supplied through the existing configuration path. This phase changes no Go source and no
`go.mod`: those are that record's. The exact names of that record's flag or setting are filled in here, by a dated
amendment, when it is written; nothing else in the steps waits on them.

1. Re-ground (read only): `go.mod` requires go-llmprovider-sdk `v1.36.0`; in the module cache at `v1.36.0`, the
   discovery-endpoints option, the supported-providers field, the unsupported marking (greyed out, not selectable, a
   reason) and the provider probe that names an Ollama on any port `ollama`; in this module, where configure takes the
   discovery endpoints and the test-mode endpoint. A behaviour that differs from L20 or L20k stops the phase
   (deviation, owner first).
2. Tests first, in `tests/test_ci_smokes.py`, against fake children: every deterministic wizard case passes the stub as
   the only discovery endpoint and the stub's URL as the test-mode endpoint (L20b); `redirect-holds` runs in each of
   them; `blocked-ends` (a listener on 11434, local mode: the cases run, none `blocked`); `live-nondefault` updated
   (the endpoint passed as a discovery endpoint, the entry recognised as `ollama` selected, `api_url` the non-default
   endpoint; L20i); `discover-unsupported-marked` (L20k). Run: the new and changed cases FAIL.
3. Change `ci_smokes.py` until they pass: the deterministic family's two arguments; L20f's `blocked` path removed from
   local mode; the live family on a non-default port through discovery. The stub (H3) also answers discovery's
   `GET /v1/models` and records it; a second stub serves `discover-unsupported-marked`.
4. Plants, each on a scratch copy: the redirect dropped from the harness (every deterministic wizard case FAIL on
   `redirect-holds` or on a missing stub listing), `blocked` kept (`blocked-ends` FAIL), the non-default endpoint typed
   rather than discovered (`live-nondefault` FAIL), the unsupported reason not checked (`discover-unsupported-marked`
   FAIL). Add the redirect's Go-source plant to `scripts/plants/0045-smokes.json`: the magictools record's pass-through
   of the discovery endpoints dropped, which turns every deterministic wizard case red; its anchor occurs once, and it
   passes the `go` job's checks on a scratch copy through `run-heavy`, as Phase 3 step 4.
5. Gates as Phase 11 step 6, plus the plant file's anchors; stage by path; the owner commits.

Exit: no blocker; L20b, L20i and L20k's cases pass and each is seen failing on its plant; no case can be `blocked` any
more.

### Phase 14 (pass 5): the gate green on three hosts, and the requirement started

1. The gate on the three hosts at one clean HEAD by G2's routes, after the harness fixes and any product record built
   under its own approval: exit 0 each, no case blocked, the live state unchanged and the service restored on each,
   the live family `ok` where a live Ollama answers and `skip` with its reason elsewhere (G2, G4, L20c).
2. P1b, the remaining plants: the plants of the cases Phase 12 found blocked and the redirect's plant, each CAUGHT on
   each host whose case list holds its case; `--only smoke5` red as R5 states on macOS and Linux. (Record pass 3, P1c:
   also every plant Phase 12 left `not-judged`, now that step 1 has its case green; none may remain `not-judged`.)
3. L22: write that HEAD's commit into CL1 in place of "not yet started"; read `CLAUDE.md` back whole; `make
   check-records` and `make markdownlint` exit 0. Stage by path; the owner commits.

Exit: no blocker; the three gate runs exit 0 at one HEAD; every P1b plant caught; CL1 names the commit.

### Phase 15 (pass 6, 2026-12-15; approved): the contract reads step and job attributes, and pins race and lint

Rows CC1 to CC20 of the MADR's pass-6 table, evidence E21 to E25. No row is open. Prerequisites: pass 6 `accepted`, this phase
approved and the owner's `do phase 15`. It does not wait for Phases 12 to 14 and they do not wait for it (CC16). No
built binary of this module runs, no service is touched, and no local smoke gate runs in this phase. Stage by path;
never commit, push or tag.

**Files.** `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py`, `scripts/plants/0045-ci-contract.json`
(new), this PLAN's execution record. Not `ci.yml` (CC13).

1. **Re-ground (read only).** At HEAD, re-read `ci_contract_check.py` `:106-121`, `:150-166`, `:323-366`, `:420-443`,
   `:491-510` and `CASES` (E21); `ci.yml` `:120-127`, `:156-160`, `:237-325`, `:330-370`, `:374-424`, `:480-536` (E23);
   `Makefile:67-85` (E24); `scripts/plants/0048-fleet-move.json:113-118` (CC11's three anchors). Re-run E22's six
   planted copies and E25's four layout plants (M1 to M4) in a scratch directory against the checker at HEAD, and
   `actionlint` over the four: each exit 0 with no `FAIL` line (E25 is recorded as observed by the review, so this is
   its first run here). A line that
   differs from the MADR stops the phase: deviation, owner first.
2. **Tests first.** In `ci_contract_check_test.py`: every workflow plant CC1 to CC9 and CC17 to CC20 name, as one `PLANTS` entry each
   (plant name, case, anchor, replacement), and the equivalents of CC1, CC9, CC17 and CC20 as `EQUIVALENTS`; `REQUIRED_CASES` gains
   `no-continue-on-error`, `step-if-pinned`, `job-if-pinned`, `step-shell-pinned`, `defaults-pinned`,
   `race-make-race`, `lint-three-goos` and `layout`. Run against the unchanged checker: every new plant prints
   `FAIL <plant>: exit …, no FAIL <case> line` (its case does not exist yet; E22 expects exit 0 for its six), and every
   new `case-present` line FAILs. Record the lines.
3. **The checker.** Add the eight cases until the tests pass:
   - a step-attribute reader: a step key eight spaces in or on the step's first line after its dash, the key's quotes dropped,
     the value folded over more-indented continuation lines (CC1, CC3, CC5);
   - a job-attribute reader for `continue-on-error:` and `if:` four spaces in, `if:` through the existing `if_value()`
     (CC2, CC4);
   - the allowlists of CC3 and CC5 as constants of (job, step name, value), each required to match exactly one step;
   - `defaults-pinned` over the workflow's top level and each job, `go-native`'s matrix rows, and the rule that its
     `matrix:` holds no key but `include` (CC6);
   - `race-make-race` and `lint-three-goos`, the latter a `LINT_BODY` constant compared through `run_block()` (CC7,
     CC8);
   - `layout` (CC9 and CC17 to CC20), which reads `run:` block bodies as opaque: the list-item indents and flow
     mappings and anchors of CC9; each job's first key line and job keys at four spaces (CC17); each step line as
     six spaces, a dash, one space and a key, and no lone dash (CC18); no quoted key at job or step level (CC19); each matrix
     item a one-line `{ … }` (CC20).
   - `LINT_BODY` is the third place a golangci-lint bump must change, beside `ci.yml` and the `Makefile` hint (CC8's
     maintenance cost); the docstring says so.

   The docstring lists the new cases with their rows. The three anchors of CC11 keep occurring exactly once (a read).
   Then `python3 scripts/ci_contract_check_test.py` exit 0 (every plant, equivalent, `case-present` and the timeout
   case `ok`); `python3 scripts/ci_contract_check.py` exit 0 on the tree, 30 cases `ok`.
4. **Checker plants.** Write `scripts/plants/0045-ci-contract.json` with one case per checker plant CC1 to CC9 and CC17 to CC20 name,
   each an anchor in `ci_contract_check.py` that occurs once, its weakened replacement, the command
   `["{python}", "scripts/ci_contract_check_test.py"]` and as `test` the name of the workflow plant that must then
   print `FAIL` (CC12). Run `~/.agents/skills/available-dev-hosts/scripts/run-heavy -- python3 scripts/plant.py
   scripts/plants/0045-ci-contract.json`: exit 0, every case CAUGHT. Record what each printed.
5. **0048's plants still apply (CC11).** In a scratch clone of the staged tree whose `fleet/` is replaced by the tag's
   (`git archive fleet/v0.2.0 fleet`, extracted; the copy-diff plants of that file judge against the tag's copy, as
   0048's Phase 5 decides), `run-heavy -- env FLEET_COPY_SOURCE=<extraction of git -C <go-mcp-lib> archive
   ce43c6728f33e2293aef3927bf221a194060f0b0 fleet> python3 scripts/plant.py scripts/plants/0048-fleet-move.json --repo
   <clone>`: exit 0, every case CAUGHT, the 0048 contract plants among them.
6. **Other hosts and gates.** `run-on-host --need linux --no-wsl -- python3 scripts/ci_contract_check_test.py` and
   `run-on-host --need windows -- python scripts/ci_contract_check_test.py`: exit 0 each (Python only; no Go). No
   suite-level `go test`, `make race` or fuzz run: no Go file changes. Then `actionlint .github/workflows/ci.yml`,
   `python3 scripts/check_records.py --check-all`, `npx --yes markdownlint-cli2@0.23.2 --no-globs <this PLAN>`: exit 0
   each; `git status --porcelain` lists only the four files and no `__pycache__`. Stage by path; the owner commits. The
   push follows `CLAUDE.md` as it reads then; on that push's CI run, the "Workflow contract" step prints the eight new
   cases `ok` (CC14), read only.

| Row | Case (step 3) | Workflow plants (step 2) | Checker plant (step 4) |
| :--- | :--- | :--- | :--- |
| CC1 | `no-continue-on-error` | fleet test, root Vet, Race, first key of Lint, `${{ true }}`, quoted key; equivalent `false` | step-level read skipped |
| CC2 | `no-continue-on-error` | `race` job, `go-native` job expression | job-level read skipped |
| CC3 | `step-if-pinned` | fleet test `false`, Vet `false`, Race `${{ false }}`, first key of Lint, pwsh harness `Linux`, continuation `&& false` | name-only allowlist; no fold |
| CC4 | `job-if-pinned` | `race` `false`, `go-native` pull request, new job `extra` | `go` read only |
| CC5 | `step-shell-pinned` | Vet `true {0}`, fleet test `pwsh`, Smokes `sh` | job-only allowlist |
| CC6 | `defaults-pinned` | top-level defaults, Windows row `pwsh`, `installer-check` defaults, `working-directory` added, second matrix key `shell: [pwsh]` | matrix rows not read; `matrix:` key check skipped |
| CC7 | `race-make-race` | step removed, `make test`, `\|\| true`, renamed, a second "Race" | substring compare |
| CC8 | `lint-three-goos` | Windows line deleted, darwin line deleted, `\|\| true`, `set -euo pipefail` removed, `GOOS=linux`, `@latest` | subset compare |
| CC9 | `layout` | flow-mapping step, four-space steps, anchor and alias; equivalent: the base | indent test skipped |
| CC17 | `layout` | `race` keys at six spaces with job-level `continue-on-error: true` and compact `steps:` (M1); equivalent: the base | first-key indent test skipped |
| CC18 | `layout` | a step with three spaces after its dash (`name: Vet`) and `continue-on-error: true` at ten; a lone dash (M2) | one-space test skipped; lone-dash test skipped |
| CC19 | `layout` | `"if": false` on `race`; `'shell': pwsh` on a step (M3); CC1's quoted-key plant still prints its own FAIL | quoted-key test skipped |
| CC20 | `layout` | a block-form `go-native` Windows row with `shell: pwsh` (M4); equivalent: the one-line rows | one-line test skipped |
| CC10 | the T cases | the T1 to T3 plants still FAIL; `REQUIRED_CASES` `ok` | covered by CC3 to CC4's |
| CC11 | the `fleet-*` cases | `FLEET_PLANTS` still FAIL; 0048's plant file CAUGHT (step 5) | the three anchors read once |
| CC12 | — | — | the new plant file CAUGHT |
| CC13, CC14 | the checker on the tree | exit 0; `ci.yml` and the "Workflow contract" step absent from the diff | none (no check) |
| CC16 | — | the diff names only the phase's files | none (no check) |

CC15 is out of scope and has no test; its four items go to the execution record as follow-ups when this phase closes.

Exit: no blocker; every row CC1 to CC14 and CC16 to CC20 checked as the table says; every new workflow plant seen to FAIL its
case, and every checker plant CAUGHT; the checker exit 0 on the unchanged `ci.yml`.

### Phase 16 (pass 7, 2026-12-21; approved): the v1.7.0 tag run's defects

Rows O6, F1a, P7, H2f, R4c, W3, W4, DW1, WF1, RC1, DV1 and PT1 of the MADR's pass-7 table, evidence E26 to E31; none is
open (DV1 and PT1 ruled 2026-12-21, the PLAN's execution record). The owner's ruling, 2026-12-21: "Fix smokes, re-cut as v1.7.1 (Recommended)" (O6). No binary of this module runs
on an owner machine in steps 1 to 6, and no step stops or touches a live service.

**Files.** `scripts/magictools_smoke/ci_smokes.py`, `scripts/magictools_smoke/tests/test_ci_smokes.py`,
`scripts/magictools_smoke/tests/live_fakes.py`, `scripts/plants/0045-pass7.json` (new), this pair,
`0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md` and its PLAN (new, proposed),
`0052-PLAN-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md` (an execution note, WF1), `docs/README.md` (the rows).

1. **Re-ground (read only).** The tag run's jobs, its failed-job log and the darwin leg's annotations (E26 to E28);
   `internal/config/store.go:57-79` and a scratch round trip of the rendered fixture (E29); pterm v0.12.83 and
   fuzzysearch v1.1.8 (E30); go-llmprovider-sdk v1.35.0 `wizard/configure.go:1180-1225` (E31).
2. **Tests first.** `TagRunFixTests` in `tests/test_ci_smokes.py`: `select-filter-unique`, `no-endpoint-notice`,
   `notice-sdk-pinned`, `no-escape-native-paths`, and `reap-serve-windows` (Windows only). The two dialogues
   become module-level functions, `backplane_steps` and `no_endpoint_steps`, unchanged in content, so a recording
   session can read them. Run on the harness at HEAD: each FAILs (the Windows case on the laptop).
3. **The fixes (H2f, R4c, W3, W4)** until the five pass, and the whole harness suite passes.
4. **Plants.** `scripts/plants/0045-pass7.json`, run by `plant.py` on a POSIX host and on a Windows host, through
   `run-on-host`; every case CAUGHT in the union.
5. **Three hosts, fakes only.** `python -m unittest discover -s scripts/magictools_smoke/tests` on this macOS
   machine, the Linux machine (`run-on-host --need linux --no-wsl`) and a Windows laptop (`run-on-host --need
   windows`): exit 0 each.
6. **P7.** Draft `0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md` and its PLAN, `proposed`;
   nothing of it is built in this phase (Phase 12 step 5).
6a. **PT1's trigger (ruled 2026-12-21).** `ci.yml`'s `smoke` `if:` gains `|| github.event_name == 'workflow_dispatch'`;
   `scripts/ci_contract_check.py` pins it (`smoke-tag-only`) and adds `dispatch-trigger`; tests and plants first in
   `scripts/ci_contract_check_test.py` and `scripts/plants/0045-ci-contract.json`. Red first, then green, plants CAUGHT.
7. **PT1's route, then RC1** (0058 built): the smokes green at one commit by
   PT1's route, the sixteen cases on Linux and macOS and W1's list on Windows; then the owner tags `v1.7.1`.

**PT1, the options put to the owner** (recommended first; the owner chose option 1 on 2026-12-21, "workflow_dispatch
run (Recommended)", without a dispatch input):

1. **A dispatched smoke run before the tag (recommended).** T1 gains a second clause, `smoke` also runs on a
   `workflow_dispatch` whose input asks for it; `smoke-tag-only` pins the new exact `if:`, with plants; `release`'s
   T2 `if:` and `publish` are unchanged, so a dispatch never publishes. The owner dispatches CI on the commit to be
   tagged and tags only after the three legs are green. Cost: T1 and O1's "ONLY on a tag push" relaxed to "on a tag
   push or on request"; three runner jobs per dispatch; a darwin leg can still find no runner (DW1). No owner machine
   runs a built binary.
2. **The gate as recorded (G1), on the three hosts, before the tag.** Cost: each run stops the live service on its host
   (O2), which agents in the current program may not do, so the owner or a stream with that leave runs it; on this
   macOS machine every deterministic wizard case stays `blocked` (L20f) until Phase 13, which waits for
   go-llmprovider-sdk `v1.36.0` and a magictools record not yet written; the Windows gate waits for the pipe-name
   record (Phase 12 step 3a). No green run of the wizard cases is possible here before those land.
3. **The CI-mode harness in a container on the Linux machine (dotfiles 0047's sandbox).** The harness's CI mode needs
   the live paths absent and the smoke ports free, which a rootless container gives without stopping the service.
   Cost: a route this pair has not decided (a new row, and `CLAUDE.md`'s rule on a built binary beside the live
   service amended for a container); Linux only, so macOS and Windows still rely on the tag run.

Exit: no blocker; the five tests seen failing first and passing; every plant CAUGHT; the harness green on three hosts;
0058 proposed. RC1's green smoke runs wait for PT1 and 0058.

## Rollback

Before a commit the owner reverts the named files (the agent does not). After a commit, a revert commit; reverting the
`ci.yml` change makes record 0042's owner steps needed again (MADR RB1, X3). Nothing is tagged, published, installed or
restarted by this plan. (Amended 2026-12-13, pass 5: Phase 12's gate runs stop and restart the live service on each
host through its own service manager; a gate that exits 3 has left it stopped, and the owner restores it with
`mcp-server-magictools service start` and checks `service status` (MADR L10). Reverting Phase 10's `ci.yml` change
puts the smokes back on every push. Record pass 2: reverting Phase 11 also removes CL1 from `CLAUDE.md`, which then
forbids every gate run again; reverting Phase 13 returns the deterministic wizard cases to `blocked` on a host with a
server on a discovery port (the SDK pickup is the separate magictools record's, reverted under that record). The live family changes nothing on a live Ollama that a
revert would need to undo, beyond the model it loaded for its keep-alive. Record pass 3: the restore is the detached
restorer's (MADR L25); a gate that exits 3, or 2 with `stale-marker`, has left the service stopped, and the owner
restores it with `python scripts/smoke_gate.py --recover`, or with `service start` and `service status` and then
`--clear-marker` (MADR L10a, L10b); an agent runs nothing more against the service (CL2). The state directory holds
only the gate's marker, locks, logs and result files, which the owner may delete once no marker is left.)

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
| pass 5: every cited line re-grounded; T2's premise, `--no-wsl`, the service definitions, auto-restart, Badger's lock, the pid paths and each host's state recorded | Phase 9 | proposed |
| pass 5: `smoke` on tag pushes only, the downstream `if:` lines, their contract plants caught; a branch push shows `smoke` skipped and the rehearsal green (T1 to T3) | Phase 10 | proposed |
| pass 5: the gate, `--live-snapshot`, `blocked` and the live family built tests first over fakes, every G, L and L20 plant caught; `plant_branch.py` deleted; `CLAUDE.md` carries CL1 before any local run (G1, G4, L1 to L18, L20b to L20l, P1b, CL1, L21, L23) | Phase 11 | proposed |
| pass 5: first local runs; the six reproduced and classed where the wizard cases run; harness fixes red first; product defects in their own records; the live family's result per host; the unblocked P1b plants caught (F1, F2, L20c to L20f, P1b) | Phase 12 | proposed |
| pass 5: the harness on L20's redirect (`v1.36.0` and the magictools record), seen failing on its plants; unsupported servers marked; nothing `blocked` any more (L20, L20a, L20b, L20i, L20k) | Phase 13 | waits for SDK 0102's `v1.36.0` and the magictools record |
| pass 5: the gate exit 0 on three hosts at one HEAD; every P1b plant caught; CL1 names L22's commit (G2, G4, P1b, L22) | Phase 14 | proposed |
| pass 5, record pass 3: dotfiles 0047's `--no-wsl` landed before Phase 9, and Phase 9 re-grounded against it (O3) | the entry gate; Phase 9 step 4 | gate met (dotfiles `5d915df`, 2026-12-13); Phase 9 step 4 proposed |
| pass 5, record pass 3: the restorer, the restore lock, the stale-marker refusal, the baseline and rendered plants, L9a, L13a, L3a, L24, L15a, L2a, L20m and L20n built tests first over fakes, each plant caught; CL1 as amended by CL2 (L25, L11a, L10a, L12a, L10b, P1c, P1d, CL2, RT1) | Phase 11 | proposed |
| pass 5, record pass 3: the pipe-name record built; W2 tests first, plants caught; the Windows-only cases green on the laptop with `break-then-taskkill` seen failing there; then the Windows gate run (O4, W2, L11a) | Phase 12 step 3a | waits for the pipe-name record |
| pass 5, record pass 3: no plant left `not-judged` (P1c) | Phase 14 step 2 | proposed |
| pass 6: the contract reads `continue-on-error:`, `if:`, `shell:`, `defaults:` and its layout on every step and job, and pins `make race` and the three-GOOS Lint body; every workflow plant FAILs, every checker plant CAUGHT, 0048's plant file still CAUGHT; `ci.yml` unchanged; the four layout bypasses of the review (M1 to M4) FAIL `layout` (CC1 to CC20) | Phase 15 | built (Phase 15, pass 3, 2026-12-15, after the delta review of pass 2; deviation D14); awaiting the delta check and the owner's commit |
| pass 7: the tag run's harness defects fixed tests first, plants caught, the harness green on three hosts; 0058 proposed (H2f, R4c, W3, W4, P7) | Phase 16 steps 1 to 6 | built 2026-12-21, unstaged; DV1 ratified |
| pass 7: the dispatch trigger (PT1) built tests first; every workflow plant FAIL, every checker plant CAUGHT | Phase 16 step 6a | built 2026-12-21, unstaged |
| pass 7: the smokes green at one commit by PT1's route; `v1.7.1` tagged (RC1) | Phase 16 step 7 | waits for 0058's review and build |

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
- **Pass 5 (2026-12-13, proposed).** After CI run 49147661029 failed six smoke cases (D12), the owner's rulings O1 and
  O2 are recorded in the MADR's pass-5 state table with the rows that follow (T1 to T3, G1 to G4, P1b, L1 to L23, CL1,
  F1, F2). Here: the introduction, the Goal, the Prerequisites, the Scope table's pass-5 rows, a note under Phase 8,
  Phases 9 to 13, the Completion Criteria's pass-5 rows and D12. Four rows are open (L20 to L23); nothing in Phases 9
  to 13 runs before the MADR is accepted, the pass-5 rows are reviewed for missing cases, and the owner approves.
- **Pass 5, record pass 2 (2026-12-13, proposed).** The owner's rulings of the pass 5 review are recorded in the MADR
  (its "Owner rulings (pass 5 review)" and rows L21, L22, L23): the gate covers pushes to `main` that change a
  non-Markdown file, from the first all-green commit, and CL1 lands with the gate. L20: the owner's words and first
  choice are recorded, then the correction that this module never runs the SDK's discovery (MADR E16); L20 is open on
  the redirect's mechanism, with go-llmprovider-sdk `0102-MADR-configurable-local-server-discovery.md` as the
  dependency, and the mechanism-free design is decided in L20a to L20l (the live-provider family; `blocked`, not
  loosened, until the redirect). Here: the introduction, the Goal, the Prerequisites, the Scope table, Phase 9 steps 8
  to 10, Phase 11 (CL1 moved in, the live family and `blocked` added), Phase 12 rewritten, Phase 13 now L20's redirect,
  Phase 14 added (the old Phase 13's CLAUDE.md step split between Phases 11 and 14), the Rollback, the Completion
  Criteria. Phases 9 to 14 are unexecuted, so they are renumbered in place. Later the same day the owner ruled L20
  ("Discovery + magictools handles pre-fill (Recommended)") and L20k ("option 3, built into the sdk wizard so any
  consumer gets it"), recorded in the MADR; here Phase 13 is written out as the harness's part, its prerequisites
  SDK 0102's `v1.36.0` and a separate magictools record that owns the Go and `go.mod` changes. No row is open.
- **Pass 5, record pass 3 (2026-12-13, proposed): a record failure.** This is the third record pass of the pass-5
  amendment, which the coordinator reports to the owner as a record failure: the review of record pass 2 found three
  blockers (M1, restore against `run-heavy`'s group kill; M2, plant commands refused on an owner machine; M3, plants
  caught by failures their cases already had), nine more missing cases (M4 to M12) and four contradictions (C1 to C4),
  each of which a first pass that had read `run-heavy`, `plant.py`, the service status and the pool should have found.
  The owner ruled the review's Q1 to Q3 the same day (MADR O3 to O5, verbatim). Every finding is now a decided row of the
  MADR's third pass-5 table, with its tests and plants (M1 in L25 and L11a; M2 in P1d; M3 in P1c; M4 in L9a; M5 in L13a;
  M6 in W2; M7 in L3a; M8 in L24; M9 in L15a; M10 in L20m, its premise of three pool attempts corrected; M11 in L10b;
  M12 in L2a; C1 in L20n; C2 in O3; C3 in CL2; C4 in RT1). Here: the introduction, the Prerequisites (the entry gate
  and the Windows prerequisite), the Scope table, Phase 9 (entry gate, step 4 re-grounded on the landed flag, steps 11
  and 12), Phase 11 (RT1's correction, the new tests and code, CL2), Phase 12 (step 2's `--keep` evidence, step 3a,
  step 6's baseline), Phase 14 step 2, the Rollback and the Completion Criteria. No row is open; the MADR stays
  `proposed`, and nothing of pass 5 runs before its acceptance, dotfiles 0047's flag and the owner's `proceed`.
- **Pass 6 (2026-12-15, accepted).** The owner, 2026-12-15, on the follow-ups of the 0048 build: "scope and spec these".
  The MADR's pass-6 table (CC1 to CC20, evidence E21 to E25; CC17 to CC20 and the CC6 and CC8 amendments from the
  missing-case review of the same day) closes the contract's attribute gaps and pins `make race`
  and the Lint body. Here: the introduction, Phase 15 and its Completion Criteria row. No row is open. Pass 6 was
  accepted on 2026-12-15 ("Accept all; I commit (Recommended)"); Phase 15 is approved and waits for the owner's
  `do phase 15`, and for nothing in Phases 12 to 14.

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
- **D12 (2026-12-13, Phase 8 steps 3 and 4): the smokes failed on their first real binary; the owner moved them to
  tags and a local gate.** Found: the plant branches' runs were cancelled before a result, and CI run 49147661029 on
  `main` (`a663080`) passed the Go jobs and Smoke (windows) but failed six cases on Smoke (linux) and Smoke (darwin)
  (MADR E12: `smoke3-fast`, `smoke3-thinking`, `smoke3-embedding`, `smoke3-backplane`, `smoke4`,
  `smoke4-no-endpoint`); the unit-test step's `FAIL harness` line is `test_exit_cannot_run`'s expected output (F2).
  Pre-existing in the build, first visible on a real binary. Decided by the owner, 2026-12-13: O1 (GitHub Actions runs
  the smokes on a tag push only; they pass locally on three hosts before a push) and O2 ("Stop the service around the
  run (Recommended)"). Recorded: the MADR's pass-5 amendment and state table, `proposed` with L20 to L23 open; here,
  Phases 9 to 13 and the Scope table's pass-5 rows. The six are not diagnosed in this pass; the MADR states candidate
  causes as inferred, and Phase 12 classes them.
- **D14 (2026-12-15, Phase 15, after pass 2): steps written as a flow sequence on a new job; a third build pass.**
  Found by the delta review of pass 2, under decided rows CC9 (the layout the line reader cannot see) and CC1 (every
  step). A new job `extra` (`runs-on: ubuntu-24.04`) with `steps: [{name: Extra, run: make race, continue-on-error:
  true}]` on the `steps:` line, or the same list on the line after `steps:` (four spaces in), six spaces in, with
  `shell: sh` added, gives checker exit 0 and `actionlint` exit 0. Cause: `steps()` and `layout` read only list items
  six spaces in (six spaces, a dash and a space); `KEY_LINE`
  accepts `steps: [...]`, and a non-item line six spaces in is never checked. Pre-existing in pass 1 and pass 2. This
  is the third build pass of Phase 15, a deviation under `CLAUDE.md`. The owner ruled, 2026-12-15: "Fix pass 3,
  recorded (Recommended)", the option put as: "Record a dated deviation, then a small pass 3: `layout` FAILs a `steps:`
  key with an inline value and any non-item line in the steps region, with plants for both inputs; then a delta check
  and your commit. Closes this hole cheaply; the line-reader class may still yield more later." The risk the owner
  accepted: a line reader, not a YAML parser, may still miss further layouts later. Pass 3 is the last pass; if it
  cannot close the bypass it stops and is recorded. The MADR's CC9 carries the annotation (record pass 7). No file is
  added to the phase's scope.

### 2026-12-13 — Record pass 4 and acceptance

Records only. The coordinator's delta check of record pass 3 (fixed questions; verdict NOT READY on two blockers) found every item of the pass-5 missing-case review resolved and no row open. B1: dotfiles 0047's landing (`5d915df`) made E15, E18's line numbers and G2's record-pass-3 text false. B2: CL1 and CL2 gave the owner a hand restore without `--clear-marker`, which L10b then refuses. Fixed here by dated annotations in the MADR (E15, E18, G2, CL1, CL2), this PLAN's entry gate marked met and its Phase 9 step 4 told to re-read E15's and E18's citations. The coordinator read the landed lines itself: the parser at `run-on-host:2344-2386`, `--no-wsl` at `:2355`, the passthrough at `:1597-1598`, the `--distro` refusal at `:2406-2407`, no `--grace`. The owner accepted the record the same day; the MADR quotes the words. Pass 5's Phases 9 to 14 wait for the owner's `proceed`; Phase 12 step 3 and Phase 14's Windows run still wait for the pipe-name record (O4). No source, test, gate, tag or push.

### Phase 9, pass 1 (2026-12-13): re-ground (read-only); stopped on D13

The owner, 2026-12-13: "start 0045 phases 9-11 and draft the pipe-name record". A delegated agent ran this phase read
only: no binary of this module was built or run, no service was stopped, started or signalled, and nothing was written
but this entry. The raw outputs (with host and account names) are in the session's scratch space under `mt0045-p9/`,
not committed. The entry gate (MADR O3) is met (step 4).

1. `git log -1 --format=%h` printed `6554e79`, a descendant of `26f2a04` (`688a5b2`, `b684f30`, `157b466`,
   `6554e79`); `python3 scripts/check_records.py --next` printed `0049`, exit 0. The tree was clean at the start; during
   the phase the untracked `docs/decisions/0049-MADR-make-the-windows-ipc-pipe-name-overridable.md` appeared, the
   parallel draft of step 12; it was read for its status line only and not touched.
2. `git diff --stat 26f2a04 HEAD -- . ':!docs'` and the same from `a663080`: only `.gitignore`, one line `.gobble/`
   added after line 23 (`.gitignore:22` is still `__pycache__/`). So every source line the pass-5 rows cite is
   byte-identical to the text they were read at (`26f2a04`, and `688a5b2`, whose sources are `a663080`'s). Re-read all
   the same, each held: `ci.yml:446`; `ci_smokes.py:123-133`, `:140-150`, `:271`, `:311-317`, `:615`, `:655`,
   `:901-916`, `:919-935`, `:952-954`, `:971-975`, `:1001-1006`; `tests/test_ci_smokes.py:232-236`;
   `common.py:27-28`, `:286`, `:361-372`; `service.go:109`, `:266-273`, `:288-373`, `:504-610`, `:715-755`;
   `service_lifecycle.go:132-162`, `:164-168`; `internal/config/config.go:109-144`, `:175-188`, `:193-209`, `:214-216`;
   `internal/db/badger.go:527-528`; `cleanup_pidfile.go:19-20`; `main.go:326`, `:548-620`, `:907-908`;
   `internal/llm/pool.go:46-58`, `:104`, `:163-165`, `:215`, `:252`, `:260`, `:311`, `:315`, `:441-478`, `:561-566`;
   `internal/llm/provider.go:16-22`, `:34`, `:43`; `hydrator.go:399`; `store.go:79`; `patch_yaml.go:11-97`;
   `ipc.go:28-39`; `ipc_windows.go:13-20`; `ipc_unix.go:13-15`; `proxy.go:346-365`; `process_reaper.go:213`;
   `catalog.go:92-157`; `cmd/mcp-server-magictools/config.go:222-224`, `:528-529`, `:657-671`;
   `fixtures/config.yaml:5`, `:12`, `:24-26`; `plant.py:129-149`; `go.mod:17`; the 0001 MADR's line 23. Outside the
   tree: E12 (`gh run view 49147661029`: head `a663080`, Smoke (linux) and Smoke (darwin) failure, Smoke (windows) and
   the Go jobs success, `release`, `installer-check` and `publish` skipped); E15 (`git rev-parse --git-path hooks` is
   the global hooks directory, whose `pre-push` exists); E16 (go-llmprovider-sdk v1.35.0 in the module cache:
   `discover.go:23`, `:30`, `:33`, `:93-135`, `:112-118`; `wizard/local_servers.go:19-62`, `:38-40`, `:43-58`,
   `:64-75`; `ollama.go:126`; `ollama/descriptor.go:16-18`); F1's cause 2 (pterm v0.12.83
   `interactive_select_printer.go:281`) and cause 3 (`wizard/configure.go:1196`, `:1212`, `:1216-1220`). Re-cited:
   E15's `Makefile:14-19` is `:14-20` (`.PHONY` at `:14`, the `markdownlint` recipe at `:20`; the file did not move,
   the range was one short); the plist of step 5 is rendered by `defaultLaunchdDefinition` and
   `renderLaunchdDefinition` (`service_definition.go:32-48`, `:74-109`), which `installLaunchdLocked` calls at
   `service.go:548`. Two facts that rows assert do not hold as written: D13 below.
3. T2's premise. GitHub's workflow syntax, `jobs.<job_id>.needs`: "If a job fails or is skipped, all jobs that need it
   are skipped unless the jobs use a conditional expression that causes the job to continue." The expressions page:
   "A default status check of `success()` is applied unless you include one of these functions." Run 49147661029
   shows it: `smoke` failed, and `release`, `installer-check` and `publish` were skipped. The documentation states the
   rule for the jobs that need the skipped one; for a longer chain it says "any ancestor job" only of `failure()`.
   T2's design does not depend on the difference: `release`, `installer-check` and `publish` each carry a status
   function and explicit result checks. Held; Phase 10 step 6 observes it on a branch push. Quotes:
   `mt0045-p9/step3-github-docs.txt`.
4. The landed flag. Dotfiles `5d915df` (2026-12-13) is the last commit that touched `run-on-host`; the installed copy
   is the dotfiles working copy with no local change (dotfiles HEAD `2fd6bb1`). In it: the parser, `build_parser`, at
   `:2343-2386` (its `ArgumentParser(` at `:2344`, so `:2344-2386` holds); `--no-wsl` at `:2355-2357`; the
   passthrough to `pick-host` for any job at `:1597-1598`; the refusal with `--distro` at `:2406-2407`
   (`parser.error`, exit 2, before anything is claimed); no `--grace` option (the file's other `grace` strings are WSL
   internals). `pick-host` takes `--no-wsl` (`:845`), refuses it with `--distro` (`:880-881`) and leaves the WSL
   target out (`:916`). `run-on-host --help` exits 0 and names `--no-wsl`. This is dotfiles 0047's row R1 as stated.
   E15's and E18's record-pass-4 citations hold, and G2's and CL1's Linux command, `run-on-host --need linux --no-wsl
   -- make smoke-gate`, parses against them.
5. L1 and L14, per OS:
   - Linux: the unit (`service.go:258-286`) names the binary in `ExecStart={{.BinPath}} serve` (`:266`), with
     `Restart=always` (`:275`), `RestartSec=5` and `WantedBy=default.target`; `installSystemd` (`:288-373`) fills it.
     `service stop` runs go-selfupdate-lib v1.26.3's `systemd/lifecycle.go:72-112`: `systemctl --user stop
     --no-block`, then a wait for `inactive` or `failed`; the unit stays enabled. Under systemd's `Restart=` an
     explicit stop is not restarted, so the manager does not start it during the run; a new login session would.
   - macOS: the plist names the binary as `Program` and `ProgramArguments[0]`, then `serve`
     (`service_definition.go:44`), with `RunAtLoad` and `KeepAlive` true (`:96-97`). `service stop` runs
     `stopLaunchdPersistent` (`service_job_darwin.go:56-70`): `launchctl disable gui/<uid>/<label>`, then the job's
     `bootout` (go-selfupdate-lib `launchd/lifecycle.go:151-196`); `service start` runs `enable` and `kickstart`
     (`:278-311`). Disabled and booted out, `KeepAlive` cannot restart it; `service_stop_darwin_test.go:46-85` pins
     disable before bootout.
   - Windows: the task names the binary in its `Exec` `Command` (`service_task_definition.go:126`), with a logon
     trigger and a one-minute `TimeTrigger` (`:101-103`), `RestartOnFailure` every minute three times (`:124`) and
     `MultipleInstancesPolicy` `IgnoreNew` (`:112`). `service stop` disables the task and `service start` enables it
     first (`service_task.go:273-287`; the doctor's line, `service_task_update.go:282`), so no trigger starts it
     during the run.
   L1, L13, L13a and L14 hold.
6. L16. Badger v4.9.1 (module cache): the lock file is `LOCK` (`db.go:668`; taken at `:192`, `:210`). On POSIX
   (`dir_unix.go:35-71`) it is `flock(LOCK_EX|LOCK_NB)` on the directory's descriptor, the pid written after; it can be
   probed without writing by opening the directory read only and asking `flock(LOCK_SH|LOCK_NB)`, released at once,
   which a holder refuses. This module's `LOCK.magic` already has that probe shape (`internal/db/cleanup_unix.go:41-54`).
   On Windows (`dir_windows.go:60-90`) `<db>\LOCK` is created with share mode 0 and `FILE_FLAG_DELETE_ON_CLOSE`, so it
   exists only while held: its existence is the probe, with no open (`LOCK.magic`'s probe: `cleanup_windows.go:55-66`).
   So L16's `db-held` probe is admitted on all three OSes; no deviation drops it. The MCP client: the installers write
   no client configuration (`scripts/install.sh:7`, `scripts/install.ps1:13`). The one template is `README.md:111-120`,
   `"args": ["serve"]`: a stdio `serve`, an instance of its own on the default database (service mode only under
   `MCP_SERVICE_MODE`, `main.go:382`), whereas `proxy` waits 30 s for the service's IPC and exits with an error
   (`proxy.go:319-322`). A client set up as the README shows and started during a gate window opens the live database;
   L16's re-hash (`FAIL live-state`) and the `db-held` probe are what catch it, and L17 stands. No row changes.
7. L18, every pid and lock path a built binary uses. From `--db`: `<db>/server.pid` (`badger.go:527-528`,
   `cleanup_pidfile.go:19-20`), Badger's `<db>/LOCK`, `<db>/LOCK.magic` (`cleanup_unix.go:21`,
   `cleanup_windows.go:29`, `main.go:319`), the sub-server pid directory `<db>/pids` (`main.go:281-285`, `:323-327`;
   `process_reaper.go:213`, `internal/client/lifecycle.go:613-620`, `connector.go:46`). From `--config`: the store's
   `<config>.lock` (`internal/config/store.go:39`) and the reset lock (`reset.go:15`). From neither: the IPC auth file
   (L18 as amended), the POSIX socket in the temporary directory (`ipc_unix.go:13-15`; I2 points it into the case), the
   Windows pipe (`ipc_windows.go:13-20`; W2, O4), and two that L18 does not name: `service.state`, which records the
   pid, in `config.DefaultConfigDir()` (`main.go:986-992`, removed at `:372-375` and `:1075`;
   `update_service.go:178-179`), and the service lock `service-<label>.lock` in the same directory
   (`service_lock.go:14-24`, taken only by the `service` subcommands, which in the gate only the installed binary
   runs). `DefaultConfigDir()` is `MCP_MAGIC_TOOLS_CONFIG_DIR`, else `os.UserConfigDir()`
   (`internal/config/config.go:175-188`), and I2 sets that variable to the case's configuration directory
   (`common.py:48`, `:94`) and `HOME`, `APPDATA` and `LOCALAPPDATA` into the case (`:88`, `:105-107`). No path derives
   from the real home, so step 7's stop does not apply; L18's "one path derives from neither" is incomplete: D13, item 2.
8. The hosts, read only, with the platforms' tools (`launchctl print`, `lsof`; `systemctl --user`, `ss`; `schtasks
   /query` and `netstat` spawned from argument lists by a Python wrapper, as D5; a live control, `schtasks /query /fo
   csv`, answered with 555 lines). On each discovery port that answered, only `GET /api/version` and `GET /api/tags`
   with `urllib`. Outputs: `mt0045-p9/mac-*`, `linux-*`, `win-*`.

   | Host | Service | Listening among 48080, 48081, 48098, 48099 and I5's seven | Server on I5's ports | Python, Go |
   | :--- | :--- | :--- | :--- | :--- |
   | this macOS machine | launchd agent `running` (pid 97980), program `<home>/.local/bin/mcp-server-magictools`, properties `keepalive`, `runatload` | 48080 and 48081 (the service); 11434 (`ollama`, `127.0.0.1`); the rest free | Ollama 0.40.19, 8 models; `/api/tags` carries `capabilities` and `size` on every model, so `POST /api/show` is not needed (L20g, L20l); the smallest chat model without `thinking` is `llama3.2:latest` (2,019,393,189 bytes) | Python 3.14.10, go1.27.5 |
   | the Linux machine | systemd user unit `active`, `enabled`, `Restart=always`, main pid 906220, `ExecStart` `<home>/.local/bin/mcp-server-magictools serve` | 48080 and 48081 (the service); the rest free | none | Python 3.14.10, go1.27.5 |
   | the Windows laptop | task `\mcp-server-magictools` `Running`, `Enabled`, interactive only; action `<home>\AppData\Local\Programs\magictools\mcp-server-magictools.exe serve --service-env MCP_SERVICE_MODE=true --service-env MCP_ENDPOINT_IDE_PORT=localhost:48080`; a logon trigger and a `PT1M` time trigger; last result `0x800710E0` | 48080 and 48081 (pid 18504); 11434 on `0.0.0.0` (pid 37408); the rest free | Ollama 0.40.21, 16 models, `capabilities` and `size` on every model; the smallest chat model without `thinking` is `qwen2.5-coder:1.5b` (986,062,089 bytes) | Python 3.14.10, go1.27.5 |

   The Windows laptop's Ollama changes no Phase 12 expectation: W1's list holds no wizard case, I5's check runs only for
   wizard cases (`ci_smokes.py:1002-1006`), and the live family skips there (L20c). The task's last result,
   `0x800710E0`, is not in this module's non-failure list (`service_task_update.go:249-253`); recorded, not
   interpreted. The Linux machine has no server on a discovery port, so Phase 12 step 2 expects E12's six `FAIL` lines
   and the live family skipped.
9. L20a. go-llmprovider-sdk `0102-MADR-configurable-local-server-discovery.md` is `accepted` (2026-12-13; its PLAN
   `proposed`); it is not built or released: the newest tag, local and remote, is `v1.35.2`, and the module cache holds
   no `v1.36.0`, so its option names could not be read there. The record names them: `chatcompat.WithDiscoveryEndpoints`,
   `chatcompat.DiscoveryEndpointsFromEnv` (variable `LLMPROVIDER_DISCOVERY_ENDPOINTS`), `wizard.Options.LocalServerEndpoints`,
   `wizard.Options.LocalServerProviders` (L20k's supported providers), `chatcompat.Family` and `wizard.Choice.Unavailable`;
   its release is `v1.36.0` (its DE30). The separate magictools record of L20a is not written (no record of this
   repository covers it). Only Phase 13 waits on them.
10. E17 and L18: `ipc.go:28-39` places the auth file from `$XDG_RUNTIME_DIR`, the user cache directory or the
    temporary directory; `main.go:548`, `:585` and `:619-620` generate the LLM token, guard the LLM routes with it and
    publish it in the auth file; I2's allowlist (`common.py:40-59`) holds no `XDG_RUNTIME_DIR`. Held.
11. Record pass 3 (E18 to E20): `run-heavy:133` (`GRACE_S = 10.0`), `:475-513` (Ctrl-Break or `killpg`, then
    `taskkill /T /F` or SIGKILL), `:1236-1240` (`CREATE_NEW_PROCESS_GROUP`, `start_new_session=True`), in the installed
    copy, the dotfiles working copy; `service_status.go:76-98` (`status` `running` only on a read identity; the fields
    `registration`, `loaded`, `enabled`, `manager_process`, `readiness`, `stale`) and `:38-42`, `:100-121`;
    `service_task_update.go:237-247`; `service_task_definition.go:101-103`; `service_task.go:273-287`;
    `service_lifecycle.go:164-168` (90 s); `internal/config/config.go:109-144`; `ipc_windows.go:13-20`,
    `ipc_unix.go:13-15`, `ipc.go:28-39`; `pool.go:104`, `:163-165`, `:215`, `:252`, `:315`, `:561-566`;
    `plant.py:129-149`. Each line holds; E20's sentence "The pool makes one attempt per request" does not: D13, item 1.
12. The pipe-name record of MADR O4: being drafted, number 0049
    (`0049-MADR-make-the-windows-ipc-pipe-name-overridable.md`, `status: proposed`, and its PLAN, both untracked
    drafts), not accepted; its variable is not named, so `PIPE_NAME_VAR` (W2) is not filled in and no amendment of this pair is
    made. Only Phase 12 step 3a waits on it.

Exit: blocker, D13. Steps 1 to 12 are recorded; every cited line held or is re-cited in step 2.

- **D13 (2026-12-13, Phase 9 steps 7 and 11): two facts the rows assert do not hold as written.** Pre-existing: the
  code is byte-identical since `a663080`; record pass 2 and record pass 3 read it incompletely. The phase stops here.
  1. **E20 and L20m: "The pool makes one attempt per request" is incomplete.** After a primary error other than a
     rate limit, the pool tries each configured fallback model in turn (`internal/llm/pool.go:263-284`), the same
     provider and credential with another model (`:168-182`), all under the one pool ceiling (`:215`); a fallback
     success replies `model` `"<provider id> (fallback)"` (`:278`). The wizard's Fast tier asks for fallback models
     while another model remains (Phase 0, pass 1, step 3) and the writer stores them (`config.go:221`), so the live
     family's case can hold fallbacks of the owner's Ollama. L20m's bound order still holds (the ceiling covers the
     loop), and its `model` check already fails a fallback success; what no row names is that a failed primary can make
     the live Ollama load further models (on this macOS machine the list includes `gpt-oss:20b`, 13,793,441,244 bytes),
     a side effect beyond L20l's one model. Resolutions: (1, recommended) annotate E20 and L20m with the fallback loop,
     and have the live case set `fallback_models: []` through `ConfigEditor` beside L20m (c)'s `timeout_seconds`, so a
     live call can load at most the chosen model; a P2 case `live-no-fallback` (the fake `serve` records an empty
     `fallback_models`; plant: the list left as the wizard wrote it, FAIL); cost: one MADR annotation and one Phase 11
     test, before Phase 11's tests are written. (2) Annotate E20 only and name the possible extra model loads in the
     Consequences; cost: a failed live call can load further models, chosen by the wizard's recommendation and not by the family.
     (3) Do nothing: Phase 11 builds L20m on a false premise, and a live-call failure can load unplanned models.
  2. **L18: "one path derives from neither" is incomplete.** `service.state` and `service-<label>.lock` also derive
     from neither `--config` nor `--db` (step 7); both resolve under `MCP_MAGIC_TOOLS_CONFIG_DIR`, which I2 sets to the
     case's configuration directory, so neither reaches the real home, and L4 and L5 would catch one that reached the
     live configuration directory. Resolutions: (1, recommended) annotate L18 with both paths and why they stay in the
     case, and add a P2 case `state-file-in-case` (a `serve` case's `service.state` is inside its case directory;
     plant: `MCP_MAGIC_TOOLS_CONFIG_DIR` taken from the parent environment, FAIL); cost: one annotation and one Phase 11
     test. (2) Annotate only, relying on L4 and L5; cost: no direct pin, detection only at the live paths after the
     fact. (3) Do nothing: L18 stays false, and Phase 11 writes its L18 test against a list two paths short.
  The consequence of doing nothing on either item: Phase 11 starts from a record whose asserted facts are wrong. The
  coordinator takes D13 to the owner; Phase 9's exit is not met by this entry.

### Phase 9: D13 resolved, exit met (2026-12-13)

The owner ruled D13 on 2026-12-13, verbatim. Item 1: "No fallbacks in the live case (Recommended)". Item 2: "Annotate + test (Recommended)". Recorded as follows. The MADR now carries dated annotations on E20 (the fallback loop), L20m (`fallback_models: []` in the live family's rendered config, case `live-no-fallback`) and L18 (`service.state` and `service-<label>.lock` from `MCP_MAGIC_TOOLS_CONFIG_DIR`, case `state-file-in-case`). Phase 11 step 1 lists both new cases. The pipe-name record is drafted as `0049-MADR-make-the-windows-ipc-pipe-name-overridable.md` (`proposed`; its variable is `MCP_MAGIC_TOOLS_PIPE_NAME`). `PIPE_NAME_VAR` is filled in by a dated amendment once 0049 is accepted, as Phase 9 step 12 says. With D13 recorded, Phase 9's exit is met: no blocker, every cited line held or re-cited, and steps 3 to 12 recorded. Phase 9 pass 1's one chained ssh call (three read-only `systemctl` reads joined by `;`) broke the one-command rule; it is noted here and had no effect.

### Phase 10, pass 1 (2026-12-13): smoke on tag pushes only, steps 1 to 5

Step 6 (stage, commit, push, read the run) is the coordinator's and the owner's and was not done.

1. Tests first. `scripts/ci_contract_check_test.py` gained T1's plants (`smoke`'s `if:` removed; widened to
   `github.event_name == 'push'`), T2's plants (`release`'s `if:` admitting a skipped `smoke` on a tag; a `release` with
   no `smoke` clause; `smoke` dropped from `needs`, also for the new case; `installer-check` and `publish` with
   `!cancelled()` and no result check), the `publish` tag-only plant re-anchored on T2's folded `if:`, and a
   `case-present` check that the checker prints `ok smoke-tag-only` and `ok release-tag-needs-smoke` on the real
   workflow. Run against the unedited `ci.yml` and checker (`python3 scripts/ci_contract_check_test.py`, exit 1), the
   first failure lines:
   `FAIL case-present smoke-tag-only: the checker prints no ok smoke-tag-only on the unplanted workflow`,
   `FAIL case-present release-tag-needs-smoke: the checker prints no ok release-tag-needs-smoke on the unplanted workflow`,
   `FAIL smoke without its tag if: anchor occurs 0 times in ci.yml, want 1` (the same for the widened, release,
   installer-check and publish plants), and `FAIL release does not need smoke (tag case): exit 1, no FAIL
   release-tag-needs-smoke line`.
2. `ci.yml`: the four `if:` lines exactly as the MADR's block, each placed after its job's `needs:` (`publish`'s
   replaced in place). Diff: `smoke` gains `if: startsWith(github.ref, 'refs/tags/v')`; `release` gains the folded
   `!cancelled() && needs.go.result == 'success' && needs.go-native.result == 'success' && needs.race.result ==
   'success' && (needs.smoke.result == 'success' || (needs.smoke.result == 'skipped' &&
   !startsWith(github.ref, 'refs/tags/v')))`; `installer-check` gains `if: "!cancelled() && needs.go.result ==
   'success' && needs.release.result == 'success'"`; `publish`'s `if:` becomes the folded
   `startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&
   needs.installer-check.result == 'success'`. Nothing else changed (+10 -1 lines).
3. `scripts/ci_contract_check.py`: an `if_value` reader (a folded value joined by single spaces), the case
   `smoke-tag-only`, the case `release-tag-needs-smoke` (needs set and exact `if:`), and `installer-needs-release` and
   `publish-needs-release` extended to pin their `if:` exactly (T3). `python3 scripts/ci_contract_check.py`: exit 0,
   twelve `ok` lines. `python3 scripts/ci_contract_check_test.py`: exit 0 (every line `ok`). Each plant failed its
   case on a planted copy in a temporary directory: `smoke without its tag if` gave `FAIL smoke-tag-only: smoke's if
   is None`; `smoke widened` gave `smoke's if is "github.event_name == 'push'"`; `release admits a skipped smoke on a
   tag` and `release on a tag without smoke` each gave `FAIL release-tag-needs-smoke: release's if is ..., want ...`;
   `release does not need smoke` gave `FAIL release-needs-smoke` and `FAIL release-tag-needs-smoke: ... missing
   ['smoke']`; `installer-check !cancelled()` gave `FAIL installer-needs-release: installer-check's if is
   '"!cancelled()"'`; `publish !cancelled()` gave `FAIL publish-needs-release: publish's if is "startsWith(...) &&
   !cancelled()"`; `publish without its tag if` gave `FAIL publish-tag-only: its if is ''`.
4. `actionlint .github/workflows/ci.yml` (installed in the Go bin directory): exit 0, no output.
   `python3 scripts/go_pin_check.py`: exit 0, eleven `ok` lines.
5. The edited `ci.yml` read whole against T1, T2 and C1 to C8: T1 and T2 hold as the MADR's block; C2 (build step, no
   `if:`, `version=0.0.0`) and C6 (`release` read-only token, `persist-credentials: false`, no `secrets.`) unchanged;
   C3 and C4 hold (`publish` tag-only; `release` needs `smoke`); C5 (no setup-go in `smoke`) and C8 (the
   `Workflow contract` step in `go`) unchanged. Left as found, outside step 2's "nothing else": the comment above
   `smoke` and the comment above `release` still read "on every run" and "staged every run", and the `release` job's
   `name:` says "staged every run"; they are now stale for `smoke` (Phase 6 or a record amendment may reword them).

### 2026-12-13 — Phase 10 pushed; the checker fix pulled into Phase 11

The owner committed and pushed Phase 10 (`7a49155`). Phase 10's code review returned READY, with one finding outside the record's cases: the contract checker read only the first line of a plain-scalar `if:`, so a continuation line such as `|| true` passed every case. The owner ruled, verbatim: "pull the checker fix into phase 11". MADR T3 is amended, and Phase 11 step 1 names the two plants and the harness's timeout case. The review's other notes stay follow-ups: the stale comments at `ci.yml:264` and `:308`. Step 6's reading of the push's run is recorded in Phase 11's first entry.

### Phase 10, step 6 (2026-12-13): the push's run, read only

`gh run view 49207562485 --json headSha,conclusion,jobs` (read only, exit 0): head `7a49155`, conclusion `success`.
`Go (darwin/arm64)`, `Go (windows/amd64)`, `Go (linux/amd64; release build)`, `Go race detector (linux/amd64)`,
`Release assets (staged every run; published on a tag)` and the three `Installer check` legs (linux `install.sh`,
windows `install.ps1` under powershell and pwsh): `success`. `Smoke`: `skipped`. `Publish self-update release`:
`skipped`. T1 and T2 hold on a non-tag push as stated; Phase 10's exit is met.

### Phase 11, pass 1 (2026-12-13): stopped at a unit boundary; the contract-check unit done

The owner, 2026-12-13: "start 0045 phases 9-11". A delegated agent on this macOS machine, fakes only: no binary of
this module was built or run, no service was stopped, started or signalled, no request went to the live Ollama, and
nothing was staged or committed. Logs: the session's scratch space under `mt0045-p11/`, not committed.

**Why the pass stops.** Phase 11 holds about 85 named cases across three test files, the gate itself (the detached
restorer, two locks, the marker and result files, L9a's classification, the rendered plants), the live-provider
family, about 85 plants, the plant file, a heavy Go-source check and the `CLAUDE.md` and guide text. That does not fit
one agent's context with its red-first and plant evidence. The pass stopped after one complete unit, so no
half-written gate or harness code is in the tree. This is a stop at a clean boundary, not a deviation: no step failed
and no fact differed from the records.

Done, the `ci_contract_check` unit of steps 1 to 3 (T3 as amended; L20c's `smoke-no-live`):

1. Tests first. `scripts/ci_contract_check_test.py` gained the plants `smoke-if-plain-continuation` and
   `publish-if-plain-continuation` (a plain one-line `if:` followed by a more-indented `|| true` line), the plants
   `smoke passes --live-snapshot` and `smoke passes --live-endpoint` (`smoke-no-live`), `smoke-no-live` in
   `REQUIRED_CASES`, and the harness case `checker-timeout`: a fake checker that sleeps 30 s under a 1 s bound, with
   two plants, must give a timed-out `FAIL` line for each plant. The plant loop moved into `run_plants`, and
   `run_check` takes the checker and the bound. Run against Phase 10's checker and harness
   (`python3 scripts/ci_contract_check_test.py`, exit 1). The red-first lines:
   `FAIL case-present smoke-no-live: the checker prints no ok smoke-no-live on the unplanted workflow`;
   `FAIL smoke-if-plain-continuation: exit 0, no FAIL smoke-tag-only line`;
   `FAIL publish-if-plain-continuation: exit 0, no FAIL publish-tag-only line`;
   `FAIL smoke passes --live-snapshot: exit 0, no FAIL smoke-no-live line` (and the same for `--live-endpoint`);
   `FAIL checker-timeout: the harness ended on TimeoutExpired: ... timed out after 1.0 seconds`.
2. Code. `ci_contract_check.py`: `if_value` folds every more-indented continuation line of any `if:` into the value,
   plain or folded, so the exact pins see it. `publish-tag-only` now requires the value to start with the tag test as
   a conjunction (the tag test followed by `&&`) and to hold no `||`. Before, it was a substring
   test, which the folded `... || true` still passed. The new case `smoke-no-live` checks that no `smoke` line passes
   `--live-snapshot` or `--live-endpoint`. In the harness, `run_check` returns a timeout as exit `None` with a
   `timed out after <s>s` line, so the loop goes on. `python3 scripts/ci_contract_check_test.py`: exit 0, 26 lines
   all `ok`. The new plants: `FAIL smoke-tag-only: smoke's if is "startsWith(github.ref, 'refs/tags/v') || true"`,
   `FAIL publish-tag-only: its if is "... needs.installer-check.result == 'success' || true", want ... with no ||`,
   `FAIL smoke-no-live: smoke passes a local-mode flag: [...--live-snapshot manifest.json]` (and `--live-endpoint`),
   and `ok checker-timeout: FAIL first: exit None, no FAIL x line: timed out after 1s`.
3. Plants of the new code, each on a scratch copy of the two scripts and `ci.yml` (helper
   `mt0045-p11/plant_cc.py`), each run of the test exit 1. 4 of 4 CAUGHT: the fold dropped gave
   `FAIL smoke-if-plain-continuation`; `publish-tag-only` put back to the substring test gave
   `FAIL publish-if-plain-continuation`; `smoke-no-live` dropped from `CASES` gave
   `FAIL case-present smoke-no-live`; the harness's timeout catch disabled gave
   `FAIL checker-timeout: the harness ended on TimeoutExpired`.

Gates run in this pass: `python3 scripts/ci_contract_check.py` exit 0, 13 `ok` lines; `python3
scripts/ci_contract_check_test.py` exit 0; `actionlint .github/workflows/ci.yml` exit 0, no output; `python3 -m
unittest discover -s scripts/magictools_smoke/tests` exit 0, `Ran 42 tests`, `OK` (unchanged code); `make
check-records` exit 0; `make markdownlint` exit 0. The first `make markdownlint` run exited 2, on MD038 in this
entry (a code span ending in a space). The entry was reworded and the second run exited 0.

Remaining, for later passes, each a fresh agent:

- **Unit B, the harness's local mode** (`ci_smokes.py`, `tests/test_ci_smokes.py`, and a fake Ollama and a fake
  `serve` under `tests/`): `--live-snapshot` and its manifest comparison, with `no-escape-local` and
  `no-escape-ci-unchanged`; F2's captured line; `auth-file-in-case` and `socket-in-case`; `redirect-holds`, not wired
  into any case; `blocked` with `blocked-not-ok` and `blocked-local-only`; the live family with `--live-endpoint`
  and `--live-timeout`, and the cases of L20c to L20n, `live-no-fallback` included. Steps 1 to 3 for these files.
  The manifest format is shared with Unit C and is decided in whichever unit comes first.
- **Unit C, the gate** (`scripts/smoke_gate.py`, `scripts/smoke_gate_test.py`, the Makefile's `smoke-gate` target
  with `GATE_ARGS`): G4, L1 to L16, L20i's `live-endpoint-loopback-only`, `state-file-in-case`, and record pass 3's
  cases (L25, L11a POSIX, L10a, L12a, L10b, P1c, P1d, L9a, L13a, L3a, L24, L15a, L2a). Steps 1 to 3.
- **Unit D, step 4**: delete `scripts/plant_branch.py` and its test; remove R5's workflow case from the plant file and
  add `live-config`; give every command `--live-snapshot`, `{live_snapshot}`; `git grep plant_branch` outside the
  records gives nothing; the new anchor occurs once; the `go`-job check on a scratch copy through `run-heavy`.
- **Unit E, step 5**: CL1 as CL2 amends it, word for word, in `CLAUDE.md`, with "not yet started"; the guide's CI
  smokes section rewritten.
- **Step 6**, all gates, after Units B to E.

### 2026-12-13 — Phase 11 split into units (coordinator)

Phase 11 pass 1 stopped at a clean boundary after unit A, the contract checker: the T3 continuation fold, `publish-tag-only` tightened, `smoke-no-live`, the harness timeout, red first and 4 of 4 plants caught. Its stated reason was that one context cannot hold the phase with its evidence. The coordinator re-ran `python3 scripts/ci_contract_check_test.py` (exit 0, 26 `ok`) and `python3 scripts/ci_contract_check.py` (exit 0). The rest of Phase 11 runs as units, each a fresh agent and each with its own red-first, plant and gate evidence in this record:

* **Unit B:** `ci_smokes.py`'s local mode and live family, and their `tests/test_ci_smokes.py` cases, steps 1 to 3. Unit B decides and documents the `--live-snapshot` manifest format.
* **Unit C:** `scripts/smoke_gate.py`, its `scripts/smoke_gate_test.py` cases and the `smoke-gate` Make target, steps 1 to 3. It runs after unit B and reads B's manifest format.
* **Unit D:** step 4, the plant file, the `plant_branch.py` deletion and the Go-source plant's check through `run-heavy`. It runs after unit C.
* **Unit E:** step 5, CL1 as CL2 amends it, landed in `CLAUDE.md`, and the guide section. Its text depends on no unit and runs beside unit B.

Step 6's gates and Phase 11's exit come after all five units. This changes no step's content, row or test; it splits the execution only.

### Phase 11, unit B (2026-12-13): the harness's local mode and the live-provider family

A delegated agent on this macOS machine, working only against fakes. No binary of this module was built or run. No
service was stopped, started or signalled. No request went to the live Ollama: every server was a fake on a free
loopback port, the "default port" in the tests was a fake's port standing in for 11434, and every "live" tree was a
temporary directory. Nothing was staged or committed. Logs went to the session's scratch space under `mt0045-p11b/` and
are not committed.

Files: `scripts/magictools_smoke/ci_smokes.py`, `scripts/magictools_smoke/tests/test_ci_smokes.py`, and the new
`scripts/magictools_smoke/tests/live_fakes.py`. That file is not a test module. It holds a fake Ollama, a fake Chat
Completions server, a fake `serve` script and a scripted wizard session. The fake `serve` records its argv and
environment, and the auth-file and socket paths it derives from that environment as `ipc.go:28-39` and
`ipc_unix.go:13-15` do. It never writes outside its case directory.

Cases (33 new, and one changed). These cases run in `test_ci_smokes.py`:

- `no-escape-local`, `no-escape-ci-unchanged`, and the manifest's format (L4);
- F2's captured line (`test_exit_cannot_run`);
- `auth-file-in-case` (L18) and `socket-in-case` (W2, POSIX);
- `redirect-holds` (L20b), as a text case and as a fake child under a terminal; not wired into any case until Phase 13;
- `blocked-not-ok` and `blocked-local-only` (L20f);
- `live-detect`, `live-skip-not-ok`, `live-not-in-ci` and `live-windows-skip` (L20c);
- the four cases' assertions (L20d): the four `ok` lines, the endpoint kept with Enter alone, a server not offered, and the
  reply status;
- `live-uses-case-paths` (L20e), `live-no-models` (L20g), `live-slow` (L20h; the call, and detection's bound),
  `live-nondefault` (L20i) and `live-other-server` (L20j);
- `live-requests-allowlist` (L20l; detection, and the whole family) and `live-smallest-model` (L20l);
- `live-model-field`, `live-thinking-model` (the choice, and the skip), `live-bound-order` and `live-no-fallback` (L20m
  and D13; inline and block fallback lists);
- `live-config-own-claims` (L20n);
- `live-flag-no-abbrev`, added at the coordinator's request from unit A's review: `--live-snap` is refused by argparse
  with exit 2.

The local-mode refusals are a further case: `--live-endpoint`, `--live-timeout` or a live case without
`--live-snapshot` exits 2, and a non-loopback `--live-endpoint` exits 2. `state-file-in-case` is unit C's, in
`scripts/smoke_gate_test.py`. W2's pipe cases are Phase 12 step 3a's.

1. Tests first. Run: `python3 -m unittest discover -s scripts/magictools_smoke/tests -p test_ci_smokes.py`, exit 1.
   The first run failed as a whole module at import, on a default argument that read `ci_smokes.LIVE_CASES`. That
   lookup was moved into the function body and the run repeated: `Ran 52 tests`, `FAILED (failures=1, errors=31)`.
   Every new case was red except two. The first failure lines:
   - `AttributeError: module 'magictools_smoke.ci_smokes' has no attribute 'snapshot_manifest'` (`no-escape-local`,
     the manifest format);
   - `... no attribute 'escape_problem'` (`no-escape-ci-unchanged`);
   - `... no attribute 'redirect_problem'` (both `redirect-holds`);
   - `... no attribute 'detect_live'`, `'prepare_live'`, `'choose_model'` and `'LIVE_CASES'` (every live case);
   - `TypeError: Context.for_unit_test() got an unexpected keyword argument 'ide_port'` (`auth-file-in-case`,
     `socket-in-case`, `live-config-own-claims`);
   - `TypeError: CaseSpec.__init__() got an unexpected keyword argument 'live'` (`blocked-local-only`);
   - `SystemExit: 2` (the local-mode refusals);
   - `FAIL: test_blocked_not_ok ... ["FAIL smoke2: AttributeError: ..."] != ["blocked smoke2: discover-ports <port>;
     waits for go-llmprovider-sdk 0102 and L20's redirect"]`.

   Green on the first run: F2's captured line, because the harness already prints the line and F2 needs no code, and
   `live-flag-no-abbrev`, because before the flags existed argparse refused `--live-snap` as unknown. Three cases pin
   behaviour the record says is unchanged, and were red only on the missing API: `no-escape-ci-unchanged` (CI's
   refusal), `auth-file-in-case` (L18: I2 drops `XDG_RUNTIME_DIR`) and `socket-in-case` (W2: POSIX unchanged). The
   plants in step 3 are what show these five catch a fault.
2. Code, in `ci_smokes.py`:
   - `--live-snapshot`, `--live-endpoint` and `--live-timeout`, with `allow_abbrev=False` on the parser;
   - the manifest, which the next section specifies, and `escape_problem`, used by the start check and the `after`
     hook;
   - `CaseSkipped` (`skip <case>: <why>`, which does not fail the run) and `CaseBlocked` (`blocked <case>: <why>`,
     exit 1);
   - `discovery_gate`: `blocked` locally and `FAIL discover-ports` in CI, for deterministic wizard cases only;
   - `redirect_problem`, not wired in;
   - `Context` takes its ports from per-case fields (default 48099 and 48098), so tests use free ports;
   - the live family: `detect_live`, `choose_model`, `prepare_live` and `LiveFamily`.

   The live family runs one wizard session and one `serve` in the first live case's directory. The four steps are:
   - `live-discover`: the pre-filled endpoint is read and kept with Enter, and no Delete is sent;
   - `live-models`: an exact-name highlight;
   - `live-config`: provider, model and `api_url` only (L20n);
   - `live-call`. Before the call, `ConfigEditor` sets `timeout_seconds` to the bound minus 30,
     `fallback_models: []` (any block items removed), the backplane on and vector off. The call is one
     `POST /llm/generate` with the case's `llm_token`, on the case's LLM port, bounded by `--live-timeout`. It checks
     status 200, a non-empty `text`, `model` equal to `ollama (fast)`, and `llm pool: request completed` in the log.
     A thinking model's empty text is a `skip`.

   Every live HTTP request uses a direct opener with no proxy. Run: `Ran 52 tests`, `OK`, exit 0, on the first
   implementation pass.
3. Plants, each on a scratch copy of `scripts/magictools_smoke/` (helper `mt0045-p11b/plant_b.py`; each anchor
   asserted to occur exactly once; each named test run alone). 25 of 25 CAUGHT, each run exit 1. The CAUGHT lines,
   shortened:
   - L4, the comparison skipped: `test_no_escape_local: unexpectedly None : a file added to the live tree must be
     reported`.
   - L18, `XDG_RUNTIME_DIR` passed through: `test_auth_file_in_case: False is not true : <tmp>/parent-runtime/
     magictools_auth.json`.
   - W2, `TMPDIR` passed through: `test_socket_in_case: False is not true : <tmp>/parent-tmp/magictools.sock`.
   - L20b, the transcript check skipped: `test_redirect_holds_fake_child: unexpectedly None : Ollama (local)
     endpoint: http://localhost:11434`.
   - L20c, a skip printed `ok`: `test_live_skip_not_ok: ['ok live-discover', ...] != ['skip live-discover: no Ollama
     on 127.0.0.1 at <port>', ...]`.
   - L20c, detection without the flag: `test_live_not_in_ci: [('GET', '/api/version'), ('GET', '/api/tags')] !=
     []`.
   - L20d, the pre-fill cleared and retyped: `test_live_four_cases: ['\x1b[3~', 'http://localhost:<port>', '\r'] !=
     ['\r']`.
   - L20d, the reply status ignored: `test_live_call_status: ... "FAIL live-call: <case>/smoke.log did not contain
     'llm pool: request completed' within 10s"` (no status in the line).
   - L20m (a), the model field not compared (also L20d's model plant): `test_live_model_field: ... 'ok live-call']`.
   - L20e, `--db` omitted: `test_live_uses_case_paths: '--db' not found in ['--config', ..., '--log', ..., 'serve']`.
   - L20f, a blocked case printed `ok`: `test_blocked_not_ok: ['ok smoke2'] != ["blocked smoke2: ..."]`.
   - L20f, a blocked case exiting 0: `test_blocked_not_ok: 0 != 1`.
   - L20f, `blocked` in CI mode: `test_blocked_local_only: 'FAIL discover-ports: [<port>]' not found in ["blocked
     smoke2: ...", ...]`.
   - L20g, the embedding model chosen: `test_live_no_models: {'name': 'nomic-embed-text', ...} is not None`.
   - L20h, an unbounded wait (`timeout=None`): `test_live_slow: 'ok live-call' != 'FAIL live-call: timed out after 1
     s'`. The fake answered after its 5 s delay, inside the test's own 60 s bound.
   - L20i, run as if offered: `test_live_nondefault: None != 'http://127.0.0.1:<port> is not the default endpoint;
     waits for L20a'`.
   - L20j, the other server exercised: `test_live_other_server: 'note live: <port> answers but is not Ollama; not
     exercised' not found in []`.
   - L20l, a `POST /api/pull` when no model is listed: `test_live_requests_allowlist_detection: {('POST',
     '/api/pull'), ...} not less than or equal to {...}`.
   - L20l, the first listed chosen: `test_live_smallest_model: 'big' != 'small'`.
   - L20m (b), the thinking model chosen first: `test_live_thinking_model_choice: 'think' != 'plain'`.
   - L20m (c), `timeout_seconds` equal to the bound: `test_live_bound_order: 180 != 150`.
   - D13, a fallback model left in the rendered config: `test_live_no_fallback: ['smoke-fallback-model'] != []`.
   - L20n, the model not compared in `live-config`: `test_live_config_own_claims: False is not true : ['ok
     live-config']`.
   - F2, the line not printed: `FAIL: test_exit_cannot_run`.
   - `allow_abbrev` left at its default: `test_live_flag_no_abbrev: SystemExit not raised`.

Gates: `python3 -m unittest discover -s scripts/magictools_smoke/tests` exit 0, `Ran 75 tests`, `OK` (42 before the
unit). `make check-records` and `make markdownlint` follow this entry.

**The `--live-snapshot` manifest (for unit C).** The gate writes it into its scratch, never beside the live files, and
passes its path as `--live-snapshot <path>`. It is UTF-8 JSON:

```json
{
  "format": "magictools-live-snapshot/1",
  "roots": [
    {"path": "<absolute path>", "present": true, "entries": [
      {"path": ".", "type": "dir", "size": 96, "mtime_ns": 1765600000000000000},
      {"path": "config.yaml", "type": "file", "size": 1024, "mtime_ns": 1765600000000000000, "sha256": "<64 hex>"},
      {"path": "db/link", "type": "symlink", "size": 9, "mtime_ns": 1765600000000000000, "target": "<readlink>"}
    ]},
    {"path": "<absolute path of an auth-file candidate>", "present": false, "entries": []}
  ]
}
```

- **Roots.** The two live directories `real_default_paths(platform, environ, home)` returns (L3), and each candidate
  path of the live auth file (L3a), recorded as absent when absent. A root that is a file has one entry, `"."`.
- **Entries.** One for the root (`"."`) and one for every path under it, its path relative and POSIX-style. Each is
  read with `lstat`, so a link is never followed. Directories are walked with `os.walk(followlinks=False)`, sorted.
  `type` is `file`, `dir`, `symlink` or `other`. `size` and `mtime_ns` come from `lstat`. `sha256` is on files only,
  and `target` (from `readlink`) on links only.
- **What the harness checks.** It refuses with exit 2 a manifest of another `format`, a malformed root, or one that
  leaves out any of its own `real_default_paths`, compared after `abspath` and `normcase`
  (`FAIL harness: the live snapshot does not cover [...]`). At start and after every case, for every root the
  manifest lists, it compares `type`, `size`, `mtime_ns` and `target`, without hashing (L4). Any path added, removed
  or changed is `FAIL no-escape`: exit 2 before any case, and `FAIL no-escape: after <case>: the live paths differ
  from the manifest: <path> added|removed|changed` after one. The gate's re-hash (L5) also compares `sha256`.
- **Shared code.** `ci_smokes.py` holds `snapshot_manifest(roots, hashes=True)`, `write_manifest`, `load_manifest`,
  `escape_problem`, `manifest_missing` and `real_default_paths`. Unit C may import them, so the writer and the reader
  cannot drift.

**Implementation choices, for review.** None of these sets a rule the record leaves open:

- The harness compares every root in the manifest, the auth-file candidates included. L4 names only the live
  directories, so this is a superset of it.
- Without `--only`, local mode runs the host's list and then the four live cases. With `--only`, only the cases
  named run, so a plant's `--only <case>` command never runs the live family.
- `--live-timeout` must exceed 30 s, because L20m (c) would otherwise give a `timeout_seconds` of zero or less.
- A "chat model" is one whose Ollama `capabilities` list holds `completion`.
- On Windows no detection request is sent.
- `/v1/models` is asked only of a port whose `/api/version` is not Ollama's. Status 200, 401 or 403 counts as
  answering, as E16's discovery counts a server.
- "Highlights exactly that name" means the highlighted label equals the name, or starts with it followed by
  whitespace.

### Phase 11, units A (review follow-up) and E (2026-12-13, recorded by the coordinator)

**Unit A, review follow-up.** Unit A's code review returned READY. It had two findings, both fixed:

* The plant `publish-if-negated-tag` pins the tightened `publish-tag-only` rule. It is caught by that rule and not by the old substring rule. MADR T3 carries the dated note.
* The fold no longer adds a leading space when an `if:` value starts on the next line. `smoke-if-next-line` is a valid rewrite that must stay `ok`.

2 of 2 plants were caught on scratch copies. The coordinator re-ran `python3 scripts/ci_contract_check_test.py` (exit 0, 28 `ok`) and `python3 scripts/ci_contract_check.py` (exit 0). Follow-ups: the harness's uncaught file errors in `main` (partly pre-existing), and a trailing YAML comment folded into a value. Both fail closed.

**Unit E (step 5).** CL1, as CL2 amends it, is in `CLAUDE.md` lines 20-50, word for word. The comparison script reports `CL1 verbatim in CLAUDE.md: True`, 1 occurrence; it has "not yet started" for L22's commit, and the only `service start` is the owner's recovery command. `AGENTS.md` still resolves to `CLAUDE.md`. The guide `docs/guides/testing-and-process-safety.md` keeps the H2 "Configuration smokes in CI" and its anchor, and its new H3 sections are: the harness; in CI, tag pushes only; locally, the gate per host; the live family and its skips; blocked wizard cases; and exit 3 and `stale-marker` recovery. The old `plant_branch.py` paragraph is removed (P1b). `make markdownlint` and `make check-records` exit 0. The coordinator staged `CLAUDE.md` and the guide. By L23, no local run starts before that commit.

The coordinator re-ran unit B's suite: `python3 -m unittest discover -s scripts/magictools_smoke/tests` exits 0, `Ran 75 tests`. Unit C starts on unit B's manifest format.

### Phase 11, unit C (2026-12-13): the gate, its tests and the `smoke-gate` target

A delegated agent on this macOS machine, working only against fakes. No binary of this module was built or run. No
service was stopped, started or signalled. Every service command went to a fake installed binary in a temporary home.
`launchctl`, `systemctl`, `schtasks` and the real installed binary were never run. No request went to a live port
(48080, 48081, 48098, 48099 or a discovery port, 11434 included). `make smoke-gate` and `scripts/smoke_gate.py` were
run only by the test harness, and `make -n smoke-gate` only as a dry run. Nothing was staged or committed. Logs are in
the session's scratch space under `mt0045-p11c/`, and are not committed.

Files:

- the new `scripts/smoke_gate.py`;
- the new `scripts/smoke_gate_test.py`;
- the `Makefile`: `smoke-gate` in `.PHONY`, `GATE_ARGS ?=`, and the target `python3 scripts/smoke_gate.py
  $(GATE_ARGS)`, listed in `help`.

The gate imports `snapshot_manifest`, `write_manifest`, `real_default_paths`, `loopback_endpoint`, `FIXTURE_FILES`
and the `EVIDENCE_*` constants from `ci_smokes.py`, so the writer and the reader cannot drift.

**How the tests are kept off the real service.**

- Every case builds a sandbox under the system temporary directory, named `smoke-gate-test-*`. It holds a home, a live
  tree, a state directory, a work root and a git repository. The repository's `scripts/magictools_smoke/ci_smokes.py`
  is a fake harness, and its `scripts/plant.py` is a copy of the real one.
- The fake installed binary answers `service status --json`, `stop` and `start` from a state file. It records each
  call's argv and environment, and exits 9 on any other subcommand. A thread of the test process opens and closes the
  fake's IDE port (with `/health`) and LLM port as the state file says.
- The gate takes its paths only from `--seams FILE`, a hidden option for tests. With it, the gate refuses (exit 2)
  when:
  - the sandbox is not named `smoke-gate-test-*`;
  - the sandbox and the real home (from `pwd`) overlap;
  - any seam path, live root, auth-file candidate, the service binary or a marker's binary lies outside the sandbox;
  - any port is a live one.
- `smoke_gate_test.py` sets `MAGICTOOLS_SMOKE_GATE_TESTING=1` before anything else. With it set, the gate refuses to
  run without `--seams`, and the restorer inherits that guard.

**Cases.** There are 63, all in `scripts/smoke_gate_test.py`. 62 of them are the record's:

- G4: `gate-head-clean`, `gate-head-dirty`, `gate-no-git`.
- L1 to L16: `stop-uses-installed-binary`, `stop-not-verified`, `snapshot-detects`, `rehash-detects`,
  `restart-on-success`, `restart-on-fail`, `restart-on-interrupt`, `ports-in-use`, `no-definition-change`,
  `found-stopped-left-stopped`, `not-installed`, `restart-fails-exit-3`, `marker-recovers`, `interrupt-restarts`,
  `kill-leaves-marker`, `second-gate-queues`, `windows-port-from-task`, `came-back`, `scratch-removed`,
  `serve-left-running`, `db-changed-by-other` and `db-held` (admitted by Phase 9 step 6).
- L20i: `live-endpoint-loopback-only`.
- Record pass 3:
  - L25: `restorer-armed-first`, `restorer-not-armed`, `restorer-breakaway-refused`, `restorer-acts-on-eof`,
    `state-dir-outside`;
  - L11a: `term-then-kill-10s`, `restore-after-gate-killed`, `break-then-taskkill`;
  - L10a: `restore-fails`, `restore-verify-fails`;
  - L12a: `restore-race`, `gate-waits-for-restorer`;
  - L10b: `restore-owner-first`, `stale-marker`, `recover-starts`, `clear-marker-leaves`;
  - P1c: `plant-needs-green-baseline`, `plant-baseline-green`, `plant-baseline-blocked`;
  - P1d: `plants-rendered`, `plants-placeholder-missing`, `plants-unknown-placeholder`;
  - L9a: `stopped-but-listening`;
  - L13a: `enabled-not-running`, `disabled-not-running`;
  - L3a: `auth-file-hashed`, `auth-file-absent`;
  - L24: `service-env-inherited`, `restorer-env-inherited`, `linux-no-xdg-runtime`;
  - L15a: `keep-prints-evidence`, `keep-excludes-auth`;
  - L2a: `llm-port-from-config`, `llm-port-default`, `llm-port-malformed`.
- D13: `state-file-in-case`.

The 63rd case, `make-target-gate-args`, is L15a's and G3's check, `make -n smoke-gate GATE_ARGS=--keep`, written as a
case. It is skipped where there is no `make`.

1. Tests first. `python3 scripts/smoke_gate_test.py` before the gate existed: exit 1. 61 cases printed
   `FAIL <case>: CaseError: smoke_gate.py does not exist`. `make-target-gate-args` printed `FAIL make-target-gate-args:
   make -n exit 2: make: *** No rule to make target 'smoke-gate'.  Stop.` `break-then-taskkill` printed `skip
   break-then-taskkill: needs native Windows (Ctrl-Break and taskkill /T); runs in PLAN Phase 12 step 3a`.
   `state-file-in-case` printed `ok`. It was green before this unit's code, because it pins existing code:
   `common.child_environment` already sets `MCP_MAGIC_TOOLS_CONFIG_DIR` to the case directory (I2). Its plant (step 3)
   is what shows it catches a fault.
2. Code. The gate is `smoke_gate.py`, with `--keep`, `--plants`, `--recover`, `--clear-marker`, `--service-binary`,
   `--live-endpoint` and the internal `--restore <run id>` and `--spawn-restorer <run id>`. It runs in this order:
   - G4's HEAD line;
   - preflight, which touches no service: L20i, L24's `XDG_RUNTIME_DIR`, the state directory outside the repository and
     the live paths, P1d's plant-file check, the definition (plist, unit, or the task's XML from `schtasks /query /xml`),
     and L2a's ports;
   - the run lock (L12);
   - under the restore lock, the stale-marker refusal (L10b, L12a);
   - L9a's classification, from `service status --json` and the ports;
   - only when the service is running, the marker and the detached restorer (L25): on POSIX a new session; on Windows an
     intermediate with `CREATE_NEW_PROCESS_GROUP | DETACHED_PROCESS | CREATE_BREAKAWAY_FROM_JOB`. The gate waits up to
     10 s for `armed <run id>`;
   - signal handlers (L6);
   - `service stop` and its verification (L2);
   - the `db-held` probe (L16) and `ports-in-use` (L7);
   - the snapshot (L3, L3a), written to the work directory;
   - `ci_smokes.py --build --live-snapshot <manifest>`, or `--plants` with the baseline and the rendered copy (P1c, P1d);
   - `service-came-back` (L14) and the re-hash with SHA-256 (L5);
   - the evidence blocks under `--keep` (L15a);
   - in `finally`: the children stopped, the restorer told to act, its `result-<run id>.json` awaited up to 180 s (exit 3
     without it), the work directory removed, and the scratch ports checked (L15).

   The restorer holds the restore lock for its whole life. It checks under the lock that the marker is its own run's,
   writes `armed`, and acts on a line or on end of file: the running check, then one `service start`, then status
   running and `/health` within 60 s. It removes the marker only on `restored` or `already-running`. `--recover` and
   `--clear-marker` take the same lock.

   The first full run: 61 `ok`, 1 `skip`, and 1 `FAIL serve-left-running: TimeoutExpired ... timed out after 120
   seconds`. The fake harness's leftover listener held the harness's output pipe, so the gate's line reader never saw end
   of file. The fix: a reader thread, joined for a bounded grace after the child exits. A `serve` left running can no
   longer hang the gate, and L15 then reports it. The second full run: exit 0, 62 `ok`, 1 `skip`.
3. Plants, each on a fresh scratch copy of `scripts/` and the `Makefile` (helper `mt0045-p11c/plant_c.py`; each anchor
   asserted to occur exactly once; the named case of the copy's `smoke_gate_test.py` run alone, exit 1 with its `FAIL`
   line). 54 of 54 CAUGHT. The `interrupt-restarts` plant was first caught for a wrong reason: an `UnboundLocalError` in
   the test's own liveness check. The test was fixed, and both interrupt plants were re-run: 2 of 2 CAUGHT for the
   intended reason. The CAUGHT lines, shortened:
   - G4, the dirty flag dropped: `gate-head-dirty: first line [... tree clean], want ... tree dirty`.
   - L1, the tree's binary used: `stop-uses-installed-binary: exit 1, want 0`.
   - L2, the port check skipped: `stop-not-verified: 'FAIL stop-not-verified' not in the output`.
   - L3, SHA-256 replaced by size: `snapshot-detects: the change to db/000001.vlog was not detected: []`.
   - L5, the re-hash skipped: `rehash-detects: exit 0, want 1`.
   - L6, the restart only on success: `restart-on-fail` and `restart-on-interrupt`, `'ok service-restored' not in the
     output`.
   - L7, the check skipped: `ports-in-use: 'FAIL ports-in-use' not in the output`.
   - L8, `service restart` used: `no-definition-change: exit 3, want 0`.
   - L9, start always: `found-stopped-left-stopped: service commands ['status', 'stop', ..., 'start', ...]`.
   - L10, the marker removed before the verification: `restart-fails-exit-3: the marker was removed after a failed
     restore`, and `marker-recovers: setup: ...`.
   - L11, no SIGTERM handler: `interrupt-restarts: exit -15, want 1`.
   - L11 and L11a, act only on a line: `kill-leaves-marker` and `restore-after-gate-killed: timed out ... waiting for the
     restorer's result`, and `restorer-acts-on-eof: results []`.
   - L12, the run lock skipped: `second-gate-queues: found stopped: the second harness ran while the first was running`.
   - L13, the port fixed at the default: `windows-port-from-task: ports (48080, 48081), want (48555, 48081)`.
   - L14, the re-check skipped: `came-back: exit 0, want 1`.
   - L15, the removal skipped: `scratch-removed: left in the work root: [...magictools-gate-...]`. Extra: the port check
     skipped, `serve-left-running: exit 0, want 1`.
   - L16, the re-hash skipped: `db-changed-by-other: exit 0, want 1`. Extra: the probe skipped, `db-held: exit 0, want
     1`.
   - L20i, a public host accepted: `live-endpoint-loopback-only: http://example.com:11434: exit 0, want 2`.
   - L25, five plants:
     - the stop before arming: `restorer-armed-first: the stop came before the restorer was armed`;
     - the gate stops anyway: `restorer-not-armed: exit 3, want 2`;
     - the spawn error ignored: `restorer-breakaway-refused: exit 3, want 2`;
     - act only on a line: `restorer-acts-on-eof`, as above;
     - the state directory under the configuration directory: `state-dir-outside: darwin {}: state directory
       .../Application Support/mcp-server-magictools/magictools-smoke-gate, want ...`.
   - L11a, the restorer spawned in the gate's group: `term-then-kill-10s: timed out after 60s waiting for the restorer's
     result; service calls ['status', 'stop', 'status', 'status']`.
   - L10a, the marker removed on failure: `restore-fails: the marker was removed after a failed restore`. The
     verification skipped: `restore-verify-fails: exit 0, want 3`.
   - L12a, the restore lock skipped: `restore-race: 2 starts`. The marker read without the lock:
     `gate-waits-for-restorer: exit 2, want 0: ... FAIL stale-marker`.
   - L10b, three plants:
     - start always: `restore-owner-first: results ['restored']`;
     - the gate starts the service from the marker: `stale-marker: exit 0, want 2`;
     - `--clear-marker` starts: `clear-marker-leaves: the gate ran service commands: ['status', 'start', ...]`.
   - P1c, the baseline skipped: `plant-needs-green-baseline` and `plant-baseline-blocked`, `exit 0, want 1`.
   - P1d, the rendering skipped: `plants-rendered: exit 1, want 0`. The fake harness refused the literal placeholder, as
     the real one does. The check skipped: `plants-placeholder-missing: exit 1, want 2`. Extra: the unknown-placeholder
     check skipped, `plants-unknown-placeholder: exit 1, want 2`.
   - L9a, the port check skipped for a stopped service: `stopped-but-listening: exit 1, want 2`.
   - L13a, classed stopped: `enabled-not-running: calls ['status']`.
   - L3a, the candidates left out: `auth-file-hashed` and `auth-file-absent`, `exit 0, want 1`.
   - L24, the allowlist builder used: `service-env-inherited: status: HOME is '.../state/home', want the gate's
     '.../home'`. For the restorer's spawn: `restorer-env-inherited: start: HOME is ...`. The check skipped:
     `linux-no-xdg-runtime: unset: exit 0, want 2`.
   - L15a, the block omitted: `keep-prints-evidence: no evidence block`. The whole directory printed:
     `keep-excludes-auth: 'smoke-gate-kept-auth-token' in the output`. `GATE_ARGS` dropped from the recipe:
     `make-target-gate-args: lines ['python3 scripts/smoke_gate.py']`.
   - L2a, the default LLM port fixed: `llm-port-from-config: exit 0, want 1`. Extra: the malformed check skipped,
     `llm-port-malformed: exit 1, want 2`.
   - D13, `MCP_MAGIC_TOOLS_CONFIG_DIR` taken from the parent (in a scratch `common.py`): `state-file-in-case:
     service.state would be .../parent-config/service.state, outside .../case`.

   No plant was written for `restart-on-success`, `not-installed`, `recover-starts`, `plant-baseline-green`,
   `disabled-not-running` or `llm-port-default`. Their rows name no plant, and each is a positive control beside a case
   that has one.

Gates:

- `python3 scripts/smoke_gate_test.py`, the final run after the test fix: exit 0, 62 `ok`, 1 `skip`
  (`break-then-taskkill`), no `FAIL`.
- `python3 -m unittest discover -s scripts/magictools_smoke/tests`: exit 0, `Ran 84 tests`, `OK`.
- `make -n smoke-gate GATE_ARGS=--keep` prints `python3 scripts/smoke_gate.py --keep`.
- `make check-records` and `make markdownlint` follow this entry.

**Choices the record is silent on, for the owner's veto.**

1. `--seams FILE` and `MAGICTOOLS_SMOKE_GATE_TESTING`, as above: a hidden, test-only option.
2. The seams' platform decides what the service looks like: the definition's format, `enabled`, the `XDG_RUNTIME_DIR`
   check and the state directory. The host OS decides the mechanisms: the spawn, the locks and the `db-held` probe. So
   L13 and L13a run on macOS with Windows semantics.
3. `restorer-breakaway-refused` runs on every OS against an injected spawn, because the record defines it as a fake
   (the spawn raising access denied). `break-then-taskkill` is written, and is skipped off Windows with its reason.
4. On Windows, both spawns carry the three creation flags: the gate's spawn of the intermediate, and the intermediate's
   spawn of the restorer. A refusal at either is exit 2, with nothing stopped.
5. When the restorer arms, it checks under the restore lock that the marker is its own run's. This closes a race with
   an owner's `--recover` during the gate's start.
6. At act time, the restorer counts the service as running when `status` is `running`, when there is a manager pid,
   or when it is a Windows task that is enabled. Otherwise it runs one `service start`, even if a port listens; a
   failed health check then reports to the owner.
7. `--plants` renders and runs only the plants whose baseline case printed `ok`; the not-judged plants are not run,
   which shortens the service window. A plant case without a command, or zero judged plants, is FAIL or refused.
   Rendering replaces an argument exactly equal to `{live_snapshot}`, as `plant.py` does for its own placeholders.
8. The harness runs with `TMPDIR`, `TMP` and `TEMP` set to the gate's work directory, so its case directories sit
   under that one directory (L15). The gate passes `--keep` to the harness only under its own `--keep`.
9. L14's `service-came-back` check applies whether the gate found the service running or stopped.
10. L2a's ports:
    - an absent `config.yaml`, an absent key, or `llm_port: 0` gives the default, as `main.go:573` does;
    - a value that is not digits, or is above 65535, is exit 2, and so is an unreadable file;
    - a malformed `MCP_ENDPOINT_IDE_PORT` or `MCP_ENDPOINT_LLM_PORT` in the definition is exit 2.
11. `db-held` is `FAIL`: no case runs, the service is restored, and the gate exits 1.
12. A `FAIL live-state` line names at most 30 paths, then a count of the rest.
13. A port counts as accepting on 127.0.0.1 or ::1.
14. L15a's diff uses `common.unified_diff`, which redacts API keys. A missing rendered fixture or transcript is noted
    in the block, not fetched from anywhere else.
15. `second-gate-queues` has two variants. In the running variant the restorer holds the restore lock for its whole
    life, so L12a also keeps the two gates apart. L12's own plant is therefore caught by the found-stopped variant.
16. `kill-leaves-marker` follows L11 as amended: the gate is killed after the stop, the restorer restores, and the next
    gate run exits 0, not `stale-marker`. A marker left by a dead restorer is `stale-marker`'s case.
17. The test timeouts are shortened through the seams, except `term-then-kill-10s`, which keeps the record's 10 s and
    30 s. `make-target-gate-args` and five extra plants are additions; they are named above.

**Open for Phase 12 step 3a.** The test harness's Windows paths are written but have never run:

- the fake binary as a `.cmd` wrapper;
- the `msvcrt` locks;
- the `<db>\LOCK` probe;
- `break-then-taskkill`.

The POSIX signal cases skip there with a stated reason.

**Follow-up, outside this unit.** `real_default_paths` (unit B's shared function) does not honour `XDG_CONFIG_HOME` on
Linux, but Go's `os.UserConfigDir` does. On a Linux host that sets it, the manifest would cover the wrong configuration
directory. The Linux machine's value is not known.

### Phase 11, unit B pass 2 (2026-12-13, recorded by the coordinator)

Unit B's code review returned NOT READY with two blockers. B1: L20l's allowlist broke on a slow `/api/version`, because `/v1/models` was asked on a timeout. B2: L15a's evidence existed only in memory. A fresh agent fixed both, and four non-blocking findings with them.

* **B1** (`ci_smokes.py:1133`): `/v1/models` is asked only when `/api/version` returned an HTTP status. No reply, or a timeout, ends detection for that port. Test `test_live_requests_allowlist_slow_version` was red first (`[('GET','/api/version'),('GET','/v1/models')] != [('GET','/api/version')]`), and its plant was caught.
* **B2** (`Context.write_evidence`, `:468`): for each failed case (FAIL, blocked, or a no-escape FAIL) under the existing `--keep`, the harness writes `evidence/rendered-<fixture>` and `evidence/transcript.txt`, with tokens masked. It never copies the auth file, database or log. The names are the constants `EVIDENCE_DIR`, `EVIDENCE_RENDERED` and `EVIDENCE_TRANSCRIPT`. The tests are `test_keep_writes_evidence`, `test_keep_evidence_no_auth` and `test_no_keep_no_evidence`, all red first. Three plants were caught: no transcript, the auth file copied, and the token not masked. This settles the split between the PLAN's file table and L15a: the harness writes the evidence and the gate prints it (unit C).
* **N1:** every manifest entry is validated (malformed gives exit 2), and an `OSError` during the walk is a reported problem. Both were red first and their plants caught.
* **N2:** `test_live_call_status` asserts the exact `FAIL live-call: status 503` prefix, and a `TMPDIR` containing `503` no longer satisfies it. Plant caught.
* **N3:** the fake `serve`'s process group is killed in cleanup on every path. Plant caught.
* **N4:** both `HTTPError` paths are closed. Plants caught.

N2, N3 and N4 had their code fixed before their tests ran, so their plants are their failing evidence. The coordinator re-ran `python3 -m unittest discover -s scripts/magictools_smoke/tests` (exit 0, 84 tests) and read B1's code. Four `ResourceWarning` lines remain from `tests/test_provider_stub.py:32` (pre-existing, outside the unit), a follow-up. The coordinator staged unit B. Unit C's entry precedes this one, and unit C read the evidence through the constants.

### Phase 11, unit D (2026-12-13): the plant file and the `live-config` plant's `go`-job check

A delegated agent on this macOS machine. No binary of this module was built or run; the checks ran in a scratch copy.

* **Plant file** (`scripts/plants/0045-smokes.json`, step 4, P1b, P1d): R5's workflow case removed (9 cases remain); every command gained `--live-snapshot`, `{live_snapshot}` (the placeholder `smoke_gate.py:84` and `:799` use); the `record` text reworded to the gate; the file round-trips unchanged through `json.dumps(indent=2)` before the edit. Added the `live-config` case (L20d) with two edits to `cmd/mcp-server-magictools/config.go`: `previousModel := cfg.Intelligence.Model` before `configureTier(ctx, provider.TierFast, ...)`, and `patch.Model = config.Set(previousModel)` in place of `config.Set(res.Model)`, so the Fast save writes the previous model. `scripts/plant.py` is unchanged.
* **Anchors:** a Python check by path (scratchpad `check_anchor.py`) gave a count of 1 for each of the two `live-config` anchors and 1 for every other case's anchor; exit 0. Every command of the real plant file holds `live_snapshot` and no unknown placeholder (`check_real.py`).
* **Scratch copy** (`shutil.copytree`, no `.git`), plant applied: `gofmt -l cmd/mcp-server-magictools/config.go` empty, exit 0. Through `run-heavy`, one at a time: `go vet ./...` exit 0; `CGO_ENABLED=0 go test ./...` exit 0; `env GOOS=linux CGO_ENABLED=0 make lint` exit 0; `GOOS=windows` exit 0; `GOOS=darwin` exit 0 (`make lint` runs golangci-lint v2 with `.golangci.yml`, as the CI `Lint` step).
* **Gate:** `python3 scripts/smoke_gate_test.py` exit 0; `ok plants-rendered`, `ok plants-placeholder-missing`, `ok plants-unknown-placeholder`.
* **Deviation, deletion not done:** `git rm scripts/plant_branch.py scripts/plant_branch_test.py` was refused by the permission classifier, so step 1 is open. `git grep plant_branch` outside `docs/decisions/` and `docs/reports/` still finds exactly those two files (`scripts/plant_branch.py:19,20`; `scripts/plant_branch_test.py:2,5,11,26`) and nothing else. The coordinator or owner deletes the two files; the grep then gives nothing.

### Phase 11, unit C passes 2 to 4, and the Phase 11 close (2026-12-14 and 2026-12-15, recorded by the coordinator)

The gate is safety code, so every pass went to a fresh code review and then to delta checks. Four build passes were needed. The owner approved the third and the fourth, verbatim: "Approve pass 3, all three (Recommended)" (2026-12-14) and "Approve pass 4, all three (Recommended)" (2026-12-15).

* **Pass 2** (safety review NOT READY). The exit mapping was skipped on any unexpected exception after the stop, so a failed restore exited 1, not 3. Routes: a malformed plant case, a full disk, a file vanishing at the re-hash, the evidence diff, a child wait. Now:
  * `except Exception` sits inside the window, and every `finally` step runs through `guarded()`.
  * `arm` catches `SubprocessError` (the Windows timeout) and removes the marker.
  * Plant-case fields are checked before the stop.
  * A first signal during the `finally` is deferred.
  * L1 refuses a `--service-binary` inside the repository.
  * Every status call in the act is bounded by L25's deadline.

  Each fix was red first; 12 of 12 plants were caught.
* **Pass 3** (delta check NOT READY).
  * L1 was case-sensitive and bypassable on macOS; it now uses `os.path.samefile` over the resolved path's parents.
  * Logging can no longer raise. A run whose output was lost exits 1, not 0.
  * Signal handlers are in place before arming. A pre-stop signal disarms and exits 2.
  * The gate waits `restore_result` plus a 5 s margin, so it reports the restorer's real result.

  4 of 4 plants were caught.
* **Pass 4** (final delta check NOT READY).
  * A relative `--service-binary` was recorded relative in the marker, so the restorer could not start the service, leaving exit 3 with the service stopped. The path is now made absolute in preflight (`smoke_gate.py:803-806`).
  * Handlers are installed at the start of `run()`, so any signal before the stop exits 2 with nothing touched.
  * L1 fails closed on a stat error (`:166-169`).

  3 of 3 plants were caught. The coordinator re-ran the gate suite (79 `ok`, 1 skip) and read both changes, instead of a fifth review.

Follow-ups, outside the rows:
* On Windows the gate waits the full 195 s when a restorer dies without a result.
* A restorer can wait up to 300 s for a contended restore lock, past `disarm`'s bound; it then finds the service running and stops nothing.
* A green Windows run whose console cannot print a harness character reports 1.
* `real_default_paths` ignores `XDG_CONFIG_HOME` and `XDG_CACHE_HOME`.
* `tests/test_provider_stub.py:32` leaks an `HTTPError`.

Phase 12 readings already made:
* The Linux machine has `Linger=yes` and no `KillUserProcesses` override, so the detached restorer outlives the ssh session.
* On the Windows laptop, step 3a must first show that the restorer can break away from the OpenSSH session's job.

**Step 6, coordinator, 2026-12-15:** all exit 0, and no `__pycache__` in `git status --porcelain`.
* `python3 -m unittest discover -s scripts/magictools_smoke/tests` (84 tests).
* `python3 scripts/smoke_gate_test.py` (79 `ok`, 1 skip: `break-then-taskkill`, native Windows, Phase 12 step 3a).
* `python3 scripts/ci_contract_check_test.py` and `python3 scripts/ci_contract_check.py`.
* `actionlint .github/workflows/ci.yml`.
* `make check-records` and `make markdownlint`.

**Exit.** No blocker remains. Every G, L and L20 case passes. Every plant run in units A to D was caught. `CLAUDE.md` carries CL1 (committed `9261832`). One item is open: step 4's deletion of `scripts/plant_branch.py` and its test. The session's permission check refused `git rm`, and the owner runs it. Phase 11 closes with the owner's commit of that deletion and of this staged set. By L23, no local gate run (Phase 12) starts before that commit.

### Phase 15, pass 1 (2026-12-15)

The owner said "proceed" on 2026-12-15. A delegated agent built Phase 15 on this macOS machine at HEAD `f7aa23c`. No
built binary of this module ran, and no service was touched. Every run's log is in the session's scratch space under
the `mt0045-p15` prefix (not committed). `ci.yml` is unchanged (CC13).

**Step 1, re-ground (read only).** No cited file changed between `c3bb6b2` and HEAD (`git diff --stat c3bb6b2 HEAD --
scripts .github Makefile`: empty). Every line E21 and E23 cite reads as the MADR states: `if_value()` `:106-121`,
`steps()` `:150-159`, `step_value()` `:323-330`, `run_block()` `:420-443`, `check_fleet_consumer_smoke()` `:491-510`;
the Lint step `ci.yml:120-127`, "Workflow contract" `:156-160`, `race` `:237-254`, `go-native` `:257-325`, the step
`if:` lines `:310`, `:314`, `:320`, `:324`, the `shell:` lines `:364`, `:504`, `defaults:` `:269-271`. `Makefile:67-69`
is `race`, and `:79-85` is `lint`'s root part. Its fleet line is `:86`, one line past E24's range. No row changes.
0048's three anchors are at `0048-fleet-move.json:114`, `:116` and `:118`. The scratch helper ran E22's six plants and
E25's four on scratch copies of `ci.yml` against the HEAD checker: each exited 0 with no `FAIL` line. `actionlint` gave
exit 0 on M1, M2 and M4. M3 written as `"if": false` exited 1, but only on actionlint's `if-cond` rule ("constant
expression "false" in condition"), so actionlint reads the quoted key as `if`. With a non-constant value, `"if":
github.event_name == 'pull_request'`, actionlint exited 0 and the checker exited 0 with no `FAIL`. E25 gives no value,
so no row changes.

**Step 2, red first.** `ci_contract_check_test.py` gained 46 `PLANTS` entries, 4 `EQUIVALENTS` and the eight
`REQUIRED_CASES`. That is 45 plants named by CC1 to CC9 and CC17 to CC20, plus one more: `CC7 Race run as a literal
block`. It tests CC7's word "inline", which no listed plant reached. The first run against the unchanged checker
(`red.log`), before that extra plant was written, exited 1 with 57 `FAIL` lines: 8 `case-present`, 45 plants and 4
equivalents, each as below. With the extra plant (`red2.log`; added to this entry in pass 2, at the review's request)
the test exited 1 with 58 `FAIL` lines:

* 8 `case-present` lines, the first ``FAIL case-present no-continue-on-error: the checker prints no `ok
  no-continue-on-error` on the unplanted base``.
* 46 plant lines, each `exit 0, no FAIL <case> line`, the first three:
  * `FAIL CC1 continue-on-error on the fleet test step: exit 0, no FAIL no-continue-on-error line`
  * `FAIL CC1 continue-on-error on the root Vet step: exit 0, no FAIL no-continue-on-error line`
  * `FAIL CC1 continue-on-error on the Race step: exit 0, no FAIL no-continue-on-error line`
* 4 equivalent lines, each `a valid rewrite fails <case>` (the case did not exist).

No anchor missed: none printed `anchor occurs`.

**Step 3, the checker.** Eight cases were added: `no-continue-on-error`, `step-if-pinned`, `job-if-pinned`,
`step-shell-pinned`, `race-make-race`, `lint-three-goos` and `layout` in `CASES`, and `defaults-pinned` in `TEXT_CASES`,
because it reads the workflow's top level. The readers:

* `step_attr()` reads a key eight spaces in, or on the step's first line. It drops the key's quotes and folds
  more-indented lines.
* `job_attr()` does the same four spaces in. The job-level `if:` is read through the existing `if_value()`.
* `STEP_IF_ALLOWED` and `STEP_SHELL_ALLOWED` hold the allowed triples. A step takes the first unused triple it matches,
  so each triple matches exactly one step.
* `LINT_BODY` is compared through `run_block()`. The docstring names it the third place a golangci-lint bump must
  change.
* `layout` treats block-scalar bodies (`run: |`, `if: >-`) as opaque.

The docstring lists the eight cases with their rows. Results:

* The checker on the tree: exit 0, 30 cases `ok`.
* `ci_contract_check_test.py`: exit 0, 105 `ok`. That is the unplanted base, the 97 plants (72 `PLANTS` and 25
  `FLEET_PLANTS`, among them the T1 to T3 plants, CC10), the 6 equivalents and `checker-timeout`.
* A read with the scratch helper: CC11's three anchors each occur once in the changed checker. CC19 holds: the CC1
  quoted-key plant prints both `FAIL no-continue-on-error` and `FAIL layout`.

**Step 4, checker plants (CC12).** The new file `scripts/plants/0045-ci-contract.json` has 16 cases. `run-heavy --
python3 scripts/plant.py scripts/plants/0045-ci-contract.json` exited 0 with `16/16 plants caught` (158 s). Each line
reads `CAUGHT <plant>: FAIL <workflow plant>: exit …, no FAIL <case> line`:

| Checker plant | Workflow plant that then FAILs |
| :--- | :--- |
| CC1 step-level read skipped | `CC1 continue-on-error on the root Vet step` |
| CC2 job-level read skipped | `CC2 continue-on-error on the race job` |
| CC3 allowlist by job and name only | `CC3 pwsh harness if changed to Linux` |
| CC3 continuation not folded | `CC3 allowed if continued with && false` |
| CC4 job-level `if:` read on `go` only | `CC4 if false on the race job` |
| CC5 allowlist by job only | `CC5 Smokes shell changed to sh` |
| CC6 matrix rows not read | `CC6 go-native Windows row shell pwsh` |
| CC6 `matrix:` key check skipped | `CC6 go-native matrix given a second key` |
| CC7 substring compare | `CC7 Race runs make race \|\| true` |
| CC8 subset compare | `CC8 Lint GOOS=windows line deleted` |
| CC9 indent test skipped | `CC9 race steps re-indented to four spaces` |
| CC17 first-key indent test skipped | `CC17 race job keys at six spaces` |
| CC18 one-space test skipped | `CC18 a step opened by a dash and three spaces` |
| CC18 lone-dash test skipped | `CC18 a lone dash before the Vet keys` |
| CC19 quoted-key test skipped | `CC19 quoted if key on the race job` |
| CC20 one-line test skipped | `CC20 go-native Windows row in block form` |

**Step 5, 0048's plants (CC11).** This ran in a scratch clone of HEAD with the three phase files overlaid (the tree to
be staged), and with `fleet/` replaced by the extraction of `git archive fleet/v0.2.0 fleet` (23 members; `git status`
showed no `fleet/` difference). `FLEET_COPY_SOURCE` pointed at the extraction of go-mcp-lib's `git archive
ce43c6728f33e2293aef3927bf221a194060f0b0 fleet`. `run-heavy -- env FLEET_COPY_SOURCE=… python3 scripts/plant.py
scripts/plants/0048-fleet-move.json --repo <clone>` exited 0 with `64/64 plants caught` (83 s). The three contract
plants are among them:

* `CAUGHT G1 check weakened: gofmt's fleet argument matched as a substring (pass 2): FAIL gofmt names a fleet
  subdirectory: exit 0, no FAIL fleet-gofmt line`
* `CAUGHT G2 check weakened: the fleet tidy body checked as a subset, lines between not read (pass 2 delta): FAIL fleet
  tidy exits 0 before the comparison: exit 0, no FAIL fleet-tidy line`
* `CAUGHT G2 check weakened: trailing whitespace not dropped from the fleet tidy body (pass 2 delta): FAIL
  fleet-tidy-trailing-whitespace: a valid rewrite fails fleet-tidy`

**Step 6, other hosts and gates.** `python3 scripts/ci_contract_check_test.py` ran on the Linux machine with
`run-on-host --need linux --no-wsl`: exit 0, 105 `ok`, 12 s. `python scripts/ci_contract_check_test.py` ran on the
Windows laptop, natively, with `run-on-host --need windows`: exit 0, 105 `ok`, 22 s. The macOS run above gave the same
105 `ok`. No Go file changed, so no `go test`, `make race` or fuzz ran. `actionlint .github/workflows/ci.yml` exit 0.
The records check and markdownlint results are in the closing paragraph.

**Not in the diff.** `ci.yml` and its "Workflow contract" step are unchanged (CC13, CC14). CC14's CI observation, the
eight new cases `ok` in that step's log, waits for the owner's push. During the build, another stream's uncommitted
edit to `docs/reports/0050-REPORT-remove-the-execute-pipeline-and-dag-orchestration.md` appeared in the tree. It was
not touched and not staged.

**Follow-ups (CC15, outside this phase):**

1. Removing `go-native`'s Windows row, or a `smoke` or `installer-check` row, fails no case.
2. The `run` lines of root steps other than Race and Lint ("Vet", "Test (cgo-free, all packages)", and `go-native`'s
   "Build", "Vet" and "Test") are not pinned: a step can be emptied with its name kept.
3. The `Makefile`'s root recipe lines behind `make race` and `make lint` are not read, because `ci.yml` is this
   checker's only input.
4. The reusable publish workflow's own content is not read.

Two more were found here:

* `step_name()`, which the older cases use, reads a name only from a step's first line. So a step whose `name:` is its
  second key is "not found" by them, though the new cases name it through `step_attr()`.
* The plant names `release does not need smoke` and `release does not need smoke (tag case)` predate this phase; the
  first is a prefix of the second. `plant.py` matches a `FAIL <test>` line by prefix, so a checker plant naming the
  first could be caught by the second. No checker plant names either.

**Status.** Built; awaiting review and the owner's commit. The staged set is the three script files and this PLAN.
`python3 scripts/check_records.py --check-all` exit 0; `npx --yes markdownlint-cli2@0.23.2 --no-globs` over this PLAN
exit 0 (its first run flagged two MD029 list prefixes in this entry, fixed before staging).

### Phase 15, pass 2 (2026-12-15)

The code review of pass 1 returned REQUEST CHANGES with four blockers, each under a decided row (CC1 to CC6, CC9), so
this is a fix pass inside Phase 15 on the owner's "proceed" of 2026-12-15. A delegated agent built it on this macOS
machine at HEAD `f7aa23c`, over the staged pass-1 files. No built binary of this module ran, and no service was
touched. Logs are in the session's scratch space under the `mt0045-p15b` prefix (not committed). `ci.yml` is unchanged
(CC13). The files are the same four.

**Blockers.**

1. *Key spellings the readers cannot see (CC1 to CC6, CC9).* `key :`, `key<TAB>:`, the explicit `? key` / `: value`
   form and `!!str key:` are the real key to YAML, but `STEP_KEY`, `JOB_KEY`, `if_value()` and `TOP_DEFAULTS` need
   `key:` at once. `layout` now reads every key line by its spelling. A line at column 0 that is not a comment must
   match `^[A-Za-z0-9_-]+:(\s|$)`. Under `jobs:`, outside block-scalar bodies, a non-list line four or eight spaces in
   must be a key and a colon. A step's first line after its six spaces and dash already had to be one (CC18's
   `STEP_FIRST_LINE`). Quoted keys stay allowed by this rule, so CC19 alone FAILs them and its checker plant stays
   caught. Lines six and ten spaces in (`permissions`, `env`, `strategy`, `defaults: run:`, `with`) are left to the
   cases that read them. `layout` moved to `TEXT_CASES`, since it now reads the top level.
2. *Matrix rows (CC6).* `flow_row()` splits on commas, so a value holding `, shell: bash` won. `defaults-pinned` now
   FAILs a `go-native` row whose split repeats a key, and a row holding `[`, `]`, `{`, `}` or a quote inside its
   braces. Today's two `go-native` rows hold none; `smoke`'s `ext: ""` rows are not `go-native`'s and are not read.
3. *A new job with no `if:` (CC4).* `JOB` skips a job key two spaces in written `"extra":` or `extra: # new`, so
   their lines joined the job before (here `smoke`, whose job `if:` the case skips). `layout` now FAILs any
   structural line under four spaces in inside `jobs:`. Only a bare job key, which `JOB` takes as a job, never
   reaches a block.
4. *Anchors and aliases (CC9).* `ANCHOR_OR_ALIAS` now reads a name as `[^\s,\[\]{}]+` and allows a node tag
   (`!\S*` and spaces) before the `&` or `*`.

**Plants weaken one check each.** `pinned_step_key()` became `keyed_steps()` and `unallowed()`, called from
`check_step_if_pinned()` and `check_step_shell_pinned()`, each on its own lines. The CC3 value plant now weakens
the `if` call's comparison. The CC3 fold plant now reads the `if` values inline only. The CC5 plant weakens the
`shell` call. None of the three touches `folded()` or a line another case runs. Every anchor in
`0045-ci-contract.json` occurs once in the checker, and no two cases share one (checked by the scratch writer
before it wrote the file). 0048's three contract anchors (CC11) were not edited.

**Step 2, red first.** `ci_contract_check_test.py` gained 23 `PLANTS` entries. Against the pass-1 checker (the staged
copy) the test exited 1 with 23 `FAIL` lines, all of them new plants and nothing else, and 105 test-case `ok`
lines. (Corrected 2026-12-15, pass 3: this said "565 `ok`", which counted the 460 checker `ok` lines quoted inside the
23 `FAIL` lines as well.) Each read
`FAIL <plant>: exit 0, no FAIL <case> line`:

| Workflow plant (red on pass 1, `exit 0`) | Case |
| :--- | :--- |
| `CC9 layout: continue-on-error space colon on Vet` | `layout` |
| `CC9 layout: continue-on-error tab colon on Vet` | `layout` |
| `CC9 layout: explicit continue-on-error key on Vet` | `layout` |
| `CC9 layout: tagged continue-on-error key on Vet` | `layout` |
| `CC9 layout: if space colon on Vet` | `layout` |
| `CC9 layout: shell space colon on Vet` | `layout` |
| `CC9 layout: continue-on-error space colon on the race job` | `layout` |
| `CC9 layout: if space colon on the race job` | `layout` |
| `CC9 layout: defaults space colon on the race job` | `layout` |
| `CC9 layout: continue-on-error tab colon on the race job` | `layout` |
| `CC9 layout: explicit continue-on-error key on the race job` | `layout` |
| `CC9 layout: tagged if key on the race job` | `layout` |
| `CC9 layout: explicit top-level defaults key` (`shell: "true {0}"`) | `layout` |
| `CC9 layout: tagged top-level defaults key` | `layout` |
| `CC4 layout: a new job with a quoted key` | `layout` |
| `CC4 layout: a new job key with a trailing comment` | `layout` |
| `CC6 go-native Windows row repeats shell` | `defaults-pinned` |
| `CC6 go-native Windows row hides shell in a quoted value` | `defaults-pinned` |
| `CC6 go-native Windows row shell inside a flow sequence` | `defaults-pinned` |
| `CC6 go-native Windows row shell inside a quoted string` | `defaults-pinned` |
| `CC9 layout: an anchor with a dot name on Vet` | `layout` |
| `CC9 layout: a dot-named anchor and its alias` | `layout` |
| `CC9 layout: a tagged anchor on Vet` | `layout` |

A spaced key on a step's first line (`- continue-on-error : true`, six spaces in) gets no test here. It was not red:
the pass-1 checker already printed `FAIL layout: go: a step line that is not six spaces, a dash, one space and a
key`, and so does this one.

**Step 3, the checker.** `ci_contract_check.py` on the tree: exit 0, 30 cases `ok`. `ci_contract_check_test.py`:
exit 0, 128 `ok`. That is 105 from pass 1 plus the 23 new plants.

**Step 4, checker plants (CC12).** `run-heavy -- python3 scripts/plant.py scripts/plants/0045-ci-contract.json` exited
0 with `23/23 plants caught` (263 s). Each line reads `CAUGHT <plant>: FAIL <workflow plant>: exit …, no FAIL <case>
line`:

| Checker plant | Workflow plant that then FAILs |
| :--- | :--- |
| CC1 step-level read skipped | `CC1 continue-on-error on the root Vet step` |
| CC2 job-level read skipped | `CC2 continue-on-error on the race job` |
| CC3 allowlist by job and name only (now on the `if` call) | `CC3 pwsh harness if changed to Linux` |
| CC3 continuation not folded (now `if` values read inline) | `CC3 allowed if continued with && false` |
| CC4 job-level `if:` read on `go` only | `CC4 if false on the race job` |
| CC4 lines under four spaces in not read (pass 2) | `CC4 layout: a new job with a quoted key` |
| CC5 allowlist by job only (now on the `shell` call) | `CC5 Smokes shell changed to sh` |
| CC6 matrix rows not read | `CC6 go-native Windows row shell pwsh` |
| CC6 `matrix:` key check skipped | `CC6 go-native matrix given a second key` |
| CC6 a repeated row key not read (pass 2) | `CC6 go-native Windows row repeats shell` |
| CC6 a nested or quoted row value not read (pass 2) | `CC6 go-native Windows row hides shell in a quoted value` |
| CC7 substring compare | `CC7 Race runs make race \|\| true` |
| CC8 subset compare | `CC8 Lint GOOS=windows line deleted` |
| CC9 indent test skipped | `CC9 race steps re-indented to four spaces` |
| CC9 key lines four and eight spaces in not read for spelling (pass 2) | `CC9 layout: continue-on-error space colon on Vet` |
| CC9 top-level lines not read for spelling (pass 2) | `CC9 layout: explicit top-level defaults key` |
| CC9 anchor name from `[A-Za-z0-9_-]` only (pass 2) | `CC9 layout: an anchor with a dot name on Vet` |
| CC9 a tag before an anchor not read (pass 2) | `CC9 layout: a tagged anchor on Vet` |
| CC17 first-key indent test skipped | `CC17 race job keys at six spaces` |
| CC18 one-space test skipped | `CC18 a step opened by a dash and three spaces` |
| CC18 lone-dash test skipped | `CC18 a lone dash before the Vet keys` |
| CC19 quoted-key test skipped | `CC19 quoted if key on the race job` |
| CC20 one-line test skipped | `CC20 go-native Windows row in block form` |

**Step 5, 0048's plants (CC11).** As in pass 1, a scratch clone of HEAD had the three script files overlaid, with
`fleet/` replaced by the extraction of `git archive fleet/v0.2.0 fleet` (23 members), and `FLEET_COPY_SOURCE` set to
the `fleet/` of go-mcp-lib's `git archive ce43c6728f33e2293aef3927bf221a194060f0b0 fleet` (29 members;
`fleet_copy_diff_check.py --target fleet` printed `ok copy-diff` on the unplanted clone). `run-heavy -- env
FLEET_COPY_SOURCE=… python3 scripts/plant.py scripts/plants/0048-fleet-move.json --repo <clone>` exited 0 with
`64/64 plants caught` (48 s), the three contract plants among them:

* `CAUGHT G1 check weakened: gofmt's fleet argument matched as a substring (pass 2): FAIL gofmt names a fleet
  subdirectory: exit 0, no FAIL fleet-gofmt line`
* `CAUGHT G2 check weakened: the fleet tidy body checked as a subset, lines between not read (pass 2 delta): FAIL fleet
  tidy exits 0 before the comparison: exit 0, no FAIL fleet-tidy line`
* `CAUGHT G2 check weakened: trailing whitespace not dropped from the fleet tidy body (pass 2 delta): FAIL
  fleet-tidy-trailing-whitespace: a valid rewrite fails fleet-tidy`

**Step 6, hosts and gates.** `ci_contract_check_test.py` exit 0 with 128 `ok` on each of:

* this macOS machine, under `python3` 3.14.10 and under `/usr/bin/python3` 3.9.6;
* the Linux machine, through `run-on-host --need linux --no-wsl` (14 s);
* the Windows laptop, natively, through `run-on-host --need windows` with `python` (27 s).

`actionlint .github/workflows/ci.yml` exit 0. No Go file changed, so no `go test`, `make race` or fuzz ran.

**The review's planted inputs.** The checker ran over the review's 35 planted copies of `ci.yml`. 30 now exit 1, among
them every spelling, row, job-key and anchor input of the four blockers. Five exit 0:

* Three are valid controls that must pass: `crlf-base`, `comment-name-run`, and `coe-in-run-body` (the keys are inside
  a `run: |` body, which stays opaque).
* `race-makeflags` is the env neutering, a follow-up below.
* `upper-key` (`Continue-On-Error: true`) is not the `continue-on-error` key: GitHub's keys are case-sensitive, and
  `actionlint` rejects it as an unexpected key.

`coe-false-comment` and `if-trailing-comment` still FAIL their cases; that false positive is a follow-up below.

**Follow-ups.** CC15's list from pass 1 gains a fifth item:

**5. Env neutering.** `env: MAKEFLAGS: -n` on the Race or Lint step, a job-level `env:`, or a write to `$GITHUB_ENV`
can turn `make race` or `make lint` into a no-op. No case reads `env:` for that.

Three more were found here:

* A trailing comment on a valid value FAILs: `if: … # c` FAILs `step-if-pinned`, and `continue-on-error: false # ok`
  FAILs `no-continue-on-error`, because the value readers keep the comment. The key-spelling rule did not change this.
  Today's `ci.yml` has no trailing comment on an `if:`, `shell:`, `continue-on-error:` or `defaults:` line.
* A plain-scalar continuation line that starts with `&&` now FAILs `layout` as an anchor named `&`, because the wider
  name class reads it. An example is the `&& false` line of the `CC3 allowed if continued with && false` plant, which
  now FAILs both `step-if-pinned` and `layout`. That is why the CC3 fold plant's line shows `exit 1`. The CC3 fold
  plant is still caught by its `step-if-pinned` line. A valid `if:` continued over plain lines that start with `&&`
  would FAIL. Today's `ci.yml` folds its long `if:` values with `>-`, which stays opaque, so the tree passes.
* The key-spelling rule reads key lines at 0, 4 and 8 spaces only. A spaced or explicit key six or ten spaces in
  (under `env:`, `with:`, `permissions:`, `strategy:`) is left to the case that reads that block. `GOWORK : off` reads
  the same as `GOWORK: off`.

**Status.** Built; awaiting review and the owner's commit. The staged set is the three script files and this PLAN.

### Phase 15, pass 3 (2026-12-15)

The third build pass of Phase 15, a deviation: D14 above records the finding, the owner's ruling "Fix pass 3, recorded
(Recommended)" and the risk the owner accepted. The MADR's CC9 carries the annotation (record pass 7). This is the last
pass. A delegated agent built it on this macOS machine at HEAD `f7aa23c`, over the staged pass-2 files; during the pass
the owner committed pass 2 as `69f0985` (the staged set only), so pass 3 is the working-tree delta on it. No built binary
of this module ran, and no service was touched. Logs are in the session's scratch space under the `mt0045-p15c` prefix
(not committed). `ci.yml` is unchanged (CC13). The files are the same four, plus the MADR for the CC9 annotation.

**Step 1, recorded first.** D14 and the CC9 annotation were written before any test or checker change.

**Step 2, red first.** `ci_contract_check_test.py` gained two `PLANTS` entries, both on the anchor `RACE_COMMENT` (the
comment line `# The race detector needs cgo.`, two spaces in), which occurs once in `ci.yml`. Applied to `ci.yml`, each gives a file byte-identical to the delta
review's planted input (`e5-flowseq-steps.yml`, `e5b-flowseq-nextline.yml`; compared by a scratch script). Against the
pass-2 checker (the staged copy) the test exited 1 with 2 `FAIL` lines, both new plants and nothing else, and 128
test-case `ok` lines:

* `FAIL CC9 layout: a new job's steps as an inline flow sequence: exit 0, no FAIL layout line: …`
* `FAIL CC9 layout: a new job's steps as a flow sequence on the next line: exit 0, no FAIL layout line: …`

**Step 3, the checker.** `layout_problems()` now FAILs, outside block-scalar bodies (which `structural()` still drops):

* a `steps:` key four spaces in with anything after its colon (`a steps: key with an inline value`);
* any non-item structural line in a job's steps region that does not belong to a step: one before the region's first
  step, or one fewer than two spaces past the step's dash (`a line in the steps region that is not a step or a line of
  one`). For a step six spaces in that is eight or more spaces, which every key line of a step in `ci.yml` is.

"Belongs to a step" is measured from the step's own indent, not fixed at eight, so that the pass-1 plant `CC9 race steps
re-indented to four spaces` stays caught by the list-item test alone. A first build that fixed it at eight also FAILed
that plant, and the plant run then printed `FAIL CC9 check weakened: the list-item indent test skipped: CC9 race steps
re-indented to four spaces passed with the plant in place` (24/25 caught). A step at any indent other than six already
FAILs `layout` by the list-item test, so the relative measure FAILs no fewer workflows. The docstring's `layout` entry
names both refusals. `ci_contract_check.py` on the tree: exit 0, 30 cases `ok`, under `python3` 3.14.10 and under
`/usr/bin/python3` 3.9.6. `ci_contract_check_test.py`: exit 0, 130 test-case `ok`, no line starting `FAIL`. That is 128
from pass 2 plus the 2 new plants, which print:

* `ok CC9 layout: a new job's steps as an inline flow sequence: FAIL layout: extra: a steps: key with an inline value: …`
* `ok CC9 layout: a new job's steps as a flow sequence on the next line: FAIL layout: extra: a line in the steps region
  that is not a step or a line of one: …`

Each input trips only its own refusal, so each checker plant below weakens one check.

**Step 4, checker plants (CC12).** Two cases were added to `0045-ci-contract.json`, each `if False:` over its own
check's `if` line, which no other case runs: `CC9 check weakened (pass 3): a steps: key's inline value not read` (test:
the inline plant) and `CC9 check weakened (pass 3): non-item lines of the steps region not read` (test: the next-line
plant). All 25 anchors occur once in the checker, and no two cases share one. 0048's three CC11 anchors (`if calls !=
[GOFMT_ARGS]:`, `if body != FLEET_TIDY_BODY:`, `text = follower.rstrip()`) were not edited and each occurs once.
`run-heavy -- python3 scripts/plant.py scripts/plants/0045-ci-contract.json` exited 0 with `25/25 plants caught` (298
s). The two new lines:

* `CAUGHT CC9 check weakened (pass 3): a steps: key's inline value not read: FAIL CC9 layout: a new job's steps as an
  inline flow sequence: exit 0, no FAIL layout line`
* `CAUGHT CC9 check weakened (pass 3): non-item lines of the steps region not read: FAIL CC9 layout: a new job's steps
  as a flow sequence on the next line: exit 0, no FAIL layout line`

**Step 5, 0048's plants (CC11).** A fresh scratch clone of HEAD had the three script files overlaid, with `fleet/`
replaced by `git archive fleet/v0.2.0 fleet` (18 files), and `FLEET_COPY_SOURCE` set to the `fleet/` of go-mcp-lib's
`git archive ce43c6728f33e2293aef3927bf221a194060f0b0 fleet` (22 files; `fleet_copy_diff_check.py --target fleet`
printed `ok copy-diff` on the unplanted clone). `run-heavy -- env FLEET_COPY_SOURCE=… python3 scripts/plant.py
scripts/plants/0048-fleet-move.json --repo <clone>` exited 0 with `64/64 plants caught` (51 s), the three contract
plants (G1 substring, G2 subset, G2 trailing whitespace) among them.

**Step 6, hosts.** `ci_contract_check_test.py` exit 0, 130 test-case `ok`, no line starting `FAIL`, on each of:

* this macOS machine, under Homebrew's `python3` 3.14.10 and under `/usr/bin/python3` 3.9.6 (Xcode's), each log
  opening with the interpreter's path and version;
* the Linux machine, through `run-on-host --need linux --no-wsl` (15 s);
* the Windows laptop, natively, through `run-on-host --need windows` with `python` (28 s).

**Step 7, the planted inputs.** The delta review's 13 inputs: 10 now exit 1, against 7 on the pass-2 checker. The two
flow-sequence inputs (`e5`, `e5b`) now FAIL `layout`, and so does `e1b-key6` (a key six spaces in under `steps:`), which
`actionlint` also rejects as YAML. Three exit 0: `ctl-base` and `ok-newstep`, the valid controls, and `e1-key10`, which
`actionlint` rejects as YAML (`mapping values are not allowed in this context`). `ok-newstep-inline` FAILs
`fleet-gowork-off` on both checkers: `step_env()` does not read a flow mapping `env: { GOWORK: off }`, a false positive
the pass-2 checker already had (follow-up below). The review's 35 inputs of pass 1: 30 exit 1 and 5 exit 0, the same
files as in pass 2 (`crlf-base`, `comment-name-run`, `coe-in-run-body`, `race-makeflags`, `upper-key`).

**Step 8, checks.** From the repository root: `python3 scripts/ci_contract_check.py` exit 0 (30 `ok`); `actionlint
.github/workflows/ci.yml` exit 0; `python3 scripts/check_records.py --check-all` exit 0; markdownlint over this PLAN and
the MADR exit 0. No Go file changed, so no `go test`, `make race` or fuzz ran.

**Step 9.** The pass-2 entry's red-run count is corrected in place (105 test-case `ok` lines).

**Follow-up.** One more, found here: a step whose `env:` is a flow mapping (`env: { GOWORK: off }`) FAILs
`fleet-gowork-off` though it sets `GOWORK` off. Today's `ci.yml` writes every `env:` in block form.

**Status.** Built; awaiting the delta check and the owner's commit. The staged set is the three script files, this PLAN
and the MADR.

### Phase 16, pass 1 (2026-12-21): the v1.7.0 tag run's defects, steps 1 to 6

The owner's ruling, quoted in the brief: "Fix smokes, re-cut as v1.7.1 (Recommended)" (MADR O6). Run at HEAD
`12cb783` with the tree holding other streams' uncommitted work (CSSA's and records 0056 and 0057), not read and not
touched. No binary of this module ran on an owner machine; no service was stopped or touched.

**Step 1, re-ground.** `gh run view 50961565408 --log-failed` (exit 0) and the jobs and annotations read with `gh api`
(MADR E26 to E28). Smoke (darwin/arm64): no steps, no runner, "The job was not acquired by Runner of type hosted even
after multiple attempts". Smoke (linux/amd64): the six `FAIL` lines of E12, word for word as in run 49149837542 (Linux
and darwin, 2026-12-13). The scratch round trip (E29), outside the tree, printed `input lines 48, output lines 44,
identical false`, then line 5 `kept-by-every-writer  # …` against `kept-by-every-writer # …`, and lines 7 to 12
re-indented from two spaces to four. E30 and E31 read as the MADR cites them.

**Deviation D15 (2026-12-21): classed from CI evidence, not from Phase 12's gate runs.** F1 and Phase 12 step 4 class
the six from the gate's kept case directories. Phase 12 never ran, and this stream may not stop a live service, so the
six were classed from two CI runs on the release assets and the sources (MADR F1a). Every candidate cause held. Open for
the owner as MADR row DV1; the harness fixes below stay unstaged until it is ruled.

**Step 2, tests first.** `TagRunFixTests` added; `backplane_steps` and `no_endpoint_steps` lifted out of their cases
unchanged. On this macOS machine, before the fixes: `FAIL: test_backplane_filter_unique` with `Lists differ: ['Keep
current (disabled)', 'Enable shared LLM backplane'] != ['Enable shared LLM backplane']` (the tag run's fault
reproduced); `FAIL: test_no_escape_native_paths` (`"[PosixPath('…'), …] exist" != '…, … exist'`);
`test_no_endpoint_notice` and `test_notice_sdk_pinned` ERROR (no `STATIC_CATALOG_NOTICE`, no `NOTICE_SDK_VERSION`);
`test_reap_serve_windows` skipped. On a Windows laptop, the unchanged harness suite: `Ran 84 tests`, `FAILED
(failures=1, errors=12, skipped=15)`, the twelve `AttributeError: module 'os' has no attribute 'killpg'` and the one
`test_no_escape_ci_unchanged` failure, as in the tag run (E27).

**Step 3, the fixes.** `ci_smokes.py`: the backplane filter "Enable shared" (H2f); `STATIC_CATALOG_NOTICE` and
`NOTICE_SDK_VERSION` (R4c); the refusal joins `str(path)` (W4). `tests/live_fakes.py`: `reap_serve` gains
`_reap_windows` (W3). `python3 -m unittest discover -s scripts/magictools_smoke/tests` on this macOS machine: `Ran 89
tests`, `OK (skipped=1)`, exit 0.

**Step 4, plants.** `scripts/plants/0045-pass7.json`, five cases. The Linux machine (`run-on-host --need linux
--no-wsl --with-git -- python3 scripts/plant.py scripts/plants/0045-pass7.json`): exit 0, four CAUGHT, the Windows case
`SKIP (goos)`. A Windows laptop (`run-on-host --need windows --with-git -- python scripts/plant.py …`): exit 0, five
CAUGHT, `reap-serve-windows` by `ERROR: test_reap_serve_windows`. The union: every case CAUGHT.

**Step 5, three hosts, fakes only.** This macOS machine: `Ran 89 tests`, `OK (skipped=1)`. The Linux machine
(`run-on-host --need linux --no-wsl --with-git`): `Ran 89 tests`, `OK (skipped=1)`, exit 0. A Windows laptop
(`run-on-host --need windows --with-git`): `Ran 89 tests`, `OK (skipped=15)`, exit 0, `reap-serve-windows` run.

**Step 6.** `0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md` and its PLAN drafted, `proposed`;
nothing built.

**Not done, and why.** The smokes themselves (the sixteen cases, W1's list) ran on no host: the only local route is
the gate, which stops the live service (PT1, open), and on this macOS machine the wizard cases are `blocked` by L20f
until Phase 13. So H2f's and R4c's fixes are proven against the tag run's transcript and the sources, not yet against a
release binary, and the steps after R4c's notice (the Claude model's select) and R3's line check after 0058 have never
run. Step 7 waits for DV1, PT1 and 0058.

**Follow-ups (outside the pass-7 rows).** (1) `common.stop_process` sends `signal.SIGKILL` after its grace, and Windows
has no `signal.SIGKILL`; Windows reaches it only if `TerminateProcess` leaves the child alive past 5 s. (2) A
`run-on-host` copy of this working tree carries CSSA's untracked `fleet/cssa/`, which fails `internal/testsafety`'s
`TestModuleSafety` rule B (`boundary_test.go:415` "test-exec-nonliteral", `runtimemetrics/runtime_linux.go:20`
"procfs"); a clean clone of `12cb783` passes it. That is the CSSA stream's.

### Phase 16, pass 2 (2026-12-21): the owner's rulings recorded; PT1's trigger built

Owner rulings, 2026-12-21, quoted: DV1 "Ratify it (Recommended)"; PT1 "workflow_dispatch run (Recommended)"; 0052
"Re-run failed jobs by hand (Recommended)" (a dated note in its PLAN; 0052 stays unbuilt); 0058 "Review and build 0058
first (Recommended)" (noted only; 0058 not edited). Pass 7's rows are accepted (MADR, "Acceptance of pass 7") and Phase 16
is approved. D15 (CI evidence in place of Phase 12) is ratified by DV1.

**Step 6a, tests first.** `ci_contract_check_test.py` gained `dispatch-trigger` in `REQUIRED_CASES`, the new `smoke`
`if:` in its four smoke anchors, and four plants (the dispatch half removed; widened to `github.event_name !=
'schedule'`; `workflow_dispatch:` removed; renamed `workflow_call:`). Before the change to `ci.yml` and the checker: exit
1, nine FAIL lines (`case-present dispatch-trigger`, the smoke anchors absent from `ci.yml`, both trigger plants with
no `FAIL dispatch-trigger` line); log `contract-red.log` in the session's scratch. After: exit 0, 134 `ok` lines, no
FAIL; `python3 scripts/ci_contract_check.py` exit 0 on the real workflow. `ci.yml`: the one `if:` line and its comment.
`ci_contract_check.py`: `SMOKE_IF`, `check_smoke_tag_only` against it, `check_dispatch_trigger` (a text case).
Two checker plants added to `scripts/plants/0045-ci-contract.json` (the trigger never read; the `if:` compared as the tag
test only). `run-heavy -- python3 scripts/plant.py scripts/plants/0045-ci-contract.json` on this macOS machine: exit 0,
`27/27 plants caught`, including both new ones (each weakened checker let its workflow plant pass, so
`ci_contract_check_test.py` printed the FAIL).

**Gates (this macOS machine, once each, 2026-12-21).** `ci_contract_check_test.py` exit 0; `ci_contract_check.py` on
`ci.yml` exit 0; `actionlint .github/workflows/ci.yml` exit 0; `python3 -m unittest discover -s
scripts/magictools_smoke/tests` exit 0 (`Ran 89 tests`, `OK (skipped=1)`); `scripts/check_records.py --check-all` exit
0; markdownlint-cli2@0.23.2 on the three edited records, 0 issues. Logs in the session's scratch (`mt-smoke2/`).

**Not done, and why.** No dispatch was run: the owner's word is needed for a run, and `v1.7.1` also waits for 0058.
Darwin runner capacity (DW1) is a risk to a dispatch as to a tag.
