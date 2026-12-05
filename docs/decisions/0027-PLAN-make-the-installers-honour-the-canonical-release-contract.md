---
status: implemented
date: 2026-12-05
associated-madr: "0027-MADR-make-the-installers-honour-the-canonical-release-contract.md"
---

# Implement the installers' canonical release contract and the Windows installer harness

Associated MADR:
[0027-MADR-make-the-installers-honour-the-canonical-release-contract.md](0027-MADR-make-the-installers-honour-the-canonical-release-contract.md)

## Goal

Make the documented Windows one-line install work again (GitHub issue #1). Bring `install.ps1` and `install.sh` to one
rule: mcplib 0005's exact-equality, exactly-one-entry selection (D1 to D3). Make them report versions truthfully
(D4) and fail with a cause on the Windows upgrade path (D5). Give the PowerShell installer an offline harness that CI
runs on Linux and Windows (D6, D7). Correct the docs (D8). Then, per the owner's rulings: gate publishing on both
installers installing the staged release (D10, H3), and make `install.ps1` resolve and check one release through the
GitHub API, falling back with a warning only when the API cannot answer (D11, D12, H1). Ship in v1.5.1 (D9).

## Scope

In scope:

* `scripts/install.ps1`: selection, refusal, version reporting, the `.prev` check.
* `scripts/install.sh`: selection (exactly one), hash validation, case-insensitive compare, version reporting.
* `scripts/install_ps1_test.py` (new) and `scripts/install_test.sh` (new cases).
* `scripts/installer_fixtures.py` (new, Phase 4): the fixture release and API server shared by the harness and the
  gate.
* `scripts/release_install_check.py` (new, Phase 4): the release install gate (D10).
* `install.ps1`'s API resolution, `-ApiUrl` and the token handling (Phase 5, D11 and D12).
* `scripts/plants/0027-phase-{1,2,4,5}.json` (new), run with the existing `scripts/plant.py`.
* `.github/workflows/ci.yml`: the harness steps in the `go` (Linux) and `go-native` (Windows) jobs, replacing the
  PowerShell `-WhatIf` step at `ci.yml:201-212`; the new `installer-check` job; `publish`'s `needs`.
* `docs/guides/platform-installation.md`, `docs/guides/getting-started.md` and `README.md` where they describe the
  installers; `docs/README.md` index rows.

Out of scope:

* H2 (Q2, deferred by the owner on 2026-12-04, MADR R18).
* API resolution for `install.sh` (the H1 ruling, MADR R19).
* A macOS leg of `installer-check` (D10).
* The further candidates in the MADR's hardening assessment, R16 and R17.

## Grounding Reference

The MADR's facts were read at `21d6b4a`:

* `scripts/install.ps1:65-68`, `:84-88`, `:118-123`, `:140-145`;
* `scripts/install.sh:87-96`, `:108-109`, `:244`;
* `scripts/install_test.sh:146`;
* `.github/workflows/ci.yml:92-104`, `:201-212`, `:254`, `:306-315`, `:340`;
* `docs/guides/platform-installation.md:51`, `:123-125`, `:149-157`.

## Prerequisites

* The MADR is `accepted`. Q1 to Q3 were ruled on 2026-12-04: H3 in (Phase 4), H1 in for `install.ps1` (Phase 5), H2
  deferred, and H1's API-failure case ruled "Fall back, but warn".
* `pwsh` 7.x on the session host (7.7.0 measured), and `pwsh` plus Windows PowerShell 5.1 on the fleet Windows host.
* Python 3.12+ on each host the harness runs on, and on the GitHub runners. Phase 0 checks the runner images.

## Implementation Steps

### Phase 0: re-ground

1. Re-read every line in the Grounding Reference at the execution HEAD and record any that moved.
2. Re-run the release-shape read (MADR F2) on the latest release to confirm the canonical shape still holds.
3. Confirm from the runner image documentation that `ubuntu-24.04` ships `pwsh`, and that `windows-2025` ships
   `pwsh`, Windows PowerShell 5.1 and Python 3.12 or later. If one is missing, stop and prompt: adding a setup action
   is a CI change this PLAN does not yet name.

Exit: lines re-grounded; the shape is unchanged; the runner tools are confirmed, or a deviation is raised.

### Phase 1: the PowerShell installer and its harness (D1 to D6, `install.ps1`)

1. **RED.** Write `scripts/install_ps1_test.py` (D6):
   * It serves fixture releases from a temporary directory on `127.0.0.1`, both `latest/download/` and
     `download/v<X.Y.Z>/`, and runs `install.ps1` once per case with `-BaseUrl`, `-InstallDir` in a temporary
     directory, and off Windows, `PROCESSOR_ARCHITECTURE=AMD64` and `LOCALAPPDATA` pointing into the temporary
     directory.
   * It writes the fixture binary so that running it would leave a marker file, and every case checks the marker is
     absent, as `install_test.sh:146` does.
   * Cases, one per MADR row: `canonical-pinned` (R1), `canonical-latest` (R2), `legacy-pinned` (R3), `both-forms`
     (R4), `duplicate-canonical` (R5), `decoy-only` (R6), `no-entry` (R7), `malformed-hash` (R8), `mismatch` (R9),
     `uppercase-hash` (R10), `reinstall` (R11), `prev-running` (R12, Windows only, using a copy of
     `%SystemRoot%\System32\timeout.exe` the harness starts and stops itself), `whatif` (R13),
     `download-missing` (R14), `arm64-refused` (R15).
   * Each case asserts the exit status, whether the target exists and its content, and a message fragment.
   * Output: `ok <case>`, `FAIL <case>: <why>` or `SKIP <case>: <why>`, then a summary line. Exit 1 if any case
     failed, 0 otherwise. `--shell pwsh|powershell` chooses the interpreter.

   Run it against the unchanged `install.ps1` under `pwsh` on the session host and record the output. It must fail
   R1, R2, R4, R5, R6 and R8 at least. R12 is recorded failing on the fleet Windows host.
2. **GREEN.** Change `install.ps1`:
   * Replace `Resolve-ProductVersion` with a selector that applies D1 (field equality against the canonical name and
     the strict legacy pattern `^<product>-windows-<arch>-\d+\.\d+\.\d+\.exe$`), D2 (exactly one candidate; the
     messages as the MADR words them), D3 (`^[0-9a-fA-F]{64}$`; case-insensitive compare) and D4 (pin, then legacy
     version, then "the latest release" plus the `--version` hint).
   * Apply D5 to the replace block: remove `.prev` with errors surfaced, and stop with the MADR's message before
     moving the target when it cannot be removed.
   * Keep `#Requires -Version 5.1` and `Set-StrictMode -Version Latest`: nothing newer than 5.1 is used.
3. Run the harness under `pwsh` on the session host and under `pwsh` and `powershell` on the fleet Windows host, the
   latter from a scratch copy. Every case passes; only R12 skips off Windows.
4. **Plants** (`scripts/plants/0027-phase-1.json`, run with `scripts/plant.py` on a scratch copy). Each must turn at
   least one named case to `FAIL`:
   * the selector goes back to a substring match → `decoy-only`;
   * the ambiguity check is removed → `both-forms`, `duplicate-canonical`;
   * the hash pattern check is removed → `malformed-hash`;
   * the version comes from the matched name for canonical names → `canonical-latest`;
   * the compare becomes case-sensitive → `uppercase-hash`;
   * `.prev` removal goes back to `SilentlyContinue` with no stop → `prev-running`, run on the fleet Windows host.
5. Checks: `pwsh -NoProfile -Command "Invoke-ScriptAnalyzer -Path scripts/install.ps1"` if the module is present on
   the session host; otherwise record that it was not run. Then `make check-records` and `make markdownlint`.

Exit: no blocker; R1 to R15 tested for `install.ps1`; every plant caught; the harness's before and after output
recorded.

### Phase 2: the POSIX installer (D1 to D4, `install.sh`)

1. **RED.** Add `install_test.sh` cases, in its existing style:
   * "canonical pinned reports version" (R1);
   * "canonical latest reports no file name" (R2: the final line must not contain `-linux-amd64`);
   * "duplicate canonical exits 2" (R5);
   * "decoy line is no entry" (R6);
   * "malformed hash exits 2" with the message (R8);
   * "uppercase hash installs" (R10).

   Run it against the unchanged `install.sh`. R2, R5, R8 and R10 fail; R6 passes (MADR Confirmation). Record the
   output.
2. **GREEN.** Change `install.sh`:
   * `verify_and_resolve` counts exact candidates with `awk` field equality (`$2 == name`) for the canonical name
     and the strict legacy pattern. It refuses zero, and refuses two or more.
   * It validates the hash with `grep -Eq '^[0-9a-fA-F]{64}$'`, lowercases both sides for the compare, and sets
     `RESOLVED_VER` per D4.
   * The final line reports "the latest release" with the `--version` hint when no version is known.
3. Run `sh scripts/install_test.sh` on the session host (macOS) and on a Linux host, plus `shellcheck -s sh` and
   `sh -n` as `ci.yml:95-103` do. Every case passes.
4. **Plants** (`scripts/plants/0027-phase-2.json`):
   * `$2 == name` becomes an index match → "decoy line is no entry";
   * the count check is removed → "duplicate canonical exits 2";
   * the hash pattern check is removed → "malformed hash exits 2";
   * lowercasing is removed → "uppercase hash installs";
   * D4 is reverted → "canonical latest reports no file name".

Exit: no blocker; the POSIX rows tested; every plant caught.

### Phase 3: CI and docs (D7, D8)

1. `ci.yml`:
   * In the `go` job, after "Installer (POSIX)", add "Installer (PowerShell harness)": `python3 scripts/install_ps1_test.py --shell pwsh`.
   * In `go-native`, replace "Installer (PowerShell dry run)" with a Windows-only step that runs the harness with
     `--shell pwsh` and then `--shell powershell`.
   * The `release` job's `needs` already include both jobs (`ci.yml:254`), so no `needs` change is required.
2. Run `actionlint` on `ci.yml` if it is installed on the session host; otherwise record that it was not run.
3. Docs (D8):
   * `platform-installation.md` "Manual verified download": the exact names, the one `SHA256SUMS`, and the verify
     commands for each OS. A sentence on what a same-origin checksum proves.
   * The upgrade and troubleshooting text: the ambiguous-manifest, malformed-entry and running-`.prev` messages, and
     their remedies.
   * `getting-started.md` and `README.md` only where a statement is now false.
4. `docs/README.md`: the 0027 rows.
5. `make check-records` and `make markdownlint`. A push of this phase's commit runs CI; the harness steps must pass
   on Linux and Windows. A macOS runner-capacity cancellation is retried, not treated as a failure (two of three
   attempts on 2026-12-04 got no runner).

Exit: CI green on the commit with the new steps running and passing; docs state no more than the installers do.

### Phase 4: the release install gate (D10, H3)

1. **Refactor, no behaviour change.** Move the fixture release server out of `install_ps1_test.py` into
   `scripts/installer_fixtures.py`, so the harness and the gate share one server. Re-run the harness: the same cases
   pass, with the same output.
2. **RED, on a real broken release.** Write `scripts/release_install_check.py`:
   * Usage: `--release-dir DIR --version X.Y.Z --installer sh|ps1 [--shell pwsh|powershell]`.
   * It serves `DIR` at `download/v<X.Y.Z>/` and `latest/download/` on `127.0.0.1`.
   * It runs the installer *from `DIR`* (the staged copy, not `scripts/`), pinned and unpinned, into temporary
     directories.
   * For each install, it checks that the installed file's SHA-256 equals the staged `SHA256SUMS` entry for the
     platform's exact name, and that the fixture binary was not executed.
   * It prints `ok`/`FAIL` lines per run and exits 1 on any failure.

   Download the v1.5.0 assets into a scratch directory and run the check with `--installer ps1`. It must fail with
   issue #1's error, under `pwsh` on the session host and under both shells on the fleet Windows host. Record the
   output.
3. **GREEN.** Copy the Phase 1 `install.ps1` into a scratch copy of that directory and re-run: it passes. Run
   `--installer sh` against the v1.5.0 assets with the Phase 2 `install.sh`: it passes.
4. **Plants** (`scripts/plants/0027-phase-4.json`):
   * the gate checks only the exit status, not the installed hash; a staged binary swapped after `SHA256SUMS` was
     written must then be caught by the restored check;
   * the gate runs `scripts/install.ps1` instead of the staged one; the v1.5.0 directory must then fail to show
     staged-copy use.

   Each must turn the named run to `FAIL`.
5. `ci.yml`: a new job, `installer-check`.
   * It runs only on tags (`if: github.ref_type == 'tag'`), with `needs: [go, release]`, and `go` supplies the
     version.
   * Matrix: `{ runner: ubuntu-24.04, installer: sh }` and `{ runner: windows-2025, installer: ps1 }`.
   * Steps: checkout, pinned to the SHA `ci.yml` already uses, for the check script; then download the
     `magictools-release-<tag>` artifact, pinned to the SHA `ci.yml:270` already uses. Then run the check, on Windows
     under `pwsh` and under `powershell`.
   * `publish.needs` becomes `[release, installer-check]`.
   * Run `actionlint` on `ci.yml` if installed; otherwise record that it was not run.
6. The job runs only on a tag, so its first real run is v1.5.1 (MADR R31). If it fails there for a workflow mistake,
   `publish` does not run, so nothing broken is published; the fix then ships under the next patch tag. Record this
   as the phase's residual risk.

Exit: no blocker; R20 shown failing on the v1.5.0 assets and passing on the fixed installers; plants caught; the job
is in `ci.yml`, and `publish` waits for it.

### Phase 5: release resolution for `install.ps1` (D11, D12, H1)

1. **RED.** Extend `installer_fixtures.py` to serve an API record at `<api>/releases/latest` and
   `<api>/releases/tags/v<X.Y.Z>`, built from the fixture release with computed digests. Each case can override
   `immutable`, `draft`, `prerelease`, the assets (absent, `state`, wrong or absent `digest`), the status (404, 500,
   or 403 and 429 with `X-RateLimit-Remaining: 0`), and a closed port for "unreachable". The server records every path
   requested and every `Authorization` header received.

   Add the harness cases for R19 and R21 to R30 (MADR state table), passing `-ApiUrl` at the fixture. R1 to R15 now
   also run with the API record present. Run against the Phase 3 `install.ps1`: the new cases fail. Record the output.
2. **GREEN.** In `install.ps1`:
   * add `-ApiUrl` (default `https://api.github.com/repos/maccavelli/mcp-server-magictools`) and a
     `Resolve-Release` step that applies D11;
   * download from `<BaseUrl>/download/<tag_name>/`;
   * check the asset digest when present;
   * apply D12: fall back with the warning only on a rate-limited status (403 or 429 with no remaining calls) or no
     connection, and refuse every other non-success;
   * send the token only to `https://api.github.com/` or a loopback host, and never print it.

   Windows PowerShell 5.1 and PowerShell 7 report HTTP errors through different exception types (`WebException`
   versus `HttpResponseException`). One helper reads the status and the rate-limit header from both, and the harness
   runs under both shells.
3. Extend `release_install_check.py` so the gate serves an API record built from the staged directory
   (`immutable: true`, computed digests), and passes `-ApiUrl` to `install.ps1`. Without it, the gate would ask the
   real API about an unpublished tag, get a 404, and correctly refuse. Re-run the gate against the v1.5.0 assets with
   the Phase 5 `install.ps1`: it passes.
4. Run the harness under `pwsh` on the session host and under `pwsh` and `powershell` on the fleet Windows host.
   Every case passes.
5. **Plants** (`scripts/plants/0027-phase-5.json`):
   * the immutability check removed → `api-not-immutable`;
   * the digest check removed → `api-digest-mismatch`;
   * fallback on any error → `api-server-error`;
   * fallback on 404 → `api-tag-missing`;
   * the token sent to any host → `api-token-foreign-host`;
   * downloads from `latest/download/` → `api-tag-directory`.
6. Docs: `platform-installation.md` describes the release check, the fallback warning and `GH_TOKEN`/`GITHUB_TOKEN`.
   Its pinned-install examples (`:41` and `:51`, both `1.0.3`) move to `1.4.0`, a release in the current format
   (owner ruling, MADR "Owner rulings").

Exit: no blocker; R19 and R21 to R30 tested under both shells; plants caught; the gate passes with API resolution.

### Phase 6: release and owner acceptance (D9)

1. The owner tags v1.5.1. In the tag run, `installer-check` passes on both runners before `publish` runs (R31). The
   run publishes `install.ps1` and `install.sh` from this PLAN's commits.
2. The owner runs the issue's exact one-liner on Windows, as a standard user, in a new PowerShell window:
   * it installs and reports version `1.5.1`;
   * `mcp-server-magictools --version` prints `1.5.1`;
   * `./install.ps1 -Version 1.4.0`, from a downloaded copy into a scratch `-InstallDir`, installs and reports
     `1.4.0`;
   * `./install.ps1 -Version 1.0.3` refuses, naming the release as not immutable (MADR R21), and installs nothing.
3. The owner records the result on issue #1 and closes it. Before v1.5.1, the owner may post the MADR's manual
   workaround there.

Exit: acceptance recorded. Only then is this PLAN `complete`.

*Deviation (2026-12-05):* acceptance step 2 failed on v1.5.1. The one-liner stops with "`$PSCmdlet` cannot be
retrieved" (MADR Amendment A2, F13 to F18). The owner ruled "Wrap the body" (D13). Phase 7 is added. Step 2 is
repeated on v1.5.2, and this PLAN's completion waits for it.

### Phase 7: run under `Invoke-Expression` (D13, R32 to R35)

Files added to scope: `scripts/install.ps1`, `scripts/install_ps1_test.py`, `scripts/installer_fixtures.py`,
`scripts/release_install_check.py`, `scripts/release_install_check_test.py`, `scripts/plants/0027-phase-7.json`,
`docs/guides/platform-installation.md`.

1. **Harness first (red).** Add `iex-latest`, `iex-whatif` and `iex-refused` to `install_ps1_test.py`. Each serves a copy
   of the installer whose two default URLs point at the fixture server, then runs
   `irm <base>/iex/install.ps1 | iex` in one PowerShell process, with `MCP_MAGICTOOLS_INSTALL_DIR` for the
   destination. `iex-latest` then prints the session's state (strict mode, `$ErrorActionPreference`, the installer's
   functions and `$Product`) and checks it. Run the new cases against the unchanged installer: `iex-latest` must fail
   with F13's error.
