/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Exportar al calendario» de «Próximos cumpleaños»: un .ics con un evento de todo el día
 * que se repite cada año por cada cumpleaños y aniversario, para abrirlo en Sytue
 * Calendar o en cualquier otro. Fyne escribe el mismo fichero (`contactos/cumples_ics.go`).
 *
 * El UID sale del contacto: importar el fichero dos veces actualiza, no duplica.
 */
import { aniversarioDe, cumpleanosDe, type Cumpleanos } from './cumpleanos.js';

const dos = (n: number): string => String(n).padStart(2, '0');
const dia = (f: Date): string => `${f.getFullYear()}${dos(f.getMonth() + 1)}${dos(f.getDate())}`;

const escapar = (s: string): string =>
  s
    .replace(/\\/g, '\\\\')
    .replace(/\r?\n/g, '\\n')
    .replace(/([,;])/g, '\\$1');

/** Parte la línea en trozos de 75 octetos (RFC 5545 §3.1), sin cortar una letra. */
function plegarLinea(linea: string): string {
  const bytes = new TextEncoder();
  let salida = '';
  let largo = 0;
  for (const c of linea) {
    const n = bytes.encode(c).length;
    if (largo + n > 75) {
      salida += '\r\n ';
      largo = 1;
    }
    salida += c;
    largo += n;
  }
  return salida;
}

/** `titulo` pone el asunto en el idioma de la persona; `sello` es el DTSTAMP. */
export function icsDeCumpleanos(
  cumpleanos: readonly Cumpleanos[],
  titulo: (c: Cumpleanos) => string,
  sello: Date,
): string {
  const lineas = ['BEGIN:VCALENDAR', 'VERSION:2.0', 'PRODID:-//Sytue One//Sytue Contacts//EN'];
  for (const c of cumpleanos) {
    // Un 29 de febrero se repite «el último día de febrero»: `fecha` ya lo ha corrido al
    // 1 de marzo si el año no es bisiesto, y desde ahí se quedaría en marzo para siempre;
    // y con YEARLY a secas solo saldría un año de cada cuatro.
    const real = (c.aniversario ? aniversarioDe : cumpleanosDe)(c.contact.vcard);
    const bisiesto = real?.mes === 2 && real.dia === 29;
    const inicio = bisiesto ? new Date(c.fecha.getFullYear(), 2, 0) : c.fecha;
    const fin = new Date(inicio.getFullYear(), inicio.getMonth(), inicio.getDate() + 1);
    lineas.push(
      'BEGIN:VEVENT',
      `UID:${escapar(c.contact.uid.replace(/^urn:uuid:/i, ''))}-${c.aniversario ? 'anniversary' : 'birthday'}@contacts.sytue`,
      `DTSTAMP:${sello.toISOString().replace(/[-:]|\.\d{3}/g, '')}`,
      `DTSTART;VALUE=DATE:${dia(inicio)}`,
      `DTEND;VALUE=DATE:${dia(fin)}`,
      bisiesto ? 'RRULE:FREQ=YEARLY;BYMONTH=2;BYMONTHDAY=-1' : 'RRULE:FREQ=YEARLY',
      `SUMMARY:${escapar(titulo(c))}`,
      'TRANSP:TRANSPARENT',
      'END:VEVENT',
    );
  }
  lineas.push('END:VCALENDAR');
  return `${lineas.map(plegarLinea).join('\r\n')}\r\n`;
}
