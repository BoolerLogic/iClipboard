package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	core "iclipboard/internal/app"
	"iclipboard/internal/config"
	"iclipboard/internal/instance"
	"iclipboard/internal/shutdown"
	"iclipboard/internal/ui"
)

func main() {
	defaultPath, err := config.DefaultPath()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	path := flag.String("config", defaultPath, "Ruta del archivo de configuración")
	background := flag.Bool("background", false, "Iniciar en la bandeja")
	skip := flag.Bool("no-autostart", false, "No modificar el inicio de sesión (desarrollo)")
	debugMode := flag.Bool("debug", false, "Mostrar diagnósticos técnicos en la terminal (sin registrar el contenido)")
	flag.Parse()
	if saved, loadErr := config.Load(*path); loadErr == nil {
		ui.SetLanguage(saved.Language)
	}
	a := app.NewWithID("app.iclipboard.desktop")
	a.Settings().SetTheme(theme.DarkTheme())
	c, err := core.Open(*path, *skip, *debugMode)
	if errors.Is(err, instance.ErrRunning) {
		activated, notifyErr := instance.ActivateExisting(*path)
		if notifyErr != nil {
			err = notifyErr
		} else if activated {
			return
		} else {
			c, err = core.Open(*path, *skip, *debugMode)
		}
	}
	if err != nil {
		w := a.NewWindow("iClipboard")
		message := widget.NewLabel(ui.T(err.Error()))
		message.Wrapping = fyne.TextWrapWord
		w.SetContent(container.NewVBox(message, widget.NewButton(ui.T("Cerrar"), a.Quit)))
		w.Resize(fyne.NewSize(460, 160))
		w.ShowAndRun()
		return
	}
	defer c.Close()
	var control *instance.Control
	controlReady := make(chan struct{})
	exit := shutdown.New(func() { fyne.Do(a.Driver().Quit) }, func() {
		<-controlReady
		if control != nil {
			control.Close()
		}
		c.Close()
	}, os.Exit, 6*time.Second)
	defer exit.Complete()
	control, err = instance.ServeControl(c.Path, func() error {
		shown := make(chan bool, 1)
		fyne.Do(func() {
			found := false
			for _, w := range a.Driver().AllWindows() {
				if w.Title() == "iClipboard" {
					w.Show()
					w.RequestFocus()
					found = true
				}
			}
			shown <- found
		})
		select {
		case found := <-shown:
			if !found {
				return errors.New("ventana cerrada")
			}
			return nil
		case <-time.After(time.Second):
			return errors.New("ventana bloqueada")
		}
	}, exit.Request)
	close(controlReady)
	if err != nil {
		fmt.Fprintln(os.Stderr, "control de instancia:", err)
	}
	ui.Run(a, c, *background, exit.Request)
}
