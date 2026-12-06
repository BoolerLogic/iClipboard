package ui

import (
	"bytes"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"iclipboard/internal/history"
)

func (u *UI) activity() fyne.CanvasObject {
	u.historyRows = u.core.Manager.History.List()
	u.history = widget.NewList(func() int { return len(u.historyRows) }, func() fyne.CanvasObject {
		thumb := canvas.NewImageFromResource(theme.DocumentIcon())
		thumb.SetMinSize(fyne.NewSize(80, 64))
		thumb.FillMode = canvas.ImageFillContain
		preview := widget.NewLabel("")
		preview.Truncation = fyne.TextTruncateEllipsis
		return container.NewBorder(nil, nil, thumb, nil, container.NewVBox(widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true}), preview, widget.NewLabel("")))
	}, func(i widget.ListItemID, obj fyne.CanvasObject) {
		if i >= len(u.historyRows) {
			return
		}
		e := u.historyRows[i]
		box := obj.(*fyne.Container)
		details := box.Objects[0].(*fyne.Container)
		img := box.Objects[1].(*canvas.Image)
		kind := T("Texto")
		img.Resource = theme.DocumentIcon()
		if e.Kind == "image" {
			kind = T("Imagen")
			img.Resource = theme.FileImageIcon()
			if len(e.Thumbnail) > 0 {
				img.Resource = fyne.NewStaticResource("history.png", e.Thumbnail)
			}
		}
		img.Refresh()
		details.Objects[0].(*widget.Label).SetText(actionName(e.Action))
		preview := e.Preview
		if e.Kind == "image" {
			preview = T("Pulsa para ver la imagen")
		}
		if !e.Available {
			preview = T("Contenido no disponible")
		}
		if preview == "" {
			preview = T("Texto vacío")
		}
		details.Objects[1].(*widget.Label).SetText(preview)
		details.Objects[2].(*widget.Label).SetText(tf("%s · %s · %.1f KB", e.Time.Local().Format("15:04"), kind, float64(e.Bytes)/1024))
	})
	u.history.OnSelected = func(index widget.ListItemID) {
		if index < len(u.historyRows) {
			u.viewHistory(u.historyRows[index].ID)
		}
	}
	clear := buttonIcon("Vaciar historial", theme.DeleteIcon(), func() { u.core.Manager.History.Clear(); u.refreshHistory() })
	return section("Historial de transferencias", "Contenido de las últimas diez transferencias de esta sesión. Selecciona una para verla, copiarla o guardarla.", container.NewBorder(nil, clear, nil, nil, u.history))
}

func (u *UI) refreshHistory() {
	if u.history == nil {
		return
	}
	rows := u.core.Manager.History.List()
	changed := len(rows) != len(u.historyRows)
	if !changed {
		for i := range rows {
			if rows[i].ID != u.historyRows[i].ID || rows[i].Available != u.historyRows[i].Available {
				changed = true
				break
			}
		}
	}
	if changed {
		u.historyRows = rows
		u.history.UnselectAll()
		u.history.Refresh()
	}
}

func (u *UI) viewHistory(id uint64) {
	item, err := u.core.Manager.History.Get(id)
	if err != nil {
		showError(err, u.w)
		return
	}
	var content fyne.CanvasObject
	if item.Kind == "image" {
		img := canvas.NewImageFromReader(bytes.NewReader(item.Data), "clipboard.png")
		img.FillMode = canvas.ImageFillContain
		img.SetMinSize(fyne.NewSize(520, 300))
		content = img
	} else {
		full := string(item.Data)
		display := history.Prefix(full, 20000)
		preview := widget.NewMultiLineEntry()
		preview.SetText(display)
		preview.Disable()
		content = container.NewVScroll(preview)
		if display != full {
			content = container.NewBorder(note("Vista previa acortada. Copiar y guardar recuperan el contenido completo."), nil, nil, nil, content)
		}
	}
	copy := buttonIcon("Copiar de nuevo", theme.ContentCopyIcon(), nil)
	copy.OnTapped = func() {
		go func() {
			err := u.core.RestoreHistory(id)
			fyne.Do(func() {
				if err != nil {
					showError(err, u.w)
				} else {
					copy.SetText(T("Copiado"))
				}
			})
		}()
	}
	save := buttonIcon("Guardar archivo", theme.DocumentSaveIcon(), func() {
		d := dialog.NewFileSave(func(writer fyne.URIWriteCloser, err error) {
			if err != nil {
				showError(err, u.w)
				return
			}
			if writer == nil {
				return
			}
			_, writeErr := writer.Write(item.Data)
			closeErr := writer.Close()
			if writeErr != nil {
				showError(writeErr, u.w)
			} else if closeErr != nil {
				showError(closeErr, u.w)
			}
		}, u.w)
		d.SetFileName("clipboard" + item.Extension())
		d.SetTitleText(T("Guardar archivo"))
		d.SetConfirmText(T("Guardar"))
		d.SetDismissText(T("Cancelar"))
		d.Show()
	})
	d := dialog.NewCustom(T("Contenido de la transferencia"), T("Cerrar"), container.NewBorder(nil, container.NewHBox(copy, save), nil, nil, content), u.w)
	d.Resize(fyne.NewSize(620, 520))
	d.Show()
}
