/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La ESCENA de los gráficos de la hoja: de un rango a rectángulos, trazos, círculos, líneas
 * y textos ya colocados. Aquí están los datos, las escalas, los ejes y los tipos de
 * siempre; los demás, en `escenaEspecial.ts`, y quién elige cuál, en `vistaGrafico.ts`.
 * Puro y sin JSX: la pinta `Chart.tsx`, y la app nativa la porta
 * (`apps/fyne/calcus/graficos.go`) con los mismos vectores (`test/vectores/calcus.ts`).
 */
import { numToCol } from '@sytue/formula/ligero';
import { niceTicks, project, type Scale } from '@sytue/ui';
import type { CellValue } from '@sytue/formula/motor';
import type { ChartSpec } from '../types';
import { CONTENT_PALETTE, HIGHLIGHT_PALETTE } from '../ribbon/primitives';
import { formatCellValue } from './format';
import type { RangeRect } from './format';
import { regionHoja } from './numfmt-mask';
import {
  admiteTendencia,
  ajustar,
  alcance,
  analisisDe,
  categoriasDe,
  ecuacion,
  prolongadas,
  tendencia,
  type AnalisisDeSerie,
} from './tendencia';
import {
  acotar,
  conCortes,
  conDatos,
  dentro,
  ejeDe,
  enPorcentaje,
  esPorcentual,
  fraccion,
  scaleOf,
  tramosDentro,
  type Eje,
  type Punto,
} from './ejeGrafico';
import { erroresDe, type BarraDeError, type LeerCantidades } from './errores';

/* ---------- Paleta (solo hex ya permitidos: CONTENT/HIGHLIGHT_PALETTE) ---------- */

/** Orden FIJO de series (nunca ciclado): azul, rojo, verde, violeta, ámbar,
 *  rosa, verde azulado. Más series que colores no se pintan. */
export const SERIES_COLORS: readonly string[] = [
  CONTENT_PALETTE[8], // #2563EB azul
  CONTENT_PALETTE[5], // #DC2626 rojo
  CONTENT_PALETTE[7], // #16A34A verde
  CONTENT_PALETTE[9], // #7C3AED violeta
  CONTENT_PALETTE[6], // #D97706 ámbar
  CONTENT_PALETTE[10], // #DB2777 rosa
  CONTENT_PALETTE[11], // #0D9488 verde azulado
];

export const INK = CONTENT_PALETTE[0]; // título sobre papel
export const MUTED = CONTENT_PALETTE[1]; // rótulos de ejes y leyenda
export const AXIS_COLOR = CONTENT_PALETTE[2]; // línea base del eje
export const PAPER = CONTENT_PALETTE[3]; // separación entre marcas (porciones, puntos)
export const OTHER = CONTENT_PALETTE[2]; // porción «Otros»: neutra a propósito
export const GRID_LINE = HIGHLIGHT_PALETTE[6]; // #E2E8F0 hairlines de la retícula

// El anillo canónico vive en `@sytue/ui/styles.css` (.sytue-focus-ring).

const NUM = new Intl.NumberFormat('es-ES', { maximumFractionDigits: 2 });
/** Número de un rótulo de eje o de dato: hasta dos decimales, con los separadores de aquí. */
export const fmtNum = (n: number): string => {
  const { decimal, miles } = regionHoja();
  return NUM.format(n).replace(/[.,]/g, (x) => (x === ',' ? decimal : miles));
};

/** El separador de decimales de aquí en un número ya escrito con punto. */
const conComa = (s: string): string => s.replace('.', regionHoja().decimal);

/* ---------- Medidas ---------- */

/** El lienzo de referencia: la tarjeta por defecto (w-80, 280 px con el borde) deja
 *  278 px de SVG, que es este viewBox de 320×180 visto a 278/320. Cambiar el tamaño
 *  del gráfico agranda el viewBox en la misma proporción: los textos no crecen. */
export const BASE_W = 320;
export const BASE_H = 180;
/** px de pantalla por unidad del viewBox. */
export const CHART_K = 278 / 320;
/** Tamaño por defecto del ÁREA del gráfico (el SVG) en px de maqueta. */
export const DEFAULT_PLOT_W = 278;
export const DEFAULT_PLOT_H = (278 * BASE_H) / BASE_W;
/** Ancho de la leyenda a la derecha (w-24) y su borde. */
export const LEGEND_SIDE_W = 84;

export const PAD_T = 10;
export const PAD_R = 8;
export const PAD_B = 20;
export const PAD_L = 42;
/** Holgura derecha AMPLIADA cuando hay eje secundario (deja sitio a sus rótulos). */
export const PAD_R2 = 34;
/** Sitio de más que ocupa un título de eje. */
const AXIS_TITLE = 12;

/** Redondeo a centésima de px: escenas compactas y deterministas. */
export const px = (n: number): number => Math.round(n * 100) / 100;

/* ---------- Datos: rango → tabla { rótulos, series } ---------- */

export interface ChartSeries {
  name: string;
  values: number[];
}
export interface ChartData {
  labels: string[];
  series: ChartSeries[];
}

/** Lector del rango en el sentido de las series: con `byRow`, se traspone (cada FILA
 *  es una serie), que es el «Cambiar filas/columnas» de Excel. */
export function oriented(
  rect: RangeRect,
  get: (c: number, r: number) => CellValue,
  byRow: boolean,
): { rect: RangeRect; get: (c: number, r: number) => CellValue } {
  if (!byRow) return { rect, get };
  return {
    rect: { c1: rect.r1, r1: rect.c1, c2: rect.r2, r2: rect.c2 },
    get: (c, r) => get(r, c),
  };
}

/**
 * Interpreta el rango como tabla: con ≥2 columnas la PRIMERA es la de rótulos de
 * categoría; si además la primera fila de las columnas de datos es TODA texto, es
 * cabecera (nombra cada serie). Los valores no numéricos cuentan como 0. Sin columna
 * de rótulos se usa el número de fila; sin cabecera, la letra de columna. Con
 * `byRow` todo lo anterior vale cambiando filas por columnas.
 *
 * Con `headerRow` la primera fila ES la cabecera aunque traiga números: es la rejilla
 * de datos de un gráfico de Docus o Diapos, que lo dice en su editor («1.ª fila:
 * nombres de serie»). Con años («2025», «2026») la cabecera se pintaba como datos.
 *
 * `vacio` es lo que cuenta una celda sin número (NaN en los tipos que la saltan) y
 * `rotulos: false` dice que la primera columna también es de datos.
 */
