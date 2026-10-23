// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/autosave.go. MANA: per-worktree state and existing guarded save API.
package main

import (
	"mana/internal/mayoi/editor"
	"time"
)

const autoSaveDelay = time.Second

type autoSave struct {
	version uint64
	crlf    bool
	seen    bool
	timer   *time.Timer
}

func (a *application) autoSaveDoc(f *fileWorkspace, d *editor.Document) {
	d = d.Primary()
	if d.Untitled() {
		return
	}
	if a.settings == nil || !a.settings.AutoSave || f.closed || !f.containsDocument(d) || a.hunkBusyRoot == f.root || d.Saving || d.Conflict || d.Missing || !d.Dirty() {
		return
	}
	if !sshOnline(d.Root) {
		return
	}
	if a.busy {
		time.AfterFunc(300*time.Millisecond, func() { a.post(func() { a.autoSaveDoc(f, d) }) })
		return
	}
	a.saveFile(f, d)
}
func (a *application) autoSaveTick() {
	for _, f := range a.files {
		a.keepEditedPreviews(f)
		if f.autoSave == nil {
			f.autoSave = map[*editor.Document]*autoSave{}
		}
		for d, s := range f.autoSave {
			if !f.containsDocument(d) {
				if s.timer != nil {
					s.timer.Stop()
				}
				delete(f.autoSave, d)
			}
		}
		for _, d := range f.docs {
			if d.Untitled() {
				continue
			}
			s := f.autoSave[d]
			if s == nil {
				s = &autoSave{}
				f.autoSave[d] = s
			}
			if s.seen && s.version == d.Version() && s.crlf == d.UsesCRLF() {
				continue
			}
			s.version = d.Version()
			s.crlf = d.UsesCRLF()
			s.seen = true
			if s.timer != nil {
				s.timer.Stop()
				s.timer = nil
			}
			if !a.settings.AutoSave || !d.Dirty() {
				continue
			}
			v := d.Version()
			crlf := d.UsesCRLF()
			s.timer = time.AfterFunc(autoSaveDelay, func() {
				a.post(func() {
					if !f.closed && d.Version() == v && d.UsesCRLF() == crlf {
						s.timer = nil
						a.autoSaveDoc(f, d)
					}
				})
			})
		}
	}
}
func (a *application) autoSaveAll() {
	for _, f := range a.files {
		for _, d := range f.docs {
			a.autoSaveDoc(f, d)
		}
	}
}
