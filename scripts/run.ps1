param([string]$Repository = '')
$projectRoot = Split-Path $PSScriptRoot -Parent
$exe = Join-Path $projectRoot 'build\0.31\windows-amd64\MANA.exe'
if (-not (Test-Path $exe)) { throw 'Build first: .\scripts\build.ps1' }
if ($Repository) { & $exe --repo $Repository } else { & $exe }
