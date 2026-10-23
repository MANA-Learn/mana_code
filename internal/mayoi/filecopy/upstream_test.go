// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted pinned filecopy_test.go TestFreeName and TestCopyInto; Windows mode/link handling.
package filecopy

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFreeName(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"a.go", "a copy.go", ".env", "lib.d"} {
		os.WriteFile(filepath.Join(dir, n), nil, 0o644)
	}
	for _, c := range []struct {
		name  string
		isDir bool
		want  string
	}{
		{"new.go", false, "new.go"},
		{"a.go", false, "a copy 2.go"},
		{".env", false, ".env copy"},
		{"lib.d", true, "lib.d copy"},
	} {
		if got := filepath.Base(freeName(dir, c.name, c.isDir)); got != c.want {
			t.Errorf("freeName(%q) = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestCopyInto(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(src, "pkg/sub"), 0o755)
	os.WriteFile(filepath.Join(src, "pkg/sub/run.sh"), []byte("echo hi\n"), 0o755)
	linkErr := os.Symlink("sub/run.sh", filepath.Join(src, "pkg/link"))

	to, err := copyInto(filepath.Join(src, "pkg"), dst)
	if err != nil || to != filepath.Join(dst, "pkg") {
		t.Fatalf("copyInto = %q, %v", to, err)
	}
	info, err := os.Stat(filepath.Join(to, "sub/run.sh"))
	if err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0o755 {
		t.Fatalf("run.sh: %v %v", info, err)
	}
	if target, err := os.Readlink(filepath.Join(to, "link")); linkErr == nil && (err != nil || target != "sub/run.sh") {
		t.Errorf("link: %q %v", target, err)
	}
	// Into itself, or a folder within it: refused.
	for _, dir := range []string{to, filepath.Join(to, "sub")} {
		if _, err := copyInto(to, dir); err == nil {
			t.Errorf("pasted %s into %s", to, dir)
		}
	}
}
