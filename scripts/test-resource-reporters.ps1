# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
#requires -Version 7.0
param([string]$OutputRoot=(Join-Path (Split-Path $PSScriptRoot -Parent) ('.tools/resource-reporter-controls-'+[Guid]::NewGuid().ToString('N'))))
$ErrorActionPreference='Stop'
if(Test-Path -LiteralPath $OutputRoot){throw 'Use a fresh controls directory'}
New-Item -ItemType Directory -Path $OutputRoot|Out-Null
$results=[Collections.Generic.List[object]]::new()
function Check([string]$name,[bool]$accept,[scriptblock]$body){
 $caught=$null
 try{& $body|Out-Null}catch{$caught=$_.Exception.Message}
 if(($null -eq $caught) -ne $accept){throw "Control $name unexpected result: $caught"}
 $results.Add(@{name=$name;expectedAcceptance=$accept;passed=$true;rejection=$caught})
}
Import-Module (Join-Path $PSScriptRoot 'windows-sleep-events.psm1') -Force
$start=[DateTimeOffset]'2026-10-23T00:00:00Z';$end=$start.AddMinutes(5)
function Event([int]$id,[int]$record,[int]$second,[string]$provider='Microsoft-Windows-Kernel-Power'){@{Id=$id;RecordId=$record;TimeCreated=$start.AddSeconds($second);ProviderName=$provider}}
Check 'modern-standby pair' $true {Find-ManaSleepPair -Events @((Event 506 1 30),(Event 507 2 60)) -Start $start -End $end}
Check 'traditional pair' $true {Find-ManaSleepPair -Events @((Event 42 1 30),(Event 107 2 60)) -Start $start -End $end}
Check 'missing resume' $false {Find-ManaSleepPair -Events @((Event 506 1 30)) -Start $start -End $end}
Check 'no OS events' $false {Find-ManaSleepPair -Events @() -Start $start -End $end}
Check 'reversed events' $false {Find-ManaSleepPair -Events @((Event 507 1 30),(Event 506 2 60)) -Start $start -End $end}
Check 'wrong provider' $false {Find-ManaSleepPair -Events @((Event 506 1 30 'fake'),(Event 507 2 60 'fake')) -Start $start -End $end}
Check 'outside active output' $false {Find-ManaSleepPair -Events @((Event 506 1 -30),(Event 507 2 360)) -Start $start -End $end}
Check 'mismatched modes' $false {Find-ManaSleepPair -Events @((Event 42 1 30),(Event 507 2 60)) -Start $start -End $end}
Check 'invalid time interval' $false {Find-ManaSleepPair -Events @((Event 506 1 30)) -Start $end -End $start}
function GpuRow{
 @{pid=123;available=$true;instances=@(@{Name='pid_123_luid_adapter0';DedicatedUsage=1024;SharedUsage=512;TotalCommitted=2048;LocalUsage=1024;NonLocalUsage=512});totals=@{DedicatedUsage=1024;SharedUsage=512;TotalCommitted=2048;LocalUsage=1024;NonLocalUsage=512}}
}
foreach($case in @('valid','missing-counter','wrong-pid','duplicate-adapter','missing-metric','wrong-total','incomplete-phase','still-charged','false-sleep','wrong-exit-pid')){
 $dir=Join-Path $OutputRoot $case;New-Item -ItemType Directory -Path (Join-Path $dir 'resource-scenario')|Out-Null
 $summary=@{completed=$true;sourceAndPeerVerified=$true;ownedProcessesAfterExit=0;gpuMemoryProfile=$true;terminalLifecycle=$true;recoveryCycles=2;samples=5;exeSHA256=('a'*64)}
 $samples=@(foreach($phase in @('warm','output','output-idle','cycles','final-idle')){@{phase=$phase;elapsedSeconds=1;gpu=(GpuRow)}})
 $exit=@{pid=123;available=$false;instances=@();totals=@{}}
 $proof=@{passed=$true;cycles=2;suspendMessages=2;resumeMessages=2;realSystemSleep=$false}
 switch($case){
  'missing-counter'{$samples[0].gpu.available=$false;$samples[0].gpu.instances=@()}
  'wrong-pid'{$samples[0].gpu.instances[0].Name='pid_1234_luid_adapter0'}
  'duplicate-adapter'{$samples[0].gpu.instances=@($samples[0].gpu.instances[0],$samples[0].gpu.instances[0])}
  'missing-metric'{$samples[0].gpu.instances[0].Remove('LocalUsage')}
  'wrong-total'{$samples[0].gpu.totals.DedicatedUsage=1}
  'incomplete-phase'{$samples[0].phase='output'}
  'still-charged'{$exit=GpuRow}
  'false-sleep'{$proof.realSystemSleep=$true}
  'wrong-exit-pid'{$exit.pid=999}
 }
 $summary|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $dir 'summary.json')
 $samples|ConvertTo-Json -Depth 10|Set-Content -LiteralPath (Join-Path $dir 'samples.json')
 $exit|ConvertTo-Json -Depth 8|Set-Content -LiteralPath (Join-Path $dir 'gpu-after-exit.json')
 $proof|ConvertTo-Json|Set-Content -LiteralPath (Join-Path $dir 'resource-scenario/recovery.json')
 Check ('GPU '+$case) ($case -eq 'valid') {& (Join-Path $PSScriptRoot 'report-windows-gpu.ps1') -ReportDirectory $dir}
}
$results|ConvertTo-Json -Depth 6|Set-Content -LiteralPath (Join-Path $OutputRoot 'controls.json') -Encoding utf8
Write-Host "$($results.Count) reporter controls PASS. Synthetic evidence only; no actual sleep or GPU recovery claim. $OutputRoot"
