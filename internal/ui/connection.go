package ui

import (
	"fmt"
	"net"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/storage"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"iclipboard/internal/config"
)

const applicationUpdateHelp = "Al actualizar iClipboard, abre el ejecutable de la nueva versión. Se cerrará la versión anterior de iClipboard y se conservarán los ajustes. Si el inicio automático está activado, se actualizará para abrir el nuevo ejecutable al iniciar sesión."

func (u *UI) connection() fyne.CanvasObject {
	c := u.core.Config()
	u.hostValues = map[string]string{T("Solo este ordenador"): "127.0.0.1", T("Todas las interfaces · IPv4"): "0.0.0.0", T("Todas las interfaces · IPv6"): "::", T("Solo este ordenador · IPv6"): "::1"}
	options := []string{T("Solo este ordenador"), T("Todas las interfaces · IPv4"), T("Todas las interfaces · IPv6"), T("Solo este ordenador · IPv6")}
	if interfaces, err := net.Interfaces(); err == nil {
		for _, iface := range interfaces {
			if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
				continue
			}
			addresses, _ := iface.Addrs()
			for _, address := range addresses {
				ip, _, err := net.ParseCIDR(address.String())
				if err != nil || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
					continue
				}
				label := iface.Name + " · " + ip.String()
				options = append(options, label)
				u.hostValues[label] = ip.String()
			}
		}
	}
	custom := T("IP personalizada")
	options = append(options, custom)
	u.customIP = entry(c.ListenHost)
	u.customIP.SetPlaceHolder("192.168.1.25")
	u.customIP.Validator = func(value string) error {
		if net.ParseIP(strings.TrimSpace(value)) == nil {
			return fmt.Errorf("%s", T("Introduce una dirección IPv4 o IPv6 válida."))
		}
		return nil
	}
	u.customIPRow = container.NewGridWithColumns(2, widget.NewForm(formItem("Dirección IP", u.customIP)), layout.NewSpacer())
	u.host = widget.NewSelect(options, func(value string) {
		if value == custom {
			u.customIPRow.Show()
		} else {
			u.customIPRow.Hide()
		}
		u.refreshSaveButton()
	})
	selected := custom
	for _, option := range options {
		if value, ok := u.hostValues[option]; ok && value == c.ListenHost {
			selected = option
			break
		}
	}
	u.host.SetSelected(selected)
	u.port = entry(strconv.Itoa(c.Port))
	u.port.Validator = func(value string) error {
		port, err := strconv.Atoi(value)
		if err != nil || port < 1 || port > 65535 {
			return fmt.Errorf("%s", T("El puerto debe estar entre 1 y 65535."))
		}
		return nil
	}
	u.customIP.OnChanged = func(string) { u.refreshSaveButton() }
	u.port.OnChanged = func(string) { u.refreshSaveButton() }
	networkFields := container.New(&connectionFieldsLayout{},
		widget.NewForm(formItem("Interfaz de escucha", u.host)),
		widget.NewForm(formItem("Puerto", u.port)),
	)
	network := card(container.NewVBox(text("Servidor HTTP", 20, ink, true), note("Selecciona la interfaz por la que se conectarán tus dispositivos. «Solo este ordenador» impide el acceso desde el iPhone."), networkFields, u.customIPRow))

	u.name = entry(c.MDNSName)
	u.name.Wrapping = fyne.TextWrapOff
	u.name.Scroll = fyne.ScrollHorizontalOnly
	u.name.Validator = func(value string) error {
		if u.mdns != nil && !u.mdns.Checked {
			return nil
		}
		if !config.ValidMDNSName(normalizedName(value)) {
			return fmt.Errorf("%s", T("Usa letras, números y guiones, sin espacios."))
		}
		return nil
	}
	u.mdns = check("Usar nombre mDNS (.local)", func(on bool) {
		if on {
			u.name.Enable()
		} else {
			u.name.Disable()
		}
		u.name.Validate()
		u.refreshSaveButton()
	})
	u.mdns.SetChecked(c.MDNS)
	if !c.MDNS {
		u.name.Disable()
	}
	suffix := widget.NewLabel(".local")
	localName := container.New(&connectionNameLayout{entry: u.name, suffix: suffix}, u.name, suffix)
	discovery := card(container.NewVBox(
		text("Nombre de conexión", 20, ink, true),
		note("Sin mDNS, los atajos usan la IP del ordenador, que puede cambiar y habrá que actualizar. Activa mDNS para conectarte con un nombre .local estable; los dispositivos de la misma red lo encontrarán automáticamente, aunque cambie la IP."),
		u.mdns,
		widget.NewForm(formItem("Nombre mDNS", localName)),
		note("Introduce solo el nombre del dispositivo; iClipboard añadirá .local automáticamente. Para admitir cambios de IP, selecciona «Todas las interfaces» arriba."),
	))
	u.name.OnChanged = func(string) {
		localName.Refresh()
		u.refreshSaveButton()
	}

	u.folder = entry(c.DownloadDir)
	browse := buttonIcon("Elegir carpeta", theme.FolderOpenIcon(), func() {
		chooseFolder(func(uri fyne.ListableURI, err error) {
			if err != nil {
				showError(err, u.w)
			} else if uri != nil {
				u.folder.SetText(uri.Path())
			}
		}, u.w)
	})
	u.folder.OnChanged = func(string) { u.refreshSaveButton() }
	openFolder := buttonIcon("Abrir carpeta", theme.FolderOpenIcon(), func() {
		link, _ := url.Parse(storage.NewFileURI(u.folder.Text).String())
		if err := u.a.OpenURL(link); err != nil {
			showError(err, u.w)
		}
	})
	folderActions := container.NewGridWithColumns(2, browse, openFolder)
	files := card(container.NewVBox(text("Carpeta de archivos recibidos", 20, ink, true), note("Destino de los archivos enviados con el atajo «Guardar en el ordenador»."), u.folder, folderActions))

	u.auto = check("Iniciar iClipboard al entrar en la sesión", nil)
	u.auto.OnChanged = func(bool) { u.refreshSaveButton() }
	u.auto.SetChecked(c.AutoStart)
	startup := card(container.NewVBox(text("Inicio automático y actualizaciones", 20, ink, true), u.auto, note(applicationUpdateHelp), note("Mantén la aplicación en una carpeta fija. Si cambias su ubicación, ciérrala y vuelve a abrirla desde la nueva carpeta para actualizar la ruta del inicio automático.")))

	u.notificationValues = map[string]string{T("Transferencias realizadas"): "transfers", T("Solicitudes a la API"): "requests", T("Desactivadas"): "off"}
	u.notifications = widget.NewSelect([]string{T("Transferencias realizadas"), T("Solicitudes a la API"), T("Desactivadas")}, nil)
	mode := T("Transferencias realizadas")
	for label, value := range u.notificationValues {
		if value == c.Notifications {
			mode = label
		}
	}
	u.notifications.SetSelected(mode)
	u.notifications.OnChanged = func(string) { u.refreshSaveButton() }
	u.notificationStatus = note("")
	notifications := card(container.NewVBox(text("Notificaciones del sistema", 20, ink, true), note("Recibe avisos al enviar o recibir contenido. «Solicitudes a la API» avisa también de consultas y errores. Los avisos no muestran el contenido transferido."), u.notifications, button("Probar notificación", func() {
		if u.testNotification != nil {
			u.testNotification()
		}
	}), u.notificationStatus))

	openConfig := buttonIcon("Abrir carpeta de configuración", theme.FolderOpenIcon(), func() {
		link, _ := url.Parse(storage.NewFileURI(filepath.Dir(u.core.Path)).String())
		if err := u.a.OpenURL(link); err != nil {
			showError(err, u.w)
		}
	})
	location := card(container.NewVBox(text("Archivo de configuración", 20, ink, true), note(u.core.Path), note("Aquí se guardan los ajustes de la aplicación. Los registros de funcionamiento están en la misma carpeta. El historial de transferencias solo se conserva en memoria."), openConfig))

	u.saveStatus = note("")
	u.saveButton = buttonIcon("Guardar cambios", theme.ConfirmIcon(), u.save)
	u.saveButton.Importance = widget.HighImportance
	u.refreshSaveButton()
	body := container.NewBorder(nil, container.NewVBox(u.saveStatus, u.saveButton), nil, nil, container.NewVScroll(container.NewVBox(network, discovery, files, startup, notifications, location)))
	return section("Conexión", "Servidor HTTP y preferencias de la aplicación.", body)
}

