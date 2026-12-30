/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La HOJA DE PREVISIÓN: de una serie (fechas y valores), una tabla con lo que hay y con lo que
 * se espera después, calculado con FORECAST.ETS y con sus límites de confianza. Puro: da los
 * textos de la tabla, con sus fórmulas; quien llama hace la hoja y le pone el gráfico. La app
 * nativa hace lo mismo (`apps/nucleo/formula/analisis/prevision.go`), con los mismos vectores
 * (`analisis/testdata/prevision.json`).
 */
import {
  formatNumber,
  instanteDe,
  juntarInstantes,
  lineaDeTiempo,
  numToCol,
  textoForzado,
  type CellValue,
  type LineaTiempo,
} from '@sytue/formula/ligero';
import type { RangeRect } from './format';

/** Más periodos no los pide nadie, y cada uno son tres fórmulas. */
export const MAX_PERIODOS_PREVISTOS = 1000;
/** El mayor periodo de estacionalidad: las horas de un año, como Excel. */
const MAX_ESTACION = 8760;

export interface OrdenPrevision {
  /** «Ventas!A1:A25»: las fechas, y los valores; sin hoja, la activa. */
  time: string;
  values: string;
  /** Cuántos se prevén; ausente, un tercio de los que hay. */
  periods?: number;
  /** La confianza de los límites, entre 0 y 1; ausente, sin límites. */
  confidence?: number;
  /** Cada cuántos periodos se repite el patrón: 0, nunca; ausente, el que se detecte. */
  season?: number;
  /** Los periodos que faltan cuentan como cero; si no, se interpolan. */
  zeros?: boolean;
  /** Qué hacer con los valores de una misma fecha, como en FORECAST.ETS; ausente, la media. */
  agg?: number;
  /** Con columnas en vez de líneas, y con las medidas del modelo al lado. */
  bars?: boolean;
  stats?: boolean;
}

const entero = (v: unknown, lo: number, hi: number): v is number =>
  typeof v === 'number' && Number.isInteger(v) && v >= lo && v <= hi;

export function saneaPrevision(v: unknown): OrdenPrevision | null {
  if (typeof v !== 'object' || v === null) return null;
  const o = v as Partial<OrdenPrevision>;
  if (typeof o.time !== 'string' || typeof o.values !== 'string') return null;
  const { confidence: conf } = o;
  return {
    time: o.time,
    values: o.values,
    ...(entero(o.periods, 1, MAX_PERIODOS_PREVISTOS) && { periods: o.periods }),
    ...(typeof conf === 'number' && conf > 0 && conf < 1 && { confidence: conf }),
    ...(entero(o.season, 0, MAX_ESTACION) && o.season !== 1 && { season: o.season }),
    ...(o.zeros === true && { zeros: true }),
    ...(entero(o.agg, 2, 7) && { agg: o.agg }),
    ...(o.bars === true && { bars: true }),
    ...(o.stats === true && { stats: true }),
  };
}

/** Una serie leída de la hoja: en orden y con un valor por fecha. */
export interface SeriePrevista {
  /** Sus encabezados; '' sin ellos. */
  titulos: [string, string];
  xs: number[];
  ys: number[];
  linea: LineaTiempo;
}

/** Cuántos periodos se prevén si no se dice. */
export const periodosPorDefecto = (n: number): number =>
  Math.min(MAX_PERIODOS_PREVISTOS, Math.max(1, Math.round(n / 3)));

const esTitulo = (v: CellValue | undefined): v is string => typeof v === 'string' && v !== '';

/** La serie de esas celdas, o qué falla: las fechas (que no lo son, son menos de tres o no van
 *  a un paso constante) o los valores (que no son números o no hay uno por fecha). Con texto en
 *  la primera celda de alguna de las dos, es su encabezado. */
export function leerSerie(
  tiempo: readonly CellValue[],
  valores: readonly CellValue[],
  agg = 1,
): SeriePrevista | 'time' | 'values' {
  if (tiempo.length !== valores.length) return 'values';
  const [t0, v0] = [tiempo[0], valores[0]];
  const cabecera = esTitulo(t0) || esTitulo(v0);
  const pares: [number, number][] = [];
  for (let i = cabecera ? 1 : 0; i < tiempo.length; i++) {
    const [x, v] = [tiempo[i]!, valores[i]!];
    if (v === '') continue; // aún no hay valor: también las celdas vacías de debajo
    if (typeof x !== 'number') return 'time';
    if (typeof v !== 'number') return 'values';
    pares.push([x, v]);
  }
  const { xs, ys } = juntarInstantes(pares, agg);
  const linea = lineaDeTiempo(xs);
  if (!linea) return 'time';
  const titulo = (v: CellValue | undefined): string => (cabecera && esTitulo(v) ? v : '');
  return { titulos: [titulo(t0), titulo(v0)], xs, ys, linea };
}

