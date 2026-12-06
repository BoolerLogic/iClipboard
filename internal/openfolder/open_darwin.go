//go:build darwin

package openfolder

import "os/exec"

func Reveal(path string) error { return start(exec.Command("open", "-R", path)) }
