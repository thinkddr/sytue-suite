/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos con los que se hace un pincel. Mueven lo de `Punta`, y la app nativa pone los mismos con
 * la copia que lleva en su `catalogo.json`.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import type { ConPincel } from './biblioteca.js';
import type { Mando } from './catalogo.js';
import type { Cambia, Manda } from './pintura.js';

const deslizador = (
  p: string,
  rotulo: Clave,
  limites: readonly [number, number] = [0, 1],
  formato: 'porciento' | 'grados' = 'porciento',
): Mando => ({ que: 'deslizador', p, rotulo, formato, limites });
const si = (p: string, rotulo: Clave): Mando => ({ que: 'interruptor', p, rotulo });

export const MANDOS_DE_PUNTA = {
  /** Solo de las que van dentro de otra. */
  dentro: [
    deslizador('escala', 'editor.scale', [0.05, 3]),
    deslizador('dureza', 'editor.hardness'),
    si('mismopaso', 'editor.tipSameStep'),
    si('detras', 'editor.tipBehind'),
  ],
  general: [
    deslizador('separa', 'editor.tipSpacing', [0, 3]),
    deslizador('acumula', 'editor.tipBuildUp'),
    deslizador('flujo', 'editor.flow'),
    deslizador('redondez', 'editor.tipRoundness', [0.01, 1]),
    deslizador('angulo', 'editor.angle', [-180, 180], 'grados'),
    si('cuadrada', 'editor.tipSquare'),
    si('mojado', 'editor.wetEdges'),
  ],
  formas: [si('interpola', 'editor.tipSmooth')],
  papel: [
    {
      que: 'lista',
      p: 'texmodo',
      rotulo: 'editor.mode',
      opciones: ['editor.tipPaperEach', 'editor.tipPaperAll'],
      desde: 1,
    },
    deslizador('texescala', 'editor.scale', [0.05, 4]),
    si('texinvertida', 'editor.invert'),
  ],
} as const satisfies Record<string, readonly Mando[]>;

/** Lo que puede cambiar a lo largo de un trazo; la forma va con las formas. */
export const DINAMICA: readonly { que: Cambia; rotulo: Clave }[] = [
  { que: 'tamanyo', rotulo: 'editor.size' },
  { que: 'dureza', rotulo: 'editor.hardness' },
  { que: 'acumula', rotulo: 'editor.tipBuildUp' },
  { que: 'flujo', rotulo: 'editor.flow' },
  { que: 'redondez', rotulo: 'editor.tipRoundness' },
  { que: 'angulo', rotulo: 'editor.angle' },
  { que: 'x', rotulo: 'editor.tipScatterX' },
  { que: 'y', rotulo: 'editor.tipScatterY' },
  { que: 'tono', rotulo: 'editor.hue' },
  { que: 'saturacion', rotulo: 'editor.saturation' },
  { que: 'luz', rotulo: 'editor.luminance' },
];
export const CUAL_FORMA = { que: 'dibujo', rotulo: 'editor.tipWhichShape' } as const;

export const ROTULO_MANDA: Readonly<Record<Manda, Clave>> = {
  azar: 'editor.byChance',
  presion: 'editor.byPressure',
  velocidad: 'editor.bySpeed',
  lentitud: 'editor.bySlowness',
  inclinacion: 'editor.byTilt',
  angulo: 'editor.byTiltAngle',
  rotacion: 'editor.byRotation',
  rueda: 'editor.byWheel',
  direccion: 'editor.byDirection',
  ciclo: 'editor.byTurns',
  distancia: 'editor.byDistance',
};

/** Las formas y los papeles que hay hechos: `apps/nucleo/photos/puntas/series.go`. */
export const FORMAS: Readonly<Record<string, Clave>> = {
  lapiz: 'editor.tipPencil',
  tiza: 'editor.tipChalk',
  carbon: 'editor.tipCharcoal',
  cerdas: 'editor.tipBristles',
  brocha: 'editor.tipFlat',
  esponja: 'editor.tipSponge',
  mancha: 'editor.tipWash',
  rociado: 'editor.tipSpray',
  salpicadura: 'editor.tipSplatter',
  nube: 'editor.tipSmoke',
  hoja: 'editor.tipLeaves',
  hojarasca: 'editor.tipFoliage',
  hierba: 'editor.tipGrass',
  copo: 'editor.tipSnow',
  estrella: 'editor.tipStars',
  burbuja: 'editor.tipBubbles',
  grieta: 'editor.tipCracks',
};
export const PAPELES: Readonly<Record<string, Clave>> = {
  papel: 'editor.tipPaper',
  lienzo: 'editor.tipCanvas',
  grano: 'editor.grain',
  fibras: 'editor.tipFibers',
};

export const ROTULO_CON: Readonly<Record<ConPincel, Clave>> = {
  pintar: 'editor.paint',
  borrar: 'editor.erase',
  pincel: 'editor.toolBrush',
};

/** La del borde mojado mientras no se diga otra: `bordeMojado`, en `render/puntas.go`. */
export const BORDE_MOJADO: readonly number[] = [0, 0, 0.2, 0.75, 0.4, 0.85, 0.7, 0.55, 1, 0.45];
