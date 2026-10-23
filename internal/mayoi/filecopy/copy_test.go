package filecopy

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCopyIntoRejectsPhysicalDescendantAndKeepsSource(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(root, "source")
	child := filepath.Join(src, "child")
	if err := os.MkdirAll(child, 0700); err != nil {
		t.Fatal(err)
	}
	data := filepath.Join(src, "note.txt")
	os.WriteFile(data, []byte("original"), 0600)
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(child, alias); err != nil {
		t.Skip("directory alias requires symlink permission", err)
	}
	if _, err := copyInto(src, alias); err == nil {
		t.Fatal("recursive copy through alias accepted")
	}
	if children, err := os.ReadDir(child); err != nil || len(children) != 0 {
		t.Fatal("rejected copy published a recursive directory", err)
	}
	if got, err := os.ReadFile(data); err != nil || string(got) != "original" {
		t.Fatal("rejected copy changed source", err)
	}
}

func TestIntoReportsPartialCopiesWithoutReplacingOrRemovingSources(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	file := filepath.Join(src, "note.txt")
	os.WriteFile(file, []byte("new"), 0600)
	os.WriteFile(filepath.Join(dst, "note.txt"), []byte("existing"), 0600)
	got, err := Into([]string{file, filepath.Join(src, "missing")}, dst, nil)
	if err == nil || len(got) != 1 || filepath.Base(got[0]) != "note copy.txt" {
		t.Fatal("partial result lost", got, err)
	}
	for path, want := range map[string]string{file: "new", filepath.Join(dst, "note.txt"): "existing", got[0]: "new"} {
		if data, err := os.ReadFile(path); err != nil || string(data) != want {
			t.Fatal("copy modified existing/source bytes", path, err)
		}
	}
}
