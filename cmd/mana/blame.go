// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/blame.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA coalesces requests per
// workspace, snapshots text on the UI thread and runs Git off that thread.
package main

import (
	"context"
	"fmt"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/git"
	"strings"
	"time"
	"weak"
)

const blamePause = 350 * time.Millisecond

type blameState struct {
	doc           weak.Pointer[editor.Document]
	path          string
	line          int
	version       uint64
	generation    uint64
	since         time.Time
	running, done bool
	text          string
	timer         *time.Timer
	cancel        context.CancelFunc
}

func (f *fileWorkspace) invalidateBlame() {
	if b := f.blame; b != nil {
		b.generation++
		b.done, b.text, b.since = false, "", time.Time{}
		if b.timer != nil {
			b.timer.Stop()
			b.timer = nil
		}
		if b.cancel != nil {
			b.cancel()
			b.cancel = nil
		}
	}
}

func (a *application) bindBlame(f *fileWorkspace, d *editor.Document) {
	if f.blameProvider == nil {
		f.blameProvider = func(doc *editor.Document, line int, version uint64, focused bool) string {
			return a.blameLine(f, doc, line, version, focused)
		}
	}
	d.SetBlameProvider(f.blameProvider)
}

func (a *application) blameLine(f *fileWorkspace, d *editor.Document, line int, version uint64, focused bool) string {
	if !focused || f.closed || d.ViewClosed() || d.Untitled() || a.settings == nil || !a.settings.Blame || !sshOnline(d.Root) {
		return ""
	}
	if f.blame == nil {
		f.blame = &blameState{}
	}
	b := f.blame
	if b.doc.Value() != d || b.path != d.Path() || b.line != line || b.version != version || b.since.IsZero() {
		f.invalidateBlame()
		b.doc, b.line, b.version, b.since = weak.Make(d), line, version, time.Now()
		b.path = d.Path()
		b.timer = time.AfterFunc(blamePause, func() { a.post(func() {}) })
		return ""
	}
	if b.done {
		return b.text
	}
	if b.running || time.Since(b.since) < blamePause {
		return ""
	}
	b.running = true
	ctx, cancel := context.WithTimeout(f.sourceControl().ctx, 10*time.Second)
	b.cancel = cancel
	gen, snapshot, path, root := b.generation, d.Snapshot(), d.Path(), d.Root
	crlf := d.UsesCRLF()
	go func() {
		defer cancel()
		r, err := git.OpenContext(ctx, root)
		var got git.Blame
		if err == nil {
			text := snapshot.String()
			if crlf {
				text = strings.ReplaceAll(text, "\n", "\r\n")
			}
			got, err = r.BlameLine(path, line, text)
		}
		a.post(func() {
			b.running = false
			if gen != b.generation || f.closed || d.ViewClosed() || d.Path() != path || d.Version() != version || a.settings == nil || !a.settings.Blame {
				return
			}
			b.cancel = nil
			b.done = true
			if err == nil {
				b.text = blameText(got, time.Now())
			}
		})
	}()
	return ""
}

func blameText(b git.Blame, now time.Time) string {
	if b.Commit == "" {
		return ""
	}
	return fmt.Sprintf("%s, %s · %s", b.Author, ago(b.Time, now), b.Summary)
}

func ago(t, now time.Time) string {
	d := now.Sub(t)
	amount, unit := 0, ""
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		amount, unit = int(d/time.Minute), "minute"
	case d < 24*time.Hour:
		amount, unit = int(d/time.Hour), "hour"
	case d < 30*24*time.Hour:
		amount, unit = int(d/(24*time.Hour)), "day"
	case d < 365*24*time.Hour:
		amount, unit = int(d/(30*24*time.Hour)), "month"
	default:
		amount, unit = int(d/(365*24*time.Hour)), "year"
	}
	if amount != 1 {
		unit += "s"
	}
	return fmt.Sprintf("%d %s ago", amount, unit)
}

func (a *application) toggleBlame() {
	a.ensureSettings()
	p := a.settings.Prefs
	p.Blame = !p.Blame
	// Save an explicit preference before changing live state. This also makes
	// an immediate quit durable without a generic delayed settings Flush.
	if err := a.settings.PersistPrefs(p); err != nil {
		a.reportError("Settings: " + err.Error())
		return
	}
	a.eachWindow(func(owner *application) {
		if owner.nativeClosed {
			return
		}
		for _, f := range owner.files {
			f.invalidateBlame()
		}
		if owner != a && owner.win != nil {
			owner.win.Update(func() {})
		}
	})
}
