// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Pinned Mayoi projects_test.go gather/split ownership scenarios with MANA
// private documents, shared recovery and buffered UI callback delivery.
package main

import (
	"context"
	"github.com/egoist/mygo/ui"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"mana/internal/mayoi/settings"
)

func TestNativeProjectTabsGatherSplitPreservesDirtyViewsAndIDs(t *testing.T) {
	a, space, d, _, _ := keyEditor(t)
	root := t.TempDir()
	path := filepath.Join(root, "peer.txt")
	if err := os.WriteFile(path, []byte("disk peer\n"), 0600); err != nil {
		t.Fatal(err)
	}
	peer, other, pump := routingPeer(t, a, root)
	peer.openFile(other, path)
	pump(func() bool { return other.active != nil })
	pd := other.active
	beforeText := d.Text()
	d.SetText("source private 😀\n")
	pd.SetText("peer private 😀\n")
	d.RestoreViewState(settings.Tab{Sel: [2]int{3, 3}})
	pd.RestoreViewState(settings.Tab{Sel: [2]int{4, 4}})
	g := a.windows
	g.openPhysical = func(_ *application, id int) *nativeFrame { return &nativeFrame{g: g, id: id} }
	a.watchContext = context.Background()
	peer.watchContext = context.Background()
	g.ensureFrameID(a)
	g.ensureFrameID(peer)
	g.newPhysicalFrame(a)
	g.newPhysicalFrame(peer)
	g.layoutReady = true
	g.focus(peer)
	a.settings.ProjectTabs = true
	g.syncProjectTabs()
	if len(g.frames) != 1 || a.nativeFrame != peer.nativeFrame || a.nativeFrame.active != peer || a.nativeClosed || peer.nativeClosed {
		t.Fatal("gather closed an owner or did not merge")
	}
	if a.files[space.root] != space || other.active != pd || d.Text() != "source private 😀\n" || pd.Text() != "peer private 😀\n" || d.ViewState().Sel != [2]int{3, 3} || pd.ViewState().Sel != [2]int{4, 4} {
		t.Fatal("reparent changed private documents or cursors")
	}
	if len(a.settings.NativeFrames) != 2 || a.settings.NativeFrames[0].HostID != a.settings.NativeFrames[1].HostID {
		t.Fatal("shared host not persisted")
	}
	a.pal, peer.pal = nil, nil
	tester := ui.NewTester(a.nativeFrame.view, 1280, 860)
	tester.Frame() // The rail builds before a previously hidden owner ever drew.
	a.nativeFrame.activate(a)
	a.settings.ProjectTabs = false
	g.syncProjectTabs()
	if len(g.frames) != 2 || a.nativeFrame == peer.nativeFrame || a.nativeFrame.id == peer.nativeFrame.id || g.front() != a {
		t.Fatal("split reused a physical identity or lost focus")
	}
	if pd != other.active || !pd.Dirty() || !d.Dirty() || d.Text() != "source private 😀\n" {
		t.Fatal("split lost private state")
	}
	if a.sourceIndexManager() != peer.sourceIndexManager() || a.store != peer.store {
		t.Fatal("split duplicated state ownership")
	}
	if !d.Undo() || d.Text() != beforeText || !d.Redo() || d.Text() != "source private 😀\n" || !pd.Undo() || pd.Text() != "disk peer\n" || !pd.Redo() || pd.Text() != "peer private 😀\n" {
		t.Fatal("reparent lost independent undo/redo histories")
	}
}

func TestNativeProjectTabsDefersWhileBusyAndCloseCancelResetsAllTabs(t *testing.T) {
	a, _, d, _, _ := keyEditor(t)
	peer, _, _ := routingPeer(t, a, t.TempDir())
	g := a.windows
	g.openPhysical = func(_ *application, id int) *nativeFrame { return &nativeFrame{g: g, id: id} }
	g.ensureFrameID(a)
	g.ensureFrameID(peer)
	g.newPhysicalFrame(a)
	g.newPhysicalFrame(peer)
	g.layoutReady = true
	a.settings.ProjectTabs = true
	peer.busy = true
	g.syncProjectTabs()
	if len(g.frames) != 2 || !g.pendingLayout {
		t.Fatal("busy owner was reparented")
	}
	peer.busy = false
	g.syncProjectTabs()
	if len(g.frames) != 1 || g.pendingLayout {
		t.Fatal("deferred merge not applied")
	}
	d.SetText("unsaved\n")
	f := peer.nativeFrame
	if f.prepareClose() || f.active != a || !a.quitPrompt {
		t.Fatal("hidden dirty project did not prevent close")
	}
	a.allowQuit = true
	peer.allowQuit = true
	a.cancelNativeClose()
	if a.allowQuit || peer.allowQuit || a.quitPrompt || peer.quitPrompt {
		t.Fatal("cancel left another project's discard approval")
	}
}

func TestNativeProjectPostsRetainQueuedCallbacksAcrossReparent(t *testing.T) {
	a := &application{}
	a.setPostWindow(nil)
	var got []int
	a.post(func() { got = append(got, 1); a.post(func() { got = append(got, 3) }) })
	a.post(func() { got = append(got, 2) })
	a.setPostWindow(nil) // The old native frame went away before its Update ran.
	a.drainPosts()
	a.drainPosts()
	if !slices.Equal(got, []int{1, 2, 3}) {
		t.Fatal("queued callback dropped, reordered or duplicated", got)
	}
}
