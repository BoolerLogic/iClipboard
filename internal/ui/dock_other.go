//go:build !darwin || !cgo || ci

package ui

func PrepareApplication()           {}
func installDock(show, quit func()) {}
func closeDock()                    {}
func setDockVisible(visible bool)   {}
func focusMainWindow()              {}
