// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi hunks.go and diffview.go stepChange at the UPSTREAM.md pin.
// MANA binds buffer staging to the original workspace and recovery manager.
package main

import (
	"errors"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/linediff"
	"mana/internal/mayoi/review"
	"mana/internal/sourcecontrol"
	"path/filepath"
	"strings"
)

type editorStagePreview struct {
	plan       sourcecontrol.Plan
	repo       *git.Repo
	doc        *editor.Document
	path, root string
	version    uint64
	view       *sessionView
}

func (f *fileWorkspace) clearEditorStagePreview() {
	if p := f.editorStagePreview; p != nil {
		if p.view != nil {
			p.view.reviewBuild++
		}
		f.editorStagePreview = nil
	}
}

func (f *fileWorkspace) invalidateEditorChanges() {
	for _, d := range f.docs {
		d.InvalidateChanges()
	}
}
func (a *application) refreshEditorIndexOwner(root string) {
	for _, s := range a.sessions {
		if s.data != nil && sourcecontrol.WithinScope(root, s.data.Dir) && sourcecontrol.WithinScope(s.data.Dir, root) {
			a.refreshSession(s)
		}
	}
}
func (a *application) bindEditorChanges(f *fileWorkspace, d *editor.Document) {
	if f.stageEditorHunk == nil {
		f.stageEditorHunk = func(doc *editor.Document, h linediff.Hunk) { a.stageEditorChange(f, doc, h) }
		f.canStageEditorHunk = func(doc *editor.Document) bool { return a.editorStageAllowed(f, doc) }
	}
	d.SetStageChangeAction(f.stageEditorHunk, f.canStageEditorHunk)
	if sshOnline(d.Root) {
		d.RefreshChanges(a.post)
	}
}

func (a *application) editorChangeTarget() (*fileWorkspace, *editor.Document) {
	if !a.showFiles || a.scmVisible || a.tabTerminal || a.settingsOpen {
		return nil, nil
	}
	if f := a.fileSpace(); f != nil && f.editorStagePreview != nil {
		return nil, nil
	}
	return a.activeDocument()
}
func (a *application) editorStageAllowed(f *fileWorkspace, d *editor.Document) bool {
	if f == nil || f.loose || d == nil || f.closed || d.ViewClosed() || d.ReadOnly() || d.Saving || d.Conflict || d.Missing || a.busy || a.store == nil || !sshOnline(d.Root) {
		return false
	}
	root := d.ChangeRepository()
	if root == "" || a.runningTerminalIn(root) {
		return false
	}
	for _, space := range a.files {
		for path := range space.opening {
			if sourcecontrol.SameScope(root, path) {
				return false
			}
		}
		for _, other := range space.docs {
			if sourcecontrol.SameScope(root, other.Path()) && (other.Saving || other.Dirty() && !other.SameBuffer(d)) {
				return false
			}
		}
	}
	return true
}

func (a *application) stepChange(step int) {
	if f := a.fileSpace(); f != nil && f.editorStagePreview != nil {
		stepReview(f.editorStagePreview.view, step)
		return
	}
	if _, d := a.editorChangeTarget(); d != nil {
		d.StepChange(step)
		return
	}
	if s := a.activeReview(); s != nil {
		stepReview(s, step)
	}
}
func (a *application) changeNavigationAllowed() bool {
	if f := a.fileSpace(); f != nil && f.editorStagePreview != nil {
		return f.editorStagePreview.view.reviewModel != nil
	}
	if _, d := a.editorChangeTarget(); d != nil {
		_, hs, _ := d.Changes()
		return len(hs) > 0
	}
	return a.activeReview() != nil
}
func (a *application) caretChangeCommand(action string) {
	f, d := a.editorChangeTarget()
	if d == nil {
		return
	}
	h, ok := d.CaretChange()
	if !ok {
		return
	}
	switch action {
	case "Show":
		d.PeekChange()
	case "Revert":
		d.RevertChange(h)
	case "Stage":
		a.stageEditorChange(f, d, h)
	}
}
func (a *application) caretChangeAllowed() bool {
	_, d := a.editorChangeTarget()
	if d == nil {
		return false
	}
	_, ok := d.CaretChange()
	return ok
}
func (a *application) caretStageAllowed() bool {
	f, d := a.editorChangeTarget()
	return d != nil && a.caretChangeAllowed() && a.editorStageAllowed(f, d)
}
func (a *application) caretRevertAllowed() bool {
	_, d := a.editorChangeTarget()
	return d != nil && !d.ReadOnly() && a.caretChangeAllowed()
}

