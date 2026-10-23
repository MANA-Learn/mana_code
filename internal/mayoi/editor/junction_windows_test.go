package editor

import (
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsJunctionEditorBoundaries(t *testing.T) {
	for _, kind := range []string{"metadata", "outside", "ordinary"} {
		t.Run(kind, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, "src")
			if kind == "metadata" {
				target = filepath.Join(root, ".git")
			}
			if kind == "outside" {
				target = filepath.Join(t.TempDir(), "outside")
			}
			if err := os.MkdirAll(target, 0700); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(target, "data.txt")
			if err := os.WriteFile(file, []byte("preserved"), 0600); err != nil {
				t.Fatal(err)
			}
			alias := filepath.Join(root, "innocent")
			testfs.Junction(t, alias, target)
			real, err := ValidatePath(root, filepath.Join(alias, "data.txt"))
			if kind != "ordinary" {
				if err == nil {
					t.Fatal("junction escaped editor boundary", kind, real)
				}
				return
			}
			if err != nil {
				t.Fatal("ordinary in-workspace junction rejected", err)
			}
			a, ea := os.Stat(real)
			b, eb := os.Stat(file)
			if ea != nil || eb != nil || !os.SameFile(a, b) {
				t.Fatal("wrong physical file", ea, eb)
			}
		})
	}
}
