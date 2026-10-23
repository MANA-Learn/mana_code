// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package sourcecontrol

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSourceIndexSymlinkPlaceholderStageUnstageUndoDoesNotTouchTargets(t *testing.T) {
	m, r := fixture(t, true)
	run(t, r.Root, "config", "core.symlinks", "false")
	outside := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(outside, []byte("outside target\n"), 0600); err != nil {
		t.Fatal(err)
	}
	name := "link [1]"
	path := r.Abs(name)
	write(t, r.Root, name, []byte("old-target"))
	id := strings.TrimSpace(run(t, r.Root, "hash-object", "-w", "--", name))
	run(t, r.Root, "update-index", "--add", "--cacheinfo", "120000,"+id+","+name)
	run(t, r.Root, "commit", "-qm", "symlink placeholder")
	before, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	write(t, r.Root, name, []byte(outside))
	apply(t, m, r, Request{Scope: r.Root, Paths: []string{path}})
	if mode := run(t, r.Root, "ls-files", "-s", "--", name); !strings.HasPrefix(mode, "120000 ") {
		t.Fatal("native placeholder staging changed symlink mode", mode)
	}
	if data, exists, err := r.ReadBlob("", path, 1<<16); err != nil || !exists || string(data) != outside {
		t.Fatal("placeholder did not stage pointer text", string(data), err)
	}
	if _, err := m.Undo(r); err != nil {
		t.Fatal(err)
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(before, after) {
		t.Fatal("placeholder undo changed original index", err)
	}
	apply(t, m, r, Request{Scope: r.Root, Paths: []string{path}})
	apply(t, m, r, Request{Scope: r.Root, Paths: []string{path}, Unstage: true})
	if data, exists, err := r.ReadBlob("", path, 1<<16); err != nil || !exists || string(data) != "old-target" {
		t.Fatal("placeholder unstage", string(data), err)
	}
	if target, err := os.ReadFile(outside); err != nil || string(target) != "outside target\n" {
		t.Fatal("index operation touched external target", err)
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != outside {
		t.Fatal("index operation rewrote pointer file", err)
	}
}
