package ui

import (
	"fyne.io/fyne/v2"
	"iclipboard/internal/notifications"
	"path/filepath"
)

func (u *UI) setupNotifications() *notifications.Dispatcher {
	sender := notifications.NewSystemSender(u.a, filepath.Dir(u.core.Path), iconPNG)
	center := notifications.New(sender, notificationMessage, func(event notifications.Event, err error) {
		if event.Action != "test" && err == nil {
			return
		}
		fyne.Do(func() {
			if u.notificationStatus == nil {
				return
			}
			message := "Notificación enviada al sistema."
			if err != nil {
				message = "El sistema no ha podido mostrar la notificación. Revisa los permisos de notificaciones de iClipboard."
			}
			u.notificationStatus.SetText(T(message))
		})
	})
	u.core.Manager.SetNotificationHandler(center.Publish)
	u.testNotification = func() {
		u.notificationStatus.SetText(T("Enviando notificación…"))
		center.Publish(notifications.Event{Action: "test"})
	}
	return center
}

func notificationMessage(event notifications.Event, count int) (string, string) {
	title := "iClipboard"
	body := ""
	switch event.Action {
	case "clipboard.receive":
		if event.Kind == "image" {
			body = T("Imagen copiada al portapapeles del ordenador.")
		} else {
			body = T("Texto copiado al portapapeles del ordenador.")
		}
	case "clipboard.send":
		if event.Kind == "image" {
			body = T("Imagen enviada al dispositivo.")
		} else {
			body = T("Texto enviado al dispositivo.")
		}
	case "file.receive":
		if event.Kind == "image" {
			body = tf("Imagen guardada: %s", event.FileName)
		} else {
			body = tf("Texto guardado: %s", event.FileName)
		}
	case "clipboard.restore":
		body = T("Contenido del historial copiado al portapapeles.")
	case "request":
		body = tf("%s %s · HTTP %d", event.Method, event.Path, event.Status)
	case "test":
		body = T("Las notificaciones de iClipboard están disponibles en este equipo.")
	}
	if count > 1 {
		body += tf(" · %d avisos agrupados.", count)
	}
	return title, body
}
