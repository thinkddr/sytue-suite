/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Deshacer y rehacer de la presentación entera (`state/deshacer.ts`, el mismo de las hojas).
 *
 * Funciones puras, con los mismos casos en Fyne (test/vectores/diapos-funciones.json).
 */
import { historialVacio as vacio, type HistorialDePasos, type Paso } from '../state/deshacer';
import { igual } from '../state/fusion';
import type { SlidesModel } from '../types';

export { AGRUPA_MS, anotarPaso, moverPaso, puedeMover } from '../state/deshacer';
export type PasoDiapos = Paso<SlidesModel>;
export type HistorialDiapos = HistorialDePasos<SlidesModel>;
export const historialVacio = (): HistorialDiapos => vacio<SlidesModel>();

/** La diapositiva que hay que enseñar para que se vea lo que ha cambiado: la primera
 *  distinta; si solo han cambiado el patrón o el tema, la que ya se veía. */
export function diapositivaDelCambio(
  antes: SlidesModel,
  despues: SlidesModel,
  activa: number,
): number {
  const tope = despues.slides.length - 1;
  const antesDe = new Map(antes.slides.map((s) => [s.id, s]));
  const i = despues.slides.findIndex((s) => !igual(s, antesDe.get(s.id)));
  if (i >= 0) return i;
  // Solo faltan o se han movido: la que se veía, si sigue; si no, la de su sitio.
  const j = despues.slides.findIndex((s) => s.id === antes.slides[activa]?.id);
  return Math.max(0, j >= 0 ? j : Math.min(activa, tope));
}
