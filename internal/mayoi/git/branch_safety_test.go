package git

import (
	"os"
	"strings"
	"testing"
)

func TestSwitchPreservesIgnoredFileAndRejectsOptionLikeBranch(t *testing.T) {
	r, git := repo(t)
	git("switch", "-c", "target")
	write(t, r.Root, "ignored.txt", "tracked target")
	git("add", "ignored.txt")
	git("commit", "-m", "target data")
	git("switch", "main")
	write(t, r.Root, ".gitignore", "ignored.txt\n")
	git("add", ".gitignore")
	git("commit", "-m", "ignore local data")
	write(t, r.Root, "ignored.txt", "local ignored data")
	if e := r.Switch("target", false); e == nil {
		t.Fatal("ignored working file overwritten")
	}
	if b, _ := os.ReadFile(r.Abs("ignored.txt")); string(b) != "local ignored data" {
		t.Fatal("ignored contents lost")
	}
	if e := r.CreateBranch("-D", "main"); e == nil {
		t.Fatal("option-like create branch accepted")
	}
	if e := r.Switch("--discard-changes", false); e == nil {
		t.Fatal("option-like switch accepted")
	}
	bs, e := r.Branches()
	if e != nil || !strings.Contains(strings.Join(bs, "\n"), "main") {
		t.Fatal("main branch deleted", e)
	}
}
