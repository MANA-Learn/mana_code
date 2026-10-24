package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/agent"
	mremote "mana/internal/mayoi/remote"
	"mana/internal/mayoi/search"
	"mana/internal/workspace"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"time"
)

const smokeSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="64" height="32"><rect width="64" height="32" fill="#27a67b"/></svg>`

// smoke drives the same saved-profile launch path as the Launch agent button.
// An optional installed CLI is probed only with --version, never a paid request.
func (a *application) smoke(report string) {
	a.demo()
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		deadline := time.Now().Add(120 * time.Second)
		stage := 0
		var finished atomic.Bool
		var liveA, liveB bool
		var diffAckStarted bool
		var liveALatency, liveBLatency int64
		var liveTheme bool
		var liveColumn, liveColumnReturned bool
		var liveShellTabs bool
		var liveProjectAttention, liveProjectClose, liveWorkspaceReplace, liveCommitPush bool
		var backgroundShell *sessionView
		var firstShellTab, closedShellTab *sessionView
		var beforeA, beforeB, probe string
		var launchBefore uint64
		var launchRoot string
		var launchDone bool
		var launchError error
		var liveLaunchFile bool
		var looseShell *sessionView
		var liveLooseTerminal bool
		var liveMixedLocal bool
		var nativeWindowsStarted, nativeWindowsReady bool
		var chromeStarted, chromeReady bool
		var chrome nativeChromeProof
		finish := func(result map[string]any) {
			if result["passed"] == true {
				result["live_diff_a_observation_ms"] = liveALatency
				result["live_diff_b_observation_ms"] = liveBLatency
				result["project_close_keeps_sessions"] = liveProjectClose
				result["workspace_replace_auto_diff"] = liveWorkspaceReplace
				result["commit_push_bound_repository"] = liveCommitPush
				result["single_state_owner_forward"] = launchDone && launchError == nil && a.launchReceived > launchBefore
				result["cli_file_position"] = liveLaunchFile
				result["loose_terminal_home_attention"] = liveLooseTerminal
				result["attention_requires_explicit_handling"] = liveProjectAttention && liveLooseTerminal
				result["mixed_remote_local_files"] = liveMixedLocal
				result["native_multiwindow_lifecycle"] = nativeWindowsReady
				result["native_project_tabs_reparent"] = nativeWindowsReady
				result["native_cross_owner_attention"] = nativeWindowsReady
				result["native_reparent_terminal_capture"] = nativeWindowsReady
				result["native_project_rail_move_close"] = nativeWindowsReady
				result["native_project_command_navigation"] = nativeWindowsReady
				if runtime.GOOS == "windows" {
					result["native_system_menu_bar"] = chrome.menuBar
					result["native_system_menu_popup"] = chrome.menuPopup
					result["native_system_menu_popup_labels"] = chrome.popupLabels
					result["native_system_menu_reachable"] = chrome.menuReachable()
					result["native_caption_buttons"] = chrome.buttons
					result["native_caption_actions"] = chrome.controls
					result["native_menu_languages"] = chrome.languages
				}
			}
			if finished.Swap(true) {
				return
			}
			data, _ := json.MarshalIndent(result, "", "  ")
			if e := os.WriteFile(report, data, 0644); e != nil {
				fmt.Fprintln(os.Stderr, e)
			}
			a.win.Close()
		}
		fail := func(e error) {
			result := map[string]any{"passed": false, "error": e.Error(), "stage": stage, "status": a.status}
			if stage == 2 && len(a.sessions) >= 2 {
				var sessions []map[string]any
				for _, s := range a.sessions[len(a.sessions)-2:] {
					preview := s.diff
					if len(preview) > 4096 {
						preview = preview[:4096]
					}
					detail := map[string]any{"name": s.data.Name, "running": s.running, "revision": s.watchRevision, "error": s.diffError, "diff": preview, "message": s.message}
					if s.term != nil {
						detail["terminal_text"] = s.term.Text()
					}
					sessions = append(sessions, detail)
				}
				result["live_diff_sessions"] = sessions
			}
			if looseShell != nil {
				result["loose_directory"] = looseShell.terminalDirectory()
				result["loose_running"] = looseShell.running
				if looseShell.term != nil {
					result["loose_terminal_text"] = looseShell.term.Text()
				}
			}
			finish(result)
		}
		complete := func() {
			if runtime.GOOS == "windows" && !chromeReady {
				if !chromeStarted {
					chromeStarted = true
					a.smokeNativeChrome(func(proof nativeChromeProof, err error) {
						a.post(func() {
							if finished.Load() {
								return
							}
							if err != nil {
								fail(err)
								return
							}
							chrome, chromeReady = proof, true
						})
					})
				}
				return
			}
			// Completion is reached only after editor save and undo update live diff.
			if !liveColumn || !liveColumnReturned || !liveShellTabs || !liveProjectAttention || !liveProjectClose || !liveWorkspaceReplace || !liveCommitPush || !liveLooseTerminal || !liveMixedLocal {
				fail(fmt.Errorf("live terminal column round trip was not verified"))
				return
			}
			if !nativeWindowsReady {
				if !nativeWindowsStarted {
					nativeWindowsStarted = true
					a.smokeNativeWindows(report, func(err error) {
						if err != nil {
							fail(err)
						} else {
							nativeWindowsReady = true
						}
					})
				}
				return
			}
			finish(map[string]any{"project_rail_background_attention": liveProjectAttention, "editor_terminal_tabs_close_reopen": liveShellTabs, "standalone_shell_isolation": true, "terminal_locked_column_live_move": liveColumn && liveColumnReturned, "theme_settings_preserve_running_terminals": liveTheme, "passed": true, "native_window": true, "ghostty_terminals": 2, "real_bell_and_notify": true, "saved_profile_launch": true, "session_cwd": true, "auto_refresh_while_running": liveA && liveB, "background_auto_refresh": true, "rollback_auto_refresh": true, "undo_auto_refresh": true, "source_preserved": true, "installed_cli_probe": probe, "editor_save_auto_diff": true, "editor_undo_save_auto_diff": true, "native_tab_layout": true, "workspace_search": true, "session_split_diff": true, "hunk_stage_unstage_revert": true, "hunk_revert_undo": true, "editor_columns_shared_history": true, "svg_native_live_preview": true, "markdown_native_live_preview": true, "vim_mode_and_editor_undo": true})
		}
		success := func() {
			stage = 6
			a.selected = a.sessions[len(a.sessions)-2]
			f := a.fileSpace()
			a.openFile(f, filepath.Join(f.root, "hello.go"))
		}
		for range ticker.C {
			if finished.Load() {
				return
			}
			a.win.Update(func() {
				if finished.Load() {
					return
				}
				if time.Now().After(deadline) {
					fail(fmt.Errorf("native smoke timed out"))
					return
				}
				if a.busy {
					return
				}
				if strings.HasPrefix(a.status, "Error:") || strings.HasPrefix(a.status, "Terminal error:") {
					fail(fmt.Errorf("%s", a.status))
					return
				}
				if len(a.sessions) < 2 {
					return
				}
				x, y := a.sessions[len(a.sessions)-2], a.sessions[len(a.sessions)-1]
				switch stage {
				case 0:
					next := a.agents.Clone()
					for i, s := range []*sessionView{x, y} {
						cmd, e := a.demoCommand(s)
						if e != nil {
							fail(e)
							return
						}
						cmd = demoSmokeAckCommand(cmd)
						id := fmt.Sprintf("smoke-agent-%s", s.data.ID)
						next.Profiles = append(next.Profiles, agent.Profile{ID: id, Name: fmt.Sprintf("Smoke agent %d", i), Command: quoteCommand(cmd)})
						_ = next.Bind(s.data.ID, s.data.Project, id)
						s.agentID = id
					}
					stage = 1
					a.job("Smoke: saving profiles…", func() (func(), error) {
						e := next.Save(a.store.Root)
						return func() { a.publishAgents(next); a.selected = x; a.project = x.data.Project; a.launchAgent(x) }, e
					})
				case 1:
					a.launchAgent(y)
					stage = 2
				case 2:
					if !liveTheme && x.term != nil && y.term != nil && x.running && y.running {
						first, second := x.term, y.term
						p := a.settings.Prefs
						p.Theme = "claude"
						p.FontSize = 14
						p.TerminalCopyOnSelect = true
						if e := a.settings.PersistPrefs(p); e != nil {
							fail(e)
							return
						}
						a.applyPreferences()
						if x.term != first || y.term != second || !x.running || !y.running {
							fail(fmt.Errorf("settings restarted live terminals"))
							return
						}
						liveTheme = true
					}
					if x.running && y.running && x.term != nil && y.term != nil {
						f := a.fileSpace()
						if !liveColumn {
							term, gen := x.term, x.generation
							a.moveTerminalToLockedRight()
							if terminalColumn(f, x) == nil || x.term != term || x.generation != gen || !x.running {
								fail(fmt.Errorf("moving live terminal to locked column changed process"))
								return
							}
							liveColumn = true
						} else if !liveColumnReturned {
							col, term, gen := terminalColumn(f, x), x.term, x.generation
							a.terminalToPanel(f, x)
							if terminalColumn(f, x) != nil || x.term != term || x.generation != gen || !x.running {
								fail(fmt.Errorf("returning live terminal to panel changed process"))
								return
							}
							// Remove the now-empty test reference column before the
							// later shared-editor split fixture starts.
							if col != nil && col.locked {
								a.toggleColumnLock(f, col)
							}
							liveColumnReturned = true
						}
					}
					if !liveA && x.running && strings.Contains(x.diff, "Hello from agent A") {
						liveA = true
						if info, err := os.Stat(filepath.Join(x.data.Dir, "hello.go")); err == nil {
							liveALatency = max(0, time.Since(info.ModTime()).Milliseconds())
						}
					}
					if !liveB && y.running && strings.Contains(y.diff, "Hello from agent B") {
						liveB = true
						if info, err := os.Stat(filepath.Join(y.data.Dir, "hello.go")); err == nil {
							liveBLatency = max(0, time.Since(info.ModTime()).Milliseconds())
						}
					}
					if !diffAckStarted && liveA && liveB && liveTheme && liveColumn && liveColumnReturned && x.running && y.running {
						for _, s := range []*sessionView{x, y} {
							if filepath.Clean(filepath.Dir(filepath.Dir(s.data.Dir))) != filepath.Clean(a.store.Root) {
								fail(fmt.Errorf("demo acknowledgement leaves isolated state owner"))
								return
							}
						}
						diffAckStarted = true
						a.job("Smoke: acknowledging observed live diffs…", func() (func(), error) {
							for _, s := range []*sessionView{x, y} {
								path := demoSmokeAckPath(s.data.Dir)
								if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
									return nil, err
								}
								if err := os.WriteFile(path, []byte("observed\n"), 0600); err != nil {
									return nil, err
								}
							}
							return nil, nil
						})
					}
					if x.running || y.running {
						return
					}
					if x.attention < 2 || y.attention < 2 {
						fail(fmt.Errorf("missing real bell/notify events"))
						return
					}
					if !liveA || !liveB {
						fail(fmt.Errorf("diff did not refresh while both agents were running: A=%v B=%v", liveA, liveB))
						return
					}
					beforeA, beforeB = x.diff, y.diff
					stage = 3
					a.job("Smoke: rollback session A…", func() (func(), error) {
						saved, e := agent.Load(a.store.Root)
						if e != nil {
							return nil, e
						}
						if saved.For(x.data.ID, x.data.Project).ID != x.agentID || saved.For(y.data.ID, y.data.Project).ID != y.agentID {
							return nil, fmt.Errorf("session agent selection was not saved")
						}
						p, e := a.store.Preview(x.data, false)
						if e != nil {
							return nil, e
						}
						e = a.store.Apply(x.data, p)
						return func() { x.hasBackup = true }, e
					})
				case 3:
					if x.diff != "No changes in this session." {
						return
					}
					if y.diff != beforeB {
						fail(fmt.Errorf("session B changed after A rollback"))
						return
					}
					stage = 4
					a.job("Smoke: undo rollback…", func() (func(), error) {
						p, e := a.store.Preview(x.data, true)
						if e != nil {
							return nil, e
						}
						return nil, a.store.Apply(x.data, p)
					})
				case 4:
					if x.diff != beforeA {
						return
					}
					if y.diff != beforeB {
						fail(fmt.Errorf("session B changed after A undo"))
						return
					}
					notes, e := os.ReadFile(filepath.Join(x.data.Project, "my-notes.txt"))
					if e != nil || string(notes) != "Keep my original work.\n" {
						fail(fmt.Errorf("source worktree changed"))
						return
					}
					stage = 5
					for _, name := range []string{"codex", "claude"} {
						path, e := exec.LookPath(name)
						if e != nil {
							continue
						}
						probe = name + " --version"
						next := a.agents.Clone()
						next.Profiles = append(next.Profiles, agent.Profile{ID: "smoke-installed-cli", Name: "Installed CLI probe", Command: quoteCommand([]string{path, "--version"})})
						a.publishAgents(next)
						x.agentID = "smoke-installed-cli"
						a.launchAgent(x)
						return
					}
					probe = "not available on this host"
					success()
				case 5:
					if x.running {
						return
					}
					if x.term == nil || x.term.ExitCode() != 0 || strings.TrimSpace(x.term.Text()) == "" {
						fail(fmt.Errorf("installed CLI version probe failed"))
						return
					}
					success()
				case 6:
					font := ui.Font{Family: "Consolas", Size: 13}
					plain, _ := ui.ShapeText("x", font, 0).Size()
					indented, _ := ui.ShapeText("\tx", font, 0).Size()
					if runtime.GOOS == "windows" && indented <= plain {
						fail(fmt.Errorf("native text layout did not expand indentation tabs"))
						return
					}
					f := a.fileSpace()
					if f.active == nil {
						return
					}
					f.active.SetText(f.active.Text() + "// native editor smoke\n")
					a.saveFile(f, f.active)
					stage = 7
				case 7:
					f := a.fileSpace()
					if f.active.Saving || !strings.Contains(x.diff, "native editor smoke") {
						return
					}
					if f.active.Dirty() || !f.active.Undo() {
						fail(fmt.Errorf("native editor save or undo failed"))
						return
					}
					a.saveFile(f, f.active)
					stage = 8
				case 8:
					f := a.fileSpace()
					if f.active.Saving || strings.Contains(x.diff, "native editor smoke") {
						return
					}
					if f.active.Dirty() {
						fail(fmt.Errorf("native editor undo/save remained dirty"))
						return
					}
					x.reviewSplit = true
					a.showFiles = false
					a.buildReview(x)
					stage = 9
				case 9:
					if x.reviewLoading || x.reviewModel == nil {
						return
					}
					matched := false
					for _, file := range x.reviewModel.Files {
						if file.Path == "hello.go" && strings.Contains(file.Old, "Hello") && strings.Contains(file.New, "Hello from agent A") {
							matched = true
						}
					}
					if !matched {
						fail(fmt.Errorf("native split diff lost session baseline"))
						return
					}
					a.openSearch()
					f := a.fileSpace()
					f.search.options.Query = "Hello from agent A"
					a.scheduleSearch(f)
					stage = 10
				case 10:
					f := a.fileSpace()
					if f.search.running {
						return
					}
					if f.search.err != "" || f.search.result.Count != 1 || len(f.search.result.Files) != 1 || f.search.result.Files[0].Rel != "hello.go" {
						fail(fmt.Errorf("native workspace search failed: %s", f.search.err))
						return
					}
					a.showSearch = false
					a.showFiles = false
					a.setReviewMode(x, workspace.UnstagedView)
					stage = 11
				case 11, 13, 15:
					if x.reviewLoading || x.reviewModel == nil {
						return
					}
					action := "Stage"
					if stage == 13 {
						action = "Unstage"
					}
					if stage == 15 {
						action = "Revert"
					}
					found := false
					for _, f := range x.reviewModel.Files {
						if f.Path == "hello.go" && len(f.Hunks) > 0 {
							a.startHunk(x, workspace.HunkRequest{SessionID: x.data.ID, View: x.reviewMode, Path: f.Path, Action: action, Old: f.Old, New: f.New, Hunk: f.Hunks[0]})
							found = true
							break
						}
					}
					if !found {
						fail(fmt.Errorf("native hunk missing at stage %d", stage))
						return
					}
					stage++
				case 12:
					if len(x.reviewLayers[workspace.StagedView]) == 0 {
						return
					}
					a.setReviewMode(x, workspace.StagedView)
					stage = 13
				case 14:
					if len(x.reviewLayers[workspace.StagedView]) != 0 {
						return
					}
					a.setReviewMode(x, workspace.UnstagedView)
					stage = 15
				case 16:
					if a.hunkPreview == nil {
						return
					}
					a.applyHunk(x, *a.hunkPreview)
					stage = 17
				case 17:
					if strings.Contains(x.diff, "Hello from agent A") {
						return
					}
					a.prepare(true)
					stage = 18
				case 18:
					if a.preview == nil {
						return
					}
					a.apply()
					stage = 19
				case 19:
					if !strings.Contains(x.diff, "Hello from agent A") {
						return
					}
					a.showFiles = true
					a.showSearch = false
					f := a.fileSpace()
					a.openFile(f, filepath.Join(f.root, "README.md"))
					stage = 20
				case 20:
					f := a.fileSpace()
					if f.active == nil || filepath.Base(f.active.Path()) != "README.md" {
						return
					}
					a.vimEnabled = true
					f.active.SetVim(true)
					m := a.markdownState(f, f.active)
					m.enabled = true
					// Hidden smoke windows may not paint. Drive the same follow
					// hook the visible preview calls, as for review/search above.
					a.followMarkdown(f, f.active, m)
					stage = 21
				case 21:
					f := a.fileSpace()
					m := f.previews[f.active]
					if m.preview == nil || m.running {
						return
					}
					if !strings.Contains(m.preview.Text(), "MANA demo") || !strings.Contains(f.active.VimLabel(), "NORMAL") {
						fail(fmt.Errorf("native Markdown/Vim view missing"))
						return
					}
					f.active.SetText(f.active.Text() + "\n## Native live preview\n")
					a.followMarkdown(f, f.active, m)
					a.saveFile(f, f.active)
					stage = 22
				case 22:
					f := a.fileSpace()
					m := f.previews[f.active]
					if f.active.Saving || m.running || !strings.Contains(x.diff, "Native live preview") || !strings.Contains(m.preview.Text(), "Native live preview") {
						return
					}
					if !f.active.Undo() {
						fail(fmt.Errorf("native Vim document undo failed"))
						return
					}
					a.followMarkdown(f, f.active, m)
					a.saveFile(f, f.active)
					stage = 23
				case 23:
					f := a.fileSpace()
					m := f.previews[f.active]
					if f.active.Saving || m.running || strings.Contains(x.diff, "Native live preview") || strings.Contains(m.preview.Text(), "Native live preview") {
						return
					}
					for _, dir := range []string{x.data.Project, y.data.Dir} {
						data, e := os.ReadFile(filepath.Join(dir, "README.md"))
						if e != nil || strings.Contains(string(data), "Native live preview") {
							fail(fmt.Errorf("Markdown source/session isolation failed"))
							return
						}
					}
					path := filepath.Join(f.root, "mana-smoke-preview.svg")
					if e := os.WriteFile(path, []byte(smokeSVG), 0600); e != nil {
						fail(e)
						return
					}
					a.openFile(f, path)
					stage = 24
				case 24:
					f := a.fileSpace()
					if f.active == nil || filepath.Base(f.active.Path()) != "mana-smoke-preview.svg" {
						return
					}
					s := a.svgState(f, f.active)
					s.enabled = true
					a.followSVG(f, f.active, s)
					stage = 25
				case 25:
					f := a.fileSpace()
					s := a.svgState(f, f.active)
					if s.running || s.svg == nil {
						return
					}
					if s.err != "" || s.w != 64 || s.h != 32 {
						fail(fmt.Errorf("native SVG preview failed: %s", s.err))
						return
					}
					f.active.SetText(strings.Replace(smokeSVG, `width="64"`, `width="96"`, 1))
					a.followSVG(f, f.active, s)
					stage = 26
				case 26:
					f := a.fileSpace()
					s := a.svgState(f, f.active)
					if s.running || s.w != 96 {
						return
					}
					if !f.active.Dirty() || !f.active.Undo() {
						fail(fmt.Errorf("SVG live buffer/undo failed"))
						return
					}
					a.followSVG(f, f.active, s)
					stage = 27
				case 27:
					f := a.fileSpace()
					s := a.svgState(f, f.active)
					if s.running || s.w != 64 {
						return
					}
					if f.active.Dirty() {
						fail(fmt.Errorf("SVG undo did not restore saved buffer"))
						return
					}
					for _, dir := range []string{x.data.Project, y.data.Dir} {
						if _, e := os.Stat(filepath.Join(dir, "mana-smoke-preview.svg")); !os.IsNotExist(e) {
							fail(fmt.Errorf("SVG source/session isolation failed"))
							return
						}
					}
					a.splitFileRight()
					stage = 28
				case 28:
					f := a.fileSpace()
					if len(f.columns) != 2 || !f.columns[0].active.SameBuffer(f.active) || f.columns[0].active == f.active {
						fail(fmt.Errorf("native split did not share the file buffer"))
						return
					}
					f.active.SetText(strings.Replace(smokeSVG, `width="64"`, `width="112"`, 1))
					first := f.columns[0].active
					a.followSVG(f, first, a.svgState(f, first))
					stage = 29
				case 29:
					f := a.fileSpace()
					first := f.columns[0].active
					s := a.svgState(f, first)
					if s.running || s.w != 112 {
						return
					}
					if first.Text() != f.active.Text() || !a.dirtyRoot(f.root) || !f.active.Undo() {
						fail(fmt.Errorf("split edit/undo lost shared state"))
						return
					}
					a.followSVG(f, first, s)
					stage = 30
				case 30:
					f := a.fileSpace()
					first := f.columns[0].active
					s := a.svgState(f, first)
					if s.running || s.w != 64 {
						return
					}
					if first.Dirty() || f.active.Dirty() || first.Text() != smokeSVG {
						fail(fmt.Errorf("split undo failed to restore saved contents"))
						return
					}
					stage = 31
					a.newShell()
				case 31:
					f := a.fileSpace()
					if len(f.terminals) != 1 || f.terminals[0].term == nil {
						fail(fmt.Errorf("standalone shell failed"))
						return
					}
					f.terminals[0].term.Send([]byte("echo MANA_NATIVE_SHELL_ONE\r"))
					a.newShell()
					stage = 32
				case 32:
					f := a.fileSpace()
					if len(f.terminals) != 2 || f.terminals[1].term == nil {
						fail(fmt.Errorf("second standalone shell failed"))
						return
					}
					f.terminals[1].term.Send([]byte("echo MANA_NATIVE_SHELL_TWO\r"))
					stage = 33
				case 33:
					f := a.fileSpace()
					first, second := f.terminals[0], f.terminals[1]
					if !strings.Contains(first.term.Text(), "MANA_NATIVE_SHELL_ONE") || !strings.Contains(second.term.Text(), "MANA_NATIVE_SHELL_TWO") {
						return
					}
					if strings.Contains(first.term.Text(), "MANA_NATIVE_SHELL_TWO") || a.sourceIndexAllowed(f) {
						fail(fmt.Errorf("shell isolation or running guard failed"))
						return
					}
					a.closeShell(second)
					if !first.running {
						fail(fmt.Errorf("closing shell stopped sibling"))
						return
					}
					a.closeShell(first)
					a.newShellTab()
					stage = 34
				case 34:
					f := a.fileSpace()
					firstShellTab = f.currentColumn().terminal
					if firstShellTab == nil || firstShellTab.term == nil {
						fail(fmt.Errorf("editor shell failed"))
						return
					}
					a.newShellTab()
					stage = 35
				case 35:
					f := a.fileSpace()
					col := f.currentColumn()
					closedShellTab = col.terminal
					if len(columnTerminals(col)) != 2 || closedShellTab == firstShellTab || closedShellTab.term == nil || !firstShellTab.running {
						fail(fmt.Errorf("editor terminal tabs replaced sibling"))
						return
					}
					a.closeShellTab(f, closedShellTab)
					if !firstShellTab.running || col.terminal != firstShellTab {
						fail(fmt.Errorf("editor terminal close stopped sibling"))
						return
					}
					a.reopenClosed()
					stage = 36
				case 36:
					f := a.fileSpace()
					col := f.currentColumn()
					if len(columnTerminals(col)) != 2 || col.terminal == closedShellTab || col.terminal == firstShellTab || col.terminal.term == nil || !firstShellTab.running {
						fail(fmt.Errorf("editor terminal reopen failed"))
						return
					}
					liveShellTabs = true
					a.closeShell(col.terminal)
					a.closeShell(firstShellTab)
					a.job("Preparing background project…", func() (func(), error) {
						data, err := a.store.Create(x.data.Project, "Background attention")
						if err != nil {
							return nil, err
						}
						command, err := a.demoVariantCommand(data.Dir, "notify-only")
						if err != nil {
							return nil, err
						}
						return func() {
							a.selected = nil
							a.addProject(data.Dir)
							f := a.fileSpace()
							shell := a.shellPlaceholder(f)
							if shell == nil {
								fail(fmt.Errorf("background terminal limit reached"))
								return
							}
							f.panelTerminal = shell
							a.terminalPanel(f).Hidden = false
							a.launch(shell, command)
						}, nil
					})
					stage = 37
				case 37:
					f := a.fileSpace()
					if len(f.terminals) != 1 || f.terminals[0].term == nil {
						fail(fmt.Errorf("background project shell failed"))
						return
					}
					backgroundShell = f.terminals[0]
					a.selected, a.project = x, x.data.Project
					stage = 38
				case 38:
					if backgroundShell.attention == 0 {
						return
					}
					root := backgroundShell.data.Dir
					if !a.settings.ProjectTabs || !backgroundShell.running || a.projectAttention(root) == 0 || a.fileRoot() == root {
						text := backgroundShell.term.Text()
						if len(text) > 2000 {
							text = text[len(text)-2000:]
						}
						fail(fmt.Errorf("background project rail did not retain bell: tabs=%v running=%v count=%d foreground=%v message=%q output=%q", a.settings.ProjectTabs, backgroundShell.running, a.projectAttention(root), a.fileRoot() == root, backgroundShell.message, text))
						return
					}
					// Earlier agent bells remain pending under explicit handling.
					// Traverse the real queue instead of assuming shell priority.
					pending, _ := a.attentionTargets()
					counts := map[*sessionView]int{}
					for _, target := range pending {
						counts[target.session] = target.session.attention
					}
					for attempt := 0; attempt < len(pending); attempt++ {
						a.nextAttention()
						if a.fileRoot() == root && a.currentTerminal() == backgroundShell {
							break
						}
					}
					for target, count := range counts {
						if target.attention < count {
							fail(fmt.Errorf("attention navigation acknowledged pending work"))
							return
						}
					}
					if a.fileRoot() != root || a.currentTerminal() != backgroundShell || a.projectAttention(root) == 0 {
						fail(fmt.Errorf("project rail attention did not select its terminal: pending=%d actual=%q wanted=%q", len(pending), a.fileRoot(), root))
						return
					}
					a.markTerminalHandled(backgroundShell)
					if a.projectAttention(root) != 0 {
						fail(fmt.Errorf("explicit handling did not clear the project reminder"))
						return
					}
					liveProjectAttention = true
					// Close the real background project while its process is live;
					// retained worktrees and the other sessions must survive.
					closedFiles := a.fileSpace()
					a.requestScopeClose(true)
					if a.scopeClose == nil || a.scopeRunning(a.scopeClose) != 1 {
						fail(fmt.Errorf("running project close skipped confirmation"))
						return
					}
					a.finishScopeClose(a.scopeClose, true)
					if !closedFiles.closed || a.files[root] != nil || backgroundShell.running || backgroundShell.term != nil || slices.Contains(a.projects, root) || !slices.Contains(a.settings.ClosedProjects, root) || x.monitor == nil || y.monitor == nil {
						fail(fmt.Errorf("project close crossed session/monitor ownership"))
						return
					}
					if _, err := os.Stat(root); err != nil {
						fail(fmt.Errorf("project close removed worktree: %w", err))
						return
					}
					liveProjectClose = true
					a.selectSession(x)
					f := a.fileSpace()
					a.job("Preparing native replacement…", func() (func(), error) {
						err := os.WriteFile(filepath.Join(f.root, "mana-native-replace.txt"), []byte("MANA_NATIVE_REPLACE_OLD\r\n"), 0600)
						return func() {
							a.openSearch()
							f.search.replacing = true
							f.search.options = search.Options{Query: "MANA_NATIVE_REPLACE_OLD", Include: "mana-native-replace.txt", MatchCase: true}
							f.search.with = "MANA_NATIVE_REPLACE_NEW"
							a.scheduleSearch(f)
						}, err
					})
					stage = 39
				case 39:
					f := a.fileSpace()
					if f.search.running || a.runningTerminalIn(f.root) {
						return
					}
					if f.search.result.Count != 1 {
						fail(fmt.Errorf("replacement fixture was not found: %s", f.search.err))
						return
					}
					a.askSearchReplace(f, f.search.result.Files, -1)
					if f.search.replacePrompt == nil {
						fail(fmt.Errorf("native replacement confirmation missing: %s", a.status))
						return
					}
					a.performSearchReplace(f, f.search.replacePrompt)
					stage = 40
				case 40:
					if !strings.Contains(x.diff, "MANA_NATIVE_REPLACE_NEW") {
						return
					}
					f := a.fileSpace()
					data, err := os.ReadFile(filepath.Join(f.root, "mana-native-replace.txt"))
					if err != nil || string(data) != "MANA_NATIVE_REPLACE_NEW\r\n" || f.search.replaceResult != "Replaced 1 occurrence in 1 file" {
						fail(fmt.Errorf("native replacement lost content/count/CRLF: %q %v %s", data, err, f.search.replaceResult))
						return
					}
					liveWorkspaceReplace = true
					root := filepath.Join(a.store.Root, "native-commit-worktree")
					bare := filepath.Join(a.store.Root, "native-commit-remote.git")
					a.job("Preparing native Commit & Push…", func() (func(), error) {
						if err := os.MkdirAll(root, 0700); err != nil {
							return nil, err
						}
						for _, args := range [][]string{{"init", "-b", "main"}, {"config", "user.name", "MANA smoke"}, {"config", "user.email", "smoke@mana.local"}, {"config", "commit.gpgsign", "false"}, {"config", "core.autocrlf", "false"}, {"config", "core.hooksPath", filepath.Join(root, "no-hooks")}, {"init", "--bare", bare}, {"remote", "add", "origin", bare}} {
							if _, err := workspace.Git(root, args...); err != nil {
								return nil, err
							}
						}
						if _, err := workspace.Git(bare, "config", "core.hooksPath", filepath.Join(bare, "hooks")); err != nil {
							return nil, err
						}
						if err := os.WriteFile(filepath.Join(root, "code.txt"), []byte("native commit push\n"), 0600); err != nil {
							return nil, err
						}
						if _, err := workspace.Git(root, "add", "code.txt"); err != nil {
							return nil, err
						}
						return func() { a.activateFolder(root, true); a.openSCM(); a.followSCM(a.fileSpace()) }, nil
					})
					stage = 41
				case 41:
					f := a.fileSpace()
					g := f.sourceControl()
					a.followSCM(f)
					if !g.running && g.err != "" {
						fail(fmt.Errorf("native commit repository read: %s", g.err))
						return
					}
					if g.running || g.repo == nil || g.status == nil {
						return
					}
					g.message = "native initial commit and push"
					if !a.runCommand("git.commitPush") {
						fail(fmt.Errorf("native commit/push command unavailable"))
						return
					}
					stage = 42
				case 42:
					f := a.fileSpace()
					g := f.sourceControl()
					if !strings.Contains(a.status, "Commit & Push complete") {
						fail(fmt.Errorf("native commit/push failed: %s", a.status))
						return
					}
					head, branch, err := g.repo.HeadAndBranch()
					if err != nil || head == "" || branch != "main" || g.message != "" || g.commitPush {
						fail(fmt.Errorf("native commit/push lost branch/draft: %s %s %v", head, branch, err))
						return
					}
					remote, err := workspace.Git(filepath.Join(a.store.Root, "native-commit-remote.git"), "rev-parse", "refs/heads/main")
					if err != nil || strings.TrimSpace(string(remote)) != head {
						fail(fmt.Errorf("native push sent wrong commit: %s %v", remote, err))
						return
					}
					liveCommitPush = true
					launchBefore, launchRoot = a.launchReceived, f.root
					stage = 43
					go func() {
						exe, err := os.Executable()
						if err == nil {
							ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							err = exec.CommandContext(ctx, exe, "--state", a.store.Root, "--repo", launchRoot).Run()
						}
						a.post(func() { launchDone, launchError = true, err })
					}()
				case 43:
					if !launchDone {
						return
					}
					if launchError != nil {
						fail(fmt.Errorf("second launch did not forward: %w", launchError))
						return
					}
					if a.launchReceived <= launchBefore || len(a.launchFolders) > 0 || a.project != launchRoot {
						return
					}
					launchDone = false
					stage = 44
					go func() {
						exe, err := os.Executable()
						if err == nil {
							ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
							defer cancel()
							err = exec.CommandContext(ctx, exe, "--state", a.store.Root, "--goto", filepath.Join(launchRoot, "code.txt")+":1:3").Run()
						}
						a.post(func() { launchDone, launchError = true, err })
					}()
				case 44:
					if !launchDone {
						return
					}
					if launchError != nil {
						fail(fmt.Errorf("file launch did not forward: %w", launchError))
						return
					}
					f := a.fileSpace()
					if a.launchReceived <= launchBefore+1 || len(a.launchFolders) > 0 || f.fileBatch != nil || f.active == nil || f.active.Path() != filepath.Join(launchRoot, "code.txt") {
						return
					}
					if f.active.Dirty() || f.active.Text() != "native commit push\n" || f.active.ViewState().Sel != ([2]int{2, 2}) {
						fail(fmt.Errorf("CLI file position or buffer differs"))
						return
					}
					liveLaunchFile = true
					a.openLooseFiles()
					looseShell = a.createShell()
					if looseShell == nil {
						fail(fmt.Errorf("no-folder shell unavailable"))
						return
					}
					stage = 45
				case 45:
					if looseShell.term == nil || !looseShell.running {
						fail(fmt.Errorf("no-folder shell did not start"))
						return
					}
					looseShell.term.Send([]byte("pwd\r"))
					stage = 46
				case 46:
					home, err := os.UserHomeDir()
					if err != nil || looseShell.terminalDirectory() != home {
						fail(fmt.Errorf("no-folder shell cwd differs: %v", err))
						return
					}
					if !strings.Contains(looseShell.term.Text(), home) {
						return
					}
					f := a.fileSpace()
					if !f.loose || a.project != "" || f.tree.Root != "" || f.tree.Loaded("") || f.gitMetadata != nil || f.indexing {
						fail(fmt.Errorf("no-folder shell created a project or scanner"))
						return
					}
					a.showProject(launchRoot)
					stage = 47
				case 47:
					a.eachTerminal(func(s *sessionView) { s.attention = 0 })
					a.alert(looseShell, "Smoke no-folder attention")
					a.nextAttention()
					if a.project != "" || a.fileRoot() != a.looseID() || a.currentTerminal() != looseShell || looseShell.attention != 1 {
						fail(fmt.Errorf("no-folder attention changed ownership"))
						return
					}
					a.markTerminalHandled(looseShell)
					if looseShell.attention != 0 {
						fail(fmt.Errorf("explicit handling did not clear the loose reminder"))
						return
					}
					a.closeShell(looseShell)
					if a.knownTerminal(looseShell) || !slices.Contains(a.projects, launchRoot) {
						fail(fmt.Errorf("closing no-folder shell changed project"))
						return
					}
					liveLooseTerminal = true
					// An offline remote container still owns explicitly opened
					// local files. Never connect this synthetic smoke host.
					a.project, a.selected = mremote.Path("mana-smoke-offline", "/workspace"), nil
					a.openFileBatch(a.fileSpace(), []string{filepath.Join(launchRoot, "code.txt")}, nil, 0, 0)
					stage = 48
				case 48:
					f := a.fileSpace()
					if f.fileBatch != nil || len(f.docs) == 0 {
						return
					}
					d := f.docs[0]
					if !mremote.Is(f.root) || d.Root != launchRoot || d.Path() != filepath.Join(launchRoot, "code.txt") || f.copyProgress != nil {
						fail(fmt.Errorf("mixed local open used remote IO or upload"))
						return
					}
					d.SetText("native mixed local saved\n")
					a.saveFile(f, d)
					stage = 49
				case 49:
					f := a.fileSpace()
					d := f.docs[0]
					if d.Saving {
						return
					}
					data, err := os.ReadFile(filepath.Join(launchRoot, "code.txt"))
					if err != nil || string(data) != "native mixed local saved\n" || d.Dirty() {
						fail(fmt.Errorf("offline remote container failed local save: %v", err))
						return
					}
					liveMixedLocal = true
					stage = 50
					complete()
				case 50:
					complete()
				}
			})
		}
	}()
}
func quoteCommand(args []string) string {
	out := make([]string, len(args))
	for i, arg := range args {
		if runtime.GOOS == "windows" {
			out[i] = "'" + strings.ReplaceAll(arg, "'", "''") + "'"
		} else {
			out[i] = "'" + strings.ReplaceAll(arg, "'", "'\"'\"'") + "'"
		}
	}
	command := strings.Join(out, " ")
	if runtime.GOOS == "windows" {
		command = "& " + command
	}
	return command
}
