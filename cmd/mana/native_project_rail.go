// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi projects.go railView/railDrop/move/railTab/closeOthers,
// adapted to MANA's protected live owner and recovery state.
package main

import (
	"fmt"
	"mana/internal/localization"
	"os"
	"path/filepath"
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
)

type nativeProjectDrag struct{ owner *application }

func projectRailKey(a *application, root string) string {
	if root == "" {
		return fmt.Sprintf("native-loose-%d", a.nativeFrameID)
	}
	return fmt.Sprintf("native-%d:%s", a.nativeFrameID, root)
}

func (a *application) projectRailTip(root string) string {
	text := remote.Display(root)
	if root == "" {
		text = "Loose files"
	}
	alert := ""
	a.eachTerminal(func(s *sessionView) {
		if alert == "" && s.attention > 0 && s.data.Project == root {
			alert = s.message
		}
	})
	if alert != "" {
		text += "\n" + alert
	}
	return text
}

func (f *nativeFrame) railDrop(e ui.Element, before *application) {
	if it, ok := ui.Drop[nativeProjectDrag](e); ok {
		f.active.post(func() { f.moveProject(it.owner, before) })
	}
	if paths := e.DroppedFiles(); len(paths) > 0 {
		paths = slices.Clone(paths)
		f.active.post(func() { f.openRailFolders(paths) })
	}
}

func (f *nativeFrame) openRailFolders(paths []string) {
	a := f.active
	if a == nil || f.closing || a.busy {
		return
	}
	type folder struct {
		root     string
		sessions bool
	}
	lookup := a.folderLookup()
	a.job("Opening project folders…", func() (func(), error) {
		var dirs []folder
		for _, path := range paths {
			info, err := os.Stat(path)
			if err != nil || !info.IsDir() {
				continue
			}
			root, sessions, err := lookup.resolve(path)
			if err != nil {
				return nil, err
			}
			dirs = append(dirs, folder{root, sessions})
		}
		return func() {
			for _, dir := range dirs {
				a.switchFolder(dir.root, dir.sessions)
			}
		}, nil
	})
}

func (f *nativeFrame) railMenu(m *ui.Menu, a *application, root string) {
	if m.Item(a.tr("Reveal in File Manager")).Disabled(root == "" || remote.Is(root)).Chosen() {
		mygo.Shell.ShowItemInFolder(root)
	}
	if m.Item(a.tr("Copy Path")).Disabled(root == "").Chosen() {
		text := root
		if _, raw, ok := remote.Split(root); ok {
			text = raw
		}
		f.active.services.WriteClipboard(text)
	}
	m.Separator()
	blocked := a.windowUnavailable() || a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.sourceBusyScope != "" || a.scopeClose != nil || a.anySaving()
	label := "Close Project"
	if len(a.projects) > 1 {
		label = "Close Project Group"
	}
	if m.Item(a.tr(label)).Disabled(blocked).Chosen() {
		f.active.post(func() { f.closeProject(a, nil) })
	}
	if m.Item(a.tr("Close Other Projects")).Disabled(blocked || len(f.tabs) < 2).Chosen() {
		f.active.post(func() { f.closeOthers(a) })
	}
}

