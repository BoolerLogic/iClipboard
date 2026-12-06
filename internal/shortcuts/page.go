package shortcuts

import (
	"html/template"
	"net/http"
)

type pageRow struct {
	Definition
	Ready       bool
	DownloadURL string
}

type pageContent struct {
	Language     string
	Title        string
	Introduction string
	NetworkNote  string
	SetupNote    string
	InstallNote  string
	FooterNote   string
	PendingNote  string
	Rows         []pageRow
}

const pageSource = `<!doctype html>
<html lang="{{.Language}}">
<meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>iClipboard · {{.Title}}</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#0d1017;color:#f1f3f8;font:16px -apple-system,BlinkMacSystemFont,Segoe UI,sans-serif;line-height:1.55}
main{max-width:640px;margin:auto;padding:40px 22px}.top{display:flex;justify-content:space-between;align-items:center}
.brand{color:#8ce4c5;font-weight:700;letter-spacing:1px}.languages{display:flex;gap:8px}.languages a{color:#a6afc0;text-decoration:none;padding:6px 10px;border-radius:9px}.languages a.selected{background:#242d3b;color:#f1f3f8}
h1{font-size:34px;line-height:1.15;letter-spacing:-1px;margin:26px 0 14px}p{color:#a6afc0}
.card{background:#191f2b;border:1px solid #293142;border-radius:20px;margin:14px 0;padding:20px}h2{font-size:19px;margin:0 0 8px}
.button{display:inline-block;background:#8ce4c5;color:#10231d;text-decoration:none;padding:11px 20px;border-radius:12px;font-weight:700}
.pending{color:#d8b576;font-size:14px}.steps{padding:16px 18px;background:#141a24;border:1px solid #242d3b;border-radius:16px}
footer{margin-top:30px;color:#778196;font-size:13px}
</style>
<main>
<header class="top"><div class="brand">iClipboard</div>
<nav class="languages" aria-label="Language"><a href="?lang=es" lang="es">Español</a><a href="?lang=en" lang="en">English</a></nav></header>
<h1>{{.Title}}</h1>
<p>{{.Introduction}}</p>
<div class="steps">{{.NetworkNote}}</div>
<p>{{.SetupNote}}</p>
{{range .Rows}}<section class="card"><h2>{{.Name}}</h2><p>{{.Description}}</p>
{{if .Ready}}<a class="button" href="{{.DownloadURL}}" download>{{$.InstallNote}}</a>
{{else}}<span class="pending">{{$.PendingNote}}</span>{{end}}</section>{{end}}
<p>{{.FooterNote}}</p>
<footer>iClipboard · HTTP clipboard transfer</footer>
</main></html>`

var page = template.Must(template.New("setup").Parse(pageSource))

var localizedCatalog = map[string]map[string]Definition{
	"en": {
		"send":        {"send", "Send to PC", "Send text or an image from your iPhone."},
		"receive":     {"receive", "Get from PC", "Copy your computer's clipboard to your iPhone."},
		"save_pc":     {"save_pc", "Save on PC", "Save the copied content as a file on your computer."},
		"save_iphone": {"save_iphone", "Save on iPhone", "Save an image to Photos or text to Files."},
	},
	"es": {
		"send":        {"send", "Enviar al PC", "Envía texto o una imagen desde tu iPhone."},
		"receive":     {"receive", "Obtener del PC", "Copia el portapapeles del ordenador en el iPhone."},
		"save_pc":     {"save_pc", "Guardar en el PC", "Guarda el contenido copiado como archivo en el ordenador."},
		"save_iphone": {"save_iphone", "Guardar en el iPhone", "Guarda una imagen en Fotos o un texto en Archivos."},
	},
}

var pageCopy = map[string]pageContent{
	"es": {
		Language:     "es",
		Title:        "Tu iPhone y tu ordenador, conectados.",
		Introduction: "Descarga estos atajos y añádelos a la app Atajos de Apple.",
		NetworkNote:  "El iPhone o iPad debe tener el Wi-Fi activado y estar conectado a la misma red local que el ordenador.",
		SetupNote:    "Al configurar cada atajo, introduce la IP o el nombre mDNS del ordenador y el puerto de iClipboard.",
		InstallNote:  "Descargar atajo",
		FooterNote:   "Si Safari guarda el archivo en Descargas, ábrelo desde Archivos para añadirlo a Atajos. Apple te pedirá confirmar la instalación.",
		PendingNote:  "Este atajo estará disponible cuando se incluya su archivo firmado.",
	},
	"en": {
		Language:     "en",
		Title:        "Your iPhone and computer, connected.",
		Introduction: "Download these shortcuts and add them to Apple Shortcuts.",
		NetworkNote:  "Wi-Fi must be enabled on your iPhone or iPad, and it must be connected to the same local network as your computer.",
		SetupNote:    "When setting up each shortcut, enter your computer's IP address or mDNS name and the iClipboard port.",
		InstallNote:  "Download shortcut",
		FooterNote:   "If Safari saves the file to Downloads, open it from Files to add it to Shortcuts. Apple will ask you to confirm installation.",
		PendingNote:  "This shortcut will be available when its signed file is included.",
	},
}

func (s *Store) Page(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	language := requestLanguage(r)
	content := pageCopy[language]
	content.Rows = make([]pageRow, 0, len(Catalog))
	for _, definition := range Catalog {
		item := localizedCatalog[language][definition.ID]
		_, err := s.Read(definition.ID, language)
		content.Rows = append(content.Rows, pageRow{
			Definition:  item,
			Ready:       err == nil,
			DownloadURL: "/shortcuts/" + definition.ID + ".shortcut?lang=" + language,
		})
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Content-Security-Policy", "default-src 'none'; style-src 'unsafe-inline'; frame-ancestors 'none'; base-uri 'none'")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Vary", "Accept-Language")
	w.Header().Set("Content-Language", language)
	if r.Method == http.MethodGet {
		_ = page.Execute(w, content)
	}
}
