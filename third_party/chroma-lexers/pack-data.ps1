param([Parameter(Mandatory=$true)][string]$SourceLexers)
$ErrorActionPreference='Stop'
$manifest=@(Get-Content -LiteralPath (Join-Path $PSScriptRoot 'UPSTREAM-FILES.json') -Raw|ConvertFrom-Json)
$entries=@($manifest|Where-Object {$_.path.EndsWith('.xml')})
if($entries.Count -ne 279){throw 'Expected the original 279 XML resources'}
$data=@()
foreach($entry in $entries){
    $relative=$entry.path.Substring('lexers/'.Length)
    $file=Join-Path $SourceLexers $relative
    if((Get-FileHash -LiteralPath $file -Algorithm SHA256).Hash -ne $entry.sha256){throw ('Upstream resource changed: '+$relative)}
    $data += [pscustomobject]@{name=[IO.Path]::GetFileName($relative);bytes=[IO.File]::ReadAllBytes($file)}
}
$out=Join-Path $PSScriptRoot 'embedded'
New-Item -ItemType Directory -Path $out -Force|Out-Null
foreach($entry in $data){
    $stream=[IO.File]::Create((Join-Path $out ($entry.name+'.gz')))
    try {
        $gzip=[IO.Compression.GZipStream]::new($stream,[IO.Compression.CompressionLevel]::SmallestSize,$true)
        try {$gzip.Write($entry.bytes,0,$entry.bytes.Length)} finally {$gzip.Dispose()}
    } finally {$stream.Dispose()}
}
Write-Output 'Regenerated all 279 lossless lexer resources from verified originals.'
