/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * MAYÚSCULAS, minúsculas y Tipo Título de lo seleccionado. Trabaja trozo a trozo, que es
 * como está guardado el texto con formato: `seguido` dice que el trozo anterior acabó en
 * mitad de una palabra, para que «ho<b>la</b>» no salga «Ho<b>La</b>». Espejo de
 * `apps/fyne/apps/notes/caja.go`, con los mismos casos (`testdata/caja.json`).
 */
export type Caja = 'mayusculas' | 'minusculas' | 'titulo';

const DE_PALABRA = /[\p{L}\p{N}\p{M}'’]/u;

export function cambiarCaja(texto: string, caja: Caja, locale: string, seguido = false): string {
  if (caja === 'mayusculas') return texto.toLocaleUpperCase(locale);
  if (caja === 'minusculas') return texto.toLocaleLowerCase(locale);
  let dentro = seguido;
  let out = '';
  for (const c of texto) {
    const letra = DE_PALABRA.test(c);
    out += letra && !dentro ? c.toLocaleUpperCase(locale) : c.toLocaleLowerCase(locale);
    // Una comilla abre una cita («'hola'»): solo sigue palabra si ya estaba dentro.
    dentro = letra && (dentro || !/['’]/.test(c));
  }
  return out;
}

/** Si `texto` acaba en mitad de una palabra (lo que recibe el trozo siguiente). */
export function acabaEnPalabra(texto: string, seguido = false): boolean {
  let dentro = seguido;
  for (const c of texto) dentro = DE_PALABRA.test(c) && (dentro || !/['’]/.test(c));
  return dentro;
}
