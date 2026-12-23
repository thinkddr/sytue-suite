/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo le gusta a cada persona el reproductor en este dispositivo: velocidad, volumen y
 * calidad, de un vídeo al siguiente. La pareja nativa es
 * `apps/fyne/apps/cast/gustos.go`, con el mismo formato y los mismos casos
 * (`testdata/gustos.json`).
 */
import { almacenPorDefecto, guardarEn, leerDe } from './almacen.js';
import { VELOCIDADES } from './velocidad.js';

export interface Gustos {
  velocidad: number;
  /** De 0 a 1. */
  volumen: number;
  silencio: boolean;
  /** La altura elegida (720…); 0, «Automática». */
  calidad: number;
}

export const DE_FABRICA: Gustos = { velocidad: 1, volumen: 1, silencio: false, calidad: 0 };

/** Lo guardado, campo a campo: lo que no vale cae al de fábrica sin perder lo demás. */
export function validar(crudo: unknown): Gustos {
  const g = (crudo && typeof crudo === 'object' ? crudo : {}) as Record<string, unknown>;
  const { velocidad: v, volumen: vol, calidad: q } = g;
  return {
    velocidad: typeof v === 'number' && VELOCIDADES.includes(v) ? v : DE_FABRICA.velocidad,
    volumen: typeof vol === 'number' && vol >= 0 && vol <= 1 ? vol : DE_FABRICA.volumen,
    silencio: g.silencio === true,
    calidad: typeof q === 'number' && Number.isInteger(q) && q > 0 && q <= 4320 ? q : 0,
  };
}

export const leerGustos = (
  persona: string | null | undefined,
  almacen = almacenPorDefecto(),
): Gustos => validar(leerDe('gustos', persona, almacen));

export function anotarGusto(
  persona: string | null | undefined,
  cambio: Partial<Gustos>,
  almacen = almacenPorDefecto(),
): void {
  guardarEn('gustos', persona, { ...leerGustos(persona, almacen), ...cambio }, almacen);
}

/**
 * La calidad que toca de las que tiene ESTE vídeo: la elegida o, si no la tiene, la más
 * alta por debajo; si todas pasan de ella, la más baja. 0, «Automática».
 */
export function calidadPara(gusto: number, alturas: readonly number[]): number {
  if (!gusto || !alturas.length) return 0;
  const caben = alturas.filter((a) => a <= gusto);
  return caben.length ? Math.max(...caben) : Math.min(...alturas);
}
