package ui

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
	"strings"
	"sync/atomic"
)

//go:embed locales/en.json
var englishJSON []byte
var english map[string]string
var englishSelected atomic.Bool

func init() {
	if err := json.Unmarshal(englishJSON, &english); err != nil {
		panic(err)
	}
}
func SetLanguage(language string) { englishSelected.Store(language == "en") }
func T(s string) string {
	if englishSelected.Load() {
		if value, ok := english[s]; ok {
			return value
		}
		for _, prefix := range []string{"no se puede escuchar en ", "falta el atajo firmado: ", "configuración inválida: "} {
			if rest, ok := strings.CutPrefix(s, prefix); ok {
				return english[prefix] + rest
			}
		}
		const suffix = ": importa el archivo firmado, no el borrador"
		if file, ok := strings.CutSuffix(s, suffix); ok {
			return file + english[suffix]
		}
	}
	return s
}
func tf(format string, args ...any) string              { return fmt.Sprintf(T(format), args...) }
func button(label string, action func()) *widget.Button { return widget.NewButton(T(label), action) }
func buttonIcon(label string, icon fyne.Resource, action func()) *widget.Button {
	return widget.NewButtonWithIcon(T(label), icon, action)
}
func check(label string, changed func(bool)) *widget.Check { return widget.NewCheck(T(label), changed) }
func formItem(label string, obj fyne.CanvasObject) *widget.FormItem {
	return widget.NewFormItem(T(label), obj)
}
func showError(err error, parent fyne.Window) {
	dialog.ShowCustom(T("Error"), T("Cerrar"), note(T(err.Error())), parent)
}
func chooseFolder(callback func(fyne.ListableURI, error), parent fyne.Window) {
	d := dialog.NewFolderOpen(callback, parent)
	d.SetTitleText(T("Elegir carpeta"))
	d.SetConfirmText(T("Elegir"))
	d.SetDismissText(T("Cancelar"))
	d.Show()
}
