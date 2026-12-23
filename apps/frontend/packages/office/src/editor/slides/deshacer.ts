/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Deshacer y rehacer de la presentación entera.
 *
 * Cada paso guarda cómo estaba y cómo quedó. Si nadie más ha tocado nada, deshacer vuelve a
 * lo de antes; si entretanto han llegado cambios de otra persona, se quita SOLO lo de este
 * paso y lo suyo se queda (la misma fusión a tres bandas con que se guarda, state/fusion.ts).
 * Si las dos han tocado lo mismo, no se pisa lo ajeno.
 *
 * Funciones puras, con los mismos casos en Fyne (test/vectores/diapos-funciones.json).
 */
import {
  anotar,
  deshacer,
  nuevoHistorial,
  rehacer,
  sePuedeDeshacer,
  sePuedeRehacer,
  type Historial,
} from '@sytue/ui';
import { fusionar3, igual } from '../state/fusion';
import type { SlidesModel } from '../types';

export interface PasoDiapos {
  antes: SlidesModel;
  despues: SlidesModel;
  /** Los cambios seguidos de un mismo grupo —teclear unas notas— son un solo paso. */
  grupo?: string;
  /** Cuándo fue el último cambio del paso (ms). */
  hora: number;
}
export type HistorialDiapos = Historial<PasoDiapos>;

/** Lo que puede tardar el siguiente cambio de un grupo sin abrir otro paso. */
export const AGRUPA_MS = 1000;

export const historialVacio = (): HistorialDiapos => nuevoHistorial<PasoDiapos>();
export const puedeMover = (h: HistorialDiapos, adelante: boolean): boolean =>
  adelante ? sePuedeRehacer(h) : sePuedeDeshacer(h);

export function anotarPaso(h: HistorialDiapos, paso: PasoDiapos): HistorialDiapos {
  const ultimo = h.pasado[h.pasado.length - 1];
  if (
    ultimo &&
    paso.grupo !== undefined &&
    ultimo.grupo === paso.grupo &&
    ultimo.despues === paso.antes &&
    paso.hora - ultimo.hora < AGRUPA_MS &&
    !sePuedeRehacer(h)
  )
    return {
      pasado: [...h.pasado.slice(0, -1), { ...ultimo, despues: paso.despues, hora: paso.hora }],
      futuro: [],
    };
  return anotar(h, paso);
}

/**
 * Un paso atrás o adelante desde `actual`. Un paso que ya no cambia nada (lo suyo lo
 * quitó otra persona) se salta. null si no queda ninguno.
 */
export function moverPaso(
  h: HistorialDiapos,
  actual: SlidesModel,
  adelante: boolean,
): { historial: HistorialDiapos; modelo: SlidesModel } | null {
  let historial = h;
  for (;;) {
    const p = (adelante ? historial.futuro : historial.pasado).at(-1);
    const r = p && (adelante ? rehacer : deshacer)(historial, p);
    if (!p || !r) return historial === h ? null : { historial, modelo: actual };
    historial = r.historial;
    const [de, a] = adelante ? [p.antes, p.despues] : [p.despues, p.antes];
    const modelo = actual === de ? a : (fusionar3(de, actual, a) as SlidesModel);
    if (!igual(modelo, actual)) return { historial, modelo };
  }
}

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
