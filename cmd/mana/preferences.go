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
	if a.store != nil {
		data, _ := json.MarshalIndent(editorPreferences{Vim: a.vimEnabled}, "", "  ")
		path := filepath.Join(a.store.Root, "editor.json")
		e := os.WriteFile(path+".tmp", data, 0600)
		if e == nil {
			e = os.Rename(path+".tmp", path)
		}
		if e != nil {
			a.vimEnabled = !a.vimEnabled
			a.status = "Editor settings: " + e.Error()
			return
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
