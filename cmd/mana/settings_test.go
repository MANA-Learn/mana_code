package main

import (
	"github.com/egoist/mygo/ui"
	"image/png"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSettingsThemeWrapAutosaveAndMigration(t *testing.T) {
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	os.WriteFile(filepath.Join(store.Root, "editor.json"), []byte(`{"Vim":true}`), 0600)
	legacy, e := loadEditorPreferences(store.Root)
	if e != nil {
		t.Fatal(e)
	}
	root := t.TempDir()
	file := filepath.Join(root, "long.md")
	os.WriteFile(file, []byte("# Original\n"+strings.Repeat("a long line ", 50)+"\n"), 0600)
	q := make(chan func(), 2048)
	a := &application{store: store, project: root, vimEnabled: legacy.Vim, dispatch: func(fn func()) { q <- fn }}
	a.ensureSettings()
	if !a.settings.Vim || a.settings.AutoSave {
		t.Fatal("legacy behavior was not preserved")
	}
	a.startSettingsWatch()
	defer a.stopSettings()
	f := a.fileSpace()
	defer f.close()
	tt := ui.NewTester(a.view, 1280, 860)
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.NewTimer(8 * time.Second)
		defer deadline.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatal("settings UI timeout: " + a.status)
			}
		}
		tt.Frame()
	}
	a.openFile(f, file)
	pump(func() bool { return f.active != nil })
	d := f.active
	d.SetText("# Unsaved survives theme\n" + strings.Repeat("a long line ", 50) + "\n")
	if e = tt.Click("Settings"); e != nil {
		t.Fatal(e)
	}
	if e = tt.Click("Claude"); e != nil {
		t.Fatal(e)
	}
	if e = tt.Click("Light"); e != nil {
		t.Fatal(e)
	}
	if e = tt.Click("Word wrap"); e != nil {
		t.Fatal(e)
	}
	a.settingsDraft.FontSize = 17
	if e = tt.Click("Apply settings"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	if a.pal.Dark || a.settings.Theme != "claude" || !d.Dirty() || !strings.Contains(d.Text(), "Unsaved survives") {
		t.Fatal("theme switch lost edits or did not change colors")
	}
	if e = tt.Click("Close settings"); e != nil {
		t.Fatal(e)
	}
	tt.Frame()
	tt.Frame()
	if out := os.Getenv("MANA_SETTINGS_SHOT"); out != "" {
		f, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(f, tt.Image())
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
	if !d.Dirty() {
		t.Fatal("settings unexpectedly saved a manual buffer")
	}
	loaded := settings.Load(filepath.Join(store.Root, "settings.json"))
	if loaded.FontSize != 17 || !loaded.WordWrap || !loaded.Vim {
		t.Fatal("settings did not persist")
	}
	a.openSettings()
	a.settingsDraft.AutoSave = true
	a.saveSettings()
	a.settingsOpen = false
	d.SetText("# Auto-saved after quiet period\n")
	tt.Frame()
	pump(func() bool { return !d.Dirty() && !d.Saving })
	data, _ := os.ReadFile(file)
	if string(data) != d.Text() {
		t.Fatal("autosave missing disk content")
	}
	d.SetText("# Keep this buffer\n")
	os.WriteFile(file, []byte("# External writer\n"), 0600)
	a.checkDisk(f, d, false)
	pump(func() bool { return d.Conflict })
	a.autoSaveAll()
	if !d.Dirty() || d.Text() != "# Keep this buffer\n" {
		t.Fatal("autosave discarded a conflict")
	}
	// Invalid edits of settings must leave the active preferences intact.
	os.WriteFile(a.settings.Path(), []byte(`{"fontSize":`), 0600)
	timer := time.NewTimer(150 * time.Millisecond)
	<-timer.C
	if a.settings.FontSize != 17 {
		t.Fatal("invalid JSON replaced preferences")
	}
}

func TestMatrixRainPauses(t *testing.T) {
	a := &application{}
	a.ensureSettings()
	a.settings.Theme = "matrix"
	a.settings.Appearance = "light"
	tt := ui.NewTester(a.view, 1280, 860)
	_ = tt.Image()
	if !a.pal.Dark || !a.rain.moving {
		t.Fatal("Matrix did not force dark appearance or animate")
	}
	a.blurred = true
	tt.Frame()
	_ = tt.Image()
	if a.rain.moving {
		t.Fatal("rain animates while blurred")
	}
	a.blurred = false
	a.settings.ReduceMotion = true
	tt.Frame()
	_ = tt.Image()
	if a.rain.moving {
		t.Fatal("rain ignores reduce motion")
	}
	if out := os.Getenv("MANA_MATRIX_SHOT"); out != "" {
		f, e := os.Create(out)
		if e != nil {
			t.Fatal(e)
		}
		e = png.Encode(f, tt.Image())
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
	}
}
