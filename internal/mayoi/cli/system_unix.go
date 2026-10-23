//go:build darwin || linux

// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Elevation adapts pinned Mayoi internal/cli/cli.go runAsAdmin/writeAsAdmin.
package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

func elevate(args ...string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		quoted := make([]string, len(args))
		for i, arg := range args {
			quoted[i] = shellQuote(arg)
		}
		script := `do shell script "` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(strings.Join(quoted, " ")) + `" with administrator privileges`
		cmd = exec.CommandContext(ctx, "osascript", "-e", script)
	} else {
		cmd = exec.CommandContext(ctx, "pkexec", args...)
	}
	out, err := cmd.CombinedOutput()
	if err != nil {
		if strings.Contains(string(out), "(-128)") || cmd.ProcessState != nil && cmd.ProcessState.ExitCode() == 126 {
			return ErrCanceled
		}
		return fmt.Errorf("CLI installation: %s: %w", strings.TrimSpace(string(out)), err)
	}
	return nil
}
func InstallSystem(executable, configDir string) (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	dirs := Dirs(home, ShellPath())
	path, err := Install(dirs, executable)
	if err == nil || !errors.Is(err, os.ErrPermission) {
		return path, err
	}
	dir := dirs[len(dirs)-1]
	path = filepath.Join(dir, "mana")
	if _, e := os.Lstat(path); e == nil {
		owned, check := ownedCommand(path)
		if check != nil || !owned {
			return "", errors.New("another program owns the mana command")
		}
	}
	f, err := os.CreateTemp("", "mana-cli-*")
	if err != nil {
		return "", err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(Script(executable))
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		return "", err
	}
	if runtime.GOOS == "darwin" {
		err = elevate("/bin/sh", "-c", "/bin/mkdir -p "+shellQuote(dir)+" && /usr/bin/install -m 755 "+shellQuote(f.Name())+" "+shellQuote(path))
	} else {
		err = elevate("/usr/bin/install", "-D", "-m", "755", f.Name(), path)
	}
	if err != nil {
		return "", err
	}
	return path, nil
}
func UninstallSystem(configDir string) ([]string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}
	var removed []string
	for _, dir := range []string{filepath.Join(home, ".local", "bin"), "/usr/local/bin"} {
		paths, err := Uninstall([]string{dir})
		removed = append(removed, paths...)
		if errors.Is(err, os.ErrPermission) {
			path := filepath.Join(dir, "mana")
			owned, check := ownedCommand(path)
			if check != nil || !owned {
				return removed, check
			}
			err = elevate("/bin/rm", "-f", path)
			if err == nil {
				removed = append(removed, path)
			}
		}
		if err != nil {
			return removed, err
		}
	}
	return removed, nil
}
