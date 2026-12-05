---
status: accepted
date: 2026-12-04
decision-makers: repository owner
consulted: "this repository at 21d6b4a, read 2026-12-04; GitHub issue #1; the v1.0.3 to v1.5.0 release manifests and the v1.5.0 release API record, read 2026-12-04; mcplib 0005-MADR-canonicalize-cli-self-update-in-mcplib.md, read from a local checkout 2026-12-04"
informed: "people who install MagicTools with the one-line installers; the release workflow's maintainers"
---

# Make the installers honour the canonical release contract, and test the Windows one

## Context and Problem Statement

GitHub issue #1 (opened 2026-12-04, labelled `bug`): the documented Windows one-line install,
`irm https://github.com/maccavelli/mcp-server-magictools/releases/latest/download/install.ps1 | iex`,
stops before installing anything:

```text
no checksum entry for mcp-server-magictools-windows-amd64-* in SHA256SUMS
```

The installer looks for a checksum line whose file name carries the version
(`mcp-server-magictools-windows-amd64-<version>.exe`). Since v1.1.0, releases follow mcplib's canonical release
contract and list only the exact, unversioned file name (`mcp-server-magictools-windows-amd64.exe`). So the Windows
one-liner has failed for every release from v1.1.0 (2026-09-02) to v1.5.0, the current `latest`. Investigating it
found three further defects in the two installers, and one in the Windows upgrade path. CI never ran the PowerShell
installer far enough to see any of them.

This record decides how both installers select and verify a release asset, what they report, how the Windows
installer is tested, and how the fix reaches users. It also assesses further hardening and puts three options to the
owner (Q1 to Q3).

### Facts at `21d6b4a`

* **F1, the PowerShell lookup.** `scripts/install.ps1:65-68` builds `$prefix = "$Product-windows-$Arch-"` and keeps
  the first manifest line that *contains* it (`$_ -match [regex]::Escape($prefix)`, a substring match), throwing
  `no checksum entry for $prefix* in SHA256SUMS` when none does. `:84-88` derive the reported version by cutting
  `$prefix` off the matched file name.
* **F2, the release shape.** The `SHA256SUMS` Windows entries, read from each release on 2026-12-04:

  | Release | Windows entry |
  | --- | --- |
  | v1.0.3 | `mcp-server-magictools-windows-amd64-1.0.3.exe` |
  | v1.1.0, v1.2.0, v1.3.0, v1.4.0, v1.5.0 | `mcp-server-magictools-windows-amd64.exe` |

  The change came in `91b5466` ("add self-update with managed service lifecycle", 2026-09-02): "drop the
  version-suffixed copies, the second manifest". `.github/workflows/ci.yml:306-315` stage "the exact platform
  basenames the build job produced, one SHA256SUMS over them". `ci.yml:340` publishes through mcplib's reusable
  workflow, pinned at `8d4d89f` (mcplib v1.4.1). mcplib's
  `0005-MADR-canonicalize-cli-self-update-in-mcplib.md` defines the contract: "Executable asset:
  `<product>-<goos>-<goarch>[.exe]`, selected by exact equality", and "Manifest asset: exactly `SHA256SUMS`, with
  exactly one valid SHA-256 entry per executable asset".
* **F3, the POSIX installer was updated and the PowerShell one was not.** In the same commit, `scripts/install.sh`
  gained a canonical lookup (`install.sh:87`, the exact name anchored at end of line) beside the versioned one
  (`:88`). It refuses when both exist (`:89-93`). `install.ps1` was not touched; its last change is `bcd1ac5`
  (2026-08-29).
* **F4, the CI gap.** `ci.yml:92-104` run `install_test.sh` (offline fixtures, including canonical and ambiguous
  manifests) against `install.sh`. The only check of `install.ps1` is `ci.yml:201-212`, a `-WhatIf` run, and
  `install.ps1:118-123` return before anything is downloaded or verified under `-WhatIf`. No test has ever run the
  PowerShell checksum lookup.
* **F5, reproduced offline.** A scratch probe served fixture releases on `127.0.0.1` and ran the unchanged
  `install.ps1` under PowerShell 7.7.0 (2026-12-04):

  | Manifest | Exit | Installed | Last line |
  | --- | --- | --- | --- |
  | canonical name only (every release since v1.1.0) | 1 | no | `no checksum entry for mcp-server-magictools-windows-amd64-* in SHA256SUMS` |
  | versioned name only (v1.0.3) | 0 | yes | `mcp-server-magictools 9.9.9 installed to …` |
  | both names | 0 | yes | `mcp-server-magictools 9.9.9 installed to …` |
  | a decoy line `xmcp-server-magictools-windows-amd64-9.9.9.exe` first | 0 | yes | `mcp-server-magictools -9.9.9 installed to …` |

  The first row is the issue. The third row breaks parity with `install.sh`, which refuses that manifest. The fourth
  row accepts the checksum line of a file that is not the product, and then reports the version `-9.9.9`.
