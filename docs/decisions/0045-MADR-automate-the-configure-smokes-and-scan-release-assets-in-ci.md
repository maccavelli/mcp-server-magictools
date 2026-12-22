---
status: accepted
date: 2026-12-21
decision-makers: repository owner
consulted: "the CI workflow, records 0001, 0002, 0041 and 0042, the smoke tooling under `scripts/magictools_smoke/`, the configure, init, serve and update commands, the LLM pool, go-llmprovider-sdk v1.35.0's wizard and go-selfupdate-lib v1.26.3 in the module cache, govulncheck v1.11.0's source in the module cache, the available-dev-hosts skill, `gh repo view` and `gh api` (read-only), all read on 2026-12-11 at HEAD `2508239`; the missing-case review of pass 1 (verdict NOT READY, blockers B1 to B8) and the owner's rulings on its questions Q1 to Q5, both 2026-12-11; two scratch govulncheck probes of 2026-12-11 (E10); the delta review of pass 2 with its probes of the same day (E10) and the owner's rulings on V6 and K1, 2026-12-11; the build's Phase 2 queries of the Windows laptop and the owner's ruling on the route for the build's plants (I3, pass 4), 2026-12-11; pass 5 (2026-12-13, at HEAD `26f2a04`): the failed-job log of CI run 49147661029 on `a663080`, the harness, the configure writer, the service commands, pterm v0.12.83 and go-llmprovider-sdk v1.35.0 in the module cache, the available-dev-hosts skill, and the owner's two rulings of 2026-12-13 (O1, O2); pass 5, record pass 2 (2026-12-13, at HEAD `26f2a04`): the owner's rulings on L20 to L23 (the pass 5 review), go-llmprovider-sdk v1.35.0's local-server discovery and Ollama descriptor in the module cache, the backplane's generate route and the IPC auth file; pass 5, record pass 3 (2026-12-13, at HEAD `688a5b2`): the missing-case review of record pass 2 (M1 to M12, C1 to C4) and the owner's rulings on its questions Q1 to Q3, the dev-host scripts `run-heavy` and `run-on-host` (read-only), dotfiles `0047-MADR-local-container-sandboxes-for-dev-host-test-runs.md`, and this module's service status, Windows task, IPC, LLM pool, configuration store and `scripts/plant.py`"
informed: "the owner, whose live service runs an installed build of this server; the fleet coordinator"
---

# Run the nine configure smokes and a vulnerability scan of every release asset in CI, and withdraw the owner's manual release steps

## Context and Problem Statement

The owner, 2026-12-11: "why am i having to manually run all of the smokes when most of them can be scripted and automated
as part of pre-release testing? also why am I having to run go version, govulncheck manually after the damn release is
built? are we not validating releases in CI for magictools project?" Then, on the coordinator's three options: "New
record: automate both (Recommended)": run the nine configure smokes in CI (Linux and macOS, with any genuinely interactive
Windows-console step named and justified), add `govulncheck -mode=binary` on each release asset to the release job, and
remove record 0042's manual owner step by a dated amendment; v1.7.0 waits for this record. The standing ruling applies:
"There is no need for backwards compatibility engineering".

Pass 1 of this record was reviewed for missing cases on 2026-12-11 (verdict NOT READY: eight blockers, ten missing
cases). The owner ruled the review's five questions the same day; each ruling is a decided row below (R5, V1, V3, V5,
I3, X1). Pass 2 closed every blocker and missing case as a decided or out-of-scope row and opened two rows the review's facts led
to (V6, K1). A delta review of pass 2 found it ready except those two rows; the owner ruled both the same day (V6, K1
below), and pass 3 recorded the rulings and four minor fixes (M1 to M4 of that review). Pass 4 (2026-12-11, during the
build) records a fact the build found and the owner's ruling on it: the Windows laptop runs a live MagicTools service
(E8, amended), so I3 is decided anew and no agent runs a built binary of this module anywhere; the plants and the
green run move to CI on throwaway branches the owner pushes (I3, P1, C7). No row is open.

**Pass 5 (2026-12-13), proposed.** CI run 49147661029 on `main` (`a663080`) was the first time the smokes met a real
built binary; the plant branches' runs had been cancelled. The Go jobs and Smoke (windows) passed; Smoke (linux) and
Smoke (darwin) failed six cases (E12). The owner ruled the same day that the smokes run in GitHub Actions only on a tag
push and pass locally on three hosts before a push, and that the local gate stops the live service around the run (O1,
O2). The pass-5 state table below records those rulings and the rows that follow from them; it changes C1, C3, I3, P1
and S1, each annotated in place. Four of its rows were open, so the record is `proposed` again; the rows accepted on
2026-12-11 are built (`2f795ed`) and stand except where a pass-5 row amends them. The owner ruled three of them the same day
("Owner rulings (pass 5 review)" below): L21, L22 and L23 as recommended. On L20 the owner chose configurable discovery
in go-llmprovider-sdk and a live-provider family of smokes, but that choice rested on a wrong premise: this module never
turns on the SDK's local-server discovery, so a live Ollama meets the smokes through the Ollama provider's pre-filled
default endpoint, not through discovery (E16). L20 was reopened on how the redirect reaches this module, and the owner
ruled it the same day: discovery endpoints from go-llmprovider-sdk 0102 (`v1.36.0`), and a separate magictools record
that turns discovery on and supplies the test-mode endpoint; and L20k: the SDK wizard marks unsupported servers (L20,
L20a to L20l; E16, E17). No row is open; the amendment stays `proposed` until the owner accepts it.

**Pass 5, record pass 3 (2026-12-13), proposed.** A missing-case review of record pass 2 found three blockers (M1 to
M3), nine more missing cases (M4 to M12) and four contradictions (C1 to C4). The owner ruled its three questions the
same day (O3 to O5, "Owner rulings (pass 5, record pass 3)" below): dotfiles 0047's `run-on-host --no-wsl` lands before
any pass-5 work; a separate magictools record makes the Windows pipe name overridable; the restore runs detached from
the gate. Every finding is a decided row of the third pass-5 table below. This is the third record pass of one
amendment, which the coordinator reports to the owner as a record failure. No row is open; the amendment stays
`proposed`.

**Evidence index.** Read on 2026-12-11 at HEAD `2508239`. The tree held the owner's uncommitted work (an untracked 0044
MADR and 0043 report, an unstaged 0035 MADR edit, unstaged `docs/README.md` rows), not read for this record.

- **E1, what CI validates today [read].** `.github/workflows/ci.yml` runs `go` (`:27-181`; it builds the three release
  binaries only on a tag, `:123-173`, with `make build-all VERSION="$TAG"` at `:136` and no `BUILD_KIND`), `race`
  (`:185-202`), `go-native` (`:205-247`, macOS and Windows; the Windows installer steps run plain `python`, `:243`,
  `:247`), then on a tag only: `smoke-native` (`:250-283`, `--version` on the darwin and windows binaries), `release`
  (`:286-365`, `needs: [go, go-native, smoke-native, race]`, `permissions: contents: write` at `:292-293`), whose
  `:310-313` runs `python3 scripts/go_pin_check.py --assets go-bin` and whose staging step (`:315-358`) carries
  `GH_TOKEN: ${{ secrets.GITHUB_TOKEN }}` but runs only `sha256sum`, `go version -m`, the linux asset's `--version` and
  `cp` ("this step only stages files", `:321-322`), then `installer-check` (`:370-403`, `VER` from
  `needs.go.outputs.version` at `:396`), then `publish` (`:410-424`, `needs: [release, installer-check]`, `if:
  startsWith(github.ref, 'refs/tags/v')`, its own `contents: write`, `id-token: write`, `attestations: write` at
  `:414-417`). No step runs `govulncheck` on a release asset. The release job's checkout (`:296`) sets no
  `persist-credentials`, so the token stays in the checkout's git configuration by default.
- **E2, the owner's manual release steps [read].** Record 0042's S12
  ([0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md),
  line 202) puts a pre-install step in `docs/guides/platform-installation.md` (`:190-198`): `go version -m <file>` and
  `govulncheck -mode=binary <file>` on each downloaded asset before a live binary is replaced. Its S14 (line 204) and its
  PLAN's Phase 4 (`0042-PLAN-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md:220-229`) make v1.7.0
  wait for the owner's record-0001 manual smokes, ask the owner for the two commands per asset (step 2) and for a
  post-install scan of the installed binary (step 3). The `go version -m` half repeats `ci.yml:310-313`; the
  `govulncheck` half is in no CI step (E1).
- **E3, the nine smokes and why they are owner-run [read].** `0001-PLAN-make-configure-updates-lossless.md:816-827`
  (WP10) lists them; `:796` and `:828` record them as owner-run and pending. Three reasons hold them there: (a) no built
  binary of this module runs on this macOS machine or the Linux machine, which run the live service (`CLAUDE.md:20-29`);
  (b) the wizard needs an interactive terminal (`cmd/mcp-server-magictools/config.go:124-126`; `init.go:36-53` for
  `init --force` without `--yes`), and record 0001's PTY clause ("at least one PTY integration test covers rendered
  selections", `0001-MADR-make-configure-updates-lossless.md:129`) was withdrawn by the owner: WP4's re-scope
  (`0001-PLAN-make-configure-updates-lossless.md:490`), confirmed during WP10 (`0001-MADR-...:309`;
  `0001-PLAN-...:1630`). The clause names no language, so its withdrawal covers any PTY check of rendered selections, not
  only a Go one; this record brings such checks back in Python and says so in a dated note on the 0001 MADR (X2);
  (c) smoke 1 copies the owner's real configuration (`scripts/magictools_smoke/deploy.py:111-133`).
- **E4, the tooling record 0041 built [read].**
  [0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md)
  (`:54-72`): a testbed with explicit `--config`, `--db` and `--log` paths (`scripts/magictools_smoke/common.py:113-123`),
  loopback ports 48099 and 48098 (`:29-30`), `run_smokes.py` for the automatable checks, `MANUAL.md` for the wizard,
  `deploy.py` and `mt.py` for deployment and operator actions. `Testbed.environment` (`common.py:105-111`) is **not** a
  scrubbed environment: it starts from `dict(os.environ)` (`:106`) and so inherits every variable of the caller,
  provider keys included. `common.py:342-434` (`run_in_pty`) drives the binary under Python's `pty`; its `finally`
  (`:425-434`) sends SIGTERM only. `MANUAL.md:61-63` and `:90-94` record that the wizard validates an environment
  credential with the provider and that at HEAD the Fast and Thinking flows persist the resolved environment value.
  `deploy.py` copies real configuration and credentials into a testbed under the home directory
  (`docs/guides/testing-and-process-safety.md:347`). Files that name this tooling: `docs/architecture.md:34`, the 0041
  MADR and PLAN, the 0001 PLAN, `docs/guides/testing-and-process-safety.md:316-346`, `scripts/magictools_smoke/tests/`
  (`git grep`).
