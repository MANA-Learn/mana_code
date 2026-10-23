// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi view.go breadcrumbs navigation, extended for MANA original-tab
// ownership, private buffers, stale callbacks and narrow column controls.
package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
)

const breadcrumbSource = "package sample\n\nfunc outer() {\n\tif left {\n\t\trunLeft()\n\t}\n}\n\nfunc alternate() {\n\tif right {\n\t\trunRight()\n\t}\n}\n"

func breadcrumbFixture(t *testing.T) (*application, *fileWorkspace, *editor.Document, *ui.Tester, func(func() bool)) {
	t.Helper()
	a, f, _, tt, pump := keyEditor(t)
	path := filepath.Join(f.root, "scope.go")
	if err := os.WriteFile(path, []byte(breadcrumbSource), 0600); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, path)
	pump(func() bool { return f.active != nil && f.active.Path() == path })
	d := f.active
	at := strings.Index(breadcrumbSource, "\t\trunLeft()")
	d.Select(at, at)
	settleBreadcrumbs(tt)
	return a, f, d, tt, pump
}

func settleBreadcrumbs(tt *ui.Tester) {
	for range 3 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
}

func TestBreadcrumbClickUsesOriginalColumnAndKeepsPrivateSharedBuffer(t *testing.T) {
	a, f, d, tt, pump := breadcrumbFixture(t)
	d.SetText(breadcrumbSource + "// private shared text\n")
	left := f.currentColumn()
	a.splitFileRight()
	right := f.currentColumn()
	peer := right.active
	if left == right || !d.SameBuffer(peer) {
		t.Fatal("split fixture")
	}
	at := strings.Index(breadcrumbSource, "\t\trunRight()")
	peer.Select(at, at)
	settleBreadcrumbs(tt)
	before := peer.ViewState()
	if err := tt.Click("Go to if left"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { _, at := d.Selection(); return f.currentColumn() == left && d.Snapshot().LineAt(at) == 3 })
	if after := peer.ViewState(); after.Sel != before.Sel || after.ScrollY != before.ScrollY {
		t.Fatal("breadcrumb moved sibling view", before, after)
	}
	if d.Text() != breadcrumbSource+"// private shared text\n" || !d.Dirty() {
		t.Fatal("scope navigation changed private buffer")
	}
	if data, err := os.ReadFile(d.Path()); err != nil || string(data) != breadcrumbSource {
		t.Fatal("navigation wrote disk", err)
	}
	if path := os.Getenv("MANA_BREADCRUMB_SHOT"); path != "" {
		file, err := os.Create(path)
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			t.Fatal(err, closeErr)
		}
	}
	tt.SetSize(760, 520)
	settleBreadcrumbs(tt)
	column, ok := tt.Find("Editor column 1")
	if !ok {
		t.Fatal("left column missing")
	}
	for _, label := range []string{"Document breadcrumbs", "Editor actions", "Save"} {
		r, ok := tt.Find(label)
		if !ok || r.X < column.X || r.X+r.W > column.X+column.W+1 {
			t.Fatalf("narrow %s outside column: %+v / %+v", label, r, column)
		}
	}
}

func TestBreadcrumbRejectsChangedTextAndWorkspaceAfterClick(t *testing.T) {
	a, f, d, tt, pump := breadcrumbFixture(t)
	if err := tt.Click("Go to if left"); err != nil {
		t.Fatal(err)
	}
	d.SetText("// changed before callback\n" + breadcrumbSource)
	beforeA, beforeB := d.Selection()
	barrier := false
	a.post(func() { barrier = true })
	pump(func() bool { return barrier })
	settleBreadcrumbs(tt)
	if x, y := d.Selection(); x != beforeA || y != beforeB {
		t.Fatal("stale scope jumped in changed text")
	}
	at := strings.Index(d.Text(), "\t\trunLeft()")
	d.Select(at, at)
	settleBreadcrumbs(tt)
	if err := tt.Click("Go to if left"); err != nil {
		t.Fatal(err)
	}
	beforeA, beforeB = d.Selection()
	other := t.TempDir()
	a.addProject(other)
	a.project = other
	otherFiles := a.fileSpace()
	t.Cleanup(otherFiles.close)
	barrier = false
	a.post(func() { barrier = true })
	pump(func() bool { return barrier })
	if a.project != other {
		t.Fatal("late scope restored old workspace")
	}
	if x, y := d.Selection(); x != beforeA || y != beforeB {
		t.Fatal("late scope changed hidden document")
	}
	if f.closed || d.ViewClosed() {
		t.Fatal("navigation destroyed original workspace")
	}
}
