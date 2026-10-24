// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// runCommands/chainStep/pumpChain adapted from Mayoi cmd/mayoi/keymap.go
// at 119343b4458453c0a52f9bce8238fc5903cd9eff. MANA waits on its async IO,
// preserves confirmation barriers and binds macros to the original scope.
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/plugins/terminal"
	"github.com/egoist/mygo/ui"
)

type bindingStep struct {
	name  string
	args  json.RawMessage
	where keyPlace
}
type commandMacro struct {
	steps                     []bindingStep
	root                      string
	failures                  uint64
	executing, waitGit, ready bool
	done, budget              int
	where                     keyPlace
	session                   *sessionView
	terminal                  *terminal.Terminal
	generation                int
	column                    *fileColumn
}

func (a *application) reportError(message string) {
	a.failures++
	a.status = message
}

func (a *application) startCommandMacro(args json.RawMessage, where keyPlace) bool {
	var list struct {
		Commands []json.RawMessage `json:"commands"`
	}
	if e := json.Unmarshal(args, &list); e != nil {
		a.reportError("runCommands: " + e.Error())
		return false
	}
	if len(list.Commands) > 256 {
		a.reportError("runCommands supports at most 256 steps per list")
		return false
	}
	steps := make([]bindingStep, 0, len(list.Commands))
	for _, raw := range list.Commands {
		step := bindingStep{where: where}
		if e := json.Unmarshal(raw, &step.name); e != nil {
			var obj struct {
				Command string          `json:"command"`
				Args    json.RawMessage `json:"args"`
			}
			if e = json.Unmarshal(raw, &obj); e != nil {
				a.reportError("runCommands: " + e.Error())
				return false
			}
			step.name, step.args = obj.Command, obj.Args
		}
		if step.name == "" {
			a.reportError("runCommands step needs a command")
			return false
		}
		steps = append(steps, step)
	}
	k := a.ensureKeys()
	if chain := k.chain; chain != nil && chain.executing {
		if len(steps)+len(chain.steps) > chain.budget {
			a.reportError("runCommands exceeds its remaining step budget")
			return false
		}
		chain.steps = append(steps, chain.steps...)
	} else {
		chain := &commandMacro{steps: steps, root: a.fileRoot(), failures: a.failures, budget: 1024, where: where, session: a.selected, ready: true}
		if where == placeTerminal {
			chain.session = a.currentTerminal()
		}
		if f := a.fileSpace(); f != nil {
			chain.column = f.currentColumn()
		}
		if chain.session != nil {
			chain.terminal, chain.generation = chain.session.term, chain.session.generation
		}
		k.chain = chain
	}
	a.post(func() {})
	return true
}

func (a *application) cancelCommandMacro() {
	if a.keys != nil && a.keys.chain != nil {
		a.keys.chain = nil
		a.status = "Command macro canceled"
	}
}

func (a *application) macroPromptOpen() bool {
	if a.scopeClose != nil || a.filePrompt != nil || a.portPrompt != nil || a.quickOpen || a.quitPrompt || a.preview != nil || a.hunkPreview != nil || a.sshDialog || a.reviewRoot != "" || a.settingsOpen || a.keys.open || a.recents.open || a.branches != nil && a.branches.open {
		return true
	}
	if f := a.fileSpace(); f != nil {
		if f.pendingClose != nil || f.search.replacePrompt != nil || f.editorStagePreview != nil {
			return true
		}
		if g := f.scm; g != nil && (g.operationPreview != nil || g.commitPreview != nil || g.undoCommitPreview != nil || g.discardPreview != nil || g.discardBatch != nil || g.needsStage) {
			return true
		}
	}
	return false
}

func (a *application) macroIOBusy() bool {
	if a.busy {
		return true
	}
	if f := a.fileSpace(); f != nil {
		if f.layout != nil && f.layout.restoring {
			return true
		}
		if f.reopening != nil {
			return true
		}
		if f.activeImage != nil && (f.activeImage.loading || f.activeImage.pending) {
			return true
		}
		if len(f.opening) > 0 {
			return true
		}
		if d := f.active; d != nil && f.activeImage == nil && isSVG(d.Path()) {
			if s := f.svg[d]; s != nil && s.enabled && (s.running || s.timer != nil || !s.seen || s.version != d.Version()) {
				return true
			}
		}
		for _, d := range f.docs {
			if d.Saving {
				return true
			}
		}
	}
	return false
}

