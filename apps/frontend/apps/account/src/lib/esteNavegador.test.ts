/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { laDeAqui, pareceEste } from './esteNavegador.js';

const UA = 'Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) Chrome/143.0.1 Safari/537.36';

test('el mismo navegador en otra versión se parece; otro navegador, no', () => {
  expect(pareceEste(UA.replace('143.0.1', '139.2'), UA)).toBe(true);
  expect(pareceEste('Mozilla/5.0 (iPhone) Safari/604.1', UA)).toBe(false);
  expect(pareceEste('', UA)).toBe(false);
  expect(pareceEste(undefined, UA)).toBe(false);
});

test('la sesión de aquí: la que marca el servicio, o la más reciente con este navegador', () => {
  const vieja = { user_agent: UA, auth_time: '2026-12-20T10:00:00Z' };
  const nueva = { user_agent: UA, auth_time: '2026-12-22T10:00:00Z' };
  const otra = { user_agent: 'otro', auth_time: '2026-12-22T11:00:00Z' };
  expect(laDeAqui([vieja, otra, nueva], UA)).toBe(nueva);
  const marcada = { ...otra, current: true };
  expect(laDeAqui([vieja, marcada, nueva], UA)).toBe(marcada);
  // Si ninguna se parece no se inventa.
  expect(laDeAqui([otra], UA)).toBeUndefined();
});
