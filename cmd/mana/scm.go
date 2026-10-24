// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/git.go refreshGit/refreshHistory and scm.go grouped virtual list.
// MANA keeps state per workspace and publishes immutable, versioned reads.
package main

import (
	"context"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/sourcecontrol"
	"mana/internal/workspace"
	"path/filepath"
	"strings"
	"time"
)

type scmRow struct {
	key, label   string
	tip, refs    string
	group        scmGroup
	header, more bool
	entry        git.Entry
	commit       *git.Commit
	graph        int
	dir          string
	depth        int
}
type scmChoice struct {
	all    bool
	entry  *git.Entry
	commit *git.Commit
	group  scmGroup
	key    string
}
type scmState struct {
	selection                ui.Selection[string]
	anchor                   string
	root                     string
	tree                     bool
	closedDirs               map[string]bool
	dirsGen, filterDirs      uint64
	filterTree               bool
	collapsed                [groupCount]bool
	filtered                 []scmRow
	filterSource             *scmRow
	filterLen                int
	filterGroups             [groupCount]bool
	editor, focusList        bool
	selected                 int
	ctx                      context.Context
	cancel                   context.CancelFunc
	repo                     *git.Repo
	repoGeneration           uint64
	expectedGitDir           string
	status                   *git.Status
	batchStatus              *git.Status
	batchStage, batchUnstage bool
	statusRead               uint64
	history                  []git.Commit
	graph                    []graphRow
	graphWidth               int
	rows                     []scmRow
	list                     ui.ListState
	running, stale           bool
	err                      string
	limit, historyN          int
	historyHead              string
	all, historyAll          bool
	forceHistory             bool
	timer                    *time.Timer
	choice                   scmChoice
	revealPath               string
	revealLayer              string
	review                   *sessionView
	live                     *scmLiveReview
	reviewGeneration         int
	reviewRunning            bool
	hasIndexUndo             bool
	hasDiscardUndo           bool
	discardPreview           *sourcecontrol.DiscardPlan
	discardBatch             *sourcecontrol.DiscardBatchPlan
	discardGeneration        uint64
	message                  string
	amend, needsStage        bool
	commitPush               bool
	commitPreview            *sourcecontrol.CommitPlan
	undoCommitPreview        *sourcecontrol.UndoCommitPlan
	undoCommitDraft          string
	operationPreview         *sourcecontrol.OperationPlan
}

func (f *fileWorkspace) sourceControl() *scmState {
	if f.scm == nil {
		f.scm = &scmState{stale: true, limit: 50}
		f.scm.ctx, f.scm.cancel = context.WithCancel(context.Background())
		f.scm.list.Key = func(i int) any {
			rows := f.scm.visibleRows()
			if i >= 0 && i < len(rows) {
				return rows[i].key
			}
			return i
		}
		f.scm.list.Header = func(i int) bool {
			rows := f.scm.visibleRows()
			return i >= 0 && i < len(rows) && rows[i].header
		}
		f.scm.list.Label = func(i int) string {
			rows := f.scm.visibleRows()
			if i >= 0 && i < len(rows) {
				return rows[i].label
			}
			return ""
		}
	}
	f.scm.root = f.root
	return f.scm
}
func (a *application) openSCM() {
	f := a.fileSpace()
	if f == nil || f.loose {
		return
	}
	a.scmVisible = true
	a.closePreferences()
	a.tabTerminal = false
	a.showSearch = false
	f.sourceControl().stale = true
}

func (a *application) openAllSCMChanges() {
	a.openSCM()
	if f := a.fileSpace(); f != nil {
		g := f.sourceControl()
		g.stale = true
		a.showSCMChanges(f, nil)
	}
}

