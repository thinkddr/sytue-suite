/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * De la geometría en proporciones de `catalogo.ts` a un trazado SVG en px. Su espejo en Go es
 * `apps/nucleo/office/escena/catalogo.go`, con los mismos vectores.
 *
 * Una forma que no está en el catálogo (la que sale de combinar otras, o la de forma libre de un
 * fichero ajeno) es su propio trazado, con la misma gramática: lo que se rellena y, detrás de «|», las
 * líneas que no. Así viaja, se pinta y se toca como las demás.
 */
import { FORMAS_BASE, FORMAS_CATALOGO, cajaDeForma } from './catalogo.js';
import type { Ajustable, FormaAjustada } from './catalogo.js';
import { INSET, cylinderDims, polygonPoints, round2 } from './formas.js';
import type { ShapePoint } from './formas.js';

/** Los dos trazados de una forma: lo que se rellena y las líneas de dentro. '' si no lleva. */
export interface TrazadoForma {
  cuerpo: string;
  lineas: string;
}

interface Geometria extends Ajustable {
  p?: number;
  d: string;
  l: string;
  /** Lo que valen sus ajustes, si no son los de fábrica. */
  v?: number[];
}

const POR_ID = new Map<string, Geometria>(FORMAS_CATALOGO.map((f) => [f.id, f]));

/** Las que se retocan, por su nombre. */
const AJUSTABLES = new Map<string, Geometria>([
  ...FORMAS_BASE.flatMap((f): [string, Geometria][] =>
    'da' in f ? [[f.id, { d: f.da, l: '', aj: f.aj, t: f.t }]] : [],
  ),
  ...[...POR_ID].filter(([, f]) => f.aj),
]);

export type FormaLibre = `M ${string}` | `|M ${string}`;

/** Lo más largo que se admite, en caracteres: un documento no carga con un mapa entero. */
export const MAX_FORMA_LIBRE = 40_000;

const N = String.raw` -?\d{1,2}(?:\.\d{1,5})?`;
const TRAZO = `M(?:${N}){2}(?: [LM](?:${N}){2}| C(?:${N}){6}| Z)+`;
const LIBRE = new RegExp(String.raw`^(?:${TRAZO}(?:\|${TRAZO})?|\|${TRAZO})$`);

export const esFormaLibre = (forma: unknown): forma is FormaLibre =>
  typeof forma === 'string' &&
  (forma[0] === 'M' || forma[0] === '|') &&
  forma.length <= MAX_FORMA_LIBRE &&
  LIBRE.test(forma);

const AJUSTADA = /^([a-zA-Z0-9]{1,40}):(\d{1,7}(?:,\d{1,7}){0,2})$/;

function ajustada(forma: string): Geometria | undefined {
  const [, id = '', v = ''] = AJUSTADA.exec(forma) ?? [];
  const f = AJUSTABLES.get(id);
  const valores = v.split(',').map(Number);
  return f && valores.length <= f.aj!.length ? { ...f, v: valores } : undefined;
}

export const esFormaAjustada = (forma: unknown): forma is FormaAjustada =>
  typeof forma === 'string' && ajustada(forma) !== undefined;

/** `roundRect:30000` → `roundRect`; las demás, tal cual. */
export const sinAjustes = (forma: string): string =>
  esFormaAjustada(forma) ? forma.split(':')[0]! : forma;

function geometriaDe(forma: string): Geometria | undefined {
  const f = POR_ID.get(forma) ?? ajustada(forma);
  if (f || !esFormaLibre(forma)) return f;
  const [d = '', l = ''] = forma.split('|');
  return { d, l };
}

/** Lo que adelantan los puntos de control en un cuarto de elipse. */
const CUARTO = 0.5523;

const TERMINO = /([+-]?)([\d.]*)([a-zA-Z]*)/g;

/** Una suma de `catalogo.ts`: lo que lleva de la caja y lo que lleva de su lado menor. */
function suma(expresion: string, valor: (letra: string) => number): [caja: number, menor: number] {
  let [caja, menor] = [0, 0];
  for (const { index, 0: termino, 1: signo, 2: n, 3: letras = '' } of expresion.matchAll(TERMINO)) {
    if (termino === '') continue;
    let v = n === '' ? 1 : Number(n);
    for (const letra of letras) v *= valor(letra);
    if (signo === '-') v = -v;
    // Un número suelto detrás de otro es del lado menor; con letras, lo dicen ellas.
    if (letras === '' ? index > 0 : letras !== letras.toLowerCase()) menor += v;
    else caja += v;
  }
  return [caja, menor];
}

