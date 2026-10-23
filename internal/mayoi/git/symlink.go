// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff git.go
// StageText's hash-object/update-index sequence for opaque link bytes.
package git

import (
	"errors"
	"strings"
)

func (r *Repo) IndexGitlink(path string) bool { return r.gitlink("", path) != "" }

// StageSymlink changes only this Repo's selected index. Its caller owns path
// validation, transaction locking and recovery; target bytes are never read.
func (r *Repo) StageSymlink(path, target string) error {
	if !r.Contains(path) || strings.IndexByte(target, 0) >= 0 {
		return errors.New("invalid symlink entry")
	}
	// Symlink blobs are literal bytes, without regular-file clean filters.
	id, err := r.run([]byte(target), "hash-object", "-w", "--stdin")
	if err != nil {
		return err
	}
	_, err = r.run(nil, "update-index", "--add", "--cacheinfo", "120000,"+strings.TrimSpace(string(id))+","+r.Rel(path))
	return err
}
