//go:build mana_update_smoke

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"
	"mana/internal/mayoi/editor"
	"mana/internal/workspace"
)

var updateSmokeReport = flag.String("smoke-update-report", "", "isolated native self-update test (diagnostic builds only)")

type updateSmokeState struct {
	OldPID                                                                int `json:"old_pid"`
	NewPID                                                                int `json:"new_pid"`
	Source, OtherDir, EditedDir                                           string
	SourceBefore, OtherBefore                                             workspace.Snapshot
	NativeWindow, DirtyQuitBlocked, CancelKeptBuffer, SavedBeforeRelaunch bool
	LockReleasedBeforeRelaunch                                            bool
	Passed                                                                bool   `json:"passed"`
	Error                                                                 string `json:"error,omitempty"`
	Version                                                               string `json:"version"`
}

func prepareUpdateSmoke(state string) {
	if *updateSmokeReport == "" {
		return
	}
	report, err := filepath.Abs(*updateSmokeReport)
	if err != nil {
		panic(err)
	}
	exe, err := os.Executable()
	if err != nil {
		panic(err)
	}
	base := filepath.Dir(report)
	state, err = filepath.Abs(state)
	if err != nil || !updateSmokeOwnedLayout(exe, report, state, runtime.GOOS == "darwin") {
		panic("self-update smoke requires its own install/state/report directory")
	}
	*updateSmokeReport = report
	mygo.App.SetPath(mygo.PathUserData, filepath.Join(base, "native-ui"))
}

// Diagnostic builds accept only the runner's isolated install tree. On macOS
// the actual updater must replace a complete bundle, rather than a flat binary.
func updateSmokeOwnedLayout(exe, report, state string, mac bool) bool {
	base := filepath.Dir(report)
	install := filepath.Dir(exe)
	if mac {
		contents := filepath.Dir(install)
		bundle := filepath.Dir(contents)
		if filepath.Base(install) != "MacOS" || filepath.Base(contents) != "Contents" || filepath.Ext(bundle) != ".app" || filepath.Base(exe) != "mana" {
			return false
		}
		install = filepath.Dir(bundle)
	}
	return filepath.Dir(state) == base && filepath.Base(state) == "state" && filepath.Dir(install) == base && filepath.Base(install) == "install"
}

func manaUpdaterPlugin() mygo.Plugin {
	if *updateSmokeReport != "" {
		return native.New(updater.Options{DisableAutomaticChecks: true})
	}
	return native.Plugin
}

