/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la pantalla le dice al SVG de una página. El motor lo escribe para verse como en
 * PDFium; una página con algo que SVG no sabe pintar igual —una máscara suave, un mosaico, una
 * malla— viene ya pintada, como imagen, con su texto encima.
 */

/** Los píxeles por punto con que viene pintada una página; 0 si es un dibujo. */
export const densidadDe = (svg: string): number =>
  Number(/<image data-mapa="([\d.]+)"/.exec(svg)?.[1] ?? 0);

/** El motor pinta a dos píxeles por punto por cada unidad de escala, y a más de cuatro no
 * cabría una hoja. */
const POR_ESCALA = 2;
const ESCALA_MAXIMA = 4;

/** La escala que da esos píxeles por punto. */
const escalaPara = (densidad: number): number =>
  Math.min(ESCALA_MAXIMA, Math.max(1, Math.ceil(densidad) / POR_ESCALA));

/**
 * A qué escala hay que volver a pedir una página para verla nítida a ese zoom; 0 si ya lo
 * está, o si es un dibujo.
 */
export function escalaQueFalta(svg: string, zoom: number, pixeles: number): number {
  const hay = densidadDe(svg);
  if (hay === 0) return 0;
  const escala = escalaPara(zoom * pixeles);
  return escala * POR_ESCALA > hay ? escala : 0;
}

/** A qué escala se pidió lo que hay dibujado. */
export const escalaDeLoDibujado = (svg = ''): number => Math.max(1, densidadDe(svg) / POR_ESCALA);

/** Lo que mide un píxel de la pantalla en puntos de la página: ninguna línea baja de él. */
export const pixelEnPuntos = (zoom: number, pixeles: number): Record<string, string> => ({
  '--sypdf-px': `${1 / (zoom * pixeles)}px`,
});

/** En papel, un punto de una impresora de 300 por pulgada. */
export const PIXEL_EN_PAPEL = { '--sypdf-px': '0.24px' };

/** A cuánto se vuelve a pedir para el papel una página pintada, y cuántas como mucho. */
export const ESCALA_EN_PAPEL = 2;
export const TOPE_PINTADAS_EN_PAPEL = 20;

/** A cuánto se piden tantas páginas para imprimirlas como imagen: a más páginas, menos detalle,
 * que el navegador las tiene todas a la vez. */
export const escalaDeImagen = (paginas: number): number =>
  Math.min(ESCALA_EN_PAPEL, Math.max(1, (ESCALA_EN_PAPEL * TOPE_PINTADAS_EN_PAPEL) / paginas));

/** Las tipografías que lleva un SVG del motor: una por página. */
export const letrasDe = (svg: string): string[] =>
  [...svg.matchAll(/@font-face\{font-family:"([^"]+)"/g)].map((m) => m[1]!);
