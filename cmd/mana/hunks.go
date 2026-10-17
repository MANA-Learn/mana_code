package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/review"
	"mana/internal/workspace"
)

func (a *application) setReviewMode(s *sessionView, mode string) {
	if mode == workspace.SessionView {
		mode = ""
	}
	s.reviewMode = mode
	a.hunkPreview = nil
	a.preview = nil
	s.reviewModel = nil
	s.reviewInputs = s.reviewLayers[mode]
	if mode == "" {
		s.reviewInputs = s.reviewLayers[workspace.SessionView]
	}
	a.buildReview(s)
}
func (a *application) hunkAllowed(s *sessionView) bool {
	return !s.reviewOnly && a.selected == s && !a.busy && !s.running && !a.dirtyRoot(s.data.Dir) && sshOnline(s.data.Dir)
}
func (a *application) hunkActions(c *ui.Context, s *sessionView, f review.File, h int) {
	if s.reviewOnly || s.reviewMode == "" || h < 0 || h >= len(f.Hunks) {
		return
	}
	if f.Note != "" || !f.OldExists || !f.NewExists || f.TrailingNewlineChanged {
		return
	}
	actions := []string{"Stage", "Revert"}
	if s.reviewMode == workspace.StagedView {
		actions = []string{"Unstage"}
	}
	ui.Row(c).Height(27).Gap(6).Background(panel).Children(func() {
		ui.Text(c, fmt.Sprintf("Hunk %d · %s", h+1, f.Path)).FontSize(10).TextColor(muted).Grow(1)
		for _, action := range actions {
			ui.Button(c, action+" hunk").Disabled(!a.hunkAllowed(s)).OnClick(func() {
				r := workspace.HunkRequest{SessionID: s.data.ID, View: s.reviewMode, Path: f.Path, Action: action, Old: f.Old, New: f.New, Hunk: f.Hunks[h]}
				a.startHunk(s, r)
			})
		}
	})
}
func (a *application) lockHunk(s *sessionView, lock bool) {
	a.hunkBusyRoot = ""
	if lock {
		a.hunkBusyRoot = s.data.Dir
	}
	if f := a.files[s.data.Dir]; f != nil {
		for _, d := range f.docs {
			d.SetReadOnly(lock)
			if !lock {
				a.checkDisk(f, d, false)
			}
		}
	}
}
func (a *application) startHunk(s *sessionView, r workspace.HunkRequest) {
	if !a.hunkAllowed(s) {
		a.status = "Stop the agent and save all session buffers before a hunk operation."
		return
	}
	a.lockHunk(s, true)
	a.job("Checking selected hunk…", func() (func(), error) {
		p, e := a.store.PreviewHunk(s.data, r)
		if e == nil && r.Action != "Revert" {
			e = a.store.ApplyHunk(s.data, p)
		}
		return func() {
			a.lockHunk(s, false)
			if e != nil {
				a.status = "Hunk: " + e.Error()
				return
			}
			if r.Action == "Revert" {
				if a.selected == s && s.reviewMode == r.View {
					a.hunkPreview = &p
					a.status = "Confirm the selected hunk revert. Keep external writers stopped."
				}
				return
			}
			a.finishHunk(s, r.Action)
		}, nil
	})
}
func (a *application) applyHunk(s *sessionView, p workspace.HunkPreview) {
	if !a.hunkAllowed(s) {
		a.status = "Stop the agent and save all session buffers before a hunk operation."
		return
	}
	a.hunkPreview = nil
	a.lockHunk(s, true)
	a.job("Saving checkpoint and reverting hunk…", func() (func(), error) {
		e := a.store.ApplyHunk(s.data, p)
		return func() {
			a.lockHunk(s, false)
			if e != nil {
				a.status = "Hunk: " + e.Error()
				return
			}
			a.finishHunk(s, p.Request.Action)
		}, nil
	})
}
func (a *application) finishHunk(s *sessionView, action string) {
	s.hasBackup = true
	a.preview = nil
	a.hunkPreview = nil
	a.status = action + " hunk complete. Recovery checkpoint saved."
	a.refreshSession(s)
}
