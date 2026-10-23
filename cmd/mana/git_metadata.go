// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/git.go refreshGit/gitMeta/remoteGitMeta/
// tookGitMeta at the UPSTREAM.md pin. MANA runs both paths in a worker,
// compares per-path metadata and keeps observers scoped to visible worktrees.
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"io/fs"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/sourcecontrol"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type gitMetadata struct {
	head, refs, marker [32]byte
}

type gitMetadataState struct {
	root    string
	repo    *git.Repo
	stamp   gitMetadata
	loaded  bool
	running bool
	next    time.Time
	cancel  context.CancelFunc
	status  *git.Status
}

func (f *fileWorkspace) resetGitMetadata() {
	if s := f.gitMetadata; s != nil && s.cancel != nil {
		s.cancel()
	}
	f.gitMetadata = nil
}

// statStamp also notices deletion or replacement of a non-maximal timestamp;
// keeping only the latest time can hide changes after a clock skew.
func statStamp(path string, info fs.FileInfo) string {
	if info == nil {
		return fmt.Sprintf("%q/missing", path)
	}
	return fmt.Sprintf("%q/%d/%d/%d", path, info.Size(), info.Mode(), info.ModTime().UnixNano())
}
func metadataHash(stamps []string) [32]byte {
	slices.Sort(stamps)
	return sha256.Sum256([]byte(strings.Join(stamps, "\n")))
}

func metadataMarkers(root, repoRoot string) []string {
	var out []string
	for p := root; ; p = filepath.Dir(p) {
		out = append(out, filepath.Join(p, ".git"))
		if p == repoRoot || p == filepath.Dir(p) {
			return out
		}
	}
}

func readGitMetadata(ctx context.Context, r *git.Repo, root string) (gitMetadata, error) {
	var out gitMetadata
	heads := []string{filepath.Join(r.Dir, "index"), filepath.Join(r.Dir, "HEAD"), filepath.Join(r.Dir, "logs", "HEAD"), filepath.Join(r.Common, "FETCH_HEAD")}
	packed, refsDir := filepath.Join(r.Common, "packed-refs"), filepath.Join(r.Common, "refs")
	markers := metadataMarkers(root, r.Root)
	var head, refs, marker []string
	take := func(p string, info fs.FileInfo) {
		stamp := statStamp(p, info)
		head = append(head, stamp)
		if slices.Contains(markers, p) {
			marker = append(marker, stamp)
		}
	}
	if c, dir, ok := remote.Lookup(r.Dir); ok {
		_, common, _ := remote.Split(r.Common)
		heads = []string{dir + "/index", dir + "/HEAD", dir + "/logs/HEAD", common + "/FETCH_HEAD"}
		for i, p := range markers {
			_, markers[i], _ = remote.Split(p)
		}
		heads = append(heads, markers...)
		packed, refsDir = common+"/packed-refs", common+"/refs"
		infos, err := c.StatUnderContext(ctx, append(slices.Clone(heads), packed), refsDir)
		if err != nil {
			return out, err
		}
		for _, p := range heads {
			var info fs.FileInfo
			if v := infos[p]; v != nil {
				info = v
			}
			take(p, info)
		}
		var packedInfo fs.FileInfo
		if v := infos[packed]; v != nil {
			packedInfo = v
		}
		refs = append(refs, statStamp(packed, packedInfo))
		for p, info := range infos {
			if info.IsDir() {
				refs = append(refs, statStamp(p, info))
			}
		}
	} else {
		heads = append(heads, markers...)
		stat := func(p string) (fs.FileInfo, error) {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
			info, err := os.Stat(p)
			if errors.Is(err, fs.ErrNotExist) {
				return nil, nil
			}
			return info, err
		}
		for _, p := range heads {
			info, err := stat(p)
			if err != nil {
				return out, err
			}
			take(p, info)
		}
		info, err := stat(packed)
		if err != nil {
			return out, err
		}
		refs = append(refs, statStamp(packed, info))
		err = filepath.WalkDir(refsDir, func(p string, d fs.DirEntry, walkErr error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if errors.Is(walkErr, fs.ErrNotExist) {
				return nil
			}
			if walkErr != nil {
				return walkErr
			}
			if d.IsDir() {
				info, err := stat(p)
				if err != nil {
					return err
				}
				refs = append(refs, statStamp(p, info))
			}
			return nil
		})
		if err != nil {
			return out, err
		}
	}
	out.head, out.refs = metadataHash(head), metadataHash(refs)
	out.marker = metadataHash(marker)
	return out, ctx.Err()
}

