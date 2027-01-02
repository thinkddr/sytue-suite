/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Las cuentas del tamaño, del lienzo y de las guías del recorte, con los casos de Go.
 */
import { expect, test } from 'bun:test';
import CASOS_DE_GUIAS from '../../../../../nucleo/photos/encuadrar/testdata/guias.json';
import CASOS from '../../../../../nucleo/photos/encuadrar/testdata/medidas.json';
import { GUIAS, lineasDeGuia, type Guia } from './guias.js';
import {
  anclada,
  enderezadaPor,
  enLinea,
  enPixeles,
  enUnidad,
  medidasReales,
  metrosDelMarco,
  pixelesDeRegla,
  type Unidad,
  type UnidadDeRegla,
} from './medidas.js';
import type { Receta } from './receta.js';

type Par = [number, number];

// VISTO EN ROJO (2026-12-29) con el ancla al revés, y girando hacia el lado de la línea.
test('las medidas de los diálogos, como en Go', () => {
  for (const c of CASOS.unidades) {
    expect(enUnidad(c.px, c.unidad as Unidad, c.todo, c.ppp)).toBe(c.vale);
  }
  for (const c of CASOS.enPixeles) {
    expect(enPixeles(c.v, c.unidad as Unidad, c.todo, c.ppp)).toBeCloseTo(c.px, 5);
  }
  const marcoDe = ({ dePie }: { dePie?: boolean }): Par => (dePie ? [4000, 6000] : [6000, 4000]);
  for (const c of CASOS.escalas)
    expect(metrosDelMarco(c.largo, c.n, c.medida, marcoDe(c))).toBeCloseTo(c.metros, 9);
  for (const c of CASOS.deRegla) {
    const v = pixelesDeRegla(
      c.unidad as UnidadDeRegla,
      c.q ?? {},
      marcoDe(c),
      c.eje as 0 | 1,
      c.ppp,
    );
    expect(v).toBeCloseTo(c.vale, 9);
  }
  for (const c of CASOS.ancladas) {
    const [w, h] = c.a as Par;
    expect(anclada(c.marco as Par, [w, h], c.ancla as Par)).toEqual({ x: c.x, y: c.y, w, h });
  }
  for (const c of CASOS.lineas) expect(enLinea(c.dx, c.dy)).toBeCloseTo(c.grados, 5);
  for (const c of CASOS.enderezadas) {
    const r = { version: 1, pasos: c.pasos } as Receta;
    expect(enderezadaPor(r, c.dx, c.dy)).toBeCloseTo(c.grados, 5);
  }
  for (const c of CASOS.reales) {
    expect(medidasReales(c.foto as Par, c.copia as Par)).toEqual(c.es as Par);
  }
});

// VISTO EN ROJO (2026-12-29) con la espiral girando al otro lado.
test('las guías del recorte, como en Go', () => {
  expect(new Set(CASOS_DE_GUIAS.map((c) => c.Guia))).toEqual(new Set(GUIAS));
  for (const c of CASOS_DE_GUIAS) {
    const [w, h] = c.Mide as Par;
    const hay = lineasDeGuia(c.Guia as Guia, w, h).map((l) =>
      l.map((p) => p.map((v) => Math.round(v * 1e6) / 1e6 + 0)),
    );
    expect(hay).toEqual(c.Lineas ?? []);
  }
});
