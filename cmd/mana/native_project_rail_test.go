// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi projects_test.go rail/close ownership scenarios, extended with MANA
// asynchronous saves, failed state writes and shared terminal guards.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func railFixture(t testing.TB, n int) (*windowGroup, *nativeFrame, []*application, *ui.Tester, func(func() bool)) {
	return railFixtureShape(t, n, nil, 1280, 860)
}

func railFixtureShape(t testing.TB, n int, makeRoot func(int) string, width, height int) (*windowGroup, *nativeFrame, []*application, *ui.Tester, func(func() bool)) {
	t.Helper()
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	prefs := settings.New(filepath.Join(store.Root, "settings.json"), settings.Default().Prefs)
	prefs.ProjectTabs = true
	prefs.AutoSave = false
	g := &windowGroup{}
	g.openPhysical = func(_ *application, id int) *nativeFrame { return &nativeFrame{g: g, id: id} }
	var owners []*application
	for i := 0; i < n; i++ {
		root := filepath.Join(t.TempDir(), fmt.Sprintf("Project %02d", i))
		if makeRoot != nil {
			root = makeRoot(i)
		}
		if err = os.MkdirAll(root, 0700); err != nil {
			t.Fatal(err)
		}
		if makeRoot == nil {
			if err = os.WriteFile(filepath.Join(root, "code.txt"), []byte("disk\n"), 0600); err != nil {
				t.Fatal(err)
			}
		}
		a := &application{store: store, settings: prefs, project: root, projects: []string{root}, showFiles: true, name: "New task"}
		if err = g.attach(a); err != nil {
			t.Fatal(err)
		}
		g.ensureFrameID(a)
		owners = append(owners, a)
		prefs.ProjectOrder = append(prefs.ProjectOrder, root)
	}
	f := g.newPhysicalFrame(owners[0])
	for _, a := range owners[1:] {
		f.add(a)
	}
	g.keepNativeFrames()
	tt := ui.NewTester(f.view, width, height)
	pump := func(until func() bool) {
		t.Helper()
		end := time.Now().Add(10 * time.Second)
		for {
			tt.Frame()
			if until() {
				return
			}
			if time.Now().After(end) {
				t.Fatal("rail UI timeout", f.active.status)
			}
			time.Sleep(10 * time.Millisecond)
		}
	}
	pump(func() bool { return !owners[0].busy })
	t.Cleanup(func() {
		for _, a := range slices.Clone(g.apps) {
			for _, space := range a.files {
				if !space.closed {
					space.close()
				}
			}
		}
	})
	return g, f, owners, tt, pump
}

func railDocument(t *testing.T, a *application, pump func(func() bool)) *editor.Document {
	t.Helper()
	space := a.fileSpace()
	a.openFile(space, filepath.Join(space.root, "code.txt"))
	pump(func() bool { return space.active != nil && !a.busy })
	return space.active
}

func TestNativeRailScrollMenuCopyAndDragOrder(t *testing.T) {
	_, f, owners, tt, pump := railFixture(t, 32)
	d := railDocument(t, owners[0], pump)
	d.SetText("private source\n")
	if err := tt.RightClick("Project 01"); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"Reveal in File Manager", "Copy Path", "Close Project", "Close Other Projects"} {
		if !slices.Contains(tt.Menu(), want) {
			t.Fatal("missing rail menu item", want, tt.Menu())
		}
	}
	if err := tt.ChooseMenuItem("Copy Path"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return tt.Clipboard() == owners[1].project })
	if f.active != owners[0] || d.Text() != "private source\n" {
		t.Fatal("copy path activated background owner")
	}
	last, _ := tt.Find("Project 31")
	tt.Scroll(20, 400, 0, 2500)
	tt.Frame()
	after, ok := tt.Find("Project 31")
	if !ok || after.Y >= last.Y || after.Y >= 860 {
		t.Fatal("project rail did not scroll", last, after)
	}
	tt.Scroll(20, 400, 0, -2500)
	tt.Frame()
	from, _ := tt.Find("Project 02")
	before, _ := tt.Find("Project 00")
	tt.Press(from.X+from.W/2, from.Y+from.H/2)
	tt.Move(from.X+from.W/2, from.Y+from.H/2+12)
	tt.Move(before.X+before.W/2, before.Y+before.H/2)
	tt.Release(before.X+before.W/2, before.Y+before.H/2)
	pump(func() bool { return f.tabs[0] == owners[2] })
	if !slices.Equal(owners[0].settings.ProjectOrder[:3], []string{owners[2].project, owners[0].project, owners[1].project}) || f.active != owners[0] || d.Text() != "private source\n" {
		t.Fatal("drag did not persist order or changed active document")
	}
	loaded := settings.New(owners[0].settings.Path(), owners[0].settings.Prefs)
	if err := loaded.ReadState(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(loaded.ProjectOrder, owners[0].settings.ProjectOrder) {
		t.Fatal("drag order not saved")
	}
	if !f.moveProject(owners[2], nil) || !slices.Equal(f.tabs[:2], owners[:2]) || f.tabs[len(f.tabs)-1] != owners[2] {
		t.Fatal("upstream move-to-end scenario failed")
	}
}

