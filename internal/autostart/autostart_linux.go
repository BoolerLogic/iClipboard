package autostart

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func desktopQuote(s string) string {
	r := strings.NewReplacer(`\`, `\\\\`, `"`, `\\\"`, "`", "\\\\`", "$", `\\$`, "%", "%%")
	return `"` + r.Replace(s) + `"`
}
func set(enabled bool, exe, configPath string) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	path := filepath.Join(dir, "autostart", "iclipboard.desktop")
	if !enabled {
		err = os.Remove(path)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	text := "[Desktop Entry]\nType=Application\nName=iClipboard\nComment=Clipboard bridge for iPhone and iPad\nExec=" + desktopQuote(exe) + " --background --config " + desktopQuote(configPath) + "\nTerminal=false\nX-GNOME-Autostart-enabled=true\n"
	return os.WriteFile(path, []byte(text), 0600)
}
