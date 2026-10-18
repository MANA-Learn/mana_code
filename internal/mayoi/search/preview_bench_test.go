package search

import (
	"strings"
	"testing"
)

// Fixed immutable text isolates the search worker from Git/SSH and disk caches.
// The same fixture can run against 0.36 with the documented Go overlay.
func BenchmarkSearchReplacementMetadata(b *testing.B) {
	text := strings.Repeat("func needle(value int) string { return \"needle\" }\n", 400)
	texts := map[string]string{"code.go": text}
	for _, test := range []struct {
		name, query string
		regex       bool
		want        int
	}{
		{"Literal", "needle", false, 800},
		{"Captures", `(?P<name>needle)\((\w+)`, true, 400},
	} {
		b.Run(test.name, func(b *testing.B) {
			re, err := compileQuery(test.query, false, false, test.regex)
			if err != nil {
				b.Fatal(err)
			}
			fold := foldQueryOf(test.query, false, false, test.regex)
			b.ReportAllocs()
			b.SetBytes(int64(len(text)))
			b.ResetTimer()
			for range b.N {
				file := searchFileText("benchmark-root", "code.go", texts, re, fold, MaxMatches+1, false)
				if file == nil || len(file.matches) != test.want {
					b.Fatal("fixture changed")
				}
			}
		})
	}
}
