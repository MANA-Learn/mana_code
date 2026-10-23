//go:build windows && (amd64 || arm64)

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Narrow MANA bridge to the pinned runtime's existing native e2e hooks.
package nativetest

import (
	"github.com/egoist/mygo/internal/windows"
	"syscall"
)

// All functions run on the application's main thread and only inspect/drive
// windows known to its own backend. They are used by MANA's isolated smoke.
func CaptionButtons(hwnd uintptr) []string { return windows.TestCaptionButtons(hwnd) }
func PressCaptionButton(hwnd uintptr, name string) bool {
	return windows.TestPressCaptionButton(hwnd, name)
}

// EnterMenu exercises the native SC_KEYMENU route on an owned hidden-caption
// window without requiring Windows to grant foreground activation to a test.
// This sends no global keyboard input and does not claim physical Alt/F10 input.
func EnterMenu(hwnd uintptr) bool {
	if len(windows.TestCaptionButtons(hwnd)) != 3 {
		return false
	}
	syscall.NewLazyDLL("user32.dll").NewProc("SendMessageW").Call(hwnd, 0x112, 0xF100, 0)
	return true
}
func Popups() [][]string { return windows.TestPopups() }
func EndMenu()           { windows.TestEndMenu() }
