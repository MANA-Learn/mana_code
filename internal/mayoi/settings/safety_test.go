package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInvalidFileIsNotRewrittenByLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	bad := []byte(`{"fontSize":`)
	if e := os.WriteFile(path, bad, 0600); e != nil {
		t.Fatal(e)
	}
	s := Load(path)
	data, _ := os.ReadFile(path)
	if string(data) != string(bad) || s.Path() != path || s.FontSize != Default().FontSize {
		t.Fatal("invalid preferences overwritten")
	}
}

func TestPersistFailureKeepsLivePreferences(t *testing.T) {
	dir := t.TempDir()
	parent := filepath.Join(dir, "not-a-directory")
	os.WriteFile(parent, []byte("file"), 0600)
	s := New(filepath.Join(parent, "settings.json"), Default().Prefs)
	p := s.Prefs
	p.FontSize = 20
	if e := s.PersistPrefs(p); e == nil || s.FontSize != 13 {
		t.Fatal("failed save changed live preferences", e)
	}
}
