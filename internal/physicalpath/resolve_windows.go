// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
package physicalpath

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/windows"
)

// Resolve follows filesystem reparse points through a metadata-only handle.
// Modern Go treats junctions as ModeIrregular, so EvalSymlinks alone does not
// resolve their targets. No lexical fallback is used when Windows cannot resolve.
// API contracts: learn.microsoft.com/windows/win32/api/fileapi/
// nf-fileapi-getfinalpathnamebyhandlew and nf-fileapi-createfilew.
func Resolve(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", err
	}
	open := abs
	if !strings.HasPrefix(open, `\\?\`) && !strings.HasPrefix(open, `\\.\`) {
		if strings.HasPrefix(open, `\\`) {
			open = `\\?\UNC\` + open[2:]
		} else {
			open = `\\?\` + open
		}
	}
	name, err := windows.UTF16PtrFromString(open)
	if err != nil {
		return "", &os.PathError{Op: "resolve", Path: path, Err: err}
	}
	h, err := windows.CreateFile(name, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, windows.FILE_FLAG_BACKUP_SEMANTICS, 0)
	if err != nil {
		return "", &os.PathError{Op: "resolve", Path: path, Err: err}
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 260)
	for {
		n, err := windows.GetFinalPathNameByHandle(h, &buf[0], uint32(len(buf)), 0)
		if err != nil {
			return "", &os.PathError{Op: "resolve", Path: path, Err: err}
		}
		if n == 0 {
			return "", &os.PathError{Op: "resolve", Path: path, Err: errors.New("empty physical path")}
		}
		if n < uint32(len(buf)) {
			return normalizeFinalPath(windows.UTF16ToString(buf[:n])), nil
		}
		if n > 32768 {
			return "", &os.PathError{Op: "resolve", Path: path, Err: windows.ERROR_FILENAME_EXCED_RANGE}
		}
		buf = make([]uint16, n+1)
	}
}

func normalizeFinalPath(path string) string {
	if len(path) >= 8 && strings.EqualFold(path[:8], `\\?\UNC\`) {
		path = `\\` + path[8:]
	} else if len(path) >= 7 && strings.HasPrefix(path, `\\?\`) && len(filepath.VolumeName(path[4:])) == 2 {
		path = path[4:]
	}
	return filepath.Clean(path)
}
