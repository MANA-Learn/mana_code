package editor

import (
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsDocumentCapturesWorkspaceRootAcrossNestedAlias(t *testing.T) {
	root := t.TempDir()
	real := filepath.Join(root, "real")
	if err := os.Mkdir(real, 0700); err != nil {
		t.Fatal(err)
	}
	physical := filepath.Join(real, "file.txt")
	if err := os.WriteFile(physical, []byte("baseline\n"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	testfs.Junction(t, alias, real)
	d, err := Open(root, filepath.Join(alias, "file.txt"), func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	if !sameDiskPath(d.DiskRoot(), root) || !sameDiskPath(d.DiskPath(), physical) {
		t.Fatalf("nested alias changed workspace identity: root=%q file=%q", d.DiskRoot(), d.DiskPath())
	}
	d.SetText("saved through nested alias\n")
	r, err := d.PrepareSave()
	if err != nil {
		t.Fatal(err)
	}
	if err := WriteSave(r); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(physical)
	if err != nil || string(data) != "saved through nested alias\n" {
		t.Fatal("ordinary alias no longer saves", err)
	}
}

func TestWindowsDocumentSaveRejectsRetargetedRootWithIdenticalBytes(t *testing.T) {
	for _, beforePrepare := range []bool{false, true} {
		t.Run(map[bool]string{false: "after_prepare", true: "before_prepare"}[beforePrepare], func(t *testing.T) {
			base := t.TempDir()
			first := filepath.Join(base, "first")
			second := filepath.Join(base, "other-session")
			for _, dir := range []string{first, second} {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "file.txt"), []byte("same baseline\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			alias := filepath.Join(base, "alias")
			testfs.Junction(t, alias, first)
			d, err := Open(alias, filepath.Join(alias, "file.txt"), func() {})
			if err != nil {
				t.Fatal(err)
			}
			defer d.Close()
			d.SetText("private edit\n")
			if data, err := ReadDisk(d.Root, d.Path(), d.DiskPath()); err != nil || string(data) != "same baseline\n" {
				t.Fatal("unchanged alias must remain readable", err)
			}
			retarget := func() {
				if err := os.Remove(alias); err != nil {
					t.Fatal(err)
				}
				testfs.Junction(t, alias, second)
			}
			if beforePrepare {
				retarget()
			}
			r, err := d.PrepareSave()
			if !beforePrepare {
				retarget()
			}
			if err == nil {
				err = WriteSave(r)
			}
			if err == nil {
				t.Fatal("save followed a retargeted root into another directory")
			}
			if data, readErr := ReadDisk(d.Root, d.Path(), d.DiskPath()); readErr == nil || data != nil {
				t.Fatal("disk observer followed the retargeted alias", readErr)
			}
			for _, dir := range []string{first, second} {
				data, err := os.ReadFile(filepath.Join(dir, "file.txt"))
				if err != nil || string(data) != "same baseline\n" {
					t.Fatal("save changed a different physical scope", dir, err)
				}
			}
			if d.Text() != "private edit\n" || !d.Dirty() {
				t.Fatal("rejected save lost private buffer")
			}
		})
	}
}
