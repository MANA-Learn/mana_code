// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package physicalpath

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"mana/internal/testfs"
)

func TestResolveWindowsJunctionAndNestedFile(t *testing.T) {
	root := t.TempDir()
	target := filepath.Join(root, "真实目录")
	if err := os.Mkdir(target, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(target, "file.txt")
	if err := os.WriteFile(file, []byte("untouched"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	testfs.Junction(t, alias, target)
	for _, part := range []string{"", "file.txt"} {
		real, err := Resolve(filepath.Join(alias, part))
		if err != nil {
			t.Fatal(err)
		}
		want, err := Resolve(filepath.Join(target, part))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.EqualFold(real, want) {
			t.Fatal("junction retained lexical alias", real, want)
		}
	}
}

func TestResolveWindowsLongUnicodePathGrowsResultBuffer(t *testing.T) {
	root := t.TempDir()
	path := root
	for range 5 {
		path = filepath.Join(path, strings.Repeat("长目录", 20))
	}
	if err := os.MkdirAll(path, 0700); err != nil {
		t.Fatal(err)
	}
	real, err := Resolve(path)
	if err != nil {
		t.Fatal(err)
	}
	a, ea := os.Stat(path)
	b, eb := os.Stat(real)
	if ea != nil || eb != nil || !os.SameFile(a, b) {
		t.Fatal("long resolved path changed identity", ea, eb)
	}
}

func TestNormalizeFinalPathDOSUNCAndVolumeGUID(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`\\?\C:\dir\file`, `C:\dir\file`},
		{`\\?\UNC\server\share\目录`, `\\server\share\目录`},
		{`\\?\Volume{1234}\dir`, `\\?\Volume{1234}\dir`},
	} {
		if got := normalizeFinalPath(tc.input); got != tc.want {
			t.Fatalf("%q -> %q, want %q", tc.input, got, tc.want)
		}
	}
}
