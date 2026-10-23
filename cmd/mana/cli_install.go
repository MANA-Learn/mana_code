// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts pinned Mayoi main.go desktop.installCLI/uninstallCLI to MANA's
// asynchronous status/command panel. Tests inject installers, never real PATH.
package main

import (
	"errors"
	"mana/internal/mayoi/cli"
	"os"
	"path/filepath"
	"strings"
)

func (a *application) installCLI() {
	installer := a.cliInstall
	if installer == nil {
		installer = func() (string, error) {
			exe, err := os.Executable()
			if err != nil {
				return "", err
			}
			config, err := os.UserConfigDir()
			if err != nil {
				return "", err
			}
			return cli.InstallSystem(exe, filepath.Join(config, "MANA Code"))
		}
	}
	a.job("Installing the mana command…", func() (func(), error) {
		path, err := installer()
		if errors.Is(err, cli.ErrCanceled) {
			return func() { a.status = "CLI installation canceled" }, nil
		}
		return func() { a.status = "mana command installed: " + path + " · restart your terminal to use it" }, err
	})
}
func (a *application) uninstallCLI() {
	uninstaller := a.cliUninstall
	if uninstaller == nil {
		uninstaller = func() ([]string, error) {
			config, err := os.UserConfigDir()
			if err != nil {
				return nil, err
			}
			return cli.UninstallSystem(filepath.Join(config, "MANA Code"))
		}
	}
	a.job("Uninstalling the mana command…", func() (func(), error) {
		paths, err := uninstaller()
		if errors.Is(err, cli.ErrCanceled) {
			return func() { a.status = "CLI uninstall canceled" }, nil
		}
		return func() {
			if len(paths) == 0 {
				a.status = "No managed mana command was installed"
			} else {
				a.status = "Removed the managed mana command: " + strings.Join(paths, ", ") + " · restart your terminal"
			}
		}, err
	})
}
