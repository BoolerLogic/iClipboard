package ui

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/skip2/go-qrcode"
	"iclipboard/internal/app"
	"iclipboard/internal/history"
)

type UI struct {
	customIP           *widget.Entry
	customIPRow        *fyne.Container
	notifications      *widget.Select
	notificationValues map[string]string
	notificationStatus *widget.Label
	testNotification   func()
	saveStatus         *widget.Label
	saveButton         *widget.Button

	selectedPage                   int
	languageEN, languageES         *widget.Button
	tray                           fyne.Window
	trayState                      *widget.Label
	trayOpenButton, trayQuitButton *widget.Button
	trayShown                      bool
	historyRows                    []history.Entry

	a                  fyne.App
	w                  fyne.Window
	core               *app.App
	quit               func()
	body               *fyne.Container
	nav                []*widget.Button
	pages              []fyne.CanvasObject
	state              *canvas.Text
	endpoint           *canvas.Text
	detail             *widget.Label
	toggle             *widget.Button
	qr                 *canvas.Image
	lastURL            string
	lastRunning        bool
	downloads          *widget.Label
	openDownloads      *widget.Button
	history            *widget.List
	host               *widget.Select
	hostValues         map[string]string
	port, name, folder *widget.Entry
	mdns, auto         *widget.Check
}

func Run(a fyne.App, core *app.App, background bool, requestQuit ...func()) {
	a.Settings().SetTheme(premiumTheme{})
	SetLanguage(core.Config().Language)
	a.SetIcon(Icon())
	quit := a.Quit
	if len(requestQuit) > 0 {
		quit = requestQuit[0]
	}
	u := &UI{a: a, core: core, quit: quit}
	u.w = a.NewWindow("iClipboard")
	u.w.Resize(fyne.NewSize(1040, 780))
	center := u.setupNotifications()
	u.build(0)
	u.setupTray()
	done := make(chan struct{})
	a.Lifecycle().SetOnStopped(func() { close(done); center.Close(); core.Manager.SetNotificationHandler(nil) })
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				fyne.Do(u.refresh)
			}
		}
	}()
	go func() {
		if err := core.SyncAutostart(); err != nil {
			fyne.Do(func() { u.w.Show(); showError(err, u.w) })
		}
		err := core.Start()
		fyne.Do(func() {
			if err != nil {
				u.w.Show()
				showError(err, u.w)
			}
			u.refresh()
		})
	}()
	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()
	go func() {
		select {
		case <-ctx.Done():
			quit()
		case <-done:
		}
	}()
	if background {
		u.w.Hide()
		a.Run()
	} else {
		u.w.ShowAndRun()
	}
}

func (u *UI) selectPage(i int) {
	u.selectedPage = i
	for n, b := range u.nav {
		b.Importance = widget.LowImportance
		if n == i {
			b.Importance = widget.HighImportance
		}
		b.Refresh()
	}
	u.body.Objects = []fyne.CanvasObject{u.pages[i]}
	u.body.Refresh()
}

func (u *UI) home() fyne.CanvasObject {
	u.state = text("Preparando conexión", 16, muted, true)
	u.endpoint = text("Dirección del servidor", 24, ink, true)
	u.detail = note("Configura la interfaz de escucha en Conexión.")
	u.toggle = buttonIcon("Iniciar conexión", theme.MediaPlayIcon(), func() {
		if u.core.Manager.State().Running {
			u.work(u.core.Stop)
		} else {
			u.work(u.core.Start)
		}
	})
	connection := card(container.NewVBox(container.NewHBox(u.state, layout.NewSpacer(), u.toggle), u.endpoint, u.detail))
	u.qr = canvas.NewImageFromResource(theme.ContentPasteIcon())
	u.qr.FillMode = canvas.ImageFillContain
	u.qr.SetMinSize(fyne.NewSize(168, 168))
	u.downloads = note("")
	u.updateDownloads()
	u.openDownloads = button("Abrir página de descarga en este ordenador", func() {
		link, _ := url.Parse(u.localSetupURL())
		if err := u.a.OpenURL(link); err != nil {
			showError(err, u.w)
		}
	})
	connect := card(container.NewVBox(text("Atajos de Apple", 22, ink, true), note("Escanea el código con el iPhone para abrir la página de instalación de los cuatro atajos."), container.NewBorder(nil, nil, padded(u.qr, 8), nil, container.NewVBox(u.downloads, u.openDownloads))))
	hint := container.NewHBox(note("El QR abre la página de instalación de los atajos."), layout.NewSpacer(), button("Configurar conexión", func() { u.selectPage(1) }))
	return section("Estado del servicio", "Intercambio de texto e imágenes con el iPhone o iPad.", container.NewVScroll(container.NewVBox(connection, connect, hint)))
}

