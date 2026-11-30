// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Local link metadata uses os.Readlink as pinned Mayoi filecopy.go copyEntry;
// remote handling follows the existing quoted POSIX VFS command convention.
package vfs

import (
	"context"
	"errors"
	"os"
	"path"

	"mana/internal/mayoi/remote"
)

// ResolveLeafUnder validates all parent components, leaving only the final
// entry opaque. It grants no permission to read or write its target.
func ResolveLeafUnder(root, p string) (string, error) {
	if !RemoteWithin(root, p) {
		return "", errors.New("entry leaves remote workspace or names Git metadata")
	}
	host, base, ok := remote.Split(root)
	peer, file, yes := remote.Split(p)
	if !ok || !yes || peer != host || path.Clean(file) == path.Clean(base) {
		return "", errors.New("not a remote workspace entry")
	}
	if _, err := ResolveUnder(root, remote.Path(host, path.Dir(file)), true); err != nil {
		return "", err
	}
	return remote.Path(host, path.Clean(file)), nil
}

func Readlink(p string) (string, error) { return ReadlinkContext(context.Background(), p) }

func ReadlinkContext(ctx context.Context, p string) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if c, file, ok := remote.Lookup(p); ok {
		cmd, release, err := c.CommandContext(ctx, nil, `readlink -n "$1"`, file)
		if err != nil {
			return "", err
		}
		defer release()
		out, err := cmd.Output()
		if err != nil {
			return "", err
		}
		// GNU and BSD readlink -n return the target bytes without a command
		// delimiter. BSD otherwise avoids appending a second newline when
		// the target already ends in one, so stripping one loses real data.
		if len(out) == 0 {
			return "", errors.New("invalid remote readlink output")
		}
		return string(out), nil
	}
	if IsRemote(p) {
		return "", remote.ErrOffline
	}
	return os.Readlink(p)
}
