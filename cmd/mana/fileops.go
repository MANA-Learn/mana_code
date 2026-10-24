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
	"mana/internal/sourcecontrol"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

type filePrompt struct {
	workspace                           *fileWorkspace
	action, path, value, err            string
	doc                                 *editor.Document
	overwrite                           *overwritePlan
	nativePath, nativeRoot, nativeValue string
}

type overwritePlan struct {
	path     string
	expected [32]byte
}

func fileIdentity(path string) string {
	if host, raw, ok := remote.Split(path); ok {
		return host + "\x00" + raw
	}
	path = filepath.Clean(path)
	if filepath.Separator == '\\' {
		path = strings.ToLower(path)
	}
	return path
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
	if f.loose && (p.action != "Save as" || p.nativePath == "") {
		return errors.New("choose a save path with the system file picker")
	}
	writeScope := f.root
	if p.action == "Save as" && p.nativeRoot != "" {
		writeScope = p.nativeRoot
	}
	if !sshOnline(writeScope) {
		return errors.New("reconnect SSH before changing files")
	}
	if a.sourcePathLocked(writeScope) || a.sourcePathLocked(p.path) {
		return errors.New("wait for the repository index operation to finish")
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
		if a.runningTerminalIn(f.root) {
			return errors.New("stop workspace terminals before renaming or deleting files")
		}
	}
	if p.action == "Delete" {
		for _, d := range f.docs {
			if pathWithin(p.path, d.Path()) && d.Dirty() {
				return errors.New("save or discard affected buffers before deleting")
			}
		}
	}
	var peerError error
	a.eachWindow(func(owner *application) {
		if owner == a {
			return
		}
		for _, space := range owner.files {
			if space.closed {
				continue
			}
			for _, d := range space.docs {
				if sourcecontrol.SameScope(writeScope, d.Path()) && d.Saving {
					peerError = errors.New("wait for file saves in other windows")
				}
				if (p.action == "Delete" || p.action == "Rename") && pathWithin(p.path, d.Path()) && d.Dirty() {
					peerError = errors.New("save affected buffers in other windows first")
				}
			}
		}
	})
	if peerError != nil {
		return peerError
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
		if p.doc == nil || !f.containsDocument(p.doc) {
			p.err = "No document to save"
			return
		}
		save = p.doc.ExportSave()
	}
	confirmed := p.overwrite
	nativePath, nativeRoot, nativeValue := p.nativePath, p.nativeRoot, p.nativeValue
	blocked := map[string]bool{}
	if action == "Save as" {
		a.eachWindow(func(owner *application) {
			for _, space := range owner.files {
				for _, doc := range space.docs {
					if !doc.SameBuffer(p.doc) && !doc.Untitled() {
						blocked[fileIdentity(doc.Path())] = true
					}
				}
			}
		})
	}
	a.fileBusyRoot = f.root
	for _, d := range f.docs {
		d.SetReadOnly(true)
	}
	a.job(action+"…", func() (func(), error) {
		var target string
		writeRoot := f.root
		var e error
		var replace *overwritePlan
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
			if action == "Save as" && nativePath != "" && value == nativeValue {
				writeRoot = nativeRoot
				rel, err := filepath.Rel(writeRoot, nativePath)
				if err == nil {
					err = validateLocalFile(nativePath)
				}
				if err != nil {
					e = err
				} else {
					target, e = workspace.ResolvePath(writeRoot, filepath.ToSlash(rel))
				}
			} else {
				target, e = workspace.ResolvePath(f.root, value)
			}
		}
		if e == nil && action != "Delete" && target != old {
			if info, err := vfs.Lstat(target); err == nil {
				if action != "Save as" {
					e = errors.New("a file or folder with that path exists")
				} else if !info.Mode().IsRegular() {
					e = errors.New("only regular files can be replaced")
				} else if blocked[fileIdentity(target)] {
					e = errors.New("target is open in another buffer; close it before replacing")
				} else if confirmed == nil || confirmed.path != target {
					var current []byte
					current, e = editor.ReadDisk(writeRoot, target)
					if e == nil {
						replace = &overwritePlan{target, sha256.Sum256(current)}
					}
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				e = err
			}
		}
		if e == nil && replace == nil {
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
				} else if confirmed != nil && confirmed.path == target {
					copyRequest := save
					copyRequest.Path, copyRequest.Root, copyRequest.Expected = target, writeRoot, confirmed.expected
					e = editor.WriteSave(copyRequest)
				} else if e = vfs.Create(target); e == nil {
					copyRequest := save
					copyRequest.Path, copyRequest.Root, copyRequest.Expected = target, writeRoot, sha256.Sum256(nil)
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
			if replace != nil && e == nil {
				p.overwrite = replace
				p.err = ""
				return
			}
			if e != nil {
				p.overwrite = nil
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
			if action == "Save as" && f.containsDocument(p.doc) {
				if old != "" {
					f.tree.Unwatch(old)
				}
				p.doc.Relocate(writeRoot, target)
				save.Path, save.Root = target, writeRoot
				p.doc.Saved(save)
				f.tree.Watch(target)
				cancelBufferPreviews(f, p.doc)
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
			a.scheduleFileLayout(f)
		}, nil
	})
}
func (a *application) filesRenamed(f *fileWorkspace, old, to string) {
	defer a.scheduleFileLayout(f)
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
			cancelBufferPreviews(f, d)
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
		if m.Item(a.tr(action)).Chosen() {
			a.askFileAction(f, action, "")
			if rel, e := filepath.Rel(f.root, dir); e == nil && rel != "." {
				a.filePrompt.value = filepath.ToSlash(rel) + "/"
			}
		}
	}
	if m.Item(a.tr("Rename…")).Chosen() {
		a.askFileAction(f, "Rename", path)
	}
	label := "Move to Trash…"
	if remote.Is(path) {
		label = "Delete permanently…"
	}
	if m.Item(a.tr(label)).Chosen() {
		a.askFileAction(f, "Delete", path)
	}
	m.Separator()
	if m.Item(a.tr("Copy")).Chosen() {
		a.copyFiles(path)
	}
	if m.Item(a.tr("Paste")).Disabled(len(a.clipboardSources()) == 0).Chosen() {
		a.copyPathsInto(f, a.clipboardSources(), dir)
	}
	if remote.Is(f.root) {
		m.Separator()
		if m.Item(a.tr("Upload…")).Disabled(!sshOnline(f.root)).Chosen() {
			a.askRemoteTransfer(f, dir, false)
		}
		if m.Item(a.tr("Download…")).Disabled(!sshOnline(f.root)).Chosen() {
			a.askRemoteTransfer(f, path, true)
		}
	}
	if m.Item(a.tr("Copy path")).Chosen() {
		text := path
		if _, rp, ok := remote.Split(path); ok {
			text = rp
		}
		a.services.WriteClipboard(text)
	}
	if m.Item(a.tr("Copy relative path")).Chosen() {
		text, _ := filepath.Rel(f.root, path)
		a.services.WriteClipboard(filepath.ToSlash(text))
	}
	if !remote.Is(path) && m.Item(a.tr("Reveal in file manager")).Chosen() {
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
			a.cancelFileOperation()
		}
		back.Children(func() {
			ui.Column(c).Width(560).MaxWidthPercent(94).Padding(18).Gap(12).Background(panel).Border(1, a.pal.Border).Radius(8).Role(ui.RoleDialog).Label(a.tr(p.action)).Children(func() {
				ui.Text(c, a.tr(p.action)).FontSize(20).Bold()
				rootLabel := remote.Display(p.workspace.root)
				if p.workspace.loose {
					rootLabel = a.tr("No folder · choose a file destination")
				}
				ui.Text(c, rootLabel).SingleLine().FontSize(11).TextColor(muted)
				if p.action == "Save as" && p.doc != nil {
					ui.Text(c, a.tr("Document: ")+p.doc.Name()).SingleLine().TextColor(muted)
				}
				if p.action == "Delete" {
					text := fmt.Sprintf(a.tr("Move to the system Trash: %s"), remote.Display(p.path))
					if remote.Is(p.path) {
						text = fmt.Sprintf(a.tr("Permanently delete on the remote host: %s"), remote.Display(p.path))
					}
					ui.Text(c, text).TextColor(amber)
					ui.Text(c, a.tr("Affected buffers must be saved or discarded; stop all external writers before confirming.")).FontSize(11)
				} else if p.overwrite != nil {
					ui.Text(c, a.tr("Replace existing file: ")+remote.Display(p.overwrite.path)).SingleLine().TextColor(amber)
					ui.Text(c, a.tr("The target will be checked again before saving.")).FontSize(11).TextColor(muted)
				} else {
					if !p.workspace.loose {
						input := a.textInput(c, &p.value).Label(a.tr("Workspace-relative path")).AutoFocus().Disabled(a.busy)
						if input.Submitted() {
							a.runFileAction(p)
						}
					}
					if p.action == "Save as" && p.doc != nil && !remote.Is(p.doc.Root) {
						ui.Button(c, a.tr("Browse save path…")).Disabled(a.busy).OnClick(func() { a.browseSavePath(p) })
					}
					if p.action == "Rename" {
						ui.Text(c, a.tr("Open buffers and undo history follow the renamed path.")).FontSize(11).TextColor(muted)
					}
				}
				if p.err != "" {
					ui.Text(c, p.err).TextColor(amber)
				}
				ui.Row(c).Gap(8).Children(func() {
					label := fmt.Sprintf(a.tr("Confirm %s"), a.tr(p.action))
					if p.overwrite != nil {
						label = "Replace file"
					}
					ui.Button(c, a.tr(label)).Disabled(a.busy).OnClick(func() { a.runFileAction(p) })
					if p.overwrite != nil {
						ui.Button(c, a.tr("Back to path")).Disabled(a.busy).OnClick(func() { p.overwrite = nil; p.err = "" })
					}
					ui.Button(c, a.tr("Cancel file operation")).Disabled(a.busy).OnClick(a.cancelFileOperation)
				})
			})
		})
	})
}
