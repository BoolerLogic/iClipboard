package ui

import (
	_ "embed"
	"fyne.io/fyne/v2"
)

//go:embed assets/icon.svg
var iconSVG []byte

//go:embed assets/icon.png
var iconPNG []byte

func Icon() fyne.Resource { return fyne.NewStaticResource("iclipboard.svg", iconSVG) }
