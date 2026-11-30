//go:build linux && (amd64 || arm64)

package linux

import (
	"testing"

	"github.com/egoist/mygo/internal/platform"
)

func TestDeferredMenuReceivesItemChangesBeforeMaterialization(t *testing.T) {
	const id = 1000042
	first := &platform.MenuItem{ID: id, Label: "old", Visible: true, Enabled: true, Accelerator: "Ctrl+S"}
	second := &platform.MenuItem{ID: id, Label: "old", Visible: true, Enabled: true, Accelerator: "Ctrl+S"}
	other := &platform.MenuItem{ID: id + 1, Label: "other", Visible: true, Enabled: true}
	submenu := &platform.Menu{Items: []*platform.MenuItem{first, other}}
	a := &window{deferredMenu: &deferredMenu{menu: &platform.Menu{Items: []*platform.MenuItem{{ID: 9, Submenu: submenu}}}}}
	b := &window{deferredMenu: &deferredMenu{menu: &platform.Menu{Items: []*platform.MenuItem{second}}}}
	removal := &window{deferredMenu: &deferredMenu{menu: nil}}
	backend := &Backend{windows: map[int]*window{1: a, 2: b, 3: removal}}
	backend.UpdateMenuItem(&platform.MenuItem{ID: id, Label: "current", Visible: false, Enabled: false, Checked: true, ToolTip: "changed"})
	for _, item := range []*platform.MenuItem{first, second} {
		if item.Label != "current" || item.Visible || item.Enabled || !item.Checked || item.ToolTip != "changed" || item.Accelerator != "Ctrl+S" {
			t.Fatalf("lost queued item state: %+v", item)
		}
	}
	if other.Label != "other" || !other.Visible || !other.Enabled {
		t.Fatal("unrelated item changed")
	}
	if a.deferredMenu.menu.Items[0].Submenu != submenu {
		t.Fatal("submenu identity replaced")
	}
	if removal.deferredMenu == nil || removal.deferredMenu.menu != nil {
		t.Fatal("queued removal changed")
	}
}

func TestWindowCleanupCancelsDeferredMenuReference(t *testing.T) {
	backend := &Backend{windows: map[int]*window{}}
	w := &window{b: backend, id: 7, deferredMenu: &deferredMenu{menu: &platform.Menu{}}}
	backend.windows[w.id] = w
	token := pending.add(func(source, result ptr) { t.Fatal("closed window callback retained") })
	w.menuPending = token
	w.cleanup()
	if !w.closed || backend.window(7) != nil || w.deferredMenu != nil || w.menuPending != 0 {
		t.Fatal("closed window still published or pending")
	}
	if pending.take(token) != nil {
		t.Fatal("queued callback still retains the closed window")
	}
}
