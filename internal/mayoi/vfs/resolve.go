package vfs

import (
	"errors"
	"mana/internal/mayoi/remote"
	"path"
	"path/filepath"
	"strings"
)

func RemoteWithin(root, p string) bool {
	if !remote.Within(root, p) {
		return false
	}
	host, base, ok := remote.Split(root)
	peer, rp, yes := remote.Split(p)
	if !ok || !yes || host != peer {
		return false
	}
	rel, e := filepath.Rel(filepath.FromSlash(base), filepath.FromSlash(rp))
	if e != nil || !filepath.IsLocal(rel) {
		return false
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(part, ".git") {
			return false
		}
	}
	return true
}

// ResolveUnder validates the host's POSIX namespace, never a local Windows path.
func ResolveUnder(root, p string, missing bool) (string, error) {
	if !remote.Within(root, p) {
		return "", errors.New("path leaves remote workspace")
	}
	c, base, ok := remote.Lookup(root)
	if !ok {
		return "", errors.New("not a remote workspace")
	}
	host, rp, ok := remote.Split(p)
	if !ok || host != c.Host {
		return "", errors.New("path belongs to another host")
	}
	rel, e := filepath.Rel(filepath.FromSlash(base), filepath.FromSlash(rp))
	if e != nil || !filepath.IsLocal(rel) {
		return "", errors.New("path leaves remote workspace")
	}
	for _, part := range strings.Split(filepath.ToSlash(rel), "/") {
		if strings.EqualFold(part, ".git") {
			return "", errors.New("Git metadata is protected")
		}
	}
	script := `base=$1; file=$2; missing=$3
test -d "$base" || exit 1
actual=$(cd -- "$base" && pwd -P) || exit 1
test "$actual" = "$base" || { echo 'redirected remote workspace' >&2; exit 1; }
parent=$file
while test "$parent" != "$base"; do
 test ! -L "$parent" || { echo 'remote symlink refused' >&2; exit 1; }
 parent=${parent%/*}; test -n "$parent" || exit 1
done
if test "$missing" != yes; then test -f "$file" || { echo 'remote file is missing or not regular' >&2; exit 1; }; fi
printf '%s' "$file"`
	flag := "no"
	if missing {
		flag = "yes"
	}
	_, e = c.Run(nil, script, base, path.Clean(rp), flag)
	if e != nil {
		return "", e
	}
	return remote.Path(host, rp), nil
}
