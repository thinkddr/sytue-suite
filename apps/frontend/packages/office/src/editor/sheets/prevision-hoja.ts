/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La hoja nueva de una previsión: su tabla (`prevision.ts`) con el formato de los datos, y su
 * gráfico. La app nativa hace lo mismo en `apps/fyne/calcus/prevision.go`.
 */
import type { CellValue, Engine } from '@sytue/formula/motor';
import type { NumFmt, SheetData, SheetModel } from '../types';
import { rangoDeHoja, type RangoDeHoja } from './consolidar';
import { OTHER, SERIES_COLORS } from './escena';
import { A1, escapeHtml, sanitizeChartSpec } from './format';
import {
  leerSerie,
  maxEstacion,
  rangoDeTabla,
  tablaPrevision,
  type OrdenPrevision,
  type RotulosPrevision,
  type SeriePrevista,
} from './prevision';
import { ANCHO_SERIE } from './rejilla';
import { uniqueHeaderNames, uniqueTableName } from './table';

/** Sus columnas: cabe «Límite superior» con el botón del filtro. */
const ANCHO_TABLA = 132;

/** Por qué no se puede: no se entiende un rango, o qué falla de la serie. */
export type FalloPrevision = 'range' | 'time' | 'values' | 'season';

interface Leida {
  serie: SeriePrevista;
  /** El formato de número de sus fechas y de sus valores. */
  formatos: [NumFmt | undefined, NumFmt | undefined];
}

/** La serie que dicen los dos rangos de la orden, leída del libro. */
export function leerPrevision(
  model: SheetModel,
  engine: Engine,
  o: Pick<OrdenPrevision, 'time' | 'values' | 'agg' | 'season'>,
): Leida | FalloPrevision {
  const hojas = model.sheets.map((x) => x.name);
  const activa = hojas[model.active] ?? '';
  const rangos = [o.time, o.values].map((x) => rangoDeHoja(x, activa, hojas));
  const [a, b] = rangos;
  if (!a || !b) return 'range';
  // Una columna entera llega hasta donde hay datos.
  const usos = [a, b].map((x) => engine.usedRange(x.hoja));
  const maxCol = Math.max(...usos.map((u) => u.maxCol));
  const maxRow = Math.max(...usos.map((u) => u.maxRow));
  const celdas = ({ c1, r1, c2, r2 }: RangoDeHoja): [number, number][] => {
    const out: [number, number][] = [];
    for (let r = r1; r <= Math.min(r2, maxRow); r++)
      for (let c = c1; c <= Math.min(c2, maxCol); c++) out.push([c, r]);
    return out;
  };
  const valores = (x: RangoDeHoja): CellValue[] =>
    celdas(x).map(([c, r]) => engine.getValue(x.hoja, A1(c, r)));
  const serie = leerSerie(valores(a), valores(b), o.agg);
  if (typeof serie === 'string') return serie;
  if ((o.season ?? 0) > maxEstacion(serie)) return 'season';
  const primera = serie.titulos.some((x) => x !== '') ? 1 : 0;
  const formato = (x: RangoDeHoja): NumFmt | undefined => {
    const celda = celdas(x)[primera];
    return celda && model.sheets[hojas.indexOf(x.hoja)]?.formats?.[A1(...celda)];
  };
  return { serie, formatos: [formato(a), formato(b)] };
}

/** La hoja de la previsión, sin su nombre, o por qué no se puede. */
export function hojaPrevision(
  model: SheetModel,
  engine: Engine,
  o: OrdenPrevision,
  rotulos: RotulosPrevision,
):
  | Pick<SheetData, 'cells' | 'formats' | 'tables' | 'autofilter' | 'charts' | 'colWidths'>
  | FalloPrevision {
  const leida = leerPrevision(model, engine, o);
  if (typeof leida === 'string') return leida;
  const { serie, formatos } = leida;
  const tabla = tablaPrevision(o, serie, rotulos);
  const cells: Record<string, string> = {};
  const formats: Record<string, NumFmt> = {};
  const n = tabla.filas[0]!.length;
  const poner = (filas: string[][], c0: number, fmt: (c: number) => NumFmt | undefined): void =>
    filas.forEach((fila, r) =>
      fila.forEach((texto, c) => {
        if (texto === '') return;
        const ref = A1(c0 + c, r);
        cells[ref] = r === 0 ? `<b>${escapeHtml(texto)}</b>` : escapeHtml(texto);
        const f = r === 0 ? undefined : fmt(c);
        if (f) formats[ref] = f;
      }),
    );
  const [cabecera, ...cuerpo] = tabla.filas;
  // Lo calculado sale con todos sus decimales: sin formato, con dos.
  const [fTiempo, fValor] = formatos;
  poner([uniqueHeaderNames(cabecera!), ...cuerpo], 0, (c) =>
    c === 0 ? fTiempo : c === 1 ? fValor : (fValor ?? { id: 'number', decimals: 2 }),
  );
  poner(tabla.medidas, n + 1, (c) => (c === 1 ? { id: 'number', decimals: 4 } : undefined));
  const conLimites = n > 3;
  const grafico = sanitizeChartSpec({
    id: crypto.randomUUID(),
    type: o.bars ? (conLimites ? 'combo' : 'bar') : 'line',
    range: rangoDeTabla(tabla),
    blanks: 'gap',
    ...(o.bars && conLimites && { lineSeries: [2, 3] }),
    colors: [SERIES_COLORS[0], SERIES_COLORS[4], OTHER, OTHER].slice(0, n - 1),
    // A la derecha de la tabla; con las medidas del modelo, debajo de ellas.
    x: ANCHO_TABLA * n + ANCHO_SERIE + 24,
    y: 24 * (tabla.medidas.length + 1),
    w: 620,
    h: 300,
  });
  const usados = model.sheets.flatMap((s) => [
    ...(s.tables ?? []).map((t) => t.name),
    ...(s.externalTables ?? []).map((e) => e.table),
  ]);
  return {
    cells,
    ...(Object.keys(formats).length > 0 && { formats }),
    colWidths: Object.fromEntries(cabecera!.map((_, c) => [String(c), ANCHO_TABLA])),
    tables: [{ name: uniqueTableName(usados), range: rangoDeTabla(tabla) }],
    autofilter: { row: 0, c1: 0, c2: n - 1 },
    ...(grafico && { charts: [grafico] }),
  };
}
