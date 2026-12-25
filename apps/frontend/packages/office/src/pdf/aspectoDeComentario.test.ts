/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import type { AnotacionLeida } from './api';
import { comoTrazo, conEstilo, estiloDe, grosorMinimo, herramientaDe } from './aspectoDeComentario';

const uno = (tipo: string, mas: Partial<AnotacionLeida> = {}): AnotacionLeida => ({
  pagina: 0,
  tipo,
  rect: [20, 200, 80, 250],
  color: [1, 0, 0],
  ...mas,
});

test('sin borde solo se queda lo que sin él se sigue viendo', () => {
  const relleno: [number, number, number] = [1, 1, 0];
  expect(grosorMinimo(uno('FreeText'))).toBe(0);
  expect(grosorMinimo(uno('Square', { relleno }))).toBe(0);
  expect(grosorMinimo(uno('Square'))).toBe(0.1);
  // El de una línea es el de sus puntas.
  expect(grosorMinimo(uno('Line', { relleno }))).toBe(0.1);
});

test('los guiones van con el grosor, y con uno de un punto si no lo dice', () => {
  for (const grosor of [undefined, 0, 1]) {
    const a = uno('Line', grosor === undefined ? {} : { grosor });
    const { guiones } = conEstilo(a, 'guiones');
    expect(guiones).toEqual(conEstilo(uno('Line', { grosor: 1 }), 'guiones').guiones);
    expect(estiloDe({ ...a, guiones: guiones! })).toBe('guiones');
    expect(estiloDe({ ...a, guiones: conEstilo(a, 'puntos').guiones! })).toBe('puntos');
  }
  expect(conEstilo(uno('Line'), 'guiones').nube).toBeUndefined();
});

test('de uno se saca con qué dibujar otros', () => {
  expect(comoTrazo(uno('FreeText', { tamano: 14 }), 'texto')).toMatchObject({
    alineacion: 0,
    borde: 0,
    tamano: 14,
  });
  expect(comoTrazo(uno('Line', { grosor: 0.2 }), 'linea').grosor).toBe(1);
  expect(comoTrazo(uno('Line', { grosor: 90 }), 'linea').grosor).toBeLessThan(90);
  expect(comoTrazo(uno('Square', { relleno: [1, 1, 0] }), 'rectangulo')).toMatchObject({
    borde: 0,
    relleno: '#ffff00',
  });
  expect(herramientaDe(uno('Square', { nube: 1 }))).toBe('rectangulo');
  expect(herramientaDe(uno('Polygon', { nube: 1 }))).toBe('nube');
  expect(herramientaDe(uno('Stamp'))).toBeUndefined();
});
