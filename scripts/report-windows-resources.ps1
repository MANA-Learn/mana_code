# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
#requires -Version 7.0
param([Parameter(Mandatory)][string]$ReportDirectory)
$ErrorActionPreference = 'Stop'
$root = (Resolve-Path -LiteralPath $ReportDirectory).Path
$summary = Get-Content -LiteralPath (Join-Path $root 'summary.json') -Raw | ConvertFrom-Json
if (-not $summary.completed -or -not $summary.sourceAndPeerVerified -or $summary.ownedProcessesAfterExit -ne 0) {
    throw 'Require a completed run, verified fixture protection, and empty owned process group'
}
$samples = @(Get-Content -LiteralPath (Join-Path $root 'samples.json') -Raw | ConvertFrom-Json)
if ($samples.Count -ne $summary.samples -or $samples.Count -eq 0) { throw 'Sample count mismatch' }
function Median($values) {
    $ordered = @($values | Sort-Object)
    if ($ordered.Count -eq 0) { throw 'Empty sample window' }
    $mid = [int][Math]::Floor($ordered.Count / 2)
    if ($ordered.Count % 2) { return [double]$ordered[$mid] }
    return ([double]$ordered[$mid-1] + [double]$ordered[$mid]) / 2
}
$phaseNames = if ($summary.terminalLifecycle) { @('warm','output','output-idle','cycles','final-idle') } else { @('warm','work','settle') }
if ($summary.terminalLifecycle) {
    $proof = Get-Content -LiteralPath (Join-Path $root 'resource-scenario/result.json') -Raw | ConvertFrom-Json
    $cycles = Get-Content -LiteralPath (Join-Path $root 'resource-scenario/cycles.json') -Raw | ConvertFrom-Json
    $output = Get-Content -LiteralPath (Join-Path $root 'resource-scenario/output.json') -Raw | ConvertFrom-Json
    if (-not $proof.passed -or $summary.sessionCycles -lt 1 -or $cycles.completed -ne $summary.sessionCycles -or $output.exitCode -ne 0 -or $output.lines -lt 1000 -or -not $output.oldestLineEvicted -or $output.inheritedDiagnosticOptIn) { throw 'Incomplete terminal lifecycle evidence' }
}
$phases = foreach ($phase in $phaseNames) {
    $rows = @($samples | Where-Object phase -eq $phase)
    if ($rows.Count -eq 0) { throw "Missing phase $phase" }
    $first = [double]$rows[0].elapsedSeconds
    $last = [double]$rows[-1].elapsedSeconds
    $head = @($rows | Where-Object { $_.elapsedSeconds -le $first + 30 })
    $tail = @($rows | Where-Object { $_.elapsedSeconds -ge $last - 30 })
    $metrics = [ordered]@{}
    foreach ($metric in @('privateBytes','workingSetBytes','handles','threads','gdi','user')) {
        $range = $rows.$metric | Measure-Object -Minimum -Maximum
        $start = Median $head.$metric; $end = Median $tail.$metric
        $metrics[$metric] = [ordered]@{
            min=$range.Minimum; median=(Median $rows.$metric); max=$range.Maximum
            first30SecondsMedian=$start; last30SecondsMedian=$end; endMinusStart=$end-$start
        }
    }
    $cpuDelta = [double]$rows[-1].cpuMs - [double]$rows[0].cpuMs
    [ordered]@{
        phase=$phase; samples=$rows.Count; firstSampleSeconds=$first; lastSampleSeconds=$last
        cpuMillisecondsDelta=$cpuDelta
        singleCoreAveragePercent=$(if ($last -gt $first) { $cpuDelta / (($last-$first)*10) } else { $null })
        metrics=$metrics
    }
}
$report = [ordered]@{
    exeSHA256=$summary.exeSHA256; elapsedSeconds=$summary.elapsedSeconds
    requests=$summary.requests; writes=$summary.writes; phases=@($phases)
    note='Descriptive main-process measurements only. CPU percent uses one logical core as 100%, not whole-machine utilization. Terminal-load coverage is limited to runs with terminalLifecycle evidence. No automatic leak threshold, GPU accounting, or multi-day stability claim. First/last windows can overlap in short phases.'
}
$report | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $root 'resource-report.json') -Encoding utf8
$report | ConvertTo-Json -Depth 8
