/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué sale en papel de una hoja y cómo (`print`): área, títulos que se repiten, papel, márgenes
 * y tamaño. Aquí solo se escribe y se mueve con sus celdas; quien pagina es el servicio
 * (apps/nucleo/office/model/sheet_impresion.go), con estas mismas reglas de lectura.
 */
import { colToNum, numToCol } from '@sytue/formula/motor';
import type { SheetData, SheetPaper, SheetPrint } from '../types';
import { sanearEncabezado } from './encabezado';
import { MAX_COLS, MAX_ROWS } from './rejilla';

export const PAPELES_HOJA: readonly SheetPaper[] = ['A3', 'A5', 'letter', 'legal'];
export const ESCALA_IMPRESION = { min: 10, max: 400 } as const;
export const MAX_PAGINAS_AJUSTE = 99;
export const MAX_MARGEN_MM = 100;
const MAX_AREAS = 20;
/** Saltos puestos a mano, por eje (Excel no pasa de 1026). */
const MAX_SALTOS = 1000;

/** Arriba, derecha, abajo e izquierda, en mm. */
export type Margenes = [number, number, number, number];
export const MARGENES_HOJA = {
  normal: [19, 18, 19, 18],
  narrow: [19, 6.4, 19, 6.4],
  wide: [25.4, 25.4, 25.4, 25.4],
} as const satisfies Record<string, Margenes>;

/** El número de una columna, desde 1; 0 si no hay letra. */
export const columnaDe = (s: string): number => (s ? colToNum(s) + 1 : 0);

/** Los dos extremos de un tramo como texto, ya en orden; null si no se entiende. */
function tramo(texto: string, re: RegExp, valor: (s: string) => number, tope: number) {
  const m = re.exec(texto);
  if (!m) return null;
  const [a, b] = [m[1]!, m[2] ?? m[1]!];
  if (![a, b].every((x) => valor(x) >= 1 && valor(x) <= tope)) return null;
  return valor(a) <= valor(b) ? ([a, b] as const) : ([b, a] as const);
}

const limpio = (texto: string): string => texto.replaceAll('$', '').trim().toUpperCase();

/** «1:2» (o «2», que es «2:2»); null si no son filas. */
export function filasDeTitulo(texto: string): string | null {
  const t = tramo(limpio(texto), /^0*(\d{1,7})(?::0*(\d{1,7}))?$/, Number, MAX_ROWS);
  return t && t.join(':');
}

/** «A:B» (o «B», que es «B:B»); null si no son columnas. */
export function columnasDeTitulo(texto: string): string | null {
  const t = tramo(limpio(texto), /^([A-Z]{1,3})(?::([A-Z]{1,3}))?$/, columnaDe, MAX_COLS);
  return t && t.join(':');
}

function unArea(texto: string): string | null {
  const m = /^([A-Z]{1,3})(\d{1,7})(?::([A-Z]{1,3})(\d{1,7}))?$/.exec(limpio(texto));
  if (!m) return filasDeTitulo(texto) ?? columnasDeTitulo(texto);
  const cols = columnasDeTitulo(`${m[1]}:${m[3] ?? m[1]}`)?.split(':');
  const filas = filasDeTitulo(`${m[2]}:${m[4] ?? m[2]}`)?.split(':');
  if (!cols || !filas) return null;
  const [a, b] = [cols[0]! + filas[0]!, cols[1]! + filas[1]!];
  return a === b ? a : `${a}:${b}`;
}

/** La selección (desde 0) como área: columnas o filas enteras se piden como tales, que «B:D» sigue
 *  valiendo si la hoja crece; toda la hoja es ''. */
export function seleccionComoArea(
  s: { c1: number; r1: number; c2: number; r2: number },
  filas: number,
  cols: number,
): string {
  const enCols = s.r1 === 0 && s.r2 >= filas - 1;
  const enFilas = s.c1 === 0 && s.c2 >= cols - 1;
  if (enCols && enFilas) return '';
  if (enCols) return `${numToCol(s.c1)}:${numToCol(s.c2)}`;
  if (enFilas) return `${s.r1 + 1}:${s.r2 + 1}`;
  return unArea(`${numToCol(s.c1)}${s.r1 + 1}:${numToCol(s.c2)}${s.r2 + 1}`)!;
}

