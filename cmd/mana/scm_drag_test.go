// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi scm.go scmFile's dragFile and filedrop_test.go pointer
// flow to MANA's scoped SCM review pane and existing dirty-buffer protection.
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestSCMFileDragOpensExistingDirtyBufferWithoutChangingIndex(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private SCM drag buffer\n")
	g := f.sourceControl()
	index, err := os.ReadFile(filepath.Join(g.repo.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []string{"Staged Changes: code.txt", "Changes: code.txt"} {
		a.openSCM()
		tt.Frame()
		pump(func() bool { return !g.running })
		dragTerminalTestElement(t, tt, row, "Drop SCM file to open in editor")
		pump(func() bool { return f.fileBatch == nil && !a.scmVisible })
		if f.active == nil || !f.active.SameBuffer(d) || f.active.Text() != "private SCM drag buffer\n" || !d.Dirty() || len(f.docs) != 1 {
			t.Fatal("SCM drop replaced or duplicated the private buffer")
		}
	}
	after, err := os.ReadFile(filepath.Join(g.repo.Dir, "index"))
	if err != nil || !bytes.Equal(index, after) {
		t.Fatal("SCM drag changed index", err)
	}
	disk, err := os.ReadFile(d.Path())
	if err != nil || string(disk) != "disk\n" {
		t.Fatal("SCM drag saved private buffer", err)
	}
}

func TestSCMDeletedFileCannotStartFileDrag(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	if err := os.Remove(d.Path()); err != nil {
		t.Fatal(err)
	}
	a.openSCM()
	tt.Frame()
	g := f.sourceControl()
	pump(func() bool {
		return !g.running && g.status != nil && len(g.status.Entries) == 1 && g.status.Entries[0].Y == 'D'
	})
	from, ok := tt.Find("Changes: code.txt")
	if !ok {
		t.Fatal("deleted SCM row missing")
	}
	x, y := from.X+from.W/2, from.Y+from.H/2
	tt.Press(x, y)
	tt.Move(x+20, y)
	tt.Frame()
	if a.tabDraggingFile || a.tabDragFileNow {
		t.Fatal("deleted SCM row offered a live file")
	}
	tt.Release(x+20, y)
	if f.fileBatch != nil {
		t.Fatal("deleted SCM row opened a file batch")
	}
}
