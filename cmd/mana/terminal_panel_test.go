package main

import (
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestSourceShellMaximizeAndCloseReturnToDirtyEditor(t *testing.T) {
	term, _ := reviewNativeTerminal(t)
	a, f, d, tt, _ := keyEditor(t)
	shell := &sessionView{standalone: true, data: &workspace.Session{ID: "source-panel", Name: "Shell", Dir: f.root, Project: f.root}, term: term, running: true, generation: 1}
	f.terminals = []*sessionView{shell}
	f.panelTerminal = shell
	d.SetText("unsaved source panel\n")
	tt.Frame()
	before, ok := tt.Find("Terminal")
	if !ok {
		t.Fatal("source shell panel missing")
	}
	a.moveTerminalPanel()
	tt.Frame()
	after, _ := tt.Find("Terminal")
	if !a.tabTerminal || after.H <= before.H+100 {
		t.Fatal("source maximize did not release editor space", before, after)
	}
	if _, ok := tt.Find("Files sidebar"); ok {
		t.Fatal("maximized source shell left file pane visible")
	}
	a.closeShell(shell)
	tt.Frame()
	if a.tabTerminal || !d.Dirty() || len(f.terminals) != 0 {
		t.Fatal("closing last maximized shell lost editor")
	}
	tt.Type("z")
	tt.Frame()
	if d.Text() == "unsaved source panel\n" {
		t.Fatal("closing source shell did not return editor keyboard focus")
	}
}

func TestTerminalPanelResizeHideRestoreAndPersistence(t *testing.T) {
	term, _ := reviewNativeTerminal(t)
	a, f, d, tt, pump := keyEditor(t)
	s := &sessionView{data: &workspace.Session{ID: "panel", Name: "Panel test", Dir: f.root, Project: f.root}, term: term, running: true, generation: 3}
	a.sessions, a.selected = append(a.sessions, s), s
	d.SetText("unsaved panel test\n")
	tt.Frame()
	before, found := tt.Find("Resize terminal panel")
	if !found {
		t.Fatal("resize handle missing", tt.Texts())
	}
	p := a.terminalPanel(f)
	height := p.Height
	tt.Press(before.X+before.W/2, before.Y+2)
	tt.Move(before.X+before.W/2, before.Y-48)
	tt.Release(before.X+before.W/2, before.Y-48)
	tt.Frame()
	if p.Height <= height {
		t.Fatal("drag did not grow terminal", p.Height, height)
	}
	if e := tt.Click("Resize terminal panel"); e != nil {
		t.Fatal(e)
	}
	height = p.Height
	tt.Key(0, ui.KeyDown)
	if p.Height != height-10 {
		t.Fatal("keyboard resize failed", p.Height, height)
	}
	for _, label := range []string{"Maximize terminal", "Restore terminal panel", "Hide terminal panel"} {
		if e := tt.Click(label); e != nil {
			t.Fatal(e)
		}
	}
	if !p.Hidden || a.tabTerminal || s.term != term || !s.running || s.generation != 3 || f.active != d || !d.Dirty() {
		t.Fatal("layout changed process or buffer")
	}
	if _, found := tt.Find("Terminal"); found {
		t.Fatal("hidden terminal still mounted")
	}
	loaded := settings.Load(a.settings.Path())
	if saved := loaded.Sessions[f.root]; saved == nil || saved.TerminalPanel == nil || !saved.TerminalPanel.Hidden || saved.TerminalPanel.Height != p.Height {
		t.Fatal("panel state not persisted")
	}
	if e := tt.Click("Show terminal panel"); e != nil {
		t.Fatal(e)
	}
	if p.Hidden || !tt.Focused("Terminal") || s.term != term || d.Text() != "unsaved panel test\n" {
		t.Fatal("restore lost focus, process or buffer")
	}
	// The standard key also routes through the command registry.
	tt.Key(ui.Ctrl, ui.KeyBackquote)
	pump(func() bool { return p.Hidden })
	if !p.Hidden {
		t.Fatal("toggle shortcut did not hide")
	}
	a.moveTerminalPanel()
	tt.Frame()
	if p.Hidden || !a.tabTerminal {
		t.Fatal("moving hidden panel left a blank editor")
	}
	if e := tt.Click("Restore terminal panel"); e != nil {
		t.Fatal(e)
	}
	if root := os.Getenv("MANA_TEST_SCREENSHOTS"); root != "" {
		if e := os.MkdirAll(root, 0700); e != nil {
			t.Fatal(e)
		}
		image, e := os.Create(filepath.Join(root, "prototype-0.24-terminal-panel.png"))
		if e != nil {
			t.Fatal(e)
		}
		defer image.Close()
		if e = png.Encode(image, tt.Image()); e != nil {
			t.Fatal(e)
		}
	}
}

func TestTerminalPanelStateKeepsReviewsAndRefusesMalformedState(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	a.settings.Sessions = map[string]*settings.Session{f.root: {Review: []settings.ReviewNote{{ID: "keep", Text: "review"}}}}
	p := a.terminalPanel(f)
	p.Height = 350
	a.keepTerminalPanel(f)
	if len(a.settings.Sessions[f.root].Review) != 1 {
		t.Fatal("layout erased review notes")
	}
	other := &fileWorkspace{root: t.TempDir()}
	if a.terminalPanel(other).Height != 230 || a.terminalPanel(other).Hidden {
		t.Fatal("new workspace inherited panel layout")
	}
	state := filepath.Join(filepath.Dir(a.settings.Path()), "state.json")
	bad := []byte(`{"broken":`)
	if e := os.WriteFile(state, bad, 0600); e != nil {
		t.Fatal(e)
	}
	old := a.settings.Sessions[f.root]
	p.Hidden = true
	failures := a.failures
	a.keepTerminalPanel(f)
	if a.settings.Sessions[f.root] != old || a.failures == failures {
		t.Fatal("failed layout persistence replaced stored state")
	}
	if data, e := os.ReadFile(state); e != nil || string(data) != string(bad) {
		t.Fatal("layout replaced malformed state", e)
	}
}
