// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Undo-parent/shallow checks derive from internal/git/git.go UndoCommit at
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA adds pinned metadata,
// index-only enumeration and expected-old-value ref movement.
package git

import (
	"errors"
	"strings"
)

// StagedPaths lists index changes without enumerating working files outside
// the selected folder. Commit always consumes the repository's entire index.
func (r *Repo) StagedPaths() ([]string, error) {
	out, e := r.run(nil, "diff", "--cached", "--no-renames", "--name-only", "-z", "--")
	if e != nil {
		return nil, e
	}
	var paths []string
	for _, rel := range strings.Split(string(out), "\x00") {
		if rel != "" {
			paths = append(paths, r.Abs(rel))
		}
	}
	return paths, nil
}
func (r *Repo) HasUnmerged() (bool, error) {
	out, e := r.run(nil, "ls-files", "--unmerged", "-z")
	return len(out) != 0, e
}

// MoveHead uses Git's expected-old-value check, retaining symbolic HEAD on a
// branch. A deleted initial branch remains an unborn branch, not detached.
func (r *Repo) MoveHead(expected, target, branch string) error {
	head, current, e := r.HeadAndBranch()
	if e != nil {
		return e
	}
	if head != expected || current != branch {
		return errors.New("HEAD or branch changed; refresh")
	}
	ref := "HEAD"
	args := []string{"update-ref"}
	if branch != "" {
		ref = "refs/heads/" + branch
	} else {
		args = append(args, "--no-deref")
	}
	if target == "" {
		if branch == "" {
			return errors.New("cannot make a detached HEAD unborn")
		}
		args = append(args, "-d", ref, expected)
	} else {
		args = append(args, ref, target, expected)
	}
	_, e = r.run(nil, args...)
	return e
}

func (r *Repo) ParentAndMessage() (parent, message string, err error) {
	head, _, e := r.HeadAndBranch()
	if e != nil {
		return "", "", e
	}
	return r.ParentAndMessageAt(head)
}
func (r *Repo) ParentAndMessageAt(head string) (parent, message string, err error) {
	if head == "" {
		return "", "", errors.New("there is no commit")
	}
	out, e := r.run(nil, "log", "-1", "--format=%P%x00%B", head, "--")
	if e != nil {
		return "", "", e
	}
	parents, body, ok := strings.Cut(string(out), "\x00")
	if !ok {
		return "", "", errors.New("invalid commit metadata")
	}
	fields := strings.Fields(parents)
	if len(fields) > 0 {
		return fields[0], strings.TrimSpace(body), nil
	}
	shallow, e := r.run(nil, "rev-parse", "--is-shallow-repository")
	if e != nil {
		return "", "", e
	}
	if strings.TrimSpace(string(shallow)) != "false" {
		return "", "", errors.New("the last commit's parent is absent from this shallow clone")
	}
	return "", strings.TrimSpace(body), nil
}
func (r *Repo) CommitMessage() (string, error) {
	out, e := r.run(nil, "log", "-1", "--format=%B", "HEAD", "--")
	return strings.TrimSpace(string(out)), e
}