func (f *nativeFrame) moveProject(a, before *application) bool {
	if a == nil || a == before || a.windowUnavailable() || a.windows != f.g || f.closing || f.merged || before != nil && !slices.Contains(f.tabs, before) {
		return false
	}
	from := a.nativeFrame
	if from == nil || from.closing || !slices.Contains(from.tabs, a) {
		return false
	}
	for _, owner := range f.g.apps {
		if owner.busy || owner.fileBusyRoot != "" || owner.hunkBusyRoot != "" || owner.sourceBusyScope != "" || owner.anySaving() || owner.scopeClose != nil {
			a.status = "Wait for file operations before moving a project."
			return false
		}
	}
	oldState := a.settings.State
	oldFrom, oldInto := slices.Clone(from.tabs), slices.Clone(f.tabs)
	oldActive := from.active
	oldID := a.nativeHostID
	oldBlurred := a.blurred
	failures := a.failures
	if from != f {
		a.parkNativeProject()
	}
	if a.failures != failures {
		return false
	}
	from.tabs = slices.DeleteFunc(slices.Clone(from.tabs), func(other *application) bool { return other == a })
	if from == f {
		f.tabs = from.tabs
	}
	at := len(f.tabs)
	if index := slices.Index(f.tabs, before); index >= 0 {
		at = index
	}
	f.tabs = slices.Insert(slices.Clone(f.tabs), at, a)
	if from != f {
		a.nativeFrame, a.nativeHostID, a.win = f, f.id, f.win
		a.setPostWindow(f.win)
	}
	var roots []string
	for _, owner := range f.tabs {
		roots = append(roots, owner.projects...)
	}
	a.settings.ProjectOrder = f.g.projectOrderRoots(roots, oldState.ProjectOrder)
	f.g.rememberNativeFrames()
	if err := a.settings.PersistState(); err != nil {
		a.settings.State = oldState
		from.tabs = oldFrom
		f.tabs = oldInto
		from.active = oldActive
		a.nativeFrame, a.nativeHostID, a.win = from, oldID, from.win
		a.blurred = oldBlurred
		if from.active == a {
			for _, space := range a.files {
				if space.tree != nil {
					space.tree.SetIdle(false)
				}
			}
		}
		a.setPostWindow(from.win)
		a.reportError("Project order: " + err.Error())
		return false
	}
	if from != f {
		if from.active == a {
			from.active = nil
			if len(from.tabs) > 0 {
				from.active = from.tabs[0]
			}
		}
		if len(from.tabs) == 0 {
			from.merged = true
			if from.win != nil {
				from.win.Close()
			} else {
				f.g.frames = slices.DeleteFunc(f.g.frames, func(other *nativeFrame) bool { return other == from })
			}
		}
		a.showLaunchWindow()
	} else {
		a.blurred = f.active != a
		if f.active != nil {
			for _, space := range f.active.files {
				if space.tree != nil {
					space.tree.SetIdle(false)
				}
			}
		}
		if f.win != nil {
			f.win.Update(func() {})
		}
	}
	return true
}

func (f *nativeFrame) projectRailView(c *ui.Context) {
	manaLocale := c.Locale()

	rail := ui.Column(c.Key("native-project-rail")).Label(localization.Label(manaLocale, "Project rail")).Width(projectRailWidth).FillHeight().MinHeight(0).Shrink(0).Background(panel)
	f.railDrop(rail, nil)
	rail.Children(func() {
		ui.Scroll(c).Label(localization.Label(manaLocale, "Project rail scroll")).Grow(1).MinHeight(0).Children(func() {
			ui.Column(c).FillWidth().Padding(5).Gap(7).Children(func() {
				for _, a := range slices.Clone(f.tabs) {
					a.syncProjectLogos()
					for _, root := range slices.Clone(a.projects) {
						button := f.active.railButton(c, projectRailKey(a, root), filepath.Base(root), projectInitials(filepath.Base(root)), a.projectRailTip(root), f.active == a && a.project == root, a.projectAttention(root), a.projectLogo(root), func() { f.activate(a); a.showProject(root) }).Shrink(0).Drag(nativeProjectDrag{a})
						railDirty(button, a.projectDirty(root))
						f.railDrop(button, a)
						button.ContextMenu(func(m *ui.Menu) { f.railMenu(m, a, root) })
						if _, over := ui.DragOver[nativeProjectDrag](button); over {
							button.Border(2, accent)
						}
					}
					if a.hasLooseFiles() || a.project == "" {
						button := f.active.railButton(c, projectRailKey(a, ""), "Loose files", "LF", a.projectRailTip(""), f.active == a && a.project == "", a.projectAttention(""), nil, func() { f.activate(a); a.openLooseFiles() }).Shrink(0).Drag(nativeProjectDrag{a})
						railDirty(button, a.dirtyRoot(a.looseID()))
						f.railDrop(button, a)
						button.ContextMenu(func(m *ui.Menu) { f.railMenu(m, a, "") })
					}
				}
				ui.Button(c, "+").Label(localization.Label(manaLocale, "Open project folder")).Tooltip(localization.Label(manaLocale, "Open Folder…")).Shrink(0).OnClick(f.active.openProject)
			})
		})
	})
}
