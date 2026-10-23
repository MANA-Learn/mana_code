//go:build !windows

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Package physicalpath resolves existing local filesystem objects before
// ownership and containment checks. It does not grant permission to write them.
package physicalpath

import "path/filepath"

func Resolve(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(abs)
}
