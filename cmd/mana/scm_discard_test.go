package main

import (
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSCMFileRevertConfirmCancelUndoAndLaterEditControls(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	g := f.sourceControl()
	click := func(label string) {
		t.Helper()
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	read := func() string {
		t.Helper()
		data, e := os.ReadFile(filepath.Join(root, "code.txt"))
		if e != nil {
			t.Fatal(e)
		}
		return string(data)
	}
	click("Changes: code.txt")
	pump(func() bool {
		return scmDisplayed(a, f).review != nil && !scmDisplayed(a, f).reviewRunning && scmDisplayed(a, f).review.reviewModel != nil
	})
	click("Revert SCM file")
	pump(func() bool { return !a.busy && g.discardPreview != nil })
	if read() != "disk\n" {
		t.Fatal("preview wrote file")
	}
	if out := os.Getenv("MANA_DISCARD_SHOT"); out != "" {
		file, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(file, tt.Image())
		closeErr := file.Close()
		if e != nil || closeErr != nil {
			t.Fatal(e, closeErr)
		}
	}
	click("Cancel SCM file revert")
	if g.discardPreview != nil || read() != "disk\n" {
		t.Fatal("cancel did not preserve file")
	}
	click("Revert SCM file")
	pump(func() bool { return !a.busy && g.discardPreview != nil })
	click("Confirm SCM file revert")
	pump(func() bool { return !a.busy && !g.running && g.hasDiscardUndo })
	if read() != "index\n" {
		t.Fatal("revert did not retain staged version")
	}
	click("Undo SCM file revert")
	pump(func() bool { return !a.busy && !g.running })
	if read() != "disk\n" {
		t.Fatal("undo lost original file")
	}
	// The inverse record supports redo; later user bytes still refuse undo.
	click("Undo SCM file revert")
	pump(func() bool { return !a.busy && !g.running })
	if read() != "index\n" {
		t.Fatal("redo failed")
	}
	if e := os.WriteFile(filepath.Join(root, "code.txt"), []byte("later edit\n"), 0644); e != nil {
		t.Fatal(e)
	}
	click("Undo SCM file revert")
	pump(func() bool { return !a.busy })
	if read() != "later edit\n" || !strings.Contains(a.status, "file changed") {
		t.Fatal("later user edit was not protected", a.status)
	}
}
