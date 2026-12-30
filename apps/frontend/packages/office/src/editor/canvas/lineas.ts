/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los números de línea de Word (Disposición > Números de línea). Cada sección dice los suyos en su papel
 * (pagedecor.ts y secciones.ts), `data-lineas="pagina 5 1"`: dónde vuelve a empezar la cuenta (nunca, en
 * cada página o en cada sección), cada cuántas se escribe el número y el de la primera. Un párrafo no los
 * lleva, ni cuenta, con `--sytue-lineas:no`. Ni las tablas, los cuadros de texto, las notas, los
 * encabezados o los pies cuentan.
 *
 * Los pinta NumerosDeLinea.tsx. En Go son apps/nucleo/office/numeracion/lineas.go y, en la app nativa,
 * apps/fyne/editor/docus/lineas.go; test/vectores/docus-lineas.json fija las tres.
 */

export const MODOS_DE_LINEAS = ['seguida', 'pagina', 'seccion'] as const;
export type ModoDeLineas = (typeof MODOS_DE_LINEAS)[number];

export interface Lineas {
  modo: ModoDeLineas;
  /** Se escribe el número de una de cada tantas: las múltiplos de él. */
  cada: number;
  /** El de la primera. */
  desde: number;
}

export const CADA_MAX = 100;
export const DESDE_MAX = 32767;

/** Lo que dice el atributo de una sección; sin él, o si no se entiende, no lleva. */
export function leerLineas(v: string | null | undefined): Lineas | undefined {
  const m = /^(seguida|pagina|seccion) (\d{1,3}) (\d{1,5})$/.exec(v ?? '');
  const [cada, desde] = [Number(m?.[2]), Number(m?.[3])];
  if (!m || cada < 1 || cada > CADA_MAX || desde < 1 || desde > DESDE_MAX) return undefined;
  return { modo: m[1] as ModoDeLineas, cada, desde };
}

export const lineasEscritas = (l: Lineas): string => `${l.modo} ${l.cada} ${l.desde}`;

/** El número que lleva escrito cada renglón, dichas su sección y su página; 0 es que ninguno. */
export function numerarLineas(
  secciones: readonly (Lineas | undefined)[],
  renglones: readonly { seccion: number; pagina: number }[],
): number[] {
  let cuenta = 0;
  let antes: { seccion: number; pagina: number } | undefined;
  return renglones.map((r) => {
    const l = secciones[r.seccion];
    if (!l) return 0;
    const empieza =
      !antes ||
      (l.modo === 'pagina' && r.pagina !== antes.pagina) ||
      (l.modo !== 'seguida' && r.seccion !== antes.seccion);
    cuenta = empieza ? l.desde : cuenta + 1;
    antes = r;
    return cuenta % l.cada === 0 ? cuenta : 0;
  });
}

const PROP = '--sytue-lineas';

const loNiega = (el: HTMLElement): boolean => el.style.getPropertyValue(PROP).trim() === 'no';

/** Si ese bloque, o uno de los que lo envuelven, no lleva números. */
export function sinNumeros(el: Element | null): boolean {
  for (let n = el; n instanceof HTMLElement; n = n.parentElement) if (loNiega(n)) return true;
  return false;
}

/** Quita los números de esos párrafos o, si ya no los lleva ninguno, se los devuelve. */
export function alternarNumeros(ps: readonly HTMLElement[]): boolean {
  const quitar = !ps.every(sinNumeros);
  for (const p of ps) {
    if (quitar) p.style.setProperty(PROP, 'no');
    else p.style.removeProperty(PROP);
  }
  return ps.length > 0;
}

/* ---------- Dónde están los renglones ---------- */

/** Un renglón en px de su bloque: su línea base y, desde la segunda de unas columnas, dónde empieza la suya. */
export interface Renglon {
  base: number;
  columna: number;
}