* **F6, the POSIX installer's own defects.** The same probe against the unchanged `install.sh` (macOS, 2026-12-04):

  | Manifest | Exit | Installed | Last line |
  | --- | --- | --- | --- |
  | canonical name | 0 | yes | `mcp-server-magictools mcp-server-magictools-darwin-arm64 installed to <dir>` |
  | versioned name | 0 | yes | `mcp-server-magictools 9.9.9 installed to <dir>` |
  | both names | 2 | no | `Nothing was installed.` |
  | the canonical name twice, the good hash first | 0 | yes | `mcp-server-magictools mcp-server-magictools-darwin-arm64 installed to <dir>` |
  | a decoy line | 2 | no | `no checksum entry for mcp-server-magictools-darwin-arm64 in SHA256SUMS` |

  `install.sh:108-109` strip `"${PRODUCT}-${OS}-${ARCH}-"` from the name. A canonical name has no trailing `-`
  there, so nothing is stripped, and `:244` prints the file name as the version on every install. `:87` takes the
  first of several canonical lines (`head -n 1`), against the contract's "exactly one".
* **F7, upgrading over a running binary (measured on the fleet Windows host, Windows PowerShell 5.1).** A scratch
  copy of Windows' `timeout.exe` stood in for the installed binary and was started. Then `install.ps1`'s replace steps
  (`:140-145`) were applied twice. First round, target running and no `.prev`: all three steps succeed (a running
  image can be renamed). Second round, the first-round image still running as `.prev`: `Remove-Item` with
  `-ErrorAction SilentlyContinue` fails without a word and `.prev` stays; `Move-Item` of the target onto `.prev`
  fails with `IOException: Cannot create a file when that file already exists.` Nothing is replaced. Under the
  script's `$ErrorActionPreference = 'Stop'` that is an opaque failure, not a damaged install. Since
  `0026-MADR-run-the-windows-service-as-the-logged-in-user.md`, the logon task runs the installed binary, and
  `docs/guides/platform-installation.md:149-153` tell users to re-run the installer to upgrade. So a second installer
  upgrade without a logoff, a `service stop` or an `update` meets this.
* **F8, the fix reaches users only through a new release.** The one-liners fetch `install.ps1` and `install.sh` from
  `releases/latest/download/`. `latest` answers `302` to `releases/download/v1.5.0/…`, and the v1.5.0 release record
  reports `"immutable": true`. Its assets cannot be replaced, so a fixed installer ships only with a new tag.
* **F9, what verification exists today.** Both installers download `SHA256SUMS` from the same release as the binary.
  mcplib's 0005-MADR (F6 there) is plain that this detects corruption and a mismatch between two release assets, "It
  does not independently prove that the release came from the maintainer". What the release does carry, read
  2026-12-04:
  * The release API record gives each asset `state: uploaded`, its size and a `digest`
    (`sha256:d3a0b778…` for the Windows binary, equal to its `SHA256SUMS` entry).
  * The Windows binary has two in-toto attestations, `install.ps1` ten and `SHA256SUMS` two.
  * `gh attestation verify <binary> --repo maccavelli/mcp-server-magictools` fails
    (`Error: verifying with issuer "sigstore.dev"`). With `--signer-repo maccavelli/mcplib` it passes: SLSA
    provenance v1, build signer
    `https://github.com/maccavelli/mcplib/.github/workflows/publish-selfupdate-release.yml@8d4d89f…`, source ref
    `refs/tags/v1.5.0`.

  Neither installer checks any of this.
* **F10, stale documentation.** `docs/guides/platform-installation.md:123-125` say "Every release includes versioned
  binaries, stable unversioned aliases, `SHA256SUMS`, and versioned checksum manifests". That is false for every
  release from v1.1.0 on (F2). `:51` documents `./install.ps1 -Version 1.0.3 -WhatIf`, so the versioned shape is
  still a supported pinned install.
* **F12, immutability by release (read from the release API, 2026-12-04).** v1.0.3 reports `"immutable": false`,
  and v1.1.0 to v1.5.0 report `true`. v1.0.3 carries both an unversioned asset and a versioned asset for Windows,
  with the same digest. Its `SHA256SUMS` lists only the versioned name (F2).
* **F11, the TLS default.** On the fleet Windows host, Windows PowerShell 5.1 (CLR `4.0.30319.42000`) reports
  `[Net.ServicePointManager]::SecurityProtocol` as `SystemDefault`, so it negotiates what the OS allows.
  `install.ps1:1` declares `#Requires -Version 5.1`. Older Windows builds were not measured.

## Decision Drivers

* **The documented Windows install must work** for the current release and for a pinned release in the current
  format.
* **One contract, two installers.** Selection, refusal, reporting and exit behaviour are the same in `install.sh`
  and `install.ps1`, and both follow mcplib 0005's exact-equality, exactly-one-entry rule.
* **Fail closed and say why.** Every refusal installs nothing, leaves an existing binary untouched, and names the
  cause and the next step.
