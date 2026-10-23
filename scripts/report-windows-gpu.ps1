# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
#requires -Version 7.0
param([Parameter(Mandatory)][string]$ReportDirectory)
$ErrorActionPreference='Stop'
$root=(Resolve-Path -LiteralPath $ReportDirectory).Path
$summary=Get-Content -LiteralPath (Join-Path $root 'summary.json') -Raw|ConvertFrom-Json
if(-not $summary.completed -or -not $summary.sourceAndPeerVerified -or $summary.ownedProcessesAfterExit -ne 0 -or -not $summary.gpuMemoryProfile){throw 'Require completed protected GPU cohort and empty owned job'}
$samples=@(Get-Content -LiteralPath (Join-Path $root 'samples.json') -Raw|ConvertFrom-Json)
if($samples.Count -ne $summary.samples -or -not $samples.Count){throw 'GPU sample count mismatch'}
if(@($samples|Where-Object{-not $_.gpu.available -or -not $_.gpu.instances.Count}).Count){throw 'Missing GPU counter instance; do not interpret as zero memory'}
if(@($samples.gpu.pid|Sort-Object -Unique).Count -ne 1){throw 'Mixed GPU process IDs'}
$ownerId=[long]$samples[0].gpu.pid
$requiredPhases=if($summary.terminalLifecycle){@('warm','output','output-idle','cycles','final-idle')}else{@('warm','work','settle')}
if(Compare-Object @($requiredPhases|Sort-Object) @($samples.phase|Sort-Object -Unique)){throw 'Missing or unexpected GPU phases'}
$fields=@('DedicatedUsage','SharedUsage','TotalCommitted','LocalUsage','NonLocalUsage')
function Assert-GpuRow($gpu){
 if($null -eq $gpu.pid -or [long]$gpu.pid -ne $ownerId){throw 'GPU owner mismatch'}
 $instances=@($gpu.instances)
 if(@($instances.Name|Sort-Object -Unique).Count -ne $instances.Count){throw 'Duplicate GPU instances'}
 foreach($instance in $instances){
  if($instance.Name -notmatch ('^pid_'+$ownerId+'_')){throw 'GPU instance belongs to another process'}
  foreach($field in $fields){if($null -eq $instance.$field -or [double]$instance.$field -lt 0){throw 'Missing or negative GPU instance metric'}}
 }
 if([bool]$gpu.available -ne ($instances.Count -gt 0)){throw 'GPU availability mismatch'}
 if($instances.Count){foreach($field in $fields){
  if($null -eq $gpu.totals.$field -or [double]$gpu.totals.$field -ne [double](($instances|Measure-Object -Property $field -Sum).Sum)){throw 'GPU totals mismatch'}
 }}
}
foreach($sample in $samples){Assert-GpuRow $sample.gpu}
function Median($values){$v=@($values|Sort-Object);$mid=[int][Math]::Floor($v.Count/2);if($v.Count%2){[double]$v[$mid]}else{([double]$v[$mid-1]+[double]$v[$mid])/2}}
$phases=foreach($phase in @($samples.phase|Select-Object -Unique)){
 $rows=@($samples|Where-Object phase -eq $phase)
 $head=@($rows|Where-Object{$_.elapsedSeconds -le $rows[0].elapsedSeconds+30})
 $tail=@($rows|Where-Object{$_.elapsedSeconds -ge $rows[-1].elapsedSeconds-30})
 $metrics=[ordered]@{}
 foreach($metric in @('DedicatedUsage','SharedUsage','TotalCommitted','LocalUsage','NonLocalUsage')){
  if(@($rows|Where-Object{$null -eq $_.gpu.totals.$metric}).Count){throw "Missing GPU metric $metric"}
  $all=@($rows|ForEach-Object{[double]$_.gpu.totals.$metric})
  if(@($all|Where-Object{$_ -lt 0}).Count){throw 'Negative GPU memory'}
  $metrics[$metric]=@{min=($all|Measure-Object -Minimum).Minimum;median=(Median $all);max=($all|Measure-Object -Maximum).Maximum;first30SecondsMedian=(Median @($head|ForEach-Object{$_.gpu.totals.$metric}));last30SecondsMedian=(Median @($tail|ForEach-Object{$_.gpu.totals.$metric}))}
 }
 [ordered]@{phase=$phase;samples=$rows.Count;metrics=$metrics}
}
$exitRows=@(Get-Content -LiteralPath (Join-Path $root 'gpu-after-exit.json') -Raw|ConvertFrom-Json)
if(-not $exitRows.Count){throw 'Missing post-exit GPU observation'}
$last=$exitRows[-1]
foreach($row in $exitRows){Assert-GpuRow $row}
if($last.available -and ($last.totals.DedicatedUsage -ne 0 -or $last.totals.SharedUsage -ne 0 -or $last.totals.TotalCommitted -ne 0)){throw 'GPU still charged to exited process'}
if($summary.recoveryCycles -gt 0){
 $proof=Get-Content -LiteralPath (Join-Path $root 'resource-scenario/recovery.json') -Raw|ConvertFrom-Json
 if(-not $proof.passed -or $proof.cycles -ne $summary.recoveryCycles -or $proof.suspendMessages -ne $proof.cycles -or $proof.resumeMessages -ne $proof.cycles -or $proof.realSystemSleep){throw 'Missing or mislabelled simulated recovery proof'}
}
$report=[ordered]@{exeSHA256=$summary.exeSHA256;pid=$samples[0].gpu.pid;samples=$samples.Count;phases=@($phases);postExitReleased=$true;recoveryCycles=$summary.recoveryCycles;realSystemSleep=$false;note='Windows per-process GPU memory counters, summed over distinct adapter instances. Metrics may overlap: never add Dedicated, Shared, Local and Committed as independent RAM. Not GPU-wide/DWM usage, hardware reset, physical sleep, frame latency or leak-freedom proof.'}
$report|ConvertTo-Json -Depth 10|Set-Content -LiteralPath (Join-Path $root 'gpu-report.json') -Encoding utf8
$report|ConvertTo-Json -Depth 10
