package sourcecontrol

import (
	"errors"
	"fmt"
	"mana/internal/mayoi/git"
	"path/filepath"
	"slices"
	"strings"
)

var ErrNothingStaged = errors.New("no staged changes; stage the intended files first")

type CommitRequest struct {
	Scope, Message string
	Amend          bool
}
type CommitPlan struct {
	request                 CommitRequest
	root, dir, head, branch string
	index                   image
	count, outside          int
	outsidePaths            []string
}

func (p CommitPlan) Count() int         { return p.count }
func (p CommitPlan) Outside() int       { return p.outside }
func (p CommitPlan) Message() string    { return p.request.Message }
func (p CommitPlan) Amend() bool        { return p.request.Amend }
func (p CommitPlan) Repository() string { return p.root }
func (p CommitPlan) OutsidePreview(limit int) []string {
	return slices.Clone(p.outsidePaths[:min(max(0, limit), len(p.outsidePaths))])
}

type commitJournal struct {
	Root, Dir, BeforeHead, AfterHead, Branch, AfterIndex, Message string
	BeforeIndex                                                   image
	Complete                                                      bool
}

func (m *Manager) PreviewCommit(r *git.Repo, req CommitRequest) (CommitPlan, error) {
	var p CommitPlan
	if r == nil {
		return p, errors.New("no Git repository")
	}
	req.Message = strings.TrimSpace(req.Message)
	if req.Message == "" {
		return p, errors.New("write a commit message first")
	}
	if len(req.Message) > 1<<20 {
		return p, errors.New("commit message exceeds 1 MiB")
	}
	if !r.Contains(req.Scope) {
		return p, errors.New("scope is outside repository")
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
	if req.Amend && head == "" {
		return p, errors.New("there is no commit to amend")
	}
	unmerged, e := r.HasUnmerged()
	if e != nil {
		return p, e
	}
	if unmerged {
		return p, errors.New("resolve conflicts and stage their files before committing")
	}
	paths, e := r.StagedPaths()
	if e != nil {
		return p, e
	}
	if len(paths) == 0 && !req.Amend && r.InProgress() == "" {
		return p, ErrNothingStaged
	}
	idx, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		return p, e
	}
	outside := 0
	var outsidePaths []string
	for _, path := range paths {
		if !SameScope(req.Scope, path) {
			outside++
			outsidePaths = append(outsidePaths, path)
		}
	}
	return CommitPlan{request: req, root: r.Root, dir: r.Dir, head: head, branch: branch, index: idx, count: len(paths), outside: outside, outsidePaths: outsidePaths}, nil
}

// Commit holds the real index lock and lets Git, its signing configuration and
// hooks operate on an alternate index. A recovery draft precedes any ref move.
func (m *Manager) Commit(r *git.Repo, p CommitPlan) (checkpoint string, result error) {
	return m.commit(r, p, nil)
}

// CommitOutcome binds a subsequent push to the commit observed under the
// existing index transaction, rather than a later read of a moving branch.
type CommitOutcome struct{ Recovery, Head, Branch string }

func (m *Manager) CommitWithResult(r *git.Repo, p CommitPlan) (CommitOutcome, error) {
	var outcome CommitOutcome
	recovery, err := m.commit(r, p, &outcome)
	outcome.Recovery = recovery
	return outcome, err
}

