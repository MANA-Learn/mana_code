// SPDX-License-Identifier: MIT
// MANA addition to the extracted upstream path helpers. Location suffixes
// are interpreted only for an explicit --goto, preserving ordinary filenames.
package launch

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
)

func Location(arg, wd string) (path string, line, column int, err error) {
	line, column = 1, 1
	path = arg
	last := strings.LastIndexByte(path, ':')
	if last > 0 && !(last == 1 && filepath.VolumeName(path) != "" && (len(path) > 2 && (path[2] == '\\' || path[2] == '/'))) {
		n, e := strconv.Atoi(path[last+1:])
		if e != nil || n < 1 {
			return "", 0, 0, fmt.Errorf("--goto requires file:line[:column]")
		}
		line = n
		path = path[:last]
		previous := strings.LastIndexByte(path, ':')
		if previous > 0 && !(previous == 1 && filepath.VolumeName(path) != "" && (len(path) > 2 && (path[2] == '\\' || path[2] == '/'))) {
			n, e = strconv.Atoi(path[previous+1:])
			if e != nil || n < 1 {
				return "", 0, 0, fmt.Errorf("--goto requires positive line and column")
			}
			column, line = line, n
			path = path[:previous]
		}
	}
	if path == "" {
		return "", 0, 0, fmt.Errorf("--goto requires a file")
	}
	if !filepath.IsAbs(path) {
		path = filepath.Join(wd, path)
	}
	return filepath.Clean(path), line, column, nil
}
