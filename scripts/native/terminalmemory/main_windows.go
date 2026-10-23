// Copyright (c) 2026 MANA-Learn contributors
// SPDX-License-Identifier: MIT
// Independent Windows terminal-allocation control. Its explicitly labelled
// collections are not part of the unforced native application cohort.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"runtime/pprof"
	"strconv"
	"strings"
	"time"
	"unsafe"

	"github.com/egoist/mygo/plugins/terminal"
	"golang.org/x/sys/windows"
)

type memoryCounters struct {
	Size, PageFaults                                                                                                      uint32
	PeakWorkingSet, WorkingSet, PeakPagedPool, PagedPool, PeakNonPagedPool, NonPagedPool, Pagefile, PeakPagefile, Private uintptr
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}

func main() {
	if len(os.Args) != 3 {
		panic("terminalmemory <fresh output directory> <output helper>")
	}
	out, err := filepath.Abs(os.Args[1])
	must(err)
	helper, err := filepath.Abs(os.Args[2])
	must(err)
	must(os.Mkdir(out, 0700))
	log, err := os.OpenFile(filepath.Join(out, "samples.jsonl"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	must(err)
	defer log.Close()
	processMemory := windows.NewLazySystemDLL("psapi.dll").NewProc("GetProcessMemoryInfo")
	start := time.Now()
	sample := func(label string) {
		var goMem runtime.MemStats
		runtime.ReadMemStats(&goMem)
		winMem := memoryCounters{}
		winMem.Size = uint32(unsafe.Sizeof(winMem))
		ok, _, err := processMemory.Call(uintptr(windows.CurrentProcess()), uintptr(unsafe.Pointer(&winMem)), uintptr(winMem.Size))
		if ok == 0 {
			panic(err)
		}
		must(json.NewEncoder(log).Encode(map[string]any{"label": label, "seconds": time.Since(start).Seconds(), "privateBytes": winMem.Private, "workingSetBytes": winMem.WorkingSet, "goroutines": runtime.NumGoroutine(), "mem": goMem}))
		p, err := os.Create(filepath.Join(out, label+".heap"))
		must(err)
		must(pprof.WriteHeapProfile(p))
		must(p.Close())
	}
	sample("initial")
	for i := 0; i < 10; i++ {
		func() {
			t, err := terminal.New(terminal.Options{Command: []string{helper, "10"}, Dir: out, Scrollback: 2 << 20})
			must(err)
			defer t.Close()
			select {
			case <-t.Done():
			case <-time.After(30 * time.Second):
				panic("child timeout")
			}
			if t.ExitCode() != 0 || !strings.Contains(t.Text(), "MANA-OUTPUT-END") {
				panic(fmt.Sprintf("output child failed: %d", t.ExitCode()))
			}
			must(t.Close())
			if t.Text() != "" {
				panic("closed emulator retained readable output")
			}
		}()
		sample("closed-" + strconv.Itoa(i+1))
	}
	time.Sleep(120 * time.Second)
	sample("idle-unforced")
	runtime.GC()
	runtime.GC()
	sample("control-forced-gc")
	debug.FreeOSMemory()
	sample("control-free-os-memory")
	must(os.WriteFile(filepath.Join(out, "result.json"), []byte(`{"passed":true,"cycles":10,"outputSecondsPerCycle":10,"idleSeconds":120,"forcedCollectionIsIndependentControl":true,"nativeWindow":false}`), 0600))
}
