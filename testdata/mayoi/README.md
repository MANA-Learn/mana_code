# Fixed Mayoi benchmark input

`editor.go.txt` is an unmodified byte-for-byte copy of `cmd/mayoi/editor.go`
from sorrycc/Mayoi commit `119343b4458453c0a52f9bce8238fc5903cd9eff`.
SHA256: `59f17e66cb50f3f8bf804374cd757c3d78fcf5b70b1ca122aaa62025e09a5325`.

Copyright (c) 2026 chencheng <sorrycc@gmail.com>. Distributed under the
accompanying original MIT LICENSE. The `.txt` extension keeps the source
as benchmark data, rather than a package compiled into MANA.

Both editor-frame and incremental-highlighting benchmarks use these same
bytes. Missing or modified input fails the benchmark before timing begins.
The highlighting workload retains the upstream ten repetitions and edit
algorithm; editor workloads retain their existing repeat counts.

The fixture retains its original CRLF bytes (`-text`). Its whitespace attribute
allows CR at line ends during Git review; it does not normalize the source or
relax whitespace checks for application code.
