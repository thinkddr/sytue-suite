/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el editor y la lectura de una nota hacen sobre su DOM y que no es una
 * orden de edición: buscar dentro de la nota y plegar una lista.
 */
import { rangos } from '@sytue/i18n';

/** Un trozo de un nodo de texto, de `a` a `b`. */
export interface Tramo {
  nodo: Text;
  a: number;
  b: number;
}

/**
 * Dónde está `q` en el texto de `raiz`, con la regla de `rangos` de @sytue/i18n (sin acentos
 * ni mayúsculas). Se busca por renglones y no por nodos: lo partido por el formato
 * («reu<b>nión</b>») también sale, en un tramo por nodo. Es lo que hace `coincidenciasDoc`
 * en Fyne. Con `mayusculas` («Coincidir mayúsculas»), la búsqueda es literal: distingue
 * mayúsculas y acentos, como el «Match case» de cualquier editor.
 */
export function tramosDe(raiz: Node, q: string, mayusculas = false): Tramo[][] {
  if (!q.trim()) return [];
  return renglonesDe(raiz).flatMap((nodos) =>
    posicionesEn(nodos.map((n) => n.data).join(''), q, mayusculas).map(([a, b]) => {
      const tramos: Tramo[] = [];
      let desde = 0;
      for (const nodo of nodos) {
        const de = Math.max(a - desde, 0);
        const hasta = Math.min(b - desde, nodo.length);
        if (de < hasta) tramos.push({ nodo, a: de, b: hasta });
        desde += nodo.length;
      }
      return tramos;
    }),
  );
}

/** Los nodos de texto de `raiz`, juntos los que se leen seguidos: un bloque o un salto los separa. */
function renglonesDe(raiz: Node): Text[][] {
  const out: Text[][] = [];
  let bloque: Element | null | undefined;
  let seguido = false;
  const w = document.createTreeWalker(raiz, NodeFilter.SHOW_TEXT | NodeFilter.SHOW_ELEMENT);
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    if (n instanceof Element) {
      if (n.matches(`${BLOQUE_DE_TEXTO}, br, hr, img, input`)) seguido = false;
      continue;
    }
    const suyo = n.parentElement?.closest(BLOQUE_DE_TEXTO);
    if (seguido && suyo === bloque) out.at(-1)!.push(n as Text);
    else out.push([n as Text]);
    bloque = suyo;
    seguido = true;
  }
  return out;
}

/** Las coincidencias de `q` ({@link tramosDe}) como rangos del DOM. */
export function coincidenciasEn(
  raiz: Node,
  q: string,
  opciones: { mayusculas?: boolean } = {},
): Range[] {
  return tramosDe(raiz, q, opciones.mayusculas).map((tramos) => {
    const [de, hasta] = [tramos[0]!, tramos.at(-1)!];
    const r = document.createRange();
    r.setStart(de.nodo, de.a);
    r.setEnd(hasta.nodo, hasta.b);
    return r;
  });
}

/** Dónde está `q` en un texto llano, con la regla de {@link tramosDe}. */
export function posicionesEn(texto: string, q: string, mayusculas = false): [number, number][] {
  if (!q.trim()) return [];
  return mayusculas ? exactos(texto, q) : rangos(texto, q);
}

/** Dónde está `q` tal cual en `texto`, sin solaparse. */
function exactos(texto: string, q: string): [number, number][] {
  const out: [number, number][] = [];
  for (let i = texto.indexOf(q); i !== -1; i = texto.indexOf(q, i + q.length))
    out.push([i, i + q.length]);
  return out;
}

export const BLOQUE_DE_TEXTO =
  'p, div, h1, h2, h3, h4, h5, h6, li, blockquote, summary, td, th, ul, ol, table, details, pre';

/**
 * Lo escrito desde el principio del bloque hasta el cursor, o null si detrás del cursor
 * queda algo en ese bloque. Una sublista no es del renglón de su elemento, y la primera
 * línea de una nota puede ir suelta, sin su `<p>`: por eso se mira entre bloques hermanos.
 */
