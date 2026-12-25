/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los filtros de «Buscar»: por cuaderno, por tipo y por fecha de edición, sobre lo que ya
 * ha llegado y sin volver a preguntar. Los mismos casos que Fyne (`filtro_busqueda.json`).
 */

export interface FiltroBusqueda {
  /** El id del cuaderno, o vacío: todos. */
  cuaderno: string;
  /** El tipo de nota, o vacío: todos. */
  tipo: string;
  /** Los últimos tantos días; 0, cualquier fecha. */
  dias: number;
}

export const SIN_FILTRO: FiltroBusqueda = { cuaderno: '', tipo: '', dias: 0 };
export const DIAS_DE_FILTRO = [7, 30, 365] as const;

const DIA = 24 * 60 * 60 * 1000;

export function filtrarHits<
  H extends { notebook_id: string; kind: string; updated_at?: string | undefined },
>(hits: readonly H[], f: FiltroBusqueda, ahora: number): H[] {
  const desde = f.dias > 0 ? ahora - f.dias * DIA : -Infinity;
  return hits.filter(
    (h) =>
      (!f.cuaderno || h.notebook_id === f.cuaderno) &&
      (!f.tipo || h.kind === f.tipo) &&
      (f.dias === 0 || Date.parse(h.updated_at ?? '') >= desde),
  );
}
