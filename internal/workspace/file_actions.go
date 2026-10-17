// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// MANA transaction adapter. Git commands follow Mayoi internal/git/git.go
// Stage/Unstage/Discard at 119343b4458453c0a52f9bce8238fc5903cd9eff (MIT).
// Publication, checkpointing and ownership use the existing hunk transaction.
package workspace

import (
	"bytes"
	"errors"
	"fmt"
	"mana/internal/mayoi/hunks"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
)

func prepareFileIndex(run func([]byte, ...string) ([]byte, error), r HunkRequest, text []byte) error {
	if !r.Whole {
		return hunks.StageText(run, r.Path, string(text))
	}
	var e error
	rel := r.Path
	if rel == "" {
		rel = "."
	}
	if r.Action == "Stage" {
		_, e = run(nil, "--literal-pathspecs", "add", "-A", "--", rel)
	} else {
		_, e = run(nil, "--literal-pathspecs", "restore", "--staged", "--", rel)
	}
	return e
}

// Whole-file operations do not decode text: binary contents, EOF changes,
// additions and deletions keep their exact bytes. Existing snapshot limits and
// regular-file ownership rules still apply.
func wholeFileTarget(v *Session, cur Snapshot, r HunkRequest) (File, bool, error) {
	if r.Action == "Stage" {
		f, ok := cur.Files[r.Path]
		if ok {
			return f, true, nil
		}
	}
	tree := cur.Index
	if r.Action == "Unstage" {
		tree = cur.Head
	}
	out, e := Git(v.Dir, "--literal-pathspecs", "ls-tree", "-z", tree, "--", r.Path)
	if e != nil {
		return File{}, false, e
	}
	if len(out) == 0 {
		if r.Action == "Stage" {
			return File{}, false, errors.New("file is absent from both index and worktree")
		}
		if r.Action == "Revert" {
			if _, exists := cur.Files[r.Path]; !exists {
				return File{}, false, errors.New("file no longer exists")
			}
		}
		return File{}, false, nil
	}
	header, _, ok := bytes.Cut(out, []byte{'\t'})
	fields := strings.Fields(string(header))
	if !ok || len(fields) != 3 || (fields[0] != "100644" && fields[0] != "100755") {
		return File{}, false, errors.New("whole-file action requires a regular Git file")
	}
	if r.Action != "Revert" {
		return File{}, true, nil
	}
	size, e := Git(v.Dir, "cat-file", "-s", fields[2])
	if e != nil {
		return File{}, false, e
	}
	n, e := strconv.ParseInt(strings.TrimSpace(string(size)), 10, 64)
	if e != nil || n < 0 || n > 16<<20 {
		return File{}, false, errors.New("whole-file target exceeds 16 MiB recovery limit")
	}
	data, e := Git(v.Dir, "cat-file", "--filters", "--path="+r.Path, tree+":"+r.Path)
	if e != nil {
		return File{}, false, e
	}
	if len(data) > 16<<20 {
		return File{}, false, errors.New("filtered whole-file target exceeds 16 MiB recovery limit")
	}
	if r.Action == "Revert" {
		total := len(data)
		for name, f := range cur.Files {
			if name != r.Path {
				total += len(f.Data)
			}
		}
		if total > 64<<20 {
			return File{}, false, errors.New("restored worktree exceeds 64 MiB recovery limit")
		}
	}
	mode := uint32(0644)
	if fields[0] == "100755" {
		mode = 0755
	}
	if runtime.GOOS == "windows" && !remote.Is(v.Dir) {
		mode = 0666
	}
	return File{Data: data, Mode: mode}, true, nil
}

func writeWholeTarget(target string, files map[string]File, rel string) error {
	f, exists := files[rel]
	if !exists {
		// Absence already matches the target. Do not turn a successful no-op into
		// an error, or recursively remove a concurrently created directory.
		e := fileRemove(target)
		if os.IsNotExist(e) {
			return nil
		}
		return e
	}
	if e := vfs.MkdirAll(filepath.Dir(target)); e != nil {
		return e
	}
	if e := fileWrite(target, f.Data, os.FileMode(f.Mode)); e != nil {
		return e
	}
	if e := fileChmod(target, os.FileMode(f.Mode)); e != nil {
		return fmt.Errorf("restore file mode: %w", e)
	}
	return nil
}
