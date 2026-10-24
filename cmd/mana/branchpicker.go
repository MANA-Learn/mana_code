// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from Mayoi cmd/mayoi/branchpicker.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA binds the picker to
// its workspace, locks repository-wide buffers and preserves detached sessions.
package main

import (
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/git"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/workspace"
	"mana/internal/sourcecontrol"
	"slices"
	"strings"
)

type branchPicker struct {
	f                   *fileWorkspace
	repo                *git.Repo
	open, loading       bool
	query, current, err string
	sel                 int
	branches            []git.Branch
	names               []string
}

func (a *application) managedRepository(root string) bool {
	for _, s := range a.sessions {
		if sourcecontrol.WithinScope(s.data.Dir, root) {
			return true
		}
	}
	return false
}

func (a *application) repositoryWriteAllowed(f *fileWorkspace, r *git.Repo) bool {
	if f == nil || r == nil || a.managedRepository(r.Root) {
		return false
	}
	// Reuse all opening/saving/dirty/running guards over the entire repository,
	// including buffers in other opened subfolders.
	scope := &fileWorkspace{root: r.Root}
	return !f.closed && a.sourceIndexAllowed(scope)
}

func (a *application) openBranchPicker() {
	f := a.fileSpace()
	if f == nil || a.busy {
		return
	}
	b := &branchPicker{f: f, open: true, loading: true}
	a.branches = b
	ctx := f.sourceControl().ctx
	go func() {
		r, e := git.OpenContext(ctx, f.root)
		var bs []git.Branch
		var current string
		if e == nil {
			_, current, e = r.HeadAndBranch()
		}
		if e == nil {
			bs, e = r.BranchList()
		}
		a.post(func() {
			if a.branches != b || !b.open || f.closed {
				return
			}
			b.loading = false
			if e != nil {
				b.err = e.Error()
				return
			}
			b.repo, b.current = r, current
			locals := map[string]bool{}
			for _, branch := range bs {
				if !branch.Remote {
					locals[branch.Name] = true
				}
			}
			b.branches = slices.DeleteFunc(bs, func(br git.Branch) bool { _, short, _ := strings.Cut(br.Name, "/"); return br.Remote && locals[short] })
			slices.SortStableFunc(b.branches, func(x, y git.Branch) int {
				if !x.Remote && x.Name == current {
					return -1
				}
				if !y.Remote && y.Name == current {
					return 1
				}
				return 0
			})
			for _, branch := range b.branches {
				b.names = append(b.names, branch.Name)
			}
		})
	}()
}

func validBranch(name string) bool {
	return name != "" && !strings.ContainsAny(name, " ~^:?*[\\") && !strings.HasPrefix(name, "-")
}
func branchNameExists(names []string, name string) bool {
	for _, n := range names {
		_, short, _ := strings.Cut(n, "/")
		if n == name || short == name {
			return true
		}
	}
	return false
}

func (a *application) chooseBranch(b *branchPicker, name string, create bool) {
	if a.branches != b || !b.open || !a.repositoryWriteAllowed(b.f, b.repo) {
		a.status = "Save repository buffers and stop its agent before switching; managed sessions stay detached."
		return
	}
	b.open = false
	scope := &fileWorkspace{root: b.repo.Root}
	a.lockSourceIndex(scope, true)
	m := a.sourceIndexManager()
	a.job("Switching branch…", func() (func(), error) {
		p, e := m.PreviewBranch(b.repo, name, create)
		if e == nil {
			_, e = m.SwitchBranch(b.repo, p)
		}
		return func() {
			a.lockSourceIndex(scope, false)
			a.refreshRepositoryViews(b.repo.Root)
			if e != nil {
				a.reportError("Switch branch: " + e.Error())
			} else {
				a.status = "Switched to " + name
			}
		}, nil
	})
}

