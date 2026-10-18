// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Mayoi git_test.go TestPushPullFetch at the pinned baseline, extended for
// MANA's frozen commit object and branch-race protection.
package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func commitPushBare(t *testing.T, r *Repo, g func(...string)) string {
	t.Helper()
	bare := filepath.Join(t.TempDir(), "remote.git")
	if out, err := exec.Command("git", "init", "--bare", bare).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	if out, err := exec.Command("git", "--git-dir", bare, "config", "core.hooksPath", filepath.Join(bare, "hooks")).CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	g("remote", "add", "origin", bare)
	return bare
}

func bareCommit(t *testing.T, bare, branch string) string {
	t.Helper()
	out, err := exec.Command("git", "--git-dir", bare, "rev-parse", "refs/heads/"+branch).CombinedOutput()
	if err != nil {
		t.Fatal(err, string(out))
	}
	return strings.TrimSpace(string(out))
}

func TestPushCommitFirstPushTracksAndRejectsChangedHead(t *testing.T) {
	r, g := repo(t)
	bare := commitPushBare(t, r, g)
	head, _, err := r.HeadAndBranch()
	if err != nil {
		t.Fatal(err)
	}
	if err = r.PushCommit("main", head); err != nil {
		t.Fatal(err)
	}
	if got := bareCommit(t, bare, "main"); got != head {
		t.Fatal("wrong commit", got, head)
	}
	if tracked, err := r.HasUpstream(); err != nil || !tracked {
		t.Fatal("first pinned push did not set upstream", tracked, err)
	}
	g("commit", "--allow-empty", "-m", "later")
	if err = r.PushCommit("main", head); err == nil || !strings.Contains(err.Error(), "HEAD changed") {
		t.Fatal("advanced HEAD was not refused", err)
	}
	if got := bareCommit(t, bare, "main"); got != head {
		t.Fatal("stale push changed remote")
	}
}

func TestPushCommitPinsObjectAcrossPrePushHookRefChange(t *testing.T) {
	r, g := repo(t)
	bare := commitPushBare(t, r, g)
	if err := r.Push("main", false); err != nil {
		t.Fatal(err)
	}
	g("commit", "--allow-empty", "-m", "intended")
	intended, _, _ := r.HeadAndBranch()
	g("commit", "--allow-empty", "-m", "unreviewed later")
	later, _, _ := r.HeadAndBranch()
	g("reset", "--soft", intended)
	hooks := filepath.Join(r.Dir, "pinned-push-hooks")
	if err := os.MkdirAll(hooks, 0755); err != nil {
		t.Fatal(err)
	}
	script := "#!/bin/sh\ngit update-ref refs/heads/main " + later + " " + intended + "\n"
	if err := os.WriteFile(filepath.Join(hooks, "pre-push"), []byte(script), 0755); err != nil {
		t.Fatal(err)
	}
	g("config", "core.hooksPath", hooks)
	if err := r.PushCommit("main", intended); err != nil {
		t.Fatal(err)
	}
	if got := bareCommit(t, bare, "main"); got != intended {
		t.Fatal("push sent newly advanced branch", got, intended)
	}
	if head, _, _ := r.HeadAndBranch(); head != later {
		t.Fatal("hook did not exercise the race")
	}
}

func TestPushCommitUsesCustomFetchTrackingDestination(t *testing.T) {
	r, g := repo(t)
	bare := commitPushBare(t, r, g)
	g("config", "remote.origin.fetch", "+refs/heads/*:refs/remotes/team/*")
	head, _, _ := r.HeadAndBranch()
	if err := r.PushCommit("main", head); err != nil {
		t.Fatal(err)
	}
	if bareCommit(t, bare, "main") != head {
		t.Fatal("custom fetch changed push destination")
	}
	out, err := r.run(nil, "rev-parse", "--symbolic-full-name", "@{upstream}")
	if err != nil || strings.TrimSpace(string(out)) != "refs/remotes/team/main" {
		t.Fatal("custom tracking was ignored", string(out), err)
	}
}

func TestPushCommitDoesNotForceAnAmendedPublishedCommit(t *testing.T) {
	r, g := repo(t)
	bare := commitPushBare(t, r, g)
	before, _, _ := r.HeadAndBranch()
	if err := r.PushCommit("main", before); err != nil {
		t.Fatal(err)
	}
	g("commit", "--amend", "-m", "amended published root")
	amended, _, _ := r.HeadAndBranch()
	if err := r.PushCommit("main", amended); err == nil {
		t.Fatal("non-fast-forward rewrite was forced")
	}
	if bareCommit(t, bare, "main") != before {
		t.Fatal("amend overwrote published history")
	}
	if head, _, _ := r.HeadAndBranch(); head != amended {
		t.Fatal("push rejection discarded local amend")
	}
}