export function extractChartData(
  rect0: RangeRect,
  get0: (c: number, r: number) => CellValue,
  byRow = false,
  headerRow = false,
  ver0: (c: number, r: number) => string = (c, r) => formatCellValue(get0(c, r)),
  { vacio = 0, rotulos = true }: { vacio?: number; rotulos?: boolean } = {},
): ChartData {
  const { rect, get } = oriented(rect0, get0, byRow);
  const ver = (c: number, r: number): string => (byRow ? ver0(r, c) : ver0(c, r));
  const name = (i: number): string => (byRow ? String(i + 1) : numToCol(i));
  const isText = (v: CellValue): boolean => typeof v === 'string' && v !== '';
  const hasLabelCol = rotulos && rect.c2 > rect.c1;
  const dataC1 = hasLabelCol ? rect.c1 + 1 : rect.c1;
  let header = rect.r2 > rect.r1;
  for (let c = dataC1; header && !headerRow && c <= rect.c2; c++) {
    if (!isText(get(c, rect.r1))) header = false;
  }
  const dataR1 = header ? rect.r1 + 1 : rect.r1;
  const labels: string[] = [];
  for (let r = dataR1; r <= rect.r2; r++) {
    labels.push(hasLabelCol ? ver(rect.c1, r) : byRow ? numToCol(r) : String(r + 1));
  }
  const series: ChartSeries[] = [];
  for (let c = dataC1; c <= rect.c2; c++) {
    const values: number[] = [];
    for (let r = dataR1; r <= rect.r2; r++) {
      const v = get(c, r);
      values.push(typeof v === 'number' && Number.isFinite(v) ? v : vacio);
    }
    series.push({ name: (header && ver(c, rect.r1)) || name(c), values });
  }
  return { labels, series };
}

/** Datos de dispersión (pares XY): 1.ª columna = X numérica CRUDA (no rótulos),
 *  resto = series Y; cabecera solo si la 1.ª fila es toda texto. Los valores no
 *  numéricos quedan como NaN y se descartan al pintar. */
export interface ChartXY {
  x: number[];
  series: ChartSeries[];
}
export function extractXY(
  rect0: RangeRect,
  get0: (c: number, r: number) => CellValue,
  byRow = false,
): ChartXY {
  const { rect, get } = oriented(rect0, get0, byRow);
  const isText = (v: CellValue): boolean => typeof v === 'string' && v !== '';
  let header = rect.r2 > rect.r1;
  for (let c = rect.c1; header && c <= rect.c2; c++) if (!isText(get(c, rect.r1))) header = false;
  const dataR1 = header ? rect.r1 + 1 : rect.r1;
  const num = (c: number, r: number): number => {
    const v = get(c, r);
    return typeof v === 'number' && Number.isFinite(v) ? v : NaN;
  };
  const x: number[] = [];
  for (let r = dataR1; r <= rect.r2; r++) x.push(num(rect.c1, r));
  const series: ChartSeries[] = [];
  for (let c = rect.c1 + 1; c <= rect.c2; c++) {
    const values: number[] = [];
    for (let r = dataR1; r <= rect.r2; r++) values.push(num(c, r));
    series.push({
      name: header ? formatCellValue(get(c, rect.r1)) : byRow ? String(c + 1) : numToCol(c),
      values,
    });
  }
  return { x, series };
}

/* ---------- Escala del eje de valores ---------- */

export { niceTicks, project, scaleOf, type Scale };

/** Vértice `i` de un polígono regular de `n` lados (i=0 arriba, sentido horario)
 *  a fracción `frac∈[0,1]` del radio `R` desde (cx,cy). Base del radar. */
export function polarPoint(
  cx: number,
  cy: number,
  R: number,
  i: number,
  n: number,
  frac: number,
): { x: number; y: number } {
  const a = -Math.PI / 2 + (i / Math.max(1, n)) * 2 * Math.PI;
  return { x: cx + R * frac * Math.cos(a), y: cy + R * frac * Math.sin(a) };
}

/* ---------- La escena ---------- */

/** Una marca de la escena, en unidades del viewBox. `title` es el rótulo emergente. */
export type ChartMark =
  | {
      k: 'rect';
      x: number;
      y: number;
      w: number;
      h: number;
      fill: string;
      title?: string;
    }
  | {
      k: 'path';
      d: string;
      fill: string;
      /** Opacidad del relleno (áreas, radar); ausente = 1. */
      op?: number;
      stroke?: string;
      sw?: number;
      /** Trazo redondeado (líneas y radar). */
      round?: boolean;
      title?: string;
    }
  | {
      k: 'circle';
      cx: number;
      cy: number;
      r: number;
      fill: string;
      op?: number;
      stroke?: string;
      sw?: number;
      title?: string;
    }
  | { k: 'line'; x1: number; y1: number; x2: number; y2: number; stroke: string }
  | {
      k: 'text';
      x: number;
      y: number;
      text: string;
      size: number;
      fill: string;
      anchor: 'start' | 'middle' | 'end';
    };

export interface ChartScene {
  /** viewBox (unidades del SVG); se pinta a `CHART_K` px por unidad. */
  w: number;
  h: number;
  marks: ChartMark[];
}

export interface LegendItem {
  name: string;
  color: string;
}

/** Color de la serie (o porción) `k`: el elegido en el editor o el de su puesto. Los totales
 *  de una cascada van en gris: no suben ni bajan. */
export function seriesColor(spec: Pick<ChartSpec, 'colors' | 'type'>, k: number): string {
  const c = spec.colors?.[k];
  if (c) return c;
  return spec.type === 'waterfall' && k === 2 ? MUTED : (SERIES_COLORS[k] ?? OTHER);
}

/** Los rótulos de un gráfico que no salen de la hoja, en el idioma de la interfaz. */
export interface TextosGrafico {
  /** La porción que junta las que no caben. */
  otros: string;
  /** «Tendencia de Ventas»; ausente = el nombre de la serie. */
  tendencia?: RotuloTendencia;
  /** Lo que sube, lo que baja y los totales de una cascada (y las velas de una cotización). */
  sube: string;
  baja: string;
  total: string;
  /** La línea de un Pareto. */
  acumulado: string;
}

