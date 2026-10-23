// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff
// cmd/mayoi/diffview.go refreshDiffFile's working submodule branch.
package main

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"mana/internal/mayoi/git"
	"mana/internal/mayoi/vfs"
	"mana/internal/physicalpath"
)

func readSCMWorkSubproject(root string, repo *git.Repo, path string, dirty bool) (string, bool, error) {
	info, err := vfs.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", false, errors.New("submodule worktree is not an unredirected directory")
	}
	// ResolvePath already validates remote parents and the final link. Local
	// Windows junctions need a physical final-directory check as well.
	if !vfs.IsRemote(path) {
		realRoot, err := physicalpath.Resolve(root)
		if err != nil {
			return "", false, err
		}
		realPath, err := physicalpath.Resolve(path)
		if err != nil {
			return "", false, err
		}
		want, err := filepath.Rel(root, path)
		if err != nil || !filepath.IsLocal(want) {
			return "", false, errors.New("submodule leaves selected folder")
		}
		got, err := filepath.Rel(realRoot, realPath)
		if err != nil {
			return "", false, err
		}
		same := got == want
		if runtime.GOOS == "windows" {
			same = strings.EqualFold(got, want)
		}
		if !same {
			return "", false, errors.New("submodule worktree was redirected")
		}
	}
	return repo.WorkSubproject(path, dirty)
}