/** Una o varias áreas separadas por comas o puntos y comas; null si alguna no se entiende. */
export function areaDeImpresion(texto: string): string | null {
  const partes = texto.split(/[,;]/).map(unArea);
  return partes.length <= MAX_AREAS && partes.every((x) => x !== null) ? partes.join(',') : null;
}

const entero = (v: unknown, min: number, max: number): number =>
  typeof v === 'number' && Number.isFinite(v) ? Math.min(Math.max(Math.trunc(v), min), max) : 0;

export const margenesValidos = (m: unknown): m is Margenes =>
  Array.isArray(m) &&
  m.length === 4 &&
  m.every((x) => typeof x === 'number' && x >= 0 && x <= MAX_MARGEN_MM);

/** En orden y sin repetir. Antes de la primera no hay nada que cortar. */
const sanearSaltos = (v: unknown, tope: number): number[] =>
  Array.isArray(v)
    ? [...new Set(v.filter((n): n is number => Number.isInteger(n) && n >= 2 && n <= tope))]
        .sort((a, b) => a - b)
        .slice(0, MAX_SALTOS)
    : [];

/** Solo lo que se entiende; null si no queda nada que decir (lo de serie). */
export function sanearImpresion(v: unknown): SheetPrint | null {
  if (v === null || typeof v !== 'object') return null;
  const p = v as Record<string, unknown>;
  const out: SheetPrint = {};
  const texto = (x: unknown): string => (typeof x === 'string' ? x : '');
  const areas = texto(p.area)
    .split(',')
    .flatMap((x) => unArea(x) ?? [])
    .slice(0, MAX_AREAS);
  if (areas.length > 0) out.area = areas.join(',');
  const rows = filasDeTitulo(texto(p.rows));
  if (rows) out.rows = rows;
  const cols = columnasDeTitulo(texto(p.cols));
  if (cols) out.cols = cols;
  if (p.landscape === true) out.landscape = true;
  if (PAPELES_HOJA.includes(p.paper as SheetPaper)) out.paper = p.paper as SheetPaper;
  if (typeof p.scale === 'number' && p.scale !== 0) {
    const scale = entero(p.scale, ESCALA_IMPRESION.min, ESCALA_IMPRESION.max);
    if (scale > 0) out.scale = scale;
  } else {
    const fitW = entero(p.fitW, 0, MAX_PAGINAS_AJUSTE);
    const fitH = entero(p.fitH, 0, MAX_PAGINAS_AJUSTE);
    if (fitW > 0) out.fitW = fitW;
    if (fitH > 0) out.fitH = fitH;
  }
  if (margenesValidos(p.margins)) out.margins = [...p.margins];
  const rowBreaks = sanearSaltos(p.rowBreaks, MAX_ROWS);
  if (rowBreaks.length > 0) out.rowBreaks = rowBreaks;
  const colBreaks = sanearSaltos(p.colBreaks, MAX_COLS);
  if (colBreaks.length > 0) out.colBreaks = colBreaks;
  const headerFooter = sanearEncabezado(p.headerFooter);
  if (headerFooter) out.headerFooter = headerFooter;
  return Object.keys(out).length > 0 ? out : null;
}

/** Pone el salto de antes de la fila o la columna n (desde 1), o lo quita si estaba. */
export function conSalto(p: SheetPrint | undefined, filas: boolean, n: number): SheetPrint | null {
  const eje = filas ? 'rowBreaks' : 'colBreaks';
  const saltos = p?.[eje] ?? [];
  return sanearImpresion({
    ...p,
    [eje]: saltos.includes(n) ? saltos.filter((x) => x !== n) : [...saltos, n],
  });
}

/** Lleva a otra fila o columna un salto puesto a mano; antes de la primera, lo quita. */
export function moverSalto(
  p: SheetPrint | undefined,
  filas: boolean,
  de: number,
  a: number,
): SheetPrint | null {
  const eje = filas ? 'rowBreaks' : 'colBreaks';
  return sanearImpresion({ ...p, [eje]: p?.[eje]?.map((x) => (x === de ? a : x)) });
}

/** La hoja con esa impresión puesta, o sin ninguna. */
export function conImpresion(s: SheetData, p: SheetPrint | null): SheetData {
  const { print: _antes, ...resto } = s;
  return p ? { ...resto, print: p } : resto;
}
