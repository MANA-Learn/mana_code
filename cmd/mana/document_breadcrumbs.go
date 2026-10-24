// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/view.go
// breadcrumbs. MANA retains its path text/tooltip and guarded tab ownership;
// the innermost two block buttons use the original scope labels/navigation.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
)

func (a *application) documentBreadcrumbs(c *ui.Context, f *fileWorkspace, col *fileColumn, d *editor.Document, path string) {
	ui.Row(c.Key("document-breadcrumbs")).Label(a.tr("Document breadcrumbs")).Grow(1).MinWidth(0).Clip().Gap(4).AlignItems(ui.Center).Children(func() {
		ui.Text(c, path).SingleLine().Shrink(1).MinWidth(24).FontSize(11).Tooltip(path)
		if preview := f.previews[d]; preview != nil && preview.enabled {
			return
		}
		if preview := f.svg[d]; preview != nil && preview.enabled {
			return
		}
		for i, crumb := range d.ScopeBreadcrumbs() {
			ui.Icon(c, iconChevronRight).FontSize(11).TextColor(a.pal.Faint).Shrink(0)
			b := ui.ButtonBase(c.Key(fmt.Sprintf("scope:%d", i))).Height(20).Padding(0, 5).Radius(4).AlignItems(ui.Center).Shrink(1).MinWidth(0).Label(a.tr("Go to ") + crumb.Label).Tooltip(a.tr("Go to ") + crumb.Label)
			if b.Hovered() {
				b.Background(a.pal.Hover)
			}
			b.Children(func() {
				ui.Text(c, crumb.Label).Font(a.settings.FontFamily).FontSize(12).SingleLine().TextColor(a.pal.Muted)
			})
			if b.Clicked() {
				a.postTabAction(f, columnTab{doc: d}, true, func(*fileColumn) { d.JumpToScope(crumb) })
			}
		}
	})
}
