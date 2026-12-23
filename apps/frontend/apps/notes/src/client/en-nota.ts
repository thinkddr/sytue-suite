/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que el editor y la lectura de una nota hacen sobre su DOM y que no es una
 * orden de edición: buscar dentro de la nota y plegar una lista.
 */
import { rangos } from '@sytue/i18n';

/**
 * Las coincidencias de `q` en el texto de `raiz`, como rangos del DOM, con la
 * regla de `rangos` de @sytue/i18n (sin acentos ni mayúsculas).
 * Con `mayusculas` («Coincidir mayúsculas»), la búsqueda es literal: distingue mayúsculas
 * y acentos, como el «Match case» de cualquier editor.
 * ponytail: se busca nodo de texto a nodo de texto, así que algo partido por el
 * formato («reu<b>nión</b>») no sale; unir los nodos es lo que toca si se echa en falta.
 */
export function coincidenciasEn(
  raiz: Node,
  q: string,
  opciones: { mayusculas?: boolean } = {},
): Range[] {
  const out: Range[] = [];
  if (!q.trim()) return out;
  const w = document.createTreeWalker(raiz, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) {
    const datos = (n as Text).data;
    for (const [a, b] of opciones.mayusculas ? exactos(datos, q) : rangos(datos, q)) {
      const r = document.createRange();
      r.setStart(n, a);
      r.setEnd(n, b);
      out.push(r);
    }
  }
  return out;
}

/** Dónde está `q` tal cual en `texto`, sin solaparse. */
function exactos(texto: string, q: string): [number, number][] {
  const out: [number, number][] = [];
  for (let i = texto.indexOf(q); i !== -1; i = texto.indexOf(q, i + q.length))
    out.push([i, i + q.length]);
  return out;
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
