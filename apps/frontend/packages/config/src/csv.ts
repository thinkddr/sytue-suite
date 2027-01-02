/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Escribir y leer CSV: la celda que se escribe y el fichero que se lee.
 */

/**
 * Una celda de TEXTO de un CSV que alguien va a abrir en una hoja de cálculo: neutraliza la
 * inyección de fórmulas (CWE-1236) y entrecomilla si hace falta. La misma regla que
 * `validation.CSVSafe` en Go. Un número que escribe el programa no pasa por aquí: con un
 * apóstrofo delante, un importe negativo deja de sumarse.
 */
export function csvCell(s: string): string {
  let v = s;
  if (v && '=+-@\t\r'.includes(v[0]!)) v = `'${v}`; // fuerza texto en Excel/Sheets
  if (/[",\r\n]/.test(v)) v = `"${v.replace(/"/g, '""')}"`;
  return v;
}

/**
 * Filas (la primera, la cabecera) a texto CSV. Una celda de texto pasa por `csvCell`; una que
 * llega como NÚMERO se escribe tal cual, para que un importe negativo se pueda sumar.
 */
export function aCsv(filas: readonly (readonly (string | number)[])[]): string {
  const celda = (c: string | number): string => (typeof c === 'number' ? String(c) : csvCell(c));
  return filas.map((f) => f.map(celda).join(',')).join('\r\n') + '\r\n';
}

export interface Csv {
  cabecera: string[];
  filas: string[][];
}

/**
 * Lee un CSV con fila de cabecera (RFC 4180): comillas dobles, saltos dentro de comillas y
 * separador coma, punto y coma o tabulador, el que más salga en la primera línea. `null` si no
 * tiene cabecera o deja unas comillas sin cerrar. Las filas vacías se saltan.
 */
export function leerCsv(texto: string): Csv | null {
  const s = texto.replace(/^\uFEFF/, '').replace(/\r\n?/g, '\n');
  const cantidades = new Map<string, number>([
    [',', 0],
    [';', 0],
    ['\t', 0],
  ]);
  let dentro = false;
  for (const c of s.replace(/^(?:[ ]*\n)+/, '')) {
    if (c === '"') dentro = !dentro;
    if (dentro) continue;
    if (c === '\n') break;
    if (cantidades.has(c)) cantidades.set(c, cantidades.get(c)! + 1);
  }
  const separador = [...cantidades.keys()].reduce((a, b) =>
    cantidades.get(b)! > cantidades.get(a)! ? b : a,
  );
  const filas = leerFilasDelimitadas(s, separador);
  if (!filas) return null;
  const [cabecera, ...resto] = filas.filter((f) => f.some((x) => x.trim() !== ''));
  if (!cabecera) return null;
  return { cabecera: cabecera.map((x) => x.trim()), filas: resto };
}

/** Comparte las reglas de comillas con las hojas pegadas. Conserva filas vacías para no desplazar celdas. */
export function leerFilasDelimitadas(s: string, separador: string): string[][] | null {
  const filas: string[][] = [[]];
  let celda = '';
  let entreComillas = false;
  for (let i = 0; i < s.length; i++) {
    const c = s[i]!;
    if (entreComillas) {
      if (c !== '"') celda += c;
      else if (s[i + 1] === '"') celda += s[++i]!;
      else entreComillas = false;
    } else if (c === '"' && celda === '') entreComillas = true;
    else if (c === separador || c === '\n') {
      filas.at(-1)!.push(celda);
      celda = '';
      if (c === '\n') filas.push([]);
    } else celda += c;
  }
  if (entreComillas) return null;
  filas.at(-1)!.push(celda);
  return filas;
}
