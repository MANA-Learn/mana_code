package instance

import (
	"mana/internal/testfs"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func TestWindowsJunctionStateUsesOneOwner(t *testing.T) {
	root := t.TempDir()
	state := filepath.Join(root, "state")
	if err := os.Mkdir(state, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	testfs.Junction(t, alias, state)
	owner, forwarded, err := Acquire(state, Request{})
	if err != nil || forwarded || owner == nil {
		t.Fatal("state owner", forwarded, err)
	}
	t.Cleanup(owner.Close)
	request := Request{Paths: []string{filepath.Join(root, "世界.txt")}}
	second, forwarded, err := Acquire(alias, request)
	if second != nil {
		second.Close()
	}
	if err != nil || !forwarded || second != nil {
		t.Fatal("junction created a second owner", forwarded, err)
	}
	select {
	case got := <-owner.Requests:
		if !reflect.DeepEqual(got, request) {
			t.Fatal("request changed", got)
		}
	case <-time.After(time.Second):
		t.Fatal("forwarded request missing")
	}
}
