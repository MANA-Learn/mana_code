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
}
type scmChoice struct {
	all    bool
	entry  *git.Entry
	commit *git.Commit
	group  scmGroup
	key    string
}
type scmState struct {
	ctx               context.Context
	cancel            context.CancelFunc
	repo              *git.Repo
	status            *git.Status
	history           []git.Commit
	graph             []graphRow
	graphWidth        int
	rows              []scmRow
	list              ui.ListState
	running, stale    bool
	err               string
	limit, historyN   int
	historyHead       string
	all, historyAll   bool
	forceHistory      bool
	timer             *time.Timer
	choice            scmChoice
	revealPath        string
	review            *sessionView
	reviewGeneration  int
	reviewRunning     bool
	hasIndexUndo      bool
	hasDiscardUndo    bool
	discardPreview    *sourcecontrol.DiscardPlan
	message           string
	amend, needsStage bool
	commitPush        bool
	commitPreview     *sourcecontrol.CommitPlan
	undoCommitPreview *sourcecontrol.UndoCommitPlan
	undoCommitDraft   string
	operationPreview  *sourcecontrol.OperationPlan
}

func (f *fileWorkspace) sourceControl() *scmState {
	if f.scm == nil {
		f.scm = &scmState{stale: true, limit: 50}
		f.scm.ctx, f.scm.cancel = context.WithCancel(context.Background())
		f.scm.list.Key = func(i int) any {
			if i >= 0 && i < len(f.scm.rows) {
				return f.scm.rows[i].key
			}
			return i
		}
	}
	return f.scm
}
func (a *application) openSCM() {
	f := a.fileSpace()
	if f == nil {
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
		g.revealPath = ""
		g.stale = true
		a.requestSCMReview(f, scmChoice{all: true, key: "all"})
	}
}

