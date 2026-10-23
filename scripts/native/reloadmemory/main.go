// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Local retained-undo control. Explicit GC is used here, never by the native cohort.
package main

import (
	"encoding/json"
	"fmt"
	"mana/internal/mayoi/editor"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"strings"
)

func main() {
	root, err := filepath.Abs(os.Args[1])
	must(err)
	must(os.Mkdir(root, 0700))
	docs := make([]*editor.Document, 8)
	for i := range docs {
		p := filepath.Join(root, fmt.Sprintf("file%d.go", i))
		must(os.WriteFile(p, body(0), 0600))
		docs[i], err = editor.Open(root, p, func() {})
		must(err)
	}
	emit(root, "baseline", 0)
	runtime.KeepAlive(docs)
	last := 0
	for _, n := range []int{432, 864, 8000, 16000} {
		for i := last; i < n; i++ {
			must(docs[i%8].ObserveDisk(body(i+1), nil, false))
		}
		emit(root, fmt.Sprintf("reload-%d", n), n)
		runtime.KeepAlive(docs)
		last = n
	}
	counts := make([]int, 8)
	for i, d := range docs {
		for d.Undo() {
			counts[i]++
		}
		if counts[i] != 1000 {
			panic(fmt.Sprintf("undo count %d", counts[i]))
		}
		d.Close()
	}
	b, _ := json.Marshal(map[string]any{"undoStepsPerDocument": counts, "forcedGC": "control experiment only; native cohort remains unforced"})
	fmt.Println(string(b))
	docs = nil
	emit(root, "closed", last)
}
func body(n int) []byte {
	return []byte(fmt.Sprintf("// RESOURCE-SOAK-%06d\npackage soak\n", n) + strings.Repeat("// fixed-size source content\n", 256))
}
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func emit(root, label string, n int) {
	runtime.GC()
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	b, _ := json.Marshal(map[string]any{"stage": label, "reloads": n, "heapAlloc": m.HeapAlloc, "heapInuse": m.HeapInuse, "heapObjects": m.HeapObjects, "sys": m.Sys, "released": m.HeapReleased, "forcedGC": m.NumForcedGC})
	fmt.Println(string(b))
	f, e := os.Create(filepath.Join(root, label+".heap"))
	must(e)
	must(pprof.WriteHeapProfile(f))
	must(f.Close())
}