* **Report the truth.** The installer never prints a file name, or a fragment of one, as a version.
* **A test that has been seen to fail.** The PowerShell installer gets the same class of offline test the POSIX one
  has, run in CI on Windows under both shells it claims to support. It is shown failing on today's script first.
* **Do not execute what is being installed.** `install_test.sh:146` pins "installer does not execute binary". The
  version is never learned by running the download.
* **Honest claims.** Same-origin checksums are integrity, not authenticity. Docs and messages say no more than the
  installers verify.

## Considered Options

* Fix `install.ps1` to the canonical contract with exact-equality selection and parity with `install.sh`; fix
  `install.sh`'s own defects; add an offline PowerShell test harness to CI; correct the docs; ship in a patch release.
* Restore version-suffixed copies and a second manifest in every release.
* Make `install.ps1` a bootstrap that runs the downloaded binary's own `update` to install itself.
* A one-line patch: change `install.ps1`'s prefix to the canonical name.

## Decision Outcome

Chosen option: "Fix `install.ps1` to the canonical contract with exact-equality selection and parity with
`install.sh`; fix `install.sh`'s own defects; add an offline PowerShell test harness to CI; correct the docs; ship in a
patch release", because it is the only option that:

* fixes issue #1 and the three related defects (F5, F6, F7);
* keeps the release contract the publish workflow enforces (F2);
* keeps the versioned name selectable for `install.sh`'s pinned v1.0.3 install (F10). For `install.ps1`, the owner's
  later ruling refuses v1.0.3 as not immutable (D11, F12);
* closes the CI gap that let the drift sit unseen for five releases (F4).

The owner's rulings on the hardening options add two decisions to that fix: a release gate that runs both installers
against the staged release (D10, from H3), and API release resolution for `install.ps1` (D11 and D12, from H1).

### Decisions

* **D1, exact selection.** Each installer computes two exact names: the canonical
  `<product>-<os>-<arch>[.exe]`, and the legacy `<product>-<os>-<arch>-<X.Y.Z>[.exe]`, where `X.Y.Z` is a strict
  three-part version. It compares the second field of each manifest line for equality against them. A line is a
  candidate only if its whole name is one of those two forms. Substring and prefix matching are gone (F1, F5 row 4).
* **D2, exactly one entry.** Exactly one candidate line must exist. Zero is "no checksum entry for <canonical name>
  in SHA256SUMS". Two or more, whether both forms (F5 row 3) or the same name repeated (F6 row 4), is "ambiguous
  SHA256SUMS: N entries for <name>; refusing to choose". Both exit with nothing installed.
* **D3, a well-formed hash.** The chosen line's hash field must be 64 hexadecimal characters; otherwise "malformed
  SHA256SUMS entry for <name>". The comparison with the computed hash ignores case.
* **D4, the reported version.** The version is the pinned `-Version`/`--version` when one was given. Otherwise it is
  the `X.Y.Z` of a legacy name. Otherwise the installer says it installed "the latest release" and prints the command
  that reports the version (`mcp-server-magictools --version`). It never derives a version from a canonical name
  (F6), and never runs the binary to learn one (driver).
* **D5, a backup that cannot be moved.** Before touching the target, `install.ps1` removes an existing `.prev`
  without `SilentlyContinue`. If that fails, it stops before the target is moved, with a message that names the
  likely cause and the remedy (F7): the previous binary is still running, so end it (log off, or
  `mcp-server-magictools service stop`), or update an installed service with `mcp-server-magictools update`. Nothing
  is replaced. `install.sh` is unchanged here: POSIX `rename(2)` replaces a running file's directory entry.
* **D6, the PowerShell test harness.** New `scripts/install_ps1_test.py` (Python 3.12+, standard library). It serves
  fixture releases from a temporary directory on `127.0.0.1` and runs `install.ps1` once per case. Each case prints
  `ok` or `FAIL <case>: <why>`, and the run goes on after a failure; it exits non-zero if any case failed. A
  `--shell` option chooses `pwsh` or `powershell` (Windows PowerShell 5.1). Cases that need Windows, such as D5's
  running binary, print `SKIP <case>: needs Windows` elsewhere and run on Windows. The `-WhatIf` checks in
  `ci.yml:201-212` move into the harness as cases.
* **D7, CI.** The Linux job runs the harness under `pwsh`. The Windows job runs it under `pwsh` and under
  `powershell`. `install_test.sh` gains the POSIX rows. Publishing already depends on both jobs
  (`ci.yml:254`), so a release cannot publish an installer that fails its harness.
* **D8, docs.** `platform-installation.md` "Manual verified download" lists the exact names and the one manifest
  (F10). It shows the verify commands for each OS (`sha256sum -c --ignore-missing`, `shasum -a 256`,
  `Get-FileHash`), and states what a same-origin checksum does and does not prove (F9). The troubleshooting list
  gains the ambiguous-manifest and D5 messages. README's installer paragraph stays accurate.
* **D9, rollout.** The fix ships in a patch release, v1.5.1, tagged by the owner. Until it is published, the
  one-liner keeps failing, because the v1.5.0 assets are immutable (F8). The owner comments the manual workaround on
  issue #1 and closes it after the acceptance run.
