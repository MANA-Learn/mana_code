// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Command IDs/labels and grouping follow sorrycc/Mayoi
// 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/commands.go.
// MANA registers only connected actions; disabled actions retain their guards.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/keymap"
	"mana/internal/mayoi/markdown"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"path/filepath"
	"runtime"
	"slices"
)

type command struct {
	id, label, accel string
	run              func()
	available        func() bool
}

type commandShortcut struct {
	command command
	stroke  keymap.Stroke
}

func (a *application) activeDocument() (*fileWorkspace, *editor.Document) {
	f := a.fileSpace()
	if f == nil {
		return nil, nil
	}
	if f.activeImage != nil {
		return f, nil
	}
	if col := f.currentColumn(); col != nil && (col.image != nil || col.diffActive || col.terminalActive && col.terminal != nil) {
		return f, nil
	}
	return f, f.active
}
func (a *application) changePreference(change func(*settings.Prefs)) {
	a.ensureSettings()
	p := a.settings.Prefs
	change(&p)
	if e := a.settings.PersistPrefs(p); e != nil {
		a.reportError("Settings: " + e.Error())
		return
	}
	a.applyPreferences()
}
func (a *application) commands() []command {
	if a.commandCache != nil {
		return a.commandCache
	}
	doc := func() bool {
		_, d := a.activeDocument()
		return d != nil && !a.scmReviewVisible() && !a.settingsOpen && (a.keys == nil || !a.keys.open) && !a.tabTerminal && (a.selected == nil || a.showFiles)
	}
	tab := func() bool {
		return doc() || a.activeImage() != nil || a.activeTerminalTab() != nil || a.activeDiffTab() != nil
	}
	columns := func() bool {
		f := a.fileSpace()
		return f != nil && len(f.columns) > 1 && !a.busy && !a.scmReviewVisible() && !a.tabTerminal && !a.settingsOpen && (a.keys == nil || !a.keys.open)
	}
	edited := func(id string) func() {
		return func() {
			if _, d := a.activeDocument(); d != nil && !a.busy {
				d.RunCommand(id)
			}
		}
	}
	replaceKey := "CmdOrCtrl+H"
	nextKey, previousKey := "F3", "Shift+F3"
	if runtime.GOOS == "darwin" {
		replaceKey = "Alt+CmdOrCtrl+F"
		nextKey = "CmdOrCtrl+G"
		previousKey = "Shift+CmdOrCtrl+G"
	}
	cmds := []command{
		{"file.reveal", revealActiveLabel(), "", a.revealActiveFile, a.revealActiveAllowed},
		{"file.open", "Open Files…", "", a.chooseLocalFiles, func() bool { return !a.busy }},
		{"file.new", "New File", "CmdOrCtrl+N", a.newUntitledFile, func() bool { return !a.busy }},
		{"file.saveAs", "Save As…", "Shift+CmdOrCtrl+S", func() {
			if f, d := a.activeDocument(); d != nil {
				a.askDocumentSaveAs(f, d)
			}
		}, doc},
		{"file.openFolder", "Open Folder…", "CmdOrCtrl+O", a.openProject, func() bool { return !a.busy }},
		{"file.openFolderWindow", "Open Folder in New Window…", "Alt+CmdOrCtrl+O", a.chooseFolderWindow, func() bool { return !a.busy }},
		{"file.closeFolder", "Close Folder", "", func() { a.requestScopeClose(false) }, func() bool { return a.project != "" && !a.busy && a.scopeClose == nil }},
		{"file.closeProject", "Close Project", "", a.closeProjectCommand, func() bool {
			return (a.project != "" || a.nativeFrame != nil) && !a.windowUnavailable() && !a.busy && a.scopeClose == nil
		}},
		{"file.openRecent", "Open Recent…", "", a.openRecentPicker, func() bool { return !a.busy }},
		{"file.clearRecent", "Clear Recently Opened", "", a.clearRecent, nil},
		{"file.installCLI", "Install 'mana' Command", "", a.installCLI, func() bool { return !a.busy }},
		{"file.uninstallCLI", "Uninstall 'mana' Command", "", a.uninstallCLI, func() bool { return !a.busy }},
		{"file.save", "Save", "CmdOrCtrl+S", func() {
			if f, d := a.activeDocument(); d != nil {
				a.saveFile(f, d)
			}
		}, doc},
		{"file.saveAll", "Save All", "Alt+CmdOrCtrl+S", func() {
			for _, f := range a.files {
				for _, d := range f.docs {
					if d.Dirty() {
						a.saveFile(f, d)
					}
				}
			}
		}, nil},
		{"file.autoSave", "Auto Save", "", func() { a.changePreference(func(p *settings.Prefs) { p.AutoSave = !p.AutoSave }) }, nil},
		{"file.settings", "Open Settings", "CmdOrCtrl+,", a.openSettings, nil},
		{"file.settingsJson", "Open Settings (JSON)", "", a.openSettingsJSON, nil},
		{"file.keybindings", "Open Keyboard Shortcuts", "", a.openKeybindings, nil},
		{"file.keybindingsJson", "Open Keyboard Shortcuts (JSON)", "", a.openKeybindingsJSON, nil},
		{"file.close", "Close Tab", "CmdOrCtrl+W", func() {
			if f := a.fileSpace(); f != nil && f.currentColumn() != nil {
				a.closeMixedTab(f, f.currentColumn(), f.currentColumn().activeTab())
				return
			}
			if tab := a.activeDiffTab(); tab != nil {
				a.closeDiffTab(a.fileSpace(), tab)
			} else if s := a.activeTerminalTab(); s != nil {
				a.closeShellTab(a.fileSpace(), s)
			} else if v := a.activeImage(); v != nil {
				a.closeImageTab(a.fileSpace(), v)
			} else if f, d := a.activeDocument(); d != nil {
				a.closeFile(f, d)
			}
		}, tab},
		{"file.reopenClosed", "Reopen Closed Tab", "Shift+CmdOrCtrl+T", a.reopenClosed, func() bool {
			f := a.fileSpace()
			return f != nil && len(f.closedTabs) > 0 && f.reopening == nil && !a.busy && !a.settingsOpen && (a.keys == nil || !a.keys.open)
		}},
		{"file.copyPath", "Copy Path of Active File", "", func() {
			if _, path := a.activeTabPath(); path != "" {
				if _, raw, ok := remote.Split(path); ok {
					path = raw
				}
				a.services.WriteClipboard(path)
			}
		}, func() bool { _, path := a.activeTabPath(); return path != "" }},
		{"file.copyRelativePath", "Copy Relative Path of Active File", "", func() {
			if f, path := a.activeTabPath(); path != "" {
				path, _ := filepath.Rel(f.root, path)
				a.services.WriteClipboard(filepath.ToSlash(path))
			}
		}, func() bool { _, path := a.activeTabPath(); return path != "" }},
		{"edit.find", "Find", "CmdOrCtrl+F", func() { a.openFind(false) }, doc},
		{"edit.replace", "Replace", replaceKey, func() { a.openFind(true) }, doc},
		{"edit.findNext", "Find Next", nextKey, func() {
			if f, d := a.activeDocument(); d != nil {
				a.stepFind(f, d, f.finder(d), 1)
			}
		}, doc},
		{"edit.findPrev", "Find Previous", previousKey, func() {
			if f, d := a.activeDocument(); d != nil {
				a.stepFind(f, d, f.finder(d), -1)
			}
		}, doc},
		{"edit.findInFiles", "Find in Files", "Shift+CmdOrCtrl+F", a.openSearch, func() bool { return a.project != "" }},
		{"edit.replaceInFiles", "Replace in Files", "Shift+CmdOrCtrl+H", a.openReplaceInFiles, func() bool { return a.project != "" }},
		{"go.quickOpen", "Quick Open…", "CmdOrCtrl+P", a.openQuick, nil},
		{"go.commands", "Command Palette…", "Shift+CmdOrCtrl+P", a.openCommands, nil},
		{"go.line", "Go to Line…", "Ctrl+G", func() { a.openQuick(); a.quickQuery = ":" }, doc},
		{"go.symbol", "Go to Symbol…", "Shift+CmdOrCtrl+O", func() { a.openQuick(); a.quickQuery = "@" }, doc},
		{"go.nextTab", "Next Tab", "Ctrl+Tab", func() { a.cycleFile(1) }, tab},
		{"go.prevTab", "Previous Tab", "Ctrl+Shift+Tab", func() { a.cycleFile(-1) }, tab},
		{"go.nextProject", "Next Project", "Shift+CmdOrCtrl+]", func() { a.cycleProject(1) }, nil},
		{"go.prevProject", "Previous Project", "Shift+CmdOrCtrl+[", func() { a.cycleProject(-1) }, nil},
		{"view.explorer", "Explorer", "Shift+CmdOrCtrl+E", func() {
			a.showFiles = true
			a.showSearch = false
			a.tabTerminal = false
			a.closePreferences()
			a.scmVisible = false
			if f := a.fileSpace(); f != nil {
				a.showFileSidebar(f)
				f.focusTree = true
			}
		}, func() bool { return a.project != "" }},
		{"view.projectTabs", "Compact Project Tabs", "", func() {
			a.changePreference(func(p *settings.Prefs) { p.ProjectTabs = !p.ProjectTabs })
			if a.nativeFrame == nil {
				a.projectNavExpanded = false
			}
		}, nil},
		{"view.projectIcons", "Project Icons", "", func() { a.changePreference(func(p *settings.Prefs) { p.ProjectIcons = !p.ProjectIcons }) }, nil},
		{"view.sidebar", "Toggle Sidebar", "CmdOrCtrl+B", a.toggleFileSidebar, func() bool { return a.fileRoot() != "" && !a.settingsOpen && (a.keys == nil || !a.keys.open) }},
		{"view.sidebarRight", "Sidebar on Right", "", func() { a.changePreference(func(p *settings.Prefs) { p.SidebarRight = !p.SidebarRight }) }, nil},
		{"view.search", "Search", "", a.openSearch, func() bool { return a.project != "" }},
		{"view.scm", "Source Control", "Ctrl+Shift+G", a.openSCM, func() bool { return a.project != "" }},
		{"git.openChanges", "Open Changes", "", a.openChanges, a.openChangesAllowed},
		{"git.openAllChanges", "Open All Changes", "", a.openAllSCMChanges, func() bool { return a.project != "" }},
		{"git.nextChange", "Next Change", "Alt+F5", func() { a.stepChange(1) }, a.changeNavigationAllowed},
		{"git.prevChange", "Previous Change", "Shift+Alt+F5", func() { a.stepChange(-1) }, a.changeNavigationAllowed},
		{"git.showChange", "Show Change", "", func() { a.caretChangeCommand("Show") }, a.caretChangeAllowed},
		{"git.revertChange", "Revert Change", "", func() { a.caretChangeCommand("Revert") }, a.caretRevertAllowed},
		{"git.stageChange", "Stage Change", "", func() { a.caretChangeCommand("Stage") }, a.caretStageAllowed},
		{"git.refresh", "Refresh Source Control", "", a.refreshSCM, func() bool { return a.project != "" }},
		{"review.comment", "Add Review Comment", "", a.addReviewComment, func() bool { return !a.busy && (doc() || a.commentReviewView() != nil) }},
		{"review.next", "Go to Next Review Comment", "", func() { a.stepReviewComment(1) }, func() bool { return !a.busy && a.fileRoot() != "" && len(a.reviewSpace(a.fileRoot()).notes) > 0 }},
		{"review.previous", "Go to Previous Review Comment", "", func() { a.stepReviewComment(-1) }, func() bool { return !a.busy && a.fileRoot() != "" && len(a.reviewSpace(a.fileRoot()).notes) > 0 }},
		{"review.copy", "Copy Review Comments", "", func() { a.reviewMessage(a.fileRoot(), false) }, func() bool { return !a.busy && a.fileRoot() != "" && len(a.reviewSpace(a.fileRoot()).notes) > 0 }},
		{"review.send", "Paste Review to Terminal", "", func() { a.reviewMessage(a.fileRoot(), true) }, func() bool { return !a.busy && a.fileRoot() != "" && len(a.reviewSpace(a.fileRoot()).notes) > 0 }},
		{"review.open", "Open Review Comments", "", a.openReviewComments, func() bool { return a.fileRoot() != "" }},
		{"review.copyExcerpt", "Copy Code Excerpt", "", a.copyReviewExcerpt, func() bool {
			s := a.commentReviewView()
			if s == nil {
				return false
			}
			_, _, ok := s.selectedReviewRange()
			return ok
		}},
		{"review.clear", "Clear Review Comments", "", func() { a.clearReviewComments(a.fileRoot()) }, func() bool { return !a.busy && a.fileRoot() != "" && len(a.reviewSpace(a.fileRoot()).notes) > 0 }},
		{"git.switchBranch", "Switch Branch…", "", a.openBranchPicker, func() bool { return a.project != "" && !a.busy }},
		{"git.createBranch", "Create Branch…", "", a.openBranchPicker, func() bool { return a.project != "" && !a.busy }},
		{"git.fetch", "Fetch", "", func() { a.gitNetwork("Fetch") }, func() bool { return a.project != "" && !a.busy }},
		{"git.pull", "Pull (Fast Forward Only)", "", func() { a.gitNetwork("Pull") }, func() bool {
			f := a.fileSpace()
			return f != nil && a.repositoryWriteAllowed(f, f.sourceControl().repo)
		}},
		{"git.push", "Push", "", func() { a.gitNetwork("Push") }, func() bool { return a.project != "" && !a.busy }},
		{"git.continue", "Continue Git Operation", "", func() { a.prepareSourceOperation(a.fileSpace(), false) }, a.sourceOperationAllowed},
		{"git.abort", "Abort Git Operation", "", func() { a.prepareSourceOperation(a.fileSpace(), true) }, a.sourceOperationAllowed},
		{"git.blame", "Inline Blame", "", a.toggleBlame, nil},
		{"git.commit", "Commit", "", func() { a.sourceCommitCommand(false, false) }, func() bool { return a.sourceIndexAllowed(a.fileSpace()) }},
		{"git.commitPush", "Commit & Push", "", func() { a.sourceCommitCommandMode(false, false, true) }, func() bool { return a.sourceIndexAllowed(a.fileSpace()) }},
		{"git.amend", "Amend Last Commit", "", func() { a.sourceCommitCommand(true, false) }, func() bool { return a.sourceIndexAllowed(a.fileSpace()) }},
		{"git.undoCommit", "Undo Last Commit", "", func() { a.sourceCommitCommand(false, true) }, func() bool { return a.sourceIndexAllowed(a.fileSpace()) }},
		{"git.stageFile", "Stage File", "", func() { a.indexFileCommand(false) }, a.indexFileCommandAllowed},
		{"git.unstageFile", "Unstage File", "", func() { a.indexFileCommand(true) }, a.indexFileCommandAllowed},
		{"git.stageAll", "Stage All Changes", "", func() { a.indexAllCommand(false) }, func() bool { return a.sourceIndexAllowed(a.fileSpace()) }},
		{"git.unstageAll", "Unstage All Changes", "", func() { a.indexAllCommand(true) }, func() bool { return a.sourceIndexAllowed(a.fileSpace()) }},
		{"view.terminalTab", "New Terminal in Editor Area", "", a.newShellTab, func() bool { return a.fileRoot() != "" && !a.busy }},
		{"view.newTerminal", "New Terminal", "Ctrl+Shift+`", a.newShell, func() bool { return !a.busy }},
		{"view.terminalMove", "Move Terminal to Editor Area or Panel", "", a.moveTerminalEditor, func() bool { return a.currentTerminal() != nil && !a.busy }},
		{"view.terminalLockRight", "Move Terminal to Locked Right Column", "", a.moveTerminalToLockedRight, func() bool { return a.currentTerminal() != nil && !a.busy }},
		{"view.terminal", "Toggle Terminal", "Ctrl+`", a.toggleTerminalPanel, func() bool { return a.fileRoot() != "" }},
		{"view.splitRight", "Split Right", "CmdOrCtrl+\\", a.splitFileRight, func() bool {
			return (doc() || a.activeImage() != nil || a.activeDiffTab() != nil || a.activeTerminalTab() != nil) && !a.busy
		}},
		{"view.lockColumn", "Toggle Column Lock", "", a.toggleActiveColumnLock, func() bool {
			f := a.fileSpace()
			return f != nil && !a.busy && !a.scmReviewVisible() && !a.tabTerminal && (len(f.columns) > 0 || doc())
		}},
		{"view.nextColumn", "Focus Next Column", "Alt+CmdOrCtrl+Right", func() { a.focusFileColumn(1) }, columns},
		{"view.prevColumn", "Focus Previous Column", "Alt+CmdOrCtrl+Left", func() { a.focusFileColumn(-1) }, columns},
		{"view.moveTabNext", "Move Editor to Next Column", "", func() { a.moveFileTab(1) }, func() bool {
			f := a.fileSpace()
			return f != nil && ((doc() && f.column+1 < len(f.columns)) || ((a.activeImage() != nil || a.activeTerminalTab() != nil || a.activeDiffTab() != nil) && (f.column+1 < len(f.columns) || len(f.columns) < 8)))
		}},
		{"view.moveTabPrev", "Move Editor to Previous Column", "", func() { a.moveFileTab(-1) }, func() bool {
			f := a.fileSpace()
			return f != nil && (doc() || a.activeImage() != nil || a.activeTerminalTab() != nil || a.activeDiffTab() != nil) && f.column > 0
		}},
		{"view.wordWrap", "Word Wrap", "", func() { a.changePreference(func(p *settings.Prefs) { p.WordWrap = !p.WordWrap }) }, nil},
		{"view.wordWrapTab", "Toggle Word Wrap in Tab", "Alt+Z", func() {
			if s := a.wrapReviewTarget(); s != nil {
				a.toggleReviewWrap(s)
				return
			}
			if f, d := a.activeDocument(); d != nil {
				d.SetWrapGeneration(a.settings.WrapGen)
				d.Configure(a.settings.Prefs, a.pal)
				d.ToggleWrap()
				a.scheduleFileLayout(f)
			}
		}, func() bool { return doc() || a.wrapReviewTarget() != nil }},
		{"view.vim", "Vim Mode", "", func() { a.changePreference(func(p *settings.Prefs) { p.Vim = !p.Vim }) }, nil},
		{"view.togglePreview", "Toggle Preview", "Shift+CmdOrCtrl+V", func() {
			if f, d := a.activeDocument(); d != nil {
				defer a.scheduleFileLayout(f)
				if isSVG(d.Path()) {
					s := a.svgState(f, d)
					s.enabled = !s.enabled
					s.cancel()
					return
				}
				m := a.markdownState(f, d)
				m.enabled = !m.enabled
				m.cancel()
			}
		}, func() bool {
			_, d := a.activeDocument()
			return doc() && d != nil && (markdown.IsMarkdown(d.Path()) || isSVG(d.Path()))
		}},
		{"view.zoomIn", "Zoom In", "CmdOrCtrl+=", func() { a.zoomFont(1) }, nil},
		{"view.zoomOut", "Zoom Out", "CmdOrCtrl+-", func() { a.zoomFont(-1) }, nil},
		{"view.zoomReset", "Reset Zoom", "CmdOrCtrl+0", func() { a.zoomFont(0) }, nil},
		{"remote.openFolder", "Open Remote Folder…", "", a.openRemoteFolder, func() bool { return !a.busy }},
		{"remote.connect", "Connect to Host…", "", a.openRemotePicker, func() bool { return !a.busy }},
		{"remote.connectURL", "Connect via SSH URL…", "", a.openSSH, func() bool { return !a.busy }},
		{"remote.forwardPort", "Forward a Port…", "", a.askForwardPort, func() bool { return remote.Is(a.fileRoot()) }},
		{"remote.reconnect", "Reconnect to Host", "", func() { a.reconnectSSH(remote.HostOf(a.project)) }, func() bool { return remote.Is(a.project) && !a.busy }},
		{"remote.disconnect", "Disconnect from Host", "", func() { a.disconnectSSH(remote.HostOf(a.project)) }, func() bool { return remote.Is(a.project) && !a.busy }},
		{"session.nextAttention", "Next Attention", "", a.nextAttention, nil},
		{"session.markTerminalHandled", "Mark Terminal Handled", "", func() { a.markTerminalHandled(a.currentTerminal()) }, func() bool { s := a.currentTerminal(); return a.knownTerminal(s) && s.attention > 0 }},
		{"view.sessions", "Toggle Sessions", "", a.toggleSessions, nil},
		{"session.source", "Source Files", "", a.showSourceFiles, func() bool { return a.project != "" || len(a.projects) > 0 }},
		{"session.loose", "Loose Files", "", a.openLooseFiles, nil},
		{"session.demo", "Create Demo Sessions", "", a.demo, func() bool { return a.store != nil && !a.busy }},
		{"session.revert", "Preview Group Revert", "", func() { a.prepare(false) }, func() bool { return a.selected != nil && !a.selected.running && !a.busy }},
		{"session.undo", "Undo Last Operation", "", func() { a.prepare(true) }, func() bool { return a.selected != nil && a.selected.hasBackup && !a.selected.running && !a.busy }},
	}
	for _, item := range []struct{ id, label, key string }{
		{"edit.undo", "Undo", "CmdOrCtrl+Z"}, {"edit.redo", "Redo", "Shift+CmdOrCtrl+Z"},
		{"sel.comment", "Toggle Line Comment", "CmdOrCtrl+/"}, {"sel.indent", "Indent Lines", "CmdOrCtrl+]"}, {"sel.outdent", "Outdent Lines", "CmdOrCtrl+["},
		{"sel.moveUp", "Move Line Up", "Alt+Up"}, {"sel.moveDown", "Move Line Down", "Alt+Down"}, {"sel.copyUp", "Copy Line Up", "Shift+Alt+Up"}, {"sel.copyDown", "Copy Line Down", "Shift+Alt+Down"},
		{"sel.deleteLine", "Delete Line", "Shift+CmdOrCtrl+K"}, {"sel.lineBelow", "Insert Line Below", "CmdOrCtrl+Enter"}, {"sel.lineAbove", "Insert Line Above", "Shift+CmdOrCtrl+Enter"}, {"sel.line", "Select Line", "CmdOrCtrl+L"},
		{"sel.indentTabs", "Indent Using Tabs", ""}, {"sel.indent2", "Indent Using 2 Spaces", ""}, {"sel.indent4", "Indent Using 4 Spaces", ""}, {"sel.indent8", "Indent Using 8 Spaces", ""},
		{"sel.camelCase", "Transform to Camel Case", ""}, {"sel.sortAsc", "Sort Lines Ascending", ""}, {"sel.sortDesc", "Sort Lines Descending", ""}, {"go.bracket", "Go to Bracket", "Shift+CmdOrCtrl+\\"},
	} {
		cmds = append(cmds, command{item.id, item.label, item.key, edited(item.id), func() bool { return doc() && !a.busy }})
	}
	for _, item := range []struct{ name, id string }{{"Mayoi", ""}, {"Claude", "claude"}, {"Qoder", "qoder"}, {"Matrix", "matrix"}} {
		cmds = append(cmds, command{"view.theme." + map[string]string{"": "mayoi", "claude": "claude", "qoder": "qoder", "matrix": "matrix"}[item.id], item.name, "", func() { a.changePreference(func(p *settings.Prefs) { p.Theme = item.id }) }, nil})
	}
	for _, item := range []struct{ name, id string }{{"System", ""}, {"Light", "light"}, {"Dark", "dark"}} {
		cmds = append(cmds, command{"view.appearance." + map[string]string{"": "system", "light": "light", "dark": "dark"}[item.id], item.name, "", func() { a.changePreference(func(p *settings.Prefs) { p.Appearance = item.id }) }, func() bool { return a.settings.Theme != "matrix" }})
	}
	for _, choice := range localization.Choices() {
		cmds = append(cmds, command{id: "view.language." + choice.Tag, label: choice.Name, run: func() { a.setMenuLanguage(choice.Tag) }})
	}
	cmds = append(cmds, command{id: "view.language.system", label: "System default", run: func() { a.setMenuLanguage("system") }})
	a.commandCache = cmds
	return cmds
}
func (a *application) runCommand(id string) bool {
	a.ensureSettings()
	for _, cmd := range a.commands() {
		if cmd.id == id {
			if cmd.available != nil && !cmd.available() {
				return false
			}
			cmd.run()
			return true
		}
	}
	return false
}

