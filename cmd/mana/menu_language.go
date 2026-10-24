// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"github.com/egoist/mygo"
	"mana/internal/localization"
	"mana/internal/mayoi/settings"
)

// Native menus share one application locale. Updated on the UI thread only.
var menuLanguageApplied bool
var appliedMenuLanguage string

// Only application-authored interface text goes through this helper. Paths,
// terminal output and model identifiers must retain their original spelling.
func (a *application) tr(source string) string {
	return localization.Label(a.menuLocale(), source)
}

func (a *application) menuLocale() string {
	a.ensureSettings()
	switch a.settings.Language {
	case "":
		return "en"
	case "system":
		// The SDK's first Locale lookup waits on the native event loop. Before
		// launch (including headless tests), use the source language instead.
		if !mygo.App.IsReady() {
			return "en"
		}
		return mygo.App.Locale()
	default:
		return a.settings.Language
	}
}

func (a *application) applyMenuLanguage() {
	if !mygo.App.IsReady() {
		return
	}
	choice := a.settings.Language
	if menuLanguageApplied && appliedMenuLanguage == choice {
		return
	}
	tag := choice
	if tag == "" {
		tag = "en"
	} else if tag == "system" {
		tag = ""
	}
	mygo.App.SetLocale(tag)
	appliedMenuLanguage, menuLanguageApplied = choice, true
}

func (a *application) setMenuLanguage(choice string) {
	choice = localization.NormalizeChoice(choice)
	a.changePreference(func(p *settings.Prefs) { p.Language = choice })
	// Do not discard other pending changes in an open settings form.
	if a.settings.Language == choice {
		a.eachWindow(func(owner *application) {
			if owner.settingsOpen {
				owner.settingsDraft.Language = choice
			}
		})
	}
}
