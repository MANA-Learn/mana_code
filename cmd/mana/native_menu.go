// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Adapts fixed Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff
// cmd/mayoi/commands.go menu/menuAccel and main.go menu routing.
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
	"mana/internal/mayoi/keymap"
	"mana/internal/mayoi/remote"
	"runtime"
)

const nativeRecentCommand = "file.recent:"

func (a *application) nativeMenu(cli bool, run func(id string, win *mygo.Window)) *mygo.Menu {
	a.ensureSettings()
	locale := a.menuLocale()
	label := func(s string) string { return localization.Label(locale, s) }
	byID := map[string]command{}
	for _, cmd := range a.commands() {
		byID[cmd.id] = cmd
	}
	item := func(id string) *mygo.MenuItem {
		cmd := byID[id]
		it := &mygo.MenuItem{ID: cmd.id, Label: localization.Command(locale, cmd.id, cmd.label), Accelerator: a.nativeMenuAccel(cmd), Click: func(_ *mygo.MenuItem, win *mygo.Window) {
			run(id, win)
		}}
		if a.ensureKeys().focus == placeInput || a.ensureKeys().focus == placeTerminal {
			switch id {
			case "edit.undo":
				it.Role, it.Click = mygo.RoleUndo, nil
			case "edit.redo":
				it.Role, it.Click = mygo.RoleRedo, nil
			}
		}
		return it
	}
	checkbox := func(id string, checked bool) *mygo.MenuItem {
		it := item(id)
		it.Type, it.Checked = mygo.MenuItemCheckbox, checked
		return it
	}
	radio := func(id string, checked bool) *mygo.MenuItem {
		it := item(id)
		it.Type, it.Checked = mygo.MenuItemRadio, checked
		return it
	}
	// The appearances, which The Matrix, always dark, has no choice of,
	// and the themes.
	appearance := func(id, ap string) *mygo.MenuItem {
		it := radio(id, a.settings.Appearance == ap)
		it.Disabled = a.settings.Theme == "matrix"
		return it
	}
	theme := func(id, th string) *mygo.MenuItem { return radio(id, a.settings.Theme == th) }
	// The recent folders but the window's, and the box of them all.
	var recent []*mygo.MenuItem
	for _, dir := range a.settings.RecentExcept(a.project) {
		id := nativeRecentCommand + dir
		recent = append(recent, &mygo.MenuItem{Label: remote.Display(dir), Click: func(_ *mygo.MenuItem, win *mygo.Window) {
			run(id, win)
		}})
	}
	if len(recent) > 0 {
		recent = append(recent, mygo.Separator())
	}
	more := item("file.openRecent")
	more.Label = label("More…")
	forget := item("file.clearRecent")
	forget.Disabled = len(a.settings.Recent) == 0
	recent = append(recent, more, mygo.Separator(), forget)
	file := []*mygo.MenuItem{
		item("file.new"), item("file.open"), item("file.openFolder"), item("file.openFolderWindow"),
		{Label: label("Open Recent"), Submenu: recent},
	}
	{
		// Reconnecting and disconnecting are of a remote folder's window.
		reconnect, disconnect, forward := item("remote.reconnect"), item("remote.disconnect"), item("remote.forwardPort")
		reconnect.Disabled, disconnect.Disabled, forward.Disabled = !remote.Is(a.fileRoot()), !remote.Is(a.fileRoot()), !remote.Is(a.fileRoot())
		file = append(file, &mygo.MenuItem{Label: label("Remote SSH"), Submenu: []*mygo.MenuItem{
			item("remote.connect"), item("remote.openFolder"), mygo.Separator(), reconnect, disconnect, mygo.Separator(), forward,
		}})
	}
	file = append(file, mygo.Separator(),
		item("file.save"), item("file.saveAs"), item("file.saveAll"), checkbox("file.autoSave", a.settings.AutoSave), item("file.settings"), item("file.keybindings"), mygo.Separator(),
		item("file.close"), item("file.reopenClosed"), item("file.closeFolder"), item("file.closeProject"),
	)
	if cli {
		file = append(file, mygo.Separator(), item("file.installCLI"), item("file.uninstallCLI"))
	}
	// The app menu of macOS, as RoleAppMenu makes it, with room for
	// "Check for Updates…" after About.
	appMenu, help := nativeUpdateMenus(runtime.GOOS, mygo.Updater.Enabled(), updater.MenuItem)
	// The items of the review comments, off while there are none.
	reviewItem := func(id string) *mygo.MenuItem {
		it := item(id)
		it.Disabled = a.nativeReviewCount() == 0
		return it
	}
	var languages []*mygo.MenuItem
	for _, choice := range localization.Choices() {
		it := radio("view.language."+choice.Tag, a.settings.Language == choice.Tag || a.settings.Language == "" && choice.Tag == "en")
		it.Label = choice.Name
		languages = append(languages, it)
	}
	system := radio("view.language.system", a.settings.Language == "system")
	system.Label = label("System default")
	languages = append(languages, mygo.Separator(), system)
	menus := []*mygo.MenuItem{
		appMenu,
		{Label: label("File"), Submenu: file},
		{Label: label("Edit"), Submenu: []*mygo.MenuItem{
			item("edit.undo"), item("edit.redo"), mygo.Separator(),
			{Role: mygo.RoleCut}, {Role: mygo.RoleCopy}, {Role: mygo.RolePaste}, {Role: mygo.RoleSelectAll}, mygo.Separator(),
			item("edit.find"), item("edit.replace"), item("edit.findNext"), item("edit.findPrev"), mygo.Separator(),
			item("edit.findInFiles"), item("edit.replaceInFiles"),
		}},
		{Label: label("Selection"), Submenu: []*mygo.MenuItem{
			item("sel.line"), mygo.Separator(),
			item("sel.comment"), item("sel.indent"), item("sel.outdent"), mygo.Separator(),
			item("sel.moveUp"), item("sel.moveDown"), item("sel.copyUp"), item("sel.copyDown"), mygo.Separator(),
			item("sel.lineBelow"), item("sel.lineAbove"), item("sel.deleteLine"), mygo.Separator(),
			item("sel.sortAsc"), item("sel.sortDesc"), item("sel.camelCase"),
		}},
		{Label: label("View"), Submenu: []*mygo.MenuItem{
			item("view.sidebar"), checkbox("view.sessions", a.sessionsVisible()), checkbox("view.sidebarRight", a.settings.SidebarRight), item("view.explorer"), item("view.search"), item("view.scm"), mygo.Separator(),
			checkbox("view.wordWrap", a.settings.WordWrap), item("view.wordWrapTab"), item("view.togglePreview"),
			checkbox("view.vim", a.settings.Vim), checkbox("view.projectTabs", a.settings.ProjectTabs), checkbox("view.projectIcons", a.settings.ProjectIcons), mygo.Separator(),
			item("view.splitRight"), item("view.nextColumn"), item("view.prevColumn"),
			item("view.moveTabNext"), item("view.moveTabPrev"), mygo.Separator(),
			item("view.terminal"), item("view.newTerminal"), item("view.terminalTab"), item("view.terminalMove"), mygo.Separator(),
			item("view.zoomIn"), item("view.zoomOut"), item("view.zoomReset"), mygo.Separator(),
			{Label: label("Language"), Submenu: languages},
			{Label: label("Theme"), Submenu: []*mygo.MenuItem{
				appearance("view.appearance.system", ""), appearance("view.appearance.light", "light"), appearance("view.appearance.dark", "dark"),
				mygo.Separator(), theme("view.theme.mayoi", ""), theme("view.theme.matrix", "matrix"), theme("view.theme.claude", "claude"),
				theme("view.theme.qoder", "qoder"),
			}}, mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen}, {Role: mygo.RoleToggleDevTools},
		}},
		{Label: label("Go"), Submenu: []*mygo.MenuItem{
			item("go.quickOpen"), item("go.commands"), item("go.symbol"), item("go.line"), item("go.bracket"), mygo.Separator(),
			item("go.nextTab"), item("go.prevTab"), mygo.Separator(),
			item("go.nextProject"), item("go.prevProject"),
		}},
		{Label: label("Git"), Submenu: []*mygo.MenuItem{
			item("git.commit"), item("git.commitPush"), item("git.amend"), item("git.undoCommit"), mygo.Separator(),
			item("git.continue"), item("git.abort"), mygo.Separator(),
			item("git.openChanges"), item("git.openAllChanges"), item("git.nextChange"), item("git.prevChange"), mygo.Separator(),
			item("git.showChange"), item("git.revertChange"), item("git.stageChange"), mygo.Separator(),
			item("git.stageFile"), item("git.unstageFile"), item("git.stageAll"), mygo.Separator(),
			item("git.switchBranch"), item("git.createBranch"), item("git.fetch"), item("git.pull"), item("git.push"), mygo.Separator(),
			checkbox("git.blame", a.settings.Blame), item("git.refresh"), mygo.Separator(),
			item("review.comment"), reviewItem("review.next"), reviewItem("review.previous"),
			reviewItem("review.copy"), reviewItem("review.send"), reviewItem("review.clear"),
		}},
		{Role: mygo.RoleWindowMenu},
	}
	if len(help) > 0 {
		menus = append(menus, &mygo.MenuItem{Label: label("Help"), Submenu: help})
	}
	result := mygo.NewMenu(menus)
	for _, id := range []string{"edit.undo", "edit.redo"} {
		if it := result.ItemByID(id); it != nil && it.Role != "" {
			it.SetAccelerator("")
		}
	}
	return result
}

