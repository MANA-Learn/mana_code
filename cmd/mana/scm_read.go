package main

import (
	"bytes"
	"errors"
	"fmt"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

// readSCMSelection pins Git sides to immutable object IDs. The working side
// contains saved bytes; dirty editor documents are never replaced or staged.
func readSCMSelection(root string, repo *git.Repo, head string, choice scmChoice) ([]review.Input, string, error) {
	if e := repo.Context().Err(); e != nil {
		return nil, "", e
	}
	if choice.all {
		status, e := repo.StatusWithin(root)
		if e != nil {
			return nil, "", e
		}
		groups := groupStatus(status)
		var out []review.Input
		total := 0
		for group, entries := range groups {
			for _, entry := range entries {
				if e := repo.Context().Err(); e != nil {
					return nil, "", e
				}
				if !pathWithin(root, entry.Path) {
					continue
				}
				layer := "Unstaged"
				if scmGroup(group) == groupStaged {
					layer = "Staged"
				}
				if scmGroup(group) == groupMerge {
					layer = "Merge"
				}
				if len(out) >= 2000 {
					out = append(out, review.Input{Path: "[preview limit]", Note: "More than 2000 changed file versions; remaining entries omitted", Layer: layer})
					return out, "All changes · Staged and unstaged · saved files", nil
				}
				if total >= 8<<20 {
					rel, _ := filepath.Rel(root, entry.Path)
					out = append(out, review.Input{Path: filepath.ToSlash(rel), Note: "Text exceeds 8 MiB preview limit", Layer: layer})
					continue
				}
				inputs, _, e := readSCMSelection(root, repo, status.Head, scmChoice{entry: &entry, group: scmGroup(group)})
				if e != nil {
					return nil, "", e
				}
				for _, in := range inputs {
					in.Layer = layer
					if total+len(in.Old)+len(in.New) > 8<<20 {
						in.Old, in.New = "", ""
						in.Note = "Text exceeds 8 MiB preview limit"
						total = 8 << 20
					}
					total += len(in.Old) + len(in.New)
					out = append(out, in)
				}
			}
		}
		return out, "All changes · Staged and unstaged · saved files", nil
	}
	if choice.commit != nil {
		cm := *choice.commit
		files, e := repo.CommitFiles(cm)
		if e != nil {
			return nil, "", e
		}
		parent := ""
		if len(cm.Parents) > 0 {
			parent = cm.Parents[0]
		}
		var out []review.Input
		total := 0
		for _, file := range files {
			if e := repo.Context().Err(); e != nil {
				return nil, "", e
			}
			if !pathWithin(root, file.Path) {
				continue
			}
			if len(out) >= 2000 {
				out = append(out, review.Input{Path: "[preview limit]", Note: "More than 2000 changed files; remaining files omitted"})
				break
			}
			old := file.Path
			if file.Orig != "" {
				old = file.Orig
			}
			in := readSCMInput(root, repo, old, file.Path, parent, cm.Hash, false)
			if total+len(in.Old)+len(in.New) > 8<<20 {
				in.Old, in.New = "", ""
				in.Note = "Commit text exceeds 8 MiB preview limit"
			}
			total += len(in.Old) + len(in.New)
			out = append(out, in)
		}
		return out, fmt.Sprintf("Commit %s · %s", cm.Short(), cm.Subject), nil
	}
	if choice.entry == nil {
		return nil, "", nil
	}
	entry := *choice.entry
	rel, e := filepath.Rel(root, entry.Path)
	if e != nil {
		return nil, "", e
	}
	if entry.Conflicted() {
		return []review.Input{{Path: filepath.ToSlash(rel), Note: "Merge conflict; open the working file to inspect conflict markers."}}, "Merge Changes", nil
	}
	if entry.Submodule() {
		return []review.Input{{Path: filepath.ToSlash(rel), Note: "Submodule; open its own folder to review internal changes."}}, "Submodule", nil
	}
	old, newer := "", ""
	oldPath := entry.Path
	working := choice.group != groupStaged
	label := "Untracked · Working tree · saved files"
	if !entry.Untracked() {
		// Resolve each index blob directly; write-tree can update index cache
		// metadata and must not run just to open a read-only source preview.
		index := "@index"
		if choice.group == groupStaged {
			old, newer = head, index
			label = "Staged · HEAD ← → Index"
			if entry.Orig != "" {
				oldPath = entry.Orig
			}
		} else {
			old = index
			label = "Unstaged · Index ← → Working tree · saved files"
		}
	}
	return []review.Input{readSCMInput(root, repo, oldPath, entry.Path, old, newer, working)}, label, nil
}

func readSCMInput(root string, repo *git.Repo, oldPath, newPath, oldRev, newRev string, working bool) review.Input {
	rel, e := filepath.Rel(root, newPath)
	in := review.Input{Path: filepath.ToSlash(rel)}
	if e != nil || !pathWithin(root, newPath) {
		in.Note = "File is outside the selected folder"
		return in
	}
	if _, e = workspace.ResolvePath(root, in.Path); e != nil {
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
		return repo.ReadBlob(rev, path, 2<<20)
	}
	old, exists, e := readGit(oldRev, oldPath)
	in.OldExists = exists
	if e != nil {
		in.Note = e.Error()
		return in
	}
	var newer []byte
	if working {
		info, err := vfs.Lstat(newPath)
		switch {
		case errors.Is(err, os.ErrNotExist):
		case err != nil:
			e = err
		case !info.Mode().IsRegular():
			e = errors.New("Non-regular file; text preview omitted")
		case info.Size() > 2<<20:
			e = errors.New("File exceeds 2 MiB text preview limit")
		default:
			in.NewExists = true
			newer, e = vfs.ReadFileLimit(newPath, 2<<20)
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
	if bytes.Count(old, []byte("\n")) > 20000 || bytes.Count(newer, []byte("\n")) > 20000 {
		in.Note = "File exceeds 20,000-line preview limit"
		return in
	}
	in.Old, in.New = strings.ReplaceAll(string(old), "\r\n", "\n"), strings.ReplaceAll(string(newer), "\r\n", "\n")
	return in
}
