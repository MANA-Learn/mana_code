// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi main.go openWindow/showing and commands.go
// chooseFolderWindow. MANA shares state/recovery and retains terminal guards.
package main

import (
	"context"

	"log"
	"slices"

	"github.com/egoist/mygo"

	"mana/internal/mayoi/remote"
)

func (a *application) setBusy(value bool) {
	a.eachWindow(func(w *application) {
		if w.nativeClosed {
			return
		}
		w.busy = value
		if w != a && w.win != nil && !w.nativeClosed {
			w.win.Update(func() {})
		}
	})
}

func (g *windowGroup) exactFolder(root string) *application {
	if root == "" {
		return nil
	}
	identity := fileIdentity(root)
	for _, a := range g.apps {
		if a.windowUnavailable() {
			continue
		}
		for _, p := range a.projects {
			if fileIdentity(p) == identity {
				return a
			}
		}
		// A managed session stays with its owner, including explicit subfolders.
		for _, s := range a.sessions {
			if s.data != nil && (fileIdentity(s.data.Project) == identity || fileIdentity(s.data.Dir) == identity || layoutPath(s.data.Dir, root) != "") {
				return a
			}
		}
	}
	return nil
}

func (a *application) openFolderWindow(root string, sessions bool) *application {
	a.ensureSettings()
	g := a.windows
	if g == nil {
		g = &windowGroup{}
		if err := g.attach(a); err != nil {
			a.reportError(err.Error())
			return nil
		}
	}
	return g.openWindow(a, root, sessions)
}
func (g *windowGroup) openWindow(a *application, root string, sessions bool) *application {
	if old := g.exactFolder(root); old != nil {
		old.activateFolder(root, sessions)
		old.showLaunchWindow()
		return old
	}
	child := &application{store: a.store, settings: a.settings, agents: a.agents, name: "New task", showFiles: true, explicitFolder: true}
	if err := g.attach(child); err != nil {
		a.reportError(err.Error())
		return nil
	}
	if root != "" {
		child.activateFolder(root, sessions)
	}
	if a.settings.ProjectTabs && a.nativeFrame != nil {
		child.nativeHostID = a.nativeFrame.id
	}
	if g.openNative != nil {
		g.openNative(child)
	} else {
		g.createNativeWindow(child)
	}
	child.showLaunchWindow()
	return child
}

func (a *application) chooseFolderWindow() {
	chooser := a.openDialog
	if chooser == nil {
		chooser = mygo.Dialog.Open
	}
	lookup := a.folderLookup()
	a.job("Choose a folder for a new window…", func() (func(), error) {
		paths, err := chooser(mygo.OpenDialogOptions{Parent: a.win, Title: "Open Folder in New Window", Directory: true})
		if err != nil || len(paths) == 0 {
			return nil, err
		}
		root, sessions, err := lookup.resolve(paths[0])
		return func() { a.openFolderWindow(root, sessions) }, err
	})
}

func (g *windowGroup) installNativeHooks() {
	mygo.App.OnWindowAllClosed(func() {}) // Retired terminal lifetimes decide when to quit.
	mygo.App.OnBeforeQuit(func(e *mygo.QuitEvent) {
		if g.emptyQuit && g.front() != nil {
			g.emptyQuit = false
			e.PreventDefault()
			return
		}
		g.emptyQuit = false
		for _, a := range g.apps {
			if a.nativeClosed {
				continue
			}
			if a.busy || a.fileBusyRoot != "" || a.hunkBusyRoot != "" || a.anySaving() {
				e.PreventDefault()
				g.cancelQuit()
				a.status = "Wait for file operations before quitting."
				a.showLaunchWindow()
				return
			}
			if !a.allowQuit && a.anyDirty() {
				e.PreventDefault()
				g.quitting = true
				a.quitPrompt = true
				a.showLaunchWindow()
				if a.win != nil {
					a.win.Update(func() {})
				}
				return
			}
		}
		g.quitting = false
		g.keepNativeFrames()
		g.quitting = true
	})
	mygo.App.OnWillQuit(func(e *mygo.QuitEvent) {
		if len(g.apps) > 0 {
			e.PreventDefault()
		}
	})
	mygo.App.OnQuit(func() {
		if err := g.flushQuitState(); err != nil {
			log.Printf("Save state before quit: %v", err)
		}
		remote.Shutdown()
	})
}

