// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/git.go continueOp/abortOp/abortOpOf at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA adds repository-wide
// buffer guards, durable recovery evidence and stale-plan checks.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/sourcecontrol"
	"strings"
)

func (a *application) sourceOperationAllowed() bool {
	f := a.fileSpace()
	if f == nil {
		return false
	}
	g := f.sourceControl()
	return g.status != nil && g.status.Op != "" && a.repositoryWriteAllowed(f, g.repo)
}

func (a *application) scmOperationView(c *ui.Context, f *fileWorkspace) {
	g := f.sourceControl()
	op := g.status.Op
	allowed := a.repositoryWriteAllowed(f, g.repo)
	if p := g.operationPreview; p != nil && (p.Operation() != op || p.Message() != strings.TrimSpace(g.message)) {
		g.operationPreview = nil
	}
	ui.Column(c).Padding(8).Gap(6).Children(func() {
		ui.Text(c, op.Title()+a.tr(" in progress")).Bold().FontSize(12).TextColor(amber)
		ui.Text(c, a.tr("Resolve conflicts, save and stage the files, then continue.")).FontSize(11).TextColor(muted)
		if op != git.OpRebase {
			a.textArea(c.Key(f.root+":scm-commit-message"), &g.message).Label(a.tr("Commit Message")).Placeholder(a.tr("Use Git's message when empty…")).MinHeight(52).MaxHeight(100).FontSize(12).Disabled(a.busy)
		}
		ui.Row(c).Wrap().Gap(6).Children(func() {
			ui.Button(c, a.tr("Continue Git operation")).Disabled(!allowed).OnClick(func() { a.prepareSourceOperation(f, false) })
			ui.Button(c, a.tr("Abort Git operation…")).Disabled(!allowed).OnClick(func() { a.prepareSourceOperation(f, true) })
		})
		if p := g.operationPreview; p != nil {
			action := "Continue"
			if p.Aborting() {
				action = "Abort"
				ui.Text(c, a.tr("Abort lets Git restore HEAD, index and files to before this operation; conflict resolutions may be lost.")).FontSize(11).TextColor(amber)
			}
			ui.Text(c, a.tr("Affects the entire repository: ")+remote.Display(p.Repository())).FontSize(11).Tooltip(remote.Display(p.Repository()))
			ui.Text(c, fmt.Sprintf(a.tr("Save recovery evidence for %d local paths before running. Recovery is manual."), p.Count())).FontSize(10).TextColor(muted)
			ui.Row(c).Wrap().Gap(6).Children(func() {
				ui.Button(c, fmt.Sprintf(a.tr("Confirm %s operation"), a.tr(strings.ToLower(action)))).Disabled(!allowed).OnClick(func() { a.applySourceOperation(f, *p) })
				ui.Button(c, a.tr("Cancel Git operation action")).OnClick(func() { a.cancelCommandMacro(); g.operationPreview = nil })
			})
		}
	})
}

func (a *application) prepareSourceOperation(f *fileWorkspace, abort bool) {
	if f == nil {
		return
	}
	g := f.sourceControl()
	r := g.repo
	if !a.repositoryWriteAllowed(f, r) {
		a.status = "Save repository buffers, stop its terminals and wait for file IO before continuing or aborting. Managed agent sessions stay protected."
		return
	}
	if g.status == nil || g.status.Op == "" {
		return
	}
	op, draft := g.status.Op, g.message
	g.operationPreview, g.commitPreview, g.undoCommitPreview = nil, nil, nil
	g.needsStage, g.commitPush = false, false
	manager := a.sourceIndexManager()
	scope := &fileWorkspace{root: r.Root}
	a.lockSourceIndex(scope, true)
	a.job("Preparing "+op.Title()+" action…", func() (func(), error) {
		p, err := manager.PreviewOperation(r, op, abort, draft)
		confirm := abort || f.root != r.Root
		var result sourcecontrol.OperationResult
		if err == nil && !confirm {
			result, err = manager.ApplyOperation(r, p)
		}
		return func() {
			a.lockSourceIndex(scope, false)
			a.refreshRepositoryViews(r.Root)
			if f.closed {
				return
			}
			if err != nil {
				a.reportError("Git operation: " + err.Error())
				return
			}
			if confirm {
				if g.message == draft {
					g.operationPreview = &p
					a.status = "Review the repository-wide Git operation."
				}
				return
			}
			a.sourceOperationFinished(f, p, draft, result)
		}, nil
	})
}

func (a *application) applySourceOperation(f *fileWorkspace, p sourcecontrol.OperationPlan) {
	g := f.sourceControl()
	r := g.repo
	if !a.repositoryWriteAllowed(f, r) || p.Repository() != r.Root || p.Message() != strings.TrimSpace(g.message) {
		return
	}
	draft := g.message
	g.operationPreview = nil
	manager := a.sourceIndexManager()
	scope := &fileWorkspace{root: r.Root}
	a.lockSourceIndex(scope, true)
	a.job("Running "+p.Operation().Title()+" action…", func() (func(), error) {
		result, err := manager.ApplyOperation(r, p)
		return func() {
			a.lockSourceIndex(scope, false)
			a.refreshRepositoryViews(r.Root)
			if f.closed {
				return
			}
			if err != nil {
				a.reportError("Git operation: " + err.Error())
				return
			}
			a.sourceOperationFinished(f, p, draft, result)
		}, nil
	})
}

func (a *application) sourceOperationFinished(f *fileWorkspace, p sourcecontrol.OperationPlan, draft string, result sourcecontrol.OperationResult) {
	g := f.sourceControl()
	if p.Operation() != git.OpRebase && result.Remaining == "" && g.message == draft {
		g.message = ""
		g.amend = false
	}
	label := p.Operation().Title()
	switch {
	case result.Conflicts:
		a.status = label + " stopped again for conflicts. Resolve and stage them, then continue."
	case result.Remaining != "":
		a.status = label + " is still paused; review Git's state before continuing."
	case p.Aborting():
		a.status = label + " aborted."
	default:
		a.status = label + " complete."
	}
	a.status += " Recovery: " + result.Recovery
}
