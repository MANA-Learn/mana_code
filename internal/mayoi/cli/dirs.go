// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi internal/cli/cli.go Dirs/ShellPath at the fixed UPSTREAM pin.
package cli

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

func Dirs(home string, path []string) []string {
	local := filepath.Join(home, ".local", "bin")
	if slices.Contains(path, local) {
		return []string{local, "/usr/local/bin"}
	}
	return []string{"/usr/local/bin"}
}
func ShellPath() []string {
	path := filepath.SplitList(os.Getenv("PATH"))
	sh := os.Getenv("SHELL")
	if sh == "" {
		sh = "/bin/zsh"
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	const mark = "MANA_PATH="
	out, _ := exec.CommandContext(ctx, sh, "-ilc", `echo "`+mark+`$PATH"`).Output()
	for line := range strings.Lines(string(out)) {
		if p, ok := strings.CutPrefix(strings.TrimSpace(line), mark); ok {
			path = append(path, filepath.SplitList(p)...)
		}
	}
	for i, p := range path {
		path[i] = filepath.Clean(p)
	}
	return path
}
