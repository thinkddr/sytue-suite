/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que ofrecen la pluma, los nodos y las operaciones entre formas. Sale en `catalogo.json`, así que la app
 * nativa enseña lo mismo y pide las mismas órdenes.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import type { Junta, OrdenDeNudos } from './nucleo.js';
import { NUDO } from './nudos.js';
import { JUNTA } from './trazado.js';

export const MODOS_DE_PLUMA = [
  { id: 'pluma', rotulo: 'editor.pen' },
  { id: 'listo', rotulo: 'editor.penSmart' },
  { id: 'poligono', rotulo: 'editor.polygon' },
  { id: 'linea', rotulo: 'editor.line' },
] as const satisfies readonly { id: string; rotulo: Clave }[];
export type ModoDePluma = (typeof MODOS_DE_PLUMA)[number]['id'];

export const CLASES_DE_NUDO: readonly { clase: number; rotulo: Clave }[] = [
  { clase: NUDO.pico, rotulo: 'editor.nodeSharp' },
  { clase: NUDO.suave, rotulo: 'editor.nodeSmooth' },
  { clase: NUDO.listo, rotulo: 'editor.nodeSmart' },
];

/** Lo que se le hace a una curva, y cuántos nodos hay que tener elegidos. */
export const ACCIONES_DE_NUDOS: readonly {
  rotulo: Clave;
  hacenfalta: number;
  orden: OrdenDeNudos;
}[] = [
  { rotulo: 'editor.nodeSplit', hacenfalta: 1, orden: { que: 'partir' } },
  { rotulo: 'editor.nodeBreak', hacenfalta: 1, orden: { que: 'romper' } },
  { rotulo: 'editor.curveClose', hacenfalta: 0, orden: { que: 'cerrar' } },
  { rotulo: 'editor.curveSmooth', hacenfalta: 0, orden: { que: 'alisar' } },
  { rotulo: 'editor.curveJoin', hacenfalta: 0, orden: { que: 'unir' } },
  { rotulo: 'editor.curveReverse', hacenfalta: 0, orden: { que: 'revertir' } },
  { rotulo: 'editor.nodeDelete', hacenfalta: 1, orden: { que: 'quitar' } },
  { rotulo: 'editor.nodeDeleteKeep', hacenfalta: 1, orden: { que: 'quitar', ajusta: true } },
  { rotulo: 'editor.segmentStraight', hacenfalta: 2, orden: { que: 'recta', nudo: -1 } },
  { rotulo: 'editor.segmentDelete', hacenfalta: 2, orden: { que: 'soltar', nudo: -1 } },
];

/** Por ejes: los tres sitios a los que se llevan, de menos a más. */
export const SITIOS_DE_ALINEAR: readonly {
  rotulo: Clave;
  lados: readonly Clave[];
}[] = [
  {
    rotulo: 'editor.horizontal',
    lados: ['editor.anchorW', 'editor.fxCenter', 'editor.anchorE'],
  },
  { rotulo: 'editor.vertical', lados: ['editor.anchorN', 'editor.fxCenter', 'editor.anchorS'] },
];

export const IMANES_DE_NUDOS = [
  { id: 'nudos', rotulo: 'editor.snapNodes' },
  { id: 'trazo', rotulo: 'editor.snapCurves' },
  { id: 'todos', rotulo: 'editor.snapAllNodes' },
  { id: 'asas', rotulo: 'editor.snapHandles' },
  { id: 'obra', rotulo: 'editor.snapConstruction' },
] as const satisfies readonly { id: string; rotulo: Clave }[];

/** Las cuatro, en el orden de los valores que tiene en una compuesta. */
export const JUNTAS: readonly { rotulo: Clave; que: Junta['que']; op: number }[] = [
  { rotulo: 'editor.geoAdd', que: 'sumar', op: JUNTA.suma },
  { rotulo: 'editor.geoSubtract', que: 'restar', op: JUNTA.resta },
  { rotulo: 'editor.geoIntersect', que: 'cruzar', op: JUNTA.cruza },
  { rotulo: 'editor.geoExclude', que: 'excluir', op: JUNTA.excluye },
];
