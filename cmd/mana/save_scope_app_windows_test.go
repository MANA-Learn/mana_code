// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"os"
	"path/filepath"
	"testing"

	"mana/internal/testfs"
)

func TestWindowsDiskReloadRejectsRetargetedWorkspace(t *testing.T) {
	for _, dirty := range []bool{false, true} {
		name := "clean"
		if dirty {
			name = "dirty"
		}
		t.Run(name, func(t *testing.T) {
			base := t.TempDir()
			first, second := filepath.Join(base, "first"), filepath.Join(base, "peer")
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
			a.settings.AutoSave = false
			d := railDocument(t, a, pump)
			if dirty {
				d.SetText("private original\n")
			}
			original := d.Text()
			if err := os.WriteFile(filepath.Join(second, "code.txt"), []byte("peer content\n"), 0600); err != nil {
				t.Fatal(err)
			}
			if err := os.Remove(alias); err != nil {
				t.Fatal(err)
			}
			testfs.Junction(t, alias, second)
			f := a.fileSpace()
			a.checkDisk(f, d, true)
			pump(func() bool { return !f.checking[d.Primary()] && d.Conflict })
			if d.Text() != original || d.Dirty() != dirty {
				t.Fatal("reload replaced the original buffer or changed its dirty state")
			}
			for _, target := range []struct{ dir, text string }{{first, "disk\n"}, {second, "peer content\n"}} {
				data, err := os.ReadFile(filepath.Join(target.dir, "code.txt"))
				if err != nil || string(data) != target.text {
					t.Fatal("reload changed disk content", target.dir, err)
				}
			}
		})
	}
}
