/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo mismo a varios vídeos: el servicio no tiene lotes, así que va una petición por
 * vídeo, de una en una. Un fallo no para los demás, y al final se dice cuáles faltan.
 */
export async function porCadaUno<V>(
  lista: readonly V[],
  hacer: (v: V) => Promise<unknown>,
  alAvanzar: (hechos: number) => void,
): Promise<{ hechos: V[]; faltan: V[] }> {
  const hechos: V[] = [];
  const faltan: V[] = [];
  for (const v of lista) {
    try {
      await hacer(v);
      hechos.push(v);
    } catch {
      faltan.push(v);
    }
    alAvanzar(hechos.length + faltan.length);
  }
  return { hechos, faltan };
}
