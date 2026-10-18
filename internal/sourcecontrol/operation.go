package sourcecontrol

import (
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
)

// Operation checkpoints are manual-recovery evidence, not automatic undo.
// Git owns its sequencer and real index lock throughout Continue/Abort.
type operationJournal struct {
	Root, Dir, Head, Branch, Message string
	Operation                        git.Op
	Abort                            bool
	Index                            image
	Metadata, Files                  map[string]image
	Ran, Complete, Stopped           bool
	AfterHead, AfterBranch, Error    string
}
type OperationPlan struct {
	before    operationJournal
	signature string
}

func (p OperationPlan) Operation() git.Op  { return p.before.Operation }
func (p OperationPlan) Aborting() bool     { return p.before.Abort }
func (p OperationPlan) Repository() string { return p.before.Root }
func (p OperationPlan) Count() int         { return len(p.before.Files) }
func (p OperationPlan) Message() string    { return p.before.Message }

type OperationResult struct {
	Recovery  string
	Remaining git.Op
	Conflicts bool
}

var operationMetadata = []string{"HEAD", "ORIG_HEAD", "AUTO_MERGE", "MERGE_HEAD", "MERGE_MSG", "MERGE_MODE", "MERGE_AUTOSTASH", "CHERRY_PICK_HEAD", "REVERT_HEAD", "REBASE_HEAD", "rebase-merge", "rebase-apply", "sequencer"}

func operationSignature(j operationJournal) (string, error) {
	hash := sha256.New()
	err := json.NewEncoder(hash).Encode(j)
	return fmt.Sprintf("%x", hash.Sum(nil)), err
}

func (m *Manager) PreviewOperation(r *git.Repo, op git.Op, abort bool, message string) (OperationPlan, error) {
	var plan OperationPlan
	if r == nil {
		return plan, errors.New("no Git repository")
	}
	fresh, err := git.OpenContext(r.Context(), r.Root)
	if err != nil {
		return plan, err
	}
	if fresh.Root != r.Root || fresh.Dir != r.Dir {
		return plan, errors.New("repository identity changed")
	}
	actual, err := r.CurrentOperation()
	if err != nil {
		return plan, err
	}
	if actual == "" || actual != op {
		return plan, errors.New("Git operation changed; refresh its state")
	}
	if !abort {
		unmerged, err := r.HasUnmerged()
		if err != nil {
			return plan, err
		}
		if unmerged {
			return plan, errors.New("resolve conflicts and stage the files before continuing")
		}
	}
	if len(message) > 1<<20 {
		return plan, errors.New("commit message exceeds 1 MiB")
	}
	if _, err := vfs.Lstat(filepath.Join(r.Dir, "index.lock")); err == nil {
		return plan, errors.New("Git index is busy")
	} else if !errors.Is(err, os.ErrNotExist) {
		return plan, err
	}
	j := operationJournal{Root: r.Root, Dir: r.Dir, Operation: op, Abort: abort, Message: strings.TrimSpace(message), Metadata: map[string]image{}, Files: map[string]image{}}
	j.Head, j.Branch, err = r.HeadAndBranch()
	if err != nil {
		return plan, err
	}
	j.Index, err = readIndex(filepath.Join(r.Dir, "index"))
	if err != nil {
		return plan, err
	}
	total := len(j.Index.Data)
	var captureMeta func(string) error
	captureMeta = func(rel string) error {
		path := filepath.Join(r.Dir, rel)
		info, err := vfs.Lstat(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}
		if len(j.Metadata) >= 4096 {
			return errors.New("Git operation metadata exceeds 4096 entries")
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return errors.New("linked Git operation metadata is not supported")
		}
		if info.IsDir() {
			entries, err := vfs.ReadDir(path)
			if err != nil {
				return err
			}
			if len(j.Metadata)+len(entries) > 4096 {
				return errors.New("Git operation metadata exceeds 4096 files")
			}
			// Keep empty directories significant for state identity.
			j.Metadata[filepath.ToSlash(rel)+"/"] = image{Exists: true, Mode: uint32(info.Mode().Perm())}
			for _, entry := range entries {
				if err := captureMeta(filepath.Join(rel, entry.Name)); err != nil {
					return err
				}
			}
			return nil
		}
		if !info.Mode().IsRegular() || info.Size() > 16<<20 {
			return errors.New("Git operation metadata is not a bounded regular file")
		}
		data, err := vfs.ReadFileLimit(path, 16<<20)
		if err != nil {
			return err
		}
		total += len(data)
		if total > 64<<20 {
			return errors.New("operation recovery exceeds 64 MiB")
		}
		j.Metadata[filepath.ToSlash(rel)] = image{Exists: true, Mode: uint32(info.Mode().Perm()), Data: data}
		return nil
	}
	for _, name := range operationMetadata {
		if err := captureMeta(name); err != nil {
			return plan, err
		}
	}
	status, err := r.Status()
	if err != nil {
		return plan, err
	}
	paths := map[string]bool{}
	for _, entry := range status.Entries {
		paths[entry.Path] = true
		if entry.Orig != "" {
			paths[entry.Orig] = true
		}
	}
	// Clean tracked bytes are already represented by the saved index/Git
	// objects. Also retain ignored/untracked files at paths Git may check out.
	tracked, err := r.OperationIndexPaths()
	if err != nil {
		return plan, err
	}
	key := func(p string) string {
		if runtime.GOOS == "windows" && !vfs.IsRemote(r.Root) {
			return strings.ToLower(p)
		}
		return p
	}
	known := map[string]bool{}
	for _, p := range tracked {
		known[key(filepath.ToSlash(p))] = true
	}
	for _, commit := range operationReferences(j.Metadata) {
		targets, err := r.OperationTreePaths(commit)
		if err != nil {
			return plan, err
		}
		for _, target := range targets {
			if target == "" || known[key(target)] {
				continue
			}
			path, err := workspace.ResolvePath(r.Root, target)
			if err != nil {
				return plan, err
			}
			if _, err := vfs.Lstat(path); err == nil {
				paths[path] = true
			} else if !errors.Is(err, os.ErrNotExist) {
				return plan, err
			}
		}
	}
	if len(paths) > 20000 {
		return plan, errors.New("operation recovery exceeds 20000 paths")
	}
	ordered := make([]string, 0, len(paths))
	for path := range paths {
		ordered = append(ordered, path)
	}
	slices.Sort(ordered)
	for _, path := range ordered {
		rel, err := filepath.Rel(r.Root, path)
		if err != nil || !filepath.IsLocal(rel) || rel == "." {
			return plan, errors.New("operation path leaves repository")
		}
		resolved, err := workspace.ResolvePath(r.Root, filepath.ToSlash(rel))
		if err != nil {
			return plan, err
		}
		im, err := readWorkingImage(resolved)
		if err != nil {
			return plan, fmt.Errorf("checkpoint %s: %w", rel, err)
		}
		total += len(im.Data)
		if total > 64<<20 {
			return plan, errors.New("operation recovery exceeds 64 MiB")
		}
		j.Files[filepath.ToSlash(rel)] = im
	}
	plan.before = j
	plan.signature, err = operationSignature(j)
	return plan, err
}