2. **Wrap (green).** Put the body of `install.ps1` in `& { … } @args`, indented one level, with a comment citing D13.
   No other change; `git diff -w` must show only the wrapper lines and the comment.
3. **Gate.** `release_install_check.py` runs a third ps1 run, `latest-iex`, the same way. `release_install_check_test.py`
   keeps passing; its `gate-refuses-pre-canonical-installer` case still fails the v1.5.0 installer.
4. **Plants** (`scripts/plants/0027-phase-7.json`): remove the wrapper so the body runs at top level again (caught
   by `iex-latest`); and drop the `@args` forwarding (caught by `canonical-pinned`, whose `-Version` is then lost).
5. **Docs.** `platform-installation.md` troubleshooting: the `$PSCmdlet` error means a release before v1.5.2; open a
   new PowerShell window and rerun the one-liner, or use the `[scriptblock]::Create` form.
6. **Checks.** The harness under `pwsh` on the macOS host, and under `pwsh` and `powershell` on the fleet Windows
   host; the gate's tests; PSScriptAnalyzer over `install.ps1` (no new findings); `ruff`; `make check-records`;
   `make markdownlint`. Commit, push, CI green on all three operating systems.
7. **Release.** The owner tags v1.5.2. In the tag run, `installer-check` passes with its `latest-iex` run before
   `publish`. Then Phase 6 step 2 is repeated on v1.5.2.

