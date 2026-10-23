// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package editor

import (
	"errors"
	"os"
	"time"

	"golang.org/x/sys/windows"
)

func localSaveRenameRetryDelay(err error, attempt int) time.Duration {
	var rename *os.LinkError
	if attempt >= 5 || !errors.As(err, &rename) || rename.Op != "rename" {
		return 0
	}
	if !errors.Is(err, windows.ERROR_ACCESS_DENIED) && !errors.Is(err, windows.ERROR_SHARING_VIOLATION) {
		return 0
	}
	return time.Duration(attempt+1) * 20 * time.Millisecond
}
