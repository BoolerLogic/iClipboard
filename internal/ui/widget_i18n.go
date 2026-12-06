package ui

import (
	"bytes"
	"text/template"

	"fyne.io/fyne/v2/lang"
)

// Fyne 2.8 follows the OS language by default. Bind its public translation
// callbacks once, so file pickers and text context menus follow our app preference.
// The callbacks consult the atomic preference and never mutate a shared bundle.
func init() {
	lang.L = func(message string, data ...any) string { return widgetText(message, message, data...) }
	lang.X = widgetText
}

var widgetSpanish = map[string]string{
	"Advanced": "Avanzado", "Cancel": "Cancelar", "Confirm": "Confirmar",
	"Copy": "Copiar", "Create Folder": "Crear carpeta", "Cut": "Cortar",
	"Enter filename": "Escribe el nombre del archivo", "Error": "Error",
	"Favourites": "Favoritos", "File": "Archivo", "Folder": "Carpeta",
	"New Folder": "Nueva carpeta", "No": "No", "OK": "Aceptar", "Open": "Abrir",
	"Paste": "Pegar", "Quit": "Salir y terminar proceso", "Redo": "Rehacer", "Save": "Guardar",
	"Select all": "Seleccionar todo", "Show Hidden Files": "Mostrar archivos ocultos",
	"Undo": "Deshacer", "Yes": "Sí", "file.name": "Nombre", "file.parent": "Carpeta superior",
}

func widgetText(key, fallback string, data ...any) string {
	value := fallback
	if !englishSelected.Load() {
		if translated, ok := widgetSpanish[key]; ok {
			value = translated
		}
	}
	if len(data) == 0 {
		return value
	}
	tmpl, err := template.New("widget").Parse(value)
	if err != nil {
		return value
	}
	var output bytes.Buffer
	if err = tmpl.Execute(&output, data[0]); err != nil {
		return value
	}
	return output.String()
}
