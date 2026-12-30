/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los objetos que flotan sobre la hoja —gráficos, segmentaciones, imágenes y formas— siguen a
 * la celda en la que empiezan cuando la rejilla cambia debajo: al insertar o borrar filas o
 * columnas, al cambiar su medida y al ocultarlas. Es el «mover sin cambiar tamaño» de Excel, y
 * como salen al `.xlsx` (`oneCellAnchor`): se corren, pero no se estiran.
 *
 * La posición se guarda en px desde la esquina de la hoja, así que aquí se busca la unidad que
 * hay debajo con las medidas de ANTES y se pone en la misma con las de DESPUÉS. La app nativa
 * tiene el gemelo en `apps/fyne/calcus/seguir.go`, con los vectores `seguir` de
 * `calcus-funciones.json`.
 *
 * ponytail: al filtrar o plegar un esquema no se mueven. Un filtro puede ser solo de quien mira,
 * y la posición es de todos.
 */
import type { SheetData } from '../types';
import { CHART_POS_MAX, isPermissionGranted } from './format';
import type { Desplazamiento } from './refshift';

/** Las filas o las columnas de una hoja: dónde empieza la primera y lo que mide cada una (una
 *  oculta, 0). */
export interface EjeHoja {
  origen: number;
  mide: (i: number) => number;
}

/** Dónde queda, en su eje, lo que empezaba en `p`. `d`: lo que se inserta o se borra. */
export function posicionTras(
  p: number,
  antes: EjeHoja,
  despues: EjeHoja,
  d?: Pick<Desplazamiento, 'desde' | 'cantidad'>,
): number {
  if (p < antes.origen) return p; // sobre los encabezados: no hay celda debajo
  let i = 0;
  let dentro = p - antes.origen;
  // Con CHART_POS_MAX de tope, la cuenta acaba siempre: cada unidad vista mide algo.
  for (let m = antes.mide(0); dentro >= m && i < 1_048_576; m = antes.mide(++i)) dentro -= m;
  if (d && i >= d.desde) {
    const fin = d.desde - d.cantidad; // de lo borrado
    if (d.cantidad < 0 && i < fin) [i, dentro] = [d.desde, 0];
    else i += d.cantidad;
  }
  let x = despues.origen;
  for (let k = 0; k < i; k++) x += despues.mide(k);
  return Math.min(CHART_POS_MAX, Math.round(x + Math.min(dentro, despues.mide(i))));
}

/** La hoja con sus objetos corridos en un eje. Los que no se mueven siguen siendo los mismos; con
 *  la hoja protegida sin `objects`, todos. */
export function objetosTras(s: SheetData, eje: 'x' | 'y', tras: (p: number) => number): SheetData {
  if (!isPermissionGranted(s.protect, 'objects')) return s;
  const out = { ...s };
  let cambia = false;
  const mover = <T extends { x?: number; y?: number }>(lista: T[] | undefined): T[] | undefined =>
    lista?.map((o) => {
      const p = o[eje] ?? SIN_SITIO[eje];
      const n = tras(p);
      if (n === p) return o;
      cambia = true;
      return { ...o, [eje]: n };
    });
  if (s.charts) out.charts = mover(s.charts)!;
  if (s.slicers) out.slicers = mover(s.slicers)!;
  if (s.figures) out.figures = mover(s.figures)!;
  return cambia ? out : s;
}

/** Dónde se pinta una tarjeta que no dice su sitio. */
const SIN_SITIO = { x: 96, y: 48 };
