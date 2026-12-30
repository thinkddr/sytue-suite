/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Escribir una tabla dinámica en la hoja: leer su origen del motor, calcularla con
 * `computePivotTable` y volcar la rejilla como celdas normales, con su negrita y su
 * formato de número. Lo que ocupó la vez anterior se vacía antes, para que una tabla
 * que encoge no deje filas viejas debajo.
 *
 * No toca el estado del lienzo: devuelve la hoja nueva y la definición con su rango.
 */
import {
  formatNumber,
  numToCol,
  textoForzado,
  type CellValue,
  type Engine,
} from '@sytue/formula/motor';
import type { CellStyle, NumFmt, SheetData, SheetModel } from '../types';
import type { DocsKey } from '../../i18n';
import { serialDeHoy } from './atajosHoja';
import {
  MAX_SANGRIA,
  applyNumFmt,
  escapeHtml,
  formatCellValue,
  parseRangeRef,
  verCelda,
} from './format';
import { formatWithMask } from './numfmt-mask';
import {
  agrupar,
  computePivotTable,
  desagrupar,
  pivotDetail,
  pivotElements,
  pivotValues,
} from './pivot';
import type { ChartData } from './escena';
import { MAX_COLS, MAX_ROWS } from './rejilla';
import { uniqueHeaderNames, uniqueTableName } from './table';
import type { PivotFn, PivotLabels, PivotLayout, SheetPivot } from './pivot';

/** Hasta dónde puede llegar la tabla: los límites de la hoja, no lo que se pinta. */
export const PIVOT_GRID = { cols: MAX_COLS, rows: MAX_ROWS } as const;

const ref = (c: number, r: number): string => `${numToCol(c)}${r + 1}`;

/** Etiqueta de catálogo de cada función de resumen. */
export const PIVOT_FN_LABEL: Record<PivotFn, DocsKey> = {
  sum: 'query.agg.sum',
  count: 'pivot.agg.count',
  avg: 'query.agg.avg',
  max: 'query.agg.max',
  min: 'query.agg.min',
  product: 'pivot.agg.product',
  countNums: 'pivot.agg.countNums',
  stdev: 'pivot.agg.stdev',
  stdevp: 'pivot.agg.stdevp',
  var: 'pivot.agg.var',
  varp: 'pivot.agg.varp',
};

/** Número de serie del día 1 del mes m de 2001 (para sacar el nombre del mes). */
const monthSerial = (m: number): number =>
  (Date.UTC(2001, m - 1, 1) - Date.UTC(1899, 11, 30)) / 86400000;

/** Los rótulos de la tabla con el catálogo. `show` lo completa writePivot con el formato
 *  de cada columna del origen. */
export function pivotLabels(
  t: (k: DocsKey, v?: Record<string, string | number>) => string,
): PivotLabels {
  return {
    blank: t('pivot.blank'),
    grand: t('sheet.total.grand'),
    totalOf: (key) => t('sheet.total.of', { key }),
    valueName: (fn, field) => t('pivot.valueOf', { fn: t(PIVOT_FN_LABEL[fn]), field }),
    all: t('pivot.all'),
    multiple: t('pivot.multiple'),
    quarter: (q) => t('pivot.quarter', { n: q }),
    // Los nombres de mes y la fecha salen de las máscaras de la hoja, las mismas que
    // pinta una celda con formato de fecha: así coinciden con lo que se ve en el origen.
    month: (m) => formatWithMask('mmm', monthSerial(m)).text,
    day: (d) => applyNumFmt({ id: 'date' }, d),
    show: (v) => formatCellValue(v),
    rowLabels: t('pivot.rowLabels'),
    today: serialDeHoy(new Date()),
  };
}

/** El `pivot` de antes ({source, target, rowField, colField?, valueField, agg}), que
 *  pueden traer las macros grabadas, como definición nueva. null si no es de antes. */
export function legacyPivot(raw: unknown): Record<string, unknown> | null {
  if (!raw || typeof raw !== 'object' || !('rowField' in raw)) return null;
  const r = raw as Record<string, unknown>;
  const agg = r['agg'] === 'count' || r['agg'] === 'avg' ? r['agg'] : 'sum';
  return {
    source: r['source'],
    anchor: r['target'],
    rows: [{ field: r['rowField'] }],
    cols: r['colField'] === undefined || r['colField'] === '' ? [] : [{ field: r['colField'] }],
    values: [{ field: r['valueField'], fn: agg }],
  };
}

export type WritePivotResult =
  { sheet: SheetData; pivot: SheetPivot } | { error: 'source' | 'overlap' | 'room' };

