package cli

import (
	"crypto/rand"
	"encoding/hex"
	"golang.org/x/sys/windows/registry"
	"path/filepath"
	"testing"
)

func TestWindowsRegistryAdapterUsesIsolatedKeyAndRetainsType(t *testing.T) {
	var nonce [16]byte
	if _, err := rand.Read(nonce[:]); err != nil {
		t.Fatal(err)
	}
	name := `Software\MANA-CLI-test-` + hex.EncodeToString(nonce[:])
	k, existing, err := registry.CreateKey(registry.CURRENT_USER, name, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	k.Close()
	if existing {
		t.Fatal("test key unexpectedly exists")
	}
	t.Cleanup(func() {
		if err := registry.DeleteKey(registry.CURRENT_USER, name); err != nil {
			t.Error("test key cleanup", err)
		}
	})
	store := userPathStore{keyName: name} // Never Environment; no broadcast.
	value := PathValue{Text: "isolated-first;%MANA_TEST_VARIABLE%", Expand: true}
	if err = store.Write(value); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Read(); err != nil || got != value {
		t.Fatal("expand type/read", got, err)
	}
	value.Expand = false
	if err = store.Write(value); err != nil {
		t.Fatal(err)
	}
	r := filepath.Join(t.TempDir(), "receipt.json")
	if _, err = InstallPath(store, r, cliExe(t)); err != nil {
		t.Fatal(err)
	}
	if _, err = UninstallPath(store, r); err != nil {
		t.Fatal(err)
	}
	if got, err := store.Read(); err != nil || got != value {
		t.Fatal("uninstall altered registry value/type", got, err)
	}
}
