// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Source: sorrycc/Mayoi 119343b4458453c0a52f9bce8238fc5903cd9eff, cmd/mayoi/quickopen.go (gotoLine).
package main

import (
	"strconv"
	"strings"
)

// gotoLine parses ":n" or ":n:c", 1-based.
func gotoLine(query string) (line, col int, ok bool) {
	rest, found := strings.CutPrefix(strings.TrimSpace(query), ":")
	if !found {
		return 0, 0, false
	}
	parts := strings.SplitN(rest, ":", 2)
	n, err := strconv.Atoi(strings.TrimSpace(parts[0]))
	if err != nil {
		return 0, 0, rest == ""
	}
	if len(parts) == 2 {
		col, _ = strconv.Atoi(strings.TrimSpace(parts[1]))
	}
	return n, col, true
}
