/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Lo que la galería y el editor leen de la barra de direcciones: viene de fuera, y lo que
 * no es lo suyo se respeta o se descarta.
 */
import { expect, test } from 'bun:test';
import { conBusqueda, saltoPedido } from './busquedaEnUrl.js';
import { albumDeVuelta, rutaEnLaGaleria } from './ruta.js';

test('la búsqueda se pone y se quita sin tocar lo demás', () => {
  expect(conBusqueda('?otro=1', ' mar y sol ')).toBe('?otro=1&q=mar+y+sol');
  expect(conBusqueda('?q=mar&otro=1', '')).toBe('?otro=1');
  expect(conBusqueda('?q=mar', '  ')).toBe('');
});

test('«Ver en la galería»: lo que se escribe es lo que se lee', () => {
  // De madrugada en Canarias sigue siendo el día en UTC, que es como agrupa la galería.
  const ruta = rutaEnLaGaleria({ id: 'f/1', takenAt: '2026-08-02T00:30:00+01:00' });
  expect(saltoPedido(ruta.slice(ruta.indexOf('?')))).toEqual({
    desde: '2026-08-01',
    foto: 'f/1',
    resto: '',
  });
  expect(saltoPedido('?desde=2026-08-01&foto=a&vista=x')?.resto).toBe('?vista=x');
  for (const malo of ['', '?foto=a', '?desde=ayer&foto=a', '?desde=2026-13-40&foto=a'])
    expect(saltoPedido(malo)).toBeNull();
});

test('el álbum de vuelta es un id, nunca una ruta', () => {
  expect(albumDeVuelta('0198c-AB')).toBe('0198c-AB');
  for (const malo of [null, '', '../x', '//malo.example', 'a?b=1', 'a b', 'x'.repeat(65)])
    expect(albumDeVuelta(malo)).toBeUndefined();
});
