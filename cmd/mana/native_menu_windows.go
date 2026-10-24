// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"fmt"
	"slices"
	"strings"
	"syscall"
	"time"
	"unsafe"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/nativetest"
	"github.com/egoist/mygo/ui"
	"mana/internal/localization"
)

// Read the real Win32 bar, rather than treating a Go menu model as evidence
// that the native window received it. Used only by the isolated native smoke.
func nativeSystemMenuInstalled(win *mygo.Window) bool {
	return nativeSystemMenuLabels(win, []string{"File", "Edit", "Selection", "View", "Go", "Git"})
}

func nativeSystemMenuLabels(win *mygo.Window, expected []string) bool {
	if win == nil {
		return false
	}
	user32 := syscall.NewLazyDLL("user32.dll")
	getMenu := user32.NewProc("GetMenu")
	getCount := user32.NewProc("GetMenuItemCount")
	getString := user32.NewProc("GetMenuStringW")
	bar, _, _ := getMenu.Call(win.NativeHandle())
	if bar == 0 {
		return false
	}
	count, _, _ := getCount.Call(bar)
	if count == ^uintptr(0) || count > 32 {
		return false
	}
	found := map[string]bool{}
	for i := uintptr(0); i < count; i++ {
		var label [128]uint16
		n, _, _ := getString.Call(bar, i, uintptr(unsafe.Pointer(&label[0])), uintptr(len(label)), 0x400)
		if n > 0 && n < uintptr(len(label)) {
			found[strings.ReplaceAll(syscall.UTF16ToString(label[:]), "&", "")] = true
		}
	}
	for _, label := range expected {
		if !found[label] {
			return false
		}
	}
	return true
}

// Probe the same native SC_KEYMENU path as Alt/F10, reading actual OS popup
// labels through the pinned runtime's e2e hooks. This never accepts a Go menu
// model as proof of an installed native menu. Run only in isolated smoke mode.
func (a *application) smokeNativeChromeOne(done func(nativeChromeProof, error)) {
	expected := []string{"File", "Edit", "Selection", "View", "Go", "Git"}
	for i, label := range expected {
		expected[i] = localization.Label(a.menuLocale(), label)
	}
	win := a.win
	go func() {
		var proof nativeChromeProof
		mygo.RunOnMain(func() {
			if win == nil || a.windowUnavailable() || a.win != win {
				return
			}
			proof.buttons = nativetest.CaptionButtons(win.NativeHandle())
			proof.menuBar = nativeSystemMenuLabels(win, expected)
		})
		if !slices.Equal(proof.buttons, []string{"minimize", "maximize", "close"}) {
			done(proof, fmt.Errorf("native caption buttons missing: %v", proof.buttons))
			return
		}
		if err := smokeNativeCaptionActions(); err != nil {
			done(proof, err)
			return
		}
		proof.controls = true
		if proof.menuBar {
			done(proof, nil)
			return
		}
		type menuObservation struct {
			found  bool
			labels [][]string
		}
		observed := make(chan menuObservation, 1)
		go func() {
			time.Sleep(300 * time.Millisecond)
			mygo.RunOnMain(func() {
				found := false
				popups := nativetest.Popups()
				for _, labels := range popups {
					groups := map[string]bool{}
					for _, label := range labels {
						groups[strings.ReplaceAll(strings.Split(label, "\t")[0], "&", "")] = true
					}
					all := true
					for _, label := range expected {
						all = all && groups[label]
					}
					found = found || all
				}
				observed <- menuObservation{found, popups}
				nativetest.EndMenu()
			})
		}()
		entered := false
		mygo.RunOnMain(func() {
			if win != nil && !a.windowUnavailable() && a.win == win {
				entered = nativetest.EnterMenu(win.NativeHandle())
			}
		})
		select {
		case observation := <-observed:
			proof.menuPopup = observation.found
			proof.popupLabels = observation.labels
			if !entered || !proof.menuPopup {
				done(proof, fmt.Errorf("native Alt/F10 menu did not expose the six groups (entered=%v, labels=%q)", entered, observation.labels))
				return
			}
			done(proof, nil)
		case <-time.After(5 * time.Second):
			done(proof, fmt.Errorf("native menu probe timed out"))
		}
	}()
}

