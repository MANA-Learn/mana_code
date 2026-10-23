// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Extends fixed app_test.go TestStatusBarDropsTheLeastNeededFirst through
// MANA's real UI harness and guarded save pipeline.
package main

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/workspace"
)

func TestWorkspaceStatusFormattingMenusAndLineEndingAutoSave(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	original := "package main\n\t// private 中文 😀\n"
	d.SetText(original)
	tt.SetSize(1280, 720)
	tt.Frame()
	if err := tt.Click("Indentation"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("Convert Indentation to Spaces"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return d.Text() != original })
	if d.Text() != "package main\n    // private 中文 😀\n" {
		t.Fatal("conversion did not use upstream operation", d.Text())
	}
	d.Undo()
	tt.Frame()
	if d.Text() != original {
		t.Fatal("format conversion lost private original")
	}
	if err := tt.Click("Go to Line"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return a.quickOpen })
	if a.quickQuery != ":" {
		t.Fatal("position did not open line picker", a.quickQuery)
	}
	a.closeQuick()
	tt.Frame()
	a.saveFile(f, d)
	pump(func() bool { return !d.Saving && !d.Dirty() })
	// Establish the autosave's current text version before changing only EOL.
	a.settings.AutoSave = true
	a.autoSaveTick()
	version := d.Version()
	if err := tt.Click("Line Endings"); err != nil {
		t.Fatal(err)
	}
	if err := tt.ChooseMenuItem("CRLF"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return d.UsesCRLF() })
	if d.Version() != version || !d.Dirty() {
		t.Fatal("EOL choice must dirty bytes without editing normalized text")
	}
	a.autoSaveTick()
	pump(func() bool { return !d.Dirty() && !d.Saving })
	saved, err := os.ReadFile(d.Path())
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(saved, []byte("package main\r\n\t// private 中文 😀\r\n")) {
		t.Fatal("EOL-only autosave did not serialize CRLF", string(saved))
	}
	// A first observation must also notice an EOL-only dirty buffer.
	f.autoSave = nil
	d.SetLineEndings(false)
	a.autoSaveTick()
	pump(func() bool { return !d.Dirty() && !d.Saving })
	saved, err = os.ReadFile(d.Path())
	if err != nil || !bytes.Equal(saved, []byte(original)) {
		t.Fatal("first autosave observation lost EOL-only change", err, string(saved))
	}
}

func TestWorkspaceStatusBranchFollowsExternalCheckoutWithoutOpeningSCM(t *testing.T) {
	root := t.TempDir()
	r, _, _ := scmFixture(t, root)
	a, f, tt, pump := commitHarness(t, root)
	metadataFrames(t, a)
	a.scmVisible = false
	a.openFile(f, filepath.Join(root, "code.txt"))
	pump(func() bool { return f.active != nil && f.gitMetadata != nil && f.gitMetadata.status != nil })
	d := f.active
	d.SetText("private branch buffer 中文 😀\n")
	branch := "footer-external-checkout"
	if _, err := workspace.Git(root, "checkout", "-b", branch); err != nil {
		t.Fatal(err)
	}
	indexPath := filepath.Join(r.Dir, "index")
	before, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatal(err)
	}
	f.gitMetadata.next = time.Time{}
	tt.Frame()
	pump(func() bool { b, _ := a.statusBranch(f); return b == branch })
	tt.Frame()
	if a.scmVisible || !tt.HasText("⑂ "+branch) {
		t.Fatal("footer branch requires opening SCM", tt.Texts())
	}
	if !d.Dirty() || d.Text() != "private branch buffer 中文 😀\n" {
		t.Fatal("metadata observation changed private buffer")
	}
	after, err := os.ReadFile(indexPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("footer status read changed index", err)
	}
}

func TestWorkspaceStatusDropsOptionalPartsAndKeepsCaret(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	a.settings.AutoSave = false
	a.status = "Ready"
	d.SetText("package main\n\n// private\n")
	d.GoTo(1, 1)
	branch := "feature/responsive-title-bar-polish"
	f.gitMetadata = &gitMetadataState{root: f.root, next: time.Now().Add(time.Hour), status: &git.Status{Branch: branch}}
	parts := []string{"UTF-8", "Reveal project folder", statusLineCount(d.StatusDetails().Lines), "Line Endings", "Indentation", d.StatusDetails().Language, "⑂ " + branch, "LOCAL · " + runtime.GOOS}
	gone := 0
	for width := 1200; width >= 300; width -= 20 {
		tt.SetSize(width, 400)
		tt.Frame()
		tt.Frame()
		for i, label := range parts {
			box, shown := tt.Find(label)
			if !shown {
				gone = max(gone, i+1)
			} else if i < gone || box.X < 0 || box.X+box.W > float32(width) {
				t.Fatalf("at %d optional part %q returned or overflowed: %+v", width, label, box)
			}
		}
		box, shown := tt.Find(d.StatusDetails().Position)
		if !shown || box.X < 0 || box.X+box.W > float32(width) {
			t.Fatalf("at %d caret position not visible: %+v", width, box)
		}
		if width == 1200 && gone != 0 {
			t.Fatal("wide footer omitted metadata", parts[:gone])
		}
		if out := os.Getenv("MANA_STATUS_SHOTS"); out != "" && (width == 1200 || width == 640 || width == 300) {
			if err := os.MkdirAll(out, 0700); err != nil {
				t.Fatal(err)
			}
			file, err := os.Create(filepath.Join(out, fmt.Sprintf("status-%d.png", width)))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, tt.Image())
			closeErr := file.Close()
			if err != nil || closeErr != nil {
				t.Fatal(err, closeErr)
			}
		}
	}
}

