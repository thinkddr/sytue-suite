/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué cambia al guardar las propiedades personalizadas. Fyne: `propiedades.go`.
 */
import type { Propiedad } from './api';

/**
 * Las que hay que mandar: las que dicen otra cosa y, vacías, las que ya no están. Dos con el mismo
 * nombre van las dos, para que el motor diga que no puede ser en vez de quedarse con una.
 */
export function cambiosDePropias(
  antes: readonly Propiedad[],
  filas: readonly Propiedad[],
): Propiedad[] {
  const decia = new Map(antes.map((p) => [p.nombre, p.valor]));
  const escritas = filas
    // Uno que ya estaba se deja como es: quitarle los espacios sería ponerle otro nombre.
    .map(({ nombre, valor }) => ({ nombre: decia.has(nombre) ? nombre : nombre.trim(), valor }))
    .filter((p) => p.nombre !== '' || p.valor.trim() !== '');
  const repetido = (p: Propiedad) => escritas.some((q) => q !== p && q.nombre === p.nombre);
  const quedan = new Set(escritas.map((p) => p.nombre));
  return [
    ...antes.filter((p) => !quedan.has(p.nombre)).map((p) => ({ nombre: p.nombre, valor: '' })),
    ...escritas.filter((p) => repetido(p) || p.valor !== (decia.get(p.nombre) ?? '')),
  ];
}

/** Como se enseña en un campo, que quita los saltos de línea y junta las palabras. */
export const enUnaLinea = (valor: string | undefined): string =>
  (valor ?? '').replaceAll(/\r\n|[\r\n]/g, ' ');
