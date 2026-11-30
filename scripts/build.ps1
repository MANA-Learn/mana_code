param(
    [ValidateSet('windows','darwin','linux')][string]$TargetOS = 'windows',
    [ValidateSet('amd64','arm64')][string]$Arch = 'amd64',
    [string]$OutputRoot = 'build\0.42',
    [switch]$Test,
    [string]$Version = '',
    [switch]$Production,
    [string]$UpdateFeed = '',
    [string]$UpdatePublicKey = '',
    [switch]$MacBundle
)
$ErrorActionPreference = 'Stop'
$projectRoot = Split-Path $PSScriptRoot -Parent
$UpdatePublicKey = $UpdatePublicKey.Trim()
if ($Version -and $Version -notmatch '^\d+\.\d+\.\d+(?:-[0-9A-Za-z]+(?:[.-][0-9A-Za-z]+)*)?$') { throw 'Version must be a semantic version such as 0.42.0 or 0.42.0-beta.1' }
if ([bool]$UpdateFeed -ne [bool]$UpdatePublicKey) { throw 'UpdateFeed and UpdatePublicKey must be configured together' }
if ($UpdateFeed) {
    if (-not $Production -or -not $Version) { throw 'Updates require Production and Version' }
    $feedUri = $null
    if ($UpdateFeed -notmatch '^https://[^\s"\x27]+$' -or -not [Uri]::TryCreate($UpdateFeed, [UriKind]::Absolute, [ref]$feedUri) -or $feedUri.UserInfo) { throw 'UpdateFeed must be an HTTPS URL without credentials or whitespace' }
    try { $publicBytes = [Convert]::FromBase64String($UpdatePublicKey) } catch { throw 'UpdatePublicKey must be a base64 Ed25519 public key' }
    if ($publicBytes.Length -ne 32 -or $UpdatePublicKey -notmatch '^[A-Za-z0-9+/]{43}=$') { throw 'UpdatePublicKey must contain 32 bytes in canonical base64' }
    if ($TargetOS -eq 'darwin' -and -not $MacBundle) { throw 'macOS updates require MacBundle' }
}
if ($MacBundle -and ($TargetOS -ne 'darwin' -or -not $Version)) { throw 'MacBundle requires darwin and Version' }
Push-Location $projectRoot
try {
    $localGo = Join-Path $projectRoot '.tools\go\bin'
    if (Test-Path (Join-Path $localGo 'go.exe')) { $env:PATH = "$localGo;$env:PATH" }
    $env:GOPATH = Join-Path $projectRoot '.tools\gopath'
    $env:GOCACHE = Join-Path $projectRoot '.tools\gocache'
    if ($Test) {
        & go test -timeout 40m -tags mana_bundled ./...
        if ($LASTEXITCODE -ne 0) { throw 'Tests failed' }
    }
    $env:CGO_ENABLED = '0'
    $env:GOOS = $TargetOS
    $env:GOARCH = $Arch
    $buildRoot = if ([IO.Path]::IsPathRooted($OutputRoot)) { $OutputRoot } else { Join-Path $projectRoot $OutputRoot }
    $out = Join-Path $buildRoot "$TargetOS-$Arch"
    New-Item -ItemType Directory -Force $out | Out-Null
    $exe = 'mana'
    $flags = '-s -w'
    if ($Version) { $flags += " -X main.releaseVersion=$Version" }
    if ($Production) { $flags += ' -X github.com/egoist/mygo.production=1' }
    if ($UpdateFeed) { $flags += " -X github.com/egoist/mygo.packageUpdateFeed=$UpdateFeed -X github.com/egoist/mygo.packageUpdateKey=$UpdatePublicKey" }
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
    Copy-Item -Force -LiteralPath 'docs\distribution-readme.md' -Destination (Join-Path $out 'README.md')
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
    if ($Version) {
        $buildInfo = [ordered]@{version=$Version;target="$TargetOS-$Arch";production=[bool]$Production;updateFeed=$UpdateFeed;updatePublicKey=$UpdatePublicKey;executableSHA256=(Get-FileHash -LiteralPath (Join-Path $out $exe) -Algorithm SHA256).Hash.ToLowerInvariant()} | ConvertTo-Json
        [IO.File]::WriteAllText((Join-Path $out 'BUILD-INFO.json'), $buildInfo + "`n", (New-Object Text.UTF8Encoding($false)))
    } elseif (Test-Path -LiteralPath (Join-Path $out 'BUILD-INFO.json')) {
        # A later ordinary build must not retain an earlier release's metadata.
        Remove-Item -LiteralPath (Join-Path $out 'BUILD-INFO.json')
    }
    if ($MacBundle) {
        # Preserve the legacy runtime name 'mana' and its MyGo data directory.
        # This is an unsigned bundle; signing/notarization is a separate Mac step.
        $bundle = Join-Path $buildRoot "bundle-darwin-$Arch/MANA Code.app"
        if (Test-Path -LiteralPath $bundle) { throw 'Bundle already exists; use a fresh OutputRoot to retain previous artifacts' }
        $macOS = Join-Path $bundle 'Contents/MacOS'
        $resources = Join-Path $bundle 'Contents/Resources'
        New-Item -ItemType Directory -Path $macOS,$resources -Force | Out-Null
        Copy-Item -LiteralPath (Join-Path $out 'mana') -Destination $macOS
        foreach ($entry in Get-ChildItem -LiteralPath $out) {
            if ($entry.Name -ne 'mana') { Copy-Item -LiteralPath $entry.FullName -Destination $resources -Recurse }
        }
        $plist = @"
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleExecutable</key><string>mana</string>
<key>CFBundleIdentifier</key><string>com.mana-learn.mana-code</string>
<key>CFBundleName</key><string>mana</string>
<key>CFBundleShortVersionString</key><string>$($Version.Split('-')[0])</string>
<key>CFBundleVersion</key><string>$($Version.Split('-')[0])</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>NSHighResolutionCapable</key><true/>
</dict></plist>
"@
        [IO.File]::WriteAllText((Join-Path $bundle 'Contents/Info.plist'), $plist, (New-Object Text.UTF8Encoding($false)))
        $bundleBytes = (Get-ChildItem -LiteralPath $bundle -Recurse -File | Measure-Object Length -Sum).Sum
        [ordered]@{target="darwin-$Arch";bundle=$bundle;bytes=$bundleBytes;signed=$false;runtimeVerified=$false} | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $buildRoot "bundle-darwin-$Arch.json") -Encoding utf8
        if ($bundleBytes -gt 30000000) { throw 'Complete bundle exceeds the current 30 MB upper limit' }
    }
    $bytes = (Get-ChildItem $out -File -Recurse | Measure-Object Length -Sum).Sum
    $report = [ordered]@{ target="$TargetOS-$Arch"; bytes=$bytes; decimalMB=[math]::Round($bytes/1000000,3); go=(& go version); ghosttySHA256=$native.sha256 }
    $report | ConvertTo-Json | Set-Content -LiteralPath (Join-Path $buildRoot "size-$TargetOS-$Arch.json") -Encoding utf8
    $report | Format-List
    if ($bytes -gt 30000000) { throw 'Complete distribution exceeds the current 30 MB upper limit' }
} finally {
    Remove-Item Env:GOOS,Env:GOARCH -ErrorAction SilentlyContinue
    Pop-Location
}
