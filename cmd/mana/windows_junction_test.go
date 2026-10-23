package main

import (
	"context"
	"mana/internal/testfs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

// The true symlink test remains separate and may require Windows privileges.
// Junctions are a distinct, commonly available physical directory alias.
func TestSaveAsWindowsJunctionRejectsMetadataAndAllowsOrdinaryDirectory(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows directory junctions")
	}
	for _, name := range []string{".git", "src"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, name)
			if err := os.Mkdir(target, 0700); err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(target, "config")
			if err := os.WriteFile(file, []byte("untouched\n"), 0600); err != nil {
				t.Fatal(err)
			}
			alias := filepath.Join(root, "innocent")
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			out, err := exec.CommandContext(ctx, "cmd.exe", "/d", "/c", "mklink", "/J", alias, target).CombinedOutput()
			if err != nil {
				t.Fatalf("create owned temporary junction: %v: %s", err, out)
			}
			t.Cleanup(func() {
				// Remove only the owned junction entry, never recurse through it.
				if err := os.Remove(alias); err != nil {
					t.Error("remove junction entry", err)
				}
				if data, err := os.ReadFile(file); err != nil || string(data) != "untouched\n" {
					t.Error("junction cleanup changed target", err)
				}
			})
			aliasInfo, aliasErr := os.Stat(alias)
			targetInfo, targetErr := os.Stat(target)
			if aliasErr != nil || targetErr != nil || !os.SameFile(aliasInfo, targetInfo) {
				t.Fatalf("junction does not identify owned target: %v / %v", aliasErr, targetErr)
			}
			err = validateLocalFile(filepath.Join(alias, "config"))
			if name == ".git" && err == nil {
				t.Fatal("physical Git metadata junction accepted")
			}
			if name == "src" && err != nil {
				t.Fatal("ordinary directory junction rejected", err)
			}
		})
	}
}

func TestWindowsJunctionFolderAndDownloadMetadataProtection(t *testing.T) {
	for _, name := range []string{".git", "src"} {
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			target := filepath.Join(root, name)
			if err := os.Mkdir(target, 0700); err != nil {
				t.Fatal(err)
			}
			alias := filepath.Join(root, "innocent")
			testfs.Junction(t, alias, target)
			resolved, _, folderErr := resolveFolder(alias)
			downloadErr := validateDownloadDirectory(alias)
			if name == ".git" {
				if folderErr == nil || downloadErr == nil {
					t.Fatal("metadata junction accepted", resolved, folderErr, downloadErr)
				}
			} else if folderErr != nil || downloadErr != nil {
				t.Fatal("ordinary junction rejected", folderErr, downloadErr)
			}
		})
	}
}