/** Tipos con eje de categorías y valores en vertical. */
export const CARTESIAN_TYPES = new Set<ChartSpec['type']>(['bar', 'line', 'area', 'combo']);
/** Tipos que se pueden apilar. */
export const STACKABLE_TYPES = new Set<ChartSpec['type']>(['bar', 'hbar', 'area']);
/** Tipos con ejes (títulos de eje y retícula). */
export const AXIS_TYPES = new Set<ChartSpec['type']>([
  'bar',
  'hbar',
  'line',
  'area',
  'combo',
  'scatter',
  'waterfall',
  'histogram',
  'pareto',
  'box',
  'bubble',
  'stock',
]);

/** Tamaño del viewBox de un gráfico: el área en px (o la de por defecto) entre CHART_K,
 *  menos la leyenda a la derecha si la hay. */
export function sceneSize(
  spec: Pick<ChartSpec, 'w' | 'h' | 'legend'>,
  legendShown: boolean,
): { w: number; h: number } {
  const plotW =
    (spec.w ?? DEFAULT_PLOT_W) - (legendShown && spec.legend === 'right' ? LEGEND_SIDE_W + 1 : 0);
  return { w: px(plotW / CHART_K), h: px((spec.h ?? DEFAULT_PLOT_H) / CHART_K) };
}

/** Recorta un rótulo largo con «…». */
export const clip = (t: string, n: number): string => (t.length > n ? `${t.slice(0, n - 1)}…` : t);

export interface Frame {
  W: number;
  H: number;
  l: number;
  r: number;
  t: number;
  b: number;
}
export const plotW = (f: Frame): number => f.W - f.l - f.r;
export const plotH = (f: Frame): number => f.H - f.t - f.b;

export function frameFor(spec: ChartSpec, w: number, h: number, padR: number): Frame {
  return {
    W: w,
    H: h,
    l: PAD_L,
    r: padR,
    t: PAD_T + (spec.yTitle ? AXIS_TITLE : 0),
    b: PAD_B + (spec.xTitle ? AXIS_TITLE : 0),
  };
}

export const yOf = (f: Frame, sc: Eje, v: number): number =>
  f.t + (sc.log ? 1 - fraccion(sc, v) : (sc.max - v) / (sc.max - sc.min)) * plotH(f);

/** El rótulo de una marca del eje de valores. */
const rotuloDeMarca = (sc: Eje, t: number): string => {
  if (sc.pct) return `${fmtNum(t)} %`;
  // Las décadas pequeñas de un eje logarítmico (0,001) no caben en dos decimales.
  return sc.log && t < 0.01 ? conComa(String(t)) : fmtNum(t);
};

/** Títulos de los ejes: el de valores arriba a la izquierda (en horizontal: la app
 *  nativa no gira texto) y el de categorías centrado debajo. */
export function axisTitles(spec: ChartSpec, f: Frame, out: ChartMark[]): void {
  if (spec.yTitle) {
    out.push({
      k: 'text',
      x: 4,
      y: 12,
      text: clip(spec.yTitle, 40),
      size: 9,
      fill: MUTED,
      anchor: 'start',
    });
  }
  if (spec.xTitle) {
    out.push({
      k: 'text',
      x: px(f.l + plotW(f) / 2),
      y: px(f.H - 4),
      text: clip(spec.xTitle, 40),
      size: 9,
      fill: MUTED,
      anchor: 'middle',
    });
  }
}

/** Retícula horizontal + rótulos de valor a la izquierda + línea base. */
export function valueAxis(
  spec: ChartSpec,
  f: Frame,
  sc: Eje,
  axisY: number,
  out: ChartMark[],
): void {
  for (const t of sc.ticks) {
    const y = px(yOf(f, sc, t));
    if (spec.grid !== false)
      out.push({ k: 'line', x1: f.l, x2: f.W - f.r, y1: y, y2: y, stroke: GRID_LINE });
    out.push({
      k: 'text',
      x: f.l - 5,
      y: y + 3,
      text: rotuloDeMarca(sc, t),
      size: 9,
      fill: MUTED,
      anchor: 'end',
    });
  }
  const y = px(axisY);
  out.push({ k: 'line', x1: f.l, x2: f.W - f.r, y1: y, y2: y, stroke: AXIS_COLOR });
}

/** Rótulos de categoría bajo el eje: como mucho ~6 legibles. */
export function categoryLabels(labels: string[], f: Frame, out: ChartMark[]): void {
  const n = Math.max(1, labels.length);
  const slot = plotW(f) / n;
  const step = Math.ceil(n / 6);
  labels.forEach((t, i) => {
    if (i % step !== 0 || t === '') return;
    out.push({
      k: 'text',
      x: px(f.l + slot * (i + 0.5)),
      y: px(f.t + plotH(f) + 14),
      text: clip(t, 9),
      size: 9,
      fill: MUTED,
      anchor: 'middle',
    });
  });
}

/* ---------- Línea de tendencia ---------- */

/** «Tendencia de Ventas», en el idioma de la interfaz. */
export type RotuloTendencia = (serie: string) => string;

/**
 * Los puntos unidos a rayas, como datos de un trazo. Las rayas van en la geometría y no en
 * `stroke-dasharray` porque la escena es la misma en la app nativa.
 */
export function discontinuo(pts: readonly Punto[], raya = 5, hueco = 3): string {
  const primero = pts[0];
  if (!primero) return '';
  let { x, y } = primero;
  let d = `M${px(x)} ${px(y)}`;
  let pinta = true;
  let queda = raya;
  for (const p of pts.slice(1)) {
    let tramo = Math.sqrt((p.x - x) * (p.x - x) + (p.y - y) * (p.y - y));
    while (tramo > queda) {
      const f = queda / tramo;
      x += (p.x - x) * f;
      y += (p.y - y) * f;
      tramo -= queda;
      d += `${pinta ? 'L' : 'M'}${px(x)} ${px(y)}`;
      pinta = !pinta;
      queda = pinta ? raya : hueco;
    }
    ({ x, y } = p);
    queda -= tramo;
    if (pinta) d += `L${px(x)} ${px(y)}`;
  }
  return d;
}

