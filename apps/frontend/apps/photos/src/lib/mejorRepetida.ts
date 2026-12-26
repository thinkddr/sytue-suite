/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cuál de un grupo de repetidas se propone conservar. Es una propuesta: nada se tira sin
 * que la persona lo confirme. El orden de los criterios es «lo que alguien ya decidió»
 * (la favorita), «lo que más foto tiene» (píxeles y peso) y, para no bailar entre
 * recargas, la fecha y el id.
 *
 * Fyne aplica la MISMA regla en `apps/fyne/apps/photos/mejor_repetida.go`, con los mismos
 * casos en `testdata/mejor-repetida.json`.
 */
interface Candidata {
  id: string;
  favorite: boolean;
  width: number;
  height: number;
  sizeBytes: number;
  takenAtFromExif: boolean;
  takenAt: string;
}

export function mejorDeGrupo<F extends Candidata>(fotos: readonly F[]): F | undefined {
  return [...fotos].sort(
    (a, b) =>
      Number(b.favorite) - Number(a.favorite) ||
      b.width * b.height - a.width * a.height ||
      b.sizeBytes - a.sizeBytes ||
      Number(b.takenAtFromExif) - Number(a.takenAtFromExif) ||
      (Date.parse(a.takenAt) || 0) - (Date.parse(b.takenAt) || 0) ||
      (a.id < b.id ? -1 : 1),
  )[0];
}
