/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Repetir un tramo, de A a B: una sola orden que marca el principio, marca el final y,
 * a la tercera, lo quita. La pareja nativa es `apps/fyne/apps/cast/tramo.go`, con los
 * mismos casos (`testdata/tramo.json`).
 */
export interface Tramo {
  a: number | null;
  b: number | null;
}

export const SIN_TRAMO: Tramo = { a: null, b: null };
/** Menos que esto no es un tramo: es haber pulsado dos veces seguidas. */
export const TRAMO_MIN_S = 1;

/** Lo que hace la orden en ese segundo. El final antes que el principio les da la vuelta. */
export function marcarTramo(t: Tramo, s: number): Tramo {
  if (t.a === null) return { a: s, b: null };
  if (t.b !== null) return SIN_TRAMO;
  if (Math.abs(s - t.a) < TRAMO_MIN_S) return t;
  return { a: Math.min(t.a, s), b: Math.max(t.a, s) };
}

/** Adónde volver si el tramo se ha acabado, o null. */
export function vueltaDeTramo(t: Tramo, s: number): number | null {
  return t.a !== null && t.b !== null && s >= t.b ? t.a : null;
}
