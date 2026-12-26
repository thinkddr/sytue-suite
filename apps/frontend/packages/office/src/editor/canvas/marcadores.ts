/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Marcadores y destinos internos. Un marcador es el `id` de su párrafo o título: es lo que
 * entiende cualquier navegador, y un enlace a él es un `<a href="#nombre">` corriente. Los
 * ids que pone el propio editor (`h-3` del índice, `cap-2` de una leyenda, las notas) no son
 * marcadores de nadie y no salen en la lista.
 */
const DEL_EDITOR = /^(?:h|cap|fn|fnref|en|enref)-\d+$/;
const NOMBRE = /^\p{L}[\p{L}\p{N}_]{0,39}$/u;
const DONDE = 'p[id],h1[id],h2[id],h3[id],h4[id],h5[id],h6[id],li[id],blockquote[id]';
const GENERADO = 'nav,section[data-footnotes],section[data-endnotes],section[data-index]';

/** El nombre como se guarda («mi punto» → «mi_punto»), o null si no vale. Es el de Word. */
export function nombreDeMarcador(v: string): string | null {
  const n = v.trim().replace(/\s+/g, '_');
  return NOMBRE.test(n) ? n : null;
}

export const esMarcador = (id: string): boolean => NOMBRE.test(id) && !DEL_EDITOR.test(id);

export interface Destino {
  /** '' si el título aún no tiene id: se le da al enlazarlo. */
  id: string;
  texto: string;
  /** 0, un marcador; 1…6, el nivel del título. */
  nivel: number;
  el: HTMLElement;
}

const textoDe = (el: Element): string => (el.textContent ?? '').replace(/\s+/g, ' ').trim();

export function marcadores(root: HTMLElement): Destino[] {
  return Array.from(root.querySelectorAll<HTMLElement>(DONDE))
    .filter((el) => esMarcador(el.id) && !el.closest(GENERADO))
    .map((el) => ({ id: el.id, texto: textoDe(el), nivel: 0, el }));
}

/** A dónde puede apuntar un enlace interno: los marcadores y los títulos con texto. */
export function destinos(root: HTMLElement): Destino[] {
  const titulos = Array.from(root.querySelectorAll<HTMLElement>('h1,h2,h3,h4,h5,h6'))
    .filter((el) => !el.closest(GENERADO) && textoDe(el) !== '')
    .map((el) => ({ id: el.id, texto: textoDe(el), nivel: Number(el.tagName[1]), el }));
  return [...marcadores(root), ...titulos];
}

/** El siguiente `h-<n>` libre, el de los títulos del índice. */
export function idDeTitulo(root: HTMLElement, titulo: HTMLElement): string {
  if (!titulo.id) {
    let n = 0;
    do n += 1;
    while (root.querySelector(`[id="h-${n}"]`) !== null);
    titulo.id = `h-${n}`;
  }
  return titulo.id;
}