func (a *application) stageEditorChange(f *fileWorkspace, d *editor.Document, h linediff.Hunk) {
	if !a.editorStageAllowed(f, d) {
		a.status = "Stop repository terminals, save other buffers and wait for file IO before staging this buffer change."
		return
	}
	base, hs, version := d.Changes()
	found := false
	for _, have := range hs {
		if have == h {
			found = true
			break
		}
	}
	if !found {
		return
	}
	snapshot, path, crlf, root := d.Snapshot(), d.Path(), d.UsesCRLF(), d.ChangeRepository()
	documentRoot := d.Root
	ownerRepository := sourcecontrol.SameScope(f.root, root)
	gitDir := d.ChangeGitDir()
	manager := a.sourceIndexManager()
	scope := &fileWorkspace{root: root}
	ctx := f.sourceControl().ctx
	d.CloseChange()
	a.lockSourceIndex(scope, true)
	a.job("Staging the editor's selected change…", func() (func(), error) {
		r, err := git.OpenContext(ctx, documentRoot)
		if err == nil && (r.Root != root || r.Dir != gitDir) {
			err = errors.New("repository changed since the editor comparison")
		}
		var checkpoint string
		var p sourcecontrol.Plan
		var proposal []review.Input
		if err == nil {
			p, err = manager.PreviewEditorHunk(r, documentRoot, path, snapshot.String(), crlf, base, h)
			if err == nil && !p.EditorStageExpanded() {
				checkpoint, err = manager.Apply(r, p)
			}
			if err == nil && p.EditorStageExpanded() {
				before, after := p.EditorStageContents()
				rel, _ := filepath.Rel(r.Root, path)
				proposal = []review.Input{{Path: filepath.ToSlash(rel), Old: before, New: strings.ReplaceAll(after, "\r\n", "\n"), OldExists: true, NewExists: true}}
			}
		}
		already := errors.Is(err, sourcecontrol.ErrNoMatchingChanges)
		return func() {
			a.lockSourceIndex(scope, false)
			if err == nil && r != nil && ownerRepository {
				f.sourceControl().repo = r
			}
			if err == nil && p.EditorStageExpanded() {
				if f.closed || d.ViewClosed() || d.Version() != version || d.Path() != path {
					return
				}
				v := newSCMReview(root)
				v.data.ID = "editor-stage:" + f.root
				v.reviewLabel = "Current index  ←  →  Proposed index"
				v.reviewInputs = proposal
				f.clearEditorStagePreview()
				f.editorStagePreview = &editorStagePreview{plan: p, repo: r, doc: d, path: path, root: root, version: version, view: v}
				a.buildReview(v)
				a.status = "Review the combined current-index → proposed-index change before staging."
				return
			}
			a.refreshRepositoryViews(root)
			if f.closed {
				return
			}
			f.sourceControl().stale = true
			if already {
				a.status = "The selected change is already staged."
				return
			}
			if err != nil {
				a.reportError("Stage Change: " + err.Error())
				return
			}
			if ownerRepository {
				f.sourceControl().hasIndexUndo = true
			}
			a.refreshEditorIndexOwner(root)
			a.status = "Editor change staged. Working file and buffer preserved. Recovery: " + checkpoint
			if d.Version() != version {
				a.status += "; buffer changed after staging"
			}
		}, nil
	})
}

func (a *application) confirmEditorStage(f *fileWorkspace, p *editorStagePreview) {
	if f.editorStagePreview != p || p.doc.ViewClosed() || p.doc.Version() != p.version || p.doc.Path() != p.path || !a.editorStageAllowed(f, p.doc) {
		return
	}
	f.clearEditorStagePreview()
	scope := &fileWorkspace{root: p.root}
	manager := a.sourceIndexManager()
	a.lockSourceIndex(scope, true)
	a.job("Staging the reviewed combined index change…", func() (func(), error) {
		checkpoint, err := manager.Apply(p.repo, p.plan.ConfirmEditorStage())
		return func() {
			a.lockSourceIndex(scope, false)
			a.refreshRepositoryViews(p.root)
			if f.closed {
				return
			}
			if err != nil {
				a.reportError("Stage Change: " + err.Error())
				return
			}
			if sourcecontrol.SameScope(f.root, p.root) {
				f.sourceControl().hasIndexUndo = true
			}
			a.refreshEditorIndexOwner(p.root)
			a.status = "Reviewed editor changes staged. Working file and buffer preserved. Recovery: " + checkpoint
		}, nil
	})
}

func (a *application) editorStagePreviewView(c *ui.Context) {
	f := a.fileSpace()
	if f == nil || f.editorStagePreview == nil {
		return
	}
	p := f.editorStagePreview
	if p.doc.ViewClosed() || p.doc.Version() != p.version || p.doc.Path() != p.path {
		a.cancelCommandMacro()
		f.clearEditorStagePreview()
		a.status = "Editor changed; prepare Stage Change again."
		return
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(.95))
		if a.escapeOverlay(back) {
			a.cancelCommandMacro()
			f.clearEditorStagePreview()
			return
		}
		back.Children(func() {
			ui.Column(c).WidthPercent(96).HeightPercent(92).Padding(12).Gap(8).Background(panel).Border(1, amber).Radius(8).Role(ui.RoleDialog).Label(a.tr("Review combined editor stage")).Children(func() {
				ui.Text(c, a.tr("Review combined staged changes")).Bold()
				ui.Text(c, a.tr("The current index groups this change with other lines. Compare the existing index with the proposed index before applying.")).FontSize(12)
				ui.Text(c, p.path).SingleLine().Tooltip(p.path).FontSize(11).TextColor(muted)
				ui.Text(c, a.tr("Working file and unsaved buffer stay as they are; the index gets an undo checkpoint.")).FontSize(11).TextColor(muted)
				ui.Row(c).Gap(8).Children(func() {
					ui.Checkbox(c, &p.view.reviewFull, a.tr("Show all proposal lines")).OnClick(func() { a.buildReview(p.view) })
					ui.Button(c, a.tr("Cancel combined stage")).OnClick(func() { a.cancelCommandMacro(); f.clearEditorStagePreview() })
					ui.Button(c, a.tr("Confirm combined stage")).Disabled(!a.editorStageAllowed(f, p.doc) || p.view.reviewLoading || p.view.reviewModel == nil).OnClick(func() { a.confirmEditorStage(f, p) })
				})
				ui.Column(c).Grow(1).MinHeight(0).Children(func() { a.splitDiffView(c, p.view) })
			})
		})
	})
}
