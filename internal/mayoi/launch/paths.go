// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extracted from Mayoi cmd/mayoi/main.go argPaths/splitPaths at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. Exported for the MANA launcher.
package launch

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func ArgPaths(args []string, wd string) []string {
	var paths []string
	for _, arg := range args {
		if arg == "" || strings.HasPrefix(arg, "-") {
			continue
		}
		if !filepath.IsAbs(arg) {
			arg = filepath.Join(wd, arg)
		}
		paths = append(paths, arg)
	}
	return paths
}
func SplitPaths(paths []string) (folders, files []string) {
	for _, p := range paths {
		info, err := os.Stat(p)
		switch p = filepath.Clean(p); {
		case err != nil:
		case info.IsDir():
			if !slices.Contains(folders, p) {
				folders = append(folders, p)
			}
		case info.Mode().IsRegular():
			files = append(files, p)
		}
	}
	return
}