func normalizedName(value string) string {
	return strings.TrimSuffix(strings.ToLower(strings.TrimSpace(value)), ".local")
}
func resolveListenHost(selected, custom string, values map[string]string) (string, error) {
	if selected == T("IP personalizada") {
		ip := strings.TrimSpace(custom)
		if net.ParseIP(ip) == nil {
			return "", fmt.Errorf("%s", T("Introduce una dirección IPv4 o IPv6 válida."))
		}
		return ip, nil
	}
	if ip, ok := values[selected]; ok {
		return ip, nil
	}
	return "", fmt.Errorf("%s", T("Selecciona una interfaz de escucha."))
}

func (u *UI) refreshSaveButton() {
	if u.saveButton == nil || u.host == nil || u.port == nil || u.name == nil || u.folder == nil || u.notifications == nil || u.auto == nil || u.mdns == nil {
		return
	}
	c := u.core.Config()
	host, err := resolveListenHost(u.host.Selected, u.customIP.Text, u.hostValues)
	port, portErr := strconv.Atoi(u.port.Text)
	changed := err != nil || portErr != nil || host != c.ListenHost || port != c.Port ||
		u.mdns.Checked != c.MDNS || normalizedName(u.name.Text) != c.MDNSName ||
		u.auto.Checked != c.AutoStart || strings.TrimSpace(u.folder.Text) != c.DownloadDir ||
		u.notificationValues[u.notifications.Selected] != c.Notifications
	if changed {
		u.saveButton.Enable()
	} else {
		u.saveButton.Disable()
	}
}