// Same 12-project idle-frame shape as pinned Mayoi BenchmarkRailFrame.
// This measures local headless layout; native GPU and process memory are separate.
func BenchmarkNativeRailFrame12(b *testing.B) {
	_, _, _, tt, _ := railFixtureShape(b, 12, func(int) string { return pinnedRailWorkspace(b) }, 1200, 760)
	for range 30 {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		tt.Advance(16 * time.Millisecond)
		tt.Frame()
	}
}

// Verbatim workspace data from pinned cmd/mayoi/app_test.go workspaceFixture.
func pinnedRailWorkspace(t testing.TB) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"main.go":             "package main\n\nimport \"fmt\"\n\n// main says hello.\nfunc main() {\n\tfmt.Println(\"hello, mayoi\")\n}\n",
		"README.md":           "# Mayoi\n\nA small editor.\n",
		"internal/a/a.go":     "package a\n\nconst Answer = 42\n",
		"internal/b/b.ts":     "export const greet = (name: string) => `hi ${name}`;\n",
		"web/index.html":      "<!doctype html>\n<title>Mayoi</title>\n",
		"web/style.css":       "body { color: #333; }\n",
		"node_modules/x/x.js": "module.exports = 1\n",
		"go.mod":              "module example\n\ngo 1.27\n",
	}
	for name, body := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestNativeRailCloseDirtyCancelSaveAndOtherProjects(t *testing.T) {
	_, f, owners, tt, pump := railFixture(t, 3)
	d0 := railDocument(t, owners[0], pump)
	d0.SetText("saved source\n")
	d1 := railDocument(t, owners[1], pump)
	d1.SetText("kept peer\n")
	chooseTabMenu(t, tt, "Project 00", "Close Project")
	pump(func() bool { return owners[0].scopeClose != nil })
	if err := tt.Click("Keep open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(f.tabs) != 3 || d0.ViewClosed() || owners[0].scopeClose != nil {
		t.Fatal("cancel closed a project")
	}
	chooseTabMenu(t, tt, "Project 00", "Close Project")
	pump(func() bool { return owners[0].scopeClose != nil })
	if err := tt.Click("Save and close"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return owners[0].nativeClosed })
	data, err := os.ReadFile(d0.Path())
	if err != nil || string(data) != "saved source\n" || d1.ViewClosed() || d1.Text() != "kept peer\n" || len(f.tabs) != 2 {
		t.Fatal("save-close changed another owner", err)
	}
	chooseTabMenu(t, tt, "Project 02", "Close Other Projects")
	pump(func() bool { return owners[1].scopeClose != nil })
	if err := tt.Click("Keep open"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if len(f.tabs) != 2 || owners[1].nativeClosed {
		t.Fatal("close-others cancellation continued")
	}
	chooseTabMenu(t, tt, "Project 02", "Close Other Projects")
	pump(func() bool { return owners[1].scopeClose != nil })
	if err := tt.Click("Discard and close"); err != nil {
		t.Fatal(err)
	}
	pump(func() bool { return owners[1].nativeClosed })
	data, err = os.ReadFile(d1.Path())
	if err != nil || string(data) != "disk\n" || len(f.tabs) != 1 || f.active != owners[2] {
		t.Fatal("discard wrote private text or lost keeper", err)
	}
}

