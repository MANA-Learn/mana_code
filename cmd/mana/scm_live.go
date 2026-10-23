// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/diffview.go listDiffFiles/refreshDiff/
// refreshDiffFile/diffDoc at the UPSTREAM.md pin. Uses MANA's immutable
// review model, scoped reader, cancellation and existing mutation guards.
package main

import (
	"context"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/review"
	"path/filepath"
	"slices"
	"strings"
	"time"
	"weak"
)

const scmDiffReads = 4
const scmDiffNear = 8
const scmDiffPause = 150 * time.Millisecond
const scmDiffCacheBudget = 128 << 20

type scmLiveSpec struct {
	entry            git.Entry
	group            scmGroup
	path, layer, key string
}
type scmLiveToken struct {
	git, disk, entry, version uint64
	doc                       weak.Pointer[editor.Document]
}
type scmLiveFile struct {
	spec                     scmLiveSpec
	input                    review.Input
	loaded, running, waiting bool
	entryVersion             uint64
	diskEpoch                uint64
	have                     scmLiveToken
	started                  time.Time
	timer                    *time.Timer
	cancel                   context.CancelFunc
	cost                     int64
	used                     uint64
}
type scmLiveReview struct {
	owner                      *scmState
	choice                     string
	head                       string
	repo                       *git.Repo
	status                     *git.Status
	statusRead                 uint64
	dirty                      string
	listing                    bool
	listed                     bool
	commit                     *git.Commit
	listCancel                 context.CancelFunc
	files                      []*scmLiveFile
	byKey                      map[string]*scmLiveFile
	gitEpoch, diskEpoch, clock uint64
	running                    int
	bytes                      int64
	initial                    []string
	ready, build               bool
}

func (f *fileWorkspace) stopLiveSCM() {
	f.scm.stopLive()
}

func (g *scmState) stopLive() {
	if g == nil || g.live == nil {
		return
	}
	if g.live.listCancel != nil {
		g.live.listCancel()
	}
	for _, file := range g.live.files {
		if file.cancel != nil {
			file.cancel()
		}
		if file.timer != nil {
			file.timer.Stop()
		}
	}
	g.live = nil
	g.reviewRunning = false
}

func (s *scmLiveReview) state(f *fileWorkspace) *scmState {
	if s.owner != nil {
		return s.owner
	}
	return f.sourceControl()
}

func liveDocument(f *fileWorkspace, path string) *editor.Document {
	for _, d := range f.docs {
		if !d.ViewClosed() && fileIdentity(liveDocumentPath(f, d)) == fileIdentity(path) {
			return d
		}
	}
	for _, col := range f.columns {
		for _, d := range col.tabs {
			if !d.ViewClosed() && fileIdentity(liveDocumentPath(f, d)) == fileIdentity(path) {
				return d
			}
		}
	}
	return nil
}
func liveDirtyFiles(f *fileWorkspace) ([]string, string) {
	var paths []string
	for _, d := range f.docs {
		path := liveDocumentPath(f, d)
		if (!d.ViewClosed() || f.viewCount(d) > 0) && d.Dirty() && pathWithin(f.root, path) {
			paths = append(paths, path)
		}
	}
	slices.Sort(paths)
	return paths, fmt.Sprintf("%q", paths)
}
func liveSpec(root string, e git.Entry, group scmGroup, all bool) scmLiveSpec {
	rel, _ := filepath.Rel(root, e.Path)
	path := filepath.ToSlash(rel)
	layer := ""
	if all {
		layer = "Unstaged"
		if group == groupStaged {
			layer = "Staged"
		}
		if group == groupMerge {
			layer = "Merge"
		}
	}
	return scmLiveSpec{entry: e, group: group, path: path, layer: layer, key: fmt.Sprintf("%t\x00%s", group == groupStaged, path)}
}
func listLiveSpecs(root string, status *git.Status, choice scmChoice, dirty []string) []scmLiveSpec {
	if !choice.all {
		if choice.entry == nil {
			return nil
		}
		return []scmLiveSpec{liveSpec(root, *choice.entry, choice.group, false)}
	}
	groups := groupStatus(status)
	var staged, working []scmLiveSpec
	seen := map[string]bool{}
	for group, entries := range groups {
		for _, e := range entries {
			if !pathWithin(root, e.Path) {
				continue
			}
			spec := liveSpec(root, e, scmGroup(group), true)
			if scmGroup(group) == groupStaged {
				staged = append(staged, spec)
			} else {
				working = append(working, spec)
				seen[e.Path] = true
			}
		}
	}
	for _, path := range dirty {
		if !seen[path] {
			working = append(working, liveSpec(root, git.Entry{Path: path, X: '.', Y: 'M'}, groupChanges, true))
		}
	}
	slices.SortFunc(working, func(a, b scmLiveSpec) int { return strings.Compare(a.path, b.path) })
	return append(staged, working...)
}

