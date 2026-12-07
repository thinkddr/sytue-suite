/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, it } from 'bun:test';
import { conOpcionDeLista, elegidasDeLista } from './campos';

describe('lista de selección múltiple', () => {
  const opciones = ['Castellano', 'Frances', 'Italiano'];

  it('junta las elegidas en el orden de la lista, una por línea', () => {
    let v = conOpcionDeLista(opciones, '', 'Italiano', true);
    v = conOpcionDeLista(opciones, v, 'Castellano', true);
    expect(v).toBe('Castellano\nItaliano');
    expect(elegidasDeLista(v)).toEqual(['Castellano', 'Italiano']);
  });

  it('desmarcar quita solo esa, y sin ninguna el valor queda vacío', () => {
    let v = conOpcionDeLista(opciones, 'Castellano\nItaliano', 'Castellano', false);
    expect(v).toBe('Italiano');
    v = conOpcionDeLista(opciones, v, 'Italiano', false);
    expect(v).toBe('');
    expect(elegidasDeLista(v)).toEqual([]);
  });
});
