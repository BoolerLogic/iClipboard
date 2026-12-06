package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
)

func (u *UI) tutorial() fyne.CanvasObject {
	steps := []struct{ title, body string }{
		{"1. Configurar el servidor", "En Conexión, selecciona una interfaz de red que sea accesible desde el iPhone o iPad. Para indicar otra dirección, elige IP personalizada. «Solo este ordenador» permite acceso únicamente desde este equipo. Mantén el puerto predeterminado salvo que necesites otro."},
		{"2. Elegir la dirección de conexión", "Puedes usar la IP del ordenador en los atajos. Si la IP cambia, selecciona Todas las interfaces y activa mDNS: podrás usar un nombre estable como oficina.local dentro de la misma red. Escribe el nombre sin .local en la aplicación."},
		{"3. Instalar los atajos", "En Inicio, escanea el QR con la cámara del iPhone y abre la página de instalación. Elige el idioma y descarga los cuatro atajos. El iPhone o iPad debe tener Wi-Fi activado y estar conectado a la misma red local que el ordenador. Abre los archivos con Atajos de Apple y confirma la instalación."},
		{"4. Configurar y utilizar los atajos", "Al instalar cada atajo, introduce por separado la IP o el nombre .local y el puerto. Copiar al ordenador y Copiar al iPhone transfieren el portapapeles. Guardar en el ordenador crea un archivo en la carpeta configurada. Guardar en el iPhone guarda imágenes en Fotos y texto en Archivos."},
		{"5. Consultar el historial y las notificaciones", "En Historial puedes ver las últimas diez transferencias, copiarlas de nuevo o guardarlas como archivo. Se borra al terminar la aplicación. En Conexión puedes activar los avisos del sistema para las transferencias o las solicitudes a la API. Usa Probar notificación y permite los avisos en los ajustes del sistema operativo."},
		{"6. Cerrar la ventana o terminar el servicio", "La X oculta la ventana y mantiene el servidor activo. Pausar detiene las transferencias. Salir y terminar proceso cierra el servidor y el proceso. Para abrir de nuevo la ventana, pulsa el icono de la bandeja o ejecuta iClipboard otra vez. Si activas el inicio automático, arrancará al entrar en tu sesión."},
		{"7. Actualizar la aplicación", applicationUpdateHelp},
		{"Ubicación de la configuración", "Conexión muestra la ruta completa de config.json y permite abrir su carpeta. Ese archivo contiene los ajustes de la aplicación. Los registros están en la misma carpeta; los archivos recibidos se guardan en la carpeta de destino que hayas seleccionado."},
		{"Solucionar problemas de conexión", "Comprueba que el ordenador está encendido, el servidor está activo y la red permite conectar ambos dispositivos. Revisa la IP y el puerto del atajo. Si falla el nombre .local, prueba la IP. Permite el puerto en el cortafuegos. HTTP transmite los datos sin cifrar."},
	}
	body := container.NewVBox()
	for _, step := range steps {
		body.Add(card(container.NewVBox(text(step.title, 19, ink, true), note(step.body))))
	}
	return section("Tutorial", "Configuración, instalación de atajos y funcionamiento del servicio.", container.NewVScroll(body))
}
