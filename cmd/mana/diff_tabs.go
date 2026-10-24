// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Diff tab identity/activation/restore follows Mayoi columns.go, tabs.go and
// diffview.go changesTab/openChangesTab at the UPSTREAM.md pin. MANA retains
// scoped read-only review models and independent cancellation per tab.
package main

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/settings"
)

type diffTab struct {
	id                                  int
	state                               *scmState
	saved                               settings.Tab
	closed                              bool
	positionRestored, positionRequested bool
	lastScroll, lastCaret               settings.DiffPosition
	positionTracked                     bool
	savedWrapGen                        int
	wrapEpoch                           func() int
}

func (t *diffTab) name() string {
	if cm := t.state.choice.commit; cm != nil {
		return "Commit " + cm.Short()
	}
	if e := t.state.choice.entry; e != nil {
		return "Changes · " + filepath.Base(e.Path)
	}
	return "Changes"
}

func (a *application) activeDiffTab() *diffTab {
	if a.scmReviewVisible() || !a.showFiles || a.tabTerminal || a.settingsOpen || a.keys != nil && a.keys.open {
		return nil
	}
	if f := a.fileSpace(); f != nil && f.activeImage == nil {
		if col := f.currentColumn(); col != nil && col.diffActive {
			return col.diff
		}
	}
	return nil
}

func reviewSCMState(f *fileWorkspace, view *sessionView) *scmState {
	if f == nil {
		return nil
	}
	if f.scm != nil && f.scm.review == view {
		return f.scm
	}
	for _, tab := range f.diffTabs {
		if !tab.closed && tab.state.review == view {
			return tab.state
		}
	}
	return nil
}

func (a *application) addDiffTab(f *fileWorkspace, col *fileColumn, choice scmChoice, saved settings.Tab) *diffTab {
	a.ensureSettings()
	f.nextDiff++
	ctx, cancel := context.WithCancel(context.Background())
	g := &scmState{ctx: ctx, cancel: cancel, choice: choice}
	t := &diffTab{id: f.nextDiff, state: g, saved: saved, savedWrapGen: a.settings.WrapGen, wrapEpoch: func() int { return a.settings.WrapGen }}
	f.diffTabs = append(f.diffTabs, t)
	col.diffs = append(col.diffs, t)
	col.insertAfterActive(columnTab{diff: t})
	return t
}

func (a *application) showDiffTab(f *fileWorkspace, col *fileColumn, tab *diffTab) {
	if tab == nil || tab.closed || !slices.Contains(col.diffs, tab) {
		return
	}
	col.diff, col.diffActive, col.terminalActive = tab, true, false
	col.image = nil
	f.activeImage = nil
	a.showFiles, a.scmVisible, a.tabTerminal = true, false, false
	a.activateColumn(f, col, true)
}

func (a *application) keepSCMDiffTab() {
	f := a.fileSpace()
	if f == nil || f.closed || f.scm == nil || f.scm.choice.key == "" {
		return
	}
	if f.scm.editor {
		if tab := a.activeDiffTab(); tab != nil {
			a.keepPreviewTab(f, f.currentColumn(), columnTab{diff: tab})
			a.scmVisible = false
		}
		return
	}
	choice := f.scm.choice
	a.openDiffTab(f, choice)
}

func (a *application) openDiffTab(f *fileWorkspace, choice scmChoice) *diffTab {
	if f == nil || f.closed {
		return nil
	}
	if f.scm != nil {
		f.scm.stopLive()
		if f.scm.review != nil {
			f.scm.review.reviewBuild++
			f.scm.review.reviewLoading = false
		}
	}
	a.cancelLayoutRestore(f)
	for _, col := range f.columns {
		if col.locked {
			continue
		}
		for _, tab := range col.diffs {
			if tab.state.choice.key == choice.key {
				a.keepPreviewTab(f, col, columnTab{diff: tab})
				a.showDiffTab(f, col, tab)
				return tab
			}
		}
	}
	if len(f.columns) == 0 {
		f.nextColumn++
		f.columns = []*fileColumn{{id: f.nextColumn, tabs: slices.Clone(f.docs), active: f.active, weight: 1}}
	}
	col := a.fileOpenColumn(f)
	tab := a.addDiffTab(f, col, choice, settings.Tab{})
	a.showDiffTab(f, col, tab)
	return tab
}

