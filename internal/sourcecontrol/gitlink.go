// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Publication reuses pinned Mayoi git.Repo.Stage/Unstage. This directory
// guard extends MANA's existing source index transaction path protection.
package sourcecontrol

import (
	"errors"
	"path/filepath"
	"runtime"
	"strings"

	"mana/internal/mayoi/vfs"
	"mana/internal/physicalpath"
)

// inspect already validates parents via workspace.ResolvePath. Its remote
// branch rejects the final link too; local junctions need the final identity.
func validateGitlinkDirectory(scope, file string) error {
	if vfs.IsRemote(file) {
		return nil
	}
	root, err := physicalpath.Resolve(scope)
	if err != nil {
		return err
	}
	actual, err := physicalpath.Resolve(file)
	if err != nil {
		return err
	}
	want, err := filepath.Rel(scope, file)
	if err != nil || !filepath.IsLocal(want) || want == "." {
		return errors.New("submodule leaves selected folder")
	}
	got, err := filepath.Rel(root, actual)
	if err != nil {
		return err
	}
	same := got == want
	if runtime.GOOS == "windows" {
		same = strings.EqualFold(got, want)
	}
	if !same {
		return errors.New("submodule worktree was redirected")
	}
	return nil
}
