// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"mana/internal/mayoi/editor"
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"testing"
)

func TestSCMWindowsJunctionPreviewOmitsIrregularEntryWithoutTraversal(t *testing.T) {
	root, outside := t.TempDir(), t.TempDir()
	r, _, _ := scmFixture(t, root)
	file := filepath.Join(outside, "sentinel.txt")
	if err := os.WriteFile(file, []byte("external sentinel"), 0600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(root, "link [1]")
	testfs.Junction(t, link, outside)
	if err := r.StageSymlink(link, "old target"); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(filepath.Join(r.Dir, "index"))
	if err != nil {
		t.Fatal(err)
	}
	in := readSCMVersion(root, r, link, link, "@index", "", true, nil, 1<<16, 0)
	if in.Note != "Non-regular file; text preview omitted" || in.NewExists || in.New != "" {
		t.Fatalf("wrong link preview: %+v", in)
	}
	if after, err := os.ReadFile(filepath.Join(r.Dir, "index")); err != nil || !bytes.Equal(before, after) {
		t.Fatal("preview changed index", err)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "external sentinel" {
		t.Fatal("preview changed target", err)
	}
}

func TestSCMLiveDocumentWindowsJunctionUsesPinnedTarget(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "real")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(target, "file.txt")
	if err := os.WriteFile(file, []byte("disk"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	testfs.Junction(t, alias, target)
	d, err := editor.Open(root, filepath.Join(alias, "file.txt"), func() {})
	if err != nil {
		t.Fatal(err)
	}
	d.SetText("private buffer")
	f := &fileWorkspace{root: root, docs: []*editor.Document{d}}
	if got := liveDocumentPath(f, d); got != file {
		t.Fatal("not target path", got, file)
	}
	if got := liveDocument(f, file); got != d {
		t.Fatal("private buffer not found at target")
	}
	paths, _ := liveDirtyFiles(f)
	if len(paths) != 1 || paths[0] != file {
		t.Fatal("wrong dirty path", paths)
	}
	if liveDocument(f, filepath.Join(alias, "file.txt")) != nil {
		t.Fatal("target buffer leaked into alias diff")
	}
	rootAlias := filepath.Join(t.TempDir(), "root-alias")
	testfs.Junction(t, rootAlias, root)
	throughRoot, err := editor.Open(rootAlias, filepath.Join(rootAlias, "real", "file.txt"), func() {})
	if err != nil {
		t.Fatal(err)
	}
	if got := liveDocumentPath(&fileWorkspace{root: rootAlias}, throughRoot); got != throughRoot.Path() {
		t.Fatal("workspace alias identity changed", got)
	}
	if data, err := os.ReadFile(file); err != nil || string(data) != "disk" {
		t.Fatal("buffer projection wrote disk", err)
	}
}
