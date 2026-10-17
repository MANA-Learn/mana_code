package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWholeFileActionsBinaryAddsDeletesAndRecovery(t *testing.T) {
	s, root := fixture(t)
	put(t, root, "tracked.bin", "old\x00bytes\r\n")
	gitOK(t, root, "add", ".")
	gitOK(t, root, "commit", "-m", "binary base")
	v, e := s.Create(root, "whole files")
	if e != nil {
		t.Fatal(e)
	}
	other, e := s.Create(root, "other")
	if e != nil {
		t.Fatal(e)
	}
	source, _ := Capture(root)
	untouched, _ := Capture(other.Dir)
	action := func(path, view, act string) {
		t.Helper()
		operate(t, s, v, HunkRequest{SessionID: v.ID, View: view, Path: path, Action: act, Whole: true})
	}
	undo := func() {
		t.Helper()
		p, e := s.Preview(v, true)
		if e != nil {
			t.Fatal(e)
		}
		if e = s.Apply(v, p); e != nil {
			t.Fatal(e)
		}
	}
	changed := "new\x00binary without newline"
	put(t, v.Dir, "tracked.bin", changed)
	action("tracked.bin", UnstagedView, "Stage")
	if got := string(gitOK(t, v.Dir, "show", ":tracked.bin")); got != changed {
		t.Fatalf("stage bytes: %q", got)
	}
	put(t, v.Dir, "tracked.bin", "later unstaged\x00bytes")
	action("tracked.bin", UnstagedView, "Revert")
	if got, _ := os.ReadFile(filepath.Join(v.Dir, "tracked.bin")); string(got) != changed {
		t.Fatal("revert lost staged version")
	}
	undo()
	if got, _ := os.ReadFile(filepath.Join(v.Dir, "tracked.bin")); string(got) != "later unstaged\x00bytes" {
		t.Fatal("layered recovery failed")
	}
	put(t, v.Dir, "tracked.bin", changed)
	action("tracked.bin", StagedView, "Unstage")
	if got := string(gitOK(t, v.Dir, "show", ":tracked.bin")); got != "old\x00bytes\r\n" {
		t.Fatalf("unstage bytes: %q", got)
	}
	action("tracked.bin", UnstagedView, "Revert")
	undo()
	if got, _ := os.ReadFile(filepath.Join(v.Dir, "tracked.bin")); string(got) != changed {
		t.Fatal("binary recovery lost bytes")
	}
	// Wildcard-looking file names must never match neighboring files.
	put(t, v.Dir, "literal[1].txt", "new file")
	put(t, v.Dir, "literal1.txt", "keep unstaged")
	action("literal[1].txt", UnstagedView, "Stage")
	if _, e := Git(v.Dir, "show", ":literal1.txt"); e == nil {
		t.Fatal("pathspec expanded")
	}
	action("literal[1].txt", StagedView, "Unstage")
	action("literal[1].txt", UnstagedView, "Revert")
	if _, e := os.Stat(filepath.Join(v.Dir, "literal[1].txt")); !os.IsNotExist(e) {
		t.Fatal("untracked revert did not remove exact file", e)
	}
	undo()
	if got, _ := os.ReadFile(filepath.Join(v.Dir, "literal[1].txt")); string(got) != "new file" {
		t.Fatal("untracked recovery failed")
	}
	if e := os.Remove(filepath.Join(v.Dir, "tracked.bin")); e != nil {
		t.Fatal(e)
	}
	action("tracked.bin", UnstagedView, "Stage")
	if _, e := Git(v.Dir, "show", ":tracked.bin"); e == nil {
		t.Fatal("deletion was not staged")
	}
	action("tracked.bin", StagedView, "Unstage")
	action("tracked.bin", UnstagedView, "Revert")
	if got, _ := os.ReadFile(filepath.Join(v.Dir, "tracked.bin")); string(got) != "old\x00bytes\r\n" {
		t.Fatal("deleted file not restored")
	}
	undo()
	if _, e := os.Stat(filepath.Join(v.Dir, "tracked.bin")); !os.IsNotExist(e) {
		t.Fatal("deleted file recovery failed", e)
	}
	if got, _ := Capture(root); digest(got) != digest(source) {
		t.Fatal("source changed")
	}
	if got, _ := Capture(other.Dir); digest(got) != digest(untouched) {
		t.Fatal("other session changed")
	}
}

