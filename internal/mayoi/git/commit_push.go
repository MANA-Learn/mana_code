// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned-commit adapter for Mayoi internal/git/git.go Push at
// 119343b4458453c0a52f9bce8238fc5903cd9eff; normal Push retains its behavior.
package git

import (
	"encoding/hex"
	"errors"
	"strings"
)

func (r *Repo) PushCommit(branch, head string) error {
	if len(head) != 40 && len(head) != 64 {
		return errors.New("push requires a full commit object ID")
	}
	if _, err := hex.DecodeString(head); err != nil {
		return errors.New("invalid commit object ID")
	}
	return r.push(branch, false, head)
}

// Respect configured fetch destinations rather than assuming origin/*.
// Git's own branch command writes the upstream configuration atomically.
func (r *Repo) pushTrackingRef(remote, branch string) (string, error) {
	out, err := r.run(nil, "config", "--get-all", "remote."+remote+".fetch")
	if err != nil {
		return "", err
	}
	source := "refs/heads/" + branch
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		spec := strings.TrimPrefix(strings.TrimSpace(line), "+")
		from, to, ok := strings.Cut(spec, ":")
		if !ok || strings.HasPrefix(from, "^") {
			continue
		}
		if before, after, wild := strings.Cut(from, "*"); wild {
			if !strings.HasPrefix(source, before) || !strings.HasSuffix(source, after) || len(source) < len(before)+len(after) {
				continue
			}
			middle := source[len(before) : len(source)-len(after)]
			to = strings.Replace(to, "*", middle, 1)
		} else if from != source {
			continue
		}
		if _, err := r.run(nil, "show-ref", "--verify", to); err == nil {
			return to, nil
		}
	}
	return "", errors.New("no configured fetched branch can be used as upstream")
}
