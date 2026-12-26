/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * La vista guardada, el pase y las etiquetas: los mismos casos que Fyne
 * (`galeria_comun_test.go`), que viven en su `testdata/galeria.json`.
 */
import { expect, test } from 'bun:test';
import galeria from '../../../../../fyne/apps/photos/testdata/galeria.json';
import { conEtiqueta, etiquetaEscrita } from './etiquetas.js';
import { ampliarEn, ENCAJADA, mover } from './encuadre.js';
import { ordenDelPase, siguienteDelPase } from './pase.js';
import { leerVista, type Vista } from './vista.js';

test('la vista guardada se sanea', () => {
  for (const c of galeria.vista) expect(leerVista(c.guardada)).toEqual(c.queda as Vista);
  expect(leerVista(null)).toEqual(galeria.vista[0]!.queda as Vista);
  expect(leerVista('null')).toEqual(galeria.vista[0]!.queda as Vista);
});

for (const c of galeria.pase)
  test(`pase: ${c.nombre}`, () => {
    const orden = ordenDelPase(c.total, c.desde, c.aleatorio, () => c.azar);
    expect(orden.toSorted((a, b) => a - b)).toEqual(Array.from({ length: c.total }, (_, i) => i));
    const ve = [c.desde];
    while (ve.length < 10) {
      const otra = siguienteDelPase(orden, ve.at(-1)!, c);
      if (otra === null) break;
      ve.push(otra);
    }
    expect(ve).toEqual(c.ve);
  });

test('las etiquetas a mano', () => {
  for (const c of galeria.etiquetas)
    expect(
      conEtiqueta(c.actuales, {
        ...(c.anyadir === undefined ? {} : { anyadir: c.anyadir }),
        ...(c.quitar === undefined ? {} : { quitar: c.quitar }),
      }),
    ).toEqual(c.queda);
  expect(etiquetaEscrita('##mar')).toBe('mar');
});

for (const c of galeria.encuadre)
  test(`comparar: ${c.nombre}`, () => {
    const e = (c.pasos as [string, number, number, number?][]).reduce(
      (v, [que, a, b, y]) => (que === 'mover' ? mover(v, a, b) : ampliarEn(v, a, b, y)),
      ENCAJADA,
    );
    for (const [i, v] of [e.z, e.x, e.y].entries()) expect(v).toBeCloseTo(c.queda[i]!, 9);
  });
