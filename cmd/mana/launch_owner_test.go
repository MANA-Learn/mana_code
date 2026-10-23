package main

import (
	"mana/internal/instance"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestLaunchQueueWaitsAndPreservesOriginalDirtyWorkspace(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private original launch buffer\n")
	first, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	second, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	a.busy = true
	a.acceptLaunchRequest(instance.Request{Paths: []string{first, second}})
	tt.Frame()
	if len(a.launchFolders) != 2 || a.project != f.root {
		t.Fatal("busy launch was lost or applied early")
	}
	a.busy = false
	pump(func() bool { return !a.busy && len(a.launchFolders) == 0 && a.project == second })
	if !slices.Contains(a.projects, first) || !slices.Contains(a.projects, second) || !d.Dirty() || d.Text() != "private original launch buffer\n" || f.closed {
		t.Fatal("launch changed original workspace")
	}
}

func TestLaunchFilesRouteToOwnersAndGotoPreservesDirtyBuffers(t *testing.T) {
	a, source, original, _, pump := keyEditor(t)
	a.settings.AutoSave = false
	a.addProject(source.root)
	original.SetText("private original\n")
	root := t.TempDir()
	first, second := filepath.Join(root, "one.txt"), filepath.Join(root, "two.txt")
	os.WriteFile(first, []byte("one\n"), 0600)
	os.WriteFile(second, []byte("abc\n猫😀xyz\n"), 0600)
	a.acceptLaunchRequest(instance.Request{Paths: []string{first, second}, Position: &instance.Position{Path: second, Line: 2, Column: 3}})
	pump(func() bool {
		f := a.files[looseWorkspaceID]
		return !a.busy && len(a.launchFolders) == 0 && f != nil && f.fileBatch == nil && len(f.docs) == 2
	})
	f := a.fileSpace()
	if !f.loose || a.project != "" || f.active.Path() != second || string([]rune(f.active.Text())[f.active.ViewState().Sel[1]]) != "x" {
		t.Fatal("file launch owner or Unicode position incorrect", a.status)
	}
	if !original.Dirty() || original.Text() != "private original\n" || source.closed {
		t.Fatal("external launch changed original buffer")
	}
	a.acceptLaunchRequest(instance.Request{Paths: []string{original.Path()}, Position: &instance.Position{Path: original.Path(), Line: 1, Column: 2}})
	pump(func() bool {
		return !a.busy && len(a.launchFolders) == 0 && source.fileBatch == nil && a.fileSpace() == source
	})
	if source.active != original || !original.Dirty() || original.Text() != "private original\n" || original.ViewState().Sel[1] != 1 {
		t.Fatal("owned file launch reloaded dirty buffer")
	}
}

func TestLaunchExistingLooseBufferWinsOverProjectAndMissingDisk(t *testing.T) {
	a, source, _, _, pump := keyEditor(t)
	a.addProject(source.root)
	path := filepath.Join(source.root, "loose-owned.txt")
	os.WriteFile(path, []byte("disk\n"), 0600)
	a.openLooseFiles()
	f := a.fileSpace()
	a.openFileRoot(f, path, filepath.Dir(path))
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("private loose owner\n")
	os.Remove(path)
	a.showProject(source.root)
	a.acceptLaunchRequest(instance.Request{Paths: []string{path}, Position: &instance.Position{Path: path, Line: 1, Column: 3}})
	pump(func() bool { return len(a.launchFolders) == 0 && a.fileSpace() == f && f.fileBatch == nil })
	if f.active != d || !d.Dirty() || d.Text() != "private loose owner\n" || d.ViewState().Sel[1] != 2 {
		t.Fatal("existing loose buffer was replaced or lost")
	}
}

func TestLaunchRestoresLooseLayoutBeforeAppendingNewFile(t *testing.T) {
	a, source, _, _, pump := keyEditor(t)
	a.addProject(source.root)
	root := t.TempDir()
	first, next := filepath.Join(root, "saved.txt"), filepath.Join(root, "next.txt")
	os.WriteFile(first, []byte("saved\n"), 0600)
	os.WriteFile(next, []byte("next\n"), 0600)
	a.openLooseFiles()
	f := a.fileSpace()
	a.openFileRoot(f, first, root)
	pump(func() bool { return f.active != nil })
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	f.close()
	delete(a.files, looseWorkspaceID)
	a.showProject(source.root)
	a.acceptLaunchRequest(instance.Request{Paths: []string{next}})
	pump(func() bool {
		r := a.files[looseWorkspaceID]
		return !a.busy && len(a.launchFolders) == 0 && r != nil && r.fileBatch == nil && len(r.docs) == 2
	})
	r := a.fileSpace()
	t.Cleanup(r.close)
	found := false
	for _, d := range r.docs {
		if d.Path() == first {
			found = true
		}
	}
	if !r.loose || r.active.Path() != next || !found {
		t.Fatal("new launch replaced restored tabs")
	}
}
