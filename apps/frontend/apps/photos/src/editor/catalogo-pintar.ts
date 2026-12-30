/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mandos de pintar, borrar y rellenar, por modos. Mueven las opciones de `pintando.ts`, y la app
 * nativa pone los mismos con la copia que lleva en su `catalogo.json`.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import { MEZCLAS_EN_ORDEN, ROTULO_MEZCLA, type Mando } from './catalogo.js';
import type { DePintar, Opciones } from './pintando.js';
import { MAX_SIMETRIA } from './pintura.js';
import type { Mezcla } from './receta.js';

export interface GrupoDeMandos {
  /** Sin rótulo, van sueltos y a la vista; con él, plegados. */
  rotulo?: Clave;
  mandos: readonly Mando[];
}
export interface ModoDePintar {
  rotulo: Clave;
  pista: Clave;
  /** Va con un pincel, su tamaño y su dureza. */
  punta?: true;
  /** Pone color. */
  color?: true;
  grupos: readonly GrupoDeMandos[];
}

const deslizador = (
  p: string,
  rotulo: Clave,
  formato: 'porciento' | 'grados' | 'entero' = 'porciento',
  limites: readonly [number, number] = [0, 1],
): Mando => ({ que: 'deslizador', p, rotulo, formato, limites });
const si = (p: string, rotulo: Clave): Mando => ({ que: 'interruptor', p, rotulo });
const lista = (p: string, rotulo: Clave, ...opciones: Clave[]): Mando => ({
  que: 'lista',
  p,
  rotulo,
  opciones,
  desde: 0,
});

/** Los modos de fusión de un trazo, por su sitio en la lista. */
const MEZCLAS_DE_TRAZO = ['normal', ...MEZCLAS_EN_ORDEN] as const;
export const mezclaDe = (op: Opciones): Mezcla | undefined => {
  const m = MEZCLAS_DE_TRAZO[op.mezcla!];
  return m === 'normal' ? undefined : m;
};

/** Su sitio en la lista. */
export const sitioDeMezcla = (m: Mezcla = 'normal' as Mezcla): number =>
  Math.max(0, (MEZCLAS_DE_TRAZO as readonly string[]).indexOf(m));

const OPACIDAD = deslizador('opacidad', 'editor.opacity', 'porciento', [0.01, 1]);
const FLUJO = deslizador('flujo', 'editor.flow', 'porciento', [0.01, 1]);
const FUSION = lista('mezcla', 'editor.blend', ...MEZCLAS_DE_TRAZO.map((m) => ROTULO_MEZCLA[m]));
const DE_LA_PUNTA = [
  deslizador('giro', 'editor.tipAngle', 'grados', [-180, 180]),
  si('presion', 'editor.pressureSize'),
  si('mojado', 'editor.wetEdges'),
];
const PUNTA: GrupoDeMandos = { rotulo: 'editor.strokeOptions', mandos: DE_LA_PUNTA };
const PUNTA_DE_COLOR: GrupoDeMandos = {
  rotulo: 'editor.strokeOptions',
  mandos: [...DE_LA_PUNTA, si('protege', 'editor.protectAlpha')],
};
const ESTABILIZADOR: GrupoDeMandos = {
  rotulo: 'editor.stabilizer',
  mandos: [
    lista('estabiliza', 'editor.mode', 'editor.stabNone', 'editor.stabRope', 'editor.stabWindow'),
    deslizador('cuanto', 'editor.amount'),
  ],
};
const SIMETRIA: GrupoDeMandos = {
  rotulo: 'editor.symmetry',
  mandos: [
    deslizador('simetria', 'editor.symmetryAxes', 'entero', [0, MAX_SIMETRIA]),
    si('espejo', 'editor.symmetryMirror'),
    deslizador('sangulo', 'editor.angle', 'grados', [-180, 180]),
    si('fija', 'editor.symmetryLock'),
  ],
};
const MANO = [ESTABILIZADOR, SIMETRIA] as const;