func (t *diffTab) close() {
	t.closed = true
	t.state.stopLive()
	t.state.cancel()
	if t.state.review != nil {
		t.state.review.reviewBuild++
	}
}

func (f *fileWorkspace) pruneDiffColumn(col *fileColumn) {
	if len(col.tabs) == 0 && len(col.images) == 0 && len(col.diffs) == 0 && col.terminal == nil && !col.locked && len(f.columns) > 1 {
		col.revealed = columnTab{}
		f.columns = slices.DeleteFunc(f.columns, func(c *fileColumn) bool { return c == col })
		if f.fileColumn == col {
			f.fileColumn = nil
		}
	}
}

func (a *application) closeDiffTab(f *fileWorkspace, tab *diffTab) {
	for _, col := range f.columns {
		if at := slices.Index(col.diffs, tab); at >= 0 {
			if col.transient.diff == tab {
				col.transient = columnTab{}
			}
			keepClosed(f, closedFile{tab: tab.viewState(f), column: col.id, columnAt: slices.Index(f.columns, col), at: slices.Index(col.orderedTabs(), columnTab{diff: tab}), weight: col.weight, wrapGen: a.settings.WrapGen})
			tab.close()
			col.diffs = slices.Delete(col.diffs, at, at+1)
			f.diffTabs = slices.DeleteFunc(f.diffTabs, func(t *diffTab) bool { return t == tab })
			if col.diff == tab {
				col.diff, col.diffActive = nil, false
				if len(col.diffs) > 0 {
					col.diff, col.diffActive = col.diffs[min(at, len(col.diffs)-1)], true
				} else if col.active == nil && col.terminal != nil {
					col.terminalActive = true
				}
			}
			f.pruneDiffColumn(col)
			if !slices.Contains(f.columns, col) {
				col = f.currentColumn()
			}
			a.activateColumn(f, col, true)
			return
		}
	}
}

func (a *application) diffColumnView(c *ui.Context, f *fileWorkspace, tab *diffTab) {
	base, g := f.sourceControl(), tab.state
	a.followSCM(f)
	g.running, g.stale, g.err = base.running, base.stale, base.err
	if g.err != "" && !g.running {
		g.revealPath = ""
		g.revealLayer = ""
		if g.review != nil {
			g.review.reviewRevealPath = ""
			g.review.reviewRevealLayer = ""
		}
	}
	if base.repo == nil || base.status == nil {
		message := "Loading repository…"
		if base.err != "" {
			message = base.err
		}
		ui.Text(c, message).TextColor(muted)
		return
	}
	if g.repo != nil && g.repo.Dir != base.repo.Dir {
		g.stopLive()
		if g.review != nil {
			g.review.reviewBuild++
		}
		g.review = nil
	}
	if g.status != base.status && g.choice.entry != nil {
		for _, entry := range base.status.Entries {
			if entry.Path == g.choice.entry.Path {
				g.choice.entry = &entry
				break
			}
		}
	}
	g.repo, g.status, g.running, g.stale = base.repo, base.status, base.running, base.stale
	g.statusRead = base.statusRead
	if g.review == nil {
		a.requestSCMReviewState(f, g, g.choice)
		if g.review == nil {
			return
		}
		g.review.data.ID = fmt.Sprintf("diff:%s:%d", f.root, tab.id)
		if tab.saved.Layout != "" || tab.saved.Split {
			layout := tab.saved.Layout
			if layout == "" {
				layout = "split"
			}
			setReviewLayout(g.review, layout)
		}
		g.review.reviewFull = tab.saved.Full
		if tab.saved.Wrap != nil && tab.savedWrapGen == a.settings.WrapGen {
			w := *tab.saved.Wrap
			g.review.reviewWrap, g.review.reviewWrapGen = &w, a.settings.WrapGen
		}
	}
	a.restoreDiffPosition(f, tab)
	a.tickLiveSCMState(c, f, g)
	ui.Row(c).Wrap().Gap(6).Children(func() {
		for _, item := range []struct{ label, layout string }{{"Inline diff", "inline"}, {"Side-by-side diff", "split"}, {"Auto diff layout", ""}} {
			if a.scmVisible && f.sourceControl().editor {
				switch item.layout {
				case "inline":
					item.label = "SCM inline diff"
				case "split":
					item.label = "SCM side by side"
				default:
					item.label = "SCM auto layout"
				}
			}
			ui.Button(c, a.tr(item.label)).OnClick(func() { setReviewLayout(g.review, item.layout); a.scheduleFileLayout(f) })
		}
	})
	a.splitDiffView(c, g.review)
	a.trackDiffPosition(f, tab)
}

