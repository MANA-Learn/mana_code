package main

import (
	"bytes"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// Same source fixture, repetition and window size as pinned Mayoi's
// cmd/mayoi/editor_bench_test.go. Headless frame cost is not native input latency.
func benchmarkEditor(b *testing.B) (*application, *editor.Document, *ui.Tester) {
	source := filepath.Join("..", "..", ".tools", "mayoi-baseline", "cmd", "mayoi", "editor.go")
	data, e := os.ReadFile(source)
	if e != nil {
		b.Skip("pinned Mayoi fixture unavailable")
	}
	root := b.TempDir()
	file := filepath.Join(root, "big.go")
	if e = os.WriteFile(file, bytes.Repeat(data, 60), 0600); e != nil {
		b.Fatal(e)
	}
	q := make(chan func(), 4096)
	a := &application{project: root, dispatch: func(fn func()) { q <- fn }}
	a.addProject(root)
	if mode := os.Getenv("MANA_BENCH_PROJECT_TABS"); mode != "" {
		a.ensureSettings()
		a.settings.ProjectTabs = mode == "compact"
	}
	f := a.fileSpace()
	b.Cleanup(f.close)
	d, e := editor.Open(root, file, func() { a.post(func() {}) })
	if e != nil {
		b.Fatal(e)
	}
	f.docs, f.active = []*editor.Document{d}, d
	tt := ui.NewTester(a.view, 1200, 760)
	tt.SetDark(true)
	for range 30 {
		for len(q) > 0 {
			(<-q)()
		}
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
		time.Sleep(5 * time.Millisecond)
	}
	return a, d, tt
}

func BenchmarkIdleFrame(b *testing.B) {
	_, _, tt := benchmarkEditor(b)
	tt.Scroll(700, 400, 0, 4000)
	tt.Frame()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
}
func BenchmarkScrollFrame(b *testing.B) {
	_, _, tt := benchmarkEditor(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		dy := float32(60)
		if i/200%2 == 1 {
			dy = -60
		}
		tt.Scroll(700, 400, 0, dy)
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
}
