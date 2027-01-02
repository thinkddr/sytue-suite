/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las marcas de una nota que van en su `data`, como el ancho de lectura: viajan con ella a
 * otro dispositivo y, en un cuaderno cifrado, se sellan con el resto del contenido. Fyne
 * lee y escribe las mismas claves (apps/fyne/apps/notes/marcas.go).
 */
import type { Note } from '@sytue/api-clients';

/** «Proteger nota»: no se puede cambiar ni borrar hasta quitarle la protección. */
export const CLAVE_PROTEGIDA = 'bloqueada';
/** «Guardar como plantilla»: se ofrece en el menú de plantillas. */
export const CLAVE_PLANTILLA = 'plantilla';

export const estaMarcada = (data: Note['data'], clave: string): boolean => data?.[clave] === true;
export const estaProtegida = (data: Note['data']): boolean => estaMarcada(data, CLAVE_PROTEGIDA);

/** Los datos con la marca puesta o quitada; lo demás se queda como está. */
export function conMarca(
  data: Note['data'],
  clave: string,
  puesta: boolean,
): Record<string, unknown> {
  const { [clave]: _previa, ...resto } = data ?? {};
  return puesta ? { ...resto, [clave]: true } : resto;
}

/** Clave de `note.data` con las palabras que se quieren escribir en la nota. */
export const CLAVE_OBJETIVO = 'objetivo_palabras';
