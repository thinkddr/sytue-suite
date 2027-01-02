/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La letra capital de un párrafo: la primera, a la altura de varios renglones, dentro del texto o en el
 * margen. Va como en Word, en un marco que flota delante del párrafo: un cuadro de texto (cuadros.ts) que
 * lo dice en `--sytue-capital: drop 3`. La gemela nativa es `apps/fyne/editor/docus/rico/capital.go`, con
 * los mismos vectores (`test/vectores/docus-capital.json`).
 */
import { placeCaretIn, rangoVivo, topChild } from './exec';

export type ModoDeCapital = 'drop' | 'margin';
export interface Capital {
  modo: ModoDeCapital;
  renglones: number;
}

export const RENGLONES_MIN = 2;
export const RENGLONES_MAX = 10;
const PROP = '--sytue-capital';
/** Lo que separa la letra del texto, en px. */
const AIRE = 6;
/** Lo que levanta una mayúscula en la letra de la suite, en partes de su cuerpo. */
const MAYUSCULA = 0.7;

/** Lo que dice ese marco, si es el de una letra capital. */
export function leerCapital(el: Element | null | undefined): Capital | null {
  if (!el?.hasAttribute('data-marco')) return null;
  const m = /--sytue-capital:\s*(drop|margin) (\d+)/.exec(el.getAttribute('style') ?? '');
  return m ? { modo: m[1] as ModoDeCapital, renglones: Number(m[2]) } : null;
}

/** El párrafo al que se le pone o que ya la lleva, también con el cursor en la propia letra. */
export function parrafoDeCapital(root: HTMLElement): HTMLElement | null {
  const r = rangoVivo();
  let el: Element | null = r && topChild(root, r.startContainer);
  if (leerCapital(el)) el = el!.nextElementSibling;
  return el?.tagName === 'P' ? (el as HTMLElement) : null;
}

/** Lo que mide la letra y su caja, en puntos: de lo alto de una mayúscula del primer renglón a la base del
 *  último, y todos los renglones que tapa. Los px de más bajarían también el siguiente. */
export function medidasDeCapital(
  cuerpo: number,
  renglon: number,
  renglones: number,
): { letra: number; caja: number } {
  const letra = ((renglones - 1) * renglon) / MAYUSCULA + cuerpo;
  return {
    letra: Math.round(letra * 0.75 * 2) / 2,
    caja: Math.round((renglones * renglon - 1) * 0.75 * 20) / 20,
  };
}

function primerTexto(p: Element): Text | null {
  let n: Node | null = p;
  while (n && !(n instanceof Text && n.data !== '')) {
    // Lo primero no es una letra: una imagen, un campo, un salto.
    if (
      n instanceof Element &&
      n !== p &&
      (!n.firstChild || n.matches('[contenteditable="false"]'))
    )
      return null;
    n = n instanceof Element ? n.firstChild : n.nextSibling;
  }
  return n;
}

/** Las del `style` que valen, como las escriben las dos aplicaciones. */
const declaraciones = (el: Element, vale: (d: string) => boolean): string =>
  (el.getAttribute('style') ?? '')
    .split(';')
    .map((d) => d.trim())
    .filter((d) => d !== '' && vale(d))
    .map((d) => `${d};`)
    .join('');

/** El elemento vacío, sin su tamaño de letra. */
function sinTamano(el: Element): HTMLElement {
  const copia = el.cloneNode(false) as HTMLElement;
  const css = declaraciones(copia, (d) => !/^font-size\s*:/i.test(d));
  if (css) copia.setAttribute('style', css);
  else copia.removeAttribute('style');
  return copia;
}

/** El formato de un texto dentro de su párrafo, menos su tamaño. */
function forma(t: Text): string {
  let s = '';
  for (let el = t.parentElement; el && el.tagName !== 'P'; el = el.parentElement)
    s += sinTamano(el).outerHTML;
  return s;
}

/** Devuelve al párrafo su letra capital, con su formato. */
export function quitarCapital(p: Element): boolean {
  const marco = p.previousElementSibling;
  if (!leerCapital(marco)) return false;
  const letra = primerTexto(marco!);
  const t = primerTexto(p);
  marco!.remove();
  if (!t && p.childNodes.length === 1 && p.firstChild!.nodeName === 'BR') p.firstChild!.remove();
  if (!letra) return true;
  const suyos = [...(letra.parentElement!.closest('p') ?? marco!).childNodes];
  if (t && suyos.length === 1 && forma(letra) === forma(t)) t.insertData(0, letra.data);
  else p.prepend(...suyos);
  return true;
}

function poner(p: HTMLElement, { modo, renglones }: Capital): boolean {
  const t = primerTexto(p);
  // Con la comilla o el signo que la abra, como Word.
  const inicial = t && /^\s*[\p{P}\p{S}]*[\p{L}\p{N}]\p{M}*/u.exec(t.data)?.[0];
  if (!t || !inicial) return false;
  const cs = getComputedStyle(p);
  const cuerpo = parseFloat(cs.fontSize) || 16;
  const alto = parseFloat(cs.lineHeight) || 1.5;
  const { letra, caja } = medidasDeCapital(
    cuerpo,
    cs.lineHeight.endsWith('px') ? alto : alto * cuerpo,
    renglones,
  );
  const suyo = document.createElement('p');
  const propio = declaraciones(p, (d) => /^(?:font-(?:family|weight|style)|color)\s*:/i.test(d));
  const alMargen = modo === 'margin' ? 'text-align:right;' : '';
  suyo.setAttribute('style', `${propio}${alMargen}font-size:${letra}pt;line-height:${caja}pt;`);
  // La letra se lleva el formato del tramo en el que estaba, menos su tamaño.
  const letras = inicial.trimStart();
  let dentro: Node = document.createTextNode(letras);
  for (let el = t.parentElement!; el !== p; el = el.parentElement!) {
    const copia = sinTamano(el);
    copia.append(dentro);
    dentro = copia;
  }
  suyo.append(dentro);
  const marco = document.createElement('div');
  marco.setAttribute('data-marco', '');
  const ancho = Math.ceil(letra / 0.75) * Array.from(letras).length;
  marco.setAttribute(
    'style',
    (modo === 'margin'
      ? `float:left;width:${ancho}px;margin-left:-${ancho + AIRE}px;margin-right:${AIRE}px;`
      : `float:left;margin-right:${AIRE}px;`) + `${PROP}:${modo} ${renglones};`,
  );
  marco.append(suyo);
  t.deleteData(0, inicial.length);
  for (let n: Node = t; n !== p && !n.textContent && !(n as Element).querySelector?.('img,br');) {
    const padre: Node = n.parentNode!;
    (n as ChildNode).remove();
    n = padre;
  }
  if (!p.firstChild) p.append(document.createElement('br'));
  p.before(marco);
  return true;
}

/** «none», «drop 3» o «margin 3». */
export function ordenDeCapital(root: HTMLElement, value: string): boolean {
  const p = parrafoDeCapital(root);
  const [modo, n = '3'] = value.split(' ');
  const renglones = Number(n);
  if (!p || !(renglones >= RENGLONES_MIN && renglones <= RENGLONES_MAX)) return false;
  const enLaLetra = !p.contains(rangoVivo()?.startContainer ?? null);
  const habia = quitarCapital(p);
  const puesta = (modo === 'drop' || modo === 'margin') && poner(p, { modo, renglones });
  if (habia && enLaLetra) placeCaretIn(p);
  return puesta || habia;
}
