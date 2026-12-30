/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import dibujos from '../../../../../nucleo/photos/deformar/testdata/dibujo.json' with { type: 'json' };
import { capaNueva } from './catalogo.js';
import {
  asasQueSalen,
  bordeDe,
  conEco,
  conModo,
  lineasDe,
  mira,
  mirando,
  RANGOS_DE_FORMA,
} from './deformar.js';
import { validaReceta, type Paso, type TipoPaso } from './receta.js';

// VISTO EN ROJO (2026-12-29): con las asas de los lados al revés, sin partir donde da la vuelta, y sin
// que el cuadro sea en perspectiva.
test('las líneas y el borde de cada una son los de Go', () => {
  for (const { nombre, paso, casillas, lineas, borde } of dibujos) {
    for (const [suyas, deGo] of [
      [lineasDe(paso as Paso, casillas), lineas],
      [bordeDe(paso as Paso), borde],
    ] as const) {
      expect([nombre, suyas.map((l) => l.length)]).toEqual([nombre, deGo.map((l) => l.length)]);
      suyas.flat().forEach(([x, y], i) => {
        const [a, b] = deGo.flat()[i]!;
        expect(`${nombre} ${i}: ${Math.hypot(x - a!, y - b!) < 2e-6}`).toBe(`${nombre} ${i}: true`);
      });
    }
  }
});

test('como empiezan se pueden guardar', () => {
  for (const tipo of Object.keys(RANGOS_DE_FORMA) as TipoPaso[]) {
    expect([tipo, validaReceta({ version: 1, pasos: [capaNueva(tipo)] })]).toEqual([tipo, null]);
  }
  const vista = capaNueva('proyeccion', {});
  const redonda = conModo({ ...vista, params: { ...vista.params, estirar: 2, opacidad: 0.5 } }, 1);
  expect(validaReceta({ version: 1, pasos: [redonda] })).toBeNull();
  expect(redonda.params).toMatchObject({ estirar: 2, opacidad: 0.5, campo: 90 });
  const plana = conModo(redonda, 0);
  expect(validaReceta({ version: 1, pasos: [plana] })).toBeNull();
  expect(plana.puntos).toEqual(vista.puntos!);
});

test('una vista mira a donde se le dice, y no más allá', () => {
  const redonda = conModo(capaNueva('proyeccion'), 1);
  expect(mira(mirando(redonda, [0.8, 0.3]).params)).toEqual([0.8, 0.3]);
  expect(mirando(redonda, [-1, 4]).params).toMatchObject({ giro: -180, cabeceo: -90, campo: 90 });
});

test('de un nudo de la esquina salen dos asas, y de uno de dentro, cuatro', () => {
  expect(asasQueSalen(0, 3, 9)).toEqual([1, 3]);
  expect(asasQueSalen(4, 3, 9)).toEqual([0, 1, 2, 3]);
  expect(asasQueSalen(8, 3, 9)).toEqual([0, 2]);
});

// Cada una, VISTA EN ROJO (2026-12-29) quitando lo que comprueba.

test('el borde de una malla le da la vuelta entera, y el de dos planos son dos', () => {
  const malla = capaNueva('malla');
  const [borde, ...mas] = bordeDe(malla);
  expect(mas).toHaveLength(0);
  const vuelta = borde!.filter(([x, y]) => x % 1 === 0 && y % 1 === 0);
  expect(vuelta).toEqual([
    [0, 0],
    [1, 0],
    [1, 0],
    [1, 1],
    [1, 1],
    [0, 1],
    [0, 1],
    [0, 0],
  ]);
  const seis = [0, 0, 0.5, 0, 1, 0, 0, 1, 0.5, 1, 1, 1];
  const planos: Paso = { tipo: 'planos', params: { caras: 2 }, puntos: [...seis, ...seis] };
  expect(bordeDe(planos)).toEqual([
    [
      [0, 0],
      [0.5, 0],
      [0.5, 1],
      [0, 1],
    ],
    [
      [0.5, 0],
      [1, 0],
      [1, 1],
      [0.5, 1],
    ],
  ]);
});

test('lo que se lleva se ve ir, y lo que no se sabe hacer sin el núcleo, no', () => {
  const malla = capaNueva('malla');
  const con = (p: Paso, o: Parameters<typeof conEco>[1]) => {
    const sale = conEco(p, { cerca: [0.02, 0.02], ...o })?.puntos;
    return sale && Object.entries(sale).filter(([i, v]) => v !== p.puntos![Number(i)]);
  };
  // El segundo nudo empieza en el 21: primero si es agudo, luego dónde está y luego sus asas.
  expect(con(malla, { que: 'mover', cuales: [1], dx: -0.25, dy: 0.5 })).toEqual([
    ['22', 0.75],
    ['23', 0.5],
  ]);
  expect(con(malla, { que: 'asa', cuales: [1], asa: 3, x: 0.75, y: 0.5 })).toEqual([
    ['30', -0.25],
    ['31', 0.5],
  ]);
  expect(conEco(malla, { que: 'tirar', dx: 0.1 })).toBeNull();
  const planos = capaNueva('planos');
  const a = { que: 'esquina', cuales: [2], x: 0.01, y: 0.75 } as const;
  expect(con(planos, a)).toEqual([
    ['4', 0.01],
    ['5', 0.75],
  ]);
  // Con el imán se quedaría pegada al borde, y recta, en una de las dos direcciones.
  expect(conEco(planos, { ...a, cerca: [0.02, 0.02], iman: true })).toBeNull();
  expect(conEco(planos, { ...a, cerca: [0.005, 0.02], iman: true })).not.toBeNull();
  expect(conEco(planos, { ...a, recto: true })).toBeNull();
});