func (a *application) pumpCommandMacro(c *ui.Context) {
	if a.keys == nil || a.keys.chain == nil {
		return
	}
	chain := a.keys.chain
	if a.fileRoot() != chain.root {
		a.keys.chain = nil
		a.status = "Command macro stopped: workspace changed"
		return
	}
	if chain.where == placeTerminal && (chain.session == nil || a.currentTerminal() != chain.session || chain.session.term != chain.terminal || chain.session.generation != chain.generation || !chain.session.running) {
		a.keys.chain = nil
		a.status = "Command macro stopped: terminal changed"
		return
	}
	if chain.failures != a.failures {
		a.keys.chain = nil
		return
	}
	if chain.where != placeTerminal {
		var column *fileColumn
		if f := a.fileSpace(); f != nil {
			column = f.currentColumn()
		}
		if column != chain.column {
			a.keys.chain = nil
			a.status = "Command macro stopped: editor column changed"
			return
		}
	}
	if !chain.ready {
		return
	}
	if a.macroIOBusy() {
		c.After(50 * time.Millisecond)
		return
	}
	if chain.waitGit || len(chain.steps) > 0 && strings.HasPrefix(bindingCommandID(chain.steps[0].name), "git.") {
		f := a.fileSpace()
		if f == nil {
			a.reportError("Command macro needs an open Git workspace")
			a.keys.chain = nil
			return
		}
		g := f.sourceControl()
		if g.stale {
			a.followSCM(f)
		}
		if tab := a.activeDiffTab(); tab != nil {
			g = tab.state
		}
		if g.running || g.reviewRunning || g.revealPath != "" || g.review != nil && (g.review.reviewLoading || a.scmVisible && g.review.reviewRevealPath != "") {
			c.After(50 * time.Millisecond)
			return
		}
		if g.err != "" {
			a.reportError("Command macro Git state: " + g.err)
			a.keys.chain = nil
			return
		}
		chain.waitGit = false
	}
	if len(chain.steps) == 0 {
		a.keys.chain = nil
		if a.macroPromptOpen() {
			a.status = "Macro steps dispatched; finish the open dialog"
		} else {
			a.status = "Command macro complete"
		}
		return
	}
	if a.macroPromptOpen() {
		c.After(100 * time.Millisecond)
		return
	}
	if chain.budget == 0 {
		a.reportError("Command macro step budget exhausted")
		a.keys.chain = nil
		return
	}
	step := chain.steps[0]
	chain.steps = chain.steps[1:]
	chain.budget--
	chain.done++
	chain.executing = true
	chain.ready = false
	ok := a.runBinding(step.name, step.args, step.where)
	chain.executing = false
	if a.keys == nil || a.keys.chain != chain {
		return // Project activation/close can retire this macro's owner.
	}
	if f := a.fileSpace(); f != nil {
		chain.column = f.currentColumn()
	}
	if !ok || chain.failures != a.failures {
		a.keys.chain = nil
		return
	}
	chain.waitGit = strings.HasPrefix(bindingCommandID(step.name), "git.")
	a.post(func() {
		if a.keys.chain == chain {
			chain.ready = true
		}
	})
	c.Invalidate()
}

func bindingCommandID(name string) string {
	if id, ok := vscodeCommands[name]; ok {
		return id
	}
	return name
}

func (a *application) commandMacroView(c *ui.Context) {
	if a.keys == nil || a.keys.chain == nil {
		return
	}
	chain := a.keys.chain
	label := fmt.Sprintf("Macro · %d done · %d pending", chain.done, len(chain.steps))
	if a.macroPromptOpen() {
		label += " · waiting for input"
	}
	ui.Button(c, fmt.Sprintf(a.tr("Macro %d · Cancel"), chain.done)).Label(a.tr("Cancel command macro")).Tooltip(label).
		MaxWidthPercent(100).MinWidth(0).Height(22).FontSize(11).SingleLine().OnClick(a.cancelCommandMacro)
}