const BLOQUE = 'p,h1,h2,h3,h4,h5,h6,li,blockquote,pre,dt,dd,div';
/** Lo que se cuenta entero, como una letra más; una figura es un renglón. */
const PIEZA = 'br,img,figure,[contenteditable="false"]';
/** Lo que no es el texto del documento: encabezados, notas, marcas y capas. */
export const FUERA_DEL_TEXTO =
  '[data-doc-header],[data-doc-footer],section[data-footnotes],[data-page-break],' +
  '[data-sytue-hoja],[data-sytue-page],[data-sytue-watermark],[data-sytue-page-border],' +
  '[data-sytue-styles],style,script';
/** Lo que no cuenta. */
const APARTE = `table,hr,[data-marco],${FUERA_DEL_TEXTO}`;
/** La línea base de una caja de texto, en partes de su alto (0,95 de 1,2 en Figtree). */
const BASE = 0.79;

/** Los renglones con número de un bloque del folio, en su orden. `z` es lo que mide un px suyo. */
export function renglonesDe(bloque: HTMLElement, z: number): Renglon[] {
  const y0 = bloque.getBoundingClientRect().top;
  const out: Renglon[] = [];
  let u: { y: number; y2: number; alto: number; de: Element; r: Renglon } | undefined;
  const anadir = (c: DOMRect, de: Element, texto: boolean): void => {
    if (c.height <= 0) return;
    const base = (c.top + c.height * (texto ? BASE : 1) - y0) / z;
    const comun = u?.de === de ? Math.min(u.y2, c.bottom) - Math.max(u.y, c.top) : 0;
    if (u && comun > 0.4 * Math.min(u.y2 - u.y, c.height)) {
      // La base es la de la letra más alta; una imagen se apoya en ella.
      if (texto && c.height > u.alto) {
        u.r.base = base;
        u.alto = c.height;
      }
      u.y = Math.min(u.y, c.top);
      u.y2 = Math.max(u.y2, c.bottom);
      return;
    }
    const r = { base, columna: columnaDe(de, c, z) };
    out.push(r);
    u = { y: c.top, y2: c.bottom, alto: texto ? c.height : 0, de, r };
  };
  const rango = document.createRange();
  const andar = (padre: HTMLElement, de: HTMLElement): void => {
    if (loNiega(padre)) return;
    for (const n of padre.childNodes) {
      if (n instanceof Text) {
        rango.selectNodeContents(n);
        for (const c of rango.getClientRects()) anadir(c, de, true);
      } else if (n instanceof HTMLElement && !n.matches(APARTE)) {
        if (!n.matches(PIEZA)) entrar(n, de);
        else if (n.nodeName === 'BR' || getComputedStyle(n).float === 'none')
          anadir(n.getBoundingClientRect(), de, n.nodeName === 'BR');
      }
    }
  };
  const entrar = (el: HTMLElement, de: HTMLElement): void => {
    if (!el.matches(BLOQUE)) andar(el, de);
    else if (el.firstChild) andar(el, el);
    else if (!loNiega(el)) anadir(el.getBoundingClientRect(), el, true);
  };
  if (bloque.nodeName === 'FIGURE') {
    if (getComputedStyle(bloque).float === 'none')
      anadir(bloque.getBoundingClientRect(), bloque, false);
  } else if (!bloque.matches(APARTE)) entrar(bloque, bloque);
  return out;
}

/** Dónde empieza, en px del folio desde el borde de las columnas, la de ese renglón. */
function columnaDe(de: Element, c: DOMRect, z: number): number {
  const cols = de.closest<HTMLElement>('.sytue-cols');
  if (!cols) return 0;
  const cs = getComputedStyle(cols);
  const n = Number(cs.columnCount) || 1;
  const hueco = Number.parseFloat(cs.columnGap) || 0;
  const paso = (cols.clientWidth + hueco) / n;
  const x = (c.left - cols.getBoundingClientRect().left) / z;
  return Math.min(n - 1, Math.max(0, Math.floor((x + hueco / 2) / paso))) * paso;
}
