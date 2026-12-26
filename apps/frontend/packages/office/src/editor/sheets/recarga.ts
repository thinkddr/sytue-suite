/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que ve cada cual cuando el libro cambia por otro lado: al llegar lo de otra persona se
 * sigue en la misma hoja y en la misma celda, y al deshacer se va a donde ha cambiado algo.
 */
import type { SheetData, SheetModel } from '../types';
import { ejeColumnas, ejeFilas, idDe, indiceDe } from './anclas';
import { parseRangeRef, type RangeRect } from './format';

export interface Celda {
  c: number;
  r: number;
}

/** La hoja en la que estaba quien mira, en el libro que acaba de llegar; -1 si ya no está. */
export const mismaHoja = (antes: SheetModel, ahora: SheetModel): number => {
  const id = antes.sheets[antes.active]?.id;
  return ahora.sheets.findIndex((s) => s.id === id && !s.hidden);
};

/** Dónde ha ido a parar una celda si alguien ha insertado o quitado filas o columnas; donde
 *  estaba, si la suya se ha borrado. */
export const mismaCelda = (antes: SheetData, ahora: SheetData, p: Celda): Celda => ({
  c: indiceDe(ejeColumnas(ahora), idDe(ejeColumnas(antes), p.c)) ?? p.c,
  r: indiceDe(ejeFilas(ahora), idDe(ejeFilas(antes), p.r)) ?? p.r,
});

/** La primera hoja que cambia entre dos libros y el rango de sus celdas que cambian (null si
 *  lo que cambia no es de unas celdas). null si no cambia ninguna hoja. */
export function dondeCambia(
  antes: SheetModel,
  ahora: SheetModel,
): { hoja: number; rect: RangeRect | null } | null {
  const previas = new Map(antes.sheets.map((s) => [s.id, s]));
  const hoja = ahora.sheets.findIndex((s) => previas.get(s.id) !== s && !s.hidden);
  if (hoja < 0) return null;
  const s = ahora.sheets[hoja]!;
  const p = previas.get(s.id);
  if (!p) return { hoja, rect: null };
  let rect: RangeRect | null = null;
  for (const mapa of ['cells', 'formats', 'styles'] as const) {
    const a = (p[mapa] ?? {}) as Record<string, unknown>;
    const b = (s[mapa] ?? {}) as Record<string, unknown>;
    if (a === b) continue;
    for (const ref of new Set([...Object.keys(a), ...Object.keys(b)])) {
      if (a[ref] === b[ref]) continue;
      const q = parseRangeRef(ref);
      if (!q) continue;
      rect = rect
        ? {
            c1: Math.min(rect.c1, q.c1),
            r1: Math.min(rect.r1, q.r1),
            c2: Math.max(rect.c2, q.c1),
            r2: Math.max(rect.r2, q.r1),
          }
        : { c1: q.c1, r1: q.r1, c2: q.c1, r2: q.r1 };
    }
  }
  return { hoja, rect };
}
