// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff editor_bench_test.go,
// app_test.go workspaceFixture/step/settle, and projects_test.go ProjectSwitch.
// The editor.go fixture is read unchanged from the pinned local reference.
package main

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func benchmarkSource(b *testing.B) []byte {
	b.Helper()
	source := filepath.Join("..", "..", "testdata", "mayoi", "editor.go.txt")
	data, e := os.ReadFile(source)
	if e != nil {
		b.Fatal(e)
	}
	if got := fmt.Sprintf("%x", sha256.Sum256(data)); got != "59f17e66cb50f3f8bf804374cd757c3d78fcf5b70b1ca122aaa62025e09a5325" {
		b.Fatalf("pinned Mayoi benchmark fixture changed: %s", got)
	}
	return data
}

func benchmarkStep(tt *ui.Tester) {
	tt.Advance(16 * time.Millisecond)
	tt.Frame()
}

func benchmarkSettle(tt *ui.Tester) {
	for range 30 {
		benchmarkStep(tt)
		time.Sleep(5 * time.Millisecond)
	}
	benchmarkStep(tt)
}

// Match the upstream eight-file workspace, 1200x760 dark viewport and
// source bytes. Use the actual nativeFrame actor/container, not a legacy
// a.view host with an extra project rail. Load acknowledgement is outside
// the timer; the fixed upstream warmup then follows each loaded fixture.
func benchmarkEditorFiles(b *testing.B, count int, large bool) (*application, *editor.Document, *ui.Tester) {
	b.Helper()
	data := benchmarkSource(b)
	_, _, owners, tt, pump := railFixtureShape(b, 1, func(int) string { return pinnedRailWorkspace(b) }, 1200, 760)
	a := owners[0]
	a.settings.AutoSave = true // Match settings.Default used by upstream's harness.
	tt.SetDark(true)
	benchmarkSettle(tt)
	f := a.fileSpace()
	for i := 0; i < count; i++ {
		name, contents := fmt.Sprintf("bench-%02d.go", i), data
		if large {
			name, contents = "big.go", bytes.Repeat(data, 60)
		}
		file := filepath.Join(f.root, name)
		if err := os.WriteFile(file, contents, 0600); err != nil {
			b.Fatal(err)
		}
		a.openFile(f, file)
		pump(func() bool { return f.active != nil && f.active.Path() == file && len(f.opening) == 0 })
	}
	benchmarkSettle(tt)
	return a, f.active, tt
}

func benchmarkEditor(b *testing.B) (*application, *editor.Document, *ui.Tester) {
	return benchmarkEditorFiles(b, 1, true)
}

func BenchmarkIdleFrame(b *testing.B) {
	_, d, tt := benchmarkEditor(b)
	s := d.ViewState()
	s.ScrollY = 4000
	d.RestoreViewState(s)
	benchmarkSettle(tt)
	if got := d.ViewState().ScrollY; got != 4000 {
		b.Fatalf("idle fixture scrolled to %v, want 4000", got)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		benchmarkStep(tt)
	}
}
func BenchmarkIdleFrameTabs(b *testing.B) {
	for _, count := range []int{1, 10, 30} {
		b.Run(fmt.Sprint(count), func(b *testing.B) {
			_, _, tt := benchmarkEditorFiles(b, count, false)
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				benchmarkStep(tt)
			}
		})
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
		benchmarkStep(tt)
	}
}

func benchmarkTypeFrame(b *testing.B, wrap bool) {
	a, d, tt := benchmarkEditor(b)
	if wrap {
		a.runCommand("view.wordWrap")
		benchmarkSettle(tt)
	}
	s := d.ViewState()
	s.ScrollY = 4000
	d.RestoreViewState(s)
	d.Select(5000, 5000)
	benchmarkSettle(tt)
	if got := d.ViewState(); got.Sel != ([2]int{5000, 5000}) {
		b.Fatalf("typing fixture geometry differs: %+v", got)
	}
	startY, before := d.ViewState().ScrollY, len(d.Text())
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Type("a")
		benchmarkStep(tt)
	}
	b.StopTimer()
	b.ReportMetric(float64(startY), "start-scroll-px")
	if got := len(d.Text()); got != before+b.N {
		b.Fatalf("typed %d bytes, want %d", got-before, b.N)
	}
}

func BenchmarkTypeFrame(b *testing.B) { benchmarkTypeFrame(b, false) }

func BenchmarkWrapScrollFrame(b *testing.B) {
	a, _, tt := benchmarkEditor(b)
	a.runCommand("view.wordWrap")
	benchmarkSettle(tt)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		dy := float32(60)
		if i/200%2 == 1 {
			dy = -60
		}
		tt.Scroll(700, 400, 0, dy)
		benchmarkStep(tt)
	}
}

func BenchmarkWrapTypeFrame(b *testing.B) { benchmarkTypeFrame(b, true) }

func BenchmarkProjectSwitch(b *testing.B) {
	data := benchmarkSource(b)
	_, frame, owners, tt, pump := railFixtureShape(b, 2, func(int) string { return pinnedRailWorkspace(b) }, 1200, 760)
	tt.SetDark(true)
	for _, a := range owners {
		a.settings.AutoSave = true
		frame.active = a
		file := filepath.Join(a.project, "editor.go")
		if err := os.WriteFile(file, data, 0600); err != nil {
			b.Fatal(err)
		}
		a.openFile(a.fileSpace(), file)
		pump(func() bool { return a.fileSpace().active != nil && a.fileSpace().active.Path() == file })
		benchmarkSettle(tt)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		// Upstream changes f.active directly: this measures the resulting
		// frame, not full activate/park/persist or native input latency.
		frame.active = owners[i%2]
		benchmarkStep(tt)
	}
}
