/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Deshacer y rehacer lo escrito en las celdas (también un pegado, un relleno o un valor
 * puesto a muchas filas, que es UN paso). Aquí no se guarda la tabla sino qué celdas
 * cambiaron y de qué a qué: deshacer es volver a escribir lo de antes, con la misma
 * operación de celda. Y solo si la celda sigue como se dejó: si otra persona ha escrito
 * encima, deshacer lo mío se llevaría lo suyo.
 *
 * Crear, duplicar y borrar registros no entran: volver a crear un registro borrado le
 * daría otro id y dejaría sin destino a quien lo enlazaba. Fyne: `deshacer.go`.
 */
import type { BasesRecord, BasesValue } from '@sytue/api-clients/bases';

export interface CambioDeCelda {
  registro: string;
  campo: string;
  /** El campo es un enlace: antes y después son ids de registros. */
  enlace: boolean;
  antes: BasesValue;
  despues: BasesValue;
}

/** Lo que tiene ahora una celda, con la forma en que se guarda en un cambio. */
export function valorDeCelda(r: BasesRecord, campo: string, enlace: boolean): BasesValue {
  return enlace ? (r.links[campo] ?? []) : (r.data[campo] ?? null);
}

/** Si dos valores son el mismo; en un enlace, sin mirar el orden, que lo pone el servicio. */
export function mismoValor(a: BasesValue, b: BasesValue, enlace: boolean): boolean {
  const norma = (v: BasesValue): string =>
    JSON.stringify(enlace && Array.isArray(v) ? [...v].sort() : v);
  return norma(a) === norma(b);
}

/** Un paso, al revés: es lo que hay que escribir para deshacerlo. */
export function alReves(paso: readonly CambioDeCelda[]): CambioDeCelda[] {
  return paso.map((c) => ({ ...c, antes: c.despues, despues: c.antes })).reverse();
}
