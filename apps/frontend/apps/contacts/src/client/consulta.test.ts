/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 *
 * Los vectores de `testdata/consulta.json`, que también recorre Fyne
 * (`TestLaConsultaEsLaDeLaWeb`): lo que encuentra una lo encuentra la otra.
 */
import { expect, test } from 'bun:test';
import { casa, leerConsulta, type FichaBuscable } from './consulta.js';

const { fichas, casos } = (await Bun.file(
  new URL('../../../../../fyne/contactos/testdata/consulta.json', import.meta.url),
).json()) as {
  fichas: (FichaBuscable & { id: string })[];
  casos: { consulta: string; salen: string[] }[];
};

test('los vectores traen casos', () => {
  expect(casos.length).toBeGreaterThan(20);
});

for (const { consulta, salen } of casos) {
  test(`«${consulta}»`, () => {
    const c = leerConsulta(consulta);
    expect(fichas.filter((f) => casa(f, c)).map((f) => f.id)).toEqual(salen);
  });
}

test('un operador a medio escribir no acota ni se busca como texto', () => {
  expect(leerConsulta('org:')).toEqual({ texto: '', condiciones: [] });
});