/** Lo que se escribe en una celda para que valga `v`. */
const crudoDe = (v: CellValue): string =>
  typeof v === 'number'
    ? formatNumber(v)
    : typeof v === 'boolean'
      ? v
        ? 'TRUE'
        : 'FALSE'
      : typeof v === 'string'
        ? textoForzado(v)
        : v.code;

/** Porcentaje de «mostrar valores como»: el de Excel, con dos decimales. */
const PERCENT: NumFmt = { id: 'percent', decimals: 2 };

/** El origen de la tabla `pv`, leído del motor: su rejilla (la fila 0, los
 *  encabezados), el formato de cada campo (el de su primera celda de datos con uno) y
 *  los rótulos con ese formato. null si el origen no se lee. Lo comparten writePivot y
 *  la segmentación de la tabla, para que los elementos se llamen igual en las dos. */
export function pivotSource(
  model: SheetModel,
  engine: Engine,
  active: number,
  pv: SheetPivot,
  labels: PivotLabels,
  size: { cols: number; rows: number } = PIVOT_GRID,
): {
  grid: CellValue[][];
  fieldFmt: (f: number) => NumFmt | undefined;
  labels: PivotLabels;
  rect: { c1: number; r1: number; c2: number; r2: number };
  sheet: SheetData;
} | null {
  const s = model.sheets[active];
  const src = pv.sourceSheet ? model.sheets.find((x) => x.name === pv.sourceSheet) : s;
  const rr = parseRangeRef(pv.source);
  if (!s || !src || !rr) return null;
  const c2 = Math.min(rr.c2, size.cols - 1);
  const r2 = Math.min(rr.r2, size.rows - 1);
  const grid: CellValue[][] = [];
  for (let r = rr.r1; r <= r2; r++) {
    const row: CellValue[] = [];
    for (let c = rr.c1; c <= c2; c++) row.push(engine.getValue(src.name, ref(c, r)));
    grid.push(row);
  }
  const fieldFmt = (f: number): NumFmt | undefined => {
    for (let r = rr.r1 + 1; r <= r2; r++) {
      const x = src.formats?.[ref(rr.c1 + f, r)];
      if (x) return x;
    }
    return undefined;
  };
  return {
    grid,
    fieldFmt,
    labels: { ...labels, show: (v, f) => verCelda(v, f >= 0 ? fieldFmt(f) : undefined) },
    rect: { c1: rr.c1, r1: rr.r1, c2, r2 },
    sheet: src,
  };
}

/** Las celdas de la hoja `s` sin lo que escribió la tabla `pv`: su contenido, su formato de número
 *  y, en el diseño compacto, la sangría de sus rótulos. */
export function sinPivot(
  s: SheetData,
  pv: { range?: string | undefined; layout?: PivotLayout | undefined },
): {
  cells: Record<string, string>;
  formats: Record<string, NumFmt>;
  styles: Record<string, CellStyle>;
} {
  const out = { cells: { ...s.cells }, formats: { ...s.formats }, styles: { ...s.styles } };
  const rr = parseRangeRef(pv.range ?? '');
  if (!rr) return out;
  for (let r = rr.r1; r <= rr.r2; r++) {
    for (let c = rr.c1; c <= rr.c2; c++) {
      delete out.cells[ref(c, r)];
      delete out.formats[ref(c, r)];
    }
    if (pv.layout === 'compact') ponSangria(out.styles, ref(rr.c1, r), 0);
  }
  return out;
}

function ponSangria(styles: Record<string, CellStyle>, k: string, n: number): void {
  if (!n && !styles[k]?.indent) return;
  const { indent: _, ...resto } = styles[k] ?? {};
  if (n) styles[k] = { ...resto, indent: Math.min(n, MAX_SANGRIA) };
  else if (Object.keys(resto).length > 0) styles[k] = resto;
  else delete styles[k];
}

/**
 * Calcula y escribe la tabla `pv` en la hoja `active` del modelo. El motor es el del
 * modelo (se leen de él los valores del origen, ya calculados).
 */
