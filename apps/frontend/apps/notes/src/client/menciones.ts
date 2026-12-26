/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * MENCIONES SIN ENLAZAR: las notas que nombran a otra sin apuntar a ella, y el paso de
 * nombrarla a enlazarla. Se busca en el navegador, entre las notas del cuaderno abierto ya
 * leídas: el servicio no puede mirar dentro de una cifrada, ni hace falta que sepa qué se
 * está buscando.
 *
 * Espejo de `apps/fyne/apps/notes/menciones.go`, con los casos de `testdata/menciones.json`.
 */
import { rangos } from '@sytue/i18n';
import type { Note } from '@sytue/api-clients';

/** Un título más corto («A», «Yo») sale en cualquier texto y no dice nada. */
const MINIMO = 3;
/** Donde una palabra no es una mención: ya es un enlace, o es código. */
const FUERA = 'a, code, pre, time';

const esLetra = (c: string | undefined) => c !== undefined && /[\p{L}\p{N}]/u.test(c);

/** Dónde está `titulo` en `texto` como palabra entera, sin mirar tildes ni mayúsculas. */
function nombrado(texto: string, titulo: string): [number, number][] {
  return rangos(texto, titulo).filter(
    ([a, b]) =>
      !esLetra(Array.from(texto.slice(0, a)).at(-1)) && !esLetra(Array.from(texto.slice(b))[0]),
  );
}

function recorrer(html: string, titulo: string, hacer?: (t: Text, r: [number, number][]) => void) {
  const nombre = titulo.trim();
  const caja = document.createElement('template');
  if (Array.from(nombre).length < MINIMO) return { n: 0, html };
  caja.innerHTML = html;
  const w = document.createTreeWalker(caja.content, NodeFilter.SHOW_TEXT);
  const textos: Text[] = [];
  for (let n = w.nextNode(); n; n = w.nextNode())
    if (!n.parentElement?.closest(FUERA)) textos.push(n as Text);
  let cuantas = 0;
  for (const t of textos) {
    const r = nombrado(t.data, nombre);
    cuantas += r.length;
    if (r.length) hacer?.(t, r);
  }
  return { n: cuantas, html: caja.innerHTML };
}

/** Cuántas veces nombra ese contenido a `titulo` sin enlazarlo. */
export const vecesNombrada = (html: string, titulo: string): number => recorrer(html, titulo).n;

/** El contenido con cada mención de `titulo` vuelta un enlace a `url`. */
export function enlazarMenciones(html: string, titulo: string, url: string): string {
  const r = recorrer(html, titulo, (t, lista) => {
    // De atrás adelante: partir el texto no mueve lo que queda por enlazar.
    for (const [a, b] of [...lista].reverse()) {
      const medio = t.splitText(a);
      medio.splitText(b - a);
      const enlace = document.createElement('a');
      enlace.setAttribute('href', url);
      medio.replaceWith(enlace);
      enlace.append(medio);
    }
  });
  return r.n ? r.html : html;
}

/** Las notas de `notas` que nombran a `nota` sin enlazarla, de la que más a la que menos. */
export function notasQueNombran(
  notas: readonly Note[],
  nota: Pick<Note, 'id' | 'title'>,
): { nota: Note; veces: number }[] {
  return notas
    .filter((n) => n.id !== nota.id && (n.kind === 'text' || n.kind === 'todo'))
    .map((n) => ({ nota: n, veces: vecesNombrada(n.content ?? '', nota.title ?? '') }))
    .filter((x) => x.veces > 0)
    .sort((a, b) => b.veces - a.veces);
}
