// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package git

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStageSymlinkPreservesLiteralTargetAndMode(t *testing.T) {
	r, git := repo(t)
	write(t, r.Root, ".gitattributes", "* text eol=crlf\n")
	outside := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(outside, []byte("unchanged"), 0600); err != nil {
		t.Fatal(err)
	}
	target := outside + " \r\n\n"
	p := r.Abs("link [1], name")
	if err := r.StageSymlink(p, target); err != nil {
		t.Fatal(err)
	}
	raw, err := r.run(nil, "ls-files", "-s", "--", "link [1], name")
	if err != nil || !strings.HasPrefix(string(raw), "120000 ") {
		t.Fatal("link mode", string(raw), err)
	}
	data, exists, err := r.ReadBlob("", p, 1<<16)
	if err != nil || !exists || string(data) != target {
		t.Fatal("literal target changed", string(data), err)
	}
	git("diff", "--cached", "--exit-code", "--", "a.txt", "b.txt")
	if data, err := os.ReadFile(outside); err != nil || string(data) != "unchanged" {
		t.Fatal("target changed", err)
	}
	if _, err := os.Lstat(p); !os.IsNotExist(err) {
		t.Fatal("staging created a working link", err)
	}
	if err := r.StageSymlink(filepath.Join(t.TempDir(), "outside-link"), "target"); err == nil {
		t.Fatal("outside path accepted")
	}
	if err := r.StageSymlink(p, "invalid\x00target"); err == nil {
		t.Fatal("NUL accepted")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := r.WithContext(ctx).StageSymlink(p, "new"); !errors.Is(err, context.Canceled) {
		t.Fatal("cancellation ignored", err)
	}
	data, _, err = r.ReadBlob("", p, 1<<16)
	if err != nil || string(data) != target {
		t.Fatal("failed calls changed index", err)
	}
}
