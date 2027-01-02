/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La sangría de un párrafo es su `margin-left`, como la de Word y la de la app nativa. Los documentos
 * escritos antes llevan además la de `execCommand('indent')`, que mete los párrafos en
 * `<blockquote style="margin: 0 0 0 40px; border: none; padding: 0px;">`: eso no es una cita. Se lee como
 * el margen que es, y al cambiar la sangría de uno se deshace. Gemelo de `sangria.go`, con los vectores
 * de `docus-sangria.json`.
 */
import { pxDeLargo } from '../estilosPropios';
import { extremos, reponer } from './historia';
import { cambiarNivel } from './nivelDeLista';

/** Lo que mueve cada pulsación de «Aumentar sangría», en px. */
const PASO = 40;

const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,blockquote,li,td,th,ul,ol,table,div,hr';
const MARCA = /^data-(track-|author|ts$)/;

const propia = (el: HTMLElement): number => pxDeLargo(el.style.marginLeft) ?? 0;

/** El margen, en px, de un <blockquote> de los que mete el navegador para sangrar; 0 si no lo es. */
function deCita(el: HTMLElement): number {
  const suyo = el.tagName === 'BLOCKQUOTE' ? (el.getAttribute('style') ?? '') : '';
  return /(^|;)\s*border\s*:\s*none\s*(;|$)/i.test(suyo) ? propia(el) : 0;
}

/** Las que un bloque tiene por encima, de dentro afuera. */
function citasDe(bloque: HTMLElement, root: HTMLElement): HTMLElement[] {
  const out: HTMLElement[] = [];
  for (let el = bloque.parentElement; el && el !== root; el = el.parentElement)
    if (deCita(el) > 0) out.push(el);
  return out;
}

/** Lo que sangran a un bloque las del navegador. */
export const margenDeCitas = (bloque: HTMLElement, root: HTMLElement): number =>
  citasDe(bloque, root).reduce((px, c) => px + deCita(c), 0);

/** La sangría izquierda de un bloque, en px. */
export const margenIzquierdo = (bloque: HTMLElement, root: HTMLElement): number =>
  propia(bloque) + margenDeCitas(bloque, root);

const parrafo = (px: number): HTMLElement => {
  const p = document.createElement('p');
  if (px > 0) p.style.marginLeft = `${px}px`;
  return p;
};

function desarmarCita(cita: HTMLElement): void {
  const px = deCita(cita);
  const hijos = Array.from(cita.childNodes);
  let suelto: HTMLElement | null = null; // el párrafo de lo que va sin bloque
  for (const h of hijos) {
    if (h instanceof HTMLElement && h.matches(BLOQUE)) {
      suelto = null;
      h.style.marginLeft = `${propia(h) + px}px`;
      if (hijos.length === 1) copiarMarca(cita, h);
      cita.before(h);
      continue;
    }
    if (!suelto) {
      if (h instanceof Text && h.data.trim() === '') continue;
      suelto = parrafo(px);
      cita.before(suelto);
    }
    suelto.append(h);
  }
  if (suelto && suelto.childNodes.length === hijos.length) copiarMarca(cita, suelto);
  cita.remove();
}

/** La marca del control de cambios de la cita pasa a lo que queda de ella. */
function copiarMarca(de: Element, a: Element): void {
  const suyas = Array.from(de.attributes).filter((x) => MARCA.test(x.name));
  for (const x of suyas) a.setAttribute(x.name, x.value);
}

/** Deja el bloque listo para llevar él su sangría: fuera de las del navegador y, si es el texto suelto de
 *  una celda o de una de esas, en su párrafo. Conserva la selección. */
export function conSangriaPropia(bloque: HTMLElement, root: HTMLElement): HTMLElement {
  const sel = extremos(root);
  let el = bloque;
  if (deCita(el) > 0 || el.matches('td,th')) {
    const primero = el.firstChild;
    if (el.matches('td,th')) {
      const p = parrafo(0);
      p.append(...el.childNodes);
      el.append(p);
      el = p;
    } else {
      desarmarCita(el);
      el = primero?.parentElement ?? root;
    }
  }
  citasDe(el, root).forEach(desarmarCita);
  reponer(root, sel);
  return el;
}

/** Si lo elegido coge el texto del bloque, y no solo el de los que lleva dentro. */
function cogeLoSuyo(bloque: HTMLElement, rango: Range): boolean {
  if (rango.collapsed || !bloque.querySelector(BLOQUE)) return true;
  return Array.from(bloque.childNodes).some(
    (n) =>
      !(n instanceof HTMLElement && n.matches(BLOQUE)) &&
      n.textContent?.trim() !== '' &&
      rango.intersectsNode(n),
  );
}

/** «Aumentar» o «Disminuir sangría» en los bloques elegidos: un elemento de una lista cambia de nivel, y
 *  un párrafo mueve su margen. Dice si ha cambiado algo. */
export function sangrar(
  bloques: readonly HTMLElement[],
  mas: boolean,
  rango: Range,
  root: HTMLElement,
): boolean {
  const suyos = bloques.filter((b) => cogeLoSuyo(b, rango));
  const enLista = (b: HTMLElement): HTMLElement | null => b.closest('ul>li,ol>li');
  const cambian = suyos
    .filter((b) => !enLista(b))
    .map((b) => ({ b, de: margenIzquierdo(b, root) }))
    .filter(({ de }) => mas || de > 0);
  const sel = extremos(root);
  let niveles = 0;
  for (const li of new Set(suyos.map(enLista))) if (li && cambiarNivel(li, mas, root)) niveles += 1;
  reponer(root, sel);
  for (const { b, de } of cambian) {
    const px = Math.max(0, de + (mas ? PASO : -PASO));
    const el = conSangriaPropia(b, root);
    el.style.marginLeft = px > 0 ? `${px}px` : '';
    if (el.getAttribute('style') === '') el.removeAttribute('style');
  }
  return cambian.length + niveles > 0;
}
