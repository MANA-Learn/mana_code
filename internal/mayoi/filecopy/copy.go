// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Extracted from Mayoi cmd/mayoi/filecopy.go transferInto through copyEntry
// at 119343b4458453c0a52f9bce8238fc5903cd9eff. See UPSTREAM.md.
package filecopy

import (
	"errors"
	"fmt"
	"io"
	"mana/internal/mayoi/remote"
	"mana/internal/physicalpath"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
)

// Into copies in input order using unused destination names. Partial results
// are returned on error; source files and existing destinations are retained.
func Into(srcs []string, dir string, p *remote.Progress) ([]string, error) {
	return transferInto(srcs, dir, p)
}
func transferInto(srcs []string, dir string, p *remote.Progress) ([]string, error) {
	c, rdir, remoteDir := remote.Lookup(dir)
	if !remoteDir {
		var out []string
		for _, src := range srcs {
			to, err := fetchInto(src, dir, p)
			if err != nil {
				return out, err
			}
			out = append(out, to)
		}
		return out, nil
	}
	got, err := toHost(c, srcs, rdir, p)
	return hostPaths(c, got), err
}

// toHost copies files of this machine or of hosts into the folder rdir of
// c's host, and returns where they went there. With rdir "", those of
// other machines go to a temporary folder of the host, as for a program
// there to read them, and those of the host stay where they are.
func toHost(c *remote.Conn, srcs []string, rdir string, p *remote.Progress) ([]string, error) {
	// The paths come back in the order of srcs: same and local hold the
	// places of theirs.
	got := make([]string, len(srcs))
	var local, same []string
	var localAt, sameAt []int
	var stage string
	defer func() {
		if stage != "" {
			os.RemoveAll(stage)
		}
	}()
	done := func() []string {
		return slices.DeleteFunc(got, func(p string) bool { return p == "" })
	}
	for i, src := range srcs {
		sc, rp, ok := remote.Lookup(src)
		switch {
		case !ok:
			local, localAt = append(local, src), append(localAt, i)
		case sc == c && rdir == "":
			got[i] = rp
		case sc == c:
			same, sameAt = append(same, rp), append(sameAt, i)
		default:
			// From another host, by way of this machine.
			if stage == "" {
				var err error
				if stage, err = os.MkdirTemp("", "mana-paste-"); err != nil {
					return nil, err
				}
			}
			to, err := fetchInto(src, stage, p)
			if err != nil {
				return nil, err
			}
			local, localAt = append(local, to), append(localAt, i)
		}
	}
	if len(same) > 0 {
		out, err := c.CopyOnHost(same, rdir, p)
		for k, rp := range out {
			got[sameAt[k]] = rp
		}
		if err != nil {
			return done(), err
		}
	}
	if len(local) > 0 {
		out, err := c.Upload(local, rdir, p)
		for k, rp := range out {
			got[localAt[k]] = rp
		}
		if err != nil {
			return done(), err
		}
	}
	return done(), nil
}

func hostPaths(c *remote.Conn, rps []string) []string {
	out := make([]string, len(rps))
	for i, rp := range rps {
		out[i] = remote.Path(c.Host, rp)
	}
	return out
}

// fetchInto copies a file or folder, of this machine or of a host, into
// the folder dir of this machine, under a name of its own there. One of a
// host lands beside first, and takes its name once it all arrived.
func fetchInto(src, dir string, p *remote.Progress) (string, error) {
	c, rp, ok := remote.Lookup(src)
	if !ok {
		return copyInto(src, dir)
	}
	stage, err := os.MkdirTemp(dir, ".mana-paste-")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(stage)
	name := path.Base(rp)
	at := filepath.Join(stage, name)
	if err := c.Download(rp, at, p); err != nil {
		return "", err
	}
	info, err := os.Lstat(at)
	if err != nil {
		return "", err
	}
	to := freeName(dir, name, info.IsDir())
	return to, os.Rename(at, to)
}

// copyInto copies the file or folder at src into dir, under a name of
// its own there, and returns where it went.
func copyInto(src, dir string) (string, error) {
	info, err := os.Lstat(src)
	if err != nil {
		return "", err
	}
	if info.IsDir() && (dir == src || strings.HasPrefix(dir, src+string(filepath.Separator))) {
		return "", errors.New("a folder cannot be pasted into itself")
	}
	if info.IsDir() {
		// Destination directories can be aliases of the source (junctions on
		// Windows included). A lexical comparison alone can recurse forever.
		realSource, err := physicalpath.Resolve(src)
		if err != nil {
			return "", err
		}
		realDir, err := physicalpath.Resolve(dir)
		if err != nil {
			return "", err
		}
		rel, err := filepath.Rel(realSource, realDir)
		if err == nil && (rel == "." || rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)) {
			return "", errors.New("a folder cannot be pasted into itself through an alias")
		}
	}
	to := freeName(dir, filepath.Base(src), info.IsDir())
	return to, copyEntry(src, to)
}

// freeName is name in dir, or, when that is taken, "name copy", then
// "name copy 2" and on, before the extension of a file, as the Finder
// names them.
func freeName(dir, name string, isDir bool) string {
	path := filepath.Join(dir, name)
	if _, err := os.Lstat(path); err != nil {
		return path
	}
	stem, ext := name, ""
	if e := filepath.Ext(name); !isDir && e != name {
		stem, ext = strings.TrimSuffix(name, e), e
	}
	for n := 1; ; n++ {
		suffix := " copy"
		if n > 1 {
			suffix = fmt.Sprintf(" copy %d", n)
		}
		path = filepath.Join(dir, stem+suffix+ext)
		if _, err := os.Lstat(path); err != nil {
			return path
		}
	}
}

// copyEntry copies a file, a link or a folder with all it has, keeping
// their modes.
func copyEntry(src, dst string) error {
	info, err := os.Lstat(src)
	if err != nil {
		return err
	}
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		target, err := os.Readlink(src)
		if err != nil {
			return err
		}
		return os.Symlink(target, dst)
	case info.IsDir():
		if err := os.Mkdir(dst, info.Mode().Perm()); err != nil {
			return err
		}
		entries, err := os.ReadDir(src)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := copyEntry(filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())); err != nil {
				return err
			}
		}
		return nil
	}
	if !info.Mode().IsRegular() {
		return errors.New("only files, folders and symbolic links can be copied")
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}
