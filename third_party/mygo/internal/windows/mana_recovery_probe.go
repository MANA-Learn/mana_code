//go:build mana_resource_profile && windows && (amd64 || arm64)

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package windows

func TestPowerWatching() bool { return theBackend != nil && theBackend.watchingPower }

// Retain the old Go object until observation; allocator reuse cannot make
// an unchanged composition appear recovered. No GPU references are retained.
func TestBeginCompositionLoss(removed bool) (func() bool, bool) {
	old := theBackend.comp
	if old == nil || !TestLoseComposition(removed) {
		return nil, false
	}
	return func() bool { return theBackend.comp != nil && theBackend.comp != old }, true
}

// TestPowerBroadcast queues only an owned backend's native application message.
// It never suspends the OS, broadcasts globally, or modifies power policy.
func TestPowerBroadcast(resume bool) bool {
	if theBackend == nil || !theBackend.watchingPower {
		return false
	}
	event := uintptr(pbtAPMSuspend)
	if resume {
		event = pbtAPMResumeAutomatic
	}
	postMessage(theBackend.appHwnd, wmPowerBroadcast, event, 0)
	return true
}
