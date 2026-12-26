/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dejar en las descargas algo que se ha hecho en esta página: un fotograma o las notas.
 * No pasa por ningún servidor.
 */
export function descargar(que: Blob, nombre: string): void {
  const url = URL.createObjectURL(que);
  const a = document.createElement('a');
  a.href = url;
  a.download = nombre;
  a.click();
  // Un momento después: Safari lee la URL cuando ya ha vuelto el clic.
  setTimeout(() => URL.revokeObjectURL(url), 10_000);
}
