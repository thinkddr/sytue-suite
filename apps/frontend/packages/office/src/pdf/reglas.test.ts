/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los casos de `testdata/reglas.json`, los mismos que pasa la nativa
 * (`apps/fyne/apps/certipdf/reglas_test.go`).
 */
import { expect, test } from 'bun:test';
import {
  CUADRICULA,
  divisiones,
  iman,
  medidaEscrita,
  PASO_DE_GUIA,
  vistaDeReglas,
  type Unidad,
  type VistaDeReglas,
} from './reglas';

const casos = (await Bun.file(
  new URL('../../../../../fyne/apps/certipdf/testdata/reglas.json', import.meta.url),
).json()) as {
  divisiones: { unidad: Unidad; zoom: number; cada: number; partes: number }[];
  iman: {
    que: string;
    valores: number[];
    guias: number[];
    paso: number;
    tolerancia: number;
    corre: number;
  }[];
  recordadas: { guardado: unknown; son: VistaDeReglas }[];
  cuadricula: { unidad: Unidad; paso: number; fuertes: number }[];
  medidas: { puntos: number; unidad: Unidad; idioma: string; texto: string }[];
  flechas: { unidad: Unidad; paso: number }[];
};

test('la regla lleva los números que caben, y lo de en medio en partes redondas', () => {
  for (const { unidad, zoom, ...son } of casos.divisiones)
    expect({ unidad, zoom, ...divisiones(unidad, zoom) }).toEqual({ unidad, zoom, ...son });
});

test('lo que pasa cerca de una guía o de la cuadrícula cae en ella', () => {
  for (const c of casos.iman)
    expect([c.que, iman(c.valores, c.guias, c.paso, c.tolerancia)]).toEqual([c.que, c.corre]);
});

test('lo recordado, y lo que no se entiende, como al principio', () => {
  for (const c of casos.recordadas) expect(vistaDeReglas(c.guardado)).toEqual(c.son);
});

test('la cuadrícula, las flechas y las medidas van en la unidad elegida', () => {
  for (const { unidad, ...son } of casos.cuadricula) {
    expect(CUADRICULA[unidad].paso).toBeCloseTo(son.paso, 9);
    expect(CUADRICULA[unidad].fuertes).toBe(son.fuertes);
  }
  for (const c of casos.flechas) expect(PASO_DE_GUIA[c.unidad]).toBeCloseTo(c.paso, 9);
  for (const c of casos.medidas) expect(medidaEscrita(c.puntos, c.unidad, c.idioma)).toBe(c.texto);
});
