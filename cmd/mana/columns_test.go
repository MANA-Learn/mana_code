package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
)

func TestSplitEditorsShareTextButSaveOnlyTheFocusedFile(t *testing.T) {
	a, f, first, tt, pump := keyEditor(t)
	first.SetText("left dirty\n")
	tt.Key(ui.Cmd, ui.KeyBackslash)
	pump(func() bool { return len(f.columns) == 2 })
	left, right := f.columns[0], f.columns[1]
	copy := right.active
	if len(f.docs) != 1 || copy == first || !copy.SameBuffer(first) || copy.Primary() != first {
		t.Fatal("split duplicated backing file")
	}
	tt.Frame()
	if box, ok := tt.Find("Editor column 1"); !ok || box.W < 100 || box.H < 100 {
		t.Fatal("left column has no layout", box)
	}
	if box, ok := tt.Find("Editor column 2"); !ok || box.W < 100 || box.H < 100 {
		t.Fatal("right column has no layout", box)
	}
	box, _ := tt.Find("Editor column 1")
	grip, ok := tt.Find("Resize editor columns")
	if !ok {
		t.Fatal("column resize handle missing")
	}
	tt.Press(grip.X+2, grip.Y+grip.H/2)
	tt.Move(grip.X+72, grip.Y+grip.H/2)
	tt.Release(grip.X+72, grip.Y+grip.H/2)
	if resized, _ := tt.Find("Editor column 1"); resized.W <= box.W {
		t.Fatal("column splitter did not resize", box, resized)
	}
	other := filepath.Join(f.root, "other.txt")
	if e := os.WriteFile(other, []byte("other disk\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, other)
	pump(func() bool { return f.active != nil && f.active.Path() == other })
	second := f.active
	if left.active != first || right.active != second || len(right.tabs) != 2 {
		t.Fatal("open did not target active column")
	}
	second.SetText("right saved\n")
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyS)
	pump(func() bool { return !second.Dirty() && !second.Saving })
	if data, _ := os.ReadFile(first.Path()); string(data) != "disk\n" || !first.Dirty() {
		t.Fatal("save shortcut wrote background column", string(data))
	}
	if data, _ := os.ReadFile(other); string(data) != "right saved\n" {
		t.Fatal("focused column was not saved", string(data))
	}
	if root := os.Getenv("MANA_TEST_SCREENSHOTS"); root != "" {
		if e := os.MkdirAll(root, 0700); e != nil {
			t.Fatal(e)
		}
		out, e := os.Create(filepath.Join(root, "prototype-0.27-editor-columns.png"))
		if e != nil {
			t.Fatal(e)
		}
		if e = png.Encode(out, tt.Image()); e != nil {
			t.Fatal(e)
		}
		out.Close()
	}
	// Closing the primary view leaves its dirty shared buffer in the other tab.
	a.closeFile(f, first)
	tt.Frame()
	if len(f.columns) != 1 || f.pendingClose != nil || !first.ViewClosed() || copy.ViewClosed() || !copy.Dirty() {
		t.Fatal("closing primary lost shared dirty text")
	}
	if !a.dirtyRoot(f.root) || a.sourceIndexAllowed(f) {
		t.Fatal("closing primary bypassed dirty-buffer Git protection")
	}
	shown := a.showDocument(f, first)
	if shown != copy || shown.Text() != "left dirty\n" {
		t.Fatal("canonical buffer did not reopen existing view")
	}
	a.closeFile(f, copy)
	tt.Frame()
	if f.pendingClose != copy {
		t.Fatal("last dirty view closed without confirmation")
	}
	if e := tt.Click("Cancel"); e != nil {
		t.Fatal(e)
	}
	if copy.ViewClosed() || f.pendingClose != nil {
		t.Fatal("cancel lost dirty view")
	}
	a.closeFile(f, copy)
	tt.Frame()
	if e := tt.Click("Discard buffer"); e != nil {
		t.Fatal(e)
	}
	if len(f.docs) != 1 || f.docs[0] != second || f.active != second || !copy.ViewClosed() {
		t.Fatal("discard did not preserve other file")
	}
}

func TestMoveTextTabToExistingColumnKeepsDestinationViewAndHistory(t *testing.T) {
	a, f, first, tt, _ := keyEditor(t)
	first.SetText("unsaved shared\n")
	a.splitFileRight()
	tt.Frame()
	to := f.columns[0]
	copy := f.active
	a.moveFileTab(-1)
	tt.Frame()
	if len(f.columns) != 1 || f.currentColumn() != to || f.active != first || !copy.ViewClosed() || !first.Dirty() || len(f.docs) != 1 {
		t.Fatal("moving duplicate tab lost destination buffer")
	}
	if !first.Undo() || first.Text() != "disk\n" {
		t.Fatal("moving tab lost undo")
	}
}

func TestMacroStopsWhenUserChangesColumnButAllowsItsOwnSplit(t *testing.T) {
	a, f, first, tt, pump := keyEditor(t)
	a.splitFileRight()
	tt.Frame()
	path := filepath.Join(f.root, "macro-open.txt")
	if e := os.WriteFile(path, []byte("unchanged\n"), 0600); e != nil {
		t.Fatal(e)
	}
	startMacro(t, a, `[{"command":"vscode.open","args":"macro-open.txt"},{"command":"type","args":{"text":"wrong"}},"file.save"]`, placeEditor)
	tt.Frame()
	a.focusFileColumn(-1)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil && len(f.opening) == 0 })
	if first.Text() != "disk\n" || first.Dirty() {
		t.Fatal("macro typed into newly focused column")
	}
	if data, _ := os.ReadFile(path); string(data) != "unchanged\n" {
		t.Fatal("canceled macro saved its opened file")
	}
	startMacro(t, a, `["view.splitRight",{"command":"type","args":{"text":"macro\n"}},"file.save"]`, placeEditor)
	tt.Frame()
	pump(func() bool { return a.keys.chain == nil && !a.anySaving() })
	if len(f.columns) != 3 || first.Text() != "macro\ndisk\n" || first.Dirty() {
		t.Fatal("macro did not follow its own split", a.status, first.Text())
	}
}

func TestSplitAsyncOpenStaysInOriginalColumnAfterFocusChanges(t *testing.T) {
	a, f, first, tt, pump := keyEditor(t)
	a.splitFileRight()
	tt.Frame()
	left, right := f.columns[0], f.columns[1]
	path := filepath.Join(f.root, "background.txt")
	if e := os.WriteFile(path, []byte("background\n"), 0600); e != nil {
		t.Fatal(e)
	}
	a.openFile(f, path)
	a.focusFileColumn(-1)
	pump(func() bool { return len(f.opening) == 0 })
	if left.active != first || right.active.Path() != path || f.currentColumn() != left || f.active != first {
		t.Fatal("async open followed the new focus")
	}
}
