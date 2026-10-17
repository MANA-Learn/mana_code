package workspace

import (
	"bytes"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"mana/internal/mayoi/review"
	"mana/internal/mayoi/vfs"
	"os"
	"sort"
	"strings"
	"syscall"
	"unicode/utf8"
)

// ReadReview shares the store lock with rollback. It reads the same session
// baseline as Diff, including committed, staged and untracked changes.
func (s *Store) ReadReview(v *Session) (string, []review.Input, string, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.readReview(v)
}
func (s *Store) readReview(v *Session) (string, []review.Input, string, error) {
	raw, err := Diff(v)
	if err != nil {
		return "", nil, "", err
	}
	tracked, err := Git(v.Dir, "diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--name-only", "-z", v.Base.Head, "--")
	if err != nil {
		return raw, nil, "", err
	}
	untracked, err := Git(v.Dir, "ls-files", "--others", "--exclude-standard", "-z")
	if err != nil {
		return raw, nil, "", err
	}
	paths := map[string]bool{}
	for _, p := range strings.Split(string(tracked)+string(untracked), "\x00") {
		if p != "" {
			paths[p] = true
		}
	}
	names := make([]string, 0, len(paths))
	for p := range paths {
		names = append(names, p)
	}
	sort.Strings(names)
	var out []review.Input
	total := 0
	hash := sha256.New()
	for index, p := range names {
		if index == 2000 {
			out = append(out, review.Input{Path: "[preview limit]", Note: "More than 2000 changed files; remaining files omitted"})
			break
		}
		in := review.Input{Path: p}
		base, ok := v.Base.Files[p]
		in.OldExists = ok
		if total+len(base.Data) > 8<<20 {
			out = append(out, review.Input{Path: p, Note: "Session text preview exceeds 8 MiB limit"})
			continue
		}
		path, e := safePath(v.Dir, p)
		if e != nil {
			in.Note = e.Error()
		} else {
			info, e := vfs.Lstat(path)
			in.NewExists = e == nil
			switch {
			case errors.Is(e, os.ErrNotExist):
			case e != nil:
				in.Note = e.Error()
			case !info.Mode().IsRegular():
				in.Note = "Non-regular file; text preview omitted"
			case info.Size() > 2<<20:
				in.Note = "File exceeds 2 MiB text preview limit"
			case total+int(info.Size())+len(base.Data) > 8<<20:
				in.Note = "Session text preview exceeds 8 MiB limit"
			default:
				data, readErr := readPreview(path)
				if readErr != nil {
					in.Note = readErr.Error()
				} else if len(data) > 2<<20 || len(base.Data) > 2<<20 {
					in.Note = "File exceeds 2 MiB text preview limit"
				} else if bytes.IndexByte(data, 0) >= 0 || bytes.IndexByte(base.Data, 0) >= 0 || !utf8.Valid(data) || !utf8.Valid(base.Data) {
					in.Note = "Binary or non-UTF-8 file; text preview omitted"
				} else if bytes.Count(data, []byte("\n")) > 20000 || bytes.Count(base.Data, []byte("\n")) > 20000 {
					in.Note = "File exceeds 20,000-line preview limit"
				} else {
					in.New = string(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
					total += len(data) + len(base.Data)
				}
			}
		}
		if in.Note == "" {
			if len(base.Data) > 2<<20 || bytes.Count(base.Data, []byte("\n")) > 20000 || !utf8.Valid(base.Data) || bytes.IndexByte(base.Data, 0) >= 0 {
				in.Note = "Base version is binary or too large; text preview omitted"
			} else {
				if !in.NewExists {
					total += len(base.Data)
				}
				in.Old = string(bytes.ReplaceAll(base.Data, []byte("\r\n"), []byte("\n")))
			}
		}
		out = append(out, in)
	}
	for _, in := range out {
		fmt.Fprintf(hash, "%q %q %q %q %v %v", in.Path, in.Old, in.New, in.Note, in.OldExists, in.NewExists)
	}
	return raw, out, fmt.Sprintf("%x", hash.Sum(nil)), nil
}

func readPreview(path string) ([]byte, error) {
	if vfs.IsRemote(path) {
		return vfs.ReadFileLimit(path, 2<<20)
	}
	f, e := os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	info, e := f.Stat()
	if e != nil {
		return nil, e
	}
	if !info.Mode().IsRegular() {
		return nil, fmt.Errorf("non-regular file; text preview omitted")
	}
	return io.ReadAll(io.LimitReader(f, (2<<20)+1))
}
