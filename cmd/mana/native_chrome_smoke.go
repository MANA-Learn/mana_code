// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

type nativeChromeProof struct {
	buttons            []string
	languages          []string
	menuBar, menuPopup bool
	controls           bool
	popupLabels        [][]string
}

func (p nativeChromeProof) menuReachable() bool { return p.menuBar || p.menuPopup }
