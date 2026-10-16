package agent

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProfilesPersistIndependentSessionSelection(t *testing.T) {
	root := t.TempDir()
	c, e := Load(root)
	if e != nil {
		t.Fatal(e)
	}
	for i := range c.Profiles {
		if c.Profiles[i].ID == "custom" {
			c.Profiles[i].Command = `& 'C:\tools with spaces\agent.cmd' --mode review`
		}
	}
	if e = c.Bind("a", "repo", "custom"); e != nil {
		t.Fatal(e)
	}
	if e = c.Bind("b", "repo", "codex"); e != nil {
		t.Fatal(e)
	}
	if e = c.Save(root); e != nil {
		t.Fatal(e)
	}
	loaded, e := Load(root)
	if e != nil {
		t.Fatal(e)
	}
	if p := loaded.For("a", "repo"); p.ID != "custom" || p.Command != c.Profiles[2].Command {
		t.Fatalf("session A lost its profile: %+v", p)
	}
	if p := loaded.For("b", "repo"); p.ID != "codex" {
		t.Fatal("session B profile lost")
	}
	if p := loaded.For("new", "repo"); p.ID != "codex" {
		t.Fatal("new session did not inherit project default")
	}
	copy := loaded.Clone()
	copy.Sessions["a"] = "claude"
	copy.Profiles[0].Command = "changed"
	if loaded.Sessions["a"] != "custom" || loaded.Profiles[0].Command != "claude" {
		t.Fatal("config clone shares mutable state")
	}
}
func TestCorruptAndInvalidConfigDoesNotOverwriteSavedProfiles(t *testing.T) {
	root := t.TempDir()
	c := Defaults()
	if e := c.Save(root); e != nil {
		t.Fatal(e)
	}
	before, e := os.ReadFile(filepath.Join(root, "agents.json"))
	if e != nil {
		t.Fatal(e)
	}
	c.Profiles[1].Name = c.Profiles[0].Name
	if e = c.Save(root); e == nil {
		t.Fatal("duplicate names accepted")
	}
	after, _ := os.ReadFile(filepath.Join(root, "agents.json"))
	if string(after) != string(before) {
		t.Fatal("invalid config overwrote valid config")
	}
	if e = os.WriteFile(filepath.Join(root, "agents.json"), []byte("broken"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = Load(root); e == nil {
		t.Fatal("corrupt config silently accepted")
	}
}