/** Los puntos de una media móvil o el grado de una polinómica. */
const grano = (a: AnalisisDeSerie): number | undefined =>
  a.trend === 'poly' ? a.trendOrder : a.trendPeriod;

/** La ecuación de la tendencia de una serie, al borde derecho y sobre el final de su línea. */
function rotuloDeEcuacion(
  analisis: AnalisisDeSerie,
  xs: readonly number[],
  ys: readonly number[],
  f: Frame,
  fin: Punto | undefined,
  color: string,
): ChartMark[] {
  const { trend } = analisis;
  if (!analisis.trendEq || !trend || trend === 'avg' || !fin) return [];
  const a = ajustar(xs, ys, trend, analisis.trendOrder);
  if (!a) return [];
  return [
    {
      k: 'text',
      x: px(f.W - f.r),
      y: px(Math.min(f.t + plotH(f) - 3, Math.max(f.t + 8, fin.y - 6))),
      text: ecuacion(a, trend, conComa),
      size: 8,
      fill: color,
      anchor: 'end',
    },
  ];
}

/* ---------- Barras de error ---------- */

/** Media anchura de los topes de una barra de error. */
const TOPE = 3;

/** Las barras de error de cada serie; [] la que no lleva. */
const erroresPorSerie = (
  spec: ChartSpec,
  series: readonly ChartSeries[],
  leer: LeerCantidades | undefined,
): (BarraDeError | null)[][] =>
  series.map((s, k) => {
    const a = analisisDe(spec, k);
    if (!a.errors || !admiteTendencia(spec)) return [];
    return erroresDe(s.values, a.errors, a.errorValue, leer?.(a.errorPlus, a.errorMinus), k);
  });

const extremos = (bs: readonly (BarraDeError | null)[]): number[] =>
  bs.flatMap((b) => (b ? [b.lo, b.hi] : []));

/** Las barras de error de una serie, en un solo trazo. `en` coloca un valor: `a` lo que mide
 *  a lo largo del eje de valores y `c` a lo ancho. Un extremo fuera de los límites no lleva
 *  tope. */
function marcasDeError(
  bs: readonly (BarraDeError | null)[],
  sc: Eje,
  donde: (v: number) => number,
  centro: (i: number) => number,
  tumbadas: boolean,
): ChartMark[] {
  let d = '';
  const linea = (a1: number, c1: number, a2: number, c2: number): void => {
    d += tumbadas
      ? `M${px(a1)} ${px(c1)}L${px(a2)} ${px(c2)}`
      : `M${px(c1)} ${px(a1)}L${px(c2)} ${px(a2)}`;
  };
  bs.forEach((b, i) => {
    const c = centro(i);
    if (!b || !Number.isFinite(c) || (sc.fija && (b.hi < sc.min || b.lo > sc.max))) return;
    linea(donde(acotar(sc, b.lo)), c, donde(acotar(sc, b.hi)), c);
    for (const v of b.topes ?? [b.lo, b.hi])
      if (dentro(sc, v)) linea(donde(v), c - TOPE, donde(v), c + TOPE);
  });
  return d === '' ? [] : [{ k: 'path', d, fill: 'none', stroke: MUTED, sw: 1 }];
}

/** La tendencia de una serie: lo que vale en cada equis de `en`; sin ella, nada. */
interface Tendencia {
  a: AnalisisDeSerie;
  en: readonly number[];
  vs: (number | null)[];
}

/** La tendencia de cada serie en sus categorías (`categoriasDe`). */
const tendenciasDe = (
  spec: ChartSpec,
  series: readonly ChartSeries[],
  categorias: readonly number[],
): Tendencia[] =>
  series.map((s, k) => {
    const a = analisisDe(spec, k);
    const en = categoriasDe(a, categorias.length);
    const vs =
      a.trend && admiteTendencia(spec) && tendencia(categorias, s.values, a.trend, grano(a), en);
    return { a, en, vs: vs || [] };
  });

const numeros = (vs: readonly (number | null)[]): number[] => vs.filter((v) => v !== null);

/** Las marcas de una tendencia. Sobre barras o áreas lleva un filete de papel debajo: del
 *  color de su serie, encima de ella no se vería. */
function marcasDeTendencia(
  pts: readonly Punto[],
  color: string,
  title: string,
  filete: boolean,
): ChartMark[] {
  if (pts.length < 2) return [];
  const linea: ChartMark = {
    k: 'path',
    d: discontinuo(pts),
    fill: 'none',
    stroke: color,
    sw: 2,
    title,
  };
  if (!filete) return [linea];
  const d = pts.map((p, i) => `${i === 0 ? 'M' : 'L'}${px(p.x)} ${px(p.y)}`).join('');
  return [{ k: 'path', d, fill: 'none', stroke: PAPER, sw: 4 }, linea];
}

type CartMode = 'bar' | 'line' | 'area' | 'combo';

