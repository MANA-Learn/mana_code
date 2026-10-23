// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff keymap.go revealActive
// and platform.go revealActiveLabel; MANA reuses its active mixed-tab path.
package main

import (
	"runtime"

	"github.com/egoist/mygo"
	"mana/internal/mayoi/remote"
)

func revealActiveLabel() string {
	switch runtime.GOOS {
	case "linux":
		return "Open Containing Folder of Active File"
	case "darwin":
		return "Reveal Active File in Finder"
	default:
		return "Reveal Active File in Explorer"
	}
}

func (a *application) revealActiveAllowed() bool {
	_, path := a.activeTabPath()
	return !a.busy && path != "" && !remote.Is(path)
}

func (a *application) revealActiveFile() {
	if !a.revealActiveAllowed() {
		return
	}
	_, path := a.activeTabPath()
	if a.revealFile != nil {
		a.revealFile(path)
		return
	}
	mygo.Shell.ShowItemInFolder(path)
}
