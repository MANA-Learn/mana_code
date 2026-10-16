package hunks

import (
	"fmt"
	"mana/internal/mayoi/linediff"
	"strings"
)

// Apply reuses Mayoi's reread/overlap/inversion and line-application algorithms.
// MANA additionally requires the exact displayed hunk, rather than accepting
// a changed overlapping replacement after another writer edited the file.
func Apply(old, new string, want linediff.Hunk, reverse bool) (string, error) {
	a, b := strings.Split(old, "\n"), strings.Split(new, "\n")
	picked := overlapping(linediff.Hunks(a, b), []linediff.Hunk{want})
	if len(picked) != 1 || picked[0] != want {
		return "", fmt.Errorf("hunk changed; refresh before applying")
	}
	if reverse {
		return strings.Join(linediff.Apply(b, a, inverted(picked)), "\n"), nil
	}
	return strings.Join(linediff.Apply(a, b, picked), "\n"), nil
}
