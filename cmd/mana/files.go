// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// File-tree name selection, directory toggle and Enter flow adapted from
// Mayoi cmd/mayoi/sidebar.go at 119343b4458453c0a52f9bce8238fc5903cd9eff.
// MANA retains per-workspace buffers, async IO and guarded saves.
package main

import (
	"fmt"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/imageview"
	"mana/internal/mayoi/linediff"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	tree "mana/internal/mayoi/workspace"
	"path/filepath"
	"slices"
	"strings"
)

// Each source repository and session worktree owns its own buffers and tree.
type fileWorkspace struct {
	root                string
	loose               bool
	tree                *tree.Tree
	outline             ui.OutlineState[string]
	treeRow             int
	focusTree           bool
	docs                []*editor.Document
	active              *editor.Document
	pendingClose        *editor.Document
	tabClose            *tabCloseBatch
	revealPath          string
	opening             map[string]bool
	fileBatch           *fileOpenBatch
	checking            map[*editor.Document]bool
	checkAgain          map[*editor.Document]bool
	index               []string
	indexing, stale     bool
	search              searchState
	afterOpen           map[string]func(*editor.Document)
	closed              bool
	previews            map[*editor.Document]*markdownState
	svg                 map[*editor.Document]*svgState
	find                map[*editor.Document]*findState
	autoSave            map[*editor.Document]*autoSave
	scm                 *scmState
	diffTabs            []*diffTab
	nextDiff            int
	gitMetadata         *gitMetadataState
	panel               *settings.TerminalPanel
	panelDragging       bool
	focusTerminal       bool
	focusTerminalTarget *sessionView
	images              []*imageTab
	activeImage         *imageTab
	imageClock          uint64
	imageLoads          int
	columns             []*fileColumn
	column, nextColumn  int
	columnFocus         bool
	layout              *fileLayout
	fileColumn          *fileColumn
	closedTabs          []closedFile
	reopening           *closedFile
	reopenGeneration    uint64
	terminals           []*sessionView
	panelTerminal       *sessionView
	nextTerminal        int
	copyProgress        *remote.Progress
	copyRemote          bool
	downloaded          string
	terminalClosing     func(*sessionView)
	sidebar             *settings.Layout
	sidebarDragging     bool
	blame               *blameState
	blameProvider       func(*editor.Document, int, uint64, bool) string
	stageEditorHunk     func(*editor.Document, linediff.Hunk)
	canStageEditorHunk  func(*editor.Document) bool
	editorStagePreview  *editorStagePreview
}