Exit: no blocker; R32 to R35 tested in both shells; both plants caught; CI green; v1.5.2 acceptance recorded.

## Verification

* Before staging: `sh -n` and `shellcheck -s sh` on `install.sh`, and the PowerShell harness under `pwsh`. No Go code
  changes, so no `gofmt` or golangci-lint run is needed unless a Go file is staged.
* Before every commit: `make check-records` and `make markdownlint`.
* The harness and `install_test.sh` are single-script runs, not heavy runs. They may stay on the session host, and
  run on the fleet Windows host for the Windows-only and `powershell` legs, from a scratch copy of the tree.
* Every new case is seen to fail, on today's script (RED) or on a plant in a scratch copy, before its phase closes.
  The handoff names the break and quotes the failure.

## Rollback

* Rollout: the fix reaches users only with v1.5.1 (MADR F8). v1.5.0 stays immutable and keeps the broken `install.ps1`, so a
  pinned `-Version 1.5.0` one-liner from a downloaded v1.5.1 installer is the path for anyone who needs v1.5.0
  exactly.
* Rollback is reverting this PLAN's commits and tagging a new patch. Reverting brings issue #1 back, so a rollback
  is only warranted if the new installers refuse a release from v1.1.0 on that they should install. The gate (D10)
  and the harness's R1 and R2 rows guard that. Refusing v1.0.3 in `install.ps1` is intended (MADR R21), not a
  reason to roll back.
* Commits land one per phase on `main`, after that phase's checks pass, committed and pushed by the owner (or by the
  agent when the owner authorises it for the session).

## Completion Criteria

