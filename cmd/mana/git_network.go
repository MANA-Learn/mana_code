// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Network actions use Mayoi internal/git/git.go Fetch/Pull/Push at
// 119343b4458453c0a52f9bce8238fc5903cd9eff, with MANA workspace guards.
package main

import (
	"errors"
	"mana/internal/mayoi/git"
)

func (a *application) gitNetwork(action string) {
	f := a.fileSpace()
	if f == nil || a.busy || f.closed || !sshOnline(f.root) {
		return
	}
	g := f.sourceControl()
	r := g.repo
	if action == "Pull" && !a.repositoryWriteAllowed(f, r) {
		a.status = "Save repository buffers and stop its agent before Pull; managed sessions stay detached."
		return
	}
	// Pull may affect sibling folders. The action discloses the repository in
	// the SCM toolbar, and locks buffers throughout that repository.
	var scope *fileWorkspace
	manager := a.sourceIndexManager()
	if action == "Pull" {
		scope = &fileWorkspace{root: r.Root}
		a.lockSourceIndex(scope, true)
	}
	a.job(action+"…", func() (func(), error) {
		var e error
		if r == nil {
			r, e = git.OpenContext(g.ctx, f.root)
		}
		if e == nil {
			switch action {
			case "Fetch":
				e = r.Fetch()
			case "Pull":
				if r.InProgress() != "" {
					e = errors.New("finish or abort the current Git operation before Pull")
				} else {
					_, e = manager.Pull(r)
				}
			case "Push":
				var branch string
				_, branch, e = r.HeadAndBranch()
				if e == nil && branch == "" {
					e = errors.New("a detached session cannot push a branch; open the source folder")
				}
				if e == nil {
					var upstream bool
					upstream, e = r.HasUpstream()
					if e == nil {
						e = r.Push(branch, upstream)
					}
				}
			}
		}
		return func() {
			if scope != nil {
				a.lockSourceIndex(scope, false)
			}
			if r != nil {
				a.refreshRepositoryViews(r.Root)
			}
			if e != nil {
				a.reportError(action + ": " + e.Error())
			} else {
				a.status = action + " complete"
			}
		}, nil
	})
}
