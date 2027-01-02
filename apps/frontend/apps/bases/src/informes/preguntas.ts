/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué le pregunta cada objeto de un informe al servicio, con los filtros que le tocan: los
 * suyos, los de la página, lo marcado en los segmentadores y lo pulsado en otro gráfico.
 * Un filtro solo alcanza a los objetos de SU tabla.
 */
import type {
  BasesDimension,
  BasesField,
  BasesMeasure,
  BasesQuery,
  BasesReportFilter,
  BasesReportPage,
  BasesReportSort,
  BasesTable,
  BasesVisual,
} from '@sytue/api-clients/bases';
import { efectivo } from '../lib/formulas.js';
import { camposDe, completo } from './modelo.js';

/** Lo elegido en un objeto —segmentador o gráfico— por quien mira. No se guarda. */
export interface Seleccion {
  tabla: string;
  dim: BasesDimension;
  valores: (string | null)[];
}
/** Lo elegido en cada objeto, por su id. */
export type Selecciones = Readonly<Record<string, Seleccion>>;

export const filtroDeSeleccion = (s: Seleccion): BasesReportFilter => ({
  field: s.dim.field,
  op: 'in',
  value: s.valores,
  ...(s.dim.bucket ? { bucket: s.dim.bucket } : {}),
});

/** Marca o desmarca un valor. Al quedarse sin ninguno, la elección desaparece. */
export function alternarValor(
  s: Selecciones,
  visual: BasesVisual,
  valor: string | null,
  sumar: boolean,
): Selecciones {
  if (!visual.table || !visual.category) return s;
  const antes = s[visual.id]?.valores ?? [];
  const estaba = antes.includes(valor);
  const valores = sumar
    ? estaba
      ? antes.filter((x) => x !== valor)
      : [...antes, valor]
    : estaba && antes.length === 1
      ? []
      : [valor];
  const { [visual.id]: _, ...resto } = s;
  return valores.length === 0
    ? resto
    : { ...resto, [visual.id]: { tabla: visual.table, dim: visual.category, valores } };
}

/** Olvida lo elegido en objetos que ya no están o que ahora hablan de otro campo. */
export function seleccionesVigentes(s: Selecciones, p: BasesReportPage): Selecciones {
  return Object.fromEntries(
    Object.entries(s).filter(([id, sel]) => {
      const v = p.visuals.find((x) => x.id === id);
      return (
        v?.table === sel.tabla &&
        v.category?.field === sel.dim.field &&
        v.category.bucket === sel.dim.bucket
      );
    }),
  );
}

/** Los valores de un objeto; sin ninguno, se cuentan los registros. */
export function medidasDe(v: BasesVisual): BasesMeasure[] {
  const vals = v.values ?? [];
  if (v.type === 'slicer' || v.type === 'table') return [];
  if (vals.length === 0) return v.type === 'scatter' ? [] : [{ agg: 'count' }];
  // Con leyenda, cada color es un valor de la leyenda: no cabe además uno por medida.
  return v.series && v.type !== 'scatter' ? vals.slice(0, 1) : vals;
}

/** Si el orden natural de un campo dice algo: el tiempo, los números y las opciones. */
const conOrdenPropio = (c: BasesField | undefined): boolean =>
  c !== undefined && ['date', 'number', 'select', 'checkbox'].includes(efectivo(c).kind);

/** Cómo se ordena un objeto: lo elegido o, si no, lo que se espera de su campo. */
export function ordenDe(v: BasesVisual, campos: readonly BasesField[]): BasesReportSort {
  if (v.sort) return v.sort;
  if (v.type === 'slicer' || v.type === 'matrix') return { by: 'category', dir: 'asc' };
  const c = campos.find((x) => x.id === v.category?.field);
  return conOrdenPropio(c) ? { by: 'category', dir: 'asc' } : { by: 'value', dir: 'desc' };
}

/** La pregunta de un objeto, o `null` si todavía no tiene nada que preguntar. */
export function preguntaDe(
  v: BasesVisual,
  pagina: BasesReportPage,
  sel: Selecciones,
  tablas: readonly BasesTable[],
): BasesQuery | null {
  if (v.type === 'text' || !v.table || !completo(v)) return null;
  const filters: BasesReportFilter[] = [
    ...(v.filters ?? []),
    ...(pagina.filters ?? []).filter((f) => f.table === v.table).map(({ table: _, ...f }) => f),
    ...Object.entries(sel)
      // A quien se ha pulsado no se le filtra: tiene que seguir enseñando el resto.
      .filter(([id, s]) => id !== v.id && s.tabla === v.table)
      .map(([, s]) => filtroDeSeleccion(s)),
  ];
  const comun = { id: v.id, table: v.table, ...(filters.length > 0 ? { filters } : {}) };
  if (v.type === 'table')
    return {
      ...comun,
      columns: v.columns ?? [],
      ...(v.sort ? { sort: v.sort } : {}),
      ...(v.limit ? { limit: v.limit } : {}),
    };
  const values = medidasDe(v);
  const group = [v.category, v.series].filter((d): d is BasesDimension => d !== undefined);
  if (v.type === 'card') return { ...comun, values };
  return {
    ...comun,
    group,
    ...(values.length > 0 ? { values } : {}),
    sort: ordenDe(v, camposDe(tablas, v.table)),
    // Con leyenda, el tope contaría parejas y cortaría categorías a medias: se corta aquí,
    // después de sumar cada categoría (`forma.ts`).
    ...(v.limit && group.length === 1 ? { limit: v.limit } : {}),
  };
}

/** Lo que identifica una pregunta: si no cambia, no hay que volver a hacerla. */
export const claveDePregunta = (q: BasesQuery): string => JSON.stringify(q);