* Every decided MADR row (R1 to R15, R19 to R30) has its named case, passing under `pwsh` on Linux and macOS, and
  under `pwsh` and `powershell` on Windows (R12 on Windows only). R31 is recorded from the v1.5.1 tag run.
* `installer-check` is in `ci.yml`, and `publish` waits for it.
* Every plant was caught, recorded in the Execution Record.
* CI runs the harness on Linux and Windows, and publishing depends on it.
* The docs no longer claim versioned assets or versioned manifests.
* Owner acceptance (Phase 4) is recorded and issue #1 is closed.
* `make check-records` and `make markdownlint` pass.

## Execution Record

### Rulings (2026-12-04)

The owner ruled on the hardening options: "as recommended, H3 first, then H1". H3 is Phase 4, H1 (for `install.ps1`
only) is Phase 5, and H2 is deferred. Two cases raised while D11 was drafted were also ruled:

* when the API cannot answer: fall back, but warn (D12);
* pinned releases older than v1.1.0: refuse (D11, MADR F12).

### Approval

2026-12-04: the owner accepted the MADR, approved this PLAN and said "proceed". The records were committed and pushed
as `6803fe5`.

### Phase 0, pass 1 (2026-12-04)

1. **Re-grounding.** `git diff --stat 21d6b4a 6803fe5 -- scripts .github docs/guides README.md` is empty, so every
   line in the Grounding Reference is where the MADR cites it.
2. **Release shape.** The latest release is still v1.5.0, and its `SHA256SUMS` names are
   `mcp-server-magictools-darwin-arm64`, `mcp-server-magictools-linux-amd64` and
   `mcp-server-magictools-windows-amd64.exe`, the canonical shape.
3. **Runner tools**, read from `actions/runner-images` (`images/ubuntu/Ubuntu2404-Readme.md` and
   `images/windows/Windows2025-Readme.md`) on 2026-12-04:
   * `ubuntu-24.04`: Python 3.12.3, PowerShell 7.6.10, PSScriptAnalyzer 1.25.0, shellcheck 0.9.0.
   * `windows-2025`: Python 3.12.10 (as `python`), PowerShell 7.6.10, PSScriptAnalyzer 1.25.0.

   Windows PowerShell 5.1 is not in the readme's tool list: it ships with Windows Server itself, and Actions'
   `shell: powershell` runs it. Phase 3's first CI run confirms it. Every tool is present, so no setup action is
   needed.
4. **Session and fleet tools.** On the session host: `pwsh` 7.7.0, `shellcheck`, `actionlint`, no
   PSScriptAnalyzer. On the fleet Windows host: `pwsh` with PSScriptAnalyzer 1.25.0, Windows PowerShell 5.1, and
   Python 3.14.

Exit: met. Lines re-grounded; shape unchanged; runner tools confirmed.

### Phase 1, pass 1 (2026-12-04)

**Step 1, RED.** New `scripts/install_ps1_test.py`, with the 15 cases R1 to R15. It builds the fixture binary from a
small Go program that writes a marker file when run; every case checks that the marker is absent, that no
`magictools-install-*` temporary directory is left, and that nothing mentions configuring or installing a service.
Run under `pwsh` 7.7.0 on the session host against the unchanged `install.ps1`:

```text
FAIL canonical-pinned: R1: exit 1, want 0; the fixture binary is not installed; output lacks 'mcp-server-magictools 9.9.9 installed'
FAIL canonical-latest: R2: exit 1, want 0; the fixture binary is not installed; output lacks '--version'
ok   legacy-pinned
FAIL both-forms: R4: exit 0, want a refusal; the existing target changed; output lacks 'ambiguous SHA256SUMS'
FAIL duplicate-canonical: R5: output lacks 'ambiguous SHA256SUMS'
FAIL decoy-only: R6: exit 0, want a refusal; something was installed; output lacks 'no checksum entry for mcp-server-magictools-windows-amd64.exe'
FAIL no-entry: R7: output lacks 'no checksum entry for mcp-server-magictools-windows-amd64.exe'
FAIL malformed-hash: R8: output lacks 'malformed SHA256SUMS entry for mcp-server-magictools-windows-amd64.exe'
FAIL mismatch: R9: output lacks 'checksum mismatch'
FAIL uppercase-hash: R10: exit 1, want 0; the fixture binary is not installed
FAIL reinstall: R11: first install: exit 1, want 0; ...
SKIP prev-running: needs Windows (R12)
ok   whatif
ok   download-missing
ok   arm64-refused
4 passed, 10 failed, 1 skipped (pwsh, install.ps1)
```

The canonical cases fail with the issue's own error (`no checksum entry for mcp-server-magictools-windows-amd64-* in
SHA256SUMS`). R1, R2, R4, R5, R6 and R8, the rows the step names, all fail. On the fleet Windows host, `prev-running`
also fails against the unchanged script, but for the same reason: it never reaches the `.prev` code. The R12 path is
shown failing by its plant below.

**Step 2, GREEN.** `install.ps1`:

* `Resolve-ProductVersion` is replaced by `Select-ChecksumEntry` (D1 to D3: whole-name `-ceq` against the canonical
  name, `-cmatch` against the strict legacy pattern, exactly one candidate, 64 hexadecimal characters),
  `Confirm-Checksum` and `Get-VersionLabel` (D4).
* The final line reports the version, or "(the latest release) … run 'mcp-server-magictools --version' to see its
  version".
* The `.prev` removal now surfaces its error and stops with D5's message before the target is moved.

**Step 3, runs.**

* Session host, `pwsh`: 14 passed, 0 failed, 1 skipped (R12).
* Fleet Windows host, from a scratch copy: `pwsh`, 15 passed; `powershell` (Windows PowerShell 5.1), 15 passed.

**Step 4, plants** (`scripts/plants/0027-phase-1.json`, run with `run-on-host --need windows`):

```text
CAUGHT selector back to a substring match: FAIL decoy-only: R6: exit 0, want a refusal; something was installed; ...
CAUGHT ambiguity check removed (both forms): FAIL both-forms: R4: exit 0, want a refusal; the existing target changed; ...
CAUGHT ambiguity check removed (duplicate canonical): FAIL duplicate-canonical: R5: exit 0, want a refusal; ...
CAUGHT hash pattern check removed: FAIL malformed-hash: R8: output lacks 'malformed SHA256SUMS entry for ...'
CAUGHT version taken from a canonical name: FAIL canonical-latest: R2: output lacks '--version'; final line 'install: mcp-server-magictools mcp-server-magictools-windows-amd64.exe installed to ...'
CAUGHT checksum compare made case-sensitive: FAIL uppercase-hash: R10: exit 1, want 0; the fixture binary is not installed
CAUGHT .prev removal back to SilentlyContinue: FAIL prev-running: R12: output lacks 'still running'; output lacks 'service stop'; output lacks 'update'
7/7 plants caught
```

**Step 5, checks.**

* PSScriptAnalyzer 1.25.0 (fleet Windows host) on the new `install.ps1` reports four warnings:
  `PSAvoidUsingWriteHost` twice, `PSReviewUnusedParameter` (`BaseUrl`, which `Get-UrlDir` reads) and
  `PSAvoidOverwritingBuiltInCmdlets` (`Write-Log`). The unchanged script reports the same four. A fifth,
  `PSUseShouldProcessForStateChangingFunctions`, appeared when D5 was a separate `Remove-PreviousBackup` function.
  It went away when that code was inlined in the `ShouldProcess` block that is its only caller.
* `ruff check scripts/install_ps1_test.py`: all checks passed.
* `scripts/plant.py`: ruff reports `SIM401` and `EXE001`, as it does on the committed `plant.py`.
* Every plant file, the four from 0026 and the new one, loads under the changed `plant.py`.

**Deviations (2026-12-04).**

* `scripts/plant.py` gains a "command" case type. Step 4 names it, but it ran only `go test`. A command case runs an
  argument list from the scratch copy (`{python}` is the running interpreter), and is caught when the command exits
  non-zero and prints a line beginning `FAIL <case>`. Go cases are unchanged.
* The first run of the plants caught 6 of 7. The plant "checksum compare made case-sensitive" removed
  `ToLowerInvariant()`, but PowerShell's `-ne` already ignores case, so it broke nothing: a mistake in the plant, not
  a gap in the harness. It now also makes the comparison `-cne`, and is caught.
* D5's code is inlined rather than kept as a function, for the analyzer finding above. Behaviour is unchanged, and
  all three runs were repeated after the change.

Exit: met. No blocker; R1 to R15 tested for `install.ps1` (R12 on Windows); every plant caught; the before and after
output recorded.

Committed and pushed as `3110c9f`; CI passed on it.

### Phase 2, pass 1 (2026-12-04)

**Step 1, RED.** `install_test.sh` gains a `mk_manifest` fixture (the canonical-shape release, served pinned and as
latest, one argument per manifest line) and the six named cases. Run against the unchanged `install.sh` on the
session host:

```text
  FAIL   canonical pinned reports version
  FAIL   canonical latest reports no file name
  FAIL   canonical latest names the latest release
  FAIL   canonical latest points at --version
  FAIL duplicate canonical exits 2
  FAIL   duplicate canonical is ambiguous
  FAIL   duplicate canonical leaves the install untouched
  FAIL   malformed hash is named
  FAIL uppercase hash installs
