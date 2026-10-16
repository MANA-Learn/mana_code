// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi, 119343b4458453c0a52f9bce8238fc5903cd9eff, internal/vfs/hidewindow_other.go
// MANA adaptation: import namespace only; see UPSTREAM.md.

//go:build !windows

package vfs

import "os/exec"

// hideWindow does nothing: only Windows gives a program started without a
// console one of its own.
func hideWindow(*exec.Cmd) {}
