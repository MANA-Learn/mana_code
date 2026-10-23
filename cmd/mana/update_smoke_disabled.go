//go:build !mana_update_smoke

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package main

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater/native"
)

func prepareUpdateSmoke(string)      {}
func (*application) runUpdateSmoke() {}
func manaUpdaterPlugin() mygo.Plugin { return native.Plugin }
