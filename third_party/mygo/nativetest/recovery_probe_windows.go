//go:build mana_resource_profile && windows && (amd64 || arm64)

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package nativetest

import "github.com/egoist/mygo/internal/windows"

func PowerWatching() bool { return windows.TestPowerWatching() }
func BeginCompositionLoss(removed bool) (func() bool, bool) {
	return windows.TestBeginCompositionLoss(removed)
}

// Main thread, local diagnostic build only. Reuses pinned native e2e hooks.
func Composition(hwnd uintptr) (bool, bool) { return windows.TestComposed(hwnd) }
func LoseComposition(removed bool) bool     { return windows.TestLoseComposition(removed) }
func PowerBroadcast(resume bool) bool       { return windows.TestPowerBroadcast(resume) }
