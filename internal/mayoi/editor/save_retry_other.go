//go:build !windows

// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package editor

import "time"

func localSaveRenameRetryDelay(error, int) time.Duration { return 0 }
