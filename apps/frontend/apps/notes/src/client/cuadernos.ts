/* SPDX-License-Identifier: Apache-2.0 */
import type { Notebook, NotebookInput } from '@sytue/api-clients';

export type ColocacionCuaderno = 'before' | 'after' | 'inside';
export interface CambioCuaderno {
  notebook: Notebook;
  input: NotebookInput;
}

export const ordenDeCuaderno = (a: Notebook, b: Notebook): number =>
  a.position - b.position || a.created_at.localeCompare(b.created_at) || a.id.localeCompare(b.id);

/** PUT sustituye todos los ajustes: mover nunca cambia acceso, formato ni cifrado. */
export function ajustesDelCuaderno(nb: Notebook): NotebookInput {
  return {
    title: nb.title,
    parent_id: nb.parent_id ?? null,
    emoji: nb.emoji ?? '',
    color: nb.color,
    layout: nb.layout,
    visibility: nb.visibility,
    indexable: nb.indexable,
    encrypted: nb.encrypted,
    crypto: nb.crypto ?? null,
    room_id: nb.room_id ?? '',
    position: nb.position,
  };
}

/** Un plan de posiciones enteras sin empates; deja espacio entre ellas para el siguiente gesto. */
export function colocarCuaderno(
  notebooks: readonly Notebook[],
  id: string,
  destino: string,
  lado: ColocacionCuaderno,
): CambioCuaderno[] | null {
  const origen = notebooks.find((n) => n.id === id);
  const target = notebooks.find((n) => n.id === destino);
  if (!origen || !target || origen === target || origen.read_only || target.read_only) return null;
  const padre = lado === 'inside' ? target.id : (target.parent_id ?? null);
  const vistos = new Set<string>();
  let subiendo = padre;
  while (subiendo) {
    if (subiendo === id || vistos.has(subiendo)) return null;
    vistos.add(subiendo);
    subiendo = notebooks.find((n) => n.id === subiendo)?.parent_id ?? null;
  }
  const hermanos = notebooks
    .filter((n) => (n.parent_id ?? null) === padre && n.id !== id)
    .sort(ordenDeCuaderno);
  const indice =
    lado === 'inside'
      ? hermanos.length
      : hermanos.findIndex((n) => n.id === destino) + (lado === 'after' ? 1 : 0);
  if (indice < 0) return null;
  const anterior = hermanos[indice - 1]?.position;
  const siguiente = hermanos[indice]?.position;
  const posicion =
    anterior === undefined
      ? (siguiente ?? 2048) - 1024
      : siguiente === undefined
        ? anterior + 1024
        : Math.floor((anterior + siguiente) / 2);
  if (
    Number.isSafeInteger(posicion) &&
    Math.abs(posicion) < 2_000_000_000 &&
    (anterior === undefined || posicion > anterior) &&
    (siguiente === undefined || posicion < siguiente)
  ) {
    if ((origen.parent_id ?? null) === padre && origen.position === posicion) return [];
    return [
      {
        notebook: origen,
        input: { ...ajustesDelCuaderno(origen), parent_id: padre, position: posicion },
      },
    ];
  }
  hermanos.splice(indice, 0, origen);
  // Solo se renumera cuando no queda un entero libre entre los vecinos.
  const cambios = hermanos.flatMap((nb, i) => {
    const position = (i + 1) * 1024;
    if (nb.position === position && (nb.parent_id ?? null) === padre) return [];
    return [{ notebook: nb, input: { ...ajustesDelCuaderno(nb), parent_id: padre, position } }];
  });
  return cambios.some((c) => c.notebook.read_only) ? null : cambios;
}

/** La rama de un cuaderno: él y todo lo que cuelga de él, a cualquier nivel. */
export function ramaDe(notebooks: readonly Notebook[], id: string): Set<string> {
  const hijos = new Map<string, string[]>();
  for (const n of notebooks) {
    if (!n.parent_id) continue;
    const lista = hijos.get(n.parent_id) ?? [];
    lista.push(n.id);
    hijos.set(n.parent_id, lista);
  }
  const rama = new Set([id]);
  // Set visita también las altas durante el recorrido, una sola vez incluso con ciclos.
  for (const padre of rama) for (const hijo of hijos.get(padre) ?? []) rama.add(hijo);
  return rama;
}

/**
 * Dónde se puede colgar un cuaderno con «Mover cuaderno a…»: ni él ni su rama (sería
 * un ciclo), ni uno de solo lectura, ni el padre que ya tiene (no movería nada).
 */
export function destinosDeCuaderno(notebooks: readonly Notebook[], id: string): Notebook[] {
  const rama = ramaDe(notebooks, id);
  const padre = notebooks.find((n) => n.id === id)?.parent_id ?? null;
  return notebooks.filter((n) => !rama.has(n.id) && !n.read_only && n.id !== padre);
}

/**
 * El plan de «Mover cuaderno a…»: al final de los hijos de `padre`, o de la raíz con
 * `null`. Es el mismo plan que arrastrar y soltar; `null` si no se puede.
 *
 * En la raíz va detrás de TODAS (la mayor posición + 1024), también de las de solo
 * lectura, y solo cambia él: colocarlo «detrás de la última escribible» podía dejarlo
 * antes de una ajena y renumerar. Es el `entradaMoverCuaderno` de Fyne.
 */
export function moverCuadernoA(
  notebooks: readonly Notebook[],
  id: string,
  padre: string | null,
): CambioCuaderno[] | null {
  if (padre !== null) return colocarCuaderno(notebooks, id, padre, 'inside');
  const origen = notebooks.find((n) => n.id === id);
  if (!origen || origen.read_only) return null;
  if ((origen.parent_id ?? null) === null) return [];
  const raices = notebooks.filter((n) => (n.parent_id ?? null) === null && n.id !== id);
  const posicion = raices.length ? Math.max(...raices.map((n) => n.position)) + 1024 : 1024;
  return [
    {
      notebook: origen,
      input: { ...ajustesDelCuaderno(origen), parent_id: null, position: posicion },
    },
  ];
}