/** El mayor periodo de estacionalidad con esos datos: tienen que caber dos. */
export const maxEstacion = (s: SeriePrevista): number =>
  Math.min(MAX_ESTACION, Math.floor((s.linea.posiciones[s.linea.posiciones.length - 1]! + 1) / 2));

/** Los encabezados de la tabla, en el idioma de quien la hace. */
export interface RotulosPrevision {
  time: string;
  value: string;
  forecast: string;
  low: string;
  high: string;
  stat: string;
}

/** Las medidas del modelo, en el orden de FORECAST.ETS.STAT. */
const MEDIDAS = ['α', 'β', 'γ', 'MASE', 'SMAPE', 'MAE', 'RMSE'];

export interface TablaPrevision {
  /** Desde A1, con su encabezado: fecha, valor, previsión y, con confianza, sus dos límites. */
  filas: string[][];
  /** Las medidas del modelo, con su encabezado; [] sin ellas. */
  medidas: string[][];
  /** Las filas con lo que ya había. */
  hay: number;
}

export function tablaPrevision(
  o: OrdenPrevision,
  s: SeriePrevista,
  t: RotulosPrevision,
): TablaPrevision {
  const n = s.xs.length;
  const conLimites = o.confidence !== undefined;
  const huecos = conLimites ? 3 : 1;
  const datos = `$B$2:$B$${n + 1},$A$2:$A$${n + 1}`;
  const confianza = formatNumber(o.confidence ?? 0);
  const modelo = `${o.season ?? 1},${o.zeros ? 0 : 1}`;
  const filas = [
    [s.titulos[0] || t.time, s.titulos[1] || t.value, t.forecast, t.low, t.high]
      .slice(0, 2 + huecos)
      .map(textoForzado),
  ];
  s.xs.forEach((x, i) => {
    const v = formatNumber(s.ys[i]!);
    // En líneas, la previsión sale del último valor: si no, quedaría suelta.
    const enlace = i === n - 1 && !o.bars ? v : '';
    filas.push([formatNumber(x), v, ...Array<string>(huecos).fill(enlace)]);
  });
  const ultima = s.linea.posiciones[n - 1]!;
  for (let k = 1; k <= (o.periods ?? periodosPorDefecto(n)); k++) {
    const f = n + 1 + k;
    const margen = `FORECAST.ETS.CONFINT(A${f},${datos},${confianza},${modelo})`;
    filas.push([
      formatNumber(instanteDe(s.linea, ultima + k)),
      '',
      `=FORECAST.ETS(A${f},${datos},${modelo})`,
      ...(conLimites ? [`=C${f}-${margen}`, `=C${f}+${margen}`] : []),
    ]);
  }
  const medidas = o.stats
    ? [
        [textoForzado(t.stat), textoForzado(t.value)],
        ...MEDIDAS.map((m, i) => [m, `=FORECAST.ETS.STAT(${datos},${i + 1},${modelo})`]),
      ]
    : [];
  return { filas, medidas, hay: n };
}

/** Las columnas de una zona que parecen las fechas y los valores: la primera que va a un paso
 *  constante y la siguiente que es de números. null si no las hay. */
export function columnasDePrevision(
  z: RangeRect,
  leer: (c: number, r: number) => CellValue,
): [number, number] | null {
  const columna = (c: number): CellValue[] =>
    Array.from({ length: z.r2 - z.r1 + 1 }, (_, i) => leer(c, z.r1 + i));
  for (let c = z.c1; c <= z.c2; c++) {
    const tiempo = columna(c);
    if (typeof leerSerie(tiempo, tiempo) === 'string') continue;
    for (let d = c + 1; d <= z.c2; d++)
      if (typeof leerSerie(tiempo, columna(d)) !== 'string') return [c, d];
  }
  return null;
}

/** El rango del gráfico de la tabla. */
export const rangoDeTabla = (t: TablaPrevision): string =>
  `A1:${numToCol(t.filas[0]!.length - 1)}${t.filas.length}`;
