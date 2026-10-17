package git

import (
	"errors"
	"os/exec"
	"strings"
)

// WorkingHash hashes saved file bytes without applying filters or writing an
// object. Git streams the file, so staging protection need not load a large
// working file into the editor's text preview or recovery snapshot.
func (r *Repo) WorkingHash(path string) (string, error) {
	if !r.Contains(path) {
		return "", errors.New("file is outside repository")
	}
	out, e := r.run(nil, "hash-object", "--no-filters", "--", r.Rel(path))
	if e != nil {
		return "", e
	}
	id := strings.TrimSpace(string(out))
	if len(id) != 40 && len(id) != 64 {
		return "", errors.New("invalid working file hash")
	}
	return id, nil
}

// CheckIndex asks Git to parse the selected index before an undo publishes it.
func (r *Repo) CheckIndex() error {
	_, e := r.run(nil, "ls-files", "--stage", "-z")
	return e
}

// HeadAndBranch reads metadata without enumerating a large ancestor worktree.
// Only Git's explicit missing/detached exit status is treated as absence.
func (r *Repo) HeadAndBranch() (string, string, error) {
	missing := func(e error) bool { var exit *exec.ExitError; return errors.As(e, &exit) && exit.ExitCode() == 1 }
	head, e := r.run(nil, "rev-parse", "--verify", "-q", "HEAD")
	if e != nil && !missing(e) {
		return "", "", e
	}
	ref, e := r.run(nil, "symbolic-ref", "-q", "HEAD")
	if e != nil && !missing(e) {
		return "", "", e
	}
	return strings.TrimSpace(string(head)), strings.TrimPrefix(strings.TrimSpace(string(ref)), "refs/heads/"), nil
}
