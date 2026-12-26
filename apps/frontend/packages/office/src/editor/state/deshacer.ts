/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Deshacer y rehacer de una hoja o de una presentación entera, con otras personas dentro.
 *
 * Cada paso guarda cómo estaba y cómo quedó. Si nadie más ha tocado nada, deshacer vuelve a
 * lo de antes; si entretanto han llegado cambios de otra persona, se quita SOLO lo de este
 * paso y lo suyo se queda (la misma fusión a tres bandas con que se guarda, ./fusion.ts).
 * Si las dos han tocado lo mismo, no se pisa lo ajeno.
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
import { fusionar3, igual } from './fusion';

export interface Paso<M> {
  antes: M;
  despues: M;
  /** Los cambios seguidos de un mismo grupo —teclear unas notas— son un solo paso. */
  grupo?: string;
  /** Cuándo fue el último cambio del paso (ms). */
  hora: number;
}
export type HistorialDePasos<M> = Historial<Paso<M>>;

/** Lo que puede tardar el siguiente cambio de un grupo sin abrir otro paso. */
export const AGRUPA_MS = 1000;

export const historialVacio = <M>(): HistorialDePasos<M> => nuevoHistorial<Paso<M>>();
export const puedeMover = <M>(h: HistorialDePasos<M>, adelante: boolean): boolean =>
  adelante ? sePuedeRehacer(h) : sePuedeDeshacer(h);

export function anotarPaso<M>(h: HistorialDePasos<M>, paso: Paso<M>): HistorialDePasos<M> {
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
export function moverPaso<M>(
  h: HistorialDePasos<M>,
  actual: M,
  adelante: boolean,
): { historial: HistorialDePasos<M>; modelo: M } | null {
  let historial = h;
  for (;;) {
    const p = (adelante ? historial.futuro : historial.pasado).at(-1);
    const r = p && (adelante ? rehacer : deshacer)(historial, p);
    if (!p || !r) return historial === h ? null : { historial, modelo: actual };
    historial = r.historial;
    const [de, a] = adelante ? [p.antes, p.despues] : [p.despues, p.antes];
    const modelo = actual === de ? a : (fusionar3(de, actual, a) as M);
    if (!igual(modelo, actual)) return { historial, modelo };
  }
}
