/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Comprimir «a medida»: qué hay en el documento que se pueda reducir o quitar
 * (`pdfoptimizable.go`) y qué se pide que se haga (`pdfoptimizar.go`). Fyne: `optimizar.go`.
 */

export type ClaseDeImagen = 'color' | 'gris' | 'lineas';

/** Lo que se puede quitar, en el orden en que lo dice el motor. */
export const DESCARTES = [
  'miniaturas',
  'destinos',
  'comentarios',
  'formulario',
  'acciones',
  'enlaces',
  'marcadores',
  'adjuntos',
  'multimedia',
  'capas',
  'etiquetas',
] as const;
export type Descarte = (typeof DESCARTES)[number];

export interface ImagenesDeUnaClase {
  cuantas: number;
  bytes: number;
  /** La mayor resolución a la que se ve alguna. Sin ella, no se sabe. */
  ppp?: number;
}

export interface LoOptimizable extends Record<ClaseDeImagen, ImagenesDeUnaClase> {
  bytes: number;
  fuentes: { nombre: string; bytes: number; sobran?: number; sacable?: boolean }[];
  descartes: { que: Descarte; cuantos: number }[];
}

export interface AjusteDeImagenes {
  /** A cuántos puntos por pulgada se dejan las que pasan de `desde`; sin él, no se reducen. */
  ppp?: number;
  desde?: number;
  /** La del JPEG, de 1 a 100; sin ella, no se recomprimen con pérdida. */
  calidad?: number;
}

export interface Optimizacion extends Record<ClaseDeImagen, AjusteDeImagenes> {
  solo_letras_usadas: boolean;
  sin_fuente: string[];
  quitar: Descarte[];
}

export const RESOLUCIONES: Record<ClaseDeImagen, readonly number[]> = {
  color: [72, 96, 150, 200, 300],
  gris: [72, 96, 150, 200, 300],
  lineas: [150, 200, 300, 400, 600, 1200],
};
export const CALIDADES = [95, 82, 70, 50] as const;

/** Desde cuánto se reduce si no se dice: vez y media, como el motor. */
export const desdeCuanto = (a: AjusteDeImagenes): number =>
  a.desde ?? Math.round((a.ppp ?? 0) * 1.5);

/** Lo que hacen los demás niveles (`NivelCompresion.ajustes`): «a medida» parte del que había. */
export const comoElNivel = (nivel: string): Optimizacion => {
  const foto: AjusteDeImagenes =
    nivel === 'fuerte'
      ? { ppp: 150, desde: 165, calidad: 70 }
      : nivel === 'equilibrada'
        ? { calidad: 82 }
        : {};
  return {
    color: foto,
    gris: { ...foto },
    lineas: nivel === 'fuerte' ? { ppp: 300 } : {},
    solo_letras_usadas: true,
    sin_fuente: [],
    quitar: [],
  };
};

const esObjeto = (v: unknown): v is Record<string, unknown> => typeof v === 'object' && v !== null;

/** La guardada en una acción, o la de partida si no hay ninguna. */
export const optimizacionDe = (datos: unknown, nivel: string): Optimizacion =>
  esObjeto(datos)
    ? { ...comoElNivel(''), ...(datos as Partial<Optimizacion>) }
    : comoElNivel(nivel);
