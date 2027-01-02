/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cambios de FORMATO con el control de cambios encendido: el bloque guarda cómo era en
 * `data-track-antes`, la misma marca que deja la comparación de documentos. Gemelo de
 * `formato_rastreado.go`, con los mismos vectores (`docus-formato-rastreado.json`).
 *
 * La marca se pone a mano, después de que el comando cambie el folio: el historial del navegador no
 * la conoce. Por eso, al deshacer o rehacer, `repasarFormatos` la quita del bloque que vuelve a estar
 * como era y se la devuelve al que deja de estarlo.
 */
import { bloqueDeAntes, marcarAntes, podar, type TrackAuthor } from '../trackchanges';
import { INSERTADO, sinMarca } from '../trackhojas';
import { sinTabulaciones } from './tabulaciones';

/** Los bloques que se marcan. */
const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,blockquote,li,td,th';

/** Junta los bloques que pueden ocupar el sitio de otro: un elemento de una lista, solo el de otro, y una
 *  celda, el de otra; '' si no es de los que se marcan. */
function clase(el: Element): string {
  if (!el.matches(BLOQUE)) return '';
  if (el.matches('td,th')) return 'td';
  return el.matches('li') ? 'li' : 'p';
}

/** Cuánto puede ocupar el bloque de antes en su atributo. Es `maxAntes` de comparar.go. */
const MAX_ANTES = 64 << 10;

/** El HTML del bloque sin su marca ni lo que el editor le añade para pintarlo. */
function limpio(el: Element, entero = true): string {
  const c = el.cloneNode(entero) as Element;
  sinMarca(c);
  if (c.getAttribute('style') === '') c.removeAttribute('style'); // lo deja el navegador al deshacer
  sinTabulaciones(c);
  return c.outerHTML;
}

/** El bloque sin lo que no cuenta como un cambio de su formato: los bloques de dentro, que llevan su
 *  marca, y el texto insertado y sin aceptar, que ya es un cambio. */
function formaPropia(el: Element): string {
  const c = el.cloneNode(true) as Element;
  c.querySelectorAll(BLOQUE).forEach((b) => b.replaceWith(document.createComment('')));
  c.querySelectorAll(INSERTADO).forEach((i) => {
    const padre = i.parentElement;
    i.remove();
    if (padre !== c) podar(padre);
  });
  return limpio(c);
}

/** Lo que llevaba cada bloque marcado, por si el navegador rehace el cambio. */
let puestas = new WeakMap<Element, { antes: string; autor: TrackAuthor; ts: number }>();
let hay = false;

function marcar(antes: Element, despues: HTMLElement, autor: TrackAuthor, ts: number): void {
  let era = antes.getAttribute('data-track-antes');
  if (!era) {
    era = limpio(antes);
    if (era.length > MAX_ANTES) era = limpio(antes, false); // vuelve solo lo del párrafo
  }
  puestas.set(despues, { antes: era, autor, ts });
  hay = true;
  sinMarca(despues);
  if (!esComoEra(despues, era)) marcarAntes(despues, era, autor, ts);
}

const esComoEra = (el: Element, antes: string): boolean => {
  const viejo = bloqueDeAntes(antes);
  return viejo !== null && limpio(viejo) === limpio(el);
};

/**
 * Marca en `despues`, que es `antes` con otro formato, cada bloque al que le ha cambiado. El que vuelve
 * a estar como antes de la primera marca se queda sin ella. Lo que además ha cambiado de texto no se
 * marca: rechazarlo no lo devolvería.
 */
export function rastrearFormato(
  antes: Element,
  despues: Element,
  autor: TrackAuthor,
  ts: number,
): void {
  if (antes.isEqualNode(despues) || despues.hasAttribute('data-track-nodo')) return;
  if (
    despues instanceof HTMLElement &&
    clase(antes) !== '' &&
    clase(antes) === clase(despues) &&
    antes.textContent === despues.textContent &&
    formaPropia(antes) !== formaPropia(despues)
  )
    marcar(antes, despues, autor, ts);
  if (antes.childNodes.length !== despues.childNodes.length) return;
  antes.childNodes.forEach((h, i) => {
    const k = despues.childNodes[i];
    if (h instanceof Element && k instanceof Element) rastrearFormato(h, k, autor, ts);
  });
}

/** Quita la marca de los bloques que ya están como eran. */
export function quitarSobrantes(root: HTMLElement): void {
  if (!hay) return;
  root.querySelectorAll('[data-track-antes]').forEach((el) => {
    if (esComoEra(el, el.getAttribute('data-track-antes') ?? '')) sinMarca(el);
  });
}

/** Tras deshacer o rehacer con el navegador, deja cada marca como corresponde a lo que hay. */
export function repasarFormatos(root: HTMLElement): void {
  if (!hay) return;
  quitarSobrantes(root);
  root.querySelectorAll<HTMLElement>(BLOQUE).forEach((el) => {
    const p = puestas.get(el);
    if (
      p &&
      !esComoEra(el, p.antes) &&
      !el.closest('[data-track-nodo]') &&
      !el.hasAttribute('data-track-antes') &&
      bloqueDeAntes(p.antes)?.textContent === el.textContent
    )
      marcarAntes(el, p.antes, p.autor, p.ts);
  });
}

/** Con otro documento, o tras aceptarlas o rechazarlas, las de antes no valen. */
export function olvidarFormatos(): void {
  puestas = new WeakMap();
  hay = false;
}
