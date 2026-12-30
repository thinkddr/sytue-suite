/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las selecciones y lo que llegó con ellas a las máscaras: lo mismo que
 * `apps/nucleo/photos/model/selecciones.go`, donde se cuenta qué son. Pintarlas, las pinta el
 * núcleo de Go.
 */
import { letrero, limites, primero, validaParams, type Limites } from './compuestas.js';
import { DE_IMAGEN, RANGOS_DE_OTRAS } from './otras.js';
import type { Mascara, Paso } from './receta.js';

/** Una selección guardada: no cambia ni un píxel de la foto. */
export interface Seleccion {
  nombre: string;
  mascara: Mascara;
}

export const RANGOS_DE_SELECCION = limites({
  /** Lo que se parece a un color; modelo: 0 RGB, 1 tono, 2 Lab, 3 luz, 4 tintas. */
  muestra: {
    r: [0, 1],
    g: [0, 1],
    b: [0, 1],
    modelo: [0, 4],
    tolerancia: [0, 1],
    suavidad: [0, 1],
  },
  /** Lo que ocupa una capa; con luz, tanto como brille. */
  silueta: { luz: [0, 1] },
});

const { angulo, estirar, inclinar } = DE_IMAGEN;
const DE_SITIO = { angulo, estirar, inclinar } as Limites;

export const MAX_SELECCIONES = 32;
/** Cuántas máscaras caben una dentro de otra. */
export const MAX_HONDO_MASCARA = 5;

/** Cuántas hay una dentro de otra, contando esta. */
export const honduraDe = (k: Mascara): number =>
  1 +
  Math.max(
    0,
    ...(k.partes ?? []).map(honduraDe),
    ...(k.pasos ?? []).map(function dentro(p: Paso): number {
      return Math.max(p.mascara ? honduraDe(p.mascara) : 0, ...(p.pasos ?? []).map(dentro));
    }),
  );

/** El sitio de una máscara y la capa de una silueta. */
export const validaSuSitio = (
  k: Mascara,
  esContenido: (p: Paso) => boolean,
  validaPaso: (p: Paso) => string | null,
): string | null => {
  const mal =
    k.sitio && validaParams('el sitio de una máscara', k.sitio, RANGOS_DE_OTRAS.imagen, DE_SITIO);
  if (mal) return mal;
  if (k.tipo !== 'silueta') return k.pasos ? 'solo la silueta lleva una capa' : null;
  return k.pasos?.length === 1 && esContenido(k.pasos[0]!)
    ? validaPaso(k.pasos[0]!)
    : 'una silueta es la de una capa que pone algo';
};

export const validaSelecciones = (
  selecciones: readonly Seleccion[] = [],
  valida: (k: Mascara) => string | null,
): string | null =>
  selecciones.length > MAX_SELECCIONES
    ? `${selecciones.length} selecciones guardadas`
    : primero(selecciones, (s) =>
        s.nombre
          ? (letrero('una selección', s.nombre) ?? valida(s.mascara))
          : 'una selección guardada necesita nombre',
      );
