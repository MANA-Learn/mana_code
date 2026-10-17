// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/sidebar.go askNewEntry/askRename/renamed/newRemoteEntry/trash.
// MANA adds shared workspace containment, busy/save guards and dirty-buffer
// preservation. Local deletion uses OS Trash; remote deletion is explicit.
package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/vfs"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type filePrompt struct {
	workspace                *fileWorkspace
	action, path, value, err string
	doc                      *editor.Document
}

func (a *application) askFileAction(f *fileWorkspace, action, path string) {
	if a.busy || f == nil || f.closed {
		return
	}
	p := &filePrompt{workspace: f, action: action, path: path}
	if path != "" {
		p.value, _ = filepath.Rel(f.root, path)
		p.value = filepath.ToSlash(p.value)
	}
	if action == "Save as" {
		p.doc = f.active
	}
	a.filePrompt = p
}
func pathWithin(parent, path string) bool {
	return path == parent || strings.HasPrefix(path, parent+string(filepath.Separator))
}
func (a *application) fileActionAllowed(p *filePrompt) error {
	f := p.workspace
	if f.closed {
		return errors.New("workspace closed")
	}
	if !sshOnline(f.root) {
		return errors.New("reconnect SSH before changing files")
	}
	for _, d := range f.docs {
		if d.Saving {
			return errors.New("wait for file saves to finish")
		}
	}
	if len(f.opening) > 0 {
		return errors.New("wait for files to finish opening")
	}
	if p.action == "Rename" || p.action == "Delete" {
		for _, s := range a.sessions {
			if s.data.Dir == f.root && s.running {
				return errors.New("stop the agent before renaming or deleting files")
			}
		}
	}
	if p.action == "Delete" {
		for _, d := range f.docs {
			if pathWithin(p.path, d.Path()) && d.Dirty() {
				return errors.New("save or discard affected buffers before deleting")
			}
		}
	}
	return nil
}
func (a *application) runFileAction(p *filePrompt) {
	if a.busy {
		return
	}
	if e := a.fileActionAllowed(p); e != nil {
		p.err = e.Error()
		return
	}
	f, action, old, value := p.workspace, p.action, p.path, filepath.ToSlash(strings.TrimSpace(p.value))
	if action != "Delete" && value == "" {
		p.err = "Enter a workspace-relative path."
		return
	}
	var save editor.SaveRequest
	if action == "Save as" {
		if p.doc == nil || !slices.Contains(f.docs, p.doc) {
			p.err = "No document to save"
			return
		}
		save = p.doc.ExportSave()
	}
	a.fileBusyRoot = f.root
	for _, d := range f.docs {
		d.SetReadOnly(true)
	}
	a.job(action+"…", func() (func(), error) {
		var target string
		var e error
		if action == "Delete" || action == "Rename" {
			rel, err := filepath.Rel(f.root, old)
			if err != nil {
				e = err
			} else {
				old, e = workspace.ResolvePath(f.root, filepath.ToSlash(rel))
			}
			if e == nil {
				var info os.FileInfo
				info, e = vfs.Lstat(old)
				if e == nil && info.Mode()&os.ModeSymlink != 0 {
					e = errors.New("symbolic links are protected")
				}
			}
		}
		if e == nil && action != "Delete" {
			target, e = workspace.ResolvePath(f.root, value)
		}
		if e == nil && action != "Delete" && target != old {
			if _, err := vfs.Lstat(target); err == nil {
				e = errors.New("a file or folder with that path exists")
			} else if !errors.Is(err, os.ErrNotExist) {
				e = err
			}
		}
		if e == nil {
			switch action {
			case "New file":
				e = vfs.Create(target)
			case "New folder":
				if e = vfs.MkdirAll(filepath.Dir(target)); e == nil {
					if c, rp, ok := remote.Lookup(target); ok {
						_, e = c.Run(nil, `mkdir -- "$1"`, rp)
					} else {
						e = os.Mkdir(target, 0755)
					}
				}
			case "Rename":
				if old != target {
					e = vfs.Rename(old, target)
				}
			case "Save as":
				if target == old {
					e = editor.WriteSave(save)
				} else if e = vfs.Create(target); e == nil {
					copyRequest := save
					copyRequest.Path, copyRequest.Root, copyRequest.Expected = target, f.root, sha256.Sum256(nil)
					e = editor.WriteSave(copyRequest)
				}
			case "Delete":
				if remote.Is(old) {
					e = vfs.RemoveAll(old)
				} else if a.trashFile != nil {
					e = a.trashFile(old)
				} else {
					e = mygo.Shell.TrashItem(old)
				}
			default:
				e = errors.New("unknown file operation")
			}
		}
		return func() {
			a.fileBusyRoot = ""
			for _, d := range f.docs {
				d.SetReadOnly(false)
			}
			if e != nil {
				p.err = e.Error()
				a.reportError(action + ": " + e.Error())
				for _, d := range f.docs {
					a.checkDisk(f, d, false)
				}
				return
			}
			if action == "Rename" {
				a.filesRenamed(f, old, target)
			}
			if action == "Save as" && slices.Contains(f.docs, p.doc) {
				f.tree.Unwatch(old)
				p.doc.Relocate(f.root, target)
				save.Path, save.Root = target, f.root
				p.doc.Saved(save)
				f.tree.Watch(target)
				if m := f.previews[p.doc]; m != nil {
					m.cancel()
				}
				if s := f.svg[p.doc]; s != nil {
					s.cancel()
				}
			}
			if action == "Delete" {
				for _, v := range slices.Clone(f.images) {
					if pathWithin(old, v.path) {
						a.closeImage(f, v)
					}
				}
				for _, d := range slices.Clone(f.docs) {
					if pathWithin(old, d.Path()) {
						a.discardFile(f, d)
					}
				}
			}
			f.tree.Refresh()
			f.stale = true
			a.scheduleSearch(f)
			if action == "New file" {
				a.openFile(f, target)
			}
			if action == "New folder" {
				f.outline.Open.Add(target)
				f.tree.Load(target)
			}
			if target != "" {
				for parent := filepath.Dir(target); pathWithin(f.root, parent); parent = filepath.Dir(parent) {
					f.outline.Open.Add(parent)
					f.tree.Load(parent)
					if parent == f.root {
						break
					}
				}
			}
			for _, d := range f.docs {
				a.checkDisk(f, d, false)
			}
			if a.filePrompt == p {
				a.filePrompt = nil
			}
			a.status = action + " complete"
		}, nil
	})
}
func (a *application) filesRenamed(f *fileWorkspace, old, to string) {
	for _, v := range f.images {
		if pathWithin(old, v.path) {
			f.tree.Unwatch(v.path)
			v.path = to + v.path[len(old):]
			v.generation++
			v.loading, v.again = false, false
			f.tree.Watch(v.path)
			a.loadImage(f, v)
		}
	}
	for _, d := range f.docs {
		if pathWithin(old, d.Path()) {
			from := d.Path()
			f.tree.Unwatch(from)
			d.Relocate(f.root, to+from[len(old):])
			f.tree.Watch(d.Path())
			if m := f.previews[d]; m != nil {
				m.cancel()
			}
			if s := f.svg[d]; s != nil {
				s.cancel()
			}
		}
	}
	f.tree.Refresh()
	f.stale = true
}

