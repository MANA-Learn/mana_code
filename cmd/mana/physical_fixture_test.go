// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"path/filepath"
	"testing"
)

// Public folder opening and Git return physical roots. Internal ownership
// fixtures must use those roots too, while explicit alias tests keep testing
// their own aliases. macOS TMPDIR commonly spells /private/var as /var.
func physicalFixtureDir(t testing.TB) string {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return root
}
