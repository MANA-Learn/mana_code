// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts Mayoi keymap.go openKeybindings at
// 119343b4458453c0a52f9bce8238fc5903cd9eff, reusing MANA's config-file pipeline.
package main

import (
	"strings"

	"mana/internal/mayoi/keymap"
)

func (a *application) openKeybindingsJSON() {
	a.ensureKeys()
	a.openPreferenceJSON(keymap.Path(a.settings.Path()), "keyboard shortcuts JSON", func(path string) error {
		return seedPreferenceJSON(path, func() ([]byte, error) {
			return []byte(strings.ReplaceAll(keymap.Template, "Mayoi", "MANA Code")), nil
		})
	})
}
