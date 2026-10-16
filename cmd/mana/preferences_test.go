package main

import (
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"testing"
)

func TestEditorPreferencesPersistWithoutChangingSessionData(t *testing.T) {
	s, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	p, e := loadEditorPreferences(s.Root)
	if e != nil || p.Vim {
		t.Fatal("default Vim should be off")
	}
	a := &application{store: s, vimEnabled: true}
	a.saveEditorPreferences()
	p, e = loadEditorPreferences(s.Root)
	if e != nil || !p.Vim {
		t.Fatal("Vim preference not saved", e)
	}
	a.vimEnabled = false
	a.saveEditorPreferences()
	p, e = loadEditorPreferences(s.Root)
	if e != nil || p.Vim {
		t.Fatal("Vim off not saved")
	}
	if _, e = os.Stat(filepath.Join(s.Root, "sessions.json")); !os.IsNotExist(e) {
		t.Fatal("preference update touched sessions")
	}
	os.WriteFile(filepath.Join(s.Root, "editor.json"), []byte("invalid"), 0600)
	if _, e = loadEditorPreferences(s.Root); e == nil {
		t.Fatal("invalid settings ignored")
	}
}
