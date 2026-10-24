// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// File discard/confirmation flow follows Mayoi cmd/mayoi/scm.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; MANA adds scoped
// preview, recovery records, index locks and existing document IO guards.
package main

import (
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/sourcecontrol"
	"path/filepath"
)

func (a *application) prepareSourceDiscard(f *fileWorkspace) {
	if !a.sourceIndexAllowed(f) {
		return
	}
	g := f.sourceControl()
	if g.repo == nil || g.choice.entry == nil || g.choice.commit != nil || g.choice.entry.Untracked() {
		return
	}
	path := g.choice.entry.Path
	row := scmRow{entry: *g.choice.entry, key: g.choice.key, group: g.choice.group}
	if entries := g.scmActionEntries(row); len(entries) > 1 {
		a.prepareSCMDiscardRows(f, row)
		return
	}
	g.discardGeneration++
	g.discardBatch = nil
	generation, repo := g.discardGeneration, g.repo
	m := a.sourceIndexManager()
	a.lockSourceIndex(f, true)
	a.job("Previewing source file revert…", func() (func(), error) {
		p, e := m.PreviewDiscard(repo, f.root, path)
		return func() {
			a.lockSourceIndex(f, false)
			if f.closed || g.discardGeneration != generation {
				return
			}
			if e != nil {
				a.reportError("Revert SCM file: " + e.Error())
				return
			}
			if g.choice.entry != nil && g.choice.entry.Path == path {
				g.discardPreview = &p
			}
			a.status = "Review the file revert before confirming."
		}, nil
	})
}

func (a *application) scmDiscardPreviewView(c *ui.Context, f *fileWorkspace) {
	g := f.sourceControl()
	if p := g.discardBatch; p != nil {
		ui.Column(c).Gap(5).Padding(8).Background(a.pal.Removed.Alpha(.1)).Children(func() {
			paths := p.Paths()
			title := fmt.Sprintf(a.tr("Discard the changes of %d files?"), p.Count())
			if p.Count() == 1 {
				title = fmt.Sprintf(a.tr("Discard the changes of %s?"), filepath.Base(paths[0]))
				if p.UntrackedCount() == 1 {
					title = fmt.Sprintf(a.tr("Move %s to Trash?"), filepath.Base(paths[0]))
					if remote.Is(f.root) {
						title = fmt.Sprintf(a.tr("Delete %s on the SSH host?"), filepath.Base(paths[0]))
					}
				}
			}
			ui.Text(c, a.tr(title)).Bold()
			message := "Tracked files return to the index. Untracked files go to Trash. Original bytes are saved for recovery."
			if remote.Is(f.root) {
				message = "Tracked files return to the index. Untracked files are deleted. Original bytes are saved for recovery."
			}
			ui.Text(c, a.tr(message)).FontSize(11)
			ui.List(c.Key("discard-files"), nil, len(paths), func(i int) {
				rel, _ := filepath.Rel(f.root, paths[i])
				ui.Text(c, filepath.ToSlash(rel)).SingleLine().FontSize(11).Height(24).Tooltip(remote.Display(paths[i]))
			}).Height(float32(min(len(paths), 5) * 24)).FillWidth()
			ui.Row(c).Gap(8).Children(func() {
				ui.Button(c, a.tr("Confirm SCM group discard")).Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.applySCMDiscardBatch(f, p) })
				ui.Button(c, a.tr("Cancel SCM group discard")).OnClick(func() { g.discardGeneration++; g.discardBatch = nil; a.cancelCommandMacro() })
			})
		})
		return
	}
	p := g.discardPreview
	if p == nil {
		return
	}
	ui.Column(c).Gap(5).Padding(8).Background(a.pal.Removed.Alpha(.1)).Children(func() {
		ui.Text(c, a.tr("Revert saved file to its index version: ")+remote.Display(p.Path())).FontSize(11).SingleLine().Tooltip(remote.Display(p.Path()))
		ui.Text(c, a.tr("Staged changes stay staged. Original file bytes get a recovery record.")).FontSize(11).TextColor(muted)
		ui.Row(c).Wrap().Gap(8).Children(func() {
			ui.Button(c, a.tr("Confirm SCM file revert")).Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.applySourceDiscard(f, p, false) })
			ui.Button(c, a.tr("Cancel SCM file revert")).OnClick(func() { a.cancelCommandMacro(); g.discardPreview = nil })
		})
	})
}

