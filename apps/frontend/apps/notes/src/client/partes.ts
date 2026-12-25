/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * PARTIR Y JUNTAR NOTAS: varias en una, una por sus títulos, y sus casillas en tareas. Aquí
 * solo se calcula el HTML de cada parte; crear, guardar y deshacer son de `NotesApp.tsx`.
 * Lo que sale usa las etiquetas que el servicio ya admite, ninguna más.
 *
 * Espejo de `apps/fyne/apps/notes/partes.go`, con los casos de `testdata/juntar.json`,
 * `dividir.json` y `casillas.json`.
 */
import type { Note } from '@sytue/api-clients';
import { estaProtegida } from './marcas.js';
import { escapar } from './captura.js';
import { MAX_TITULO_TAREA } from './diario.js';
import { textoDeNota } from './extracto.js';

/** Una nota que sale de otra: su título y su cuerpo. */
export interface Parte {
  titulo: string;
  contenido: string;
}

const EMPIEZA_POR_BLOQUE =
  /^\s*<(?:p|div|h[1-6]|ul|ol|blockquote|pre|table|hr|details|section|figure)\b/i;

/** En un `<template>`: su contenido es inerte, no carga imágenes ni corre nada. */
function cajaDe(html: string): HTMLTemplateElement {
  const caja = document.createElement('template');
  caja.innerHTML = html;
  return caja;
}

function htmlDe(nodos: readonly Node[]): string {
  const caja = document.createElement('template');
  caja.content.append(...nodos.map((n) => n.cloneNode(true)));
  return caja.innerHTML;
}

const vacio = (html: string) => textoDeNota(html) === '' && !/<(?:img|hr|table)\b/i.test(html);
const enUnaLinea = (s: string | null | undefined) => (s ?? '').replace(/\s+/g, ' ').trim();

/** Lo que cabe en un título, y si se ha cortado. Por puntos de código, como el servicio. */
function tituloQueCabe(texto: string): { titulo: string; cortado: boolean } {
  const runas = Array.from(texto);
  return runas.length > MAX_TITULO_TAREA
    ? { titulo: `${runas.slice(0, MAX_TITULO_TAREA - 1).join('')}…`, cortado: true }
    : { titulo: texto, cortado: false };
}

// --- Juntar -----------------------------------------------------------------

/** Lo que hace falta de una nota para juntarla. */
export interface NotaAJuntar {
  kind: string;
  title?: string | undefined;
  content?: string | undefined;
  checked?: boolean | undefined;
  cancelled?: boolean | undefined;
}

/** ¿Se pueden juntar estas? Dos o más, de texto o tareas, y ninguna protegida. */
export function sePuedenJuntar(notas: readonly Pick<Note, 'kind' | 'data'>[]): boolean {
  return (
    notas.length > 1 &&
    notas.every((n) => (n.kind === 'text' || n.kind === 'todo') && !estaProtegida(n.data))
  );
}

/** La primera con lo de las demás detrás: su título como encabezado, y una tarea, su casilla. */
export function juntarNotas(notas: readonly NotaAJuntar[]): { title: string; content: string } {
  const cuerpo = (html = '') =>
    !html.trim() || EMPIEZA_POR_BLOQUE.test(html) ? html.trim() : `<div>${html}</div>`;
  const [primera, ...resto] = notas;
  const trozos = resto.map((n) => {
    const titulo = escapar((n.title ?? '').trim());
    if (!titulo) return cuerpo(n.content);
    if (n.kind !== 'todo') return `<h2>${titulo}</h2>${cuerpo(n.content)}`;
    const marca = n.checked || n.cancelled ? ' checked' : '';
    const texto = n.cancelled ? `<s>${titulo}</s>` : titulo;
    return `<div class="task-row"><input type="checkbox"${marca}> <span>${texto}</span></div>${cuerpo(n.content)}`;
  });
  return { title: primera?.title ?? '', content: cuerpo(primera?.content) + trozos.join('') };
}

/**
 * A dónde va lo agrupado bajo las que se van (`idas`): bajo la `primera`. Ella misma, y lo que
 * la lleva dentro, no pueden colgar de ella: suben a donde colgaba la que se va.
 */
export function regrupar(
  notas: readonly Note[],
  primera: string,
  idas: ReadonlySet<string>,
): Note[] {
  const padre = new Map(notas.map((n) => [n.id, n.group_id ?? null]));
  const encima = new Set<string>();
  for (let id: string | null = primera; id && !encima.has(id); id = padre.get(id) ?? null)
    encima.add(id);
  return notas.flatMap((n) => {
    if (idas.has(n.id) || !n.group_id || !idas.has(n.group_id)) return [];
    if (!encima.has(n.id)) return [{ ...n, group_id: primera }];
    let destino: string | null = n.group_id;
    // El tope corta un ciclo que ya viniera en los datos.
    for (let i = 0; destino && idas.has(destino); i++)
      destino = i < notas.length ? (padre.get(destino) ?? null) : null;
    return [{ ...n, group_id: destino }];
  });
}