func TestWorkspaceStatusRejectsQueuedFormattingAfterContextChanges(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	d.SetText("private context\n")
	a.statusDocumentAction(f, d, func() { d.SetLineEndings(true) })
	a.settingsOpen = true
	tt.Frame()
	if d.UsesCRLF() || d.Text() != "private context\n" {
		t.Fatal("queued formatting mutated a hidden document")
	}
	a.settingsOpen = false
	// Changing the selected document also invalidates the captured footer.
	a.statusDocumentAction(f, d, func() { d.SetLineEndings(true) })
	f.active = nil
	tt.Frame()
	if d.UsesCRLF() {
		t.Fatal("queued formatting ignored active document identity")
	}
	f.active = d
}

func TestWorkspaceStatusNestedBranchDoesNotOfferParentMutation(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	sub := filepath.Join(root, "nested")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	scmFixture(t, sub)
	if _, err := workspace.Git(sub, "checkout", "-b", "nested-footer"); err != nil {
		t.Fatal(err)
	}
	a, f, tt, pump := commitHarness(t, root)
	metadataFrames(t, a)
	a.scmVisible = false
	a.openFile(f, filepath.Join(sub, "code.txt"))
	pump(func() bool {
		return f.active != nil && f.gitMetadata != nil && f.gitMetadata.repo != nil && f.gitMetadata.repo.Root == sub && f.gitMetadata.status != nil
	})
	tt.Frame()
	if err := tt.Click("Branch nested-footer"); err != nil {
		t.Fatal(err)
	}
	menu := tt.Menu()
	if !slices.Contains(menu, "Open Repository Folder…") {
		t.Fatal("nested repository has no scoped navigation", menu)
	}
	for _, label := range []string{"Switch Branch…", "Fetch", "Pull", "Push"} {
		if slices.Contains(menu, label) {
			t.Fatal("nested branch offered an action targeting the parent", menu)
		}
	}
}

func TestWorkspaceStatusReadOnlyBusyDocumentStillNavigates(t *testing.T) {
	a, _, d, tt, pump := keyEditor(t)
	d.SetReadOnly(true)
	a.busy = true
	tt.Frame()
	if err := tt.Click("Go to Line"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return a.quickOpen })
	if a.quickQuery != ":" {
		t.Fatal("read-only review lost line navigation", a.quickQuery)
	}
}

func TestWorkspaceStatusImageMetadataAndFitKeepPrivateText(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private image peer 中文 😀\n")
	path := filepath.Join(f.root, "status-art.png")
	writeImageFixture(t, path, 400, 300)
	a.openFile(f, path)
	pump(func() bool { return f.activeImage != nil && f.activeImage.image != nil && !f.activeImage.loading })
	v := f.activeImage
	for _, width := range []int{1200, 640, 300} {
		tt.SetSize(width, 520)
		tt.Frame()
		tt.Frame()
		bar, ok := tt.Find("Status bar")
		if !ok {
			t.Fatal("missing footer")
		}
		for _, label := range []string{"Image dimensions", "Fit image to view"} {
			r, found := tt.Find(label)
			if !found || r.X < bar.X || r.X+r.W > bar.X+bar.W || r.Y < bar.Y {
				t.Fatal("image metadata clipped", width, label, r, bar)
			}
		}
	}
	tt.SetSize(1200, 720)
	for range 4 {
		v.view.Zoom(1)
	}
	tt.Frame()
	if err := tt.Click("Fit image to view"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return v.view.Percent() == "100%" })
	if d.Text() != "private image peer 中文 😀\n" || !d.Dirty() {
		t.Fatal("image footer modified private text")
	}
}

