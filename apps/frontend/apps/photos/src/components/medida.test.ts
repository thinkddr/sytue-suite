/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que mide algo, dicho en cada unidad: los casos los comparte la app nativa. La foto mide 400 × 300.
 */
import { expect, test } from 'bun:test';
import CASOS from '../../../../../fyne/apps/photos/testdata/medida.json';
import { pixelesDeRegla, PPP_DE_OFICIO, type UnidadDeRegla } from '../editor/medidas.js';
import { leerAyudas } from '../lib/ayudas.js';
import { decirArea, decirLargo } from './medida.js';

test('lo que mide algo, en la unidad de las reglas', () => {
  for (const { unidad, q = {}, px, eje, largo, area } of CASOS) {
    const a = {
      prefs: { ...leerAyudas(null), unidad: unidad as UnidadDeRegla },
      q,
      unidadEn: (x: 0 | 1) =>
        pixelesDeRegla(unidad as UnidadDeRegla, q, [400, 300], x, PPP_DE_OFICIO),
    };
    const dicho = [decirLargo('es', a, px, eje as 0 | 1 | undefined), decirArea('es', a, px)];
    // El espacio que no parte del número y su unidad es cosa de cada idioma.
    expect([unidad, ...dicho.map((s) => s.replaceAll('\u00a0', ' '))]).toEqual([
      unidad,
      largo,
      area,
    ]);
  }
});
