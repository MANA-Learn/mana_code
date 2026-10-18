package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func (a *application) demoCommand(s *sessionView) ([]string, error) {
	variant := "A"
	if strings.Contains(s.data.Name, "Agent B") {
		variant = "B"
	}
	return a.demoVariantCommand(s.data.Dir, variant)
}

func (a *application) demoVariantCommand(worktree, variant string) ([]string, error) {
	if runtime.GOOS != "windows" {
		exe, e := os.Executable()
		return []string{exe, "--demo-agent", worktree, variant}, e
	}
	// A Windows GUI-subsystem executable has no console stdout. Use a real
	// console program for the demo so BEL/OSC traverse the same ConPTY as CLIs.
	dir := filepath.Join(a.store.Root, "helpers")
	if e := os.MkdirAll(dir, 0700); e != nil {
		return nil, e
	}
	path := filepath.Join(dir, "demo-agent.ps1")
	script := `param([string]$Worktree, [ValidateSet('A','B','notify-only')][string]$Variant)
$ErrorActionPreference = 'Stop'
$subject = & git -C $Worktree log -1 --format=%s
if ($LASTEXITCODE -ne 0 -or $subject -ne 'Demo baseline') { throw 'Not a MANA demo repository' }
if ((Get-Location).Path -ne $Worktree) { throw 'Agent started in the wrong working directory' }
Write-Host ('MANA demo agent ' + $Variant + ' is working in ' + $Worktree)
Start-Sleep -Seconds 2
if ($Variant -ne 'notify-only') {
$encoding = New-Object System.Text.UTF8Encoding($false)
$code = "package demo` + "`n`nfunc Greeting() string {`n`treturn `\"Hello from agent $Variant`\"`n}`n" + `"
[IO.File]::WriteAllText((Join-Path $Worktree 'hello.go'), $code, $encoding)
[IO.File]::WriteAllText((Join-Path $Worktree ('agent-' + $Variant + '.txt')), "A new file owned by this demo session.` + "`n" + `", $encoding)
}
[Console]::Write([char]7)
[Console]::Write(([char]27).ToString() + ']9;Demo agent ' + $Variant + ' needs review' + ([char]7).ToString())
Write-Host 'Done. Review this session in MANA.'
Start-Sleep -Seconds 3
`
	if e := os.WriteFile(path, []byte(script), 0600); e != nil {
		return nil, fmt.Errorf("write demo helper: %w", e)
	}
	return []string{"powershell.exe", "-NoLogo", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", path, "-Worktree", worktree, "-Variant", variant}, nil
}
