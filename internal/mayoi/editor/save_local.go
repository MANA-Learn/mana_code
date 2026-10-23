// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT

package editor

import (
	"crypto/sha256"
	"errors"
	"time"

	"mana/internal/mayoi/vfs"
)

// Retry only a Windows rename sharing/access refusal. Every attempt repeats
// the original physical-scope and content guards; a file changed during the
// wait must never be overwritten. Remote conditional writes remain separate.
func writeLocalSaveWithRetry(r SaveRequest) error {
	for attempt := 0; ; attempt++ {
		err := writeLocalSaveAttempt(r)
		if err == nil {
			return nil
		}
		delay := localSaveRenameRetryDelay(err, attempt)
		if delay == 0 {
			return err
		}
		time.Sleep(delay)
	}
}

func writeLocalSaveAttempt(r SaveRequest) error {
	actual, err := ValidatePath(r.Root, r.Path)
	if err != nil {
		return err
	}
	if r.expectedPath != "" && !sameDiskPath(actual, r.expectedPath) {
		return errors.New("file location changed; save refused to protect the original scope")
	}
	current, err := vfs.ReadFileLimit(actual, maxOpenBytes)
	if err != nil {
		return err
	}
	if sha256.Sum256(current) != r.Expected {
		return errors.New("file changed on disk; save refused to preserve external changes")
	}
	_, err = vfs.WriteFile(actual, r.Data, 0644)
	return err
}
