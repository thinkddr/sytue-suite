/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ORDENAR POR VARIAS COLUMNAS: qué filas quedan en qué orden. Puro: el lienzo mueve las
 * celdas en una sola operación. El comparador es el de siempre (`sortCellCompare`), y la
 * ordenación es estable: lo que empata en todas las claves se queda como estaba. La app
 * nativa hace lo mismo (`apps/fyne/calcus/ordenar.go`), con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import type { CellValue } from '@sytue/formula/motor';
import { sortCellCompare, type RangeRect } from './format';

/** Claves como mucho: más no las entiende nadie, y son las de un panel. */
export const MAX_CLAVES = 8;

export interface ClaveOrden {
  /** Columna de la hoja (0 = A). */
  col: number;
  desc?: boolean;
}

export interface OrdenFilas {
  /** La primera fila son encabezados: no se mueve. */
  header: boolean;
  keys: ClaveOrden[];
}

/** La orden saneada contra el rango: claves de dentro y sin repetir; null si no queda ninguna. */
export function saneaOrden(v: unknown, rango: RangeRect): OrdenFilas | null {
  if (typeof v !== 'object' || v === null) return null;
  const o = v as { header?: unknown; keys?: unknown };
  if (!Array.isArray(o.keys)) return null;
  const keys: ClaveOrden[] = [];
  for (const k of o.keys as Partial<ClaveOrden>[]) {
    const col = k?.col;
    if (typeof col !== 'number' || !Number.isInteger(col)) continue;
    if (col < rango.c1 || col > rango.c2 || keys.some((x) => x.col === col)) continue;
    if (keys.length < MAX_CLAVES) keys.push(k.desc === true ? { col, desc: true } : { col });
  }
  return keys.length > 0 ? { header: o.header === true, keys } : null;
}

/** Las filas dadas, en el orden que piden las claves. */
export function filasOrdenadas(
  filas: readonly number[],
  claves: readonly ClaveOrden[],
  valor: (c: number, r: number) => CellValue,
): number[] {
  const conValores = filas.map((r) => ({ r, v: claves.map((k) => valor(k.col, r)) }));
  conValores.sort((a, b) => {
    for (let i = 0; i < claves.length; i++) {
      const d = sortCellCompare(a.v[i]!, b.v[i]!, claves[i]!.desc ? -1 : 1);
      if (d !== 0) return d;
    }
    return 0;
  });
  return conValores.map((x) => x.r);
}

/**
 * ¿La primera fila del rango son encabezados? Sí cuando es todo texto y, en alguna columna,
 * lo de debajo no lo es. Una tabla que es toda texto no se puede saber: la persona lo marca.
 */
export function pareceCabecera(
  rango: RangeRect,
  valor: (c: number, r: number) => CellValue,
): boolean {
  if (rango.r2 <= rango.r1) return false;
  let distinta = false;
  for (let c = rango.c1; c <= rango.c2; c++) {
    const a = valor(c, rango.r1);
    if (typeof a !== 'string' || a === '') return false;
    const b = valor(c, rango.r1 + 1);
    if (b !== '' && typeof b !== 'string') distinta = true;
  }
  return distinta;
}
