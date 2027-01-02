/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que se cambia de marco sin esperar al núcleo sale igual que si lo hiciera él.
 */
import { expect, test } from 'bun:test';
import CASOS from '../../../../../nucleo/photos/encuadrar/testdata/ordenes.json';
import { sinNucleo } from './cambioDeMarco.js';
import type { OrdenDeMarco } from './nucleo.js';
import type { Receta } from './receta.js';

test('la receta es la misma que da Go, o se le deja a él', () => {
  let aqui = 0;
  for (const { foto, receta, orden, sale } of CASOS) {
    const tiene = sinNucleo(
      { receta: receta as Receta },
      foto as [number, number],
      orden as OrdenDeMarco,
    );
    if (!tiene) continue;
    aqui += 1;
    expect(tiene).toEqual(sale as Receta);
  }
  // Los que se quedan para el núcleo: agrandar, otro tamaño, lo recortado antes de un giro y las guías.
  expect([CASOS.length, aqui]).toEqual([33, 24]);
});

test('con algo encima, o con lo seleccionado de la forma de una capa, lo hace el núcleo', () => {
  const texto = { tipo: 'texto', texto: 'A', params: {} } as never;
  const girar: OrdenDeMarco = { que: 'girar', grados: 90 };
  const vacia: Receta = { version: 1, pasos: [] };
  const silueta = { tipo: 'silueta', capa: texto } as never;
  expect(sinNucleo({ receta: vacia }, [40, 30], girar)).not.toBeNull();
  for (const de of [
    { receta: { ...vacia, pasos: [texto] } },
    { receta: vacia, seleccion: silueta },
    { receta: { ...vacia, selecciones: [{ nombre: 'a', mascara: silueta }] } },
  ]) {
    expect(sinNucleo(de, [40, 30], girar)).toBeNull();
  }
});
