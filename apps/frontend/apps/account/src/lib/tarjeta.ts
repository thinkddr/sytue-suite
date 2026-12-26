/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * TU TARJETA DE CONTACTO en un `.vcf`, para mandársela a alguien o meterla en una firma.
 *
 * vCard 3.0 (RFC 2426) y no 4.0: es la que abren igual el iPhone, Android y Outlook. Lleva
 * el nombre, el puesto y el correo; el móvil solo si se pide, porque un fichero que se
 * reenvía no se recoge.
 */

export interface Tarjeta {
  nombre: string;
  /** De pila y apellidos, si se rellenaron; si no, el nombre visible va entero. */
  dePila?: string;
  apellidos?: string;
  puesto?: string;
  correo: string;
  movil?: string;
}

/** Un valor de texto: lo que separa campos y líneas va escapado. */
function escapar(v: string): string {
  return v
    .replace(/\\/g, '\\\\')
    .replace(/;/g, '\\;')
    .replace(/,/g, '\\,')
    .replace(/\r\n|\r|\n/g, '\\n');
}

/** Líneas de 75 BYTES como mucho, sin partir un carácter; la continuación, con un espacio. */
function plegarLinea(linea: string): string {
  const bytes = new TextEncoder();
  const trozos: string[] = [];
  let actual = '';
  let ocupa = 0;
  for (const c of linea) {
    const n = bytes.encode(c).length;
    if (ocupa + n > 75) {
      trozos.push(actual);
      actual = ' ';
      ocupa = 1;
    }
    actual += c;
    ocupa += n;
  }
  return [...trozos, actual].join('\r\n');
}

export function vcardDe(t: Tarjeta): string {
  const conPartes = Boolean(t.dePila?.trim() || t.apellidos?.trim());
  const lineas = [
    'BEGIN:VCARD',
    'VERSION:3.0',
    `FN:${escapar(t.nombre.trim())}`,
    `N:${escapar((t.apellidos ?? '').trim())};${escapar((conPartes ? (t.dePila ?? '') : t.nombre).trim())};;;`,
    ...(t.puesto?.trim() ? [`TITLE:${escapar(t.puesto.trim())}`] : []),
    `EMAIL;TYPE=INTERNET:${escapar(t.correo.trim())}`,
    ...(t.movil?.trim() ? [`TEL;TYPE=CELL:${escapar(t.movil.trim())}`] : []),
    'END:VCARD',
  ];
  return lineas.map((l) => `${plegarLinea(l)}\r\n`).join('');
}
