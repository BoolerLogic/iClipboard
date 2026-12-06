package ui

import (
	"iclipboard/internal/licenses"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (u *UI) showLicenses() {
	notices := licenses.All()
	title := widget.NewLabel("")
	title.Wrapping = fyne.TextWrapWord
	content := widget.NewRichTextWithText("")
	content.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(content)
	list := widget.NewList(
		func() int { return len(notices) },
		func() fyne.CanvasObject {
			label := widget.NewLabel("")
			label.Truncation = fyne.TextTruncateEllipsis
			return label
		},
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			obj.(*widget.Label).SetText(notices[id].Name)
		},
	)
	list.OnSelected = func(id widget.ListItemID) {
		title.SetText(notices[id].Name)
		content.Segments = []widget.RichTextSegment{&widget.TextSegment{Text: notices[id].Text}}
		content.Refresh()
		scroll.ScrollToTop()
	}
	list.Select(0)
	body := container.NewHSplit(list, container.NewBorder(title, nil, nil, nil, scroll))
	body.Offset = 0.3
	d := dialog.NewCustom(T("Licencias"), T("Cerrar"), body, u.w)
	d.Resize(fyne.NewSize(800, 520))
	d.Show()
}
