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

/** La forma más nueva: 2 son el giro, la sangría y «reducir hasta ajustar», el mensaje de
 *  entrada, la lista desde un rango y la casilla, las reglas por la media y por fechas, y la
 *  línea de tendencia (2026-12); 3 son el superíndice de celda y el título del error de
 *  validación. */
export const FORMA_HOJA = 3;

const CLASES_2 = new Set<string | undefined>(['above', 'below', 'date']);

/** Al fusionar llega lo que hay guardado, sin pasar por `sanitizeSheet`. */
const lista = <T>(v: readonly T[] | undefined): readonly Partial<T>[] =>
  Array.isArray(v) ? v.map((x: T | null) => x ?? {}) : [];

/** La forma que pide lo que lleva la hoja; 0 si nada pide ninguna. */
function necesita(s: SheetData): number {
  const estilos = lista(Object.values(s.styles ?? {}));
  const validaciones = lista(s.validations);
  if (estilos.some((e) => e.sup) || validaciones.some((v) => v.errorTitle)) return FORMA_HOJA;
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
