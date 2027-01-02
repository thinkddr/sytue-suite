/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * BARRAS DE ERROR de una serie: el error típico, un tanto por ciento de cada valor, unas
 * desviaciones típicas, una cantidad fija o las cantidades de un rango. Como en Excel, las de la desviación típica van
 * alrededor de la media de la serie, y las demás alrededor de cada punto. Puro: las pinta
 * `escena.ts`. La app nativa hace lo mismo (`apps/fyne/calcus/errores.go`), con los mismos
 * vectores (`test/vectores/calcus.ts`).
 */
import type { ChartAnalysis, ChartErrors, ChartSpec } from '../types';

export const ERRORES: readonly ChartErrors[] = ['stderr', 'percent', 'stdev', 'fixed', 'custom'];

/** ¿Lleva una cantidad? El error típico sale de los datos, y los valores propios, de la hoja. */
export const conCantidad = (tipo: ChartErrors): boolean => tipo !== 'stderr' && tipo !== 'custom';

/** La cantidad de la que parte cada una, si no se ha puesto otra. */
export const errorPorDefecto = (tipo: ChartErrors): number => (tipo === 'percent' ? 5 : 1);

export interface BarraDeError {
  lo: number;
  hi: number;
  /** Los extremos que llevan tope; ausente = los dos. */
  topes?: readonly number[];
}

/** Lo que mide la barra del punto `i` de la serie `k`, hacia arriba y hacia abajo. */
export type Cantidad = (k: number, i: number) => number;
export interface Cantidades {
  mas: Cantidad;
  menos: Cantidad;
}

/** Lee de la hoja las cantidades de esos dos rangos. */
export type LeerCantidades = (mas: string | undefined, menos: string | undefined) => Cantidades;

/** El gráfico con cada rango suyo donde diga `mover` (null = ya no está). Sin el de sus datos
 *  no hay gráfico, y sin los de unas barras de error no hay barras. */
export function conRangos(g: ChartSpec, mover: (ref: string) => string | null): ChartSpec | null {
  const range = mover(g.range);
  if (!range) return null;
  const { seriesAnalysis } = g;
  return {
    ...conErroresEn(g, mover),
    range,
    ...(seriesAnalysis && {
      seriesAnalysis: seriesAnalysis.map((a) => a && conErroresEn(a, mover)),
    }),
  };
}

function conErroresEn<T extends ChartAnalysis>(g: T, mover: (ref: string) => string | null): T {
  const out = { ...g };
  for (const [tipo, mas, menos] of [
    ['errors', 'errorPlus', 'errorMinus'],
    ['errorsX', 'errorXPlus', 'errorXMinus'],
  ] as const) {
    for (const k of [mas, menos]) {
      const nuevo = g[k] === undefined ? null : mover(g[k]);
      if (nuevo) out[k] = nuevo;
      else delete out[k];
    }
    if (out[tipo] === 'custom' && !out[mas] && !out[menos]) delete out[tipo];
  }
  return out;
}

/** La barra de cada punto; null en los huecos. [] si no hay de qué (una sola cifra no tiene
 *  desviación). `propias` son las cantidades de los valores propios, y `k`, el puesto de la serie. */
export function erroresDe(
  ys: readonly number[],
  tipo: ChartErrors,
  cantidad = errorPorDefecto(tipo),
  propias?: Cantidades,
  k = 0,
): (BarraDeError | null)[] {
  if (tipo === 'custom')
    return ys.map((v, i) => {
      const mas = propias?.mas(k, i) ?? 0;
      const menos = propias?.menos(k, i) ?? 0;
      if (!Number.isFinite(v) || (mas === 0 && menos === 0)) return null;
      const b: BarraDeError = { lo: v - menos, hi: v + mas };
      if (mas === 0) b.topes = [b.lo];
      if (menos === 0) b.topes = [b.hi];
      return b;
    });
  const vs = ys.filter((v) => Number.isFinite(v));
  const n = vs.length;
  const media = vs.reduce((s, v) => s + v, 0) / n;
  let e = cantidad;
  if (tipo === 'stderr' || tipo === 'stdev') {
    if (n < 2) return [];
    const tipica = Math.sqrt(vs.reduce((s, v) => s + (v - media) * (v - media), 0) / (n - 1));
    e = tipo === 'stderr' ? tipica / Math.sqrt(n) : tipica * cantidad;
  }
  return ys.map((v) => {
    if (!Number.isFinite(v)) return null;
    const c = tipo === 'stdev' ? media : v;
    const d = tipo === 'percent' ? (Math.abs(v) * cantidad) / 100 : e;
    return { lo: c - d, hi: c + d };
  });
}
