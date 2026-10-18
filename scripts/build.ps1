param(
    [ValidateSet('windows','darwin','linux')][string]$TargetOS = 'windows',
    [ValidateSet('amd64','arm64')][string]$Arch = 'amd64',
    [switch]$Test
)
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
Push-Location $projectRoot
try {
    $localGo = Join-Path $projectRoot '.tools\go\bin'
    if (Test-Path (Join-Path $localGo 'go.exe')) { $env:PATH = "$localGo;$env:PATH" }
    $env:GOPATH = Join-Path $projectRoot '.tools\gopath'
    $env:GOCACHE = Join-Path $projectRoot '.tools\gocache'
    if ($Test) {
        & go test -tags mana_bundled ./...
        if ($LASTEXITCODE -ne 0) { throw 'Tests failed' }
    }
    $env:CGO_ENABLED = '0'
    $env:GOOS = $TargetOS
    $env:GOARCH = $Arch
    $out = Join-Path $projectRoot "build\0.39\$TargetOS-$Arch"
    New-Item -ItemType Directory -Force $out | Out-Null
    $exe = 'mana'
    $flags = '-s -w'
    if ($TargetOS -eq 'windows') { $exe = 'MANA.exe'; $flags += ' -H windowsgui' }
    & go build -tags mana_bundled -trimpath -ldflags $flags -o (Join-Path $out $exe) ./cmd/mana
    if ($LASTEXITCODE -ne 0) { throw 'Build failed' }
    $module = (& go list -m -f '{{.Dir}}' github.com/egoist/mygo)
    if ($LASTEXITCODE -ne 0) { throw 'Cannot locate MyGo' }
    $manifest = Get-Content (Join-Path $module 'plugins\terminal\mygo-plugin.json') -Raw | ConvertFrom-Json
    $native = $manifest.libraries[0].files."$TargetOS-$Arch"
    if ($null -eq $native) { throw 'No Ghostty library for this target' }
    $library = Join-Path $out $native.name
    if (-not (Test-Path $library) -or (Get-FileHash $library -Algorithm SHA256).Hash.ToLower() -ne $native.sha256) {
        Invoke-WebRequest -Uri $native.url -OutFile $library
    }
    if ((Get-FileHash $library -Algorithm SHA256).Hash.ToLower() -ne $native.sha256) { throw 'Ghostty checksum mismatch' }
    Copy-Item -Force -LiteralPath 'docs\prototype-acceptance.md' -Destination (Join-Path $out 'README.md')
    Copy-Item -Force -LiteralPath 'THIRD_PARTY_NOTICES.md' -Destination $out
    Copy-Item -Force -LiteralPath 'docs\distribution-upstream.md' -Destination (Join-Path $out 'UPSTREAM.md')
    Copy-Item -Force -LiteralPath 'LICENSE' -Destination (Join-Path $out 'LICENSE.txt')
    $licenses = Join-Path $out 'licenses'
    New-Item -ItemType Directory -Force $licenses | Out-Null
    Copy-Item -Force -LiteralPath 'licenses\Mayoi-LICENSE.txt' -Destination $licenses
    Copy-Item -Force -LiteralPath 'licenses\Lucide-Feather-LICENSE.txt' -Destination $licenses
    Copy-Item -Force -LiteralPath (Join-Path $module 'LICENSE') -Destination (Join-Path $licenses 'mygo-LICENSE.txt')
    Copy-Item -Force -LiteralPath (Join-Path $module 'internal/shader/LICENSE') -Destination (Join-Path $licenses 'mygo-Ebiten-shader-Apache-2.0.txt')
    $ghostLicense = Join-Path $licenses 'ghostty-LICENSE.txt'
    if (-not (Test-Path $ghostLicense)) { Invoke-WebRequest -Uri 'https://raw.githubusercontent.com/ghostty-org/ghostty/befcdfd2c3a1cb24d9ec886e93c95b2b5daa7028/LICENSE' -OutFile $ghostLicense }
    # Include the license files for every Go module linked into the app.
    $mods = & go list -m -f '{{.Path}}|{{.Dir}}' all
    foreach ($line in $mods) {
        $parts = $line.Split('|',2)
        if ($parts.Length -ne 2 -or -not $parts[1] -or $parts[0] -eq 'mana') { continue }
        $name = $parts[0].Replace('/','_')
        foreach ($license in @('LICENSE','LICENSE.txt','COPYING','AUTHORS','PATENTS')) {
            $source = Join-Path $parts[1] $license
            if (Test-Path $source -PathType Leaf) { Copy-Item -Force -LiteralPath $source -Destination (Join-Path $licenses "$name-$license.txt") }
        }
    }
    $goRoot = & go env GOROOT
    Copy-Item -Force -LiteralPath (Join-Path $goRoot 'LICENSE') -Destination (Join-Path $licenses 'go-LICENSE.txt')
    $bytes = (Get-ChildItem $out -File -Recurse | Measure-Object Length -Sum).Sum
    $report = [ordered]@{ target="$TargetOS-$Arch"; bytes=$bytes; decimalMB=[math]::Round($bytes/1000000,3); go=(& go version); ghosttySHA256=$native.sha256 }
    $report | ConvertTo-Json | Set-Content -LiteralPath "build\0.39\size-$TargetOS-$Arch.json" -Encoding utf8
    $report | Format-List
} finally {
    Remove-Item Env:GOOS,Env:GOARCH -ErrorAction SilentlyContinue
    Pop-Location
}
