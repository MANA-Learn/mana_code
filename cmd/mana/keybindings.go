// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapted from Mayoi cmd/mayoi/keymap.go at
// 119343b4458453c0a52f9bce8238fc5903cd9eff: keyPlace, takeKeys, keyStroke,
// windowKeys, whenContext and commandNames. MANA uses its guarded registry
// and cancels pending chords when their workspace changes.
package main

import (
	"encoding/json"
	"fmt"
	"mana/internal/mayoi/editor"
	"mana/internal/mayoi/keymap"
	"runtime"
	"slices"
	"sort"
	"strings"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

type keyPlace int

const (
	placeNone keyPlace = iota
	placeEditor
	placeInput
	placeTerminal
	placeExplorer
	placeDiff
	placeViewer
	placeSearchResults
	placeSCM
)

type keyboardState struct {
	mapping       *keymap.Map
	chord         []keymap.Stroke
	root          string
	held          ui.Key
	holding       bool
	focus         keyPlace
	stop          func()
	open          bool
	draft, error  string
	base          []byte
	existed       bool
	documentInput func(*editor.Document, ui.InputEvent) bool
	blocked       func() bool
	defaults      []commandShortcut
	chain         *commandMacro
}

func (a *application) ensureKeys() *keyboardState {
	if a.keys == nil {
		a.keys = &keyboardState{mapping: &keymap.Map{}}
		a.keys.documentInput = a.documentKeyInput
		a.keys.blocked = a.chording
		a.loadKeybindings()
	}
	return a.keys
}

func (a *application) resetKeys() {
	if a.keys != nil {
		a.keys.chord, a.keys.holding = nil, false
	}
}

func (a *application) chording() bool {
	return a.keys != nil && (len(a.keys.chord) > 0 || a.keys.holding)
}

func (a *application) keyStroke(s keymap.Stroke, where keyPlace) bool {
	k := a.ensureKeys()
	if k.mapping == nil || len(k.mapping.Bindings) == 0 {
		return false
	}
	root := a.fileRoot()
	if len(k.chord) > 0 && k.root != root {
		a.resetKeys()
	}
	seq := append(slices.Clone(k.chord), s)
	b, more := k.mapping.Lookup(seq, a.whenContext(where))
	switch {
	case more:
		k.chord, k.root = seq, root
	case b != nil:
		k.chord = nil
		bd := *b
		_, document := a.activeDocument()
		viewer := a.activeViewer()
		terminalBound := where == placeTerminal || bindingCommandID(bd.Command) == "session.markTerminalHandled"
		session := a.selected
		if terminalBound {
			session = a.currentTerminal()
		}
		var target *terminal.Terminal
		generation := 0
		if session != nil {
			target, generation = session.term, session.generation
		}
		a.post(func() {
			if a.fileRoot() != root {
				return
			}
			if where == placeEditor {
				_, active := a.activeDocument()
				if active != document {
					return
				}
			}
			if terminalBound && (a.currentTerminal() != session || session == nil || session.generation != generation || session.term != target) {
				return
			}
			if where == placeViewer && a.activeViewer() != viewer {
				return
			}
			a.runBinding(bd.Command, bd.Args, where)
		})
	case len(k.chord) > 0:
		k.chord = nil
	default:
		return false
	}
	a.post(func() {})
	return true
}

func (a *application) terminalKey(s *sessionView, gen int, mods ui.Modifiers, key ui.Key) bool {
	if s == nil || s.data == nil || s.generation != gen || !a.knownTerminal(s) || a.fileRoot() != s.data.Dir || !s.standalone && a.selected != s || s.standalone && s.owner != nil && a.selected != s.owner {
		return false
	}
	a.keyTerm = s
	if a.keyStroke(keymap.Stroke{Mods: mods, Key: key}, placeTerminal) {
		return true
	}
	if _, _, ok := a.indexedShortcut(mods, key); ok {
		root := a.fileRoot()
		a.post(func() {
			if a.fileRoot() == root && a.currentTerminal() == s && s.generation == gen && (a.nativeFrame == nil || a.nativeFrame.active == a) {
				a.runIndexedShortcut(mods, key)
			}
		})
		return true
	}
	if id, ok := a.shellSkip(keymap.Stroke{Mods: mods, Key: key}); ok {
		root := a.fileRoot()
		a.post(func() {
			if a.fileRoot() == root && a.currentTerminal() == s && s.generation == gen {
				a.runCommand(id)
			}
		})
		return true
	}
	if key == ui.KeyF && mods == ui.Cmd|ui.Shift && !a.defaultKeyDisabled("edit.findInFiles", mods, key) {
		a.post(a.openSearch)
		return true
	}
	if key == ui.KeyP && (mods == ui.Cmd || mods == ui.Ctrl) && !a.defaultKeyDisabled("go.quickOpen", mods, key) {
		a.post(a.openQuick)
		return true
	}
	return false
}

func (a *application) keyInput(ev ui.InputEvent, where keyPlace) bool {
	k := a.ensureKeys()
	if ev.Kind == ui.InputKeyUp && k.holding && k.held == ev.Key {
		k.holding = false
		a.post(func() {})
	}
	if (ev.Kind == ui.InputText || ev.Kind == ui.InputCompose) && a.chording() {
		return true
	}
	if ev.Kind != ui.InputKeyDown {
		return false
	}
	if a.keyStroke(keymap.Stroke{Mods: ev.Mods, Key: ev.Key}, where) {
		k.held, k.holding = ev.Key, true
		return true
	}
	return false
}

func (a *application) takeKeys(el ui.Element, where keyPlace) ui.Element {
	if el.Focused() {
		a.ensureKeys().focus = where
	}
	if len(a.ensureKeys().mapping.Bindings) == 0 && where != placeExplorer {
		return el
	}
	input := func(ev ui.InputEvent) bool {
		if where == placeExplorer && a.explorerInput(ev) {
			return true
		}
		return a.keyInput(ev, where)
	}
	return el.ReadOnly(a.chording()).HandleInput(input).HandleKeyFirst(input)
}

func (a *application) textInput(c *ui.Context, value *string) ui.Element {
	return a.takeKeys(ui.TextInput(c, value), placeInput)
}
func (a *application) textArea(c *ui.Context, value *string) ui.Element {
	return a.takeKeys(ui.TextArea(c, value), placeInput)
}

func (a *application) documentKeyInput(d *editor.Document, ev ui.InputEvent) bool {
	f, active := a.activeDocument()
	if f == nil || active != d {
		return false
	}
	if a.keyInput(ev, placeEditor) {
		return true
	}
	if ev.Kind == ui.InputKeyDown && ev.Key == ui.KeyF5 && (ev.Mods == ui.Alt || ev.Mods == ui.Alt|ui.Shift) {
		id, step := "git.nextChange", 1
		if ev.Mods&ui.Shift != 0 {
			id, step = "git.prevChange", -1
		}
		if !a.defaultKeyDisabled(id, ev.Mods, ev.Key) {
			root := f.root
			a.post(func() {
				if _, active := a.editorChangeTarget(); !f.closed && a.fileRoot() == root && active == d {
					d.StepChange(step)
				}
			})
			return true
		}
	}
	if ev.Kind == ui.InputKeyDown && ev.Mods == ui.Alt && ev.Key == ui.KeyZ && !a.defaultKeyDisabled("view.wordWrapTab", ev.Mods, ev.Key) {
		root := f.root
		a.keys.held, a.keys.holding = ev.Key, true
		a.post(func() {
			if _, active := a.activeDocument(); a.fileRoot() == root && active == d {
				a.runCommand("view.wordWrapTab")
			}
		})
		return true
	}
	if ev.Kind == ui.InputKeyDown && ev.Mods == ui.Cmd && ev.Key == ui.KeyB && !a.defaultKeyDisabled("view.sidebar", ev.Mods, ev.Key) && !(runtime.GOOS != "darwin" && d.VimOwnsControlKeys()) {
		root := f.root
		a.post(func() {
			if a.fileRoot() == root {
				a.toggleFileSidebar()
			}
		})
		return true
	}
	if ev.Kind == ui.InputKeyDown && ev.Mods == ui.Alt|ui.Cmd && len(f.columns) > 1 {
		id, step := "", 0
		if ev.Key == ui.KeyRight {
			id, step = "view.nextColumn", 1
		} else if ev.Key == ui.KeyLeft {
			id, step = "view.prevColumn", -1
		}
		if id != "" && !a.defaultKeyDisabled(id, ev.Mods, ev.Key) {
			root, col := f.root, f.currentColumn()
			a.post(func() {
				if a.fileRoot() == root && f.currentColumn() == col {
					a.focusFileColumn(step)
				}
			})
			return true
		}
	}
	if ev.Kind == ui.InputKeyDown && len(a.keys.mapping.Bindings) > 0 {
		// The editor's built-in commands must yield to explicit removals,
		// even when no replacement binding's when clause currently holds.
		if a.keys.defaults == nil {
			for _, cmd := range a.commands() {
				if st, ok := keymap.ParseAccel(cmd.accel); ok {
					a.keys.defaults = append(a.keys.defaults, commandShortcut{cmd, st})
				}
			}
		}
		for _, binding := range a.keys.defaults {
			st := binding.stroke
			if st.Mods == ev.Mods && st.Key == ev.Key && a.defaultKeyDisabled(binding.command.id, st.Mods, st.Key) {
				a.keys.held, a.keys.holding = ev.Key, true
				return true
			}
		}
	}
	return false
}

var commandAliases = func() map[string][]string {
	names := map[string][]string{}
	for name, to := range vscodeCommands {
		names[to] = append(names[to], name)
	}
	for id, aliases := range names {
		sort.Strings(aliases)
		names[id] = append([]string{id}, aliases...)
	}
	return names
}()

func commandNames(id string) []string {
	if names := commandAliases[id]; names != nil {
		return names
	}
	return []string{id}
}

func (a *application) defaultKeyDisabled(id string, mods ui.Modifiers, key ui.Key) bool {
	k := a.ensureKeys()
	if len(k.mapping.Bindings) == 0 {
		return false
	}
	return k.mapping.Binds(keymap.Stroke{Mods: mods, Key: key}) || k.mapping.Removes(commandNames(id)...)
}

func (a *application) defaultShortcut(el ui.Element, id string, mods ui.Modifiers, key ui.Key) bool {
	return !a.defaultKeyDisabled(id, mods, key) && el.Shortcut(mods, key)
}
func (a *application) defaultOverlay(el ui.Element, id string, mods ui.Modifiers, key ui.Key) bool {
	return !a.defaultKeyDisabled(id, mods, key) && el.OverlayShortcut(mods, key)
}
func (a *application) escapeOverlay(el ui.Element) bool {
	if a.chording() {
		if el.OverlayShortcut(0, ui.KeyEscape) {
			a.resetKeys()
			a.post(func() {})
		}
		return false
	}
	return a.defaultOverlay(el, "ui.dismiss", 0, ui.KeyEscape)
}

func (a *application) shortcutLabel(cmd command) string {
	k := a.ensureKeys()
	if seq := k.mapping.Last(commandNames(cmd.id)...); len(seq) > 0 {
		parts := make([]string, len(seq))
		for i, st := range seq {
			parts[i] = st.Accel()
		}
		return strings.Join(parts, " ")
	}
	if st, ok := keymap.ParseAccel(cmd.accel); ok && a.defaultKeyDisabled(cmd.id, st.Mods, st.Key) {
		return ""
	}
	return cmd.accel
}

func (a *application) windowKeys(c *ui.Context) {
	k := a.ensureKeys()
	if k.focus != placeNone || k.open {
		return
	}
	ctx := a.whenContext(placeNone)
	seen := map[keymap.Stroke]bool{}
	for _, b := range k.mapping.Bindings {
		if b.Removal() || len(b.Keys) <= len(k.chord) || !slices.Equal(b.Keys[:len(k.chord)], k.chord) {
			continue
		}
		s := b.Keys[len(k.chord)]
		if seen[s] {
			continue
		}
		seen[s] = true
		if found, more := k.mapping.Lookup(append(slices.Clone(k.chord), s), ctx); found == nil && !more {
			continue
		}
		if c.Shortcut(s.Mods, s.Key) {
			a.keyStroke(s, placeNone)
		}
	}
	if len(k.chord) > 0 && c.Shortcut(0, ui.KeyEscape) {
		a.resetKeys()
	}
}

func (a *application) whenContext(where keyPlace) func(string) bool {
	return func(name string) bool {
		switch name {
		case "editorTextFocus":
			return where == placeEditor
		case "editorFocus":
			return where == placeEditor || where == placeDiff || where == placeViewer
		case "inputFocus":
			return where == placeEditor || where == placeInput || where == placeTerminal
		case "textInputFocus":
			return where == placeEditor || where == placeInput
		case "filesExplorerFocus", "explorerViewletFocus":
			return where == placeExplorer
		case "sideBarFocus", "listFocus":
			return where == placeExplorer || where == placeSearchResults || where == placeSCM
		case "terminalFocus", "terminalTextSelectedInFocused":
			return where == placeTerminal
		case "terminalHasBeenCreated":
			created := false
			a.eachTerminal(func(s *sessionView) {
				if s.term != nil {
					created = true
				}
			})
			return created
		case "terminalProcessSupported":
			return true
		case "terminalIsOpen":
			s := a.currentTerminal()
			return s != nil && s.term != nil
		case "sideBarVisible", "explorerViewletVisible":
			return true
		case "editorHasSelection":
			_, d := a.activeDocument()
			if where != placeEditor || d == nil {
				return false
			}
			x, y := d.Selection()
			return x != y
		case "editorReadonly":
			_, d := a.activeDocument()
			return d != nil && d.ReadOnly()
		case "isMac":
			return runtime.GOOS == "darwin"
		case "isWindows":
			return runtime.GOOS == "windows"
		case "isLinux":
			return runtime.GOOS == "linux"
		}
		return false
	}
}

func (a *application) runBinding(name string, args json.RawMessage, where keyPlace) bool {
	if name == "runCommands" {
		return a.startCommandMacro(args, where)
	}
	if name == "vscode.open" {
		return a.openBindingFile(args)
	}
	if name == "editor.action.indentUsingSpaces" {
		a.openCommands()
		a.quickQuery = ">Indent Using "
		return true
	}
	if name == "deleteFile" || name == "moveFileToTrash" || name == "renameFile" || name == "explorer.newFile" || name == "explorer.newFolder" {
		return a.bindingExplorerAction(name)
	}
	if name == "type" || name == "workbench.action.terminal.sendSequence" {
		var p struct{ Text string }
		if e := json.Unmarshal(args, &p); e != nil {
			a.reportError("Keybinding: " + e.Error())
			return false
		}
		if p.Text == "" {
			return true
		}
		if name == "type" && where == placeEditor && !a.busy && !a.scmVisible && !a.settingsOpen && !a.keys.open && !a.tabTerminal && (a.selected == nil || a.showFiles) {
			if _, d := a.activeDocument(); d != nil && d.InsertText(p.Text) {
				return true
			}
		} else if where == placeTerminal || name != "type" {
			if s := a.currentTerminal(); s != nil && s.term != nil && s.running {
				s.term.Send([]byte(p.Text))
				return true
			}
		}
		a.reportError("Keybinding text target is unavailable or read-only")
		return false
	}
	before := a.failures
	if !a.runCommand(bindingCommandID(name)) {
		a.reportError(fmt.Sprintf("Keybinding command unavailable: %s", name))
		return false
	}
	return a.failures == before
}