41 passed, 9 failed
```

R1, R2, R5, R8 and R10 fail. R6 ("decoy line is no entry") passes, as the MADR's Confirmation expects, and its plant
below shows it can fail. R1 fails because a pinned install with a canonical manifest also printed the file name as
the version.

**Step 2, GREEN.** `verify_and_resolve` in `install.sh`:

* selects candidates with `awk` field equality (`$2 == c`, or the legacy prefix followed by a strict `X.Y.Z`);
* counts them, refusing zero ("no checksum entry for <name> in SHA256SUMS") and refusing more than one ("ambiguous
  SHA256SUMS: N entries for <name>; refusing to choose");
* checks the hash against `^[0-9a-fA-F]{64}$` ("malformed SHA256SUMS entry for <name>");
* lowercases both hashes with `awk`'s `tolower`, since the test stubs provide no `tr`;
* sets `RESOLVED_VER` per D4.

The final line reports the version, or "(the latest release) … run 'mcp-server-magictools --version' to see its
version". The unneeded `.exe` strip is gone: `install.sh` serves only Linux and macOS.

**Step 3, runs.**

* Session host (macOS): `sh scripts/install_test.sh`, 50 passed, 0 failed.
* Linux (`run-on-host --need linux`): 50 passed, 0 failed.
* `sh -n scripts/install.sh` and `shellcheck -s sh scripts/install.sh scripts/install_test.sh`: exit 0, no findings.
  The script still ends with `main "$@"`.

**Step 4, plants** (`scripts/plants/0027-phase-2.json`), on the session host and again on Linux, with the same
result:

```text
CAUGHT exact name match becomes an index match: FAIL decoy line is no entry (exit 2)
CAUGHT exactly-one check loosened to at-least-one: FAIL duplicate canonical is ambiguous
CAUGHT hash pattern check removed: FAIL malformed hash is named
CAUGHT lowercasing of the manifest hash removed: FAIL uppercase hash installs
CAUGHT version taken from a canonical name: FAIL canonical latest reports no file name
5/5 plants caught
```

The plant "exactly-one check loosened" still exits 2: the two hashes then fail the comparison as a pair. It is
caught by the message check, which is why the case asserts the message as well as the exit status.

**Deviation (2026-12-04).** `plant.py`'s command mode now matches `FAIL <case>` with runs of whitespace collapsed,
because `install_test.sh` indents its result lines and pads its sub-check names. The Phase 1 plants were re-run on
the fleet Windows host after this change: 7/7 caught.

Exit: met. No blocker; the POSIX rows tested; every plant caught.

Committed and pushed as `1e248c0`.

### Phase 3, pass 1 (2026-12-04)

**Step 1, CI.**

* The `go` job gains "Installer (PowerShell harness, pwsh)", after "Installer (POSIX)":
  `python3 scripts/install_ps1_test.py --shell pwsh`.
* In `go-native`, "Installer (PowerShell dry run)" is replaced by two Windows-only steps running the harness under
  `--shell pwsh` and `--shell powershell`. The harness's `whatif` case keeps the old step's two checks: no
  configure or service-install wording, and the default `Programs\magictools` directory.
* The `release` job's `needs` already list `go` and `go-native`, so no `needs` change was made.

**Step 2.** `actionlint .github/workflows/ci.yml`: exit 0, no findings.

**Step 3, docs** (`platform-installation.md`):

* "Manual verified download" now lists the exact names and the one manifest, notes the versioned names before
  v1.1.0, and gives a verify command for each OS. Each command was run against the v1.5.0 assets on 2026-12-04:
  * Linux, `sha256sum -c --ignore-missing SHA256SUMS`: `mcp-server-magictools-linux-amd64: OK`;
  * macOS, `grep … | shasum -a 256 -c`: `mcp-server-magictools-darwin-arm64: OK`;
  * Windows, the `Get-FileHash` lines: `OK`.
* It states what a same-origin checksum does not prove.
* The installer paragraphs say each verifies against a single manifest entry, and that `install.ps1` runs under
  PowerShell 7 and 5.1.
* "Upgrade or remove" explains the running-`.prev` refusal and its remedies (MADR F7, D5).
* "Troubleshooting" names the three manifest refusals and the `.prev` message.

`README.md` and `getting-started.md` say only that the installer verifies `SHA256SUMS` and places the binary, which is
still true, so they are unchanged. The `1.0.3` examples move in Phase 5, with the change that refuses that release.

**Step 4.** The PowerShell harness has not run on Linux outside CI: the Linux fleet host has no `pwsh`. The
`ubuntu-24.04` runner's PowerShell 7.6.10 (Phase 0) is that run. Its result on this phase's commit is the Linux
evidence, recorded below.

**Step 5, CI on `422f0e9`** (run `47415745613`): success. Every job passed, and the installer steps reported:

```text
Go (linux/amd64)   Installer (POSIX)                      50 passed, 0 failed
Go (linux/amd64)   Installer (PowerShell harness, pwsh)   14 passed, 0 failed, 1 skipped (pwsh, install.ps1)   [R12: needs Windows]
Go (windows/amd64) Installer (PowerShell harness, pwsh)   15 passed, 0 failed, 0 skipped (pwsh, install.ps1)
Go (windows/amd64) Installer (PowerShell harness, 5.1)    15 passed, 0 failed, 0 skipped (powershell, install.ps1)
```

The Windows PowerShell 5.1 leg confirms that `windows-2025` runs `powershell` (Phase 0's open point).

Exit: met. CI is green with the new steps running and passing; the docs state no more than the installers do.
Committed and pushed as `422f0e9`.

### Phase 4, pass 1 (2026-12-04)

**Step 1, refactor.** The fixture server (`serve`, which records the paths requested), `sha256_hex`, `sha256_file`
and `powershell_argv` (with its own `ShellNotFound` exception) move to `scripts/installer_fixtures.py`. Re-run of
`install_ps1_test.py --shell pwsh` on the session host: the same 14 passed and 1 skipped as before.

**Step 2, RED on a real broken release.** New `scripts/release_install_check.py`. The v1.5.0 assets were downloaded
and the gate was run with v1.5.0's own `install.ps1`.

* Session host, `pwsh`: exit 1.

  ```text
  FAIL ps1/pwsh pinned: the installer exited 1; nothing was installed at mcp-server-magictools.exe; output ended:
         ...
            | no checksum entry for mcp-server-magictools-windows-amd64-* in SHA256SUMS
  FAIL ps1/pwsh latest: the installer exited 1; nothing was installed at mcp-server-magictools.exe; ...
  ```

* Fleet Windows host: `red pwsh exit=1` and `red powershell exit=1`, with the same error.

**Step 3, GREEN.** In a copy of the v1.5.0 directory with this PLAN's `install.ps1` and `install.sh`:

* `ok   ps1/pwsh pinned` and `ok   ps1/pwsh latest` on the session host;
* the same under `pwsh` and `powershell` on the fleet Windows host;
* `ok   sh pinned` and `ok   sh latest` (darwin-arm64) on the session host.

v1.5.0's own `install.sh` also passes: its only defect was the version line (MADR F6).

**Step 4, the gate's tests and plants.**

* New `scripts/release_install_check_test.py` stages fixture releases (fake binaries that are never run, a
  `SHA256SUMS` over them, one installer) and checks three verdicts per installer:
  * `gate-accepts-good-release`;
  * `gate-refuses-pre-canonical-installer`: `install.ps1` at `21d6b4a` (the one v1.5.0 shipped) and `install.sh` at
    `bcd1ac5`, read from git history; the gate must fail it, saying "the installer exited";
  * `gate-checks-installed-hash`: the staged installer's checksum check removed and the binaries tampered after
    `SHA256SUMS` was written; the gate must fail it, saying "is not the SHA256SUMS entry".
* Runs: session host (sh and ps1, `pwsh`) 6 passed. Fleet Windows host through `run-on-host`, ps1 under `pwsh` 3
  passed and under `powershell` 3 passed.
* Plants (`scripts/plants/0027-phase-4.json`), session host:

  ```text
  CAUGHT gate checks only the installer's exit status: FAIL gate-checks-installed-hash/sh: the gate exited 0, want 1 (a failed run):
  CAUGHT gate runs the repository's installer, not the staged one: FAIL gate-refuses-pre-canonical-installer/sh: the gate exited 0, want 1 (a failed run):
  2/2 plants caught
  ```

  The first run of the second plant was "caught" for the wrong reason: `plant.py`'s scratch copy has no `.git`, so
  reading the old installer failed before the gate ran. The test now takes `--history-repo`, `plant.py` passes the
  source tree as `{repo}` (read only), and the re-run above is caught because the planted gate passed a release it
  must fail.

**Step 5, CI.**

* New tag-only job `installer-check`, with `needs: [go, release]` and three legs:
  * `ubuntu-24.04`, `install.sh`;
  * `windows-2025`, `install.ps1` under `pwsh`;
  * `windows-2025`, `install.ps1` under `powershell`.

  Each leg checks out the repository for the gate, downloads the `magictools-release-<tag>` artifact (the
  `download-artifact` SHA `ci.yml` already pins) and runs the gate on it.
* `publish.needs` is `[release, installer-check]`.
* The `go` job also runs `release_install_check_test.py`, on every push, with the git history its `fetch-depth: 0`
  checkout provides.
* `actionlint`: exit 0.

**Step 6, residual risk.** `installer-check` runs only on a tag, so its first real run is v1.5.1 (MADR R31). If it
fails there because of a workflow mistake, `publish` does not run and nothing is published; the fix then ships under
the next patch tag. Its script, tests and plants are exercised on every push by the `go` job's gate-test step.

**Deviations (2026-12-04).**

* `scripts/release_install_check_test.py` and its CI step are new. Step 4's plants break the gate itself, and need a
  test of the gate to fail. The PLAN named only the plants.
* The gate does not check that the binary was never run. It installs the real release binaries, which carry no
  marker. Never running a download is the installers' rule, tested by the harness's marker (Phase 1). The gate itself
  never runs a binary.
* `plant.py` gains the `{repo}` placeholder (Step 4).
* The CI job has three legs, one per installer and shell, rather than two runners with two shells in one step, so a
  failure names its shell.

Exit: met. No blocker; R20 shown failing on the v1.5.0 assets and passing with the fixed installers, on both hosts
and under both shells; both plants caught; the job is in `ci.yml`, and `publish` waits for it.

Committed and pushed as `2bc6cb3`. CI passed on it (run `47417356505`); its Linux job's gate-test step printed the
six `ok` lines and `6 passed, 0 failed`.

### Phase 5, pass 1 (2026-12-04)

**Step 1, RED.**

* `installer_fixtures.py` gains `ApiFixture`, `release_record` and `closed_port_url`. `serve` answers `/api/...`
  with the fixture record (or a chosen status and headers) and records each `Authorization` header.
* Every harness case now runs with a fixture API, from a record built from the files it serves. 19 cases are added
  for D11 and D12:
  * `legacy-fallback` (R3);
  * `api-tag-directory` (R19);
  * `api-not-immutable` and `api-pre-canonical-pin` (R21);
  * `api-draft` and `api-prerelease` (R22);
  * `api-tag-missing` (R23);
  * `api-asset-missing` and `api-asset-not-uploaded` (R24);
  * `api-digest-mismatch` (R25);
  * `api-digest-absent` (R26);
  * `api-rate-limited` and `api-rate-limited-429` (R27);
  * `api-unreachable` (R28);
  * `api-server-error` and `api-forbidden` (R29);
  * `api-token-sent`, `api-github-token-sent`, `api-token-not-leaked` and `api-token-foreign-host` (R30).
* `canonical-latest` (R2) now expects the release's tag version.
* The harness passes `-ApiUrl` only to an installer that declares it, so the Phase 3 script fails on what it lacks,
  not on an unknown parameter.

Against the Phase 3 `install.ps1`, under `pwsh` on the session host:

```text
FAIL canonical-latest: R2: output lacks 'mcp-server-magictools 9.9.9 installed'
FAIL legacy-fallback: R3: output lacks 'could not be used'
FAIL api-tag-directory: R19: the API's latest release was not asked for (requests: ['/latest/download/SHA256SUMS', ...
FAIL api-not-immutable: R21: exit 0, want a refusal; something was installed; output lacks 'is not immutable'
FAIL api-pre-canonical-pin: R21: output lacks 'v1.0.3 is not immutable'
FAIL api-draft / api-prerelease / api-tag-missing / api-asset-missing / api-asset-not-uploaded / api-digest-mismatch:
     exit 0, want a refusal; ...
