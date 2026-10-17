// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Commit message/amend/stage-all flow adapted from Mayoi scm.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA adds scope disclosure,
// index/ref recovery, workspace binding and existing native-buffer locks.
package main

import (
	"errors"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/sourcecontrol"
	"path/filepath"
	"strings"
)

func (a *application) scmCommitView(c *ui.Context, f *fileWorkspace) {
	g := f.sourceControl()
	allowed := a.sourceIndexAllowed(f) && g.repo != nil
	if g.commitPreview != nil && (g.commitPreview.Message() != strings.TrimSpace(g.message) || g.commitPreview.Amend() != g.amend) {
		g.commitPreview = nil
	}
	if g.undoCommitPreview != nil && g.message != g.undoCommitDraft {
		g.undoCommitPreview = nil
	}
	ui.Column(c).Padding(8).Gap(6).Children(func() {
		box := a.textArea(c.Key(f.root+":scm-commit-message"), &g.message).Label("Commit Message").Placeholder("Commit staged changes…").MinHeight(52).MaxHeight(120).FontSize(12).Disabled(a.busy)
		if allowed && strings.TrimSpace(g.message) != "" && a.defaultShortcut(box, "git.commit", ui.Cmd, ui.KeyEnter) {
			a.prepareSourceCommit(f, false)
		}
		ui.Row(c).Wrap().Gap(6).Children(func() {
			label := "Commit"
			if g.amend {
				label = "Amend commit"
			}
			ui.Button(c, label).Disabled(!allowed || strings.TrimSpace(g.message) == "").OnClick(func() { a.prepareSourceCommit(f, false) })
			ui.Checkbox(c, &g.amend, "Amend").Disabled(a.busy || g.status == nil || g.status.Head == "").OnClick(func() {
				if g.amend {
					a.loadAmendMessage(f)
				}
			})
			ui.Button(c, "Undo last commit").Disabled(!allowed || g.status == nil || g.status.Head == "").OnClick(func() { a.prepareSourceUndoCommit(f) })
		})
		if g.needsStage {
			ui.Text(c, "Nothing staged. Stage changes in this opened folder and commit?").FontSize(11).TextColor(amber)
			ui.Row(c).Wrap().Gap(6).Children(func() {
				ui.Button(c, "Stage all & commit").Disabled(!allowed).OnClick(func() { a.prepareSourceCommit(f, true) })
				ui.Button(c, "Cancel commit").OnClick(func() { a.cancelCommandMacro(); g.needsStage = false })
			})
		}
		if p := g.commitPreview; p != nil {
			ui.Text(c, fmt.Sprintf("Commit includes %d staged paths outside this folder (%d total).", p.Outside(), p.Count())).FontSize(11).TextColor(amber)
			ui.Text(c, "Repository: "+remote.Display(p.Repository())).FontSize(10).SingleLine().Tooltip(remote.Display(p.Repository()))
			paths := p.OutsidePreview(8)
			ui.Scroll(c).MaxHeight(80).Children(func() {
				for _, path := range paths {
					rel, _ := filepath.Rel(p.Repository(), path)
					ui.Text(c, filepath.ToSlash(rel)).FontSize(10).SingleLine().Tooltip(remote.Display(path))
				}
			})
			if remaining := p.Outside() - len(paths); remaining > 0 {
				ui.Text(c, fmt.Sprintf("… and %d more paths", remaining)).FontSize(10).TextColor(muted)
			}
			ui.Row(c).Wrap().Gap(6).Children(func() {
				ui.Button(c, "Review repository").Disabled(!allowed).OnClick(func() { a.activateFolder(p.Repository(), true); a.openSCM() })
				ui.Button(c, "Confirm repository commit").Disabled(!allowed).OnClick(func() { a.applySourceCommit(f, *p) })
				ui.Button(c, "Cancel commit").OnClick(func() { a.cancelCommandMacro(); g.commitPreview = nil })
			})
		}
		if p := g.undoCommitPreview; p != nil {
			subject, _, _ := strings.Cut(p.Message(), "\n")
			ui.Text(c, "Undo latest commit: "+subject).FontSize(11).TextColor(amber).SingleLine().Tooltip(p.Message())
			ui.Text(c, "Keep the index and working files.").FontSize(10).TextColor(muted)
			ui.Row(c).Wrap().Gap(6).Children(func() {
				ui.Button(c, "Confirm undo commit").Disabled(!allowed).OnClick(func() { a.applySourceUndoCommit(f, *p) })
				ui.Button(c, "Cancel undo commit").OnClick(func() { a.cancelCommandMacro(); g.undoCommitPreview = nil })
			})
		}
	})
}

