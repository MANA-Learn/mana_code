param([string]$Installer, [string]$Payload, [string]$Destination)
$ErrorActionPreference = 'Stop'
$installerPath = (Resolve-Path -LiteralPath $Installer).Path
$payloadPath = (Resolve-Path -LiteralPath $Payload).Path
$destinationPath = [IO.Path]::GetFullPath($Destination)
$workspaceBuild = [IO.Path]::GetFullPath((Join-Path $PSScriptRoot '../../build')) + [IO.Path]::DirectorySeparatorChar
if (-not $destinationPath.StartsWith($workspaceBuild,[StringComparison]::OrdinalIgnoreCase)) { throw 'QA installation must stay inside workspace build/' }
if (Test-Path -LiteralPath $destinationPath) { throw 'Use a new destination' }
$qaRegistry = 'HKCU:/Software/Microsoft/Windows/CurrentVersion/Uninstall/MANACodeWebsiteQA20261024'
$qaShortcuts = Join-Path $env:APPDATA 'Microsoft/Windows/Start Menu/Programs/MANA Code Website QA 20261024'
if ((Test-Path $qaRegistry) -or (Test-Path -LiteralPath $qaShortcuts)) { throw 'QA registration already exists; refusing to overwrite' }
$setup = Start-Process -FilePath $installerPath -ArgumentList ('/S /D=' + $destinationPath) -WindowStyle Hidden -Wait -PassThru
if ($setup.ExitCode -ne 0) { throw ('Installer failed: ' + $setup.ExitCode) }
$files = @(Get-ChildItem -LiteralPath $payloadPath -File -Recurse)
foreach ($file in $files) {
    $relative = $file.FullName.Substring($payloadPath.Length + 1)
    $installed = Join-Path $destinationPath $relative
    if ((Get-FileHash -LiteralPath $file.FullName).Hash -ne (Get-FileHash -LiteralPath $installed).Hash) { throw ('Installed hash mismatch: ' + $relative) }
}
if (-not (Test-Path $qaRegistry)) { throw 'Missing QA registration' }
if (-not (Test-Path -LiteralPath (Join-Path $qaShortcuts 'MANA Code.lnk'))) { throw 'Missing shortcut' }
$installedBytes = (Get-ChildItem -LiteralPath $destinationPath -File -Recurse | Measure-Object Length -Sum).Sum
if ($installedBytes -gt 30000000) { throw 'Installed size exceeds 30 MB' }
Write-Output ('Installed payload verified: ' + $files.Count + ' files; complete installation ' + $installedBytes + ' bytes')
$reportRoot = $destinationPath + '-smoke'
New-Item -ItemType Directory -Path $reportRoot | Out-Null
$report = Join-Path $reportRoot 'native-smoke.json'
$info = [Diagnostics.ProcessStartInfo]::new((Join-Path $destinationPath 'MANA.exe'))
$info.UseShellExecute = $false
$info.CreateNoWindow = $true
$info.WorkingDirectory = $reportRoot
$info.Environment['PSModulePath'] = Join-Path $env:WINDIR 'System32/WindowsPowerShell/v1.0/Modules'
foreach ($arg in @('--state',(Join-Path $reportRoot 'state'),'--smoke-report',$report)) { $info.ArgumentList.Add($arg) }
$process = [Diagnostics.Process]::Start($info)
try {
    if (-not $process.WaitForExit(240000)) { $process.Kill($true); throw 'Owned smoke process timed out' }
    if ($process.ExitCode -ne 0) { throw ('Smoke failed: ' + $process.ExitCode) }
} finally { $process.Dispose() }
$native = Get-Content -LiteralPath $report -Raw | ConvertFrom-Json
foreach ($key in @('passed','source_preserved','auto_refresh_while_running','background_auto_refresh','real_bell_and_notify','hunk_stage_unstage_revert','hunk_revert_undo','attention_requires_explicit_handling')) {
    if ($native.$key -ne $true) { throw ('Missing smoke check: ' + $key) }
}
if ($native.ghostty_terminals -ne 2) { throw 'Expected two Ghostty terminals' }
Write-Output 'Installed application native smoke PASS'
$sentinel = Join-Path $destinationPath 'user-file-must-survive.txt'
'retain this user file' | Set-Content -LiteralPath $sentinel
$uninstall = Start-Process -FilePath (Join-Path $destinationPath 'Uninstall.exe') -ArgumentList ('/S _?=' + $destinationPath) -WindowStyle Hidden -Wait -PassThru
if ($uninstall.ExitCode -ne 0) { throw 'Uninstall failed' }
if ((Test-Path $qaRegistry) -or (Test-Path -LiteralPath $qaShortcuts) -or (Test-Path -LiteralPath (Join-Path $destinationPath 'MANA.exe'))) { throw 'Uninstall incomplete' }
if ((Get-Content -LiteralPath $sentinel -Raw).Trim() -ne 'retain this user file') { throw 'User file was not preserved' }
if (-not (Test-Path -LiteralPath $report)) { throw 'External state lost' }
$result = [ordered]@{payloadFiles=$files.Count;installedBytes=$installedBytes;payloadHashesPassed=$true;nativeSmokePassed=$true;uninstallPassed=$true;userFilePreserved=$true;independentQARegistration=$true;note='QA compiler input differs from public installer only in registry and shortcut names.'}
$result | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $reportRoot 'installer-validation.json') -Encoding utf8
$result | ConvertTo-Json