export function hastaElCursor(raiz: Node, nodo: Text, off: number): string | null {
  const dentro = nodo.parentElement?.closest(BLOQUE_DE_TEXTO);
  const bloque = dentro && raiz.contains(dentro) ? dentro : raiz;
  const esBloque = (n: Node) => n instanceof Element && n.matches(BLOQUE_DE_TEXTO);
  let hijo: Node = nodo;
  while (hijo.parentNode && hijo.parentNode !== bloque) hijo = hijo.parentNode;
  let desde = hijo;
  while (desde.previousSibling && !esBloque(desde.previousSibling)) desde = desde.previousSibling;
  let hasta = hijo;
  while (hasta.nextSibling && !esBloque(hasta.nextSibling)) hasta = hasta.nextSibling;
  const r = document.createRange();
  r.setStart(nodo, off);
  r.setEndAfter(hasta);
  if (
    r
      .toString()
      .replace(/\u200b/g, '')
      .trim()
  )
    return null;
  r.setStartBefore(desde);
  r.setEnd(nodo, off);
  return r.toString().replace(/\u200b/g, '');
}

/** La clase que marca un elemento de lista plegado. La deja pasar el saneador del servicio. */
export const CLASE_PLEGADA = 'plegada';

/**
 * El elemento de lista que se pliega desde `nodo`: el `<li>` que lo contiene, si
 * tiene una sublista —dentro, o justo detrás, que es como la anida `indent` en
 * Chromium—. Sin sublista no hay nada que plegar.
 */
export function liPlegable(nodo: Node | null): HTMLLIElement | null {
  const el = nodo?.nodeType === Node.TEXT_NODE ? nodo.parentElement : (nodo as Element | null);
  const li = el?.closest('li') ?? null;
  if (!li) return null;
  const sub = li.querySelector(':scope > ul, :scope > ol');
  const siguiente = li.nextElementSibling;
  return sub || (siguiente && /^(UL|OL)$/.test(siguiente.tagName)) ? li : null;
}

/**
 * El HTML de una nota con el `n`-ésimo `<li>` plegado o desplegado. Es lo que
 * hace pulsar la viñeta en la lectura: el plegado se guarda con la nota
 * y se ve igual en la web y en el escritorio.
 */
export function alternarPlegado(html: string, n: number): string {
  // Un `<template>` y no un `div`: su contenido es inerte, no carga imágenes.
  const caja = document.createElement('template');
  caja.innerHTML = html;
  const li = caja.content.querySelectorAll('li')[n];
  if (!li) return html;
  li.classList.toggle(CLASE_PLEGADA);
  if (li.classList.length === 0) li.removeAttribute('class');
  return caja.innerHTML;
}

/**
 * El HTML de una nota con su `n`-ésima casilla marcada o desmarcada: marcar una tarea del
 * cuerpo mientras se lee, sin abrir el editor (Fyne: `Documento.MarcarTarea`).
 */
export function alternarCasilla(html: string, n: number): string {
  const caja = document.createElement('template');
  caja.innerHTML = html;
  const casilla = caja.content.querySelectorAll('input[type=checkbox]')[n];
  if (!casilla || casilla.hasAttribute('disabled')) return html;
  casilla.toggleAttribute('checked');
  return caja.innerHTML;
}

/**
 * Los trozos de texto que hay dentro de `rango`, uno por nodo: lo que se sustituye trozo a
 * trozo conserva el formato que lleve cada uno.
 */
export function trozosDe(rango: Range): Range[] {
  const raiz = rango.commonAncestorContainer;
  const nodos: Text[] = [];
  if (raiz.nodeType === Node.TEXT_NODE) nodos.push(raiz as Text);
  else {
    const w = document.createTreeWalker(raiz, NodeFilter.SHOW_TEXT);
    for (let n = w.nextNode(); n; n = w.nextNode())
      if (rango.intersectsNode(n)) nodos.push(n as Text);
  }
  return nodos.flatMap((n) => {
    const r = document.createRange();
    r.setStart(n, n === rango.startContainer ? rango.startOffset : 0);
    r.setEnd(n, n === rango.endContainer ? rango.endOffset : n.length);
    return r.collapsed ? [] : [r];
  });
}
