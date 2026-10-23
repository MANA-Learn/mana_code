// Package agent stores user-editable CLI launch profiles. It never installs agents.
package agent

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Profile struct{ ID, Name, Command string }
type Config struct {
	Profiles  []Profile
	Sessions  map[string]string
	Projects  map[string]string
	readError error
}

func Defaults() Config {
	return Config{
		Profiles: []Profile{{"claude", "Claude Code", "claude"}, {"codex", "Codex", "codex"}, {"custom", "Custom", ""}},
		Sessions: map[string]string{}, Projects: map[string]string{},
	}
}
func Load(root string) (Config, error) {
	c := Defaults()
	b, e := os.ReadFile(filepath.Join(root, "agents.json"))
	if errors.Is(e, os.ErrNotExist) {
		return c, nil
	}
	if e != nil {
		return unreadable(root, e)
	}
	if e = json.Unmarshal(b, &c); e != nil {
		return unreadable(root, e)
	}
	if c.Sessions == nil {
		c.Sessions = map[string]string{}
	}
	if c.Projects == nil {
		c.Projects = map[string]string{}
	}
	if e = c.validate(); e != nil {
		return unreadable(root, e)
	}
	return c, nil
}

// Keep a usable, read-only fallback without publishing partially decoded
// commands or overwriting the user's invalid configuration on the next bind.
func unreadable(root string, cause error) (Config, error) {
	e := fmt.Errorf("cannot load %s; original kept unchanged; repair the file, then reload agent profiles or restart: %w", filepath.Join(root, "agents.json"), cause)
	c := Defaults()
	c.readError = e
	return c, e
}

func (c Config) ReadError() error { return c.readError }
func (c Config) validate() error {
	if len(c.Profiles) == 0 {
		return errors.New("at least one agent profile is required")
	}
	ids, names := map[string]bool{}, map[string]bool{}
	for _, p := range c.Profiles {
		if p.ID == "" || strings.TrimSpace(p.Name) == "" || ids[p.ID] || names[p.Name] {
			return errors.New("agent profiles need unique IDs and names")
		}
		if strings.ContainsRune(p.Command, 0) {
			return errors.New("agent command contains a null byte")
		}
		ids[p.ID] = true
		names[p.Name] = true
	}
	return nil
}
func (c Config) Save(root string) error {
	if c.readError != nil {
		return c.readError
	}
	if e := c.validate(); e != nil {
		return e
	}
	// A file can become unreadable or invalid after startup. Check again
	// before writing so the last valid in-memory copy cannot erase it.
	if _, e := Load(root); e != nil {
		return e
	}
	b, e := json.MarshalIndent(c, "", "  ")
	if e != nil {
		return e
	}
	if e = os.MkdirAll(root, 0700); e != nil {
		return e
	}
	path := filepath.Join(root, "agents.json")
	// Own a new temporary file. A leftover agents.json.tmp may be recovery
	// data (or a link); never overwrite it or rename it away during saving.
	f, e := os.CreateTemp(root, ".agents-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	closeErr := f.Close()
	if e = errors.Join(e, closeErr); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func (c Config) Clone() Config {
	out := Config{Profiles: append([]Profile(nil), c.Profiles...), Sessions: map[string]string{}, Projects: map[string]string{}, readError: c.readError}
	for k, v := range c.Sessions {
		out.Sessions[k] = v
	}
	for k, v := range c.Projects {
		out.Projects[k] = v
	}
	return out
}
func (c Config) Profile(id string) (Profile, bool) {
	for _, p := range c.Profiles {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}
func (c Config) For(session, project string) Profile {
	for _, id := range []string{c.Sessions[session], c.Projects[project]} {
		if p, ok := c.Profile(id); ok {
			return p
		}
	}
	// Prefer an installed default on a first run; never launch it automatically.
	for _, p := range c.Profiles {
		if p.Command != "" {
			if _, e := exec.LookPath(p.Command); e == nil {
				return p
			}
		}
	}
	return c.Profiles[0]
}
func (c *Config) Bind(session, project, id string) error {
	if _, ok := c.Profile(id); !ok {
		return errors.New("unknown agent profile")
	}
	c.Sessions[session] = id
	c.Projects[project] = id
	return nil
}
