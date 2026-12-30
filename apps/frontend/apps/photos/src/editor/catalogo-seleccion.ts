/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se selecciona: las formas de cada herramienta, lo que se puede coger de una vez y cómo se
 * enseña. Las nativas leen lo mismo de `catalogo.json`.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import { CANALES_DE_MASCARA, mandosDe, type Mando } from './catalogo.js';
import type { Mascara } from './receta.js';
import type { ModoDeSeleccion } from './seleccion.js';

export const ROTULO_MODO: Record<ModoDeSeleccion, Clave> = {
  nueva: 'editor.selNew',
  sumar: 'editor.blendAdd',
  restar: 'editor.blendSubtract',
  cortar: 'editor.maskIntersect',
};

export const MARCOS = {
  rectangulo: 'editor.rectangle',
  elipse: 'editor.ellipse',
  fila: 'editor.selRow',
  columna: 'editor.selColumn',
} as const satisfies Record<string, Clave>;
export type FormaDeMarco = keyof typeof MARCOS;

export const LAZOS = {
  libre: 'editor.lassoFree',
  poligonal: 'editor.lassoPolygon',
  magnetico: 'editor.lassoMagnetic',
} as const satisfies Record<string, Clave>;
export type Lazo = keyof typeof LAZOS;

/** Lo que hace el pincel de seleccionar. */
export const BROCHAS = {
  seleccionar: 'editor.tabSelection',
  afinar: 'editor.refineEdge',
  difuminar: 'editor.softenEdge',
} as const satisfies Record<string, Clave>;
export type Brocha = keyof typeof BROCHAS;

/** Cómo se enseña. Con todas menos la primera se ve también lo que está cogido a medias. */
export const VISTAS_DE_SELECCION = {
  hormigas: 'editor.selViewLine',
  rojo: 'editor.selViewRed',
  negro: 'editor.selViewBlack',
  blanco: 'editor.selViewWhite',
  byn: 'editor.filter_byn',
  transparente: 'editor.selViewTransparent',
  ninguna: 'editor.selViewNone',
} as const satisfies Record<string, Clave>;
export type VistaDeSeleccion = keyof typeof VISTAS_DE_SELECCION;

const deTono = (r: number, g: number, b: number): Mascara => ({
  tipo: 'muestra',
  params: { r, g, b, modelo: 1, tolerancia: 0.17, suavidad: 0.1 },
});
const deLuz = (min: number, max: number): Mascara => ({
  tipo: 'luces',
  params: { min, max, suavidad: 0.2 },
});

/** Lo que se coge de toda la foto de una vez, por grupos. */
export const DE_UNA_VEZ: readonly {
  rotulo: Clave;
  opciones: readonly { rotulo: Clave; mascara: Mascara }[];
}[] = [
  {
    rotulo: 'editor.groupColor',
    opciones: [
      { rotulo: 'editor.reds', mascara: deTono(1, 0, 0) },
      { rotulo: 'editor.yellows', mascara: deTono(1, 1, 0) },
      { rotulo: 'editor.greens', mascara: deTono(0, 1, 0) },
      { rotulo: 'editor.cyans', mascara: deTono(0, 1, 1) },
      { rotulo: 'editor.blues', mascara: deTono(0, 0, 1) },
      { rotulo: 'editor.magentas', mascara: deTono(1, 0, 1) },
    ],
  },
  {
    rotulo: 'editor.groupLight',
    opciones: [
      { rotulo: 'editor.highlights', mascara: deLuz(0.7, 1) },
      { rotulo: 'editor.midtones', mascara: deLuz(0.35, 0.65) },
      { rotulo: 'editor.shadows', mascara: deLuz(0, 0.3) },
    ],
  },
  {
    rotulo: 'editor.channel',
    opciones: CANALES_DE_MASCARA.map((rotulo, canal) => ({
      rotulo,
      mascara: { tipo: 'canal', params: { canal } },
    })),
  },
];

const DE_SITIO = ['x', 'y', 'ancho', 'angulo', 'estirar', 'inclinar'];
/** Los de llevarla a otro sitio, que son los de poner una foto encima. */
export const MANDOS_DE_SITIO: readonly Mando[] = mandosDe('imagen').filter(
  (m) => m.que === 'deslizador' && DE_SITIO.includes(m.p),
);
