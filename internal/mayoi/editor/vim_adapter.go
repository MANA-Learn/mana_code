package editor

import "github.com/egoist/mygo/ui"

type vimEngine struct {
	services ui.Services
	vimReg   vimRegister
}

func (a *vimEngine) queueEdit(d *editor, cmd func(*editor)) { d.cmds = append(d.cmds, cmd) }

// SetVim keeps the command state on the document, separate from other buffers.
func (d *Document) SetVim(enabled bool) {
	if d.vimEnabled == enabled {
		return
	}
	d.observe()
	if d.vimEnabled && d.vim.mode == vimInsert {
		d.vimEngine.vimEndInsert(d.editor)
	}
	vimReset(d.editor)
	d.vimEnabled = enabled
	if enabled {
		vimSettle(d.editor)
	}
}
func (d *Document) VimLabel() string {
	if !d.vimEnabled {
		return ""
	}
	return d.vim.label()
}
