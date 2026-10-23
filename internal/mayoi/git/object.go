// Copyright (c) 2026 MANA-Learn contributors
// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Bounded blob IO is MANA's implementation. The submodule representation
// reuses pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff git.go Show.
package git

import (
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
)

// ReadObject is MANA's shared bounded blob reader, extracted from
// internal/workspace/layers.go gitText. Resolve first, then read by immutable
// object ID; callers provide their own protected or cancellable Git runner.
func ReadObject(run func([]byte, ...string) ([]byte, error), spec string, limit int64) ([]byte, bool, error) {
	if limit <= 0 {
		return nil, false, errors.New("invalid Git preview limit")
	}
	oid, e := run(nil, "rev-parse", "--verify", "--quiet", spec)
	if e != nil {
		var exit *exec.ExitError
		if errors.As(e, &exit) && exit.ExitCode() == 1 {
			return nil, false, nil
		}
		return nil, false, e
	}
	id := strings.TrimSpace(string(oid))
	size, e := run(nil, "cat-file", "-s", id)
	if e != nil {
		return nil, false, e
	}
	n, e := strconv.ParseInt(strings.TrimSpace(string(size)), 10, 64)
	if e != nil {
		return nil, false, e
	}
	if n < 0 {
		return nil, true, errors.New("invalid Git object size")
	}
	if n > limit {
		if limit == 2<<20 {
			return nil, true, fmt.Errorf("Git version exceeds 2 MiB preview limit")
		}
		return nil, true, fmt.Errorf("Git version exceeds %d-byte preview limit", limit)
	}
	data, e := run(nil, "cat-file", "blob", id)
	return data, true, e
}

// ReadBlob reads a commit's file, or the index when rev is empty, with the
// repository owner's cancellation context and the caller's byte limit.
func (r *Repo) ReadBlob(rev, path string, limit int64) ([]byte, bool, error) {
	spec := rev + ":" + r.Rel(path)
	if rev == "" {
		spec = ":0:" + r.Rel(path)
	}
	// Keep the immutable ID selected by ReadObject. A gitlink names a commit,
	// often stored only in the submodule, so reading it as a blob fails. Reuse
	// pinned Mayoi Show's gitlink/subproject representation only when the mode
	// lookup still describes that same ID; never follow a moved index/ref.
	var resolved string
	run := func(data []byte, args ...string) ([]byte, error) {
		out, err := r.run(data, args...)
		if err == nil && len(args) > 0 && args[0] == "rev-parse" {
			resolved = strings.TrimSpace(string(out))
		}
		return out, err
	}
	data, exists, err := ReadObject(run, spec, limit)
	if err != nil && limit > 0 && resolved != "" && r.gitlink(rev, path) == resolved {
		text := []byte(subproject(resolved, false))
		if int64(len(text)) > limit {
			return nil, true, fmt.Errorf("Git version exceeds %d-byte preview limit", limit)
		}
		return text, true, nil
	}
	return data, exists, err
}