func (a *application) activeReview() *sessionView {
	if a.scmReviewVisible() {
		if f := a.fileSpace(); f != nil && f.scm != nil {
			return f.scm.review
		}
		return nil
	}
	if tab := a.activeDiffTab(); tab != nil {
		return tab.state.review
	}
	if a.scmVisible {
		return nil
	}
	return a.selected
}
func (a *application) refreshSCM() {
	if f := a.fileSpace(); f != nil {
		if f.scm != nil && f.scm.live != nil {
			f.scm.live.gitEpoch++
		}
		for _, tab := range f.diffTabs {
			if tab.state.live != nil {
				tab.state.live.gitEpoch++
			}
		}
		f.invalidateBlame()
		f.invalidateEditorChanges()
	}
	if a.scmVisible {
		if f := a.fileSpace(); f != nil {
			g := f.sourceControl()
			g.forceHistory = true
			g.stale = true
		}
		return
	}
	a.refresh()
}
func (a *application) followSCM(f *fileWorkspace) {
	g := f.sourceControl()
	if g.running || !g.stale || f.closed || !sshOnline(f.root) {
		return
	}
	g.stale = false
	g.running = true
	if g.timer != nil {
		g.timer.Stop()
	}
	repo, limit, oldHead, oldN := g.repo, g.limit, g.historyHead, g.historyN
	repoGeneration := g.repoGeneration
	all, oldAll, force := g.all, g.historyAll, g.forceHistory
	g.forceHistory = false
	oldHistory, oldGraph := g.history, g.graph
	oldStatus, oldRows := g.status, g.rows
	indexManager := a.sourceIndexManager()
	go func() {
		var err error
		if repo == nil {
			repo, err = git.OpenContext(g.ctx, f.root)
		}
		var status *git.Status
		history, graph := oldHistory, oldGraph
		historyRead := false
		if err == nil {
			status, err = repo.StatusWithin(f.root)
		}
		if err == nil && (force || status.Head != oldHead || oldN != limit || all != oldAll) {
			history, err = repo.LogWithin(limit, all, f.root)
			historyRead = err == nil
			if err == nil {
				graph = layoutGraph(history)
			}
		}
		var rows []scmRow
		var statusSame bool
		graphWidth := graphLanes(graph)
		if err == nil {
			rows, statusSame = projectSCMStatus(f.root, oldStatus, status, history, limit, oldRows, historyRead)
		}
		hasIndexUndo := indexManager != nil && indexManager.HasUndo(repo)
		hasDiscardUndo := indexManager != nil && indexManager.HasDiscardUndo(repo)
		a.post(func() {
			g.running = false
			if f.closed {
				return
			}
			if repoGeneration != g.repoGeneration || repo != nil && g.expectedGitDir != "" && repo.Dir != g.expectedGitDir {
				g.stale = true
				return
			}
			if err != nil {
				g.err = err.Error()
			} else {
				g.err = ""
				if g.status == nil || g.status.Head != status.Head {
					f.invalidateBlame()
					f.invalidateEditorChanges()
				}
				// Reuse the worker result only while its comparison base is current.
				nextStatus := status
				if g.status != oldStatus {
					nextStatus = retainSCMStatus(g.status, status)
				} else if statusSame {
					nextStatus = oldStatus
				}
				g.repo, g.status = repo, nextStatus
				// Equal status objects keep UI caches; a completed read remains
				// a separate disk/index refresh signal for live diff content.
				g.statusRead++
				if historyRead {
					g.history, g.historyHead, g.historyN = history, status.Head, limit
					g.graph, g.historyAll = graph, all
					g.graphWidth = graphWidth
				}
				g.rows = rows
				g.hasIndexUndo = hasIndexUndo
				g.hasDiscardUndo = hasDiscardUndo
				if g.all != all || g.limit != limit {
					g.stale = true
				}
				if g.choice.key != "" {
					choice := refreshedSCMChoice(g.choice, rows)
					if len(f.diffTabs) == 0 || a.scmReviewVisible() && a.fileRoot() == f.root {
						a.requestSCMReview(f, choice)
					} else {
						g.choice = choice
						g.stopLive()
					}
				}
			}
			// One wake-up after each completed read. Hidden workspaces do no polling IO.
			g.timer = time.AfterFunc(5*time.Second, func() {
				a.post(func() {
					if !f.closed {
						g.stale = true
					}
				})
			})
		})
	}()
}

