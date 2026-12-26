/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * LÍNEA DE TENDENCIA de una serie: la recta de mínimos cuadrados, la exponencial (la misma
 * recta sobre los logaritmos) y la media móvil. Las fórmulas son las de Excel. Pura: la
 * pinta `Chart.tsx`. La app nativa hace lo mismo (`apps/fyne/calcus/tendencia.go`), con los
 * mismos vectores (`test/vectores/calcus-funciones.json`).
 */
import type { ChartSpec, ChartTrend } from '../types';

export const TENDENCIAS: readonly ChartTrend[] = ['linear', 'avg', 'exp'];

/** ¿Se le puede poner? Ni a los circulares ni al radar, que no tienen eje, ni a los apilados,
 *  donde lo que se ve de cada serie no es su valor. */
export function admiteTendencia(spec: Pick<ChartSpec, 'type' | 'stacked'>): boolean {
  const sinEjes = spec.type === 'pie' || spec.type === 'donut' || spec.type === 'radar';
  return !sinEjes && spec.stacked !== true;
}

/** Un valor que cuenta: ni hueco ni NaN (la dispersión deja NaN en lo que no es número). */
const vale = (v: number | null | undefined): v is number =>
  typeof v === 'number' && Number.isFinite(v);

/**
 * El valor de la tendencia en cada `x`; null donde no la hay (los primeros puntos de una
 * media móvil). Los huecos de `ys` no cuentan. null entera si no hay de qué: menos de dos
 * puntos, o una exponencial con algún valor que no es positivo. `en` son otras equis donde
 * evaluar la recta o la curva (la media móvil solo existe en sus propios puntos).
 */
export function tendencia(
  xs: readonly number[],
  ys: readonly (number | null)[],
  tipo: ChartTrend,
  periodo = 2,
  en: readonly number[] = xs,
): (number | null)[] | null {
  const pts = xs.flatMap((x, i) => {
    const y = ys[i];
    return vale(x) && vale(y) ? [{ x, y }] : [];
  });
  if (pts.length < 2) return null;
  if (tipo === 'avg') {
    if (pts.length < periodo) return null;
    return xs.map((_, i) => {
      if (!vale(ys[i]) || i < periodo - 1) return null;
      const ventana = ys.slice(i - periodo + 1, i + 1).filter(vale);
      return ventana.reduce((s, v) => s + v, 0) / ventana.length;
    });
  }
  const exp = tipo === 'exp';
  if (exp && pts.some((p) => p.y <= 0)) return null;
  const n = pts.length;
  const mx = pts.reduce((s, p) => s + p.x, 0) / n;
  const my = pts.reduce((s, p) => s + (exp ? Math.log(p.y) : p.y), 0) / n;
  let sxy = 0;
  let sxx = 0;
  for (const p of pts) {
    sxy += (p.x - mx) * ((exp ? Math.log(p.y) : p.y) - my);
    sxx += (p.x - mx) ** 2;
  }
  if (sxx === 0) return null; // todos en la misma x: no hay recta
  const m = sxy / sxx;
  const b = my - m * mx;
  return en.map((x) => (exp ? Math.exp(b + m * x) : b + m * x));
}
