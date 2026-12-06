package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

func (u *UI) build(selected int) {
	u.lastURL = ""
	u.lastRunning = false
	u.nav = nil
	u.body = container.NewStack()
	u.pages = []fyne.CanvasObject{u.home(), u.connection(), u.activity(), u.tutorial()}
	labels := []string{"Inicio", "Conexión", "Historial", "Tutorial"}
	icons := []fyne.Resource{theme.HomeIcon(), theme.SettingsIcon(), theme.HistoryIcon(), theme.HelpIcon()}
	navigation := container.NewVBox()
	for i, label := range labels {
		index := i
		b := buttonIcon(label, icons[i], func() { u.selectPage(index) })
		b.Alignment = widget.ButtonAlignLeading
		b.Importance = widget.LowImportance
		u.nav = append(u.nav, b)
		navigation.Add(b)
	}
	logo := canvas.NewImageFromResource(Icon())
	logo.FillMode = canvas.ImageFillContain
	logo.SetMinSize(fyne.NewSize(42, 48))
	brand := container.NewVBox(container.NewHBox(logo, text("iClipboard", 21, ink, true)), text("iPhone · iPad · ordenador", 10, muted, false))
	u.languageEN = widget.NewButton("English", func() { u.switchLanguage("en") })
	u.languageES = widget.NewButton(T("Espa\u00f1ol"), func() { u.switchLanguage("es") })
	u.refreshLanguageButtons()
	language := container.NewVBox(text(T("Idioma"), 12, muted, true), container.NewGridWithColumns(2, u.languageEN, u.languageES))
	bottom := container.NewVBox(language, buttonIcon("Licencias", theme.InfoIcon(), u.showLicenses), buttonIcon("Salir y terminar proceso", theme.LogoutIcon(), u.quit), text("iClipboard \u00b7 1.0.2", 11, muted, false))
	sidebar := container.NewBorder(container.NewVBox(brand, padded(widget.NewSeparator(), 10)), bottom, nil, nil, navigation)
	bg := canvas.NewRectangle(premiumTheme{}.Color(theme.ColorNameInputBackground, 0))
	bg.SetMinSize(fyne.NewSize(220, 0))
	u.w.SetContent(container.NewBorder(nil, nil, container.NewStack(bg, padded(sidebar, 20)), nil, padded(u.body, 28)))
	u.selectPage(selected)
}

func (u *UI) refreshLanguageButtons() {
	if u.languageEN == nil || u.languageES == nil {
		return
	}
	u.languageEN.Importance, u.languageES.Importance = widget.LowImportance, widget.LowImportance
	if englishSelected.Load() {
		u.languageEN.Importance = widget.HighImportance
	} else {
		u.languageES.Importance = widget.HighImportance
	}
	u.languageEN.Refresh()
	u.languageES.Refresh()
}

func (u *UI) switchLanguage(language string) {
	if (language == "en") == englishSelected.Load() {
		return
	}
	// Preserve unsaved input when rebuilding translated widgets.
	host := u.host.Selected
	custom := host == T("IP personalizada")
	customIP := u.customIP.Text
	if value, ok := u.hostValues[host]; ok {
		host = value
	}
	port, name, folder := u.port.Text, u.name.Text, u.folder.Text
	mdns, auto := u.mdns.Checked, u.auto.Checked
	notificationMode := u.notificationValues[u.notifications.Selected]
	page := u.selectedPage
	u.languageEN.Disable()
	u.languageES.Disable()
	go func() {
		err := u.core.SetLanguage(language)
		fyne.Do(func() {
			if err != nil {
				u.languageEN.Enable()
				u.languageES.Enable()
				u.refreshLanguageButtons()
				showError(err, u.w)
				return
			}
			SetLanguage(language)
			u.build(page)
			display := host
			for label, value := range u.hostValues {
				if value == host {
					display = label
					break
				}
			}
			if custom {
				display = T("IP personalizada")
			}
			u.host.SetSelected(display)
			u.customIP.SetText(customIP)
			u.port.SetText(port)
			u.name.SetText(name)
			u.folder.SetText(folder)
			u.mdns.SetChecked(mdns)
			u.auto.SetChecked(auto)
			for label, value := range u.notificationValues {
				if value == notificationMode {
					u.notifications.SetSelected(label)
					break
				}
			}
			u.updateTrayLanguage()
			u.refresh()
		})
	}()
}