// --- Dividir ----------------------------------------------------------------

/** El nivel por el que se corta una nota: el más alto con dos títulos o más, o 0 si ninguno. */
export function nivelDeCorte(html: string): number {
  // Barato antes que exacto: esto se pregunta al pintar el menú de cada nota.
  if ((html.match(/<h[1-6]\b/gi)?.length ?? 0) < 2) return 0;
  const cuantos = new Map<number, number>();
  for (const el of cajaDe(html).content.children) {
    const m = /^H([1-6])$/.exec(el.tagName);
    if (m && el.textContent?.trim())
      cuantos.set(Number(m[1]), (cuantos.get(Number(m[1])) ?? 0) + 1);
  }
  return Math.min(...[...cuantos].filter(([, n]) => n > 1).map(([nivel]) => nivel), 7) % 7;
}

/** Lo que queda en la nota y lo que se va, un apartado por nota; null si no se puede dividir. */
export function dividirNota(titulo: string, html: string): (Parte & { partes: Parte[] }) | null {
  const nivel = nivelDeCorte(html);
  if (!nivel) return null;
  const antes: Node[] = [];
  const apartados: { titulo: Element; nodos: Node[] }[] = [];
  for (const n of cajaDe(html).content.childNodes) {
    const el = n as Element;
    if (el.tagName === `H${nivel}` && el.textContent?.trim())
      apartados.push({ titulo: el, nodos: [] });
    else (apartados.at(-1)?.nodos ?? antes).push(n);
  }
  const parteDe = (a: (typeof apartados)[number]): Parte => {
    const { titulo: suyo, cortado } = tituloQueCabe(enUnaLinea(a.titulo.textContent));
    return { titulo: suyo, contenido: htmlDe(cortado ? [a.titulo, ...a.nodos] : a.nodos).trim() };
  };
  const principio = htmlDe(antes).trim();
  if (!vacio(principio)) return { titulo, contenido: principio, partes: apartados.map(parteDe) };
  // Sin nada antes del primer título, el primer apartado es lo que se queda.
  const [primero, ...demas] = apartados;
  const queda = titulo.trim()
    ? { titulo, contenido: htmlDe([primero!.titulo, ...primero!.nodos]).trim() }
    : parteDe(primero!);
  return { ...queda, partes: demas.map(parteDe) };
}

// --- Casillas ---------------------------------------------------------------

/** Con más, no se ofrece: son cien notas nuevas de una vez. */
export const MAX_CASILLAS = 100;

/** Una fila de tarea por hacer y con algo escrito: su título y, si hace falta, su cuerpo. */
function tareaDeFila(fila: Element): Parte | null {
  const casilla = fila.querySelector('input[type=checkbox]');
  if (!casilla || casilla.hasAttribute('checked')) return null;
  const copia = fila.cloneNode(true) as Element;
  copia.querySelector('input[type=checkbox]')?.remove();
  const texto = enUnaLinea(copia.textContent);
  if (!texto) return null;
  const { titulo, cortado } = tituloQueCabe(texto);
  // El texto llano perdería el enlace o la imagen: la fila entera va también en el cuerpo.
  const entera = cortado || copia.querySelector('a, img') !== null;
  const dentro = copia.querySelector(':scope > span')?.innerHTML ?? copia.innerHTML;
  return { titulo, contenido: entera ? `<p>${dentro.trim()}</p>` : '' };
}

/** La nota sin sus casillas por hacer, y cada una de ellas como una tarea. */
export function casillasATareas(html: string): { contenido: string; tareas: Parte[] } {
  if (!html.includes('task-row')) return { contenido: html, tareas: [] };
  const caja = cajaDe(html);
  const tareas: Parte[] = [];
  for (const fila of caja.content.querySelectorAll('.task-row')) {
    const tarea = tareaDeFila(fila);
    if (!tarea) continue;
    tareas.push(tarea);
    fila.remove();
  }
  return tareas.length ? { contenido: caja.innerHTML, tareas } : { contenido: html, tareas };
}

// --- Adjuntos ---------------------------------------------------------------

/**
 * Qué adjuntos se van con cada parte: los que nombra (`adjunto:<id>`). En la original se
 * quedan los que ella aún nombra y los que no nombra nadie, que están en su lista.
 */
export function repartirAdjuntos<A extends { id: string }>(
  adjuntos: readonly A[],
  queda: string,
  partes: readonly string[],
): { quedan: A[]; van: A[][] } {
  const nombra = (html: string, a: A) => html.includes(`adjunto:${a.id}"`);
  const van = partes.map((p) => adjuntos.filter((a) => nombra(p, a)));
  const idos = new Set(van.flat().map((a) => a.id));
  return { quedan: adjuntos.filter((a) => !idos.has(a.id) || nombra(queda, a)), van };
}
