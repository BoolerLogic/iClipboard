# Publicar una versión

- Integra los atajos firmados con `python tools/bundle_shortcuts.py` antes de compilar.
- Actualiza la versión y el número de compilación en `FyneApp.toml`, y la versión mostrada en la interfaz.
- Publica desde un commit con CI correcta en Windows, Linux y ambos Mac. Crea una etiqueta nueva; no reemplaces etiquetas publicadas.
- Al principio de las notas de la release, describe brevemente los cambios de esa versión.
- Debajo, conserva la guía breve de descarga, instalación y actualización de la release anterior. Actualiza sus enlaces a la versión nueva y respeta las ediciones del mantenedor. Sustituye el resumen de cambios anterior por el nuevo.
- Adjunta los cuatro paquetes de ejecutables y `SHA256SUMS.txt`.
- Formatos de descarga: Windows `.exe` directo, Mac `.dmg` (Intel y Apple Silicon), Linux `.tar.gz`. Adapta los enlaces y los pasos de la guía anterior cuando cambie el formato.
- Para Mac, indica: abrir el DMG, arrastrar iClipboard a Aplicaciones, expulsar la imagen y abrir la app instalada. Conserva la explicación de «Abrir igualmente» para la firma local gratuita.
- Antes de publicar un DMG, valida en Mac la firma, el acceso a Aplicaciones, el fondo y la posición de los iconos con `python3 tools/verify_macos_release.py ruta/al/instalador.dmg`. La revisión visual de Finder requiere un Mac con escritorio.
