package git

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestNetworkLocalRemotePushFetchPullAndIgnoredProtection(t *testing.T) {
	r, g := repo(t)
	bare := filepath.Join(t.TempDir(), "remote.git")
	if out, e := exec.Command("git", "init", "--bare", bare).CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	g("remote", "add", "origin", bare)
	if ok, e := r.HasUpstream(); e != nil || ok {
		t.Fatal(ok, e)
	}
	if e := r.Push("main", false); e != nil {
		t.Fatal(e)
	}
	if ok, e := r.HasUpstream(); e != nil || !ok {
		t.Fatal(ok, e)
	}
	other := filepath.Join(t.TempDir(), "clone")
	if out, e := exec.Command("git", "clone", "-b", "main", bare, other).CombinedOutput(); e != nil {
		t.Fatal(e, string(out))
	}
	gitOther := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", append([]string{"-C", other, "-c", "user.name=test", "-c", "user.email=test@mana.local", "-c", "commit.gpgsign=false"}, args...)...)
		if out, e := cmd.CombinedOutput(); e != nil {
			t.Fatal(e, string(out))
		}
	}
	write(t, other, "remote.txt", "remote bytes\n")
	gitOther("add", "remote.txt")
	gitOther("commit", "-m", "remote change")
	gitOther("push")
	if e := r.Fetch(); e != nil {
		t.Fatal(e)
	}
	if _, e := os.Stat(r.Abs("remote.txt")); !os.IsNotExist(e) {
		t.Fatal("fetch changed working tree", e)
	}
	if e := r.Pull(); e != nil {
		t.Fatal(e)
	}
	if b, _ := os.ReadFile(r.Abs("remote.txt")); string(b) != "remote bytes\n" {
		t.Fatal("pull did not fast forward")
	}
	// push.default=matching must not cause an unrelated local branch to push.
	g("branch", "unrelated")
	g("push", "origin", "unrelated")
	g("switch", "unrelated")
	write(t, r.Root, "private.txt", "unrelated")
	g("add", "private.txt")
	g("commit", "-m", "private branch")
	g("switch", "main")
	g("config", "push.default", "matching")
	if e := r.Push("main", true); e != nil {
		t.Fatal(e)
	}
	out, e := exec.Command("git", "--git-dir", bare, "ls-tree", "--name-only", "unrelated").Output()
	if e != nil || strings.Contains(string(out), "private.txt") {
		t.Fatal("push included another branch", e)
	}
	// A remote addition colliding with an ignored local file must be refused.
	write(t, r.Root, ".git/info/exclude", "ignored.txt\n")
	write(t, r.Root, "ignored.txt", "local ignored content")
	write(t, other, "ignored.txt", "remote tracked content")
	gitOther("add", "ignored.txt")
	gitOther("commit", "-m", "remote addition")
	gitOther("push")
	if e := r.Pull(); e == nil {
		t.Fatal("pull overwrote ignored local file")
	}
	if b, _ := os.ReadFile(r.Abs("ignored.txt")); string(b) != "local ignored content" {
		t.Fatal("ignored local file lost")
	}
	// A controlled reference hook emulates an external branch switch while
	// fetch updates refs. Pull must not merge into that newly selected branch.
	hooks := filepath.Join(r.Dir, "network-test-hooks")
	if e := os.MkdirAll(hooks, 0755); e != nil {
		t.Fatal(e)
	}
	script := "#!/bin/sh\nif [ \"$1\" = committed ] && [ ! -f .git/mana-switched ]; then\n: > .git/mana-switched\ngit -c core.hooksPath=/dev/null switch unrelated\nfi\n"
	if e := os.WriteFile(filepath.Join(hooks, "reference-transaction"), []byte(script), 0755); e != nil {
		t.Fatal(e)
	}
	g("config", "core.hooksPath", hooks)
	write(t, other, "later.txt", "later change")
	gitOther("add", "later.txt")
	gitOther("commit", "-m", "later change")
	gitOther("push")
	if e := r.Pull(); e == nil || !strings.Contains(e.Error(), "changed during fetch") {
		t.Fatal("branch race not rejected", e)
	}
	if _, branch, e := r.HeadAndBranch(); e != nil || branch != "unrelated" {
		t.Fatal("hook did not emulate branch switch", branch, e)
	}
	if _, e := os.Stat(r.Abs("later.txt")); !os.IsNotExist(e) {
		t.Fatal("Pull merged into the wrong branch", e)
	}
}
