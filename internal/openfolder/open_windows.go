//go:build windows

package openfolder

import (
	"os/exec"
	"path/filepath"
)

func Reveal(path string) error {
	return start(exec.Command("explorer.exe", "/select,"+filepath.Clean(path)))
}
