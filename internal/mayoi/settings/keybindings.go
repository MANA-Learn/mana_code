package settings

import (
	"fmt"
	"mana/internal/mayoi/keymap"
	"strings"
)

// PersistKeybindings shares the settings atomic writer, keeping JSONC bytes
// intact. Invalid rules never replace an existing shortcut configuration.
func (s *Settings) PersistKeybindings(data []byte) error {
	km, e := keymap.Parse(data)
	if e != nil {
		return e
	}
	if len(km.Errors) > 0 {
		return fmt.Errorf("%s", strings.Join(km.Errors, "; "))
	}
	path := keymap.Path(s.Path())
	if path == "" {
		return fmt.Errorf("no settings directory")
	}
	return persistJSON(path, data)
}