func (u *UI) updateDownloads() {
	language := "es"
	if englishSelected.Load() {
		language = "en"
	}
	count := u.core.Manager.Shortcuts.Count(language)
	value := "Esta versión todavía no incluye los atajos firmados para este idioma."
	if count == 4 {
		value = "Los cuatro atajos para el idioma seleccionado están disponibles para descargar."
	} else if count > 0 {
		value = tf("%d de 4 atajos disponibles para el idioma seleccionado.", count)
	}
	u.downloads.SetText(T(value))
}
func (u *UI) localSetupURL() string {
	language := "es"
	if englishSelected.Load() {
		language = "en"
	}
	return fmt.Sprintf("http://localhost:%d/setup?lang=%s", u.core.Config().Port, language)
}

func (u *UI) setupURL() (string, error) {
	c := u.core.Config()
	host := c.ListenHost
	ip := net.ParseIP(host)
	if ip == nil || ip.IsLoopback() {
		return "", fmt.Errorf("En Conexión, elige una red accesible desde tu iPhone.")
	}
	if ip.IsUnspecified() {
		if c.MDNS && u.core.Manager.State().Warning == "" {
			host = c.MDNSName + ".local"
		} else {
			host = ""
			ifaces, _ := net.Interfaces()
			for _, iface := range ifaces {
				if iface.Flags&net.FlagUp == 0 {
					continue
				}
				addrs, _ := iface.Addrs()
				for _, addr := range addrs {
					candidate, _, err := net.ParseCIDR(addr.String())
					if err == nil && !candidate.IsLoopback() && !candidate.IsLinkLocalUnicast() && (ip.To4() == nil || candidate.To4() != nil) {
						host = candidate.String()
						break
					}
				}
				if host != "" {
					break
				}
			}
			if host == "" {
				return "", fmt.Errorf("No se ha encontrado una dirección de red disponible.")
			}
		}
	}
	address := "http://" + net.JoinHostPort(host, strconv.Itoa(c.Port)) + "/setup"
	language := "es"
	if englishSelected.Load() {
		language = "en"
	}
	address += "?lang=" + language
	return address, nil
}
func (u *UI) refresh() {
	s := u.core.Manager.State()
	c := u.core.Config()
	if s.Running {
		u.state.Text = T("Conexión activa")
		u.state.Color = mint
		u.toggle.SetText(T("Pausar"))
		u.toggle.SetIcon(theme.MediaPauseIcon())
	} else {
		u.state.Text = T("Conexión pausada")
		u.state.Color = muted
		u.toggle.SetText(T("Iniciar"))
		u.toggle.SetIcon(theme.MediaPlayIcon())
	}
	u.state.Refresh()
	u.refreshTray(s.Running)
	host := c.ListenHost
	if c.MDNS && s.Warning == "" {
		host = c.MDNSName + ".local"
	}
	u.endpoint.Text = host + "  ·  " + strconv.Itoa(c.Port)
	u.endpoint.Refresh()
	detail := "Servidor disponible para las transferencias."
	if net.ParseIP(c.ListenHost).IsLoopback() {
		detail = "Selecciona una red en Conexión para añadir tu iPhone."
	} else if s.Warning != "" {
		detail = "La conexión por IP está disponible; el nombre local no se ha podido anunciar."
	}
	if s.Error != "" {
		detail = s.Error
	}
	u.detail.SetText(T(detail))
	address, err := u.setupURL()
	if err != nil {
		address = ""
	}
	u.openDownloads.SetText(T("Abrir página de descarga en este ordenador"))
	if address != u.lastURL || s.Running != u.lastRunning {
		u.lastURL = address
		u.lastRunning = s.Running
		if address != "" && s.Running {
			b, e := qrcode.Encode(address, qrcode.Medium, 256)
			if e == nil {
				u.qr.Resource = fyne.NewStaticResource("iphone-setup.png", b)
			}
		} else {
			u.qr.Resource = theme.ContentPasteIcon()
		}
		u.qr.Refresh()
	}
	u.refreshHistory()
}
func (u *UI) work(fn func() error) {
	go func() {
		err := fn()
		fyne.Do(func() {
			if err != nil {
				showError(err, u.w)
			}
			u.updateDownloads()
			u.refresh()
		})
	}()
}
func entry(s string) *widget.Entry { e := widget.NewEntry(); e.SetText(s); return e }
func actionName(s string) string {
	switch s {
	case "clipboard.receive":
		return T("Copiado en tu ordenador")
	case "clipboard.send":
		return T("Enviado a tu dispositivo")
	case "file.receive":
		return T("Archivo guardado")
	}
	return s
}
