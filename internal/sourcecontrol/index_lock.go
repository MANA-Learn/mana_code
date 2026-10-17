package sourcecontrol

import (
	"bytes"
	"errors"
	"fmt"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/workspace"
	"os"
	"path/filepath"
)

type indexTransaction interface {
	temp() string
	prepare(image) error
	publish(image) error
	close() error
}

func lockIndex(r *git.Repo, mode uint32) (indexTransaction, error) {
	if e := r.Context().Err(); e != nil {
		return nil, e
	}
	index := filepath.Join(r.Dir, "index")
	if mode == 0 {
		mode = 0644
	}
	token := workspace.ID()
	if c, raw, ok := remote.Lookup(index); ok {
		tmp := raw + ".mana-" + token
		_, e := c.Run(nil, `test ! -L "$1" || exit 1
if test -e "$1"; then test -f "$1" || exit 1; fi
(set -C; printf '%s' "$3" > "$1.lock") || exit 1
if test -e "$2" || test -L "$2"; then test "$(cat "$1.lock")" != "$3" || rm -f -- "$1.lock"; exit 1; fi`, raw, tmp, token)
		if e != nil {
			return nil, fmt.Errorf("Git index busy or unavailable: %w", e)
		}
		return &sshIndex{c: c, index: raw, tmp: tmp, token: token, mode: mode}, nil
	}
	lock, e := os.OpenFile(index+".lock", os.O_CREATE|os.O_EXCL|os.O_RDWR, os.FileMode(mode))
	if e != nil {
		return nil, fmt.Errorf("Git index busy: %w", e)
	}
	info, e := lock.Stat()
	if e != nil {
		lock.Close()
		return nil, e
	}
	tx := &localIndex{index: index, tmp: index + ".mana-" + token, lock: lock, info: info, mode: mode}
	if _, e = os.Lstat(tx.tmp); !errors.Is(e, os.ErrNotExist) {
		lock.Close()
		if tx.owns() {
			os.Remove(index + ".lock")
		}
		return nil, errors.New("temporary index path already exists")
	}
	return tx, nil
}

type localIndex struct {
	index, tmp string
	lock       *os.File
	info       os.FileInfo
	mode       uint32
	published  bool
	tempOwned  bool
}

func (t *localIndex) temp() string { return t.tmp }
func (t *localIndex) owns() bool {
	info, e := os.Lstat(t.index + ".lock")
	return e == nil && info.Mode().IsRegular() && os.SameFile(info, t.info)
}
func (t *localIndex) prepare(i image) error {
	if !t.owns() {
		return errors.New("Git index lock ownership changed")
	}
	if !i.Exists {
		if _, e := os.Lstat(t.tmp); !os.IsNotExist(e) {
			return errors.New("temporary index path already exists")
		}
		t.tempOwned = true
		return nil
	}
	f, e := os.OpenFile(t.tmp, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	t.tempOwned = true
	_, e = f.Write(i.Data)
	closed := f.Close()
	if e != nil {
		return e
	}
	return closed
}
func (t *localIndex) publish(i image) error {
	if !t.owns() {
		return errors.New("Git index lock ownership changed")
	}
	if !i.Exists {
		if e := os.Remove(t.index); e != nil && !os.IsNotExist(e) {
			return e
		}
		return nil
	}
	if e := t.lock.Truncate(0); e != nil {
		return e
	}
	if _, e := t.lock.Seek(0, 0); e != nil {
		return e
	}
	if _, e := t.lock.Write(i.Data); e != nil {
		return e
	}
	if e := t.lock.Chmod(os.FileMode(t.mode)); e != nil {
		return e
	}
	if e := t.lock.Sync(); e != nil {
		return e
	}
	if e := t.lock.Close(); e != nil {
		return e
	}
	if !t.owns() {
		return errors.New("Git index lock ownership changed")
	}
	if e := os.Rename(t.index+".lock", t.index); e != nil {
		return e
	}
	t.published = true
	return nil
}
func (t *localIndex) close() error {
	t.lock.Close()
	if !t.published && !t.owns() {
		return errors.New("Git index lock replaced; external lock left intact")
	}
	// Random transaction paths were exclusively reserved beside this index.
	if t.tempOwned {
		os.Remove(t.tmp)
		os.Remove(t.tmp + ".lock")
	}
	if !t.published {
		return os.Remove(t.index + ".lock")
	}
	return nil
}

type sshIndex struct {
	c                 *remote.Conn
	index, tmp, token string
	mode              uint32
}

func (t *sshIndex) temp() string { return remote.Path(t.c.Host, t.tmp) }
func (t *sshIndex) prepare(i image) error {
	if !i.Exists {
		return nil
	}
	_, e := t.c.Run(bytes.NewReader(i.Data), `test "$(cat "$1.lock" 2>/dev/null)" = "$3" || exit 1
(set -C; cat > "$2")`, t.index, t.tmp, t.token)
	return e
}
func (t *sshIndex) publish(i image) error {
	if !i.Exists {
		_, e := t.c.Run(nil, `test "$(cat "$1.lock" 2>/dev/null)" = "$2" && rm -f -- "$1"`, t.index, t.token)
		return e
	}
	_, e := t.c.Run(bytes.NewReader(i.Data), `test "$(cat "$1.lock" 2>/dev/null)" = "$3" || exit 1
(set -C; cat > "$2.publish") && chmod "$4" "$2.publish" || exit 1
test "$(cat "$1.lock" 2>/dev/null)" = "$3" && mv -f -- "$2.publish" "$1"`, t.index, t.tmp, t.token, fmt.Sprintf("%o", t.mode))
	return e
}
func (t *sshIndex) close() error {
	_, e := t.c.Run(nil, `test "$(cat "$1.lock" 2>/dev/null)" = "$3" || exit 1
rm -f -- "$2" "$2.lock" "$2.publish" "$1.lock"`, t.index, t.tmp, t.token)
	if e != nil {
		return fmt.Errorf("owned SSH index lock %s and temporary index %s need inspection: %w", remote.Display(remote.Path(t.c.Host, t.index+".lock")), remote.Display(t.temp()), e)
	}
	return nil
}
