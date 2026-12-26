/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * «Ver después»: la cola de cada persona en este dispositivo. Son solo ids, en orden de
 * llegada: el título y el póster se piden, y así un vídeo borrado o al que ya no se
 * tiene acceso desaparece sin dejar rastro. La pareja nativa es
 * `apps/fyne/apps/cast/despues.go`, con los mismos casos (`testdata/despues.json`).
 */
import { almacenPorDefecto, guardarEn, leerDe } from './almacen.js';

/** Los que caben: pasado esto, una cola es un archivo y nadie la ve entera. */
export const MAX_DESPUES = 50;
/** Lo que se espera antes de pasar al siguiente, con «Cancelar» a la vista (s). */
export const CUENTA_ATRAS_S = 8;

/** Lo guardado sin basura ni repetidos. */
export function validarCola(crudo: unknown): string[] {
  if (!Array.isArray(crudo)) return [];
  const ids = crudo.filter((x): x is string => typeof x === 'string' && x !== '');
  return [...new Set(ids)].slice(0, MAX_DESPUES);
}

/** La cola con ese vídeo al final, o sin él si ya estaba. */
export function alternar(cola: readonly string[], id: string): string[] {
  if (cola.includes(id)) return cola.filter((x) => x !== id);
  return validarCola([...cola, id]);
}

/**
 * Al acabar un vídeo: la cola sin él, y cuál va después (el que lo seguía o, si no
 * estaba en la cola, el primero). null, no queda ninguno.
 */
export function trasAcabar(
  cola: readonly string[],
  id: string,
): { cola: string[]; siguiente: string | null } {
  const i = cola.indexOf(id);
  const resto = cola.filter((x) => x !== id);
  return { cola: resto, siguiente: resto[Math.max(i, 0)] ?? resto[0] ?? null };
}

export const leerCola = (
  persona: string | null | undefined,
  almacen = almacenPorDefecto(),
): string[] => validarCola(leerDe('despues', persona, almacen));

export const guardarCola = (
  persona: string | null | undefined,
  cola: readonly string[],
  almacen = almacenPorDefecto(),
): boolean => guardarEn('despues', persona, cola, almacen);
