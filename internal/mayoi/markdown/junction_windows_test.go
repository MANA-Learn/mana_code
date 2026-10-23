package markdown

import (
	"mana/internal/physicalpath"
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsJunctionPreviewResourcesStayInWorkspace(t *testing.T) {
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
			file := filepath.Join(target, "asset.png")
			if err := os.WriteFile(file, []byte("test bytes"), 0600); err != nil {
				t.Fatal(err)
			}
			alias := filepath.Join(root, "innocent")
			testfs.Junction(t, alias, target)
			got := safeDestination(root, filepath.Join(root, "README.md"), "innocent/asset.png")
			if kind != "ordinary" {
				if got != "" {
					t.Fatal("junction resource escaped preview boundary", kind, got)
				}
				return
			}
			want, err := physicalpath.Resolve(file)
			if err != nil || got != want {
				t.Fatal("ordinary resource resolution", got, want, err)
			}
		})
	}
}
