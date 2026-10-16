package workspace

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReviewUsesSessionStartAcrossCommitStageAndDelete(t *testing.T) {
	store, root := fixture(t)
	a, e := store.Create(root, "A")
	if e != nil {
		t.Fatal(e)
	}
	b, e := store.Create(root, "B")
	if e != nil {
		t.Fatal(e)
	}
	put(t, a.Dir, "hello.txt", "committed\n")
	gitOK(t, a.Dir, "add", "hello.txt")
	gitOK(t, a.Dir, "commit", "-m", "agent commit")
	put(t, a.Dir, "hello.txt", "staged\n")
	gitOK(t, a.Dir, "add", "hello.txt")
	put(t, a.Dir, "hello.txt", "working\n")
	os.Remove(filepath.Join(a.Dir, "remove.txt"))
	put(t, a.Dir, "new ü.txt", "new\n")
	put(t, a.Dir, "image.bin", "\x00binary")
	raw, files, key, e := store.ReadReview(a)
	if e != nil || key == "" || !strings.Contains(raw, "working") {
		t.Fatalf("review %v", e)
	}
	found := map[string]bool{}
	for _, f := range files {
		found[f.Path] = true
		switch f.Path {
		case "hello.txt":
			if f.Old != "original\n" || f.New != "working\n" {
				t.Fatalf("wrong baseline %+v", f)
			}
		case "remove.txt":
			if f.NewExists || !f.OldExists {
				t.Fatal("deletion lost")
			}
		case "image.bin":
			if f.Note == "" {
				t.Fatal("binary note missing")
			}
		}
	}
	if !found["new ü.txt"] || !found["remove.txt"] {
		t.Fatal("lifecycle files missing")
	}
	_, other, _, e := store.ReadReview(b)
	if e != nil || len(other) != 0 {
		t.Fatal("other session changed")
	}
	p, e := store.Preview(a, false)
	if e != nil {
		t.Fatal(e)
	}
	if e = store.Apply(a, p); e != nil {
		t.Fatal(e)
	}
	_, after, _, e := store.ReadReview(a)
	if e != nil || len(after) != 0 {
		t.Fatal("review did not clear after rollback")
	}
}
