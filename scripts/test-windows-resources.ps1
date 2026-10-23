# Copyright (c) 2026 MANA-Learn contributors
# SPDX-License-Identifier: MIT
#requires -Version 7.0
param(
    [Parameter(Mandatory)][string]$Executable,
    [Parameter(Mandatory)][ValidatePattern('^[a-fA-F0-9]{64}$')][string]$ExpectedSHA256,
    [Parameter(Mandatory)][string]$Fixture,
    [Parameter(Mandatory)][string]$ReadinessProbe,
    [Parameter(Mandatory)][string]$OutputRoot,
    [switch]$ProfileGoMemory,
    [switch]$ProfileGpuMemory,
    [switch]$AllowSystemSleep,
    [ValidateRange(0,30)][int]$RecoveryCycles = 0,
    [switch]$TerminalLifecycle,
    [ValidateRange(1,200)][int]$SessionCycles = 40,
    [ValidateRange(30,3600)][int]$WarmSeconds = 60,
    [ValidateRange(60,14400)][int]$WorkSeconds = 180,
    [ValidateRange(30,3600)][int]$SettleSeconds = 120
)
$ErrorActionPreference = 'Stop'
if ($env:OS -ne 'Windows_NT') { throw 'Run in a logged-in Windows desktop' }
$exe = (Resolve-Path -LiteralPath $Executable).Path
if ((Get-FileHash -LiteralPath $exe).Hash -ine $ExpectedSHA256) { throw 'Executable checksum mismatch' }
$fixturePath = (Resolve-Path -LiteralPath $Fixture).Path
$probe = (Resolve-Path -LiteralPath $ReadinessProbe).Path
$f = Get-Content -LiteralPath $fixturePath -Raw | ConvertFrom-Json
foreach ($field in @('Source','Active','Peer','State')) {
    if (-not [IO.Path]::IsPathRooted($f.$field)) { throw "Fixture $field must be absolute; recreate with the current resourcefixture tool" }
}
$out = [IO.Path]::GetFullPath($OutputRoot, $PWD.ProviderPath)
if (Test-Path -LiteralPath $out) { throw 'Use a new output directory' }
New-Item -ItemType Directory -Path $out | Out-Null
if ($TerminalLifecycle) {
    if (-not $ProfileGoMemory) { throw 'Terminal lifecycle scenario requires the opt-in profiling build' }
    $scenario = Join-Path $out 'resource-scenario'
    New-Item -ItemType Directory -Path $scenario | Out-Null
    @{Active=$f.Active;Peer=$f.Peer;WarmSeconds=$WarmSeconds;OutputSeconds=$WorkSeconds;SettleSeconds=$SettleSeconds;Cycles=$SessionCycles;RecoveryCycles=$RecoveryCycles} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $scenario 'config.json') -Encoding utf8
}
if ($RecoveryCycles -and -not $TerminalLifecycle) { throw 'Recovery probes require the isolated terminal lifecycle scenario' }
# This controls only the process started below and its descendants. Never
# inspect or terminate unrelated user apps by executable name.
Add-Type @'
using System;
using System.Runtime.InteropServices;
public static class ManaResourceJob {
 [StructLayout(LayoutKind.Sequential)] public struct Accounting { public long user,kernel,periodUser,periodKernel; public uint faults,total,active,terminated; }
 [DllImport("kernel32.dll",CharSet=CharSet.Unicode,SetLastError=true)] static extern IntPtr CreateJobObject(IntPtr a,string n);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool AssignProcessToJobObject(IntPtr j,IntPtr p);
 [DllImport("kernel32.dll",SetLastError=true)] static extern bool QueryInformationJobObject(IntPtr j,int t,out Accounting a,int l,IntPtr r);
 [DllImport("kernel32.dll",EntryPoint="QueryInformationJobObject",SetLastError=true)] static extern bool QueryIds(IntPtr j,int t,IntPtr b,int l,IntPtr r);
 [DllImport("kernel32.dll")] static extern bool TerminateJobObject(IntPtr j,uint c);
 [DllImport("kernel32.dll")] static extern bool CloseHandle(IntPtr h);
 [DllImport("user32.dll")] public static extern uint GetGuiResources(IntPtr p,uint flag);
 [DllImport("kernel32.dll")] public static extern uint SetThreadExecutionState(uint flags);
 public static IntPtr Join(IntPtr p) { var j=CreateJobObject(IntPtr.Zero,null);if(j==IntPtr.Zero)throw new Exception("CreateJobObject failed");if(!AssignProcessToJobObject(j,p)){CloseHandle(j);throw new Exception("AssignProcessToJobObject failed");}return j; }
 public static Accounting Read(IntPtr j) { Accounting a;if(!QueryInformationJobObject(j,1,out a,Marshal.SizeOf(typeof(Accounting)),IntPtr.Zero))throw new Exception("Job accounting failed");return a; }
 public static long[] Pids(IntPtr j) { var b=Marshal.AllocHGlobal(8+IntPtr.Size*1024);try{if(!QueryIds(j,3,b,8+IntPtr.Size*1024,IntPtr.Zero))throw new Exception("Job process list failed");int n=Marshal.ReadInt32(b,4);var ids=new long[n];for(int i=0;i<n;i++)ids[i]=Marshal.ReadIntPtr(b,8+i*IntPtr.Size).ToInt64();return ids;}finally{Marshal.FreeHGlobal(b);} }
 public static void Kill(IntPtr j){TerminateJobObject(j,1);} public static void Close(IntPtr j){CloseHandle(j);}
}
'@
$samples = [Collections.Generic.List[object]]::new()
$clock = [Diagnostics.Stopwatch]::StartNew()
$p = $null; $job = [IntPtr]::Zero; $requests = 0; $writes = 0; $script:writerRetries = 0
$stderr = $null; $stdout = $null
function Read-GpuMemory([int]$ownerId) {
    $queryClock = [Diagnostics.Stopwatch]::StartNew()
    $instances = @(Get-CimInstance -ClassName Win32_PerfFormattedData_GPUPerformanceCounters_GPUProcessMemory -Filter ("Name LIKE 'pid_"+$ownerId+"_%'") -OperationTimeoutSec 5 | Where-Object { $_.Name -match ('^pid_'+$ownerId+'_') } | Select-Object Name,DedicatedUsage,SharedUsage,TotalCommitted,LocalUsage,NonLocalUsage,Timestamp_Sys100NS)
    if (@($instances.Name | Sort-Object -Unique).Count -ne $instances.Count) { throw 'Duplicate GPU counter instances' }
    $totals = [ordered]@{}
    foreach ($field in @('DedicatedUsage','SharedUsage','TotalCommitted','LocalUsage','NonLocalUsage')) {
        if (@($instances | Where-Object { $null -eq $_.$field }).Count) { throw "Missing GPU metric $field" }
        $totals[$field] = if ($instances.Count) { [double](($instances | Measure-Object -Property $field -Sum).Sum) } else { $null }
    }
    [ordered]@{pid=$ownerId;available=($instances.Count -gt 0);queryMilliseconds=$queryClock.Elapsed.TotalMilliseconds;instances=$instances;totals=$totals}
}
function Write-FixtureFile([string]$target, [string]$text) {
    $temp = Join-Path $f.Active ('.resource-save-'+[Guid]::NewGuid().ToString('N')+'.tmp')
    try {
        [IO.File]::WriteAllText($temp,$text)
        for ($attempt=0; $attempt -lt 10; $attempt++) {
            try { [IO.File]::Move($temp,$target,$true); return } catch [IO.IOException], [UnauthorizedAccessException] {
                $cause = $_.Exception
                while ($null -ne $cause.InnerException) { $cause = $cause.InnerException }
                $code = $cause.HResult -band 65535
                if ($code -notin @(5,32,33,1224) -or $attempt -eq 9) { throw }
                $script:writerRetries++
                [IO.File]::AppendAllText((Join-Path $out 'writer-retries.jsonl'), ([ordered]@{elapsedSeconds=$clock.Elapsed.TotalSeconds;code=$code;attempt=$attempt+1;target=$target}|ConvertTo-Json -Depth 10 -Compress)+"`n")
                Start-Sleep -Milliseconds 100
            }
        }
    } finally { if ([IO.File]::Exists($temp)) { [IO.File]::Delete($temp) } }
}
function Start-Owned([string]$binary, [string[]]$arguments, [bool]$profileOwner = $false) {
    $info = [Diagnostics.ProcessStartInfo]::new($binary)
    $info.UseShellExecute = $false; $info.CreateNoWindow = $true
    $info.RedirectStandardError = $profileOwner
    $info.RedirectStandardOutput = $profileOwner
    $info.WorkingDirectory = $out
    $info.Environment['APPDATA'] = Join-Path $out 'appdata'
    $info.Environment['LOCALAPPDATA'] = Join-Path $out 'localappdata'
    $info.Environment['MYGO_GHOSTTY_VT'] = Join-Path (Split-Path $exe -Parent) 'ghostty-vt.dll'
    $info.Environment['PSModulePath'] = Join-Path $env:WINDIR 'System32/WindowsPowerShell/v1.0/Modules'
    $info.Environment.Remove('MANA_RESOURCE_PROFILE_DIR') | Out-Null
    $info.Environment.Remove('MANA_RESOURCE_SCENARIO_DIR') | Out-Null
    if ($ProfileGoMemory -and $profileOwner) { $info.Environment['MANA_RESOURCE_PROFILE_DIR'] = Join-Path $out 'go-profile' }
    if ($TerminalLifecycle -and $profileOwner) { $info.Environment['MANA_RESOURCE_SCENARIO_DIR'] = $scenario }
    foreach ($argument in $arguments) { $info.ArgumentList.Add($argument) }
    [Diagnostics.Process]::Start($info)
}
function Snapshot-GoMemory([string]$label) {
    if (-not $ProfileGoMemory) { return }
    $profile = Join-Path $out 'go-profile'
    $deadline = [DateTime]::UtcNow.AddSeconds(25)
    if (-not (Test-Path -LiteralPath $profile)) { throw 'Diagnostic build did not create Go profile directory' }
    [IO.File]::WriteAllText((Join-Path $profile 'snapshot.request'),$label)
    while (-not (Test-Path -LiteralPath (Join-Path $profile ($label+'.ready')))) {
        if (Test-Path -LiteralPath (Join-Path $profile 'error.txt')) { throw (Get-Content -LiteralPath (Join-Path $profile 'error.txt') -Raw) }
        if ([DateTime]::UtcNow -gt $deadline) { throw 'Diagnostic heap snapshot timeout' }
        Start-Sleep -Milliseconds 100
    }
}
function Open-FixtureFile([int]$slot) {
    $child = Start-Owned $exe @('--state',$f.State,'--goto',((Join-Path $f.Active ('file'+$slot+'.go'))+':1:1'))
    try {
        if (-not $child.WaitForExit(10000)) { $child.Kill($true); $child.WaitForExit(); throw 'Owned forwarding process timed out' }
        if ($child.ExitCode -ne 0) { throw 'CLI forwarding failed' }
    } finally { $child.Dispose() }
}
function Readiness([string]$marker, [string]$name) {
    $p.Refresh(); $path = Join-Path $out ($name+'.json')
    $child = Start-Owned $probe @($p.MainWindowHandle.ToInt64().ToString(),$marker,$path,[Diagnostics.Stopwatch]::GetTimestamp().ToString())
    try {
        if (-not $child.WaitForExit(20000)) { $child.Kill($true);$child.WaitForExit();throw 'Owned readiness probe timeout' }
        $proof = Get-Content -LiteralPath $path -Raw | ConvertFrom-Json
        if ($child.ExitCode -ne 0 -or -not $proof.markerFound -or $proof.noFolderOpen) { throw 'File/editor accessibility proof failed' }
        if ($proof.sampleNames -notcontains 'Active resource fixture') { throw 'Expected loaded session view; loose-file coverage is insufficient for this fixture' }
    } finally { $child.Dispose() }
}
try {
    if (-not $AllowSystemSleep) { [ManaResourceJob]::SetThreadExecutionState([uint32]2147483649) | Out-Null }
    $p = Start-Owned $exe @('--state',$f.State,'--goto',((Join-Path $f.Active 'file0.go')+':1:1')) $true
    $stderr = $p.StandardError.ReadToEndAsync()
    $stdout = $p.StandardOutput.ReadToEndAsync()
    $job = [ManaResourceJob]::Join($p.Handle)
    $deadline = [DateTime]::UtcNow.AddSeconds(20)
    do {
        $p.Refresh()
        if ($p.HasExited) { throw 'Application exited before readiness' }
        if ($p.MainWindowHandle -ne [IntPtr]::Zero -and $p.Responding) { break }
        if ([DateTime]::UtcNow -gt $deadline) { throw 'Window readiness timeout' }
        Start-Sleep -Milliseconds 100
    } while ($true)
    for ($i=0;$i -lt 8;$i++) { Open-FixtureFile $i; $requests++ }
    Readiness 'RESOURCE-SOAK-BASE' 'initial-editor'
    if ($TerminalLifecycle) {
        [IO.File]::WriteAllText((Join-Path $scenario 'start.request'),'start')
        $scenarioDeadline = [DateTime]::UtcNow.AddSeconds($WarmSeconds+$WorkSeconds+2*$SettleSeconds+60*$SessionCycles+240)
        $sleepPrompted = $false
        while (-not (Test-Path -LiteralPath (Join-Path $scenario 'result.json'))) {
            if ($AllowSystemSleep -and -not $sleepPrompted -and (Test-Path -LiteralPath (Join-Path $scenario 'output-active.ready'))) {
                Write-Host 'OUTPUT ACTIVE: choose Windows Sleep now; wake the computer manually within about one minute.'
                $sleepPrompted = $true
            }
            $p.Refresh()
            if ($p.HasExited -or -not $p.Responding) { throw 'Scenario application exited or became unresponsive' }
            if ([DateTime]::UtcNow -gt $scenarioDeadline) { throw 'Terminal lifecycle scenario timeout' }
            $phasePath = Join-Path $scenario 'phase.json'
            if (Test-Path -LiteralPath $phasePath) {
                # The owner changes this small status file at phase boundaries.
                # Retry partial reads rather than mistaking a write for a product fault.
                $currentPhase = $null
                for ($attempt=0;$attempt -lt 5;$attempt++) {
                    try { $currentPhase = Get-Content -LiteralPath $phasePath -Raw | ConvertFrom-Json; if ($null -ne $currentPhase.phase) { break } } catch { }
                    Start-Sleep -Milliseconds 100
                }
                if ($null -eq $currentPhase.phase) { throw 'Cannot read scenario phase' }
                if ($currentPhase.phase -ne 'complete') {
                    $sample = [ordered]@{phase=$currentPhase.phase;elapsedSeconds=$clock.Elapsed.TotalSeconds;privateBytes=$p.PrivateMemorySize64;workingSetBytes=$p.WorkingSet64;handles=$p.HandleCount;threads=$p.Threads.Count;gdi=[ManaResourceJob]::GetGuiResources($p.Handle,0);user=[ManaResourceJob]::GetGuiResources($p.Handle,1);cpuMs=$p.TotalProcessorTime.TotalMilliseconds}
                    if ($ProfileGpuMemory) { $sample.gpu = Read-GpuMemory $p.Id }
                    $samples.Add($sample)
                    [IO.File]::AppendAllText((Join-Path $out 'samples.jsonl'), ($sample|ConvertTo-Json -Depth 10 -Compress)+"`n")
                }
            }
            Start-Sleep -Seconds 2
        }
        $result = Get-Content -LiteralPath (Join-Path $scenario 'result.json') -Raw | ConvertFrom-Json
        if (-not $result.passed) { throw "Terminal lifecycle scenario failed: $($result.error)" }
        $cycles = Get-Content -LiteralPath (Join-Path $scenario 'cycles.json') -Raw | ConvertFrom-Json
        if ($cycles.completed -ne $SessionCycles) { throw 'Session cycle count mismatch' }
        Readiness 'RESOURCE-SOAK-BASE' 'final-editor'
    } else {
    foreach ($phase in @(@('warm',$WarmSeconds),@('work',$WorkSeconds),@('settle',$SettleSeconds))) {
        $until = [DateTime]::UtcNow.AddSeconds($phase[1])
        do {
            if ($phase[0] -eq 'work') {
                $slot = $writes % 8; $marker = ('RESOURCE-SOAK-{0:D6}' -f $writes)
                $text = '// '+$marker+"`npackage soak`n"+('// fixed-size source content'+"`n")*256
                Write-FixtureFile (Join-Path $f.Active ('file'+$slot+'.go')) $text
                Open-FixtureFile $slot; $requests++; $writes++
            }
            $p.Refresh()
            if ($p.HasExited) {
                [ordered]@{reason='process-exited';pid=$p.Id;elapsedSeconds=$clock.Elapsed.TotalSeconds;exitCode=$p.ExitCode} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $out 'failure.json') -Encoding utf8
                throw "Application exited ($($p.ExitCode))"
            }
            if (-not $p.Responding) {
                [ordered]@{reason='window-not-responding';pid=$p.Id;elapsedSeconds=$clock.Elapsed.TotalSeconds;window=$p.MainWindowHandle.ToInt64();cpuMs=$p.TotalProcessorTime.TotalMilliseconds} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $out 'failure.json') -Encoding utf8
                throw 'Application window stopped responding'
            }
            $sample = [ordered]@{phase=$phase[0];elapsedSeconds=$clock.Elapsed.TotalSeconds;privateBytes=$p.PrivateMemorySize64;workingSetBytes=$p.WorkingSet64;handles=$p.HandleCount;threads=$p.Threads.Count;gdi=[ManaResourceJob]::GetGuiResources($p.Handle,0);user=[ManaResourceJob]::GetGuiResources($p.Handle,1);cpuMs=$p.TotalProcessorTime.TotalMilliseconds}
            if ($ProfileGpuMemory) { $sample.gpu = Read-GpuMemory $p.Id }
            $samples.Add($sample)
            [IO.File]::AppendAllText((Join-Path $out 'samples.jsonl'), ($sample | ConvertTo-Json -Depth 10 -Compress)+"`n")
            Start-Sleep -Seconds 2
        } while ([DateTime]::UtcNow -lt $until)
        if ($phase[0] -eq 'work') { Readiness $marker 'final-editor' }
        Snapshot-GoMemory ($phase[0]+'-end')
    }
    }
    if (-not $p.CloseMainWindow() -or -not $p.WaitForExit(20000) -or $p.ExitCode -ne 0) { throw 'Graceful close failed' }
    # The app already waits for terminal Done before retiring its owner.
    # Windows can finish console-host teardown just after the owner exits;
    # observe actual job emptiness with a deadline, never assume or kill to pass.
    $quitClock = [Diagnostics.Stopwatch]::StartNew()
    $quitRows = [Collections.Generic.List[object]]::new()
    do {
        $account = [ManaResourceJob]::Read($job)
        $members = @([ManaResourceJob]::Pids($job) | ForEach-Object {
            $memberId = $_
            $memberName = try { (Get-Process -Id $memberId -ErrorAction Stop).ProcessName } catch { 'exited-during-observation' }
            [ordered]@{pid=$memberId;name=$memberName}
        })
        $quitRows.Add([ordered]@{elapsedMilliseconds=$quitClock.Elapsed.TotalMilliseconds;active=$account.active;members=$members})
        $quitRows | ConvertTo-Json -Depth 5 | Set-Content -LiteralPath (Join-Path $out 'job-exit.json') -Encoding utf8
        if ($account.active -eq 0) { break }
        if ($quitClock.Elapsed.TotalSeconds -ge 20) { throw 'Owned process group did not empty within 20 seconds' }
        Start-Sleep -Milliseconds 100
    } while ($true)
    if ($ProfileGpuMemory) {
        $gpuExit = [Collections.Generic.List[object]]::new()
        $gpuExitClock = [Diagnostics.Stopwatch]::StartNew()
        do {
            $row = Read-GpuMemory $p.Id
            $gpuExit.Add($row)
            $gpuReleased = -not $row.available -or ($row.totals.DedicatedUsage -eq 0 -and $row.totals.SharedUsage -eq 0 -and $row.totals.TotalCommitted -eq 0)
            $gpuExit | ConvertTo-Json -Depth 8 | Set-Content -LiteralPath (Join-Path $out 'gpu-after-exit.json') -Encoding utf8
            if ($gpuReleased) { break }
            if ($gpuExitClock.Elapsed.TotalSeconds -gt 20) { throw 'GPU counters still charge the exited process; retain for diagnosis' }
            Start-Sleep -Seconds 1
        } while ($true)
    }
    [ordered]@{completed=$true;gpuMemoryProfile=[bool]$ProfileGpuMemory;recoveryCycles=$RecoveryCycles;terminalLifecycle=[bool]$TerminalLifecycle;sessionCycles=$(if($TerminalLifecycle){$SessionCycles}else{0});exeSHA256=$ExpectedSHA256.ToLowerInvariant();warmSeconds=$WarmSeconds;workSeconds=$WorkSeconds;settleSeconds=$SettleSeconds;elapsedSeconds=$clock.Elapsed.TotalSeconds;requests=$requests;writes=$writes;writerRetries=$script:writerRetries;samples=$samples.Count;ownedProcessesAfterExit=$account.active;sourceAndPeerVerified=$false;note='Main-process resource samples; no forced GC, GPU allocation accounting, multi-day usage, or leak-freedom claim. Terminal lifecycle coverage requires the accompanying scenario result and cycle count.'} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $out 'summary.json') -Encoding utf8
} finally {
    $samples | ConvertTo-Json -Depth 10 | Set-Content -LiteralPath (Join-Path $out 'samples.json') -Encoding utf8
    if ($job -ne [IntPtr]::Zero) { if ([ManaResourceJob]::Read($job).active -ne 0) { [ManaResourceJob]::Kill($job) }; [ManaResourceJob]::Close($job) }
    if ($null -ne $p) {
        if ($job -eq [IntPtr]::Zero -and -not $p.HasExited) { $p.Kill($true) }
        if (-not $p.WaitForExit(10000)) { throw 'Owned process did not exit during cleanup' }
        foreach ($pair in @(@($stderr,'stderr.log'),@($stdout,'stdout.log'))) {
            if ($null -ne $pair[0] -and $pair[0].Wait(5000)) { [IO.File]::WriteAllText((Join-Path $out $pair[1]), $pair[0].Result) }
        }
        $p.Dispose()
    }
    [ManaResourceJob]::SetThreadExecutionState([uint32]2147483648) | Out-Null
}
