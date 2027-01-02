/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El gráfico de una tabla: cuántos registros hay de cada opción de un campo de selección,
 * o cuánto suma en ellos un campo numérico. El servicio resume columnas enteras, no por
 * opción, así que se cuenta aquí: por eso hay que traer TODA la vista (`todosLosRegistros`),
 * y si pasa del tope se dice que la cuenta es parcial. Fyne: `apps/fyne/apps/bases/grafico.go`.
 */
import type { BasesClient, BasesField, BasesReading, BasesRecord } from '@sytue/api-clients/bases';
import { efectivo } from './formulas.js';
import { SIN_VALOR } from './vistas.js';

/** El tamaño de página más grande que admite el servicio (`domain.MaxPagina`). */
const PAGINA_ENTERA = 500;
/** Hasta cuántos registros se traen para un gráfico. */
export const TOPE_GRAFICO = 10_000;

export interface Barra {
  /** La opción, o `SIN_VALOR`. */
  valor: string;
  n: number;
}

/** Los campos que se pueden sumar: números, importes y fórmulas que dan un número. */
export const camposSumables = (campos: readonly BasesField[]): BasesField[] =>
  campos.filter((c) => c.kind !== 'rating' && efectivo(c).kind === 'number');

/** Los campos por los que se reparte: elección única y múltiple. */
export const camposRepartibles = (campos: readonly BasesField[]): BasesField[] =>
  campos.filter((c) => c.kind === 'select' || c.kind === 'multiselect');

/** La suma de un campo en unos registros, sin los decimales de más del coma flotante. */
export function sumaDe(campo: BasesField, registros: readonly BasesRecord[]): number {
  let n = 0;
  for (const r of registros) {
    const v = r.data[campo.id];
    if (typeof v === 'number') n += v;
  }
  return Math.round(n * 100) / 100;
}

/**
 * Una barra por opción, en el orden del campo; detrás, las opciones retiradas que aún
 * lleva algún registro y, si hay, los que no tienen valor. En una elección múltiple un
 * registro cuenta en cada una de las suyas.
 */
export function barrasDe(
  reparto: BasesField,
  suma: BasesField | null,
  registros: readonly BasesRecord[],
): Barra[] {
  const grupos = new Map<string, BasesRecord[]>(
    (reparto.choices ?? []).map((o): [string, BasesRecord[]] => [o, []]),
  );
  const sin: BasesRecord[] = [];
  for (const r of registros) {
    const v = r.data[reparto.id];
    const suyos = Array.isArray(v) ? v : typeof v === 'string' && v ? [v] : [];
    if (suyos.length === 0) sin.push(r);
    for (const o of new Set(suyos)) {
      const g = grupos.get(o);
      if (g) g.push(r);
      else grupos.set(o, [r]);
    }
  }
  const medir = (rs: BasesRecord[]): number => (suma ? sumaDe(suma, rs) : rs.length);
  return [
    ...Array.from(grupos, ([valor, rs]) => ({ valor, n: medir(rs) })),
    ...(sin.length > 0 ? [{ valor: SIN_VALOR, n: medir(sin) }] : []),
  ];
}

/** Todos los registros de una lectura, página a página, hasta `tope`; `parcial` si quedaban más. */
export async function todosLosRegistros(
  cli: BasesClient,
  tabla: string,
  lectura: BasesReading,
  tope = Infinity,
  parado: () => boolean = () => false,
): Promise<{ registros: BasesRecord[]; parcial: boolean }> {
  const registros: BasesRecord[] = [];
  let cursor = '';
  const vistos = new Set<string>();
  do {
    if (vistos.has(cursor)) throw new Error('repeated record cursor');
    vistos.add(cursor);
    if (parado()) return { registros, parcial: true };
    const pag = await cli.listRecords(tabla, {
      ...lectura,
      limit: PAGINA_ENTERA,
      ...(cursor ? { cursor } : {}),
    });
    if (registros.length + pag.records.length > tope)
      return {
        registros: registros.concat(pag.records.slice(0, tope - registros.length)),
        parcial: true,
      };
    registros.push(...pag.records);
    cursor = pag.next_cursor ?? '';
  } while (cursor && registros.length < tope);
  return { registros, parcial: cursor !== '' };
}
