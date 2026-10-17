// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mode validation follows the imported Mayoi Git file operations; MANA adds
// a regular-file and recovery-size boundary before source worktree discard.
package git

import (
	"bytes"
	"errors"
	"mana/internal/mayoi/remote"
	"os"
	"runtime"
	"strconv"
	"strings"
)

func (r *Repo) CheckRegularIndexFile(path string, limit int64) error {
	_, _, e := r.regularIndexFile(path, limit)
	return e
}

func (r *Repo) regularIndexFile(path string, limit int64) (string, string, error) {
	if !r.Contains(path) {
		return "", "", errors.New("file is outside repository")
	}
	out, e := r.run(nil, "--literal-pathspecs", "ls-files", "--stage", "-z", "--", r.Rel(path))
	if e != nil {
		return "", "", e
	}
	records := bytes.Split(bytes.TrimSuffix(out, []byte{0}), []byte{0})
	if len(records) != 1 {
		return "", "", errors.New("resolve the unmerged index first")
	}
	header, name, ok := bytes.Cut(records[0], []byte{'\t'})
	f := strings.Fields(string(header))
	if !ok || len(f) != 3 || f[2] != "0" || string(name) != r.Rel(path) || (f[0] != "100644" && f[0] != "100755") || strings.Trim(f[1], "0") == "" {
		return "", "", errors.New("revert requires a regular file already in the index")
	}
	size, e := r.run(nil, "cat-file", "-s", f[1])
	if e != nil {
		return "", "", e
	}
	n, e := strconv.ParseInt(strings.TrimSpace(string(size)), 10, 64)
	if e != nil || n < 0 || n > limit {
		return "", "", errors.New("index file exceeds recovery size limit")
	}
	return f[0], f[1], nil
}

// CheckoutIndexFile uses native checkout filters, as MANA's existing session
// wholeFileTarget does, before any working-file publication.
func (r *Repo) CheckoutIndexFile(path string, limit int64) ([]byte, os.FileMode, error) {
	mode, id, e := r.regularIndexFile(path, limit)
	if e != nil {
		return nil, 0, e
	}
	data, e := r.run(nil, "cat-file", "--filters", "--path="+r.Rel(path), id)
	if e != nil {
		return nil, 0, e
	}
	if int64(len(data)) > limit {
		return nil, 0, errors.New("filtered index file exceeds recovery size limit")
	}
	perm := os.FileMode(0644)
	if mode == "100755" {
		perm = 0755
	}
	if runtime.GOOS == "windows" && !remote.Is(r.Root) {
		perm = 0666
	}
	return data, perm, nil
}
