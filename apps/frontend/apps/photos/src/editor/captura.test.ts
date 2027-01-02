/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/puntas/testdata/captura.json';
import { Captura } from './captura.js';
import type { Canal } from './pintura.js';

// Los casos los escribe `apps/nucleo/photos/puntas/captura_test.go`: un trazo que aquí fuera otro
// sería otra huella, y otro dibujo, que el de la app.
test('la mano se guarda igual que en la app', () => {
  for (const c of casos) {
    const nombres = (c.canales ?? []) as Canal[];
    const m = new Captura(c.modo, c.largo, c.radio, nombres);
    for (const [x, y, t, ...v] of c.pulsos) {
      m.mover({
        x: x!,
        y: y!,
        t: t!,
        canales: Object.fromEntries(nombres.map((n, i) => [n, v[i]!])),
      });
    }
    m.acabar();
    const { linea, canales = null } = m.enTrazo(
      { radio: c.radio, dureza: 1 },
      c.foto as [number, number],
    );
    expect({ linea: linea!, lleva: canales as typeof c.lleva }).toEqual({
      linea: c.linea,
      lleva: c.lleva,
    });
  }
});