// Grouping, sorting and graph layout run with the IO worker, not in a frame.
func buildSCMRows(root string, status *git.Status, history []git.Commit, limit int) []scmRow {
	var rows []scmRow
	groups := groupStatus(status)
	for group, entries := range groups {
		var visible []git.Entry
		for _, entry := range entries {
			if pathWithin(root, entry.Path) {
				visible = append(visible, entry)
			}
		}
		if len(visible) == 0 {
			continue
		}
		rows = append(rows, scmRow{key: fmt.Sprint("group:", group), label: fmt.Sprintf("%s · %d", groupNames[group], len(visible)), group: scmGroup(group), header: true})
		for _, entry := range visible {
			rel, _ := filepath.Rel(root, entry.Path)
			rows = append(rows, scmRow{key: scmEntryKey(scmGroup(group), entry.Path), label: filepath.ToSlash(rel), group: scmGroup(group), entry: entry})
		}
	}
	rows = append(rows, scmRow{key: "commits", label: fmt.Sprintf("Commits · %d", len(history)), header: true, group: groupCommits})
	for i := range history {
		cm := history[i]
		var names []string
		for _, ref := range cm.Refs {
			names = append(names, ref.Name)
		}
		refs := strings.Join(names, " · ")
		tip := fmt.Sprintf("%s\n%s <%s>\n%s\n%s\n\n%s", cm.Hash, cm.Author, cm.Email, cm.Time.Format(time.RFC3339), refs, cm.Body)
		rows = append(rows, scmRow{key: "commit:" + cm.Hash, label: cm.Subject, tip: tip, refs: refs, commit: &cm, graph: i, group: groupCommits})
	}
	if len(history) == limit {
		rows = append(rows, scmRow{key: "more", label: "Load more commits…", more: true, group: groupCommits})
	}
	return rows
}

