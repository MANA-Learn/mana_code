// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Creates and verifies isolated resource-test worktrees; never opens user repos.
package main

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io/fs"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

type record struct {
	Source, Active, Peer, State string
	SourceBefore, PeerBefore    workspace.Snapshot
	SourceIndex, PeerIndex      string
	ActiveHead, ActiveIndex     string
	SeedRoot                    string            `json:",omitempty"`
	SeedFiles                   map[string]string `json:",omitempty"`
}

// Read-only, explicit source allowlist. Never copies Git metadata, state,
// build outputs or local configuration into the private test repository.
func seedProject(from, to string) (map[string]string, error) {
	files := map[string]string{}
	var total int
	for _, top := range []string{"cmd", "internal"} {
		err := filepath.WalkDir(filepath.Join(from, top), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if d.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("seed symlink rejected: %s", path)
			}
			if d.IsDir() || filepath.Ext(path) != ".go" {
				return nil
			}
			info, err := d.Info()
			if err != nil {
				return err
			}
			if !info.Mode().IsRegular() || info.Size() > 1<<20 {
				return fmt.Errorf("unsupported seed file: %s", path)
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			total += len(b)
			if total > 32<<20 {
				return fmt.Errorf("seed exceeds 32 MiB")
			}
			rel, err := filepath.Rel(from, path)
			if err != nil {
				return err
			}
			files[filepath.ToSlash(rel)] = fmt.Sprintf("%x", sha256.Sum256(b))
			if to != "" {
				dest := filepath.Join(to, "project", rel)
				if err := os.MkdirAll(filepath.Dir(dest), 0700); err != nil {
					return err
				}
				return os.WriteFile(dest, b, 0600)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("empty project seed")
	}
	return files, nil
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
func git(root string, args ...string) []byte { b, e := workspace.Git(root, args...); must(e); return b }
func index(root string) string {
	p := strings.TrimSpace(string(git(root, "rev-parse", "--git-path", "index")))
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	b, e := os.ReadFile(p)
	must(e)
	return fmt.Sprintf("%x", sha256.Sum256(b))
}
func main() {
	if len(os.Args) != 3 && !(len(os.Args) == 4 && os.Args[1] == "create") {
		panic("create fixture.json [project-root] | check|check-pristine fixture.json")
	}
	if os.Args[1] != "create" && os.Args[1] != "check" && os.Args[1] != "check-pristine" {
		panic("unknown fixture action")
	}
	path, pathErr := filepath.Abs(os.Args[2])
	must(pathErr)
	if os.Args[1] == "create" {
		base := filepath.Dir(path)
		if _, err := os.Stat(base); !os.IsNotExist(err) {
			panic("fixture parent must be a new directory")
		}
		r := record{Source: filepath.Join(base, "source"), State: filepath.Join(base, "state")}
		must(os.MkdirAll(r.Source, 0700))
		if len(os.Args) == 4 {
			r.SeedRoot, pathErr = filepath.Abs(os.Args[3])
			must(pathErr)
			r.SeedFiles, pathErr = seedProject(r.SeedRoot, r.Source)
			must(pathErr)
		}
		git(r.Source, "init", "-b", "main")
		for i := 0; i < 8; i++ {
			text := "// RESOURCE-SOAK-BASE\npackage soak\n" + strings.Repeat("// fixed-size source content\n", 256)
			must(os.WriteFile(filepath.Join(r.Source, fmt.Sprintf("file%d.go", i)), []byte(text), 0600))
		}
		git(r.Source, "add", ".")
		git(r.Source, "-c", "user.name=Resource test", "-c", "user.email=resource@local", "commit", "-m", "baseline")
		must(os.WriteFile(filepath.Join(r.Source, "private-note.txt"), []byte("Preserve my uncommitted source note.\n"), 0600))
		s, e := workspace.New(r.State)
		must(e)
		a, e := s.Create(r.Source, "Active resource fixture")
		must(e)
		b, e := s.Create(r.Source, "Untouched peer")
		must(e)
		r.Active, r.Peer = a.Dir, b.Dir
		r.SourceBefore, e = workspace.Capture(r.Source)
		must(e)
		r.PeerBefore, e = workspace.Capture(r.Peer)
		must(e)
		r.SourceIndex = index(r.Source)
		r.PeerIndex = index(r.Peer)
		r.ActiveHead = strings.TrimSpace(string(git(r.Active, "rev-parse", "HEAD")))
		r.ActiveIndex = index(r.Active)
		data, e := json.MarshalIndent(r, "", "  ")
		must(e)
		must(os.WriteFile(path, data, 0600))
		return
	}
	var r record
	b, e := os.ReadFile(path)
	must(e)
	must(json.Unmarshal(b, &r))
	if r.SeedRoot != "" {
		files, err := seedProject(r.SeedRoot, "")
		must(err)
		if !reflect.DeepEqual(files, r.SeedFiles) {
			panic("original project seed changed")
		}
	}
	source, e := workspace.Capture(r.Source)
	must(e)
	peer, e := workspace.Capture(r.Peer)
	must(e)
	if !reflect.DeepEqual(source, r.SourceBefore) || !reflect.DeepEqual(peer, r.PeerBefore) || index(r.Source) != r.SourceIndex || index(r.Peer) != r.PeerIndex {
		panic("source or peer changed")
	}
	if index(r.Active) != r.ActiveIndex || strings.TrimSpace(string(git(r.Active, "rev-parse", "HEAD"))) != r.ActiveHead {
		panic("active session HEAD/index changed")
	}
	if os.Args[1] == "check-pristine" {
		// These two fixture worktrees are created from the same source snapshot.
		// Terminal-only loads have no intentional file writes, unlike editor soaks.
		active, err := workspace.Capture(r.Active)
		must(err)
		if !reflect.DeepEqual(active, r.PeerBefore) {
			panic("active session differs from the fixture's initial peer snapshot")
		}
		fmt.Println("Active content also matches the pristine peer baseline")
	}
	fmt.Println("Source and peer HEAD/index/files preserved")
}
