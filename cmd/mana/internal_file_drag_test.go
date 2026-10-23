// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi filedrop_test.go TestDraggingFilesFromTheSidebar and search
// match selection to MANA's guarded asynchronous local/SSH workspaces.
package main

import (
	"crypto/sha256"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mana/internal/mayoi/remote"
	"mana/internal/sshtest"
	"mana/internal/workspace"
)

func TestWorkspaceFileDragTreeSharesBuffersAndTargetsColumns(t *testing.T) {
	_, f, d, tt, pump := keyEditor(t)
	d.SetText("private original\n")
	path := filepath.Join(f.root, "drag.txt")
	os.WriteFile(path, []byte("drag contents\n"), 0600)
	f.tree.Refresh()
	f.tree.Load(f.root)
	pump(func() bool { _, ok := tt.Find("Drag file drag.txt"); return ok })
	dragTerminalTestElement(t, tt, "Drag file drag.txt", "Drop tab in new right column")
	pump(func() bool { return f.fileBatch == nil && len(f.columns) == 2 })
	opened := f.active
	if opened.Path() != path || !d.Dirty() || d.Text() != "private original\n" {
		t.Fatal("tree drop lost source")
	}
	opened.SetText("shared private drag\n")
	tt.Frame()
	dragTerminalTestElement(t, tt, "Drag file drag.txt", "▸ ● code.txt")
	pump(func() bool { return f.fileBatch == nil && len(f.columns[0].tabs) == 2 })
	copy := f.columns[0].active
	if copy == opened || !copy.SameBuffer(opened) || copy.Text() != "shared private drag\n" {
		t.Fatal("tree drop did not reuse shared dirty buffer")
	}
	if f.columns[0].orderedTabs()[0].doc != copy {
		t.Fatal("tree drop missed tab insertion position")
	}
}

func TestWorkspaceFileDragSearchSelectsUnicodeAndRejectsStaleHit(t *testing.T) {
	a, f, _, tt, pump := keyEditor(t)
	path := filepath.Join(f.root, "unicode.txt")
	text := "前言 😀\n第二行 针 结尾\n"
	os.WriteFile(path, []byte(text), 0600)
	a.openSearch()
	f.search.options.Query = "针"
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running && f.search.result.Count == 1 })
	tt.Frame()
	dragTerminalTestElement(t, tt, "Drag search match unicode.txt:2:5", "Drop tab in new right column")
	pump(func() bool { return f.fileBatch == nil && len(f.columns) == 2 && f.active.Path() == path })
	d := f.active
	sel := d.ViewState().Sel
	if string([]rune(d.Text())[sel[0]:sel[1]]) != "针" {
		t.Fatal("search drag selected wrong rune range", sel)
	}
	snapshot := fileDrag{workspace: f, path: path, selection: &searchDropSelection{sha256.Sum256([]byte(text)), len("前言 😀\n第二行 "), len("前言 😀\n第二行 针"), "针"}}
	d.SetText("new private contents\n")
	before := d.ViewState().Sel
	a.dropWorkspaceFile(f, snapshot, f.currentColumn(), 0, 0, false)
	settleFileDrop(a, f, pump)
	if d.Text() != "new private contents\n" || d.ViewState().Sel != before {
		t.Fatal("stale hit changed buffer or selection")
	}
}

func TestWorkspaceFileDragRejectsOtherWorkspaceAndOutsidePaths(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	other := &fileWorkspace{root: f.root}
	outside := filepath.Join(t.TempDir(), "outside.txt")
	os.WriteFile(outside, []byte("outside\n"), 0600)
	for _, it := range []fileDrag{{workspace: other, path: d.Path()}, {workspace: f, path: outside}, {workspace: f, path: filepath.Join(f.root, ".git", "config")}} {
		a.dropWorkspaceFile(f, it, f.currentColumn(), 0, 1, false)
		settleFileDrop(a, f, pump)
		if len(f.docs) != 1 || len(f.columns) != 1 {
			t.Fatal("foreign drag changed workspace")
		}
	}
}

func TestWorkspaceFileDragSSHOpensAndPastesExistingHostPath(t *testing.T) {
	if os.Getenv("MANA_TEST_GHOSTTY") == "" {
		t.Skip("native VT required")
	}
	h := sshtest.Start(t)
	_, raw, _ := remote.Split(h.Dir)
	if _, err := h.Conn.WriteFile(raw+"/host.txt", []byte("host contents\n")); err != nil {
		t.Fatal(err)
	}
	a, local, d, tt, pump := keyEditor(t)
	d.SetText("keep local\n")
	a.activateFolder(h.Dir, true)
	f := a.fileSpace()
	t.Cleanup(f.close)
	f.tree.Load(f.root)
	pump(func() bool { _, ok := tt.Find("Drag file host.txt"); return ok })
	path := remote.Path(h.Conn.Host, raw+"/host.txt")
	a.dropWorkspaceFile(f, fileDrag{workspace: f, path: path}, nil, 0, 0, false)
	pump(func() bool { return f.fileBatch == nil && f.active != nil })
	if f.active.Path() != path || f.active.Text() != "host contents\n" {
		t.Fatal("remote scoped open failed", a.status)
	}
	term, wire := reviewNativeTerminal(t)
	s := &sessionView{standalone: true, data: &workspace.Session{ID: "host-drag", Name: "Host drag", Dir: f.root, Project: f.root}, term: term, running: true, generation: 2}
	f.terminals = append(f.terminals, s)
	a.terminalToColumn(f, s, f.currentColumn())
	term.Feed([]byte("\x1b[?2004h"))
	tt.Frame()
	dragTerminalTestElement(t, tt, "Drag file host.txt", "Terminal")
	settleFileDrop(a, f, pump)
	select {
	case got := <-wire.input:
		want := "\x1b[200~" + quoteTerminalPaths([]string{raw + "/host.txt"}) + "\x1b[201~"
		if string(got) != want {
			t.Fatalf("wrong remote host path %q", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("remote internal drag not pasted")
	}
	if len(a.terminalTransfers) != 0 || !d.Dirty() || len(local.docs) != 1 {
		t.Fatal("same-host path was uploaded or local state changed")
	}
	a.terminalToPanel(f, s)
	tt.Frame()
	dragTerminalTestElement(t, tt, "Drag file host.txt", "Terminal")
	settleFileDrop(a, f, pump)
	select {
	case got := <-wire.input:
		if string(got) != "\x1b[200~"+quoteTerminalPaths([]string{raw + "/host.txt"})+"\x1b[201~" {
			t.Fatal("panel received different host path")
		}
	case <-time.After(3 * time.Second):
		t.Fatal("panel did not receive host path")
	}
	dragTerminalTestElement(t, tt, "Drag file host.txt", "Terminal")
	s.generation++
	settleFileDrop(a, f, pump)
	select {
	case got := <-wire.input:
		t.Fatalf("old internal drop reached replacement process: %q", got)
	default:
	}
}
