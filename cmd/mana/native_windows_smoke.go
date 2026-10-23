package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/terminal"
	"mana/internal/instance"
)

// Uses only a normal shell and an isolated file. No paid agent request.
func (a *application) smokeNativeWindows(report string, done func(error)) {
	root := filepath.Join(a.store.Root, "native-window-check")
	path := filepath.Join(root, "多窗口 😀.txt")
	closeRoot := filepath.Join(root, "close-project")
	closePath := filepath.Join(closeRoot, "close.txt")
	go func() {
		if err := os.MkdirAll(root, 0700); err != nil {
			a.post(func() { done(err) })
			return
		}
		if err := os.WriteFile(path, []byte("disk\n"), 0600); err != nil {
			a.post(func() { done(err) })
			return
		}
		if err := os.MkdirAll(closeRoot, 0700); err != nil {
			a.post(func() { done(err) })
			return
		}
		if err := os.WriteFile(closePath, []byte("close disk\n"), 0600); err != nil {
			a.post(func() { done(err) })
			return
		}
		var child *application
		var closingOwner *application
		var parentShell *sessionView
		var retainedTerm *terminal.Terminal
		var finished atomic.Bool
		stage := 0
		captureDone := false
		var captureErr error
		var projectCaptureDone bool
		var projectCaptureErr error
		oldProjectTabs := a.settings.ProjectTabs
		finish := func(err error) {
			if finished.Swap(true) {
				return
			}
			if err != nil && child != nil && !child.nativeClosed {
				if closingOwner != nil {
					closingOwner.allowQuit = true
					closingOwner.scopeClose = nil
				}
				a.windows.cancelQuit()
				child.allowQuit = true
				child.win.Close()
			}
			a.settings.ProjectTabs = oldProjectTabs
			a.applyPreferences()
			done(err)
		}
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		deadline := time.Now().Add(25 * time.Second)
		for range ticker.C {
			if finished.Load() {
				return
			}
			a.post(func() {
				if finished.Load() {
					return
				}
				if time.Now().After(deadline) {
					finish(fmt.Errorf("multiwindow native smoke timed out at %d", stage))
					return
				}
				if a.busy {
					return
				}
				switch stage {
				case 0:
					a.settings.ProjectTabs = false
					a.applyPreferences()
					a.openLooseFiles()
					parentShell = a.createShell()
					if parentShell == nil {
						finish(fmt.Errorf("multiwindow parent shell unavailable"))
						return
					}
					stage = 1
				case 1:
					if parentShell.term == nil || !parentShell.running {
						return
					}
					child = a.switchFolder(root, false)
					if child == nil || child == a || child.win == nil || child.win == a.win || len(mygo.Windows()) < 2 {
						finish(fmt.Errorf("second native window was not created"))
						return
					}
					child.openFile(child.fileSpace(), path)
					stage = 2
				case 2:
					f := child.fileSpace()
					if f.active == nil || len(f.opening) > 0 {
						return
					}
					f.active.SetText("private\n猫😀xyz\n")
					a.acceptLaunchRequest(instance.Request{Paths: []string{path}, Position: &instance.Position{Path: path, Line: 2, Column: 3}})
					stage = 3
				case 3:
					f := child.fileSpace()
					if len(child.launchFolders) > 0 || f.fileBatch != nil {
						return
					}
					if f.active.Text() != "private\n猫😀xyz\n" || f.active.ViewState().Sel[1] != 10 {
						finish(fmt.Errorf("native peer routing lost private buffer or position"))
						return
					}
					retainedTerm = parentShell.term
					a.settings.ProjectTabs = true
					a.applyPreferences()
					stage = 30
				case 30:
					if len(mygo.Windows()) != 1 {
						return
					}
					if a.win != child.win || a.nativeClosed || child.nativeClosed || parentShell.term != retainedTerm || !parentShell.running || child.fileSpace().active.Text() != "private\n猫😀xyz\n" || child.fileSpace().active.ViewState().Sel[1] != 10 {
						finish(fmt.Errorf("ProjectTabs gather changed owner, terminal or private view"))
						return
					}
					a.eachTerminal(func(s *sessionView) { s.attention = 0 })
					command := "printf '\\aMANA_NATIVE_REPARENT\\n'\r"
					if runtime.GOOS == "windows" {
						command = "[Console]::Write([char]7); echo MANA_NATIVE_REPARENT\r"
					}
					retainedTerm.Send([]byte(command))
					stage = 32
				case 32:
					if parentShell.attention == 0 || !strings.Contains(retainedTerm.Text(), "MANA_NATIVE_REPARENT") {
						return
					}
					child.nextAttention()
					if a.windows.front() != a || a.nativeFrame.active != a || a.currentTerminal() != parentShell || parentShell.attention == 0 {
						finish(fmt.Errorf("cross-owner bell did not reveal original live terminal"))
						return
					}
					a.markTerminalHandled(parentShell)
					if parentShell.attention != 0 {
						finish(fmt.Errorf("explicit handling did not clear the revealed terminal"))
						return
					}
					stage = 34
				case 34:
					if a.nativeFrame.active != a || a.nativeFrame.shown != a {
						return
					}
					stage = 33
					go func() {
						pixels, err := a.win.CapturePage()
						if err == nil {
							err = os.WriteFile(report+".projects-terminal.png", pixels, 0600)
						}
						a.post(func() { projectCaptureErr = err; projectCaptureDone = true })
					}()
				case 33:
					if !projectCaptureDone {
						return
					}
					if projectCaptureErr != nil {
						finish(projectCaptureErr)
						return
					}
					if !a.nativeFrame.moveProject(a, child) || a.nativeFrame.tabs[0] != a || parentShell.term != retainedTerm {
						finish(fmt.Errorf("native rail move lost original owner or terminal"))
						return
					}
					if !a.runCommand("go.nextProject") || a.nativeFrame.active != child || !child.runCommand("go.prevProject") || a.nativeFrame.active != a || parentShell.term != retainedTerm || !parentShell.running {
						finish(fmt.Errorf("project navigation lost the active owner or original PTY"))
						return
					}
					closingOwner = a.openFolderWindow(closeRoot, false)
					if closingOwner == nil || closingOwner.win != a.win {
						finish(fmt.Errorf("native close fixture did not join project rail"))
						return
					}
					closingOwner.openFile(closingOwner.fileSpace(), closePath)
					stage = 35
				case 35:
					space := closingOwner.fileSpace()
					if space.active == nil {
						return
					}
					space.active.SetText("close private\n")
					if !closingOwner.runCommand("file.closeProject") {
						finish(fmt.Errorf("Close Project command was unavailable"))
						return
					}
					if closingOwner.scopeClose == nil {
						finish(fmt.Errorf("native project close did not guard private buffer"))
						return
					}
					closingOwner.cancelScopeClose()
					if closingOwner.nativeClosed || space.active.Text() != "close private\n" {
						finish(fmt.Errorf("native project cancel discarded a buffer"))
						return
					}
					closingOwner.runCommand("file.closeProject")
					stage = 36
				case 36:
					if closingOwner.scopeClose == nil {
						return
					}
					closingOwner.finishScopeClose(closingOwner.scopeClose, true)
					stage = 37
				case 37:
					if !closingOwner.nativeClosed {
						return
					}
					data, err := os.ReadFile(closePath)
					if err != nil || string(data) != "close disk\n" || parentShell.term != retainedTerm || !parentShell.running || len(mygo.Windows()) != 1 {
						finish(fmt.Errorf("native project discard wrote private data or closed a sibling"))
						return
					}
					child.showLaunchWindow()
					a.settings.ProjectTabs = false
					a.applyPreferences()
					stage = 31
				case 31:
					if len(mygo.Windows()) != 2 {
						return
					}
					if a.win == child.win || parentShell.term != retainedTerm || !parentShell.running || child.fileSpace().active.Text() != "private\n猫😀xyz\n" || child.fileSpace().active.ViewState().Sel[1] != 10 {
						finish(fmt.Errorf("ProjectTabs split changed live owner or private view"))
						return
					}
					mygo.App.Quit()
					stage = 4
				case 4:
					if !child.quitPrompt {
						return
					}
					if a.nativeClosed || child.nativeClosed || !a.windows.quitting || len(mygo.Windows()) < 2 {
						finish(fmt.Errorf("global quit closed a window before dirty confirmation"))
						return
					}
					child.cancelNativeClose()
					child.win.Update(func() {})
					child.win.Close()
					stage = 5
				case 5:
					if !child.quitPrompt {
						return
					}
					if a.windows.quitting || child.nativeClosed {
						finish(fmt.Errorf("local close changed global quit state"))
						return
					}
					stage = 6
					go func() {
						data, err := child.win.CapturePage()
						if err == nil {
							err = os.WriteFile(report+".windows.png", data, 0600)
						}
						a.post(func() { captureErr = err; captureDone = true })
					}()
				case 6:
					if !captureDone {
						return
					}
					if captureErr != nil {
						finish(captureErr)
						return
					}
					child.cancelNativeClose()
					if child.fileSpace().active.Text() != "private\n猫😀xyz\n" {
						finish(fmt.Errorf("cancel close discarded private buffer"))
						return
					}
					child.confirmNativeClose()
					stage = 7
				case 7:
					if !child.nativeClosed {
						return
					}
					if a.nativeClosed || !slices.Contains(mygo.Windows(), a.win) || len(mygo.Windows()) != 1 {
						finish(fmt.Errorf("closing peer stopped the source window"))
						return
					}
					if parentShell.term == nil || !parentShell.running {
						finish(fmt.Errorf("peer close stopped source terminal"))
						return
					}
					select {
					case <-parentShell.term.Done():
						finish(fmt.Errorf("source terminal exited on peer close"))
						return
					default:
					}
					data, err := os.ReadFile(path)
					if err != nil || string(data) != "disk\n" {
						finish(fmt.Errorf("discard-close wrote private content: %v", err))
						return
					}
					finish(nil)
				}
			})
		}
	}()
}
