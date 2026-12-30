# Platform installation

## Installation at a glance

| Platform | Published target | Default installer destination |
| :--- | :--- | :--- |
| Linux | amd64 | `~/.local/bin/mcp-server-magictools` |
| macOS | arm64 | `~/.local/bin/mcp-server-magictools` |
| Windows | amd64 | `%LOCALAPPDATA%\Programs\magictools\mcp-server-magictools.exe` |

Release builds use `CGO_ENABLED=0`. They do not need a Go installation.

## Recommended one-line installation

### Linux or macOS

```bash
curl -fsSL https://github.com/maccavelli/mcp-server-magictools/releases/latest/download/install.sh | sh
```

The POSIX installer requires `curl` or `wget`, a SHA-256 implementation, `awk`,
and `grep`. It verifies the binary against its single entry in the release's
`SHA256SUMS` before moving it into place. An existing binary becomes
`mcp-server-magictools.prev`.

### Windows PowerShell

```powershell
irm https://github.com/maccavelli/mcp-server-magictools/releases/latest/download/install.ps1 | iex
```

The PowerShell installer first asks the GitHub release API for the release
(the latest, or the one given with `-Version`). It installs only a release
that is published, immutable and fully uploaded, and downloads both files
from that one release. It verifies the binary against its single
`SHA256SUMS` entry and against GitHub's own digest of the file, preserves an
existing executable as `.prev`, and reports when the destination is absent
from the user `PATH`. It runs under PowerShell 7 and Windows PowerShell 5.1.

If the API is rate-limited (60 requests an hour per address without a token)
or cannot be reached, the installer warns which checks it skipped and
verifies against `SHA256SUMS` alone. Set `GH_TOKEN` or `GITHUB_TOKEN` to raise
the limit; the installer sends the token only to `https://api.github.com`
(or to a test server on `127.0.0.1`), and never prints it. Any other answer from the API, such as an unknown version or a
release that is not immutable, installs nothing.

Neither installer initializes configuration or installs a service.
`install.sh` refuses linux/arm64 and darwin/amd64. `install.ps1` refuses
windows/arm64.

## Installer options

Download `install.sh` first when passing POSIX flags:

```bash
sh install.sh --version 1.4.0 --dir /custom/bin --dry-run --verbose
sh install.sh --dir /custom/bin --uninstall
```

Piped POSIX installation supports `MCP_MAGICTOOLS_VERSION` and
`MCP_MAGICTOOLS_INSTALL_DIR`.

PowerShell supports `-Version`, `-InstallDir`, `-Verbose`, and `-WhatIf`:

```powershell
./install.ps1 -Version 1.4.0 -WhatIf
```

The PowerShell installer installs releases from v1.1.0 on: v1.0.3 predates
immutable releases, so it is refused.

## Linux walkthrough

Linux releases currently support amd64 only.

```bash
mcp-server-magictools --version
mcp-server-magictools init
```

The standard locations are:

- Config: `~/.config/mcp-server-magictools/`
- Cache and log: `~/.cache/mcp-server-magictools/`
- Data: `~/.config/mcp-server-magictools/db/`

The optional background service is a systemd user unit. It requires a working
`systemctl --user` session. Without user linger, it stops when the user logs
out.

## macOS walkthrough

The published macOS binary is Apple Silicon (`darwin/arm64`).

```bash
mcp-server-magictools --version
mcp-server-magictools init
```

The standard locations are:

- Config: `~/Library/Application Support/mcp-server-magictools/`
- Cache and log: `~/Library/Caches/mcp-server-magictools/`
- Data: `~/Library/Application Support/mcp-server-magictools/db/`

The optional service is the per-user LaunchAgent
`com.magictools.mcp-server-magictools`, managed in the user's GUI domain. Use
`service stop` for a persistent stop and `service start` to enable it again.

To migrate an existing installation, record whether it is running and preserve
its plist before installing the new binary. Refresh with `service install
--force`; restart only a service that was previously running. If migration
fails, restore the prior binary and exact plist backup, then restore only the
original running state. Self-update uses `go-selfupdate-lib`'s managed
two-phase replacement and follows the same state-preservation rule.

## Windows walkthrough

The published Windows binary is amd64. After installation, open a new shell if
you changed the user `PATH`.

```powershell
mcp-server-magictools.exe --version
mcp-server-magictools.exe init
```

The standard locations are derived from Go's platform APIs:

