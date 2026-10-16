# Created: 2026-10-16
# Purpose: Install a verified local release build and restore a running QuotaDock.
# Author: Codex
# Usage: .\build\windows\install-local.ps1 -Version x.y.z [-Apply] [-Launch]
# Without -Apply this script prints the intended action and changes nothing.
param(
    [Parameter(Mandatory = $true)][string]$Version,
    [switch]$Apply,
    [switch]$Launch
)

$ErrorActionPreference = 'Stop'
$repo = Split-Path (Split-Path $PSScriptRoot -Parent) -Parent
$dist = Join-Path $repo 'dist'
$setupName = "QuotaDock-$Version-win-x64-Setup.exe"
$portableName = "QuotaDock-$Version-win-x64-portable.exe"
$setup = Join-Path $dist $setupName
$portable = Join-Path $dist $portableName
$sumFile = Join-Path $dist 'SHA256SUMS.txt'
$uninstallKey = '{A5F3C2E1-9D4B-4A7C-8E6F-1B2C3D4E5F60}_is1'

function Assert-AssetHash([string]$Path, [string]$Name, [string[]]$Sums) {
    if (-not (Test-Path -LiteralPath $Path -PathType Leaf)) { throw "Missing asset: $Path" }
    $line = @($Sums | Where-Object { $_ -match "^[0-9a-fA-F]{64}\s+$([regex]::Escape($Name))$" })
    if ($line.Count -ne 1 -or $line[0] -notmatch '^([0-9a-fA-F]{64})\s+') {
        throw "Missing or duplicate checksum: $Name"
    }
    $expected = $Matches[1].ToLowerInvariant()
    $actual = (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($actual -ne $expected) { throw "Checksum mismatch: $Name" }
    return $actual
}

function Get-QuotaDockInstall {
    foreach ($root in @('HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall',
                      'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall')) {
        $entry = Get-ItemProperty -LiteralPath (Join-Path $root $uninstallKey) -ErrorAction SilentlyContinue
        if ($entry) { return $entry }
    }
    return $null
}

if (-not (Test-Path -LiteralPath $sumFile -PathType Leaf)) { throw "Missing checksums: $sumFile" }
$sums = @(Get-Content -LiteralPath $sumFile)
$setupHash = Assert-AssetHash $setup $setupName $sums
$portableHash = Assert-AssetHash $portable $portableName $sums
$previous = Get-QuotaDockInstall
$previousExe = if ($previous) { Join-Path $previous.InstallLocation 'quotadock.exe' } else { $null }
$runningBefore = @()
if ($previousExe) {
    $runningBefore = @(Get-Process QuotaDock -ErrorAction SilentlyContinue |
        Where-Object { $_.Path -eq $previousExe })
}
$restart = $Launch -or $runningBefore.Count -gt 0
Write-Host "Setup SHA-256 verified: $setupHash"
Write-Host "Portable SHA-256 verified: $portableHash"
Write-Host "Running before install: $($runningBefore.Count); launch after install: $restart"
if (-not $Apply) {
    Write-Host 'Dry run only. Add -Apply to install.'
    return
}

# FileShare.None is an atomic host-local lock. A crashed script releases the
# handle automatically; a leftover lock file alone never blocks a later run.
$tmp = Join-Path $repo '.tmp'
New-Item -ItemType Directory -Path $tmp -Force | Out-Null
$lockPath = Join-Path $tmp 'install-local.lock'
try {
    $lock = [IO.File]::Open($lockPath, 'OpenOrCreate', 'ReadWrite', 'None')
} catch {
    throw "Another local installation holds the lock: $lockPath"
}
try {
    $holder = [Text.Encoding]::UTF8.GetBytes("pid=$PID utc=$((Get-Date).ToUniversalTime().ToString('o'))`n")
    $lock.SetLength(0)
    $lock.Write($holder, 0, $holder.Length)
    $lock.Flush()

    $installer = Start-Process -FilePath $setup -WindowStyle Hidden -Wait -PassThru -ArgumentList @(
        '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', '/CLOSEAPPLICATIONS', '/NORESTARTAPPLICATIONS')
    if ($installer.ExitCode -ne 0) { throw "Installer exited with $($installer.ExitCode)" }

    $installed = Get-QuotaDockInstall
    if (-not $installed -or $installed.DisplayVersion -ne $Version) {
        throw "Installed version is not $Version"
    }
    $installedExe = Join-Path $installed.InstallLocation 'quotadock.exe'
    if (-not (Test-Path -LiteralPath $installedExe -PathType Leaf)) { throw "Installed executable missing: $installedExe" }
    $installedHash = (Get-FileHash -LiteralPath $installedExe -Algorithm SHA256).Hash.ToLowerInvariant()
    if ($installedHash -ne $portableHash) { throw 'Installed executable does not match verified portable asset' }
    Write-Host "Installed QuotaDock $Version; executable SHA-256 verified."

    if ($restart) {
        $existing = @(Get-Process QuotaDock -ErrorAction SilentlyContinue |
            Where-Object { $_.Path -eq $installedExe })
        if ($existing.Count -eq 0) {
            $started = Start-Process -FilePath $installedExe -WindowStyle Normal -PassThru
            Start-Sleep -Seconds 3
            if (-not (Get-Process -Id $started.Id -ErrorAction SilentlyContinue)) {
                throw 'QuotaDock exited immediately after installation'
            }
            Write-Host "QuotaDock restarted (PID $($started.Id))."
        } else {
            Write-Host "QuotaDock is already running (PID $($existing[0].Id))."
        }
    }
} finally {
    $lock.Dispose()
}
