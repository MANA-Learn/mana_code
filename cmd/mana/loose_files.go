// Copyright (c) 2026 chencheng <sorrycc@gmail.com>
// SPDX-License-Identifier: MIT
// Adapts Mayoi app.go blank/folder and columns.go newFile to MANA's
// single-window ownership. This key is metadata identity, never an IO root.
package main

import "strconv"

const looseWorkspaceID = "\x00mana:loose-files"

func (a *application) looseID() string {
	if a.nativeFrameID <= 1 {
		return looseWorkspaceID
	}
	return looseWorkspaceID + ":" + strconv.Itoa(a.nativeFrameID)
}

func (a *application) openLooseFiles() {
	a.project, a.selected, a.projectRestorePending = "", nil, ""
	a.showFiles, a.scmVisible, a.tabTerminal = true, false, false
	a.closePreferences()
	a.openWorkspaceState(a.looseID())
	a.keepActiveProject()
	a.beginFileLayout(a.fileSpace())
}

func (a *application) hasLooseFiles() bool {
	f := a.files[a.looseID()]
	return f != nil && !f.closed && (len(f.docs) > 0 || len(f.images) > 0 || len(f.terminals) > 0 || f.layout != nil && (f.layout.restoring || f.layout.failed))
}
