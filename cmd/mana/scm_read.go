package main

import (
	"bytes"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func readSCMInput(root string, repo *git.Repo, oldPath, newPath, oldRev, newRev string, working bool) review.Input {
	return readSCMVersion(root, repo, oldPath, newPath, oldRev, newRev, working, nil, 2<<20, 20000)
}

// The lazy working-tree reader uses a frozen editor snapshot when available;
// historical/index sides retain their pinned Git contents. Conversion is off UI.
func readSCMVersion(root string, repo *git.Repo, oldPath, newPath, oldRev, newRev string, working bool, snapshot *ui.TextSnapshot, limit int64, lineLimit int) review.Input {
	return readSCMEntry(root, repo, oldPath, newPath, oldRev, newRev, working, snapshot, limit, lineLimit, nil)
}

// Working submodules follow pinned Mayoi diffview.go refreshDiffFile; Git sides
// retain MANA's bounded reader and the original comparison's immutable IDs.
func readSCMEntry(root string, repo *git.Repo, oldPath, newPath, oldRev, newRev string, working bool, snapshot *ui.TextSnapshot, limit int64, lineLimit int, entry *git.Entry) review.Input {
	rel, e := filepath.Rel(root, newPath)
	in := review.Input{Path: filepath.ToSlash(rel)}
	if e != nil || !pathWithin(root, newPath) {
		in.Note = "File is outside the selected folder"
		return in
	}
	if _, e = workspace.ResolveEntryPath(root, in.Path); e != nil {
		in.Note = e.Error()
		return in
	}
	readGit := func(rev, path string) ([]byte, bool, error) {
		if rev == "" {
			return nil, false, nil
		}
		if rev == "@index" {
			rev = ""
		}
		return repo.ReadBlob(rev, path, limit)
	}
	old, exists, e := readGit(oldRev, oldPath)
	in.OldExists = exists
	if e != nil {
		in.Note = e.Error()
		return in
	}
	var newer []byte
	if working && snapshot != nil {
		if int64(snapshot.ByteLen()) > limit {
			e = fmt.Errorf("Buffer exceeds %d MiB text preview limit", limit>>20)
		} else {
			newer, in.NewExists = []byte(snapshot.String()), true
		}
	} else if working && entry != nil && entry.Submodule() {
		var text string
		text, in.NewExists, e = readSCMWorkSubproject(root, repo, newPath, entry.Dirty())
		newer = []byte(text)
		if e == nil && int64(len(newer)) > limit {
			e = fmt.Errorf("Submodule exceeds %d-byte preview limit", limit)
		}
	} else if working {
		info, err := vfs.Lstat(newPath)
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			e = err
		case info.Mode()&os.ModeSymlink != 0:
			var target string
			target, e = vfs.ReadlinkContext(repo.Context(), newPath)
			if e == nil && int64(len(target)) > limit {
				e = fmt.Errorf("Symlink exceeds %d-byte preview limit", limit)
			}
			newer, in.NewExists = []byte(target), e == nil
		case !info.Mode().IsRegular():
			e = errors.New("Non-regular file; text preview omitted")
		case info.Size() > limit:
			e = fmt.Errorf("File exceeds %d MiB text preview limit", limit>>20)
		default:
			in.NewExists = true
			newer, e = vfs.ReadFileLimit(newPath, limit)
		}
	} else {
		newer, in.NewExists, e = readGit(newRev, newPath)
	}
	if e != nil {
		in.Note = e.Error()
		return in
	}
	if bytes.IndexByte(old, 0) >= 0 || bytes.IndexByte(newer, 0) >= 0 || !utf8.Valid(old) || !utf8.Valid(newer) {
		in.Note = "Binary or non-UTF-8 file; text preview omitted"
		return in
	}
	if lineLimit > 0 && (bytes.Count(old, []byte("\n")) > lineLimit || bytes.Count(newer, []byte("\n")) > lineLimit) {
		in.Note = "File exceeds 20,000-line preview limit"
		return in
	}
	in.Old, in.New = strings.ReplaceAll(string(old), "\r\n", "\n"), strings.ReplaceAll(string(newer), "\r\n", "\n")
	if working && snapshot != nil && in.OldExists && in.NewExists && in.Old == in.New {
		in.Note = "Open editor buffer matches the index."
	}
	return in
}
