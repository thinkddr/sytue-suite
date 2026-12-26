/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El cuaderno como TABLERO: una columna por estado de una etiqueta y, delante, las notas que
 * no la llevan. No guarda nada nuevo: mover una nota de columna es ponerle ese estado.
 * Espejo de `apps/fyne/apps/notes/tablero.go`.
 */
import type { Note, NoteState, Tag } from '@sytue/api-clients';

export interface ColumnaDeTablero {
  /** El estado; null, las notas sin la etiqueta. */
  estado: string | null;
  nombre: string;
  color: string;
  notas: Note[];
}

/** El estado de esa etiqueta que lleva la nota, si lleva alguno que siga existiendo. */
export function estadoDe(n: Pick<Note, 'states'>, tag: Tag): string | null {
  const id = n.states?.find((s) => s.tag_id === tag.id)?.state_id;
  return id && tag.states.some((s) => s.id === id) ? id : null;
}

/** Las columnas de `tag` con las notas de `notas`, en el orden en que llegan. */
export function columnasDe(tag: Tag, notas: readonly Note[], sin: string): ColumnaDeTablero[] {
  const de = (estado: string | null) => notas.filter((n) => estadoDe(n, tag) === estado);
  return [
    { estado: null, nombre: sin, color: '', notas: de(null) },
    ...tag.states
      .filter((s) => s.id)
      .map((s) => ({
        estado: s.id!,
        nombre: s.emoji ? `${s.emoji} ${s.name}` : s.name,
        color: s.color ?? '',
        notas: de(s.id!),
      })),
  ];
}

/** Los estados de una nota con el de `tag` cambiado: son excluyentes dentro de la etiqueta. */
export function conEstado(
  estados: readonly NoteState[] | undefined,
  tag: Tag,
  estado: string | null,
): NoteState[] {
  const resto = (estados ?? []).filter((s) => s.tag_id !== tag.id);
  const s = tag.states.find((x) => x.id === estado);
  if (!s?.id) return resto;
  return [
    ...resto,
    {
      tag_id: tag.id,
      tag_name: tag.name,
      state_id: s.id,
      name: s.name,
      ...(s.emoji ? { emoji: s.emoji } : {}),
      color: s.color ?? '',
    },
  ];
}
