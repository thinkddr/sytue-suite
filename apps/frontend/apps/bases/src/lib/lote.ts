/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Un trabajo de muchas filas: el servicio no tiene escrituras en lote, así que es UNA
 * petición por fila, en orden. Se cuenta por dónde va, se puede parar y al acabar se dice
 * cuántas no salieron. Un fallo de una fila (ya no existe, la enlaza otra, su valor no
 * vale) no para las demás; uno que daría lo mismo en todas (sesión caducada, sin permiso,
 * sin red) sí, y lo que falta se cuenta como no hecho. Fyne: `apps/fyne/apps/bases/lote.go`.
 */
import { HttpError } from '@sytue/api-clients';

export interface AvanceLote {
  /** Las que han salido bien. */
  hechas: number;
  /** Las que el servicio ha rechazado. */
  fallidas: number;
  total: number;
}

export interface ResultadoLote extends AvanceLote {
  /** El primer fallo, para decir por qué; `null` si no hubo. */
  error: unknown;
}

/** Un fallo que es de esa fila y no de todas. */
const ESTADOS_DE_FILA = new Set([400, 404, 409, 413, 422]);
export const esDeLaFila = (e: unknown): boolean =>
  e instanceof HttpError && ESTADOS_DE_FILA.has(e.status);

/** Cuántas veces se reintenta lo que el freno de peticiones rechaza (429). */
const REINTENTOS = 5;

/**
 * Hace una petición y, si el servicio dice que van demasiadas seguidas (429), espera un
 * segundo y la repite. Va en cada petición y no en la fila: repetir una fila de varias
 * celdas volvería a escribir las que ya estaban.
 */
export async function reintentar<R>(pedir: () => Promise<R>, espera = 1000): Promise<R> {
  for (let i = 0; ; i++) {
    try {
      return await pedir();
    } catch (e) {
      if (!(e instanceof HttpError) || e.status !== 429 || i >= REINTENTOS) throw e;
      await new Promise((ok) => setTimeout(ok, espera));
    }
  }
}

export async function ejecutarLote<C>(
  cosas: readonly C[],
  hacer: (cosa: C) => Promise<void>,
  opciones: { alAvanzar?: (a: AvanceLote) => void; parado?: () => boolean } = {},
): Promise<ResultadoLote> {
  const r: ResultadoLote = { hechas: 0, fallidas: 0, total: cosas.length, error: null };
  for (const cosa of cosas) {
    if (opciones.parado?.()) break;
    try {
      await hacer(cosa);
      r.hechas++;
    } catch (e) {
      r.fallidas++;
      r.error ??= e;
      if (!esDeLaFila(e)) break;
    }
    opciones.alAvanzar?.({ hechas: r.hechas, fallidas: r.fallidas, total: r.total });
  }
  return r;
}
