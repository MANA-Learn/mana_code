// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi filedrop_test.go TestDroppingFiles for native file
// events, MANA's async loading and retained workspace/session protections.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

func nativeFileDrop(t *testing.T, tt *ui.Tester, label string, paths ...string) {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatal("missing drop target", label)
	}
	tt.DropFiles(r.X+r.W/2, r.Y+r.H/2, paths...)
}
func nativeFileEdge(t *testing.T, tt *ui.Tester, paths ...string) {
	t.Helper()
	r, ok := tt.Find("Editor column 1")
	if !ok {
		t.Fatal("no column")
	}
	tt.DragFiles(r.X+r.W/2, r.Y+r.H/2)
	tt.Frame()
	nativeFileDrop(t, tt, "Drop tab in new right column", paths...)
}

func settleFileDrop(a *application, f *fileWorkspace, pump func(func() bool)) {
	dispatched := false
	a.post(func() { dispatched = true })
	pump(func() bool { return dispatched && f.fileBatch == nil })
}

func TestFileDropNativeTabOrderAndSharedDirtyBuffer(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	d.SetText("private original\n")
	root := t.TempDir()
	aPath, cPath, imagePath := filepath.Join(root, "a.txt"), filepath.Join(root, "c.txt"), filepath.Join(root, "art.png")
	os.WriteFile(aPath, []byte("a\n"), 0600)
	os.WriteFile(cPath, []byte("c\n"), 0600)
	writeImageFixture(t, imagePath, 40, 30)
	tt.Frame()
	nativeFileDrop(t, tt, "▸ ● code.txt", aPath, imagePath, d.Path(), cPath)
	pump(func() bool { return f.fileBatch == nil && len(f.docs) == 3 && len(f.images) == 1 })
	var paths []string
	for _, tab := range f.columns[0].orderedTabs() {
		if tab.doc != nil {
			paths = append(paths, tab.doc.Path())
		} else if tab.image != nil {
			paths = append(paths, tab.image.path)
		}
	}
	if !slices.Equal(paths, []string{aPath, imagePath, d.Path(), cPath}) {
		t.Fatal("drop order", paths)
	}
	if f.active.Path() != cPath || !d.Dirty() || d.Text() != "private original\n" {
		t.Fatal("drop changed original buffer or final selection")
	}
	// A drop into a locked reference column is explicit and must stay there.
	f.columns[0].locked = true
	a.splitFileRight()
	tt.Frame()
	ref := f.columns[0]
	a.openFileBatch(f, []string{d.Path()}, ref, 0, 0)
	pump(func() bool { return f.fileBatch == nil })
	if !ref.active.SameBuffer(d) || !d.Dirty() {
		t.Fatal("locked column lost shared buffer")
	}
}

func TestFileDropNativeEdgeCreatesOnlySuccessfulColumns(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("keep\n")
	root := t.TempDir()
	bin, path := filepath.Join(root, "binary.bin"), filepath.Join(root, "ok.txt")
	os.WriteFile(bin, []byte{0, 1, 0}, 0600)
	os.WriteFile(path, []byte("ok\n"), 0600)
	tt.Frame()
	nativeFileEdge(t, tt, bin)
	settleFileDrop(a, f, pump)
	if len(f.columns) != 1 || f.columns[0].weight != 1 {
		t.Fatal("failed drop left empty column")
	}
	tt.Frame()
	nativeFileEdge(t, tt, path)
	pump(func() bool { return f.fileBatch == nil && len(f.columns) == 2 })
	if f.columns[1].active == nil || f.columns[1].active.Path() != path || !d.Dirty() {
		t.Fatal("edge drop wrong destination")
	}
	// Closing the captured target before its IO completes cancels the batch.
	late := filepath.Join(root, "late.txt")
	os.WriteFile(late, []byte("late\n"), 0600)
	to := f.columns[1]
	a.openFileBatch(f, []string{late}, to, 0, 0)
	f.columns = f.columns[:1]
	f.column = 0
	f.fileColumn = f.columns[0]
	pump(func() bool { return f.fileBatch == nil && len(f.opening) == 0 })
	for _, doc := range f.docs {
		if doc.Path() == late {
			t.Fatal("closed target reopened")
		}
	}
}

func TestFileDropPreservesNewSelectionAndFoldersDoNotSplit(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.splitFileRight()
	from, to := f.columns[0], f.columns[1]
	path := filepath.Join(t.TempDir(), "background.txt")
	os.WriteFile(path, []byte("background\n"), 0600)
	a.activateColumn(f, from, true)
	a.openFileBatch(f, []string{path}, from, 1, 0)
	a.activateColumn(f, to, true)
	pump(func() bool { return f.fileBatch == nil })
	if f.currentColumn() != to || !to.active.SameBuffer(d) || from.active.Path() == path {
		t.Fatal("late open stole selection")
	}
	folder := physicalFixtureDir(t)
	a.dropFilesOnColumn(f, to, []string{folder}, 0, 1)
	pump(func() bool { return f.fileBatch == nil })
	if len(f.columns) != 2 || a.project != folder || !slices.Contains(a.projects, folder) {
		t.Fatal("folder drop split or failed", a.project)
	}
	tt.Frame()
}

