//go:build mana_resource_profile

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
)

type resourceScenarioConfig struct {
	Active, Peer                                      string
	WarmSeconds, OutputSeconds, SettleSeconds, Cycles int
	RecoveryCycles                                    int
}

type resourceRecoveryContext struct {
	App                    *application
	Terminal, Active, Peer *sessionView
	Directory              string
	Cycles                 int
	Call                   func(func() error) error
}

var resourceRecoveryHook func(resourceRecoveryContext) error

func init() {
	dir := os.Getenv("MANA_RESOURCE_SCENARIO_DIR")
	_ = os.Unsetenv("MANA_RESOURCE_SCENARIO_DIR")
	if dir == "" {
		return
	}
	resourceScenarioHook = func(a *application) {
		go func() {
			err := a.runResourceScenario(dir)
			result := map[string]any{"passed": err == nil, "no_forced_gc": true}
			if err != nil {
				result["error"] = err.Error()
			}
			b, _ := json.MarshalIndent(result, "", "  ")
			_ = os.WriteFile(filepath.Join(dir, "result.json"), b, 0600)
		}()
	}
}

func (a *application) runResourceScenario(dir string) error {
	if !filepath.IsAbs(dir) || resourceProfileDirectory == "" {
		return fmt.Errorf("absolute scenario directory and Go profiling required")
	}
	var c resourceScenarioConfig
	b, err := os.ReadFile(filepath.Join(dir, "config.json"))
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return err
	}
	if c.RecoveryCycles < 0 || c.RecoveryCycles > 30 {
		return fmt.Errorf("invalid recovery cycle count")
	}
	if !filepath.IsAbs(c.Active) || !filepath.IsAbs(c.Peer) || c.Active == c.Peer || c.WarmSeconds < 30 || c.OutputSeconds < 60 || c.OutputSeconds > 7200 || c.SettleSeconds < 30 || c.Cycles < 1 || c.Cycles > 200 {
		return fmt.Errorf("invalid resource scenario limits")
	}
	// All application state is accessed on its window thread; waits and profile
	// collection stay off it. The external harness owns process timeout/cleanup.
	call := func(f func() error) error {
		done := make(chan error, 1)
		a.post(func() { done <- f() })
		select {
		case err := <-done:
			return err
		case <-time.After(15 * time.Second):
			return fmt.Errorf("resource UI callback timeout")
		}
	}
	wait := func(budget time.Duration, f func() (bool, error)) error {
		end := time.Now().Add(budget)
		for time.Now().Before(end) {
			var ready bool
			if err := call(func() error { var e error; ready, e = f(); return e }); err != nil {
				return err
			}
			if ready {
				return nil
			}
			time.Sleep(200 * time.Millisecond)
		}
		return fmt.Errorf("resource condition timeout")
	}
	deadline := time.Now().Add(time.Minute)
	for {
		if _, err := os.Stat(filepath.Join(dir, "start.request")); err == nil {
			break
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("scenario start request timeout")
		}
		time.Sleep(100 * time.Millisecond)
	}
	start := time.Now()
	phase := func(name string) error {
		b, _ := json.Marshal(map[string]any{"phase": name, "elapsedSeconds": time.Since(start).Seconds(), "utc": time.Now().UTC()})
		f, err := os.OpenFile(filepath.Join(dir, "phases.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
		if err != nil {
			return err
		}
		_, err = f.Write(append(b, '\n'))
		closeErr := f.Close()
		if err != nil {
			return err
		}
		if closeErr != nil {
			return closeErr
		}
		return os.WriteFile(filepath.Join(dir, "phase.json"), b, 0600)
	}
	snapshot := func(name string) error {
		if err := os.WriteFile(filepath.Join(resourceProfileDirectory, "snapshot.request"), []byte(name), 0600); err != nil {
			return err
		}
		until := time.Now().Add(25 * time.Second)
		for time.Now().Before(until) {
			if _, err := os.Stat(filepath.Join(resourceProfileDirectory, name+".ready")); err == nil {
				return nil
			}
			time.Sleep(100 * time.Millisecond)
		}
		return fmt.Errorf("snapshot %s timeout", name)
	}
	var active, peer *sessionView
	if err := call(func() error {
		for _, s := range a.sessions {
			if s.data.Dir == c.Active {
				active = s
			}
			if s.data.Dir == c.Peer {
				peer = s
			}
		}
		if active == nil || peer == nil || active.data.Name != "Active resource fixture" || peer.data.Name != "Untouched peer" {
			return fmt.Errorf("expected isolated fixture sessions")
		}
		a.selectSession(peer)
		a.refreshSession(peer)
		a.selectSession(active)
		a.showFiles = true
		return nil
	}); err != nil {
		return err
	}
	if err := phase("warm"); err != nil {
		return err
	}
	time.Sleep(time.Duration(c.WarmSeconds) * time.Second)
	if err := snapshot("warm-end"); err != nil {
		return err
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	launch := func(seconds int) (*sessionView, error) {
		var s *sessionView
		if err := call(func() error {
			if a.busy {
				return fmt.Errorf("unexpected busy owner")
			}
			f := a.fileSpace()
			if f == nil || f.root != c.Active {
				return fmt.Errorf("wrong active workspace")
			}
			s = a.shellPlaceholder(f)
			if s == nil {
				return fmt.Errorf("no shell placeholder")
			}
			f.panelTerminal = s
			a.keyTerm = s
			a.terminalPanel(f).Hidden = false
			a.launchWithResult(s, []string{filepath.Join(filepath.Dir(exe), "resource-output.exe"), strconv.Itoa(seconds)}, nil)
			return nil
		}); err != nil {
			return nil, err
		}
		err := wait(20*time.Second, func() (bool, error) { return s.term != nil && strings.Contains(s.term.Text(), "MANA-OUTPUT"), nil })
		if err != nil {
			_ = call(func() error {
				detail := map[string]any{"running": s.running, "message": s.message, "busy": a.busy}
				if s.term != nil {
					detail["text"] = s.term.Text()
				}
				b, _ := json.MarshalIndent(detail, "", "  ")
				return os.WriteFile(filepath.Join(dir, "launch-failure.json"), b, 0600)
			})
		}
		return s, err
	}
	closed := func(t *terminal.Terminal) error {
		select {
		case <-t.Done():
			return nil
		case <-time.After(8 * time.Second):
			return fmt.Errorf("terminal child did not exit")
		}
	}
	if err := phase("output"); err != nil {
		return err
	}
	s, err := launch(c.OutputSeconds)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(dir, "output-active.ready"), []byte("owned terminal output started\n"), 0600); err != nil {
		return err
	}
	if c.RecoveryCycles > 0 {
		if resourceRecoveryHook == nil {
			return fmt.Errorf("native recovery diagnostic unavailable on this target")
		}
		if err := resourceRecoveryHook(resourceRecoveryContext{a, s, active, peer, dir, c.RecoveryCycles, call}); err != nil {
			return err
		}
	}
	var term *terminal.Terminal
	if err := call(func() error { term = s.term; return nil }); err != nil {
		return err
	}
	if err := wait(time.Duration(c.OutputSeconds+30)*time.Second, func() (bool, error) {
		if s.running {
			return false, nil
		}
		if s.message != "Process exited (0)" || !strings.Contains(term.Text(), "MANA-OUTPUT-END") {
			return false, fmt.Errorf("continuous child failed: %s", s.message)
		}
		return true, nil
	}); err != nil {
		return err
	}
	if err := call(func() error {
		text := term.Text()
		at := strings.LastIndex(text, "MANA-OUTPUT-END lines=")
		if at < 0 {
			return fmt.Errorf("missing output count")
		}
		fields := strings.Fields(text[at+len("MANA-OUTPUT-END lines="):])
		if len(fields) == 0 {
			return fmt.Errorf("missing output count value")
		}
		lines, err := strconv.Atoi(fields[0])
		if err != nil || lines < 1000 {
			return fmt.Errorf("insufficient continuous output")
		}
		if len(text) > 5<<20 || strings.Contains(text, "MANA-OUTPUT 00000000 ") {
			return fmt.Errorf("scrollback failed to bound old output")
		}
		b, _ := json.MarshalIndent(map[string]any{"lines": lines, "textBytesAtExit": len(text), "oldestLineEvicted": true, "exitCode": 0, "inheritedDiagnosticOptIn": false}, "", "  ")
		return os.WriteFile(filepath.Join(dir, "output.json"), b, 0600)
	}); err != nil {
		return err
	}
	if err := snapshot("output-end"); err != nil {
		return err
	}
	if err := call(func() error { a.closeShell(s); return nil }); err != nil {
		return err
	}
	if err := closed(term); err != nil {
		return err
	}
	s = nil
	term = nil
	if err := phase("output-idle"); err != nil {
		return err
	}
	time.Sleep(time.Duration(c.SettleSeconds) * time.Second)
	if err := snapshot("output-idle-end"); err != nil {
		return err
	}
	if err := phase("cycles"); err != nil {
		return err
	}
	for i := 0; i < c.Cycles; i++ {
		if err := call(func() error {
			a.selectSession(active)
			a.showFiles = true
			f := a.fileSpace()
			a.openFile(f, filepath.Join(c.Active, "file0.go"))
			return nil
		}); err != nil {
			return err
		}
		if err := wait(15*time.Second, func() (bool, error) {
			f := a.files[c.Active]
			return f != nil && f.active != nil && active.monitor != nil && !a.busy, nil
		}); err != nil {
			return err
		}
		s, err := launch(30)
		if err != nil {
			return err
		}
		var term *terminal.Terminal
		if err := call(func() error {
			term = s.term
			f := a.files[c.Active]
			if len(f.terminals) != 1 || len(a.scopeDirty(&scopeClose{project: active.data.Project, dir: c.Active})) != 0 {
				return fmt.Errorf("unexpected terminal count or dirty fixture")
			}
			a.requestScopeClose(false)
			p := a.scopeClose
			if p == nil {
				return fmt.Errorf("running close did not guard")
			}
			a.finishScopeClose(p, true)
			if !f.closed || a.files[c.Active] != nil || active.monitor != nil || !a.workspaceClosed(active.data.Project, c.Active) || peer.monitor == nil {
				return fmt.Errorf("session close retained resources or closed peer")
			}
			return nil
		}); err != nil {
			return err
		}
		if err := closed(term); err != nil {
			return err
		}
		if err := call(func() error {
			if a.runningTerminalIn(c.Active) {
				return fmt.Errorf("closed child kept rollback guard")
			}
			return nil
		}); err != nil {
			return err
		}
		b, _ := json.Marshal(map[string]any{"completed": i + 1, "elapsedSeconds": time.Since(start).Seconds()})
		if err := os.WriteFile(filepath.Join(dir, "cycles.json"), b, 0600); err != nil {
			return err
		}
	}
	if err := snapshot("cycles-end"); err != nil {
		return err
	}
	if err := phase("final-idle"); err != nil {
		return err
	}
	time.Sleep(time.Duration(c.SettleSeconds) * time.Second)
	if err := snapshot("final-idle-end"); err != nil {
		return err
	}
	if err := call(func() error {
		a.selectSession(active)
		a.showFiles = true
		a.openFile(a.fileSpace(), filepath.Join(c.Active, "file0.go"))
		return nil
	}); err != nil {
		return err
	}
	if err := wait(15*time.Second, func() (bool, error) {
		f := a.files[c.Active]
		return f != nil && f.active != nil && active.monitor != nil && peer.monitor != nil, nil
	}); err != nil {
		return err
	}
	return phase("complete")
}