- **E5, where the wizard reaches the network [read].** `config.go:657-671` runs the SDK wizard with `Discover: true`
  (`:663`) and `AllowEnv: true`. In go-llmprovider-sdk v1.35.0, `wizard/configure.go:633-714`: `resolveBaseURL` (`:636`)
  runs before `signIn` and `checkCredential` (`:639`, `:649`); only a refusal enters the retry loop (`:650`), an
  environment key that is refused ends the run (`:682-694`), and any other listing error falls through to the static
  catalog (`:708-713`, which stops only on an ended context). So a wizard case can pass on the static catalog even when
  its stub path is wrong. `:814-896` asks for an endpoint when the descriptor supports one; `wizard/base_url.go:41`
  allows plain `http` only to a loopback host. Providers whose descriptor supports an endpoint: Kilo, Together,
  chatcompat, Hugging Face, Ollama, opencode (`SupportsBaseURL: true` under the SDK's `llmprovider`). The tier catalog
  (`internal/provider/catalog.go:92-157`) offers Gemini, Claude, OpenAI, Grok, opencode Zen, opencode Go, Hugging Face,
  Kilo, Together and Ollama for the fast and thinking tiers, and Gemini, OpenAI, Ollama and Voyage for embedding (pass 1
  said only Together, Hugging Face, Kilo and Ollama; that was wrong). So Claude, Gemini, OpenAI and Grok are reachable
  fast-tier choices with no endpoint. `Discover: true` asks `127.0.0.1` on ports 11434, 9931, 8080, 8000, 1337, 5001 and
  1234 (`llmprovider/providers/chatcompat/discover.go:23`, `:30`); anything listening there adds menu entries. The
  embedding flow does not check a key (`config.go:688-711`) and checks an Ollama endpoint with a warning only
  (`:729-753`).
- **E6, the credential defect smoke 5 meets [read].** Record 0002's row E
  (`0002-MADR-make-configure-truthful-secret-safe-and-testable.md:78`, decided 2026-12-10) persists an environment
  variable's name, not its value; its PLAN is `proposed` (`0002-PLAN-make-configure-truthful-secret-safe-and-testable.md:2`)
  and its pins `TestGuidedEnvKeyPersistsVarName` and `TestGuidedTypedKeyRefused` exist nowhere under `cmd/` or
  `internal/`. Nothing reads `api_key_env` at run time: the fields exist only in `internal/config/patch.go:33,50,61` and
  `patch_yaml.go:49,65,75` (`git grep -i api_key_env`); 0002-PLAN:742 already says each `*_api_key_env` field must reach
  "schema, validation, runtime resolution". The service cannot carry such a variable on Windows: `serve --service-env`
  admits four keys only (`serve.go:46`); launchd and systemd units would need it too. So row E alone writes a
  configuration whose keyed tier has no key at serve time, and smoke 5's assertion fails on today's binary.
- **E7, what a rehearsal needs [read].** `scripts/release_install_check.py:59` and `:168-169` accept only an `X.Y.Z`
  version; `Makefile:25-26` stamps `git describe` when no `VERSION` is given; `ci.yml:134` writes `version` to
  `GITHUB_OUTPUT`, which `installer-check` (`:396`) and `release` (`:323`, `:340-344`) read; `ci.yml:179` names the
  binaries artifact by `github.sha` when there is no version; `:363` names the staged release by `github.ref_name`, which
  may hold `/` on a branch. `gh repo view` reports the repository `PUBLIC`.
- **E8, the hosts [read; the owner].** This macOS machine and the Linux machine run the live service (record 0042,
  line 18). The available-dev-hosts skill lists WSL distributions of the Windows laptop as Linux targets reached by
  `run-on-host --need linux --distro <name>`. The owner, 2026-12-11: "on WSL 26.04 i changed the default WSL to 26.04
  from 24.04 apparently docs need updating." So agent-side runs go to `Ubuntu-26.04`. That distribution has no `gcc` and
  sets `CGO_ENABLED=0` (this module builds `CGO_ENABLED=0` anyway), and a `make` gate run there recently exited 1 with no
  output after its first line, an open host issue; so runs there call scripts and the toolchain directly, never `make`.
  Linux truncates a process's `comm` to 15 characters, and `mcp-server-magictools` has 21, so `ps -eo comm` can never
  show it whole (the review's scratch check). Default paths a stray binary would use on Linux:
  `~/.config/mcp-server-magictools/` (configuration and `db`) and `~/.cache/mcp-server-magictools/` (log)
  (`internal/config/config.go:175-213`). **Amended 2026-12-11 (pass 4): the Windows laptop runs a live service too.**
  The build's Phase 2 queried the laptop's Windows side read-only, every live control answering, and found a running
  `mcp-server-magictools.exe` (`tasklist /v`), the scheduled task `\mcp-server-magictools`, `Running`, whose action is
  the installed `mcp-server-magictools.exe serve --service-env MCP_SERVICE_MODE=true --service-env
  MCP_ENDPOINT_IDE_PORT=localhost:48080` (`schtasks /query /v`), and `%APPDATA%\mcp-server-magictools` present
  (`Test-Path`: `True`); nothing listened on 48099 or 48098. So this record's premise that its WSL distribution sits on
  a machine without the service is false. A separate diagnosis the same day found `Ubuntu-26.04` unstable
  (intermittent compiler panics, killed processes, timeouts). Every machine of the owner's runs, or hosts, a live
  service; I3 is decided anew.
- **E9, govulncheck v1.11.0 [read in the module cache; `go list`].** `go list -m -versions golang.org/x/vuln` ends at
  v1.11.0 (after v1.9.0 and v1.10.0); `go list -m -json golang.org/x/vuln@v1.11.0` gives `Time:
  2026-12-10T15:22:26Z` and `GoVersion: 1.26.0`, so it installs under the go1.27.5 pin; no newer release exists on
  2026-12-11. `internal/scan/text.go:80-85`: the text handler exits 3 only when the findings match the scan level, so
  the default `-scan symbol` exits 0 on module- and package-level ("informational") findings. `cmd/govulncheck/doc.go:77-80`:
  `-json`, `-format sarif` and `-format openvex` always exit 0. The text output has three sections, `=== Symbol Results
  ===`, `=== Package Results ===`, `=== Module Results ===` (`text.go:214`, `:224`, `:234`), and names each advisory as
  `Vulnerability #N: GO-YYYY-NNNN`.
- **E10, govulncheck on stripped assets [read and observed on scratch builds, never run].** The release assets are
  linked with `-s -w` at HEAD (`Makefile:40-54`; V6 drops `-s`), which removes the symbol table. On a binary without one, govulncheck takes the
  module and build information only (`internal/buildinfo/additions_scan.go:85-89`) and assumes every known vulnerable
  symbol of every affected module is present (`internal/vulncheck/binary.go:107-111`, "we report vulnerabilities at the
  go.mod-level precision"). Probe 1, a scratch `hello` program that imports `net/http` and calls none of its functions,
  built for linux/amd64 with the module-cache go1.27.4: without `-s -w`, `govulncheck -mode=binary` v1.11.0 exit 0, "Your
  code is affected by 0 vulnerabilities. This scan also found 5 vulnerabilities in packages you import and 1
  vulnerability in modules you require"; with `-s -w`, exit 3, all six of record 0042's advisories (GO-2026-7037, -7038,
  -7039, -7049, -7051, -7052) reported as symbol results. Probe 2, HEAD's linux/amd64 asset built with the release flags
  under go1.27.5 (`go version -m`: go1.27.5): stripped, 33,398,944 bytes, exit 0; with `-w` only, 36,747,070 bytes
  (+3,348,126, about 10 %), exit 0. So on the assets as shipped, the symbol-level gate refuses every advisory against the
  asset's Go version or a module in its build information, whether or not the code is linked. The delta review's probes
  (scratch builds under go1.27.4, never run): on linux/amd64, darwin/amd64 and windows/amd64 alike, `-s -w` gives exit 3
  with the six advisories as symbol results and `-w` only gives exit 0, with five package results and GO-2026-7038 as a
  module result. `95927a7` (record 0042's measured commit) built by go1.27.4 for linux/amd64 with the release flags but
  `-w` only: exit 3, the same six as symbol results. So record 0042's "reaches six" holds at symbol precision, and V4's
  real red holds under V6's ruling. Files: `d45probe/` in the review's scratch space (`run.out`, `mt1274.out`).
- **E11, the build kind [read; observed].** `Makefile:27-28`: `BUILD_KIND?=local`, "release" only for a tag build; CI
  never passes it (`ci.yml:136`), so every published asset is stamped `local` (`version.go:14-18`). `update` passes that
  kind to go-selfupdate-lib (`update.go:131-137`, `:175`), whose v1.26.3 sets `ForceRequired: available &&
  req.CurrentBuild == LocalBuild` (`selfupdate/checker.go:207`): an installed published asset is refused an update
  without `--force`. The kind is not observable from an asset: `--version` prints the version only (`serve.go:54-56`), and
  `-trimpath` leaves `-ldflags` out of the build information (Probe 2's `go version -m` has no `-ldflags` line). This
  defect predates this record; K1 fixes it from v1.7.0 on.

Evidence added by pass 5, read on 2026-12-13 at HEAD `26f2a04`. Nothing was run; no binary was built.

- **E12, CI run 49147661029 on `a663080` [read: its failed-job log, session scratch, not committed].** The `go` jobs
  passed. Smoke (windows) passed: W1's list holds no wizard case. Smoke (linux/amd64) and Smoke (darwin/arm64) each ran
  the harness's unit tests (`Ran 42 tests`, `OK`) and then the sixteen-case list, with the same six `FAIL` lines on both:
  `smoke3-fast` and `smoke4`, "keys outside the tier changed: ['configuration.smokeUnknownNested',
  'smokeUnknownTopLevel']"; `smoke3-thinking` and `smoke3-embedding`, the same two plus
  `configuration.intelligence.retry_count`, `retry_delay_seconds` and `timeout_seconds`; `smoke3-backplane`, "after
  filtering 'Enable' under 'Shared LLM backplane' the highlighted item is 'Keep current (disabled)'"; `smoke4-no-endpoint`,
  "timed out after 30s waiting for 'using the built-in catalog'", the transcript ending in the SDK's line "live model
  listing for Claude (Anthropic) is unavailable (the request failed); search covers the built-in catalog only". The
  other ten listed cases printed `ok`. The unit-test step also printed `FAIL harness: --binary <temp>/absent is not a
  file`: that is `test_exit_cannot_run` (`scripts/magictools_smoke/tests/test_ci_smokes.py:232-236`), which calls
  `main` with a missing binary and asserts exit 2; `main` prints the line to stdout (`ci_smokes.py:952-954`), which the
  test does not capture. It is expected and is not a failure (the step ended `OK`). The plant branches of P1 never ran
  to a result (the coordinator: cancelled), so no smoke has yet been seen red on a planted fault.
- **E13, the service commands [read].** The installed binary's `service stop`, `service start` and `service status`
  serve all three OSes through one path (`cmd/mcp-server-magictools/service.go:715-755`, `service_lifecycle.go:132-162`;
  `start` waits for health, `:144-151`), under the service lock (`withServiceLock`, `:133`): a systemd user unit on
  Linux, the per-user launchd agent on macOS (record 0012), and on Windows the scheduled task registered through Task
  Scheduler's COM API, not `schtasks.exe` (`service.go:109`; record 0026). The owner confirms `service stop` works on
  the Linux machine. The Windows task's action carries `--service-env MCP_SERVICE_MODE=true --service-env
  MCP_ENDPOINT_IDE_PORT=localhost:48080` and two triggers (E8 as amended). The live paths: the configuration directory
  `os.UserConfigDir()/mcp-server-magictools` holding `config.yaml`, `servers.yaml`, `tool_overrides.yaml` and the Badger
  database `db/` (`internal/config/config.go:175-188`, `:214-216`), and the cache directory holding the log
  (`:193-209`). The store's pid file is `<db>/server.pid` (`internal/db/badger.go:527-528`,
  `internal/db/cleanup_pidfile.go:19-20`), so a case's `--db` keeps it in the case directory.
- **E14, the harness against a live machine [read].** `ci_smokes.py`'s `main` refuses to start when any of the
  machine's real default paths exists (`:971-975`), and its `after` hook fails a case when one appears (`:901-916`), so
  on any of the owner's machines it would refuse before the first case. The harness probes no port of the live service:
  `serve` cases bind 48099 and 48098 (`common.py:27-28`), and I5's check probes the discovery ports 11434, 9931, 8080,
  8000, 1337, 5001 and 1234 (`ci_smokes.py:140-150`, `:1001-1006`). Port 11434 is in use on this macOS machine (the
  PLAN's D4), so every wizard case there would print `FAIL discover-ports` and not run. `ci_smokes.py --build` already
  builds the host's asset with the release flags and `go build`, never `make` (`:919-935`).
- **E15, how pushes are gated today [read].** The repository has no hook of its own: `git rev-parse --git-path hooks`
  names the global hooks directory, whose `pre-push` is the disclosure guard. Its gates are Make targets
  (`check-records`, `markdownlint`, `race`; `Makefile:14-19`, `:63`) and the steps `CLAUDE.md` names. The
  available-dev-hosts skill: `run-on-host --need linux` can select a WSL distribution of the Windows laptop, `pick-host
  --no-wsl` leaves WSL out, and the skill says record 0047 of the dotfiles repository "will add `--no-wsl`" to the
  dispatcher; whether `run-on-host` accepts it today is not verified. The owner has taken WSL out of the test rotation.
  (**Amended 2026-12-13, record pass 3: verified.** The installed `run-on-host` takes no `--no-wsl` (its parser,
  `run-on-host:2339-2379`, has `--need`, `--distro`, `--race`, `--extra` and others) and passes `--no-wsl` to
  `pick-host` only for a job with `--extra` (`:1593-1594`). Dotfiles
  `0047-MADR-local-container-sandboxes-for-dev-host-test-runs.md` (accepted 2026-12-12), row R1, adds the flag as a
  passthrough to `pick-host`; O3 makes its landing this amendment's entry gate.)
(**Amended 2026-12-13, record pass 4 (delta check B1): superseded by the landing.** dotfiles `5d915df` (2026-12-13) landed 0047 row R1: the installed `run-on-host` takes `--no-wsl` (parser `run-on-host:2344-2386`, the flag at `:2355-2357`), passes it to `pick-host` for any job (`:1597-1598`), and refuses it with `--distro` (`:2406-2407`); `run-on-host --help` names it. The two sentences above that say otherwise are kept as history; the line numbers they cite moved with the landing.)

Evidence added by pass 5's record pass 2, read on 2026-12-13 at HEAD `26f2a04`, go-llmprovider-sdk at v1.35.0 (the
version `go.mod:17` requires) in the module cache. Nothing was run.

- **E16, local-server discovery is fixed in the SDK [read].** `chatcompat.Discover` asks one host, `127.0.0.1`
  (`llmprovider/providers/chatcompat/discover.go:23`), on seven fixed ports in a package variable, 11434 first (Ollama),
  then 9931, 8080, 8000, 1337, 5001 and 1234 (`:30`), each with one keyless `GET /v1/models` bounded by 300 ms
  (`:33`, `:93-135`); a listing or a 401 or 403 is a server, anything else none (`:112-118`). No option changes the host,
  the ports or the bound. The wizard calls it only under `Options.LocalServers` (`wizard/local_servers.go:19-62`); a
  found server on the port of a registered local descriptor, Ollama's 11434, is that descriptor and adds nothing
  (`:38-40`, `:64-75`); any other found server becomes a `local-<port>` Chat Completions entry, and its id is added to
  the caller's provider allowlist when one is given (`:43-58`). This module sets no `LocalServers` (`config.go:657-671`,
  as D1 found), so at HEAD the wizard asks none of the seven ports; a server on 11434 meets the wizard only through the
  Ollama descriptor's default endpoint, `http://localhost:11434` (`llmprovider/providers/ollama/ollama.go:126`,
  `descriptor.go:16-18`), which the wizard pre-fills and the harness clears. The SDK's tests of the path are
  `wizard/localservers_0066_test.go`. The owner, 2026-12-13: this macOS machine runs a real Ollama on 11434 (L20).
- **E17, a real call through this module [read].** With the shared backplane enabled and a provider set, `serve` builds
  the pool and serves `POST /llm/generate` (the Fast tier), `POST /llm/generate-thinking` and `GET /llm/status` on its
  LLM port (`cmd/mcp-server-magictools/main.go:558-582`) behind a bearer token generated per start (`:548`, `:585`,
  `:907-908`) and published in the IPC auth file (`:619-620`). The request is `{"prompt", "max_tokens", "server_name"}`
  and the reply `{"text", "tokens_used", "model", "latency_ms"}` (`internal/llm/pool.go:46-58`); errors map to 400, 401,
  404, 429, 503 or 500 (`:441-478`); a success logs `llm pool: request completed` (`:311`). The auth file is
  `magictools_auth.json` under `$XDG_RUNTIME_DIR`, else the user cache directory, else the temporary directory
  (`internal/ipc/ipc.go:28-39`): it derives from the environment, not from `--config` or `--db`. I2's allowlist passes
  no `XDG_RUNTIME_DIR` and points `HOME` and the temporary directory into the case directory, so a case's auth file lands
  there (L18, L20e). The pool's transport does not honour the proxy variables (I4), so a call to a loopback server goes
  direct.

Evidence added by pass 5's record pass 3, read on 2026-12-13 at HEAD `688a5b2` (whose Go and Python sources are those of
`a663080`) and in the dev-host scripts installed under the agents' skills directory. Nothing was run.

- **E18, how a dev-host run stops a job [read].** `run-heavy` starts the command in a new session on POSIX and a new
  process group on Windows (`run-heavy:1236-1240`). At its timeout or on a signal it sends SIGTERM to the group (Ctrl-Break
  on Windows), waits `--grace`, default `GRACE_S = 10.0` (`:133`), then kills the group with SIGKILL, or with
  `taskkill /T /F /PID` on Windows, which walks the process tree from the command (`:475-513`). `run-on-host` has no
  `--grace` (`run-on-host:2339-2379`; record pass 4: still none at dotfiles `5d915df`, parser `:2344-2386`). So any process the gate starts in its own group, its `service start` child
  included, dies 10 s after a timeout or interrupt, and so does a Windows child the gate is still the parent of.
- **E19, the service's own state, per OS [read].** `service status`'s `status` is `running` only when the service's
  identity file reads (`service_status.go:76-83`); its `registration` on Linux means only that the unit file exists
  (`:38-42`, `:100-121`); on Windows it carries the task's `enabled` (`service_task_update.go:237-247`). The Windows task
  has a logon trigger and a one-minute repeating `TimeTrigger` (`service_task_definition.go:101-103`); `service stop`
  disables the task and `service start` re-enables it first (`service_task.go:273-287`;
  `service_lifecycle.go:144-151`). One `service` action is bounded by 90 s (`service_lifecycle.go:164-168`). The systemd
  unit and the Windows task carry only the IDE port (`service.go:266-273`; E8); the LLM listener's port is
  `MCP_ENDPOINT_LLM_PORT`, else `configuration.intelligence.llm_port` of the live `config.yaml`, else 48081
  (`internal/config/config.go:109-144`; `cmd/mcp-server-magictools/main.go:571-576`). The Windows stop reads the live
  auth file to send its shutdown request (`service_shutdown.go:71-79`), whose path derives from the caller's environment
  (E17).
- **E20, the IPC endpoints and the LLM call [read].** On Windows the primary IPC endpoint is the per-user named pipe
  `\\.\pipe\magictools_<user>`, with no override (`internal/ipc/ipc_windows.go:13-20`), and an MCP proxy dials it
  while it waits for the service (`proxy.go:346-365`); on POSIX it is `magictools.sock` in the caller's temporary
  directory (`internal/ipc/ipc_unix.go:13-15`), which I2 points into the case. The live auth file sits at the root of
  `$XDG_RUNTIME_DIR`, of the user cache directory or of the temporary directory (`internal/ipc/ipc.go:28-39`), outside
  both live directories of E13. ~~The pool makes one attempt per request:~~ *(D13 item 1, owner ruling 2026-12-13, "No fallbacks in the live case (Recommended)": after a non-429 error the pool tries each configured fallback model in turn, inside the same ceiling (`pool.go:263-284`; reply model `"<id> (fallback)"`, `:278`), so a failed call can load more models on a live server; see L20m)* The primary attempt: it bounds it by `timeout_seconds` (default 150 s;
  `pool.go:163-165`, `:215`) and the provider client by 2 min (`:104`); `retry_count` is read only by the hydrator
  (`internal/intelligence/hydrator.go:399`), not by the pool. The request's `max_tokens` is not passed to the provider
  (`pool.go:260`, `provider.go:16-22`; every provider is built with `WithMaxTokens(8192)`, `provider.go:34`, `:43`), the
  fast tier sends no reasoning control (`pool.go:561-566`), and the reply's `model` is `"<provider id> (fast)"`, not the
  model's name (`pool.go:252`, `:315`). `ConfigStore.Apply` re-marshals the whole document (`internal/config/store.go:79`).
  `scripts/plant.py` substitutes only `{python}` and `{repo}` in a command (`:129-135`) and counts a command case CAUGHT on
  a non-zero exit with a `FAIL <test>` line, whatever the case did before the plant (`:138-149`); every command in
  `scripts/plants/0045-smokes.json` is `ci_smokes.py --build --only <case>`, with no `--live-snapshot`.

The question: how does CI run the nine smokes and scan the release assets, so that no release waits on, or asks for, an
owner-run step?

## Decision Drivers

- The owner's words above: automate both, in pre-release testing, and withdraw record 0042's owner steps.
- The owner's rulings of 2026-12-11 on the review's questions (rows R5, V1, V3, V5, I3, X1).
- No compatibility-only rows (the owner's standing ruling).
- The live service is never touched: no agent runs a built binary of this module on any of the owner's machines (this
  macOS machine, the Linux machine, the Windows laptop and its WSL distributions; amended 2026-12-11, I3); a hosted
  runner has no live service. (Amended 2026-12-13, pass 5, proposed: a built binary runs on the three owner machines
  only inside the local smoke gate, with the live service stopped by its own service manager and the live state
  hashed before and after, O2, L1 to L19; outside the gate the driver stands.)
- The owner, 2026-12-13 (O1): the smokes pass locally on three hosts before a push, and GitHub Actions runs them only
  on a tag push.
- The owner, 2026-12-13 (L20): a server on a discovery port is fixed "in a flexible and dynamic way that allows full
  functionality moving forward", and a live Ollama is something to test against, not to avoid.
- No real credential anywhere in CI; sentinels only; no case reaches a provider on the internet.
- Python 3 standard library for every script, `subprocess` with argument lists, no `shell=True`; no new Go dependency.
  (Pass 5: go-llmprovider-sdk, already required, moves to the release that L20's mechanism needs; L20a.)
- A check is unused until it has been seen to fail on a planted fault.
- The release assets themselves are what is smoked and scanned, not a test build.

## Considered Options

- **A. A Python smoke harness that drives each release asset on hosted runners (the wizard under `pty` on Linux and
  macOS), run on every push, pull request and tag; a `govulncheck -mode=binary` step on every release asset in the
  `release` job; the `release` and `installer-check` jobs run on every push as a rehearsal with a read-only token, with
  `publish` kept to tags.**
- **B. As A, but tags only.** Fewer runner jobs per push; a fault surfaces only when the owner tags, and a rehearsal
  needs a manual dispatch.
- **C. Go PTY integration tests in `go test`.** Needs a Go terminal library (a new dependency under `CLAUDE.md`'s
  "Dependencies") and tests a test build rather than the asset that ships.
- **D. Keep the owner-run smokes and the pre-install checks.** What the owner asked to end.

## Decision Outcome

Chosen option: **A**, because it runs every smoke that a terminal can drive against the exact asset that ships, on every
commit that could be tagged, scans every asset before it can publish, and proves a release end to end on each push
without publishing, with no new Go dependency and no real credential. No row is open: V6 (what the scan can see on a
stripped asset, E10) and K1 (the build kind, E11) were ruled by the owner on 2026-12-11.

Amended 2026-12-13 (pass 5, proposed): by the owner's ruling O1 the hosted smokes move to option B's timing, a tag push
only (T1, T2), and the pre-push coverage A gave on every push comes from a local gate on the three owner machines
instead (G1 to G4), with the live service stopped around it (O2, L1 to L19). The asset scan, the rehearsal and
`publish` are unchanged. The owner ruled three of the open rows the same day (pass 5 review): the gate covers pushes to
`main` that change a non-Markdown file (L21), from the first commit green on all three hosts (L22), under a `CLAUDE.md`
rule that lands with the gate (L23). A live Ollama is met by a deterministic family of smokes that reaches only the stub
and a live-provider family that tests a real Ollama wherever one runs (L20a to L20l). After a correction reopened L20,
the owner ruled its mechanism the same day (L20, L20k): go-llmprovider-sdk's
`0102-MADR-configurable-local-server-discovery.md` and its `v1.36.0` release, and a separate magictools record, are
dependencies.

Amended 2026-12-13 (pass 5, record pass 3, proposed): every pass-5 phase waits for dotfiles
`0047-MADR-local-container-sandboxes-for-dev-host-test-runs.md`'s `run-on-host --no-wsl` (O3); the Windows gate counts
only after a second separate magictools record, not yet written, makes the IPC pipe name overridable by environment
(O4, W2); the service is restored by a detached restorer the gate arms before it stops anything (O5, L25). The review's
other findings are decided in the third pass-5 table.

Amended 2026-12-15 (pass 6, accepted): C8's contract also reads every step's and job's `continue-on-error:`, `if:` and
`shell:`, the `defaults:` and the layout the reader relies on, and pins CI's `make race` and its three-GOOS lint step
exactly (CC1 to CC20). `ci.yml` does not change. No row of pass 6 is open.

### State table

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| R1 | smoke 1, "Copy a real, commented config to a temporary config directory" | decided: the owner's real configuration is replaced by a committed fixture, `scripts/magictools_smoke/fixtures/config.yaml` (comments, one unknown top-level key and one unknown nested key, every tier populated, sentinel credentials, every endpoint the loopback stub's, rendered from a `{stub}` placeholder at case time; I4), with `servers.yaml` `servers: []` and `tool_overrides.yaml` `overrides: {}`. The harness renders the three files into a fresh case directory and asserts each is byte-identical to its rendered fixture and that the comments and both unknown keys are present. Linux, macOS, Windows | case `smoke1`; plant (harness): the copy normalises the text (comments dropped), FAIL |
| R2 | smoke 2, "Run configure and exit immediately; verify byte-identical files" | decided. Linux and macOS: `configure` under `pty`, the menu's `0) Exit without saving` chosen; exit 0; the three files byte-identical **and** each file's `st_ino` and `st_mtime_ns` unchanged (record 0001's writer is lossless and atomic, so a rewrite of unchanged content is byte-identical and only a new inode or mtime shows it); no `*.bak` and no temporary file left. Every OS, the non-terminal variant: `configure` with stdin a pipe exits non-zero with `interactive terminal required` (`config.go:124-126`) and the three files keep bytes, inode and mtime | cases `smoke2`, `smoke2-no-terminal`; plant (Go): the exit branch (`config.go:177-179`) replaces the file with the same bytes and restores the original mtime, so only the inode changes, FAIL `smoke2` on inode (**redesigned 2026-12-12, D11: the owner, 2026-12-11, "Unit tests count, R2 redesigned (Recommended)"; the first plant, a plain rewrite, is pinned by the Go unit test `TestExitWithoutSavingWritesNothing` (bytes and mtime), which would turn the `go` job red before the smoke runs**) |
| R3 | smoke 3, "Configure each tier independently and inspect a focused diff" | decided, Linux and macOS: four wizard sessions, each from a fresh fixture copy, each ending in `6) Save and Exit`: Fast and Thinking on Ollama at the stub, Embedding on Ollama at the stub, Backplane enabled with `Max RPM` 0. In each tier session the model chosen is one the stub's listing alone serves (`smoke-stub-<case>`, absent from the static catalog), selected by filter text, and the case asserts that name was persisted, so a wrong stub path that falls back to the static catalog (E5) fails. After each, `changed_keys` (`common.py:275-286`) holds only that tier's keys and every other line, comments included, is unchanged | cases `smoke3-fast`, `smoke3-thinking`, `smoke3-embedding`, `smoke3-backplane`; plant (Go): the Fast save also stages a Thinking key, FAIL `smoke3-fast`; plant (harness): the stub serves the wrong listing path, FAIL `smoke3-fast` (listing-only model absent) |
| R4 | smoke 4, "Switch providers and verify stale key/URL removal", replacement half | decided, Linux and macOS: the fixture's Fast tier is a keyed provider with a sentinel `api_key`, an `api_url` at the stub, `auth_kind` and `vendor_auth_path`; the wizard switches it to Ollama at a second stub path, choosing the listing-only model. After Save: the old sentinel bytes are in no file of the configuration directory, `api_url` is the new stub endpoint, `auth_kind` and `vendor_auth_path` are absent, other keys and comments unchanged | case `smoke4`; plant (Go): the switch keeps `vendor_auth_path` (its `Remove` in `patchFastCredential`, `config.go:276-277`, dropped), FAIL (**dropped 2026-12-12, D11: the owner, 2026-12-11, "Unit tests count, R2 redesigned (Recommended)"; no smoke plant. The red-first evidence is the Go unit test that already catches the same fault, `TestLiteralCredentialPersistsKey` (`configure_credential_session_test.go:138: vendor_auth_path still on disk`), seen failing at the previous build pass (`w7b-mt-p3-failnames.log`)**) |
| R4b | smoke 4, removal half: a switch to a provider with no endpoint must drop the stale `api_url` | decided, Linux and macOS: the same fixture tier switches to Claude (in the fast catalog, no `SupportsBaseURL`; E5) with its environment variable set to a second sentinel. Claude's listing goes to its public host, which the proxy sink (I4) refuses; that is a transport error, not a refusal, so the wizard proceeds on the static catalog (`configure.go:649-650`, `:708-713`); a static model is chosen. After Save: `api_url` is absent, the old sentinel bytes are in no file, and the sink recorded a `CONNECT` to the host Phase 0 reads from Claude's descriptor and nothing else reached the network. The new environment value's persistence is smoke 5's question, not asserted here | case `smoke4-no-endpoint`; plant (Go): the switch keeps `api_url` when the new provider takes no endpoint, FAIL |
| R5 | smoke 5, "Select env credentials and confirm secret bytes are absent from YAML", against the pre-existing defect (E6) | decided. The owner, 2026-12-11: "Build red now, gate later (Recommended)": smoke 5 is written in this build and seen red on today's binary; it joins CI's case list when record 0002's row E lands, under an amended 0002 PLAN at its true scope (runtime resolution of `*_api_key_env`, the service environment on three OSes, and the assertions below); v1.7.0 waits only for this record and names the pre-existing defect in its release notes (S1). The case, Linux and macOS: Together or Hugging Face (Phase 0 picks the one the stub answers with least surface) at the stub, its environment variable set to a sentinel, the environment key accepted, the listing-only model chosen, Save. It asserts (a) the sentinel bytes are in no file of the configuration directory; (b) the tier's `*_api_key_env` holds the variable's name; (c) with backplane enabled, `serve` with the variable set logs no `llm backplane disabled: pool init failed` (`main.go:561`), and with it unset does log it. In this build `smoke5` is registered but in no OS's case list; a harness test pins that it is in none, and record 0002's amended PLAN moves it into the Linux and macOS lists as its exit criterion (X4) | case `smoke5` run by `--only smoke5`; red on today's binary is its seen-failing run: (a) and (b) FAIL (the sentinel found in `config.yaml`, no `api_key_env`), and so does (c)'s second half (with the variable unset, `serve` should log `pool init failed`, but the wizard persisted the value itself, so the pool still builds and the line is absent); P2 case `smoke5-not-listed` |
| R6 | smoke 6, "Clear Thinking and disable Embedding; restart and verify runtime state" | decided. Linux and macOS: the wizard answers "No" to the Thinking question (`config.go:299-320`) and chooses `0) None/Clear` for Embedding (`:388-405`), then Save; `thinking_*` keys absent, `vector_enabled: false`, `embedding_*` keys absent. Then on every OS: `serve` in service mode on 48099 and 48098 with backplane enabled and the Fast tier on Ollama at the stub reaches its health endpoint and logs `llm pool: thinking tier not configured, disabled` (`internal/llm/pool.go:135`, logged when the pool starts, `main.go:558-559`) and `vector engine boot: disabled via config` (`internal/vector/init_helpers.go:18`). On Windows the configuration is set by `ConfigEditor`, not the wizard (W1) | cases `smoke6-wizard`, `smoke6-serve`; plants (Go): the clear keeps `thinking_model`, FAIL `smoke6-wizard` (**dropped 2026-12-12, D11: the owner, 2026-12-11, "Unit tests count, R2 redesigned (Recommended)"; the red-first evidence is the Go unit tests that already catch the same fault, `TestSaveAndExitCommitsOnce` and `TestCancelledPromptKeepsDraft` (`configure_session_test.go:196`, `:241`: `saved config still names claude`), seen failing at the previous build pass (`w7b-mt-p3-failnames.log`)**); the vector engine boots although disabled, FAIL `smoke6-serve`; the pool builds a thinking tier from a stale key, FAIL `smoke6-serve` |
| R7 | smoke 7, "Attempt `init --force`, decline, and verify no changes" | decided. Linux and macOS: `init --force` under `pty`, `n` at `Are you sure you want to proceed?`; exit 0, the three files keep bytes, `st_ino` and `st_mtime_ns`, no backup. Every OS: `init --force` with stdin a pipe and no `--yes` exits non-zero naming `--yes` (`init.go:37-40`) and the files keep bytes, inode and mtime | cases `smoke7`, `smoke7-no-terminal`; plant (Go): the decline branch (`init.go:50-53`) rewrites the same bytes before returning, FAIL `smoke7` |
| R8 | smoke 8, "Accept reset, verify backups, and restore one manually" | decided, every OS: `init --force --yes` exits 0; one timestamped backup per existing file; mode 0600 on Linux and macOS (not asserted on Windows, record 0001's RB1 amendment); copying the configuration backup back reproduces the pre-reset bytes | case `smoke8`; plant (Go): the reset skips its backup, FAIL |
| R9 | smoke 9, "Run the service during an intelligence edit and verify output/logs say restart required" | decided, every OS: `serve` as in R6; `configuration.intelligence.model` edited by `ConfigEditor`; within the bounded wait the log holds `intelligence configuration differs from the running process; restart required` (`internal/config/restart_notice.go:10`) and the health endpoint still answers; the log holds no `llm pool: hot-reload` line and no `llm pool: providers reloaded from updated config` (`pool.go:371-414`; `Pool.Reload`, which "the running service does not call") | case `smoke9`; plant (Go): the watcher calls `Pool.Reload` and logs no notice, FAIL |
| W1 | Windows | decided, the interactive Windows-console step named and justified: on Windows the harness runs `version`, `smoke1`, `smoke2-no-terminal`, `smoke6-serve`, `smoke7-no-terminal`, `smoke8` and `smoke9`. Windows serves as a scheduled task that runs `serve` directly, not under the service control manager (`serve.go:38-40`, `:46`, "used by the Windows task"), so `serve` in service mode runs on a runner and `smoke6-serve` and `smoke9` stay on the list. The harness does not drive the wizard (R2 to R6's wizard halves) or the terminal decline of R7 on Windows: the standard library has no Windows pseudo-console (`pty` is POSIX only), and a ConPTY driver over `ctypes` would be new terminal code needing a record of its own. The wizard's Windows-specific parts (store lock, atomic replace, `%APPDATA%` path, reset rollback, non-terminal secret fallback) run in `go-native`'s Windows suite (`0001-PLAN-make-configure-updates-lossless.md:1646`) | the Windows leg's case list; P2 case `case-list-per-os` |
| V1 | `govulncheck` on each release asset: which findings refuse it | decided. The owner, 2026-12-11, on the review's Q2 and Q3 asked as one: "Linked code + expiring allowlist (Recommended)". A step in the `release` job right after `ci.yml:310-313`, `python3 scripts/asset_vulncheck.py go-bin`. For each of the three platform assets (the names `go_pin_check.py --assets` uses, imported, one list) it runs `govulncheck -mode=binary -show verbose <file>` in text format from an argument list, never `-json` or `-format` (those always exit 0, E9), with the default `-scan symbol`. Per asset, first (V6's ruling), `go tool nm <file>` from an argument list, with the Go named by a `GO_BIN` override as `go_pin_check.py` does; it only reads the file. No `runtime.main` symbol, or an `nm` error: `FAIL asset-vulncheck: <file> no symbol table`, and on to the next asset, so a stripped asset is never scanned at module precision. Then: exit 0 and no `Symbol Results` advisory: `ok`; the `Package Results` and `Module Results` advisories are written to `$GITHUB_STEP_SUMMARY` (stdout when unset) and do not fail. Exit 3 with `Symbol Results` advisories: each must be allowed by V5, else `FAIL asset-vulncheck: <file> <ids>`. Exit 3 with no advisory parsed, or exit 0 with a `Symbol Results` advisory: `FAIL` (the output and the exit disagree). Any other exit: `FAIL ... exit N`. The run goes on through every asset; exit 1 on any FAIL, 2 when govulncheck cannot be started. It reads the files and never executes one. `installer-check` and `publish` need `release`, so a refused asset cannot publish | V4's cases (with `no-symbol-table`, `nm-error`) |
| V2 | the govulncheck version | decided: v1.11.0, installed in that job by `go install golang.org/x/vuln/cmd/govulncheck@v1.11.0` under the job's `go.mod` Go, the pinned-module form of `ci.yml:92`'s golangci-lint; the Go checksum database verifies it. v1.11.0 is the newest release on 2026-12-11 (E9); there is no newer one. Local red and green runs use the same version, installed into a scratch `GOBIN`, never the locally installed v1.9.0 | C8's `vulncheck-pinned` case; the job log prints `govulncheck -version` |
| V3 | the vulnerability database unreachable, or a new advisory | decided: govulncheck fetches its database at run time; an error exit fails the asset (V1), so nothing publishes without a completed scan; no offline or cached database. A new or unfixable symbol-level advisory turns the rehearsal (C3) red on every push; under the owner's ruling (V1) it passes only through the allowlist (V5) | V4's `vulncheck-error` and `unlisted-id` cases |
| V4 | V1 seen failing | decided: `scripts/asset_vulncheck_test.py` with a stub govulncheck (`GOVULNCHECK_BIN`, as `go_pin_check.py`'s `GO_BIN`) that records its argv and prints fixture text: clean; informational only (exit 0, package and module advisories: summary written, `ok`); a symbol advisory, unlisted; a symbol advisory, listed and unexpired (`ok`); listed but expired; exit 3 with no parseable advisory; exit 0 with a symbol advisory; an error exit; a missing asset; govulncheck missing (exit 2); the argv never holds `-json` or `-format`; an asset that writes a marker file if executed. Two more stub cases for V6's guard: `no-symbol-table` (the `nm` stub prints no `runtime.main`: `FAIL`, and the next asset is still scanned) and `nm-error` (the `nm` stub exits non-zero: `FAIL`). Real runs on this macOS machine, never executing an asset: (red 1) an asset built with the release flags as V6's ruling leaves them (`-trimpath -w`) by the module-cache go1.27.4 from a scratch copy of `95927a7` exits 3 with record 0042's six advisories as symbol results (observed by the delta review, E10: still six symbol-level at `-w` only); (red 2) HEAD's linux asset built with `-s -w` under go1.27.5 gives `FAIL asset-vulncheck: <file> no symbol table`; (green) HEAD's three assets built with `-trimpath -w` under go1.27.5 exit 0 (E10) | the test file's cases, each seen failing on a planted script fault; the real runs |
| V5 | the allowlist (the owner's ruling, V1) | decided: `scripts/asset_vulncheck_allow.json`, committed as `[]`. An entry is `{"id": "GO-YYYY-NNNN", "row": "<a dated row of this MADR that the owner ruled for this ID>", "expires": "YYYY-MM-DD"}`; an entry passes its ID only while the UTC date is on or before `expires`, and fails again after it. An entry with no `row` naming `0045-MADR`, no `expires`, or a malformed field fails the whole run (`FAIL allowlist: <why>`). Adding an entry needs an owner ruling recorded first as a dated row of this MADR | V4's cases plus `allow-expired`, `allow-no-row`, `allow-no-expiry`, `allow-bad-id`; the date is injectable for tests (`--today`) |
| V6 | what the scan can see on a stripped asset (E10) | decided. The owner, 2026-12-11: "Keep symbols, drop -s (Recommended)". The ruled gate refuses "linked code", but a stripped asset makes govulncheck report every advisory of an affected module as a symbol result (E10), so the release assets keep their symbol table: `Makefile:40`, `:46`, `:50` and `:54` drop `-s` and keep everything else (`-trimpath`, `-w`, `-tags netgo` and `-extldflags '-static'` where present, both `-X` stamps). `scripts/asset_vulncheck.py` refuses an asset with no symbol table (V1) | cases `no-symbol-table`, `nm-error` (V4), plant: a stripped asset accepted, FAIL; V4's real red 2 on a `-s -w` asset; after: CI's `release` step prints `ok` for a symbol table on all three assets |
| H1 | the harness | decided: Python 3.12 standard library only, `pty`, no `pexpect`. New `scripts/magictools_smoke/ci_smokes.py` (`--binary PATH`, or `--build` which builds the platform asset with `go build` and the release flags of `Makefile:40-54` directly, never `make`; `--only CASE`), `pty_session.py` (H2), `provider_stub.py` (H3), `egress_sink.py` (I4), and the fixtures (R1). It reuses `common.py`: `Testbed`, `ConfigEditor`, `changed_keys`, `run_command`, `stop_process`, `wait_for_health`, `wait_for_text`, `backup_files`, `owner_only_mode`; `Testbed.environment` is replaced by I2's allowlist. Each case prints `ok <case>` or `FAIL <case>: <why>` and the run goes on; exit 1 on any FAIL, 2 when it cannot run, the form `scripts/plant.py` reads. It refuses to start below Python 3.12. The case list per OS is fixed in the harness: a listed case that did not run is a FAIL | P2; `python3 -m py_compile` |
| H2 | the terminal driver | decided: Linux and macOS only (`pty` is POSIX). (a) The window size is set to 120 columns by 40 rows with `termios.tcsetwinsize` before the child renders (pterm falls back to 80 by 10 otherwise, which windows the select list). (b) ANSI CSI and OSC sequences are stripped before matching. (c) Expect consumes from a cursor: a match moves the cursor past it, so an earlier occurrence of the same prompt never matches. (d) Keys are sent only after the awaited prompt has rendered (the select's prompt text seen after the cursor), never ahead. (e) Selection is by filter text, and the echoed label of the highlighted item is asserted before Enter; no arrow counting. (f) A reader drains the master continuously into the transcript, so the child never blocks on a full pty buffer. (g) End of output is either `EIO` (Linux) or an empty read (macOS). (h) Stopping the child escalates SIGTERM, a 5 s wait, then SIGKILL, and only for the child the driver started. Every wait is bounded (30 s default, per case overridable); a timeout is a FAIL naming the awaited text with the cleaned transcript's tail | P2 cases, one per pin, against a fake child program: `pty-winsize`, `pty-ansi`, `pty-cursor`, `pty-early-keys`, `pty-filter-select`, `pty-drain` (the child writes 1 MiB before prompting), `pty-eof`, `pty-kill-escalates` (the child ignores SIGTERM), `pty-timeout` |
| H3 | the provider endpoints the wizard reaches | decided: `provider_stub.py`, a `http.server.ThreadingHTTPServer` on `127.0.0.1` port 0, answers the endpoint check and model listing the SDK sends for Ollama and for R5's provider (paths and bodies from the SDK source, Phase 0), serves per case a model name that exists only in its listing (R3), and records each request's path and whether it carried the sentinel key | P2 `stub-paths`, `stub-key-record`, `stub-listing-only-model`; each wizard case asserts the stub saw its listing |
| H4 | the Python on each runner | decided: the `smoke` job installs Python with `actions/setup-python` pinned by commit, `6d4fd22b20465ccc0f7354476588e8df7c9ca0e0 # v7.1.0` (the newest release, 2026-10-22, `gh api`), `python-version: "3.12"`, on all three runners; it is a CI dependency this record names. H1's floor check still refuses an older interpreter | C8's `setup-python-pinned` case; the job log |
| H5 | what the loopback stub stops covering | out of scope: the manual smokes used real providers; the stub answers what the SDK expects, read from the SDK's source, so a provider API change, a TLS or auth change, or an SDK listing bug passes every smoke. That coverage belongs to go-llmprovider-sdk, whose releases this module takes under their own records; this record does not claim it (**amended 2026-12-13, pass 5 review: for Ollama alone, the live-provider family (L20c, L20d) now exercises a real server's discovery, listing and generate path through this module, on the owner hosts where one runs and never in CI; every other provider stays out of scope as stated**) | none; L20d for Ollama |
| I1 | isolation on the runner | decided: each case gets a fresh directory with its own home, configuration directory, database, log and serve output; the child's `HOME` (and on Windows `USERPROFILE`, `APPDATA`, `LOCALAPPDATA`) point inside it; `MCP_MAGIC_TOOLS_CONFIG_DIR`, `--config`, `--db`, `--log` as `common.py:105-123`; `serve` on 48099 and 48098, loopback. After every case the harness asserts the runner's real default configuration path (`common.py:33-37`, per OS) still does not exist | case `no-escape`, run after each case; plant (harness): a case run with the real `HOME`, FAIL; P2 `no-escape-win32` with a fake win32 environment (`APPDATA` under a temporary root), planted to check the wrong path, FAIL |
| I2 | credentials and the child environment | decided: none real. The child environment is built from an allowlist, not from `os.environ` (E4): `PATH`; `HOME` and the temporary-directory variables (`TMPDIR`, `TMP`, `TEMP`) inside the case directory; `TERM=xterm-256color`; `LANG=C.UTF-8`; the magictools variables of I1; I4's proxy variables; on Windows also `SYSTEMROOT`, `WINDIR`, `COMSPEC`, `PATHEXT`, and `USERPROFILE`, `APPDATA`, `LOCALAPPDATA` inside the case directory; then the case's own sentinels (`smoke-sentinel-` prefix). Nothing else is inherited. The `smoke` job references no `secrets.*`; fixtures and the stub carry only sentinels | P2 `env-allowlist` (a planted `SMOKE_LEAK_API_KEY` in the parent must be absent in the child; plant: the builder starts from `os.environ`, FAIL); P2 `env-win32` (the Windows variables, fake win32 environment; plant: `APPDATA` left pointing at the real one, FAIL); C8's `smoke-no-secrets` |
| I3 | where a built binary of this module runs | decided anew 2026-12-11 (pass 4; the accepted text is kept under Amendments). The owner, 2026-12-11, after the build's Phase 2 found the Windows laptop's live service (E8, amended): **"CI on throwaway branches (Recommended)"**. No agent runs a built binary of this module on any of the owner's machines (this macOS machine, the Linux machine, the Windows laptop, any WSL distribution of it), plants and green runs included: not `ci_smokes.py`, not `plant.py` over `0045-smokes.json`, not a bare run. Built binaries run only on GitHub's hosted runners. The build's plants and its green run are CI runs on throwaway branches the owner pushes, each made by `scripts/plant_branch.py` in a scratch clone so that the owner only pushes (P1, C7): one branch per case of `scripts/plants/0045-smokes.json`, carrying that one plant on top of the committed build, and one green branch carrying the build unplanted. On this macOS machine binaries are only built into a scratch directory with `go build -o` and read (`go version -m`, `go tool nm`, govulncheck). `host_probe.py`, which existed only to clear a host for agent-side runs, gates nothing under this ruling and is dropped from the change with its P2 cases (`probe-*`); the previous builder's files are kept outside the tree (**amended 2026-12-13, pass 5, proposed: the owner's ruling O2 admits one exception, the local smoke gate, which runs a built binary on the three owner machines only with the live service stopped and the live state hashed before and after, L1 to L19, and only on the hosts and routes of G2; WSL stays excluded; everything else in this row stands**) | the PLAN's command list (no built binary run on an owner machine); each plant branch's CI run and the green branch's, cited in the PLAN's execution record |
| I4 | no case reaches the internet | decided: every child's `HTTPS_PROXY` and `HTTP_PROXY` point at `egress_sink.py`, a loopback listener the harness owns that records each request line (`CONNECT host:port` or the absolute URL) and answers 403; `NO_PROXY` is empty. Go's `ProxyFromEnvironment` never proxies loopback, so the stub is reached directly and every other host goes to the sink, without a DNS lookup on the runner. Every file a case writes names only loopback endpoints; R4b's one public host comes from Claude's descriptor, never from a file. After each case the harness asserts the sink saw only the requests that case expects (none, or R4b's one). Phase 0 reads that the SDK clients the wizard uses honour `ProxyFromEnvironment`; the serve path's pool transport (`pool.go:98-101`) does not, which is why every serve fixture names only loopback endpoints | P2 `sink-records`, `fixture-loopback-only` (plant: a fixture with a public host, FAIL); plant (harness): the proxy variables left unset, FAIL `smoke4-no-endpoint` (no CONNECT recorded) |
| I5 | local servers that discovery would find | decided: before each wizard case the harness asserts that nothing accepts a connection on `127.0.0.1` at 11434, 9931, 8080, 8000, 1337, 5001 or 1234 (E5); a listener there is `FAIL discover-ports: <port>`. Selection by filter text (H2 (e)) keeps a menu change from picking another item (**pass 5, 2026-12-13: on an owner machine with a server on one of these ports, L20; amended 2026-12-13, pass 5 review: in CI the check stands as written; locally, until L20's redirect lands, a listener makes each deterministic wizard case `blocked`, not `FAIL`, L20f; from the redirect on, a local run replaces the check by the redirect's own assertion, L20b, and a live Ollama found there selects the live-provider family, L20c; CI keeps the refusal**) | P2 `discover-ports` (plant: a listener on 11434, FAIL); L20b's and L20f's cases |
| C1 | where and when the smokes run | decided: a new job, `smoke`, matrix `ubuntu-24.04`, `macos-15`, `windows-2025` (GitHub runner images; unrelated to I3's WSL distribution), `needs: [go]`, on every push, pull request, tag and dispatch, `timeout-minutes: 20`, no setup-go, no `secrets.`. It sets up Python (H4), downloads the `go` job's binaries, runs the harness's own unit tests, then `ci_smokes.py --binary <that runner's asset>`. `release` needs it (**amended 2026-12-13, pass 5, proposed: "on every push, pull request, tag and dispatch" becomes a tag push only, T1; `release` needs a green `smoke` on a tag only, T2; the pre-push coverage moves to the local gate, G1 to G4**) | the job in the run log; C8 |
| C2 | which binary the smokes run | decided: the release assets. The `go` job's build step (`ci.yml:123-173`) runs on every run: on a tag as now; off a tag `make build-all VERSION=v0.0.0`, writing `version=0.0.0` to `GITHUB_OUTPUT`, so that `installer-check` (`:396`) and `release` (`:323`, `:340-344`) compare against `0.0.0` and `release_install_check.py` accepts it (E7). The tag-shape check stays tag-only. Both branches pass `BUILD_KIND=release` (K1) | case `version` (the asset's `--version` prints the run's version); C8's `rehearsal-version-output` (plant: the off-tag branch writes no `version`, FAIL) |
| C3 | a release rehearsal without publishing | decided: `release` and `installer-check` lose their tag-only `if`; the staged-release artifact is named by `github.sha` off a tag (a branch name may hold `/`, E7) and by the tag on a tag; `publish` stays tag-only (`ci.yml:412`). So every push runs the whole release path, asset pin check and asset scan included, with `publish` skipped; the repository is public (E7), so the added hosted jobs cost wall time, not money (**amended 2026-12-13, pass 5, proposed: the rehearsal still runs on every push, but off a tag without `smoke`, T2; "the whole release path" on a branch push no longer includes the smokes**) | the owner's push of this build; C8's `publish-tag-only`, `release-needs-smoke`, `installer-needs-release`, `publish-needs-release` |
| C4 | `smoke-native` (`ci.yml:250-283`) | decided: removed; its `--version` check becomes the harness's first case, `version`, on all three runners; `release` needs `smoke` instead | case `version`; plant (harness): expected version mismatched, FAIL |
| C5 | `go_pin_check.py`'s `ci-go-source` case (four setup-go steps, record 0042 S2) | decided: unchanged. `smoke` has no setup-go; govulncheck is built in `release`, which already sets up Go | `python3 scripts/go_pin_check.py` exit 0 on the edited tree |
| C6 | the `release` job's token, now that it runs on every push (C3) | decided: `release` gets `permissions: contents: read`; its checkout sets `persist-credentials: false`; the `GH_TOKEN` and `GH_REPO` variables leave its staging step, which uses neither (E1). `publish` keeps its own permissions (`ci.yml:414-417`) and stays tag-only. So the freshly `go install`ed govulncheck and every other step of `release` run with a read-only token that is not left in the checkout | C8's `release-read-only` (plants: `contents: write`, `persist-credentials` absent, a `secrets.` reference in `release`; each FAIL) |
| C7 | the CI wiring seen failing | decided: before this build's real push, the owner pushes one throwaway branch carrying one Go-source plant from P1 (R8's skipped backup); the run must show `smoke` red on every runner and `release`, `installer-check` and `publish` skipped. The owner deletes the branch afterwards. (Amended 2026-12-11, pass 4: that run is P1's R8 branch, one of the plant branches; it costs no push of its own; **amended 2026-12-13, pass 5, proposed: under T1 a branch push runs no `smoke`, so this run cannot happen; the CI wiring's red-first check becomes T1's and T2's contract plants, and the smoke plants run in the local gate, P1b**) | that run's log, cited in the PLAN's execution record |
| C8 | the workflow contract | decided: `scripts/ci_contract_check.py` (Python standard library, a line-oriented reader of `ci.yml`'s job blocks; no YAML parser) with `scripts/ci_contract_check_test.py`, run in the `go` job beside the other script tests. Cases: `release-read-only` (C6), `smoke-no-secrets` (I2), `publish-tag-only`, `release-needs-smoke`, `installer-needs-release`, `publish-needs-release` (C3), `vulncheck-pinned` (V2: `govulncheck@v1.11.0` and the `asset_vulncheck.py` step in `release`), `setup-python-pinned` (H4: a 40-hex commit), `rehearsal-version-output` (C2) and `build-kind-release` (K1: every `make build-all` line in the `go` job's build step carries `BUILD_KIND=release`; plants: the argument dropped from the tag branch, and from the off-tag branch, each FAIL). Each prints `ok <case>` or `FAIL <case>: <why>` and goes on; exit 1 on any FAIL (**amended 2026-12-15, pass 6, accepted: the cases also read every step's and job's `continue-on-error:`, `if:`, `shell:` and `defaults:` and the reader's layout, and pin `make race` and the three-GOOS Lint step, CC1 to CC20**) | the test file: each case seen failing on a planted copy of `ci.yml`; `actionlint` exit 0 |
| K1 | the build kind of CI's assets (E11; pre-existing) | decided. The owner, 2026-12-11: "Fix it in 0045 (Recommended)". The `go` job's build passes `BUILD_KIND=release` on both branches: on a tag `make build-all VERSION="$TAG" BUILD_KIND=release`, off a tag `make build-all VERSION=v0.0.0 BUILD_KIND=release`. Honestly: the stamp is not observable on an asset (E11) and no smoke reads it; only `update` reads it (`update.go:132-136`, `:175`; no other use in `cmd/` or `internal/`), so no smoke changes behaviour under it. The check is therefore static, not behavioural (C8's `build-kind-release`), plus the existing `TestBuildKindMapping` (`update_test.go:120-137`). The rehearsal and the tag build carry the same stamp, so the rehearsal's artifacts match what the tag ships; nothing exercises the stamp's effect before an update | C8 `build-kind-release`; plants: the argument dropped from the tag branch, FAIL; dropped from the off-tag branch, FAIL |
| P1 | each smoke seen failing first | decided, per row as each row's plant column says (amended 2026-12-11, pass 4: the place moves to CI, the red-first requirement does not change). Go-source plants (R2, R3, R4b, R6 two, R7, R8, R9; amended 2026-12-12, D11: R4 and R6's clear are covered by their unit tests instead) are cases in `scripts/plants/0045-smokes.json`, in `plant.py`'s case format (`plant.py:29-37`: a file, an anchor that occurs once, its replacement, the case's name as `test`, and the `ci_smokes.py --build --only <case>` command a runner would use). R5's red run is a ninth case whose edit adds a `smoke` step running `ci_smokes.py --only smoke5` on Linux and macOS, so `smoke5` stays in no case list (R5). `scripts/plant_branch.py` makes one throwaway branch per case in a scratch clone, one commit on top of the committed build holding exactly that edit, plus the green branch; the owner pushes them. A plant is CAUGHT when its branch's CI run shows `FAIL <case>` in the `smoke` job on every runner whose case list holds the case (W1), the `go` job green (so the smoke ran), and `release`, `installer-check` and `publish` skipped. Before the push, every Go-source plant is applied to a scratch copy on this macOS machine and passes what the `go` job runs (`gofmt -l`, `go vet ./...`, `go test ./...` with `CGO_ENABLED=0`, golangci-lint for the three targets); a plant that fails there would stop its smoke from running and is a deviation, not a push. Harness plants (R1, R3's stub path, C4, I1, I2, I4, I5) are cases in the harness's unit tests (P2), each run against a planted copy of the harness module (**amended 2026-12-13, pass 5, proposed: the plant branches' runs were cancelled (E12) and under T1 a branch push runs no `smoke`, so the CI route cannot show a plant red; the Go-source plants run in the local gate instead, P1b**) | each branch's CI run, every case CAUGHT, cited in the PLAN; the local `go`-job check per plant; `scripts/plant_branch_test.py` (temporary git repositories: one branch per case holding exactly its edit, an anchor missing or repeated a FAIL that does not stop the other cases, the green branch at the base, the source repository untouched, the push line naming every branch made), each case seen failing on a planted copy of the helper; P2 |
| P2 | the harness's own tests | decided: `scripts/magictools_smoke/tests/` gains tests of the driver (H2's pins), the stub (H3), the sink and the loopback-only fixture rule (I4), the discovery ports (I5), the case list per OS (W1) and `smoke5-not-listed` (R5), `no-escape` on the host OS and with a fake win32 environment (I1), the environment allowlist on the host OS and win32 (I2) and the output form, against a fake child program; each is seen failing on a planted fault; the `smoke` job runs them before the cases. (Amended 2026-12-11, pass 4: the host probe's tests leave with `host_probe.py`, I3) | `python3 -m unittest discover -s scripts/magictools_smoke/tests` exit 0 on every runner |
| X1 | record 0041's tooling | decided. The owner, 2026-12-11: "Delete all three (Recommended)": `scripts/magictools_smoke/deploy.py`, `mt.py` and `MANUAL.md` are deleted, with `run_smokes.py`, `record_result.py` and `tests/test_deploy.py`; their cases move into `ci_smokes.py`. `common.py`, `defaults.json` and `tests/test_common.py` stay as the harness's library. Everything that names the deleted files is amended in the same build: a dated note appended to the 0041 MADR (its S2 and S5 describe removed files); `docs/guides/testing-and-process-safety.md:316-346` rewritten to the CI job; `docs/architecture.md:34` rewritten to the CI harness. The 0041 PLAN and the 0001 PLAN are history and are not edited beyond X2's appended note | `git grep` of the deleted names outside `docs/decisions/` and `docs/reports/`: none; `make check-records`, `make markdownlint` |
| X2 | record 0001's WP10 manual smokes and its PTY clause | decided: a dated amendment appended to WP10 (after `0001-PLAN-make-configure-updates-lossless.md:828`): the nine smokes run in CI under this record (Linux and macOS whole, Windows per W1, smoke 5 per R5); "owner-run and pending" is withdrawn. A dated note appended to the 0001 MADR's Amendments (`0001-MADR-make-configure-updates-lossless.md:300`): the withdrawn PTY clause (`:129`, `:309`) named no language; this record brings back PTY-driven checks of rendered selections, in a Python harness outside the Go suite, by the owner's ruling of 2026-12-11 | `git diff` of both files shows appended lines only |
| X3 | record 0042's S12, S14 and PLAN Phase 4, and the guide | decided: a dated amendment, A1, appended to the 0042 MADR (S12's owner pre-install check and S14's "after the owner's record-0001 WP10 manual smokes" are replaced by this record's CI checks); the 0042 PLAN's Phase 4 amendment points at A1 and withdraws steps 2 and 3 (the owner's pre-install `go version -m` and `govulncheck`, and the post-install `govulncheck` of the installed binary): v1.7.0 is tagged only after this record's build is green (S1), so no release reaches either step. Both are staged with this pass. The guide paragraph (`platform-installation.md:190-198`) is rewritten in this record's build to say CI checks both before publishing | the amendment text; the guide edit in the build |
| X4 | record 0002's PLAN and smoke 5 | decided: a dated pointer note appended to `0002-PLAN-make-configure-truthful-secret-safe-and-testable.md` in this build: row E's build, when the owner orders it, amends that PLAN to its true scope (runtime resolution of every `*_api_key_env`, the service environment for launchd, systemd and the Windows task, E6) and moves `smoke5` into `ci_smokes.py`'s Linux and macOS case lists as its exit criterion (R5) | `git diff` of that file shows appended lines only |
| S1 | v1.7.0 | decided: the owner tags v1.7.0 only after this record is `accepted` (V6 and K1 are ruled), its build is committed and pushed, the plant branches have each shown their case red and the green branch has run green (P1, C7; amended 2026-12-11, pass 4), and CI on the build's push is green: `smoke` on three runners and the rehearsal (`release` with both asset checks, `installer-check`) with `publish` skipped. The tag run repeats every check on the tag's assets and publishes only after them; there is no owner step before or after install. After publishing, the owner adds one line to the v1.7.0 release notes, given in the PLAN, which also says that an update from v1.6.0 or earlier needs `update --force` or the installer once (K1): environment-variable credentials chosen in the guided wizard are still written to `config.yaml` as values, as in v1.6.0, until record 0002's row E (**amended 2026-12-13, pass 5, proposed: "CI on the build's push is green: `smoke` on three runners" becomes the local gate green on the three hosts at the commit to be tagged (G2, G4) and the rehearsal green on its push; "the plant branches have each shown their case red and the green branch has run green" becomes P1b's plant runs in the gate; the tag run's `smoke` on three runners gates `publish`, T2**) | the push's run log and the tag run's log, cited in the PLAN |
| RB1 | rollback | decided: before a commit the owner reverts the named files; after, a revert commit. Nothing is tagged or published here. Reverting the `ci.yml` change makes X3's withdrawn owner steps needed again | `git status`; the PLAN's rollback section |

### State table, pass 5 (2026-12-13; proposed)

Rows added by pass 5. Host names in the owner's words are replaced by descriptions in brackets (the fleet identifier
rule). "The gate" is G1's local smoke gate; "the live paths" are the machine's real default MagicTools directories
(E13). Every test named here runs against fakes in temporary directories and never touches a real service; the real
runs are G2's and F1's.

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| O1 | the owner's ruling on where the smokes run, 2026-12-13 | decided. Verbatim: "OH MY GOD. i can not win. smoke needs local runs before it hits CI after pushes. we have 3 available hosts for this, 1. this macos host, 2. [the Linux machine], and 3. [the Windows laptop, native Windows]. i already asked to have smokes removed from github actions CI but now I want to keep it there, but ONLY run the smokes on a tag push not every push. run smokes locally so they are passing in local testing CI, to prevent this from happening." The earlier request to remove the smokes from CI is not recorded in this pair; this ruling supersedes it. Outcome: T1 to T3, G1 to G4, P1b | T1's and T2's contract cases; G2's three gate runs |
| O2 | the owner's ruling on the gate and the live service, 2026-12-13 | decided. The owner chose "Stop the service around the run (Recommended)": "The local smoke gate stops MagicTools on that host, runs the smokes in a scratch home, checks the live config and database are byte-identical before and after, then starts the service again (also on failure or interrupt). Native coverage on all three hosts; amends the CLAUDE.md rule to allow runs with the service stopped." Outcome: L1 to L19 and CL1; I3 amended | the L rows' tests and plants; CL1 |
| T1 | when the `smoke` job runs | decided (**amended 2026-12-21, PT1: the `if:` also admits `github.event_name == 'workflow_dispatch'`, so a manual run on any ref smokes before a tag; the tag-time smokes stay**): `smoke` gets `if: startsWith(github.ref, 'refs/tags/v')`, the expression `publish` already uses (`ci.yml:446`). A branch push, a pull request and a dispatch on a branch skip it; nothing else in the job changes (C1's matrix, H4, I2) | C8 case `smoke-tag-only`: `smoke`'s `if:` is that expression. Plants: the `if:` removed (a smoke on a branch push), FAIL; the `if:` widened to every push event, FAIL |
| T2 | the jobs downstream of `smoke` | decided: `release` keeps `needs: [go, go-native, smoke, race]` and gains the `if:` of the block below the table: off a tag it runs when `smoke` was skipped, on a tag only when `smoke` succeeded. A skipped job skips every job that needs it unless that job's `if:` uses a status function, so `installer-check` and `publish` get the `if:` lines below, which run each only when every job it needs succeeded. A tag still publishes only after green smokes on three runners (`publish` needs `release`, which needs a successful `smoke` on a tag). Phase 0 confirms GitHub's skip propagation from its documentation (not verified in this pass) | C8 cases `release-tag-needs-smoke` (plants: the `if:` admits a skipped `smoke` on a tag, a release on a tag without smoke; `smoke` dropped from `needs`; each FAIL), `installer-needs-release` and `publish-needs-release` extended to the result checks (plant: `!cancelled()` with no result check, FAIL); `actionlint` exit 0; the first push after the change shows `smoke` skipped and `release` and `installer-check` green |
| T3 | the contract checker's reach | decided: `ci_contract_check.py` stays a line-oriented reader (C8) and pins each `if:` of T1 and T2 as an exact string, not a parsed expression; an equivalent rewording fails it and is changed together with this row. `release-needs-smoke` stays *(Amended 2026-12-13, owner ruling, verbatim: "pull the checker fix into phase 11". Phase 10's code review found that the reader returns only the first line of a plain-scalar `if:` (`ci_contract_check.py:96-97`), while YAML continues a plain scalar on more-indented lines; so `if: startsWith(github.ref, 'refs/tags/v')` followed by a more-indented line `\|\| true` passed every case. The reader now folds every more-indented continuation line of any `if:` value into the value before the exact comparison, so such an edit fails its pin. A timeout of the checker under its test harness is caught and reported as a FAIL line rather than ending the run.)* *(Phase 11 unit A, 2026-12-13, recorded by the coordinator after the code review: with the fold in place, `publish-tag-only` requires `publish`'s value to begin with the tag test followed by `&&` and to hold no `\|\|`, because a substring test let a folded `\|\| true` or a negated tag test through; pinned by a negated-tag plant and a next-line `if:` case.)* | `ci_contract_check_test.py`: every T1 and T2 plant seen failing on a planted copy of `ci.yml`; plants `smoke-if-plain-continuation` and `publish-if-plain-continuation` (a plain one-line `if:` with a more-indented `\|\| true` line, FAIL `smoke-tag-only` and `publish-tag-only`); the harness's `checker-timeout` case (a checker that sleeps past the bound prints a FAIL line and the loop goes on) |
| G1 | the local smoke gate | decided: `scripts/smoke_gate.py` (Python 3.12 standard library, `subprocess` from argument lists) and `make smoke-gate`, which runs it. In order: the host's lock (L12), the service's state (L9), stop (L1) and verify (L2), snapshot (L3), `ci_smokes.py --build --live-snapshot <manifest>` with the host's full case list (W1's on Windows; L4), re-check and re-hash (L5), restart (L6), scratch removed (L15). `--plants <file>` runs `plant.py` over a plant file inside the same window instead (P1b); `--live-endpoint URL`, repeatable, names a live Ollama on a non-default port (L20i), passed to the harness's live-provider family (L20c). Output `ok <step>` or `FAIL <step>: <why>`, going on where it can; exit 0 all green, 1 any FAIL with the service restored, 2 cannot run with nothing touched, 3 the service not restored. It never writes the live paths | `scripts/smoke_gate_test.py` over a fake service controller and a fake `ci_smokes.py` in temporary directories, no real service and no binary of this module: the L rows' cases; each seen failing on a planted copy of the gate |
| G2 | the three hosts and their routes | decided, native on each, one host at a time, the same commit: this macOS machine, `run-heavy -- make smoke-gate`; the Linux machine, `run-on-host --need linux --no-wsl -- make smoke-gate`, never a WSL distribution (the owner's exclusion; E15: Phase 0 confirms that `run-on-host` takes `--no-wsl`, and if it does not the phase stops; that a job with `--extra` never selects WSL is a side effect and is not used as a pin); the Windows laptop, native, `run-on-host --need windows -- python scripts/smoke_gate.py` (Make is not assumed in its Git Bash; the gate spawns Windows commands from argument lists, the PLAN's D5). Linux and macOS run the sixteen-case list, Windows W1's (**amended 2026-12-13, record pass 3: ~~`--no-wsl` does not exist in `run-on-host` today (E15 as amended);~~ record pass 4: false since dotfiles `5d915df` landed it (E15 as amended again), so O3's gate is met; by O3 the whole pass-5 work waits until dotfiles 0047 lands it, so the Linux route is valid when any gate runs and Phase 9 re-grounds it against the landed flag; the Windows run counts only after W2's pipe-name record is built, O4**) | the three gate runs, exit 0 each, with G4's HEAD line |
| G3 | when the gate must pass, and what holds it | decided: on all three hosts at the commit being pushed, before the push to `main`; which pushes need it is L21, and from when is L22 (both ruled 2026-12-13, pass 5 review). Held by what the repository already uses (E15): a pre-push paragraph in `CLAUDE.md` (CL1) and the Make target. No repository hook: the repository has none, its hooks are the global set the dotfiles repository owns, and a pre-push hook there would need a record of its own. Nothing mechanical refuses a push without the gate; T2's tag-run smokes are the backstop before anything publishes | CL1's text; `make -n smoke-gate` prints the one command |
| G4 | which commit a gate run vouches for | decided: the gate prints `note gate: HEAD <sha> tree clean` or `tree dirty` first; a dirty tree's run does not count for a push. `run-on-host` carries `.git` from the work tree's top (E15), so HEAD is readable on the Linux machine and the laptop; when it cannot read HEAD the gate exits 2 having touched nothing | `gate-head-clean`, `gate-head-dirty`, `gate-no-git`; plant: the dirty flag dropped, FAIL |
| P1b | each smoke seen failing first, after T1 | decided: under T1 a plant branch runs no `smoke`. The Go-source plants of `scripts/plants/0045-smokes.json` run in the gate (`--plants`) on each host whose case list holds the plant's case (the wizard plants on macOS and Linux; `smoke6-serve` twice, `smoke8` and `smoke9` on all three), each in its own scratch copy through `plant.py` with its `--build --only <case>` command, inside one service window per host; CAUGHT when its case prints `FAIL`. R5's workflow case becomes `--only smoke5` on the unplanted build, red as R5 states. `scripts/plant_branch.py` and its test lose their only consumer and are deleted with their references. (Pass 5 review: the plant file gains L20d's Go-source plant, run in the gate the same way where a live Ollama answers, and the redirect's plant in the phase that lands L20's mechanism, L20b) (**amended 2026-12-13, record pass 3: as committed, the plant commands lack `--live-snapshot`, so the harness would refuse each on an owner machine (E14, E20); the gate renders them first, P1d, M2; a plant counts only after its case ran green without it on that host, P1c, M3**) | each plant's `FAIL <case>` in the gate's log, cited in the PLAN; `git grep plant_branch` outside `docs/decisions/` and `docs/reports/`: none |
| L1 | stopping the live service | decided: the installed binary's `service stop` (E13), one code path on the three OSes. The installed binary is the one the service definition names, read without writing (Phase 0 reads where: the unit's `ExecStart`, the agent's plist, the task's action), or `--service-binary PATH`; never a binary of the tree. The gate signals no process itself | `stop-uses-installed-binary` (the fake records argv); plant: the tree's binary used, FAIL |
| L2 | verifying it stopped | decided: `service status` reports it not running, and nothing accepts a loopback connection on its IDE and LLM ports (48080 and 48081 unless its definition names others, L13), polled for at most 30 s. Not verified: no case runs, the gate goes to L6 and exits 1 (**amended 2026-12-13, record pass 3: the ports are L2a's, the LLM port from the live configuration, M12; the same port check also runs before L3 whatever L9 found, L9a, M4**) | `stop-not-verified` (the fake still listens); plant: the port check skipped, FAIL |
| L3 | the snapshot | decided: after L2 and before any case, a manifest of every entry under the live paths (`real_default_paths`, `ci_smokes.py:123-133`: the configuration directory with its three files and `db/`, the cache directory with the log): relative path, type, size and SHA-256 per file, a symbolic link's target recorded and never followed. Written to the gate's scratch, never beside the live files (**amended 2026-12-13, record pass 3: the manifest also covers the live auth file outside both directories, L3a, M7**) | `snapshot-detects` over a temporary "live" tree: one byte of a `db/` file flipped, a file added, one removed, a link retargeted, each FAIL; plant: SHA-256 replaced by size, FAIL on the flipped byte |
| L4 | the harness on a live machine (E14) | decided: `ci_smokes.py` gains `--live-snapshot <manifest>`. With it, the start check (`:971-975`) and the `after` hook (`:901-916`) compare the live paths with the manifest (path, type, size, `st_mtime_ns`) instead of requiring them absent; a difference is `FAIL no-escape`. I1's per-case home and explicit `--config`, `--db`, `--log`, I2's allowlist and I4's sink stay. Without the flag the harness behaves as in CI today | P2 `no-escape-local` (a case writes into the fake live tree, FAIL), `no-escape-ci-unchanged` (no flag: an existing path still refuses the run); plant: the comparison skipped, FAIL |
| L5 | after the run | decided: L2's checks again (L14), then a full re-hash against L3's manifest; a difference prints `FAIL live-state: <relative paths>` and the gate exits 1 after L6. The gate restores no file and writes nothing in the live paths | `rehash-detects` (L3's plants, made during the fake run); plant: the re-hash skipped, FAIL |
| L6 | restarting | decided: in a `finally`, and on SIGINT, SIGTERM and SIGHUP (POSIX) or Ctrl-C and Ctrl-Break (Windows): the installed binary's `service start`, which waits for health (E13), then `service status` running and the IDE port's `/health` answering within 60 s: `ok service-restored`. Only when L9 found it running (**amended 2026-12-13, record pass 3, O5: the gate no longer runs `service start` itself; in its `finally` and its signal handlers it tells the detached restorer to act and waits for its result, L25; the restorer runs this row's start and verification**) | `restart-on-success`, `restart-on-fail` (a case FAIL), `restart-on-interrupt` (SIGINT to the gate under test); plant: the restart only on success, FAIL |
| L7 | the ports, locally | decided. The harness probes no live-service port today (E14). Locally: 48080 and 48081 free is L2's evidence of a stop; 48099 and 48098 must be free before the first case (`FAIL ports-in-use`, nothing run) and again after the last (L15); after L6 the IDE port answers health. I5's discovery check is L20's question (2026-12-13: L20 open; locally L20b and L20f; **amended 2026-12-13, record pass 3, RT1: L20 is decided; locally L20b from Phase 13 and L20f until then**) | `ports-in-use` (a listener on the port the test passes in for 48099); plant: the check skipped, FAIL |
| L8 | the service's own definition is never edited | decided: the gate does not enable, disable, install, uninstall or rewrite the unit, the plist or the task; only `service stop` and `service start` | `no-definition-change` (the fake fails on any other subcommand); plant: `service restart` used, FAIL |
| L9 | the service not running, or not installed, before the gate | decided: the gate restores the state it found. Found stopped, or no definition: no stop, snapshot and run as usual, no start at the end, `note service: found stopped; left stopped` (or `not installed`). The gate never starts a service the owner had stopped (**amended 2026-12-13, record pass 3: "found stopped" is decided by L9a's classification, not by `status` alone, M4; on Windows a task stopped but enabled counts as running, L13a, M5**) | `found-stopped-left-stopped`, `not-installed`; plant: start always, FAIL |
| L10 | a restart that fails | decided: one `service start` and one verification, no retry loop; on failure `FAIL service-restore: <why>`, the owner's command (`mcp-server-magictools service start`, then `service status`) and exit 3. A marker file in the gate's per-user state directory (outside the repository and the live paths), written before the stop and removed only after `ok service-restored`, holds the found state; the next gate run, or `smoke_gate.py --recover`, reads it first and restores the service before anything else (**amended 2026-12-13, record pass 3, O5 and M11: the restorer, not the gate, runs the start, removes the marker after `ok service-restored` and keeps it on failure (L10a); the next gate run never acts on a marker it finds: it waits for a live restorer, and a marker with none is `FAIL stale-marker`, exit 2, nothing touched, for the owner to clear with `--recover` or `--clear-marker` (L10b); "restores the service before anything else" is withdrawn**) | `restart-fails-exit-3`, `marker-recovers`; plant: the marker removed before the verification, FAIL |
| L11 | an interrupt during the run | decided: L6's signals stop the running case's children (H2 (h), `Served.stop`), run the restart and exit 1, or 3. A kill that cannot be caught (SIGKILL, power loss, a dropped session that takes the process group) leaves L10's marker, and the next gate run restores the service first. `run-heavy`'s timeout sends SIGTERM to the group before it kills (E15's skill), which the gate handles (**amended 2026-12-13, record pass 3: "which the gate handles" is false: `run-heavy` kills the whole group 10 s after its SIGTERM (E18), and a restore takes up to 90 s plus L6's 60 s; the restore therefore runs in the detached restorer, outside the gate's group, L25 and L11a, M1; `kill-leaves-marker` now expects the restorer to restore, and a marker left by a dead restorer is L10b's**) | `interrupt-restarts`, `kill-leaves-marker` (the gate killed between stop and restart; the next run restores); plant: no SIGTERM handler, FAIL |
| L12 | two gates at once on one host | decided: they queue. The gate holds a per-user lock (`fcntl.flock` on POSIX, `msvcrt.locking` on Windows) on a file in its state directory from before L1 until after L6; a second gate blocks on it for at most 7,200 s (the `run-heavy` default), then exits 2 having touched nothing. G2's routes add each host's run-heavy queue, and the service commands take the service lock (E13) | `second-gate-queues` (two gates over one fake: the second stop follows the first restart); plant: the lock skipped, FAIL |
| L13 | the Windows laptop's scheduled task | decided: the task differs from the systemd and launchd units: it runs `serve` directly as the logged-in user with its ports in `--service-env` arguments, has two triggers and is driven through Task Scheduler's COM API (E8 as amended, E13, record 0026). On Windows the gate reads the IDE port from the task's `MCP_ENDPOINT_IDE_PORT` (L2, L6), stops and starts only through the installed binary (never `schtasks /end` or `taskkill`), and runs W1's list. Phase 0 reads whether a trigger can start the task during the run (L14) (**amended 2026-12-13, record pass 3: the one-minute trigger restarts a task that is stopped but enabled; only `service stop` disables it (E19); L13a, M5**) | `windows-port-from-task` (a fixture task definition with a non-default port); plant: the port fixed at 48080, FAIL |
| L14 | the service coming back during the run | decided: launchd `KeepAlive`, a systemd `Restart=` or a task trigger could start it while the smokes run. L5's re-check then finds it running: `FAIL service-came-back`, and the re-hash decides whether the live state changed. Phase 0 reads, per OS, whether `service stop` prevents an automatic restart (record 0012 for launchd) | `came-back` (the fake restarts itself mid-run); plant: L5's re-check skipped, FAIL |
| L15 | the scratch home leaking | decided: every case directory sits under one gate work directory in the system temporary directory, outside the repository; the gate removes it in its `finally` unless `--keep`, after every child is stopped; then 48099 and 48098 must refuse a connection (a `serve` left running is `FAIL scratch-leak`). L4 catches a case that wrote into the live paths (**amended 2026-12-13, record pass 3: `--keep` also prints each failed case's evidence to the gate's output, so a remote run's evidence comes back with its log, L15a, M9**) | `scratch-removed`, `serve-left-running`; plant: the removal skipped, FAIL |
| L16 | the live database written by another process during the run | decided: with the service stopped the only writers are another instance of this module (one an MCP client starts, or a manual run). The gate does not attribute: any re-hash difference is `FAIL live-state` naming the paths. Before L3 it checks that the database is not held, if Badger's directory lock can be probed without writing; Phase 0 reads Badger's lock per OS and, if it cannot be probed so, the probe is dropped by a recorded deviation and the re-hash stands alone. Phase 0 also reads whether an MCP client of the owner's starts an instance of its own while the service is down | `db-changed-by-other` (the fake writes into the live tree mid-run: FAIL live-state); `db-held` if Phase 0 admits it |
| L17 | agents that use the live service's MCP tools during the gate | decided: their calls fail while the service is stopped, minutes per host. A session that runs the gate does not depend on those tools until `ok service-restored`, and the coordinator does not schedule a gate under a stream that needs them | none: a consequence |
| L18 | pid and lock files of the built binary | decided: the store's pid file is `<db>/server.pid` (E13), inside the case directory. Phase 0 confirms that every other pid or lock path a built binary uses (the client PID directory, `internal/client/process_reaper.go:213`; the reaper's scan, `cmd/mcp-server-magictools/main.go:326`) derives from the case's `--config` or `--db`, and stops if one derives from the real home (**amended 2026-12-13, pass 5 review: one path derives from neither, the IPC auth file, `$XDG_RUNTIME_DIR` or the user cache directory (E17); it is admitted because I2's allowlist drops `XDG_RUNTIME_DIR` and points `HOME` and the temporary directory into the case, and P2 `auth-file-in-case` pins that a `serve` case's `magictools_auth.json` is inside its case directory (plant: `XDG_RUNTIME_DIR` passed through, FAIL)**) *(D13 item 2, owner ruling 2026-12-13, "Annotate + test (Recommended)": `service.state` and `service-<label>.lock` derive from neither `--config` nor `--db` but from `MCP_MAGIC_TOOLS_CONFIG_DIR`, which I2 points at the case directory; P2 `state-file-in-case` pins that a `serve` case's `service.state` is inside its case directory (plant: `MCP_MAGIC_TOOLS_CONFIG_DIR` taken from the parent environment, FAIL))* | Phase 0's reading, with file:line; `auth-file-in-case`; `state-file-in-case` |
| L19 | where a gate run's evidence goes | decided: the gate's log stays in the session's scratch space; the pushing session's handoff cites the three exits and HEAD lines; for this pair's own runs, the PLAN's execution record | the handoff; the PLAN |
| L20 | a server on a discovery port of an owner machine (I5): how the deterministic family's redirect reaches this module | decided (2026-12-13, second ruling; open between the correction and this ruling). 11434 is in use on this macOS machine by a real Ollama (E14; the owner). The owner's words, first choice and the correction are in "Owner rulings (pass 5 review)" below. The owner then chose option 1, verbatim: **"Discovery + magictools handles pre-fill (Recommended)"**: "SDK 0102 adds configurable discovery endpoints (as drafted); magictools, in its own record, turns on wizard discovery (a real feature: it finds local model servers) and passes the endpoints, and supplies the provider endpoint itself via its existing config path in test mode. Each piece has one job." Outcome: go-llmprovider-sdk 0102 and its `v1.36.0` release provide the endpoints option; a separate magictools record, not yet written, turns on discovery, passes the endpoints and supplies the test-mode endpoint (L20a); this record's harness uses both for the deterministic family (L20b) and the live family on any port (L20i) | the redirect's tests and plant in the PLAN's Phase 13 (L20b) |
| L20a | the dependency | decided: local-server discovery is fixed in go-llmprovider-sdk (E16: one host, seven ports, 11434 first, in `llmprovider/providers/chatcompat/discover.go:23`, `:30`, used by `wizard/local_servers.go:19-62`, at v1.35.0, the version `go.mod:17` requires). Three dependencies (amended 2026-12-13 after L20's and L20k's rulings): (1) go-llmprovider-sdk's record `0102-MADR-configurable-local-server-discovery.md` (proposed; `WithDiscoveryEndpoints` and `LocalServerEndpoints`, and, by its record pass 2, an Options field naming the consumer's supported providers, L20k); (2) its release, `v1.36.0`; (3) a separate magictools record, not yet written, that picks up `v1.36.0` (`go.mod`, `go.sum`), turns on wizard discovery, passes the endpoints, declares magictools' supported providers (L20k) and supplies the provider endpoint through the existing configuration path in test mode (L20's ruling). All three gate the deterministic family's redirect (L20b) and the live family on a non-default port (L20i). The live family on the default port (L20c, L20d) needs none of them | the PLAN's Phase 9 records each dependency's state; Phase 13 starts only when all three have landed, and stops if `v1.36.0` or that record does not provide what L20 and L20k state |
| L20b | the deterministic family's intent | decided (mechanism, L20 as ruled: the magictools record's test-mode endpoint, set through the existing configuration path to the stub, and the discovery endpoints passed as the stub's alone): every deterministic wizard case (the wizard halves of R2 to R7, R4b, `smoke5`) reaches only the loopback stub, on every host, whatever listens on a discovery port or on the Ollama default endpoint, with the same result on every host. What each case asserts does not depend on the mechanism: the stub recorded the case's listing (R3, H3); the egress sink recorded only what the case expects (I4); and, from the phase that lands L20's mechanism, the cleaned transcript names no endpoint on `localhost` or `127.0.0.1` other than the stub's (`redirect-holds`). Until then L20f applies locally and I5 in CI | P2 `redirect-holds` (a fake child that prints the Ollama default endpoint: FAIL; plant: the transcript check skipped, FAIL); the mechanism's own Go test and Go-source plant (the redirect dropped, every deterministic wizard case FAIL) are written in the phase that lands it |
| L20c | the live-provider family: when it runs | decided: only in local mode, that is with `--live-snapshot`, which only the gate passes (L4); never in CI. Before the live cases the harness asks each of the seven default ports and each `--live-endpoint` (L20i) with `GET /api/version` and `GET /api/tags`, read-only, each bounded by 2 s; a reply to both in Ollama's shapes is a live Ollama, and the family runs against the first found in that order. None found: every live case prints `skip <case>: no Ollama on 127.0.0.1 at <ports>`, never `ok`, and the skip does not fail the run; the gate prints `note live: skipped: <reason>`. Windows has no `pty` (W1): `skip live-*: no pty on Windows` | P2 `live-detect` (a fake Ollama on a free port given as `--live-endpoint`), `live-skip-not-ok` (no server: `skip` lines and no `ok live-*`; plant: a skip printed `ok`, FAIL), `live-not-in-ci` (a fake Ollama present, no `--live-snapshot`: no live case runs; plant: detection without the flag, FAIL), `live-windows-skip`; C8 `smoke-no-live` (no `smoke` step passes `--live-snapshot` or `--live-endpoint`; plant: one does, FAIL) |
| L20d | the live-provider family: what it proves | decided: cases `live-discover`, `live-models`, `live-config`, `live-call`, one wizard session and one `serve` in a fresh case directory from the fixture, Fast tier, run with no redirect. (1) The wizard offers the live server's endpoint without the harness typing it (on 11434 today, the Ollama entry's pre-filled endpoint, kept: the harness sends no Delete; on another port, as L20i). (2) A model search for the model L20l chose highlights exactly that name (H2 (e)). (3) After Save, `config.yaml` names provider `ollama`, that model and the offered endpoint as `api_url`, and `changed_keys` holds only Fast-tier keys (R3). (4) `serve` in service mode on 48099 and 48098 with the backplane enabled by `ConfigEditor`; the bearer token read from the case's `magictools_auth.json` (E17); one `POST /llm/generate` with `{"prompt": "Reply with the word ok.", "max_tokens": 16, "server_name": "smoke-live"}` answers 200 with a non-empty `text` and `model` equal to the chosen model, and the log holds `llm pool: request completed`. The egress sink records nothing (I4). Each failure names its step and quotes the reply (**amended 2026-12-13, record pass 3: (3)'s "`changed_keys` holds only Fast-tier keys" is withdrawn from `live-config`, L20n, C1; (4)'s "`model` equal to the chosen model" cannot hold, since the reply's `model` is `ollama (fast)` (E20), and the call's other assertions are L20m's, M10**) | P2 cases against a fake Ollama and a fake `serve`: plants: the pre-fill cleared and retyped (FAIL `live-discover`), the reply status ignored (FAIL `live-call`), the model not compared (FAIL `live-call`); Go-source plant in P1b, run where a live Ollama answers: the Fast save writes the previous model, not the chosen one, FAIL `live-config` |
| L20e | the live call and the live MagicTools state | decided: the live family runs only inside the gate (G1), with the service stopped and verified (L1, L2), in the scratch home (I1, L15), with the live paths hashed before and after (L3, L5). Its `serve` binds 48099 and 48098, never the service's ports (L7); its configuration, database and log are the case's `--config`, `--db` and `--log`; its auth file lands in the case (E17, L18). The live MagicTools database is never opened | P2 `live-uses-case-paths` (the fake `serve` records its argv and environment; plant: `--db` omitted, FAIL); `auth-file-in-case` (L18); each gate run's `ok live-state` |
| L20f | until the dependency lands (L20a) and L20's redirect is built | decided: the deterministic cases' expectations are recorded as blocked by the dependency, not loosened; their local run is not gated on the pickup. Locally (`--live-snapshot`), a listener on a discovery port turns each deterministic wizard case into `blocked <case>: discover-ports <port>; waits for go-llmprovider-sdk 0102 and L20's redirect`; a blocked case is never `ok`, makes the harness exit 1, and keeps the gate from being green, so under L22 the push requirement cannot start while any case is blocked. The expectations stay as R2 to R7 state them. In CI the same listener is still `FAIL discover-ports` (I5). The non-wizard cases and the live family on the default port run meanwhile. Chosen over gating the family's local run on the pickup because gating would hold back every local run, on the Linux machine and the Windows laptop too, the non-wizard cases and the live family the owner asked to see "today", for a release in another repository; blocking holds back only the cases the dependency affects and keeps them visibly not green | P2 `blocked-not-ok` (plant: a blocked case printed `ok`, or exit 0, FAIL), `blocked-local-only` (no `--live-snapshot`: `FAIL discover-ports` as I5; plant: `blocked` in CI mode, FAIL); in the redirect's phase, `blocked-ends` (a listener on 11434, local mode: the deterministic cases run with the redirect; plant: still blocked, FAIL) |
| L20g | Ollama answers but lists no model, or no chat model | decided: a found Ollama whose listing has no model the family can call (no model with a chat capability, read from `/api/tags`, or from `POST /api/show` if Phase 9 finds `/api/tags` carries no capabilities) makes every live case `skip <case>: Ollama at <url> lists no chat model; a pull needs the owner`. Nothing is pulled (L20l) | P2 `live-no-models` (a fake listing none, and one listing only an embedding model: `skip`, only allowed requests; plant: the embedding model chosen, FAIL) |
| L20h | Ollama slow | decided: the harness's detection waits at most 2 s per request (L20c); the call at most 180 s, for a cold model load, overridable by `--live-timeout`. A server the harness detected but the wizard did not offer is `FAIL live-discover: <url> answered in <ms> ms but the wizard did not offer it`, a finding, not a skip. A call past its bound is `FAIL live-call: timed out after <s> s`, and the gate restores the service as on any FAIL (L6) (**amended 2026-12-13, record pass 3: the server-side bounds sit under the harness's, L20m, M10**) | P2 `live-slow` (a fake that answers past the bound: FAIL naming the time; plant: an unbounded wait, which the test's own bound catches, FAIL) |
| L20i | Ollama on a non-default port | decided: the gate takes `--live-endpoint http://127.0.0.1:<port>`, repeatable, loopback `http` only (anything else: exit 2, nothing touched), and passes it to the harness, which detects there (L20c). Offering that endpoint to the wizard without the harness typing it (L20d (1)) needs L20's mechanism: from Phase 13, configure runs with the endpoint passed as a discovery endpoint, and the SDK wizard recognises the server as `ollama` by probe (L20k), so the case selects that entry and L20d (3) holds with `api_url` the non-default endpoint. Until then, a live Ollama only on a non-default port makes every live case `skip <case>: <url> is not the default endpoint; waits for L20a`. If `v1.36.0` does not recognise it as `ollama`, Phase 13 stops as a deviation | P2 `live-nondefault` (a fake on a free port: detected, and skipped with that reason until the redirect phase; plant: run as if offered, FAIL), `live-endpoint-loopback-only` (plant: a public host accepted, FAIL) |
| L20j | another server on one of the seven ports: the harness | decided: a server that answers `GET /v1/models` but not Ollama's `GET /api/version` is `note live: <port> answers but is not Ollama; not exercised`. The live family exercises Ollama only: other local Chat Completions servers are no tier provider this module serves (`internal/provider/catalog.go:92-157`), out of scope here. The deterministic cases are unaffected (L20b, L20f) | P2 `live-other-server` (a fake Chat Completions server with no `/api/version`: the note, no live case against it; plant: it is exercised, FAIL) |
| L20k | another server on one of the seven ports: the product, now that discovery is on (L20) | decided. The owner, 2026-12-13, verbatim: **"option 3, built into the sdk wizard so any consumer gets it"**; option 3 was "Offer, but mark unsupported — List unsupported servers greyed out with a reason." The SDK wizard lists every discovered server and marks those outside the consumer's supported providers as unsupported: greyed out, not selectable, with a reason. It identifies a server's provider by probe, so an Ollama on a non-default port is recognised as `ollama` (L20d (3), L20i). This module declares its supported providers through the new SDK Options field (go-llmprovider-sdk 0102, record pass 2; set in the magictools record of L20a). This replaces the record-pass-2 text, which had `configureTier` refuse any `local-<port>` result outside `provider.ForTier` (2026-12-13). The marking itself is the SDK's, tested there | in this record, Phase 13: case `discover-unsupported-marked` (a second stub on a free discovery endpoint answering as a generic Chat Completions server: the menu shows it with the unsupported reason and filter-and-Enter does not select it; plant: the unsupported check dropped from the case, which then passes on a selectable entry, FAIL in its P2 test against a fake child), and `live-nondefault` recognising `ollama`; the SDK's own tests in 0102 |
| L20l | a model pull, or any change to the live server | decided: no pull without the owner. The harness sends a live server only `GET /api/version`, `GET /api/tags` and, if Phase 9 needs it, `POST /api/show`; the binary sends what its generate path sends. Never `/api/pull`, `/api/push`, `/api/create`, `/api/copy` or `/api/delete`. The family calls the smallest listed chat model by `size` (**amended 2026-12-13, record pass 3: the smallest chat model without the `thinking` capability, when one is listed, L20m, M10**); a needed model that is absent is L20g's skip. The server loads that model for its own keep-alive, a side effect on the live server that the Consequences name | P2 `live-requests-allowlist` (the fake records every request; plant: a `POST /api/pull` when no model is listed, FAIL), `live-smallest-model` (plant: the first listed chosen, FAIL) |
| L21 | which pushes to `main` need the gate | decided. The owner, 2026-12-13: "Pushes to main changing non-Markdown files (Recommended)". A push to `main` whose commits change at least one file whose name does not end in `.md` needs the gate passed at its HEAD on the three hosts (G2, G4); a push whose commits change only `.md` files does not; a mixed push does. CL1 states the rule | CL1's text read back |
| L22 | the gate as a push requirement while a product defect keeps a smoke red | decided. The owner, 2026-12-13: "Gate starts at first all-green commit (Recommended)". The requirement starts at the first commit whose gate exits 0 on all three hosts with a clean tree (G4) and no case blocked (L20f). Until then pushes follow today's rules, this pair's phases and any product record's fix included (F1); T2 still stops a tag. CL1 says "not yet started" until the PLAN's Phase 14 writes that commit into it | CL1 read back; the PLAN's Phase 14 |
| L23 | the order of the rule change and the first local runs | decided. The owner, 2026-12-13: "Land the CLAUDE.md text with the gate (Recommended)". CL1 lands in the PLAN's Phase 11, with the gate, before any local run (Phase 12); the line naming L22's commit follows in Phase 14 | the PLAN's phase order; Phase 12's prerequisite that `CLAUDE.md` carries CL1 |
| CL1 | `CLAUDE.md`, "A built binary beside the live service" | decided (O2; L21, L22 and L23 ruled 2026-12-13): the text in the second block below replaces the section's opening paragraph and list and adds three paragraphs; the MCP-tool permission and the detail link stay. It lands in the PLAN's Phase 11 (L23). `AGENTS.md` is a symbolic link to it and needs nothing (**amended 2026-12-13, record pass 3: the block's exit-3 sentences are replaced, CL2, C3**) | the section read back whole; `make check-records`, `make markdownlint` exit 0 |
| F1 | classing the six failures of E12 | decided: the gate's first local runs on macOS and Linux reproduce each of the six with its CI reason before any is fixed; a case that does not reproduce is reported, not fixed blind (**amended 2026-12-13, pass 5 review: on a host where the wizard cases are `blocked` (L20f), they are reproduced after L20's redirect is built; if neither macOS nor Linux can run them before then, F1 waits for it**). Each is classed from the kept case directory (`--keep`: the rendered fixture, the file after, the transcript): a product defect (the configure command or its writer breaks what R3 or R4 decides) gets its own record, numbered by `check_records.py --next`; a harness or fixture defect is fixed under this record with its P2 test seen failing first. Candidate causes, inferred, follow the blocks below (**amended 2026-12-13, record pass 3: the Linux evidence comes back through L15a's evidence blocks, M9; cause 1 does not touch `live-config`, L20n, C1**) | the classification, one row per case with its evidence, in the PLAN's execution record |
| F2 | the `FAIL harness` line in the unit-test step (E12) | decided: expected, not a failure. `test_exit_cannot_run` captures stdout and asserts the line, so a search of a log for `FAIL` meets only failures | that test, seen failing on a plant (the line not printed) |

The `if:` lines of T1 and T2, as `ci_contract_check.py` pins them:

```yaml
smoke:
  if: startsWith(github.ref, 'refs/tags/v')
release:
  needs: [go, go-native, smoke, race]
  if: >-
    !cancelled() && needs.go.result == 'success' && needs.go-native.result == 'success' &&
    needs.race.result == 'success' && (needs.smoke.result == 'success' ||
    (needs.smoke.result == 'skipped' && !startsWith(github.ref, 'refs/tags/v')))
installer-check:
  needs: [go, release]
  if: "!cancelled() && needs.go.result == 'success' && needs.release.result == 'success'"
publish:
  needs: [release, installer-check]
  if: >-
    startsWith(github.ref, 'refs/tags/v') && !cancelled() && needs.release.result == 'success' &&
    needs.installer-check.result == 'success'
```

CL1, the proposed text of `CLAUDE.md`'s section (the MCP-tool paragraph and its rules, and the detail link, follow it
unchanged):

```markdown
## A built binary beside the live service

No test of this module can enumerate or signal a real process other than a child it started itself
(record 0010), so the module's tests, `go test ./...` included, may run on a machine that runs a live
magictools service. What stays forbidden there, except inside the local smoke gate below:

- **Never run a built binary of this module there**: not `make run`, not `serve`, not `go run`, not a bare run.
  Its default database path is the live service's, and start-up's pid-file cleanup signals the pid recorded there.
- Never start, stop or signal the running service, or any process you did not start.

**Permitted: the local smoke gate** (record 0045, rows O2, G1 to G4, L1 to L19). `make smoke-gate`
(`python scripts/smoke_gate.py` on Windows) is the only way a built binary of this module runs on such a machine.
It stops the service through the installed binary's `service stop` and verifies it stopped, hashes the live
configuration and database, runs `scripts/magictools_smoke/ci_smokes.py` in a scratch home with explicit
`--config`, `--db` and `--log`, re-hashes and fails on any difference, and has a detached restorer it armed before
the stop start the service again through `service start`, also on failure, interrupt or kill. Only the gate and
the owner stop or start the service. A gate that exits 3 has left the service stopped, and one that exits 2 with
`stale-marker` found a stop no restorer finished: an agent then runs nothing more against the service and tells
the owner, quoting the gate's result file. The owner restores with `python scripts/smoke_gate.py --recover`, or
`mcp-server-magictools service start` and `service status` and then
`python scripts/smoke_gate.py --clear-marker`.

The gate's live-provider family (record 0045, rows L20c to L20l) may call a real Ollama on loopback through the
built binary, in the scratch home; it never pulls, deletes or changes a model, and it never runs in CI.

**Before a push to main** that changes any file whose name does not end in `.md` (a push of `.md` files only is
exempt; a mixed push is not), the gate passes at the commit being pushed, with a clean tree, on this macOS machine
(`run-heavy -- make smoke-gate`), the Linux machine (`run-on-host --need linux --no-wsl -- make smoke-gate`) and
the Windows laptop, native (`run-on-host --need windows -- python scripts/smoke_gate.py`). This requirement starts
at the first commit whose gate passed on all three hosts with no case blocked: not yet started. Until it starts,
pushes follow the rules above (record 0045, rows L21 and L22).
```

When the requirement starts, the PLAN's Phase 14 replaces "not yet started" with "commit `<sha>`".

(Amended 2026-12-13, record pass 3, CL2: the block's third paragraph replaced "starts the service again through
`service start` ... Only the gate stops or starts the service. A gate that exits 3 has left the service stopped: run
`mcp-server-magictools service start`, then `service status`, and tell the owner", which told an agent to do what the
sentence before forbade, C3. The text has not landed; Phase 11 lands the version above.)

**Candidate causes of the six failures** (inferred from reading, not verified; F1 classes them):

1. `smoke3-fast`, `smoke4`, `smoke3-thinking`, `smoke3-embedding`. `ConfigStore.Apply` re-marshals the whole document
   with `yaml.Marshal` after the AST patch (`internal/config/store.go:79`; `patch_yaml.go:11-97`), so every line is
   re-emitted. The keys reported are exactly the fixture's five keys that carry a column-aligned inline comment
   (`scripts/magictools_smoke/fixtures/config.yaml:5`, `:12`, `:24-26`); yaml.v3 writes one space before `#`, and
   `changed_keys` compares the raw value text, comment included (`common.py:286`, `:361-372`). In `smoke3-fast` and
   `smoke4` the three retry keys are Fast-tier keys that the Fast flow stages (`cmd/mcp-server-magictools/config.go:222-224`)
   and R3 allows, so only the two unknown keys show. Candidate class: product, against record 0001's driver "Preserve
   every setting, comment, credential reference, and formatting choice outside the field set the user explicitly
   changes" (`0001-MADR-make-configure-updates-lossless.md:23`) and R3's "every other line, comments included, is
   unchanged"; a harness that compared values without comments would hide the rewrite, not remove it. Next likely,
   not seen: `yaml.Marshal`'s default four-space indent against the fixture's two would then fail R3's line check
   (`ci_smokes.py:311-317`).
2. `smoke3-backplane`. pterm's select ranks matches with `fuzzy.RankFindFold` (pterm v0.12.83,
   `interactive_select_printer.go:281`). "Enable" is a fuzzy subsequence of "Keep current (disabled)" as well as of
   "Enable shared LLM backplane" (`config.go:528-529`), and the transcript shows the shorter option ranked first. The
   harness's filter text (`ci_smokes.py:615`) does not single out the option, which H2 (e) requires. Candidate class:
   harness.
3. `smoke4-no-endpoint`. go-llmprovider-sdk v1.35.0 prints "using the built-in catalog" only on its paths at
   `wizard/configure.go:1196` and `:1212`; for Claude, whose static catalog has recommendations and whose listing
   carried the sink's refusal, it prints "live model listing for ... is unavailable (...); search covers the built-in
   catalog only" (`:1216-1220`), the line the transcript ends on. The harness waits for the first wording
   (`ci_smokes.py:655`). Candidate class: harness expectation. R4b's later assertions (no `api_url`, the one `CONNECT`)
   were not reached.

#### Owner rulings (pass 5 review), 2026-12-13

- **L21.** "Pushes to main changing non-Markdown files (Recommended)". Recorded as row L21.
- **L22.** "Gate starts at first all-green commit (Recommended)". Recorded as row L22.
- **L23.** "Land the CLAUDE.md text with the gate (Recommended)". Recorded as row L23; the PLAN moves CL1 into the gate's
  phase (Phase 11), before any local run.
- **L20, the owner's words.** "it is in fact ollama running on this host. we need to fix this in a flexible and dynamic
  way that allows full functionality moving forward. provide 3 options with solutions not just workarounds. also, if
  ollama is running why would that not be a good thing? it would allow us to actually test the wizard against a live
  ollama instance?"
- **L20, the option the owner then chose.** "Configurable discovery + live family (Recommended)": "go-llmprovider-sdk
  gains a discovery-endpoints option (its own record and release); magictools passes it through. The harness gets two
  families: deterministic cases point discovery at the test stub (same result on every host), and a live-provider
  family runs wherever a real Ollama is found, proving discover, model list, config and a real call end to end. This
  Mac tests its live Ollama today." The other two options of that prompt are not recorded in this pair.
- **L20, the correction (the coordinator, 2026-12-13).** That choice rested on a wrong premise. This module never sets
  `wizard.Options.LocalServers` (no `LocalServers` in its Go code; `config.go:657-671`; this record's 2026-12-11
  amendment and the PLAN's D1), so the SDK's seven-port discovery never runs in it (E16). A live Ollama affects the
  smokes through the Ollama provider's pre-filled default endpoint on port 11434, not through discovery. A
  discovery-endpoints option passed through alone would therefore not redirect the deterministic cases. go-llmprovider-sdk's
  record is now `0102-MADR-configurable-local-server-discovery.md`, proposing `WithDiscoveryEndpoints` and
  `LocalServerEndpoints`. The owner was asked again how the override should reach this module. L20 stayed open until
  the second ruling below; what the first choice decided independently of the mechanism, the two families, is
  recorded in L20a to L20l.

- **L20, the second ruling (2026-12-13).** "Discovery + magictools handles pre-fill (Recommended)", option 1 below;
  its full text is in row L20. Recorded as row L20.
- **L20k (2026-12-13).** "option 3, built into the sdk wizard so any consumer gets it" (option 3: "Offer, but mark
  unsupported — List unsupported servers greyed out with a reason."). Recorded as row L20k, replacing its earlier text.

**L20, how the deterministic family's redirect reaches this module** (decided: option 1, as ruled above; the options as
put to the owner):

1. **This module turns on the wizard's discovery and passes the endpoints, and handles the pre-fill in a record of its
   own.** `configureTier` sets `LocalServers` and passes go-llmprovider-sdk 0102's endpoints option; the Ollama
   pre-fill, which discovery does not touch, is redirected by a separate record of this module. Cost: two changes in
   this module (one of them a new record), and L20k's case, a found server this module cannot serve, arises.
2. **The SDK adds a default-base-URL override.** A caller option replaces a descriptor's pre-filled default endpoint;
   this module passes it for the deterministic cases. Cost: an SDK change beyond 0102 (in it or in another SDK record)
   and its release before the redirect; discovery stays off here.
3. **The override reaches the pre-fill implicitly.** go-llmprovider-sdk 0102's endpoints option also sets the pre-fill
   of a local descriptor whose port it names, so one option redirects both. Cost: an implicit coupling inside the SDK,
   decided in 0102, and this module still has to turn the option on.

**L20, the first options** (superseded 2026-12-13 by the owner's request for three solutions; kept as put):

1. **Locally, a listener found before the run is a `note`, and each wizard case must show the stub's endpoint typed
   and its listing asked for (Recommended).** The local-server probe is off (the PLAN's D1); a server on 11434 matters
   only if the wizard's pre-filled endpoint were kept, and the harness clears it and types the stub's (Phase 0 step 4
   of the build) and asserts the stub saw the listing (R3). Cost: a local-mode branch in I5 with a P2 test that a kept
   pre-filled endpoint still fails the case; CI keeps the refusal.
2. **The gate refuses until the owner stops the local server for the run.** Cost: another service stopped, or a manual
   step, before every gate run on that host.
3. **Wizard cases run only on hosts with the ports free.** Cost: this macOS machine loses native wizard coverage,
   against O2's "native coverage on all three hosts".

**L21, which pushes to `main` need the gate** (decided: option 1, as ruled above; the options as put to the owner):

1. **Every push to `main` that changes a file other than Markdown (Recommended).** A record, guide or README edit cannot
   change a smoke's outcome. Cost: CL1 must state the rule exactly; a mixed push needs the gate.
2. **Every push to `main`.** Cost: three service stops for a typo in a record.
3. **Only before a tag.** Cost: against O1 ("before it hits CI after pushes"); a defect could sit on `main` until a tag.

**L22, the gate as a push requirement while a product defect keeps a smoke red** (decided: option 1, as ruled above; the
options as put to the owner):

1. **The requirement starts at the first commit whose gate is green on all three hosts (Recommended).** Until then
   pushes follow today's rule, this pair's phases and a product record's fix included; CL1 names the commit. Cost: a
   window in which `main` moves without the gate; T2 still stops a tag.
2. **A known-red list with expiry, like V5's allowlist.** A case listed by an owner ruling, with an expiry date, passes
   the gate as `known-red`. Cost: a new mechanism with its own tests and plants; a red smoke can become normal.
3. **The failing case leaves the case lists until its record lands.** Cost: R3 or R4 unguarded locally and on tags
   meanwhile; W1's case-list test changes twice.

**L23, the order of the rule change and the first local runs** (decided: option 1, as ruled above; the options as put to
the owner):

1. **Land CL1 with the gate (Phase 11) and run the first local runs after it (Recommended).** The permission exists
   before any built binary runs. Cost: for one phase the rule names a gate that has not yet passed; Phase 13 shrinks to
   the read-back.
2. **Keep the order; Phase 12 runs on the accepted row O2 as its authority, cited in its brief.** Cost: for one phase
   `CLAUDE.md` contradicts what an agent is told to do.
3. **Commit CL1 at once under the bootstrap exception, before any phase.** Cost: the rule names a script that does not
   exist yet.

**V6, what the scan can see on a stripped asset** (decided: option 1, as ruled above; the options as put to the owner, E10):

1. **Link the release assets with `-w` only (Recommended; chosen).** The three platform targets of `Makefile:40-54` drop `-s`, so
   each asset keeps the symbol table govulncheck reads and the ruled symbol-level gate refuses only linked vulnerable
   code, on the file that ships. Cost: a Makefile change in this build (four ldflags strings) and assets about 10 %
   larger (linux/amd64 at HEAD: 33,398,944 to 36,747,070 bytes); `asset_vulncheck.py` first refuses an asset without
   a symbol table (`go tool nm <file>` must list `runtime.main`; it reads the file, never runs it; plant: a stripped
   asset, FAIL), so the gate cannot silently fall back to module precision, and V4's real red is a `-w`-only go1.27.4
   asset.
2. **Keep the assets stripped; the gate runs at module precision.** Every advisory against the asset's Go version or a
   module in its build information refuses it, linked or not, with V5's allowlist as the only relief. Cost: the gate
   behaves like the review's "any finding" option the owner did not choose, so more pushes turn red than the ruling
   expected; nothing in the build changes.
3. **Scan an unstripped twin.** The `go` job also builds each platform without `-s` and `release` scans the twin, while
   the stripped asset ships. Cost: the scanned file is not the shipped file, against this record's driver; a second
   build per platform per run.

**K1, the build kind of CI's assets** (decided: option 1, as ruled above; the options as put to the owner, E11). Option 1's "the rehearsal smokes the stamp the tag ships" and option 2's "nothing exercises the release stamp before the tag run" overstated: no smoke reads the stamp (E11), so the only difference between them is which stamp the rehearsal artifacts carry; the check is static either way.

1. **Fix it in this record (Recommended; chosen).** The `go` job's build passes `BUILD_KIND=release` on the tag build and on the
   rehearsal (`v0.0.0`), so the rehearsal smokes the stamp the tag ships; C8's `build-kind-release` case refuses a build
   line without it (plant: the argument dropped, FAIL); `TestBuildKindMapping` (`update_test.go:120`) already pins the
   mapping. Cost: one `ci.yml` argument and one contract case; rehearsal artifacts, never published, carry a release
   stamp at 0.0.0; installed v1.6.0 binaries are stamped local, so the first update to v1.7.0 still needs `--force` or
   the installer, and only later updates benefit.
2. **Stamp tags only.** As option 1, but the rehearsal keeps `local`. Cost: the rehearsal smokes a different stamp from
   the one the tag ships, and nothing exercises the release stamp before the tag run.
3. **A later record; v1.7.0 ships local-stamped.** Cost: the defect carries one more release (v1.7.0 also needs
   `--force` to be updated), and S1's release-notes line must name it too.

### State table, pass 5, record pass 3 (2026-12-13; proposed)

Rows added by the third record pass of the pass-5 amendment, one per owner ruling and per finding of the review of
record pass 2 (named in each condition). The same rules as the pass-5 table apply: every test runs against fakes in
temporary directories, and no test touches a real service.

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| O3 | the owner's ruling on the Linux route, 2026-12-13 (review Q1; resolves C2) | decided. Verbatim: "Land 0047 before anything": the whole 0045 pass-5 work waits until dotfiles 0047 has landed (its `run-on-host --no-wsl`); Phase 9 then re-grounds against the landed flag. Outcome: the entry gate of the PLAN's Phases 9 to 14 is dotfiles `0047-MADR-local-container-sandboxes-for-dev-host-test-runs.md`'s row R1 built and committed in the dotfiles repository, and the installed `run-on-host --help` naming `--no-wsl`. Until then no pass-5 phase starts, Phase 10 included. Phase 9 step 4 reads the landed flag's code (passed to `pick-host`, refused with `--distro`) and re-cites G2's and CL1's Linux command against it. C2's three effects end: Phase 9 no longer stops on a missing flag, Phases 10 and 11 are not blocked behind it, and CL1 publishes no command that exits 2 | the entry gate read from the dotfiles repository's `git log` and `run-on-host --help` (read only), recorded in Phase 9's execution record; CL1's Linux command run in Phase 12 step 2 |
| O4 | the owner's ruling on the Windows pipe, 2026-12-13 (review Q2; resolves M6) | decided. Verbatim: "Overridable pipe name (Recommended)": a separate small magictools record makes the IPC pipe name overridable by environment; the gate sets a per-run name so the test serve never touches the live pipe; the Windows gate counts only after that record's build. Outcome: that record, not yet written, numbered by `check_records.py --next` when written, is a dependency of the Windows gate run alone (G2's third route, the PLAN's Phase 12 step 3); this pair names its variable by a dated amendment when it is written; the harness side is W2 | W2's cases; the PLAN's Phase 12 step 3a |
| O5 | the owner's ruling on the restore, 2026-12-13 (review Q3; resolves M1) | decided. Verbatim: "Detached restore (Recommended)": the restore runs in its own process group outside run-heavy's kill and clears the stopped-marker itself, logging to the gate's state directory. Outcome: L25 (the restorer), L11a (a killed gate), L10a (a failed restore), L12a (two restores), L10b (the owner first, and a stale marker); L6, L10 and L11 amended in place | those rows' tests |
| W2 | the scratch `serve` and the live pipe on Windows (M6, O4) | decided: on Windows the harness puts the pipe-name record's variable (one constant, `PIPE_NAME_VAR` in `ci_smokes.py`, named by that record) *(Amended 2026-12-14 by magictools `0049-MADR-make-the-windows-ipc-pipe-name-overridable.md` row X1, accepted that day: `PIPE_NAME_VAR = "MCP_MAGIC_TOOLS_PIPE_NAME"`; under the override the Windows case's auth file is `<per-run name>_auth.json` in the same directory (0049 A1 to A5), so L3a's case-side check names that file; L24 needs no change, because 0049 R4 makes `service stop` ignore the variable in the gate's environment)* in every child's environment through I2's allowlist, with the value `magictools_smoke_<pid>_<16 random hex>`, new per harness run and never `magictools_<user>`; CI's Windows runner gets it too, where it is harmless. Locally (`--live-snapshot`) on Windows, before the first `serve` case, the harness reads the binary's bytes, never running it, for the variable's name; absent: `FAIL pipe-name: <binary> does not read <variable>; waits for the pipe-name record`, every `serve` case of the run FAIL and not run, exit 1. While a `serve` case runs, the harness asserts that `\\.\pipe\<per-run name>` exists, else `FAIL pipe-name: serve did not bind the per-run pipe` and the case stops at once. POSIX is unchanged: the socket is `magictools.sock` in the child's temporary directory (E20), which I2 already points into the case | P2 `pipe-name-per-run` (fake win32 environment: the variable present, not `magictools_<user>`; plant: the variable dropped from the allowlist, FAIL), `pipe-name-distinct` (two runs, two names; plant: a fixed name, FAIL), `pipe-override-absent` (a fake binary file without the name, local mode: the `serve` cases not run and FAIL; plant: the byte check skipped, FAIL), `pipe-bound-per-run` (the existence check injected; plant: the check skipped, FAIL), `socket-in-case` (POSIX: a fake `serve` records a `TMPDIR` inside its case; plant: `TMPDIR` passed through, FAIL); the Windows-only cases also run on the laptop, fakes only, in the PLAN's Phase 12 step 3a |
| L25 | the restorer (O5) | decided. Armed before anything is touched: after the lock (L12) and L9a's classification, and only when the service was found running, the gate writes L10's marker (run id, UTC stop time, the found state, the installed binary, L2a's ports) and spawns `smoke_gate.py --restore <run id>` detached: on POSIX in a new session (`start_new_session=True`), which `run-heavy`'s group signal and kill do not reach (E18); on Windows through a short-lived intermediate that exits at once, with `CREATE_NEW_PROCESS_GROUP`, `DETACHED_PROCESS` and `CREATE_BREAKAWAY_FROM_JOB`, which `taskkill /T`'s tree walk and an enclosing job do not reach. Its stdin is a pipe whose write end only the gate holds; its output goes to `restore-<run id>.log` in the state directory; its environment is the gate's (L24); it holds the restore lock (L12a) for its whole life. It writes `armed <run id>` to its log; the gate waits at most 10 s for that line and, without it or when the spawn fails (a refused breakaway included), exits 2 having stopped nothing. The restorer acts on a line from the gate or on end of file (the gate gone, by any means): L10b's running check, then L6's one `service start` and verification; it writes `result-<run id>.json` (`run`, `outcome` of `restored`, `failed` or `already-running`, `time`, `why`, and on failure the owner's command), removes the marker on `restored` or `already-running` only, and exits. The gate, while alive, tells it to act from its `finally` and its signal handlers, then waits at most 180 s for the result (90 s for the action, E19, L6's 60 s, 30 s margin) and prints `ok service-restored`, `note service: already running` or `FAIL service-restore: <why>`; no result in time is `FAIL service-restore: no result after 180 s; restorer <pid>; <result path>`, exit 3. The state directory: `$XDG_STATE_HOME/magictools-smoke-gate` (default `~/.local/state/magictools-smoke-gate`) on Linux, `~/Library/Application Support/magictools-smoke-gate` on macOS, `%LOCALAPPDATA%\magictools-smoke-gate` on Windows; outside the repository and the live paths | `smoke_gate_test.py`: `restorer-armed-first` (the fake records the spawn and `armed` before any `service stop`; plant: the stop before arming, FAIL), `restorer-not-armed` (the spawn stub never writes `armed`: exit 2, no `service stop`; plant: the gate stops anyway, FAIL), `restorer-breakaway-refused` (Windows creation flags, the spawn raising access denied: exit 2, nothing touched; plant: the error ignored, FAIL), `restorer-acts-on-eof` (the write end closed with no line: one start; plant: act only on a line, FAIL), `state-dir-outside` (the path under neither the repository nor a live path; plant: the state directory under the configuration directory, FAIL) |
| L11a | the restore against a kill (M1, O5) | decided: a timeout or interrupt of the gate (`run-heavy`'s SIGTERM and, 10 s later, SIGKILL of the group, or Ctrl-Break and `taskkill /T /F`, E18; an agent's tool timeout; a dropped session) ends the gate and its smoke children, not the restorer, which acts on end of file and restores within its own bounds. The next gate run waits for it (L12a). Power loss leaves the marker, which is L10b's | `term-then-kill-10s` (POSIX: the gate under test in its own group; SIGTERM to the group, SIGKILL 10 s later, while the fake `service start` takes 30 s: `restored`, the marker gone, one start; plant: the restorer spawned in the gate's group, FAIL), `restore-after-gate-killed` (SIGKILL with no SIGTERM: the same; plant: act only on a line, FAIL); on the laptop, fakes only, in the PLAN's Phase 12 step 3a: `break-then-taskkill` (Ctrl-Break, then `taskkill /T /F` on the gate under test: the restorer survives and restores; plant: no intermediate, the restorer a direct child, FAIL) |
| L10a | the restore fails (O5) | decided: one `service start` and one verification, no retry. On failure the restorer writes `outcome: failed` with the reason and the owner's command, keeps the marker and exits; the gate, if alive, prints `FAIL service-restore: <why>` and the result file's path and exits 3 | `restore-fails` (the fake `service start` exits 1: `failed`, the marker kept, the gate exit 3; plant: the marker removed on failure, FAIL), `restore-verify-fails` (start exits 0, health never answers in 60 s: `failed`; plant: the verification skipped, FAIL) |
| L12a | two restores race (O5) | decided: every restore, the armed restorer and `--recover` alike, holds the restore lock (`fcntl.flock` on POSIX, `msvcrt.locking` on Windows, on `restore.lock` in the state directory) while it reads, acts on and removes the marker. A second restore blocks on it for at most 300 s (then exit 2, nothing done) and re-reads the marker: absent is `note restore: already done (<earlier outcome>)`, exit 0, no service command. A gate that holds its run lock (L12) takes the restore lock too before it reads the marker, so it waits for a restorer still acting | `restore-race` (the armed restorer and a `--recover` over one fake: exactly one `service start`, the second prints `already done`; plant: the lock skipped, two starts, FAIL), `gate-waits-for-restorer` (a restorer holding the lock while a new gate starts: the new gate's stop follows the restorer's result; plant: the marker read without the lock, FAIL) |
| L10b | the owner acted first, or a marker with no restorer (M11, O5) | decided. At act time the restorer classifies the service as L9a does; running (the owner restored it by hand, or L14's manager restart) is `outcome: already-running`: no start, the marker removed. A gate that, holding both locks, still finds a marker never acts on it: `FAIL stale-marker: <marker>; last result: <result or none>`, exit 2, nothing stopped or started. Only the owner clears it: `smoke_gate.py --recover` runs the restorer in the foreground (the same running check, then the start), and `--clear-marker` removes it and leaves the service as it is. An owner who restored by hand and later stopped on purpose is never overridden | `restore-owner-first` (the fake reports running at act time: no start, `already-running`, the marker gone; plant: start always, FAIL), `stale-marker` (a marker and no restorer at gate start: exit 2, no service command; plant: the gate starts the service from the marker, FAIL), `recover-starts` (the fake stopped: one start), `clear-marker-leaves` (no start; plant: `--clear-marker` starts, FAIL) |
| P1c | a plant caught for the wrong reason (M3) | decided: a plant counts only after its case has run green without the plant on that host. In `--plants` mode the gate first runs the unplanted build once, in the same service window, with `--only` for every case the plant file names (the baseline); a plant whose case did not print `ok <case>` in the baseline is `not-judged <plant>: <case> not green without the plant: <line>`, never CAUGHT, and makes the gate exit 1. A `blocked` case is not green (L20f). So the plants of `smoke3-fast` and `smoke4-no-endpoint`, red without a plant (E12), and of any case a product defect keeps red (F1), wait until their case is green: the PLAN's Phase 14 | `smoke_gate_test.py` `plant-needs-green-baseline` (fake harness: baseline `FAIL X`, planted `FAIL X`: `not-judged`, exit 1; plant: the baseline skipped, so the plant counts CAUGHT, FAIL), `plant-baseline-green` (baseline `ok X`, planted `FAIL X`: CAUGHT), `plant-baseline-blocked` (baseline `blocked X`: `not-judged`) |
| P1d | plant commands on an owner machine (M2) | decided: every command in `scripts/plants/0045-smokes.json` carries the argument pair `--live-snapshot`, `{live_snapshot}`; `scripts/plant.py` is unchanged (*annotated 2026-12-15:* by this record; `0048-MADR-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md` row G22 later adds optional keys to `plant.py`, `expect`, a no-edit case, a new-file edit, `cwd` and `env`, which no case of this record's plant file uses, so its cases load, plant and are judged as before). In `--plants` mode the gate renders a copy of the plant file into its scratch with `{live_snapshot}` replaced by L3's manifest path and passes the copy to `plant.py`. Before L1 it refuses (exit 2, nothing touched) a plant file in which a command lacks `{live_snapshot}` or holds a `{...}` argument other than `{python}`, `{repo}` and `{live_snapshot}`. L20d's `live-config` plant and the baseline (P1c) take the same flag; `--only smoke5` runs with it | `plants-rendered` (the rendered copy's every command holds `--live-snapshot <manifest>`; plant: the rendering skipped, so the fake harness refuses each as the real one does, `ci_smokes.py:971-975`, FAIL), `plants-placeholder-missing` (a command without it: exit 2, no `service stop`; plant: the check skipped, FAIL), `plants-unknown-placeholder` (`{other}`: exit 2) |
| L9a | "found stopped" without the port check (M4) | decided: L9's classification, always before L3 and before any stop, from `service status`'s fields (E19; Phase 9 reads its output format) and L2a's ports: not installed (`registration` false and no port accepting); running (`status` `running`, or a manager process, or L13a's case); stopped (neither, and no port accepting); stopped but listening (`status` not running and a port accepting): `FAIL service-state: <port> listens but the service reports stopped`, exit 2, nothing touched, for the owner | `stopped-but-listening` (the fake reports stopped and listens on the IDE port: exit 2, no stop, no case; plant: the port check skipped for a stopped service, FAIL); L9's `found-stopped-left-stopped` and `not-installed` now with every port closed |
| L13a | the Windows task stopped but enabled (M5) | decided: the gate reads `enabled` (E19). Not running but enabled is classed running, because the one-minute trigger would start it during the run: the gate arms the restorer and runs `service stop`, which disables it, and the restorer's `service start` re-enables it first, so the task ends enabled, as found, and running, as the trigger would have made it. Not running and disabled is stopped and left so (L9) | `enabled-not-running` (fake Windows status: not running, `enabled` true: a stop, and a start at the end; plant: classed stopped, FAIL), `disabled-not-running` (no stop, no start) |
| L3a | the live auth file outside the live paths (M7) | decided: L3's manifest and L5's re-hash also cover each candidate path of the live auth file (`magictools_auth.json` at the root of `$XDG_RUNTIME_DIR` when set, of the user cache directory, and of the temporary directory; E20), recorded absent when absent. Between L3 and L5 the service is stopped, so the file must not change; a scratch `serve` that wrote it would. Its content is hashed, never printed | `auth-file-hashed` (a fake live auth file at a fake cache root, rewritten during the fake run: `FAIL live-state` naming it; plant: the candidates left out of the manifest, FAIL), `auth-file-absent` (absent before and after: no FAIL; created during the run: FAIL) |
| L24 | the environment of the installed binary's commands (M8) | decided: the gate and its restorer run `service status`, `stop` and `start` with the gate's own environment, unchanged; I2's allowlist applies to the harness's children only. On Linux the gate requires `XDG_RUNTIME_DIR` set to an existing directory (`systemctl --user` needs it, and the live auth file sits there), else exit 2 before anything is touched | `service-env-inherited` (the fake controller records its environment: the gate's, `HOME`, `XDG_RUNTIME_DIR` and `LOCALAPPDATA` included; plant: the allowlist builder used, FAIL), `restorer-env-inherited` (the same for the restorer), `linux-no-xdg-runtime` (unset: exit 2, no service command; plant: the check skipped, FAIL) |
| L15a | F1's evidence from a remote host (M9) | decided: `make smoke-gate` passes `$(GATE_ARGS)` to the gate (`make smoke-gate GATE_ARGS=--keep`). With `--keep`, after the run, the gate prints for each case that printed `FAIL` or `blocked` a block from `begin evidence <case>` to `end evidence <case>`: a unified diff of each of the case's three configuration files against its rendered fixture, and the cleaned transcript's last 200 lines; never `magictools_auth.json`, the database or the log. Fixtures hold sentinels only (I2) and the live family's files no key, so the block is safe in a log. It reaches the session's scratch through `run-on-host`'s output; the kept directory stays in the remote temporary directory and is not fetched | `keep-prints-evidence` (fake harness FAIL with a kept case: the block with a diff and the transcript tail; plant: the block omitted, FAIL), `keep-excludes-auth` (a case holding `magictools_auth.json`: its content absent from the output; plant: the whole directory printed, FAIL); `make -n smoke-gate GATE_ARGS=--keep` prints the command with `--keep` |
| L20m | the live call (M10) | decided, correcting the review's premise that the pool retries three times: it makes one attempt (E20). (a) `live-call` asserts status 200, a non-empty `text`, `model` equal to `ollama (fast)`, the pool's form (E20), and `llm pool: request completed` in the log; `live-config` pins the chosen model (L20n); `max_tokens` stays in the request, as its shape requires, and nothing is asserted on it, since the pool does not pass it on. (b) L20l picks the smallest chat model without the `thinking` capability when one is listed; when every chat model has it, the smallest is used, and a 200 reply with an empty `text` is `skip live-call: <model> is a thinking model and returned no text; the fast tier sends no reasoning control`, never `ok` and not a FAIL; the other live cases still run. (c) The case's configuration sets `timeout_seconds` to the harness's call bound minus 30 s (150 s by default) through `ConfigEditor`, so the provider client's 2 min and the pool's ceiling end a slow call with an error status before the harness's bound (180 s, `--live-timeout`) | P2 `live-model-field` (a fake `serve` replying `ollama (fast)`: ok; another value: FAIL; plant: the field not compared, FAIL), `live-thinking-model` (a fake Ollama listing a smaller thinking model and a larger plain one: the plain one chosen; only a thinking model whose reply text is empty: `skip live-call`, no `ok live-call`, no FAIL; plant: the thinking model chosen first, FAIL), `live-bound-order` (the fake `serve` records a `timeout_seconds` below the harness bound; plant: equal to it, FAIL); *(D13 item 1, owner ruling 2026-12-13, "No fallbacks in the live case (Recommended)": the live family's rendered config sets `fallback_models: []`, so a failed live call loads no further model; `live-no-fallback` (the rendered live config holds an empty fallback list, and a fake `serve` whose primary fails reports no second model request; plant: a fallback model left in the rendered config, FAIL))* |
| L20n | `live-config` and F1's cause 1 (C1) | decided: `live-config` asserts the live family's own claims only: after Save, `config.yaml` names provider `ollama`, the model L20l chose and the offered endpoint as `api_url`. It does not repeat R3's lossless-write assertion (`changed_keys` holds only Fast-tier keys, comments unchanged), which `smoke3-fast` owns and F1's cause 1 already fails (`store.go:79`; the fixture's lines 5 and 12). So cause 1 does not turn `live-config` red, Phase 12's expected `ok live-config` stands, and L20d's plant (the Fast save writes the previous model) is caught by the model check, judged under P1c. Cost: on a host where `smoke3-fast` is `blocked` (L20f), nothing re-checks the lossless write until Phase 13; F1 already names the defect | P2 `live-config-own-claims` (a fake save that re-spaces a comment and writes the chosen model: `ok live-config`; one that writes the previous model: FAIL; plant: the model not compared, FAIL); L20d's Go-source plant under P1c |
| L2a | the LLM port (M12) | decided: L2 and L9a poll the IDE port (the service definition's `MCP_ENDPOINT_IDE_PORT`, else 48080) and the LLM port: `MCP_ENDPOINT_LLM_PORT` in the service definition, else `configuration.intelligence.llm_port` of the live `config.yaml`, read with `common.py`'s `ConfigEditor` and only that key kept, else 48081 (E19). A live `config.yaml` that cannot be read, or a malformed `llm_port`, is exit 2 before anything is touched | `llm-port-from-config` (a fake live `config.yaml` with `llm_port: 49181` and a fake listening there after the stop: `stop-not-verified`; plant: 48081 fixed, FAIL), `llm-port-default` (no key: 48081), `llm-port-malformed` (exit 2, nothing touched) |
| CL2 | `CLAUDE.md`'s exit-3 instruction (C3) | decided: CL1's third paragraph says that only the gate and the owner stop or start the service; after exit 3 or a `stale-marker` exit an agent runs nothing more against the service and tells the owner, quoting the result file; the owner restores with `--recover`, or the service commands and then `--clear-marker` (L10b; CL1's block as amended; record pass 4) | CL1 read back whole in Phase 11; `CLAUDE.md` holds no instruction for an agent to run `service start` (read back) |
| RT1 | the record's own text on L20 (C4) | decided: the PLAN's Phase 11 ("Nothing here depends on L20's open mechanism") and this record's L7 ("L20 open") are corrected in place: L20 was decided on 2026-12-13, its mechanism is built in Phase 13, and Phase 11 does not depend on it | Phase 11 and L7 read back; outside dated history, no pass-5 text calls L20 open |

#### Owner rulings (pass 5, record pass 3), 2026-12-13

Verbatim from the review of record pass 2, each recorded as a row above:

- **Q1, the Linux route.** "Land 0047 before anything" — the whole 0045 pass-5 work waits until dotfiles 0047 has
  landed (its `run-on-host --no-wsl`); Phase 9 then re-grounds against the landed flag. Row O3.
- **Q2, the Windows pipe.** "Overridable pipe name (Recommended)" — a separate small magictools record makes the IPC
  pipe name overridable by environment; the gate sets a per-run name so the test serve never touches the live pipe; the
  Windows gate counts only after that record's build. Row O4.
- **Q3, the restore.** "Detached restore (Recommended)" — the restore runs in its own process group outside run-heavy's
  kill and clears the stopped-marker itself, logging to the gate's state directory. Row O5.

### State table, pass 6 (2026-12-15; accepted): the contract reads step and job attributes, and pins `make race` and lint

**Status of this pass: `accepted`.** Every row accepted before it stays accepted; rows CC1 to CC20 were accepted by the
owner on 2026-12-15 ("Accept all; I commit (Recommended)"), and the PLAN's Phase 15 is approved and waits for the
owner's `do phase 15`. The owner, 2026-12-15, on the
follow-ups of the 0048 build: "scope and spec these". Records only: nothing was built, staged or committed for this pass.
No row is open. The missing-case review of the same day (no owner ruling needed) found four layouts the line reader
cannot see (E25); they are rows CC17 to CC20, with CC6 and CC8 amended.

**Evidence, read or observed at HEAD `c3bb6b2` on 2026-12-15.**

- **E21, what the reader reads [read].** `scripts/ci_contract_check.py`: `steps()` (`:150-159`) starts a step at a
  line of six spaces and a dash; `step_value()` (`:323-330`) reads an inline key eight spaces in; `if_value()` (`:106-121`) folds a
  job-level `if:` only. No function reads `continue-on-error:` or `shell:` at any level, a step-level `if:` is read only
  by `fleet-consumer-smoke` (`:504`, inline, as a lookup key) and by `rehearsal-version-output` (`:286`, the build step
  only), and no case reads a job-level `if:` of `go`, `race` or `go-native`, or the workflow's or a job's `defaults:`.
  A key written on a step's first line (`- if: false`, six spaces in) is not seen by `step_value()`.
- **E22, the gap observed [scratch copies of `ci.yml`, the checker at HEAD, never the tree].** Each of six planted
  copies exits 0 with no `FAIL` line: `continue-on-error: true` on the `race` job's Race step; `if: false` on the
  fleet step "Test (fleet, cgo-free)"; `shell: "true {0}"` on the root "Vet" step; the `GOOS=windows … make lint` line
  deleted from the Lint step; the Race step's `run` changed to `make test`; `if: false` on the `race` job. The 0048
  build's review saw the same for `p48-iffalse.yml` (0048 PLAN, Phase 1 pass 2).
- **E23, the workflow today [read, `ci.yml` at HEAD].** No `continue-on-error:` anywhere. Step-level `if:` only in
  `go-native`: "Fleet consumer smoke" twice (`:310`, `:314`), "Installer (PowerShell harness, pwsh)" (`:320`) and
  "Installer (PowerShell harness, Windows PowerShell 5.1)" (`:324`). Job-level `if:` only on `smoke` (`:333`),
  `release` (`:377-380`), `installer-check` (`:483`) and `publish` (`:522-524`), each pinned exactly by T1 and T2.
  Step-level `shell:` only on `smoke`'s "Smokes" (`:364`, `bash`) and `installer-check`'s "Install the staged release
  with its own installer" (`:504`, `bash`). `defaults:` only on `go-native` (`:269-271`, `shell: ${{ matrix.shell }}`),
  whose two matrix rows set `shell: bash` (`:263-264`); no workflow-level `defaults:`. The `race` job's one run step
  is "Race", `run: make race` (`:253-254`). The `go` job's "Lint" step (`:120-127`) is a `run: |` block of six lines:
  `set -euo pipefail`, the pinned `go install`, `make lint`, a comment, and the `GOOS=windows` and `GOOS=darwin` calls.
  No YAML anchor or alias outside a `run:` body; every step starts six spaces in; the only flow mappings under `jobs:`
  are matrix rows ten spaces in.
- **E24, what the `Makefile` does [read].** `race` (`Makefile:67-69`) runs the root and fleet race lines; `lint`
  (`:79-85`) runs golangci-lint at the root and in `fleet/`. The contract reads `ci.yml` only (its docstring, `:2-3`);
  0048's `makefile-modules` reads the fleet lines.
- **E25, four layouts that pass both actionlint and the checker [observed by the review, 2026-12-15, on scratch
  copies; not re-run for this record].** (M1) A job whose first key line is not four spaces in: the `race` job's keys
  at six spaces, with a job-level `continue-on-error: true` and a compact `steps:` at six. (M2) A step whose keys sit
  at ten spaces (a step opened by six spaces, a dash, three spaces and `name: Vet`, with `continue-on-error: true` at
  ten). (M3) A quoted key at job level
  (`"if":`), which `if_value()` (`:111`) does not read. (M4) A `go-native` matrix row in block form with
  `shell: pwsh`. None exists in `ci.yml` today (E23); each is a reader bypass, not a workflow defect.

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| CC1 | `continue-on-error:` on a step, any job, root or fleet (E22) | decided: absent, or exactly `false`. Any other value (`true`, `yes`, a quoted value, an expression `${{ … }}`) FAILs. Read wherever the step can carry it: eight spaces in, or as the key of the step's first line (`- continue-on-error: …`, six spaces in); a quoted key (`"continue-on-error":`) is the same key | new case `no-continue-on-error`; workflow plants, each FAIL: on "Test (fleet, cgo-free)"; on the root "Vet"; on the Race step; as the first key of the Lint step; `${{ true }}` on "Vet"; the key quoted. Equivalent (must pass): `continue-on-error: false` on "Vet". Checker plant: the step-level read skipped, the test FAILs |
| CC2 | `continue-on-error:` on a job | decided: absent or exactly `false`, on every job, as CC1 | the same case; workflow plants, each FAIL: `continue-on-error: true` on `race`; `continue-on-error: ${{ matrix.label == 'windows/amd64' }}` on `go-native`. Checker plant: the job-level read skipped, the test FAILs |
| CC3 | a step-level `if:` | decided: absent on every step except four, each matched exactly as (job, step name, value): `go-native`, "Fleet consumer smoke", `runner.os != 'Windows'`; `go-native`, "Fleet consumer smoke", `runner.os == 'Windows'`; `go-native`, "Installer (PowerShell harness, pwsh)", `runner.os == 'Windows'`; `go-native`, "Installer (PowerShell harness, Windows PowerShell 5.1)", `runner.os == 'Windows'`. The value is read inline or from the step's first line, with every more-indented continuation line folded in by one space (T3's fold, at step level), then compared as a string. Each allowed triple must match exactly one step. A step without a name is named by its job and position | new case `step-if-pinned`; workflow plants, each FAIL: `if: false` on "Test (fleet, cgo-free)" (E22, the 0048 review's plant); `if: false` on the root "Vet"; `if: ${{ false }}` on the Race step; `- if: false` as the first key of the Lint step; the pwsh harness step's value changed to `runner.os == 'Linux'`; an allowed value continued on a more-indented line `&& false`. Checker plants: the allowlist matched by step name only (value ignored), the test FAILs; the continuation not folded, the test FAILs |
| CC4 | a job-level `if:` | decided: absent on `go`, `race`, `go-native` and on any job not named in T1 or T2; `smoke`, `release`, `installer-check` and `publish` keep T1's and T2's exact strings, read by the existing cases. So a job added later carries no `if:` without a change to this row | new case `job-if-pinned`; workflow plants, each FAIL: `if: false` on `race` (E22); `if: github.event_name == 'pull_request'` on `go-native`; a new job `extra` with `if: false`. The T1 and T2 plants stay as they are. Checker plant: the case reads `go` only, the `race` plant passes and the test FAILs |
| CC5 | a step-level `shell:` | decided: absent on every step except two, matched exactly as (job, step name, value): `smoke`, "Smokes", `bash`; `installer-check`, "Install the staged release with its own installer", `bash`. A custom shell template such as `true {0}` is refused like any other value; the row claims nothing about how a runner treats it | new case `step-shell-pinned`; workflow plants, each FAIL: `shell: "true {0}"` on the root "Vet" (E22); `shell: pwsh` on "Test (fleet, cgo-free)"; the "Smokes" shell changed to `sh`. Checker plant: the allowlist matched by job only, the test FAILs |
| CC6 | `defaults:` on the workflow or a job | decided: no workflow-level `defaults:`; a job-level `defaults:` only on `go-native`, exactly `run:` / `shell: ${{ matrix.shell }}`, and each of `go-native`'s matrix rows sets `shell: bash`; `go-native`'s `matrix:` holds no key other than `include` (a block-form or per-axis `shell` there is refused; review M4, E25) | new case `defaults-pinned`; workflow plants, each FAIL: a top-level `defaults:` with `run: shell: "true {0}"`; `go-native`'s Windows row `shell: pwsh`; `installer-check` given `defaults: run: shell: ${{ matrix.shell }}`; `go-native`'s `defaults` given `working-directory: fleet`; `go-native`'s `matrix:` given a second key `shell: [pwsh]` beside `include`. Checker plants (each makes its workflow plant pass and the test FAIL): the matrix rows not read; the `matrix:` key check skipped |
| CC7 | CI's race run (the `race` job) | decided: the `race` job has exactly one step named "Race" and its `run` is exactly `make race`, inline; CC1 to CC5 apply to it as to every step. The job's presence in `release`'s `needs` and `if:` is T2's | new case `race-make-race`; workflow plants, each FAIL: the Race step removed; its `run` `make test` (E22); `make race \|\| true`; the step renamed "Race (all)"; a second step named "Race". Checker plant: the `run` compared as a substring, the `\|\| true` plant passes and the test FAILs |
| CC8 | CI's three-GOOS lint (the `go` job's Lint step) | decided: one step named "Lint" in the `go` job whose `run: \|` body equals the six lines of E23 exactly, under the normalisation of `run_block()` (`:420-443`: the block's ten-space indent, trailing whitespace and trailing blank lines only), as G20 pins the fleet tidy body. The comment line is part of the pinned body, so a reworded comment is a contract change, as T3 states for the `if:` strings. **Maintenance cost (review CC8):** a golangci-lint bump must now change three places in one commit, `ci.yml`'s pinned `go install` version, the `Makefile` hint and the checker's `LINT_BODY` constant, where it changed two before; a bump that misses `LINT_BODY` fails `lint-three-goos`, which is the intended signal | new case `lint-three-goos`; workflow plants, each FAIL: the `GOOS=windows` line deleted (E22, the 0048 review's); the `GOOS=darwin` line deleted; `\|\| true` after the root `make lint`; `set -euo pipefail` removed; `GOOS=windows` changed to `GOOS=linux`; the `go install` version changed to `@latest`. Checker plant: the body compared as a subset of lines, the deleted-line plant passes and the test FAILs |
| CC9 | a workflow written in a layout the line reader cannot see | decided: FAIL `layout` when, under `jobs:` and outside a `run:` block body, a list item starts at an indent other than six (a step) or ten (a matrix row under `include:`), a step is written as a flow mapping (`- {` six spaces in), or a line holds a YAML anchor (`&name`) or alias (`*name`) as a value. The reader then reads only the layout it checks. (**Record pass 7, 2026-12-15, deviation (the PLAN's D14), accepted by the owner's ruling "Fix pass 3, recorded (Recommended)":** the triggers also include a `steps:` key with an inline value, and a non-item structural line in a job's steps region. Found: a new job's steps written as a flow sequence, on the `steps:` line or on the next line six spaces in, passed both the checker and `actionlint`. A line reader may still miss further layouts; the owner accepted that risk.) | new case `layout`; workflow plants, each FAIL: "Vet" rewritten as `- { name: Vet, run: go vet ./..., continue-on-error: true }`, six spaces in; the `race` job's steps re-indented to four spaces under `steps:`; the Race step given an anchor `&race` and aliased into `go-native`. Equivalents (must pass): the unplanted base, which has flow-mapping matrix rows ten spaces in and globs (`'**'`, `"v*"`, `go-bin/"${NAME}"-*`) that are not aliases. Checker plant: the indent test skipped, the re-indent plant passes and the test FAILs. CC17 to CC20 extend this case with four more layout refusals |
| CC10 | T1 to T3 | decided: unchanged, and extended in kind: CC3 to CC6 pin exact strings as T3 does, so an equivalent rewording of an allowed `if:` or `shell:` fails and is changed with its row. CC4 adds the absence rule beside T1's and T2's four exact strings, read by the same `if_value()` fold | every T1, T2 and T3 plant of `ci_contract_check_test.py` still prints its `FAIL` line; `REQUIRED_CASES` gains the eight new cases, each `ok` on the unplanted base |
| CC11 | 0048's `fleet-*` cases (G1 to G7, G11, G16, G17, G20) | decided: unchanged. CC1, CC3 and CC5 now cover the fleet steps, which those cases read only for name, `working-directory`, `env` and `run`; the two "Fleet consumer smoke" values are CC3's first two allowed triples, which `fleet-consumer-smoke` also requires, so the two cases agree. The fleet tidy body (G20) and the Lint body (CC8) share `run_block()` | every `FLEET_PLANTS` case still prints its `FAIL` line; the plants of `scripts/plants/0048-fleet-move.json` that edit `ci.yml` or weaken `ci_contract_check.py` still apply: a read shows the anchors `if calls != [GOFMT_ARGS]:`, `if body != FLEET_TIDY_BODY:` and `text = follower.rstrip()`, each with the leading indentation the plant file gives it, occurring exactly once in the changed checker |
| CC12 | 0048's G22 (`plant.py`) | decided: the checker plants of CC1 to CC9 and CC17 to CC20 are cases of a new file, `scripts/plants/0045-ci-contract.json`, in `plant.py`'s existing form (an anchor in `scripts/ci_contract_check.py`, its replacement, the command `ci_contract_check_test.py`, and the name of the test plant that must then print `FAIL`), judged by its default `FAIL <case>` line; no G22 key is needed. `scripts/plants/0045-smokes.json` is untouched (P1d) | `run-heavy -- python3 scripts/plant.py scripts/plants/0045-ci-contract.json`: every case CAUGHT |
| CC13 | `ci.yml` itself | decided: no edit. E23's workflow already meets CC1 to CC9 and CC17 to CC20, so the checker is green on it the first time it runs | `python3 scripts/ci_contract_check.py` exit 0 on the tree; `ci.yml` absent from the Phase 15 diff; `actionlint .github/workflows/ci.yml` exit 0 |
| CC14 | where the new cases run | decided: in the existing "Workflow contract" step (`ci.yml:156-160`), like every case; no new step or job | the step unchanged in the diff; CI on the owner's push prints the new cases `ok` in that step's log |
| CC15 | gaps next to these, outside this pass | out of scope, each recorded as a follow-up in the PLAN's execution record when Phase 15 closes: (1) matrix rows: removing `go-native`'s Windows row, or a `smoke` or `installer-check` row, fails no case; (2) the `run` lines of root steps other than Race and Lint ("Vet", "Test (cgo-free, all packages)", `go-native`'s "Build", "Vet", "Test"): a step can be emptied with its name kept; (3) the `Makefile`'s root recipe lines behind `make race` and `make lint` (E24): `ci.yml` is this checker's only input; (4) the reusable publish workflow's own content (C3) | none |
| CC16 | order against this record's other phases and against 0048 and 0049 | decided: Phase 15 edits `scripts/ci_contract_check.py`, `scripts/ci_contract_check_test.py` and the new plant file only. Phases 12 to 14 (paused at Phase 12) edit `scripts/magictools_smoke/`, `scripts/smoke_gate.py`, `scripts/plants/0045-smokes.json` and `CLAUDE.md`, so Phase 15 may land before, between or after them; 0049's deferred build edits neither. No freeze: the commit changes no CI file and is green alone. Its push follows `CLAUDE.md` as it reads then (CL1) | the Phase 15 diff names only its three files |
| CC17 | a job whose first key line is not four spaces in (review M1, E25) | decided: `layout` FAILs a job whose first non-blank, non-comment line after its header is not a key line four spaces in, and a `steps:`, `if:`, `continue-on-error:`, `defaults:` or `needs:` key under a job at any other indent. The reader then sees job keys only where it looks | `layout`; workflow plant, FAIL: the `race` job's keys at six spaces, with a job-level `continue-on-error: true` and a compact `steps:` at six (actionlint and the checker at HEAD both pass it). Equivalent (must pass): the unplanted base. Checker plant: the first-key indent test skipped, the plant passes and the test FAILs |
| CC18 | a step not written as six spaces, a dash, one space and a key (review M2, E25) | decided: `layout` FAILs any step line under `steps:` that is not six spaces, a dash, **one** space and a key, and FAILs a lone dash (six spaces and a dash, the keys on the following lines). So a step's first key is always where `step_value()` and CC1 to CC5 read it | `layout`; workflow plants, each FAIL: a step opened by six spaces, a dash, three spaces and `name: Vet`, with `continue-on-error: true` at ten spaces (actionlint and the checker at HEAD both pass it); a lone dash followed by `name: Vet` and `continue-on-error: true` at eight spaces. Checker plants (each makes its plant pass and the test FAIL): the one-space test skipped; the lone-dash test skipped |
| CC19 | a quoted key under `jobs:` (review M3, E25) | decided: `layout` FAILs, outside `run:` block bodies, any key at job level (four spaces), step level (eight spaces) or on a step's first line whose text before its first `:` starts with `"` or `'`. None exists today. CC1's read of a quoted `continue-on-error` stays as a second line of defence, so a quoted-key plant prints both `FAIL layout` and `FAIL no-continue-on-error` | `layout`; workflow plants, each FAIL: `"if": false` on the `race` job (it bypasses `if_value()` at `:111`); `'shell': pwsh` on a step. CC1's quoted-key plant keeps its FAIL. Checker plant: the quoted-key test skipped, the `"if":` plant passes `layout` and the test FAILs |
| CC20 | a matrix row in block form (review M4, E25) | decided: `layout` FAILs, under any job's `matrix:`, a ten-space list item that is not a one-line `{ … }` flow mapping (a block `- label:` row, or a flow mapping continued on the next line). With CC6's rule that `go-native`'s `matrix:` holds no key but `include`, every matrix row is a line the reader and CC6 read | `layout`; workflow plant, FAIL: a `go-native` Windows row written in block form with `shell: pwsh` (actionlint and the checker at HEAD both pass it). Equivalent (must pass): the unplanted base's one-line rows. Checker plant: the one-line test skipped, the plant passes and the test FAILs |

### State table, pass 7 (2026-12-21; accepted): the v1.7.0 tag run

**Status of this pass: `accepted` (2026-12-21).** Rows O6, F1a, P7, H2f, R4c, W3, W4, DW1, WF1 and RC1 are decided
under the owner's ruling O6; DV1 and PT1 were ruled by the owner on 2026-12-21 (below) and no row is open. Every row
accepted before stays accepted. The harness rows (H2f, R4c, W3, W4) and PT1's trigger are built and unstaged; the product
defect (P7) is not built here, it is `0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md`'s.

**Evidence, read or observed at HEAD `12cb783` on 2026-12-21.** Read-only `gh run view` and `gh api` reads, the
module cache, and one scratch probe outside the tree; no binary of this module ran on any of the owner's machines.

- **E26, the tag run [read: CI run 50961565408 on `12cb783`, tag `v1.7.0`, its failed-job log in the session's
  scratch].** `go`, `race` and Go (darwin/arm64) passed; Go (windows/amd64) failed (WF1); Smoke (linux/amd64) ran the
  harness's unit tests (`Ran 84 tests`, `OK`) and then the sixteen cases, with the same six `FAIL` lines and reasons as
  E12; Smoke (windows/amd64) failed in its unit-test step (W3, W4); Smoke (darwin/arm64) never started (DW1); `release`,
  `installer-check` and `publish` were skipped, so nothing was published. The six also failed on Linux and macOS in CI
  run 49149837542 on `26f2a04` (2026-12-13). **The six have failed on every run that reached them; no smoke run has ever
  been green on Linux or macOS.** T1 (`7a49155`) moved the smokes to tags, and the PLAN's Phases 12 to 14 (the local
  runs, the classification, the green gate) never ran (CC16: "paused at Phase 12"), so the first run after T1 was the
  release tag.
- **E27, the Windows smoke [read: the same log].** The unit-test step ended `FAILED (failures=1, errors=12,
  skipped=15)`. The twelve errors: every `LiveFamilyTests` case's cleanup, `reap_serve`
  (`scripts/magictools_smoke/tests/live_fakes.py:255`), calls `os.killpg`, which Windows lacks (`AttributeError`). The
  failure: `test_no_escape_ci_unchanged` (`tests/test_ci_smokes.py:384`) looks for `str(path)`, a backslash path, in
  the refusal, which prints the list's repr, `[WindowsPath('C:/…'), …] exist` (`ci_smokes.py:319`). Both tests came
  with the PLAN's Phase 11 unit B (2026-12-13), after the last Windows smoke run (CI run 49149837542, Smoke (windows)
  `success`); Phase 12 step 3a, which runs them natively on the Windows laptop, never ran.
- **E28, the darwin leg [read: `gh api .../actions/runs/50961565408/jobs` and its check-run annotations].** Smoke
  (darwin/arm64): `conclusion` `cancelled`, empty `steps`, empty `runner_name`, created 03:23:20, completed 03:38:21;
  annotations "The job was not acquired by Runner of type hosted even after multiple attempts" and "Due to capacity
  constraints, jobs targeting macOS arm64 runners may experience longer queue times." The `smoke` matrix has
  `fail-fast: false` (`ci.yml:335`), so it was not cancelled by the other legs' failures.
- **E29, the writer re-emits the whole file [observed: a scratch Go program outside the tree].** Parsing the rendered
  fixture into a `yaml.Node` and marshalling it back, as `ConfigStore.Apply` does (`internal/config/store.go:57-79`,
  `yaml.Unmarshal` then `yaml.Marshal(&doc)` after `applyPatchToAST`), gives 44 lines for 48: every nested line
  re-indented from two spaces to four, the blank lines dropped, and the two spaces before each column-aligned inline
  comment collapsed to one (`kept-by-every-writer  # …` becomes `kept-by-every-writer # …`). The reported keys are
  exactly the fixture's keys with an inline comment, so cause 1 holds, and R3's line check would fail next.
- **E30, pterm's filter [read: pterm v0.12.83 and fuzzysearch v1.1.8 in the module cache].** The select keeps every
  option in which the filter's characters occur in order, case folded (`fuzzy.RankFindFold`,
  `interactive_select_printer.go:281`), and when it keeps fewer than all, sorts them by Levenshtein distance to the
  filter (`:284-285`; `fuzzy.go:209`, `:240-242`). "Enable" keeps "Keep current (disabled)" (23 characters) and
  "Enable shared LLM backplane" (27), and the shorter ranks first: cause 2 holds.
- **E31, the SDK's notice [read: go-llmprovider-sdk v1.35.0, `wizard/configure.go:1180-1225`].** "…; using the
  built-in catalog" is printed only when the listing call itself errs (`:1196`) or a catalog with no recommendations
  carries an error (`:1212`). A non-live catalog with recommendations and an error, Claude's when the sink refuses its
  listing, prints "live model listing for %s is unavailable (%s); search covers the built-in catalog only"
  (`:1218-1220`), the line the tag run's transcript ends on: cause 3 holds.

| ID | Condition | Outcome | Check or test |
| :--- | :--- | :--- | :--- |
| O6 | the owner's ruling on the failed tag, 2026-12-21 | decided. Verbatim: "Fix smokes, re-cut as v1.7.1 (Recommended)", on the coordinator's report that the tag run failed in the Windows Go job (the known runtime fatal), in the Linux smokes (configure-wizard drift) and in the Windows smoke harness (`os.killpg`), and that nothing was published. `v1.7.0` stays an unpublished tag; the next release tag is `v1.7.1` | rows F1a to RC1 |
| F1a | F1's classification, when Phase 12 has not run | decided under O6, subject to DV1: each of the six is classed from two CI runs on the release assets (E12, E26: the same reasons on Linux and macOS) and from the sources (E29 to E31), not from the gate's kept case directories. Every candidate cause held: cause 1 (`smoke3-fast`, `smoke3-thinking`, `smoke3-embedding`, `smoke4`) is a product defect; cause 2 (`smoke3-backplane`) a harness defect; cause 3 (`smoke4-no-endpoint`) a harness expectation defect | E29's probe output and E30, E31 in the PLAN's execution record; H2f's and R4c's tests red on the old harness |
| P7 | cause 1, the configure writer | decided: a product defect against `0001-MADR-make-configure-updates-lossless.md`'s driver "Preserve every setting, comment, credential reference, and formatting choice outside the field set the user explicitly changes", and R3. Not fixed here, as Phase 12 step 5 says: its own record, `0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md` (proposed), with its PLAN. R3's expectation is not loosened: the old expectation is right | the four cases stay red until 0058 is built; 0058's own tests and plants |
| H2f | `smoke3-backplane`'s filter (E30) | decided: the harness filters "Enable shared", which keeps "Enable shared LLM backplane" alone whichever state "Keep current" shows. H2 (e) still asserts the highlighted label before Enter. The old filter was wrong: it did not single out the option, which H2 (e)'s selection by filter text needs | `select-filter-unique`: the case's dialogue, recorded, gives one filter for the backplane select, and a model of E30's filter keeps only the label among `configureBackplane`'s options (`cmd/mcp-server-magictools/config.go:527-531`) in both states. Plant: the filter back to "Enable", FAIL |
| R4c | `smoke4-no-endpoint`'s awaited notice (E31) | decided: the harness waits for "live model listing for Claude (Anthropic) is unavailable (the request failed); search covers the built-in catalog only", read from go-llmprovider-sdk v1.35.0, the version `go.mod` requires. The old text was wrong: it is the SDK's wording for other paths, which Claude's refused listing does not take. R4b's outcome is unchanged | `no-endpoint-notice` (the dialogue awaits the notice, and it is part of the tag run's line); `notice-sdk-pinned` (`go.mod` requires the version the notice was read from, so an SDK bump fails until the notice is read again). Plants: the old wording, FAIL `no-endpoint-notice`; another SDK version, FAIL `notice-sdk-pinned` |
| W3 | the harness's unit tests on Windows: the fake serve's cleanup (E27) | decided: `reap_serve` gets a Windows path. Windows has no process group, no `os.killpg`, and `os.kill(pid, 0)` there terminates the process; so it opens the fake by pid, and only when the process was created no later than its record was last written (a process that reused the pid is younger and is left alone), terminates it and waits on the handle. POSIX is unchanged | `reap-serve-windows` (Windows only: a fake serve left running is stopped by the cleanup); the twelve `LiveFamilyTests` cases pass on the Windows laptop. Plant (Windows): the Windows path removed, ERROR |
| W4 | the CI refusal's text (E27) | decided: the refusal names each existing path in the OS's own form, joined by ", ", then "exist". `test_no_escape_ci_unchanged` holds on Windows as written | `no-escape-native-paths` (the exact text, on every OS). Plant: the list repr back, FAIL |
| DW1 | a never-started darwin leg on a tag (E28) | decided: no change here. GitHub assigned no runner; `release` needs every `smoke` leg's success (T2), so the owner re-runs the run's failed jobs, as 0052's F9 recorded for `go-native`. Runner capacity is GitHub's | none |
| WF1 | the Windows `go-native` failure (E26) | decided: it is `0052-MADR-retry-windows-ci-once-on-the-go-runtime-stack-fatal.md`'s signature, in three packages; 0052's finding is recorded in its PLAN, not here | 0052's PLAN execution record |
| RC1 | what `v1.7.1` waits for | decided under O6: H2f, R4c, W3 and W4 committed; 0058 accepted, built and committed; the smokes green at one commit by PT1's route, on Linux and macOS (the sixteen cases) and Windows (W1's list); then the owner's tag. The Windows `go-native` fatal (WF1) is 0052's | the green runs' outputs in the PLAN's execution record |
| DV1 | F1 and Phase 12 class the six only after the gate reproduces them locally | decided (owner, 2026-12-21, verbatim: "Ratify it (Recommended)"): F1a's classification from CI evidence is accepted. Four of the six cases (`smoke3-fast`, `smoke3-thinking`, `smoke3-embedding`, `smoke4`) are the product defect P7 (0058); two (`smoke3-backplane`, `smoke4-no-endpoint`) are harness defects, fixed by H2f and R4c. Phase 12 step 4's local reproduction is not required for them | the pass-7 harness tests and plants (H2f, R4c); 0058's tests |
| PT1 | the smokes runnable before a tag | decided (owner, 2026-12-21, verbatim: "workflow_dispatch run (Recommended)"): `smoke`'s `if:` becomes `startsWith(github.ref, 'refs/tags/v') \|\| github.event_name == 'workflow_dispatch'`, and `on:` keeps `workflow_dispatch:`. The owner (or the coordinator on the owner's word) dispatches CI on any ref and reads the three smoke legs before tagging. A dispatch on a branch runs the rehearsal as every earlier push did (version 0.0.0), stages and publishes nothing, because `publish` stays tag-only (T2) and `release`'s `if:` is unchanged (a successful smoke satisfies it). No dispatch input is added: option 1 of the PLAN's Phase 16 said "whose input asks for it", and a bare dispatch is the smaller change, since a manual dispatch is itself the request. **T1 and O1's "ONLY on a tag push" are relaxed by this dated amendment to "on a tag push, or on a manual dispatch"**; the tag-time smokes are unchanged. Risk, stated: each dispatch costs three runner jobs, and the darwin leg can find no runner (DW1, E28), so a dispatch can stall on capacity | C8 cases `smoke-tag-only` (the exact new `if:`) and `dispatch-trigger` (`on:` holds `workflow_dispatch`), red first in `ci_contract_check_test.py`. Workflow plants, each FAIL: the dispatch half removed from `smoke`'s `if:`; the dispatch half widened to `github.event_name != 'schedule'`; the trigger removed; the trigger renamed `workflow_call`. Checker plants (`scripts/plants/0045-ci-contract.json`): the trigger never read; the `if:` compared as the tag test only |

## Consequences

- Good, because no release waits on, or asks for, an owner-run smoke or an owner-run asset check (S1, X3).
- Good, because the assets that publish are the ones smoked and scanned (C2, V1), on every push before any tag (C1, C3).
- Good, because the gate scans the file that ships at symbol precision, so it refuses linked vulnerable code only (V6).
- Good, because published assets are stamped `release`, so updates after v1.7.0 need no `--force` (K1).
- Good, because nothing in CI holds a real credential or reaches a provider, and the sink proves it per case (I2, I4).
- Good, because the job that now runs on every push holds a read-only token (C6).
- Bad, because every push now runs three more smoke jobs and the release path; on a public repository that is wall time.
- Bad, because a new symbol-level Go advisory turns every push red until the pin moves or the owner allows it (V3, V5),
  even for a change that does not touch Go.
- Bad, because the wizard is not driven on Windows (W1); its Windows coverage stays the unit suite's.
- Bad, because smoke 5 gates nothing until record 0002's row E lands (R5), and v1.7.0 ships v1.6.0's environment-secret
  defect, named in its notes.
- Bad, because the owner loses the ad hoc wizard testbed (X1).
- Bad, because each release asset is about 10 % larger without `-s` (linux/amd64 grows from 33,398,944 to 36,747,070
  bytes; V6).
- Bad, because installed v1.6.0 builds are stamped `local` (`checker.go:207`), so the update to v1.7.0 still needs
  `update --force` or the installer once; S1's release-notes line says so (K1).
- Bad, because a rehearsal artifact, which is never published, carries `release` at 0.0.0 (K1).
- Bad, because the build stamp is checked only statically (C8); no smoke observes it (K1).
- Bad, because every smoke's red run is a CI run on its own throwaway branch (ten branches, one push command; amended 2026-12-12, D11) and
  no smoke is seen to run before CI does (I3, P1; pass 4).
- Neutral, because provider API drift is not covered by the stub (H5); it never was by a gate.
- Pass 5 (2026-12-13, proposed):
  - Good, because a smoke failure is found on the owner's machines before a push instead of turning `main` red (O1, G3).
  - Good, because a branch push no longer runs three smoke jobs; a tag still publishes only after them (T1, T2).
  - Good, because the smokes run natively on the three owner machines against the commit to be pushed (G2, G4).
  - Bad, because each gate run stops the live service on that host for its length, and MCP tool calls to it fail
    meanwhile (L17).
  - Bad, because a built binary now runs on owner machines, guarded by the stop, the scratch home and the hash check
    rather than by never running (O2, CL1).
  - Bad, because nothing mechanical refuses a push without the gate; the tag run is the backstop (G3).
  - Bad, because a gate killed outright leaves the service stopped until the next gate run or the owner restarts it
    (L10, L11).
  - Good, because a real Ollama on an owner machine is tested through this module end to end, discovery or pre-fill,
    model list, config and a real generate call, instead of being avoided (L20c, L20d).
  - Bad, because on a host with a server on a discovery port the deterministic wizard cases stay `blocked`, and the
    gate cannot be green there, until go-llmprovider-sdk 0102's release, this module's pickup and L20's redirect land
    (L20a, L20f); L22's requirement cannot start before then.
  - Bad, because the live family loads a model into the owner's Ollama for its keep-alive, which can evict another
    loaded model (L20l), and its result depends on that host's server and models; a host with none reports `skip`.
  - Neutral, because the live family covers Ollama alone; other local servers and every hosted provider stay as H5
    says (L20j).
- Pass 5, record pass 3 (2026-12-13, proposed):
  - Good, because a gate killed by a timeout, an interrupt or a dropped session no longer leaves the service stopped:
    the restorer it armed before the stop restores it (L25, L11a). This replaces the pass-5 consequence above that a
    gate killed outright leaves the service stopped, except for power loss (L10b).
  - Good, because the owner's own action is never overridden: a stale marker stops the gate instead of starting the
    service (L10b).
  - Good, because a plant can no longer be caught by a failure its case already had (P1c).
  - Bad, because nothing of pass 5 starts until dotfiles 0047's `--no-wsl` has landed (O3), and the Windows gate waits
    for a further magictools record (O4).
  - Bad, because the plants of cases that are red without a plant cannot be judged until those cases are green (P1c),
    which for the product defects of F1 means after their own records are built.
  - Bad, because the gate grows a second process, two locks and a result file, each with its own tests (L25, L12a).
  - Bad, because `live-config` no longer re-checks the lossless write, which only `smoke3-fast` checks (L20n).

### Confirmation

- **Before (red):** every smoke case FAIL on its plant, each on its own throwaway branch's CI run (P1; amended
  2026-12-11, pass 4, which also drops the host probe's `--self-test` with I3's probe); `smoke5` FAIL on today's
  binary, on its branch (R5); `plant_branch_test.py` FAIL on its plants (P1); `asset_vulncheck.py` exit 1 on the go1.27.4 `-w` asset (V4, red 1) and `FAIL ... no symbol table` on a `-s -w` asset (V4, red 2; V6's `no-symbol-table`); `build-kind-release` FAIL on both plants (K1); the
  harness's, the probe's, `asset_vulncheck.py`'s and `ci_contract_check.py`'s tests FAIL on their plants (P2, V4, C8);
  C7's throwaway run (the R8 branch) with `smoke` red and the release path skipped.
- **After:** `ci_smokes.py` every listed case `ok` on the three runners, first on the green branch (amended 2026-12-11,
  pass 4: no agent-side testbed); `asset_vulncheck.py`
  exit 0 on go1.27.5 assets, and CI's `release` step prints `ok` for a symbol table on all three assets (V6); `go_pin_check.py` and `ci_contract_check.py` exit 0; `actionlint` exit 0;
  `make check-records` and `make markdownlint` exit 0; the owner's push shows `smoke`, `release` and `installer-check`
  green and `publish` skipped.
- **Pass 5, before (red):** every T1 and T2 contract plant FAIL (T3); every `smoke_gate_test.py` and new P2 case FAIL on
  its plant (G1, G4, L1 to L16, F2, L18, L20b to L20l); the gate's first local runs FAIL the six cases of E12 on macOS
  and Linux with the service restored after each (F1, L6), or report them `blocked` where L20f applies; each P1b plant
  FAIL in the gate, L20d's `live-config` on a host with a live Ollama.
- **Pass 5, after:** `ci_contract_check.py` and `actionlint` exit 0 on the edited `ci.yml`; a branch push shows `smoke`
  skipped and `release` and `installer-check` green; the gate exit 0 on the three hosts at one clean HEAD, the live
  state byte-identical and `ok service-restored` on each, no case blocked; the live family `ok` on every host where a
  live Ollama answers, `skip` with its reason elsewhere; `CLAUDE.md` carries CL1's text with L22's commit.
- **Pass 5, record pass 3, before (red):** every new case of the third pass-5 table FAIL on its plant (W2, L25, L11a,
  L10a, L12a, L10b, P1c, P1d, L9a, L13a, L3a, L24, L15a, L20m, L20n, L2a), the Windows-only ones on the laptop with
  fakes; each P1b plant judged only after its baseline is green on that host.
- **Pass 5, record pass 3, after:** dotfiles 0047's `--no-wsl` landed before Phase 9 (O3); the Windows gate run after
  the pipe-name record's build, with the per-run pipe seen bound (O4, W2); every gate run's service restored by its
  restorer, with `result-<run id>.json` in the state directory (O5, L25).

## Pros and Cons of the Options

### A. Harness on hosted runners, every push, asset scan, read-only rehearsal (chosen)

- Good, because the shipped asset is exercised and scanned before it can publish.
- Bad, because it adds jobs to every push and Python harness code to maintain.

### B. Tags only

- Good, because pushes cost no more than today.
- Bad, because a fault is found at tagging time and a rehearsal needs a manual dispatch, the manual step the owner
  objects to.

### C. Go PTY tests

- Good, because the tests sit beside the code.
- Bad, because of the dependency and the test build.

### D. Status quo

- Bad, because it is what the owner asked to end.

## More Information

### Not verified

- The SDK's exact endpoint-check and listing paths for Ollama and R5's provider, Claude's listing host, whether the
  wizard's SDK clients honour `ProxyFromEnvironment` (I4), and how pterm's select takes keys under `pty`: read in Phase
  0, not run.
- The Ubuntu-26.04 distribution's Go and Python versions, and whether anything of this module runs there or on the
  laptop's Windows side: the PLAN's probe phase. (Answered 2026-12-11: the Windows side runs the service, E8 as
  amended; the distribution is no longer used, I3.)
- That GitHub keeps a published immutable release's notes editable (S1's line): not checked.
- The available-dev-hosts skill already lists `Ubuntu-26.04` as the default WSL distribution
  (`~/.agents/skills/available-dev-hosts/SKILL.md:153`), so the owner's "docs need updating" is met there; that skill
  lives outside this repository and is not amended here.
- Pass 5, each read in the amendment's Phase 0 (the PLAN's Phase 9): that a skipped job skips its dependents unless
  their `if:` uses a status function (T2); that `run-on-host` accepts `--no-wsl` (G2); where each OS's service
  definition names the installed binary (L1); whether `service stop` prevents an automatic restart (L14); whether
  Badger's lock can be probed without writing (L16); whether an MCP client of the owner's starts its own instance while
  the service is down (L16); every pid and lock path of a built binary (L18). The six candidate causes are inferred
  (F1).
- Pass 5 review: go-llmprovider-sdk 0102's final option names and release version, and whether it provides what L20's
  ruling needs (L20a); whether a live Ollama's `/api/tags` carries `capabilities` and `size`, or `POST /api/show` is
  needed (L20g, L20l); whether the Linux machine runs an Ollama (the PLAN's Phase 9 step 8). Each read in the PLAN's
  Phase 9 or the pickup phase.
- Pass 5, record pass 3: the exact output format of `service status` (L9a); whether the laptop's SSH session lets a
  process break away from its job (L25: a refusal is exit 2 with nothing touched, so it is safe but would stop the
  Windows gate); the pipe-name record's variable name (W2). Each read in the PLAN's Phase 9 or, for the variable, when
  that record is written.

### Amendments

- **2026-12-11, build Phase 0 (the PLAN's D1).** E5's sentence "`Discover: true` asks `127.0.0.1` on ports 11434, 9931,
  8080, 8000, 1337, 5001 and 1234" is not so: go-llmprovider-sdk v1.35.0 calls `chatcompat.Discover` only under
  `Options.LocalServers` (`wizard/configure.go:423-428`, `wizard/local_servers.go:26`), which this module does not set
  (`config.go:657-671`); `Discover` turns on the live model listing (`wizard/configure.go:1161`). I5 is built as
  decided; it now guards only against a stray server on those ports, such as an Ollama on 11434, the endpoint the
  wizard pre-fills. No outcome changes.
- **2026-12-11, build Phase 2 (the PLAN's D6).** E8's premise does not hold for the Windows laptop: its Windows side
  runs a MagicTools service (a running `mcp-server-magictools.exe`, the running scheduled task
  `\mcp-server-magictools` serving it, and `%APPDATA%\mcp-server-magictools` present), seen by I3's own queries with
  every live control answering. Under I3 the build stopped before any binary ran in the distribution. The route for
  the PLAN's Phase 3 is the owner's to choose; until then I3 stands as written.
- **2026-12-11, pass 4 (the PLAN's D7): I3 decided anew; P1, P2, C7, S1 and the Confirmation follow.** The owner, on the
  route after D6: "CI on throwaway branches (Recommended)": the build's plants and green run move to GitHub CI on
  throwaway branches the owner pushes, and no agent runs a built binary of this module on any of the owner's machines.
  E8 carries the corrected fact. I3 as accepted read, in short: never on this macOS machine or the Linux machine; for
  plants and green runs, a scratch testbed in WSL `Ubuntu-26.04` of the Windows laptop through `run-on-host`, never
  `make`, after `scripts/magictools_smoke/host_probe.py` passed there (no process whose full command line names
  `magictools`, no systemd unit, no default path, nothing on 48099 or 48098) and on the laptop's Windows side (three
  read-only queries with live controls), seen failing first by `--self-test`; any hit to the owner, with plants in CI
  on an owner-pushed branch as the fallback. That fallback is now the route, for every plant. What changes: P1's
  plants run as one CI branch each, made by a new committed helper, `scripts/plant_branch.py` (with its test), and
  checked locally against the `go` job first so that each smoke actually runs; R5's red run is one more such branch;
  C7's run is the R8 branch; S1 waits for all of them and the green branch. `host_probe.py` and its tests leave the
  change: no row consumes them under the new I3, and a probe that clears a host nobody may use would be untested in
  use. No other outcome changes, and every plant's red-first requirement stands.
- **2026-12-13, pass 5 (the PLAN's D12): smokes on tags in CI, a local gate before pushes; proposed.** CI run
  49147661029 on `main` failed six smoke cases on Linux and macOS (E12), the first run of the smokes against a built
  binary. The owner ruled O1 (the smokes stay in GitHub Actions, on a tag push only, and pass locally on three hosts
  before a push) and O2 (the gate stops the live service around the run and hashes the live state). Added: E12 to E15
  and the pass-5 state table (O1, O2, T1 to T3, G1 to G4, P1b, L1 to L23, CL1, F1, F2). Annotated in place: the
  decision driver on the live service, C1, C3, C7, I3, I5, P1, S1 and the Decision Outcome. The status returns to
  `proposed` for L20 to L23; the rows accepted on 2026-12-11 are built and stand except where annotated. Before any
  pass-5 code, the record is reviewed for missing cases.
- **2026-12-13, pass 5 review (the PLAN's pass history, record pass 2): L21 to L23 ruled; L20 reopened on a corrected
  premise.** The owner's rulings and words are recorded verbatim under "Owner rulings (pass 5 review)". Added: E16, E17,
  rows L20a to L20l, a decision driver, Consequences, Confirmation and "Not verified" lines. Changed: L20 (open, three
  new options), L21, L22, L23 (decided), G3 (decided whole), CL1 (its text, landing in Phase 11), F1, H5, I5, L7, L18,
  G1, P1b and the Decision Outcome, each annotated in place. The owner's first L20 choice assumed that this module runs
  the SDK's discovery; it does not (E16), so the redirect's mechanism goes back to the owner, with go-llmprovider-sdk
  `0102-MADR-configurable-local-server-discovery.md` as the dependency. The status stays `proposed`.
- **2026-12-13, pass 5 review, L20 and L20k ruled.** The owner chose "Discovery + magictools handles pre-fill
  (Recommended)" (L20) and "option 3, built into the sdk wizard so any consumer gets it" (L20k). Changed: L20 (decided),
  L20a (three dependencies: SDK 0102, its `v1.36.0` release, a magictools record not yet written), L20b (the
  mechanism), L20i (a non-default Ollama recognised by probe), L20k (replaced: the SDK wizard marks unsupported servers;
  this module declares its supported providers), the context and the Decision Outcome. The PLAN's Phase 13 is written
  out. No row is open.
- **2026-12-13, pass 5, record pass 3 (the PLAN's pass history): a third record pass on one amendment, reported by the
  coordinator to the owner as a record failure.** The missing-case review of record pass 2 found M1 to M12 and C1 to C4;
  the owner ruled its Q1 to Q3 the same day, recorded verbatim under "Owner rulings (pass 5, record pass 3)". Added:
  E18 to E20, the third pass-5 table (O3 to O5, W2, L25, L11a, L10a, L12a, L10b, P1c, P1d, L9a, L13a, L3a, L24, L15a,
  L20m, L20n, L2a, CL2, RT1), Consequences, Confirmation and "Not verified" lines. Annotated in place: E15, G2, L2, L3,
  L6, L7, L9, L10, L11, L13, L15, L20d, L20h, L20l, P1b, CL1 (its block's third paragraph replaced, with a note), F1 and
  the Decision Outcome. Two of the review's premises were corrected on reading: the pool does not retry (M10, E20), and
  `plant.py`'s command verdict is `:138-149`, not `:156-163` (M3). No row is open; the status stays `proposed`.
- **2026-12-15, pass 6 (accepted): the contract's attribute and race-and-lint gaps.** The 0048 build's code reviews
  (`0048-PLAN-relocate-the-fleet-module-from-go-mcp-lib-into-magictools.md`, Phase 1 pass 2 and Phase 4 follow-ups)
  found that the contract never reads `continue-on-error:`, `if:` or `shell:` and pins neither `make race` nor the
  three lint calls; the owner asked, 2026-12-15, "scope and spec these". Added: E21 to E25 and the pass-6 table (CC1 to
  CC20; CC17 to CC20 and the CC6 and CC8 amendments from the same day's missing-case review), the Decision Outcome's
  pass-6 paragraph, and C8's annotation. The frontmatter stays `accepted` for the rows
  accepted before; pass 6 was accepted by the owner on 2026-12-15 ("Accept all; I commit (Recommended)"). No row is open.
- **2026-12-21, pass 7 (proposed): the v1.7.0 tag run.** The tag's CI run 50961565408 failed, and nothing was published
  (E26). The owner ruled O6, "Fix smokes, re-cut as v1.7.1 (Recommended)". Added: E26 to E31 and the pass-7 table (O6,
  F1a, P7, H2f, R4c, W3, W4, DW1, WF1, RC1; DV1 and PT1 open), the record `0058-MADR-keep-configure-saves-byte-for-byte-outside-the-changed-keys.md`
  for the product defect, and the PLAN's Phase 16. Found: the six smoke failures of E12 were never fixed and T1 hid
  them until the release tag, because Phases 12 to 14 never ran.
- **2026-12-21, pass 7 accepted; DV1 and PT1 ruled.** The owner ruled DV1, "Ratify it (Recommended)", and PT1,
  "workflow_dispatch run (Recommended)", and (as notes, not rows here) "Re-run failed jobs by hand (Recommended)" for
  0052 and "Review and build 0058 first (Recommended)" for P7. T1's `if:` gains the dispatch clause and T1 and O1's "tag
  only" is relaxed as PT1 states; `ci.yml`, `ci_contract_check.py`, its test and its plant file carry the change. T1's
  row above is annotated, not rewritten. 0058 is not edited here; another agent reviews it next.

### Links

- Release-asset Go check: [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md).
- Smoke tooling: [0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md).
- The nine smokes: [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md), WP10;
  the PTY clause: [0001-MADR-make-configure-updates-lossless.md](0001-MADR-make-configure-updates-lossless.md).
- Row E: [0002-MADR-make-configure-truthful-secret-safe-and-testable.md](0002-MADR-make-configure-truthful-secret-safe-and-testable.md)
  and [0002-PLAN-make-configure-truthful-secret-safe-and-testable.md](0002-PLAN-make-configure-truthful-secret-safe-and-testable.md).
- Release path: [0027-MADR-make-the-installers-honour-the-canonical-release-contract.md](0027-MADR-make-the-installers-honour-the-canonical-release-contract.md).
- Dependencies (L20a): go-llmprovider-sdk, `docs/decisions/0102-MADR-configurable-local-server-discovery.md` (another
  repository; proposed), and its release `v1.36.0`; a magictools record, not yet written, that turns on wizard
  discovery and supplies the test-mode endpoint.
- Dependencies (O3, O4): the dotfiles repository, `docs/decisions/0047-MADR-local-container-sandboxes-for-dev-host-test-runs.md`
  (another repository; accepted), row R1, `run-on-host --no-wsl`; a magictools record, not yet written, that makes the
  IPC pipe name overridable by environment.
- Plan: [0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md).

## Acceptance (2026-12-13)

The owner accepted this record on 2026-12-13: "magictools 0045, after a short delta check. get this done." The delta check of record pass 3 found every review item resolved (M1 to M12, C1, C3, C4 and Q1 to Q3 as rows) and no open row, with two blockers: B1, text that dotfiles 0047's landing made false (E15, E18's line numbers, G2), and B2, CL1 and CL2 without `--clear-marker` against L10b. Record pass 4, the same day, fixed both by dated annotations and marked O3's entry gate met. Record pass 4 is a fourth record pass: B1 came from a fact that changed outside the record, and B2 from pass 3's own text.

## Acceptance of pass 7 (2026-12-21)

With DV1 and PT1 ruled, no pass-7 row is open, so the pass-7 rows are accepted under the owner's rulings of
2026-12-21: DV1 "Ratify it (Recommended)", PT1 "workflow_dispatch run (Recommended)", and, as notes, 0052 "Re-run
failed jobs by hand (Recommended)" and 0058 "Review and build 0058 first (Recommended)". P7's fix waits for 0058's
review and build; RC1's green smoke runs wait for it.
