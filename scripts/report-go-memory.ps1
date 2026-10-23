# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
#requires -Version 7.0
param([Parameter(Mandatory)][string]$ReportDirectory)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path -LiteralPath $ReportDirectory).Path
$summary = Get-Content -LiteralPath (Join-Path $root 'summary.json') -Raw | ConvertFrom-Json
if (-not $summary.completed -or -not $summary.sourceAndPeerVerified -or $summary.ownedProcessesAfterExit -ne 0) { throw 'Require complete protected run with no owned processes remaining' }
$profile = Join-Path $root 'go-profile'
if (Test-Path -LiteralPath (Join-Path $profile 'error.txt')) { throw 'Go collector reported an error' }
$labels = if ($summary.terminalLifecycle) { @('warm-end','output-end','output-idle-end','cycles-end','final-idle-end') } else { @('warm-end','work-end','settle-end') }
foreach ($label in $labels) {
    if (-not (Test-Path -LiteralPath (Join-Path $profile ($label+'.ready'))) -or -not (Test-Path -LiteralPath (Join-Path $profile ($label+'.heap')))) { throw "Missing $label snapshot" }
}
$resource = Get-Content -LiteralPath (Join-Path $root 'resource-report.json') -Raw | ConvertFrom-Json
$rows = @(Get-Content -LiteralPath (Join-Path $profile 'go-memory.jsonl') | ConvertFrom-Json)
if (@($rows.PID | Sort-Object -Unique).Count -ne 1) { throw 'Mixed process samples' }
if (@($rows | Where-Object { $_.Mem.NumForcedGC -ne 0 }).Count) { throw 'Unforced cohort contains forced collections' }
function Range($values) {
    $sorted = @($values | Sort-Object)
    if (-not $sorted.Count) { throw 'Empty Go sample range' }
    $mid = [int][Math]::Floor($sorted.Count/2)
    $median = if ($sorted.Count % 2) { [double]$sorted[$mid] } else { ([double]$sorted[$mid-1]+[double]$sorted[$mid])/2 }
    [ordered]@{min=$sorted[0];median=$median;max=$sorted[-1]}
}
$phases = foreach ($phase in $resource.phases) {
    $set = @($rows | Where-Object { $_.ElapsedSeconds -ge $phase.firstSampleSeconds -and $_.ElapsedSeconds -le $phase.lastSampleSeconds })
    if (-not $set.Count) { throw "No Go samples in $($phase.phase)" }
    $metrics = [ordered]@{}
    foreach ($name in @('HeapAlloc','HeapInuse','HeapObjects','HeapSys','HeapIdle','HeapReleased','StackInuse','Sys','BuckHashSys','GCSys','OtherSys')) { $metrics[$name] = Range $set.Mem.$name }
    [ordered]@{
        phase=$phase.phase; samples=$set.Count; metrics=$metrics
        goManagedUnreleasedEstimate=(Range @($set | ForEach-Object { $_.Mem.Sys - $_.Mem.HeapReleased }))
        goroutines=(Range $set.Goroutines); firstGC=$set[0].Mem.NumGC; lastGC=$set[-1].Mem.NumGC
        firstHeapAlloc=$set[0].Mem.HeapAlloc; lastHeapAlloc=$set[-1].Mem.HeapAlloc
    }
}
$report = [ordered]@{
    exeSHA256=$summary.exeSHA256; pid=$rows[0].PID; samples=$rows.Count; forcedGC=0
    phases=@($phases)
    note='Diagnostic build, unforced Go sampling. Heap profiles are sampled and can lag collection. Sys minus HeapReleased is an estimate of unreleased Go-managed memory, not precise native/OS/GPU accounting. Go and OS clocks start independently near launch; phase boundaries use nearest time ranges, not synchronous atomic samples.'
}
$report | ConvertTo-Json -Depth 9 | Set-Content -LiteralPath (Join-Path $root 'go-memory-report.json') -Encoding utf8
$report | ConvertTo-Json -Depth 9
