// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Close/save/keep scenarios adapted from Mayoi app_test.go/projects_test.go
// at 119343b4458453c0a52f9bce8238fc5903cd9eff; MANA adds owned-root guards.
package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"mana/internal/changes"
	"mana/internal/mayoi/settings"
	"mana/internal/workspace"
)

func TestCloseFolderCancelSaveRestoreAndDiscard(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	path := d.Path()
	d.SetText("saved by close")
	if !a.runCommand("file.closeFolder") || a.scopeClose == nil || f.closed {
		t.Fatal("dirty close did not ask")
	}
	tt.Frame()
	if err := tt.Click("Keep open"); err != nil {
		t.Fatal(err)
	}
	if f.closed || !d.Dirty() || a.scopeClose != nil {
		t.Fatal("cancel lost buffer")
	}
	a.requestScopeClose(false)
	a.saveScopeAndClose(a.scopeClose)
	pump(func() bool { return f.closed })
	data, err := os.ReadFile(path)
	if err != nil || string(data) != "saved by close" || a.project != "" || a.selected != nil || a.files[f.root] != nil || !slices.Contains(a.projects, f.root) {
		t.Fatal("save/close lost disk or retained folder", err)
	}
	saved := settings.Load(a.settings.Path())
	if !saved.Sessions[f.root].Closed || len(saved.Sessions[f.root].Columns) == 0 || saved.ActiveProject == nil || *saved.ActiveProject != "" {
		t.Fatal("close forgot layout/closed state")
	}
	restored := &application{settings: saved, projects: []string{f.root}, project: f.root}
	restored.restoreProjectOrder()
	if restored.project != "" || restored.projectRestorePending != "" {
		t.Fatal("closed welcome reopened on startup")
	}
	a.activateFolder(f.root, true)
	tt.Frame()
	reopened := a.fileSpace()
	t.Cleanup(reopened.close)
	pump(func() bool { return reopened.active != nil })
	if reopened.active.Text() != "saved by close" || a.workspaceClosed(f.root, f.root) {
		t.Fatal("reopen failed to restore layout")
	}
	reopened.active.SetText("discard this only")
	a.requestScopeClose(false)
	a.finishScopeClose(a.scopeClose, true)
	data, err = os.ReadFile(path)
	if err != nil || string(data) != "saved by close" || !reopened.closed {
		t.Fatal("discard wrote unsaved text", err)
	}
}

func TestCloseProjectSaveConflictAndBadStateKeepBuffers(t *testing.T) {
	a, f, d, tt, pump := keyEditor(t)
	d.SetText("my changes")
	if err := os.WriteFile(d.Path(), []byte("external changes"), 0600); err != nil {
		t.Fatal(err)
	}
	a.requestScopeClose(true)
	a.saveScopeAndClose(a.scopeClose)
	pump(func() bool { return a.scopeClose != nil && !a.scopeClose.saving })
	if f.closed || !d.Dirty() || a.scopeClose.message == "" {
		t.Fatal("save conflict closed project")
	}
	disk, _ := os.ReadFile(d.Path())
	if string(disk) != "external changes" {
		t.Fatal("close overwrote external edit")
	}
	statePath := filepath.Join(filepath.Dir(a.settings.Path()), "state.json")
	if err := os.WriteFile(statePath, []byte("{broken"), 0600); err != nil {
		t.Fatal(err)
	}
	a.finishScopeClose(a.scopeClose, true)
	tt.Frame()
	disk, _ = os.ReadFile(statePath)
	if f.closed || a.scopeClose == nil || string(disk) != "{broken" || !slices.Contains(a.projects, f.root) || slices.Contains(a.settings.ClosedProjects, f.root) {
		t.Fatal("bad state allowed closing or was overwritten")
	}
}