func (a *application) fileRoot() string {
	if a.selected != nil {
		return a.selected.data.Dir
	}
	if a.project == "" {
		return a.looseID()
	}
	return a.project
}
func (a *application) fileSpace() *fileWorkspace {
	root := a.fileRoot()
	if root == "" {
		return nil
	}
	if a.files == nil {
		a.files = make(map[string]*fileWorkspace)
	}
	if f := a.files[root]; f != nil {
		return f
	}
	f := &fileWorkspace{root: root, treeRow: -1, opening: map[string]bool{}, checking: map[*editor.Document]bool{}, checkAgain: map[*editor.Document]bool{}, stale: true}
	f.loose = root == a.looseID()
	treeRoot := root
	if f.loose {
		treeRoot = ""
	}
	f.tree = tree.NewTree(treeRoot, a.post)
	f.terminalClosing = func(s *sessionView) { a.trackTerminal(s.terminalDirectory(), s.term) }
	f.tree.OnChange = func(changed, removed []string) {
		f.invalidateBlame()
		if f.scm != nil {
			f.scm.stale = true
		}
		f.stale = true
		a.scheduleSearch(f)
		for _, d := range f.docs {
			if sshOnline(d.Root) {
				a.checkDisk(f, d, false)
			}
		}
		for _, v := range f.images {
			if slices.Contains(changed, v.path) || slices.Contains(removed, v.path) {
				a.loadImage(f, v)
			}
		}
	}
	if !f.loose {
		f.tree.Load(root)
	}
	a.files[root] = f
	return f
}
func (f *fileWorkspace) close() {
	f.closed = true
	if f.copyProgress != nil {
		f.copyProgress.Cancel()
	}
	f.resetGitMetadata()
	f.stopLiveSCM()
	for _, tab := range f.diffTabs {
		tab.close()
	}
	f.clearEditorStagePreview()
	f.invalidateBlame()
	for _, s := range f.terminals {
		s.generation++
		s.running = false
		if s.term != nil {
			if f.terminalClosing != nil {
				f.terminalClosing(s)
			}
			s.term.Close()
			s.term = nil
		}
	}
	f.reopenGeneration++
	f.reopening = nil
	if s := f.layout; s != nil {
		s.generation++
		s.saveVersion++
		if s.cancel != nil {
			s.cancel()
		}
		if s.timer != nil {
			s.timer.Stop()
		}
	}
	if f.scm != nil && f.scm.timer != nil {
		f.scm.timer.Stop()
	}
	if f.scm != nil && f.scm.cancel != nil {
		f.scm.cancel()
	}
	for _, s := range f.autoSave {
		if s.timer != nil {
			s.timer.Stop()
		}
	}
	for _, m := range f.previews {
		m.cancel()
	}
	for _, s := range f.svg {
		s.cancel()
	}
	if f.search.cancel != nil {
		f.search.cancel()
	}
	if f.search.timer != nil {
		f.search.timer.Stop()
	}
	f.tree.Close()
	for _, d := range f.docs {
		d.Close()
	}
}
func (a *application) dirtyRoot(root string) bool {
	dirty := false
	identity := fileIdentity(root)
	a.eachWindow(func(owner *application) {
		for _, f := range owner.files {
			if f.closed {
				continue
			}
			owned := f.root == root || fileIdentity(f.root) == identity
			for _, d := range f.docs {
				if (d.Dirty() || d.Saving) && (owned || pathWithin(root, d.Path())) {
					dirty = true
				}
			}
		}
	})
	return dirty
}
func (a *application) anyDirty() bool {
	for _, f := range a.files {
		if f.closed {
			continue
		}
		for _, d := range f.docs {
			if d.Dirty() || d.Saving {
				return true
			}
		}
	}
	return false
}
func (a *application) anySaving() bool {
	for _, f := range a.files {
		for _, d := range f.docs {
			if d.Saving {
				return true
			}
		}
	}
	return false
}
func (a *application) openFile(f *fileWorkspace, path string) {
	a.openFileRoot(f, path, "")
}

