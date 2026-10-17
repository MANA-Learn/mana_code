//go:build mana_bundled

// MANA distribution profile: build.ps1 always bundles the verified native
// library. Keep development downloads in the untagged upstream path.
package library

import "fmt"

func download(f nativeFile, _ string) error {
	return fmt.Errorf("terminal: bundled %s is missing; restore it from the MANA Code distribution", f.Name)
}
