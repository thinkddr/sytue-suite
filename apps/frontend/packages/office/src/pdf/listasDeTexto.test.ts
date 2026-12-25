/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { describe, expect, test } from 'bun:test';
// Los mismos casos que pasa el motor (`pdftextolistas_test.go`).
import casos from '../../../../../nucleo/pdf/testdata/listas.json';
import { conLista, conPuntos, listaDe, seguirLaLista } from './listasDeTexto';

describe('las listas del texto que se escribe', () => {
  test('cómo es la que hacen sus párrafos', () => {
    for (const c of casos.como_es)
      expect([c.texto, listaDe(c.texto, c.desde, c.hasta)]).toEqual([c.texto, c.lista]);
  });

  test('ponerla, cambiarla y quitarla', () => {
    for (const c of casos.poner)
      expect([c.que, conPuntos(c.texto, conLista(c.texto, c.lista, c.desde, c.hasta))]).toEqual([
        c.que,
        c.queda,
      ]);
  });

  test('lo que ya está como se pide no se toca', () => {
    expect(conLista('1.\tUno\n3.\tDos', '1.')).toEqual([{ en: 7, quita: 3, pone: '2.\t' }]);
  });

  test('con Intro, las viñetas de detrás no se tocan', () => {
    expect(seguirLaLista('•\ta\n•\tb', 3)?.cambios).toEqual([{ en: 3, quita: 0, pone: '\n•\t' }]);
  });

  test('Intro sigue con el punto que toca', () => {
    for (const c of casos.seguir) {
      const sigue = seguirLaLista(c.texto, c.en);
      expect([c.que, sigue && conPuntos(c.texto, sigue.cambios), sigue?.cursor]).toEqual([
        c.que,
        c.queda ?? null,
        c.cursor,
      ]);
    }
  });
});
