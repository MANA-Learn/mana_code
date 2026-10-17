package sourcecontrol

import (
	"errors"
	"fmt"
	"mana/internal/mayoi/git"
	"path/filepath"
)

// BranchPlan binds an operation to the repository, HEAD and index reviewed.
// Recovery records are evidence for manual recovery; switching back is not
// advertised as an automatic undo of subsequent working-file edits.
type BranchPlan struct {
	root, dir, head, branch, name string
	create                        bool
	index                         image
}

func (m *Manager) PreviewBranch(r *git.Repo, name string, create bool) (BranchPlan, error) {
	var p BranchPlan
	if r == nil {
		return p, errors.New("no Git repository")
	}
	if e := r.CheckBranchName(name); e != nil {
		return p, e
	}
	if r.InProgress() != "" {
		return p, errors.New("finish or abort the current Git operation before switching branches")
	}
	fresh, e := git.OpenContext(r.Context(), r.Root)
	if e != nil {
		return p, e
	}
	if fresh.Root != r.Root || fresh.Dir != r.Dir {
		return p, errors.New("repository identity changed")
	}
	head, branch, e := r.HeadAndBranch()
	if e != nil {
		return p, e
	}
	index, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		return p, e
	}
	return BranchPlan{root: r.Root, dir: r.Dir, head: head, branch: branch, name: name, create: create, index: index}, nil
}

func (m *Manager) SwitchBranch(r *git.Repo, p BranchPlan) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil || r.Root != p.root || r.Dir != p.dir {
		return "", errors.New("branch preview belongs to another repository")
	}
	fresh, e := m.PreviewBranch(r, p.name, p.create)
	if e != nil {
		return "", e
	}
	if fresh.head != p.head || fresh.branch != p.branch || imageHash(fresh.index) != imageHash(p.index) {
		return "", errors.New("HEAD, branch or index changed since branch preview")
	}
	checkpoint, e := m.saveRecord("source-branches", r.Root, r.Dir, struct {
		Root, Dir, Head, Branch, Target string
		Create                          bool
		Index                           image
	}{r.Root, r.Dir, p.head, p.branch, p.name, p.create, p.index})
	if e != nil {
		return checkpoint, e
	}
	// Native Git owns its index lock and refuses conflicting local changes.
	if e = r.Switch(p.name, p.create); e != nil {
		return checkpoint, fmt.Errorf("switch failed; recovery record %s: %w", checkpoint, e)
	}
	return checkpoint, nil
}

func (m *Manager) Pull(r *git.Repo) (string, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil {
		return "", errors.New("no Git repository")
	}
	_, branch, e := r.HeadAndBranch()
	if e != nil {
		return "", e
	}
	if branch == "" {
		return "", errors.New("Pull requires a named source branch")
	}
	p, e := m.PreviewBranch(r, branch, false)
	if e != nil {
		return "", e
	}
	checkpoint, e := m.saveRecord("source-branches", r.Root, r.Dir, struct {
		Root, Dir, Head, Branch, Action string
		Index                           image
	}{r.Root, r.Dir, p.head, p.branch, "pull", p.index})
	if e != nil {
		return checkpoint, e
	}
	if e = r.Pull(); e != nil {
		return checkpoint, fmt.Errorf("pull failed; inspect repository and recovery record %s: %w", checkpoint, e)
	}
	return checkpoint, nil
}
