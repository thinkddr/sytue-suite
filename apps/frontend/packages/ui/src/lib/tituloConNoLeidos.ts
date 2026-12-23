/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */

/** Más de 99 se escribe «99+»: el número exacto no cambia lo que hay que hacer. */
const TOPE_NO_LEIDOS = 99;

/** El título de la pestaña con el total delante, o el de siempre si no hay nada. */
export function tituloConNoLeidos(base: string, total: number): string {
  if (total <= 0) return base;
  const n = total > TOPE_NO_LEIDOS ? `${TOPE_NO_LEIDOS}+` : String(total);
  return `(${n}) ${base}`;
}