export function writePivot(
  model: SheetModel,
  engine: Engine,
  active: number,
  pv: SheetPivot,
  labels: PivotLabels,
  size: { cols: number; rows: number } = PIVOT_GRID,
): WritePivotResult {
  const s = model.sheets[active];
  const origen = pivotSource(model, engine, active, pv, labels, size);
  const at = parseRangeRef(pv.anchor);
  if (!s || !origen || !at) return { error: 'source' };
  const { grid, fieldFmt, rect: rr, sheet: src } = origen;
  const { c2, r2 } = rr;
  // Los índices de valor de la rejilla cuentan solo los campos que existen en el origen.
  const values = pivotValues(pv, grid[0]?.length ?? 0);
  const out = computePivotTable(grid, pv, origen.labels);
  const h = out.length;
  const w = Math.max(1, ...out.map((f) => f.length));
  if (at.c1 + w > size.cols || at.r1 + h > size.rows) return { error: 'room' };
  const range = { c1: at.c1, r1: at.r1, c2: at.c1 + w - 1, r2: at.r1 + h - 1 };
  if (src === s && range.c1 <= c2 && range.c2 >= rr.c1 && range.r1 <= r2 && range.r2 >= rr.r1) {
    return { error: 'overlap' };
  }

  const before = s.pivots ?? [];
  const antes = before.find((x) => x.name === pv.name);
  // Como estaba escrita: el diseño puede ser otro, y la sangría la quita el de antes.
  const { cells, formats, styles } = sinPivot(s, antes ? { ...antes, range: pv.range } : pv);
  out.forEach((fila, i) =>
    fila.forEach((cell, j) => {
      const k = ref(at.c1 + j, at.r1 + i);
      delete cells[k];
      delete formats[k];
      if (!cell) return;
      const raw = crudoDe(cell.v);
      if (raw === '') return;
      if (cell.indent) ponSangria(styles, k, cell.indent);
      cells[k] = cell.bold ? `<b>${escapeHtml(raw)}</b>` : escapeHtml(raw);
      const f = cell.fmt;
      const fmt = !f
        ? undefined
        : 'pct' in f
          ? PERCENT
          : 'field' in f
            ? fieldFmt(f.field)
            : values[f.value]?.fmt;
      if (fmt) formats[k] = fmt;
    }),
  );
  const pivot: SheetPivot = {
    ...pv,
    range: `${ref(range.c1, range.r1)}:${ref(range.c2, range.r2)}`,
  };
  const pivots = antes ? before.map((x) => (x.name === pv.name ? pivot : x)) : [...before, pivot];
  const sheet: SheetData = { ...s, cells, pivots };
  if (Object.keys(formats).length > 0) sheet.formats = formats;
  else delete sheet.formats;
  if (Object.keys(styles).length > 0) sheet.styles = styles;
  else delete sheet.styles;
  return { sheet, pivot };
}

/**
 * El detalle de la celda (c, r): los registros del origen que resume la tabla dinámica que la
 * ocupa, en una hoja aparte y como una tabla, como el doble clic de Excel. Son una copia de sus
 * valores, con su formato. null si ahí no hay un valor de una tabla dinámica.
 */
export function pivotDetailSheet(
  model: SheetModel,
  engine: Engine,
  active: number,
  c: number,
  r: number,
  labels: PivotLabels,
): Pick<SheetData, 'cells' | 'formats' | 'tables' | 'autofilter'> | null {
  for (const pv of model.sheets[active]?.pivots ?? []) {
    const rr = parseRangeRef(pv.range ?? '');
    if (!rr || c < rr.c1 || c > rr.c2 || r < rr.r1 || r > rr.r2) continue;
    const origen = pivotSource(model, engine, active, pv, labels);
    if (!origen) return null;
    const { grid, rect, sheet } = origen;
    const registros = pivotDetail(grid, pv, origen.labels, r - rr.r1, c - rr.c1);
    if (!registros) return null;
    const cells: Record<string, string> = {};
    const formats: Record<string, NumFmt> = {};
    const nombres = uniqueHeaderNames((grid[0] ?? []).map((v) => origen.labels.show(v, -1)));
    nombres.forEach((n, i) => (cells[ref(i, 0)] = `<b>${escapeHtml(textoForzado(n))}</b>`));
    registros.forEach((fila, i) =>
      grid[fila]!.forEach((v, j) => {
        const crudo = crudoDe(v);
        if (crudo === '') return;
        const k = ref(j, i + 1);
        cells[k] = escapeHtml(crudo);
        const fmt = sheet.formats?.[ref(rect.c1 + j, rect.r1 + fila)];
        if (fmt) formats[k] = fmt;
      }),
    );
    const c2 = nombres.length - 1;
    // También los de las consultas que se han quedado sin tabla: reutilizar uno las ataría a esta.
    const usados = model.sheets.flatMap((s) => [
      ...(s.tables ?? []).map((t) => t.name),
      ...(s.externalTables ?? []).map((e) => e.table),
    ]);
    return {
      cells,
      ...(Object.keys(formats).length > 0 && { formats }),
      tables: [{ name: uniqueTableName(usados), range: `A1:${ref(c2, registros.length)}` }],
      autofilter: { row: 0, c1: 0, c2 },
    };
  }
  return null;
}

