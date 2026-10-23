//go:build !darwin

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"errors"
	"os/exec"
)

func startOwned(*exec.Cmd) (func(), func() bool, error) {
	return nil, nil, errors.New("native macOS process ownership requires macOS")
}
