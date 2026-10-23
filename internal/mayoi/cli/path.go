// SPDX-License-Identifier: MIT
// MANA's Windows adaptation: the official MANA.exe already supplies the mana
// command. Add its directory to the user's PATH without copying the binary.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type PathValue struct {
	Text   string
	Expand bool
}
type PathStore interface {
	Read() (PathValue, error)
	Write(PathValue) error
}
type receipt struct {
	Mark, Directory string
	Added           bool
}
type PathResult struct {
	Directory string
	Changed   bool
}

func sameDir(a, b string) bool {
	return strings.EqualFold(filepath.Clean(strings.Trim(a, "\"")), filepath.Clean(strings.Trim(b, "\"")))
}
func hasDir(path, dir string) bool {
	for _, p := range strings.Split(path, ";") {
		if p != "" && sameDir(p, dir) {
			return true
		}
	}
	return false
}
func removeDir(path, dir string) string {
	parts := strings.Split(path, ";")
	for i := len(parts) - 1; i >= 0; i-- {
		if parts[i] != "" && sameDir(parts[i], dir) {
			return strings.Join(append(parts[:i], parts[i+1:]...), ";")
		}
	}
	return path
}
func readReceipt(path string) (*receipt, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > 16384 {
		return nil, errors.New("CLI receipt is not a regular MANA file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r receipt
	if json.Unmarshal(data, &r) != nil || r.Mark != ScriptMark || r.Directory == "" {
		return nil, errors.New("CLI receipt belongs to another program")
	}
	return &r, nil
}
func writeReceipt(path string, r *receipt) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".mana-cli-receipt-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(r)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
func InstallPath(store PathStore, receiptPath, executable string) (PathResult, error) {
	if !filepath.IsAbs(executable) || !strings.EqualFold(filepath.Base(executable), "MANA.exe") {
		return PathResult{}, errors.New("install the command from the official MANA.exe distribution")
	}
	info, err := os.Stat(executable)
	if err != nil || !info.Mode().IsRegular() {
		return PathResult{}, fmt.Errorf("CLI executable is unavailable")
	}
	dir := filepath.Dir(executable)
	if strings.ContainsAny(dir, ";\r\n") {
		return PathResult{}, errors.New("application directory cannot be represented in PATH")
	}
	old, err := readReceipt(receiptPath)
	if err != nil {
		return PathResult{}, err
	}
	value, err := store.Read()
	if err != nil {
		return PathResult{}, err
	}
	next := value
	added := false
	if old != nil && old.Added && sameDir(old.Directory, dir) && hasDir(next.Text, dir) {
		added = true
	}
	if old != nil && old.Added && !sameDir(old.Directory, dir) {
		next.Text = removeDir(next.Text, old.Directory)
	}
	if !hasDir(next.Text, dir) {
		if next.Text != "" {
			next.Text += ";"
		}
		next.Text += dir
		added = true
	}
	r := &receipt{ScriptMark, dir, added}
	if err = writeReceipt(receiptPath, r); err != nil {
		return PathResult{}, err
	}
	if next != value {
		current, check := store.Read()
		if check != nil {
			err = check
		} else if current != value {
			err = errors.New("PATH changed during installation; retry")
		}
		if err == nil {
			err = store.Write(next)
		}
		if err != nil {
			var rollback error
			current, check := readReceipt(receiptPath)
			if check != nil || current == nil || *current != *r {
				rollback = errors.New("CLI ownership changed; receipt was retained")
			} else if old == nil {
				rollback = os.Remove(receiptPath)
			} else {
				rollback = writeReceipt(receiptPath, old)
			}
			return PathResult{}, errors.Join(err, rollback)
		}
	}
	return PathResult{dir, next != value}, nil
}
func UninstallPath(store PathStore, receiptPath string) (PathResult, error) {
	r, err := readReceipt(receiptPath)
	if err != nil || r == nil {
		return PathResult{}, err
	}
	value, err := store.Read()
	if err != nil {
		return PathResult{}, err
	}
	next := value
	if r.Added {
		next.Text = removeDir(next.Text, r.Directory)
	}
	if next != value {
		current, err := store.Read()
		if err != nil {
			return PathResult{}, err
		}
		if current != value {
			return PathResult{}, errors.New("PATH changed during uninstall; retry")
		}
		if err = store.Write(next); err != nil {
			return PathResult{}, err
		}
	}
	current, err := readReceipt(receiptPath)
	if err != nil {
		return PathResult{}, err
	}
	if current == nil || *current != *r {
		return PathResult{}, errors.New("CLI ownership changed during uninstall; receipt was retained")
	}
	if err = os.Remove(receiptPath); err != nil {
		return PathResult{}, err
	}
	return PathResult{r.Directory, next != value}, nil
}
