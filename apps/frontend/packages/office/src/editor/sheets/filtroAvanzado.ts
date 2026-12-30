/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * FILTRO AVANZADO: las filas de unos datos que cumplen lo escrito en un rango de criterios, que
 * se dejan a la vista (las demás se ocultan) o se copian a otro sitio, sin repetidas si se pide.
 *
 * El rango de criterios lleva encabezados arriba y condiciones debajo: las de una fila se cumplen
 * todas; entre filas basta con una. Un texto sin operador vale para lo que EMPIEZA así, como en
 * Excel; `="=Norte"` es exacto. Bajo un encabezado que no es de los datos va una fórmula escrita
 * para la primera fila, que se calcula para cada una.
 *
 * Las condiciones las decide el motor (`COUNTIF`), así que son las de sus funciones. La app nativa
 * hace lo mismo en `apps/nucleo/formula/analisis/filtro_avanzado.go`, con los mismos vectores
 * (testdata/filtro_avanzado.json).
 */
import { FormulaError, type CellValue, type Engine } from '@sytue/formula/motor';
import type { RangoDeHoja } from './consolidar';
import { A1, formatCellValue, sheetPrefix, shiftRefs } from './format';

/** Valor JSON del comando `advfilter`. */
export interface OrdenFiltroAvanzado {
  /** Los datos, con su encabezado. */
  range: string;
  /** Las condiciones; sin ellas valen todas las filas. */
  criteria?: string;
  /** La celda desde la que se copian; sin ella, se ocultan las que no valen. */
  copyTo?: string;
  /** Sin filas repetidas. */
  unique?: true;
}

export function saneaFiltroAvanzado(v: unknown): OrdenFiltroAvanzado | null {
  if (!v || typeof v !== 'object') return null;
  const o = v as Record<string, unknown>;
  const texto = (k: string): string => (typeof o[k] === 'string' ? o[k].trim() : '');
  if (texto('range') === '') return null;
  return {
    range: texto('range'),
    ...(texto('criteria') !== '' && { criteria: texto('criteria') }),
    ...(texto('copyTo') !== '' && { copyTo: texto('copyTo') }),
    ...(o['unique'] === true && { unique: true }),
  };
}

type Motor = Pick<Engine, 'getValue' | 'evaluateMatrix'>;

const comoTexto = (v: CellValue): string => formatCellValue(v).trim();
const igual = (a: string, b: string): boolean => a.toUpperCase() === b.toUpperCase();

/** Los encabezados de un rango: el texto de su primera fila. */
export const encabezados = (m: Motor, x: RangoDeHoja): string[] =>
  Array.from({ length: x.c2 - x.c1 + 1 }, (_, i) =>
    comoTexto(m.getValue(x.hoja, A1(x.c1 + i, x.r1))),
  );

/** Qué columnas se copian (0 = la primera): las de los encabezados que ya hay en el destino o,
 *  si no hay, todas. `campo` es el primero que no es de los datos. */
export function columnasQueSeCopian(
  datos: readonly string[],
  destino: readonly string[],
): number[] | { campo: string } {
  const n = destino.findIndex((x) => x === '');
  const pedidos = n < 0 ? destino : destino.slice(0, n);
  if (pedidos.length === 0) return datos.map((_, i) => i);
  const cols = pedidos.map((x) => datos.findIndex((y) => igual(x, y)));
  const falta = cols.indexOf(-1);
  return falta < 0 ? cols : { campo: pedidos[falta]! };
}

/** La condición de una celda de los criterios para cada fila de datos, o null si va vacía. */
function condicion(
  m: Motor,
  datos: RangoDeHoja,
  crit: RangoDeHoja,
  col: number,
  c: number,
  r: number,
  formula: string,
): ((fila: number) => string) | null {
  const v = m.getValue(crit.hoja, A1(c, r));
  if (v === '') return null;
  // La fórmula mira la primera fila de datos: para las demás, se baja con ellas.
  if (col < 0) return (fila) => shiftRefs(formula, 0, fila - datos.r1 - 1);
  if (v instanceof FormulaError) return () => '=FALSE';
  let literal = formatCellValue(v);
  if (typeof v === 'string') {
    const suelto = !/^[=<>]/.test(v) && !Number.isFinite(Number(v));
    literal = `"${(suelto ? `${v}*` : v).replaceAll('"', '""')}"`;
  } else if (typeof v === 'boolean') literal = v ? 'TRUE' : 'FALSE';
  const columna = datos.c1 + col;
  return (fila) => `=COUNTIF(${sheetPrefix(datos.hoja)}${A1(columna, fila)},${literal})`;
}

/**
 * Las filas (0-based, de la hoja) que valen. `formulaDe` es la fórmula de una celda de los
 * criterios, o '' si no lo es; `campo`, un encabezado de los criterios que no es de los datos.
 */
export function filasQueValen(
  m: Motor,
  datos: RangoDeHoja,
  crit: RangoDeHoja | null,
  formulaDe: (c: number, r: number) => string,
  unicas: readonly number[] | null,
): number[] | { campo: string } {
  const campos = encabezados(m, datos);
  const deCrit = crit ? encabezados(m, crit) : [];
  const alternativas: ((fila: number) => string)[][] = [];
  for (let r = (crit?.r1 ?? 0) + 1; crit && r <= crit.r2; r++) {
    const todas: ((fila: number) => string)[] = [];
    for (let c = crit.c1; c <= crit.c2; c++) {
      const nombre = deCrit[c - crit.c1]!;
      const col = nombre === '' ? -1 : campos.findIndex((x) => igual(x, nombre));
      const formula = formulaDe(c, r);
      const f = condicion(m, datos, crit, col, c, r, formula);
      if (f && col < 0 && formula === '') return { campo: nombre };
      if (f) todas.push(f);
    }
    alternativas.push(todas);
  }
  const cierta = (f: string, fila: number): boolean => {
    const v = m.evaluateMatrix(datos.hoja, f, datos.c1, fila)[0]?.[0] ?? '';
    return v === true || (typeof v === 'number' && v !== 0);
  };
  const vistas = new Set<string>();
  const out: number[] = [];
  for (let fila = datos.r1 + 1; fila <= datos.r2; fila++) {
    if (
      alternativas.length > 0 &&
      !alternativas.some((todas) => todas.every((f) => cierta(f(fila), fila)))
    )
      continue;
    if (unicas) {
      const clave = unicas
        .map((c) => formatCellValue(m.getValue(datos.hoja, A1(datos.c1 + c, fila))).toUpperCase())
        .join('\0');
      if (vistas.has(clave)) continue;
      vistas.add(clave);
    }
    out.push(fila);
  }
  return out;
}