// Reuse the pinned runtime's caption-button e2e actions on a disposable native
// window. Its close handler records/prevents the request; no project or dirty
// document is closed to test a button. Called from the smoke worker only.
func smokeNativeCaptionActions() error {
	var win *mygo.Window
	var off func()
	closeAsked := false // Read and written only on the native main thread.
	mygo.RunOnMain(func() {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title: "MANA isolated caption check", Width: 480, Height: 320,
			TitleBarStyle: mygo.TitleBarHidden,
			Content:       ui.View(func(c *ui.Context) { ui.Text(c, "Native caption check") }),
		})
		off = win.OnClose(func(e *mygo.CloseEvent) { closeAsked = true; e.PreventDefault() })
		win.Show()
	})
	if win == nil {
		return fmt.Errorf("native caption check window was not created")
	}
	defer mygo.RunOnMain(func() { off(); win.Close() })
	await := func(label string, check func() bool) error {
		for deadline := time.Now().Add(3 * time.Second); time.Now().Before(deadline); time.Sleep(25 * time.Millisecond) {
			ok := false
			mygo.RunOnMain(func() { ok = check() })
			if ok {
				return nil
			}
		}
		return fmt.Errorf("native caption action did not %s", label)
	}
	press := func(name string) error {
		ok := false
		mygo.RunOnMain(func() { ok = nativetest.PressCaptionButton(win.NativeHandle(), name) })
		if !ok {
			return fmt.Errorf("native caption %s button missing", name)
		}
		return nil
	}
	if err := await("show controls", func() bool { return len(nativetest.CaptionButtons(win.NativeHandle())) == 3 }); err != nil {
		return err
	}
	if err := press("maximize"); err != nil {
		return err
	}
	if err := await("maximize", win.IsMaximized); err != nil {
		return err
	}
	if err := press("maximize"); err != nil {
		return err
	}
	if err := await("restore", func() bool { return !win.IsMaximized() }); err != nil {
		return err
	}
	if err := press("minimize"); err != nil {
		return err
	}
	if err := await("minimize", win.IsMinimized); err != nil {
		return err
	}
	mygo.RunOnMain(win.Restore)
	if err := await("restore after minimize", func() bool { return !win.IsMinimized() && !win.IsMaximized() }); err != nil {
		return err
	}
	if err := press("close"); err != nil {
		return err
	}
	return await("request guarded close", func() bool { return closeAsked })
}

// Each locale is observed through the actual OS menu. Only the isolated smoke
// settings are changed; the original preference is restored before continuing.
func (a *application) smokeNativeChrome(done func(nativeChromeProof, error)) {
	original := a.settings.Language
	go func() {
		var proof nativeChromeProof
		var checked []string
		var failure error
		defer func() {
			mygo.RunOnMain(func() {
				a.settings.Language = original
				a.applyMenuLanguage()
				if a.nativeFrame != nil {
					a.nativeFrame.syncNativeMenu(a)
				}
			})
			proof.languages = checked
			done(proof, failure)
		}()
		for _, choice := range localization.Choices() {
			type result struct {
				proof nativeChromeProof
				err   error
			}
			observed := make(chan result, 1)
			mygo.RunOnMain(func() {
				a.settings.Language = choice.Tag
				a.applyMenuLanguage()
				if a.nativeFrame != nil {
					a.nativeFrame.syncNativeMenu(a)
				}
			})
			// Let native menu updates queued by the SDK reach the OS before probing.
			time.Sleep(100 * time.Millisecond)
			mygo.RunOnMain(func() { a.smokeNativeChromeOne(func(p nativeChromeProof, e error) { observed <- result{p, e} }) })
			select {
			case r := <-observed:
				proof = r.proof
				if r.err != nil {
					failure = fmt.Errorf("menu language %s: %w", choice.Tag, r.err)
					return
				}
				checked = append(checked, choice.Tag)
			case <-time.After(15 * time.Second):
				failure = fmt.Errorf("menu language %s timed out", choice.Tag)
				return
			}
		}
	}()
}
