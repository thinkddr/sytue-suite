/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Ninguna clave del catálogo de herramientas sin usar: la misma mecánica que en
 * `../gestion`. Una clave huérfana aquí son 26 traducciones que nadie lee.
 */
import { join } from 'node:path';
import { expect, test } from 'bun:test';
import { clavesSinUsar, codigoDe } from '@sytue/i18n/claves-usadas';
import { en } from './messages/en';

test('ninguna clave del catálogo de herramientas se queda sin usar', () => {
  const codigo = codigoDe(join(import.meta.dir, '..', '..'));
  expect(clavesSinUsar(Object.keys(en), codigo, {})).toEqual([]);
});
