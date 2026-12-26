/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Qué se le puede cambiar a un comentario ya puesto, según lo que es, y cómo se le pide al motor
 * (`pdfannotaspecto.go`). Fyne: `propiedadesdecomentario.go`.
 */
import { rgbAColor, type AnotacionLeida } from './api';
import type { Herramienta } from './Barra';
import type { CambioDeComentario } from './comentarios';
import { GROSOR, guionesDe, SE_RELLENAN, type Estilo, type Trazo } from './trazoDeHerramienta';

type Uno = AnotacionLeida;

export const esTexto = (a: Uno): boolean => a.tipo === 'FreeText';
export const seRiza = (a: Uno): boolean => ['Square', 'Circle', 'Polygon'].includes(a.tipo);
export const llevaPuntas = (a: Uno): boolean => ['Line', 'PolyLine'].includes(a.tipo);
export const seRellena = (a: Uno): boolean => esTexto(a) || seRiza(a) || llevaPuntas(a);
/** Lleva una línea a la que cambiarle el grosor; la de un texto y la de una forma pueden no estar. */
export const llevaLinea = (a: Uno): boolean => seRellena(a) || a.tipo === 'Ink';
/** Un sello trae sus colores. */
export const llevaColor = (a: Uno): boolean => a.tipo !== 'Stamp';

/** El menor grosor que admite: ninguno, si queda algo que ver. */
export const grosorMinimo = (a: Uno): number => (esTexto(a) || (seRiza(a) && a.relleno) ? 0 : 0.1);

export const conGrosor = (a: Uno, v: number): CambioDeComentario =>
  esTexto(a) || seRiza(a) ? { borde: v } : { grosor: v };

export function estiloDe(a: Uno): Estilo {
  if (a.nube) return 'nube';
  const trazo = a.guiones?.[0];
  if (trazo === undefined) return 'seguida';
  return trazo > 1.5 * (a.grosor || 1) ? 'guiones' : 'puntos';
}

export const conEstilo = (a: Uno, estilo: Estilo): CambioDeComentario => ({
  guiones: guionesDe(estilo, a.grosor || 1),
  ...(seRiza(a) && { nube: estilo === 'nube' ? 1 : 0 }),
});

const LA_SUYA: Record<string, Herramienta> = {
  Highlight: 'resaltar',
  Underline: 'subrayar',
  Squiggly: 'ondular',
  StrikeOut: 'tachar',
  Caret: 'insertar',
  Text: 'nota',
  Ink: 'lapiz',
  Square: 'rectangulo',
  Circle: 'elipse',
  Polygon: 'poligono',
  PolyLine: 'polilinea',
  FreeText: 'texto',
};

/** Con la que se dibuja otro igual; un sello o un fichero no se dibujan. */
export function herramientaDe(a: Uno): Herramienta | undefined {
  if (a.tipo === 'Line') return a.puntas ? 'flecha' : 'linea';
  return a.tipo === 'Polygon' && a.nube ? 'nube' : LA_SUYA[a.tipo];
}

/** Lo suyo, para dibujar otros con ello. */
export function comoTrazo(a: Uno, h: Herramienta): Partial<Trazo> {
  const grosor = a.grosor ?? 0;
  return {
    color: rgbAColor(a.color),
    opacidad: Math.max(1, Math.round((a.opacidad ?? 1) * 100)),
    ...(SE_RELLENAN.includes(h) && { relleno: a.relleno ? rgbAColor(a.relleno) : '' }),
    ...(llevaLinea(a) && { estilo: h === 'nube' ? 'seguida' : estiloDe(a) }),
    ...(esTexto(a) && { borde: grosor, tamano: a.tamano, alineacion: a.alineacion ?? 0 }),
    ...(seRiza(a) && grosor === 0 && { borde: 0 }),
    ...(llevaLinea(a) &&
      !esTexto(a) &&
      grosor > 0 && {
        grosor: Math.min(GROSOR.maximo, Math.max(GROSOR.minimo, Math.round(grosor))),
      }),
    ...(a.puntas && { puntas: a.puntas }),
  };
}