func (a *application) followGitMetadata(c *ui.Context) {
	f := a.fileSpace()
	if f == nil || f.closed || !sshOnline(f.root) {
		return
	}
	root := f.root
	if f.loose {
		return
	}
	if !a.scmVisible && a.showFiles {
		if _, d := a.activeDocument(); d != nil && !d.Untitled() {
			root = filepath.Dir(d.Path())
		}
	}
	s := f.gitMetadata
	if s == nil || s.root != root {
		f.resetGitMetadata()
		s = &gitMetadataState{root: root}
		f.gitMetadata = s
	}
	every := 1500 * time.Millisecond
	if remote.HostOf(root) != "" {
		every = 3 * time.Second
	}
	if s.running {
		return
	}
	if remaining := time.Until(s.next); remaining > 0 {
		c.After(remaining)
		return
	}
	s.running = true
	ctx, cancel := context.WithTimeout(f.sourceControl().ctx, 10*time.Second)
	s.cancel = cancel
	repo := s.repo
	oldRepo := repo
	previous := s.stamp
	previousStatus := s.status
	go func() {
		defer cancel()
		var err error
		// Normal polling stats metadata without spawning Git. Resolve again
		// when a .git marker changes or a repository first appears.
		if repo == nil {
			repo, err = git.OpenContext(ctx, root)
		}
		var stamp gitMetadata
		if err == nil {
			stamp, err = readGitMetadata(ctx, repo, root)
		}
		if err == nil && oldRepo != nil && stamp.marker != previous.marker {
			repo, err = git.OpenContext(ctx, root)
			if err == nil {
				stamp, err = readGitMetadata(ctx, repo, root)
			}
		}
		branchStatus := previousStatus
		if err == nil && (branchStatus == nil || stamp != previous || oldRepo == nil || oldRepo.Dir != repo.Dir) {
			// Reuse the pinned status reader only when metadata changes. The
			// footer does not start history reads or per-frame Git processes.
			branchStatus, _ = repo.WithContext(ctx).StatusWithin(root)
		}
		requestCanceled := ctx.Err() != nil
		a.post(func() {
			if f.closed || f.gitMetadata != s {
				return
			}
			s.running, s.cancel = false, nil
			s.next = time.Now().Add(every)
			if err != nil {
				s.next = time.Now().Add(5 * time.Second)
				if repo == nil && oldRepo != nil && !requestCanceled {
					a.tookGitMetadata(oldRepo, true, true)
					a.resetGitScopes(f, oldRepo, nil)
					s.repo, s.loaded = nil, false
					s.status = nil
				}
				return
			}
			head := !s.loaded || s.stamp.head != stamp.head || s.repo == nil || s.repo.Dir != repo.Dir
			refs := !s.loaded || s.stamp.refs != stamp.refs
			wasLoaded := s.loaded
			if oldRepo != nil && oldRepo.Dir != repo.Dir {
				a.tookGitMetadata(oldRepo, true, true)
			}
			a.resetGitScopes(f, oldRepo, repo)
			s.repo, s.stamp, s.loaded = repo, stamp, true
			s.status = branchStatus
			if head || refs {
				a.tookGitMetadata(repo, head, refs)
			}
			if head && wasLoaded {
				a.refreshEditorIndexOwner(repo.Root)
			}
		})
	}()
}

func (a *application) tookGitMetadata(repo *git.Repo, head, refs bool) {
	for _, f := range a.files {
		if f.closed {
			continue
		}
		if head {
			affected := false
			for _, d := range f.docs {
				oldRoot := d.ChangeRepository()
				if d.ChangeGitDir() == repo.Dir || sourcecontrol.WithinScope(repo.Root, d.Path()) && (oldRoot == "" || sourcecontrol.WithinScope(oldRoot, repo.Root)) {
					d.InvalidateChanges()
					affected = true
				}
			}
			if affected {
				f.invalidateBlame()
			}
		}
		if g := f.scm; g != nil && (g.repo != nil && g.repo.Dir == repo.Dir || g.repo == nil && sourcecontrol.WithinScope(repo.Root, f.root)) {
			if head && g.live != nil {
				g.live.gitEpoch++
			}
			g.stale = true
			if refs {
				g.forceHistory = true
			}
		}
		for _, tab := range f.diffTabs {
			g := tab.state
			if head && g.live != nil && g.repo != nil && g.repo.Dir == repo.Dir {
				g.live.gitEpoch++
			}
		}
	}
}

// A scope keeps its draft and buffers while dropping repository-bound reads
// and confirmations. Late status/model callbacks cannot restore the old repo.
func (a *application) resetGitScopes(scope *fileWorkspace, oldRepo, repo *git.Repo) {
	for _, f := range a.files {
		g := f.scm
		if f.closed || g == nil {
			continue
		}
		if repo != nil && sourcecontrol.WithinScope(repo.Root, f.root) {
			if f != scope && (oldRepo == nil || (g.repo == nil || g.repo.Dir != oldRepo.Dir) && g.expectedGitDir != oldRepo.Dir) {
				continue
			}
			g.expectedGitDir = repo.Dir
			if g.repo == nil || g.repo.Dir == repo.Dir {
				continue
			}
		} else if repo == nil && oldRepo != nil && g.repo != nil && g.repo.Dir == oldRepo.Dir {
			g.expectedGitDir = ""
		} else {
			continue
		}
		g.repoGeneration++
		for _, tab := range f.diffTabs {
			tab.state.stopLive()
			if tab.state.review != nil {
				tab.state.review.reviewBuild++
			}
			tab.state.review, tab.state.repo, tab.state.status = nil, nil, nil
		}
		f.stopLiveSCM()
		g.repo, g.status = nil, nil
		g.history, g.graph, g.rows = nil, nil, nil
		g.historyHead, g.err = "", ""
		g.historyN, g.graphWidth = 0, 0
		g.stale, g.forceHistory = true, true
		g.reviewGeneration++
		if g.review != nil {
			g.review.reviewBuild++
		}
		g.review, g.choice, g.revealPath = nil, scmChoice{}, ""
		g.revealLayer = ""
		g.discardPreview, g.commitPreview, g.undoCommitPreview, g.operationPreview = nil, nil, nil, nil
		g.discardBatch = nil
		g.discardGeneration++
		g.hasIndexUndo, g.hasDiscardUndo, g.amend, g.needsStage, g.commitPush = false, false, false, false, false
		f.clearEditorStagePreview()
		if b := a.branches; b != nil && b.f == f {
			b.open = false
		}
	}
}