* **D10, the release install gate (H3, ruled in 2026-12-04).** A tag-only job, `installer-check`, runs after
  `release`. It downloads the staged release artifact, serves it on `127.0.0.1`, and runs the real installers
  against it: `install.sh` on `ubuntu-24.04`, and `install.ps1` on `windows-2025` under `pwsh` and `powershell`.
  macOS is excluded, because of runner capacity (H3). Each installer installs into a temporary directory, and the
  check compares the installed file's SHA-256 with the staged `SHA256SUMS`. The check is
  `scripts/release_install_check.py`, which shares its fixture server with D6's harness. `publish` adds
  `installer-check` to its `needs`, so a release whose installers cannot install it is never published.
* **D11, release resolution for `install.ps1` (H1, ruled in 2026-12-04, `install.ps1` only).** Before downloading,
  `install.ps1` asks the GitHub API for one release: `GET <ApiUrl>/releases/latest`, or `/releases/tags/v<X.Y.Z>`
  when pinned. `-ApiUrl` defaults to `https://api.github.com/repos/maccavelli/mcp-server-magictools`, and is a
  parameter so the harness can serve fixtures.
  * It refuses a release that is not `immutable`, is a draft, or is a prerelease, and a binary or `SHA256SUMS` asset
    that is missing or not `state: uploaded`. That includes every release before v1.1.0: only v1.0.3 is affected
    (F12), and a pinned `-Version 1.0.3` is refused (owner ruling, 2026-12-04).
  * It downloads both files from `<BaseUrl>/download/<tag_name>/`, never from `latest/download/`, so both come from
    the one release it checked.
  * It requires the bytes to match the asset's `digest` (`sha256:<hex>`) when the API gives one, as well as the
    exact `SHA256SUMS` entry (D1 to D3). An absent digest leaves the `SHA256SUMS` check alone, as mcplib 0005 words
    it ("when supplied").
  * D4 for `install.ps1` becomes: the version is the checked release's tag.
  * `install.sh` keeps its redirect-based flow. For it, R19 stays as today: a release published between its two
    downloads fails the checksum and installs nothing.
