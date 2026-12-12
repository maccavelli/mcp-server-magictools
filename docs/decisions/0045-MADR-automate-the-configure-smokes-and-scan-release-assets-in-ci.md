---
status: accepted
date: 2026-12-11
decision-makers: repository owner
consulted: "the CI workflow, records 0001, 0002, 0041 and 0042, the smoke tooling under `scripts/magictools_smoke/`, the configure, init, serve and update commands, the LLM pool, go-llmprovider-sdk v1.35.0's wizard and go-selfupdate-lib v1.26.3 in the module cache, govulncheck v1.11.0's source in the module cache, the available-dev-hosts skill, `gh repo view` and `gh api` (read-only), all read on 2026-12-11 at HEAD `2508239`; the missing-case review of pass 1 (verdict NOT READY, blockers B1 to B8) and the owner's rulings on its questions Q1 to Q5, both 2026-12-11; two scratch govulncheck probes of 2026-12-11 (E10); the delta review of pass 2 with its probes of the same day (E10) and the owner's rulings on V6 and K1, 2026-12-11; the build's Phase 2 queries of the Windows laptop and the owner's ruling on the route for the build's plants (I3, pass 4), 2026-12-11"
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

The question: how does CI run the nine smokes and scan the release assets, so that no release waits on, or asks for, an
owner-run step?

## Decision Drivers

- The owner's words above: automate both, in pre-release testing, and withdraw record 0042's owner steps.
- The owner's rulings of 2026-12-11 on the review's questions (rows R5, V1, V3, V5, I3, X1).
- No compatibility-only rows (the owner's standing ruling).
- The live service is never touched: no agent runs a built binary of this module on any of the owner's machines (this
  macOS machine, the Linux machine, the Windows laptop and its WSL distributions; amended 2026-12-11, I3); a hosted
  runner has no live service.
