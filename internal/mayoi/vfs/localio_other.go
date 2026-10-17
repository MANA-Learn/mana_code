//go:build !windows

// Copyright (c) 2026 MANA Code contributors
// SPDX-License-Identifier: MIT
package vfs

import "sync"

func localPathLock(string) *sync.RWMutex { return nil }
func lockLocalPaths(...string) func()    { return func() {} }