func operationReferences(metadata map[string]image) []string {
	refs := map[string]bool{}
	add := func(id string) {
		if len(id) < 7 || len(id) > 64 {
			return
		}
		for _, r := range id {
			if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
				return
			}
		}
		refs[id] = true
	}
	for name, file := range metadata {
		base := filepath.Base(name)
		switch base {
		case "ORIG_HEAD", "MERGE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "REBASE_HEAD", "orig-head", "onto", "head", "stopped-sha", "original-commit":
			for _, line := range strings.Split(string(file.Data), "\n") {
				fields := strings.Fields(line)
				if len(fields) > 0 {
					add(fields[0])
				}
			}
		case "todo", "git-rebase-todo", "done":
			for _, line := range strings.Split(string(file.Data), "\n") {
				fields := strings.Fields(line)
				if len(fields) < 2 {
					continue
				}
				switch fields[0] {
				case "pick", "p", "reword", "r", "edit", "e", "squash", "s", "fixup", "f", "drop", "d", "revert":
					if fields[1] == "-C" || fields[1] == "-c" {
						if len(fields) > 2 {
							add(fields[2])
						}
					} else {
						add(fields[1])
					}
				case "merge", "m":
					if len(fields) > 2 && (fields[1] == "-C" || fields[1] == "-c") {
						add(fields[2])
					}
				}
			}
		}
	}
	out := make([]string, 0, len(refs))
	for id := range refs {
		out = append(out, id)
	}
	slices.Sort(out)
	return out
}

func (m *Manager) ApplyOperation(r *git.Repo, p OperationPlan) (result OperationResult, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	j := p.before
	if r == nil || r.Root != j.Root || r.Dir != j.Dir {
		return result, errors.New("operation belongs to another repository")
	}
	check := func() error {
		fresh, err := m.PreviewOperation(r, j.Operation, j.Abort, j.Message)
		if err != nil {
			return err
		}
		if fresh.signature != p.signature {
			return errors.New("HEAD, index, files or Git operation changed since preview")
		}
		return nil
	}
	if err = check(); err != nil {
		return result, err
	}
	result.Recovery, err = m.saveRecord("source-operations", r.Root, r.Dir, j)
	if err != nil {
		return result, err
	}
	if err = check(); err != nil {
		return result, err
	}
	if err = r.Context().Err(); err != nil {
		return result, err
	}
	if !j.Abort && j.Operation != git.OpRebase && j.Message != "" {
		if _, err = vfs.WriteFile(filepath.Join(r.Dir, "MERGE_MSG"), []byte(j.Message+"\n"), 0600); err != nil {
			return result, err
		}
	}
	var commandErr error
	if j.Abort {
		commandErr = r.Abort(j.Operation)
	} else {
		commandErr = r.Continue(j.Operation)
	}
	j.Ran = true
	remaining, stateErr := r.CurrentOperation()
	result.Remaining = remaining
	if !j.Abort && commandErr != nil && stateErr == nil && remaining == j.Operation {
		status, e := r.Status()
		if e == nil {
			result.Conflicts = slices.ContainsFunc(status.Entries, git.Entry.Conflicted)
		}
	}
	j.Stopped = result.Conflicts
	j.Complete = commandErr == nil && stateErr == nil && remaining == ""
	j.AfterHead, j.AfterBranch, _ = r.HeadAndBranch()
	if commandErr != nil {
		j.Error = commandErr.Error()
	}
	if stateErr != nil {
		j.Error += "; state read: " + stateErr.Error()
	}
	final, recordErr := m.saveRecord("source-operations", r.Root, r.Dir, j)
	if recordErr != nil {
		return result, fmt.Errorf("Git operation ran; final record failed; inspect recovery %s: %w", result.Recovery, recordErr)
	}
	result.Recovery = final
	if stateErr != nil {
		return result, stateErr
	}
	if commandErr != nil && !result.Conflicts {
		return result, fmt.Errorf("Git operation stopped; recovery %s: %w", result.Recovery, commandErr)
	}
	return result, nil
}
