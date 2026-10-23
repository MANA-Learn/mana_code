package remote_test

import (
	"context"
	"errors"
	"mana/internal/mayoi/remote"
	"mana/internal/sshtest"
	"testing"
	"time"
)

func TestStatUnderContextCancelKeepsRealSSHConnected(t *testing.T) {
	h := sshtest.Start(t)
	_, dir, _ := remote.Split(h.Dir)
	path := dir + "/quoted ' metadata.txt"
	if _, err := h.Conn.WriteFile(path, []byte("metadata")); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := h.Conn.StatUnderContext(ctx, []string{path}, dir); !errors.Is(err, context.Canceled) {
		t.Fatal("canceled stat", err)
	}
	if state, err := h.Conn.State(); state != remote.Connected {
		t.Fatal("observer cancellation disconnected SSH", state, err)
	}
	ctx, cancel = context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	infos, err := h.Conn.StatUnderContext(ctx, []string{path}, dir)
	if err != nil || infos[path] == nil || infos[path].Size() != 8 || infos[dir] == nil || !infos[dir].IsDir() {
		t.Fatal("valid stat after cancellation", infos, err)
	}
}