- No real credential anywhere in CI; sentinels only; no case reaches a provider on the internet.
- Python 3 standard library for every script, `subprocess` with argument lists, no `shell=True`; no new Go dependency.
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
| H5 | what the loopback stub stops covering | out of scope: the manual smokes used real providers; the stub answers what the SDK expects, read from the SDK's source, so a provider API change, a TLS or auth change, or an SDK listing bug passes every smoke. That coverage belongs to go-llmprovider-sdk, whose releases this module takes under their own records; this record does not claim it | none |
| I1 | isolation on the runner | decided: each case gets a fresh directory with its own home, configuration directory, database, log and serve output; the child's `HOME` (and on Windows `USERPROFILE`, `APPDATA`, `LOCALAPPDATA`) point inside it; `MCP_MAGIC_TOOLS_CONFIG_DIR`, `--config`, `--db`, `--log` as `common.py:105-123`; `serve` on 48099 and 48098, loopback. After every case the harness asserts the runner's real default configuration path (`common.py:33-37`, per OS) still does not exist | case `no-escape`, run after each case; plant (harness): a case run with the real `HOME`, FAIL; P2 `no-escape-win32` with a fake win32 environment (`APPDATA` under a temporary root), planted to check the wrong path, FAIL |
| I2 | credentials and the child environment | decided: none real. The child environment is built from an allowlist, not from `os.environ` (E4): `PATH`; `HOME` and the temporary-directory variables (`TMPDIR`, `TMP`, `TEMP`) inside the case directory; `TERM=xterm-256color`; `LANG=C.UTF-8`; the magictools variables of I1; I4's proxy variables; on Windows also `SYSTEMROOT`, `WINDIR`, `COMSPEC`, `PATHEXT`, and `USERPROFILE`, `APPDATA`, `LOCALAPPDATA` inside the case directory; then the case's own sentinels (`smoke-sentinel-` prefix). Nothing else is inherited. The `smoke` job references no `secrets.*`; fixtures and the stub carry only sentinels | P2 `env-allowlist` (a planted `SMOKE_LEAK_API_KEY` in the parent must be absent in the child; plant: the builder starts from `os.environ`, FAIL); P2 `env-win32` (the Windows variables, fake win32 environment; plant: `APPDATA` left pointing at the real one, FAIL); C8's `smoke-no-secrets` |
| I3 | where a built binary of this module runs | decided anew 2026-12-11 (pass 4; the accepted text is kept under Amendments). The owner, 2026-12-11, after the build's Phase 2 found the Windows laptop's live service (E8, amended): **"CI on throwaway branches (Recommended)"**. No agent runs a built binary of this module on any of the owner's machines (this macOS machine, the Linux machine, the Windows laptop, any WSL distribution of it), plants and green runs included: not `ci_smokes.py`, not `plant.py` over `0045-smokes.json`, not a bare run. Built binaries run only on GitHub's hosted runners. The build's plants and its green run are CI runs on throwaway branches the owner pushes, each made by `scripts/plant_branch.py` in a scratch clone so that the owner only pushes (P1, C7): one branch per case of `scripts/plants/0045-smokes.json`, carrying that one plant on top of the committed build, and one green branch carrying the build unplanted. On this macOS machine binaries are only built into a scratch directory with `go build -o` and read (`go version -m`, `go tool nm`, govulncheck). `host_probe.py`, which existed only to clear a host for agent-side runs, gates nothing under this ruling and is dropped from the change with its P2 cases (`probe-*`); the previous builder's files are kept outside the tree | the PLAN's command list (no built binary run on an owner machine); each plant branch's CI run and the green branch's, cited in the PLAN's execution record |
| I4 | no case reaches the internet | decided: every child's `HTTPS_PROXY` and `HTTP_PROXY` point at `egress_sink.py`, a loopback listener the harness owns that records each request line (`CONNECT host:port` or the absolute URL) and answers 403; `NO_PROXY` is empty. Go's `ProxyFromEnvironment` never proxies loopback, so the stub is reached directly and every other host goes to the sink, without a DNS lookup on the runner. Every file a case writes names only loopback endpoints; R4b's one public host comes from Claude's descriptor, never from a file. After each case the harness asserts the sink saw only the requests that case expects (none, or R4b's one). Phase 0 reads that the SDK clients the wizard uses honour `ProxyFromEnvironment`; the serve path's pool transport (`pool.go:98-101`) does not, which is why every serve fixture names only loopback endpoints | P2 `sink-records`, `fixture-loopback-only` (plant: a fixture with a public host, FAIL); plant (harness): the proxy variables left unset, FAIL `smoke4-no-endpoint` (no CONNECT recorded) |
| I5 | local servers that discovery would find | decided: before each wizard case the harness asserts that nothing accepts a connection on `127.0.0.1` at 11434, 9931, 8080, 8000, 1337, 5001 or 1234 (E5); a listener there is `FAIL discover-ports: <port>`. Selection by filter text (H2 (e)) keeps a menu change from picking another item | P2 `discover-ports` (plant: a listener on 11434, FAIL) |
| C1 | where and when the smokes run | decided: a new job, `smoke`, matrix `ubuntu-24.04`, `macos-15`, `windows-2025` (GitHub runner images; unrelated to I3's WSL distribution), `needs: [go]`, on every push, pull request, tag and dispatch, `timeout-minutes: 20`, no setup-go, no `secrets.`. It sets up Python (H4), downloads the `go` job's binaries, runs the harness's own unit tests, then `ci_smokes.py --binary <that runner's asset>`. `release` needs it | the job in the run log; C8 |
| C2 | which binary the smokes run | decided: the release assets. The `go` job's build step (`ci.yml:123-173`) runs on every run: on a tag as now; off a tag `make build-all VERSION=v0.0.0`, writing `version=0.0.0` to `GITHUB_OUTPUT`, so that `installer-check` (`:396`) and `release` (`:323`, `:340-344`) compare against `0.0.0` and `release_install_check.py` accepts it (E7). The tag-shape check stays tag-only. Both branches pass `BUILD_KIND=release` (K1) | case `version` (the asset's `--version` prints the run's version); C8's `rehearsal-version-output` (plant: the off-tag branch writes no `version`, FAIL) |
| C3 | a release rehearsal without publishing | decided: `release` and `installer-check` lose their tag-only `if`; the staged-release artifact is named by `github.sha` off a tag (a branch name may hold `/`, E7) and by the tag on a tag; `publish` stays tag-only (`ci.yml:412`). So every push runs the whole release path, asset pin check and asset scan included, with `publish` skipped; the repository is public (E7), so the added hosted jobs cost wall time, not money | the owner's push of this build; C8's `publish-tag-only`, `release-needs-smoke`, `installer-needs-release`, `publish-needs-release` |
| C4 | `smoke-native` (`ci.yml:250-283`) | decided: removed; its `--version` check becomes the harness's first case, `version`, on all three runners; `release` needs `smoke` instead | case `version`; plant (harness): expected version mismatched, FAIL |
| C5 | `go_pin_check.py`'s `ci-go-source` case (four setup-go steps, record 0042 S2) | decided: unchanged. `smoke` has no setup-go; govulncheck is built in `release`, which already sets up Go | `python3 scripts/go_pin_check.py` exit 0 on the edited tree |
| C6 | the `release` job's token, now that it runs on every push (C3) | decided: `release` gets `permissions: contents: read`; its checkout sets `persist-credentials: false`; the `GH_TOKEN` and `GH_REPO` variables leave its staging step, which uses neither (E1). `publish` keeps its own permissions (`ci.yml:414-417`) and stays tag-only. So the freshly `go install`ed govulncheck and every other step of `release` run with a read-only token that is not left in the checkout | C8's `release-read-only` (plants: `contents: write`, `persist-credentials` absent, a `secrets.` reference in `release`; each FAIL) |
| C7 | the CI wiring seen failing | decided: before this build's real push, the owner pushes one throwaway branch carrying one Go-source plant from P1 (R8's skipped backup); the run must show `smoke` red on every runner and `release`, `installer-check` and `publish` skipped. The owner deletes the branch afterwards. (Amended 2026-12-11, pass 4: that run is P1's R8 branch, one of the plant branches; it costs no push of its own) | that run's log, cited in the PLAN's execution record |
| C8 | the workflow contract | decided: `scripts/ci_contract_check.py` (Python standard library, a line-oriented reader of `ci.yml`'s job blocks; no YAML parser) with `scripts/ci_contract_check_test.py`, run in the `go` job beside the other script tests. Cases: `release-read-only` (C6), `smoke-no-secrets` (I2), `publish-tag-only`, `release-needs-smoke`, `installer-needs-release`, `publish-needs-release` (C3), `vulncheck-pinned` (V2: `govulncheck@v1.11.0` and the `asset_vulncheck.py` step in `release`), `setup-python-pinned` (H4: a 40-hex commit), `rehearsal-version-output` (C2) and `build-kind-release` (K1: every `make build-all` line in the `go` job's build step carries `BUILD_KIND=release`; plants: the argument dropped from the tag branch, and from the off-tag branch, each FAIL). Each prints `ok <case>` or `FAIL <case>: <why>` and goes on; exit 1 on any FAIL | the test file: each case seen failing on a planted copy of `ci.yml`; `actionlint` exit 0 |
| K1 | the build kind of CI's assets (E11; pre-existing) | decided. The owner, 2026-12-11: "Fix it in 0045 (Recommended)". The `go` job's build passes `BUILD_KIND=release` on both branches: on a tag `make build-all VERSION="$TAG" BUILD_KIND=release`, off a tag `make build-all VERSION=v0.0.0 BUILD_KIND=release`. Honestly: the stamp is not observable on an asset (E11) and no smoke reads it; only `update` reads it (`update.go:132-136`, `:175`; no other use in `cmd/` or `internal/`), so no smoke changes behaviour under it. The check is therefore static, not behavioural (C8's `build-kind-release`), plus the existing `TestBuildKindMapping` (`update_test.go:120-137`). The rehearsal and the tag build carry the same stamp, so the rehearsal's artifacts match what the tag ships; nothing exercises the stamp's effect before an update | C8 `build-kind-release`; plants: the argument dropped from the tag branch, FAIL; dropped from the off-tag branch, FAIL |
| P1 | each smoke seen failing first | decided, per row as each row's plant column says (amended 2026-12-11, pass 4: the place moves to CI, the red-first requirement does not change). Go-source plants (R2, R3, R4b, R6 two, R7, R8, R9; amended 2026-12-12, D11: R4 and R6's clear are covered by their unit tests instead) are cases in `scripts/plants/0045-smokes.json`, in `plant.py`'s case format (`plant.py:29-37`: a file, an anchor that occurs once, its replacement, the case's name as `test`, and the `ci_smokes.py --build --only <case>` command a runner would use). R5's red run is a ninth case whose edit adds a `smoke` step running `ci_smokes.py --only smoke5` on Linux and macOS, so `smoke5` stays in no case list (R5). `scripts/plant_branch.py` makes one throwaway branch per case in a scratch clone, one commit on top of the committed build holding exactly that edit, plus the green branch; the owner pushes them. A plant is CAUGHT when its branch's CI run shows `FAIL <case>` in the `smoke` job on every runner whose case list holds the case (W1), the `go` job green (so the smoke ran), and `release`, `installer-check` and `publish` skipped. Before the push, every Go-source plant is applied to a scratch copy on this macOS machine and passes what the `go` job runs (`gofmt -l`, `go vet ./...`, `go test ./...` with `CGO_ENABLED=0`, golangci-lint for the three targets); a plant that fails there would stop its smoke from running and is a deviation, not a push. Harness plants (R1, R3's stub path, C4, I1, I2, I4, I5) are cases in the harness's unit tests (P2), each run against a planted copy of the harness module | each branch's CI run, every case CAUGHT, cited in the PLAN; the local `go`-job check per plant; `scripts/plant_branch_test.py` (temporary git repositories: one branch per case holding exactly its edit, an anchor missing or repeated a FAIL that does not stop the other cases, the green branch at the base, the source repository untouched, the push line naming every branch made), each case seen failing on a planted copy of the helper; P2 |
| P2 | the harness's own tests | decided: `scripts/magictools_smoke/tests/` gains tests of the driver (H2's pins), the stub (H3), the sink and the loopback-only fixture rule (I4), the discovery ports (I5), the case list per OS (W1) and `smoke5-not-listed` (R5), `no-escape` on the host OS and with a fake win32 environment (I1), the environment allowlist on the host OS and win32 (I2) and the output form, against a fake child program; each is seen failing on a planted fault; the `smoke` job runs them before the cases. (Amended 2026-12-11, pass 4: the host probe's tests leave with `host_probe.py`, I3) | `python3 -m unittest discover -s scripts/magictools_smoke/tests` exit 0 on every runner |
| X1 | record 0041's tooling | decided. The owner, 2026-12-11: "Delete all three (Recommended)": `scripts/magictools_smoke/deploy.py`, `mt.py` and `MANUAL.md` are deleted, with `run_smokes.py`, `record_result.py` and `tests/test_deploy.py`; their cases move into `ci_smokes.py`. `common.py`, `defaults.json` and `tests/test_common.py` stay as the harness's library. Everything that names the deleted files is amended in the same build: a dated note appended to the 0041 MADR (its S2 and S5 describe removed files); `docs/guides/testing-and-process-safety.md:316-346` rewritten to the CI job; `docs/architecture.md:34` rewritten to the CI harness. The 0041 PLAN and the 0001 PLAN are history and are not edited beyond X2's appended note | `git grep` of the deleted names outside `docs/decisions/` and `docs/reports/`: none; `make check-records`, `make markdownlint` |
| X2 | record 0001's WP10 manual smokes and its PTY clause | decided: a dated amendment appended to WP10 (after `0001-PLAN-make-configure-updates-lossless.md:828`): the nine smokes run in CI under this record (Linux and macOS whole, Windows per W1, smoke 5 per R5); "owner-run and pending" is withdrawn. A dated note appended to the 0001 MADR's Amendments (`0001-MADR-make-configure-updates-lossless.md:300`): the withdrawn PTY clause (`:129`, `:309`) named no language; this record brings back PTY-driven checks of rendered selections, in a Python harness outside the Go suite, by the owner's ruling of 2026-12-11 | `git diff` of both files shows appended lines only |
| X3 | record 0042's S12, S14 and PLAN Phase 4, and the guide | decided: a dated amendment, A1, appended to the 0042 MADR (S12's owner pre-install check and S14's "after the owner's record-0001 WP10 manual smokes" are replaced by this record's CI checks); the 0042 PLAN's Phase 4 amendment points at A1 and withdraws steps 2 and 3 (the owner's pre-install `go version -m` and `govulncheck`, and the post-install `govulncheck` of the installed binary): v1.7.0 is tagged only after this record's build is green (S1), so no release reaches either step. Both are staged with this pass. The guide paragraph (`platform-installation.md:190-198`) is rewritten in this record's build to say CI checks both before publishing | the amendment text; the guide edit in the build |
| X4 | record 0002's PLAN and smoke 5 | decided: a dated pointer note appended to `0002-PLAN-make-configure-truthful-secret-safe-and-testable.md` in this build: row E's build, when the owner orders it, amends that PLAN to its true scope (runtime resolution of every `*_api_key_env`, the service environment for launchd, systemd and the Windows task, E6) and moves `smoke5` into `ci_smokes.py`'s Linux and macOS case lists as its exit criterion (R5) | `git diff` of that file shows appended lines only |
| S1 | v1.7.0 | decided: the owner tags v1.7.0 only after this record is `accepted` (V6 and K1 are ruled), its build is committed and pushed, the plant branches have each shown their case red and the green branch has run green (P1, C7; amended 2026-12-11, pass 4), and CI on the build's push is green: `smoke` on three runners and the rehearsal (`release` with both asset checks, `installer-check`) with `publish` skipped. The tag run repeats every check on the tag's assets and publishes only after them; there is no owner step before or after install. After publishing, the owner adds one line to the v1.7.0 release notes, given in the PLAN, which also says that an update from v1.6.0 or earlier needs `update --force` or the installer once (K1): environment-variable credentials chosen in the guided wizard are still written to `config.yaml` as values, as in v1.6.0, until record 0002's row E | the push's run log and the tag run's log, cited in the PLAN |
| RB1 | rollback | decided: before a commit the owner reverts the named files; after, a revert commit. Nothing is tagged or published here. Reverting the `ci.yml` change makes X3's withdrawn owner steps needed again | `git status`; the PLAN's rollback section |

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

### Links

- Release-asset Go check: [0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md](0042-MADR-move-the-go-pin-to-1-27-5-and-check-the-go-version-of-release-assets.md).
- Smoke tooling: [0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md](0041-MADR-use-reusable-python-tooling-for-owner-run-configuration-smoke-tests.md).
- The nine smokes: [0001-PLAN-make-configure-updates-lossless.md](0001-PLAN-make-configure-updates-lossless.md), WP10;
  the PTY clause: [0001-MADR-make-configure-updates-lossless.md](0001-MADR-make-configure-updates-lossless.md).
- Row E: [0002-MADR-make-configure-truthful-secret-safe-and-testable.md](0002-MADR-make-configure-truthful-secret-safe-and-testable.md)
  and [0002-PLAN-make-configure-truthful-secret-safe-and-testable.md](0002-PLAN-make-configure-truthful-secret-safe-and-testable.md).
- Release path: [0027-MADR-make-the-installers-honour-the-canonical-release-contract.md](0027-MADR-make-the-installers-honour-the-canonical-release-contract.md).
- Plan: [0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](0045-PLAN-automate-the-configure-smokes-and-scan-release-assets-in-ci.md).