FAIL api-rate-limited / api-rate-limited-429 / api-unreachable: output lacks 'could not be used'
FAIL api-server-error / api-forbidden: exit 0, want a refusal; ...
FAIL api-token-sent / api-github-token-sent: the API received no bearer token (Authorization headers: [])
FAIL api-token-not-leaked: exit 0, want a refusal; ...
FAIL api-token-foreign-host: the API was never reached, so the foreign-host case proves nothing
13 passed, 21 failed, 1 skipped (pwsh, install.ps1)
```

`api-digest-absent` also failed in that run, but for the wrong reason: it rejected any `WARNING`, which the PATH
notice prints. It now rejects only the fallback warning and the words "GitHub's digest". A second false failure,
after GREEN, came from the case's temporary directory name containing "digest". That is why the check names the
phrase, not the word.

**Step 2, GREEN.** `install.ps1` gains:

* `-ApiUrl`, defaulting to `https://api.github.com/repos/maccavelli/mcp-server-magictools`;
* `Resolve-Release` (D11);
* `Get-ApiFailure`, which reads the status and `X-RateLimit-Remaining` from Windows PowerShell 5.1's
  `WebException` and PowerShell 7's `HttpResponseException`;
* `Write-ApiFallback` (D12);
* `Test-TokenAllowed`;
* `Confirm-GitHubDigest`.

