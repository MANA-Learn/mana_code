package main

import (
	"context"
	"errors"
	"github.com/egoist/mygo/ui"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/markdown"
	"mana/internal/mayoi/remote"
	"mana/internal/mayoi/settings"
	"mana/internal/mayoi/vfs"
	"mana/internal/sshtest"
	"mana/internal/workspace"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestSSHProjectFilesSearchSaveAndReconnect(t *testing.T) {
	h := sshtest.Start(t)
	root := h.Dir
	for _, args := range [][]string{{"init"}, {"config", "user.name", "SSH test"}, {"config", "user.email", "ssh@mana.local"}, {"config", "core.autocrlf", "false"}} {
		if _, e := workspace.Git(root, args...); e != nil {
			t.Fatal(e)
		}
	}
	file := filepath.Join(root, "README.md")
	if _, e := vfs.WriteFile(file, []byte("# Remote acceptance\n"), 0644); e != nil {
		t.Fatal(e)
	}
	for _, args := range [][]string{{"add", "."}, {"commit", "-m", "base"}} {
		if _, e := workspace.Git(root, args...); e != nil {
			t.Fatal(e)
		}
	}
	store, e := workspace.New(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	q := make(chan func(), 4096)
	a := &application{store: store, sshDialog: true, sshURL: remote.URL(root), dispatch: func(fn func()) { q <- fn }}
	tt := ui.NewTester(a.view, 1440, 1000)
	defer func() {
		for _, f := range a.files {
			f.close()
		}
		for _, v := range a.sshHosts {
			v.unsubscribe()
		}
	}()
	pump := func(until func() bool) {
		t.Helper()
		deadline := time.NewTimer(60 * time.Second)
		defer deadline.Stop()
		for !until() {
			select {
			case fn := <-q:
				fn()
				tt.Frame()
			case <-deadline.C:
				t.Fatal("SSH UI timed out: " + a.status)
			}
		}
		tt.Frame()
	}
	if e := tt.Click("Connect SSH project"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return !a.busy })
	if a.project != root {
		t.Fatal("wrong connected project", a.project, a.status)
	}
	f := a.fileSpace()
	pump(func() bool { return f.tree.Loaded(root) })
	if e := tt.Click("README.md"); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return f.active != nil })
	d := f.active
	d.Focus()
	tt.Frame()
	pump(func() bool { return f.blame != nil && f.blame.done })
	if !strings.Contains(f.blame.text, "SSH test, ") || !strings.Contains(f.blame.text, " · base") {
		t.Fatal("remote blame failed", f.blame.text)
	}
	a.openQuick()
	pump(func() bool { return !f.indexing })
	a.quickOpen = false
	a.openSearch()
	f.search.options.Query = "acceptance"
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running })
	if len(f.search.result.Files) != 1 {
		t.Fatal("remote search failed", f.search.err)
	}
	// Closed-file replacement uses the same real OpenSSH conflict-checked save.
	replacePath := filepath.Join(root, "replace-remote.txt")
	if _, err := vfs.WriteFile(replacePath, []byte("needle\r\n"), 0600); err != nil {
		t.Fatal(err)
	}
	f.search.options.Query = "needle"
	f.search.with = "thread"
	a.scheduleSearch(f)
	pump(func() bool { return !f.search.running && f.search.result.Count == 1 })
	a.askSearchReplace(f, f.search.result.Files, -1)
	if f.search.replacePrompt == nil {
		t.Fatal("remote replacement did not ask", a.status)
	}
	a.performSearchReplace(f, f.search.replacePrompt)
	pump(func() bool { return !a.busy })
	replaced, err := vfs.ReadFile(replacePath)
	if err != nil || string(replaced) != "thread\r\n" {
		t.Fatal("remote replacement", string(replaced), err, a.status)
	}
	a.showSearch = false
	d.SetText("# Saved remote document\n")
	d.GoTo(1, 1)
	tt.Frame()
	pump(func() bool { base, hs, v := d.Changes(); return base != nil && len(hs) == 1 && v == d.Version() })
	if !a.runCommand("git.stageChange") {
		t.Fatal("remote buffer stage unavailable", a.status)
	}
	pump(func() bool { return !a.busy })
	if staged, err := workspace.Git(root, "show", ":README.md"); err != nil || string(staged) != d.Text() {
		t.Fatal("remote buffer stage", string(staged), err, a.status)
	}
	if disk, err := vfs.ReadFile(file); err != nil || string(disk) != "# Remote acceptance\n" || !d.Dirty() {
		t.Fatal("remote staging wrote buffer to disk", err)
	}
	// Review the staged bytes and a newer unsaved snapshot over real SSH.
	d.SetText("# Newer unsaved remote document\n")
	a.openSCM()
	tt.Frame()
	preview := f.sourceControl()
	pump(func() bool { return !preview.running && preview.status != nil })
	a.requestSCMReview(f, scmChoice{all: true, key: "all"})
	tt.Frame()
	pump(func() bool {
		if preview.review == nil || preview.review.reviewModel == nil || preview.reviewRunning {
			return false
		}
		staged, working := false, false
		for _, in := range preview.review.reviewModel.Files {
			if in.Path != "README.md" {
				continue
			}
			staged = staged || in.Layer == "Staged" && in.New == "# Saved remote document\n"
			working = working || in.Layer == "Unstaged" && in.Old == "# Saved remote document\n" && in.New == d.Text()
		}
		return staged && working
	})
	if a.sourceIndexAllowed(f) {
		t.Fatal("remote live diff bypassed dirty-buffer guard")
	}
	if disk, err := vfs.ReadFile(file); err != nil || string(disk) != "# Remote acceptance\n" {
		t.Fatal("remote live diff wrote disk", err)
	}
	if staged, err := workspace.Git(root, "show", ":README.md"); err != nil || string(staged) != "# Saved remote document\n" {
		t.Fatal("remote live diff wrote index", err)
	}
	a.keepSCMDiffTab()
	tt.Frame()
	remoteDiff := a.activeDiffTab()
	pump(func() bool {
		return remoteDiff != nil && remoteDiff.state.review != nil && !remoteDiff.state.reviewRunning && remoteDiff.state.review.reviewModel != nil
	})
	if a.commentReviewView() != remoteDiff.state.review || !a.runCommand("git.openChanges") {
		t.Fatal("remote retained diff did not route review/file actions")
	}
	pump(func() bool { return a.activeDiffTab() == nil && f.active == d })
	a.scmVisible = false
	d.SetText("# Saved remote document\n")
	tt.Frame()
	a.saveFile(f, d)
	pump(func() bool { return !d.Saving })
	data, e := vfs.ReadFile(file)
	if e != nil || d.Dirty() || string(data) != d.Text() {
		t.Fatal("remote save", e, a.status)
	}
	a.runSourceIndex(f, false, false, true)
	pump(func() bool { return !a.busy })
	if restored, err := workspace.Git(root, "show", ":README.md"); err != nil || string(restored) != "# Remote acceptance\n" {
		t.Fatal("remote staged-buffer undo", string(restored), err, a.status)
	}
	if !a.runCommand("git.openChanges") {
		t.Fatal("remote Open Changes unavailable", a.status)
	}
	g := requireChangesTab(t, a)
	pump(func() bool {
		return !g.running && !g.reviewRunning && g.review != nil && !g.review.reviewLoading && g.review.reviewModel != nil && g.revealPath == "" && g.review.reviewRevealPath == ""
	})
	rows := g.review.reviewRows()
	if at := g.review.reviewCursor; at < 0 || at >= len(rows) || g.review.reviewModel.Files[rows[at].File].Path != "README.md" {
		t.Fatal("remote Open Changes selected another file")
	}
	if !a.runCommand("git.openChanges") || a.scmVisible || f.active != d {
		t.Fatal("remote diff did not return to the existing file", a.status)
	}
	pump(func() bool { return f.gitMetadata != nil && f.gitMetadata.loaded && !f.gitMetadata.running })
	metadataBefore := f.gitMetadata.stamp
	if _, err := workspace.Git(root, "commit", "-am", "external remote commit"); err != nil {
		t.Fatal(err)
	}
	// The real window schedules c.After; this harness needs one wake-up to
	// advance that host frame while waiting on the application's queue.
	wakeMetadata := time.AfterFunc(3500*time.Millisecond, func() { a.post(func() {}) })
	defer wakeMetadata.Stop()
	tt.Frame()
	pump(func() bool {
		base, hs, v := d.Changes()
		return base != nil && len(hs) == 0 && v == d.Version() && f.gitMetadata.stamp.head != metadataBefore.head
	})
	if d.Dirty() || d.Text() != "# Saved remote document\n" {
		t.Fatal("remote metadata refresh changed the buffer")
	}
	// Exercise the shared file actions over actual system OpenSSH, including
	// exclusive creation, a live dirty-buffer rename and explicit deletion.
	runFile := func(action, old, value string) {
		t.Helper()
		p := &filePrompt{workspace: f, action: action, path: old, value: value}
		a.filePrompt = p
		a.runFileAction(p)
		pump(func() bool { return !a.busy })
		if p.err != "" {
			t.Fatal(action, p.err)
		}
	}
	runFile("New file", "", "remote-created.txt")
	created := filepath.Join(root, "remote-created.txt")
	pump(func() bool { return f.active != nil && f.active.Path() == created && len(f.opening) == 0 })
	buffer := f.active
	buffer.SetText("unsaved remote buffer\n")
	runFile("Rename", created, "remote-renamed.txt")
	if buffer.Text() != "unsaved remote buffer\n" || !buffer.Dirty() {
		t.Fatal("remote rename lost dirty buffer")
	}
	a.saveFile(f, buffer)
	pump(func() bool { return !buffer.Saving })
	if buffer.Dirty() {
		t.Fatal("renamed remote file could not save", a.status)
	}
	runFile("Delete", buffer.Path(), "")
	f.active = d
	p := markdown.Parse(d.Text(), file, root, nil, func() bool { return true })
	if !strings.Contains(p.Text(), "Saved remote document") {
		t.Fatal("remote markdown")
	}
	// A restart restores metadata over actual system SSH; it does not restart
	// a terminal or copy unsaved text into the session state.
	a.splitFileRight()
	a.scheduleFileLayout(f)
	a.persistFileLayout(f)
	a.settings = settings.Load(a.settings.Path())
	f.close()
	delete(a.files, root)
	f = a.fileSpace()
	a.beginFileLayout(f)
	pump(func() bool { return f.layout.loaded && !f.layout.restoring })
	if len(f.columns) != 2 || len(f.docs) != 1 || !f.columns[0].active.SameBuffer(f.columns[1].active) {
		t.Fatal("SSH shared layout did not restore", len(f.docs), len(f.columns))
	}
	for len(f.docs) > 0 {
		found := false
		for _, col := range f.columns {
			if len(col.tabs) > 0 {
				a.closeFile(f, col.tabs[0])
				found = true
				break
			}
		}
		if !found {
			t.Fatal("remote document has no owning column")
		}
	}
	if len(f.diffTabs) != 1 {
		t.Fatal("closing text tabs removed retained remote diff")
	}
	for range 2 {
		a.reopenClosed()
		pump(func() bool { return f.reopening == nil && f.active != nil })
	}
	if len(f.columns) != 2 || len(f.docs) != 1 || !f.columns[0].active.SameBuffer(f.columns[1].active) {
		t.Fatal("SSH closed file did not reopen in shared columns")
	}
	d = f.active
	d.SetText("# Unsaved buffer\n")
	if _, e = vfs.WriteFile(file, []byte("# Agent wrote this\n"), 0644); e != nil {
		t.Fatal(e)
	}
	a.checkDisk(f, d, false)
	pump(func() bool { return d.Conflict })
	if d.Text() != "# Unsaved buffer\n" {
		t.Fatal("remote change discarded dirty buffer")
	}
	_, raw, _ := remote.Split(file)
	info, _, e := h.Conn.ReadFileInfo(raw, 1024)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = h.Conn.Run(nil, `rm -f -- "$1"`, raw); e != nil {
		t.Fatal(e)
	}
	if _, e = h.Conn.WriteFileIf(raw, []byte("stale save"), info.Stamp()); !errors.Is(e, remote.ErrChanged) {
		t.Fatal("deleted file recreated", e)
	}
	if _, e = editor.ValidatePath(root, filepath.Join(root, ".git", "config")); e == nil {
		t.Fatal("Git metadata editable")
	}
	if _, e = h.Conn.Run(nil, `MSYS=winsymlinks:nativestrict ln -s "$HOME" "$1/link"`, remoteRaw(root)); e != nil {
		if runtime.GOOS != "windows" {
			t.Fatal(e)
		}
		t.Log("Windows fixture cannot create native symlinks; POSIX CI covers this case")
	} else if _, e = editor.ValidatePath(root, filepath.Join(root, "link", "config")); e == nil {
		t.Fatal("symlink escape accepted")
	}
	h.Conn.Disconnect()
	pump(func() bool { return a.sshHosts[h.Conn.Host].state == remote.Offline })
	if d.Text() != "# Unsaved buffer\n" {
		t.Fatal("disconnect lost buffer")
	}
	a.reconnectSSH(h.Conn.Host)
	pump(func() bool { return !a.busy })
	if !h.Conn.Connected() || d.Text() != "# Unsaved buffer\n" {
		t.Fatal("reconnect lost buffer", a.status)
	}
	if _, e = vfs.WriteFile(filepath.Join(root, ".mana-terminal-marker"), []byte("marker"), 0644); e != nil {
		t.Fatal(e)
	}
	argv := h.Conn.TerminalRun(remoteRaw(root), `test -f .mana-terminal-marker || exit 9; printf 'MANA_SSH_TERMINAL\007'; exit 0`)
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	out, e := exec.CommandContext(ctx, argv[0], argv[1:]...).CombinedOutput()
	if runtime.GOOS == "windows" {
		drive := strings.Split(remoteRaw(root), "/")[1]
		out = []byte(strings.ReplaceAll(string(out), strings.ToUpper(drive)+":/", "/"+drive+"/"))
	}
	if e != nil || !strings.Contains(string(out), "MANA_SSH_TERMINAL\a") {
		t.Fatalf("remote terminal %q %v", out, e)
	}
	argv = h.Conn.TerminalRun(remoteRaw(root)+"/missing", `echo WRONG_DIRECTORY`)
	out, e = exec.CommandContext(ctx, argv[0], argv[1:]...).CombinedOutput()
	if e == nil || strings.Contains(string(out), "WRONG_DIRECTORY") {
		t.Fatalf("terminal fell back to wrong directory %q %v", out, e)
	}
	isolated, e := store.Create(root, "remote auto diff")
	if e != nil {
		t.Fatal(e)
	}
	a.watchContext, a.stopWatch = context.WithCancel(context.Background())
	defer a.stopWatch()
	s := a.addSession(isolated)
	defer func() {
		if s.monitor != nil {
			s.monitor.Close()
		}
	}()
	pump(func() bool { return s.watchRevision > 0 && s.diffError == "" })
	if _, e = vfs.WriteFile(filepath.Join(isolated.Dir, "README.md"), []byte("# Automated remote agent change\n"), 0644); e != nil {
		t.Fatal(e)
	}
	pump(func() bool { return strings.Contains(s.diff, "Automated remote agent change") })
	a.requestScopeClose(false)
	if a.scopeClose != nil || s.monitor != nil || !h.Conn.Connected() || !d.Dirty() || f.closed {
		t.Fatal("closing remote session disconnected shared host or source buffer")
	}
	a.selectSession(s)
	if s.monitor == nil || !h.Conn.Connected() {
		t.Fatal("explicit remote session reopen did not restart monitor")
	}
	a.selected = nil
	h.Conn.Disconnect()
	pump(func() bool { return s.attention > 0 })
	if d.Text() != "# Unsaved buffer\n" {
		t.Fatal("background disconnect lost dirty buffer")
	}
}

func remoteRaw(p string) string { _, raw, _ := remote.Split(p); return raw }
