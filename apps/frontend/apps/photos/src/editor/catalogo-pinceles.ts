/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los pinceles que vienen puestos, por clases. Son datos: la app nativa lleva una copia en su
 * `catalogo.json`, y cómo se posa cada uno lo sabe el núcleo.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import type { Cambia, Dibujo, Manda, Punta, Variacion } from './pintura.js';

/** Uno de una biblioteca: una punta con lo que se pone al cogerla. */
export interface Pincel {
  radio: number;
  dureza: number;
  punta: Punta;
}
export interface PincelDeSerie extends Pincel {
  id: string;
  rotulo: Clave;
}
export interface ClaseDePinceles {
  id: string;
  rotulo: Clave;
  pinceles: readonly PincelDeSerie[];
}

const varia = (que: Cambia, con: Manda, cuanto: number, curva?: readonly number[]): Variacion =>
  curva ? { que, con, cuanto, curva } : { que, con, cuanto };
const formas = (...series: string[]): readonly Dibujo[] => series.map((serie) => ({ serie }));
const conPapel = (serie: string, texmodo: 1 | 2, texescala = 1) => ({
  textura: { serie },
  params: { texmodo, ...(texescala === 1 ? {} : { texescala }) },
});

export const PINCELES_DE_SERIE: readonly ClaseDePinceles[] = [
  {
    id: 'basicos',
    rotulo: 'editor.tipBasic',
    pinceles: [
      { id: 'redondo', rotulo: 'editor.tipRound', radio: 0.012, dureza: 0.8, punta: {} },
      { id: 'suave', rotulo: 'editor.tipSoft', radio: 0.04, dureza: 0, punta: {} },
      {
        id: 'fino',
        rotulo: 'editor.tipTapered',
        radio: 0.012,
        dureza: 0.9,
        punta: { varia: [varia('tamanyo', 'presion', 1)] },
      },
      {
        id: 'cuadrado',
        rotulo: 'editor.tipSquare',
        radio: 0.012,
        dureza: 1,
        punta: { params: { cuadrada: 1 } },
      },
      {
        id: 'aerografo',
        rotulo: 'editor.tipAirbrush',
        radio: 0.05,
        dureza: 0,
        punta: { params: { flujo: 0.12, separa: 0.06 }, varia: [varia('flujo', 'presion', 0.9)] },
      },
    ],
  },
  {
    id: 'lapices',
    rotulo: 'editor.tipPencils',
    pinceles: [
      {
        id: 'lapiz',
        rotulo: 'editor.tipPencil',
        radio: 0.003,
        dureza: 0.9,
        punta: {
          dibujos: formas('lapiz'),
          textura: { serie: 'grano' },
          params: { separa: 0.12, texmodo: 2, flujo: 0.8 },
          varia: [varia('tamanyo', 'presion', 0.4), varia('flujo', 'presion', 0.7)],
        },
      },
      {
        id: 'tiza',
        rotulo: 'editor.tipChalk',
        radio: 0.015,
        dureza: 1,
        punta: {
          dibujos: formas('tiza'),
          params: { separa: 0.12, flujo: 0.7 },
          varia: [varia('angulo', 'azar', 0.1), varia('flujo', 'presion', 0.5)],
        },
      },
      {
        id: 'carbon',
        rotulo: 'editor.tipCharcoal',
        radio: 0.02,
        dureza: 1,
        punta: {
          dibujos: formas('carbon'),
          textura: { serie: 'papel' },
          params: { separa: 0.1, flujo: 0.6, texmodo: 2 },
          varia: [varia('angulo', 'direccion', 1), varia('flujo', 'presion', 0.7)],
        },
      },
      {
        id: 'cera',
        rotulo: 'editor.tipCrayon',
        radio: 0.01,
        dureza: 0.9,
        punta: { ...conPapel('papel', 2, 0.6), varia: [varia('tamanyo', 'azar', 0.15)] },
      },
    ],
  },
  {
    id: 'tintas',
    rotulo: 'editor.tipInks',
    pinceles: [
      {
        id: 'pluma',
        rotulo: 'editor.tipPen',
        radio: 0.005,
        dureza: 1,
        punta: { varia: [varia('tamanyo', 'lentitud', 0.75)] },
      },
      {
        id: 'caligrafia',
        rotulo: 'editor.tipCalligraphy',
        radio: 0.012,
        dureza: 1,
        punta: { params: { redondez: 0.18, angulo: -45 } },
      },
      {
        id: 'rotulador',
        rotulo: 'editor.tipMarker',
        radio: 0.012,
        dureza: 1,
        punta: { params: { cuadrada: 1, redondez: 0.5, angulo: -30, acumula: 0.65 } },
      },
      {
        id: 'seca',
        rotulo: 'editor.tipDryInk',
        radio: 0.018,
        dureza: 1,
        punta: {
          dibujos: formas('cerdas'),
          params: { separa: 0.05 },
          varia: [varia('angulo', 'direccion', 1), varia('tamanyo', 'presion', 0.6)],
        },
      },
    ],
  },
  {
    id: 'acuarela',
    rotulo: 'editor.tipWatercolor',
    pinceles: [
      {
        id: 'aguada',
        rotulo: 'editor.tipWash',
        radio: 0.035,
        dureza: 0.7,
        punta: {
          textura: { serie: 'papel' },
          params: { texmodo: 2, mojado: 1, acumula: 0.7 },
          varia: [varia('tamanyo', 'presion', 0.4)],
        },
      },
      {
        id: 'borde',
        rotulo: 'editor.tipWetEdge',
        radio: 0.025,
        dureza: 0.4,
        punta: {
          mojado: [0, 0, 0.12, 0.9, 0.3, 0.5, 1, 0.25],
          varia: [varia('tamanyo', 'presion', 0.6)],
        },
      },
      {
        id: 'charco',
        rotulo: 'editor.tipPuddle',
        radio: 0.04,
        dureza: 1,
        punta: {
          dibujos: formas('mancha'),
          params: { separa: 0.35, flujo: 0.5, mojado: 1 },
          varia: [varia('angulo', 'azar', 1), varia('tamanyo', 'azar', 0.5)],
        },
      },
    ],
  },
  {
    id: 'oleo',
    rotulo: 'editor.tipOil',
    pinceles: [
      {
        id: 'cerdas',
        rotulo: 'editor.tipBristles',
        radio: 0.025,
        dureza: 1,
        punta: {
          dibujos: formas('cerdas'),
          params: { separa: 0.04, flujo: 0.8 },
          varia: [varia('angulo', 'direccion', 1), varia('luz', 'azar', 0.04)],
        },
      },
      {
        id: 'plana',
        rotulo: 'editor.tipFlat',
        radio: 0.03,
        dureza: 1,
        punta: {
          dibujos: formas('brocha'),
          params: { separa: 0.05, angulo: 90 },
          varia: [varia('angulo', 'direccion', 1), varia('flujo', 'presion', 0.4)],
        },
      },
      {
        id: 'espatula',
        rotulo: 'editor.tipKnife',
        radio: 0.025,
        dureza: 1,
        punta: {
          ...conPapel('lienzo', 2),
          params: { texmodo: 2, cuadrada: 1, redondez: 0.15, angulo: 90 },
          varia: [varia('angulo', 'direccion', 1)],
        },
      },
      {
        id: 'esponja',
        rotulo: 'editor.tipSponge',
        radio: 0.035,
        dureza: 1,
        punta: {
          dibujos: formas('esponja'),
          params: { separa: 0.35, flujo: 0.6 },
          varia: [varia('angulo', 'azar', 1)],
        },
      },
    ],
  },
  {
    id: 'aerosoles',
    rotulo: 'editor.tipSprays',
    pinceles: [
      {
        id: 'rociado',
        rotulo: 'editor.tipSpray',
        radio: 0.04,
        dureza: 1,
        punta: {
          dibujos: formas('rociado'),
          params: { separa: 0.15, flujo: 0.5 },
          varia: [varia('angulo', 'azar', 1)],
        },
      },
      {
        id: 'salpicadura',
        rotulo: 'editor.tipSplatter',
        radio: 0.05,
        dureza: 1,
        punta: {
          dibujos: formas('salpicadura'),
          params: { separa: 0.8 },
          varia: [
            varia('angulo', 'azar', 1),
            varia('tamanyo', 'azar', 0.6),
            varia('x', 'azar', 0.4),
            varia('y', 'azar', 0.4),
          ],
        },
      },
      {
        id: 'humo',
        rotulo: 'editor.tipSmoke',
        radio: 0.07,
        dureza: 1,
        punta: {
          dibujos: formas('nube'),
          params: { separa: 0.25, flujo: 0.15 },
          varia: [varia('angulo', 'azar', 1), varia('tamanyo', 'azar', 0.4)],
        },
      },
    ],
  },
  {
    id: 'naturaleza',
    rotulo: 'editor.tipNature',
    pinceles: [
      {
        id: 'hojas',
        rotulo: 'editor.tipLeaves',
        radio: 0.025,
        dureza: 1,
        punta: {
          dibujos: formas('hoja'),
          params: { separa: 0.7 },
          varia: [
            varia('angulo', 'azar', 1),
            varia('tamanyo', 'azar', 0.5),
            varia('y', 'azar', 0.6),
            varia('tono', 'azar', 0.08),
            varia('luz', 'azar', 0.15),
          ],
        },
      },
      {
        id: 'hierba',
        rotulo: 'editor.tipGrass',
        radio: 0.035,
        dureza: 1,
        punta: {
          dibujos: formas('hierba'),
          params: { separa: 0.35 },
          varia: [
            varia('angulo', 'azar', 0.08),
            varia('tamanyo', 'azar', 0.5),
            varia('luz', 'azar', 0.15),
          ],
        },
      },
      {
        id: 'nieve',
        rotulo: 'editor.tipSnow',
        radio: 0.02,
        dureza: 1,
        punta: {
          dibujos: formas('copo'),
          params: { separa: 1.1 },
          varia: [
            varia('angulo', 'azar', 1),
            varia('tamanyo', 'azar', 0.7),
            varia('x', 'azar', 0.7),
            varia('y', 'azar', 1),
          ],
        },
      },
      {
        id: 'estrellas',
        rotulo: 'editor.tipStars',
        radio: 0.02,
        dureza: 1,
        punta: {
          dibujos: formas('estrella'),
          params: { separa: 1.1 },
          varia: [
            varia('angulo', 'azar', 1),
            varia('tamanyo', 'azar', 0.7),
            varia('y', 'azar', 0.8),
          ],
        },
      },
      {
        id: 'burbujas',
        rotulo: 'editor.tipBubbles',
        radio: 0.025,
        dureza: 1,
        punta: {
          dibujos: formas('burbuja'),
          params: { separa: 0.9 },
          varia: [varia('tamanyo', 'azar', 0.8), varia('y', 'azar', 0.8)],
        },
      },
    ],
  },
  {
    id: 'texturas',
    rotulo: 'editor.tipTextures',
    pinceles: [
      {
        id: 'lienzo',
        rotulo: 'editor.tipCanvas',
        radio: 0.04,
        dureza: 0.6,
        punta: conPapel('lienzo', 2),
      },
      {
        id: 'fibras',
        rotulo: 'editor.tipFibers',
        radio: 0.04,
        dureza: 0.5,
        punta: conPapel('fibras', 2),
      },
      {
        id: 'grietas',
        rotulo: 'editor.tipCracks',
        radio: 0.05,
        dureza: 1,
        punta: {
          dibujos: formas('grieta'),
          params: { separa: 0.9 },
          varia: [varia('angulo', 'azar', 1), varia('tamanyo', 'azar', 0.4)],
        },
      },
      {
        id: 'hojarasca',
        rotulo: 'editor.tipFoliage',
        radio: 0.045,
        dureza: 1,
        punta: {
          dibujos: formas('hojarasca'),
          params: { separa: 0.35 },
          varia: [
            varia('angulo', 'azar', 1),
            varia('tamanyo', 'azar', 0.4),
            varia('luz', 'azar', 0.2),
          ],
        },
      },
    ],
  },
];

/** El que está cogido al abrir. */
export const DE_PARTIDA = PINCELES_DE_SERIE[0]!.pinceles[0]!;
