/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { comoSeEscribe, destinoEscrito } from './enlaces';

const libro = ['i', 'ii', '1', '2'];

test('un número es una página y lo demás, una dirección', () => {
  expect(destinoEscrito(' 12 ', null)).toEqual({ destino: 11 });
  expect(destinoEscrito('(12)', null)).toEqual({ destino: 11 });
  expect(destinoEscrito('ii', null)).toEqual({ url: 'ii', destino: -1 });
  expect(destinoEscrito('www.example.org', null)).toEqual({ url: 'www.example.org', destino: -1 });
  expect(destinoEscrito('0', null)).toEqual({ destino: -1 });
});

test('una página también se dice por su nombre', () => {
  // La que se llama así, y si ninguna, la que hace ese número.
  for (const [escrito, pagina] of [
    ['ii', 2],
    ['II', 2],
    ['2', 4],
    ['3', 3],
    ['(2)', 2],
    [' ii (2) ', 2],
  ] as const)
    expect([escrito, destinoEscrito(escrito, libro)]).toEqual([escrito, { destino: pagina - 1 }]);
  for (const url of ['https://example.org/PDF_(2)', 'ii (3)'])
    expect(destinoEscrito(url, libro)).toEqual({ url, destino: -1 });
});

test('con # delante, un destino con nombre', () => {
  const hay = [
    { id: 'YQ==', nombre: 'a', pagina: 3 },
    { id: 'Mg==', nombre: '2', pagina: 0 },
  ];
  expect(destinoEscrito(' #a ', null, hay)).toEqual({ destino: 3, nombrado: 'YQ==' });
  // Sin ella es una página, aunque haya uno que se llame así; y uno que no está lo dice el motor.
  expect(destinoEscrito('2', null, hay)).toEqual({ destino: 1 });
  expect(destinoEscrito('#b', null, hay)).toEqual({ url: '#b', destino: -1 });
  expect(comoSeEscribe({ destino: 3, nombrado: 'YQ==' }, null, hay)).toBe('#a');
  expect(comoSeEscribe({ destino: 3, nombrado: 'YQ==' }, null)).toBe('4');
});

test('lo que se edita es lo que se escribiría', () => {
  expect(comoSeEscribe({ destino: 4 }, null)).toBe('5');
  expect(comoSeEscribe({ destino: 1 }, libro)).toBe('ii (2)');
  expect(comoSeEscribe({ url: 'mailto:ana@example.org', destino: -1 }, libro)).toBe(
    'ana@example.org',
  );
  expect(comoSeEscribe({ url: 'https://example.org/a', destino: -1 }, null)).toBe(
    'https://example.org/a',
  );
});