/** Columnas / líneas / área / combinado, con eje secundario y apilado opcionales. */
export function cartesian(
  spec: ChartSpec,
  data: ChartData,
  w: number,
  h: number,
  rotulo: RotuloTendencia,
  leer?: LeerCantidades,
): ChartMark[] {
  const mode = spec.type as CartMode;
  const out: ChartMark[] = [];
  const series = data.series.slice(0, SERIES_COLORS.length);
  const vacias = prolongadas(spec, series.length);
  const n = Math.max(1, data.labels.length + vacias);
  const stacked = spec.stacked === true && (mode === 'bar' || mode === 'area');
  const valores = series.map((s) => s.values);
  const apiladas = esPorcentual(spec) ? enPorcentaje(valores) : valores;
  const secSet = new Set(
    stacked ? [] : (spec.secondaryAxis ?? []).filter((k) => k < series.length),
  );
  const hasSec = secSet.size > 0 && secSet.size < series.length; // 2º eje solo con series en ambos lados
  const onSec = (k: number): boolean => hasSec && secSet.has(k);
  const f = frameFor(spec, w, h, hasSec ? PAD_R2 : PAD_R);
  const lineReq = (spec.lineSeries ?? []).filter((k) => k < series.length);
  const lineSet =
    mode === 'combo'
      ? new Set(lineReq.length > 0 ? lineReq : [series.length - 1])
      : new Set<number>();
  const isLine = (k: number): boolean =>
    mode === 'line' || mode === 'area' || (mode === 'combo' && lineSet.has(k));

  // Apilado: acumulados por categoría (positivos y negativos por separado, como Excel).
  const base: number[][] = series.map(() => new Array<number>(data.labels.length).fill(0));
  const top: number[][] = apiladas.map((vs) => vs.slice());
  if (stacked) {
    const pos = new Array<number>(data.labels.length).fill(0);
    const neg = new Array<number>(data.labels.length).fill(0);
    apiladas.forEach((vs, k) =>
      vs.forEach((v, i) => {
        const acc = mode === 'area' || v >= 0 ? pos : neg;
        base[k]![i] = acc[i]!;
        acc[i] = acc[i]! + v;
        top[k]![i] = acc[i]!;
      }),
    );
  }

  const baseZero = mode !== 'line';
  // La tendencia y las barras de error entran en la escala: si no, se saldrían del gráfico.
  const categorias = data.labels.map((_, i) => i + 1);
  const tend = tendenciasDe(spec, series, categorias);
  const err = erroresPorSerie(spec, series, leer);
  const conTendencia = (s: ChartSeries, k: number): number[] => [
    ...s.values,
    ...numeros(tend[k]!.vs),
    ...extremos(err[k]!),
  ];
  const scPri = ejeDe(
    stacked
      ? [...top.flat(), ...base.flat()]
      : series.flatMap((s, k) => (onSec(k) ? [] : conTendencia(s, k))),
    baseZero,
    spec,
  );
  // ponytail: el eje 2º no fuerza cero (suele llevar la línea de otra magnitud).
  const scSec = hasSec
    ? ejeDe(
        series.flatMap((s, k) => (onSec(k) ? conTendencia(s, k) : [])),
        false,
        { type: mode, min: spec.secMin, max: spec.secMax, log: spec.secLog },
      )
    : null;
  const scaleK = (k: number): Eje => (onSec(k) && scSec ? scSec : scPri);
  const axisY = yOf(f, scPri, baseZero ? acotar(scPri, 0) : scPri.min);
  axisTitles(spec, f, out);
  valueAxis(spec, f, scPri, axisY, out);

  const slot = plotW(f) / n;
  const xc = (i: number): number => f.l + slot * (i + 0.5);
  const barKs = series.map((_, k) => k).filter((k) => !isLine(k));
  const group = slot * 0.72;
  const bw = stacked ? group : group / Math.max(1, barKs.length);
  const dots = data.labels.length <= 24; // con más puntos, la línea sola
  const tip = (i: number, s: ChartSeries, v: number): string =>
    `${data.labels[i] ?? ''} — ${s.name}: ${fmtNum(v)}`;
  const labels: ChartMark[] = [];
  const techo = f.t;
  const suelo = f.t + plotH(f);
  /** Los puntos de una serie de valores; con límites puestos, los de fuera también. */
  const puntos = (vs: readonly number[], sc: Eje): Punto[] =>
    vs.map((v, i) => ({ x: xc(i), y: yOf(f, sc, v) }));
  const trazo = (pts: readonly Punto[]): string =>
    pts.map((p, i) => `${i === 0 ? 'M' : 'L'}${px(p.x)} ${px(p.y)}`).join('');
  /** El borde de un área: donde se sale de los límites va por el borde del gráfico. */
  const borde = (vs: readonly number[], sc: Eje): Punto[] => {
    const pts = puntos(vs, sc);
    if (!sc.fija) return pts;
    return conCortes(pts, 'y', techo, suelo).map((p) => ({
      x: p.x,
      y: Math.min(suelo, Math.max(techo, p.y)),
    }));
  };

  // Áreas (bajo las líneas): polígono hasta la base del eje (o la serie de debajo).
  if (mode === 'area') {
    series.forEach((s, k) => {
      const sc = scaleK(k);
      const floor = yOf(f, sc, baseZero ? acotar(sc, 0) : sc.min);
      const down = stacked
        ? borde(base[k]!, sc)
            .map((p) => `L${px(p.x)} ${px(p.y)}`)
            .reverse()
            .join('')
        : `L${px(xc(s.values.length - 1))} ${px(floor)}L${px(xc(0))} ${px(floor)}`;
      const up = trazo(borde(top[k]!, sc));
      out.push({ k: 'path', d: `${up}${down}Z`, fill: seriesColor(spec, k), op: 0.18 });
    });
  }
  // Columnas (series no-línea): agrupadas entre sí, o una encima de otra.
  barKs.forEach((k, j) => {
    const sc = scaleK(k);
    const s = series[k]!;
    s.values.forEach((v, i) => {
      if (!Number.isFinite(v)) return;
      const y0 = yOf(f, sc, acotar(sc, stacked ? base[k]![i]! : 0));
      const yv = yOf(f, sc, acotar(sc, stacked ? top[k]![i]! : v));
      const x = f.l + i * slot + (slot - group) / 2 + (stacked ? 0 : j * bw) + 1;
      const hgt = Math.abs(yv - y0);
      out.push({
        k: 'rect',
        x: px(x),
        y: px(Math.min(yv, y0)),
        w: px(Math.max(1, bw - 2)),
        h: px(hgt),
        fill: seriesColor(spec, k),
        title: tip(i, s, v),
      });
      if (spec.labels && v !== 0) {
        const cx = px(x + Math.max(1, bw - 2) / 2);
        if (stacked) {
          if (hgt >= 11)
            labels.push({
              k: 'text',
              x: cx,
              y: px((yv + y0) / 2 + 3),
              text: fmtNum(v),
              size: 8,
              fill: PAPER,
              anchor: 'middle',
            });
        } else {
          labels.push({
            k: 'text',
            x: cx,
            y: px(v >= 0 ? Math.min(yv, y0) - 2 : Math.max(yv, y0) + 8),
            text: fmtNum(v),
            size: 8,
            fill: MUTED,
            anchor: 'middle',
          });
        }
      }
    });
  });
  // Líneas (+ puntos).
  series.forEach((s, k) => {
    if (!isLine(k)) return;
    const sc = scaleK(k);
    const color = seriesColor(spec, k);
    const vals = stacked ? top[k]! : s.values;
    const d = conDatos(puntos(vals, sc), spec.blanks === 'span')
      .flatMap((pts) => (sc.fija ? tramosDentro(pts, 'y', techo, suelo) : [pts]))
      .map(trazo)
      .join('');
    out.push({
      k: 'path',
      d,
      fill: 'none',
      stroke: color,
      sw: 2,
      round: true,
    });
    vals.forEach((v, i) => {
      if (!Number.isFinite(v) || !dentro(sc, v)) return;
      const cy = px(yOf(f, sc, v));
      if (dots)
        out.push({
          k: 'circle',
          cx: px(xc(i)),
          cy,
          r: 2.5,
          fill: color,
          stroke: PAPER,
          sw: 1,
          title: tip(i, s, s.values[i] ?? 0),
        });
      if (spec.labels)
        labels.push({
          k: 'text',
          x: px(xc(i)),
          y: px(cy - 5),
          text: fmtNum(s.values[i] ?? 0),
          size: 8,
          fill: MUTED,
          anchor: 'middle',
        });
    });
  });
  tend.forEach(({ a, en, vs }, k) => {
    const sc = scaleK(k);
    const color = seriesColor(spec, k);
    const pts = vs.flatMap((v, i) => (v === null ? [] : [{ x: xc(en[i]! - 1), y: yOf(f, sc, v) }]));
    for (const p of sc.fija ? tramosDentro(pts, 'y', techo, suelo) : [pts])
      out.push(...marcasDeTendencia(p, color, rotulo(series[k]!.name), !isLine(k)));
    labels.push(...rotuloDeEcuacion(a, categorias, series[k]!.values, f, pts.at(-1), color));
  });
  err.forEach((bs, k) => {
    const sc = scaleK(k);
    const j = barKs.indexOf(k);
    const centro = (i: number): number =>
      j < 0 ? xc(i) : f.l + i * slot + (slot - group) / 2 + j * bw + bw / 2;
    out.push(...marcasDeError(bs, sc, (v) => yOf(f, sc, v), centro, false));
  });
  // Eje secundario (derecha): línea + marcas de su propia escala.
  if (scSec) {
    const x = px(f.W - PAD_R2);
    out.push({ k: 'line', x1: x, x2: x, y1: f.t, y2: px(f.t + plotH(f)), stroke: AXIS_COLOR });
    for (const t of scSec.ticks)
      out.push({
        k: 'text',
        x: px(x + 4),
        y: px(yOf(f, scSec, t) + 3),
        text: rotuloDeMarca(scSec, t),
        size: 9,
        fill: MUTED,
        anchor: 'start',
      });
  }
  categoryLabels([...data.labels, ...new Array<string>(vacias).fill('')], f, out);
  return [...out, ...labels];
}

