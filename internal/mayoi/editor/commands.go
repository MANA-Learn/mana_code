package editor

// RunCommand exposes existing Mayoi edit operations to the command registry.
func (d *Document) RunCommand(id string) bool {
	if d.locked() {
		return false
	}
	switch id {
	case "edit.undo":
		d.undo()
	case "edit.redo":
		d.redo()
	case "sel.comment":
		toggleComment(d.editor)
	case "sel.indent":
		indentLines(d.editor, false)
	case "sel.outdent":
		indentLines(d.editor, true)
	case "sel.moveUp":
		moveLines(d.editor, false)
	case "sel.moveDown":
		moveLines(d.editor, true)
	case "sel.copyUp":
		copyLines(d.editor, false)
	case "sel.copyDown":
		copyLines(d.editor, true)
	case "sel.deleteLine":
		deleteLines(d.editor)
	case "sel.lineBelow":
		insertLine(d.editor, false)
	case "sel.lineAbove":
		insertLine(d.editor, true)
	case "sel.line":
		selectLines(d.editor)
	case "sel.indentTabs":
		d.indent.tabs = true
	case "sel.indent2":
		d.indent = indentStyle{size: 2}
	case "sel.indent4":
		d.indent = indentStyle{size: 4}
	case "sel.indent8":
		d.indent = indentStyle{size: 8}
	case "sel.camelCase":
		camelCase(d.editor)
	case "sel.sortAsc":
		sortLines(d.editor, false)
	case "sel.sortDesc":
		sortLines(d.editor, true)
	case "go.bracket":
		goToBracket(d.editor)
	default:
		return false
	}
	d.Focus()
	return true
}
