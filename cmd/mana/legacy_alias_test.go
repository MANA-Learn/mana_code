package main

import (
	"mana/internal/instance"
	"mana/internal/workspace"
	"os"
	"path/filepath"
	"testing"

	"mana/internal/mayoi/settings"
	"mana/internal/testfs"
)

func TestWindowsLegacyJunctionLookupKeepsOpenedPhysicalScope(t *testing.T) {
	for _, captureBefore := range []bool{true, false} {
		name := "snapshot_after_retarget"
		if captureBefore {
			name = "snapshot_before_retarget"
		}
		t.Run(name, func(t *testing.T) {
			base := t.TempDir()
			first, second := filepath.Join(base, "first"), filepath.Join(base, "second")
			for _, dir := range []string{first, second} {
				if err := os.Mkdir(dir, 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(filepath.Join(dir, "code.txt"), []byte("disk\n"), 0600); err != nil {
					t.Fatal(err)
				}
			}
			alias := filepath.Join(base, "alias")
			testfs.Junction(t, alias, first)
			_, _, owners, _, pump := railFixtureShape(t, 1, func(int) string { return alias }, 1200, 760)
			a := owners[0]
			d := railDocument(t, a, pump)
			d.SetText("original private\n")
			var lookup *folderLookup
			if captureBefore {
				lookup = a.folderLookup()
			}
			if err := os.Remove(alias); err != nil {
				t.Fatal(err)
			}
			testfs.Junction(t, alias, second)
			if !captureBefore {
				lookup = a.folderLookup()
			}
			if mapped, ok := lookup.rebase(filepath.Join(second, "code.txt")); ok {
				t.Errorf("new physical scope was routed to original buffer: %q", mapped)
			}
			root, _, err := lookup.resolve(second)
			if err != nil || fileIdentity(root) != fileIdentity(second) {
				t.Errorf("new physical root reused original workspace: root=%q err=%v", root, err)
			}
			if d.Text() != "original private\n" || !d.Dirty() {
				t.Fatal("lookup changed private buffer")
			}
			space := a.fileSpace()
			a.openFileBatch(space, []string{filepath.Join(second, "code.txt")}, space.currentColumn(), 0, 0)
			pump(func() bool { return space.fileBatch == nil })
			if len(space.docs) != 2 || space.active == d || space.active.Text() != "disk\n" || d.Text() != "original private\n" || !d.Dirty() {
				t.Fatal("opening the new physical file selected or replaced the original private buffer", len(space.docs), a.status)
			}
		})
	}
}

func TestWindowsLegacyJunctionReopenKeepsOriginalWorkspaceAndReview(t *testing.T) {
	root := t.TempDir()
	actual := filepath.Join(root, "actual")
	if err := os.Mkdir(actual, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(actual, "code.txt"), []byte("disk\n"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "legacy-alias")
	testfs.Junction(t, alias, actual)
	_, _, owners, _, pump := railFixtureShape(t, 1, func(int) string { return alias }, 1200, 760)
	a := owners[0]
	space := a.fileSpace()
	d := railDocument(t, a, pump)
	d.SetText("legacy private buffer\n")
	a.settings.Sessions = map[string]*settings.Session{alias: {Review: []settings.ReviewNote{{ID: "keep", Text: "legacy review"}}}}
	a.persistFileLayout(space)
	a.openFolderPath(alias)
	pump(func() bool { return !a.busy })
	if len(a.projects) != 1 || a.fileSpace() != space || space.active != d || d.Text() != "legacy private buffer\n" {
		t.Fatalf("reopening a physical alias created another workspace or hid private state: projects=%v active=%q", a.projects, a.project)
	}
	if s := a.settings.Sessions[a.project]; s == nil || len(s.Review) != 1 || s.Review[0].ID != "keep" {
		t.Fatal("legacy review state not retained")
	}
}

func TestWindowsLegacyJunctionCLIReusesDirtyPeerBufferWithMissingLeaf(t *testing.T) {
	base := t.TempDir()
	actual := filepath.Join(base, "actual")
	other := filepath.Join(base, "other")
	for _, dir := range []string{actual, other} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "code.txt"), []byte("disk\n"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(base, "legacy-alias")
	testfs.Junction(t, alias, actual)
	_, frame, owners, _, pump := railFixtureShape(t, 2, func(i int) string {
		if i == 0 {
			return alias
		}
		return other
	}, 1200, 760)
	original := railDocument(t, owners[0], pump)
	original.SetText("original private\nline two\n")
	frame.activate(owners[1])
	peer := railDocument(t, owners[1], pump)
	peer.SetText("peer private\n")
	path := filepath.Join(actual, "code.txt")
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	owners[1].acceptLaunchRequest(instance.Request{Paths: []string{path}, Position: &instance.Position{Path: path, Line: 2, Column: 1}})
	pump(func() bool {
		_, at := original.Selection()
		return frame.active == owners[0] && owners[0].fileSpace().active == original && original.Snapshot().LineAt(at) == 1 && !owners[0].busy && !owners[1].busy
	})
	if original.Text() != "original private\nline two\n" || peer.Text() != "peer private\n" || len(owners[0].projects) != 1 {
		t.Fatal("CLI rebase replaced a buffer or duplicated the old root")
	}
}

func TestWindowsLegacyJunctionStartupReadsSavedRootWithoutRewritingState(t *testing.T) {
	base := t.TempDir()
	actual := filepath.Join(base, "actual")
	if err := os.Mkdir(actual, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "legacy-alias")
	testfs.Junction(t, alias, actual)
	store, err := workspace.New(filepath.Join(base, "state"))
	if err != nil {
		t.Fatal(err)
	}
	s := settings.New(filepath.Join(store.Root, "settings.json"), settings.Default().Prefs)
	s.ProjectOrder = []string{alias}
	s.Sessions = map[string]*settings.Session{alias: {Review: []settings.ReviewNote{{ID: "keep", Text: "legacy"}}}}
	if err := s.PersistState(); err != nil {
		t.Fatal(err)
	}
	statePath := filepath.Join(store.Root, "state.json")
	before, err := os.ReadFile(statePath)
	if err != nil {
		t.Fatal(err)
	}
	a := &application{store: store}
	root, _, err := a.folderLookup().resolve(actual)
	if err != nil || root != alias {
		t.Fatal("saved alias identity was not recovered", root, err)
	}
	after, err := os.ReadFile(statePath)
	if err != nil || string(before) != string(after) {
		t.Fatal("lookup rewrote saved state", err)
	}
}

func TestWindowsLegacyJunctionLookupDoesNotTrustRetargetedMetadataAlias(t *testing.T) {
	base := t.TempDir()
	actual := filepath.Join(base, "actual")
	metadata := filepath.Join(base, ".git")
	for _, dir := range []string{actual, metadata} {
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
	}
	alias := filepath.Join(base, "legacy-alias")
	testfs.Junction(t, alias, actual)
	a := &application{project: alias, projects: []string{alias}}
	lookup := a.folderLookup()
	if got, _, err := lookup.resolve(alias); err != nil || got != alias {
		t.Fatal("initial lookup", got, err)
	}
	if err := os.Remove(alias); err != nil {
		t.Fatal(err)
	}
	testfs.Junction(t, alias, metadata)
	if _, _, err := lookup.resolve(alias); err == nil {
		t.Fatal("old identity authorized a Git metadata root")
	}
	if got, _, err := lookup.resolve(actual); err != nil || got != actual {
		t.Fatal("cached physical identity selected retargeted alias", got, err)
	}
}

func TestWindowsLegacyJunctionFileBatchReusesPrivateBuffer(t *testing.T) {
	base := t.TempDir()
	actual := filepath.Join(base, "actual")
	if err := os.Mkdir(actual, 0700); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(actual, "code.txt")
	if err := os.WriteFile(file, []byte("disk\n"), 0600); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "legacy-alias")
	testfs.Junction(t, alias, actual)
	_, _, owners, _, pump := railFixtureShape(t, 1, func(int) string { return alias }, 1200, 760)
	a := owners[0]
	space := a.fileSpace()
	d := railDocument(t, a, pump)
	d.SetText("private buffer\n")
	if err := os.Remove(file); err != nil {
		t.Fatal(err)
	}
	a.openFileBatch(space, []string{file}, space.currentColumn(), 0, 0)
	pump(func() bool { return space.fileBatch == nil })
	if len(space.docs) != 1 || space.active != d || d.Text() != "private buffer\n" {
		t.Fatal("file batch replaced or duplicated private buffer", len(space.docs))
	}
}
