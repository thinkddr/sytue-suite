/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Análisis rápido» de Excel (Ctrl+Q): con unos datos elegidos, lo que más se hace con
 * ellos —una regla de color, un gráfico, los totales, una tabla, los minigráficos— en un
 * solo cuadro y sin decir otra vez el rango.
 *
 * Las reglas, los gráficos y las tablas son los comandos de siempre. Aquí vive lo que no
 * tenía comando: los totales de todas las filas o columnas de una vez y un minigráfico por
 * fila. Puro y sin modelo, como `autosuma.ts`: quien llama dice qué celda tiene un número y
 * cuál está vacía. La app nativa tiene su gemelo en `apps/fyne/calcus/analisis_rapido.go`,
 * y los dos recorren los mismos vectores (`test/vectores/calcus-herramientas.json`).
 */
import { numToCol } from '@sytue/formula/ligero';
import type { RectHoja } from './atajosHoja';
import { formulaDeAutosuma, type LectorAutosuma } from './autosuma';
import type { Sparkline } from '../types';

/** Los totales del cuadro, en el orden de Excel: `PCT` es el % del total y `RUNNING`, el
 *  acumulado. */
export const TOTALES_RAPIDOS = ['SUM', 'AVERAGE', 'COUNT', 'PCT', 'RUNNING'] as const;
export type TotalRapido = (typeof TOTALES_RAPIDOS)[number];

export type LadoTotal = 'below' | 'right';

/** El valor de `quickanalysis`: unos totales, los minigráficos o quitar las reglas. */
export type OrdenAnalisis =
  { total: TotalRapido; side: LadoTotal } | { spark: Sparkline['type'] } | { clear: true };

const MINIS: readonly Sparkline['type'][] = ['line', 'column', 'winloss'];

/** La orden de un valor ya leído; null si no se entiende. */
export function saneaAnalisis(raw: unknown): OrdenAnalisis | null {
  if (!raw || typeof raw !== 'object') return null;
  const o = raw as Record<string, unknown>;
  if (o['clear'] === true) return { clear: true };
  const spark = MINIS.find((x) => x === o['spark']);
  if (spark) return { spark };
  const total = TOTALES_RAPIDOS.find((x) => x === o['total']);
  if (total && (o['side'] === 'below' || o['side'] === 'right')) return { total, side: o['side'] };
  return null;
}

/**
 * Dónde están los números de lo elegido: sin la fila de encabezados ni las columnas de
 * rótulos de delante, y sin lo vacío del final (que es donde irán los totales de quien lo
 * eligió a propósito). Null si no hay ninguno.
 */
export function cuerpoDeNumeros(sel: RectHoja, hoja: LectorAutosuma): RectHoja | null {
  let { c1, c2, r1, r2 } = sel;
  const fila = (r: number, si: (c: number, r: number) => boolean): boolean => {
    for (let c = c1; c <= c2; c++) if (si(c, r)) return true;
    return false;
  };
  const columna = (c: number, si: (c: number, r: number) => boolean): boolean => {
    for (let r = r1; r <= r2; r++) if (si(c, r)) return true;
    return false;
  };
  const llena = (c: number, r: number): boolean => !hoja.vacia(c, r);
  while (r2 >= r1 && !fila(r2, llena)) r2--;
  while (c2 >= c1 && !columna(c2, llena)) c2--;
  while (r1 <= r2 && !fila(r1, hoja.esNumero)) r1++;
  while (c1 <= c2 && !columna(c1, hoja.esNumero)) c1++;
  return r1 <= r2 && c1 <= c2 ? { c1, c2, r1, r2 } : null;
}

/** Lo que se va a escribir: las fórmulas y, si hay fila o columna de rótulos, dónde cabe el
 *  nombre del total. */
export interface PlanDeTotales {
  formulas: { c: number; r: number; formula: string }[];
  rotulo?: { c: number; r: number };
}

/** Por qué no se puede: no hay números, no cabe en la hoja o ya hay algo ahí. */
export type FalloAnalisis = 'empty' | 'room' | 'busy';

