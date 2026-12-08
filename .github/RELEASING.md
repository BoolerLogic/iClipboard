# Publicar una versión

- Integra los atajos firmados con `python tools/bundle_shortcuts.py` antes de compilar.
- Actualiza la versión y el número de compilación en `FyneApp.toml`, y la versión mostrada en la interfaz.
- Publica desde un commit con CI correcta en Windows, Linux y ambos Mac. Crea una etiqueta nueva; no reemplaces etiquetas publicadas.
- Al principio de las notas de la release, describe brevemente los cambios de esa versión.
- Debajo, conserva la guía breve de descarga, instalación y actualización de la release anterior. Actualiza sus enlaces a la versión nueva y respeta las ediciones del mantenedor. Sustituye el resumen de cambios anterior por el nuevo.
- Adjunta los cuatro paquetes de ejecutables y `SHA256SUMS.txt`.
