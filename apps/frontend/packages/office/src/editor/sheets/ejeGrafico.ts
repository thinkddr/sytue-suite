/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El EJE DE VALORES de un gráfico cuando no es el que sale solo: con el mínimo o el máximo
 * puestos a mano, en escala logarítmica o en tanto por ciento. Lo que cae fuera de unos
 * límites no se pinta, y una línea que sale de ellos se corta en el borde, como en Excel.
 * Puro: lo usa `escena.ts`. La app nativa hace lo mismo (`apps/fyne/calcus/ejegrafico.go`),
 * con los mismos vectores (`test/vectores/calcus.ts`).
 */
import { niceTicks, type Scale } from '@sytue/ui';
import type { ChartSpec } from '../types';

export interface Eje extends Scale {
  /** Escala logarítmica: `min` es mayor que cero. */
  log?: boolean;
  /** Los datos pueden salirse: hay que cortar. */
  fija?: boolean;
  /** Los valores son tantos por ciento. */
  pct?: boolean;
}

const CON_LIMITES = new Set<ChartSpec['type']>(['bar', 'hbar', 'line', 'area', 'combo', 'scatter']);

/** ¿Es un apilado al 100 %? */
export const esPorcentual = (spec: Pick<ChartSpec, 'type' | 'stacked' | 'percent'>): boolean =>
  spec.stacked === true &&
  spec.percent === true &&
  (spec.type === 'bar' || spec.type === 'hbar' || spec.type === 'area');

/** ¿Se le pueden poner límites o la escala logarítmica? Un reparto al 100 % va de 0 a 100. */
export const admiteLimites = (spec: Pick<ChartSpec, 'type' | 'stacked' | 'percent'>): boolean =>
  CON_LIMITES.has(spec.type) && !esPorcentual(spec);

/** Lo que se come el redondeo de un logaritmo o de una marca. */
const HOLGURA = 1e-9;
const limpio = (x: number): number => Number(x.toPrecision(12));

/** Escala «bonita» de un conjunto de valores; `zero` fuerza incluir el 0 (barras
 *  y áreas: un eje truncado miente). Ignora NaN y no divide por cero. */
export function scaleOf(vals: readonly number[], zero: boolean): Scale {
  const fin = vals.filter((v) => Number.isFinite(v));
  const lo = zero ? Math.min(0, ...fin) : Math.min(...fin);
  const hi = zero ? Math.max(0, ...fin) : Math.max(...fin);
  return niceTicks(lo, hi);
}

/** Las marcas de `min` a `max` de `paso` en `paso`: salen del mínimo, como en Excel. */
function marcas(min: number, max: number, siguiente: (i: number) => number): number[] {
  const out: number[] = [];
  for (let i = 0; i < 100; i++) {
    const t = siguiente(i);
    if (t > max + Math.abs(max - min) * HOLGURA) break;
    out.push(limpio(t));
  }
  return out;
}

function ejeLogaritmico(vals: readonly number[], min?: number, max?: number): Eje {
  const pos = vals.filter((v) => Number.isFinite(v) && v > 0);
  const lo =
    min !== undefined && min > 0
      ? min
      : 10 ** Math.floor(Math.log10(pos.length > 0 ? Math.min(...pos) : 1) + HOLGURA);
  let hi =
    max !== undefined && max > lo
      ? max
      : 10 ** Math.ceil(Math.log10(pos.length > 0 ? Math.max(...pos) : 10) - HOLGURA);
  if (hi <= lo) hi = lo * 10;
  const paso = Math.max(1, Math.ceil((Math.log10(hi / lo) - HOLGURA) / 6));
  return {
    min: lo,
    max: hi,
    ticks: marcas(lo, hi, (i) => lo * 10 ** (i * paso)),
    log: true,
    fija: true,
  };
}

/** El eje de unos valores con lo que pide el gráfico. Un límite que no cabe (el mínimo por
 *  encima de los datos) no cuenta. */