const abs = (c: number, r: number): string => `$${numToCol(c)}$${r + 1}`;
const rel = (c: number, r: number): string => `${numToCol(c)}${r + 1}`;

/**
 * Los totales de `sel`: uno por columna debajo, o uno por fila a la derecha, solo donde hay
 * algún número. No escribe encima de nada: con algo en su sitio, es un fallo.
 */
export function planDeTotales(
  sel: RectHoja,
  total: TotalRapido,
  lado: LadoTotal,
  hoja: LectorAutosuma,
  topes: { cols: number; filas: number },
): PlanDeTotales | FalloAnalisis {
  const b = cuerpoDeNumeros(sel, hoja);
  if (!b) return 'empty';
  const abajo = lado === 'below';
  if (abajo ? b.r2 + 1 >= topes.filas : b.c2 + 1 >= topes.cols) return 'room';
  const formulas: PlanDeTotales['formulas'] = [];
  const todo = `${abs(b.c1, b.r1)}:${abs(b.c2, b.r2)}`;
  for (let i = abajo ? b.c1 : b.r1; i <= (abajo ? b.c2 : b.r2); i++) {
    const r = abajo ? { ...b, c1: i, c2: i } : { ...b, r1: i, r2: i };
    if (!hayNumero(r, hoja)) continue;
    const en = abajo ? { c: i, r: b.r2 + 1 } : { c: b.c2 + 1, r: i };
    if (!hoja.vacia(en.c, en.r)) return 'busy';
    const formula =
      total === 'PCT'
        ? `${formulaDeAutosuma('SUM', r)}/SUM(${todo})`
        : total === 'RUNNING'
          ? `=SUM(${abs(b.c1, b.r1)}:${rel(r.c2, r.r2)})`
          : formulaDeAutosuma(total, r);
    formulas.push({ ...en, formula });
  }
  const rotulo = abajo ? { c: b.c1 - 1, r: b.r2 + 1 } : { c: b.c2 + 1, r: b.r1 - 1 };
  const cabe = (abajo ? b.c1 > sel.c1 : b.r1 > sel.r1) && hoja.vacia(rotulo.c, rotulo.r);
  return cabe ? { formulas, rotulo } : { formulas };
}

/** Un minigráfico por fila con números, en la columna de la derecha. */
export function planDeMinigraficos(
  sel: RectHoja,
  hoja: LectorAutosuma,
  topes: { cols: number },
): { cell: string; range: string }[] | FalloAnalisis {
  const b = cuerpoDeNumeros(sel, hoja);
  if (!b) return 'empty';
  const c = b.c2 + 1;
  if (c >= topes.cols) return 'room';
  const out: { cell: string; range: string }[] = [];
  for (let r = b.r1; r <= b.r2; r++) {
    if (!hayNumero({ ...b, r1: r, r2: r }, hoja)) continue;
    if (!hoja.vacia(c, r)) return 'busy';
    out.push({ cell: rel(c, r), range: `${rel(b.c1, r)}:${rel(b.c2, r)}` });
  }
  return out;
}

function hayNumero(rc: RectHoja, hoja: LectorAutosuma): boolean {
  for (let r = rc.r1; r <= rc.r2; r++)
    for (let c = rc.c1; c <= rc.c2; c++) if (hoja.esNumero(c, r)) return true;
  return false;
}

/** El campo que suma una tabla dinámica propuesta: la primera columna de números (el de sus
 *  filas es siempre el primero). Null si no hay encabezados o falta una de las dos. */
export function campoDeDinamica(sel: RectHoja, hoja: LectorAutosuma): number | null {
  const b = cuerpoDeNumeros(sel, hoja);
  if (!b || b.r1 === sel.r1 || b.c1 === sel.c1) return null;
  for (let c = sel.c1; c <= b.c2; c++) if (hoja.vacia(c, sel.r1)) return null;
  return b.c1 - sel.c1;
}