func TestNativeRailMoveRollbackAndCrossFramePreserveOwner(t *testing.T) {
	g, f, owners, _, pump := railFixture(t, 3)
	d := railDocument(t, owners[0], pump)
	d.SetText("private moved\n")
	f.tabs = slices.Delete(f.tabs, 2, 3)
	other := g.newPhysicalFrame(owners[2])
	g.keepNativeFrames()
	if !other.moveProject(owners[0], owners[2]) || owners[0].nativeFrame != other || f.active != owners[1] || d.Text() != "private moved\n" || d.ViewClosed() || owners[0].store != owners[2].store {
		t.Fatal("cross-frame move rebuilt or closed the owner")
	}
	statePath := filepath.Join(g.store.Root, "state.json")
	if err := os.WriteFile(statePath, []byte("{bad"), 0600); err != nil {
		t.Fatal(err)
	}
	before := slices.Clone(other.tabs)
	if other.moveProject(owners[2], owners[0]) || !slices.Equal(other.tabs, before) || owners[2].nativeFrame != other {
		t.Fatal("failed state write changed project order")
	}
	f.closeProject(owners[1], nil) // One-project fake frame cannot close a real window.
	if owners[1].nativeClosed {
		t.Fatal("single fake frame was discarded")
	}
}

func TestNativeRailCloseStateFailureKeepsPrivateBuffers(t *testing.T) {
	g, f, owners, _, pump := railFixture(t, 2)
	d := railDocument(t, owners[0], pump)
	d.SetText("private never written\n")
	f.closeProject(owners[0], nil)
	p := owners[0].scopeClose
	if p == nil {
		t.Fatal("dirty close did not ask")
	}
	path := filepath.Join(g.store.Root, "state.json")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(path, []byte("{bad"), 0600); err != nil {
		t.Fatal(err)
	}
	owners[0].finishScopeClose(p, true)
	if owners[0].nativeClosed || d.ViewClosed() || len(f.tabs) != 2 || d.Text() != "private never written\n" || p.message == "" {
		t.Fatal("invalid close state discarded a live buffer")
	}
	if err = os.WriteFile(path, before, 0600); err != nil {
		t.Fatal(err)
	}
	owners[0].cancelScopeClose()
}

func TestNativeRailLooseAttentionTooltip(t *testing.T) {
	g, f, owners, tt, pump := railFixture(t, 2)
	owner := owners[1]
	owner.openLooseFiles()
	shell := &sessionView{standalone: true, data: &workspace.Session{ID: "loose-bell", Project: "", Dir: owner.looseID()}, attention: 2, message: "Bell from background shell"}
	owner.fileSpace().terminals = []*sessionView{shell}
	tt.Frame()
	r, ok := tt.Find("Loose files")
	if !ok || r.X >= projectRailWidth {
		t.Fatal("loose project square missing")
	}
	tt.Move(r.X+r.W/2, r.Y+r.H/2)
	tt.Advance(time.Second)
	tt.Frame()
	badge, hasBadge := tt.Find("2")
	if !tt.HasText("Bell from background shell") || !hasBadge || badge.X >= projectRailWidth || badge.Y < r.Y || badge.Y > r.Y+r.H {
		t.Fatal("background loose bell was not shown in badge and tooltip", tt.Texts())
	}
	owners[0].nextAttention()
	pump(func() bool { return g.front() == owner && f.active == owner })
	if shell.attention != 2 || owner.currentTerminal() != shell {
		t.Fatal("attention did not reveal the original loose terminal")
	}
}

func TestNativeRailFolderDropUsesProjectRouter(t *testing.T) {
	g, f, owners, tt, pump := railFixture(t, 2)
	d := railDocument(t, owners[0], pump)
	d.SetText("private before folder drop\n")
	g.layoutReady = true
	g.openNative = func(a *application) { g.ensureFrameID(a); f.add(a) }
	first, second := filepath.Join(physicalFixtureDir(t), "New A"), filepath.Join(physicalFixtureDir(t), "New B")
	for _, path := range []string{first, second} {
		if err := os.MkdirAll(path, 0700); err != nil {
			t.Fatal(err)
		}
	}
	tt.DropFiles(20, 300, first, filepath.Join(owners[0].project, "code.txt"), second)
	pump(func() bool { return len(g.apps) == 4 && !owners[0].busy })
	if g.exactFolder(first) == nil || g.exactFolder(second) == nil || f.active != g.exactFolder(second) || d.Text() != "private before folder drop\n" {
		t.Fatal("folder rail drop lost order, owner or private source")
	}
}
