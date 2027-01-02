/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La escala del eje de valores de un gráfico. Extraído de los gráficos de Calcus
 * (`packages/office/src/editor/sheets/Chart.tsx`) para compartirlo con los informes de
 * Sytue Dashboards. Puro: sin DOM.
 */

export interface Scale {
  min: number;
  max: number;
  ticks: number[];
}

/** Escala «bonita»: paso 1·2·5×10^k con ~4 divisiones que cubre [min, max]. */
export function niceTicks(min: number, max: number): Scale {
  if (!Number.isFinite(min)) min = 0;
  if (!Number.isFinite(max)) max = 0;
  if (min > max) [min, max] = [max, min];
  if (min === max) {
    if (max > 0) min = 0;
    else if (max < 0) max = 0;
    else max = 1;
  }
  const raw = (max - min) / 4;
  const mag = 10 ** Math.floor(Math.log10(raw));
  const norm = raw / mag;
  const step = (norm > 5 ? 10 : norm > 2 ? 5 : norm > 1 ? 2 : 1) * mag;
  const lo = Math.floor(min / step) * step;
  const count = Math.round((Math.ceil(max / step) * step - lo) / step);
  const ticks: number[] = [];
  for (let i = 0; i <= count; i++) ticks.push(Number((lo + i * step).toPrecision(12)));
  return { min: ticks[0] ?? 0, max: ticks[count] ?? 1, ticks };
}

/** Interpola `v∈[min,max]` a `[lo,hi]`; dominio degenerado → punto medio. */
export function project(v: number, min: number, max: number, lo: number, hi: number): number {
  return max === min ? (lo + hi) / 2 : lo + ((v - min) / (max - min)) * (hi - lo);
}
