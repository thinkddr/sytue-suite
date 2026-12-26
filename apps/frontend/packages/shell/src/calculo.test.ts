/*
 * SPDX-License-Identifier: Apache-2.0
 * SPDX-FileCopyrightText: (c) 2026 Daniel Delgado Ramos
 */
import { expect, test } from 'bun:test';
import { calcular, calculoDe, textoDelCalculo } from './calculo.js';

// Los MISMOS casos que `buscar.Calcular` en Go.
const CASOS = new URL('../../../../nucleo/buscar/testdata/calculos.json', import.meta.url);

test('las cuentas dan lo mismo que en Go, y una búsqueda normal no da nada', async () => {
  const casos = (await Bun.file(CASOS).json()) as [string, string, string | null][];
  expect(casos.length).toBeGreaterThan(80);
  const distintos = casos.flatMap(([texto, decimal, quiero]) => {
    const v = calcular(texto, decimal);
    const got = v === null ? null : textoDelCalculo(v, decimal);
    return got === quiero ? [] : [`${texto.slice(0, 40)} → ${got}, quiero ${quiero}`];
  });
  expect(distintos).toEqual([]);
});

test('se enseña con el formato del idioma y se copia sin millares', () => {
  expect(calculoDe('es', '12500*1,21')).toEqual({ valor: '15.125', copia: '15125' });
  expect(calculoDe('en', '12500*1.21')).toEqual({ valor: '15,125', copia: '15125' });
  expect(calculoDe('de', '1/8+0')).toEqual({ valor: '0,125', copia: '0,125' });
  expect(calculoDe('es', 'acta de la reunión')).toBeNull();
});
