#Requires -Version 5.1
<#
.SYNOPSIS
    Install mcp-server-magictools on Windows.

.DESCRIPTION
    Downloads the published windows/amd64 binary, verifies it against the
    release SHA256SUMS manifest, and places it under
    %LOCALAPPDATA%\Programs\magictools. It does not configure or start
    MagicTools and does not install a service.
#>
[CmdletBinding(SupportsShouldProcess = $true)]
param(
    [string]$Version,
    [string]$InstallDir = $env:MCP_MAGICTOOLS_INSTALL_DIR,
    [string]$BaseUrl = 'https://github.com/maccavelli/mcp-server-magictools/releases'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

$Product = 'mcp-server-magictools'

function Write-Log { param([string]$Message) Write-Host "install: $Message" }
function Write-Warn { param([string]$Message) Write-Warning "install: $Message" }

function Get-TargetArch {
    $arch = $env:PROCESSOR_ARCHITECTURE
    if ($env:PROCESSOR_ARCHITEW6432) { $arch = $env:PROCESSOR_ARCHITEW6432 }
    switch ($arch) {
        'AMD64' { return 'amd64' }
        'ARM64' {
            throw @'
windows/arm64 is not a published target. Download the amd64 binary manually
if running it under Windows on Arm emulation is acceptable.
'@
        }
        default { throw "unsupported processor architecture '$arch'; only amd64 is published" }
    }
}

function Get-UrlDir {
    if ($Version) { return "$BaseUrl/download/v$Version" }
    return "$BaseUrl/latest/download"
}

function Get-File {
    param([string]$Url, [string]$Destination)
    Write-Verbose "fetching $Url"
    $previous = $ProgressPreference
    $ProgressPreference = 'SilentlyContinue'
    try {
        Invoke-WebRequest -Uri $Url -OutFile $Destination -UseBasicParsing
    } finally {
        $ProgressPreference = $previous
    }
}

function Select-ChecksumEntry {
    # The release contract (mcplib 0005-MADR; this repository's
    # 0027-MADR-make-the-installers-honour-the-canonical-release-contract.md,
    # D1 to D3): a line is a candidate only when its whole file name equals the
    # canonical name or the strict legacy versioned name, exactly one candidate
    # may exist, and its hash must be 64 hexadecimal characters.
    param(
        [string]$Arch,
        [string[]]$Sums
    )
    $canonical = "$Product-windows-$Arch.exe"
    $legacy = '^' + [regex]::Escape("$Product-windows-$Arch-") + '(\d+\.\d+\.\d+)\.exe$'
    $found = @()
    foreach ($line in $Sums) {
        $fields = @($line -split '\s+' | Where-Object { $_ })
        if ($fields.Count -ne 2) { continue }
        $name = $fields[1]
        if ($name -ceq $canonical) {
            $found += [pscustomobject]@{ Hash = $fields[0]; Name = $name; Version = '' }
        } elseif ($name -cmatch $legacy) {
            $found += [pscustomobject]@{ Hash = $fields[0]; Name = $name; Version = $Matches[1] }
        }
    }
    if ($found.Count -eq 0) {
        throw "no checksum entry for $canonical in SHA256SUMS. Nothing was installed."
    }
    if ($found.Count -gt 1) {
        throw "ambiguous SHA256SUMS: $($found.Count) entries for $Product-windows-$Arch; refusing to choose. Nothing was installed."
    }
    $entry = $found[0]
    if ($entry.Hash -notmatch '^[0-9a-fA-F]{64}$') {
        throw "malformed SHA256SUMS entry for $($entry.Name). Nothing was installed."
    }
    return $entry
}

function Confirm-Checksum {
    param(
        [object]$Entry,
        [string]$BinaryPath
    )
    $want = $Entry.Hash.ToLowerInvariant()
    $got = (Get-FileHash -Path $BinaryPath -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($want -ne $got) {
        throw @"
checksum mismatch for $Product
  expected $want
  got      $got
Nothing was installed.
"@
    }
}

function Get-VersionLabel {
    # D4: the pinned version, else a legacy name's version, else none: a
    # canonical name carries no version, and the binary is never run to learn one.
    param([object]$Entry)
    if ($Version) { return $Version }
    return $Entry.Version
}

function Add-ToPathNotice {
    param([string]$Dir)
    $userPath = [Environment]::GetEnvironmentVariable('Path', 'User')
    if ($userPath -and ($userPath -split ';' | Where-Object { $_.TrimEnd('\') -ieq $Dir.TrimEnd('\') })) {
        return
    }
    Write-Warn "$Dir is not on your PATH. To add it for this user:"
    Write-Host "  [Environment]::SetEnvironmentVariable('Path', `"`$env:Path;$Dir`", 'User')"
}

if ($Version) {
    $Version = $Version.TrimStart('v')
    if ($Version -notmatch '^\d+\.\d+\.\d+$') {
        throw "version must be X.Y.Z (got $Version)"
    }
}

$arch = Get-TargetArch
$urlDir = Get-UrlDir
if (-not $InstallDir) {
    $InstallDir = Join-Path $env:LOCALAPPDATA 'Programs\magictools'
}

Write-Log "source $urlDir"
Write-Log "target windows/$arch -> $InstallDir"
Write-Log 'action place binary only'

if ($WhatIfPreference) {
    Write-Log "would download $urlDir/$Product-windows-$arch.exe"
    Write-Log "would install $(Join-Path $InstallDir "$Product.exe")"
    Write-Log 'nothing was downloaded (-WhatIf)'
    return
}

$tmp = Join-Path ([System.IO.Path]::GetTempPath()) ('magictools-install-' + [Guid]::NewGuid().ToString('N'))
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
try {
    $sumsPath = Join-Path $tmp 'SHA256SUMS'
    Get-File -Url "$urlDir/SHA256SUMS" -Destination $sumsPath
    $sums = Get-Content -Path $sumsPath

    $download = Join-Path $tmp "$Product.exe"
    Get-File -Url "$urlDir/$Product-windows-$arch.exe" -Destination $download
    $entry = Select-ChecksumEntry -Arch $arch -Sums $sums
    Confirm-Checksum -Entry $entry -BinaryPath $download
    $versionLabel = Get-VersionLabel -Entry $entry
    if ($versionLabel) {
        Write-Log "$Product verified, version $versionLabel"
    } else {
        Write-Log "$Product verified, the latest release"
    }

    New-Item -ItemType Directory -Path $InstallDir -Force | Out-Null
    $target = Join-Path $InstallDir "$Product.exe"
    if ($PSCmdlet.ShouldProcess($target, 'install verified binary')) {
        if (Test-Path -LiteralPath $target) {
            $backup = "$target.prev"
            # D5: a .prev that cannot be removed is still running; stop before
            # the target is touched, and say why.
            if (Test-Path -LiteralPath $backup) {
                try {
                    Remove-Item -LiteralPath $backup -Force -ErrorAction Stop
                } catch {
                    throw @"
cannot remove $backup
The previous $Product is probably still running. End it (log off, or run
'$Product service stop'), or update an installed service with '$Product update'.
Nothing was replaced.
"@
                }
            }
            Move-Item -LiteralPath $target -Destination $backup -Force
        }
        Move-Item -LiteralPath $download -Destination $target -Force
        Write-Log "installed $target"
    }

    Add-ToPathNotice -Dir $InstallDir
    if ($versionLabel) {
        Write-Log "$Product $versionLabel installed to $InstallDir"
    } else {
        Write-Log "$Product (the latest release) installed to $InstallDir; run '$Product --version' to see its version"
    }
} finally {
    Remove-Item -Path $tmp -Recurse -Force -ErrorAction SilentlyContinue
}