func (a *application) prepareSourceCommit(f *fileWorkspace, stage bool) {
	if !a.sourceIndexAllowed(f) {
		return
	}
	g := f.sourceControl()
	if g.repo == nil {
		return
	}
	req := sourcecontrol.CommitRequest{Scope: f.root, Message: g.message, Amend: g.amend}
	g.undoCommitPreview = nil
	manager, r := a.sourceIndexManager(), g.repo
	a.lockSourceIndex(f, true)
	a.job("Preparing Git commit…", func() (func(), error) {
		var err error
		if stage {
			var p sourcecontrol.Plan
			p, err = manager.Preview(r, sourcecontrol.Request{Scope: f.root, All: true})
			if err == nil {
				_, err = manager.Apply(r, p)
			}
			if errors.Is(err, sourcecontrol.ErrNoMatchingChanges) {
				err = nil
			}
		}
		var p sourcecontrol.CommitPlan
		if err == nil {
			p, err = manager.PreviewCommit(r, req)
		}
		needsStage := errors.Is(err, sourcecontrol.ErrNothingStaged)
		preview := err == nil && p.Outside() > 0
		if err == nil && !preview {
			_, err = manager.Commit(r, p)
		}
		return func() {
			a.lockSourceIndex(f, false)
			if f.closed {
				return
			}
			g.stale = true
			g.forceHistory = true
			g.needsStage = needsStage
			if needsStage {
				a.status = "No staged changes. Review the stage-all choice."
				return
			}
			if err != nil {
				a.reportError("Commit: " + err.Error())
				return
			}
			if preview {
				if g.message == req.Message && g.amend == req.Amend {
					g.commitPreview = &p
					a.status = "Review staged changes outside the opened folder before committing."
				}
				return
			}
			a.sourceCommitFinished(f, req.Message, req.Amend)
		}, nil
	})
}
func (a *application) applySourceCommit(f *fileWorkspace, p sourcecontrol.CommitPlan) {
	if !a.sourceIndexAllowed(f) {
		return
	}
	g := f.sourceControl()
	if g.repo == nil || p.Message() != strings.TrimSpace(g.message) || p.Amend() != g.amend {
		return
	}
	manager, r := a.sourceIndexManager(), g.repo
	g.commitPreview = nil
	a.lockSourceIndex(f, true)
	a.job("Committing staged repository changes…", func() (func(), error) {
		_, err := manager.Commit(r, p)
		return func() {
			a.lockSourceIndex(f, false)
			if f.closed {
				return
			}
			g.stale = true
			g.forceHistory = true
			if err != nil {
				a.reportError("Commit: " + err.Error())
				return
			}
			a.sourceCommitFinished(f, p.Message(), p.Amend())
		}, nil
	})
}
func (a *application) sourceCommitFinished(f *fileWorkspace, message string, amend bool) {
	g := f.sourceControl()
	if strings.TrimSpace(g.message) == strings.TrimSpace(message) && g.amend == amend {
		g.message = ""
		g.amend = false
	}
	g.commitPreview = nil
	g.needsStage = false
	g.undoCommitPreview = nil
	g.stale = true
	g.forceHistory = true
	a.status = "Git commit complete. Recovery record saved."
	for _, session := range a.sessions {
		if session.data.Dir == f.root {
			a.refreshSession(session)
		}
	}
}
func (a *application) prepareSourceUndoCommit(f *fileWorkspace) {
	if !a.sourceIndexAllowed(f) {
		return
	}
	g := f.sourceControl()
	if g.repo == nil {
		return
	}
	manager, r := a.sourceIndexManager(), g.repo
	draft := g.message
	g.commitPreview = nil
	g.needsStage = false
	a.job("Reading latest commit…", func() (func(), error) {
		p, err := manager.PreviewUndoCommit(r)
		return func() {
			if f.closed {
				return
			}
			if err != nil {
				a.reportError("Undo commit: " + err.Error())
				return
			}
			if g.message == draft {
				g.undoCommitDraft = draft
				g.undoCommitPreview = &p
			}
		}, nil
	})
}
func (a *application) applySourceUndoCommit(f *fileWorkspace, p sourcecontrol.UndoCommitPlan) {
	if !a.sourceIndexAllowed(f) {
		return
	}
	g := f.sourceControl()
	if g.repo == nil {
		return
	}
	manager, r := a.sourceIndexManager(), g.repo
	g.undoCommitPreview = nil
	a.lockSourceIndex(f, true)
	a.job("Saving recovery and undoing latest commit…", func() (func(), error) {
		_, err := manager.UndoCommit(r, p)
		return func() {
			a.lockSourceIndex(f, false)
			if f.closed {
				return
			}
			g.stale = true
			g.forceHistory = true
			if err != nil {
				a.reportError("Undo commit: " + err.Error())
				return
			}
			if strings.TrimSpace(g.message) == "" {
				g.message = p.Message()
			}
			g.amend = false
			g.commitPreview = nil
			g.needsStage = false
			a.status = "Latest commit undone; index and working files preserved."
			for _, session := range a.sessions {
				if session.data.Dir == f.root {
					a.refreshSession(session)
				}
			}
		}, nil
	})
}

func (a *application) loadAmendMessage(f *fileWorkspace) {
	g := f.sourceControl()
	if !g.amend || g.message != "" || g.repo == nil || a.busy {
		return
	}
	r := g.repo
	a.job("Reading commit message…", func() (func(), error) {
		message, err := r.CommitMessage()
		return func() {
			if f.closed {
				return
			}
			if err != nil {
				a.reportError("Amend: " + err.Error())
				return
			}
			if g.amend && g.message == "" {
				g.message = message
			}
		}, nil
	})
}
func (a *application) sourceCommitCommand(amend, undo bool) {
	f := a.fileSpace()
	if f == nil {
		return
	}
	a.openSCM()
	g := f.sourceControl()
	if g.repo == nil {
		a.reportError("Wait for source control to load, then prepare the commit.")
		return
	}
	if undo {
		a.prepareSourceUndoCommit(f)
		return
	}
	if amend {
		g.amend = true
		a.loadAmendMessage(f)
		return
	}
	if strings.TrimSpace(g.message) == "" {
		a.reportError("Write a commit message in Source Control.")
		return
	}
	a.prepareSourceCommit(f, false)
}
