/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se ve de un gráfico de la hoja: de su `ChartSpec` y los valores calculados, la
 * escena, la leyenda y los nombres de sus series. Elige qué pinta cada tipo.
 */
import type { CellValue } from '@sytue/formula/motor';
import type { ChartSpec } from '../types';
import { parseRangeRef } from './format';
import {
  CARTESIAN_TYPES,
  SERIES_COLORS,
  cartesian,
  extractChartData,
  extractXY,
  horizontalBars,
  pie,
  pieParts,
  radar,
  scatter,
  sceneSize,
  seriesColor,
  type ChartData,
  type ChartMark,
  type ChartScene,
  type LegendItem,
  type TextosGrafico,
} from './escena';
import { admiteHuecos } from './ejeGrafico';
import type { Cantidad, Cantidades, LeerCantidades } from './errores';
import { ESPECIALES } from './escenaEspecial';
import { MAX_COLS, MAX_ROWS } from './rejilla';

/** Lo que hay que pintar de un gráfico: la escena (vacía si no hay datos), la leyenda
 *  y los nombres de sus series. `get` lee los VALORES calculados de la hoja. */
export interface ChartView {
  scene: ChartScene;
  legend: LegendItem[];
  seriesNames: string[];
  empty: boolean;
}

/** ¿Se enseña la leyenda? Con ≥2 entradas (una sola serie ya la nombra el título). */
export const legendVisible = (spec: Pick<ChartSpec, 'legend'>, items: number): boolean =>
  spec.legend !== 'none' && items >= 2;

/** Las cantidades escritas en la hoja. Un rango con varias columnas (o filas, si las series van
 *  por ellas) trae una por serie, y el de una sola celda vale para todos los puntos. Lo que no es
 *  un número no mide nada. */
export function cantidadesDe(
  mas: string | undefined,
  menos: string | undefined,
  get: (c: number, r: number) => CellValue,
  porFilas: boolean,
): Cantidades {
  const leer = (ref: string | undefined): Cantidad => {
    const r = ref === undefined ? null : parseRangeRef(ref);
    if (!r) return () => 0;
    const tumbado = r.r1 === r.r2 || (porFilas && r.c1 !== r.c2);
    const [a1, a2, b1, b2] = tumbado ? [r.c1, r.c2, r.r1, r.r2] : [r.r1, r.r2, r.c1, r.c2];
    return (k, i) => {
      const a = a1 === a2 ? a1 : a1 + i;
      const b = Math.min(b1 + k, b2);
      const v = a > a2 ? 0 : tumbado ? get(a, b) : get(b, a);
      return typeof v === 'number' && Number.isFinite(v) ? Math.abs(v) : 0;
    };
  };
  return { mas: leer(mas), menos: leer(menos) };
}

export function chartView(
  spec: ChartSpec,
  get: (c: number, r: number) => CellValue,
  textos: TextosGrafico,
  {
    ver,
    datos,
  }: {
    /** Lo que se lee en una celda: una fecha de rótulo se ve como en la hoja. */
    ver?: (c: number, r: number) => string;
    /** Los de su tabla dinámica, en lugar de los del rango. */
    datos?: ChartData | null;
  } = {},
): ChartView {
  const rect = parseRangeRef(spec.range);
  // Acotado a los límites de la hoja. Antes era A..Z × 1..100, y un gráfico sobre
  // datos importados de 500 filas pintaba solo las cien primeras sin avisar.
  // ponytail: un rango enorme escrito a mano (A1:B1048576) se lee entero; acotarlo a
  // lo usado pediría el motor aquí, que hoy solo recibe `get`.
  const clamped = rect
    ? {
        c1: Math.min(rect.c1, MAX_COLS - 1),
        c2: Math.min(rect.c2, MAX_COLS - 1),
        r1: Math.min(rect.r1, MAX_ROWS - 1),
        r2: Math.min(rect.r2, MAX_ROWS - 1),
      }
    : null;
  const byRow = spec.byRow === true;
  const rotuloTendencia = textos.tendencia ?? ((serie: string) => serie);
  const vacio = spec.blanks && admiteHuecos(spec.type) ? NaN : 0;
  const data =
    datos ?? (clamped ? extractChartData(clamped, get, byRow, false, ver, { vacio }) : null);
  const especial = ESPECIALES[spec.type];
  if (especial) {
    const g =
      data && clamped && data.labels.length > 0 && data.series.length > 0
        ? especial(spec, { data, rect: clamped, get, ver }, textos)
        : null;
    const names = g?.names ?? [];
    const { w, h } = sceneSize(spec, legendVisible(spec, names.length));
    return {
      scene: { w, h, marks: g?.pintar(w, h) ?? [] },
      legend: names.map((name, k) => ({ name, color: seriesColor(spec, k) })),
      seriesNames: names,
      empty: g === null,
    };
  }
  const isPie = spec.type === 'pie' || spec.type === 'donut';
  const parts = isPie && data ? pieParts(spec, data, textos.otros) : null;
  const legend: LegendItem[] =
    parts?.map((p) => ({ name: p.name, color: p.color })) ??
    (data?.series ?? [])
      .slice(0, SERIES_COLORS.length)
      .map((s, i) => ({ name: s.name, color: seriesColor(spec, i) }));
  const empty = !data || data.labels.length === 0 || (parts !== null && parts.length === 0);
  const { w, h } = sceneSize(spec, legendVisible(spec, legend.length));
  let marks: ChartMark[] = [];
  if (!empty && data) {
    const leer: LeerCantidades = (mas, menos) => cantidadesDe(mas, menos, get, byRow);
    if (CARTESIAN_TYPES.has(spec.type)) marks = cartesian(spec, data, w, h, rotuloTendencia, leer);
    else if (spec.type === 'hbar') marks = horizontalBars(spec, data, w, h, rotuloTendencia, leer);
    else if (spec.type === 'scatter' && clamped)
      marks = scatter(
        spec,
        extractXY(clamped, get, byRow),
        data.labels,
        w,
        h,
        rotuloTendencia,
        leer,
      );
    else if (spec.type === 'radar') marks = radar(spec, data, w, h);
    else if (parts) marks = pie(spec, parts, w, h);
  }
  return {
    scene: { w, h, marks },
    legend,
    seriesNames: (data?.series ?? []).slice(0, SERIES_COLORS.length).map((s) => s.name),
    empty,
  };
}
