package main

import "mana/internal/mayoi/git"

func scmBatchAvailable(status *git.Status, unstage bool) bool {
	if status == nil {
		return false
	}
	for _, entry := range status.Entries {
		if unstage && (entry.Staged() || entry.Conflicted()) {
			return true
		}
		if !unstage && (entry.Unstaged() || entry.Untracked() || entry.Conflicted()) {
			return true
		}
	}
	return false
}

// A file moves between groups when staged or unstaged. Follow its current row
// rather than keeping a selected key that no longer exists in the list.
func refreshedSCMChoice(choice scmChoice, rows []scmRow) scmChoice {
	if choice.entry == nil || choice.commit != nil || choice.all {
		return choice
	}
	var fallback *scmRow
	for i := range rows {
		row := &rows[i]
		if row.header || row.more || row.commit != nil || row.entry.Path != choice.entry.Path {
			continue
		}
		if fallback == nil || row.key == choice.key {
			fallback = row
		}
		if row.key == choice.key {
			break
		}
	}
	if fallback == nil {
		return scmChoice{}
	}
	entry := fallback.entry
	return scmChoice{entry: &entry, group: fallback.group, key: fallback.key}
}
