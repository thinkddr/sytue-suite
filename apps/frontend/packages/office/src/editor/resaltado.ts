/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Resaltar texto sin tocar el HTML, que es el modelo: el panel «Buscar», los comentarios y
 * el lienzo de diapositivas.
 */

/**
 * Pinta `ranges` bajo el nombre dado con la CSS Custom Highlight API; con la
 * lista vacía elimina ese resaltado. Devuelve `false` si la API no existe
 * (navegador antiguo o SSR) para que quien llama degrade con elegancia.
 */
export function setEditorHighlight(name: string, ranges: readonly Range[]): boolean {
  if (typeof CSS === 'undefined' || !('highlights' in CSS)) return false;
  if (ranges.length === 0) CSS.highlights.delete(name);
  else CSS.highlights.set(name, new Highlight(...ranges));
  return true;
}
