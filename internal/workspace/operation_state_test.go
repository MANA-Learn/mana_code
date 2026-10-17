package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestResolvedMergeStateBlocksGroupAndHunkButAllowsReview(t *testing.T) {
	store, root := fixture(t)
	gitOK(t, root, "switch", "-c", "side")
	put(t, root, "hello.txt", "side\n")
	gitOK(t, root, "add", "hello.txt")
	gitOK(t, root, "commit", "-m", "side")
	gitOK(t, root, "switch", "-")
	put(t, root, "hello.txt", "main\n")
	gitOK(t, root, "add", "hello.txt")
	gitOK(t, root, "commit", "-m", "main")
	v, e := store.Create(root, "merge")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = Git(v.Dir, "-c", "commit.gpgsign=false", "merge", "--no-edit", "side"); e == nil {
		t.Fatal("fixture should conflict")
	}
	put(t, v.Dir, "hello.txt", "resolved pending merge\n")
	gitOK(t, v.Dir, "add", "hello.txt")
	// write-tree now succeeds although MERGE_HEAD still describes an operation.
	if _, e = Capture(v.Dir); e != nil {
		t.Fatal("resolved index fixture", e)
	}
	if _, e = store.Preview(v, false); e == nil {
		t.Error("group rollback accepted a resolved active merge")
	}
	if _, e = store.PreviewHunk(v, HunkRequest{SessionID: v.ID, View: StagedView, Path: "hello.txt", Action: "Unstage", Whole: true}); e == nil {
		t.Error("hunk operation accepted active merge metadata")
	}
	if raw, _, _, e := store.ReadLayers(v); e != nil || !strings.Contains(raw, "resolved pending merge") {
		t.Fatal("active merge could no longer be reviewed", raw, e)
	}
}

func TestOperationStartedAfterPreviewRefusesWithoutOverwritingFiles(t *testing.T) {
	store, root := fixture(t)
	v, e := store.Create(root, "preview")
	if e != nil {
		t.Fatal(e)
	}
	put(t, v.Dir, "hello.txt", "keep my work\n")
	p, e := store.Preview(v, false)
	if e != nil {
		t.Fatal(e)
	}
	h, e := store.PreviewHunk(v, HunkRequest{SessionID: v.ID, View: UnstagedView, Path: "hello.txt", Action: "Revert", Whole: true})
	if e != nil {
		t.Fatal(e)
	}
	dir := strings.TrimSpace(string(gitOK(t, v.Dir, "rev-parse", "--absolute-git-dir")))
	if e = os.WriteFile(filepath.Join(dir, "MERGE_HEAD"), []byte(v.Base.Head+"\n"), 0600); e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(v, p); e == nil {
		t.Error("operation metadata added after preview was ignored")
	}
	if e = store.ApplyHunk(v, h); e == nil {
		t.Error("hunk ignored operation started after preview")
	}
	if got, e := os.ReadFile(filepath.Join(v.Dir, "hello.txt")); e != nil || string(got) != "keep my work\n" {
		t.Fatal("working files changed", string(got), e)
	}
}
