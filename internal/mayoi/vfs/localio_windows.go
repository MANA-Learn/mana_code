//go:build windows

// Copyright (c) 2026 MANA Code contributors
// SPDX-License-Identifier: MIT
package vfs

import (
	"path/filepath"
	"sync"
	"unicode"
)

// Coordinate editor-owned reads with atomic writes/removes. A fixed table
// bounds memory regardless of the number of files visited; unrelated reads
// remain concurrent. OS rename/delete semantics and external locks stay intact.
var localFileLocks [64]sync.RWMutex

func localPathIndex(path string) uint64 {
	path = filepath.Clean(path)
	if absolute, e := filepath.Abs(path); e == nil {
		path = absolute
	}
	h := uint64(14695981039346656037)
	for _, r := range path {
		if r == '/' {
			r = '\\'
		}
		h ^= uint64(unicode.ToLower(r))
		h *= 1099511628211
	}
	return h % uint64(len(localFileLocks))
}

func localPathLock(path string) *sync.RWMutex { return &localFileLocks[localPathIndex(path)] }

func lockLocalPaths(paths ...string) func() {
	first := localPathIndex(paths[0])
	second := first
	if len(paths) > 1 {
		second = localPathIndex(paths[1])
	}
	if first > second {
		first, second = second, first
	}
	localFileLocks[first].Lock()
	if second != first {
		localFileLocks[second].Lock()
	}
	return func() {
		if second != first {
			localFileLocks[second].Unlock()
		}
		localFileLocks[first].Unlock()
	}
}
