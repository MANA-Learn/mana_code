//go:build mana_resource_profile && windows

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/nativetest"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
)

// Adapts the pinned MyGo e2e TestVibrancyWindowControls recovery sequence.
func init() { resourceRecoveryHook = runWindowsResourceRecovery }

func runWindowsResourceRecovery(c resourceRecoveryContext) error {
	var suspended, resumed atomic.Int64
	var offSuspend, offResume func()
	var windows []*mygo.Window
	var doc *editor.Document
	var original, draft string
	var terminalGeneration int
	if err := c.Call(func() error {
		offSuspend = mygo.Power.OnSuspend(func() { suspended.Add(1) })
		offResume = mygo.Power.OnResume(func() { resumed.Add(1) })
		f := c.App.files[c.Active.data.Dir]
		if f == nil || f.active == nil {
			return fmt.Errorf("missing recovery editor")
		}
		doc = f.active
		original = doc.Text()
		draft = original + "\n// PRIVATE-RECOVERY-DRAFT\n"
		doc.SetText(draft)
		terminalGeneration = c.Terminal.generation
		for i := 0; i < 2; i++ {
			w := mygo.NewWindow(mygo.WindowOptions{Title: fmt.Sprintf("MANA isolated GPU recovery %d", i), Width: 480, Height: 320, TitleBarStyle: mygo.TitleBarHidden, Vibrancy: mygo.VibrancyMica, Transparent: true, Content: ui.View(func(ctx *ui.Context) { ui.Text(ctx, "MANA-GPU-RECOVERY").FontSize(22) })})
			w.ShowInactive()
			windows = append(windows, w)
		}
		return nil
	}); err != nil {
		return err
	}
	cleaned := false
	cleanup := func() error {
		if cleaned {
			return nil
		}
		cleaned = true
		return c.Call(func() error {
			if offSuspend != nil {
				offSuspend()
			}
			if offResume != nil {
				offResume()
			}
			for _, w := range windows {
				w.Close()
			}
			if doc != nil && !doc.ViewClosed() {
				if doc.Text() != draft || !doc.Undo() || doc.Text() != original || doc.Dirty() {
					return fmt.Errorf("recovery diagnostic could not undo its draft")
				}
			}
			return nil
		})
	}
	defer func() { _ = cleanup() }()
	await := func(label string, check func() (bool, error)) error {
		for end := time.Now().Add(20 * time.Second); time.Now().Before(end); time.Sleep(100 * time.Millisecond) {
			var ready bool
			if err := c.Call(func() error { var err error; ready, err = check(); return err }); err != nil {
				return err
			}
			if ready {
				return nil
			}
		}
		return fmt.Errorf("recovery timeout: %s", label)
	}
	composed := func() (bool, error) {
		for _, w := range windows {
			native, ok := nativetest.Composition(w.NativeHandle())
			if !native {
				return false, fmt.Errorf("native DirectComposition unavailable")
			}
			if !ok {
				return false, nil
			}
		}
		return true, nil
	}
	if err := await("initial composition", composed); err != nil {
		return err
	}
	if err := await("power subscription", func() (bool, error) { return nativetest.PowerWatching(), nil }); err != nil {
		return err
	}
	for i := 0; i < c.Cycles; i++ {
		if err := c.Call(func() error {
			if !nativetest.PowerBroadcast(false) {
				return fmt.Errorf("power messages not enabled")
			}
			return nil
		}); err != nil {
			return err
		}
		if err := await("suspend message", func() (bool, error) { return suspended.Load() == int64(i+1), nil }); err != nil {
			return err
		}
		var replaced func() bool
		if err := c.Call(func() error {
			var ok bool
			replaced, ok = nativetest.BeginCompositionLoss(i%2 != 0)
			if !ok {
				return fmt.Errorf("device recovery hook unavailable")
			}
			return nil
		}); err != nil {
			return err
		}
		if err := await("composition restoration", func() (bool, error) {
			if !replaced() {
				return false, nil
			}
			return composed()
		}); err != nil {
			return err
		}
		if err := c.Call(func() error {
			for j, w := range windows {
				w.SetSize(420+((i+j)%3)*100, 300+((i+j)%2)*100)
			}
			if !nativetest.PowerBroadcast(true) {
				return fmt.Errorf("resume message not queued")
			}
			return nil
		}); err != nil {
			return err
		}
		if err := await("resume message", func() (bool, error) { return resumed.Load() == int64(i+1), nil }); err != nil {
			return err
		}
		if err := c.Call(func() error {
			if doc.ViewClosed() || doc.Text() != draft || !doc.Dirty() {
				return fmt.Errorf("recovery changed unsaved draft")
			}
			if !c.Terminal.running || c.Terminal.term == nil || c.Terminal.generation != terminalGeneration || !strings.Contains(c.Terminal.term.Text(), "MANA-OUTPUT") {
				return fmt.Errorf("recovery lost live terminal")
			}
			if c.Active.monitor == nil || c.Peer.monitor == nil {
				return fmt.Errorf("recovery lost session monitor")
			}
			return nil
		}); err != nil {
			return err
		}
	}
	// An actual external file write after resume must still reach automatic diff.
	path := filepath.Join(c.Active.data.Dir, "recovery-event.txt")
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		return fmt.Errorf("recovery event file must be absent")
	}
	if err := os.WriteFile(path, []byte("MANA-RESUME-DIFF\n"), 0600); err != nil {
		return err
	}
	defer os.Remove(path)
	if err := await("automatic diff after resume", func() (bool, error) { return strings.Contains(c.Active.diff, "MANA-RESUME-DIFF"), nil }); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil {
		return err
	}
	if err := await("automatic diff after cleanup", func() (bool, error) { return !strings.Contains(c.Active.diff, "MANA-RESUME-DIFF"), nil }); err != nil {
		return err
	}
	if err := cleanup(); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(map[string]any{"passed": true, "cycles": c.Cycles, "suspendMessages": suspended.Load(), "resumeMessages": resumed.Load(), "realSystemSleep": false, "deviceScope": "owned DirectComposition test windows; no global driver reset", "unsavedDraftPreserved": true, "liveTerminalPreserved": true, "automaticDiffAfterResume": true}, "", "  ")
	return os.WriteFile(filepath.Join(c.Directory, "recovery.json"), b, 0600)
}
