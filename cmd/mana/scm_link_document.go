// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"path/filepath"

	"mana/internal/mayoi/editor"
)

// A local editor opened through a file/directory alias owns the target's
// private buffer. Project it at the pinned target-relative path, while a
// workspace-root alias keeps the same relative file and original UI key.
// This uses only UI snapshots captured at open; no filesystem IO runs here.
func liveDocumentPath(f *fileWorkspace, d *editor.Document) string {
	if fileIdentity(d.Root) != fileIdentity(f.root) || d.DiskRoot() == "" || d.DiskPath() == "" {
		return d.Path()
	}
	rel, err := filepath.Rel(d.DiskRoot(), d.DiskPath())
	if err != nil || !filepath.IsLocal(rel) || rel == "." {
		return d.Path()
	}
	return filepath.Join(f.root, rel)
}