const TOLERANCIA = deslizador('tolerancia', 'editor.tolerance', 'porciento', [0, 0.6]);
const UNIDO = si('unido', 'editor.contiguous');
/** Lo que coge un pincel que mira la foto. */
const PARECIDO: GrupoDeMandos = {
  mandos: [OPACIDAD, TOLERANCIA, UNIDO, si('continuo', 'editor.sampleWhile')],
};
/** Y lo que coge un toque. */
const TOQUE: GrupoDeMandos = {
  mandos: [
    OPACIDAD,
    TOLERANCIA,
    UNIDO,
    lista(
      'mira',
      'editor.sampleFrom',
      'editor.sampleLayer',
      'editor.sampleBelow',
      'editor.sampleAll',
    ),
  ],
};
const VOLVER_A = lista(
  'antes',
  'editor.undoTo',
  'editor.undoOriginal',
  'editor.undoOpened',
  'editor.undoSaved',
);

export const USOS_DE_PINTAR: Readonly<Record<DePintar, readonly ModoDePintar[]>> = {
  pintar: [
    {
      rotulo: 'editor.paintBrush',
      pista: 'editor.paintHint',
      punta: true,
      color: true,
      grupos: [{ mandos: [OPACIDAD, FLUJO, FUSION] }, PUNTA_DE_COLOR, ...MANO],
    },
    {
      rotulo: 'editor.paintPixels',
      pista: 'editor.paintPixelsHint',
      punta: true,
      color: true,
      grupos: [
        {
          mandos: [
            OPACIDAD,
            FLUJO,
            FUSION,
            lista(
              'alterna',
              'editor.altDoes',
              'editor.erase',
              'editor.colorBack',
              'editor.eraseUndo',
            ),
          ],
        },
        PUNTA_DE_COLOR,
        ...MANO,
      ],
    },
    {
      rotulo: 'editor.paintMixer',
      pista: 'editor.paintMixerHint',
      punta: true,
      color: true,
      grupos: [
        {
          mandos: [
            OPACIDAD,
            FLUJO,
            deslizador('arrastra', 'editor.strength'),
            si('carga', 'editor.mixerLoad'),
            si('limpia', 'editor.mixerClean'),
            si('ryb', 'editor.mixerPaints'),
            si('debajo', 'editor.mixerBelow'),
          ],
        },
        PUNTA_DE_COLOR,
        ...MANO,
      ],
    },
    {
      rotulo: 'editor.paintReplace',
      pista: 'editor.paintReplaceHint',
      punta: true,
      color: true,
      grupos: [PARECIDO, PUNTA, ...MANO],
    },
  ],
  borrar: [
    {
      rotulo: 'editor.eraser',
      pista: 'editor.eraseHint',
      punta: true,
      grupos: [{ mandos: [OPACIDAD, FLUJO] }, PUNTA, ...MANO],
    },
    {
      rotulo: 'editor.eraseBackground',
      pista: 'editor.eraseBackgroundHint',
      punta: true,
      grupos: [PARECIDO, PUNTA, ...MANO],
    },
    { rotulo: 'editor.eraseFlood', pista: 'editor.eraseFloodHint', grupos: [TOQUE] },
    {
      rotulo: 'editor.eraseUndo',
      pista: 'editor.eraseUndoHint',
      punta: true,
      grupos: [{ mandos: [VOLVER_A, OPACIDAD, FLUJO] }, PUNTA, ...MANO],
    },
  ],
  bote: [
    {
      rotulo: 'editor.toolBucket',
      pista: 'editor.bucketHint',
      color: true,
      grupos: [{ mandos: [...TOQUE.mandos, FUSION, si('protege', 'editor.protectAlpha')] }],
    },
  ],
  pincel: [
    {
      rotulo: 'editor.toolBrush',
      pista: 'editor.brushHint',
      punta: true,
      grupos: [{ mandos: [OPACIDAD, FLUJO] }, PUNTA, ...MANO],
    },
  ],
};

export const usoDe = (h: DePintar, op: Opciones): ModoDePintar =>
  USOS_DE_PINTAR[h][op.modo!] ?? USOS_DE_PINTAR[h][0]!;