func (a *application) scmView(c *ui.Context) {
	f := a.fileSpace()
	if f == nil {
		return
	}
	ui.Column(c.Key("scm-workspace:" + f.root)).Grow(1).MinWidth(0).MinHeight(0).Gap(6).Children(func() { a.scmBody(c, f) })
}
func (a *application) scmBody(c *ui.Context, f *fileWorkspace) {
	g := f.sourceControl()
	a.ensureSettings()
	g.setTree(a.settings.Prefs.ScmTree)
	a.followSCM(f)
	a.tickLiveSCM(c, f)
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		title := a.tr("SOURCE CONTROL")
		if g.status != nil {
			branch := g.status.Branch
			if branch == "" {
				branch = a.tr("detached ") + git.ShortHash(g.status.Head)
			}
			if g.status.Head == "" {
				branch += a.tr(" · no commits yet")
			}
			title += " · " + branch
		}
		ui.Text(c, a.tr(title)).Bold().Grow(1).MinWidth(180).SingleLine().Tooltip(title)
		ui.Button(c, a.tr("Refresh source control")).OnClick(a.refreshSCM)
		ui.Button(c, a.tr("Branches")).Disabled(a.busy || g.repo == nil).OnClick(a.openBranchPicker)
		ui.Button(c, a.tr("Review comments")).OnClick(a.openReviewComments)
		ui.Button(c, a.tr("Fetch")).Disabled(a.busy || g.repo == nil).OnClick(func() { a.gitNetwork("Fetch") })
		ui.Button(c, a.tr("Pull")).Disabled(!a.repositoryWriteAllowed(f, g.repo)).OnClick(func() { a.gitNetwork("Pull") })
		ui.Button(c, a.tr("Push")).Disabled(a.busy || g.repo == nil || g.status == nil || g.status.Branch == "").OnClick(func() { a.gitNetwork("Push") })
		ui.Button(c, a.tr("Back to files")).OnClick(func() { a.scmVisible = false; a.showFiles = true })
		if a.selected != nil {
			ui.Button(c, a.tr("Back to session")).OnClick(func() { a.scmVisible = false })
		}
	})
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Button(c, a.tr("Review all changes")).Disabled(g.repo == nil).OnClick(func() { a.showSCMChanges(f, nil) })
		ui.Button(c, a.tr("Stage all SCM")).Disabled(!a.sourceIndexAllowed(f) || !g.batchAvailable(false)).OnClick(func() { a.runSourceIndex(f, false, true, false) })
		ui.Button(c, a.tr("Unstage all SCM")).Disabled(!a.sourceIndexAllowed(f) || !g.batchAvailable(true)).OnClick(func() { a.runSourceIndex(f, true, true, false) })
		ui.Button(c, a.tr("Undo SCM index")).Disabled(!a.sourceIndexAllowed(f) || !g.hasIndexUndo).OnClick(func() { a.runSourceIndex(f, false, false, true) })
		ui.Button(c, a.tr("Undo SCM file revert")).Disabled(!a.sourceIndexAllowed(f) || !g.hasDiscardUndo).OnClick(func() { a.applySourceDiscard(f, nil, true) })
		ui.Checkbox(c, &g.all, a.tr("All branches")).OnClick(func() { g.stale = true })
		ui.Button(c, a.tr("View as tree")).Selected(g.tree).OnClick(func() {
			a.changePreference(func(p *settings.Prefs) { p.ScmTree = !p.ScmTree })
		})
	})
	location := "Folder · " + remote.Display(f.root)
	if g.repo != nil && g.repo.Root != f.root {
		location += " · Repository · " + remote.Display(g.repo.Root)
	}
	ui.Text(c, location).SingleLine().FontSize(11).TextColor(muted).Tooltip(location)
	if g.err != "" {
		ui.Text(c, a.tr("Source control: ")+g.err).TextColor(amber).SingleLine()
	}
	if g.repo == nil && !g.running {
		ui.Text(c, a.tr("No Git repository found. Files, search and previews remain available.")).TextColor(muted)
		return
	}
	ui.Row(c).Grow(1).MinHeight(0).Gap(10).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Width(260).Background(panel).Children(func() {
			a.scmCommitView(c, f)
			if g.running {
				ui.Text(c, a.tr("Refreshing…")).FontSize(11).TextColor(muted).Padding(6)
			}
			g.list.Selected = &g.selected
			rows := g.visibleRows()
			list := ui.List(c.Key("scm-entries"), &g.list, len(rows), func(i int) {
				row := rows[i]
				if row.header {
					b := ui.ButtonBase(c.Key(row.key)).FillWidth().Height(28).Padding(4, 7).Justify(ui.Start).Background(panel).Label(a.tr("Toggle SCM ") + a.tr(groupNames[row.group]))
					b.Children(func() {
						arrow := "▾ "
						if g.collapsed[row.group] {
							arrow = "▸ "
						}
						ui.Text(c, arrow+a.tr(row.label)).FontSize(11).Bold().TextColor(muted)
					})
					if b.Clicked() {
						a.post(func() { a.toggleSCMGroup(f, row.group) })
					}
					return
				}
				label := row.label
				if row.commit != nil {
					label = a.tr("Commit ") + row.commit.Short() + ": " + row.label
				} else if !row.more {
					label = a.tr(groupNames[row.group]) + ": " + row.label
				}
				if row.dir != "" {
					label = a.tr("Toggle SCM folder ") + a.tr(groupNames[row.group]) + ": " + row.dir
				}
				button := ui.ButtonBase(c.Key(row.key)).Label(label).FillWidth().Height(34).Padding(4, float32(7+row.depth*14)).Gap(6).Justify(ui.Start)
				// Mayoi scm.go scmFile permits dragging existing files,
				// excluding deleted entries and submodules. Use the same scoped
				// payload as Explorer/search, never a historical blob as a file.
				if row.dir == "" && !row.more && row.commit == nil && !row.entry.Submodule() {
					letter := row.entry.Letter()
					if row.group == groupStaged {
						letter = row.entry.X
					}
					if letter != 'D' && layoutPath(f.root, row.entry.Path) != "" {
						a.dragWorkspaceFile(button, fileDrag{workspace: f, path: row.entry.Path})
					}
				}
				if row.tip != "" {
					button.Tooltip(row.tip)
				}
				if g.selection.Has(row.key) || g.selection.Len() == 0 && row.key == g.choice.key {
					button.Background(a.pal.Active)
				}
				double, clicked := button.DoubleClicked(), button.Clicked()
				// MyGo reports double-click on pointer down, click on release.
				// Toggle selections/folders only once, on the release event.
				if double && !clicked && c.Modifiers() == 0 && row.dir == "" {
					g.selected = i
					a.chooseSCMRow(f, row, true)
				}
				if clicked {
					g.selected = i
					mods := button.ClickModifiers()
					if row.file() {
						g.selectSCMRow(i, mods)
						if mods != 0 {
							g.focusList = true
						} else {
							a.chooseSCMRow(f, row, double)
						}
					} else {
						g.selection.Clear()
						g.anchor = ""
						a.chooseSCMRow(f, row, double)
					}
				}
				if row.file() {
					button.ContextMenu(func(m *ui.Menu) { a.scmSelectionMenu(m, f, row) })
				}
				button.Children(func() {
					if row.commit != nil {
						if row.graph < len(g.graph) {
							gr := g.graph[row.graph]
							cm := *row.commit
							head := g.status != nil && g.status.Head == cm.Hash
							ui.Box(c).Size(float32(min(g.graphWidth, 6)-1)*10+12, 26).Draw(func(pt *ui.Painter, b ui.Rect) { a.paintGraphRow(pt, b, &gr, &cm, head) })
						}
						ui.Text(c, row.commit.Short()).FontSize(10).TextColor(accent)
					} else if row.dir != "" {
						arrow := "▾"
						if g.closedDirs[row.key] {
							arrow = "▸"
						}
						ui.Text(c, arrow).TextColor(muted).Width(15)
					} else if !row.more {
						letter := row.entry.Letter()
						if row.group == groupStaged {
							letter = row.entry.X
						}
						letterColor := accent
						if g.selected == i {
							letterColor = a.pal.Text
						}
						ui.Text(c, string(letter)).TextColor(letterColor).Width(15)
					}
					name := strings.TrimSpace(row.label)
					if g.tree && row.entry.Path != "" {
						name = filepath.Base(row.entry.Path)
					}
					ui.Text(c, name).SingleLine().FontSize(12).Grow(1).MinWidth(0)
					if row.file() && button.Hovered() {
						label, symbol := "Stage Changes", "+"
						if row.group == groupStaged {
							label, symbol = "Unstage Changes", "−"
						}
						stage := ui.ButtonBase(c.Key("row-stage")).Label(label).Tooltip(label).Size(24, 24).Disabled(!a.sourceIndexAllowed(f))
						stage.Children(func() { ui.Text(c, symbol).TextColor(a.pal.Text) })
						if stage.Clicked() {
							a.post(func() { a.runSCMRowIndex(f, row) })
						}
						if row.group != groupStaged && row.group != groupMerge && !row.entry.Submodule() {
							discard := ui.ButtonBase(c.Key("row-discard")).Label(a.tr("Discard Changes…")).Tooltip(a.tr("Discard Changes…")).Size(24, 24).Disabled(!a.sourceIndexAllowed(f))
							discard.Children(func() { ui.Text(c, "↶").TextColor(a.pal.Text) })
							if discard.Clicked() {
								a.post(func() { a.prepareSCMDiscardRows(f, row) })
							}
						}
					}
					if row.refs != "" {
						ui.Text(c, row.refs).SingleLine().FontSize(10).TextColor(amber).MaxWidth(100)
					}
				})
			}).Grow(1).MinHeight(0).Focusable().Label(a.tr("SCM entries"))
			a.takeKeys(list, placeSCM)
			g.scmSelectionKeys(list, rows)
			if list.Submitted() && g.selected >= 0 && g.selected < len(rows) {
				a.chooseSCMRow(f, rows[g.selected], true)
			}
			if list.Shortcut(0, ui.KeySpace) {
				a.toggleSelectedSCMStage(f)
			}
		})
		reviewPane := ui.Column(c).Grow(1).MinWidth(0).Gap(6).Label(a.tr("Drop SCM file to open in editor"))
		a.takeWorkspaceFileDrop(reviewPane, f, nil, 0, 0, false)
		reviewPane.Children(func() {
			a.scmDiscardPreviewView(c, f)
			if g.editor {
				ui.Row(c).Wrap().Gap(8).Children(func() {
					a.scmFileButtons(c, f)
					ui.Button(c, a.tr("Keep diff in editor")).Disabled(a.activeDiffTab() == nil).OnClick(a.keepSCMDiffTab)
				})
				a.fileColumnsView(c, f)
				return
			}
			if g.review == nil {
				ui.Text(c, a.tr("Choose a file or commit to review changes.")).TextColor(muted)
				return
			}
			if g.reviewRunning && g.review.reviewModel == nil {
				ui.Text(c, a.tr("Reading selected versions…")).TextColor(muted)
				return
			}
			ui.Row(c).Wrap().Gap(8).Children(func() {
				if g.choice.entry != nil && g.choice.commit == nil {
					label := "Stage SCM file"
					unstage := g.choice.group == groupStaged
					if unstage {
						label = "Unstage SCM file"
					}
					ui.Button(c, a.tr(label)).Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.runSourceIndex(f, unstage, false, false) })
					if !unstage && !g.choice.entry.Untracked() && !g.choice.entry.Submodule() {
						ui.Button(c, a.tr("Revert SCM file")).Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.prepareSourceDiscard(f) })
					}
				}
				ui.Button(c, a.tr("Keep diff in editor")).OnClick(a.keepSCMDiffTab)
				ui.Button(c, a.tr("SCM inline diff")).OnClick(func() { setReviewLayout(g.review, "inline") })
				ui.Button(c, a.tr("SCM side by side")).OnClick(func() { setReviewLayout(g.review, "split") })
				ui.Button(c, a.tr("SCM auto layout")).OnClick(func() { setReviewLayout(g.review, "") })
				if g.reviewRunning {
					ui.Text(c, a.tr("Reading versions…")).FontSize(11).TextColor(muted)
				}
			})
			a.splitDiffView(c, g.review)
		})
	})
	if g.focusList {
		g.list.Handle.Focus(c)
		g.focusList = false
	}
}