func (u *UI) save() {
	c := u.core.Config()
	host, err := resolveListenHost(u.host.Selected, u.customIP.Text, u.hostValues)
	if err != nil {
		showError(err, u.w)
		return
	}
	port, err := strconv.Atoi(u.port.Text)
	if err != nil || port < 1 || port > 65535 {
		showError(fmt.Errorf("%s", T("El puerto debe estar entre 1 y 65535.")), u.w)
		return
	}
	c.ListenHost = host
	c.Port = port
	c.MDNS = u.mdns.Checked
	c.MDNSName = normalizedName(u.name.Text)
	c.AutoStart = u.auto.Checked
	c.DownloadDir = strings.TrimSpace(u.folder.Text)
	c.Notifications = u.notificationValues[u.notifications.Selected]
	if err = c.Validate(); err != nil {
		showError(err, u.w)
		return
	}
	u.saveButton.Disable()
	u.languageEN.Disable()
	u.languageES.Disable()
	u.saveStatus.SetText(T("Guardando cambios…"))
	go func() {
		err := u.core.Apply(c)
		fyne.Do(func() {
			u.refreshSaveButton()
			u.languageEN.Enable()
			u.languageES.Enable()
			if err != nil {
				u.saveStatus.SetText(T("No se han guardado los cambios."))
				showError(err, u.w)
				return
			}
			u.saveStatus.SetText(T("Cambios guardados."))
			u.refresh()
		})
	}()
}

type connectionNameLayout struct {
	entry  *widget.Entry
	suffix *widget.Label
}

func (l *connectionNameLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	if len(objects) < 2 {
		return
	}
	field, suffix := objects[0], objects[1]
	suffixSize := suffix.MinSize()
	gap := theme.Size(theme.SizeNameInnerPadding)
	available := size.Width - suffixSize.Width - gap
	width := connectionNameWidth(l.entry)
	if available > 0 && width > available {
		width = available
	}
	if width < 72 {
		width = 72
	}
	fieldHeight := size.Height
	if minimum := field.MinSize().Height; fieldHeight < minimum {
		fieldHeight = minimum
	}
	field.Move(fyne.NewPos(0, 0))
	field.Resize(fyne.NewSize(width, fieldHeight))
	suffix.Move(fyne.NewPos(width+gap, (size.Height-suffixSize.Height)/2))
	suffix.Resize(suffixSize)
}

func (l *connectionNameLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	if len(objects) < 2 {
		return fyne.NewSize(0, 0)
	}
	fieldSize, suffixSize := objects[0].MinSize(), objects[1].MinSize()
	height := fieldSize.Height
	if suffixSize.Height > height {
		height = suffixSize.Height
	}
	return fyne.NewSize(128+theme.Size(theme.SizeNameInnerPadding)+suffixSize.Width, height)
}

func connectionNameWidth(field *widget.Entry) float32 {
	value := strings.TrimSpace(field.Text)
	if value == "" {
		value = strings.TrimSpace(field.PlaceHolder)
	}
	if value == "" {
		value = "iclipboard"
	}
	width := fyne.MeasureText(value, theme.Size(theme.SizeNameText), field.TextStyle).Width +
		theme.Size(theme.SizeNameInnerPadding)*3 + theme.Size(theme.SizeNameInlineIcon) + 8
	if width < 128 {
		width = 128
	}
	return width
}

// Give the interface selector the remaining space while keeping the port compact.
type connectionFieldsLayout struct{}

func (*connectionFieldsLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	left, right := objects[0].MinSize(), objects[1].MinSize()
	return fyne.NewSize(left.Width+right.Width+theme.Padding(), max(left.Height, right.Height))
}

func (*connectionFieldsLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	gap := theme.Padding()
	portWidth := objects[1].MinSize().Width
	if portWidth < 150 {
		portWidth = 150
	}
	leftWidth := size.Width - portWidth - gap
	objects[0].Move(fyne.NewPos(0, 0))
	objects[0].Resize(fyne.NewSize(leftWidth, size.Height))
	objects[1].Move(fyne.NewPos(leftWidth+gap, 0))
	objects[1].Resize(fyne.NewSize(portWidth, size.Height))
}
