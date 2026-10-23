# Chroma lexers for MANA Code

This is the lexer subpackage of [Chroma](https://github.com/alecthomas/chroma),
version **v2.27.0**, commit **a6d00fe2cdfc88da0b91396e577da16c75c9c7fb**.
The original MIT license and copyright are retained in `COPYING`.

`UPSTREAM-FILES.json` records the original paths and SHA-256 hashes of all 22
production Go files and 279 XML resources. The handwritten lexers are preserved.
Only `lexers.go` changes resource enumeration and supplies `compressedFS` instead
of the original embedded filesystem. All original XML bytes remain available
under their original names; `compressed_fs.go` inflates each file as Chroma reads
it. The Chroma core, regex engine, language names, aliases and rule content remain
at their original versions. No language is removed to meet the size budget.

The compressed filesystem reuses closed gzip readers through `sync.Pool` to
avoid allocating a separate inflater workspace for each XML configuration read
at startup. Each open file owns its reader until close; close detaches it before
returning it to the pool, including repeated close calls. Expanded XML is not
cached, and registration and rule loading still use Chroma's original code.
Additional tests cover partial reads, repeated close, simultaneous open streams
and concurrent resource reads alongside all original byte/config/token checks.

The small local module keeps this pinned third-party source separate from the
application. Chroma's original handwritten rules use positional `chroma.Rule`
literals, which `go vet -composites` reports when explicitly checking the lexer
package. Other analyzers are checked with `go vet -composites=false ./...` here;
MANA's root packages use standard `go vet`. This exception applies to the existing
upstream literals, not new application code.

The added tests verify every decompressed resource against its original checksum,
compare registry/configuration/token output with the original module, and can run
the original sample corpus by setting `MANA_CHROMA_CORPUS` to the fixed version's
`lexers/testdata` directory. Diagnostic token iteration is bounded: the original
JSONata and Jungle rules can emit empty tokens indefinitely on some invalid
input. MANA's highlighter separately guards raw iteration before coalescing;
the XML rules themselves are unchanged.

Regenerate resources with PowerShell 7 and a verified extracted copy of the
original lexer package:

```powershell
./pack-data.ps1 -SourceLexers /path/to/chroma-v2.27.0/lexers
```

The script checks all 279 original hashes before writing compressed resources.
Resources use .NET `GZipStream` with `SmallestSize`; compressed bytes can differ
between runtime versions, so tests verify the lossless XML content rather than
assuming identical deflate output. See the repository `UPSTREAM.md` for integration
and validation records.
