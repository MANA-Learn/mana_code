package search

import (
	"strings"
	"testing"
)

func BenchmarkSearchCapturePreviewEnabled(b *testing.B) {
	text := strings.Repeat("func needle(value int) string { return \"needle\" }\n", 400)
	texts := map[string]string{"code.go": text}
	query := `(?P<name>needle)\((\w+)`
	re, err := compileQuery(query, false, false, true)
	if err != nil {
		b.Fatal(err)
	}
	fold := foldQueryOf(query, false, false, true)
	b.ReportAllocs()
	b.SetBytes(int64(len(text)))
	b.ResetTimer()
	for range b.N {
		file := searchFileText("benchmark-root", "code.go", texts, re, fold, MaxMatches+1, false, true)
		if file == nil || len(file.matches) != 400 {
			b.Fatal("fixture changed")
		}
	}
}
