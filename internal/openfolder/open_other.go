//go:build !windows && !darwin && !linux

package openfolder

import "errors"

func Reveal(string) error { return errors.New("file manager reveal is not supported on this platform") }