* **D12, when the API cannot answer (ruled 2026-12-04).**
  * **Fallback with a warning.** An HTTP 403 or 429 with `X-RateLimit-Remaining: 0`, or no connection to the API,
    gives a warning that names the checks skipped (immutability, upload state, GitHub's digest). The install then
    proceeds as D1 to D4 describe, from `latest/download/` or the pinned tag's directory, and reports "the latest
    release" when unpinned.
  * **Always a refusal.** Any definite answer: a 404 for a pinned tag, not immutable, a draft, a prerelease, an asset
    missing or not uploaded, or a digest mismatch.
  * **Token.** When `GH_TOKEN` or `GITHUB_TOKEN` is set (in that order), the request carries
    `Authorization: Bearer <token>`, which raises GitHub's limit from 60 to 5,000 requests an hour. The token is sent
    only to `https://api.github.com/` or to a loopback test address, and never appears in the installer's output.
### State table

| Row | Input or state | Outcome | Pinned by |
| --- | --- | --- | --- |
| R1 | canonical entry only, pinned | installs; reports the pinned version | harness `canonical-pinned`; `install_test.sh` "canonical pinned reports version" |
| R2 | canonical entry only, latest | `install.ps1`: installs; reports the checked release's tag version (D11). `install.sh`: installs; reports "the latest release" and the `--version` command. Neither prints a file name as a version | harness `canonical-latest`; `install_test.sh` "canonical latest reports no file name" |
| R3 | legacy entry only (v1.0.3 shape) | `install.sh`: installs; reports the name's version. `install.ps1`: the entry is selectable (D1), but a real pre-v1.1.0 release is refused first because it is not immutable (R21). The legacy name is reached only in the D12 fallback, or when an immutable release lists it | harness `legacy-pinned` (immutable fixture record) and `legacy-fallback` (rate-limited API); existing `install_test.sh` "valid release installs" |
| R4 | both forms | refuses, ambiguous; existing binary untouched | harness `both-forms`; existing `install_test.sh` "ambiguous manifest exits 2" |
| R5 | the same name twice | refuses, ambiguous; existing binary untouched | harness `duplicate-canonical`; `install_test.sh` "duplicate canonical exits 2" |
| R6 | a decoy line whose name only contains the product name | not a candidate; with no real entry, "no checksum entry"; nothing installed | harness `decoy-only`; `install_test.sh` "decoy line is no entry" |
| R7 | no entry, or an empty manifest | refuses, "no checksum entry"; nothing installed | harness `no-entry`; existing `install_test.sh` "missing checksum entry exits 2" |
| R8 | hash field not 64 hex characters | refuses, "malformed"; nothing installed | harness `malformed-hash`; `install_test.sh` "malformed hash exits 2" |
| R9 | hash mismatch | refuses; existing binary untouched; temporary directory removed | harness `mismatch`; existing `install_test.sh` "checksum mismatch exits 2" |
| R10 | an uppercase hash in the manifest | accepted (case-insensitive compare) | harness `uppercase-hash`; `install_test.sh` "uppercase hash installs" |
| R11 | reinstall over an idle binary | installs; one `.prev` kept | harness `reinstall`; existing `install_test.sh` "reinstall succeeds" |
| R12 | reinstall while the `.prev` image runs (Windows) | stops before moving the target; names the running binary and the remedy; target untouched | harness `prev-running` (Windows only) |
| R13 | `-WhatIf` | downloads nothing; prints the source, target and "place binary only" | harness `whatif` (replaces `ci.yml:201-212`) |
| R14 | `SHA256SUMS` or binary download fails | refuses; nothing installed | harness `download-missing`; existing `install_test.sh` |
| R15 | unpublished architecture (arm64) | refuses with the existing message | harness `arm64-refused` |
| R16 | manifest with CRLF line endings | out of scope: the release workflow writes it with `sha256sum` on Linux (`ci.yml:147`) | none |
| R17 | Windows PowerShell 5.1 on a build whose TLS default lacks TLS 1.2 | out of scope: measured `SystemDefault` on a current build (F11); older builds unmeasured | none |
| R18 | authenticity beyond same-origin checksums | out of scope: Q2 deferred by the owner, 2026-12-04 | none |
| R19 | the release changes between the two downloads | `install.ps1`: cannot happen, because both files come from the one checked tag's directory (D11). `install.sh`: out of scope by the H1 ruling; the checksum then fails closed, as today | harness `api-tag-directory` (the fixture server records every path requested, and none is under `latest/download/`) |
| R20 | the staged installers cannot install the staged release | `installer-check` fails and `publish` does not run (D10) | `release_install_check.py` against the v1.5.0 assets fails with the v1.5.0 `install.ps1` and passes with the fixed one (PLAN Phase 4) |
| R21 | release not `immutable`, including pinned v1.0.3 (F12) | `install.ps1` refuses, naming the release as not immutable; nothing installed | harness `api-not-immutable`, `api-pre-canonical-pin` (a v1.0.3-shaped record) |
| R22 | release is a draft or a prerelease | refuses; nothing installed | harness `api-draft`, `api-prerelease` |
| R23 | pinned tag answers 404 | refuses, "no release v<X.Y.Z>"; nothing installed | harness `api-tag-missing` |
| R24 | binary or `SHA256SUMS` asset missing, or not `state: uploaded` | refuses; nothing installed | harness `api-asset-missing`, `api-asset-not-uploaded` |
| R25 | bytes do not match the asset `digest` (the `SHA256SUMS` entry matches) | refuses, "does not match GitHub's digest"; existing binary untouched | harness `api-digest-mismatch` |
| R26 | asset has no `digest` | accepted on the `SHA256SUMS` check alone, no warning (mcplib 0005: "when supplied") | harness `api-digest-absent` |
| R27 | API answers 403 or 429 with `X-RateLimit-Remaining: 0` | warns, naming the skipped checks; installs as D1 to D4; unpinned reports "the latest release" (D12) | harness `api-rate-limited` |
| R28 | API unreachable (connection refused) | the same as R27 (D12) | harness `api-unreachable` |
| R29 | API answers another error status (500) | refuses: only R27 and R28 fall back | harness `api-server-error` |
| R30 | `GH_TOKEN` or `GITHUB_TOKEN` set | the request carries `Authorization: Bearer`, the token appears nowhere in the output, and it is not sent when `-ApiUrl` is neither `https://api.github.com/` nor loopback | harness `api-token-sent`, `api-token-not-leaked`, `api-token-foreign-host` |
| R31 | `installer-check` itself, on a correct release | passes on `ubuntu-24.04` (`install.sh`) and `windows-2025` (`pwsh`, `powershell`) | the v1.5.1 tag run (PLAN Phase 6) |

### Owner rulings

Q1 to Q3 are the hardening options assessed under "More Information". The owner ruled on 2026-12-04, "as
recommended, H3 first, then H1":

* **Q3, H3: in,** on Linux and Windows only, as the recommendation scoped it. That is D10, implemented before H1.
* **Q1, H1: in, for `install.ps1` only,** as the recommendation scoped it. That is D11. `install.sh` keeps its
  redirect-based flow (R19).
* **Q2, H2: deferred.** R18 is out of scope. The assessment stays below for a later record.
* **H1's open case, what to do when the API cannot answer:** "Fall back, but warn" (ruled 2026-12-04). That is D12.
  Rejected: "Always fail closed", because a rate limit on a shared network would block installs; and "Fail closed
  unless `-AllowApiFallback`", one more step for the same outcome.
* **Pinned releases older than v1.1.0 (raised in drafting D11, F12):** "Refuse them" (ruled 2026-12-04). Every
  release `install.ps1` installs through the API must be immutable; pinned v1.0.3 is refused. Rejected: "Allow with
  a warning", an exception by version for one release that predates self-update; and "Only require it unpinned",
  which would also let a later mutable release through when pinned. The docs' pinned-install examples move from
  1.0.3 to a release in the current format (D8).

## Consequences

* Good, because the documented Windows install works again for the current release and for any pinned release from
  v1.1.0 on.
* Good, because both installers apply one rule, mcplib's, and the decoy and duplicate cases now fail closed.
* Good, because a failing PowerShell installer now blocks publishing (D7), so this drift cannot reach a release
  unseen again.
* Good, because the version line tells the truth and the Windows upgrade failure names its cause.
* Neutral, because legacy versioned names stay accepted as a single, exact, well-formed entry. `install.sh` still
  installs pinned v1.0.3 with them; `install.ps1` reaches them only in the D12 fallback.
* Bad, because `install.ps1 -Version 1.0.3` is refused (owner ruling, F12), and the docs' pinned-install examples
  change.
* Bad, because the fix reaches users only with v1.5.1 (F8). Until then the issue's workaround is the only Windows
  path.
* Bad, because CI gains a Python harness and two PowerShell runs on Windows, a few minutes per run.
* Bad, because the Windows-only case R12 runs only on the Windows runner and the fleet Windows host.
* Good, because the release gate (D10) tests the bytes that will be published, so drift between the release shape and
  either installer blocks the tag run instead of reaching users.
* Good, because `install.ps1` installs from one checked, immutable release (D11), reports its real version, and
  checks GitHub's digest as well as the manifest.
* Bad, because each tag run gains a job on two runners, and `publish` now waits for it.
* Bad, because a rate-limited or unreachable API skips D11's checks with only a warning (D12). That is a deliberate
  trade for installs on shared networks, and the `SHA256SUMS` check still applies.
* Bad, because the two installers now differ in mechanism: `install.ps1` resolves through the API, and `install.sh`
  through the `latest` redirect. Their selection rules and messages stay the same.

## Confirmation

* `scripts/install_ps1_test.py` run against `install.ps1` at `21d6b4a` fails R1, R2, R4, R5, R6, R8 and R12, and
  that output is recorded before the fix. After the fix, every case passes under `pwsh` on macOS and Linux, and under
  `pwsh` and `powershell` on the fleet Windows host.
* `install_test.sh` fails its new R2, R5, R8 and R10 rows before the `install.sh` fix and passes after it. Its new R6
  row already passes there, because `install.sh` matches the name after the two-space separator (F6), so it is a
  regression guard. Its plant (PLAN) is what shows it can fail.
* The harness's H1 cases (R19, R21 to R30) fail against the Phase 1 script, which has no API step, and pass after
  D11 and D12.
* `release_install_check.py`, run against the v1.5.0 release assets served locally, fails with the v1.5.0
  `install.ps1` (issue #1's error) and passes with the fixed one. This is the gate seen to fail on a real broken
  release.
* Each check is seen to fail on a planted break in a scratch copy (PLAN).
* CI on the fix commit runs both harnesses on Linux and Windows and passes.
* The v1.5.1 tag run passes `installer-check` on both runners before `publish` (R31).
* After v1.5.1 is published, the owner runs the issue's exact one-liner on Windows. It installs and reports version
  `1.5.1`, and `mcp-server-magictools --version` prints `1.5.1`.

## Pros and Cons of the Options

### Fix both installers to the contract, with a PowerShell harness in CI

* Good, because it fixes the issue at its cause and keeps the release contract.
* Good, because it closes the test gap that hid the drift.
* Bad, because it is the largest of the four: two scripts, one new harness, CI and docs.

### Restore version-suffixed copies and a second manifest

* Good, because today's `install.ps1` would work unchanged.
* Bad, because it reverses mcplib 0005's contract. The reusable workflow validates the staged set "against the
  canonical contract" (`ci.yml:328-330`), so it would need an exception there.
* Bad, because a manifest with both forms is exactly the ambiguity `install.sh` refuses (F3), so it would break the
  POSIX installer.
* Bad, because the substring match (F5 row 4) and the version-line defect (F6) stay.

### Make `install.ps1` a bootstrap that runs the binary's own `update`

* Good, because one verifier, mcplib's self-updater, would check releases for both paths.
* Bad, because it executes the download before it is installed. The installers' tested rule is never to do that
  (`install_test.sh:146`).
* Bad, because `update` replaces an installed binary. A first install has no binary, so `update` would need a new
  install mode in `go-selfupdate-lib`: a larger, cross-repository change.

### A one-line prefix patch

* Good, because it is the smallest change that makes the one-liner work.
* Bad, because pinned v1.0.3 installs would break (F10), the substring match stays, and so do the duplicate and
  version defects.
* Bad, because it adds no test, so the next drift is as invisible as this one (F4).

## More Information

### Amendment A1 (2026-12-04): details settled while implementing D11 and D12

Recorded from 0027-PLAN Phase 5. None of these changes a decision; each makes one exact.

* **The loopback test address is `127.0.0.1` exactly.** D12's "a loopback test address" is implemented as that
  one literal host, not every loopback name. So the harness can use `localhost`, which reaches the same fixture
  server, as the "other host" in R30.
* **Only a SHA-256 digest is compared.** An asset `digest` that is not `sha256:<64 hex>` is treated as absent (R26):
  the `SHA256SUMS` check alone applies, as for a missing digest. A future algorithm then neither blocks installs
  nor is half-checked.
* **No `Accept` header.** Windows PowerShell 5.1 refuses `Accept` in `Invoke-RestMethod -Headers`, so the request
  sends only `X-GitHub-Api-Version` (and the token, when allowed). GitHub answers JSON by default.

### Amendment A2 (2026-12-05): the one-liner runs the installer through `Invoke-Expression`

Found in 0027-PLAN Phase 6, the owner's acceptance of v1.5.1. This adds a decision (D13) and four rows (R32 to R35).

**Facts.**

* **F13.** The issue #1 one-liner (`irm …/install.ps1 | iex`) failed on v1.5.1 with
  `Invoke-Expression: The variable '$PSCmdlet' cannot be retrieved because it has not been set`. Under
  `Invoke-Expression`, the script's `[CmdletBinding(SupportsShouldProcess = $true)]` is ignored, so `$PSCmdlet` is never
  set, and `install.ps1:307` reads it under `Set-StrictMode -Version Latest`. Parameter defaults still apply. It fails
  after the downloads and both checks, so nothing is installed, though the installation directory may be created.
* **F14.** Reproduced with a probe script under PowerShell 7.7 on the macOS host and Windows PowerShell 5.1 on the fleet
  Windows host: run as a file (with and without `-WhatIf`) it works; through `Invoke-Expression` it fails with F13's
  error; through `& ([scriptblock]::Create(…))` it works.
* **F15.** The same `$PSCmdlet.ShouldProcess` line, with the same header and strict mode, is in the v1.0.3 and v1.5.0
  installers. The documented one-liner has never completed an install. Before v1.5.1 it failed earlier (issue #1).
* **F16.** `Invoke-Expression` runs the text in the caller's scope. A completed run would leave strict mode,
  `$ErrorActionPreference = 'Stop'`, the installer's functions and its variables set in the user's PowerShell window.
* **F17.** Under `Invoke-Expression`, `$MyInvocation` describes the calling command, not the script's text (probed), so
  the script cannot re-run itself.
* **F18.** The harness (D6) and the release gate (D10) run `install.ps1` only with `-File`. No test ran the documented
  invocation, so F13 and F15 went unseen.
* **F19.** A probe with the whole body inside `& { [CmdletBinding(SupportsShouldProcess = $true)] param(…) … } @args`
  behaved correctly under both shells: as a file with no arguments, with named arguments, with `-WhatIf`, with
  `-Verbose`, when called with `&` and named arguments, through `Invoke-Expression`, and through
  `Invoke-Expression` with `$WhatIfPreference = $true`. After the `Invoke-Expression` run, strict mode was off,
  `$ErrorActionPreference` was `Continue`, and none of the probe's variables were left behind.

**D13 (owner ruling 2026-12-05, "Wrap the body").** The whole of `install.ps1`, after its help comment, is one script
block, `& { [CmdletBinding(SupportsShouldProcess = $true)] param(…) … } @args`. The one parameter list stays the only
one. The harness gains cases that run the installer as the one-liner does (`irm <url> | iex` against the fixture
server, with the default URLs replaced in the served copy), and the release gate gains an `Invoke-Expression` run of
the staged installer. v1.5.1 is immutable, so the fix reaches users with v1.5.2.

Rejected: a guard that skips `$PSCmdlet` when it is unset (fixes F13 but leaves F16), and documenting the
`[scriptblock]::Create` form instead (leaves the issue #1 one-liner broken).

| # | Input or state | Outcome | Pinned by |
| :--- | :--- | :--- | :--- |
| R32 | The one-liner: `irm <url>/install.ps1 \| iex`, latest release | installs and reports the version; afterwards strict mode is off, `$ErrorActionPreference` is unchanged, and none of the installer's functions or variables remain in the session | harness `iex-latest` (both shells); release gate run `latest-iex` |
| R33 | The one-liner with `$WhatIfPreference = $true` in the session | downloads nothing beyond the installer and installs nothing | harness `iex-whatif` |
| R34 | The one-liner against a release the installer refuses | exits non-zero, installs nothing, and names the reason | harness `iex-refused` |
| R35 | Every existing file invocation (R1 to R30) | unchanged by the wrap | the existing harness cases, both shells |

### Hardening assessment

Beyond D1 to D9, the installers and their release path were read for further weaknesses. Each finding below says
what it rests on. Three are put to the owner as options. The rest are listed as candidates, unranked.

#### Three options for the owner

**H1 (Q1): resolve the release first, then check GitHub's record of the asset.**

* **What changes.** Before downloading, the installer turns `latest` (or the pinned tag) into one release, then
  downloads only from `releases/download/<tag>/`:
  * `install.ps1` uses `Invoke-RestMethod` on `api.github.com/repos/<owner>/<repo>/releases/latest` (or
    `/releases/tags/v<X.Y.Z>`). It requires `immutable: true`, not draft and not prerelease, and the asset's
    `state: uploaded`. It also checks the downloaded bytes against the asset's `digest` as well as the exact
    `SHA256SUMS` entry.
  * `install.sh`, which has no JSON parser it may rely on, resolves the tag from the `releases/latest` redirect
    (`curl -w '%{url_effective}'`, measured: `302` to `…/releases/tag/v1.5.0`).
* **Why.**
  * It closes R19: today, two separate `latest` redirects can land on different releases.
  * It gives D4 a true version without running the binary.
  * It refuses a release that is not immutable.
  * It applies the policy mcplib 0005 set for the self-updater ("exact match between the downloaded content,
    GitHub's asset digest when supplied, and the exact `SHA256SUMS` entry") to first installs too.
* **Costs.**
  * GitHub's unauthenticated API allows 60 requests an hour per address, and offices share one. The installer must
    either fail closed with a clear message or fall back to redirect resolution. The owner chooses which.
  * The digest and the manifest have the same origin, so this adds an independently computed check, not
    authenticity.
  * The two installers diverge in mechanism, though not in outcome.

**H2 (Q2): opt-in provenance verification, and a documented manual path.**

* **What changes.**
  * `install.ps1 -VerifyProvenance` and `install.sh --verify-provenance` run
    `gh attestation verify <binary> --repo maccavelli/mcp-server-magictools --signer-repo maccavelli/mcplib --source-ref refs/tags/v<X.Y.Z>`.
    They refuse when `gh` is missing or the check fails.
  * The docs gain the same command for the binary and for `install.ps1`/`install.sh` themselves, so a cautious user
    can verify the script before running it rather than piping it into a shell.
* **Why.**
  * This is the only option that checks who built the release, not just that two of its files agree (F9).
  * The attestations already exist and verify (F9), but no installer checks them.
  * mcplib 0005 deferred runtime attestation checks for the self-updater; an opt-in flag here does not contradict that.
* **Costs.**
  * It needs the `gh` CLI. Whether `gh attestation verify` works without `gh auth login` was not measured; Phase 0
    of that phase would measure it.
  * The signer is mcplib's workflow, so the policy must follow mcplib's identity. `--signer-repo` tolerates pin
    bumps; `--signer-workflow` with the pinned path is stricter but breaks at each bump.
  * Opt-in means most users will not use it.

**H3 (Q3): gate publishing on a real install of the staged release.**

* **What changes.** In the tag run, after `release` stages the files and before `publish`, a job serves the staging
  directory on `127.0.0.1` and runs each installer against it:
  * `install.sh` on Linux;
  * `install.ps1` on Windows under `pwsh` and `powershell`;
  * macOS optional.

  Each run installs into a temporary directory and checks the result against `SHA256SUMS`. `publish` gains it in
  `needs`.
* **Why.** D7 tests the installers against fixtures that this repository writes, and fixtures can drift from what the
  workflow stages, which is how F2 and F4 coexisted. H3 tests the bytes that will be published. It would have
  blocked v1.1.0.
* **Costs.**
  * One more job per tag, a few minutes.
  * A macOS leg adds exposure to runner capacity. On 2026-12-04 two of three attempts at the v1.5.0 macOS smoke job
    were never given a runner, so the recommendation is Linux and Windows only.
  * It checks the release before publishing. It cannot check the live `latest/download` redirect after publishing,
    because the release is immutable once published; a post-publish check could only alert.

**Recommendation.** H3 first. It prevents a repeat of this exact failure class at the lowest cost, and every other
option assumes the installers work. Then H1 for `install.ps1`, where `Invoke-RestMethod` makes it cheap. H2 when
supply-chain assurance for first installs is wanted, and only after its `gh` authentication behaviour is measured.

#### Further candidates (not ranked)

* **HTTPS on redirects.** `install.sh:36` passes `--proto '=https'` but not `--proto-redir '=https'`. Release
  downloads redirect to another host, and curl's own documentation says `--proto-redir` governs redirects. The
  `wget` fallback (`:38`) passes no `--https-only`. `install.ps1` accepts any `-BaseUrl` scheme (`:16`).
* **Bounded transfers.** No timeout or size bound on either installer's downloads (`curl --max-time`,
  `Invoke-WebRequest -TimeoutSec`). The release API reports each asset's size, so H1 could also bound it.
* **Test seam in production.** `install.sh:180` reads `MC_TEST_BASE_URL`, which can redirect the source to a local
  path. Anyone able to set the environment already controls the shell, so this is a note, not a finding.
* **Windows uninstall parity.** `install.sh` has `--uninstall`. `install.ps1` has no equivalent, and the docs
  (`platform-installation.md:156-157`) tell Windows users to delete files by hand.
* **Older Windows TLS.** R17: only a current build was measured (F11). If older builds matter, the installer can add
  TLS 1.2 to `SecurityProtocol` under Windows PowerShell before its first request.