func TestWorkspaceStatusTerminalReadsActualVTMetadata(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("private terminal peer\n")
	term, wire := reviewNativeTerminal(t)
	s := a.shellPlaceholder(f)
	s.term, s.running = term, true
	a.terminalToColumn(f, s, f.currentColumn())
	tt.Frame()
	go func() { _, _ = wire.writer.Write([]byte("\x1b]7;file:///tmp/mana-status-cwd\x07")) }()
	pump(func() bool { return strings.Contains(term.Dir(), "mana-status-cwd") })
	tt.Frame()
	for _, label := range []string{"Terminal current directory", "Terminal cell dimensions"} {
		box, ok := tt.Find(label)
		bar, _ := tt.Find("Status bar")
		if !ok || box.Y < bar.Y || box.X+box.W > bar.X+bar.W {
			t.Fatal("real VT status absent from footer", label, box, bar)
		}
	}
	a.scmVisible = true
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Terminal cell dimensions"); ok {
		t.Fatal("hidden terminal metadata leaked into dedicated Changes view")
	}
	f.sourceControl().editor = true
	tt.Frame()
	tt.Frame()
	if _, ok := tt.Find("Terminal cell dimensions"); !ok {
		t.Fatal("SCM sidebar hid the visible terminal's metadata")
	}
	a.scmVisible = false
	a.activateMixedTab(f, f.currentColumn(), columnTab{doc: d})
	tt.Frame()
	if _, ok := tt.Find("Terminal cell dimensions"); ok {
		t.Fatal("terminal metadata leaked into text tab")
	}
	if d.Text() != "private terminal peer\n" || !d.Dirty() {
		t.Fatal("terminal status lost private buffer")
	}
}

func TestWorkspaceStatusActivityControlsWrapAndCancelIndependently(t *testing.T) {
	a, f, d, tt, _ := keyEditor(t)
	d.SetText("private activity peer\n")
	a.keys.chain = &commandMacro{root: f.root, column: f.currentColumn(), where: placeEditor, failures: a.failures, done: 3, ready: false}
	p := remote.NewProgress()
	t.Cleanup(p.Cancel)
	a.terminalTransfers = []*terminalTransfer{{progress: p, label: strings.Repeat("long-upload-中文-", 40)}}
	for _, width := range []int{1200, 640, 300} {
		tt.SetSize(width, 520)
		tt.Frame()
		tt.Frame()
		activity, ok := tt.Find("Status activity")
		if !ok {
			t.Fatal("activity controls missing")
		}
		for _, label := range []string{"Cancel command macro", "Cancel terminal transfer"} {
			r, found := tt.Find(label)
			if !found || r.X < 0 || r.X+r.W > float32(width) || r.Y < activity.Y || r.Y+r.H > activity.Y+activity.H {
				t.Fatal("cancel control outside wrapping row", width, label, r, activity)
			}
		}
		pos, ok := tt.Find(d.StatusDetails().Position)
		if !ok || pos.Y < activity.Y+activity.H || pos.X+pos.W > float32(width) {
			t.Fatal("activity displaced caret status", width, pos, activity)
		}
		if out := os.Getenv("MANA_STATUS_SHOTS"); out != "" && width == 300 {
			if err := os.MkdirAll(out, 0700); err != nil {
				t.Fatal(err)
			}
			file, err := os.Create(filepath.Join(out, "activity-300.png"))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(file, tt.Image())
			closeErr := file.Close()
			if err != nil || closeErr != nil {
				t.Fatal(err, closeErr)
			}
		}
	}
	if err := tt.Click("Cancel terminal transfer"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !p.Canceled() || a.keys.chain == nil {
		t.Fatal("transfer cancel affected macro")
	}
	if err := tt.Click("Cancel command macro"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.keys.chain != nil || !p.Canceled() {
		t.Fatal("macro cancel affected transfer")
	}
	a.terminalTransfers = nil
	tt.Frame()
	if _, ok := tt.Find("Status activity"); ok {
		t.Fatal("finished activity retained extra row")
	}
	if d.Text() != "private activity peer\n" || !d.Dirty() {
		t.Fatal("activity controls changed private buffer")
	}
}

func TestWorkspaceStatusFitsInsideNativeProjectRailContent(t *testing.T) {
	_, _, owners, tt, pump := railFixtureShape(t, 2, func(int) string { root := t.TempDir(); scmFixture(t, root); return root }, 1280, 720)
	a := owners[0]
	d := railDocument(t, a, pump)
	d.SetText("private rail footer\n")
	a.vimEnabled, a.settings.Vim = true, true
	for _, width := range []int{1280, 640, 300} {
		tt.SetSize(width, 520)
		for range 4 {
			tt.Frame()
		}
		bar, ok := tt.Find("Status bar")
		if !ok {
			t.Fatal("native frame footer missing")
		}
		for _, label := range []string{d.StatusDetails().Position, d.VimLabel()} {
			r, found := tt.Find(label)
			if label == "" || !found || r.X < bar.X || r.X+r.W > bar.X+bar.W {
				t.Fatal("native project rail stole footer command space", width, label, r, bar)
			}
		}
	}
	if d.Text() != "private rail footer\n" || !d.Dirty() {
		t.Fatal("native footer layout changed private buffer")
	}
}