func (a *application) applySourceDiscard(f *fileWorkspace, p *sourcecontrol.DiscardPlan, undo bool) {
	if !a.sourceIndexAllowed(f) {
		return
	}
	g := f.sourceControl()
	if g.repo == nil || (!undo && p == nil) {
		return
	}
	m := a.sourceIndexManager()
	repo, repoGeneration := g.repo, g.repoGeneration
	a.lockSourceIndex(f, true)
	a.job("Applying protected source file revert…", func() (func(), error) {
		var record string
		var e error
		if undo {
			record, e = m.UndoDiscard(repo, f.root, a.scmTrash())
		} else {
			record, e = m.Discard(repo, *p)
		}
		hasUndo := m.HasDiscardUndo(repo)
		return func() {
			a.lockSourceIndex(f, false)
			a.refreshRepositoryViews(repo.Root)
			if f.closed || g.repoGeneration != repoGeneration {
				return
			}
			g.discardPreview = nil
			g.hasDiscardUndo = hasUndo
			if e != nil {
				a.reportError("SCM file revert: " + e.Error())
				return
			}
			a.status = "SCM file operation complete. Recovery: " + filepath.Base(record)
		}, nil
	})
}

func (a *application) scmTrash() func(string) error {
	if a.sourceTrash != nil {
		return a.sourceTrash
	}
	return mygo.Shell.TrashItem
}

// Adapt Mayoi discardChosen: selection is limited to working/untracked files;
// an action on an unselected row never expands to the current selection.
func (a *application) prepareSCMDiscardRows(f *fileWorkspace, row scmRow) {
	if !a.sourceIndexAllowed(f) || !row.file() || row.group == groupStaged || row.group == groupMerge || row.entry.Submodule() {
		return
	}
	g := f.sourceControl()
	if g.repo == nil {
		return
	}
	var paths []string
	if !g.selection.Has(row.key) {
		paths = []string{row.entry.Path}
	} else {
		for _, r := range g.visibleRows() {
			if r.file() && g.selection.Has(r.key) && r.group != groupStaged && r.group != groupMerge && !r.entry.Submodule() {
				paths = append(paths, r.entry.Path)
			}
		}
	}
	if len(paths) == 0 {
		return
	}
	g.discardGeneration++
	generation := g.discardGeneration
	repo := g.repo
	g.discardBatch = nil
	g.discardPreview = nil
	a.lockSourceIndex(f, true)
	a.job("Previewing reversible group discard…", func() (func(), error) {
		p, err := a.sourceIndexManager().PreviewDiscardBatch(repo, f.root, paths)
		return func() {
			a.lockSourceIndex(f, false)
			if f.closed || g.discardGeneration != generation {
				return
			}
			if err != nil {
				a.reportError("SCM group discard: " + err.Error())
				return
			}
			g.discardBatch = &p
			a.status = "Review every selected file before discarding."
		}, nil
	})
}

func (a *application) applySCMDiscardBatch(f *fileWorkspace, p *sourcecontrol.DiscardBatchPlan) {
	if !a.sourceIndexAllowed(f) || p == nil {
		return
	}
	g := f.sourceControl()
	if g.repo == nil || g.discardBatch != p {
		return
	}
	trash := a.scmTrash()
	repo, repoGeneration := g.repo, g.repoGeneration
	a.lockSourceIndex(f, true)
	a.job("Applying reversible group discard…", func() (func(), error) {
		record, err := a.sourceIndexManager().DiscardBatch(repo, *p, trash)
		hasUndo := a.sourceIndexManager().HasDiscardUndo(repo)
		return func() {
			a.lockSourceIndex(f, false)
			a.refreshRepositoryViews(repo.Root)
			if f.closed || g.repoGeneration != repoGeneration {
				return
			}
			if g.discardBatch == p {
				g.discardBatch = nil
			}
			g.hasDiscardUndo = hasUndo
			if err != nil {
				a.reportError("SCM group discard: " + err.Error())
				return
			}
			a.status = "Group discard complete. Recovery: " + filepath.Base(record)
		}, nil
	})
}
