// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Extends the existing session layer/isolation fixtures. Opaque link metadata
// reuses pinned Mayoi filecopy.go Readlink via the MANA VFS adapter.
package workspace

import (
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSessionLayersRealLinksShowOnlyPointerAndKeepRollbackGuard(t *testing.T) {
	probe := filepath.Join(t.TempDir(), "probe")
	if err := os.Symlink("missing", probe); err != nil {
		t.Skipf("real symlink creation unavailable: %v", err)
	}
	store, source := fixture(t)
	a, err := store.Create(source, "A")
	if err != nil {
		t.Fatal(err)
	}
	peer, err := store.Create(source, "peer")
	if err != nil {
		t.Fatal(err)
	}
	sourceBefore, err := Capture(source)
	if err != nil {
		t.Fatal(err)
	}
	peerBefore, err := Capture(peer.Dir)
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(t.TempDir(), "private.txt")
	secret := "external target must never enter a preview"
	if err := os.WriteFile(target, []byte(secret), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(a.Dir, "hello.txt")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"hello.txt", "new link [1]"} {
		if err := os.Symlink(target, filepath.Join(a.Dir, name)); err != nil {
			t.Fatal(err)
		}
	}
	raw, layers, _, err := store.ReadLayers(a)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(raw, secret) {
		t.Fatal("raw diff followed link")
	}
	for _, layer := range []string{SessionView, UnstagedView} {
		found := map[string]bool{}
		for _, in := range layers[layer] {
			if in.Path == "hello.txt" || in.Path == "new link [1]" {
				if in.Note != "" || !in.NewExists || in.New != target {
					t.Fatalf("wrong %s link preview: %+v", layer, in)
				}
				found[in.Path] = true
			}
			if strings.Contains(in.New, secret) || strings.Contains(in.Old, secret) {
				t.Fatal("layer followed external link")
			}
		}
		if len(found) != 2 {
			t.Fatal("missing link rows", layer, found)
		}
	}
	if _, err := store.Preview(a, false); err == nil {
		t.Fatal("metadata preview enabled unsupported destructive checkpoint")
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != secret {
		t.Fatal("target changed", err)
	}
	sourceAfter, err := Capture(source)
	if err != nil {
		t.Fatal(err)
	}
	peerAfter, err := Capture(peer.Dir)
	if err != nil {
		t.Fatal(err)
	}
	if digest(sourceBefore) != digest(sourceAfter) || digest(peerBefore) != digest(peerAfter) {
		t.Fatal("preview changed source or peer")
	}
}

func TestSessionLayersSymlinkPlaceholderKeepsThreeBoundaries(t *testing.T) {
	store, root := fixture(t)
	a, err := store.Create(root, "A")
	if err != nil {
		t.Fatal(err)
	}
	gitOK(t, a.Dir, "config", "core.symlinks", "false")
	name := "link [1]"
	put(t, a.Dir, name, "index target")
	id := strings.TrimSpace(string(gitOK(t, a.Dir, "hash-object", "-w", "--", name)))
	gitOK(t, a.Dir, "update-index", "--add", "--cacheinfo", "120000,"+id+","+name)
	target := filepath.Join(t.TempDir(), "outside.txt")
	if err := os.WriteFile(target, []byte("private target"), 0600); err != nil {
		t.Fatal(err)
	}
	put(t, a.Dir, name, target)
	_, layers, _, err := store.ReadLayers(a)
	if err != nil {
		t.Fatal(err)
	}
	for _, layer := range []string{SessionView, UnstagedView, StagedView} {
		found := false
		for _, in := range layers[layer] {
			if in.Path != name {
				continue
			}
			found = true
			want := target
			if layer == StagedView {
				want = "index target"
			}
			if in.Note != "" || in.New != want || !in.NewExists {
				t.Fatalf("wrong %s placeholder: %+v", layer, in)
			}
			if layer == UnstagedView && in.Old != "index target" {
				t.Fatal("index boundary lost", in)
			}
			if layer != UnstagedView && in.OldExists {
				t.Fatal("baseline invented", layer, in)
			}
		}
		if !found {
			t.Fatal("missing placeholder", layer)
		}
	}
	if data, err := os.ReadFile(target); err != nil || string(data) != "private target" {
		t.Fatal("outside changed", err)
	}
}

func TestSessionPreviewWindowsJunctionRemainsOpaque(t *testing.T) {
	outside := t.TempDir()
	put(t, outside, "private.txt", "external sentinel")
	alias := filepath.Join(t.TempDir(), "junction")
	testfs.Junction(t, alias, outside)
	if data, err := readPreview(alias); err == nil || len(data) != 0 {
		t.Fatal("read an irregular directory reparse point", string(data), err)
	}
	if data, err := os.ReadFile(filepath.Join(outside, "private.txt")); err != nil || string(data) != "external sentinel" {
		t.Fatal("target changed", err)
	}
}
