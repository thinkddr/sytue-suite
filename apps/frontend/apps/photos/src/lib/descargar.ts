/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */

/**
 * Descarga por un enlace efímero. La exportación trae su nombre en `Content-Disposition`;
 * una variante o una foto descifrada en memoria no, y hay que dárselo.
 */
export function descargar(url: string, nombre = ''): void {
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  document.body.appendChild(a);
  a.click();
  a.remove();
}

/** Descarga algo que ya está en memoria y suelta su URL cuando el navegador la ha leído. */
export function descargarBlob(blob: Blob, nombre: string): void {
  const url = URL.createObjectURL(blob);
  descargar(url, nombre);
  setTimeout(() => URL.revokeObjectURL(url), 60_000);
}
