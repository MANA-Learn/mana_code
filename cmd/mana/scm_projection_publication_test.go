// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestSCMQueuedProjectionKeepsPublicationIdentityGuard(t *testing.T) {
	for _, mode := range []string{"equal-current", "different-current"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			repo, _, _ := scmFixture(t, root)
			indexPath := filepath.Join(repo.Dir, "index")
			indexBefore, err := os.ReadFile(indexPath)
			if err != nil {
				t.Fatal(err)
			}
			base, err := repo.Status()
			if err != nil {
				t.Fatal(err)
			}
			f := &fileWorkspace{root: root}
			q := make(chan func(), 16)
			a := &application{project: root, files: map[string]*fileWorkspace{root: f}, dispatch: func(fn func()) { q <- fn }}
			g := f.sourceControl()
			t.Cleanup(func() {
				g.cancel()
				if g.timer != nil {
					g.timer.Stop()
				}
			})
			g.repo, g.status = repo, base
			g.historyHead, g.historyN, g.historyAll = base.Head, g.limit, g.all
			g.rows = buildSCMRows(root, base, nil, g.limit)
			beforeRows := g.rows
			if len(beforeRows) == 0 {
				t.Fatal("missing fixture rows")
			}
			g.stale = true
			a.followSCM(f)
			var publish func()
			select {
			case publish = <-q:
			case <-time.After(10 * time.Second):
				t.Fatal("SCM worker did not complete")
			}
			newer := *base
			if mode == "different-current" {
				newer.Ahead++
			}
			g.status = &newer
			publish()
			if g.running || g.err != "" || g.statusRead != 1 {
				t.Fatal("queued status read did not publish", g.err)
			}
			if mode == "equal-current" && g.status != &newer {
				t.Fatal("queued equal read replaced the current cache identity")
			}
			if mode == "different-current" && (g.status == base || g.status == &newer || !g.status.Equal(base)) {
				t.Fatal("queued read reused an obsolete projection identity instead of the fresh snapshot")
			}
			if len(g.rows) == 0 || &g.rows[0] != &beforeRows[0] {
				t.Fatal("unchanged worker input rebuilt rows")
			}
			indexAfter, err := os.ReadFile(indexPath)
			if err != nil || !bytes.Equal(indexBefore, indexAfter) {
				t.Fatal("read-only SCM publication changed the index", err)
			}
		})
	}
}
