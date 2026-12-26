/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las funciones que devuelven una REFERENCIA y no solo un valor: OFFSET, INDIRECT e INDEX.
 * Aquí está a qué rango apuntan; leerlo es cosa de quien lo pide. Lo usan la librería
 * (lookup.ts) y el motor, que necesita el rango para `A1:INDEX(B:B,9)`, `ROW(INDIRECT(…))`
 * o `SUMIF(OFFSET(…),…)`. Va aparte para que el motor no arrastre la librería entera
 * (perezosas.ts).
 */
import type { Arg, FnCtx, RefRange } from './registry.js';
import type { FormulaError } from './values.js';
import { coerceBoolean, coerceNumber, coerceText, ERR, isError } from './values.js';

/** Un argumento opcional como entero truncado; `def` si no está. */
export function optInt(args: Arg[], i: number, def: number): number | FormulaError {
  if (i >= args.length) return def;
  const n = coerceNumber(args[i]!.value());
  return isError(n) ? n : Math.trunc(n);
}

/** Tope de filas y de columnas de una referencia calculada: más allá no hay hoja. */
const MAX_FILA = 1 << 21;
const MAX_COL = 1 << 15;

/** OFFSET(ref, filas, cols, [alto], [ancho]). Un alto o un ancho negativos cuentan hacia
 *  arriba o hacia la izquierda desde la celda desplazada, como en Excel. */
export function refDeOffset(_ctx: FnCtx, args: Arg[]): RefRange | FormulaError {
  if (args.length < 3 || args.length > 5) return ERR.VALUE;
  const base = args[0]!.ref;
  if (!base) return ERR.VALUE;
  const dr = optInt(args, 1, 0);
  if (isError(dr)) return dr;
  const dc = optInt(args, 2, 0);
  if (isError(dc)) return dc;
  const omitido = (i: number): boolean => args[i]?.omitido === true;
  const h = omitido(3) ? base.r2 - base.r1 + 1 : optInt(args, 3, base.r2 - base.r1 + 1);
  if (isError(h)) return h;
  const w = omitido(4) ? base.c2 - base.c1 + 1 : optInt(args, 4, base.c2 - base.c1 + 1);
  if (isError(w)) return w;
  if (h === 0 || w === 0) return ERR.REF;
  const r1 = base.r1 + dr + (h < 0 ? h + 1 : 0);
  const c1 = base.c1 + dc + (w < 0 ? w + 1 : 0);
  if (r1 < 0 || c1 < 0 || r1 + Math.abs(h) > MAX_FILA || c1 + Math.abs(w) > MAX_COL) return ERR.REF;
  return { sheet: base.sheet, c1, r1, c2: c1 + Math.abs(w) - 1, r2: r1 + Math.abs(h) - 1 };
}

const R1C1 =
  /^(?:(.*)!)?R(\d{1,7}|\[-?\d{1,7}\])?C(\d{1,7}|\[-?\d{1,7}\])?(?::R(\d{1,7}|\[-?\d{1,7}\])?C(\d{1,7}|\[-?\d{1,7}\])?)?$/i;

/** «R2C3», «R[-1]C» o «Hoja!R1C1:R3C1», respecto a la celda que lo evalúa. */
function refR1C1(ctx: FnCtx, texto: string): RefRange | undefined {
  const m = R1C1.exec(texto);
  if (!m) return undefined;
  const eje = (t: string | undefined, aqui: number): number =>
    t === undefined ? aqui : t.startsWith('[') ? aqui + Number(t.slice(1, -1)) : Number(t) - 1;
  const f1 = eje(m[2], ctx.here.row);
  const c1 = eje(m[3], ctx.here.col);
  const dos = texto.slice((m[1] ?? '').length).includes(':');
  const f2 = dos ? eje(m[4], ctx.here.row) : f1;
  const c2 = dos ? eje(m[5], ctx.here.col) : c1;
  if (Math.min(f1, f2, c1, c2) < 0) return undefined;
  if (Math.max(f1, f2) >= MAX_FILA || Math.max(c1, c2) >= MAX_COL) return undefined;
  // La hoja la lee el parser de siempre, con sus comillas.
  const sheet = m[1] === undefined ? ctx.here.sheet : ctx.parseRef(`${m[1]}!A1`)?.sheet;
  if (sheet === undefined) return undefined;
  return {
    sheet,
    c1: Math.min(c1, c2),
    r1: Math.min(f1, f2),
    c2: Math.max(c1, c2),
    r2: Math.max(f1, f2),
  };
}

/** INDIRECT(texto, [a1=TRUE]): la referencia que dice el texto, en A1 o en R1C1. */
export function refDeIndirect(ctx: FnCtx, args: Arg[]): RefRange | FormulaError {
  if (args.length < 1 || args.length > 2) return ERR.VALUE;
  const t = coerceText(args[0]!.value());
  if (isError(t)) return t;
  let a1 = true;
  if (args.length === 2 && !args[1]!.omitido) {
    const b = coerceBoolean(args[1]!.value());
    if (isError(b)) return b;
    a1 = b;
  }
  return (a1 ? ctx.parseRef(t.trim()) : refR1C1(ctx, t.trim())) ?? ERR.REF;
}

/** Fila y columna que pide INDEX (1-based; 0 es «toda»), sobre `filas` × `cols`. */
export function celdaDeIndex(
  args: Arg[],
  filas: number,
  cols: number,
): { ri: number; ci: number } | FormulaError {
  const riV = coerceNumber(args[1]!.value());
  if (isError(riV)) return riV;
  let ri = Math.trunc(riV);
  let ci: number;
  if (args.length === 3) {
    const ciV = coerceNumber(args[2]!.value());
    if (isError(ciV)) return ciV;
    ci = Math.trunc(ciV);
  } else if (filas === 1) {
    ci = ri; // fila única: el índice es la columna
    ri = 1;
  } else if (cols === 1) {
    ci = 1; // columna única: el índice es la fila
  } else {
    ci = 0; // 2D con columna omitida → fila entera
  }
  if (ri < 0 || ci < 0) return ERR.VALUE;
  if (ri > filas || ci > cols) return ERR.REF;
  return { ri, ci };
}

/** INDEX sobre una referencia es una referencia: `SUM(A1:INDEX(A:A,9))`. undefined si el
 *  primer argumento es una matriz de valores. */
export function refDeIndex(_ctx: FnCtx, args: Arg[]): RefRange | FormulaError | undefined {
  if (args.length < 2 || args.length > 3) return ERR.VALUE;
  const ref = args[0]!.ref;
  if (!ref) return undefined;
  const filas = ref.r2 - ref.r1 + 1;
  const cols = ref.c2 - ref.c1 + 1;
  if (filas <= 0 || cols <= 0) return ERR.REF;
  const x = celdaDeIndex(args, filas, cols);
  if (!('ri' in x)) return x;
  return {
    sheet: ref.sheet,
    c1: x.ci === 0 ? ref.c1 : ref.c1 + x.ci - 1,
    r1: x.ri === 0 ? ref.r1 : ref.r1 + x.ri - 1,
    c2: x.ci === 0 ? ref.c2 : ref.c1 + x.ci - 1,
    r2: x.ri === 0 ? ref.r2 : ref.r1 + x.ri - 1,
  };
}