/** Lo que mide la caja por dentro del margen, y lo que vale en ella cada letra de una suma. */
function medidas(
  f: Geometria,
  w: number,
  h: number,
): { an: number; al: number; menor: number; valor: (letra: string) => number } {
  const an = Math.max(1, w - 2 * INSET);
  const al = Math.max(1, h - 2 * INSET);
  const menor = Math.min(an, al);
  const valor = (letra: string): number => {
    if (letra === 'X') return an / menor;
    if (letra === 'Y') return al / menor;
    const i = letra.toLowerCase().codePointAt(0)! - 97;
    const [a, b] = suma(f.aj![i]!.max, valor);
    return Math.max(0, Math.min((f.v?.[i] ?? f.aj![i]!.v) / 1e5, a + b));
  };
  return { an, al, menor, valor };
}

function trazado(f: Geometria, ordenes: string, w: number, h: number, dx = 0, dy = 0): string {
  if (ordenes === '') return '';
  const { an, al, menor, valor } = medidas(f, w, h);
  const t = ordenes.split(' ');
  let i = 0;
  const coord = (largo: number, desde: number): number => {
    const [a, b] = suma(t[i++]!, valor);
    return desde + INSET + a * largo + b * menor;
  };
  let [cx, cy] = [0, 0];
  const out: (string | number)[] = [];
  while (i < t.length) {
    const orden = t[i++]!;
    if (orden === 'Z') {
      out.push('Z');
      continue;
    }
    const p: number[] = [];
    for (let k = orden === 'C' ? 3 : 1; k > 0; k--) p.push(coord(an, dx), coord(al, dy));
    const x = p.at(-2)!;
    const y = p.at(-1)!;
    if (orden === 'X') p.unshift(cx + CUARTO * (x - cx), cy, x, y - CUARTO * (y - cy));
    if (orden === 'Y') p.unshift(cx, cy + CUARTO * (y - cy), x - CUARTO * (x - cx), y);
    out.push(orden === 'X' || orden === 'Y' ? 'C' : orden, ...p.map(round2));
    [cx, cy] = [x, y];
  }
  return out.join(' ');
}

/** El trazado de una forma del catálogo en una caja de w×h px, con el margen que necesita su
 *  borde. Null si no es del catálogo (las once de `polygonPoints` y las primitivas). */
export function trazadoDeForma(forma: string, w: number, h: number): TrazadoForma | null {
  const f = geometriaDe(forma);
  if (!f) return null;
  return { cuerpo: trazado(f, f.d, w, h), lineas: trazado(f, f.l, w, h) };
}

/** El trazo de su icono en un lienzo de 24×24, sin relleno; '' si no es del catálogo. */
export function iconoDeForma(forma: string): string {
  const f = geometriaDe(forma);
  if (!f) return '';
  // Una flecha larga no se quedaría en un hilo: ningún lado baja de 13.
  const caja = cajaDeForma(forma, 21, f.p === undefined ? 16 : 21);
  const [w, h] = [Math.max(13, caja.w), Math.max(13, caja.h)];
  return [f.d, f.l]
    .filter((d) => d !== '')
    .map((d) => trazado(f, d, w, h, (24 - w) / 2, (24 - h) / 2))
    .join(' ');
}

/** Dice si no tiene nada que rellenar (los corchetes y las llaves): nace sin relleno, y su texto,
 *  con la tinta del papel. */
export const soloLineas = (forma: string): boolean => geometriaDe(forma)?.d === '';

/** El borde de lo que se rellena de cualquier forma en una caja de w×h px, si su borde la mete `e` px
 *  hacia dentro, como la pintan los editores: «M x y L x y C … Z». '' si no tiene nada que rellenar. */
export function contornoDe(forma: string, w: number, h: number, e = 0): string {
  const [iw, ih] = [Math.max(1, w - 2 * e), Math.max(1, h - 2 * e)];
  const en = (x: number, y: number): string => `${round2(x + e)} ${round2(y + e)}`;
  if (forma === 'line' || forma === 'arrow') return '';
  if (forma === 'cylinder') {
    const { rx, ry, cx, yt, yb } = cylinderDims(iw, ih);
    const [x0, x1, a, b] = [cx - rx, cx + rx, CUARTO * rx, CUARTO * ry];
    return (
      `M ${en(x0, yt)} C ${en(x0, yt - b)} ${en(cx - a, yt - ry)} ${en(cx, yt - ry)}` +
      ` C ${en(cx + a, yt - ry)} ${en(x1, yt - b)} ${en(x1, yt)} L ${en(x1, yb)}` +
      ` C ${en(x1, yb + b)} ${en(cx + a, yb + ry)} ${en(cx, yb + ry)}` +
      ` C ${en(cx - a, yb + ry)} ${en(x0, yb + b)} ${en(x0, yb)} Z`
    );
  }
  const f = geometriaDe(forma);
  if (f) return trazado(f, f.d, iw, ih, e, e);
  const vertices = polygonPoints(forma, iw, ih);
  if (vertices.length > 0) return `M ${vertices.map(([x, y]) => en(x, y)).join(' L ')} Z`;
  // El rectángulo y la elipse se pintan a 1 px de su caja, y no a INSET.
  const m = INSET - 1;
  const d =
    forma === 'ellipse' ? 'M 0 .5 Y .5 0 X 1 .5 Y .5 1 X 0 .5 Z' : 'M 0 0 L 1 0 L 1 1 L 0 1 Z';
  return trazado({ d, l: '' }, d, iw + 2 * m, ih + 2 * m, e - m, e - m);
}

