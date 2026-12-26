/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * IR A ESPECIAL: las celdas vacías, con fórmula, con error o con un dato escrito a mano. La
 * selección de la rejilla es un único rectángulo, así que no se eligen todas a la vez: se
 * recorren una a una, como en «Buscar». Puro. La app nativa hace lo mismo
 * (`apps/fyne/calcus/especial.go`), con los mismos vectores
 * (`test/vectores/calcus-funciones.json`).
 */
import type { SheetData } from '../types';
import { isFormula, parseRangeRef, rawText, type RangeRect } from './format';

export const CLASES_ESPECIAL = ['blank', 'formula', 'error', 'constant'] as const;
export type ClaseEspecial = (typeof CLASES_ESPECIAL)[number];

export const esClaseEspecial = (v: unknown): v is ClaseEspecial =>
  (CLASES_ESPECIAL as readonly unknown[]).includes(v);

/** Cuántas se recorren como mucho: a partir de ahí ya no se van mirando una a una. */
export const LIMITE_ESPECIAL = 1000;

export interface Celda {
  c: number;
  r: number;
}

/**
 * Las celdas de esa clase dentro del rango, por filas. `esError` mira el resultado;
 * `saltar`, las que no se ven, y las de fórmula oculta: que ahí hay una fórmula es
 * justo lo que la protección esconde.
 */
export function celdasEspeciales(
  cells: SheetData['cells'],
  rango: RangeRect,
  clase: ClaseEspecial,
  esError: (c: number, r: number) => boolean,
  saltar: (c: number, r: number) => boolean,
): Celda[] {
  const dentro = new Map<number, Set<number>>();
  const out: Celda[] = [];
  for (const [ref, html] of Object.entries(cells)) {
    const rc = parseRangeRef(ref);
    if (!rc) continue;
    const p: Celda = { c: rc.c1, r: rc.r1 };
    if (p.c < rango.c1 || p.c > rango.c2 || p.r < rango.r1 || p.r > rango.r2) continue;
    const texto = rawText(html);
    if (texto === '') continue;
    if (clase === 'blank') {
      const fila = dentro.get(p.r) ?? new Set<number>();
      dentro.set(p.r, fila.add(p.c));
      continue;
    }
    if (saltar(p.c, p.r)) continue;
    const formula = isFormula(html);
    const vale =
      clase === 'formula' ? formula : clase === 'constant' ? !formula : esError(p.c, p.r);
    if (vale) out.push(p);
  }
  if (clase !== 'blank') {
    return out.sort((a, b) => a.r - b.r || a.c - b.c).slice(0, LIMITE_ESPECIAL);
  }
  for (let r = rango.r1; r <= rango.r2; r++) {
    for (let c = rango.c1; c <= rango.c2; c++) {
      if (dentro.get(r)?.has(c) || saltar(c, r)) continue;
      out.push({ c, r });
      if (out.length >= LIMITE_ESPECIAL) return out;
    }
  }
  return out;
}

/** La siguiente (o la anterior) a la celda activa, dando la vuelta; -1 si no hay ninguna. */
export function vecinaEspecial(celdas: readonly Celda[], desde: Celda, dir: 1 | -1): number {
  if (celdas.length === 0) return -1;
  const orden = (x: Celda): number => x.r - desde.r || x.c - desde.c;
  if (dir === 1) {
    const i = celdas.findIndex((x) => orden(x) > 0);
    return i < 0 ? 0 : i;
  }
  const i = celdas.findLastIndex((x) => orden(x) < 0);
  return i < 0 ? celdas.length - 1 : i;
}
