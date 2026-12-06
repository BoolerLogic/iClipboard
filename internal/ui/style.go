package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"image/color"
)

var ink = color.NRGBA{R: 239, G: 244, B: 251, A: 255}
var muted = color.NRGBA{R: 146, G: 159, B: 181, A: 255}
var mint = color.NRGBA{R: 133, G: 230, B: 199, A: 255}
var danger = color.NRGBA{R: 255, G: 125, B: 135, A: 255}

type premiumTheme struct{}

func (premiumTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		return color.NRGBA{R: 13, G: 17, B: 25, A: 255}
	case theme.ColorNameForeground:
		return ink
	case theme.ColorNameForegroundOnPrimary:
		return color.NRGBA{R: 13, G: 36, B: 30, A: 255}
	case theme.ColorNamePrimary:
		return mint
	case theme.ColorNameButton:
		return color.NRGBA{R: 32, G: 42, B: 58, A: 255}
	case theme.ColorNameInputBackground:
		return color.NRGBA{R: 15, G: 22, B: 33, A: 255}
	case theme.ColorNameInputBorder, theme.ColorNameSeparator:
		return color.NRGBA{R: 45, G: 57, B: 76, A: 255}
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return muted
	case theme.ColorNameHover:
		return color.NRGBA{R: 65, G: 92, B: 109, A: 80}
	case theme.ColorNameFocus:
		return color.NRGBA{R: 133, G: 230, B: 199, A: 70}
	}
	return theme.DefaultTheme().Color(n, theme.VariantDark)
}
func (premiumTheme) Font(s fyne.TextStyle) fyne.Resource     { return theme.DefaultTheme().Font(s) }
func (premiumTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return theme.DefaultTheme().Icon(n) }
func (premiumTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNamePadding:
		return 10
	case theme.SizeNameInnerPadding:
		return 12
	case theme.SizeNameText:
		return 14
	case theme.SizeNameInputRadius, theme.SizeNameButtonRadius, theme.SizeNameSelectionRadius:
		return 10
	}
	return theme.DefaultTheme().Size(n)
}
func text(value string, size float32, c color.Color, bold bool) *canvas.Text {
	t := canvas.NewText(T(value), c)
	t.TextSize = size
	t.TextStyle.Bold = bold
	return t
}
func note(value string) *widget.Label {
	l := widget.NewLabel(T(value))
	l.Wrapping = fyne.TextWrapWord
	return l
}
func padded(v fyne.CanvasObject, n float32) *fyne.Container {
	return container.New(layout.NewCustomPaddedLayout(n, n, n, n), v)
}
func card(v fyne.CanvasObject) *fyne.Container {
	bg := canvas.NewRectangle(color.NRGBA{R: 23, G: 30, B: 43, A: 255})
	bg.CornerRadius = 18
	bg.StrokeWidth = 1
	bg.StrokeColor = color.NRGBA{R: 38, G: 49, B: 66, A: 255}
	return container.NewStack(bg, padded(v, 22))
}
func section(title, subtitle string, body fyne.CanvasObject) fyne.CanvasObject {
	closeHint := text("Cerrar la ventana no detiene la aplicación.", 11, muted, false)
	titleRow := container.NewBorder(nil, nil, nil, container.NewCenter(closeHint), text(title, 30, ink, true))
	head := container.NewVBox(titleRow, note(subtitle), padded(widget.NewSeparator(), 4))
	return container.NewBorder(head, nil, nil, nil, body)
}
