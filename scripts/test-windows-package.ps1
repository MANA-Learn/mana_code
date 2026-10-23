# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
#requires -Version 7.0
param(
    [Parameter(Mandatory)][string]$Archive,
    [Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$ExpectedSHA256,
    [Parameter(Mandatory)][string]$OutputRoot,
    [switch]$Smoke
)
$ErrorActionPreference = 'Stop'
$archivePath = (Resolve-Path -LiteralPath $Archive).Path
if ((Get-FileHash -LiteralPath $archivePath -Algorithm SHA256).Hash -ine $ExpectedSHA256) { throw 'Archive SHA-256 mismatch; nothing extracted' }
$destination = [IO.Path]::GetFullPath($OutputRoot, $PWD.ProviderPath)
if (Test-Path -LiteralPath $destination) { throw 'OutputRoot must be a new directory; retain earlier reports' }
if ($Smoke -and $env:OS -ne 'Windows_NT') { throw 'Native smoke requires Windows' }
New-Item -ItemType Directory -Path $destination | Out-Null
# ExpectedSHA256 must come from the separate packaging record. It proves byte
# consistency, not publisher identity. No network or system installation occurs.
Expand-Archive -LiteralPath $archivePath -DestinationPath $destination
$app = Join-Path $destination 'MANA Code'
$manifest = Join-Path $app 'SHA256SUMS'
$seen = [Collections.Generic.HashSet[string]]::new([StringComparer]::OrdinalIgnoreCase)
$prefix = [IO.Path]::GetFullPath($app) + [IO.Path]::DirectorySeparatorChar
foreach ($line in [IO.File]::ReadAllLines($manifest)) {
    if ($line -notmatch '^([a-f0-9]{64})  (.+)$') { throw 'Invalid checksum line' }
    $hash, $name = $Matches[1], $Matches[2]
    $path = [IO.Path]::GetFullPath((Join-Path $app $name))
    if (-not $path.StartsWith($prefix, [StringComparison]::OrdinalIgnoreCase) -or -not $seen.Add($path)) { throw 'Unsafe or duplicate checksum path' }
    $item = Get-Item -LiteralPath $path -Force
    if ($item.PSIsContainer -or ($item.Attributes -band [IO.FileAttributes]::ReparsePoint)) { throw 'Checksum entry must be a regular file' }
    if ((Get-FileHash -LiteralPath $path -Algorithm SHA256).Hash -ine $hash) { throw ('File checksum mismatch: ' + $name) }
}
$files = @(Get-ChildItem -LiteralPath $destination -File -Recurse -Force)
foreach ($file in $files) {
    if ($file.FullName -ine $manifest -and -not $seen.Contains($file.FullName)) { throw ('Unlisted extracted file: ' + $file.FullName) }
}
if ($files.Count -ne $seen.Count + 1) { throw 'Incomplete checksum coverage' }
$bytes = ($files | Measure-Object Length -Sum).Sum
if ($bytes -gt 30000000) { throw 'Complete extracted distribution exceeds 30 MB' }
$metadata = Get-Content -LiteralPath (Join-Path $app 'BUILD-INFO.json') -Raw | ConvertFrom-Json
$exe = Join-Path $app 'MANA.exe'
if ($metadata.target -ne 'windows-amd64' -or -not $metadata.production -or (Get-FileHash -LiteralPath $exe).Hash -ine $metadata.executableSHA256) { throw 'Build metadata/executable mismatch' }
$summary = [ordered]@{archiveSHA256=$ExpectedSHA256.ToLowerInvariant();version=$metadata.version;files=$files.Count;installedBytes=$bytes;checksumsPassed=$true;nativeSmokeRun=[bool]$Smoke;nativeSmokePassed=$false}
if ($Smoke) {
    # Scope environment changes to the child: cached developer PSReadLine can
    # otherwise prompt for publisher trust. Never change execution policy.
    $info = [Diagnostics.ProcessStartInfo]::new($exe)
    $info.UseShellExecute = $false
    $info.CreateNoWindow = $true
    $info.WorkingDirectory = $destination
    $info.Environment['PSModulePath'] = Join-Path $env:WINDIR 'System32/WindowsPowerShell/v1.0/Modules'
    $report = Join-Path $destination 'native-smoke.json'
    foreach ($arg in @('--state', (Join-Path $destination 'state'), '--smoke-report', $report)) { $info.ArgumentList.Add($arg) }
    $process = [Diagnostics.Process]::Start($info)
    try {
        if (-not $process.WaitForExit(240000)) { $process.Kill($true); $process.WaitForExit(); throw 'Owned smoke process timed out; reports retained' }
        if ($process.ExitCode -ne 0) { throw ('Native smoke exit: ' + $process.ExitCode) }
    } finally { $process.Dispose() }
    $result = Get-Content -LiteralPath $report -Raw | ConvertFrom-Json
    foreach ($key in @('passed','source_preserved','auto_refresh_while_running','background_auto_refresh','real_bell_and_notify','hunk_stage_unstage_revert','hunk_revert_undo','attention_requires_explicit_handling')) {
        if ($result.$key -ne $true) { throw ('Missing native smoke check: ' + $key) }
    }
    if ($result.ghostty_terminals -ne 2) { throw 'Expected two Ghostty terminals' }
    $summary.nativeSmokePassed = $true
    $summary.nativeReport = $report
}
$summary | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $destination 'validation.json') -Encoding utf8
$summary | ConvertTo-Json