func (a *application) refreshRepositoryViews(root string) {
	for _, f := range a.files {
		if sourcecontrol.WithinScope(root, f.root) {
			f.invalidateBlame()
			f.invalidateEditorChanges()
		}
		if sourcecontrol.WithinScope(root, f.root) && f.scm != nil {
			f.scm.stale, f.scm.forceHistory = true, true
		}
	}
}

func (a *application) branchPickerView(c *ui.Context) {
	b := a.branches
	if b == nil || !b.open {
		return
	}
	results := workspace.Fuzzy(b.names, strings.TrimSpace(b.query), 200)
	if strings.TrimSpace(b.query) == "" {
		results = nil
		for i := range b.names {
			results = append(results, workspace.Match{Index: i})
		}
	}
	name := strings.TrimSpace(b.query)
	create := !b.loading && validBranch(name) && !branchNameExists(b.names, name)
	n := len(results)
	if create {
		n++
	}
	b.sel = max(0, min(b.sel, n-1))
	allowed := a.repositoryWriteAllowed(b.f, b.repo)
	choose := func(i int) {
		if i == len(results) && create {
			a.chooseBranch(b, name, true)
			return
		}
		if i < 0 || i >= len(results) {
			return
		}
		br := b.branches[results[i].Index]
		n := br.Name
		if br.Remote {
			_, n, _ = strings.Cut(n, "/")
		}
		a.chooseBranch(b, n, false)
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(.9))
		if a.escapeOverlay(back) {
			a.cancelCommandMacro()
			b.open = false
		}
		back.Children(func() {
			ui.Column(c).Width(640).MaxWidthPercent(94).MaxHeightPercent(85).Padding(12).Gap(8).Background(panel).Border(1, a.pal.Border).Radius(10).Role(ui.RoleDialog).Label(a.tr("Branch Picker")).Children(func() {
				in := a.textInput(c, &b.query).Label(a.tr("Switch Branch")).Placeholder(a.tr("Find a branch, or type a name to create")).AutoFocus()
				if in.Changed() {
					b.sel = 0
				}
				if a.defaultShortcut(in, "picker.next", 0, ui.KeyDown) {
					b.sel = min(b.sel+1, n-1)
				}
				if a.defaultShortcut(in, "picker.previous", 0, ui.KeyUp) {
					b.sel = max(b.sel-1, 0)
				}
				if in.Submitted() {
					choose(b.sel)
				}
				if b.repo != nil {
					ui.Text(c, a.tr("Entire repository: ")+remote.Display(b.repo.Root)).FontSize(11).SingleLine().Tooltip(remote.Display(b.repo.Root))
					if a.managedRepository(b.repo.Root) {
						ui.Text(c, a.tr("Agent sessions stay detached. Switch branches in the source folder.")).FontSize(11).TextColor(amber)
					}
				}
				if b.err != "" {
					ui.Text(c, b.err).FontSize(11).TextColor(amber)
				}
				if b.loading {
					ui.Text(c, a.tr("Reading branches…")).TextColor(muted)
				}
				ui.Scroll(c).MaxHeight(380).Children(func() {
					ui.Column(c).Gap(2).Children(func() {
						row := func(i int, label, subject string) {
							bt := ui.ButtonBase(c.Key(label)).Label(label).FillWidth().MinHeight(34).Padding(6, 8).Gap(10).Disabled(!allowed)
							if i == b.sel {
								bt.Background(a.pal.Active)
								bt.ScrollIntoView()
							}
							if bt.Clicked() {
								choose(i)
							}
							bt.Children(func() {
								ui.Text(c, label).SingleLine()
								ui.Text(c, subject).SingleLine().Grow(1).MinWidth(0).FontSize(11).TextColor(muted)
							})
						}
						for i, m := range results {
							br := b.branches[m.Index]
							label := br.Name
							if !br.Remote && br.Name == b.current {
								label += " (current)"
							}
							row(i, label, br.Subject)
						}
						if create {
							row(len(results), "Create branch "+name, "")
						}
					})
				})
				ui.Button(c, a.tr("Close branches")).OnClick(func() { a.cancelCommandMacro(); b.open = false })
			})
		})
	})
}