Downloads come from `<BaseUrl>/download/<tag>/` once a release is resolved, and the version reported is the tag's.
MADR Amendment A1 records three details: the exact token host, non-SHA-256 digests, and the omitted `Accept`
header.

**Step 3, the gate.** `release_install_check.py` serves a record built from the staged files, and passes `-ApiUrl`
to an `install.ps1` that declares it. Session host results:

* the v1.5.0 assets with this `install.ps1`: `ok` pinned and latest;
* with v1.5.0's own `install.ps1`: still `FAIL`;
* `release_install_check_test.py`: 6 passed.

**Step 4, runs.**

* Session host, `pwsh`: 34 passed, 0 failed, 1 skipped (R12).
* Fleet Windows host (`run-on-host`): `pwsh` 35 passed, `powershell` 35 passed.
* `release_install_check_test.py` on the fleet Windows host: `pwsh` 3 passed, `powershell` 3 passed.
* PSScriptAnalyzer: the same four warnings as before. Line 23 is still `BaseUrl`, which a function reads.

**Step 5, plants.** `scripts/plants/0027-phase-5.json`, on the session host and again on the fleet Windows host,
with the same result:

```text
CAUGHT immutability check removed: FAIL api-not-immutable: ...
CAUGHT draft check removed: FAIL api-draft: ...
CAUGHT prerelease check removed: FAIL api-prerelease: ...
CAUGHT upload-state check removed: FAIL api-asset-not-uploaded: ...
CAUGHT digest check removed: FAIL api-digest-mismatch: ...
CAUGHT fallback on any error: FAIL api-server-error: ...
CAUGHT fallback on any 403, rate-limited or not: FAIL api-forbidden: ...
CAUGHT fallback on 404 for a pinned tag: FAIL api-tag-missing: ...
CAUGHT token sent to any host: FAIL api-token-foreign-host: R30: the token was sent to a host other than api.github.com or 127.0.0.1
CAUGHT token printed in an API error: FAIL api-token-not-leaked: R30: the API token appears in the output
CAUGHT downloads from latest/download after resolving a tag: FAIL api-tag-directory: R19: fetched outside /download/v9.9.9/: ['/latest/download/SHA256SUMS', ...
11/11 plants caught
```

The Phase 1 plants, re-run on the fleet Windows host against this script, were also all caught: 7/7. The first
Windows attempt at the Phase 5 plants ran nothing: `run-on-host`'s copy failed on an SSH transport warning, with
exit 75 and `"ran":false`. The retry ran them.

**Step 6, docs** (`platform-installation.md`):

* the PowerShell installer's release check;
* the rate limit, the fallback warning, and `GH_TOKEN`/`GITHUB_TOKEN`, sent only to the API or the test address;
* the refusal messages in "Troubleshooting";
* the v1.0.3 refusal;
* both pinned examples moved from `1.0.3` to `1.4.0`.

**Deviations (2026-12-04).**

* There are 11 plants, not the 6 the step names. The extra five cover the draft, prerelease and upload-state
  checks, the rate-limit header check and the token never being printed.
* There are four cases beyond the rows' named cases: `legacy-fallback` (R3), `api-rate-limited-429` (R27),
  `api-forbidden` (R29) and `api-github-token-sent` (R30).
* The Phase 1 plant "version taken from a canonical name" now targets `api-rate-limited`, the unpinned fallback
  path. With an API, `canonical-latest` reports the tag, so it no longer passes through `Get-VersionLabel`.
  `api-rate-limited` also gained the no-file-name check on its final line.

Exit: met. No blocker; R19 and R21 to R30 tested under both shells; every plant caught; the gate passes with API
resolution.

Committed and pushed as `ec3a7f1`. CI run `47423105043`:

* **Linux job:** the harness under `pwsh`, 34 passed and 1 skipped; `install_test.sh`, 50 passed; the gate tests,
  6 passed.
* **Windows job:** the harness, 35 passed under `pwsh` and 35 under `powershell`.
* **macOS job:** failed once, in a test this PLAN does not touch:

  ```text
  --- FAIL: TestOSTableEscalationKillsTermIgnoringChild (2.14s)
      table_test.go:236: Escalate = false, no such process; want true, nil
  FAIL    github.com/maccavelli/mcp-server-magictools/internal/proctable    2.440s
  ```

  `internal/proctable` last changed in `f76a399`, and the test passed on the five runs before this one. The re-run
  of the failed job passed, and the run's conclusion is success.