func TestFileDropOnNativeTerminalPastesPathsWithoutEnter(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	term, wire := reviewNativeTerminal(t)
	s := &sessionView{standalone: true, data: &workspace.Session{ID: "file-drop-shell", Name: "Drop shell", Dir: f.root, Project: f.root}, term: term, running: true, generation: 3, attention: 2}
	f.terminals = append(f.terminals, s)
	a.terminalToColumn(f, s, f.currentColumn())
	term.Feed([]byte("\x1b[?2004h"))
	tt.Frame()
	path := filepath.Join(t.TempDir(), "a b'$(ignored).txt")
	os.WriteFile(path, []byte("local"), 0600)
	nativeFileDrop(t, tt, "Editor column 1", path)
	settleFileDrop(a, f, pump)
	select {
	case got := <-wire.input:
		want := "\x1b[200~" + quoteDroppedTerminalPaths([]string{path}) + "\x1b[201~"
		if string(got) != want {
			t.Fatalf("wrong terminal path paste %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("no terminal input")
	}
	if len(f.docs) != 1 || f.docs[0] != d || s.generation != 3 || s.attention != 2 {
		t.Fatal("terminal drop changed buffer or session")
	}
	a.terminalToPanel(f, s)
	tt.Frame()
	nativeFileDrop(t, tt, "Terminal", path)
	settleFileDrop(a, f, pump)
	select {
	case got := <-wire.input:
		if string(got) != "\x1b[200~"+quoteDroppedTerminalPaths([]string{path})+"\x1b[201~" {
			t.Fatal("panel path paste differs")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("panel did not take file drop")
	}
	// Ordinary shells which do not request bracketed paste still receive
	// literal path text, with no appended Enter, matching upstream Paste.
	term.Feed([]byte("\x1b[?2004l"))
	nativeFileDrop(t, tt, "Terminal", path)
	settleFileDrop(a, f, pump)
	select {
	case got := <-wire.input:
		if string(got) != quoteDroppedTerminalPaths([]string{path}) {
			t.Fatalf("ordinary path paste differs: %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("ordinary shell did not receive paths")
	}
	// The UI post itself is bound to the original terminal generation.
	nativeFileDrop(t, tt, "Terminal", path)
	s.generation++
	settleFileDrop(a, f, pump)
	select {
	case got := <-wire.input:
		t.Fatalf("old drop reached new generation: %q", got)
	default:
	}
}

func TestFileDropWindowsPathRemainsLiteralInDefaultShell(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows default shell")
	}
	path := filepath.Join(t.TempDir(), "a b'$(ignored).txt")
	data, err := exec.Command("powershell.exe", "-NoLogo", "-NoProfile", "-Command", "[Console]::Write("+quoteDroppedTerminalPaths([]string{path})+")").CombinedOutput()
	if err != nil || string(data) != path {
		t.Fatalf("path was not literal: %q, %v", data, err)
	}
}

func TestFileDropRemoteTerminalUploadsAndRejectsChangedGeneration(t *testing.T) {
	if os.Getenv("MANA_TEST_GHOSTTY") == "" {
		t.Skip("native terminal library required")
	}
	h := sshtest.Start(t)
	a, local, d, tt, pump := keyEditor(t)
	d.SetText("preserve local buffer\n")
	a.activateFolder(h.Dir, true)
	f := a.fileSpace()
	t.Cleanup(f.close)
	f.nextColumn = 1
	col := &fileColumn{id: 1, weight: 1}
	f.columns = []*fileColumn{col}
	f.fileColumn = col
	term, wire := reviewNativeTerminal(t)
	s := &sessionView{standalone: true, data: &workspace.Session{ID: "remote-file-drop", Name: "Remote drop", Dir: f.root, Project: f.root}, term: term, running: true, generation: 1, attention: 1}
	f.terminals = append(f.terminals, s)
	a.terminalToColumn(f, s, col)
	term.Feed([]byte("\x1b[?2004h"))
	tt.Frame()
	path := filepath.Join(t.TempDir(), "remote drop'$(ignored).txt")
	os.WriteFile(path, []byte("uploaded original\n"), 0600)
	nativeFileDrop(t, tt, "Editor column 1", path)
	settleFileDrop(a, f, pump)
	pump(func() bool { return len(a.terminalTransfers) == 0 })
	select {
	case got := <-wire.input:
		text := string(got)
		if !strings.HasPrefix(text, "\x1b[200~") || !strings.HasSuffix(text, "\x1b[201~") {
			t.Fatalf("missing paste frame or appended Enter %q", text)
		}
		text = strings.TrimSuffix(strings.TrimPrefix(text, "\x1b[200~"), "\x1b[201~")
		text = strings.TrimSuffix(text, " ")
		if strings.HasPrefix(text, "'") {
			text = strings.ReplaceAll(text[1:len(text)-1], `'\''`, "'")
		}
		if data, err := h.Conn.ReadFile(text, 1024); err != nil || string(data) != "uploaded original\n" {
			t.Fatal("remote drop bytes differ", text, err)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("remote path not pasted")
	}
	// The next upload may finish, but its old process must not receive input.
	nativeFileDrop(t, tt, "Editor column 1", path)
	a.post(func() { s.generation++ })
	settleFileDrop(a, f, pump)
	pump(func() bool { return len(a.terminalTransfers) == 0 })
	select {
	case got := <-wire.input:
		t.Fatalf("old upload reached replacement process: %q", got)
	default:
	}
	if !d.Dirty() || d.Text() != "preserve local buffer\n" || len(local.docs) != 1 || len(f.docs) != 0 || s.attention != 1 {
		t.Fatal("remote drop changed local buffers or session")
	}
}
