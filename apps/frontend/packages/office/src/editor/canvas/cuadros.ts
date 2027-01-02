/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los cuadros de texto de Docus: un `<div data-marco>` con sus párrafos, que flota a un lado de los de
 * debajo o va centrado en su renglón. Es el mismo bloque con el que entran los marcos y los cuadros de
 * un fichero de Word (`nucleo/office/model/import_docx_marcos.go`), así que esos también se cambian y
 * se quitan aquí. El gemelo de la app nativa es `apps/fyne/editor/docus/rico/cuadros.go`, con los
 * mismos vectores (`test/vectores/docus-cuadro-texto.json`).
 */
import type { EditorCommand } from '../types';
import { leerCapital, ordenDeCapital, quitarCapital } from './capital';
import { claseDe, MARCA } from './secciones';
import { closestInRoot, dispatchInput, placeCaretIn, rangoVivo, topChild } from './exec';
import { conDeshacer } from './historia';
import { conservandoSeleccion } from './ordenes';

export const MARCO = '[data-marco]';

export type Lado = 'left' | 'center' | 'right';

export interface Cuadro {
  lado: Lado;
  /** En px; 0 si va con lo que mida. */
  ancho: number;
  fondo: string;
  /** El color del borde; '' sin él. */
  borde: string;
}

/** Lo que separa el cuadro del texto que lo rodea, en px. */
const AIRE = 16;
const RELLENO = '8px 10px';
export const ANCHO_MIN = 48;
export const ANCHO_MAX = 1600;
/** Lo más que se separa de su margen y lo más que baja desde el párrafo al que va, en px: más abajo, los
 *  dos no caben en la misma página. Los de un fichero, igual (`bajadaMax` en `import_docx_marcos.go`). */
export const SEPARA_MAX = ANCHO_MAX;
export const BAJADA_MAX = 900;
const NUEVO =
  `float:right;width:240px;margin-left:${AIRE}px;margin-bottom:8px;` +
  `border:1px solid #64748b;padding:${RELLENO};`;

/** Lo que se puede meter en un cuadro: ni lo que es de la página ni otro envoltorio. */
export const CABE = /^(?:P|H[1-6]|BLOCKQUOTE|UL|OL|TABLE|FIGURE|HR)$/;

const declaraciones = (el: Element): Map<string, string> =>
  new Map(
    (el.getAttribute('style') ?? '').split(';').flatMap((d): [string, string][] => {
      const i = d.indexOf(':');
      return i > 0 ? [[d.slice(0, i).trim().toLowerCase(), d.slice(i + 1).trim()]] : [];
    }),
  );

const escribir = (el: Element, css: Map<string, string>): void =>
  el.setAttribute('style', Array.from(css, ([k, v]) => `${k}:${v};`).join(''));