func (a *application) runUpdateSmoke() {
	if *updateSmokeReport == "" {
		return
	}
	report := *updateSmokeReport
	progress := report + ".progress.json"
	state := updateSmokeState{OldPID: os.Getpid(), Version: mygo.App.Version()}
	write := func(path string) {
		data, _ := json.MarshalIndent(state, "", "  ")
		if err := os.WriteFile(path, data, 0600); err != nil {
			panic(err)
		}
	}
	finish := func(err error) {
		state.Passed = err == nil
		if err != nil {
			state.Error = err.Error()
		}
		write(report)
		a.windows.cancelQuit()
		for _, owner := range a.windows.apps {
			owner.allowQuit = true
		}
		mygo.App.Quit()
	}
	if state.Version == "0.42.1" {
		data, err := os.ReadFile(progress)
		if err != nil {
			finish(err)
			return
		}
		if err = json.Unmarshal(data, &state); err != nil {
			finish(err)
			return
		}
		state.NewPID = os.Getpid()
		state.Version = mygo.App.Version()
		// A session opens in Changes on startup. Exercise its existing Files
		// action before inspecting deferred file-tab restoration.
		a.showFiles, a.tabTerminal = true, false
		mygo.App.OnQuit(func() {
			data, _ := json.Marshal(map[string]any{"pid": os.Getpid(), "quit_completed": true})
			_ = os.WriteFile(report+".new-quit.json", data, 0600)
		})
		if state.OldPID == state.NewPID || len(a.sessions) != 2 {
			finish(fmt.Errorf("replacement process or restored sessions missing"))
			return
		}
		go func() {
			deadline := time.Now().Add(25 * time.Second)
			for time.Now().Before(deadline) {
				time.Sleep(100 * time.Millisecond)
				done := false
				mygo.RunOnMain(func() {
					if done {
						return
					}
					var selected *sessionView
					for _, s := range a.sessions {
						if s.data.Dir == state.EditedDir {
							selected = s
						}
					}
					if selected == nil {
						return
					}
					a.selected = selected
					f := a.fileSpace()
					if f == nil || f.layout == nil || !f.layout.loaded || f.layout.restoring {
						return
					}
					for _, d := range f.docs {
						if filepath.Base(d.Path()) != "hello.go" || d.Text() != updateSmokeText || d.Dirty() {
							continue
						}
						source, e1 := workspace.Capture(state.Source)
						other, e2 := workspace.Capture(state.OtherDir)
						if e1 != nil || e2 != nil || !reflect.DeepEqual(source, state.SourceBefore) || !reflect.DeepEqual(other, state.OtherBefore) {
							finish(fmt.Errorf("update changed source or sibling session"))
							done = true
							return
						}
						if !state.LockReleasedBeforeRelaunch {
							finish(fmt.Errorf("state owner lock was still held at relaunch"))
							done = true
							return
						}
						finish(nil)
						done = true
						return
					}
				})
				if done {
					return
				}
			}
			mygo.RunOnMain(func() { finish(fmt.Errorf("new version did not restore saved document/layout")) })
		}()
		return
	}
	if state.Version != "0.42.0" || !mygo.Updater.Enabled() {
		finish(fmt.Errorf("unexpected initial version or disabled fixture updater"))
		return
	}
	mygo.App.OnQuit(func() {
		_, err := os.Stat(filepath.Join(a.store.Root, "launch.json"))
		state.LockReleasedBeforeRelaunch = os.IsNotExist(err)
		write(progress)
	})
	a.demo()
	go func() {
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		deadline := time.Now().Add(80 * time.Second)
		stage := 0
		var doc *editor.Document
		var f *fileWorkspace
		for range ticker.C {
			done := false
			mygo.RunOnMain(func() {
				if time.Now().After(deadline) {
					finish(fmt.Errorf("self update timed out at stage %d: %s", stage, a.status))
					done = true
					return
				}
				if a.busy {
					return
				}
				switch stage {
				case 0:
					if len(a.sessions) != 2 {
						return
					}
					state.Source = a.sessions[0].data.Project
					state.EditedDir = a.sessions[0].data.Dir
					state.OtherDir = a.sessions[1].data.Dir
					var err error
					if state.SourceBefore, err = workspace.Capture(state.Source); err != nil {
						finish(err)
						done = true
						return
					}
					if state.OtherBefore, err = workspace.Capture(state.OtherDir); err != nil {
						finish(err)
						done = true
						return
					}
					a.selected = a.sessions[0]
					f = a.fileSpace()
					a.openFile(f, filepath.Join(state.EditedDir, "hello.go"))
					stage = 1
				case 1:
					if f.active == nil {
						return
					}
					doc = f.active
					doc.SetText(updateSmokeText)
					updater.CheckForUpdates()
					stage = 2
				case 2:
					actions, visible, detail := updater.SmokeView()
					if detail != "" {
						finish(fmt.Errorf("updater: %s", detail))
						done = true
						return
					}
					if !visible || !slices.Contains(actions, "install") {
						return
					}
					state.NativeWindow = len(mygo.Windows()) >= 2
					updater.SmokeRespond("install")
					stage = 3
				case 3:
					actions, visible, detail := updater.SmokeView()
					if detail != "" {
						finish(fmt.Errorf("install: %s", detail))
						done = true
						return
					}
					if !visible || !slices.Contains(actions, "relaunch") {
						return
					}
					updater.SmokeRespond("relaunch")
					stage = 4
				case 4:
					if !a.quitPrompt {
						return
					}
					state.DirtyQuitBlocked = doc.Dirty() && doc.Text() == updateSmokeText
					a.cancelNativeClose()
					state.CancelKeptBuffer = doc.Dirty() && !a.quitPrompt && doc.Text() == updateSmokeText
					a.saveFile(f, doc)
					stage = 5
				case 5:
					if doc.Saving || doc.Dirty() || a.anySaving() {
						return
					}
					state.SavedBeforeRelaunch = true
					write(progress)
					updater.CheckForUpdates()
					stage = 6
				case 6:
					actions, visible, _ := updater.SmokeView()
					if !visible || !slices.Contains(actions, "relaunch") {
						return
					}
					if !state.NativeWindow || !state.DirtyQuitBlocked || !state.CancelKeptBuffer {
						finish(fmt.Errorf("native update window or dirty-close protection missing"))
						done = true
						return
					}
					updater.SmokeRespond("relaunch")
					done = true
				}
			})
			if done {
				return
			}
		}
	}()
}

const updateSmokeText = "package demo\n\n// Saved before native update relaunch.\nfunc Greeting() string { return \"preserved\" }\n"
