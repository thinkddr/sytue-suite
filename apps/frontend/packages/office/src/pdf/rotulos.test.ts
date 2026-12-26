/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * CÓMO SE LLAMA UNA PÁGINA y a cuál lleva lo que se escribe: manda lo impreso en el papel,
 * y el número de orden vale siempre que nadie se llame así.
 */
import { expect, test } from 'bun:test';
import { rotuloConNumero, paginaEscrita, rotulosQueDicen } from './rotulos';

const libro = ['Portada', 'i', 'ii', '1', '2', 'A-1', '', '1'];

test('unas etiquetas que son el número de orden no dicen nada', () => {
  const con = (paginas: string[]) => rotulosQueDicen({ tramos: [], paginas });
  expect(rotulosQueDicen(undefined)).toBeNull();
  expect(rotulosQueDicen(null)).toBeNull();
  expect(con(['1', '2', '3'])).toBeNull();
  expect(con(['1', '2', '4'])).toEqual(['1', '2', '4']);
});

test('el nombre lleva detrás el número de orden, salvo que sea el mismo o no tenga', () => {
  expect([1, 2, 5, 6, 7].map((n) => rotuloConNumero(libro, n))).toEqual([
    'Portada (1)',
    'i (2)',
    '2 (5)',
    'A-1 (6)',
    '7',
  ]);
  expect(rotuloConNumero(['1', 'i'], 1)).toBe('1');
  expect([1, 2].map((n) => rotuloConNumero([' iv ', '  '], n))).toEqual(['iv (1)', '2']);
  expect(rotuloConNumero(null, 3)).toBe('3');
});

test('lo escrito es primero un nombre y luego un número', () => {
  const casos: [string, number | null][] = [
    ['ii', 3],
    [' II ', 3], // en mayúsculas también
    ['a-1', 6],
    ['1', 4], // la que lleva impreso el 1, y la primera de las dos
    ['3', 3], // ninguna se llama 3: la tercera
    ['(1)', 1],
    ['1 (8)', 8],
    ['99', 99], // el visor la acota
    ['2.7', 2],
    ['portada', 1],
    ['iii', null],
    ['', null],
    ['  ', null],
  ];
  expect(casos.map(([v]) => [v, paginaEscrita(v, libro)] as [string, number | null])).toEqual(
    casos,
  );
  expect(paginaEscrita('4', null)).toBe(4);
  expect(paginaEscrita('iv', null)).toBeNull();
  // Con dos que solo se distinguen por las mayúsculas, la que se escribió.
  expect(paginaEscrita('a', ['A', 'a'])).toBe(2);
});
