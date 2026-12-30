/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los mismos casos que pasa `apps/nucleo/photos/marco`.
 * VISTO EN ROJO (2026-12-28) cada una, rompiendo a mano lo que mira, aquí y en Go.
 */
import { expect, test } from 'bun:test';
import casos from '../../../../../nucleo/photos/marco/testdata/marco.json';
import {
  ajustada,
  aPieza,
  conAsa,
  conGiro,
  dePieza,
  movida,
  piezaDe,
  type Asa,
  type Pieza,
} from './marcoDeImagen.js';
import { preciso, type Punto } from './pincelada.js';

const foto = casos.foto as unknown as Punto;
const imagen = casos.imagen as unknown as Punto;

test('tirar de un asa deja donde estaba la de enfrente', () => {
  for (const { params, asa, hasta, libre, queda } of casos.asas) {
    const q = params as unknown as Record<string, number>;
    const sale = conAsa(q, foto, imagen, asa as unknown as Asa, hasta as unknown as Punto, libre);
    expect(sale).toEqual(queda as unknown as Record<string, number>);
  }
});

test('el asa de girar apunta al puntero', () => {
  for (const { hasta, recto, queda } of casos.giros) {
    const sale = conGiro({ x: 0.5, y: 0.5 }, foto, hasta as unknown as Punto, recto);
    expect(sale.angulo).toBe(queda);
  }
});

test('ajustarla la endereza y la centra', () => {
  for (const { parte, llena, queda } of casos.ajustes) {
    const q = { x: 2, angulo: 3, estirar: 2, inclinar: 4, opacidad: 0.7 };
    expect(ajustada(q, foto, imagen, parte, llena)).toEqual(queda);
  }
});

test('moverla no la saca de donde puede estar', () => {
  expect(movida({ x: 0.5, y: 1, ancho: 1 }, [0.1, 0.5])).toEqual({ x: 0.6, y: 1.5, ancho: 1 });
  // Puede quedar muy lejos: al recortar, lo que ya no se ve sigue en su sitio.
  expect(movida({ x: 0.5, y: 40.9, ancho: 1 }, [0.1, 0.5])).toEqual({ x: 0.6, y: 41, ancho: 1 });
});

test('de una copia se maneja la pieza que se ve, y se guarda la foto entera', () => {
  type Params = Record<string, number>;
  for (const { params, pieza, vista, con, queda } of casos.piezas) {
    const q = params as unknown as Params;
    const z = pieza as unknown as Pieza;
    const suya = aPieza(q, foto, z);
    const redonda = Object.fromEntries(
      Object.entries(suya).map(([p, v]) => [p, preciso(v)] as const),
    );
    expect(redonda).toEqual(vista as unknown as Params);
    expect(dePieza(suya, foto, z)).toEqual(q);
    const cambiada = { ...suya, ...(con as unknown as Params) };
    expect(dePieza(cambiada, foto, z)).toEqual(queda as unknown as Params);
  }
  for (const { filas, pieza } of casos.coberturas) {
    const [width, height] = [filas[0]!.length, filas.length];
    const sale = piezaDe({ width, height, data: Uint8Array.from(filas.flat()) }, ...foto);
    expect(sale).toEqual(pieza);
  }
});
