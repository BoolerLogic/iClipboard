// Package autostart installs a per-user login application, never a system daemon.
package autostart

import (
	"errors"
	"os"
	"strings"
)

func Set(enabled bool, configPath string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if strings.ContainsAny(exe+configPath, "\r\n\x00") {
		return errors.New("ruta de autoarranque inválida")
	}
	return set(enabled, exe, configPath)
}