func (a *application) commandShortcuts(c *ui.Context, frame ui.Element) {
	if a.quickOpen {
		return
	}
	a.indexedShortcuts(c)
	if a.commandShortcutsCache == nil {
		for _, cmd := range a.commands() {
			switch cmd.id {
			case "edit.replaceInFiles":
			case "file.new", "file.saveAs", "file.openFolder", "file.openFolderWindow", "file.close", "file.reopenClosed", "file.saveAll", "go.symbol", "go.line", "go.nextTab", "go.prevTab", "go.nextProject", "go.prevProject", "view.explorer", "view.scm", "view.sidebar", "view.zoomIn", "view.zoomOut", "view.zoomReset", "view.togglePreview", "view.wordWrapTab", "git.nextChange", "git.prevChange", "view.terminal", "view.newTerminal", "view.splitRight", "view.nextColumn", "view.prevColumn":
			default:
				continue
			}
			if stroke, ok := keymap.ParseAccel(cmd.accel); ok {
				a.commandShortcutsCache = append(a.commandShortcutsCache, commandShortcut{cmd, stroke})
			}
		}
	}
	terminalFocus := a.terminalFocused(c)
	for _, binding := range a.commandShortcutsCache {
		cmd, stroke := binding.command, binding.stroke
		if terminalFocus && !terminalCommandKey(cmd, stroke) {
			continue
		}
		if a.defaultKeyDisabled(cmd.id, stroke.Mods, stroke.Key) {
			continue
		}
		if cmd.available != nil && !cmd.available() {
			continue
		}
		if cmd.id == "view.sidebar" && runtime.GOOS != "darwin" {
			if _, d := a.activeDocument(); d != nil && d.Focused(c) && d.VimOwnsControlKeys() {
				continue
			}
		}
		hit := false
		if cmd.id == "edit.replaceInFiles" || cmd.id == "view.nextColumn" || cmd.id == "view.prevColumn" || cmd.id == "file.reopenClosed" || cmd.id == "view.sidebar" {
			hit = frame.OverlayShortcut(stroke.Mods, stroke.Key)
		} else {
			hit = frame.Shortcut(stroke.Mods, stroke.Key)
		}
		if hit {
			a.post(func() { a.runCommand(cmd.id) })
		}
	}
}
func (a *application) zoomFont(by float32) {
	if s := a.activeSVG(); s != nil {
		s.view.Zoom(int(by))
		return
	}
	if v := a.activeImage(); v != nil {
		v.view.Zoom(int(by))
		return
	}
	a.changePreference(func(p *settings.Prefs) {
		if by == 0 {
			p.FontSize = 13
		} else {
			p.FontSize += by
		}
	})
}
func (a *application) cycleFile(by int) {
	f := a.fileSpace()
	if f == nil {
		return
	}
	defer a.scheduleFileLayout(f)
	if col := f.currentColumn(); col != nil {
		tabs := col.orderedTabs()
		n := len(tabs)
		if n > 0 {
			i := slices.Index(tabs, col.activeTab())
			next := (max(i, 0) + by + n) % n
			a.activateMixedTab(f, col, tabs[next])
			return
		}
	}
	if len(f.docs)+len(f.images) == 0 {
		return
	}
	n, current := len(f.docs)+len(f.images), 0
	for i, d := range f.docs {
		if d == f.active {
			current = i
		}
	}
	for i, v := range f.images {
		if v == f.activeImage {
			current = len(f.docs) + i
		}
	}
	next := (current + by + n) % n
	if next < len(f.docs) {
		f.activeImage = nil
		f.active = f.docs[next]
		f.active.Focus()
	} else {
		a.selectImage(f, f.images[next-len(f.docs)])
	}
}
func (a *application) cycleProject(by int) {
	if f := a.nativeFrame; f != nil {
		if n := len(f.tabs); n > 1 {
			i := slices.Index(f.tabs, f.active)
			f.activate(f.tabs[((i+by)%n+n)%n])
		}
		return
	}
	if len(a.projects) == 0 {
		return
	}
	for i, p := range a.projects {
		if p == a.project {
			next := a.projects[(i+by+len(a.projects))%len(a.projects)]
			if a.restoredProjects[next] {
				a.showProject(next)
				return
			}
			a.scmVisible = false
			a.project = next
			a.selected = nil
			a.preview = nil
			a.hunkPreview = nil
			a.fileSpace()
			a.openWorkspaceState(next)
			a.keepActiveProject()
			return
		}
	}
}