**Follow-up (not in this PLAN's scope).** `TestOSTableEscalationKillsTermIgnoringChild` is flaky on the macOS runner.
It runs the real 2-second escalation against a real child, and here the child was already gone when the escalation
sent its kill. It belongs to that package's own record.

*Update (2026-12-04):* the cause was a race in `signalGroupAndPID`, not slow timing. It is fixed under
[0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md](0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md).

### Phase 6, pass 1: the v1.5.1 tag run (2026-12-05)

The owner pushed `v1.5.1` at `1b64528` (the 0027 work plus
0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md). Run 47456100571 concluded
`success`; every job passed:

| Job | Result | Started | Completed |
| :--- | :--- | :--- | :--- |
| Go (linux, darwin, windows) | success | | |
| Smoke (darwin/arm64, windows/amd64) | success | | |
| Publish Release assets (stages the files as an artifact; publishes nothing) | success | 00:45:18Z | 00:45:29Z |
| Installer check (linux install.sh) | success | 00:45:32Z | 00:45:51Z |
| Installer check (windows install.ps1 pwsh) | success | 00:45:32Z | 00:45:52Z |
| Installer check (windows install.ps1 powershell) | success | 00:45:31Z | 00:45:54Z |
| Publish self-update release / publish | success | 00:45:56Z | 00:46:20Z |

**R31 decided and observed:** the publish job started after all three installer checks had passed. The release is
published, not a draft or prerelease, and the release API reports `immutable: true`. Its assets are `install.ps1`,
`install.sh`, `mcp-server-magictools-darwin-arm64`, `mcp-server-magictools-linux-amd64`,
`mcp-server-magictools-windows-amd64.exe` and `SHA256SUMS`.

Still open: the owner's acceptance on Windows (the issue #1 one-liner, `-Version 1.4.0`, `-Version 1.0.3`) and closing
issue #1. This PLAN stays `in-progress` until those are recorded.

### Phase 6, pass 1: owner acceptance of v1.5.1 (2026-12-05)

The issue #1 one-liner failed on the owner's Windows machine:

```text
Invoke-Expression: The variable '$PSCmdlet' cannot be retrieved because it has not been set
```

Recorded as the deviation under Phase 6 and as MADR Amendment A2. The owner ruled "Wrap the body" (D13).

### Phase 7, pass 1 (2026-12-05)

**Reproduction.** A probe script with the installer's header, strict mode and a `$PSCmdlet.ShouldProcess` call gave
F13's error through `Invoke-Expression` under PowerShell 7.7 (macOS host) and Windows PowerShell 5.1 (fleet Windows
host). It worked as a file and through `[scriptblock]::Create`. `$MyInvocation` under `Invoke-Expression` held the
calling command (103 characters), not the script (F17). A second probe, with the body wrapped in `& { … } @args`,
passed all seven invocation styles in both shells and left the session clean (F19).

**Red.** `iex-latest`, `iex-whatif` and `iex-refused` were added to `install_ps1_test.py` and run against the
unchanged installer under `pwsh` on the macOS host:

```text
FAIL iex-latest: R32: exit 1, want 0; the fixture binary is not installed; ...
       Invoke-Expression: The variable '$PSCmdlet' cannot be retrieved because it has not been set.
ok   iex-whatif
ok   iex-refused
```

`iex-whatif` and `iex-refused` pass on the old installer: both stop before line 307.

**Wrap.** A scripted edit put everything from `[CmdletBinding(…)]` on inside `& { … } @args`, indented one level,
with a comment citing D13. The bodies and terminators of the three here-strings stay at column 0.
`git diff -w --stat scripts/install.ps1` reports `7 insertions(+)`: the five comment lines, `& {` and `} @args`.

**Gate.** `release_install_check.py` adds a `latest-iex` run for `install.ps1`. `release_install_check_test.py` adds
`gate-runs-the-one-liner`: `install.ps1` as v1.5.1 shipped it (`1b64528`) must fail the gate's `latest-iex` run while
its `pinned` and `latest` file runs pass. The shared helpers `iex_installer_text` and `iex_argv` are in
`installer_fixtures.py`. The served copy's default URLs must each occur exactly once, or the run fails as an
installer-shape error.

**Plants** (`scripts/plants/0027-phase-7.json`), macOS host under `pwsh`, and the fleet Windows host under `pwsh`:

```text
CAUGHT wrapper removed (body back at top level): FAIL iex-latest: R32: exit 1, want 0; ...
CAUGHT @args no longer forwarded: FAIL canonical-pinned: R1: exit 1, want 0; the fixture binary is not installed; ...
2/2 plants caught
```

The second plant also points the default URLs at a closed local port, so the experiment stays offline. A control
with only that URL change, and `@args` kept, was not caught (`canonical-pinned passed with the plant in place`). So the
catch comes from the lost `@args`.

**Checks.**

* `install_ps1_test.py`: macOS host `pwsh`, 37 passed, 1 skipped (`prev-running`, Windows only); fleet Windows host
  `pwsh`, 38 passed; fleet Windows host `powershell` (5.1), 38 passed.
* `release_install_check_test.py`: macOS host (sh and ps1 under `pwsh`), 7 passed; fleet Windows host (ps1 under
  `powershell`), 4 passed.
* PSScriptAnalyzer 1.25.0 on the fleet Windows host: 4 findings on HEAD's installer and the same 4 on the wrapped one
  (`PSAvoidUsingWriteHost` twice, `PSReviewUnusedParameter`, `PSAvoidOverwritingBuiltInCmdlets`), each six lines
  lower. No new findings.
* `ruff check` over the four changed scripts: `All checks passed!`.
* `make check-records` and `make markdownlint`: pass.

R32, R33 and R34 are tested in both shells; R35 by the 35 existing cases in both shells. CI and the v1.5.2 tag run are
recorded below when they finish.

**CI** (run 47460417247, commit `8883775`): conclusion `success`; the Go jobs on Linux, macOS and Windows passed.
Harness totals from the log: Windows `38 passed, 0 failed, 0 skipped` under `pwsh` and under `powershell`; Linux
`37 passed, 0 failed, 1 skipped (pwsh, install.ps1)`, `install_test.sh` `50 passed, 0 failed`, and the gate's tests
`7 passed, 0 failed`. Tag-only jobs skipped. Next: the owner tags v1.5.2 (Phase 7 step 7).

### Phase 7, pass 1: the v1.5.2 tag run (2026-12-05)

The owner pushed `v1.5.2` at `0d2d56d` (the Phase 7 fix, `8883775`, plus its CI record). Run 47462016395 concluded
`success`; every job passed:

| Job | Result | Started | Completed |
| :--- | :--- | :--- | :--- |
| Go (linux, darwin, windows) | success | 01:32:43Z | 01:37:09Z |
| Smoke (darwin/arm64, windows/amd64) | success | 01:37:12Z | 01:37:23Z |
| Publish Release assets (stages the files as an artifact; publishes nothing) | success | 01:37:25Z | 01:37:40Z |
| Installer check (linux install.sh) | success | 01:37:42Z | 01:37:49Z |
| Installer check (windows install.ps1 pwsh) | success | 01:37:42Z | 01:38:00Z |
| Installer check (windows install.ps1 powershell) | success | 01:37:42Z | 01:38:02Z |
| Publish self-update release / publish | success | 01:38:05Z | 01:38:34Z |

Each Windows installer check logged `ok` for its `pinned`, `latest` and `latest-iex` runs, for example
`ok   ps1/powershell latest-iex mcp-server-magictools-windows-amd64.exe`. **R31** held again: publish started after
all three installer checks had passed. The release API reports v1.5.2 as published, not a draft or prerelease, and
`immutable: true`, with the same six assets as v1.5.1.

### Phase 6, pass 2: owner acceptance of v1.5.2 (2026-12-05)

The owner repeated Phase 6 step 2 on Windows against v1.5.2 and reported:

* the issue #1 one-liner installed version `1.5.2`;
* `./install.ps1 -Version 1.4.0` ran and installed;
* `./install.ps1 -Version 1.0.3` failed, as MADR R21 intends.

Issue #1 was closed as completed on 2026-12-05. Its closing comment names v1.5.1 (canonical `SHA256SUMS`) and
v1.5.2 (the one-liner under `Invoke-Expression`) as the fixes, and notes the release gate's `latest-iex` run.

Every exit criterion of Phases 6 and 7 is met. This PLAN is `implemented`. The follow-ups stay open: the 13 findings
of the whole-module Windows lint, and
[0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md](0028-PLAN-signal-the-pid-before-its-group-so-a-reaped-target-is-not-an-error.md)'s
untested other group members (its MADR's R5).