func (a *application) scmFileButtons(c *ui.Context, f *fileWorkspace) {
	g := f.sourceControl()
	if g.choice.entry == nil || g.choice.commit != nil {
		return
	}
	if tab := a.activeDiffTab(); tab != nil && tab.state.choice.commit != nil {
		return
	}
	ui.Text(c, f.tree.Rel(g.choice.entry.Path)).SingleLine().MaxWidth(240).TextColor(muted).Tooltip(g.choice.entry.Path)
	unstage := g.choice.group == groupStaged
	label := "Stage SCM file"
	if unstage {
		label = "Unstage SCM file"
	}
	ui.Button(c, a.tr(label)).Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.runSourceIndex(f, unstage, false, false) })
	if !unstage && !g.choice.entry.Untracked() && !g.choice.entry.Submodule() {
		ui.Button(c, a.tr("Revert SCM file")).Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.prepareSourceDiscard(f) })
	}
}

func newSCMReview(root string) *sessionView {
	// This object owns rendering state only; it is never registered as an agent
	// session. reviewOnly is checked by both hunk rendering and mutation guards.
	return &sessionView{data: &workspace.Session{ID: "scm:" + root, Dir: root}, reviewOnly: true, reviewAuto: true}
}

func (a *application) requestSCMReview(f *fileWorkspace, choice scmChoice) {
	f.sourceControl().editor = false
	f.scm.focusList = false
	a.requestSCMReviewState(f, f.sourceControl(), choice)
}

