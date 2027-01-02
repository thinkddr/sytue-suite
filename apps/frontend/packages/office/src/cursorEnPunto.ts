/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */

/** El hueco entre dos letras que hay bajo un punto de la ventana. */
export function cursorEnPunto(x: number, y: number): { nodo: Node; en: number } | null {
  const cursor = document.caretPositionFromPoint?.(x, y);
  if (cursor) return { nodo: cursor.offsetNode, en: cursor.offset };
  // Lo mismo en los Safari que aún no tienen el de la norma.
  const rango = (
    document as { caretRangeFromPoint?: (x: number, y: number) => Range | null }
  ).caretRangeFromPoint?.(x, y);
  return rango ? { nodo: rango.startContainer, en: rango.startOffset } : null;
}
