/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El estilo del texto de una caja para «Copiar formato»: se lleva el de la primera letra
 * —fuente, tamaño, color, resaltado, negrita, cursiva, subrayado, tachado, alineación,
 * interlineado y estilo de párrafo— y se pone en todo el texto de la otra caja, como hace
 * la brocha de PowerPoint con un objeto entero. Los enlaces, las listas y las tablas de la
 * caja de destino se quedan.
 *
 * Trabaja sobre un `<template>`: no se ejecuta ni se pinta nada. Fyne hace lo mismo sobre
 * el modelo de sus párrafos (`apps/fyne/diapos/pincel.go`).
 */
import { cssDeRaya, leerRaya } from '../rayas';
import type { EstiloDeTexto } from './estilo';

const LETRA = [
  'color',
  'background-color',
  'font-family',
  'font-size',
  'font-weight',
  'font-style',
  'text-decoration-line',
] as const;
const BLOQUE = ['text-align', 'line-height'] as const;
/** Etiquetas que solo dan estilo, y lo que quieren decir. */
const MARCAS: Readonly<Record<string, [(typeof LETRA)[number], string]>> = {
  B: ['font-weight', 'bold'],
  STRONG: ['font-weight', 'bold'],
  I: ['font-style', 'italic'],
  EM: ['font-style', 'italic'],
  U: ['text-decoration-line', 'underline'],
  S: ['text-decoration-line', 'line-through'],
  STRIKE: ['text-decoration-line', 'line-through'],
  DEL: ['text-decoration-line', 'line-through'],
};
/** La línea de cada etiqueta que, en lo copiado, va aparte con su raya. */
const LINEA_DE = { u: 'underline', s: 'line-through' } as const;
const RAYA = ['text-decoration-style', 'text-decoration-color', 'text-decoration-thickness'];
/** Tamaños de `<font size>`, los que escribe el navegador sin `styleWithCSS`. */
const TALLAS = ['x-small', 'small', 'medium', 'large', 'x-large', 'xx-large', 'xxx-large'];
const PARRAFOS = 'p,h1,h2,h3,h4,h5,h6,blockquote,div,li,td,th';
/** Los estilos de párrafo que se cambian de uno a otro. */
const ESTILOS = /^(?:P|H[1-6]|BLOCKQUOTE)$/;

function plantilla(html: string): DocumentFragment {
  const t = document.createElement('template');
  t.innerHTML = html;
  return t.content;
}

function textos(raiz: Node): Text[] {
  const out: Text[] = [];
  const w = document.createTreeWalker(raiz, NodeFilter.SHOW_TEXT);
  for (let n = w.nextNode(); n; n = w.nextNode()) if ((n as Text).data.trim()) out.push(n as Text);
  return out;
}

/** El estilo del texto de una caja: el de su primera letra. */
export function estiloDelTexto(html: string): EstiloDeTexto | undefined {
  const primero = textos(plantilla(html))[0];
  if (!primero) return undefined;
  const letra: Record<string, string> = {};
  const bloque: Record<string, string> = {};
  const lineas = new Set<string>();
  // De dentro afuera: gana lo más cercano a la letra.
  for (let e = primero.parentElement; e; e = e.parentElement) {
    const marca = MARCAS[e.tagName];
    const deco = `${e.style.getPropertyValue('text-decoration-line') || e.style.textDecoration} ${marca?.[1] ?? ''}`;
    for (const [cual, l] of Object.entries(LINEA_DE)) {
      if (!deco.includes(l) || lineas.has(l)) continue;
      lineas.add(l);
      const raya = cssDeRaya(leerRaya(e.getAttribute('style') ?? ''));
      if (raya) letra[cual] = raya;
    }
    for (const k of LETRA) {
      const v = k === 'text-decoration-line' ? '' : e.style.getPropertyValue(k);
      if (v && letra[k] === undefined) letra[k] = v;
    }
    if (marca && marca[0] !== 'text-decoration-line' && letra[marca[0]] === undefined)
      letra[marca[0]] = marca[1];
    if (e.tagName === 'FONT') {
      const talla = TALLAS[Number(e.getAttribute('size')) - 1];
      if (talla) letra['font-size'] ??= talla;
      const color = e.getAttribute('color');
      if (color) letra['color'] ??= color;
      const face = e.getAttribute('face');
      if (face) letra['font-family'] ??= face;
    }
    if (e.matches(PARRAFOS)) {
      for (const k of BLOQUE) {
        const v = e.style.getPropertyValue(k);
        if (v && bloque[k] === undefined) bloque[k] = v;
      }
      if (ESTILOS.test(e.tagName) && bloque['etiqueta'] === undefined)
        bloque['etiqueta'] = e.tagName.toLowerCase();
    }
  }
  if (lineas.size > 0) letra['text-decoration-line'] = [...lineas].sort().reverse().join(' ');
  return { bloque, letra };
}

/** Pone `estilo` en todo el texto de `html`. Lo que no lleva el origen se quita. */
export function conEstiloDeTexto(html: string, estilo: EstiloDeTexto): string {
  const raiz = plantilla(html);
  for (const e of Array.from(raiz.querySelectorAll<HTMLElement>('*'))) {
    for (const k of [...LETRA, ...RAYA, 'text-decoration']) e.style.removeProperty(k);
    if (!e.getAttribute('style')) e.removeAttribute('style');
    // Las etiquetas que solo daban estilo se van; las demás (enlaces, listas) se quedan.
    const suelta =
      MARCAS[e.tagName] !== undefined ||
      e.tagName === 'FONT' ||
      (e.tagName === 'SPAN' && e.attributes.length === 0);
    if (suelta) e.replaceWith(...Array.from(e.childNodes));
  }
  const { etiqueta, ...delBloque } = estilo.bloque;
  for (const p of Array.from(raiz.querySelectorAll<HTMLElement>(PARRAFOS))) {
    let destino = p;
    if (etiqueta && ESTILOS.test(p.tagName) && p.tagName !== etiqueta.toUpperCase()) {
      destino = document.createElement(etiqueta);
      for (const a of Array.from(p.attributes)) destino.setAttribute(a.name, a.value);
      destino.append(...Array.from(p.childNodes));
      p.replaceWith(destino);
    }
    for (const k of BLOQUE) {
      const v = delBloque[k];
      if (v) destino.style.setProperty(k, v);
      else destino.style.removeProperty(k);
    }
    if (!destino.getAttribute('style')) destino.removeAttribute('style');
  }
  const claves = Object.entries(estilo.letra);
  if (claves.length > 0)
    for (const n of textos(raiz)) {
      const span = document.createElement('span');
      n.replaceWith(span);
      for (const [k, v] of claves) if (!(k in LINEA_DE)) span.style.setProperty(k, v);
      let dentro: HTMLElement = span;
      for (const [cual, linea] of Object.entries(LINEA_DE)) {
        const raya = estilo.letra[cual];
        if (!raya) continue;
        // Su raya solo manda en un elemento suyo.
        const resto = span.style.getPropertyValue('text-decoration-line').replace(linea, '').trim();
        if (resto) span.style.setProperty('text-decoration-line', resto);
        else span.style.removeProperty('text-decoration-line');
        const suyo = document.createElement(cual);
        suyo.setAttribute('style', raya);
        dentro.append(suyo);
        dentro = suyo;
      }
      dentro.append(n);
    }
  const caja = document.createElement('div');
  caja.append(raiz);
  return caja.innerHTML;
}
