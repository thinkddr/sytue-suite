/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La escala de tiempo (la «timeline» de Excel): una segmentación que filtra una columna de
 * fechas por un TRAMO de días, eligiéndolo en una regla de años, trimestres, meses o días.
 *
 * No guarda su selección: vive en lo que filtra. En una columna del autofiltro es su
 * condición «entre» (`SheetAutoFilter.cond`), que ya entienden el desplegable, las apps
 * nativas y el .xlsx; en una tabla dinámica, su `dateFilters`. Aquí están las cuentas, sin
 * DOM: un periodo es un entero (el año, el trimestre, el mes o el día), y la regla enseña
 * una página de ellos. La app nativa hace lo mismo (`calcus/escala.go`), con los mismos
 * casos (`escala` de test/vectores/calcus-funciones.json).
 */
import type { CellValue } from '@sytue/formula/motor';
import type { FilterCondition } from '../types';
import { filterOperand } from './filtro';
import { fechaDeSerial, serialDeFecha } from './periodos';
import type { PivotDate, PivotDateFilter, PivotDef } from './pivot';

/** Un tramo de días enteros, los dos incluidos, en números de serie. */
export interface Tramo {
  from: number;
  to: number;
}

/** El último número de serie que se admite: el 31 de diciembre de 9999. */
const MAX_SERIAL = 2_958_465;

/** El periodo en el que cae un día. */
export function periodoDe(nivel: PivotDate, serial: number): number {
  if (nivel === 'days') return Math.floor(serial);
  const { a, m } = fechaDeSerial(serial);
  if (nivel === 'years') return a;
  return nivel === 'quarters' ? a * 4 + Math.floor(m / 3) : a * 12 + m;
}

/** El primer y el último día de un periodo. */
export function tramoDe(nivel: PivotDate, i: number): Tramo {
  if (nivel === 'days') return { from: i, to: i };
  const meses = nivel === 'years' ? 12 : nivel === 'quarters' ? 3 : 1;
  const dia = (mes: number, d: number): number => serialDeFecha(Math.floor(mes / 12), mes % 12, d);
  return { from: dia(i * meses, 1), to: dia((i + 1) * meses, 0) };
}

/** Cuántos periodos enseña la regla a la vez. */
export const POR_PAGINA: Record<PivotDate, number> = {
  years: 12,
  quarters: 12,
  months: 12,
  days: 14,
};

/** El primer periodo de la página de `i`: enero, el primer trimestre de cada tres años… Los
 *  días van de lunes a domingo, dos semanas. */
export function paginaDe(nivel: PivotDate, i: number): number {
  const n = POR_PAGINA[nivel];
  const desfase = nivel === 'days' ? 5 : 0; // el número de serie 2 es un lunes
  return i - ((((i + desfase) % n) + n) % n);
}

/** Los periodos de un tramo, primero y último; los que solo toca en parte también cuentan. */
export const periodosDe = (nivel: PivotDate, t: Tramo): [number, number] => [
  periodoDe(nivel, t.from),
  periodoDe(nivel, t.to),
];

/** El tramo entre dos periodos, vengan en el orden que vengan. */
export const tramoEntre = (nivel: PivotDate, a: number, b: number): Tramo => ({
  from: tramoDe(nivel, Math.min(a, b)).from,
  to: tramoDe(nivel, Math.max(a, b)).to,
});

/** ¿Es ese valor un día que se admite? */
export const esFecha = (v: unknown): v is number =>
  typeof v === 'number' && Number.isFinite(v) && v >= 1 && v < MAX_SERIAL + 1;

/** Del primer día al último de una columna, y si alguna celda lleva hora; null si no hay
 *  ninguna fecha. */
export function limitesDe(valores: Iterable<CellValue>): (Tramo & { horas: boolean }) | null {
  let out: (Tramo & { horas: boolean }) | null = null;
  for (const v of valores) {
    if (!esFecha(v)) continue;
    const d = Math.floor(v);
    out ??= { from: d, to: d, horas: false };
    out.from = Math.min(out.from, d);
    out.to = Math.max(out.to, d);
    out.horas ||= v !== d;
  }
  return out;
}

const dosCifras = (n: number): string => String(n).padStart(2, '0');

/** La condición «entre» de un tramo, como la escribiría una persona. Si la columna lleva
 *  horas, el final va como número con las 23:59:59 de su último día: «entre» compara valores,
 *  y con la fecha sola se perdería ese día entero salvo las doce de la noche. */
export function condicionDe(t: Tramo, horas: boolean): FilterCondition {
  const fecha = (s: number): string => {
    const { a, m, d } = fechaDeSerial(s);
    return `${dosCifras(d)}/${dosCifras(m + 1)}/${a}`;
  };
  return { op: 'between', a: fecha(t.from), b: horas ? `${t.to},999999` : fecha(t.to) };
}

/** El tramo de una condición, si es un «entre» de fechas (el orden de los dos no importa). */
export function tramoDeCondicion(c: FilterCondition | undefined): Tramo | null {
  if (c?.op !== 'between') return null;
  const a = filterOperand(c.a ?? '');
  const b = filterOperand(c.b ?? '');
  if (a === null || b === null || !esFecha(a) || !esFecha(b)) return null;
  return { from: Math.floor(Math.min(a, b)), to: Math.floor(Math.max(a, b)) };
}

/** Un filtro por fechas saneado: días enteros, en orden y dentro del calendario. */
export function sanitizeDateFilter(raw: unknown): PivotDateFilter | null {
  if (!raw || typeof raw !== 'object') return null;
  const { field, from, to } = raw as Partial<PivotDateFilter>;
  if (!Number.isInteger(field) || field! < 0) return null;
  if (typeof from !== 'number' || typeof to !== 'number' || !esFecha(from) || !esFecha(to))
    return null;
  return {
    field: field!,
    from: Math.floor(Math.min(from, to)),
    to: Math.floor(Math.max(from, to)),
  };
}

/** La tabla dinámica con el tramo de un campo, o sin él (null). */
export function pivotWithDates<T extends PivotDef>(pv: T, field: number, t: Tramo | null): T {
  const resto = (pv.dateFilters ?? []).filter((f) => f.field !== field);
  if (t) resto.push({ field, from: t.from, to: t.to });
  const { dateFilters: _, ...sin } = pv;
  return (resto.length > 0 ? { ...sin, dateFilters: resto } : sin) as T;
}
