/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Todas las filas de una lista, página a página. El servicio da 200 como mucho por
 * petición; quien reparte facturas por tramos o pinta un mes las necesita todas, y si no
 * llegan todas tiene que DECIRLO: un total de lo que se pudo leer no es el total.
 */
import type { Pagina, Registro } from '../components/tipos.js';
import { api, consulta } from './api.js';

/** Lo más que se lee de una vez: 25 páginas de 200. */
export const TOPE_PAGINAS = 25;

export interface Todas {
  registros: Registro[];
  etiquetas: Record<string, string>;
  /** Están todas: el servicio no dejó cursor. */
  completo: boolean;
}

export async function traerTodas(
  modelo: string,
  filtro: Record<string, string | number | undefined>,
  signal?: AbortSignal,
): Promise<Todas> {
  // Por id: si alguien cambia una fila entre dos páginas, puede venir en las dos.
  const porId = new Map<string, Registro>();
  const etiquetas: Record<string, string> = {};
  let cursor = '';
  for (let i = 0; i < TOPE_PAGINAS; i++) {
    // oxlint-disable-next-line no-await-in-loop -- cada página da el cursor de la siguiente
    const p = await api<Pagina>(
      `${modelo}${consulta({ ...filtro, limite: 200, cursor })}`,
      signal ? { signal } : {},
    );
    for (const r of p.registros ?? []) porId.set(r.id, r);
    Object.assign(etiquetas, p.etiquetas);
    cursor = p.siguiente ?? '';
    if (!cursor) return { registros: [...porId.values()], etiquetas, completo: true };
  }
  return { registros: [...porId.values()], etiquetas, completo: false };
}

/** Las facturas emitidas y sin cobrar (o pagar), en todos los estados que lo son. */
export async function traerAbiertas(
  modelo: string,
  estados: readonly string[],
  signal?: AbortSignal,
): Promise<Todas> {
  const partes = await Promise.all(
    estados.map((estado) =>
      traerTodas(modelo, { estado, orden: 'vencimiento', dir: 'asc' }, signal),
    ),
  );
  return {
    registros: partes.flatMap((p) => p.registros),
    etiquetas: Object.assign({}, ...partes.map((p) => p.etiquetas)) as Record<string, string>,
    completo: partes.every((p) => p.completo),
  };
}
