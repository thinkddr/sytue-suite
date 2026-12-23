/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { tituloConNoLeidos } from './tituloConNoLeidos.js';

test('el título lleva el total delante, con tope, y nada si no hay', () => {
  expect(tituloConNoLeidos('Sytue Rooms', 0)).toBe('Sytue Rooms');
  expect(tituloConNoLeidos('Sytue Rooms', 7)).toBe('(7) Sytue Rooms');
  expect(tituloConNoLeidos('Sytue Mail', 120)).toBe('(99+) Sytue Mail');
});