func TestWholeFileRejectsStalePreviewAndDirectories(t *testing.T) {
	s, _, v, _, _ := hunkFixture(t)
	r := HunkRequest{SessionID: v.ID, View: UnstagedView, Path: "hello.txt", Action: "Stage", Whole: true}
	p, e := s.PreviewHunk(v, r)
	if e != nil {
		t.Fatal(e)
	}
	put(t, v.Dir, "hello.txt", "external writer")
	if e = s.ApplyHunk(v, p); e == nil {
		t.Fatal("stale file preview accepted")
	}
	if e := os.Mkdir(filepath.Join(v.Dir, "folder"), 0755); e != nil {
		t.Fatal(e)
	}
	put(t, v.Dir, "folder/a.txt", "nested")
	r.Path = "folder"
	if _, e = s.PreviewHunk(v, r); e == nil {
		t.Fatal("directory stage accepted")
	}
	r.Path = "../escape"
	if _, e = s.PreviewHunk(v, r); e == nil {
		t.Fatal("escaping path accepted")
	}
}

func TestWholeFileStageAllUnstageAllAtomicRecovery(t *testing.T) {
	s, root := fixture(t)
	v, e := s.Create(root, "all files")
	if e != nil {
		t.Fatal(e)
	}
	put(t, v.Dir, "hello.txt", "changed\n")
	put(t, v.Dir, "new.bin", "new\x00bytes")
	put(t, v.Dir, "ignored.txt", "keep ignored")
	if e = os.Remove(filepath.Join(v.Dir, "remove.txt")); e != nil {
		t.Fatal(e)
	}
	before, e := Capture(v.Dir)
	if e != nil {
		t.Fatal(e)
	}
	operate(t, s, v, HunkRequest{SessionID: v.ID, View: UnstagedView, Action: "Stage", Whole: true})
	if got := string(gitOK(t, v.Dir, "diff", "--name-only")); got != "" {
		t.Fatal("unstaged files remain", got)
	}
	if got := string(gitOK(t, v.Dir, "show", ":new.bin")); got != "new\x00bytes" {
		t.Fatal("new file not staged")
	}
	if _, e = Git(v.Dir, "show", ":ignored.txt"); e == nil {
		t.Fatal("stage all included ignored file")
	}
	undo, e := s.Preview(v, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Apply(v, undo); e != nil {
		t.Fatal(e)
	}
	got, e := Capture(v.Dir)
	if e != nil || digest(got) != digest(before) {
		t.Fatal("stage all recovery changed index/files", e)
	}
	operate(t, s, v, HunkRequest{SessionID: v.ID, View: UnstagedView, Action: "Stage", Whole: true})
	operate(t, s, v, HunkRequest{SessionID: v.ID, View: StagedView, Action: "Unstage", Whole: true})
	got, e = Capture(v.Dir)
	if e != nil || digest(got) != digest(before) {
		t.Fatal("unstage all changed worktree", e)
	}
	if b, e := os.ReadFile(filepath.Join(v.Dir, "ignored.txt")); e != nil || string(b) != "keep ignored" {
		t.Fatal("ignored file changed", e)
	}
	if _, e = s.PreviewHunk(v, HunkRequest{SessionID: v.ID, View: UnstagedView, Action: "Revert", Whole: true}); e == nil {
		t.Fatal("unconfirmed group revert accepted")
	}
}

func TestWholeFileRevertUsesCheckoutAttributesAndCreatesParents(t *testing.T) {
	s, root := fixture(t)
	if e := os.Mkdir(filepath.Join(root, "nested"), 0755); e != nil {
		t.Fatal(e)
	}
	put(t, root, ".gitattributes", "*.txt text eol=crlf\n")
	put(t, root, "nested/value.txt", "base\n")
	gitOK(t, root, "add", ".")
	gitOK(t, root, "commit", "-m", "attributes")
	v, e := s.Create(root, "attributes")
	if e != nil {
		t.Fatal(e)
	}
	p := filepath.Join(v.Dir, "nested/value.txt")
	if e = os.Remove(p); e != nil {
		t.Fatal(e)
	}
	if e = os.Remove(filepath.Dir(p)); e != nil {
		t.Fatal(e)
	}
	operate(t, s, v, HunkRequest{SessionID: v.ID, View: UnstagedView, Path: "nested/value.txt", Action: "Revert", Whole: true})
	if b, e := os.ReadFile(p); e != nil || string(b) != "base\r\n" {
		t.Fatalf("checkout attributes: %q %v", b, e)
	}
	undo, e := s.Preview(v, true)
	if e != nil {
		t.Fatal(e)
	}
	if e = s.Apply(v, undo); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(p); !os.IsNotExist(e) {
		t.Fatal("deleted parent recovery failed", e)
	}
}