/** Barras horizontales: categorías en vertical (la primera abajo, como Excel y Calc)
 *  y valores en horizontal; agrupadas o apiladas. */
export function horizontalBars(
  spec: ChartSpec,
  data: ChartData,
  w: number,
  h: number,
  rotulo: RotuloTendencia,
  leer?: LeerCantidades,
): ChartMark[] {
  const out: ChartMark[] = [];
  const series = data.series.slice(0, SERIES_COLORS.length);
  const n = Math.max(1, data.labels.length + prolongadas(spec, series.length));
  const stacked = spec.stacked === true;
  const f = frameFor(spec, w, h, PAD_R);
  const valores = series.map((s) => s.values);
  const apiladas = esPorcentual(spec) ? enPorcentaje(valores) : valores;
  const base: number[][] = series.map(() => new Array<number>(data.labels.length).fill(0));
  const top: number[][] = apiladas.map((vs) => vs.slice());
  if (stacked) {
    const pos = new Array<number>(data.labels.length).fill(0);
    const neg = new Array<number>(data.labels.length).fill(0);
    apiladas.forEach((vs, k) =>
      vs.forEach((v, i) => {
        const acc = v >= 0 ? pos : neg;
        base[k]![i] = acc[i]!;
        acc[i] = acc[i]! + v;
        top[k]![i] = acc[i]!;
      }),
    );
  }
  const categorias = data.labels.map((_, i) => i + 1);
  const tend = tendenciasDe(spec, series, categorias);
  const err = erroresPorSerie(spec, series, leer);
  const sc = ejeDe(
    stacked
      ? [...top.flat(), ...base.flat()]
      : [
          ...series.flatMap((s) => s.values),
          ...tend.flatMap((x) => numeros(x.vs)),
          ...err.flatMap(extremos),
        ],
    true,
    spec,
  );
  const xOf = (v: number): number =>
    sc.log ? f.l + fraccion(sc, v) * plotW(f) : project(v, sc.min, sc.max, f.l, f.W - f.r);
  axisTitles(spec, f, out);
  for (const t of sc.ticks) {
    const x = px(xOf(t));
    if (spec.grid !== false)
      out.push({ k: 'line', x1: x, x2: x, y1: f.t, y2: px(f.t + plotH(f)), stroke: GRID_LINE });
    out.push({
      k: 'text',
      x,
      y: px(f.t + plotH(f) + 14),
      text: rotuloDeMarca(sc, t),
      size: 9,
      fill: MUTED,
      anchor: 'middle',
    });
  }
  const x0 = px(xOf(acotar(sc, 0)));
  out.push({ k: 'line', x1: x0, x2: x0, y1: f.t, y2: px(f.t + plotH(f)), stroke: AXIS_COLOR });
  const slot = plotH(f) / n;
  const group = slot * 0.72;
  const bh = stacked ? group : group / Math.max(1, series.length);
  const labels: ChartMark[] = [];
  const step = Math.ceil(n / 8);
  data.labels.forEach((t, i) => {
    if (i % step !== 0 || t === '') return;
    out.push({
      k: 'text',
      x: f.l - 5,
      y: px(f.t + (n - 1 - i) * slot + slot / 2 + 3),
      text: clip(t, 9),
      size: 9,
      fill: MUTED,
      anchor: 'end',
    });
  });
  series.forEach((s, k) => {
    s.values.forEach((v, i) => {
      const a = xOf(acotar(sc, stacked ? base[k]![i]! : 0));
      const b = xOf(acotar(sc, stacked ? top[k]![i]! : v));
      const y = f.t + (n - 1 - i) * slot + (slot - group) / 2 + (stacked ? 0 : k * bh) + 1;
      const hh = Math.max(1, bh - 2);
      out.push({
        k: 'rect',
        x: px(Math.min(a, b)),
        y: px(y),
        w: px(Math.abs(b - a)),
        h: px(hh),
        fill: seriesColor(spec, k),
        title: `${data.labels[i] ?? ''} — ${s.name}: ${fmtNum(v)}`,
      });
      if (spec.labels && v !== 0) {
        if (stacked) {
          if (Math.abs(b - a) >= 18)
            labels.push({
              k: 'text',
              x: px((a + b) / 2),
              y: px(y + hh / 2 + 3),
              text: fmtNum(v),
              size: 8,
              fill: PAPER,
              anchor: 'middle',
            });
        } else {
          labels.push({
            k: 'text',
            x: px(v >= 0 ? Math.max(a, b) + 3 : Math.min(a, b) - 3),
            y: px(y + hh / 2 + 3),
            text: fmtNum(v),
            size: 8,
            fill: MUTED,
            anchor: v >= 0 ? 'start' : 'end',
          });
        }
      }
    });
  });
  tend.forEach(({ a, en, vs }, k) => {
    const color = seriesColor(spec, k);
    const pts = vs.flatMap((v, i) =>
      v === null ? [] : [{ x: xOf(v), y: f.t + (n - en[i]!) * slot + slot / 2 }],
    );
    for (const p of sc.fija ? tramosDentro(pts, 'x', f.l, f.W - f.r) : [pts])
      out.push(...marcasDeTendencia(p, color, rotulo(series[k]!.name), true));
    labels.push(...rotuloDeEcuacion(a, categorias, series[k]!.values, f, pts.at(-1), color));
  });
  err.forEach((bs, k) => {
    const centro = (i: number): number =>
      f.t + (n - 1 - i) * slot + (slot - group) / 2 + k * bh + bh / 2;
    out.push(...marcasDeError(bs, sc, xOf, centro, true));
  });
  return [...out, ...labels];
}