// Adapted from fixed Mayoi commands.go. Keep ordinary OS app menus when
// updates are disabled, and never construct an updater action in that case.
func nativeUpdateMenus(platform string, enabled bool, updateItem func() *mygo.MenuItem) (*mygo.MenuItem, []*mygo.MenuItem) {
	appMenu := &mygo.MenuItem{Role: mygo.RoleAppMenu}
	if !enabled {
		return appMenu, nil
	}
	if platform != "darwin" {
		return appMenu, []*mygo.MenuItem{updateItem()}
	}
	return &mygo.MenuItem{Label: mygo.App.Name(), Submenu: []*mygo.MenuItem{
		{Role: mygo.RoleAbout}, updateItem(), mygo.Separator(),
		{Role: mygo.RoleServices}, mygo.Separator(),
		{Role: mygo.RoleHide}, {Role: mygo.RoleHideOthers}, {Role: mygo.RoleUnhide}, mygo.Separator(),
		{Role: mygo.RoleQuit},
	}}, nil
}

func (a *application) nativeReviewCount() int {
	root := a.fileRoot()
	if r := a.reviews[root]; r != nil {
		return len(r.notes)
	}
	if saved := a.settings.Sessions[root]; saved != nil {
		return len(saved.Review)
	}
	return 0
}

func (a *application) nativeMenuAccel(cmd command) string {
	st, ok := keymap.ParseAccel(cmd.accel)
	k := a.ensureKeys()
	if ok && (k.mapping.Binds(st) || k.mapping.Removes(commandNames(cmd.id)...)) {
		return ""
	}
	if ok && k.focus == placeEditor && st.Mods&ui.Ctrl != 0 && st.Mods&ui.Super == 0 {
		if _, d := a.activeDocument(); d != nil && d.VimOwnsControlKeys() {
			return ""
		}
	}
	if k.focus == placeInput {
		return ""
	}
	if ok && k.focus == placeTerminal && !terminalCommandKey(cmd, st) {
		return ""
	}
	return cmd.accel
}