func TestCloseProjectOwnsSessionsNotExplicitAliasOrSibling(t *testing.T) {
	a, source, _, tt, _ := keyEditor(t)
	project := source.root
	worktree := t.TempDir()
	alias := t.TempDir()
	sibling := t.TempDir()
	owner := &sessionView{data: &workspace.Session{ID: "owned", Name: "Owned", Project: project, Dir: worktree}, running: true, watchGeneration: 3}
	aliasOwner := &sessionView{data: &workspace.Session{ID: "alias-owned", Project: project, Dir: alias}, running: true}
	other := &sessionView{data: &workspace.Session{ID: "other", Project: sibling, Dir: sibling}, running: true, attention: 2}
	a.sessions = append(a.sessions, owner, aliasOwner, other)
	a.addProject(alias)
	aliasFiles := a.fileSpace()
	t.Cleanup(aliasFiles.close)
	aliasShell := a.shellPlaceholder(aliasFiles)
	// This explicit project owns its own shell, even though its root is also
	// an agent worktree. Existing shell ownership must not change on close.
	aliasShell.running = true
	if aliasShell.owner != nil || aliasShell.data.Project != alias {
		t.Fatal("explicit project borrowed managed-session ownership")
	}
	a.addProject(sibling)
	siblingFiles := a.fileSpace()
	t.Cleanup(siblingFiles.close)
	a.project = project
	a.selected = owner
	ownedFiles := a.fileSpace()
	t.Cleanup(ownedFiles.close)
	a.project = project
	a.selected = nil
	a.requestScopeClose(true)
	if a.scopeClose == nil || a.scopeRunning(a.scopeClose) != 2 {
		t.Fatal("close scope counted foreign processes")
	}
	a.finishScopeClose(a.scopeClose, true)
	tt.Frame()
	if !source.closed || !ownedFiles.closed || aliasFiles.closed || siblingFiles.closed || owner.running || aliasOwner.running || !aliasShell.running || !other.running || other.attention != 2 || owner.watchGeneration != 4 || a.files[alias] != aliasFiles {
		t.Fatal("project close crossed ownership")
	}
	if slices.Contains(a.projects, project) || !slices.Contains(a.settings.ClosedProjects, project) || len(a.sessions) != 3 {
		t.Fatal("close deleted session metadata or retained tab")
	}
	saved := settings.Load(a.settings.Path())
	boot := &application{settings: saved, projects: []string{project, alias, sibling}}
	boot.restoreProjectOrder()
	if slices.Contains(boot.projects, project) {
		t.Fatal("stored sessions resurrected closed project")
	}
	// Explicit --repo reopens a closed project, while old sessions stay stopped.
	boot.project = project
	boot.explicitFolder = true
	boot.projects = append(boot.projects, project)
	boot.restoreProjectOrder()
	if boot.workspaceClosed(project, project) || !slices.Contains(boot.projects, project) || boot.project != project {
		t.Fatal("explicit folder failed to reopen")
	}
}

func TestCloseFolderKeepsSiblingSessionAndProcessGuardUntilExit(t *testing.T) {
	reviewNativeTerminal(t)
	a, f, _, tt, _ := keyEditor(t)
	owner := &sessionView{data: &workspace.Session{ID: "closing", Project: f.root, Dir: f.root}, running: true, watchGeneration: 1}
	sibling := &sessionView{data: &workspace.Session{ID: "keep", Project: f.root, Dir: t.TempDir()}, running: true, watchGeneration: 7}
	a.sessions = append(a.sessions, owner, sibling)
	a.selected = owner
	gate := &exitGateConn{done: make(chan struct{})}
	vt, err := terminal.New(terminal.Options{Conn: gate})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { gate.finish(); vt.Close() })
	owner.term = vt
	a.requestScopeClose(false)
	a.finishScopeClose(a.scopeClose, true)
	tt.Frame()
	if !f.closed || owner.running || owner.term != nil || !sibling.running || sibling.watchGeneration != 7 || !a.runningTerminalIn(f.root) || !a.workspaceClosed(f.root, f.root) {
		t.Fatal("folder close damaged sibling or dropped process guard")
	}
	a.receiveDiff(owner, 1, changes.Result{Revision: 100, Diff: "late closed result"})
	if owner.diff == "late closed result" {
		t.Fatal("closed monitor published stale result")
	}
	gate.finish()
	select {
	case <-vt.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("closed VT did not finish")
	}
	if a.runningTerminalIn(f.root) {
		t.Fatal("exited process kept guard")
	}
}

func TestClosedSessionNoMonitorUntilExplicitReopen(t *testing.T) {
	a, f, _, _, _ := keyEditor(t)
	s := &sessionView{data: &workspace.Session{ID: "closed", Project: f.root, Dir: f.root}}
	a.sessions = append(a.sessions, s)
	ctx, cancel := context.WithCancel(context.Background())
	a.watchContext = ctx
	t.Cleanup(func() {
		cancel()
		if s.monitor != nil {
			s.monitor.Close()
		}
	})
	a.settings.Sessions = map[string]*settings.Session{f.root: {Closed: true}}
	a.alert(s, "closed host disconnected")
	if s.attention != 0 {
		t.Fatal("closed session received attention")
	}
	a.refreshSession(s)
	if s.monitor != nil {
		t.Fatal("refresh reopened closed monitor")
	}
	a.selectSession(s)
	if s.monitor == nil || a.workspaceClosed(f.root, f.root) || a.settings.ActiveSession != s.data.ID || a.settings.ActiveProject == nil || !strings.EqualFold(*a.settings.ActiveProject, f.root) {
		t.Fatal("explicit session selection failed to reopen")
	}
}
