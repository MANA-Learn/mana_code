// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi internal/cli/cli.go Install/write/Uninstall/shellQuote at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA targets its executable and
// existing single-instance transport, retaining foreign-command protection.
package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const ScriptMark = "# Installed by MANA Code: File > Install 'mana' Command."

var ErrCanceled = errors.New("canceled")

func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
func Script(executable string) string {
	return "#!/bin/sh\n" + ScriptMark + "\nnohup " + shellQuote(executable) + " \"$@\" </dev/null >/dev/null 2>&1 &\n"
}
func ownedCommand(path string) (bool, error) {
	info, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if !info.Mode().IsRegular() {
		return false, fmt.Errorf("%s is not a regular command file", path)
	}
	if info.Size() > 1<<20 {
		return false, fmt.Errorf("%s is another program's command", path)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return false, err
	}
	return strings.Contains(string(data), "\n"+ScriptMark+"\n"), nil
}
func Install(dirs []string, executable string) (string, error) {
	if !filepath.IsAbs(executable) {
		return "", errors.New("CLI target must be an absolute executable path")
	}
	var last error = errors.New("no CLI installation directory")
	for _, dir := range dirs {
		path := filepath.Join(dir, "mana")
		owned, err := ownedCommand(path)
		if err != nil {
			return "", err
		}
		if _, err = os.Lstat(path); err == nil && !owned {
			return "", fmt.Errorf("%s is another program's command", path)
		}
		if err = os.MkdirAll(dir, 0755); err != nil {
			last = err
			continue
		}
		f, err := os.CreateTemp(dir, ".mana-cli-*")
		if err != nil {
			last = err
			continue
		}
		name := f.Name()
		_, err = f.WriteString(Script(executable))
		if err == nil {
			err = f.Chmod(0755)
		}
		if e := f.Close(); err == nil {
			err = e
		}
		if err == nil {
			if info, e := os.Lstat(path); e == nil {
				ok, check := ownedCommand(path)
				if check != nil || !ok || !info.Mode().IsRegular() {
					err = fmt.Errorf("CLI destination changed before installation")
				}
			}
		}
		if err == nil {
			err = os.Rename(name, path)
		}
		os.Remove(name)
		if err == nil {
			return path, nil
		}
		last = err
	}
	return "", last
}
func Uninstall(dirs []string) ([]string, error) {
	var removed []string
	for _, dir := range dirs {
		path := filepath.Join(dir, "mana")
		owned, err := ownedCommand(path)
		if err != nil {
			return removed, err
		}
		if !owned {
			continue
		}
		if err = os.Remove(path); err != nil {
			return removed, err
		}
		removed = append(removed, path)
	}
	return removed, nil
}
