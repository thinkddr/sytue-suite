/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Bajar como fichero un texto que ya está en la página, sin pasar por el servidor.
 */

/** Guarda `texto` como `nombre`. `tipo` es el MIME, sin juego de caracteres. */
export function descargarTexto(nombre: string, texto: string, tipo = 'text/plain'): void {
  const url = URL.createObjectURL(new Blob([texto], { type: `${tipo};charset=utf-8` }));
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  document.body.appendChild(a);
  a.click();
  a.remove();
  URL.revokeObjectURL(url);
}
