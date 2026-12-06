package ui

import (
	"errors"
	"time"

	"fyne.io/fyne/v2"
)

// ShowWindow shows a primary window, including startup errors before a UI exists.
// Call on Fyne's main goroutine.
func ShowWindow(w fyne.Window) {
	setDockVisible(true)
	w.Show()
	w.RequestFocus()
	focusMainWindow()
}

func (u *UI) showMainWindow() {
	u.hideTray()
	u.mainVisible = true
	ShowWindow(u.w)
}

func (u *UI) hideMainWindow() {
	u.hideTray()
	u.mainVisible = false
	u.w.Hide()
	setDockVisible(false)
}

func (u *UI) hideTray() {
	u.trayShown = false
	if u.tray != nil {
		u.tray.Hide()
	}
}

func (u *UI) showTray() {
	u.trayShown = true
	u.refreshTray(u.core.Manager.State().Running)
	u.tray.Show()
	positionTray(u.tray)
	u.tray.RequestFocus()
	// A secondary window does not change the main window's Dock policy.
}

// Activate is the existing-instance control callback. The HTTP handler is a
// worker goroutine; only this queued operation touches windows or Dock state.
func (u *UI) Activate() error {
	shown := make(chan struct{}, 1)
	fyne.Do(func() { u.showMainWindow(); shown <- struct{}{} })
	select {
	case <-shown:
		return nil
	case <-time.After(time.Second):
		return errors.New("ventana bloqueada")
	}
}