/** Un tirador amarillo: el ajuste que mueve, dónde está en una caja de w×h px y hacia dónde va. */
export interface Tirador {
  n: number;
  x: number;
  y: number;
  eje: 'x' | 'y';
}

const conLetra = (expresion: string, n: number): boolean =>
  expresion.includes(String.fromCodePoint(97 + n)) ||
  expresion.includes(String.fromCodePoint(65 + n));

/** Los de una forma, retocada o no; vacío si no tiene. */
export function tiradoresDe(forma: string, w: number, h: number): Tirador[] {
  const f = AJUSTABLES.get(forma) ?? ajustada(forma);
  if (!f) return [];
  const { an, al, menor, valor } = medidas(f, w, h);
  const en = (expresion: string, largo: number): number => {
    const [a, b] = suma(expresion, valor);
    return round2(INSET + a * largo + b * menor);
  };
  return f.t!.map(({ n, x, y }) => ({
    n,
    x: en(x, an),
    y: en(y, al),
    eje: conLetra(x, n) && !conLetra(y, n) ? 'x' : 'y',
  }));
}

/** La forma con el ajuste `n` puesto para que su tirador quede en `p`, que es su `x` o su `y` según
 *  su eje. */
export function moverTirador(forma: string, n: number, w: number, h: number, p: number): string {
  const f = AJUSTABLES.get(forma) ?? ajustada(forma);
  const t = f?.t!.find((x) => x.n === n);
  if (!f || !t) return forma;
  const { an, al, menor, valor } = medidas(f, w, h);
  const enX = conLetra(t.x, n) && !conLetra(t.y, n);
  // Es una recta: con lo que da en 0 y en 1 se sabe lo que da en `p`.
  const con = (v: number): number => {
    const [a, b] = suma(enX ? t.x : t.y, (l) => (conLetra(l, n) ? v : valor(l)));
    return INSET + a * (enX ? an : al) + b * menor;
  };
  const [a, b] = suma(f.aj![n]!.max, valor);
  const v = Math.max(0, Math.min((p - con(0)) / (con(1) - con(0)), a + b));
  return conAjustes(
    sinAjustes(forma),
    f.aj!.map((_, i) => (i === n ? Math.round(v * 1e5) : f.v?.[i])),
  );
}

/** Una forma con esos ajustes, en cienmilésimas; los que falten, los de fábrica. */
export function conAjustes(id: string, valores: readonly (number | undefined)[]): string {
  const aj = AJUSTABLES.get(id)?.aj;
  if (!aj) return id;
  const v = aj.map((x, i) => Math.min(9_999_999, Math.max(0, Math.round(valores[i] ?? x.v))));
  return v.every((x, i) => x === aj[i]!.v) ? id : `${id}:${v.join(',')}`;
}

/** Sus tramos como polilíneas cerradas, para saber qué toca un clic. */
export function contornoDeForma(d: string): ShapePoint[][] {
  const out: ShapePoint[][] = [];
  const t = d.split(' ');
  let i = 0;
  const punto = (): ShapePoint => [Number(t[i++]), Number(t[i++])];
  while (i < t.length) {
    const orden = t[i++];
    if (orden === 'M') out.push([punto()]);
    const tramo = out.at(-1)!;
    if (orden === 'L') tramo.push(punto());
    if (orden === 'C') {
      const [a, b, c, e] = [tramo.at(-1)!, punto(), punto(), punto()];
      for (let k = 1; k <= 12; k++) {
        const s = k / 12;
        const u = 1 - s;
        const en = (j: 0 | 1): number =>
          u ** 3 * a[j] + 3 * u * u * s * b[j] + 3 * u * s * s * c[j] + s ** 3 * e[j];
        tramo.push([en(0), en(1)]);
      }
    }
  }
  return out;
}
