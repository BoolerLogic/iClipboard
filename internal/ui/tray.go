package ui

import (
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/systray"
	"os"
)

func (u *UI) setupTray() {
	desk, ok := u.a.(desktop.App)
	if !ok {
		return
	}
	if driver, ok := u.a.Driver().(desktop.Driver); ok {
		u.tray = driver.CreateSplashWindow()
	} else {
		u.tray = u.a.NewWindow("iClipboard")
	}
	u.tray.SetTitle(fmt.Sprintf("iClipboard-tray-%d", os.Getpid()))
	u.tray.Resize(fyne.NewSize(340, 230))
	u.tray.SetFixedSize(true)
	u.trayState = note("")
	hide := u.hideTray
	u.trayOpenButton = buttonIcon("Abrir iClipboard", theme.HomeIcon(), u.showMainWindow)
	u.trayQuitButton = buttonIcon("Salir y terminar proceso", theme.LogoutIcon(), u.quit)
	close := buttonIcon("", theme.CancelIcon(), hide)
	u.tray.SetContent(padded(container.NewVBox(container.NewHBox(text("iClipboard", 20, ink, true), layout.NewSpacer(), close), u.trayState, u.trayOpenButton, u.trayQuitButton), 16))
	u.tray.Canvas().SetOnTypedKey(func(e *fyne.KeyEvent) {
		if e.Name == fyne.KeyEscape {
			hide()
		}
	})
	desk.SetSystemTrayWindow(u.w)
	// Suppress the native white context menu in favor of a Fyne dark panel.
	systray.SetOnSecondaryTapped(func() {
		fyne.Do(func() {
			if u.trayShown {
				hide()
				return
			}
			u.showTray()
		})
	})
	systray.SetOnTapped(func() { fyne.Do(u.showMainWindow) })
	u.a.Lifecycle().SetOnExitedForeground(func() { fyne.Do(hide) })
	u.refreshTray(u.core.Manager.State().Running)
}
func (u *UI) refreshTray(running bool) {
	if u.trayState == nil {
		return
	}
	state := "Conexión pausada"
	if running {
		state = "Conexión activa"
	}
	u.trayState.SetText(T(state))
}
func (u *UI) updateTrayLanguage() {
	if u.tray == nil {
		return
	}
	u.trayOpenButton.SetText(T("Abrir iClipboard"))
	u.trayQuitButton.SetText(T("Salir y terminar proceso"))
	u.refreshTray(u.core.Manager.State().Running)
}
