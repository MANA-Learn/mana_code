// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi projects.go railView/railTab/projectWords at
// 119343b4458453c0a52f9bce8238fc5903cd9eff, adapted to MANA's single window
// and separately owned agent worktrees. No upstream artwork is imported.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

const projectRailWidth = 48

func projectWords(name string) string {
	var b strings.Builder
	prev := rune(0)
	for _, r := range name {
		switch {
		case r == '-' || r == '_' || r == '.':
			r = ' '
		case r >= 'A' && r <= 'Z' && prev >= 'a' && prev <= 'z':
			b.WriteRune(' ')
		}
		b.WriteRune(r)
		prev = r
	}
	return b.String()
}

func projectInitials(name string) string {
	words := strings.Fields(projectWords(name))
	var out []rune
	for _, word := range words {
		for _, r := range word {
			out = append(out, unicode.ToUpper(r))
			break
		}
		if len(out) == 2 {
			break
		}
	}
	if len(out) == 0 {
		return "?"
	}
	return string(out)
}

func (a *application) projectAttention(root string) int {
	count := 0
	a.eachTerminal(func(s *sessionView) {
		if s.data.Project == root {
			count += s.attention
		}
	})
	return count
}

func (a *application) projectDirty(root string) bool {
	if a.dirtyRoot(root) {
		return true
	}
	for _, s := range a.sessions {
		if s.data.Project == root && a.dirtyRoot(s.data.Dir) {
			return true
		}
	}
	return false
}

func railDirty(b ui.Element, dirty bool) {
	if dirty {
		b.Draw(func(p *ui.Painter, r ui.Rect) {
			p.Fill(ui.Rect{X: r.X + r.W - 8, Y: r.Y + r.H - 8, W: 6, H: 6}, ink, 3)
		})
	}
}

func (a *application) showProject(root string) {
	if a.restoredProjects[root] {
		a.openFolderPath(root)
		return
	}
	a.project = root
	a.selected = nil
	a.preview = nil
	a.hunkPreview = nil
	a.scmVisible = false
	for _, s := range a.sessions {
		if s.data.Project == root && !a.workspaceClosed(root, s.data.Dir) {
			a.selectSession(s)
			return
		}
	}
	a.fileSpace()
	a.openWorkspaceState(root)
	a.keepActiveProject()
}

func (a *application) railButton(c *ui.Context, key, label, initials, tip string, on bool, count int, logo ui.ImageSource, click func()) ui.Element {
	b := ui.ButtonBase(c.Key(key)).Size(38, 38).Radius(9).AlignItems(ui.Center).Justify(ui.Center).Label(label).Tooltip(tip).OnClick(click)
	if on {
		b.Background(accent.Alpha(.2)).Border(1, accent)
	} else {
		b.Background(a.pal.Panel)
	}
	b.Children(func() {
		if logo != nil {
			ui.Image(c, logo).Size(24, 24).Label(a.tr("Project icon ") + tip)
		} else {
			ui.Text(c, initials).FontSize(12).Bold().TextColor(ink)
		}
		if count > 0 {
			ui.Text(c, fmt.Sprint(min(count, 99))).FontSize(9).Bold().TextColor(amber).Absolute().Top(0).Right(2)
		}
	})
	return b
}