func (a *application) fileMenu(m *ui.Menu, f *fileWorkspace, path string) {
	if a.busy {
		return
	}
	dir := path
	if !f.tree.IsDir(path) {
		dir = filepath.Dir(path)
	}
	for _, action := range []string{"New file", "New folder"} {
		if m.Item(action).Chosen() {
			a.askFileAction(f, action, "")
			if rel, e := filepath.Rel(f.root, dir); e == nil && rel != "." {
				a.filePrompt.value = filepath.ToSlash(rel) + "/"
			}
		}
	}
	if m.Item("Rename…").Chosen() {
		a.askFileAction(f, "Rename", path)
	}
	label := "Move to Trash…"
	if remote.Is(path) {
		label = "Delete permanently…"
	}
	if m.Item(label).Chosen() {
		a.askFileAction(f, "Delete", path)
	}
	if m.Item("Copy path").Chosen() {
		text := path
		if _, rp, ok := remote.Split(path); ok {
			text = rp
		}
		a.services.WriteClipboard(text)
	}
	if m.Item("Copy relative path").Chosen() {
		text, _ := filepath.Rel(f.root, path)
		a.services.WriteClipboard(filepath.ToSlash(text))
	}
	if !remote.Is(path) && m.Item("Reveal in file manager").Chosen() {
		mygo.Shell.ShowItemInFolder(path)
	}
}
func (a *application) filePromptView(c *ui.Context) {
	p := a.filePrompt
	if p == nil {
		return
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(0.9))
		if !a.busy && a.escapeOverlay(back) {
			a.cancelCommandMacro()
			a.filePrompt = nil
		}
		back.Children(func() {
			ui.Column(c).Width(560).MaxWidthPercent(94).Padding(18).Gap(12).Background(panel).Border(1, a.pal.Border).Radius(8).Role(ui.RoleDialog).Label(p.action).Children(func() {
				ui.Text(c, p.action).FontSize(20).Bold()
				ui.Text(c, remote.Display(p.workspace.root)).SingleLine().FontSize(11).TextColor(muted)
				if p.action == "Delete" {
					text := "Move to the system Trash: " + remote.Display(p.path)
					if remote.Is(p.path) {
						text = "Permanently delete on the remote host: " + remote.Display(p.path)
					}
					ui.Text(c, text).TextColor(amber)
					ui.Text(c, "Affected buffers must be saved or discarded; stop all external writers before confirming.").FontSize(11)
				} else {
					input := a.textInput(c, &p.value).Label("Workspace-relative path").AutoFocus().Disabled(a.busy)
					if input.Submitted() {
						a.runFileAction(p)
					}
					if p.action == "Rename" {
						ui.Text(c, "Open buffers and undo history follow the renamed path.").FontSize(11).TextColor(muted)
					}
				}
				if p.err != "" {
					ui.Text(c, p.err).TextColor(amber)
				}
				ui.Row(c).Gap(8).Children(func() {
					ui.Button(c, fmt.Sprintf("Confirm %s", p.action)).Disabled(a.busy).OnClick(func() { a.runFileAction(p) })
					ui.Button(c, "Cancel file operation").Disabled(a.busy).OnClick(func() { a.cancelCommandMacro(); a.filePrompt = nil })
				})
			})
		})
	})
}
