package main

import (
	"encoding/json"
	"fmt"
	"mana/internal/agent"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync/atomic"
	"time"
)

// smoke drives the same saved-profile launch path as the Launch agent button.
// An optional installed CLI is probed only with --version, never a paid request.
func (a *application) smoke(report string) {
	a.demo()
	go func() {
		ticker := time.NewTicker(200 * time.Millisecond)
		defer ticker.Stop()
		deadline := time.Now().Add(70 * time.Second)
		stage := 0
		var finished atomic.Bool
		var liveA, liveB bool
		var beforeA, beforeB, probe string
		finish := func(result map[string]any) {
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
			finish(map[string]any{"passed": false, "error": e.Error(), "stage": stage, "status": a.status})
		}
		success := func() {
			finish(map[string]any{"passed": true, "native_window": true, "ghostty_terminals": 2, "real_bell_and_notify": true, "saved_profile_launch": true, "session_cwd": true, "auto_refresh_while_running": liveA && liveB, "background_auto_refresh": true, "rollback_auto_refresh": true, "undo_auto_refresh": true, "source_preserved": true, "installed_cli_probe": probe})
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
						id := fmt.Sprintf("smoke-agent-%s", s.data.ID)
						next.Profiles = append(next.Profiles, agent.Profile{ID: id, Name: fmt.Sprintf("Smoke agent %d", i), Command: quoteCommand(cmd)})
						_ = next.Bind(s.data.ID, s.data.Project, id)
						s.agentID = id
					}
					stage = 1
					a.job("Smoke: saving profiles…", func() (func(), error) {
						e := next.Save(a.store.Root)
						return func() { a.agents = next; a.selected = x; a.project = x.data.Project; a.launchAgent(x) }, e
					})
				case 1:
					a.launchAgent(y)
					stage = 2
				case 2:
					if x.running && strings.Contains(x.diff, "Hello from agent A") {
						liveA = true
					}
					if y.running && strings.Contains(y.diff, "Hello from agent B") {
						liveB = true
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
						a.agents = next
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