export function scatter(
  spec: ChartSpec,
  xy: ChartXY,
  labels0: string[],
  w: number,
  h: number,
  rotulo: RotuloTendencia,
  leer?: LeerCantidades,
): ChartMark[] {
  const out: ChartMark[] = [];
  const f = frameFor(spec, w, h, PAD_R);
  // Sin columnas Y (rango de una sola columna): valor frente al índice de fila.
  const ySeries = xy.series.length > 0 ? xy.series : [{ name: labels0[0] ?? '', values: xy.x }];
  const xs = xy.series.length > 0 ? xy.x : xy.x.map((_, i) => i);
  const xsFin = xs.filter((v) => Number.isFinite(v));
  // La recta y la curva se dibujan por 25 puntos de lado a lado; la media móvil, por los suyos.
  const x0 = xsFin.length ? Math.min(...xsFin) : 0;
  const x1 = xsFin.length ? Math.max(...xsFin) : 1;
  const pintadas = ySeries.slice(0, SERIES_COLORS.length);
  const bordes = [x0, x1];
  const tend = pintadas.map((s, k): Tendencia => {
    const a = analisisDe(spec, k);
    const { trend } = a;
    if (!trend) return { a, en: [], vs: [] };
    const { atras, delante } = alcance(a);
    // Hacia atrás no pasa del cero donde hace falta el logaritmo de la equis.
    const desde = (trend === 'log' || trend === 'power') && x0 - atras <= 0 ? x0 : x0 - atras;
    const hasta = x1 + delante;
    bordes.push(desde, hasta);
    const en =
      trend === 'avg'
        ? xs
        : Array.from({ length: 25 }, (_, i) => desde + ((hasta - desde) * i) / 24);
    return { a, en, vs: tendencia(xs, s.values, trend, grano(a), en) ?? [] };
  });
  const err = erroresPorSerie(spec, pintadas, leer);
  const errX = pintadas.map((_, k) => {
    const a = analisisDe(spec, k);
    if (!a.errorsX) return [];
    return erroresDe(xs, a.errorsX, a.errorXValue, leer?.(a.errorXPlus, a.errorXMinus), k);
  });
  bordes.push(...errX.flatMap(extremos));
  const yFin = [
    ...ySeries.flatMap((s) => s.values),
    ...tend.flatMap((t) => numeros(t.vs)),
    ...err.flatMap(extremos),
  ].filter((v) => Number.isFinite(v));
  const xsc = niceTicks(Math.min(...bordes), Math.max(...bordes));
  const ysc = ejeDe(yFin.length > 0 ? yFin : [1], true, spec);
  const xOf = (v: number): number => project(v, xsc.min, xsc.max, f.l, f.W - f.r);
  axisTitles(spec, f, out);
  valueAxis(spec, f, ysc, yOf(f, ysc, ysc.min), out);
  for (const t of xsc.ticks)
    out.push({
      k: 'text',
      x: px(xOf(t)),
      y: px(f.t + plotH(f) + 14),
      text: fmtNum(t),
      size: 9,
      fill: MUTED,
      anchor: 'middle',
    });
  const labels: ChartMark[] = [];
  pintadas.forEach((s, k) => {
    const color = seriesColor(spec, k);
    s.values.forEach((v, i) => {
      const xv = xs[i];
      if (xv === undefined || !Number.isFinite(xv) || !Number.isFinite(v)) return;
      if (!dentro(ysc, v)) return;
      const cx = px(xOf(xv));
      const cy = px(yOf(f, ysc, v));
      out.push({
        k: 'circle',
        cx,
        cy,
        r: 2.6,
        fill: color,
        op: 0.85,
        title: `${s.name}: (${fmtNum(xv)}, ${fmtNum(v)})`,
      });
      if (spec.labels)
        labels.push({
          k: 'text',
          x: cx,
          y: px(cy - 5),
          text: fmtNum(v),
          size: 8,
          fill: MUTED,
          anchor: 'middle',
        });
    });
  });
  tend.forEach(({ a, en, vs }, k) => {
    const pts = vs.flatMap((v, i) => {
      const xv = en[i];
      return v === null || xv === undefined || !Number.isFinite(xv)
        ? []
        : [{ x: xOf(xv), y: yOf(f, ysc, v) }];
    });
    const color = seriesColor(spec, k);
    for (const p of ysc.fija ? tramosDentro(pts, 'y', f.t, f.t + plotH(f)) : [pts])
      out.push(...marcasDeTendencia(p, color, rotulo(ySeries[k]!.name), false));
    labels.push(...rotuloDeEcuacion(a, xs, ySeries[k]!.values, f, pts.at(-1), color));
  });
  err.forEach((bs) => {
    const centro = (i: number): number => xOf(xs[i] ?? NaN);
    out.push(...marcasDeError(bs, ysc, (v) => yOf(f, ysc, v), centro, false));
  });
  errX.forEach((bs, k) => {
    const centro = (i: number): number => {
      const v = ySeries[k]!.values[i] ?? NaN;
      return dentro(ysc, v) ? yOf(f, ysc, v) : NaN;
    };
    out.push(...marcasDeError(bs, xsc, xOf, centro, true));
  });
  return [...out, ...labels];
}

