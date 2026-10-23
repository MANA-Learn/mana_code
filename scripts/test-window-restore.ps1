param(
    [string]$OutputRoot = 'build/local-stage',
    [switch]$ProjectTabs,
    [switch]$LegacyGroup,
    [switch]$LegacyState
)
$ErrorActionPreference = 'Stop'
if ($LegacyGroup -and $LegacyState) {throw 'Choose LegacyGroup or LegacyState.'}
if ($env:OS -ne 'Windows_NT') { throw 'This native probe currently validates Windows only.' }
$projectRoot = Split-Path $PSScriptRoot -Parent
$output = if ([IO.Path]::IsPathRooted($OutputRoot)) { $OutputRoot } else { Join-Path $projectRoot $OutputRoot }
$exe = Join-Path $output 'windows-amd64/MANA.exe'
if (-not (Test-Path -LiteralPath $exe -PathType Leaf)) { throw 'Build the Windows distribution first.' }
$fixture = Join-Path $output ('restore-window-' + [Guid]::NewGuid().ToString('N'))
$alpha = Join-Path $fixture 'Alpha'
$beta = Join-Path $fixture 'Beta'
New-Item -ItemType Directory -Path $alpha,$beta -Force | Out-Null
$utf8 = [Text.UTF8Encoding]::new($false)
[IO.File]::WriteAllText((Join-Path $alpha 'first.txt'), "Alpha window`n窗口 A 😀`n", $utf8)
$looseFile = Join-Path $beta 'loose.txt'
[IO.File]::WriteAllText($looseFile, "Independent loose window`n窗口 B 😀`n", $utf8)
$sessions = @{}
$sessions[$alpha] = @{ columns=@(@{tabs=@(@{file='first.txt'});active=0});column=0 }
$sessions[([string][char]0+'mana:loose-files:4')] = @{
    columns=@(@{tabs=@(@{file=$looseFile;manaExternal=$true});active=0});column=0
}
$saved = @{
    manaNativeFrames=@(
        @{id=11;projects=@($alpha);activeProject=$alpha},
        @{id=4;projects=@($beta);activeProject=''}
    )
    manaProjectOrder=@($alpha,$beta)
    manaActiveProject=$alpha
    sessions=$sessions
}
if ($LegacyGroup -or $LegacyState) {
    $sessions.Remove(([string][char]0+'mana:loose-files:4'))
    $sessions[$beta] = @{columns=@(@{tabs=@(@{file='loose.txt'});active=0});column=0}
    if ($LegacyGroup) {
        $saved.manaNativeFrames=@(@{id=11;projects=@($alpha,$beta);activeProject=$alpha})
    } else {
        $saved.Remove('manaNativeFrames')
    }
}
[IO.File]::WriteAllText((Join-Path $fixture 'state.json'), ($saved|ConvertTo-Json -Depth 12), $utf8)
[IO.File]::WriteAllText((Join-Path $fixture 'settings.json'), (@{projectTabs=$ProjectTabs.IsPresent}|ConvertTo-Json), $utf8)
Write-Output ('Isolated state: ' + $fixture)
foreach ($iteration in 1,2) {
    $report = Join-Path $fixture ('restore-' + $iteration + '.json')
    $probe = Start-Process -FilePath $exe -ArgumentList @(
        '--state',('"'+$fixture+'"'), '--smoke-window-restore-report',('"'+$report+'"')
    ) -WindowStyle Hidden -RedirectStandardError ($report+'.stderr.log') -PassThru
    Write-Output ('Restore '+$iteration+' PID '+$probe.Id)
    if (-not $probe.WaitForExit(60000)) { throw ('Probe still running: PID '+$probe.Id+'; inspect '+$report+'.log before retrying.') }
    if (-not (Test-Path -LiteralPath $report)) {
        Get-Content -LiteralPath ($report+'.stderr.log') -Tail 45 | Write-Output
        throw ('Probe exited '+$probe.ExitCode+' without report; inspect '+$report+'.stderr.log')
    }
    $result = Get-Content -LiteralPath $report -Raw | ConvertFrom-Json
    $expectedWindows = if ($ProjectTabs) {1} else {2}
    if ($probe.ExitCode -ne 0 -or -not $result.passed -or $result.native_windows -ne $expectedWindows) {
        Get-Content -LiteralPath $report -Raw | Write-Output
        throw ('Native restore failed; see '+$report)
    }
    Write-Output ('Restore '+$iteration+': PASS ('+$expectedWindows+' visible native windows and both projects saved text buffers)')
}
# Retain isolated state, JSON and both windows' screenshots for inspection.
Get-FileHash -LiteralPath $exe -Algorithm SHA256 | Format-List
