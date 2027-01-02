/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Dónde se guardan los pinceles de cada uno.
 */
import { expect, test } from 'bun:test';
import { conClase } from '../editor/biblioteca.js';
import { baseDePrueba } from './baseDePrueba.js';
import { biblioteca, cambiarBiblioteca } from './pinceles.js';

const base = baseDePrueba();

const clase = (nombre: string) => ({ id: nombre, nombre, creada: 1, pinceles: [] });
const nombres = async (persona: string) => (await biblioteca(persona)).map((c) => c.nombre);

// VISTO EN ROJO (2026-12-29): leyendo en una transacción y escribiendo en otra, se quedaba una.
test('dos pestañas a la vez no se pisan', async () => {
  await Promise.all(
    ['Tinta', 'Agua', 'Humo'].map((n) => cambiarBiblioteca('u1', (b) => conClase(b, clase(n)))),
  );
  expect(await nombres('u1')).toEqual(['Tinta', 'Agua', 'Humo']);
});

test('los de cada uno son suyos, y lo que no se entiende no estorba', async () => {
  await cambiarBiblioteca('u1', (b) => conClase(b, clase('Tinta')));
  expect(await nombres('u2')).toEqual([]);
  base.guardado.set('bibliotecas/u1', [{ id: 3 }, clase('Agua')]);
  expect(await nombres('u1')).toEqual(['Agua']);
});

test('sin almacenamiento se dice, en vez de darlo por guardado', () => {
  base.falla = true;
  expect(cambiarBiblioteca('u1', (b) => b)).rejects.toThrow('sin almacenamiento');
});