func (t *diffTab) viewState(f *fileWorkspace) settings.Tab {
	ts := t.saved
	gen := 0
	if t.wrapEpoch != nil {
		gen = t.wrapEpoch()
	}
	if t.savedWrapGen != gen {
		ts.Wrap = nil
	}
	ts.Split = false // serialize the current Layout, not a legacy override
	choice := t.state.choice
	ts.Diff = "mana:all"
	ts.File = ""
	if choice.commit != nil {
		ts.Diff = "commit:" + choice.commit.Hash
	} else if choice.entry != nil {
		ts.File = layoutRelative(f.root, choice.entry.Path)
		ts.Diff = "index"
		if choice.group == groupStaged {
			ts.Diff = "staged"
		}
	}
	if view := t.state.review; view != nil {
		ts.Wrap = nil
		if view.reviewWrap != nil && view.reviewWrapGen == gen {
			w := *view.reviewWrap
			ts.Wrap = &w
		}
		ts.Layout = ""
		if !view.reviewAuto {
			ts.Layout = "inline"
			if view.reviewSplit {
				ts.Layout = "split"
			}
		}
		ts.Full = view.reviewFull
		if t.positionRestored && !view.reviewLoading && !t.state.reviewRunning && view.reviewModel != nil {
			if row, inset, ok := view.reviewList.ViewPosition(); ok {
				ts.DiffScroll = captureDiffPosition(view, row, inset)
			}
			ts.DiffCaret = captureDiffPosition(view, view.reviewCursor, 0)
		}
	}
	return ts
}

func diffChoiceFromState(f *fileWorkspace, ts settings.Tab) (scmChoice, bool) {
	if hash, ok := strings.CutPrefix(ts.Diff, "commit:"); ok {
		if len(hash) != 40 && len(hash) != 64 {
			return scmChoice{}, false
		}
		for _, ch := range hash {
			if !strings.ContainsRune("0123456789abcdefABCDEF", ch) {
				return scmChoice{}, false
			}
		}
		return scmChoice{key: "commit:" + hash, group: groupCommits, commit: &git.Commit{Hash: hash}}, true
	}
	if ts.Diff == "mana:all" || ts.Diff == "head" || ts.Diff == "index" && ts.File == "" {
		return scmChoice{all: true, key: "all"}, true
	}
	if ts.Diff != "index" && ts.Diff != "staged" {
		return scmChoice{}, false
	}
	path := layoutPath(f.root, ts.File)
	if path == "" {
		return scmChoice{}, false
	}
	group := groupChanges
	if ts.Diff == "staged" {
		group = groupStaged
	}
	return scmChoice{key: scmEntryKey(group, path), group: group, entry: &git.Entry{Path: path, X: 'M', Y: 'M'}}, true
}
