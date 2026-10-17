// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Review draft/card controls adapted from Mayoi cmd/mayoi/review.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff for MANA's native workspace shell.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/reviewnote"
	"slices"
	"strings"
)

func (a *application) reviewCommentsView(c *ui.Context) {
	root := a.reviewRoot
	if root == "" {
		return
	}
	r := a.reviewSpace(root)
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(.9))
		if a.escapeOverlay(back) {
			a.closeReviewComments()
		}
		back.Children(func() {
			ui.Column(c.Key("review-comments:"+root)).Width(760).MaxWidthPercent(94).MaxHeightPercent(90).Padding(12).Gap(8).Background(panel).Border(1, a.pal.Border).Radius(10).Role(ui.RoleDialog).Label("Review Comments").Children(func() {
				ui.Row(c).Gap(8).Children(func() {
					ui.Text(c, fmt.Sprintf("Review comments · %d", len(r.notes))).Bold().Grow(1)
					ui.Button(c, "Close review comments").OnClick(a.closeReviewComments)
				})
				ui.Text(c, remote.Display(root)).FontSize(11).TextColor(muted).SingleLine().Tooltip(remote.Display(root))
				ui.Row(c).Wrap().Gap(8).Children(func() {
					ui.Button(c, "Previous review comment").Disabled(a.busy || len(r.notes) == 0).OnClick(func() { a.stepReviewComment(-1) })
					ui.Button(c, "Next review comment").Disabled(a.busy || len(r.notes) == 0).OnClick(func() { a.stepReviewComment(1) })
					ui.Button(c, "Copy review comments").Disabled(a.busy || len(r.notes) == 0).OnClick(func() { a.reviewMessage(root, false) })
					ui.Button(c, "Paste review to terminal").Disabled(a.busy || len(r.notes) == 0).OnClick(func() { a.reviewMessage(root, true) })
					ui.Button(c, "Clear review comments").Disabled(a.busy || len(r.notes) == 0).OnClick(func() {
						a.clearReviewComments(root)
					})
					if len(r.cleared) > 0 {
						ui.Button(c, "Undo clear comments").Disabled(a.busy).OnClick(func() {
							next := slices.Clone(r.notes)
							for _, n := range r.cleared {
								if !slices.ContainsFunc(next, func(old *reviewnote.Note) bool { return old.ID == n.ID }) {
									next = append(next, n)
								}
							}
							if e := a.keepReview(root, next); e != nil {
								a.reportError("Restore review: " + e.Error())
								return
							}
							r.cleared = nil
						})
					}
				})
				if n := r.draft; n != nil {
					ui.Text(c, n.Path+" · "+n.Where()).Bold().SingleLine()
					ui.Scroll(c).MaxHeight(70).Children(func() { ui.Text(c, strings.Join(n.Snippet, "\n")).Font(reviewFont()).FontSize(11).Selectable() })
					field := a.textArea(c.Key(n.ID+":draft"), &r.text).Label("Review comment text").Placeholder("Describe what the agent should change…").MinHeight(76).MaxHeight(180).AutoFocus().Disabled(a.busy)
					if a.defaultShortcut(field, "review.save", ui.Cmd, ui.KeyEnter) || a.defaultShortcut(field, "review.save", ui.Ctrl, ui.KeyEnter) {
						a.saveReviewDraft(root)
					}
					ui.Row(c).Wrap().Gap(8).Children(func() {
						ui.Button(c, "Save review comment").Disabled(a.busy || strings.TrimSpace(r.text) == "").OnClick(func() { a.saveReviewDraft(root) })
						ui.Button(c, "Cancel review draft").Disabled(a.busy).OnClick(func() { r.draft = nil; r.text = "" })
					})
				}
				ui.Scroll(c).MaxHeight(380).MinHeight(50).Children(func() {
					ui.Column(c).Gap(8).Children(func() {
						for _, n := range r.notes {
							ui.Column(c.Key(n.ID)).Padding(8).Gap(5).Background(a.pal.Editor).Border(1, a.pal.Border).Radius(6).Children(func() {
								ui.Row(c).Wrap().Gap(8).Children(func() {
									ui.Text(c, n.Ref(func(p string) string { return p })).SingleLine().Grow(1).MinWidth(80).FontSize(11)
									ui.Button(c, "Edit comment").Disabled(a.busy).OnClick(func() { a.startReviewDraft(root, n) })
									ui.Button(c, "Delete comment").Disabled(a.busy).OnClick(func() {
										next := slices.DeleteFunc(slices.Clone(r.notes), func(old *reviewnote.Note) bool { return old.ID == n.ID })
										if e := a.keepReview(root, next); e != nil {
											a.reportError("Delete review: " + e.Error())
											return
										}
										r.cleared = []*reviewnote.Note{n}
									})
								})
								ui.Text(c, n.Text).FontSize(13).Selectable()
							})
						}
						if len(r.notes) == 0 && r.draft == nil {
							ui.Text(c, "Add a comment from an editor selection or a diff line's context menu.").TextColor(muted)
						}
					})
				})
			})
		})
	})
}
