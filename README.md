# iClipboard

**Español** | [English](README.en.md)

<p align="center">
  <img src="internal/ui/assets/icon.png" width="128" alt="Icono de iClipboard">
</p>

iClipboard conecta el portapapeles de un iPhone o iPad con un ordenador Windows, macOS o Linux. La aplicación de escritorio mantiene un servidor HTTP y permite intercambiar texto e imágenes o guardarlos como archivos.

Por defecto, escucha en todas las interfaces IPv4 (`0.0.0.0`), en el puerto `8787`. El nombre mDNS inicial es `iclipboard.local`. Puedes cambiarlo en **Conexión**.

La conexión se realiza mediante la IP del ordenador o un nombre mDNS `.local`. Para usar los atajos, el iPhone o iPad debe conectarse por Wi-Fi a la misma red local que el ordenador. El servidor no usa contraseña; úsalo solo en redes de confianza y no expongas el puerto a Internet.

## Descargas

Los lanzamientos de iClipboard para Windows, macOS y Linux estarán en [**GitHub Releases**](https://github.com/BoolerLogic/iClipboard/releases/). Cada versión incluirá cuatro atajos en español y cuatro en inglés, firmados por el mantenedor del proyecto. Podrás descargarlos e instalarlos desde la página **Atajos** de la aplicación.

Windows se distribuye como `.exe` directo, sin ZIP. En Mac, descarga el `.dmg`, ábrelo y arrastra **iClipboard** al acceso de **Aplicaciones**. Después expulsa la imagen y abre la app desde Aplicaciones. Elige `mac-arm64` para Apple Silicon (M1 o posterior) o `mac-amd64` para Intel. Linux mantiene el ejecutable dentro de un `.tar.gz`.

En Mac usamos una firma local gratuita (ad hoc), sin cuenta de Apple ni notarización. Tras abrir la app por primera vez, si macOS la bloquea, ve a **Ajustes del Sistema → Privacidad y seguridad → Abrir igualmente** y confirma. [Instrucciones de Apple](https://support.apple.com/es-lamr/102445).

## Atajos de Apple

La aplicación incluye cuatro atajos en español y cuatro en inglés. Cada atajo pregunta por la IP o el nombre mDNS del ordenador y el puerto de iClipboard.

| Atajo | Qué hace |
|---|---|
| **Enviar al PC - iClipboard** | Envía texto o imagen del portapapeles del iPhone o iPad al portapapeles del ordenador. |
| **Obtener del PC - iClipboard** | Copia texto o imagen del portapapeles del ordenador al portapapeles del iPhone o iPad. |
| **Guardar en el PC - iClipboard** | Guarda en el ordenador, como archivo, el texto o la imagen copiados en el dispositivo Apple. |
| **Guardar en el iPhone - iClipboard** | Guarda en el iPhone o iPad lo copiado en el ordenador: las imágenes en Fotos y el texto como `.txt` en Archivos. |

Antes de continuar, los atajos comprueban que el dispositivo esté conectado a una red Wi-Fi. Si no detectan una, muestran un aviso y terminan. El ordenador y el dispositivo deben estar conectados a la misma red.

### Modificar y firmar los atajos

Los borradores editables están en `shortcuts/unsigned/`. No se pueden importar hasta que Apple los firme. Para actualizar los comportamientos comunes, ejecuta desde la raíz del proyecto:

```sh
python3 tools/generate_shortcuts.py
```

Para preparar un paquete que puedas llevar a un Mac:

```sh
python3 tools/package_shortcuts.py
```

Se creará `dist/iClipboard-Shortcuts-Mac.zip`. En el Mac, descomprímelo y ejecuta `sh prepare-shortcuts.command`. Los ocho atajos firmados aparecerán en las carpetas `signed/en/` y `signed/es/`. También puedes firmarlos directamente desde una copia del proyecto con `sh scripts/prepare-shortcuts.command`.

La firma se realiza con la herramienta de Atajos de macOS y no requiere instalar herramientas de terceros. Los atajos firmados se pueden importar en el iPhone o iPad. Si los firmas en el paquete ZIP, copia las carpetas firmadas de vuelta a `shortcuts/signed/en/` y `shortcuts/signed/es/`.

### Incluir los atajos firmados en una compilación

Después de colocar los atajos firmados en `shortcuts/signed/`, ejecuta:

```sh
python3 tools/bundle_shortcuts.py
```

El comando los integra en los recursos que Go incorpora al ejecutable. Después, vuelve a compilar la aplicación; copiar los atajos firmados por sí solo no actualiza un binario ya creado.

## Compilar para uso propio

### Dependencias

- Go 1.26.4 o posterior y CGO activado.
- Windows: GCC de MinGW-w64 en `PATH`.
- macOS: Xcode Command Line Tools.
- Linux: GCC o Clang, `pkg-config` y bibliotecas de desarrollo de X11, OpenGL y Wayland. En Ubuntu/Debian: `libgl1-mesa-dev`, `xorg-dev`, `libwayland-dev`, `libxkbcommon-dev` y `wayland-protocols`.
- Python 3.11 o posterior para preparar atajos y paquetes de distribución. Para generar el DMG en un Mac: `python3 -m pip install -r tools/requirements-dmg.txt`.

Si actualizas dependencias, regenera los avisos integrados con `python3 tools/bundle_licenses.py` antes de compilar.

### Windows

En CMD:

```cmd
if not exist bin mkdir bin
set CGO_ENABLED=1
go build -trimpath -ldflags "-s -w -H windowsgui" -o bin/iClipboard.exe ./cmd/iclipboard
```

En Git Bash:

```sh
mkdir -p bin
CGO_ENABLED=1 go build -trimpath -ldflags "-s -w -H windowsgui" -o bin/iClipboard.exe ./cmd/iclipboard
```

### macOS y Linux

```sh
mkdir -p bin
CGO_ENABLED=1 go build -trimpath -ldflags "-s -w" -o bin/iClipboard ./cmd/iclipboard
```

Después de compilar, `python3 tools/package_release.py` prepara la descarga en `dist/release/`: `.exe` directo en Windows, `.dmg` en Mac y `.tar.gz` en Linux. El DMG se genera en un Mac, con la app firmada localmente, un fondo con instrucciones y el acceso a Aplicaciones; no necesita cuenta de Apple. Los fondos normal y Retina están en `build/macos/`; se pueden regenerar con `python3 tools/render_dmg_background.py` si tienes Pillow instalado.

## Licencia

iClipboard se distribuye bajo la [licencia MIT](LICENSE). Las dependencias conservan sus licencias originales.