export function ejeDe(
  vals: readonly number[],
  zero: boolean,
  spec: Pick<ChartSpec, 'type' | 'stacked' | 'percent'> & {
    min?: number | undefined;
    max?: number | undefined;
    log?: boolean | undefined;
  },
): Eje {
  if (esPorcentual(spec)) return { ...scaleOf(vals, true), pct: true };
  const { min, max } = spec;
  if (spec.log === true) return ejeLogaritmico(vals, min, max);
  const auto = scaleOf(vals, zero);
  if (min === undefined && max === undefined) return auto;
  const lo = min ?? auto.min;
  const hi = max ?? auto.max;
  if (lo >= hi) return auto;
  const libre = niceTicks(lo, hi);
  const paso = (libre.ticks[1] ?? hi) - (libre.ticks[0] ?? lo);
  const a = min ?? libre.min;
  const b = max ?? libre.max;
  return { min: a, max: b, ticks: marcas(a, b, (i) => a + i * paso), fija: true };
}

/** Qué fracción del eje queda por debajo de `v`: 0 en el mínimo y 1 en el máximo. En uno
 *  logarítmico, lo que no es positivo cae una década por debajo del mínimo. */
export function fraccion(e: Eje, v: number): number {
  if (!e.log) return (v - e.min) / (e.max - e.min);
  const a = Math.log10(e.min);
  return ((v > 0 ? Math.log10(v) : a - 1) - a) / (Math.log10(e.max) - a);
}

/** `v`, o el límite que ha pasado. */
export const acotar = (e: Eje, v: number): number =>
  e.fija ? Math.min(e.max, Math.max(e.min, v)) : v;

/** ¿Está entre los límites? */
export const dentro = (e: Eje, v: number): boolean => !e.fija || (v >= e.min && v <= e.max);

export interface Punto {
  x: number;
  y: number;
}

/** ¿Tiene líneas que puedan saltarse una celda vacía? */
export const admiteHuecos = (type: ChartSpec['type']): boolean =>
  type === 'line' || type === 'combo';

/** Una línea, partida donde le falta un punto o, con `unir`, de una pieza. */
export function conDatos(pts: readonly Punto[], unir: boolean): Punto[][] {
  const out: Punto[][] = [];
  let tramo: Punto[] | null = null;
  for (const p of pts) {
    if (!Number.isFinite(p.y)) {
      if (!unir) tramo = null;
      continue;
    }
    if (!tramo) out.push((tramo = []));
    tramo.push(p);
  }
  return out;
}

/** Los puntos de una línea, con uno más allí donde cruza un borde de la franja. */
export function conCortes(pts: readonly Punto[], lado: 'x' | 'y', lo: number, hi: number): Punto[] {
  const out: Punto[] = [];
  pts.forEach((p, i) => {
    const a = pts[i - 1];
    if (a) {
      const cruces = [lo, hi]
        .filter((l) => (a[lado] - l) * (p[lado] - l) < 0)
        .map((l) => (l - a[lado]) / (p[lado] - a[lado]))
        .sort((x, y) => x - y);
      for (const c of cruces) out.push({ x: a.x + (p.x - a.x) * c, y: a.y + (p.y - a.y) * c });
    }
    out.push(p);
  });
  return out;
}

/** Los trozos de una línea que quedan dentro de la franja. */
export function tramosDentro(
  pts: readonly Punto[],
  lado: 'x' | 'y',
  lo: number,
  hi: number,
): Punto[][] {
  const out: Punto[][] = [];
  let tramo: Punto[] = [];
  const cs = conCortes(pts, lado, lo, hi);
  cs.forEach((p, i) => {
    const a = cs[i - 1];
    if (!a) return;
    const medio = (a[lado] + p[lado]) / 2;
    if (medio >= lo && medio <= hi) {
      if (tramo.length === 0) out.push((tramo = [a]));
      tramo.push(p);
    } else tramo = [];
  });
  return out;
}

/** Los valores de cada categoría, en tantos por ciento de lo que suma (sin signo). */
export function enPorcentaje(series: readonly (readonly number[])[]): number[][] {
  const totales = (series[0] ?? []).map((_, i) =>
    series.reduce((s, vs) => s + Math.abs(vs[i] ?? 0), 0),
  );
  return series.map((vs) => vs.map((v, i) => (totales[i] ? (v / totales[i]) * 100 : 0)));
}
