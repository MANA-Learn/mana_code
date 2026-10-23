// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"context"
	"errors"
	"testing"

	"github.com/egoist/mygo"
)

func TestNativeUpdaterDisabledBuildDoesNotOfferOrCheckUpdates(t *testing.T) {
	if mygo.Updater.Enabled() {
		t.Fatal("development test build unexpectedly enables updates")
	}
	if _, err := mygo.Updater.Check(context.Background()); !errors.Is(err, mygo.ErrUpdatesDisabled) {
		t.Fatal("unconfigured build did not reject update check locally", err)
	}
	for _, platform := range []string{"darwin", "windows", "linux"} {
		app, help := nativeUpdateMenus(platform, false, func() *mygo.MenuItem {
			t.Fatal("disabled updater constructed an action")
			return nil
		})
		if app.Role != mygo.RoleAppMenu || len(app.Submenu) != 0 || len(help) != 0 {
			t.Fatal("disabled updater altered ordinary OS menu", platform)
		}
	}
}

func TestNativeUpdaterMenuPreservesPlatformActions(t *testing.T) {
	for _, platform := range []string{"darwin", "windows", "linux"} {
		t.Run(platform, func(t *testing.T) {
			calls := 0
			action := &mygo.MenuItem{Label: "Check for Updates…", Click: func(*mygo.MenuItem, *mygo.Window) {}}
			app, help := nativeUpdateMenus(platform, true, func() *mygo.MenuItem { calls++; return action })
			if calls != 1 {
				t.Fatal("update action must be constructed exactly once", calls)
			}
			if platform != "darwin" {
				if app.Role != mygo.RoleAppMenu || len(help) != 1 || help[0] != action {
					t.Fatal("update action missing from non-Mac Help menu")
				}
				return
			}
			if len(help) != 0 || len(app.Submenu) < 3 || app.Submenu[0].Role != mygo.RoleAbout || app.Submenu[1] != action {
				t.Fatal("Mac update action must follow About")
			}
			for _, role := range []mygo.MenuRole{mygo.RoleServices, mygo.RoleHide, mygo.RoleHideOthers, mygo.RoleUnhide, mygo.RoleQuit} {
				found := false
				for _, item := range app.Submenu {
					found = found || item.Role == role
				}
				if !found {
					t.Fatal("Mac standard action lost", role)
				}
			}
		})
	}
}