export function radar(spec: ChartSpec, data: ChartData, w: number, h: number): ChartMark[] {
  const out: ChartMark[] = [];
  const series = data.series.slice(0, SERIES_COLORS.length);
  const n = data.labels.length;
  const max = Math.max(1, 0, ...series.flatMap((s) => s.values).filter((v) => Number.isFinite(v)));
  const cx = w / 2;
  const cy = h / 2;
  const R = Math.min(h - PAD_T - PAD_B, h) / 2 - 8;
  const poly = (frac: (i: number) => number): string =>
    data.labels
      .map((_, i) => {
        const p = polarPoint(cx, cy, R, i, n, frac(i));
        return `${i === 0 ? 'M' : 'L'}${px(p.x)} ${px(p.y)}`;
      })
      .join('') + 'Z';
  for (const fr of [0.5, 1])
    out.push({ k: 'path', d: poly(() => fr), fill: 'none', stroke: GRID_LINE, sw: 1 });
  data.labels.forEach((_, i) => {
    const p = polarPoint(cx, cy, R, i, n, 1);
    out.push({ k: 'line', x1: px(cx), y1: px(cy), x2: px(p.x), y2: px(p.y), stroke: GRID_LINE });
  });
  series.forEach((s, k) => {
    const color = seriesColor(spec, k);
    out.push({
      k: 'path',
      d: poly((i) => Math.max(0, s.values[i] ?? 0) / max),
      fill: color,
      op: 0.14,
      stroke: color,
      sw: 1.5,
      round: true,
      title: s.name,
    });
  });
  data.labels.forEach((t, i) => {
    const p = polarPoint(cx, cy, R, i, n, 1.12);
    out.push({
      k: 'text',
      x: px(p.x),
      y: px(p.y + 3),
      text: clip(t, 7),
      size: 8,
      fill: MUTED,
      anchor: 'middle',
    });
  });
  return out;
}

export interface PiePart {
  name: string;
  value: number;
  color: string;
}

/** Porciones del circular: solo valores > 0 de la PRIMERA serie; a partir de
 *  la séptima categoría se agrupan en «Otros» (neutro) para no ciclar tonos. */
export function pieParts(spec: ChartSpec, data: ChartData, otherLabel: string): PiePart[] {
  const first = data.series[0];
  if (!first) return [];
  const pos = data.labels
    .map((name, i) => ({ name, value: Math.max(0, first.values[i] ?? 0) }))
    .filter((p) => p.value > 0);
  if (pos.length <= SERIES_COLORS.length) {
    return pos.map((p, i) => ({ ...p, color: seriesColor(spec, i) }));
  }
  const head = pos.slice(0, SERIES_COLORS.length - 1);
  const rest = pos.slice(SERIES_COLORS.length - 1).reduce((sum, p) => sum + p.value, 0);
  return [
    ...head.map((p, i) => ({ ...p, color: seriesColor(spec, i) })),
    { name: otherLabel, value: rest, color: OTHER },
  ];
}

export function pie(spec: ChartSpec, parts: readonly PiePart[], w: number, h: number): ChartMark[] {
  const out: ChartMark[] = [];
  const total = parts.reduce((sum, p) => sum + p.value, 0);
  const cx = w / 2;
  const cy = h / 2;
  const r = h / 2 - 12;
  const donut = spec.type === 'donut';
  const labels: ChartMark[] = [];
  let a = -Math.PI / 2; // arranca a las 12 y gira en el sentido del reloj
  parts.forEach((p) => {
    const frac = p.value / total;
    const a1 = a + frac * 2 * Math.PI;
    const title = `${p.name}: ${fmtNum(p.value)} (${fmtNum(frac * 100)} %)`;
    if (frac > 0.9995) {
      out.push({
        k: 'circle',
        cx: px(cx),
        cy: px(cy),
        r: px(r),
        fill: p.color,
        stroke: PAPER,
        sw: 2,
        title,
      });
    } else {
      const x0 = cx + r * Math.cos(a);
      const y0 = cy + r * Math.sin(a);
      const x1 = cx + r * Math.cos(a1);
      const y1 = cy + r * Math.sin(a1);
      out.push({
        k: 'path',
        d: `M${px(cx)} ${px(cy)}L${px(x0)} ${px(y0)}A${px(r)} ${px(r)} 0 ${frac > 0.5 ? 1 : 0} 1 ${px(x1)} ${px(y1)}Z`,
        fill: p.color,
        stroke: PAPER,
        sw: 2,
        title,
      });
    }
    if (spec.labels && frac >= 0.05) {
      const mid = (a + a1) / 2;
      const rr = r * (donut ? 0.79 : 0.62);
      labels.push({
        k: 'text',
        x: px(cx + rr * Math.cos(mid)),
        y: px(cy + rr * Math.sin(mid) + 3),
        text: `${fmtNum(Math.round(frac * 100))} %`,
        size: 8,
        fill: PAPER,
        anchor: 'middle',
      });
    }
    a = a1;
  });
  // Anillo: el circular con un hueco central en color papel (donut de Excel).
  if (donut) out.push({ k: 'circle', cx: px(cx), cy: px(cy), r: px(r * 0.58), fill: PAPER });
  return [...out, ...labels];
}
