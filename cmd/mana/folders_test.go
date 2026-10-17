package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestPlainFoldersRecentPersistenceAndDirtyBufferIsolation(t *testing.T) {
	first := t.TempDir()
	second := t.TempDir()
	// macOS's temporary folder commonly traverses /var -> /private/var.
	// The application deliberately stores the canonical directory spelling.
	var err error
	if first, err = filepath.EvalSymlinks(first); err != nil {
		t.Fatal(err)
	}
	if second, err = filepath.EvalSymlinks(second); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(first, "notes.txt")
	os.WriteFile(path, []byte("saved\n"), 0600)
	config := filepath.Join(t.TempDir(), "settings.json")
	q := make(chan func(), 2048)
	a := &application{settings: settings.New(config, settings.Default().Prefs), dispatch: func(fn func()) { q <- fn }}
	defer func() {
		for _, f := range a.files {
			f.close()
		}
	}()
	tt := ui.NewTester(a.view, 960, 800)
	pump := func(until func() bool) {
		t.Helper()
		timer := time.NewTimer(8 * time.Second)
		defer timer.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-timer.C:
				t.Fatal("folder operation timed out", a.status)
			}
		}
		tt.Frame()
	}
	a.openFolderPath(first)
	pump(func() bool { return !a.busy })
	if a.project != first || a.sessionFolderAvailable() {
		t.Fatal("plain folder rejected or advertised isolated sessions", a.status)
	}
	f := a.fileSpace()
	a.openFile(f, path)
	pump(func() bool { return f.active != nil })
	f.active.SetText("unsaved\n")
	d := f.active
	a.openFolderPath(second)
	pump(func() bool { return !a.busy })
	if !d.Dirty() || d.Text() != "unsaved\n" {
		t.Fatal("folder switch lost dirty document")
	}
	a.openRecentPicker()
	tt.Frame()
	tt.Type(filepath.Base(first))
	tt.Key(0, ui.KeyEnter)
	tt.Frame()
	pump(func() bool { return !a.busy })
	if a.project != first || a.fileSpace().active != d || !d.Dirty() {
		t.Fatal("recent folder did not restore existing workspace")
	}
	loaded := settings.Load(config)
	if len(loaded.Recent) != 2 || loaded.Recent[0] != first {
		t.Fatal("recent folder order not persisted", loaded.Recent)
	}
	// State-only persistence must leave malformed preferences untouched.
	bad := []byte(`{"fontSize":`)
	os.WriteFile(config, bad, 0600)
	a.activateFolder(second, false)
	if data, _ := os.ReadFile(config); string(data) != string(bad) {
		t.Fatal("opening folder replaced invalid settings")
	}
	a.clearRecent()
	if len(settings.Load(config).Recent) != 0 {
		t.Fatal("clear recent did not persist")
	}
	if len(a.projects) != 2 || !d.Dirty() {
		t.Fatal("clear recent closed workspaces or discarded edits")
	}
	os.MkdirAll(filepath.Join(first, ".git"), 0700)
	if _, _, e := resolveFolder(filepath.Join(first, ".git")); e == nil {
		t.Fatal("Git metadata opened as editable workspace")
	}
	if _, _, e := resolveFolder(path); e == nil {
		t.Fatal("file accepted as folder")
	}
	for _, args := range [][]string{{"init"}, {"config", "user.name", "Folder test"}, {"config", "user.email", "folder@mana.local"}, {"add", "."}, {"commit", "-m", "base"}} {
		if _, e := workspace.Git(first, args...); e != nil {
			t.Fatal(e)
		}
	}
	a.project = first
	a.refreshFolderCapability(first)
	pump(func() bool { return !a.busy })
	if !a.sessionFolderAvailable() || !d.Dirty() {
		t.Fatal("refresh did not detect new initial commit or lost buffer")
	}
}

func TestRemotePlainFolderKeepsRequestedSubdirectory(t *testing.T) {
	h := sshtest.Start(t)
	sub := filepath.Join(h.Dir, "plain-subfolder")
	if e := vfs.MkdirAll(sub); e != nil {
		t.Fatal(e)
	}
	root, sessions, e := resolveFolder(sub)
	if e != nil || root != sub || sessions {
		t.Fatal("remote plain folder", root, sessions, e)
	}
	for _, args := range [][]string{{"init"}, {"config", "user.name", "Folder test"}, {"config", "user.email", "folder@mana.local"}} {
		if _, e := workspace.Git(h.Dir, args...); e != nil {
			t.Fatal(e)
		}
	}
	if _, e := vfs.WriteFile(filepath.Join(h.Dir, "base.txt"), []byte("base\n"), 0600); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		if _, e := workspace.Git(h.Dir, args...); e != nil {
			t.Fatal(e)
		}
	}
	root, sessions, e = resolveFolder(sub)
	if e != nil || root != sub || !sessions || remote.HostOf(root) != h.Conn.Host {
		t.Fatal("remote folder expanded to repository root or lost session support", root, sessions, e)
	}
}
