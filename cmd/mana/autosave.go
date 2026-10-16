// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Derived from sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff,
// cmd/mayoi/autosave.go. MANA: per-worktree state and existing guarded save API.
package main

import (
	"mana/internal/mayoi/editor"
	"slices"
	"time"
)

const autoSaveDelay = time.Second

type autoSave struct {
	version uint64
	timer   *time.Timer
}

func (a *application) autoSaveDoc(f *fileWorkspace, d *editor.Document) {
	if a.settings == nil || !a.settings.AutoSave || f.closed || !slices.Contains(f.docs, d) || a.hunkBusyRoot == f.root || d.Saving || d.Conflict || d.Missing || !d.Dirty() {
		return
	}
	if !sshOnline(f.root) {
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
		if f.autoSave == nil {
			f.autoSave = map[*editor.Document]*autoSave{}
		}
		for d, s := range f.autoSave {
			if !slices.Contains(f.docs, d) {
				if s.timer != nil {
					s.timer.Stop()
				}
				delete(f.autoSave, d)
			}
		}
		for _, d := range f.docs {
			s := f.autoSave[d]
			if s == nil {
				s = &autoSave{}
				f.autoSave[d] = s
			}
			if s.version == d.Version() {
				continue
			}
			s.version = d.Version()
			if s.timer != nil {
				s.timer.Stop()
				s.timer = nil
			}
			if !a.settings.AutoSave || !d.Dirty() {
				continue
			}
			v := d.Version()
			s.timer = time.AfterFunc(autoSaveDelay, func() {
				a.post(func() {
					if !f.closed && d.Version() == v {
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
