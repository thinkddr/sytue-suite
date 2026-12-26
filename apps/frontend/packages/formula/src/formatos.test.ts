/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { regionDe } from './entrada.js';
import { verNumero, verValor } from './formatos.js';
import { cargarNombres } from './nombres.js';
import { ERR } from './values.js';

const ES = regionDe('es', await cargarNombres('es'));
const ve = (id: string, d: number, n: number, idioma = 'es'): string =>
  verNumero(n, { id }, d, regionDe(idioma)).text;

test('cada formato con nombre, en su región', () => {
  expect(ve('number', 2, 1234.5)).toBe('1234,50');
  expect(ve('thousands', 2, -1234.5)).toBe('-1.234,50');
  expect(ve('thousands', 0, 1234567, 'en')).toBe('1,234,567');
  expect(ve('thousands', 1, 1234.5, 'fr')).toBe('1\u00a0234,5');
  expect(ve('currency', 2, 1234.5)).toBe('1.234,50\u00a0€');
  expect(ve('currency', 2, 1234.5, 'en')).toBe('€1,234.50');
  expect(ve('currency', 2, -5, 'nl')).toBe('€\u00a0-5,00');
  expect(ve('percent', 1, 0.125)).toBe('12,5\u00a0%');
  expect(ve('percent', 0, 0.12, 'it')).toBe('12%');
  expect(ve('date', 0, 45366)).toBe('15/3/2024');
  expect(ve('date', 0, 45366, 'de')).toBe('15.3.2024');
  expect(ve('date', 0, 45366, 'sv')).toBe('2024-03-15');
  expect(ve('date', 0, -1.5)).toBe('-1,5'); // fuera del calendario
});

test('redondea como Excel, sobre lo que se lee', () => {
  expect(ve('number', 2, 1.005)).toBe('1,01');
  expect(ve('number', 2, -0.001)).toBe('0,00');
});

test('sin formato, con la coma y los nombres de aquí', () => {
  expect(verValor(1234.5, ES)).toBe('1234,5');
  expect(verValor(0.1 + 0.2, ES)).toBe('0,3');
  expect(verValor(true, ES)).toBe('VERDADERO');
  expect(verValor(false, regionDe('en'))).toBe('FALSE');
  expect(verValor(ERR.REF, ES)).toBe('#REF!');
  expect(verValor('1.5 kg', ES)).toBe('1.5 kg');
});
