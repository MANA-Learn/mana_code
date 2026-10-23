// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Bounded real-console load generator, never a model request.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	if len(os.Args) != 2 {
		os.Exit(2)
	}
	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n < 1 || n > 7200 {
		os.Exit(2)
	}
	if os.Getenv("MANA_RESOURCE_PROFILE_DIR") != "" || os.Getenv("MANA_RESOURCE_SCENARIO_DIR") != "" {
		os.Exit(4)
	}
	start := time.Now()
	lines := 0
	for time.Since(start) < time.Duration(n)*time.Second {
		var b strings.Builder
		for line := 0; line < 100; line++ {
			fmt.Fprintf(&b, "MANA-OUTPUT %08d %s\r\n", lines, strings.Repeat("x", 64))
			lines++
		}
		if _, err := os.Stdout.WriteString(b.String()); err != nil {
			os.Exit(3)
		}
		time.Sleep(100 * time.Millisecond)
	}
	fmt.Fprintf(os.Stdout, "MANA-OUTPUT-END lines=%d\r\n", lines)
}
