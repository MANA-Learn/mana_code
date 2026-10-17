// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// File discard/confirmation flow follows Mayoi cmd/mayoi/scm.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; MANA adds scoped
// preview, recovery records, index locks and existing document IO guards.
package main

import (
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
	m := a.sourceIndexManager()
	a.lockSourceIndex(f, true)
	a.job("Previewing source file revert…", func() (func(), error) {
		p, e := m.PreviewDiscard(g.repo, f.root, path)
		return func() {
			a.lockSourceIndex(f, false)
			if f.closed {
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
	p := g.discardPreview
	if p == nil {
		return
	}
	ui.Column(c).Gap(5).Padding(8).Background(a.pal.Removed.Alpha(.1)).Children(func() {
		ui.Text(c, "Revert saved file to its index version: "+remote.Display(p.Path())).FontSize(11).SingleLine().Tooltip(remote.Display(p.Path()))
		ui.Text(c, "Staged changes stay staged. Original file bytes get a recovery record.").FontSize(11).TextColor(muted)
		ui.Row(c).Wrap().Gap(8).Children(func() {
			ui.Button(c, "Confirm SCM file revert").Disabled(!a.sourceIndexAllowed(f)).OnClick(func() { a.applySourceDiscard(f, p, false) })
			ui.Button(c, "Cancel SCM file revert").OnClick(func() { a.cancelCommandMacro(); g.discardPreview = nil })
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
	a.lockSourceIndex(f, true)
	a.job("Applying protected source file revert…", func() (func(), error) {
		var record string
		var e error
		if undo {
			record, e = m.UndoDiscard(g.repo, f.root)
		} else {
			record, e = m.Discard(g.repo, *p)
		}
		hasUndo := m.HasDiscardUndo(g.repo)
		return func() {
			a.lockSourceIndex(f, false)
			g.discardPreview = nil
			g.hasDiscardUndo = hasUndo
			a.refreshRepositoryViews(g.repo.Root)
			if f.closed {
				return
			}
			if e != nil {
				a.reportError("SCM file revert: " + e.Error())
				return
			}
			a.status = "SCM file operation complete. Recovery: " + filepath.Base(record)
		}, nil
	})
}
