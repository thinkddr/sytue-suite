/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Editar a mano las etiquetas de una foto. El servicio guarda la descripción y las
 * etiquetas JUNTAS y sustituye el conjunto: mandar lo que había en pantalla borraría lo
 * que otra sesión (o Sytue AI) escribió mientras tanto. Por eso se releen justo antes de
 * guardar y aquí solo se aplica lo que se ha tocado. Fyne hace lo mismo
 * (`apps/fyne/apps/photos/etiquetas.go`), con los mismos casos en `testdata/galeria.json`.
 */

/** Los topes del servicio (`services/syphotos/internal/domain`). */
export const MAX_ETIQUETAS = 12;
export const MAX_BYTES_ETIQUETA = 60;

/** Una etiqueta escrita a mano: sin almohadilla ni espacios de más, y dentro del tope. */
export function etiquetaEscrita(texto: string): string {
  let e = texto.trim().replace(/^#+/, '').replaceAll(/\s+/g, ' ').trim();
  const bytes = new TextEncoder();
  while (bytes.encode(e).length > MAX_BYTES_ETIQUETA)
    e = Array.from(e).slice(0, -1).join('').trimEnd();
  return e;
}

const igual = (a: string, b: string) => a.toLowerCase() === b.toLowerCase();

/** Lo que se ha hecho en la ficha: una etiqueta que entra o una que sale. */
export interface CambioDeEtiqueta {
  anyadir?: string;
  quitar?: string;
}

/**
 * Las etiquetas de ahora con el cambio aplicado, o `null` si no cabe ni una más. Añadir
 * la que ya está (con otras mayúsculas) o quitar la que ya no está no cambia nada.
 */
export function conEtiqueta(actuales: readonly string[], c: CambioDeEtiqueta): string[] | null {
  const quedan = actuales.filter((e) => c.quitar === undefined || !igual(e, c.quitar));
  const nueva = etiquetaEscrita(c.anyadir ?? '');
  if (!nueva || quedan.some((e) => igual(e, nueva))) return quedan;
  return quedan.length >= MAX_ETIQUETAS ? null : [...quedan, nueva];
}

/**
 * Las etiquetas que propone Sytue AI, sumadas a las que ya hay: volver a describir una foto
 * no puede llevarse las que alguien escribió a mano.
 */
export const conPropuestas = (actuales: readonly string[], nuevas: readonly string[]): string[] =>
  nuevas.reduce<string[]>((l, anyadir) => conEtiqueta(l, { anyadir }) ?? l, [...actuales]);

/** Si dos conjuntos de etiquetas dicen lo mismo, en el orden que sea. */
export const mismasEtiquetas = (a: readonly string[], b: readonly string[]): boolean =>
  a.length === b.length && a.every((x) => b.some((y) => igual(x, y)));

/** Varias escritas de una vez, separadas por comas: limpias y sin repetir. */
export function etiquetasEscritas(texto: string): string[] {
  const todas: string[] = [];
  for (const e of texto.split(',').map(etiquetaEscrita)) {
    if (e && !todas.some((x) => igual(x, e))) todas.push(e);
  }
  return todas;
}

/**
 * Las de una foto con las nuevas detrás, y cuáles entran de verdad (deshacer quita solo
 * esas); `null` si no caben todas: a medias, la foto se quedaría con unas sí y otras no.
 */
export function sumarEtiquetas(
  actuales: readonly string[],
  nuevas: readonly string[],
): { todas: string[]; puestas: string[] } | null {
  const puestas = nuevas.filter((n) => !actuales.some((a) => igual(a, n)));
  if (puestas.length > 0 && actuales.length + puestas.length > MAX_ETIQUETAS) return null;
  return { todas: [...actuales, ...puestas], puestas };
}
