/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * @sytue/escena — la escena vectorial común de la suite (Docus, Diapos, Pages).
 * Modelo (`tipos`), operaciones puras (`escena`), serialización versionada
 * (`serializar`), hit-testing (`golpe`), exportación a SVG (`svg`) y la geometría
 * compartida: formas, conectores y organización (z-order, alinear, distribuir).
 */
export * from './tipos.js';
export * from './escena.js';
export * from './serializar.js';
export * from './golpe.js';
export * from './svg.js';
export {
  cylinderBodyPath,
  cylinderDims,
  cylinderSeamPath,
  polygonAttr,
  polygonPoints,
} from './formas.js';
export type { CylinderDims, ShapePoint } from './formas.js';
export * from './catalogo.js';
export {
  conAjustes,
  contornoDe,
  esFormaAjustada,
  esFormaLibre,
  iconoDeForma,
  MAX_FORMA_LIBRE,
  moverTirador,
  sinAjustes,
  soloLineas,
  tiradoresDe,
  trazadoDeForma,
} from './trazadoForma.js';
export type { FormaLibre, Tirador, TrazadoForma } from './trazadoForma.js';
export {
  colorMedio,
  defsDegradado,
  idDegradado,
  leerDegradado,
  MAX_PARADAS,
  pinturaDe,
  sanearDegradado,
  textoDegradado,
  orientarDegradado,
  conExtremo,
} from './degradado.js';
export type { Degradado, Parada } from './degradado.js';
export * from './correccion.js';
export * from './efectos.js';
export { COMBINACIONES, combinar, conPuntos, formaDeTrazado } from './combinar.js';
export type { Combinacion } from './combinar.js';
export * from './conector.js';
export * from './organizar.js';
export * from './trazo.js';
export * from './diagramas.js';
export { aPdf, anchoTexto, caminoPdf } from './pdf.js';
export {
  IDENTIDAD,
  aplicar,
  componer,
  girar,
  girarEn,
  invertir,
  matrizSvg,
  trasladar,
} from './matriz.js';
export type { Matriz } from './matriz.js';