func (g *windowGroup) cancelQuit() {
	g.quitting = false
	for _, a := range g.apps {
		a.allowQuit = false
		a.quitPrompt = false
		if a.win != nil && !a.nativeClosed {
			a.win.Update(func() {})
		}
	}
}
func (a *application) cancelNativeClose() {
	a.quitPrompt = false
	a.allowQuit = false
	if a.nativeFrame != nil {
		for _, peer := range a.nativeFrame.tabs {
			peer.allowQuit = false
			peer.quitPrompt = false
		}
	}
	if a.windows != nil && a.windows.quitting {
		a.windows.cancelQuit()
	}
	a.cancelCommandMacro()
}
func (a *application) confirmNativeClose() {
	a.allowQuit = true
	a.quitPrompt = false
	if a.windows != nil && a.windows.quitting {
		mygo.App.Quit()
	} else if a.win != nil {
		a.win.Close()
	}
}

func (g *windowGroup) createNativeWindow(a *application) {
	a.ensureSettings()
	g.ensureFrameID(a)
	var host *nativeFrame
	if a.nativeHostID > 0 {
		for _, candidate := range g.frames {
			if candidate.id == a.nativeHostID && !candidate.closing {
				host = candidate
				break
			}
		}
	}
	if host == nil {
		host = g.newPhysicalFrame(a)
	} else {
		host.add(a)
		host.active = a
	}
	if a.watchContext == nil {
		a.watchContext, a.stopWatch = context.WithCancel(context.Background())
		a.startSettingsWatch()
		a.startKeybindingsWatch()
		for _, s := range a.sessions {
			a.startMonitor(s)
		}
	}
	a.applyPreferences()
	g.keepNativeFrames()
}
func (g *windowGroup) closedNative(a *application) {
	if a.nativeClosed {
		return
	}
	a.closeRemotePicker()
	a.nativeClosed = true
	if !g.quitting {
		if front := g.front(); front != nil {
			// A deliberately closed blank window must not reappear when its
			// numeric geometry ID is reused. Last-window/global quit retains it.
			delete(a.settings.Sessions, a.looseID())
			for _, root := range a.projects {
				if root != "" && g.exactFolder(root) == nil && !slices.Contains(a.settings.ClosedProjects, root) {
					a.settings.ClosedProjects = append(a.settings.ClosedProjects, root)
				}
			}
			front.keepActiveProject()
			front.keepProjectOrder()
		}
	}
	if a.stopSettings != nil {
		a.stopSettings()
	}
	if a.keys != nil && a.keys.stop != nil {
		a.keys.stop()
	}
	if a.stopWatch != nil {
		a.stopWatch()
	}
	a.eachTerminal(func(s *sessionView) {
		a.cancelTerminalTransfers(s)
		s.running = false
		if s.term != nil {
			a.trackTerminal(s.terminalDirectory(), s.term)
			s.term.Close()
			s.term = nil
		}
	})
	for _, f := range a.files {
		f.close()
	}
	for _, v := range a.sshHosts {
		if v.unsubscribe != nil {
			v.unsubscribe()
		}
	}
	log.Println("project owner closed")
	g.retireNative(a)
}

func (g *windowGroup) retireNative(a *application) {
	if err := g.detach(a); err == nil {
		g.sessionsDirty = true
		g.reconcileSessions()
		if len(g.apps) == 0 {
			g.emptyQuit = true
			mygo.App.Quit()
		}
		return
	}
	var waits []<-chan struct{}
	for term := range a.terminalLifetimes {
		waits = append(waits, term.Done())
	}
	if len(waits) == 0 {
		log.Println("closed window still owns an operation")
		return
	}
	go func() {
		for _, done := range waits {
			<-done
		}
		mygo.RunOnMain(func() { g.retireNative(a) })
	}()
}

func (g *windowGroup) flushQuitState() error {
	if g.seed != nil && g.seed.settings != nil {
		// Preferences are saved explicitly or through the JSON editor. A quit
		// is not permission to replace invalid or externally edited JSON with
		// a stale in-memory copy. Reuse the guarded state-only writer.
		return g.seed.settings.PersistState()
	}
	return nil
}