/**
 * La tabla dinámica con los rótulos del rectángulo `en` juntos en un grupo nuevo o, sin
 * `nombre`, con el grupo del primero deshecho. `nombre` da el del grupo número `n`. null si ahí
 * no hay rótulos que se puedan agrupar.
 */
export function pivotRegroup(
  model: SheetModel,
  engine: Engine,
  active: number,
  en: { c1: number; r1: number; c2: number; r2: number },
  labels: PivotLabels,
  nombre?: (n: number) => string,
): SheetPivot | null {
  for (const pv of model.sheets[active]?.pivots ?? []) {
    const rr = parseRangeRef(pv.range ?? '');
    if (!rr || en.c1 < rr.c1 || en.c1 > rr.c2 || en.r1 < rr.r1 || en.r1 > rr.r2) continue;
    const origen = pivotSource(model, engine, active, pv, labels);
    if (!origen) return null;
    const elemento = pivotElements(origen.grid, pv, origen.labels);
    const e = elemento(en.r1 - rr.r1, en.c1 - rr.c1);
    if (!e) return null;
    if (!nombre) return desagrupar(pv, e);
    const claves: string[] = [];
    for (let r = en.r1; r <= Math.min(en.r2, rr.r2); r++)
      for (let c = en.c1; c <= Math.min(en.c2, rr.c2); c++) {
        const x = elemento(r - rr.r1, c - rr.c1);
        if (x?.axis === e.axis && x.i === e.i) claves.push(x.key);
      }
    const campo = pv[e.axis][e.i]!.field;
    const usados = pv[e.axis].flatMap((x) =>
      x.field === campo ? (x.groups ?? []).map((g) => g.name) : [],
    );
    let n = 1;
    while (usados.includes(nombre(n))) n++;
    return agrupar(pv, e, claves, nombre(n));
  }
  return null;
}

/**
 * Los datos de un gráfico dinámico: lo escrito en la tabla `pv`, sin sus subtotales ni sus
 * totales. Cada fila de detalle es una categoría y cada columna de detalle, una serie; con
 * varios niveles el rótulo es la ruta («Norte · Madrid»). En el diseño compacto el nivel de una
 * fila lo dice la `sangria` de su rótulo. null si la tabla no tiene valores.
 */
export function pivotChartData(
  pv: SheetPivot,
  get: (c: number, r: number) => CellValue,
  ver: (c: number, r: number) => string,
  sangria: (c: number, r: number) => number,
): ChartData | null {
  const rr = parseRangeRef(pv.range ?? '');
  const V = pv.values.length;
  if (!rr || V === 0) return null;
  const filtros = pv.filters?.length ? pv.filters.length + 1 : 0;
  const cab = rr.r1 + filtros;
  const r1 = cab + pv.cols.length + 1;
  const compacto = pv.layout === 'compact';
  const niveles = Math.max(pv.rows.length, 1);
  const c1 = rr.c1 + (compacto ? 1 : niveles);
  /** El rótulo de una fila o columna: el de cada nivel o, si no lo repite, el de antes. */
  const camino = (niveles: number, leer: (d: number) => string, antes: string[]): string => {
    for (let d = 0; d < niveles; d++) antes[d] = leer(d) || (antes[d] ?? '');
    return antes.slice(0, niveles).join(' · ');
  };
  const filas: { r: number; name: string }[] = [];
  const r2 = rr.r2 - (pv.rows.length > 0 && pv.grandRows !== false ? 1 : 0);
  let antes: string[] = [];
  for (let r = r1; r <= r2; r++) {
    // Lo que abre o cierra un grupo deja vacío el último nivel, y una fila en blanco, todos.
    const leer = (d: number): string =>
      !compacto ? ver(rr.c1 + d, r) : sangria(rr.c1, r) === d ? ver(rr.c1, r) : '';
    const name = camino(niveles, leer, antes);
    if (pv.rows.length === 0 || leer(niveles - 1) !== '') filas.push({ r, name });
  }
  const C = pv.cols.length;
  const c2 = rr.c2 - (C > 0 && pv.grandCols !== false ? V : 0);
  const series: ChartData['series'] = [];
  antes = [];
  for (let c = c1; c + V - 1 <= c2; c += V) {
    if (C > 0 && ver(c, cab + C - 1) === '') continue;
    const name = camino(C, (d) => ver(c, cab + d), antes);
    for (let i = 0; i < V; i++) {
      const valor = C === 0 || V > 1 ? ver(c + i, r1 - 1) : '';
      series.push({
        name: [name, valor].filter((x) => x !== '').join(' · '),
        values: filas.map(({ r }) => {
          const v = get(c + i, r);
          return typeof v === 'number' && Number.isFinite(v) ? v : 0;
        }),
      });
    }
  }
  return { labels: filas.map((f) => f.name), series };
}
