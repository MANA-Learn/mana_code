//go:build windows

package cli

import (
	"errors"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"path/filepath"
	"unsafe"
)

type userPathStore struct {
	keyName string
	notify  bool
}

func (s userPathStore) key() string {
	if s.keyName != "" {
		return s.keyName
	}
	return `Environment`
}

func (s userPathStore) Read() (PathValue, error) {
	k, err := registry.OpenKey(registry.CURRENT_USER, s.key(), registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return PathValue{Expand: true}, nil
	}
	if err != nil {
		return PathValue{}, err
	}
	defer k.Close()
	text, kind, err := k.GetStringValue("Path")
	if errors.Is(err, registry.ErrNotExist) {
		return PathValue{Expand: true}, nil
	}
	if err != nil {
		return PathValue{}, err
	}
	return PathValue{text, kind == registry.EXPAND_SZ}, nil
}
func (s userPathStore) Write(value PathValue) error {
	k, _, err := registry.CreateKey(registry.CURRENT_USER, s.key(), registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer k.Close()
	if value.Expand {
		err = k.SetExpandStringValue("Path", value.Text)
	} else {
		err = k.SetStringValue("Path", value.Text)
	}
	if err == nil && s.notify {
		message, _ := windows.UTF16PtrFromString("Environment")
		var result uintptr
		windows.NewLazySystemDLL("user32.dll").NewProc("SendMessageTimeoutW").Call(0xffff, 0x001a, 0, uintptr(unsafe.Pointer(message)), 2, 1000, uintptr(unsafe.Pointer(&result)))
	}
	return err
}
func InstallSystem(executable, configDir string) (string, error) {
	r, err := InstallPath(userPathStore{notify: true}, filepath.Join(configDir, "cli-command.json"), executable)
	return r.Directory, err
}
func UninstallSystem(configDir string) ([]string, error) {
	r, err := UninstallPath(userPathStore{notify: true}, filepath.Join(configDir, "cli-command.json"))
	if err != nil || r.Directory == "" || !r.Changed {
		return nil, err
	}
	return []string{r.Directory}, nil
}
