/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, test } from 'bun:test';
import { fotograma } from '../src/pdf/efectosDePagina';
import { efectoDe, transicionDe, TRANSICIONES } from '../src/editor/slides/transiciones';

describe('transiciones de Diapos', () => {
  test('lo que no se conoce es «sin transición»', () => {
    expect(transicionDe('cubo')).toBe('none');
    expect(TRANSICIONES.map((t) => transicionDe(t.id))).toEqual(TRANSICIONES.map((t) => t.id));
  });

  test('solo las cinco de cortina enseñan la que sale, con su duración', () => {
    const con = TRANSICIONES.filter((t) => efectoDe({ transition: t.id }, 1)).map((t) => t.id);
    expect(con).toEqual(['wipe', 'cover', 'uncover', 'split', 'box']);
    expect(efectoDe({ transition: 'wipe' }, 1)?.segundos).toBe(0.5);
    expect(efectoDe({ transition: 'wipe', transitionMs: 1200 }, 1)?.segundos).toBe(1.2);
  });

  // Los mismos sitios que `cortina_test.go`: a la mitad, por dónde se ve la que entra.
  test('vienen de la derecha al avanzar y de la izquierda al volver', () => {
    const a = (id: string, dir: 1 | -1) =>
      fotograma(efectoDe({ transition: transicionDe(id) }, dir)!, 0.5);
    expect(a('wipe', 1).recorte).toEqual([[0.5, 0, 0.5, 1]]);
    expect(a('wipe', -1).recorte).toEqual([[0, 0, 0.5, 1]]);
    expect(a('cover', 1).entra.dx).toBe(0.5);
    expect(a('cover', -1).entra.dx).toBe(-0.5);
    expect(a('uncover', 1)).toMatchObject({ saleDelante: true, sale: { dx: -0.5 } });
    expect(a('split', 1).recorte).toEqual([[0.25, 0, 0.5, 1]]);
    expect(a('box', 1).recorte).toEqual([[0.25, 0.25, 0.5, 0.5]]);
  });
});
