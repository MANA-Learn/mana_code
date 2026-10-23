# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
#requires -Version 7.0
param(
 [Parameter(Mandatory)][string]$Executable,
 [Parameter(Mandatory)][string]$ExpectedSHA256,
 [Parameter(Mandatory)][string]$Fixture,
 [Parameter(Mandatory)][string]$FixtureTool,
 [Parameter(Mandatory)][string]$ReadinessProbe,
 [Parameter(Mandatory)][string]$OutputRoot
)
$ErrorActionPreference='Stop'
Import-Module (Join-Path $PSScriptRoot 'windows-sleep-events.psm1') -Force
$fixtureExe=(Resolve-Path -LiteralPath $FixtureTool).Path
Write-Host 'Manual physical sleep test. No power policy will be changed; wake the computer yourself.'
Write-Host 'Wait for the OUTPUT ACTIVE message, choose Windows Sleep, then wake within about one minute.'
& (Join-Path $PSScriptRoot 'test-windows-resources.ps1') -Executable $Executable -ExpectedSHA256 $ExpectedSHA256 -Fixture $Fixture -ReadinessProbe $ReadinessProbe -OutputRoot $OutputRoot -ProfileGoMemory -ProfileGpuMemory -TerminalLifecycle -AllowSystemSleep -WarmSeconds 30 -WorkSeconds 240 -SettleSeconds 30 -SessionCycles 30
& $fixtureExe check-pristine $Fixture
if($LASTEXITCODE){throw 'Sleep fixture protection failed'}
$root=(Resolve-Path -LiteralPath $OutputRoot).Path
$summaryPath=Join-Path $root 'summary.json'
$summary=Get-Content -LiteralPath $summaryPath -Raw|ConvertFrom-Json
$summary.sourceAndPeerVerified=$true
$summary|Add-Member activeContentPristineVerified $true
$summary|Add-Member sessionViewVerified $true
$summary|ConvertTo-Json|Set-Content -LiteralPath $summaryPath -Encoding utf8
& (Join-Path $PSScriptRoot 'report-windows-resources.ps1') -ReportDirectory $root *> (Join-Path $root 'resource-report.log')
& (Join-Path $PSScriptRoot 'report-go-memory.ps1') -ReportDirectory $root *> (Join-Path $root 'go-report.log')
& (Join-Path $PSScriptRoot 'report-windows-gpu.ps1') -ReportDirectory $root *> (Join-Path $root 'gpu-report.log')
$phases=@(Get-Content -LiteralPath (Join-Path $root 'resource-scenario/phases.jsonl')|ForEach-Object{$_|ConvertFrom-Json})
$start=[DateTimeOffset](@($phases|Where-Object phase -eq 'output')[0].utc)
$end=[DateTimeOffset](@($phases|Where-Object phase -eq 'output-idle')[0].utc)
# Use the installed Windows provider's real System log, never synthetic window messages.
$events=@(Get-WinEvent -FilterHashtable @{LogName='System';ProviderName='Microsoft-Windows-Kernel-Power';Id=@(42,107,506,507);StartTime=$start.LocalDateTime;EndTime=$end.LocalDateTime} -ErrorAction SilentlyContinue|ForEach-Object{
 [ordered]@{ProviderName=$_.ProviderName;Id=$_.Id;RecordId=$_.RecordId;TimeCreated=$_.TimeCreated.ToUniversalTime().ToString('o');xml=$_.ToXml()}
})
$events|ConvertTo-Json -Depth 6|Set-Content -LiteralPath (Join-Path $root 'system-power-events.json') -Encoding utf8
try{
 $pair=Find-ManaSleepPair -Events $events -Start $start -End $end
 [ordered]@{passed=$true;realSystemSleep=$true;intervalStart=$start;intervalEnd=$end;pair=$pair;scope='Actual OS event pair plus completed terminal/output/session/automatic-diff and protected-fixture scenario. Not physical GPU driver-reset or unsaved crash recovery.'}|ConvertTo-Json -Depth 8|Set-Content -LiteralPath (Join-Path $root 'sleep-report.json') -Encoding utf8
 Write-Host "Actual Windows sleep/resume PASS. Reports: $root"
}catch{
 [ordered]@{passed=$false;realSystemSleep=$false;error=$_.Exception.Message}|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $root 'sleep-report.json') -Encoding utf8
 throw
}
