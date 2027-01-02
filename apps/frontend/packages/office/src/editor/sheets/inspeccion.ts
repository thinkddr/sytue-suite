/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LA VENTANA DE INSPECCIÓN: las celdas que se vigilan (`watches` de cada hoja) viajan con el
 * libro; que la ventana esté abierta es de cada persona. En la app nativa,
 * `apps/fyne/calcus/inspeccion.go`.
 */
import type { SheetModel } from '../types';
import { A1, parseRangeRef, type RangeRect } from './format';

/** Las que caben en un libro. */
export const MAX_VIGILADAS = 200;

/** Las celdas sueltas de una lista de fuera, sin repetir; undefined si no queda ninguna. */
export function saneaVigiladas(crudo: unknown): string[] | undefined {
  if (!Array.isArray(crudo)) return undefined;
  const refs = crudo.flatMap((x) => {
    const p = typeof x === 'string' ? parseRangeRef(x) : null;
    return p && p.c1 === p.c2 && p.r1 === p.r2 ? [A1(p.c1, p.r1)] : [];
  });
  const out = [...new Set(refs)].slice(0, MAX_VIGILADAS);
  return out.length > 0 ? out : undefined;
}

/** La hoja `i` con esas celdas a la vista en la ventana; null si no caben. */
export function conVigiladas(m: SheetModel, i: number, rc: RangeRect): SheetModel | null {
  const antes = m.sheets.reduce((n, s) => n + (s.watches?.length ?? 0), 0);
  const suyas = m.sheets[i]?.watches ?? [];
  if ((rc.c2 - rc.c1 + 1) * (rc.r2 - rc.r1 + 1) > MAX_VIGILADAS) return null;
  const watches = new Set(suyas);
  for (let r = rc.r1; r <= rc.r2; r++) for (let c = rc.c1; c <= rc.c2; c++) watches.add(A1(c, r));
  if (antes - suyas.length + watches.size > MAX_VIGILADAS) return null;
  if (watches.size === suyas.length) return m;
  return { ...m, sheets: m.sheets.map((s, j) => (j === i ? { ...s, watches: [...watches] } : s)) };
}

export function sinVigilada(m: SheetModel, i: number, ref: string): SheetModel {
  return {
    ...m,
    sheets: m.sheets.map((s, j) => {
      if (j !== i || !s.watches) return s;
      const { watches: antes, ...resto } = s;
      const watches = antes.filter((x) => x !== ref);
      return watches.length > 0 ? { ...resto, watches } : resto;
    }),
  };
}
