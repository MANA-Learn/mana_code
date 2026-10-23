package main

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"mana/internal/physicalpath"
)

func TestStartupFolderIdentityDoesNotWaitForGit(t *testing.T) {
	root := t.TempDir()
	scmFixture(t, root)
	physical, err := physicalpath.Resolve(root)
	if err != nil {
		t.Fatal(err)
	}
	// An unavailable Git executable must not stop validation of a directory.
	// Capability is deliberately not inferred by this path.
	t.Setenv("PATH", t.TempDir())
	p := &folderLookup{physical: map[string]string{}, fileScopes: map[string]string{}, rootScopes: map[string]string{}}
	got, actual, err := p.resolveForStartup(root)
	if err != nil || fileIdentity(got) != fileIdentity(physical) || fileIdentity(actual) != fileIdentity(physical) {
		t.Fatal("startup identity depends on Git", got, actual, err)
	}
	if _, _, err = p.resolveForStartup(filepath.Join(root, ".git")); err == nil {
		t.Fatal("startup accepted Git metadata")
	}
	if _, _, err = p.resolveForStartup(filepath.Join(root, "code.txt")); err == nil {
		t.Fatal("startup accepted a file as a folder")
	}
}

func TestStartupFolderProbeLeavesFilesAndPrivateBuffersAvailable(t *testing.T) {
	a, f, d, _, pump := keyEditor(t)
	physical, err := physicalpath.Resolve(f.root)
	if err != nil {
		t.Fatal(err)
	}
	started, release := make(chan struct{}), make(chan struct{})
	defer func() {
		select {
		case <-release:
		default:
			close(release)
		}
	}()
	d.SetText("private 中文 😀\n")
	a.beginFolderCapability(f.root, physical, func(ctx context.Context, _ string) bool {
		close(started)
		select {
		case <-release:
			return true
		case <-ctx.Done():
			return false
		}
	})
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("probe did not start")
	}
	if a.busy || a.sessionFolderAvailable() || a.folderProbes[f.root] == nil {
		t.Fatal("pending capability either allowed sessions or blocked the editor")
	}
	other := filepath.Join(f.root, "other.txt")
	if err := os.WriteFile(other, []byte("read while checking\n"), 0600); err != nil {
		t.Fatal(err)
	}
	a.openFile(f, other)
	pump(func() bool { return f.active != nil && f.active.Path() == other })
	if d.Text() != "private 中文 😀\n" || !d.Dirty() || a.folderProbes[f.root] == nil {
		t.Fatal("background check lost a private buffer or was not delayed")
	}
	close(release)
	pump(func() bool { return a.folderProbes[f.root] == nil })
	if !a.sessionFolderAvailable() {
		t.Fatal("successful check did not enable isolated sessions")
	}
}

func TestStartupFolderProbeCannotReplaceNewerResult(t *testing.T) {
	root := t.TempDir()
	physical, err := physicalpath.Resolve(root)
	if err != nil {
		t.Fatal(err)
	}
	q := make(chan func(), 8)
	a := &application{project: root, dispatch: func(fn func()) { q <- fn }}
	started, release := make(chan struct{}), make(chan struct{})
	a.beginFolderCapability(root, physical, func(context.Context, string) bool {
		close(started)
		<-release // Deliberately emulate a late result that ignores cancellation.
		return false
	})
	<-started
	a.setFolderCapability(root, true)
	close(release)
	select {
	case fn := <-q:
		fn()
	case <-time.After(time.Second):
		t.Fatal("old result did not arrive")
	}
	if !a.sessionFolderAvailable() || a.folderProbes[root] != nil {
		t.Fatal("older check overwrote newer capability")
	}
}

func TestStartupFolderProbeReadsRealHeadAndStopsWithOwner(t *testing.T) {
	for _, hasHead := range []bool{false, true} {
		root := t.TempDir()
		if hasHead {
			scmFixture(t, root)
		}
		physical, err := physicalpath.Resolve(root)
		if err != nil {
			t.Fatal(err)
		}
		q := make(chan func(), 8)
		a := &application{project: root, dispatch: func(fn func()) { q <- fn }}
		a.beginFolderCapability(root, physical, readFolderHead)
		select {
		case fn := <-q:
			fn()
		case <-time.After(5 * time.Second):
			t.Fatal("real HEAD probe timeout")
		}
		if a.sessionFolderAvailable() != hasHead {
			t.Fatal("wrong real HEAD capability", hasHead)
		}
		ctx, stop := context.WithCancel(context.Background())
		a.watchContext = ctx
		started := make(chan struct{})
		a.beginFolderCapability(root, physical, func(ctx context.Context, _ string) bool { close(started); <-ctx.Done(); return true })
		<-started
		a.nativeClosed = true
		stop()
		select {
		case fn := <-q:
			fn()
		case <-time.After(time.Second):
			t.Fatal("owner cancellation did not stop probe")
		}
		if a.folderSessions[root] || a.folderProbes[root] != nil {
			t.Fatal("closed owner acquired capability")
		}
	}
}