func (a *application) requestSCMReviewState(f *fileWorkspace, g *scmState, choice scmChoice) {
	if !choice.all {
		g.revealPath = ""
		g.revealLayer = ""
	}
	changed := g.choice.key != choice.key
	if changed {
		g.stopLive()
		g.discardPreview = nil
		g.discardBatch = nil
		g.discardGeneration++
	}
	// A periodic refresh must not supersede the same selection's in-flight
	// read: larger repositories can take longer than the polling interval.
	// Selection changes still invalidate it, and HEAD is checked on publish.
	if g.reviewRunning && !changed {
		return
	}
	g.choice = choice
	g.reviewGeneration++
	if choice.key == "" {
		if g.review != nil {
			g.review.reviewBuild++
		}
		g.review = nil
		return
	}
	if changed && g.review != nil {
		g.review.reviewRevealPath = ""
		g.review.reviewRevealLayer = ""
		g.review.reviewList.ScrollTo(0, ui.Start)
		g.review.reviewBuild++
		g.review.reviewModel = nil
		g.review.reviewLoading = false
	}
	if g.repo == nil || g.status == nil || g.reviewRunning {
		return
	}
	if g.review == nil {
		g.review = newSCMReview(f.root)
		if a.settings != nil {
			setReviewLayout(g.review, a.settings.DiffLayout)
		}
	}
	if choice.commit != nil || choice.all || choice.entry != nil {
		a.requestLiveSCMState(f, g, choice)
		return
	}
}
