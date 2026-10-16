package workspace

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"mana/internal/mayoi/review"
	"os"
	"os/exec"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	SessionView  = "Session"
	UnstagedView = "Unstaged"
	StagedView   = "Staged"
)

// ReadLayers keeps the session-start review and Git's two staging boundaries
// distinct. All layers share the same store lock as hunk/group mutations.
func (s *Store) ReadLayers(v *Session) (string, map[string][]review.Input, string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	raw, session, _, e := s.readReview(v)
	if e != nil {
		return raw, nil, "", e
	}
	layers := map[string][]review.Input{SessionView: session}
	for _, view := range []string{UnstagedView, StagedView} {
		files, e := readLayer(v, view)
		if e != nil {
			return raw, nil, "", e
		}
		layers[view] = files
	}
	data, _ := json.Marshal(layers)
	hash := sha256.Sum256(data)
	return raw, layers, fmt.Sprintf("%x", hash), nil
}
func readLayer(v *Session, view string) ([]review.Input, error) {
	args := []string{"diff", "--no-ext-diff", "--no-textconv", "--no-renames", "--name-only", "-z"}
	if view == StagedView {
		args = append(args, "--cached", "HEAD")
	}
	args = append(args, "--")
	names, e := Git(v.Dir, args...)
	if e != nil {
		return nil, e
	}
	if view == UnstagedView {
		more, e := Git(v.Dir, "ls-files", "--others", "--exclude-standard", "-z")
		if e != nil {
			return nil, e
		}
		names = append(names, more...)
	}
	paths := map[string]bool{}
	for _, p := range strings.Split(string(names), "\x00") {
		if p != "" {
			paths[p] = true
		}
	}
	sorted := make([]string, 0, len(paths))
	for p := range paths {
		sorted = append(sorted, p)
	}
	sort.Strings(sorted)
	var out []review.Input
	total := 0
	for i, p := range sorted {
		if i >= 2000 {
			out = append(out, review.Input{Path: "[preview limit]", Note: "Remaining changed files omitted"})
			break
		}
		in := review.Input{Path: p}
		path, e := safePath(v.Dir, p)
		if e != nil {
			in.Note = e.Error()
			out = append(out, in)
			continue
		}
		oldSpec := ":" + p
		if view == StagedView {
			oldSpec = "HEAD:" + p
		}
		old, oldOK, err := gitText(v.Dir, oldSpec)
		if err != nil {
			in.Note = err.Error()
		}
		in.OldExists = oldOK
		var data []byte
		if view == StagedView {
			data, in.NewExists, err = gitText(v.Dir, ":"+p)
		} else {
			data, err = readPreview(path)
			in.NewExists = err == nil
			if err != nil && errors.Is(err, os.ErrNotExist) {
				err = nil
			}
		}
		if err != nil {
			in.Note = err.Error()
		}
		switch {
		case in.Note != "":
		case len(old) > 2<<20 || len(data) > 2<<20:
			in.Note = "File exceeds 2 MiB text preview limit"
		case total+len(old)+len(data) > 8<<20:
			in.Note = "Layer exceeds 8 MiB text preview limit"
		case bytes.IndexByte(old, 0) >= 0 || bytes.IndexByte(data, 0) >= 0 || !utf8.Valid(old) || !utf8.Valid(data):
			in.Note = "Binary or non-UTF-8 file"
		case bytes.Count(old, []byte("\n")) > 20000 || bytes.Count(data, []byte("\n")) > 20000:
			in.Note = "File exceeds 20,000-line preview limit"
		default:
			in.Old = normalize(old)
			in.New = normalize(data)
			total += len(old) + len(data)
		}
		out = append(out, in)
	}
	return out, nil
}
func normalize(b []byte) string { return strings.ReplaceAll(string(b), "\r\n", "\n") }
func gitText(dir, spec string) ([]byte, bool, error) {
	// Look up first: show failing must not be mistaken for a missing file.
	oid, e := Git(dir, "rev-parse", "--verify", "--quiet", spec)
	if e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && exit.ExitCode() == 1 {
			return nil, false, nil
		}
		return nil, false, e
	}
	id := strings.TrimSpace(string(oid))
	size, e := Git(dir, "cat-file", "-s", id)
	if e != nil {
		return nil, false, e
	}
	var n int64
	if _, e = fmt.Sscan(string(size), &n); e != nil {
		return nil, false, e
	}
	if n > 2<<20 {
		return nil, true, fmt.Errorf("Git version exceeds 2 MiB preview limit")
	}
	data, e := Git(dir, "cat-file", "blob", id)
	return data, true, e
}
