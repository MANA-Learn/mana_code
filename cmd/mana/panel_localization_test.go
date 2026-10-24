// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestLocalizedPanelsAndMenusPreserveTerminalAndSource(t *testing.T) {
	a, f, dirty, tt, pump := keyEditor(t)
	a.settings.AutoSave = false
	dirty.SetText("Keep Files / Save / Settings / 中文 %s unchanged\n")
	keep := openMenuTestFile(t, a, f, "Save", pump)
	term, _ := reviewNativeTerminal(t)
	term.Feed([]byte("Files / Settings / Save remain agent output\r\n"))
	shell := &sessionView{standalone: true, data: &workspace.Session{ID: "locale-terminal", Name: "Files", Dir: f.root, Project: f.root}, term: term, running: true, generation: 42, attention: 2}
	f.terminals = append(f.terminals, shell)
	before, err := workspace.Capture(f.root)
	if err != nil {
		t.Fatal(err)
	}
	store, err := workspace.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	peer, err := store.Create(f.root, "Untouched locale peer")
	if err != nil {
		t.Fatal(err)
	}
	peerBefore, err := workspace.Capture(peer.Dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, choice := range localization.Choices() {
		t.Run(choice.Tag, func(t *testing.T) {
			a.setMenuLanguage(choice.Tag)
			tt.SetLocale(choice.Tag)
			tt.SetSize(1280, 1600)
			a.openSettings()
			tt.Frame()
			if !tt.HasText(a.tr("EDITOR")) || !tt.HasText(a.tr("APPEARANCE")) {
				t.Fatal("untranslated settings", tt.Texts())
			}
			if err := tt.Click(a.tr("Light")); err != nil {
				t.Fatal(err)
			}
			if a.settingsDraft.Appearance != "light" {
				t.Fatal("display label became stored appearance", a.settingsDraft.Appearance)
			}
			if err := tt.Click(a.tr("Default diff layout")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if err := tt.Click(a.tr("Side by side")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if a.settingsDraft.DiffLayout != "split" {
				t.Fatal("display label became stored layout", a.settingsDraft.DiffLayout)
			}
			if err := tt.Click(a.tr("Apply settings")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			loaded := settings.Load(a.settings.Path())
			if loaded.Appearance != "light" || loaded.DiffLayout != "split" || loaded.Language != choice.Tag {
				t.Fatal("preference persistence", loaded.Prefs)
			}
			if out := os.Getenv("MANA_LOCALE_SHOTS"); out != "" {
				if err := os.MkdirAll(out, 0755); err != nil {
					t.Fatal(err)
				}
				file, err := os.Create(filepath.Join(out, "settings-"+choice.Tag+".png"))
				if err != nil {
					t.Fatal(err)
				}
				err = png.Encode(file, tt.Image())
				closeErr := file.Close()
				if err != nil || closeErr != nil {
					t.Fatal(err, closeErr)
				}
			}
			if err := tt.Click(a.tr("Close settings")); err != nil {
				t.Fatal(err)
			}
			tt.Frame()
			if !tt.HasText("Save") {
				t.Fatal("user file name was translated")
			}
			// Use the real guarded tab menu, with an unambiguous test trigger.
			menu := ui.NewTester(func(c *ui.Context) {
				ui.Button(c, "Owned tab").ContextMenu(func(m *ui.Menu) { a.mixedTabMenu(m, f, f.currentColumn(), columnTab{doc: keep}) })
			}, 600, 400)
			menu.SetLocale(choice.Tag)
			if err := menu.RightClick("Owned tab"); err != nil {
				t.Fatal(err)
			}
			labels := menu.Menu()
			for _, source := range []string{"Close", "Close Others", "Copy Path"} {
				if !slices.Contains(labels, a.tr(source)) {
					t.Fatal("untranslated tab menu", source, labels)
				}
			}
			if err := menu.ChooseMenuItem(a.tr("Copy Path")); err != nil {
				t.Fatal(err)
			}
			pump(func() bool { return tt.Clipboard() == keep.Path() })
			if shell.term != term || !shell.running || shell.generation != 42 || shell.attention != 2 || !dirty.Dirty() || !strings.Contains(dirty.Text(), "Keep Files / Save") {
				t.Fatal("language switch lost running state, attention or edits")
			}
			if !strings.Contains(term.Text(), "Files / Settings / Save") {
				t.Fatal("terminal output was changed")
			}
			if a.sourceIndexAllowed(f) {
				t.Fatal("language switch bypassed running-terminal/index protection")
			}
		})
	}
	after, err := workspace.Capture(f.root)
	if err != nil || !reflect.DeepEqual(before, after) {
		t.Fatal("source changed", err)
	}
	peerAfter, err := workspace.Capture(peer.Dir)
	if err != nil || !reflect.DeepEqual(peerBefore, peerAfter) {
		t.Fatal("peer changed", err)
	}
}

func TestLocalizedCommandPaletteKeepsEnglishAndIDSearch(t *testing.T) {
	for _, choice := range localization.Choices() {
		t.Run(choice.Tag, func(t *testing.T) {
			a := &application{}
			a.ensureSettings()
			a.settings.Language = choice.Tag
			tt := ui.NewTester(a.view, 1200, 900)
			tt.SetLocale(choice.Tag)
			a.openCommands()
			a.quickQuery = "> view.wordWrap"
			tt.Frame()
			want := a.localizedCommandTitle(command{id: "view.wordWrap", label: "Toggle Word Wrap"})
			if !tt.HasText(want) {
				t.Fatal("ID search lost localized command", want, tt.Texts())
			}
			tt.Key(0, ui.KeyEnter)
			tt.Frame()
			if !a.settings.WordWrap {
				t.Fatal("localized command changed ID routing")
			}
			for _, cmd := range a.commands() {
				if strings.HasPrefix(cmd.id, "view.language.") || cmd.id == "file.reveal" {
					continue
				}
				if localization.Command("ja", cmd.id, "MISSING-CATALOG-KEY") == "MISSING-CATALOG-KEY" {
					t.Errorf("command not translated: %s (%s)", cmd.id, cmd.label)
				}
			}
		})
	}
}

func TestLocalizedStatusCacheIsBoundedAndDoesNotFormatUserArguments(t *testing.T) {
	for _, choice := range localization.Choices() {
		var cache localizedViewText
		path := "C:\\Files\\Save %s 中文.txt"
		source := "Saved " + path
		want := fmt.Sprintf(localization.Label(choice.Tag, "Saved %s"), path)
		if got := cache.resolve(choice.Tag, source); got != want {
			t.Fatal(choice.Tag, got, want)
		}
		if allocs := testing.AllocsPerRun(100, func() { _ = cache.resolve(choice.Tag, source) }); allocs != 0 {
			t.Fatal("idle status allocates", choice.Tag, allocs)
		}
	}
}