- Config and data: `%APPDATA%\mcp-server-magictools\`
- Cache and log: `%LOCALAPPDATA%\mcp-server-magictools\`

The optional service is a per-user Task Scheduler task,
`\mcp-server-magictools`, that starts when you log on and runs as you.
Installing, updating and removing it need no Administrator rights or UAC prompt.
If an earlier version installed the LocalSystem service `MagicToolsService`,
remove that once from an elevated shell first; `service install` prints the
commands. See [Services and transports](services-and-transports.md).

## Manual verified download

Each release from v1.1.0 on publishes one binary per target and one
`SHA256SUMS` manifest that lists each binary exactly once:

- `mcp-server-magictools-linux-amd64`
- `mcp-server-magictools-darwin-arm64`
- `mcp-server-magictools-windows-amd64.exe`
- `SHA256SUMS`

Earlier releases put the version in each file name instead, for example
`mcp-server-magictools-windows-amd64-1.0.3.exe`.

Download the binary and `SHA256SUMS` from the same release page, then verify
before installing. Linux:

```bash
sha256sum -c --ignore-missing SHA256SUMS
```

macOS:

```bash
grep ' mcp-server-magictools-darwin-arm64$' SHA256SUMS | shasum -a 256 -c
```

Windows PowerShell:

```powershell
$want = ((Select-String -Path SHA256SUMS -Pattern ' mcp-server-magictools-windows-amd64\.exe$').Line -split '\s+')[0]
$got = (Get-FileHash mcp-server-magictools-windows-amd64.exe -Algorithm SHA256).Hash
if ($want -ne $got) { throw 'checksum mismatch' } else { 'OK' }
```

A match shows that the download is intact and is the file the manifest lists.
It does not prove who published the release, because the binary and the
manifest come from the same place. The installers make the same check, by the
same rule.

## Build current source

Building requires the Go version declared by `go.mod` (currently `go 1.27.5`, built and tested with Go 1.27.5):

```bash
git clone https://github.com/maccavelli/mcp-server-magictools.git
cd mcp-server-magictools
make build
./dist/mcp-server-magictools-darwin-arm64 --version
```

`make build-all` cross-compiles the three release targets. CI additionally runs
the complete suite natively on each target operating system.

## Upgrade or remove

CI checks every release asset before it can publish
([0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md](../decisions/0045-MADR-automate-the-configure-smokes-and-scan-release-assets-in-ci.md)):
`scripts/go_pin_check.py --assets` refuses an asset built with another Go than
`go.mod`'s, and `scripts/asset_vulncheck.py` scans each asset with
`govulncheck -mode=binary` and refuses linked vulnerable code. Neither runs the
asset, and a published release has passed both, so there is no check to make
by hand before replacing a binary that a live service runs. Replacing the live
binary, running `service reinstall` and restarting the service stay yours.

Running an installer again upgrades the binary and keeps one `.prev` backup.
For an installed service, update the binary and then use:

```bash
mcp-server-magictools service reinstall
```

On Windows, a running binary can be renamed but not deleted. The first upgrade
over a running service works, and leaves the old image running as `.prev`. A
second upgrade before that image stops cannot remove `.prev`, so the installer
stops, replaces nothing, and says so. End the old process (log off, or run
`mcp-server-magictools service stop`), or update a running service with
`mcp-server-magictools update`.

The POSIX installer supports `--uninstall`. On Windows, remove the executable
and `.prev` file manually after uninstalling any service. Removing the binary
does not remove configuration, data, logs, or service definitions.

## Troubleshooting

- Unsupported architecture errors mean no native release is published for that
  target. Build from source or use a supported machine.
- A checksum mismatch installs nothing.
- "no checksum entry for … in SHA256SUMS", "ambiguous SHA256SUMS" and
  "malformed SHA256SUMS entry" mean the release's manifest does not list the
  binary exactly once, in the expected form. Nothing is installed. Report it as
  a release problem rather than working around it.
- "cannot remove … .prev": the previous binary is still running. See
  [Upgrade or remove](#upgrade-or-remove).
- "the GitHub release API could not be used": the API was rate-limited or
  unreachable, so the PowerShell installer checked `SHA256SUMS` only. Set
  `GH_TOKEN` or `GITHUB_TOKEN`, or retry later, for the full check.
- "is not immutable", "is a draft", "is a prerelease", "is not fully
  uploaded", "does not match GitHub's digest" or "no release v…": the
  PowerShell installer refused the release. Nothing is installed.
- "The variable '$PSCmdlet' cannot be retrieved because it has not been set"
  from the one-line command: the installer is from a release before v1.5.2,
  which could not run through `iex`. Nothing was installed. Open a new
  PowerShell window (that run left strict mode on in the old one) and run the
  one-liner again, which fetches the latest installer. To run an older
  installer, use
  `& ([scriptblock]::Create((irm <installer URL>)))` instead of `| iex`.
- If the command is not found, add the installer destination to `PATH` or use
  its absolute path.
- macOS security controls may require explicitly allowing a downloaded binary.
- Service installation is a separate operation; see
  [Services and transports](services-and-transports.md).
