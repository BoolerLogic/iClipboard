package autostart

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

func set(enabled bool, exe, path string) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, `Software\Microsoft\Windows\CurrentVersion\Run`, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if !enabled {
		err = key.DeleteValue("iClipboard")
		if errors.Is(err, registry.ErrNotExist) {
			return nil
		}
		return err
	}
	return key.SetStringValue("iClipboard", fmt.Sprintf(`"%s" --background --config "%s"`, exe, path))
}
