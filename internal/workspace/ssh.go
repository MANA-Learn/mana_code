package workspace

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

func (s *Store) sessionDir(project, id string) string {
	if c, _, ok := remote.Lookup(project); ok {
		key := sha256.Sum256([]byte(s.Root))
		return remote.Path(c.Host, path.Join(c.Info().Home, ".cache/mana-code", fmt.Sprintf("%x", key[:8]), "worktrees", id))
	}
	return filepath.Join(s.Root, "worktrees", id)
}
func (s *Store) ownedSSH(v *Session) error {
	if v.ID == "" || strings.ContainsAny(v.ID, "/\\.") || remote.HostOf(v.Dir) != remote.HostOf(v.Project) || v.Dir != s.sessionDir(v.Project, v.ID) {
		return errors.New("remote session is not managed by this store")
	}
	root, e := Root(v.Dir)
	if e != nil {
		return e
	}
	if root != v.Dir {
		return errors.New("remote worktree root changed")
	}
	c, rp, _ := remote.Lookup(v.Dir)
	if _, e = c.Run(nil, `test "$(cd -- "$1" && pwd -P)" = "$1"`, rp); e != nil {
		return e
	}
	if _, e = Git(v.Dir, "symbolic-ref", "-q", "HEAD"); e == nil {
		return errors.New("remote session switched to a named branch")
	}
	return nil
}
func remoteGit(dir string, stdin []byte, index string, args ...string) ([]byte, error) {
	c, rp, _ := remote.Lookup(dir)
	if index != "" {
		if host, raw, ok := remote.Split(index); ok {
			if host != c.Host {
				return nil, errors.New("index belongs to another host")
			}
			index = raw
		}
	}
	argv := append([]string{rp, index}, args...)
	return c.Run(bytes.NewReader(stdin), `dir=$1; idx=$2; shift 2
cd -- "$dir" || exit 1
unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE GIT_COMMON_DIR GIT_OBJECT_DIRECTORY GIT_ALTERNATE_OBJECT_DIRECTORIES
GIT_TERMINAL_PROMPT=0; GIT_OPTIONAL_LOCKS=0; export GIT_TERMINAL_PROMPT GIT_OPTIONAL_LOCKS
if test -n "$idx"; then GIT_INDEX_FILE=$idx; export GIT_INDEX_FILE; fi
exec git -c core.quotepath=false -c color.ui=false "$@"`, argv...)
}
func fileWrite(p string, b []byte, mode os.FileMode) error {
	_, e := vfs.WriteFile(p, b, mode)
	return e
}
func fileRemove(p string) error {
	if c, rp, ok := remote.Lookup(p); ok {
		_, e := c.Run(nil, `test ! -d "$1" && rm -f -- "$1"`, rp)
		return e
	}
	return os.Remove(p)
}
func fileChmod(p string, mode os.FileMode) error {
	if c, rp, ok := remote.Lookup(p); ok {
		_, e := c.Run(nil, `chmod "$1" "$2"`, fmt.Sprintf("%o", mode.Perm()), rp)
		return e
	}
	return os.Chmod(p, mode)
}

func (s *Store) applySSHHunk(v *Session, p HunkPreview) (result error) {
	if e := s.ownedSSH(v); e != nil {
		return e
	}
	if e := sessionOperationIdle(v); e != nil {
		return e
	}
	c, _, _ := remote.Lookup(v.Dir)
	dir, e := Git(v.Dir, "rev-parse", "--absolute-git-dir")
	if e != nil {
		return e
	}
	index := path.Join(strings.TrimSpace(string(dir)), "index")
	token := ID()
	temp := index + ".mana-" + token
	// OpenSSH requests may disconnect between commands. A token identifies only
	// our lock; reconnect cleanup must never remove another Git writer's lock.
	_, e = c.Run(nil, `test -f "$1" && test ! -L "$1" || exit 1
(set -C; printf '%s' "$3" > "$1.lock") || exit 1
cp "$1" "$2" || { rm -f "$1.lock"; exit 1; }`, index, temp, token)
	if e != nil {
		return fmt.Errorf("remote index busy or unavailable: %w", e)
	}
	defer func() {
		_, cleanup := c.Run(nil, `if test "$(cat "$1.lock" 2>/dev/null)" = "$3"; then rm -f "$2" "$2.lock" "$2.publish" "$1.lock"; fi`, index, temp, token)
		if cleanup != nil {
			result = fmt.Errorf("SSH lock cleanup incomplete (%v); check owned lock %s.lock and temporary index %s; local checkpoints %s: %v", cleanup, index, temp, filepath.Join(s.Root, "checkpoints"), result)
		}
	}()
	cur, e := captureIndex(v.Dir, temp)
	if e != nil {
		return e
	}
	if digest(cur) != p.Digest {
		return errors.New("remote files, HEAD or index changed since preview")
	}
	text, e := s.hunkText(v, cur, p.Request)
	if e != nil {
		return e
	}
	after := cur
	if p.Request.Action == "Revert" {
		after.Files = map[string]File{}
		for k, f := range cur.Files {
			after.Files[k] = f
		}
		f := after.Files[p.Request.Path]
		f.Data = text
		after.Files[p.Request.Path] = f
		if p.Request.Whole {
			f, exists, err := wholeFileTarget(v, cur, p.Request)
			if err != nil {
				return err
			}
			if exists {
				after.Files[p.Request.Path] = f
			} else {
				delete(after.Files, p.Request.Path)
			}
		}
	} else {
		run := func(b []byte, args ...string) ([]byte, error) { return gitInput(v.Dir, b, temp, args...) }
		if e = prepareFileIndex(run, p.Request, text); e != nil {
			return e
		}
		tree, e := run(nil, "write-tree")
		if e != nil {
			return e
		}
		after.Index = strings.TrimSpace(string(tree))
	}
	latest, e := captureIndex(v.Dir, temp)
	if e != nil {
		return e
	}
	latest.Index = cur.Index
	if digest(latest) != p.Digest {
		return errors.New("remote working files changed during preparation")
	}
	if e = s.ownedSSH(v); e != nil {
		return e
	}
	if e = sessionOperationIdle(v); e != nil {
		return e
	}
	backup, e := s.saveHunkCheckpoint(v, cur, after)
	if e != nil {
		return e
	}
	if p.Request.Action == "Revert" {
		target, e := safePath(v.Dir, p.Request.Path)
		if e != nil {
			return e
		}
		if p.Request.Whole {
			return writeWholeTarget(target, after.Files, p.Request.Path)
		}
		return fileWrite(target, text, os.FileMode(cur.Files[p.Request.Path].Mode))
	}
	_, e = c.Run(nil, `test "$(cat "$1.lock" 2>/dev/null)" = "$3" || exit 1
cp "$2" "$2.publish" && mv -f "$2.publish" "$1"`, index, temp, token)
	if e != nil {
		return fmt.Errorf("remote hunk failed; local recovery checkpoint %s; owned lock %s.lock: %w", backup, index, e)
	}
	return nil
}
