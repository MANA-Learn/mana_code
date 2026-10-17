package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestPersistStateNeverRewritesPreferences(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	bad := []byte(`{"fontSize":`)
	os.WriteFile(path, bad, 0600)
	s := New(path, Default().Prefs)
	s.AddRecent(t.TempDir())
	if e := s.PersistState(); e != nil {
		t.Fatal(e)
	}
	if data, _ := os.ReadFile(path); string(data) != string(bad) {
		t.Fatal("state save overwrote preferences")
	}
	var state State
	data, e := os.ReadFile(filepath.Join(filepath.Dir(path), "state.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(data, &state); e != nil || len(state.Recent) != 1 {
		t.Fatal("state not saved", e)
	}
	if loaded := Load(path); len(loaded.Recent) != 1 {
		t.Fatal("invalid preferences hid valid state")
	}
}

func TestMalformedStateIsNotOverwritten(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "state.json")
	bad := []byte(`{"recent":`)
	os.WriteFile(path, bad, 0600)
	s := New(filepath.Join(dir, "settings.json"), Default().Prefs)
	s.AddRecent(t.TempDir())
	if s.PersistState() == nil {
		t.Fatal("invalid state silently replaced")
	}
	if data, _ := os.ReadFile(path); string(data) != string(bad) {
		t.Fatal("invalid state overwritten")
	}
}
