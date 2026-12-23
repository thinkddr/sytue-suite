/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde se PINTA cada nota en el tablero libre. Una nota que nunca se ha colocado
 * —creada en columnas o en lista, importada, llegada de otro dispositivo— trae
 * (0, 0), y al pasar el cuaderno a libre todas caían en el mismo punto: un montón
 * del que solo se veía la de arriba. Ahora, la que cae justo donde ya hay otra baja
 * PASO_CASCADA a la derecha y abajo, como las notas nuevas, hasta dar con un sitio
 * libre: se ve la cabecera de cada una y se puede agarrar.
 *
 * Es solo al pintar: la posición guardada no cambia hasta que alguien la mueve. El
 * orden es el de las notas, no el de pintado, para que arrastrar una no recoloque
 * a las demás. Sin DOM, para poder probarlo. Lo mismo en Fyne: `posicionesLibres`.
 */

/** Lo que baja y se aparta cada nota de la cascada: el mismo paso que las nuevas. */
export const PASO_CASCADA = 28;

export interface PuntoLibre {
  x: number;
  y: number;
}

export function posicionesLibres(
  notes: readonly { id: string; x: number; y: number }[],
): Map<string, PuntoLibre> {
  const ocupados = new Set<string>();
  const out = new Map<string, PuntoLibre>();
  for (const n of notes) {
    let x = Math.max(0, n.x);
    let y = Math.max(0, n.y);
    while (ocupados.has(`${x},${y}`)) {
      x += PASO_CASCADA;
      y += PASO_CASCADA;
    }
    ocupados.add(`${x},${y}`);
    out.set(n.id, { x, y });
  }
  return out;
}
