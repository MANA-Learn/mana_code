package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/settings"
)

// A separate process exercises the real startup path against an isolated,
// pre-saved state. No agents, shells, clipboard or network requests are started.
func (g *windowGroup) smokeNativeRestore(report string, expected []settings.NativeFrame) {
	go func() {
		stop := make(chan struct{})
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		deadline := time.Now().Add(30 * time.Second)
		finished, capturing := false, false
		inspected := 0
		finish := func(err error) {
			if finished {
				return
			}
			finished = true
			close(stop)
			result := map[string]any{"passed": err == nil, "native_windows": len(mygo.Windows()), "frames": expected}
			if err != nil {
				result["error"] = err.Error()
				var actual []map[string]any
				for _, a := range g.apps {
					entry := map[string]any{"id": a.nativeFrameID, "project": a.project, "projects": a.projects, "root": a.fileRoot(), "status": a.status}
					if f := a.files[a.fileRoot()]; f != nil {
						entry["docs"] = len(f.docs)
						if f.layout != nil {
							entry["loaded"] = f.layout.loaded
							entry["restoring"] = f.layout.restoring
							entry["failed"] = f.layout.failed
						}
					}
					actual = append(actual, entry)
				}
				result["actual"] = actual
			}
			data, _ := json.MarshalIndent(result, "", "  ")
			if err = os.WriteFile(report, data, 0600); err != nil {
				g.seed.reportError(err.Error())
			}
			mygo.App.Quit()
		}
		for {
			select {
			case <-stop:
				return
			case <-ticker.C:
			}
			mygo.RunOnMain(func() {
				if finished || capturing {
					return
				}
				if time.Now().After(deadline) {
					finish(fmt.Errorf("native restore or saved tabs did not become ready"))
					return
				}
				count := len(expected)
				if g.seed.settings.ProjectTabs {
					count = 1
				}
				if len(expected) < 2 || len(mygo.Windows()) != count || len(g.apps) != len(expected) {
					return
				}
				if inspected == len(expected) {
					if g.front() == nil || g.front().nativeFrameID != expected[0].ID {
						for _, a := range g.apps {
							if a.nativeFrameID == expected[0].ID {
								a.showLaunchWindow()
								break
							}
						}
						return
					}
					finish(nil)
					return
				}
				for _, saved := range expected[inspected : inspected+1] {
					at := slices.IndexFunc(g.apps, func(a *application) bool { return a.nativeFrameID == saved.ID })
					if at < 0 {
						return
					}
					a := g.apps[at]
					if a.nativeFrame.active != a {
						a.showLaunchWindow()
						return
					}
					if a.nativeFrame.shown != a {
						return
					}
					if a.store != g.store || a.settings != g.seed.settings || !slices.Equal(a.projects, saved.Projects) || a.project != saved.ActiveProject {
						return
					}
					f := a.files[a.fileRoot()]
					if f == nil || f.layout == nil || !f.layout.loaded || f.layout.restoring || f.layout.failed {
						return
					}
					state := a.settings.Sessions[f.root]
					if state == nil || len(state.Columns) == 0 {
						return
					}
					for _, col := range state.Columns {
						for _, tab := range col.Tabs {
							path := layoutTabPath(f.root, tab)
							var d *editor.Document
							for _, candidate := range f.docs {
								if candidate.Path() == path {
									d = candidate
									break
								}
							}
							if d == nil {
								return
							}
							disk, err := os.ReadFile(path)
							if err != nil || d.Text() != string(disk) || d.Dirty() {
								return
							}
						}
					}
					capturing = true
					go func() {
						pixels, err := a.win.CapturePage()
						if err == nil {
							err = os.WriteFile(fmt.Sprintf("%s.%d.png", report, a.nativeFrameID), pixels, 0600)
						}
						mygo.RunOnMain(func() {
							if err != nil {
								finish(err)
								return
							}
							inspected++
							capturing = false
						})
					}()
				}
			})
		}
	}()
}
