/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * En qué páginas sale una hoja, para enseñarlo sobre ella (la vista de saltos de página). Quien
 * imprime es el servicio: esto es el gemelo de apps/nucleo/formula/analisis/paginas.go y de
 * `areasDeImpresion` (apps/nucleo/office/model/sheet_impresion.go), y los atan los vectores de
 * test/vectores/calcus-paginas.json.
 */
import type { SheetData, SheetPaper, SheetPrint } from '../types';
import { parseCell, parseRangeRef } from './format';
import { parseFusiones } from './fusiones';
import { ESCALA_IMPRESION, MARGENES_HOJA, columnaDe } from './impresion';
import { ALTO_MAX, ALTO_SERIE, ANCHO_SERIE, medidaDe } from './rejilla';
import { compileTables } from './table';

/** La primera y la última fila o columna de una página, desde 1 y sin los títulos repetidos. */
export type TramoPagina = [number, number];

export interface PaginasHoja {
  escala: number;
  /** Por área impresa, los tramos de filas y los de columnas: cada cruce es una página. */
  areas: { filas: TramoPagina[]; cols: TramoPagina[] }[];
}

/** Lo que flota sobre la hoja, en px desde la esquina de A1. */
export interface CajaFlotante {
  x: number;
  y: number;
  w: number;
  h: number;
}

/** Una fila o una columna que se ve y lo que mide en puntos, al 100 %. */
interface Eje {
  n: number;
  medida: number;
}

const PT_POR_PX = 0.75;
const PT_POR_MM = 72 / 25.4;
/** Más celdas no se reparten: el servicio tampoco imprime una hoja así, o quita sus huecos. */
const MAX_CELDAS = 1_000_000;
const PAPEL_MM: Record<SheetPaper | 'A4', readonly [number, number]> = {
  A4: [210, 297],
  A3: [297, 420],
  A5: [148, 210],
  letter: [215.9, 279.4],
  legal: [215.9, 355.6],
};

/** Lo que queda de la página entre los márgenes, en puntos: ancho y alto. */
function util(p: SheetPrint): [number, number] {
  const [corto, largo] = PAPEL_MM[p.paper ?? 'A4'];
  const [w, h] = p.landscape ? [largo, corto] : [corto, largo];
  let m: readonly number[] = p.margins ?? MARGENES_HOJA.normal;
  if (w - m[1]! - m[3]! < 40 || h - m[0]! - m[2]! < 40) m = MARGENES_HOJA.normal;
  return [(w - m[1]! - m[3]!) * PT_POR_MM, (h - m[0]! - m[2]!) * PT_POR_MM];
}

/** Reparte las unidades, a escala k, en páginas de `cabe` puntos, y corta antes de cada salto. */
function partir(
  ejes: readonly Eje[],
  fijas: readonly Eje[],
  cabe: number,
  saltos: readonly number[],
  k: number,
): TramoPagina[] {
  const titulos = fijas.reduce((n, f) => n + f.medida * k, 0);
  // El salto puede ser de una oculta: vale para la primera que se vea detrás.
  const corta = (i: number): boolean => saltos.some((n) => n > ejes[i - 1]!.n && n <= ejes[i]!.n);
  const out: TramoPagina[] = [];
  for (let i = 0; i < ejes.length;) {
    const ini = i;
    let usado = 0;
    if (fijas.length > 0 && ejes[i]!.n > fijas.at(-1)!.n && titulos < cabe * 0.8) usado = titulos;
    for (; i < ejes.length; i++) {
      const medida = ejes[i]!.medida * k;
      if (i > ini && (usado + medida > cabe + 0.01 || corta(i))) break;
      usado += Math.min(medida, cabe - usado);
    }
    out.push([ejes[ini]!.n, ejes[i - 1]!.n]);
  }
  return out;
}

/** Baja la escala hasta que el eje quepa en n páginas (0 = las que hagan falta), que como poco son
 *  las que hacen los saltos puestos a mano. */
function encajar(
  k: number,
  ejes: readonly Eje[],
  fijas: readonly Eje[],
  cabe: number,
  n: number,
  saltos: readonly number[],
): number {
  if (n <= 0 || ejes.length === 0) return k;
  const minima = ESCALA_IMPRESION.min / 100;
  const caben = n + saltos.filter((s) => s > ejes[0]!.n && s <= ejes.at(-1)!.n).length;
  let out = Math.min(k, (cabe * caben) / ejes.reduce((t, e) => t + e.medida, 0));
  while (out > minima && partir(ejes, fijas, cabe, saltos, out).length > caben) out *= 0.98;
  return Math.max(out, minima);
}