func (m *Manager) commit(r *git.Repo, p CommitPlan, outcome *CommitOutcome) (checkpoint string, result error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil || r.Root != p.root || r.Dir != p.dir {
		return "", errors.New("commit belongs to another repository")
	}
	tx, e := lockIndex(r, p.index.Mode)
	if e != nil {
		return "", e
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("commit lock cleanup: %v; recovery %s: %v", e, checkpoint, result)
		}
	}()
	fresh, e := m.PreviewCommit(r, p.request)
	if e != nil {
		return "", e
	}
	if fresh.head != p.head || fresh.branch != p.branch || imageHash(fresh.index) != imageHash(p.index) {
		return "", errors.New("HEAD, branch or index changed since commit preview")
	}
	if e = tx.prepare(fresh.index); e != nil {
		return "", e
	}
	alt, e := r.InIndex(tx.temp())
	if e != nil {
		return "", e
	}
	record := commitJournal{Root: r.Root, Dir: r.Dir, BeforeHead: p.head, Branch: p.branch, BeforeIndex: fresh.index, Message: p.request.Message}
	checkpoint, e = m.saveRecord("source-commits", r.Root, r.Dir, record)
	if e != nil {
		return checkpoint, e
	}
	if e = r.Context().Err(); e != nil {
		return checkpoint, e
	}
	if e = alt.Commit(p.request.Message, p.request.Amend); e != nil {
		return checkpoint, fmt.Errorf("Git commit failed; recovery draft %s: %w", checkpoint, e)
	}
	head, branch, e := r.HeadAndBranch()
	if e != nil {
		return checkpoint, fmt.Errorf("commit may have completed; inspect HEAD; recovery %s: %w", checkpoint, e)
	}
	if branch != p.branch || head == "" {
		return checkpoint, fmt.Errorf("Git changed HEAD unexpectedly; inspect repository; recovery %s", checkpoint)
	}
	after, e := readIndex(tx.temp())
	if e != nil {
		return checkpoint, fmt.Errorf("HEAD committed but resulting index could not be read; recovery %s: %w", checkpoint, e)
	}
	if e = tx.publish(after); e != nil {
		return checkpoint, fmt.Errorf("HEAD committed but index publication failed; recovery %s: %w", checkpoint, e)
	}
	record.AfterHead, record.AfterIndex, record.Complete = head, imageHash(after), true
	final, e := m.saveRecord("source-commits", r.Root, r.Dir, record)
	if e != nil {
		return checkpoint, fmt.Errorf("commit completed but final recovery record failed; draft %s: %w", checkpoint, e)
	}
	if outcome != nil {
		outcome.Head, outcome.Branch = head, branch
	}
	return final, nil
}

type UndoCommitPlan struct {
	root, dir, head, branch, parent, message string
	index                                    image
}

func (p UndoCommitPlan) Message() string { return p.message }
func (m *Manager) PreviewUndoCommit(r *git.Repo) (UndoCommitPlan, error) {
	var p UndoCommitPlan
	if r == nil {
		return p, errors.New("no Git repository")
	}
	if e := r.EnsureIdle(); e != nil {
		return p, e
	}
	head, branch, e := r.HeadAndBranch()
	if e != nil {
		return p, e
	}
	if head == "" {
		return p, errors.New("there is no commit to undo")
	}
	unmerged, e := r.HasUnmerged()
	if e != nil {
		return p, e
	}
	if unmerged {
		return p, errors.New("resolve the unmerged index before undoing a commit")
	}
	parent, message, e := r.ParentAndMessageAt(head)
	if e != nil {
		return p, e
	}
	idx, e := readIndex(filepath.Join(r.Dir, "index"))
	if e != nil {
		return p, e
	}
	return UndoCommitPlan{root: r.Root, dir: r.Dir, head: head, branch: branch, parent: parent, message: message, index: idx}, nil
}
func (m *Manager) UndoCommit(r *git.Repo, p UndoCommitPlan) (checkpoint string, result error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if r == nil || r.Root != p.root || r.Dir != p.dir {
		return "", errors.New("undo belongs to another repository")
	}
	tx, e := lockIndex(r, p.index.Mode)
	if e != nil {
		return "", e
	}
	defer func() {
		if e := tx.close(); e != nil {
			result = fmt.Errorf("undo lock cleanup: %v; recovery %s: %v", e, checkpoint, result)
		}
	}()
	fresh, e := m.PreviewUndoCommit(r)
	if e != nil {
		return "", e
	}
	if fresh.head != p.head || fresh.branch != p.branch || imageHash(fresh.index) != imageHash(p.index) {
		return "", errors.New("HEAD, branch or index changed since undo preview")
	}
	record := commitJournal{Root: r.Root, Dir: r.Dir, BeforeHead: p.head, AfterHead: p.parent, Branch: p.branch, BeforeIndex: fresh.index, AfterIndex: imageHash(fresh.index), Message: p.message}
	checkpoint, e = m.saveRecord("source-commits", r.Root, r.Dir, record)
	if e != nil {
		return checkpoint, e
	}
	if e = r.MoveHead(p.head, p.parent, p.branch); e != nil {
		return checkpoint, fmt.Errorf("ref update failed; inspect HEAD; recovery %s: %w", checkpoint, e)
	}
	record.Complete = true
	final, e := m.saveRecord("source-commits", r.Root, r.Dir, record)
	if e != nil {
		return checkpoint, fmt.Errorf("commit undo completed but final recovery record failed; draft %s: %w", checkpoint, e)
	}
	return final, nil
}
