/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El texto del folio, párrafo a párrafo, con dónde está cada letra: da igual que haya palabras en
 * negrita por medio. Lo usan la búsqueda con expresiones y la lectura en voz alta.
 */

export const PARRAFO = 'p,h1,h2,h3,h4,h5,h6,li,blockquote,td,th,div,section,nav,figcaption';

export interface Parrafo {
  /** Un salto de línea dentro de él es `\n`; el `<br>` que lo cierra no se ve, y no cuenta. */
  texto: string;
  piezas: { n: Text | Element; en: number; largo: number }[];
}

/** Los que tienen algo escrito, en su orden. `fuera` es un selector de lo que no se mira. */
export function* parrafosDe(root: HTMLElement, fuera = 'script,style'): Generator<Parrafo> {
  let bloque: Element | null = null;
  let p: Parrafo = { texto: '', piezas: [] };
  const cerrado = (): Parrafo => ({
    texto: p.texto.endsWith('\n') ? p.texto.slice(0, -1) : p.texto,
    piezas: p.piezas,
  });
  const pasea = document.createTreeWalker(root, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT);
  for (let n = pasea.nextNode(); n; n = pasea.nextNode()) {
    const trozo = n instanceof Text ? n.data : n.nodeName === 'BR' ? '\n' : '';
    if (!trozo || n.parentElement?.closest(fuera)) continue;
    const suyo = n.parentElement!.closest(PARRAFO);
    if (suyo !== bloque) {
      if (cerrado().texto) yield cerrado();
      p = { texto: '', piezas: [] };
    }
    bloque = suyo;
    p.piezas.push({ n: n as Text | Element, en: p.texto.length, largo: trozo.length });
    p.texto += trozo;
  }
  if (cerrado().texto) yield cerrado();
}

/** De la letra `desde` a la `hasta`, sin ella, que tienen que ser suyas. */
export function rangoDe(p: Parrafo, desde: number, hasta: number): Range {
  const a = p.piezas.find((x) => desde >= x.en && desde < x.en + x.largo)!;
  const b = p.piezas.find((x) => hasta > x.en && hasta <= x.en + x.largo)!;
  const range = document.createRange();
  if (a.n instanceof Text) range.setStart(a.n, desde - a.en);
  else range.setStartBefore(a.n);
  if (b.n instanceof Text) range.setEnd(b.n, hasta - b.en);
  else range.setEndAfter(b.n);
  return range;
}
