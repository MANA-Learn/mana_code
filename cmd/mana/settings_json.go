// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts Mayoi commands.go openSettings at
// 119343b4458453c0a52f9bce8238fc5903cd9eff to MANA's guarded file batches.
package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"

	"mana/internal/mayoi/settings"
	"mana/internal/physicalpath"
)

func (a *application) openSettingsJSON() {
	a.ensureSettings()
	prefs := a.settings.Prefs
	prefs.FontFeatures = slices.Clone(prefs.FontFeatures)
	a.openPreferenceJSON(a.settings.Path(), "settings JSON", func(path string) error {
		return seedSettingsJSON(path, prefs)
	})
}

// Only the settings/keybindings actions supply paths and seed data here. This
// does not grant arbitrary command arguments access outside a workspace.
func (a *application) openPreferenceJSON(path, label string, seed func(string) error) {
	if path == "" || a.windowUnavailable() || a.busy {
		return
	}
	// An already-owned private buffer wins over another disk read, including
	// when its backing file is missing or belongs to another native window.
	owner := a
	if a.windows != nil {
		owner = a.windows.ownerForPath(path)
	}
	if owner != nil {
		for _, f := range owner.files {
			if f.closed {
				continue
			}
			for _, d := range f.docs {
				if d.Untitled() || fileIdentity(d.Path()) != fileIdentity(path) {
					continue
				}
				if owner.busy {
					a.reportError("Wait for the preferences editor's file operation to finish")
					return
				}
				owner.closePreferences()
				owner.showLaunchWindow()
				owner.openLaunchTarget(launchTarget{path: path})
				return
			}
		}
	}
	f := a.fileSpace()
	if f == nil || f.closed || f.fileBatch != nil {
		a.reportError("Wait for the current file open to finish")
		return
	}
	col := a.fileOpenColumn(f)
	at := 0
	if col != nil {
		at = slices.Index(col.orderedTabs(), col.activeTab()) + 1
	}
	a.job("Opening "+label+"…", func() (func(), error) {
		// Unlike an unconditional upstream Flush, opening a file must not
		// replace invalid/external JSON with stale in-memory preferences.
		err := seed(path)
		return func() {
			if a.windowUnavailable() || f.closed || a.fileSpace() != f {
				return
			}
			// This explicit action grants only the known local settings path,
			// using the existing explicit-file-selection validation pipeline.
			a.openFileBatch(f, []string{path}, col, at, 0)
		}, err
	})
}

func seedSettingsJSON(path string, prefs settings.Prefs) error {
	return seedPreferenceJSON(path, func() ([]byte, error) { return json.MarshalIndent(prefs, "", "  ") })
}

func seedPreferenceJSON(path string, encode func() ([]byte, error)) error {
	if err := validateLocalFile(path); err != nil {
		return err
	}
	if _, err := os.Lstat(path); err == nil {
		return nil
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	data, err := encode()
	if err != nil {
		return err
	}
	parent, err := physicalpath.Resolve(filepath.Dir(path))
	if err != nil {
		return err
	}
	target := filepath.Join(parent, filepath.Base(path))
	if err = validateLocalFile(target); err != nil {
		return err
	}
	// O_EXCL protects concurrent creators. Use the resolved parent so a
	// retargeted logical settings-directory alias cannot redirect this write.
	f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, os.ErrExist) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	closed := f.Close()
	if err != nil {
		return err
	}
	return closed
}
