// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extends pinned Mayoi internal/git/git_test.go TestSubmodule for MANA's
// bounded reader, literal paths, byte limits and non-mutating previews.
package git

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWorkSubprojectHonorsCancellationAndRepositoryScope(t *testing.T) {
	r, _ := repo(t)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := r.WithContext(ctx).WorkSubproject(r.Root, false); !errors.Is(err, context.Canceled) {
		t.Fatal("subproject read ignored cancellation", err)
	}
	if _, _, err := r.WorkSubproject(t.TempDir(), false); err == nil {
		t.Fatal("subproject read accepted another repository's directory")
	}
}

func TestBoundedSubprojectLiteralPathAndLimitsPreserveIndex(t *testing.T) {
	r, git := repo(t)
	head := r.Head()
	git("update-index", "--add", "--cacheinfo", "160000,"+head+",sub[1]")
	git("commit", "-qm", "gitlink with literal brackets")
	index := filepath.Join(r.Dir, "index")
	before, err := os.ReadFile(index)
	if err != nil {
		t.Fatal(err)
	}
	for _, rev := range []string{"", "HEAD"} {
		data, ok, err := r.ReadBlob(rev, r.Abs("sub[1]"), 128)
		if err != nil || !ok || string(data) != "Subproject commit "+head+"\n" {
			t.Fatal("literal bounded gitlink", rev, string(data), ok, err)
		}
		if data, ok, err := r.ReadBlob(rev, r.Abs("sub[1]"), 1); err == nil || !ok || len(data) != 0 {
			t.Fatal("gitlink bypassed positive byte limit")
		}
		if _, _, err := r.ReadBlob(rev, r.Abs("sub[1]"), 0); err == nil {
			t.Fatal("gitlink bypassed invalid limit")
		}
		if hash := r.gitlink(rev, r.Abs("sub*")); hash != "" {
			t.Fatal("gitlink metadata query expanded a wildcard", hash)
		}
		// Native Git may reject or resolve this invalid revision expression.
		// The bounded preview must never publish another object's contents.
		if text, ok, err := r.ReadBlob(rev, r.Abs("sub*"), 128); len(text) != 0 || ok && err == nil {
			t.Fatal("bounded preview expanded a wildcard", string(text), ok, err)
		}
	}
	after, err := os.ReadFile(index)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("subproject preview changed index", err)
	}
}
