//go:build linux

package openfolder

import (
	"os/exec"
	"path/filepath"
)

// Linux file managers differ in whether they support selecting a file. Opening
// the containing directory works consistently through the desktop's default handler.
func Reveal(path string) error { return start(exec.Command("xdg-open", filepath.Dir(path))) }
