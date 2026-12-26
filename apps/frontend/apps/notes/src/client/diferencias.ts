/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * QUÉ HA CAMBIADO entre dos textos de una nota, línea a línea: una versión del historial
 * con la nota de ahora, o las dos partes de un conflicto. Se calcula en el navegador, sobre
 * lo ya descifrado: de una nota cifrada no sale nada.
 *
 * Espejo de `apps/fyne/apps/notes/diferencias.go`, con los casos de `testdata/diferencias.json`.
 */
import { htmlAMarkdown } from './a-markdown.js';

/** Una línea igual (`=`), quitada (`-`) o añadida (`+`), o las que se han plegado (`…`). */
export type Linea = { t: '=' | '-' | '+'; s: string } | { t: '…'; n: number };

/** Con más líneas en un lado, la tabla del cálculo no cabe en un teléfono. */
export const TOPE_LINEAS = 2000;

const de = (t: '=' | '-' | '+', ls: readonly string[]): Linea[] => ls.map((s) => ({ t, s }));

/** Sin detalle: lo común del principio y del final, y lo de en medio, quitado y puesto. */
function aGrandesRasgos(antes: readonly string[], ahora: readonly string[]): Linea[] {
  const tope = Math.min(antes.length, ahora.length);
  let a = 0;
  while (a < tope && antes[a] === ahora[a]) a++;
  let z = 0;
  while (z < tope - a && antes[antes.length - 1 - z] === ahora[ahora.length - 1 - z]) z++;
  return [
    ...de('=', antes.slice(0, a)),
    ...de('-', antes.slice(a, antes.length - z)),
    ...de('+', ahora.slice(a, ahora.length - z)),
    ...de('=', antes.slice(antes.length - z)),
  ];
}

/** Las líneas de los dos lados, casadas por la subsecuencia común más larga. */
export function diferencias(antes: readonly string[], ahora: readonly string[]): Linea[] {
  const n = antes.length;
  const m = ahora.length;
  if (Math.max(n, m) > TOPE_LINEAS) return aGrandesRasgos(antes, ahora);
  const ancho = m + 1;
  const L = new Uint16Array((n + 1) * ancho);
  for (let i = n - 1; i >= 0; i--)
    for (let j = m - 1; j >= 0; j--)
      L[i * ancho + j] =
        antes[i] === ahora[j]
          ? L[(i + 1) * ancho + j + 1]! + 1
          : Math.max(L[(i + 1) * ancho + j]!, L[i * ancho + j + 1]!);
  const out: Linea[] = [];
  let i = 0;
  let j = 0;
  while (i < n && j < m) {
    if (antes[i] === ahora[j]) {
      out.push({ t: '=', s: antes[i]! });
      i++;
      j++;
      // En caso de empate, primero lo quitado: se lee «esto era, esto es».
    } else if (L[(i + 1) * ancho + j]! >= L[i * ancho + j + 1]!) {
      out.push({ t: '-', s: antes[i++]! });
    } else {
      out.push({ t: '+', s: ahora[j++]! });
    }
  }
  return [...out, ...de('-', antes.slice(i)), ...de('+', ahora.slice(j))];
}

/** Más de tres iguales seguidas se quedan en la primera, un hueco y la última. */
export function plegarIguales(d: readonly Linea[]): Linea[] {
  const out: Linea[] = [];
  for (let i = 0; i < d.length;) {
    let j = i;
    while (j < d.length && d[j]!.t === '=') j++;
    if (j - i > 3) out.push(d[i]!, { t: '…', n: j - i - 2 }, d[j - 1]!);
    else out.push(...d.slice(i, j));
    if (j < d.length) out.push(d[j++]!);
    i = j;
  }
  return out;
}

interface Texto {
  title: string;
  content: string;
}

const lineasDe = (html: string): string[] =>
  htmlAMarkdown(html)
    .split('\n')
    .filter((l) => l.trim() !== '');

/** Las líneas que se enseñan al comparar dos textos de una nota. Vacío: no ha cambiado. */
export function cambiosEntre(antes: Texto, ahora: Texto): Linea[] {
  const conTitulo = antes.title.trim() !== ahora.title.trim();
  // Un título vacío no es una línea: que se vea el que hay (o el que había), y ya.
  const lado = (x: Texto) => [
    ...(conTitulo && x.title.trim() ? [x.title.trim()] : []),
    ...lineasDe(x.content),
  ];
  const d = diferencias(lado(antes), lado(ahora));
  return d.some((l) => l.t !== '=') ? plegarIguales(d) : [];
}
