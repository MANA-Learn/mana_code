//go:build !windows

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import "github.com/egoist/mygo"

// Native Win32-bar proof is not claimed by a cross-build on another platform.
func nativeSystemMenuInstalled(*mygo.Window) bool { return false }

func (a *application) smokeNativeChrome(done func(nativeChromeProof, error)) {
	done(nativeChromeProof{}, nil)
}