func (a *application) requestLiveSCM(f *fileWorkspace, choice scmChoice) {
	a.requestLiveSCMState(f, f.sourceControl(), choice)
}

func (a *application) requestLiveSCMState(f *fileWorkspace, g *scmState, choice scmChoice) {
	if g.live == nil || g.live.choice != choice.key || g.live.repo.Dir != g.repo.Dir {
		g.stopLive()
		g.live = &scmLiveReview{owner: g, choice: choice.key, head: g.status.Head, repo: g.repo, byKey: map[string]*scmLiveFile{}, build: true}
		if choice.commit != nil {
			cm := *choice.commit
			g.live.commit = &cm
		}
		g.review.reviewCacheEnabled = true
		g.reviewRunning = true
	}
	if g.live.head != g.status.Head {
		g.live.head = g.status.Head
		g.live.gitEpoch++
	}
}

func (a *application) listLiveSCM(f *fileWorkspace, s *scmLiveReview, dirty []string, signature string) {
	g := s.state(f)
	status, statusRead, choice := g.status, g.statusRead, g.choice
	s.listing = true
	parent := g.ctx
	if parent == nil {
		parent = context.Background()
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	s.listCancel = cancel
	go func() {
		defer cancel()
		specs := listLiveSpecs(f.root, status, choice, dirty)
		var cm git.Commit
		var err error
		if s.commit != nil {
			cm = *s.commit
			repo := s.repo.WithContext(ctx)
			if cm.Hash == "" || len(cm.Parents) == 0 && cm.Subject == "" {
				cm, err = repo.CommitInfo(cm.Hash)
			}
			var files []git.CommitFile
			if err == nil {
				files, err = repo.CommitFiles(cm)
			}
			for _, cf := range files {
				if pathWithin(f.root, cf.Path) {
					specs = append(specs, liveSpec(f.root, git.Entry{Path: cf.Path, Orig: cf.Orig, X: cf.Status, Y: '.'}, groupCommits, false))
				}
			}
		}
		a.post(func() {
			if f.closed || g.live != s {
				return
			}
			s.listing = false
			s.listed, s.listCancel = true, nil
			if s.commit != nil {
				s.commit = &cm
			}
			if err != nil {
				a.reportError("Source control preview: " + err.Error())
			}
			if s.status != status || s.statusRead != statusRead {
				s.diskEpoch++
			}
			s.status, s.statusRead, s.dirty = status, statusRead, signature
			next := make(map[string]*scmLiveFile, len(specs))
			files := make([]*scmLiveFile, 0, len(specs))
			for _, spec := range specs {
				file := s.byKey[spec.key]
				if file == nil {
					file = &scmLiveFile{spec: spec}
				} else if file.spec != spec {
					file.entryVersion++
					file.spec = spec
				}
				// A slow in-flight read survives periodic status polling.
				if !file.running {
					file.diskEpoch = s.diskEpoch
				}
				next[spec.key] = file
				files = append(files, file)
			}
			for key, file := range s.byKey {
				if next[key] != file {
					if file.cancel != nil {
						file.cancel()
					}
					if file.timer != nil {
						file.timer.Stop()
					}
					s.bytes -= file.cost
				}
			}
			s.files, s.byKey, s.build = files, next, true
		})
	}()
}

func liveToken(f *fileWorkspace, s *scmLiveReview, file *scmLiveFile) (scmLiveToken, *ui.TextSnapshot) {
	token := scmLiveToken{git: s.gitEpoch, entry: file.entryVersion}
	if file.spec.group == groupCommits {
		return scmLiveToken{entry: file.entryVersion}, nil
	}
	if file.spec.group == groupStaged {
		return token, nil
	}
	if d := liveDocument(f, file.spec.entry.Path); d != nil {
		snap := d.Snapshot()
		token.doc, token.version = weak.Make(d), d.Version()
		return token, &snap
	}
	token.disk = file.diskEpoch
	return token, nil
}

func (a *application) readLiveSCM(f *fileWorkspace, s *scmLiveReview, file *scmLiveFile) {
	g := s.state(f)
	token, snapshot := liveToken(f, s, file)
	if file.running || file.waiting || file.loaded && file.have == token {
		return
	}
	if delay := scmDiffPause - time.Since(file.started); file.loaded && delay > 0 {
		file.waiting = true
		file.timer = time.AfterFunc(delay, func() {
			a.post(func() {
				if !f.closed && g.live == s {
					file.waiting = false
				}
			})
		})
		return
	}
	file.running, file.started = true, time.Now()
	s.running++
	ctx, cancel := context.WithTimeout(g.ctx, 10*time.Second)
	file.cancel = cancel
	spec, head, repo := file.spec, s.head, s.repo.WithContext(ctx)
	go func() {
		defer cancel()
		var input review.Input
		switch {
		case spec.entry.Conflicted():
			input = review.Input{Path: spec.path, Note: "Merge conflict; open the working file to inspect conflict markers."}
		default:
			old, newer, oldPath := "@index", "", spec.entry.Path
			working := spec.group != groupStaged
			if spec.entry.Untracked() {
				old = ""
			}
			if !working {
				old, newer = head, "@index"
				if spec.entry.Orig != "" {
					oldPath = spec.entry.Orig
				}
			}
			if spec.group == groupCommits {
				working, old, newer = false, "", s.commit.Hash
				if len(s.commit.Parents) > 0 {
					old = s.commit.Parents[0]
				}
				if spec.entry.Orig != "" {
					oldPath = spec.entry.Orig
				}
			}
			input = readSCMEntry(f.root, repo, oldPath, spec.entry.Path, old, newer, working, snapshot, 64<<20, 0, &spec.entry)
		}
		input.Layer = spec.layer
		cost := int64(len(input.Old)+len(input.New)) + 512*int64(strings.Count(input.Old, "\n")+strings.Count(input.New, "\n")+2)
		a.post(func() {
			if f.closed || g.live != s {
				return
			}
			s.running--
			if s.byKey[spec.key] != file {
				return
			}
			file.running, file.cancel = false, nil
			current, _ := liveToken(f, s, file)
			if current != token {
				return
			}
			s.bytes += cost - file.cost
			file.cost, file.input, file.have, file.loaded = cost, input, token, true
			s.build = true
		})
	}()
}

func (a *application) tickLiveSCM(c *ui.Context, f *fileWorkspace) {
	a.tickLiveSCMState(c, f, f.sourceControl())
}

func (a *application) tickLiveSCMState(c *ui.Context, f *fileWorkspace, g *scmState) {
	s := g.live
	if s == nil || g.review == nil || !sshOnline(f.root) {
		return
	}
	if g.status != nil && s.head != g.status.Head {
		s.head = g.status.Head
		s.gitEpoch++
	}
	dirty, signature := liveDirtyFiles(f)
	if !s.listing && (!s.listed || s.commit == nil && (s.status != g.status || s.statusRead != g.statusRead || s.dirty != signature)) {
		if !s.reuseManifest(g.status, g.statusRead, signature) {
			a.listLiveSCM(f, s, dirty, signature)
		}
	}
	wanted := make([]*scmLiveFile, 0, scmDiffNear+4)
	seen := map[*scmLiveFile]bool{}
	add := func(file *scmLiveFile) {
		if file != nil && !seen[file] {
			seen[file] = true
			wanted = append(wanted, file)
		}
	}
	var target *scmLiveFile
	targetIndex := -1
	reveal := g.revealPath
	layer := g.revealLayer
	if reveal == "" {
		reveal = g.review.reviewRevealPath
		layer = g.review.reviewRevealLayer
	}
	if reveal != "" {
		for i, file := range s.files {
			if file.spec.path == reveal {
				target = file
				targetIndex = i
				if layer != "" && file.spec.layer == layer || layer == "" && file.spec.group != groupStaged {
					break
				}
			}
		}
		add(target)
		if targetIndex >= 0 {
			for i := max(0, targetIndex-2); i < min(len(s.files), targetIndex+scmDiffNear); i++ {
				add(s.files[i])
			}
		}
	}
	for _, key := range s.initial {
		add(s.byKey[key])
	}
	rows := g.review.reviewRows()
	first, last := g.review.reviewList.Visible()
	if targetIndex < 0 && first <= last && g.review.reviewModel != nil {
		for i := max(0, first-2); i <= min(last+2, len(rows)-1); i++ {
			row := rows[i]
			if row.File < 0 || row.File >= len(g.review.reviewModel.Files) {
				continue
			}
			input := g.review.reviewModel.Files[row.File].Input
			staged := input.Layer == "Staged" || !g.choice.all && g.choice.group == groupStaged
			key := fmt.Sprintf("%t\x00%s", staged, input.Path)
			add(s.byKey[key])
		}
	}
	if len(wanted) == 0 {
		for _, file := range s.files[:min(scmDiffNear, len(s.files))] {
			add(file)
		}
	}
	if !s.ready && len(s.initial) == 0 && !s.listing {
		for _, file := range wanted[:min(scmDiffReads, len(wanted))] {
			s.initial = append(s.initial, file.spec.key)
		}
	}
	for _, file := range wanted {
		s.clock++
		file.used = s.clock
		if s.running >= scmDiffReads {
			break
		}
		a.readLiveSCM(f, s, file)
	}
	ready := !s.listing
	for _, key := range s.initial {
		if file := s.byKey[key]; file != nil {
			token, _ := liveToken(f, s, file)
			ready = ready && file.loaded && file.have == token
		}
	}
	if ready {
		s.ready = true
		s.initial = nil
	}
	if target != nil {
		token, _ := liveToken(f, s, target)
		ready = ready && target.loaded && target.have == token && !g.running && !g.stale && s.status == g.status
	}
	g.reviewRunning = !ready
	if ready && g.revealPath != "" {
		g.review.reviewRevealPath = g.revealPath
		g.review.reviewRevealLayer = g.revealLayer
		g.revealPath = ""
		g.revealLayer = ""
		s.build = true
	}
	for s.bytes > scmDiffCacheBudget {
		var victim *scmLiveFile
		for _, file := range s.files {
			if file.loaded && !file.running && !seen[file] && (victim == nil || file.used < victim.used) {
				victim = file
			}
		}
		if victim == nil {
			break
		}
		s.bytes -= victim.cost
		victim.cost, victim.loaded, victim.input = 0, false, review.Input{}
		s.build = true
	}
	if s.build && !g.review.reviewLoading {
		s.build = false
		inputs := make([]review.Input, 0, len(s.files))
		for _, file := range s.files {
			input := file.input
			if !file.loaded {
				input = review.Input{Path: file.spec.path, Layer: file.spec.layer, Note: "Waiting for viewport…"}
			}
			inputs = append(inputs, input)
		}
		g.review.reviewInputs = inputs
		g.review.reviewLabel = "Index / HEAD  ←  →  Working tree · open editor buffers included"
		if g.choice.all {
			g.review.reviewLabel = "All changes · Staged and unstaged · open editor buffers included"
		}
		if s.commit != nil {
			g.review.reviewLabel = fmt.Sprintf("Commit %s · %s", s.commit.Short(), s.commit.Subject)
		} else if g.choice.group == groupStaged && !g.choice.all {
			g.review.reviewLabel = "HEAD  ←  →  Index"
		}
		a.buildReview(g.review)
	}
	g.reviewRunning = !ready || s.build || g.review.reviewLoading
}