func (a *application) projectRail(c *ui.Context) {
	a.syncProjectLogos()
	rail := ui.Column(c.Key("project-rail")).Width(projectRailWidth).Shrink(0).Background(panel).Padding(5).Gap(7).Label(a.tr("Project tabs"))
	a.projectRailDrop(rail, "")
	rail.Children(func() {
		ui.Scroll(c).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).Gap(7).Children(func() {
				for _, root := range a.projects {
					label := filepath.Base(root)
					count := a.projectAttention(root)
					if count > 0 {
						label = fmt.Sprintf("● %s  (%d)", label, count)
					}
					tab := a.railButton(c, "project:"+root, label, projectInitials(filepath.Base(root)), root, a.project == root, count, a.projectLogo(root), func() { a.showProject(root) }).Label(a.tr("Project tab ") + label).Drag(projectRailDrag{root})
					railDirty(tab, a.projectDirty(root))
					a.projectRailDrop(tab, root)
					if _, over := ui.DragOver[projectRailDrag](tab); over {
						tab.Border(2, accent)
					}
				}
				ui.Box(c).Height(1).FillWidth().Background(muted.Alpha(.25))
				for _, s := range a.sessions {
					if s.data.Project != a.project {
						continue
					}
					label := s.data.Name
					count := a.sessionAttention(s)
					if count > 0 {
						label = fmt.Sprintf("● %s (%d)", label, count)
					}
					tab := a.railButton(c, "session:"+s.data.ID, label, projectInitials(s.data.Name), s.data.Name+"\n"+s.data.Dir, a.selected == s, count, nil, func() { a.selectSession(s) })
					railDirty(tab, a.dirtyRoot(s.data.Dir))
				}
			})
		})
		ui.Button(c, "+").Label(a.tr("Projects and sessions")).Tooltip(a.tr("Expand projects and create an isolated session")).OnClick(func() { a.projectNavExpanded = true })
		ui.Button(c, "…").Label(a.tr("Open project folder")).Tooltip(a.tr("Open another folder in this window")).OnClick(a.openProject)
	})
}

type projectRailDrag struct{ root string }

func (a *application) projectRailDrop(e ui.Element, before string) {
	if item, ok := ui.Drop[projectRailDrag](e); ok {
		a.post(func() { a.moveProject(item.root, before) })
	}
}

func (a *application) moveProject(root, before string) {
	if root == before || !slices.Contains(a.projects, root) || before != "" && !slices.Contains(a.projects, before) {
		return
	}
	old := slices.Clone(a.projects)
	a.projects = slices.DeleteFunc(slices.Clone(a.projects), func(p string) bool { return p == root })
	at := len(a.projects)
	if i := slices.Index(a.projects, before); i >= 0 {
		at = i
	}
	a.projects = slices.Insert(a.projects, at, root)
	if !a.keepProjectOrder() {
		a.projects = old
	}
}

func (a *application) keepProjectOrder() bool {
	old := a.settings.ProjectOrder
	a.settings.ProjectOrder = slices.Clone(a.projects)
	if a.windows != nil {
		a.settings.ProjectOrder = a.windows.projectOrder(a, old)
		a.windows.rememberNativeFrames()
	}
	if err := a.settings.PersistState(); err != nil {
		a.settings.ProjectOrder = old
		a.reportError("Project order: " + err.Error())
		return false
	}
	return true
}

func (a *application) restoreProjectOrder() {
	if a.explicitFolder && a.project != "" {
		a.settings.ClosedProjects = slices.DeleteFunc(a.settings.ClosedProjects, func(root string) bool { return root == a.project })
		a.openWorkspaceState(a.project)
	}
	var order []string
	for _, root := range a.settings.ProjectOrder {
		if len(order) >= 64 {
			break
		}
		if !validFrameRoot(root) || slices.Contains(order, root) || slices.Contains(a.settings.ClosedProjects, root) {
			continue
		}
		if !slices.Contains(a.projects, root) {
			if a.restoredProjects == nil {
				a.restoredProjects = map[string]bool{}
			}
			a.restoredProjects[root] = true
		}
		order = append(order, root)
	}
	for _, root := range a.projects {
		if !slices.Contains(order, root) && !slices.Contains(a.settings.ClosedProjects, root) {
			order = append(order, root)
		}
	}
	a.projects = order
	if !a.explicitFolder && a.settings.ActiveProject != nil {
		root := *a.settings.ActiveProject
		a.project, a.selected, a.projectRestorePending = "", nil, ""
		if root == "" || !slices.Contains(order, root) {
			return
		}
		if !remote.Is(root) {
			for _, s := range a.sessions {
				if s.data.Project == root && s.data.ID == a.settings.ActiveSession && !a.workspaceClosed(root, s.data.Dir) {
					a.project, a.selected = root, s
					return
				}
			}
			a.projectRestorePending = root
		}
		return
	}
	if !a.explicitFolder && slices.Contains(a.settings.ClosedProjects, a.project) {
		a.project, a.selected = "", nil
	}
	// Explicit CLI/session selection wins. Restoring a remote tab never connects.
	if a.project == "" {
		for _, root := range order {
			if !remote.Is(root) {
				a.projectRestorePending = root
				break
			}
		}
	}
}
