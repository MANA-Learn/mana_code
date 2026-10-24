package main

import (
	"github.com/egoist/mygo"
	"mana/internal/localization"
	"mana/internal/mayoi/settings"
	"os"
	"path/filepath"
	"testing"
)

func TestMenuLanguagePersistenceAndRejectedSave(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	a := &application{settings: settings.New(path, settings.Default().Prefs)}
	a.settingsOpen = true
	a.settingsDraft = a.settings.Prefs
	a.settingsDraft.FontSize = 19
	a.setMenuLanguage("zh-TW")
	if a.settings.Language != "zh-Hant" || settings.Load(path).Language != "zh-Hant" || a.settingsDraft.Language != "zh-Hant" || a.settingsDraft.FontSize != 19 {
		t.Fatal("language persistence or pending form lost")
	}
	// A damaged external configuration must not be overwritten by a menu click.
	damaged := []byte(`{"language":`)
	if err := os.WriteFile(path, damaged, 0600); err != nil {
		t.Fatal(err)
	}
	a.setMenuLanguage("es")
	data, err := os.ReadFile(path)
	if err != nil || string(data) != string(damaged) || a.settings.Language != "zh-Hant" || a.settingsDraft.Language != "zh-Hant" {
		t.Fatal("rejected save changed preference or external data", err)
	}
}

func TestMenuLanguagesPreserveActionsAndIdleSignature(t *testing.T) {
	a := &application{}
	a.ensureSettings()
	baseline := a.nativeMenu(true, func(string, *mygo.Window) {})
	for _, choice := range localization.Choices() {
		t.Run(choice.Tag, func(t *testing.T) {
			before := a.nativeMenuSnapshot()
			a.settings.Language = choice.Tag
			next := a.nativeMenuSnapshot()
			if before.locale != next.locale && sameNativeMenu(&before, next) {
				t.Fatal("language change did not invalidate menu")
			}
			var clicked string
			menu := a.nativeMenu(true, func(id string, _ *mygo.Window) { clicked = id })
			save, original := menu.ItemByID("file.save"), baseline.ItemByID("file.save")
			if save.Label != localization.Command(choice.Tag, "file.save", "Save") || save.Accelerator != original.Accelerator {
				t.Fatal("label or accelerator", save)
			}
			save.Click(save, nil)
			if clicked != "file.save" {
				t.Fatal("translated action changed target", clicked)
			}
			if !menu.ItemByID("remote.forwardPort").Disabled || !menu.ItemByID("review.send").Disabled {
				t.Fatal("translation lost guards")
			}
			for _, lang := range localization.Choices() {
				it := menu.ItemByID("view.language." + lang.Tag)
				if it == nil || it.Label != lang.Name || it.Checked != (choice.Tag == lang.Tag) {
					t.Fatal("language selector", lang)
				}
			}
			if allocations := testing.AllocsPerRun(100, func() { _ = sameNativeMenu(&next, a.nativeMenuSnapshot()) }); allocations != 0 {
				t.Fatal("idle menu allocations", allocations)
			}
		})
	}
}

func TestMenuLanguageChoiceInvalidatesEvenWithSameResolvedLocale(t *testing.T) {
	a := &application{}
	a.ensureSettings()
	a.settings.Language = "en"
	before := a.nativeMenuSnapshot()
	a.settings.Language = "system"
	next := a.nativeMenuSnapshot()
	// Following an English system still changes the checked radio item.
	next.locale = before.locale
	if sameNativeMenu(&before, next) {
		t.Fatal("raw language choice missing from menu signature")
	}
}
