/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * El bucket visto como carpetas, y la programación de una tarea.
 */
import { expect, test } from 'bun:test';
import {
  carpetaDe,
  conSubido,
  nombreDe,
  ordenar,
  rutaDe,
  sinBorrado,
} from '../src/lib/explorador.js';
import { validSchedule } from '../src/lib/programacion.js';

const o = (key: string) => ({ key, size: '1 kB', modified: '' });

test('carpeta, nombre y ruta de una clave', () => {
  expect([carpetaDe('a/b/c.txt'), carpetaDe('a/b/'), carpetaDe('c.txt')]).toEqual([
    'a/b/',
    'a/',
    '',
  ]);
  expect([nombreDe('a/b/c.txt'), nombreDe('a/b/')]).toEqual(['c.txt', 'b']);
  expect(rutaDe('a/b/')).toEqual(['', 'a/', 'a/b/']);
  expect(rutaDe('')).toEqual(['']);
});

test('las carpetas primero y sin listarse a sí mismas', () => {
  expect(ordenar([o('a/z.txt'), o('a/'), o('a/b.txt'), o('a/m/')], 'a/').map((x) => x.key)).toEqual(
    ['a/m/', 'a/b.txt', 'a/z.txt'],
  );
});

test('subir estrena carpetas donde ya se miró, y no inventa los niveles sin abrir', () => {
  const niveles = conSubido({ '': [o('x.txt')] }, o('a/b/c.txt'));
  expect(niveles['']?.map((x) => x.key)).toEqual(['a/', 'x.txt']);
  expect(niveles['a/']).toBeUndefined();
  // Sustituir no duplica.
  expect(conSubido(niveles, o('x.txt'))['']?.filter((x) => x.key === 'x.txt')).toHaveLength(1);
  expect(sinBorrado(niveles, 'x.txt')['']?.map((x) => x.key)).toEqual(['a/']);
});

test('la programación: macros, @every y cinco campos', () => {
  for (const s of ['@daily', '@every 5m', '*/5 * * * *']) expect(validSchedule(s)).toBe(true);
  for (const s of ['', '@nunca', '@every ', '* * * *']) expect(validSchedule(s)).toBe(false);
});
