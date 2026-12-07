/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo poco que la pantalla decide sobre el valor de un campo de formulario. Leer,
 * escribir, calcular y dibujar es del motor.
 */

/** Las opciones elegidas en una lista de selección múltiple: `valor` las lleva una
 *  por línea, que es como las lee y las escribe el motor. */
export function elegidasDeLista(valor: string): string[] {
  return valor === '' ? [] : valor.split('\n');
}

/** El valor de la lista tras marcar o desmarcar una opción: las elegidas, una por
 *  línea y en el orden de la lista, se marquen en el orden que se marquen. */
export function conOpcionDeLista(
  opciones: readonly string[],
  valor: string,
  opcion: string,
  marcada: boolean,
): string {
  const antes = elegidasDeLista(valor);
  return opciones.filter((o) => (o === opcion ? marcada : antes.includes(o))).join('\n');
}
