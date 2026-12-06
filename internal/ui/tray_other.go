//go:build !windows

package ui

import "fyne.io/fyne/v2"

func positionTray(w fyne.Window) { w.CenterOnScreen() }
