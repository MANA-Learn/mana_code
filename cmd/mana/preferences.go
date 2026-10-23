package main

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type editorPreferences struct{ Vim bool }

func loadEditorPreferences(root string) (editorPreferences, error) {
	var p editorPreferences
	data, e := os.ReadFile(filepath.Join(root, "editor.json"))
	if os.IsNotExist(e) {
		return p, nil
	}
	if e != nil {
		return p, e
	}
	e = json.Unmarshal(data, &p)
	return p, e
}
func (a *application) saveEditorPreferences() {
	value := a.vimEnabled
	a.ensureSettings()
	p := a.settings.Prefs
	p.Vim = value
	if e := a.settings.PersistPrefs(p); e != nil {
		a.vimEnabled = a.settings.Vim
		a.reportError("Editor settings: " + e.Error())
		return
	}
	a.vimEnabled = value
	a.applyPreferences()
	if a.store != nil {
		data, _ := json.MarshalIndent(editorPreferences{Vim: a.vimEnabled}, "", "  ")
		path := filepath.Join(a.store.Root, "editor.json")
		e := os.WriteFile(path+".tmp", data, 0600)
		if e == nil {
			e = os.Rename(path+".tmp", path)
		}
		if e != nil {
			a.reportError("Legacy editor preference backup: " + e.Error())
		}
	}
	for _, f := range a.files {
		for _, d := range f.docs {
			d.SetVim(a.vimEnabled)
		}
	}
	if f := a.files[a.fileRoot()]; f != nil && f.active != nil {
		f.active.Focus()
	}
}
