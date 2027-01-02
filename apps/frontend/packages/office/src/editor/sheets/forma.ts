/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La marca `forma` de una hoja (`SheetData.forma`), para las apps nativas sin actualizar.
 *
 * Calcus de Fyne abre en solo lectura una hoja con una CLAVE que no conoce, pero no mira
 * dentro de los estilos, las reglas o los gráficos: un campo nuevo ahí dentro lo perdía al
 * guardar, sin decir nada. Por eso la hoja que lleva alguno lo dice en una clave suya, y la
 * que no lleva ninguno no lleva la marca y se escribe como siempre.
 *
 * Quien añada un campo ANIDADO sube `FORMA_HOJA` y lo pone con su número en `necesita`
 * (y en `forma` de `apps/fyne/calcus/forma.go` y `formaNecesaria` de
 * `apps/nucleo/office/model/forma.go`, con los mismos vectores): la nativa que solo llegue
 * al número anterior abrirá esas hojas en solo lectura. Una clave de hoja nueva no lo
 * necesita: ella sola ya las cierra.
 */
import type { SheetData, SheetModel } from '../types';
import type { SheetPivot } from './pivot';

/** La forma más nueva: 2 son el giro, la sangría y «reducir hasta ajustar», el mensaje de
 *  entrada, la lista desde un rango y la casilla, las reglas por la media y por fechas, y la
 *  línea de tendencia (2026-12); 3 son el superíndice de celda y el título del error de
 *  validación; 4, los gráficos que calculan lo que pintan y el dinámico, los límites del eje,
 *  las barras de error y las otras tendencias (también por serie), la escala de tiempo, y lo que una dinámica no
 *  sabía: ordenar y filtrar sus campos, agruparlos a mano, los campos y los elementos
 *  calculados, los otros «mostrar como», y su diseño y sus colores; y el filtro por icono. */
export const FORMA_HOJA = 4;

const CLASES_2 = new Set<string | undefined>(['above', 'below', 'date']);
const GRAFICOS_4 = new Set<string | undefined>([
  'waterfall',
  'histogram',
  'pareto',
  'funnel',
  'box',
  'treemap',
  'sunburst',
  'bubble',
  'stock',
]);

const CAMPOS_GRAFICO_4 = [
  'percent',
  'min',
  'max',
  'log',
  'secMin',
  'secMax',
  'secLog',
  'errors',
  'errorsX',
  'trendEq',
  'trendForward',
  'trendBackward',
  'seriesAnalysis',
  'blanks',
] as const;
const TENDENCIAS_4 = new Set<string | undefined>(['log', 'power', 'poly']);

const SHOWS_ANTES = new Set<string>(['normal', 'pctGrand', 'pctCol', 'pctRow', 'pctParent']);

/** Al fusionar llega lo que hay guardado, sin pasar por `sanitizeSheet`. */
const lista = <T>(v: readonly T[] | undefined): readonly Partial<T>[] =>
  Array.isArray(v) ? v.map((x: T | null) => x ?? {}) : [];

const CAMPOS_DINAMICA_4 = [
  'dateFilters',
  'layout',
  'subtotalsTop',
  'repeat',
  'blank',
  'style',
  'bandRows',
  'bandCols',
] as const;

/** ¿Lleva la dinámica algo que las de antes no sabían? */
const dinamica4 = (p: Partial<SheetPivot>): boolean =>
  CAMPOS_DINAMICA_4.some((k) => p[k] !== undefined) ||
  [...lista(p.rows), ...lista(p.cols), ...lista(p.filters)].some(
    (c) => c.by !== undefined || c.where || c.text || c.groups || c.when || c.calc,
  ) ||
  lista(p.values).some(
    (v) => v.formula !== undefined || (v.show !== undefined && !SHOWS_ANTES.has(v.show)),
  );

/** La forma que pide lo que lleva la hoja; 0 si nada pide ninguna. */
function necesita(s: SheetData): number {
  const estilos = lista(Object.values(s.styles ?? {}));
  const validaciones = lista(s.validations);
  // Más allá de 2200 px las nativas de antes traían el gráfico de vuelta.
  const lejos = (v: unknown): boolean => typeof v === 'number' && v > 2200;
  if (
    lista(s.charts).some(
      (g) =>
        GRAFICOS_4.has(g.type) ||
        g.pivot ||
        g.sheet ||
        lejos(g.x) ||
        lejos(g.y) ||
        CAMPOS_GRAFICO_4.some((k) => g[k] !== undefined) ||
        TENDENCIAS_4.has(g.trend),
    ) ||
    lista(Object.values(s.autofilter?.cond ?? {})).some((c) => c.op === 'icon') ||
    lista(s.slicers).some((x) => x.dates || lejos(x.x) || lejos(x.y)) ||
    lista(s.pivots).some(dinamica4) ||
    estilos.some((e) => e.sub || e.ul)
  )
    return FORMA_HOJA;
  if (estilos.some((e) => e.sup) || validaciones.some((v) => v.errorTitle)) return 3;
  const v2 =
    estilos.some((e) => e.rot || e.indent || e.shrink) ||
    validaciones.some(
      (v) =>
        v.type === 'checkbox' ||
        v.promptTitle ||
        v.prompt ||
        ((v.type ?? 'list') === 'list' && v.formula),
    ) ||
    lista(s.condFormats).some((r) => CLASES_2.has(r.kind)) ||
    lista(s.charts).some((g) => g.trend);
  return v2 ? 2 : 0;
}

/**
 * El libro con la marca en las hojas que la necesitan. No quita ninguna: el lienzo no la
 * guarda en su estado (`sanitizeSheet` la suelta al cargar), así que al escribir sale solo
 * donde hace falta; y al fusionar lo de dos personas es mejor que sobre a que falte.
 */
export function conForma(m: SheetModel): SheetModel {
  const falta = (s: SheetData): boolean => necesita(s) > (Number(s.forma) || 0);
  if (!m.sheets.some(falta)) return m;
  return { ...m, sheets: m.sheets.map((s) => (falta(s) ? { ...s, forma: necesita(s) } : s)) };
}