/** Hasta dónde llega lo escrito, lo pintado y lo puesto encima; null si no hay nada. */
function usado(
  s: SheetData,
  cajas: readonly CajaFlotante[],
  ancho: (c: number) => number,
  alto: (f: number) => number,
): { f: number; c: number } | null {
  let f = 0;
  let c = 0;
  const llega = (fila: number, col: number): void => {
    f = Math.max(f, fila);
    c = Math.max(c, col);
  };
  const celda = (ref: string): void => {
    const p = parseRangeRef(ref);
    if (p) llega(p.r2 + 1, p.c2 + 1);
  };
  for (const ref in s.cells) if (parseCell(s.cells[ref]!).inner) celda(ref);
  for (const ref in s.styles) {
    const e = s.styles[ref];
    if (e?.fill || e?.border) celda(ref);
  }
  for (const m of parseFusiones(s.merges)) llega(m.r2 + 1, m.c2 + 1);
  for (const t of compileTables(s.tables ?? [])) llega(t.rect.r2 + 1, t.rect.c2 + 1);
  for (const x of s.sparklines ?? []) celda(x.cell);
  const hasta = (px: number, medida: (n: number) => number): number => {
    let n = 1;
    for (let x = medida(1); x <= px; x += medida(n)) n++;
    return n;
  };
  for (const b of cajas) llega(hasta(b.y + b.h - 0.01, alto), hasta(b.x + b.w - 0.01, ancho));
  return f > 0 ? { f, c } : null;
}

/**
 * Cómo queda repartida la hoja; null si no hay nada que imprimir o es demasiado grande. `oculta`
 * dice qué filas y columnas (desde 0) no se ven: a mano, en un grupo contraído o por el filtro.
 */
export function paginasDeHoja(
  s: SheetData,
  oculta: { fila: (r: number) => boolean; columna: (c: number) => boolean },
  cajas: readonly CajaFlotante[] = [],
): PaginasHoja | null {
  const p = s.print ?? {};
  const alto = (n: number): number =>
    oculta.fila(n - 1) ? 0 : medidaDe(s.rowHeights, n - 1, ALTO_SERIE, ALTO_MAX);
  const ancho = (n: number): number =>
    oculta.columna(n - 1) ? 0 : medidaDe(s.colWidths, n - 1, ANCHO_SERIE);
  const fin = usado(s, cajas, ancho, alto);
  if (!fin && !p.area) return null;
  const { f, c } = fin ?? { f: 1, c: 1 };

  const ejes = (a: number, b: number, medida: (n: number) => number, tope = Infinity): Eje[] => {
    const out: Eje[] = [];
    for (let n = a; n <= b && out.length < tope; n++) {
      const m = medida(n);
      if (m > 0) out.push({ n, medida: m * PT_POR_PX });
    }
    return out;
  };
  const areas: { filas: Eje[]; cols: Eje[] }[] = [];
  for (const a of p.area?.split(',') ?? [`1:${f}`]) {
    // Unas columnas o unas filas enteras llegan hasta lo último escrito.
    const [de = '', a2 = de] = a.split(':');
    const fila = (ref: string): number => Number(ref.replace(/\D/g, ''));
    const col = (ref: string): number => columnaDe(ref.replace(/\d/g, ''));
    const [f1, f2] = fila(de) > 0 ? [fila(de), fila(a2)] : [1, f];
    const [c1, c2] = col(de) > 0 ? [col(de), col(a2)] : [1, c];
    if ((f2 - f1 + 1) * (c2 - c1 + 1) > MAX_CELDAS) return null;
    const x = { filas: ejes(f1, f2, alto), cols: ejes(c1, c2, ancho) };
    if (x.filas.length > 0 && x.cols.length > 0) areas.push(x);
  }
  if (areas.length === 0) return null;

  const [filaA = '0', filaB = filaA] = (p.rows ?? '').split(':');
  const [colA = '', colB = colA] = (p.cols ?? '').split(':');
  const filasFijas = p.rows ? ejes(Number(filaA), Number(filaB), alto, 100) : [];
  const colsFijas = p.cols ? ejes(columnaDe(colA), columnaDe(colB), ancho, 100) : [];
  const [utilW, utilH] = util(p);
  const { rowBreaks = [], colBreaks = [] } = p;
  let k = (p.scale ?? 0) / 100;
  if (!k) {
    // Sin decir nada, a una página de ancho.
    const deSerie = !p.fitW && !p.fitH;
    k = 1;
    for (const x of areas) {
      k = encajar(k, x.cols, colsFijas, utilW, deSerie ? 1 : (p.fitW ?? 0), colBreaks);
      k = encajar(k, x.filas, filasFijas, utilH, p.fitH ?? 0, rowBreaks);
    }
  }
  return {
    escala: k,
    areas: areas.map((x) => ({
      filas: partir(x.filas, filasFijas, utilH, rowBreaks, k),
      cols: partir(x.cols, colsFijas, utilW, colBreaks, k),
    })),
  };
}
