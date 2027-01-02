/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Con qué se puede mirar la luz de una foto. La app nativa lleva una copia, en `catalogo.json`.
 */
import type { PhotosMessageKey as Clave } from '../i18n/index.js';
import { LUZ } from './histograma.js';
import type { Visor } from './nucleo.js';

export const VISORES = {
  histograma: 'editor.histogram',
  onda: 'editor.waveform',
  intensidad: 'editor.scopeIntensity',
  desfile: 'editor.scopeParade',
  vector: 'editor.vectorscope',
  densidad: 'editor.scopeDensity',
} as const satisfies Record<Visor | 'histograma', Clave>;

/** Cada opción de canal, y los que enseña. */
export const CANALES = {
  luz: ['editor.luminance', [LUZ]],
  todos: ['editor.scopeChannels', [0, 1, 2]],
  rojo: ['editor.red', [0]],
  verde: ['editor.green', [1]],
  azul: ['editor.blue', [2]],
} as const satisfies Record<string, readonly [Clave, readonly number[]]>;