// A nonempty readRoot is granted only by an explicit native file choice.
// Ordinary tree/search/command opens retain workspace containment.
func (a *application) openFileRoot(f *fileWorkspace, path, readRoot string, explorer ...bool) {
	fromTree := len(explorer) > 0 && explorer[0]
	if f == nil || f.closed {
		a.reportError("Open: workspace closed")
		return
	}
	keepSCM := a.scmVisible && a.fileSpace() == f && f.scm != nil
	showInSCM := func() {
		if keepSCM && a.scmVisible && a.fileSpace() == f {
			if !f.scm.editor {
				f.scm.stopLive()
				if f.scm.review != nil {
					f.scm.review.reviewBuild++
					f.scm.review.reviewLoading = false
				}
			}
			f.scm.editor = true
		}
	}
	if a.sourcePathLocked(path) {
		a.reportError("Wait for the SCM index operation to finish.")
		return
	}
	a.cancelLayoutRestore(f)
	a.cancelReopen(f)
	targetColumn := a.imageOpenColumn(f)
	request := a.beginPreviewOpen(targetColumn, path, fromTree)
	if imageview.IsImage(path) {
		a.openImageRoot(f, path, readRoot, request)
		if keepSCM {
			a.scmVisible = true
			showInSCM()
		}
		if fromTree {
			a.keepExplorerFocus(f)
		}
		return
	}
	a.closePreferences()
	if !keepSCM {
		a.scmVisible = false
	}
	for _, d := range f.docs {
		if d.Path() == path {
			existing := slices.ContainsFunc(targetColumn.tabs, func(v *editor.Document) bool { return v.SameBuffer(d) })
			shown := a.showDocumentIn(f, targetColumn, d, true)
			showInSCM()
			if !fromTree {
				a.keepPreviewTab(f, targetColumn, columnTab{doc: shown})
			} else if !existing {
				a.finishPreviewOpen(f, targetColumn, columnTab{doc: shown}, request)
			}
			a.finishOpen(f, shown)
			shown.Focus()
			if fromTree {
				a.keepExplorerFocus(f)
			}
			a.showFiles = true
			a.tabTerminal = false
			return
		}
	}
	if f.opening[path] {
		return
	}
	f.opening[path] = true
	focusColumn := f.currentColumn()
	go func() {
		root := f.root
		var d *editor.Document
		var err error
		if readRoot != "" {
			root = readRoot
			err = validateLocalFile(path)
		}
		if err == nil {
			d, err = editor.Open(root, path, func() { a.post(func() {}) })
		}
		a.post(func() {
			delete(f.opening, path)
			if f.closed {
				if d != nil {
					d.Close()
				}
				return
			}
			if request != nil && targetColumn.previewPending != request {
				delete(f.afterOpen, path)
				if d != nil {
					d.Close()
				}
				return
			}
			if err != nil {
				if targetColumn.previewPending == request {
					targetColumn.previewPending = nil
				}
				f.pruneDiffColumn(targetColumn)
				a.reportError("Open: " + err.Error())
				return
			}
			col := targetColumn
			if col != nil && !slices.Contains(f.columns, col) {
				d.Close()
				delete(f.afterOpen, path)
				a.reportError("Open canceled: target editor column closed")
				return
			}
			if col == nil && len(f.columns) > 0 {
				col = f.columns[0]
			}
			focus := focusColumn == f.currentColumn()
			keepTree := fromTree && (request == nil || !request.keep) && a.fileSpace() == f && a.previewListFocused()
			f.docs = append(f.docs, d)
			shown := a.showDocumentIn(f, col, d, focus)
			showInSCM()
			a.finishPreviewOpen(f, col, columnTab{doc: shown}, request)
			a.finishOpen(f, shown)
			if !focus {
				shown.ClearFocus()
			}
			if keepTree {
				a.keepExplorerFocus(f)
			}
			f.tree.Watch(path)
			a.status = "Opened " + f.tree.Rel(path)
		})
	}()
	a.showFiles = true
	a.tabTerminal = false
}
func (a *application) saveFile(f *fileWorkspace, d *editor.Document) {
	if d == nil || d.Saving || a.hunkBusyRoot == f.root || a.fileBusyRoot == f.root || !d.Untitled() && a.sourcePathLocked(d.Path()) {
		return
	}
	if d.Untitled() {
		a.queueUntitledSave(f, d)
		return
	}
	r, err := d.PrepareSave()
	if err != nil {
		a.reportError(err.Error())
		return
	}
	d.Saving = true
	go func() {
		err := editor.WriteSave(r)
		a.post(func() {
			d.Saving = false
			if err != nil {
				a.reportError("Save: " + err.Error())
				a.checkDisk(f, d, false)
				return
			}
			d.Saved(r)
			// A save owned by the app is a definite change. Explicitly request
			// its session diff rather than relying only on watcher delivery.
			for _, s := range a.sessions {
				if s.data.Dir == f.root {
					a.refreshSession(s)
				}
			}
			a.status = "Saved " + f.tree.Rel(d.Path())
			a.checkDisk(f, d, false)
		})
	}()
}
func (a *application) checkDisk(f *fileWorkspace, d *editor.Document, force bool) {
	if d == nil || d.Untitled() {
		return
	}
	d = d.Primary()
	if f.closed || !f.containsDocument(d) {
		return
	}
	if a.fileBusyRoot == f.root || a.sourcePathLocked(d.Path()) {
		f.checkAgain[d] = true
		return
	}
	if f.checking[d] {
		f.checkAgain[d] = true
		return
	}
	f.checking[d] = true
	version := d.Version()
	fingerprint := d.DiskFingerprint()
	path, readRoot, expectedPath := d.Path(), d.Root, d.DiskPath()
	go func() {
		data, err := editor.ReadDisk(readRoot, path, expectedPath)
		a.post(func() {
			delete(f.checking, d)
			if f.closed || !f.containsDocument(d) {
				return
			}
			if a.sourcePathLocked(path) {
				f.checkAgain[d] = true
				return
			}
			if path != d.Path() || version != d.Version() || fingerprint != d.DiskFingerprint() {
				if force {
					a.status = "Reload cancelled: buffer changed while reading."
				}
				f.checkAgain[d] = true
			} else if e := d.ObserveDisk(data, err, force); e != nil {
				a.reportError("Disk: " + e.Error())
			}
			if f.checkAgain[d] {
				delete(f.checkAgain, d)
				a.checkDisk(f, d, false)
			}
		})
	}()
}
func (a *application) closeFile(f *fileWorkspace, d *editor.Document) {
	if f == nil || f.closed || d == nil {
		return
	}
	if d.Saving || a.fileBusyRoot == f.root || !d.Untitled() && a.sourcePathLocked(d.Path()) {
		return
	}
	if f.viewCount(d) > 1 {
		for _, col := range f.columns {
			if slices.Contains(col.tabs, d) {
				a.rememberClosedFile(f, d)
				a.releaseColumnView(f, col, d)
				return
			}
		}
	}
	if d.Dirty() {
		f.pendingClose = d
		return
	}
	a.rememberClosedFile(f, d)
	a.discardFile(f, d)
}
func (a *application) discardFile(f *fileWorkspace, d *editor.Document) {
	primary := d.Primary()
	for _, col := range slices.Clone(f.columns) {
		for _, v := range slices.Clone(col.tabs) {
			if v.SameBuffer(primary) {
				a.releaseColumnView(f, col, v)
			}
		}
	}
	d = primary
	if s := f.svg[d]; s != nil {
		s.cancel()
		delete(f.svg, d)
	}
	if m := f.previews[d]; m != nil {
		m.cancel()
		delete(f.previews, d)
	}
	for i, v := range f.docs {
		if v == d {
			f.docs = append(f.docs[:i], f.docs[i+1:]...)
			break
		}
	}
	if !d.Untitled() {
		f.tree.Unwatch(d.Path())
	}
	if s := f.find[d]; s != nil {
		s.open = false
		s.generation++
		delete(f.find, d)
	}
	d.Close()
	if f.active == d {
		f.active = nil
		if len(f.docs) > 0 {
			f.active = f.docs[len(f.docs)-1]
		}
	}
	f.pendingClose = nil
	a.scheduleFileLayout(f)
}
func (a *application) fileView(c *ui.Context) {
	f := a.fileSpace()
	if f == nil {
		return
	}
	defer func() {
		if s := f.layout; s != nil && s.openDirs != f.outline.Open.Len() {
			s.openDirs = f.outline.Open.Len()
			a.scheduleFileLayout(f)
		}
	}()
	ui.Column(c.Key("files:" + f.root)).Grow(1).MinHeight(0).Gap(6).Children(func() {
		ui.Row(c).Grow(1).MinHeight(0).AlignItems(ui.Stretch).Children(func() {
			if !a.settings.SidebarRight {
				a.fileSidebarView(c.Key("file-sidebar:"+f.root), f)
			}
			a.fileColumnsView(c.Key("file-editors:"+f.root), f)
			if a.settings.SidebarRight {
				a.fileSidebarView(c.Key("file-sidebar:"+f.root), f)
			}

		})
	})
}
func (a *application) openQuick() {
	a.commandMode = false
	f := a.fileSpace()
	if f == nil {
		return
	}
	a.quickOpen = true
	f.stale = true // New files can appear in directories the lazy tree has not watched yet.
	a.quickQuery = ""
	a.quickSelection = 0
	a.refreshIndex(f)
}
func (a *application) refreshIndex(f *fileWorkspace) {
	if f.loose {
		f.index = []string{}
		for _, d := range f.docs {
			if !d.Untitled() {
				f.index = append(f.index, d.Path())
			}
		}
		for _, v := range f.images {
			if !slices.Contains(f.index, v.path) {
				f.index = append(f.index, v.path)
			}
		}
		f.stale, f.indexing = false, false
		return
	}
	if f.indexing || (!f.stale && f.index != nil) {
		return
	}
	f.indexing = true
	f.stale = false
	go func() {
		files := tree.Index(f.root)
		a.post(func() {
			f.index = files
			f.indexing = false
			if f.stale && a.quickOpen {
				a.refreshIndex(f)
			}
		})
	}()
}
func (a *application) quickView(c *ui.Context) {
	if !a.quickOpen {
		return
	}
	if a.commandMode || strings.HasPrefix(strings.TrimSpace(a.quickQuery), ">") {
		a.commandView(c)
		return
	}
	f := a.fileSpace()
	if f == nil {
		return
	}
	if strings.HasPrefix(strings.TrimSpace(a.quickQuery), "@") {
		a.symbolView(c, f)
		return
	}
	results := tree.Fuzzy(f.index, a.quickQuery, 40)
	choose := func(i int) {
		if i >= 0 && i < len(results) {
			path := f.index[results[i].Index]
			if f.loose {
				a.openFileRoot(f, path, filepath.Dir(path))
			} else {
				a.openFile(f, filepath.Join(f.root, filepath.FromSlash(path)))
			}
			a.settingsOpen = false
			a.quickOpen = false
		}
	}
	ui.Overlay(c, func() {
		back := ui.Column(c).Fill().Center().Background(a.pal.Editor.Alpha(0.9))
		if a.escapeOverlay(back) {
			a.closeQuick()
		}
		back.Children(func() {
			ui.Column(c).Width(640).MaxWidthPercent(94).MaxHeightPercent(85).Padding(12).Gap(8).Background(panel).Border(1, a.pal.Border).Radius(10).Role(ui.RoleDialog).Label(a.tr("Quick Open")).Children(func() {
				ui.Text(c, a.tr("QUICK OPEN · ")+filepath.Base(f.root)).Bold()
				in := a.textInput(c, &a.quickQuery).Label(a.tr("Quick Open")).Placeholder(a.tr("File name · :line:column")).AutoFocus()
				if in.Changed() {
					a.quickSelection = 0
				}
				if a.defaultShortcut(in, "picker.next", 0, ui.KeyDown) {
					a.quickSelection = min(a.quickSelection+1, len(results)-1)
				}
				if a.defaultShortcut(in, "picker.previous", 0, ui.KeyUp) {
					a.quickSelection = max(a.quickSelection-1, 0)
				}
				if in.Submitted() {
					if line, col, ok := gotoLine(a.quickQuery); ok {
						if line > 0 && f.active != nil {
							f.active.GoTo(line, col)
							a.showFiles = true
							a.tabTerminal = false
							a.quickOpen = false
						}
					} else {
						choose(a.quickSelection)
					}
				}
				ui.Button(c, a.tr("Close · Esc")).OnClick(a.closeQuick)
				if f.indexing {
					ui.Text(c, a.tr("Indexing files…")).TextColor(muted)
				}
				ui.Scroll(c).MaxHeight(420).Children(func() {
					ui.Column(c).Gap(3).Children(func() {
						for i, m := range results {
							label := f.index[m.Index]
							if i == a.quickSelection {
								label = "▸ " + label
							}
							ui.Button(c.Key(fmt.Sprint(i)), label).OnClick(func() { choose(i) })
						}
					})
				})
				if strings.HasPrefix(strings.TrimSpace(a.quickQuery), ":") {
					ui.Text(c, a.tr("Enter jumps to a line in the active file.")).TextColor(muted)
				}
			})
		})
	})
}