func (a *application) activeReview() *sessionView {
	if a.scmVisible {
		if f := a.fileSpace(); f != nil && f.scm != nil {
			return f.scm.review
		}
		return nil
	}
	return a.selected
}
func (a *application) refreshSCM() {
	if f := a.fileSpace(); f != nil {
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
	all, oldAll, force := g.all, g.historyAll, g.forceHistory
	g.forceHistory = false
	oldHistory, oldGraph := g.history, g.graph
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
		graphWidth := graphLanes(graph)
		if err == nil {
			rows = buildSCMRows(f.root, status, history, limit)
		}
		hasIndexUndo := indexManager != nil && indexManager.HasUndo(repo)
		hasDiscardUndo := indexManager != nil && indexManager.HasDiscardUndo(repo)
		a.post(func() {
			g.running = false
			if f.closed {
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
				g.repo, g.status = repo, status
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
					a.requestSCMReview(f, refreshedSCMChoice(g.choice, rows))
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
	rows = append(rows, scmRow{key: "commits", label: fmt.Sprintf("Commits · %d", len(history)), header: true})
	for i := range history {
		cm := history[i]
		var names []string
		for _, ref := range cm.Refs {
			names = append(names, ref.Name)
		}
		refs := strings.Join(names, " · ")
		tip := fmt.Sprintf("%s\n%s <%s>\n%s\n%s\n\n%s", cm.Hash, cm.Author, cm.Email, cm.Time.Format(time.RFC3339), refs, cm.Body)
		rows = append(rows, scmRow{key: "commit:" + cm.Hash, label: cm.Subject, tip: tip, refs: refs, commit: &cm, graph: i})
	}
	if len(history) == limit {
		rows = append(rows, scmRow{key: "more", label: "Load more commits…", more: true})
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
	a.followSCM(f)
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		title := "SOURCE CONTROL"
		if g.status != nil {
			branch := g.status.Branch
			if branch == "" {
				branch = "detached " + git.ShortHash(g.status.Head)
			}
			if g.status.Head == "" {
				branch += " · no commits yet"
			}
			title += " · " + branch
		}
		ui.Text(c, title).Bold().Grow(1).MinWidth(180).SingleLine().Tooltip(title)
		ui.Button(c, "Refresh source control").OnClick(func() { g.forceHistory = true; g.stale = true })
		ui.Button(c, "Branches").Disabled(a.busy || g.repo == nil).OnClick(a.openBranchPicker)
		ui.Button(c, "Review comments").OnClick(a.openReviewComments)
		ui.Button(c, "Fetch").Disabled(a.busy || g.repo == nil).OnClick(func() { a.gitNetwork("Fetch") })
		ui.Button(c, "Pull").Disabled(!a.repositoryWriteAllowed(f, g.repo)).OnClick(func() { a.gitNetwork("Pull") })
		ui.Button(c, "Push").Disabled(a.busy || g.repo == nil || g.status == nil || g.status.Branch == "").OnClick(func() { a.gitNetwork("Push") })
		ui.Button(c, "Back to files").OnClick(func() { a.scmVisible = false; a.showFiles = true })
		if a.selected != nil {
			ui.Button(c, "Back to session").OnClick(func() { a.scmVisible = false })
		}
	})
	ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Button(c, "Review all changes").Disabled(g.repo == nil).OnClick(func() { a.requestSCMReview(f, scmChoice{all: true, key: "all"}) })
		ui.Button(c, "Stage all SCM").Disabled(!a.sourceIndexAllowed(f) || !scmBatchAvailable(g.status, false)).OnClick(func() { a.runSourceIndex(f, false, true, false) })
		ui.Button(c, "Unstage all SCM").Disabled(!a.sourceIndexAllowed(f) || !scmBatchAvailable(g.status, true)).OnClick(func() { a.runSourceIndex(f, true, true, false) })
		ui.Button(c, "Undo SCM index").Disabled(!a.sourceIndexAllowed(f) || !g.hasIndexUndo).OnClick(func() { a.runSourceIndex(f, false, false, true) })
		ui.Button(c, "Undo SCM file revert").Disabled(!a.sourceIndexAllowed(f) || !g.hasDiscardUndo).OnClick(func() { a.applySourceDiscard(f, nil, true) })
		ui.Checkbox(c, &g.all, "All branches").OnClick(func() { g.stale = true })
	})
	location := "Folder · " + remote.Display(f.root)
	if g.repo != nil && g.repo.Root != f.root {
		location += " · Repository · " + remote.Display(g.repo.Root)
	}
	ui.Text(c, location).SingleLine().FontSize(11).TextColor(muted).Tooltip(location)
	if g.err != "" {
		ui.Text(c, "Source control: "+g.err).TextColor(amber).SingleLine()
	}
	if g.repo == nil && !g.running {
		ui.Text(c, "No Git repository found. Files, search and previews remain available.").TextColor(muted)
		return
	}
	ui.Row(c).Grow(1).MinHeight(0).Gap(10).AlignItems(ui.Stretch).Children(func() {
		ui.Column(c).Width(260).Background(panel).Children(func() {
			a.scmCommitView(c, f)
			if g.running {
				ui.Text(c, "Refreshing…").FontSize(11).TextColor(muted).Padding(6)
			}
			ui.List(c, &g.list, len(g.rows), func(i int) {
				row := g.rows[i]
				if row.header {
					ui.Text(c, row.label).FontSize(11).Bold().TextColor(muted).Padding(9, 7)
					return
				}
				label := row.label
				if row.commit != nil {
					label = "Commit " + row.commit.Short() + ": " + row.label
				} else if !row.more {
					label = groupNames[row.group] + ": " + row.label
				}
				button := ui.ButtonBase(c.Key(row.key)).Label(label).FillWidth().Height(34).Padding(4, 7).Gap(6)
				if row.tip != "" {
					button.Tooltip(row.tip)
				}
				if row.key == g.choice.key {
					button.Background(a.pal.Active)
				}
				if button.Clicked() {
					if row.more {
						g.limit += 50
						g.stale = true
					} else {
						choice := scmChoice{key: row.key, group: row.group}
						if row.commit != nil {
							choice.commit = row.commit
						} else {
							entry := row.entry
							choice.entry = &entry
						}
						a.requestSCMReview(f, choice)
					}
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
					} else if !row.more {
						letter := row.entry.Letter()
						if row.group == groupStaged {
							letter = row.entry.X
						}
						ui.Text(c, string(letter)).TextColor(accent).Width(15)
					}
					ui.Text(c, strings.TrimSpace(row.label)).SingleLine().FontSize(12).Grow(1).MinWidth(0)
					if row.refs != "" {
						ui.Text(c, row.refs).SingleLine().FontSize(10).TextColor(amber).MaxWidth(100)
					}
				})
			}).Grow(1).MinHeight(0)
		})
		ui.Column(c).Grow(1).MinWidth(0).Gap(6).Children(func() {
			a.scmDiscardPreviewView(c, f)
			if g.review == nil {
				ui.Text(c, "Choose a file or commit to review saved changes.").TextColor(muted)
				return
			}
			if g.reviewRunning && g.review.reviewModel == nil {
				ui.Text(c, "Reading selected versions…").TextColor(muted)
				return
			}
			ui.Row(c).Wrap().Gap(8).Children(func() {
				if g.choice.entry != nil && g.choice.commit == nil {
					label := "Stage SCM file"
					unstage := g.choice.group == groupStaged
					if unstage {
						label = "Unstage SCM file"
					}
					ui.Button(c, label).Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.runSourceIndex(f, unstage, false, false) })
					if !unstage && !g.choice.entry.Untracked() {
						ui.Button(c, "Revert SCM file").Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.prepareSourceDiscard(f) })
					}
				}
				ui.Button(c, "SCM inline diff").OnClick(func() { setReviewLayout(g.review, "inline") })
				ui.Button(c, "SCM side by side").OnClick(func() { setReviewLayout(g.review, "split") })
				ui.Button(c, "SCM auto layout").OnClick(func() { setReviewLayout(g.review, "") })
				if g.reviewRunning {
					ui.Text(c, "Reading versions…").FontSize(11).TextColor(muted)
				}
			})
			a.splitDiffView(c, g.review)
		})
	})
}

func newSCMReview(root string) *sessionView {
	// This object owns rendering state only; it is never registered as an agent
	// session. reviewOnly is checked by both hunk rendering and mutation guards.
	return &sessionView{data: &workspace.Session{ID: "scm:" + root, Dir: root}, reviewOnly: true, reviewAuto: true}
}

func (a *application) requestSCMReview(f *fileWorkspace, choice scmChoice) {
	g := f.sourceControl()
	if !choice.all {
		g.revealPath = ""
	}
	changed := g.choice.key != choice.key
	if changed {
		g.discardPreview = nil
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
	gen, repo, head := g.reviewGeneration, g.repo, g.status.Head
	g.reviewRunning = true
	go func() {
		inputs, label, err := readSCMSelection(f.root, repo, head, choice)
		a.post(func() {
			g.reviewRunning = false
			if f.closed {
				return
			}
			if g.reviewGeneration != gen || g.status != nil && g.status.Head != head {
				a.requestSCMReview(f, g.choice)
				return
			}
			if err != nil {
				a.reportError("Source control preview: " + err.Error())
				return
			}
			g.review.reviewInputs, g.review.reviewLabel = inputs, label
			if g.revealPath != "" {
				g.review.reviewRevealPath = g.revealPath
				g.revealPath = ""
			}
			a.buildReview(g.review)
		})
	}()
}
