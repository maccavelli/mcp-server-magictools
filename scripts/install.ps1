#Requires -Version 5.1
<#
.SYNOPSIS
    Install mcp-server-magictools on Windows.

.DESCRIPTION
    Asks the GitHub release API for one release (the latest, or -Version) and
    checks that it is published, immutable and fully uploaded; downloads the
    windows/amd64 binary and SHA256SUMS from that release; verifies the binary
    against its single SHA256SUMS entry and GitHub's digest; and places it
    under %LOCALAPPDATA%\Programs\magictools. When the API is rate-limited or
    unreachable it warns and verifies against SHA256SUMS alone. It does not
    configure or start MagicTools and does not install a service.

    GH_TOKEN or GITHUB_TOKEN, when set, is sent to the GitHub API only, to
    raise its rate limit.
#>
# The whole installer runs in this script block (0027-MADR Amendment A2, D13). The documented one-liner,
# `irm <url> | iex`, runs the text through Invoke-Expression, which ignores a script's [CmdletBinding()] and
# runs it in the caller's scope. Inside a script block the binding applies however the installer is run, and
# strict mode, preferences, functions and variables stay out of the caller's session. @args forwards the
# parameters given when the installer is run as a file.
& {
    [CmdletBinding(SupportsShouldProcess = $true)]
    param(
        [string]$Version,
        [string]$InstallDir = $env:MCP_MAGICTOOLS_INSTALL_DIR,
        [string]$BaseUrl = 'https://github.com/maccavelli/mcp-server-magictools/releases',
        [string]$ApiUrl = 'https://api.github.com/repos/maccavelli/mcp-server-magictools'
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

    function Get-Field {
        # A property of a JSON object, or $null when it is absent (Set-StrictMode
        # makes a plain access to a missing property an error).
        param([object]$Object, [string]$Name)
        if ($null -eq $Object) { return $null }
        $property = $Object.PSObject.Properties[$Name]
        if ($property) { return $property.Value }
        return $null
    }

    function Test-TokenAllowed {
        # D12: a token goes only to GitHub's API, or to the loopback address the
        # installer's tests serve their fixture API on.
        param([uri]$Uri)
        if ($Uri.Scheme -eq 'https' -and $Uri.Host -eq 'api.github.com') { return $true }
        return $Uri.Host -eq '127.0.0.1'
    }

    function Get-ApiFailure {
        # The HTTP status and X-RateLimit-Remaining of a failed API request, or
        # $null when no response came back. Windows PowerShell 5.1 raises a
        # WebException holding an HttpWebResponse; PowerShell 7 raises an
        # HttpResponseException holding an HttpResponseMessage.
        param([System.Management.Automation.ErrorRecord]$Record)
        $responseProperty = $Record.Exception.PSObject.Properties['Response']
        if (-not $responseProperty -or $null -eq $responseProperty.Value) { return $null }
        $response = $responseProperty.Value
        $remaining = $null
        $headers = $response.Headers
        if ($headers -is [System.Net.WebHeaderCollection]) {
            $remaining = $headers['X-RateLimit-Remaining']
        } else {
            $values = $null
            if ($headers.TryGetValues('X-RateLimit-Remaining', [ref]$values)) { $remaining = @($values)[0] }
        }
        return [pscustomobject]@{ Status = [int]$response.StatusCode; Remaining = $remaining }
    }

    function Write-ApiFallback {
        param([string]$Reason)
        Write-Warn ("the GitHub release API could not be used ($Reason), so its checks are skipped: " +
            "immutability, upload state and GitHub's digest. The SHA256SUMS check still applies. " +
            'Setting GH_TOKEN or GITHUB_TOKEN raises the API rate limit.')
    }

    function Resolve-Release {
        # D11 (0027-MADR): ask the GitHub API for the one release to install and
        # check it. D12: return $null, after a warning, only when the API is
        # rate-limited or unreachable; every other answer is used or refused.
        param([string]$Arch)
        $path = if ($Version) { "releases/tags/v$Version" } else { 'releases/latest' }
        $uri = [uri]("$($ApiUrl.TrimEnd('/'))/$path")
        $headers = @{ 'X-GitHub-Api-Version' = '2022-11-28' }
        $token = if ($env:GH_TOKEN) { $env:GH_TOKEN } else { $env:GITHUB_TOKEN }
        if ($token -and (Test-TokenAllowed -Uri $uri)) { $headers['Authorization'] = "Bearer $token" }
        try {
            $release = Invoke-RestMethod -Uri $uri -Headers $headers -UseBasicParsing -TimeoutSec 30
        } catch {
            $failure = Get-ApiFailure -Record $_
            if ($null -eq $failure) {
                Write-ApiFallback -Reason 'no connection'
                return $null
            }
            if (($failure.Status -eq 403 -or $failure.Status -eq 429) -and $failure.Remaining -eq '0') {
                Write-ApiFallback -Reason 'rate limit reached'
                return $null
            }
            if ($failure.Status -eq 404 -and $Version) {
                throw "no release v$Version on GitHub. Nothing was installed."
            }
            throw "the GitHub API answered $($failure.Status) for $uri. Nothing was installed."
        }

        $tag = Get-Field $release 'tag_name'
        if (-not ($tag -is [string]) -or $tag -notmatch '^v\d+\.\d+\.\d+$') {
            throw "the GitHub API's release record has no usable tag. Nothing was installed."
        }
        if ($Version -and $tag -ne "v$Version") {
            throw "the GitHub API answered with release $tag, not v$Version. Nothing was installed."
        }
        if ((Get-Field $release 'draft') -eq $true) { throw "release $tag is a draft. Nothing was installed." }
        if ((Get-Field $release 'prerelease') -eq $true) { throw "release $tag is a prerelease. Nothing was installed." }
        if ((Get-Field $release 'immutable') -ne $true) {
            throw "release $tag is not immutable, so its files may have changed since it was published. Nothing was installed."
        }
        $digest = ''
        foreach ($name in @("$Product-windows-$Arch.exe", 'SHA256SUMS')) {
            $matching = @(@(Get-Field $release 'assets') | Where-Object { (Get-Field $_ 'name') -ceq $name })
            if ($matching.Count -ne 1) { throw "release $tag has no asset $name. Nothing was installed." }
            if ((Get-Field $matching[0] 'state') -ne 'uploaded') {
                throw "asset $name of release $tag is not fully uploaded. Nothing was installed."
            }
            $value = Get-Field $matching[0] 'digest'
            if ($name -ne 'SHA256SUMS' -and $value -is [string] -and $value -match '^sha256:([0-9a-fA-F]{64})$') {
                $digest = $Matches[1].ToLowerInvariant()
            }
        }
        return [pscustomobject]@{ Tag = $tag; Version = $tag.Substring(1); Digest = $digest }
    }

    function Confirm-GitHubDigest {
        # D11: when the API gave a SHA-256 digest for the binary, the bytes must match it too.
        param([string]$Digest, [string]$BinaryPath)
        if (-not $Digest) { return }
        $got = (Get-FileHash -Path $BinaryPath -Algorithm SHA256).Hash.ToLowerInvariant()
        if ($got -ne $Digest) {
            throw @"
$Product does not match GitHub's digest for the release asset
  expected $Digest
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

    $release = Resolve-Release -Arch $arch
    if ($release) {
        $urlDir = "$BaseUrl/download/$($release.Tag)"
        Write-Log "release $($release.Tag) checked with the GitHub API; source $urlDir"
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
        if ($release) {
            Confirm-GitHubDigest -Digest $release.Digest -BinaryPath $download
            $versionLabel = $release.Version
        } else {
            $versionLabel = Get-VersionLabel -Entry $entry
        }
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
} @args
