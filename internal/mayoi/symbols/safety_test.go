package symbols

import "testing"

func TestIncompleteReceiverDoesNotPanic(t *testing.T) {
	for _, line := range []string{"func () Name() {", "func ( ) Name() {", "func (", "func ()"} {
		declare(line)
	}
}
