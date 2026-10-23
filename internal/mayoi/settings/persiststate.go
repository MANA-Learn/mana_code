package settings

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// PersistState saves application-owned state without touching preferences.
// In particular, opening a folder must never overwrite an invalid settings.json.
func (s *Settings) PersistState() error {
	data, e := json.MarshalIndent(s.State, "", "  ")
	if e != nil {
		return e
	}
	if s.statePath != "" {
		var previous State
		if err := checkExistingJSON(s.statePath, &previous); err != nil {
			return err
		}
		if e = persistJSON(s.statePath, data); e != nil {
			return e
		}
	}
	s.mu.Lock()
	s.stateWritten = data
	s.mu.Unlock()
	return nil
}

// Match the loader's type checks, not just JSON syntax: a valid JSON array or
// a wrong-typed field must not erase recovery data the app could not restore.
func checkExistingJSON(path string, target any) error {
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, target); err != nil {
		return fmt.Errorf("cannot save %s: existing file cannot be loaded; repair it first (original preserved): %w", path, err)
	}
	return nil
}

// ReadState is independent of preferences so invalid settings.json does not
// hide or replace a valid recent-project/session state file.
func (s *Settings) ReadState() error {
	if s.statePath == "" {
		return nil
	}
	data, err := os.ReadFile(s.statePath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var state State
	if err = json.Unmarshal(data, &state); err != nil {
		return err
	}
	s.State = state
	s.mu.Lock()
	s.stateWritten = data
	s.mu.Unlock()
	return nil
}

func persistJSON(path string, data []byte) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".mana-settings-*")
	if e != nil {
		return e
	}
	name := f.Name()
	defer os.Remove(name)
	if _, e = f.Write(data); e == nil {
		e = f.Sync()
	}
	closeErr := f.Close()
	if e == nil {
		e = closeErr
	}
	if e != nil {
		return e
	}
	return os.Rename(name, path)
}