export function leerCuadro(el: Element): Cuadro {
  const css = declaraciones(el);
  const flota = css.get('float');
  return {
    lado:
      flota === 'right'
        ? 'right'
        : flota !== 'left' && css.get('margin-left') === 'auto'
          ? 'center'
          : 'left',
    ancho: Math.round(parseFloat(css.get('width') ?? '')) || 0,
    fondo: css.get('background-color') ?? '',
    borde: /(#[\da-f]{3,8}|rgba?\([^)]*\))/i.exec(css.get('border') ?? '')?.[0] ?? '',
  };
}

/** El cuadro en el que está el cursor. */
export const cuadroDelCursor = (): HTMLElement | null =>
  closestInRoot(rangoVivo()?.startContainer, MARCO);

/** Cómo es el cuadro del cursor, en una cadena: si cambia, la cinta se pinta de nuevo. '' fuera de uno. */
export const huellaDeCuadro = (): string => {
  const el = cuadroDelCursor();
  return el ? `|${el.getAttribute('style') ?? ''}` : '';
};

/** Pone el cuadro a ese lado: flotando, a `separa` px de su margen, o centrado en su renglón, que no se
 *  rodea. */
function ponerLado(css: Map<string, string>, lado: Lado, separa = 0): Map<string, string> {
  const out = new Map<string, string>();
  const suyo = separa ? `${separa}px` : '';
  const margen = (de: Lado): string =>
    lado === 'center' ? 'auto' : de === lado ? suyo : `${AIRE}px`;
  if (lado !== 'center') out.set('float', lado);
  const ancho = css.get('width');
  if (ancho) out.set('width', ancho);
  if (margen('left')) out.set('margin-left', margen('left'));
  if (margen('right')) out.set('margin-right', margen('right'));
  const baja = css.get('margin-top');
  if (baja) out.set('margin-top', baja);
  for (const [k, v] of css)
    if (!/^(?:float|width|margin-(?:left|right|top))$/.test(k)) out.set(k, v);
  return out;
}

/** Con borde o fondo, el texto no va pegado al canto; sin ninguno, vuelve a su sitio. */
function ajustarRelleno(css: Map<string, string>): void {
  if (!css.has('border') && !css.has('background-color')) css.delete('padding');
  else if (!css.has('padding')) css.set('padding', RELLENO);
}

/**
 * Lleva el cuadro delante del bloque `ante` del folio, contados con él, a `separa` px de ese margen y
 * `baja` px por debajo de donde empieza el bloque: «ante,lado,separa,baja».
 */
function mover(root: HTMLElement, value: string): boolean {
  const el = cuadroDelCursor();
  const [n = '', lado = '', ...px] = value.split(',');
  const ancla = root.children[Number(n || NaN)];
  const [separa = NaN, baja = NaN] = px.map((v) => Math.round(Number(v || NaN)));
  if (
    !el ||
    el.parentElement !== root ||
    !ancla ||
    (lado !== 'left' && lado !== 'right') ||
    !(separa >= 0 && separa <= SEPARA_MAX && baja >= 0 && baja <= BAJADA_MAX) ||
    (ancla !== el && !CABE.test(ancla.tagName))
  )
    return false;
  const css = declaraciones(el);
  css.set('margin-top', baja ? `${baja}px` : '');
  escribir(el, ponerLado(css, lado, separa));
  if (ancla !== el && ancla !== el.nextElementSibling) conservandoSeleccion(() => ancla.before(el));
  return true;
}

function cambiar(command: EditorCommand, value: string): boolean {
  const el = cuadroDelCursor();
  if (!el) return false;
  const css = declaraciones(el);
  const quitar = !value || value === 'transparent';
  switch (command) {
    case 'textBoxAlign':
      if (value !== 'left' && value !== 'center' && value !== 'right') return false;
      escribir(el, ponerLado(css, value));
      return true;
    case 'textBoxWidth': {
      const n = Math.round(Number(value));
      if (!Number.isFinite(n) || n < ANCHO_MIN || n > ANCHO_MAX) return false;
      css.set('width', `${n}px`);
      break;
    }
    case 'textBoxFill':
      if (quitar) css.delete('background-color');
      else css.set('background-color', value);
      ajustarRelleno(css);
      break;
    default: // 'textBoxBorder'
      if (quitar) css.delete('border');
      else css.set('border', `1px solid ${value}`);
      ajustarRelleno(css);
  }
  escribir(el, css);
  return true;
}

/**
 * Pone un cuadro delante del párrafo del cursor o, con varios elegidos, alrededor de ellos. No se mete
 * uno dentro de otro, ni en un encabezado: ahí va al principio del texto.
 */
function insertar(root: HTMLElement): boolean {
  const r = rangoVivo();
  if (cuadroDelCursor()) return false;
  const cuadro = document.createElement('div');
  cuadro.setAttribute('data-marco', '');
  cuadro.setAttribute('style', NUEVO);
  let a = r ? topChild(root, r.startContainer) : null;
  const z = r ? topChild(root, r.endContainer) : null;
  if (r && !r.collapsed && a && z) {
    const elegidos: Element[] = [];
    for (let el: Element | null = a; el; el = el === z ? null : el.nextElementSibling)
      elegidos.push(el);
    if (!elegidos.every((el) => CABE.test(el.tagName))) return false;
    a.before(cuadro);
    conservandoSeleccion(() => cuadro.append(...elegidos));
    // Tras el cuadro tiene que haber donde seguir escribiendo.
    if (!cuadro.nextElementSibling || !CABE.test(cuadro.nextElementSibling.tagName))
      cuadro.after(parrafoVacio());
    return true;
  }
  while (a && claseDe(a)) a = a.nextElementSibling as HTMLElement | null;
  cuadro.append(parrafoVacio());
  if (a) a.before(cuadro);
  else root.append(cuadro, parrafoVacio());
  placeCaretIn(cuadro.firstElementChild);
  return true;
}

function parrafoVacio(): HTMLElement {
  const p = document.createElement('p');
  p.append(document.createElement('br'));
  return p;
}

/** Quita el cuadro y deja su texto donde estaba; sin texto, se va entero. */
function quitar(root: HTMLElement): boolean {
  const el = cuadroDelCursor();
  if (!el) return false;
  if (leerCapital(el) && ordenDeCapital(root, 'none')) return true;
  if (vacio(el)) placeCaretIn(el.nextElementSibling ?? el.previousElementSibling);
  else conservandoSeleccion(() => el.before(...el.childNodes));
  el.remove();
  return true;
}

export function ordenDeCuadro(root: HTMLElement, command: EditorCommand, value: string): boolean {
  if (command === 'insertTextBox') return insertar(root);
  if (command === 'textBoxRemove') return quitar(root);
  if (command === 'textBoxMove') return mover(root, value);
  return cambiar(command, value);
}

/* ---------- Borrar junto a un cuadro ---------- */

const OBJETO = 'img,svg,hr,table,figure,[data-eq]';
const vacio = (el: Element): boolean => !el.textContent && !el.querySelector(OBJETO);
const DE_TEXTO = /^(?:P|H[1-6]|BLOCKQUOTE)$/;

/** ¿Está el cursor en ese canto de `el`? */
function enElCanto(r: Range, el: Element, atras: boolean): boolean {
  const resto = document.createRange();
  resto.selectNodeContents(el);
  if (atras) resto.setEnd(r.startContainer, r.startOffset);
  else resto.setStart(r.startContainer, r.startOffset);
  return resto.toString() === '' && !resto.cloneContents().querySelector(OBJETO);
}

/**
 * Retroceso y Suprimir en el borde de un cuadro. Su texto no se mezcla con el de fuera: desde dentro la
 * tecla no hace nada —o quita el cuadro, si está vacío—, y desde fuera junta los dos párrafos entre los
 * que está, que son vecinos en el texto. Devuelve si la tecla ya está atendida.
 */
export function borrarJuntoACuadro(root: HTMLElement, atras: boolean): boolean {
  const r = rangoVivo();
  if (!r?.collapsed) return false;
  const dentro = closestInRoot(r.startContainer, MARCO);
  if (dentro) {
    if (!enElCanto(r, dentro, atras)) return false;
    if (vacio(dentro)) {
      conDeshacer(root, () => {
        quitar(root);
        dispatchInput();
      });
    }
    return true;
  }
  const bloque = topChild(root, r.startContainer);
  if (!bloque || claseDe(bloque) || !enElCanto(r, bloque, atras)) return false;
  const vecino = (el: Element): Element | null =>
    atras ? el.previousElementSibling : el.nextElementSibling;
  let v = vecino(bloque);
  if (!v?.matches(MARCO)) return false;
  // Delante de lo que sigue a una letra capital no hay otro párrafo sino la letra: vuelve a él.
  if (atras && leerCapital(v)) {
    conDeshacer(root, () => {
      quitarCapital(bloque);
      dispatchInput();
    });
    return true;
  }
  while (v?.matches(MARCO)) v = vecino(v);
  if (!v || v.matches(MARCA) || claseDe(v)) return true;
  const [a, z] = atras ? [v, bloque] : [bloque, v];
  if (!DE_TEXTO.test(a.tagName) || !DE_TEXTO.test(z.tagName)) return true;
  conDeshacer(root, () => {
    juntar(a, z);
    dispatchInput();
  });
  return true;
}

/** Añade a `a` lo que lleva `z`, con el cursor en la costura. */
function juntar(a: Element, z: Element): void {
  // El `<br>` con el que se abre un párrafo vacío no es un salto de línea del otro.
  for (const p of [a, z]) if (vacio(p)) p.replaceChildren();
  const primero = z.firstChild;
  const cursor = document.createRange();
  cursor.selectNodeContents(a);
  cursor.collapse(false);
  a.append(...z.childNodes);
  z.remove();
  if (!a.firstChild) a.append(document.createElement('br'));
  if (primero) cursor.setStartBefore(primero);
  cursor.collapse(true);
  const sel = document.getSelection();
  sel?.removeAllRanges();
  sel?.addRange(cursor);
}
