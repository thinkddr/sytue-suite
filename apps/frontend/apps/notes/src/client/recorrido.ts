/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * ATRÁS Y ADELANTE por los cuadernos y las notas que se han ido abriendo, como en un
 * navegador. Vive en memoria: es el recorrido de esta sesión, no un historial guardado.
 * Espejo de `recorrido.go`, con los casos de `testdata/recorrido.json`.
 */
export interface Lugar {
  cuaderno: string;
  nota: string | null;
}

export interface Recorrido {
  lugares: readonly Lugar[];
  /** Dónde se está; −1 si aún no se ha abierto nada. */
  i: number;
}

const TOPE = 50;
export const SIN_RECORRIDO: Recorrido = { lugares: [], i: -1 };

/**
 * Se ha llegado a `lugar`. Lo que quedaba por delante se olvida, como al pulsar un enlace
 * después de volver atrás. Con `dentro`, elegir una nota del MISMO cuaderno no es ir a otro
 * sitio —en una lista se pasa de una a otra leyendo—: se apunta en el lugar en el que se
 * está, y al volver se vuelve a ella. Igual en un árbol recién abierto, sin nota aún.
 */
export function visitar(r: Recorrido, lugar: Lugar, dentro: boolean): Recorrido {
  const aqui = r.lugares[r.i];
  if (aqui && aqui.cuaderno === lugar.cuaderno) {
    // Soltar la nota (Escape, volver a la lista) tampoco es ir a otro sitio.
    if (lugar.nota === null || aqui.nota === lugar.nota) return r;
    if (dentro || aqui.nota === null)
      return { ...r, lugares: r.lugares.map((l, i) => (i === r.i ? lugar : l)) };
  }
  const lugares = [...r.lugares.slice(0, r.i + 1), lugar].slice(-TOPE);
  return { lugares, i: lugares.length - 1 };
}

/** Un paso atrás (−1) o adelante (1), saltando lo que ya no `existe`; null si no hay. */
export function pasoDe(
  r: Recorrido,
  paso: -1 | 1,
  existe: (l: Lugar) => boolean,
): Recorrido | null {
  for (let i = r.i + paso; i >= 0 && i < r.lugares.length; i += paso)
    if (existe(r.lugares[i]!)) return { ...r, i };
  return null;
}
