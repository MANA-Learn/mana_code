package workspace

import "mana/internal/mayoi/git"

// Checkpoints preserve HEAD, index and regular working files, not a partially
// completed merge/rebase/sequencer. Review remains available in these states.
func sessionOperationIdle(v *Session) error {
	r, e := git.Open(v.Dir)
	if e != nil {
		return e
	}
	return r.EnsureIdle()
}
