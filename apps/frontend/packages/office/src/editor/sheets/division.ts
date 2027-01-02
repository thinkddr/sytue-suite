/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * DIVIDIR LA VENTANA: hasta cuatro paneles de la misma hoja, y cada uno por donde se quiera.
 * Los de una misma columna corren juntos a lo ancho y los de una misma fila, a lo alto. Se
 * guarda por dónde se parte y qué celda abre los segundos (`<pane state="split">` de un .xlsx);
 * por dónde va cada uno es de quien mira. Dividir e inmovilizar no van a la vez, como en Excel.
 *
 * Gemelo de `apps/nucleo/formula/analisis/division.go`; los casos, en su `testdata/division.json`.
 */
import type { SheetSplit } from '../types';
import { MAX_COLS, MAX_ROWS } from './rejilla';

/** Lo menos que ocupa un panel, en px de maqueta y sin contar sus cabeceras. */
export const PANEL_MIN = 24;
const PANEL_MAX = 10_000;

/** Un panel: 0 es el primero de su eje (izquierda, arriba) y 1, el segundo. */
export interface Panel {
  x: 0 | 1;
  y: 0 | 1;
}

/** Los que hay, por orden de lectura. */
export function panelesDe(d: SheetSplit | undefined): Panel[] {
  const xs: (0 | 1)[] = d?.x ? [0, 1] : [0];
  const ys: (0 | 1)[] = d?.y ? [0, 1] : [0];
  return ys.flatMap((y) => xs.map((x) => ({ x, y })));
}

export const claveDe = (p: Panel): string => `${p.x}${p.y}`;

export function sanearDivision(v: unknown): SheetSplit | undefined {
  if (!v || typeof v !== 'object') return undefined;
  const d = v as Partial<Record<keyof SheetSplit, unknown>>;
  const eje = (corte: unknown, abre: unknown, tope: number): [number, number] | null => {
    const n = Math.round(Number(corte));
    if (!Number.isFinite(n) || n <= 0) return null;
    const i = Math.trunc(Number(abre) || 0);
    return [Math.min(Math.max(n, PANEL_MIN), PANEL_MAX), Math.min(Math.max(i, 0), tope - 1)];
  };
  const x = eje(d.x, d.col, MAX_COLS);
  const y = eje(d.y, d.row, MAX_ROWS);
  if (!x && !y) return undefined;
  return { ...(x && { x: x[0], col: x[1] }), ...(y && { y: y[0], row: y[1] }) };
}

/** Lo que se ve de un eje: las columnas (o filas) desde la primera que asoma, lo que mide cada
 *  una, dónde empieza esa primera respecto al borde (0 o menos) y lo que cabe. */
export interface EjeVisto {
  desde: number;
  indices: readonly number[];
  medidas: readonly number[];
  visto: number;
}

/** El de unas columnas (o filas) `vis`, que empiezan en `inicio(k)` px, con la caja corrida
 *  `corrido` px y `visto` px de sitio. */
export function ejeVisto(
  vis: readonly number[],
  inicio: (k: number) => number,
  corrido: number,
  visto: number,
): EjeVisto {
  let k = 0;
  while (k < vis.length - 1 && inicio(k + 1) <= corrido) k++;
  const desde = inicio(k) - corrido;
  const indices: number[] = [];
  const medidas: number[] = [];
  for (; k < vis.length && inicio(k) - corrido < visto; k++) {
    indices.push(vis[k]!);
    medidas.push(inicio(k + 1) - inicio(k));
  }
  return { desde, indices, medidas, visto };
}

/** Por dónde se parte: delante de la primera que cumple `vale`, si deja sitio a los dos lados. */
function corte(eje: EjeVisto, vale: (i: number, px: number) => boolean): [number, number] | null {
  let px = eje.desde;
  for (let k = 0; k < eje.indices.length; k++) {
    if (px > eje.visto - PANEL_MIN) return null;
    if (px >= PANEL_MIN && vale(eje.indices[k]!, px)) return [Math.round(px), eje.indices[k]!];
    px += eje.medidas[k]!;
  }
  return null;
}

/**
 * Dónde divide «Dividir»: por encima y a la izquierda de la celda activa. Si está en la primera
 * columna o en la primera fila que se ven, solo por la otra; y si es la primera de las dos, o no
 * se ve, por la mitad.
 */
export function divisionEn(
  sel: { c: number; r: number },
  cols: EjeVisto,
  filas: EjeVisto,
): SheetSplit | undefined {
  const en = (eje: EjeVisto, i: number) => corte(eje, (j) => j === i);
  const mitad = (eje: EjeVisto) => corte(eje, (_, px) => px >= eje.visto / 2);
  let x = en(cols, sel.c);
  let y = en(filas, sel.r);
  if (!x && !y) {
    x = mitad(cols);
    y = mitad(filas);
  }
  return sanearDivision({ x: x?.[0], col: x?.[1], y: y?.[0], row: y?.[1] });
}
