/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Cómo se dice cada momento del historial, con los mismos casos que la app nativa.
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../fyne/apps/photos/testdata/historial.json' with { type: 'json' };
import { nombreDe } from '../components/ListaDeCapas.js';
import { useT as traductor } from '../i18n/index.js';
import { decirMomento } from './catalogo-historial.js';
import type { Momento } from './historial.js';
import type { Mascara, Paso } from './receta.js';

const t = traductor('es');
const momento = (pasos: readonly unknown[], mas: Partial<Momento> = {}): Momento => ({
  id: 1,
  antes: 0,
  sigue: 0,
  receta: { version: 1, pasos: pasos as Paso[] },
  cuando: 0,
  ...mas,
});

for (const { dice, antes, ahora, seleccion, captura } of casos.momentos) {
  test(dice, () => {
    const m = momento(ahora, { seleccion: seleccion as Mascara | undefined, captura });
    expect(decirMomento(t, (p) => nombreDe(t, p), antes && momento(antes), m)).toBe(dice);
  });
}
