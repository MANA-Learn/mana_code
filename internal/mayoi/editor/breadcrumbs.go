// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/view.go
// breadcrumbs and editing.go jumpToScope. MANA adaptation: version-bound
// scope tokens over the existing per-view scope cache and editor command queue.
package editor

// ScopeCrumb names an enclosing block. Navigation metadata is bound to the
// original buffer/version so a delayed click cannot jump in replacement text.
type ScopeCrumb struct {
	Label    string
	line     int
	version  uint64
	document *document
}

func (d *Document) ScopeBreadcrumbs() []ScopeCrumb {
	if d.ViewClosed() || !isCode(d.document) {
		return nil
	}
	snap := d.buf.Snapshot()
	scope := d.scopesOf(snap, snap.LineAt(min(d.sel[1], snap.Len())))
	scope = scope[max(0, len(scope)-2):]
	crumbs := make([]ScopeCrumb, 0, len(scope))
	for _, line := range scope {
		crumbs = append(crumbs, ScopeCrumb{Label: scopeLabel(snap, line), line: line, version: snap.Version(), document: d.document})
	}
	return crumbs
}

func (d *Document) JumpToScope(crumb ScopeCrumb) bool {
	valid := func() bool {
		return !d.ViewClosed() && crumb.document == d.document && crumb.version == d.buf.Version() && crumb.line >= 0 && crumb.line < d.buf.Snapshot().LineCount()
	}
	if !valid() {
		return false
	}
	d.cmds = append(d.cmds, func(ed *editor) {
		if valid() && ed == d.editor {
			ed.jumpToScope(crumb.line)
			// The ownership/focus handoff may have pinned the old viewport.
			// Explicit scope navigation supersedes that restoration.
			ed.pinFrame, ed.revealFrame = 0, 0
		}
	})
	d.Focus()
	return true
}
